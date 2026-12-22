// Package diagram renders standalone SVG side-view bicycle diagrams and view
// framings for an evaluated bike build.
package diagram

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"math"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
)

// View is one of the fixed framings of a bike diagram.
type View string

const (
	// ViewBike frames the whole assembled bicycle and any active fit targets.
	ViewBike View = "bike"
	// ViewSeat frames the seatpost head, saddle, and active BRP target.
	ViewSeat View = "seat"
	// ViewStem frames the headset top stack, stem, handlebar, and active HandGrip target.
	ViewStem View = "stem"
)

// Views returns the supported diagram framings in display order.
func Views() []View {
	return []View{ViewBike, ViewSeat, ViewStem}
}

// ParseView parses a diagram view name ("bike", "seat", or "stem").
func ParseView(raw string) (View, error) {
	v := View(raw)
	switch v {
	case ViewBike, ViewSeat, ViewStem:
		return v, nil
	default:
		return "", fmt.Errorf("unknown diagram view %q", raw)
	}
}

// String returns the view's identifier ("bike", "seat", or "stem").
func (v View) String() string {
	return string(v)
}

// Description names the view in the diagram's accessible label.
func (v View) Description() string {
	switch v {
	case ViewBike:
		return "whole bike"
	case ViewSeat:
		return "seat close-up"
	case ViewStem:
		return "stem close-up"
	default:
		return string(v)
	}
}

// Render writes a standalone SVG diagram document for the evaluated bike build
// and framing view to w.
func Render(w io.Writer, parsed query.ResolvedBike, res query.BikeResult, view View) error {
	switch view {
	case ViewBike, ViewSeat, ViewStem:
	default:
		return fmt.Errorf("diagram: unknown view %q", view)
	}
	model := buildBikeDiagram(parsed, res, view)
	var buf bytes.Buffer
	if err := svgTemplate.Execute(&buf, model); err != nil {
		return fmt.Errorf("diagram: render SVG: %w", err)
	}
	if _, err := buf.WriteTo(w); err != nil {
		return fmt.Errorf("diagram: write SVG: %w", err)
	}
	return nil
}

func toSVG(p pose.Point) svgPoint {
	return svgPoint{X: p.X(), Y: -p.Y()}
}

type svgRect struct {
	Name      string
	X         float64
	Y         float64
	Width     float64
	Height    float64
	Transform string
}

type svgPoint struct {
	X float64
	Y float64
}

type svgLandmark struct {
	Name      string
	X         float64
	Y         float64
	DotRadius float64
	Detail    bool
	ShowLabel bool
	LabelX    float64
	LabelY    float64
	Anchor    string
	LabelDy   string
	HasLeader bool
	LeaderX1  float64
	LeaderY1  float64
	LeaderX2  float64
	LeaderY2  float64
}

type svgFitTarget struct {
	Kind          string // "brp" or "grip"
	Name          string // "Target BRP" or "Target Grip"
	Status        string // "pass" or "fail"
	X             float64
	Y             float64
	PlacedX       float64
	PlacedY       float64
	ShowMiss      bool
	ZoneShape     string // "ellipse" for HandGrip, empty for exact point targets
	ZoneRx        float64
	ZoneRy        float64
	ZoneTransform string
	Tooltip       string
	ShowLabel     bool
	LabelX        float64
	LabelY        float64
	Anchor        string
	LabelDy       string
	HasLeader     bool
	LeaderX1      float64
	LeaderY1      float64
	LeaderX2      float64
	LeaderY2      float64
}

// Illustrative outline dimensions (not measured hardware geometry) used only
// to draw component silhouettes in the SVG diagram.
const (
	upperCoverOutlineWidthMm   = 46.0
	spacerOutlineWidthMm       = 34.0
	steererClampOutlineWidthMm = 38.0
	stemBodyOutlineWidthMm     = 30.0
	seatpostClampOutlineHeight = 10.0 // illustrative rail-clamp head thickness
	saddleRailOutlineHeight    = 5.0  // illustrative saddle rail thickness
)

// poseOutline holds an SVG rectangle and its four corners for view framing.
type poseOutline struct {
	rect    svgRect
	corners [4]svgPoint
}

// newPoseOutline draws a rectangle along p's local +X direction (anchored at
// p.Origin()) starting at startMm, with thickness centered on that line.
func newPoseOutline(name string, p pose.Pose, startMm, lengthMm, thicknessMm float64) poseOutline {
	o := toSVG(p.Origin())
	half := thicknessMm / 2.0
	outline := poseOutline{
		rect: svgRect{
			Name:      name,
			X:         startMm,
			Y:         -half,
			Width:     lengthMm,
			Height:    thicknessMm,
			Transform: fmt.Sprintf("translate(%.2f %.2f) rotate(%.2f)", o.X, o.Y, -float64(p.HeadingDeg())),
		},
	}
	for i, along := range []float64{startMm, startMm + lengthMm} {
		for j, across := range []float64{-half, half} {
			outline.corners[2*i+j] = toSVG(p.Advance(along).Turn(90).Advance(across).Origin())
		}
	}
	return outline
}

