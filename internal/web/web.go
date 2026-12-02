// Package web serves the server-rendered HTML and SVG geometry workbench at
// /compare and /bike.
package web

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/scoring"
)

//go:embed templates/bike.html templates/compare.html
var templateFS embed.FS

var (
	bikeTemplate    = template.Must(template.ParseFS(templateFS, "templates/bike.html"))
	compareTemplate = template.Must(template.ParseFS(templateFS, "templates/compare.html"))
)

// NewHandler returns the HTTP handler for the workbench. The chart-consistency check
// runs in the catalog's go test, not at startup.
func NewHandler() http.Handler {
	return newHandler(query.CatalogFrames)
}

// newHandler is NewHandler with /compare ranking the frames compareFrames returns.
// Tests pass a few catalog frames trimmed to a size or fork, so a compare page
// ranks a handful of rows instead of the whole catalog.
func newHandler(compareFrames func() []compare.Frame) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		target := url.URL{Path: "/compare", RawQuery: r.URL.RawQuery}
		http.Redirect(w, r, target.String(), http.StatusPermanentRedirect)
	})
	mux.HandleFunc("/compare", func(w http.ResponseWriter, r *http.Request) {
		handleCompare(w, r, compareFrames)
	})
	mux.HandleFunc("/bike", handleBikeWorkbench)
	return mux
}