func outlineRects(outlines []poseOutline) []svgRect {
	rects := make([]svgRect, 0, len(outlines))
	for _, o := range outlines {
		rects = append(rects, o.rect)
	}
	return rects
}

type spanStyle struct {
	name        string
	thicknessMm float64
	closeUpView View
}

func spanStyleFor(kind parts.SpanKind) spanStyle {
	switch kind {
	case parts.SpanUpperCover:
		return spanStyle{name: "upper-cover", thicknessMm: upperCoverOutlineWidthMm, closeUpView: ViewStem}
	case parts.SpanSpacers:
		return spanStyle{name: "spacers", thicknessMm: spacerOutlineWidthMm, closeUpView: ViewStem}
	case parts.SpanSteererClamp:
		return spanStyle{name: "steerer-clamp", thicknessMm: steererClampOutlineWidthMm, closeUpView: ViewStem}
	case parts.SpanStemBody:
		return spanStyle{name: "stem-body", thicknessMm: stemBodyOutlineWidthMm, closeUpView: ViewStem}
	case parts.SpanRailClamp:
		return spanStyle{name: "seatpost-clamp", thicknessMm: seatpostClampOutlineHeight, closeUpView: ViewSeat}
	case parts.SpanSaddleRail:
		return spanStyle{name: "saddle-rail", thicknessMm: saddleRailOutlineHeight, closeUpView: ViewSeat}
	default:
		panic(fmt.Sprintf("diagram: unknown parts.SpanKind %q", kind))
	}
}

type segmentStyle struct {
	name         string
	color        string
	width        float64
	illustrative bool
}

// seat-tube (straight along effective STA), seatstay (to SeatTubeTop),
// saddle-profile (SitBones to BRP), and handlebar-rise-sweep (side projection
// from BarClamp to HandGrip) are illustrative schematic lines rather than
// measured physical outlines.
func segmentStyleFor(kind parts.SegmentKind) segmentStyle {
	switch kind {
	case parts.SegChainstay:
		return segmentStyle{name: "chainstay", color: "#2f363d", width: 6, illustrative: false}
	case parts.SegSeatTube:
		return segmentStyle{name: "seat-tube", color: "#2f363d", width: 7, illustrative: true}
	case parts.SegSeatstay:
		return segmentStyle{name: "seatstay", color: "#2f363d", width: 4, illustrative: true}
	case parts.SegHeadTube:
		return segmentStyle{name: "head-tube", color: "#2f363d", width: 9, illustrative: false}
	case parts.SegLowerCup:
		return segmentStyle{name: "lower-cup", color: "#0969da", width: 9, illustrative: false}
	case parts.SegForkSteerer:
		return segmentStyle{name: "fork-a2c", color: "#59636e", width: 7, illustrative: false}
	case parts.SegForkRake:
		return segmentStyle{name: "fork-rake", color: "#59636e", width: 5, illustrative: false}
	case parts.SegSeatpostShaft:
		return segmentStyle{name: "seatpost", color: "#59636e", width: 5, illustrative: false}
	case parts.SegSeatpostSetback:
		return segmentStyle{name: "seatpost-setback", color: "#59636e", width: 5, illustrative: false}
	case parts.SegSaddleProfile:
		return segmentStyle{name: "saddle-profile", color: "#2f363d", width: 4, illustrative: true}
	case parts.SegHandlebarSweep:
		return segmentStyle{name: "handlebar-rise-sweep", color: "#2f363d", width: 5, illustrative: true}
	default:
		panic(fmt.Sprintf("diagram: unknown parts.SegmentKind %q", kind))
	}
}

type projectedNodes struct {
	stemOutlines []poseOutline
	seatOutlines []poseOutline
	segments     []svgSegment
}

// projectPlacedNodes projects each node's local millimeter spans and segments
// through its single world transform into SVG outlines (grouped by close-up
// view) and unscaled schematic segments.
func projectPlacedNodes(nodes []assembly.PlacedNode) projectedNodes {
	var out projectedNodes
	for _, node := range nodes {
		for _, span := range node.Sketch.Spans {
			style := spanStyleFor(span.Kind)
			worldAxis := node.Transform.ApplyPose(span.Axis)
			outline := newPoseOutline(style.name, worldAxis, span.StartMm, span.LengthMm, style.thicknessMm)
			switch style.closeUpView {
			case ViewStem:
				out.stemOutlines = append(out.stemOutlines, outline)
			case ViewSeat:
				out.seatOutlines = append(out.seatOutlines, outline)
			case ViewBike:
			}
		}
		for _, seg := range node.Sketch.Segments {
			style := segmentStyleFor(seg.Kind)
			fromWorld := node.Transform.ApplyPoint(seg.From)
			toWorld := node.Transform.ApplyPoint(seg.To)
			out.segments = append(out.segments, makeSegment(style.name, fromWorld, toWorld, style.color, style.width, style.illustrative))
		}
	}
	return out
}

// svgViewBox is a numeric SVG viewBox in SVG user units (mm, Y down).
type svgViewBox struct {
	X float64
	Y float64
	W float64
	H float64
}

func (b svgViewBox) String() string {
	return fmt.Sprintf("%.2f %.2f %.2f %.2f", b.X, b.Y, b.W, b.H)
}

func pointBounds(pts []svgPoint) (minX, minY, maxX, maxY float64) {
	minX, maxX = math.Inf(1), math.Inf(-1)
	minY, maxY = math.Inf(1), math.Inf(-1)
	for _, pt := range pts {
		minX = min(minX, pt.X)
		maxX = max(maxX, pt.X)
		minY = min(minY, pt.Y)
		maxY = max(maxY, pt.Y)
	}
	return minX, minY, maxX, maxY
}

func computeViewBoxFromPoints(pts []svgPoint, padLeft, padRight, padTop, padBottom float64) svgViewBox {
	minX, minY, maxX, maxY := pointBounds(pts)
	return svgViewBox{
		X: minX - padLeft,
		Y: minY - padTop,
		W: (maxX - minX) + padLeft + padRight,
		H: (maxY - minY) + padTop + padBottom,
	}
}

// closeUpViewBox frames pts with the aspect ratio of whole, centred on pts.
// padX and padY are the side and top/bottom margins around pts measured in
// whole-view units, so they stay the same size on screen as the box zooms in.
// The result is never larger than whole.
func closeUpViewBox(pts []svgPoint, whole svgViewBox, padX, padY float64) svgViewBox {
	minX, minY, maxX, maxY := pointBounds(pts)
	aspect := whole.W / whole.H
	// With pad = pad{X,Y} * W / whole.W on each side, solve for the smallest W
	// whose padded box contains pts horizontally and vertically.
	padXPerW := 2 * padX / whole.W
	padYPerW := 2 * padY / whole.W
	widthFit := (maxX - minX) / (1 - padXPerW)
	heightFit := aspect * (maxY - minY) / (1 - aspect*padYPerW)
	w := max(widthFit, heightFit)
	if padXPerW >= 1 || aspect*padYPerW >= 1 || !(w > 0) || w >= whole.W {
		return whole
	}
	h := w / aspect
	cx, cy := (minX+maxX)/2, (minY+maxY)/2
	return svgViewBox{X: cx - w/2, Y: cy - h/2, W: w, H: h}
}

type svgSegment struct {
	Name         string
	X1           float64
	Y1           float64
	X2           float64
	Y2           float64
	Color        string
	Width        float64
	Illustrative bool
}

func makeSegment(name string, from, to pose.Point, color string, width float64, illustrative bool) svgSegment {
	p1 := toSVG(from)
	p2 := toSVG(to)
	return svgSegment{
		Name:         name,
		X1:           p1.X,
		Y1:           p1.Y,
		X2:           p2.X,
		Y2:           p2.Y,
		Color:        color,
		Width:        width,
		Illustrative: illustrative,
	}
}

const (
	// nominalDiagramWidthPx is the diagram's typical on-screen width. It
	// converts screen sizes to SVG units for labels and close-up margins.
	nominalDiagramWidthPx = 720.0
	// Margins around the landmarks a close-up view frames, in on-screen px at
	// the nominal width. The side margin fits the longest 1rem label
	// ("RailPivot") beside a point on the edge of the framing.
	closeUpPadXPx = 150.0
	closeUpPadYPx = 40.0
	// missLineMinMm omits near-zero miss connectors when placed == target.
	missLineMinMm = 0.1
)

// bikeLandmarkSpec places a landmark label with a preferred direction and priority.
type bikeLandmarkSpec struct {
	name      string
	point     pose.Point
	prefDx    float64
	prefDy    float64
	prefAnc   string
	priority  int
	bikeMacro bool
	seatLabel bool
	stemLabel bool
}

type bikeDiagram struct {
	View          View
	DrawScale     float64
	UnitsPerPx    float64
	RearAxleSVG   svgPoint
	FrontAxleSVG  svgPoint
	WheelRadiusMm float64
	GroundY1      float64
	GroundY2      float64
	GroundX1      float64
	GroundX2      float64
	ViewBox       string
	Rects         []svgRect
	Segments      []svgSegment
	Landmarks     []svgLandmark
	FitTargets    []svgFitTarget
}