func renderCompareTemplate(w http.ResponseWriter, status int, view compareView) {
	var buf bytes.Buffer
	if err := compareTemplate.Execute(&buf, view); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

type bikeView struct {
	PageTitle              string
	HasBuild               bool
	ErrorMessage           string
	InvalidField           string
	Form                   bikeFormValues
	DefaultsURL            string
	BasisForkURL           string
	View                   diagramView
	ViewLinks              []diagramViewLink
	DrawScale              float64 // view width / whole-bike width; 1 for the whole bike
	UnitsPerPx             float64 // SVG units per on-screen px at the nominal width
	PostInsertionWarning   string
	SaddleRailWarning      string
	MinPostInsertionMm     float64
	MaxPostInsertionMm     float64
	PostTotalLengthMm      float64
	PostExposedMm          float64
	BikeName               string
	FrameOptions           []selectOption
	SizeOptions            []selectOption
	ClearTargetsURL        string
	SlidingDropoutsNote    string
	RedshiftMixedStateNote string
	LeveledReachMm         float64
	LeveledStackMm         float64
	EttMm                  float64
	SaddleName             string
	HandlebarName          string
	ForkLeading            []selectOption
	ListedForkOptions      []selectOption
	OtherForkOptions       []selectOption
	BasisForkOptions       []selectOption
	PostSelectOptions      []selectOption
	ForkOptionModes        []selectOption
	PostSetbackMm          float64
	PostClampLengthMm      float64
	CupLabel               string
	ForkA2cReadOnly        bool
	CupReadOnly            bool
	SagReadOnly            bool
	BasisForkNote          string
	BasisFork              parts.BasisFork
	BasisLowerCupMm        float64
	LowerCupMm             float64
	SagPct                 float64
	EffectiveA2cMm         float64
	PitchDeg               pose.Deg
	LeveledHtaDeg          pose.Deg
	LeveledStaDeg          pose.Deg
	WheelbaseMm            float64
	BbDropLeveledMm        float64
	TrailMm                float64
	RearCenterMm           float64
	RcWbRatioPct           float64
	SeatAxisToPostTopMm    float64
	SaddleHeightMm         float64
	BrpToGripDistMm        float64
	SitBonesToGripRiseMm   float64
	PublishedWheelbaseMm   float64
	BasisHtaDeg            pose.Deg
	BasisWheelbaseMm       float64
	DeltaPitchDeg          pose.Deg
	WheelRadiusMm          float64
	WheelLabel             string
	RearAxleSVG            svgPoint
	FrontAxleSVG           svgPoint
	GroundY1               float64
	GroundY2               float64
	GroundX1               float64
	GroundX2               float64
	ViewBox                string
	Rects                  []svgRect
	Segments               []svgSegment
	Landmarks              []svgLandmark
	FitTargets             []svgFitTarget
	Fitting                *bikeFittingView // nil unless a fit target is set
	MinRailOffsetMm        float64
	MaxRailOffsetMm        float64
	ExampleBrpX            string
	ExampleBrpY            string
	ExampleGripX           string
	ExampleGripY           string
	MaxSpacersMm           float64
}

// bikeFittingView is the fitting summary for a submitted build and its targets.
type bikeFittingView struct {
	SubmittedScore  *submittedScoreView // nil unless a HandGrip target is set
	Saddle          *saddleFittingView  // nil unless a BRP target is set
	Cockpit         *cockpitFittingView // nil unless a HandGrip target is set
	Builds          *buildRankingView   // nil unless a HandGrip target is set
	ApplyURL        string              // the fitted build, with the submitted targets kept
	FittedRailPitch string              // shown when the fitted pitch differs from the submitted pitch
}

// submittedScoreView is the submitted build's 0–100 score readout.
type submittedScoreView struct {
	Scored           bool
	OffCatalogNote   string
	Tier             scoring.FitTier
	TierClass        string
	TierLabel        string
	Score            float64
	ActiveWeight     float64
	HasBrp           bool
	GripR            float64
	BrpMissXMm       float64
	BrpMissYMm       float64
	AttributeHeaders []buildAttributeHeader
	Attributes       []scoring.AttributeScore
}

type buildAttributeHeader struct {
	Attribute scoring.AttributeName
	Label     string
}

type fitTierLegendItem struct {
	Tier       scoring.FitTier
	Class      string
	Label      string
	Definition string
}

type buildRankingView struct {
	AllForks         bool
	HasBrp           bool
	ActiveWeight     float64
	PartsText        string
	Evaluated        int
	AttributeHeaders []buildAttributeHeader
	TierLegend       []fitTierLegendItem
	Rows             []scoredBuildView
}

type scoredBuildView struct {
	Rank                    int
	Tier                    scoring.FitTier
	TierClass               string
	TierLabel               string
	ForkName                string
	HasBrp                  bool
	BrpMissXMm              float64
	BrpMissYMm              float64
	StemLengthMm, SpacersMm float64
	StemAngleDeg            pose.Deg
	GripMissMm              float64
	GripMissXMm             float64
	GripMissYMm             float64
	GripR                   float64
	Score                   float64
	Attributes              []scoring.AttributeScore
	ApplyURL                string // the candidate build, with the submitted targets kept
	ApplyAriaLabel          string
}

// postSetbackView is one setback note: the setback and extension
// FitPostSetback found with the rails held at RailOffsetMm. It is never applied.
type postSetbackView struct {
	RailOffsetMm, SetbackMm, InsertionMm, MissMm float64
	LimitedBy                                    []bounds.InputField
}

// OutcomeText describes the setback fitting outcome.
func (v postSetbackView) OutcomeText() string { return fitOutcomeText(v.LimitedBy) }

func makePostSetbackView(f assembly.PostSetbackFitting) postSetbackView {
	miss, _ := f.BrpMiss()
	return postSetbackView{
		RailOffsetMm: f.Placement.Settings.RailOffsetMm,
		SetbackMm:    f.SetbackMm,
		InsertionMm:  f.Placement.Settings.PostInsertMm,
		MissMm:       miss.Norm(),
		LimitedBy:    f.LimitedBy,
	}
}

type saddleFittingView struct {
	TargetX, TargetY, MissX, MissY, MissMm float64 // miss: target − the submitted build's BRP
	InsertionMm, RailOffsetMm, RailLimitMm float64 // fitted values; ±RailLimitMm range
	PostInsertionWarning                   string
	SaddleRailWarning                      string
	LimitedBy                              []bounds.InputField
	Centered                               postSetbackView  // rails centered
	Reach                                  *postSetbackView // rails held at the fitted offset; nil unless saddle fitting is limited
}

type cockpitFittingView struct {
	TargetX, TargetY, MissX, MissY, MissMm         float64 // entered target; miss: coupled target − the submitted build's HandGrip
	ShiftNote                                      string  // how the target moved with the submitted build's saddle; "" when it did not
	FittedTargetX, FittedTargetY, FittedMissMm     float64 // target coupled to the fitted saddle, and the fitted cockpit's remaining miss from it
	SpacersMm, MaxSpacersMm                        float64 // fitted; range 0..MaxSpacersMm
	StemLengthMm, MinStemLengthMm, MaxStemLengthMm float64
	StemAngleDeg                                   pose.Deg // fixed input the fit used
	LimitedBy                                      []bounds.InputField
}

// OutcomeText describes the saddle fitting outcome as a fact about this build.
func (f saddleFittingView) OutcomeText() string { return fitOutcomeText(f.LimitedBy) }

// OutcomeText describes the cockpit fitting outcome as a fact about this build.
func (f cockpitFittingView) OutcomeText() string { return fitOutcomeText(f.LimitedBy) }

func fitOutcomeText(limits []bounds.InputField) string {
	if len(limits) == 0 {
		return "reached"
	}
	names := make([]string, len(limits))
	for i, f := range limits {
		names[i] = string(f)
	}
	return "limited by " + strings.Join(names, ", ")
}

// buildPartsText names the parts enumerated by build fitting.
func buildPartsText(allForks bool) string {
	if allForks {
		return "fork, stem, and spacer"
	}
	return "stem and spacer"
}

// fitTierPresentation returns the CSS class suffix and label of a fit tier.
func fitTierPresentation(t scoring.FitTier) (class, label string) {
	switch t {
	case scoring.FitsAll:
		return "fits-all", "Fits all"
	case scoring.FitsBRP:
		return "fits-brp", "Fits BRP"
	case scoring.FitsGrip:
		return "fits-grip", "Fits grip"
	case scoring.FitsNeither:
		return "fits-neither", "Fits neither"
	default:
		return "fits-neither", string(t)
	}
}

// fitTierLegend defines the four fit tiers in rank order.
func fitTierLegend() []fitTierLegendItem {
	oval := scoring.DefaultGripOval()
	grip := fmt.Sprintf("HandGrip inside the ±%.0f × ±%.0f mm oval (R ≤ %.1f)", oval.SemiMinorMm, oval.SemiMajorMm, assembly.FitGateGripNormalizedRadius)
	gripOut := fmt.Sprintf("HandGrip outside the oval (R > %.1f)", assembly.FitGateGripNormalizedRadius)
	brp := fmt.Sprintf("saddle BRP within |ΔY| ≤ %.1f mm, |ΔX| ≤ %.1f mm", assembly.FitGateBrpYMm, assembly.FitGateBrpXMm)
	definitions := map[scoring.FitTier]string{
		scoring.FitsAll:     grip + " and " + brp + "; ranked by descending score.",
		scoring.FitsBRP:     "Saddle BRP within |ΔY| ≤ " + fmt.Sprintf("%.1f mm, |ΔX| ≤ %.1f mm", assembly.FitGateBrpYMm, assembly.FitGateBrpXMm) + ", but " + gripOut + "; ranked by closest HandGrip R, then descending score.",
		scoring.FitsGrip:    grip + ", but misses saddle BRP (or BRP target is unset); ranked by descending score.",
		scoring.FitsNeither: gripOut + " and misses saddle BRP (or BRP target is unset); ranked by closest HandGrip R, then descending score.",
	}
	tiers := []scoring.FitTier{scoring.FitsAll, scoring.FitsBRP, scoring.FitsGrip, scoring.FitsNeither}
	legend := make([]fitTierLegendItem, len(tiers))
	for i, t := range tiers {
		class, label := fitTierPresentation(t)
		legend[i] = fitTierLegendItem{Tier: t, Class: class, Label: label, Definition: definitions[t]}
	}
	return legend
}

// buildAttributeHeaders labels the 9 attribute score columns with their weights.
func buildAttributeHeaders(w scoring.ScoreWeights) []buildAttributeHeader {
	weight := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	return []buildAttributeHeader{
		{scoring.AttrHandGrip, "Grip (" + weight(w.HandGrip) + ")"},
		{scoring.AttrSaddleBrpY, "BRP Y (" + weight(w.SaddleBrpY) + ")"},
		{scoring.AttrSaddleBrpX, "BRP X (" + weight(w.SaddleBrpX) + ")"},
		{scoring.AttrStem, "Stem (" + weight(w.Stem) + ")"},
		{scoring.AttrSpacers, "Spacers (" + weight(w.Spacers) + ")"},
		{scoring.AttrSaddleRailOffset, "Rail (" + weight(w.SaddleRailOffset) + ")"},
		{scoring.AttrRcWbRatio, "RC/WB (" + weight(w.RcWbRatio) + ")"},
		{scoring.AttrLeveledBbDrop, "BB drop (" + weight(w.LeveledBbDrop) + ")"},
		{scoring.AttrTrail, "Trail (" + weight(w.Trail) + ")"},
	}
}

func renderBikeTemplate(w http.ResponseWriter, status int, view bikeView) {
	var buf bytes.Buffer
	if err := bikeTemplate.Execute(&buf, view); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

func isFiniteFloat(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func bikeInputField(err error) string {
	var inputErr *bounds.InputError
	if !errors.As(err, &inputErr) {
		return ""
	}
	switch inputErr.Field {
	case bounds.InputForkA2c:
		return "fork_a2c"
	case bounds.InputForkSag:
		return "sag"
	case bounds.InputLowerCup:
		return "cup"
	case bounds.InputFitTargetGrip:
		return "grip_x"
	case bounds.InputStemSpacers:
		return "spacers"
	case bounds.InputStemLength:
		return "stem_length"
	case bounds.InputStemAngle:
		return "stem_angle"
	case bounds.InputSeatpostInsertion:
		return "post_insert"
	case bounds.InputSeatpostSetback:
		return "post"
	case bounds.InputSaddleRailOffset:
		return "rail_offset"
	case bounds.InputSaddleRailPitch:
		return "rail_pitch"
	case bounds.InputFitTargetBRP:
		return "brp_x"
	default:
		return ""
	}
}

func isZeroFormFloat(raw string) bool {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	return err == nil && isFiniteFloat(v) && v == 0
}

func lowerCupLabel(std parts.LowerCupStandard) string {
	switch std {
	case parts.LowerCupEC34, parts.LowerCupEC44:
		return fmt.Sprintf("%s lower cup (mm, > 0)", std)
	case parts.LowerCupZS44, parts.LowerCupZS56, parts.LowerCupIS42, parts.LowerCupIS52:
		return fmt.Sprintf("%s lower cup (mm, ≥ 0)", std)
	case parts.LowerCupBareHeadTube:
		return "No lower cup (bare head tube)"
	default:
		return "Lower Cup (mm)"
	}
}

func lowerCupStandardName(std parts.LowerCupStandard) string {
	switch std {
	case parts.LowerCupEC34, parts.LowerCupEC44, parts.LowerCupZS44, parts.LowerCupZS56, parts.LowerCupIS42, parts.LowerCupIS52:
		return string(std)
	case parts.LowerCupBareHeadTube:
		return "bare head tube"
	default:
		return string(std)
	}
}

func formatFormFloat(v float64) string {
	if v == 0 {
		return "0.0"
	}
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		return s + ".0"
	}
	return s
}

// postInsertionWarning describes how much insertion travel remains toward each
// nearby physical stop. The limit estimates depend on frame and post dimensions.
func postInsertionWarning(insertion bounds.BoundStatus) string {
	const warningMarginMm = 30
	var margins []string
	if marginMm := insertion.Value - insertion.Min; marginMm <= warningMarginMm {
		margins = append(margins, fmt.Sprintf("%.1f mm to minimum insertion", marginMm))
	}
	if marginMm := insertion.Max - insertion.Value; marginMm <= warningMarginMm {
		margins = append(margins, fmt.Sprintf("%.1f mm to maximum insertion", marginMm))
	}
	if len(margins) == 0 {
		return ""
	}
	return "Check seatpost insertion · " + strings.Join(margins, ", ") + " (limits approximate, ±5 mm)"
}

// saddleRailWarning reports the remaining slide toward each nearby stop.
// Positive rail offset moves the saddle rearward, so the maximum is the rearward stop.
func saddleRailWarning(rail bounds.BoundStatus) string {
	const warningMarginMm = 5
	var margins []string
	if rail.AtMin(warningMarginMm) {
		margins = append(margins, fmt.Sprintf("%.1f mm to forward stop", rail.Value-rail.Min))
	}
	if rail.AtMax(warningMarginMm) {
		margins = append(margins, fmt.Sprintf("%.1f mm to rearward stop", rail.Max-rail.Value))
	}
	if len(margins) == 0 {
		return ""
	}
	return "Check saddle rail slide · " + strings.Join(margins, ", ")
}

// buildBikeView renders the placed bike for the parsed query.
func buildBikeView(
	parsed query.Bike,
	bike assembly.Placement,
	basis assembly.FramesetPlacement,
) bikeView {
	diagram := buildBikeDiagram(parsed, bike)
	placed := bike.Frameset

	v := controlsView(parsed, formFromBike(parsed), selectedIDs{
		Frame: parsed.Frame.ID, Size: parsed.Size.Name, Fork: parsed.ForkID, Post: parsed.Post.ID,
	}, "", "")
	v.PageTitle = v.BikeName + " — bikegeo"
	v.HasBuild = true
	v.PostInsertionWarning = postInsertionWarning(bike.Bounds.SeatpostInsertion)
	v.SaddleRailWarning = saddleRailWarning(bike.Bounds.SaddleRailOffset)
	v.DefaultsURL = query.DefaultBike().WithView(string(diagram.View)).URL()
	v.BasisForkURL = parsed.WithView(string(diagram.View)).WithBasisFork().URL()
	if parsed.BrpTarget != nil || parsed.GripTarget != nil {
		v.ClearTargetsURL = parsed.WithoutTargets().URL()
	}
	v.View = diagram.View
	v.ViewLinks = diagram.ViewLinks
	v.DrawScale = diagram.DrawScale
	v.UnitsPerPx = diagram.UnitsPerPx
	v.PostExposedMm = bike.Seatpost.ExposedMm
	v.SaddleName = catalog.DefaultSaddle().Name
	v.HandlebarName = parsed.Bar.Name
	v.LowerCupMm = bike.Settings.LowerCupMm
	v.SagPct = bike.Settings.SagPct
	v.EffectiveA2cMm = placed.EffectiveA2cMm
	v.PitchDeg = placed.PitchDeg()
	v.LeveledHtaDeg = placed.LeveledHeadTubeAngleDeg()
	v.LeveledStaDeg = placed.LeveledSeatTubeAngleDeg()
	v.LeveledReachMm = placed.LeveledReachMm()
	v.LeveledStackMm = placed.LeveledStackMm()
	v.EttMm = placed.EttMm()
	v.WheelbaseMm = placed.WheelbaseMm()
	v.BbDropLeveledMm = placed.LeveledBbDropMm()
	v.TrailMm = placed.TrailMm()
	v.RearCenterMm = placed.RearCenterMm()
	v.RcWbRatioPct = placed.RcWbRatioPct()
	v.SeatAxisToPostTopMm = bike.SeatAxisToPostTopMm()
	v.SaddleHeightMm = bike.SaddleHeightMm()
	v.BrpToGripDistMm = bike.BrpToGripDistMm()
	v.SitBonesToGripRiseMm = bike.SitBonesToGripRiseMm()
	v.BasisHtaDeg = basis.LeveledHeadTubeAngleDeg()
	v.BasisWheelbaseMm = basis.WheelbaseMm()
	v.DeltaPitchDeg = placed.PitchDeltaDeg(basis)
	v.WheelRadiusMm = placed.WheelRadiusMm
	v.WheelLabel = catalog.WheelLabel
	v.RearAxleSVG = diagram.RearAxleSVG
	v.FrontAxleSVG = diagram.FrontAxleSVG
	v.GroundY1 = diagram.GroundY1
	v.GroundY2 = diagram.GroundY2
	v.GroundX1 = diagram.GroundX1
	v.GroundX2 = diagram.GroundX2
	v.ViewBox = diagram.ViewBox
	v.Rects = diagram.Rects
	v.Segments = diagram.Segments
	v.Landmarks = diagram.Landmarks
	v.FitTargets = diagram.FitTargets
	return v
}