// Px scales a drawing-only size (label, dot, stroke, axis) by the view's zoom
// so it keeps the same on-screen size in every view.
func (d bikeDiagram) Px(size float64) string {
	return formatSVGSize(size * d.DrawScale)
}

func brpTargetFramingPts(target pose.Point) []svgPoint {
	return []svgPoint{toSVG(target)}
}

func gripTargetFramingPts(target pose.Point, oval fit.GripOval) []svgPoint {
	ovalPose := pose.NewPose(target, oval.MajorAxisHeadingDeg())
	pts := make([]svgPoint, 0, 4)
	for _, along := range []float64{-oval.SemiMajorMm(), oval.SemiMajorMm()} {
		for _, across := range []float64{-oval.SemiMinorMm(), oval.SemiMinorMm()} {
			pts = append(pts, toSVG(ovalPose.Advance(along).Turn(90).Advance(across).Origin()))
		}
	}
	return pts
}

// gripShiftNote describes, in plain English, how far the coupled HandGrip
// target moved from the entered one, or "" when the move is negligible.
func gripShiftNote(entered, coupled pose.Point) string {
	shift := entered.OffsetTo(coupled)
	if shift.Norm() <= 0.05 {
		return ""
	}
	return fmt.Sprintf("moved with the saddle by (%+.1f, %+.1f) mm from the entered target (%.1f, %.1f)",
		cleanZero(shift.X(), 0.05), cleanZero(shift.Y(), 0.05), cleanZero(entered.X(), 0.05), cleanZero(entered.Y(), 0.05))
}

func gripTooltip(entered, coupled pose.Point, status string, gripMissRatio float64, miss pose.Vector) string {
	tip := fmt.Sprintf("Target HandGrip (%.1f, %.1f) mm — %s (miss ratio %.2f, miss %+.1f, %+.1f mm)",
		cleanZero(coupled.X(), 0.05), cleanZero(coupled.Y(), 0.05), status, cleanZero(gripMissRatio, 0.005), cleanZero(miss.X(), 0.05), cleanZero(miss.Y(), 0.05))
	if note := gripShiftNote(entered, coupled); note != "" {
		tip += "; " + note
	}
	return tip
}

func buildFitTargets(res query.BikeResult, oval fit.GripOval, view View) []svgFitTarget {
	if res.Fit == nil {
		return nil
	}
	bike := res.Placement
	var targets []svgFitTarget
	if target, ok := res.Fit.BRPTarget(); ok {
		tSVG := toSVG(target)
		placed := bike.Saddle.BRP.Origin()
		placedSVG := toSVG(placed)
		miss := placed.OffsetTo(target)
		status := "fail"
		if res.Fit.BRPReached() {
			status = "pass"
		}
		targets = append(targets, svgFitTarget{
			Kind:      "brp",
			Name:      "Target BRP",
			Status:    status,
			X:         tSVG.X,
			Y:         tSVG.Y,
			PlacedX:   placedSVG.X,
			PlacedY:   placedSVG.Y,
			ShowMiss:  placed.DistanceTo(target) >= missLineMinMm,
			Tooltip:   fmt.Sprintf("Target BRP (%.1f, %.1f) mm — %s (miss %+.1f, %+.1f mm)", cleanZero(target.X(), 0.05), cleanZero(target.Y(), 0.05), status, cleanZero(miss.X(), 0.05), cleanZero(miss.Y(), 0.05)),
			ShowLabel: view == ViewBike || view == ViewSeat,
			LabelX:    tSVG.X,
			LabelY:    tSVG.Y,
			Anchor:    "start",
			LabelDy:   labelBaselineDy,
		})
	}
	if target, ok := res.Fit.GripTarget(); ok {
		entered, _ := res.Fit.EnteredGripTarget()
		tSVG := toSVG(target)
		placed := bike.Handlebar.HandGrip.Origin()
		placedSVG := toSVG(placed)
		miss, _ := res.Fit.GripMiss()
		gripMissRatio, _ := res.Fit.GripMissRatio()
		status := "fail"
		if res.Fit.GripReached() {
			status = "pass"
		}
		targets = append(targets, svgFitTarget{
			Kind:          "grip",
			Name:          "Target Grip",
			Status:        status,
			X:             tSVG.X,
			Y:             tSVG.Y,
			PlacedX:       placedSVG.X,
			PlacedY:       placedSVG.Y,
			ShowMiss:      placed.DistanceTo(target) >= missLineMinMm,
			ZoneShape:     "ellipse",
			ZoneRx:        oval.SemiMajorMm(),
			ZoneRy:        oval.SemiMinorMm(),
			ZoneTransform: fmt.Sprintf("translate(%.2f %.2f) rotate(%.2f)", tSVG.X, tSVG.Y, -float64(oval.MajorAxisHeadingDeg())),
			Tooltip:       gripTooltip(entered, target, status, gripMissRatio, miss),
			ShowLabel:     view == ViewBike || view == ViewStem,
			LabelX:        tSVG.X,
			LabelY:        tSVG.Y,
			Anchor:        "start",
			LabelDy:       labelBaselineDy,
		})
	}
	return targets
}

func buildBikeDiagram(parsed query.ResolvedBike, res query.BikeResult, view View) bikeDiagram {
	bike := res.Placement
	placed := bike.Frameset
	seatpost := bike.Seatpost
	saddle := bike.Saddle
	stem := bike.Stem
	handlebar := bike.Handlebar

	r := placed.WheelRadiusMm
	rearSVG := toSVG(placed.RearAxle.Origin())
	frontSVG := toSVG(placed.FrontAxle.Origin())
	rearContactSVG := toSVG(placed.RearTireContact.Origin())
	frontContactSVG := toSVG(placed.FrontTireContact.Origin())
	pts := []svgPoint{
		{X: rearSVG.X - r, Y: rearSVG.Y - r},
		{X: frontSVG.X + r, Y: frontContactSVG.Y},
		rearContactSVG,
		toSVG(placed.HeadTubeTop.Origin()),
		toSVG(placed.SeatTubeTop.Origin()),
		toSVG(seatpost.RailPivot.Origin()),
		toSVG(saddle.RailCenter.Origin()),
		toSVG(saddle.BRP.Origin()),
		toSVG(saddle.SitBones.Origin()),
		toSVG(stem.SteererClamp.Origin()),
		toSVG(stem.BarClamp.Origin()),
		toSVG(handlebar.HandGrip.Origin()),
	}
	if res.Fit != nil {
		if target, ok := res.Fit.BRPTarget(); ok {
			pts = append(pts, brpTargetFramingPts(target)...)
		}
		if target, ok := res.Fit.GripTarget(); ok {
			pts = append(pts, gripTargetFramingPts(target, parsed.GripOval)...)
		}
	}
	wholeBox := computeViewBoxFromPoints(pts, 95.0, 95.0, 95.0, 100.0)

	projected := projectPlacedNodes(bike.Nodes)
	stemParts := projected.stemOutlines
	seatParts := projected.seatOutlines

	// A close-up frames its poses and every corner of the outlines drawn
	// around them, plus any active target and tolerance zone for that view.
	var framingOrigins []pose.Point
	var framingOutlines []poseOutline
	var extraFramingPts []svgPoint
	switch view {
	case ViewBike:
	case ViewSeat:
		// Every seatpost and saddle pose above SeatTubeTop, not the seat tube.
		framingOrigins = []pose.Point{
			seatpost.ShaftTop.Origin(), seatpost.RailPivot.Origin(), saddle.RailClamp.Origin(),
			saddle.RailCenter.Origin(), saddle.BRP.Origin(), saddle.SitBones.Origin(),
		}
		framingOutlines = seatParts
		if res.Fit != nil {
			if target, ok := res.Fit.BRPTarget(); ok {
				extraFramingPts = brpTargetFramingPts(target)
			}
		}
	case ViewStem:
		// Every headset, stem, and handlebar pose above HeadTubeTop, not the
		// head tube. The upper cover outline starts at HeadTubeTop, so its
		// corners keep that end of the stack in view.
		framingOrigins = []pose.Point{
			stem.CoverTop.Origin(), stem.SpacerTop.Origin(), stem.SteererClamp.Origin(), stem.BarClamp.Origin(),
			handlebar.BarCenter.Origin(), handlebar.HandGrip.Origin(),
		}
		framingOutlines = stemParts
		if res.Fit != nil {
			if target, ok := res.Fit.GripTarget(); ok {
				extraFramingPts = gripTargetFramingPts(target, parsed.GripOval)
			}
		}
	}
	viewBox := wholeBox
	if len(framingOrigins) > 0 {
		framingPts := make([]svgPoint, 0, len(framingOrigins)+4*len(framingOutlines)+len(extraFramingPts))
		for _, p := range framingOrigins {
			framingPts = append(framingPts, toSVG(p))
		}
		for _, o := range framingOutlines {
			framingPts = append(framingPts, o.corners[:]...)
		}
		framingPts = append(framingPts, extraFramingPts...)
		unitsPerNominalPx := wholeBox.W / nominalDiagramWidthPx
		viewBox = closeUpViewBox(framingPts, wholeBox, closeUpPadXPx*unitsPerNominalPx, closeUpPadYPx*unitsPerNominalPx)
	}
	// Drawing-only sizes (labels, dots, strokes) scale with the
	// view so they keep their on-screen size; physical outlines do not.
	scale := viewBox.W / wholeBox.W

	segments := projected.segments
	for i := range segments {
		segments[i].Width *= scale
	}

	rects := append(outlineRects(stemParts), outlineRects(seatParts)...)

	landmarkSpecs := []bikeLandmarkSpec{
		{"RearAxle", placed.RearAxle.Origin(), 0, -16, "middle", 1, true, false, false},
		{"RearContact", placed.RearTireContact.Origin(), 0, 18, "middle", 1, true, false, false},
		{"BB", placed.BB.Origin(), 0, 18, "middle", 1, true, false, false},
		{"SeatTubeTop", placed.SeatTubeTop.Origin(), -14, -10, "end", 2, true, true, false},
		{"RailPivot", seatpost.RailPivot.Origin(), 14, 2, "start", 2, false, true, false},
		{"RailCenter", saddle.RailCenter.Origin(), 14, 14, "start", 2, false, true, false},
		{"BRP", saddle.BRP.Origin(), 14, -10, "start", 1, true, true, false},
		{"SitBones", saddle.SitBones.Origin(), -14, -10, "end", 1, true, true, false},
		{"HeadTubeTop", placed.HeadTubeTop.Origin(), 14, 4, "start", 2, true, false, true},
		{"CoverTop", stem.CoverTop.Origin(), -14, 6, "end", 2, false, false, true},
		{"SpacerTop", stem.SpacerTop.Origin(), -14, -2, "end", 2, false, false, true},
		{"SteererClamp", stem.SteererClamp.Origin(), -14, -12, "end", 2, false, false, true},
		{"BarClamp", stem.BarClamp.Origin(), 14, 2, "start", 2, false, false, true},
		{"HandGrip", handlebar.HandGrip.Origin(), -14, -12, "end", 1, true, false, true},
		{"HeadTubeBottom", placed.HeadTubeBottom.Origin(), 14, 2, "start", 3, false, false, false},
		{"LowerCupBottom", placed.LowerCupBottom.Origin(), 14, 14, "start", 3, false, false, false},
		{"FrontAxle", placed.FrontAxle.Origin(), 0, -16, "middle", 1, true, false, false},
		{"FrontContact", placed.FrontTireContact.Origin(), 0, 18, "middle", 1, true, false, false},
	}

	unitsPerPx := viewBox.W / nominalDiagramWidthPx
	targets := buildFitTargets(res, parsed.GripOval, view)
	landmarks := make([]svgLandmark, 0, len(landmarkSpecs))
	var labelItems []labelPlaceItem

	for i, spec := range landmarkSpecs {
		o := toSVG(spec.point)
		var show bool
		switch view {
		case ViewBike:
			show = spec.bikeMacro
		case ViewSeat:
			show = spec.seatLabel
		case ViewStem:
			show = spec.stemLabel
		}
		if show && !pointInViewBox(o, viewBox) {
			show = false
		}
		detail := view == ViewBike && !spec.bikeMacro
		dotRadius := 5.0
		if detail {
			dotRadius = 3.0
		}
		landmarks = append(landmarks, svgLandmark{
			Name:      spec.name,
			X:         o.X,
			Y:         o.Y,
			DotRadius: dotRadius,
			Detail:    detail,
			ShowLabel: show,
		})
		if show {
			labelItems = append(labelItems, labelPlaceItem{
				text:     spec.name,
				svgX:     o.X,
				svgY:     o.Y,
				prefDx:   spec.prefDx,
				prefDy:   spec.prefDy,
				prefAnc:  spec.prefAnc,
				priority: spec.priority,
				lmIdx:    i,
			})
		}
	}

	for i := range targets {
		tgt := &targets[i]
		if tgt.ShowLabel && !pointInViewBox(svgPoint{X: tgt.X, Y: tgt.Y}, viewBox) {
			tgt.ShowLabel = false
		}
		if tgt.ShowLabel {
			labelItems = append(labelItems, labelPlaceItem{
				text:      tgt.Name,
				svgX:      tgt.X,
				svgY:      tgt.Y,
				prefDx:    14,
				prefDy:    -12,
				prefAnc:   "start",
				priority:  0,
				isTarget:  true,
				targetIdx: i,
			})
		}
	}

	placeDiagramLabels(viewBox, unitsPerPx, scale, segments, landmarks, targets, labelItems)

	return bikeDiagram{
		View:          view,
		DrawScale:     scale,
		UnitsPerPx:    unitsPerPx,
		RearAxleSVG:   rearSVG,
		FrontAxleSVG:  frontSVG,
		WheelRadiusMm: placed.WheelRadiusMm,
		GroundY1:      rearContactSVG.Y,
		GroundY2:      frontContactSVG.Y,
		GroundX1:      rearContactSVG.X - r - 40,
		GroundX2:      frontContactSVG.X + r + 40,
		ViewBox:       viewBox.String(),
		Rects:         rects,
		Segments:      segments,
		Landmarks:     landmarks,
		FitTargets:    targets,
	}
}

var svgTemplate = template.Must(template.New("diagram").Parse(svgTemplateSource))

const svgTemplateSource = `<svg xmlns="http://www.w3.org/2000/svg" class="diagram" viewBox="{{.ViewBox}}" role="img" aria-label="Leveled bike geometry, {{.View.Description}}" data-diagram-view="{{.View}}" style="--units-per-px: {{printf "%.4f" .UnitsPerPx}};">
  <style>
    svg.diagram {
      inline-size: 100%;
      block-size: auto;
      max-block-size: 560px;
      display: block;
      background: #fcfcfa;
      border: 1px solid #d8d5cc;
      border-radius: 6px;
    }
    /* Labels are sized in screen units: --units-per-px converts CSS px to SVG
       units at the nominal diagram width, so 1rem follows the page font. */
    svg.diagram .landmarks text,
    svg.diagram .target-label {
      font-size: calc(0.8125rem * var(--units-per-px, 1));
      paint-order: stroke;
      stroke: #fcfcfa;
      stroke-width: 0.25em;
      stroke-linejoin: round;
    }
    svg.diagram .label-leader {
      stroke: #57606a;
      stroke-opacity: 0.7;
      fill: none;
    }
    svg.diagram [data-landmark-detail="true"] circle {
      fill: #57606a;
      fill-opacity: 0.78;
    }
    svg.diagram .target-label {
      font-weight: 700;
    }
    svg.diagram .target-label[data-target-status="pass"] {
      fill: #116329;
    }
    svg.diagram .target-label[data-target-status="fail"] {
      fill: #a40e26;
    }
    svg.diagram [data-target-status="pass"] [data-target-zone] {
      fill: #dafbe1;
      fill-opacity: 0.42;
      stroke: #116329;
    }
    svg.diagram [data-target-status="fail"] [data-target-zone] {
      fill: #ffebe9;
      fill-opacity: 0.42;
      stroke: #a40e26;
    }
    svg.diagram [data-target-status="pass"] [data-target-miss],
    svg.diagram [data-target-status="pass"] [data-target-marker] {
      stroke: #116329;
    }
    svg.diagram [data-target-status="fail"] [data-target-miss],
    svg.diagram [data-target-status="fail"] [data-target-marker] {
      stroke: #a40e26;
    }
    svg.diagram .axis-label {
      font-size: calc(0.875rem * var(--units-per-px, 1));
    }
  </style>

  <g data-element="world-axes" stroke="#9aa4b2" stroke-width="{{.Px 1.8}}" stroke-dasharray="{{.Px 6}} {{.Px 4}}">
    <line x1="0" y1="0" x2="{{.Px 110}}" y2="0" />
    <line x1="0" y1="0" x2="0" y2="{{.Px -110}}" />
    <text class="axis-label" x="{{.Px 114}}" y="{{.Px 4}}" stroke="none" fill="#59636e" font-family="ui-monospace, monospace">+X</text>
    <text class="axis-label" x="{{.Px 6}}" y="{{.Px -106}}" stroke="none" fill="#59636e" font-family="ui-monospace, monospace">+Y</text>
  </g>

  <line x1="{{printf "%.2f" .GroundX1}}" y1="{{printf "%.2f" .GroundY1}}" x2="{{printf "%.2f" .GroundX2}}" y2="{{printf "%.2f" .GroundY2}}" stroke="#8c959f" stroke-width="{{.Px 2}}" stroke-dasharray="{{.Px 10}} {{.Px 6}}" data-element="ground-line" />

  <g class="wheels" fill="none" stroke="#9ea7b3" stroke-width="{{.Px 3}}" opacity="0.55">
    <circle cx="{{printf "%.2f" .RearAxleSVG.X}}" cy="{{printf "%.2f" .RearAxleSVG.Y}}" r="{{printf "%.2f" .WheelRadiusMm}}" data-wheel="rear" />
    <circle cx="{{printf "%.2f" .FrontAxleSVG.X}}" cy="{{printf "%.2f" .FrontAxleSVG.Y}}" r="{{printf "%.2f" .WheelRadiusMm}}" data-wheel="front" />
  </g>

  <g class="bike-segments" stroke-linecap="round">
    {{range .Segments}}
    <line data-segment="{{.Name}}"{{if .Illustrative}} data-illustrative="true" stroke-dasharray="{{$.Px 12}} {{$.Px 6}}" opacity="0.8"{{end}} x1="{{printf "%.2f" .X1}}" y1="{{printf "%.2f" .Y1}}" x2="{{printf "%.2f" .X2}}" y2="{{printf "%.2f" .Y2}}" stroke="{{.Color}}" stroke-width="{{printf "%.1f" .Width}}" />
    {{end}}
  </g>

  <g class="component-outlines" fill="#d8dee4" fill-opacity="0.65" stroke="#59636e" stroke-width="{{.Px 1.5}}">
    {{range .Rects}}
    <rect data-component="{{.Name}}" x="{{printf "%.2f" .X}}" y="{{printf "%.2f" .Y}}" width="{{printf "%.2f" .Width}}" height="{{printf "%.2f" .Height}}" rx="{{$.Px 2}}" transform="{{.Transform}}" />
    {{end}}
  </g>

  {{if .FitTargets}}
  <g class="fit-targets">
    {{range .FitTargets}}
    <g data-target="{{.Kind}}" data-target-status="{{.Status}}">
      {{if eq .ZoneShape "ellipse"}}
      <ellipse data-target-zone="{{.Kind}}" cx="0" cy="0" rx="{{printf "%.2f" .ZoneRx}}" ry="{{printf "%.2f" .ZoneRy}}" transform="{{.ZoneTransform}}" stroke-width="{{$.Px 1.5}}" stroke-dasharray="{{if eq .Status "pass"}}{{$.Px 5}} {{$.Px 3}}{{else}}{{$.Px 9}} {{$.Px 3}} {{$.Px 2}} {{$.Px 3}}{{end}}" />
      {{end}}
      {{if .ShowMiss}}
      <line data-target-miss="{{.Kind}}" x1="{{printf "%.2f" .PlacedX}}" y1="{{printf "%.2f" .PlacedY}}" x2="{{printf "%.2f" .X}}" y2="{{printf "%.2f" .Y}}" stroke-width="{{$.Px 1.8}}" stroke-dasharray="{{$.Px 4}} {{$.Px 3}}" />
      {{end}}
      <g data-target-marker="{{.Kind}}" transform="translate({{printf "%.2f" .X}} {{printf "%.2f" .Y}})" fill="none" stroke-width="{{$.Px 1.8}}" stroke-linecap="round">
        <title>{{.Tooltip}}</title>
        {{if eq .Status "pass"}}
        <circle cx="0" cy="0" r="{{$.Px 6.5}}" />
        <line x1="{{$.Px -10}}" y1="0" x2="{{$.Px 10}}" y2="0" />
        <line x1="0" y1="{{$.Px -10}}" x2="0" y2="{{$.Px 10}}" />
        {{else}}
        <circle cx="0" cy="0" r="{{$.Px 6.5}}" stroke-dasharray="{{$.Px 3}} {{$.Px 2}}" />
        <line x1="{{$.Px -7.5}}" y1="{{$.Px -7.5}}" x2="{{$.Px 7.5}}" y2="{{$.Px 7.5}}" />
        <line x1="{{$.Px -7.5}}" y1="{{$.Px 7.5}}" x2="{{$.Px 7.5}}" y2="{{$.Px -7.5}}" />
        {{end}}
      </g>
    </g>
    {{end}}
  </g>
  {{end}}

  <g class="landmarks">
    {{range .Landmarks}}
    <g data-landmark="{{.Name}}"{{if .Detail}} data-landmark-detail="true"{{end}}>
      <title>{{.Name}}</title>
      {{if .HasLeader}}
      <line class="label-leader" x1="{{printf "%.2f" .LeaderX1}}" y1="{{printf "%.2f" .LeaderY1}}" x2="{{printf "%.2f" .LeaderX2}}" y2="{{printf "%.2f" .LeaderY2}}" stroke-width="{{$.Px 1}}" />
      {{end}}
      <circle cx="{{printf "%.2f" .X}}" cy="{{printf "%.2f" .Y}}" r="{{$.Px .DotRadius}}" fill="#0969da" stroke="#ffffff" stroke-width="{{$.Px 1.5}}" />
      {{if .ShowLabel}}
      <text x="{{printf "%.2f" .LabelX}}" y="{{printf "%.2f" .LabelY}}" dy="{{.LabelDy}}" text-anchor="{{.Anchor}}" fill="#1f2328" font-family="ui-monospace, monospace">{{.Name}}</text>
      {{end}}
    </g>
    {{end}}
  </g>

  {{if .FitTargets}}
  <g class="target-labels">
    {{range .FitTargets}}
    {{if .ShowLabel}}
    <g data-target-label-group="{{.Kind}}">
      {{if .HasLeader}}
      <line class="label-leader" x1="{{printf "%.2f" .LeaderX1}}" y1="{{printf "%.2f" .LeaderY1}}" x2="{{printf "%.2f" .LeaderX2}}" y2="{{printf "%.2f" .LeaderY2}}" stroke-width="{{$.Px 1}}" />
      {{end}}
      <text class="target-label" data-target-label="{{.Kind}}" data-target-status="{{.Status}}" x="{{printf "%.2f" .LabelX}}" y="{{printf "%.2f" .LabelY}}" dy="{{.LabelDy}}" text-anchor="{{.Anchor}}" font-family="ui-monospace, monospace">{{.Name}}</text>
    </g>
    {{end}}
    {{end}}
  </g>
  {{end}}
</svg>
`
