package diagram

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

type xmlNode struct {
	Name     xml.Name
	Attrs    map[string]string
	Text     strings.Builder
	Children []*xmlNode
}

func parseSVG(t *testing.T, raw string) *xmlNode {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(raw))
	var stack []*xmlNode
	var root *xmlNode
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("parse SVG XML: %v\n%s", err, raw)
		}
		switch tok := tok.(type) {
		case xml.StartElement:
			attrs := make(map[string]string, len(tok.Attr))
			for _, a := range tok.Attr {
				attrs[a.Name.Local] = a.Value
			}
			node := &xmlNode{Name: tok.Name, Attrs: attrs}
			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				parent.Children = append(parent.Children, node)
			} else {
				root = node
			}
			stack = append(stack, node)
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].Text.Write(tok)
			}
		case xml.EndElement:
			if len(stack) == 0 {
				t.Fatalf("unexpected closing tag </%s>", tok.Name.Local)
			}
			stack = stack[:len(stack)-1]
		}
	}
	if root == nil {
		t.Fatal("empty SVG document")
	}
	if len(stack) != 0 {
		t.Fatalf("unclosed XML elements remaining: %d", len(stack))
	}
	return root
}

func (n *xmlNode) attr(name string) (string, bool) {
	v, ok := n.Attrs[name]
	return v, ok
}

func (n *xmlNode) hasClass(cls string) bool {
	raw, ok := n.Attrs["class"]
	if !ok {
		return false
	}
	return slices.Contains(strings.Fields(raw), cls)
}

func (n *xmlNode) textContent() string {
	return strings.TrimSpace(n.Text.String())
}

func (n *xmlNode) findAll(pred func(*xmlNode) bool) []*xmlNode {
	var out []*xmlNode
	var walk func(*xmlNode)
	walk = func(cur *xmlNode) {
		if pred(cur) {
			out = append(out, cur)
		}
		for _, ch := range cur.Children {
			walk(ch)
		}
	}
	walk(n)
	return out
}

func (n *xmlNode) findOne(t *testing.T, desc string, pred func(*xmlNode) bool) *xmlNode {
	t.Helper()
	matches := n.findAll(pred)
	if len(matches) != 1 {
		t.Fatalf("%s: got %d matches, want 1", desc, len(matches))
	}
	return matches[0]
}

func byTag(tag string) func(*xmlNode) bool {
	return func(n *xmlNode) bool { return n.Name.Local == tag }
}

func byAttr(key, val string) func(*xmlNode) bool {
	return func(n *xmlNode) bool {
		v, ok := n.Attrs[key]
		return ok && v == val
	}
}

func byTagAndAttr(tag, key, val string) func(*xmlNode) bool {
	return func(n *xmlNode) bool {
		v, ok := n.Attrs[key]
		return n.Name.Local == tag && ok && v == val
	}
}

func byClass(cls string) func(*xmlNode) bool {
	return func(n *xmlNode) bool { return n.hasClass(cls) }
}

func renderBikeSVG(t *testing.T, q query.Bike, view View) (string, *xmlNode) {
	t.Helper()
	resolved := querytest.MustResolveBike(t, q)
	res, err := resolved.Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	var buf bytes.Buffer
	if err := Render(&buf, resolved, res, view); err != nil {
		t.Fatalf("Render(%s): %v", view, err)
	}
	raw := buf.String()
	return raw, parseSVG(t, raw)
}

func parseFloatAttr(t *testing.T, node *xmlNode, attr string) float64 {
	t.Helper()
	raw, ok := node.attr(attr)
	if !ok {
		t.Fatalf("<%s> missing attribute %q", node.Name.Local, attr)
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		t.Fatalf("<%s> attribute %s=%q: %v", node.Name.Local, attr, raw, err)
	}
	return v
}

func parseViewBoxAttr(t *testing.T, svg *xmlNode) svgViewBox {
	t.Helper()
	raw, ok := svg.attr("viewBox")
	if !ok {
		t.Fatal("<svg> missing viewBox")
	}
	fields := strings.Fields(raw)
	if len(fields) != 4 {
		t.Fatalf("viewBox %q: want 4 numbers", raw)
	}
	var nums [4]float64
	for i, f := range fields {
		v, err := strconv.ParseFloat(f, 64)
		if err != nil {
			t.Fatalf("viewBox %q: %v", raw, err)
		}
		nums[i] = v
	}
	return svgViewBox{X: nums[0], Y: nums[1], W: nums[2], H: nums[3]}
}

func (b svgViewBox) contains(p svgPoint) bool {
	return p.X >= b.X && p.X <= b.X+b.W && p.Y >= b.Y && p.Y <= b.Y+b.H
}

func unitsPerPx(t *testing.T, svg *xmlNode) float64 {
	t.Helper()
	style, _ := svg.attr("style")
	const key = "--units-per-px:"
	_, after, ok := strings.Cut(style, key)
	if !ok {
		t.Fatalf("<svg> style %q has no %s", style, key)
	}
	raw := strings.TrimSpace(strings.TrimSuffix(strings.Fields(after)[0], ";"))
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		t.Fatalf("--units-per-px %q: %v", raw, err)
	}
	return v
}

func landmarkCentre(t *testing.T, svg *xmlNode, name string) svgPoint {
	t.Helper()
	g := svg.findOne(t, fmt.Sprintf("[data-landmark=%q]", name), byAttr("data-landmark", name))
	circle := g.findOne(t, fmt.Sprintf("[data-landmark=%q] circle", name), byTag("circle"))
	return svgPoint{X: parseFloatAttr(t, circle, "cx"), Y: parseFloatAttr(t, circle, "cy")}
}

func renderedRectCorners(t *testing.T, rect *xmlNode) []svgPoint {
	t.Helper()
	x := parseFloatAttr(t, rect, "x")
	y := parseFloatAttr(t, rect, "y")
	w := parseFloatAttr(t, rect, "width")
	h := parseFloatAttr(t, rect, "height")
	transform, _ := rect.attr("transform")
	var tx, ty, deg float64
	if _, err := fmt.Sscanf(transform, "translate(%g %g) rotate(%g)", &tx, &ty, &deg); err != nil {
		t.Fatalf("parse transform %q: %v", transform, err)
	}
	sin, cos := math.Sincos(deg * math.Pi / 180)
	var pts []svgPoint
	for _, lx := range []float64{x, x + w} {
		for _, ly := range []float64{y, y + h} {
			pts = append(pts, svgPoint{X: tx + lx*cos - ly*sin, Y: ty + lx*sin + ly*cos})
		}
	}
	return pts
}

func bikeWith(edit func(q *query.Bike)) query.Bike {
	q := query.StartBike()
	q.Settings.SagPct = map[string]float64{}
	edit(&q)
	return q
}

func bikeOf(frame, size, fork string) query.Bike {
	return bikeWith(func(q *query.Bike) {
		q.Frame, q.Size, q.Build.Fork = frame, size, fork
	})
}

func dynPt(x, y float64) pose.Point {
	return bounds.UnsafeDynamicPoint(x, y)
}

func targetPoint(p pose.Point) query.TargetPoint {
	return query.TargetPoint{XMm: p.X(), YMm: p.Y()}
}

func mustPlace(t *testing.T, b query.ResolvedBike) assembly.Placement {
	t.Helper()
	build, err := b.Assemble()
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	return build.Place(bounds.Dynamic)
}

func near(got, want, tolerance float64) bool {
	return math.Abs(got-want) <= tolerance
}

func assertNear(t *testing.T, name string, got, want, tolerance float64) {
	t.Helper()
	if !near(got, want, tolerance) {
		t.Errorf("%s = %.9f, want %.9f (tolerance %g)", name, got, want, tolerance)
	}
}

func standardOval() fit.GripOval {
	oval, err := fit.NewGripOval(10, 20, 60)
	if err != nil {
		panic(err)
	}
	return oval
}

func TestViewsAndParseView(t *testing.T) {
	if got, want := Views(), []View{ViewBike, ViewSeat, ViewStem}; !slices.Equal(got, want) {
		t.Errorf("Views() = %v, want %v", got, want)
	}
	for _, want := range Views() {
		got, err := ParseView(string(want))
		if err != nil || got != want {
			t.Errorf("ParseView(%q) = (%q, %v), want (%q, nil)", want, got, err, want)
		}
	}
	for _, bad := range []string{"", "zoom", "BIKE", "whole"} {
		if got, err := ParseView(bad); err == nil || !strings.Contains(err.Error(), "unknown diagram view") {
			t.Errorf("ParseView(%q) = (%q, %v), want error containing \"unknown diagram view\"", bad, got, err)
		}
	}
	resolved := querytest.MustResolveBike(t, query.StartBike())
	res, err := resolved.Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	var buf bytes.Buffer
	if err := Render(&buf, resolved, res, View("zoom")); err == nil || !strings.Contains(err.Error(), "unknown view") {
		t.Errorf("Render(unknown view) err = %v, want unknown view error", err)
	}
}

func TestStandaloneSVGStructureAndStyle(t *testing.T) {
	for _, view := range Views() {
		t.Run(string(view), func(t *testing.T) {
			raw, svg := renderBikeSVG(t, query.StartBike(), view)
			if strings.Contains(raw, "ZgotmplZ") {
				t.Fatalf("rendered SVG contains template sentinel ZgotmplZ:\n%s", raw)
			}
			if svg.Name.Space != "http://www.w3.org/2000/svg" || svg.Name.Local != "svg" {
				t.Errorf("root element = %+v, want SVG root in http://www.w3.org/2000/svg", svg.Name)
			}
			if !svg.hasClass("diagram") {
				t.Errorf("root <svg> missing class=\"diagram\"")
			}
			if got, _ := svg.attr("role"); got != "img" {
				t.Errorf("role = %q, want img", got)
			}
			if got, _ := svg.attr("aria-label"); got != "Leveled bike geometry, "+view.Description() {
				t.Errorf("aria-label = %q", got)
			}
			if got, _ := svg.attr("data-diagram-view"); got != string(view) {
				t.Errorf("data-diagram-view = %q, want %q", got, view)
			}

			styleNode := svg.findOne(t, "<style>", byTag("style"))
			css := styleNode.textContent()
			for _, wantRule := range []string{
				"svg.diagram {",
				"svg.diagram .landmarks text",
				"svg.diagram .label-leader",
				`svg.diagram [data-landmark-detail="true"] circle`,
				`svg.diagram .target-label[data-target-status="pass"]`,
				`svg.diagram .target-label[data-target-status="fail"]`,
				`svg.diagram [data-target-status="pass"] [data-target-zone]`,
				`svg.diagram [data-target-status="fail"] [data-target-zone]`,
				`svg.diagram [data-target-status="pass"] [data-target-miss]`,
				`svg.diagram [data-target-status="fail"] [data-target-miss]`,
				"svg.diagram .axis-label",
				"var(--units-per-px, 1)",
			} {
				if !strings.Contains(css, wantRule) {
					t.Errorf("<style> missing %q", wantRule)
				}
			}
			stripped := strings.ReplaceAll(css, "var(--units-per-px, 1)", "")
			if strings.Contains(stripped, "var(--") {
				t.Errorf("<style> contains unresolved CSS custom property:\n%s", stripped)
			}
			if scripts := svg.findAll(byTag("script")); len(scripts) != 0 {
				t.Errorf("found %d <script> elements, want 0", len(scripts))
			}
			for _, el := range svg.findAll(func(n *xmlNode) bool {
				_, hasStyle := n.attr("style")
				return n != svg && hasStyle
			}) {
				t.Errorf("unexpected inline style attribute on <%s>", el.Name.Local)
			}
		})
	}
}

func TestDiagramTargetsPassFailZonesAndMissVectors(t *testing.T) {
	for _, view := range Views() {
		t.Run("default_"+string(view), func(t *testing.T) {
			raw, svg := renderBikeSVG(t, query.StartBike(), view)
			if strings.Contains(raw, "ZgotmplZ") {
				t.Fatalf("rendered SVG contains template sentinel ZgotmplZ:\n%s", raw)
			}
			svg.findOne(t, ".fit-targets", byClass("fit-targets"))

			brpGroup := svg.findOne(t, `[data-target="brp"]`, byAttr("data-target", "brp"))
			if status, _ := brpGroup.attr("data-target-status"); status != "fail" {
				t.Errorf("default brp data-target-status = %q, want fail", status)
			}
			if zones := brpGroup.findAll(byAttr("data-target-zone", "brp")); len(zones) != 0 {
				t.Errorf("expected no tolerance zone around exact BRP target, got %d", len(zones))
			}
			brpGroup.findOne(t, `line[data-target-miss="brp"]`, byTagAndAttr("line", "data-target-miss", "brp"))
			brpMarker := brpGroup.findOne(t, `[data-target-marker="brp"]`, byAttr("data-target-marker", "brp"))
			if title := brpMarker.findOne(t, "brp title", byTag("title")).textContent(); !strings.Contains(title, "Target BRP") || !strings.Contains(title, "fail") {
				t.Errorf("brp marker title = %q, want Target BRP and fail", title)
			}
			if _, hasDash := brpMarker.findOne(t, "brp marker circle", byTag("circle")).attr("stroke-dasharray"); !hasDash {
				t.Errorf("failing brp marker ring should have stroke-dasharray")
			}

			gripGroup := svg.findOne(t, `[data-target="grip"]`, byAttr("data-target", "grip"))
			if status, _ := gripGroup.attr("data-target-status"); status != "fail" {
				t.Errorf("default grip data-target-status = %q, want fail", status)
			}
			gripZone := gripGroup.findOne(t, `ellipse[data-target-zone="grip"]`, byTagAndAttr("ellipse", "data-target-zone", "grip"))
			if rx, _ := gripZone.attr("rx"); rx != "20.00" {
				t.Errorf("grip zone rx = %q, want 20.00", rx)
			}
			if ry, _ := gripZone.attr("ry"); ry != "10.00" {
				t.Errorf("grip zone ry = %q, want 10.00", ry)
			}
			if tr, _ := gripZone.attr("transform"); !strings.Contains(tr, "rotate(-60.00)") {
				t.Errorf("grip zone transform = %q, want rotate(-60.00)", tr)
			}
			gripGroup.findOne(t, `line[data-target-miss="grip"]`, byTagAndAttr("line", "data-target-miss", "grip"))
			gripMarker := gripGroup.findOne(t, `[data-target-marker="grip"]`, byAttr("data-target-marker", "grip"))
			if title := gripMarker.findOne(t, "grip title", byTag("title")).textContent(); !strings.Contains(title, "Target HandGrip") || !strings.Contains(title, "fail") {
				t.Errorf("grip marker title = %q, want Target HandGrip and fail", title)
			}
		})
	}

	// Applying the top candidate build on a bike with reachable targets reaches both gates -> pass status and omitted miss lines.
	targetSetup := mustPlace(t, querytest.MustResolveBike(t, reachableSetup()))
	wantBrp := targetSetup.Saddle.BRP.Origin()
	wantGrip := targetSetup.Handlebar.HandGrip.Origin()
	reachable := query.StartBike()
	reachable.Target.BRP = document.Some(targetPoint(wantBrp))
	reachable.Target.Grip = document.Some(targetPoint(wantGrip))

	resolvedUnfitted := querytest.MustResolveBike(t, reachable)
	unfittedRes, err := resolvedUnfitted.Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate(unfitted): %v", err)
	}
	_, unfittedSVG := renderBikeSVG(t, reachable, ViewBike)
	if unfittedRes.Builds == nil || len(unfittedRes.Builds.Builds) == 0 {
		t.Fatal("expected ranked builds")
	}
	fittedQuery, err := resolvedUnfitted.WithRankedPlacement(unfittedRes.Builds.Builds[0].Build)
	if err != nil {
		t.Fatalf("WithRankedPlacement: %v", err)
	}
	_, fittedSVG := renderBikeSVG(t, fittedQuery, ViewBike)

	for _, kind := range []string{"brp", "grip"} {
		grp := fittedSVG.findOne(t, fmt.Sprintf(`[data-target=%q]`, kind), byAttr("data-target", kind))
		if status, _ := grp.attr("data-target-status"); status != "pass" {
			t.Errorf("fitted %s data-target-status = %q, want pass", kind, status)
		}
		marker := grp.findOne(t, fmt.Sprintf(`[data-target-marker=%q]`, kind), byAttr("data-target-marker", kind))
		if _, hasDash := marker.findOne(t, "circle", byTag("circle")).attr("stroke-dasharray"); hasDash {
			t.Errorf("passing %s marker ring should be solid (no stroke-dasharray)", kind)
		}
		if kind == "grip" {
			passDash, _ := grp.findOne(t, `[data-target-zone="grip"]`, byAttr("data-target-zone", "grip")).attr("stroke-dasharray")
			failDash, _ := unfittedSVG.findOne(t, `[data-target-zone="grip"]`, byAttr("data-target-zone", "grip")).attr("stroke-dasharray")
			if passDash == failDash {
				t.Errorf("%s pass and fail zone stroke-dasharray are identical (%q)", kind, passDash)
			}
		} else if zones := grp.findAll(func(n *xmlNode) bool { _, ok := n.attr("data-target-zone"); return ok }); len(zones) != 0 {
			t.Errorf("fitted %s unexpectedly rendered a target zone", kind)
		}
		if misses := fittedSVG.findAll(byAttr("data-target-miss", kind)); len(misses) != 0 {
			t.Errorf("fitted reachable %s should omit coincident miss line", kind)
		}
	}
}

func reachableSetup() query.Bike {
	return bikeWith(func(q *query.Bike) {
		q.Build.PostInsertMm = document.Some(200.0)
		q.Build.RailOffsetMm = document.Some(5.0)
		q.Build.Stem = "generic-80--6"
		q.Build.SpacersMm = 20
	})
}

func TestDiagramPartialAndClearedTargets(t *testing.T) {
	grip := query.StartBike().Target.Grip
	_, onlyGrip := renderBikeSVG(t, bikeWith(func(q *query.Bike) {
		q.Target = query.BikeTarget{Grip: grip, Hands: document.Some(query.HandsFixed)}
	}), ViewBike)
	onlyGrip.findOne(t, ".fit-targets", byClass("fit-targets"))
	if n := len(onlyGrip.findAll(byAttr("data-target", "brp"))); n != 0 {
		t.Errorf("a query with only a grip target must omit [data-target='brp'], got %d", n)
	}
	onlyGrip.findOne(t, `[data-target="grip"]`, byAttr("data-target", "grip"))

	brp := query.StartBike().Target.BRP
	_, onlyBrp := renderBikeSVG(t, bikeWith(func(q *query.Bike) {
		q.Target = query.BikeTarget{BRP: brp}
	}), ViewBike)
	onlyBrp.findOne(t, `[data-target="brp"]`, byAttr("data-target", "brp"))
	if n := len(onlyBrp.findAll(byAttr("data-target", "grip"))); n != 0 {
		t.Errorf("a query with only a BRP target must omit [data-target='grip'], got %d", n)
	}

	_, none := renderBikeSVG(t, bikeWith(func(q *query.Bike) { q.Target = query.BikeTarget{} }), ViewBike)
	if n := len(none.findAll(byClass("fit-targets"))); n != 0 {
		t.Errorf("a query with no targets must omit .fit-targets, got %d", n)
	}
}

func TestDiagramTargetAwareFraming(t *testing.T) {
	def := querytest.MustResolveBike(t, query.StartBike())
	oval := standardOval()

	_, seatSVG := renderBikeSVG(t, query.StartBike(), ViewSeat)
	seatBox := parseViewBoxAttr(t, seatSVG)
	for _, c := range brpTargetFramingPts(*def.BrpTarget) {
		if !seatBox.contains(c) {
			t.Errorf("seat viewBox %+v does not contain Target BRP %+v", seatBox, c)
		}
	}

	_, stemSVG := renderBikeSVG(t, query.StartBike(), ViewStem)
	stemBox := parseViewBoxAttr(t, stemSVG)
	result, err := def.Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	gripTarget, ok := result.Fit.GripTarget()
	if !ok {
		t.Fatal("default bike has no grip target")
	}
	ovalPose := pose.NewPose(gripTarget, oval.MajorAxisHeadingDeg())
	for _, along := range []float64{-oval.SemiMajorMm(), oval.SemiMajorMm()} {
		for _, across := range []float64{-oval.SemiMinorMm(), oval.SemiMinorMm()} {
			c := toSVG(ovalPose.Advance(along).Turn(90).Advance(across).Origin())
			if !stemBox.contains(c) {
				t.Errorf("stem viewBox %+v does not contain Grip oval corner %+v", stemBox, c)
			}
		}
	}

	// Extreme off-bike target expands wholeBox and stays bounded in close-ups without inversion.
	for _, view := range Views() {
		extreme := bikeWith(func(q *query.Bike) {
			q.Target.BRP = document.Some(query.TargetPoint{XMm: -650, YMm: 1200})
			q.Target.Grip = document.Some(query.TargetPoint{XMm: 950, YMm: 1150})
		})
		_, svg := renderBikeSVG(t, extreme, view)
		box := parseViewBoxAttr(t, svg)
		if !(box.W > 0 && box.H > 0) || math.IsNaN(box.X) || math.IsNaN(box.Y) {
			t.Fatalf("%s extreme viewBox invalid: %+v", view, box)
		}
		if view == ViewBike || view == ViewSeat {
			for _, c := range brpTargetFramingPts(dynPt(-650, 1200)) {
				if !box.contains(c) {
					t.Errorf("%s extreme viewBox %+v does not contain BRP corner %+v", view, box, c)
				}
			}
		}
		if view == ViewBike || view == ViewStem {
			for _, c := range gripTargetFramingPts(dynPt(950, 1150), oval) {
				if !box.contains(c) {
					t.Errorf("%s extreme viewBox %+v does not contain Grip corner %+v", view, box, c)
				}
			}
		}
	}

	// Verify miss line endpoints match placed landmark to target marker center.
	_, bikeSVG := renderBikeSVG(t, query.StartBike(), ViewBike)
	brpPlaced := landmarkCentre(t, bikeSVG, "BRP")
	brpMiss := bikeSVG.findOne(t, `line[data-target-miss="brp"]`, byTagAndAttr("line", "data-target-miss", "brp"))
	if x1 := parseFloatAttr(t, brpMiss, "x1"); !near(x1, brpPlaced.X, 0.02) {
		t.Errorf("brp miss x1 = %v, want %v", x1, brpPlaced.X)
	}
	if y1 := parseFloatAttr(t, brpMiss, "y1"); !near(y1, brpPlaced.Y, 0.02) {
		t.Errorf("brp miss y1 = %v, want %v", y1, brpPlaced.Y)
	}
	wantBrp := toSVG(*def.BrpTarget)
	if x2 := parseFloatAttr(t, brpMiss, "x2"); !near(x2, wantBrp.X, 0.02) {
		t.Errorf("brp miss x2 = %v, want %v", x2, wantBrp.X)
	}
	if y2 := parseFloatAttr(t, brpMiss, "y2"); !near(y2, wantBrp.Y, 0.02) {
		t.Errorf("brp miss y2 = %v, want %v", y2, wantBrp.Y)
	}
}

func TestDiagramPackageUsesNoRawTrig(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	fset := token.NewFileSet()
	banned := map[string]bool{"Sin": true, "Cos": true, "Tan": true, "Atan": true, "Atan2": true, "Asin": true, "Acos": true, "Sincos": true}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Clean(name), nil, 0)
		if err != nil {
			t.Fatalf("ParseFile(%s): %v", name, err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			ident, ok := sel.X.(*ast.Ident)
			if ok && ident.Name == "math" && banned[sel.Sel.Name] {
				t.Errorf("%s:%d calls raw trig math.%s (use internal/pose)", name, fset.Position(sel.Pos()).Line, sel.Sel.Name)
			}
			return true
		})
	}
}

func TestDiagramLabelCurationAndDOMInvariants(t *testing.T) {
	allLandmarks := []string{
		"RearAxle", "RearContact", "BB", "SeatTubeTop",
		"RailPivot", "RailCenter", "BRP", "SitBones",
		"HeadTubeTop", "CoverTop", "SpacerTop", "SteererClamp",
		"BarClamp", "HandGrip", "HeadTubeBottom", "LowerCupBottom",
		"FrontAxle", "FrontContact",
	}

	seatBRPOnly := bikeWith(func(q *query.Bike) { q.Target.BRP = document.Some(query.TargetPoint{XMm: -219, YMm: 450}) })
	cases := []struct {
		name          string
		query         query.Bike
		view          View
		wantLandmarks []string
		wantTargets   []string
	}{
		{
			name:  "bike",
			query: query.StartBike(),
			view:  ViewBike,
			wantLandmarks: []string{
				"RearAxle", "RearContact", "BB", "SeatTubeTop",
				"BRP", "SitBones", "HeadTubeTop", "HandGrip",
				"FrontAxle", "FrontContact",
			},
			wantTargets: []string{"Target BRP", "Target Grip"},
		},
		{
			name:          "seat",
			query:         query.StartBike(),
			view:          ViewSeat,
			wantLandmarks: []string{"RailPivot", "RailCenter", "BRP", "SitBones"},
			wantTargets:   []string{"Target BRP"},
		},
		{
			name:          "stem",
			query:         query.StartBike(),
			view:          ViewStem,
			wantLandmarks: []string{"HeadTubeTop", "CoverTop", "SpacerTop", "SteererClamp", "BarClamp", "HandGrip"},
			wantTargets:   []string{"Target Grip"},
		},
		{
			name:          "seat_brp_target",
			query:         seatBRPOnly,
			view:          ViewSeat,
			wantLandmarks: []string{"SeatTubeTop", "RailPivot", "RailCenter", "BRP", "SitBones"},
			wantTargets:   []string{"Target BRP"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, svg := renderBikeSVG(t, tc.query, tc.view)
			landmarksLayer := svg.findOne(t, ".landmarks", byClass("landmarks"))
			if n := len(landmarksLayer.findAll(func(n *xmlNode) bool { _, ok := n.attr("data-landmark"); return ok })); n != len(allLandmarks) {
				t.Fatalf("landmark count = %d, want %d", n, len(allLandmarks))
			}
			var gotLandmarks []string
			for _, name := range allLandmarks {
				g := landmarksLayer.findOne(t, fmt.Sprintf("[data-landmark=%q]", name), byAttr("data-landmark", name))
				g.findOne(t, name+" circle", byTag("circle"))
				if title := g.findOne(t, name+" title", byTag("title")).textContent(); title != name {
					t.Errorf("%s <title> = %q, want %q", name, title, name)
				}
				if texts := g.findAll(byTag("text")); len(texts) == 1 {
					gotLandmarks = append(gotLandmarks, texts[0].textContent())
				} else if len(texts) > 1 {
					t.Errorf("%s has %d <text> nodes", name, len(texts))
				}
			}
			if !slices.Equal(gotLandmarks, tc.wantLandmarks) {
				t.Errorf("visible landmark labels = %v, want %v", gotLandmarks, tc.wantLandmarks)
			}

			var gotTargets []string
			for _, tl := range svg.findAll(byClass("target-labels")) {
				for _, el := range tl.findAll(byTag("text")) {
					gotTargets = append(gotTargets, el.textContent())
				}
			}
			if !slices.Equal(gotTargets, tc.wantTargets) {
				t.Errorf("visible target labels = %v, want %v", gotTargets, tc.wantTargets)
			}

			for _, el := range svg.findAll(byTag("text")) {
				if fs, ok := el.attr("font-size"); ok {
					t.Errorf("text %q has font-size=%q; must use CSS rem", el.textContent(), fs)
				}
			}
		})
	}

	// In view=bike, detail dots render smaller (r="3") and subdued.
	_, bikeSVG := renderBikeSVG(t, query.StartBike(), ViewBike)
	for _, detail := range []string{"RailPivot", "RailCenter", "CoverTop", "SpacerTop", "SteererClamp", "BarClamp", "HeadTubeBottom", "LowerCupBottom"} {
		g := bikeSVG.findOne(t, fmt.Sprintf("[data-landmark=%q]", detail), byAttr("data-landmark", detail))
		if d, _ := g.attr("data-landmark-detail"); d != "true" {
			t.Errorf("bike view %s data-landmark-detail = %q, want true", detail, d)
		}
		if r, _ := g.findOne(t, detail+" circle", byTag("circle")).attr("r"); r != "3" {
			t.Errorf("bike view detail %s circle r = %q, want 3", detail, r)
		}
	}
}

func TestDiagramZeroLabelCollisionsAndViewBoxContainment(t *testing.T) {
	targetSetup := mustPlace(t, querytest.MustResolveBike(t, reachableSetup()))
	wantBrp := targetSetup.Saddle.BRP.Origin()
	wantGrip := targetSetup.Handlebar.HandGrip.Origin()
	fitted := reachableSetup()
	fitted.Target.BRP = document.Some(targetPoint(wantBrp))
	fitted.Target.Grip = document.Some(targetPoint(wantGrip))

	builds := []struct {
		name  string
		query query.Bike
	}{
		{"default", query.StartBike()},
		{"cleared_targets", bikeWith(func(q *query.Bike) { q.Target = query.BikeTarget{} })},
		{"fitted_coincident", fitted},
		{"spacers_zero", bikeWith(func(q *query.Bike) { q.Build.SpacersMm = 0 })},
		{"rail_offset_zero", bikeWith(func(q *query.Bike) { q.Build.RailOffsetMm = document.Some(0.0) })},
		{"swept_bar_short_stem", bikeWith(func(q *query.Bike) {
			q.Build.Stem = "generic-40--6"
			q.Build.SpacersMm = 0
		})},
		{"xs_frame", bikeOf("otso-fenrir-stainless", "XS", query.StartBike().Build.Fork)},
		{"xl_frame", bikeOf("otso-fenrir-stainless", "XL", query.StartBike().Build.Fork)},
	}

	for _, b := range builds {
		for _, view := range Views() {
			t.Run(b.name+"/"+string(view), func(t *testing.T) {
				_, svg := renderBikeSVG(t, b.query, view)
				vb := parseViewBoxAttr(t, svg)
				upp := unitsPerPx(t, svg)
				viewW := vb.W / upp
				viewH := vb.H / upp

				type placedLabel struct {
					name   string
					box    screenBox
					ptPxX  float64
					ptPxY  float64
					leader []*xmlNode
				}
				var placed []placedLabel

				recordLabel := func(name string, ptSVG svgPoint, textNode *xmlNode, leaders []*xmlNode) {
					lx := parseFloatAttr(t, textNode, "x")
					ly := parseFloatAttr(t, textNode, "y")
					anchor, _ := textNode.attr("text-anchor")
					ax := (lx - vb.X) / upp
					ay := (ly - vb.Y) / upp
					box := boxForLabelAnchor(ax, ay, labelBoxWidthPx(name), labelBoxHeightPx, anchor)

					// Every visible label box must stay inside viewBox.
					if box.minX < -0.5 || box.maxX > viewW+0.5 || box.minY < -0.5 || box.maxY > viewH+0.5 {
						t.Errorf("label %q box %+v escapes viewBox [0..%.1f, 0..%.1f]", name, box, viewW, viewH)
					}

					ptPxX := (ptSVG.X - vb.X) / upp
					ptPxY := (ptSVG.Y - vb.Y) / upp
					nx, ny := box.nearestPoint(ptPxX, ptPxY)
					dist := screenMint.Vector(nx-ptPxX, ny-ptPxY).Norm()
					if dist > labelLeaderMinDistPx {
						if len(leaders) != 1 {
							t.Errorf("displaced label %q (dist=%.1f px) missing .label-leader", name, dist)
						} else {
							x1 := parseFloatAttr(t, leaders[0], "x1")
							y1 := parseFloatAttr(t, leaders[0], "y1")
							if !near(x1, ptSVG.X, 0.05) || !near(y1, ptSVG.Y, 0.05) {
								t.Errorf("leader %q start (%.2f, %.2f) != point (%.2f, %.2f)", name, x1, y1, ptSVG.X, ptSVG.Y)
							}
						}
					} else if len(leaders) != 0 {
						t.Errorf("undisplaced label %q (dist=%.1f px) emitted unexpected .label-leader", name, dist)
					}

					placed = append(placed, placedLabel{name: name, box: box, ptPxX: ptPxX, ptPxY: ptPxY, leader: leaders})
				}

				for _, g := range svg.findOne(t, ".landmarks", byClass("landmarks")).Children {
					texts := g.findAll(byTag("text"))
					if len(texts) == 0 {
						continue
					}
					name, _ := g.attr("data-landmark")
					ptSVG := landmarkCentre(t, svg, name)
					recordLabel(name, ptSVG, texts[0], g.findAll(byTagAndAttr("line", "class", "label-leader")))
				}

				for _, tl := range svg.findAll(byClass("target-labels")) {
					for _, g := range tl.Children {
						texts := g.findAll(byTag("text"))
						if len(texts) == 0 {
							continue
						}
						kind, _ := g.attr("data-target-label-group")
						marker := svg.findOne(t, fmt.Sprintf("[data-target-marker=%q]", kind), byAttr("data-target-marker", kind))
						tr, _ := marker.attr("transform")
						var tx, ty float64
						if _, err := fmt.Sscanf(tr, "translate(%g %g)", &tx, &ty); err != nil {
							t.Fatalf("parse target transform %q: %v", tr, err)
						}
						recordLabel(texts[0].textContent(), svgPoint{X: tx, Y: ty}, texts[0], g.findAll(byTagAndAttr("line", "class", "label-leader")))
					}
				}

				if len(placed) == 0 {
					t.Fatalf("expected at least 1 visible label")
				}
				for i := 0; i < len(placed); i++ {
					for j := i + 1; j < len(placed); j++ {
						if placed[i].box.intersects(placed[j].box, 0) {
							t.Errorf("labels %q %+v and %q %+v intersect", placed[i].name, placed[i].box, placed[j].name, placed[j].box)
						}
					}
				}
			})
		}
	}
}

func TestProjectPlacedNodesIsolatedRailClampAndSaddleAtNonZeroPitch(t *testing.T) {
	saddle, err := parts.NewSaddle(parts.SaddleDimensions{
		RailCenterToBrpMm:      32,
		RailCenterToSitBonesMm: -35,
		RailToBrpHeightMm:      45,
		SitBonesElevationMm:    5,
		RailLengthMm:           60,
		NoseXMm:                150,
		TailXMm:                -130,
	})
	if err != nil {
		t.Fatalf("NewSaddle: %v", err)
	}
	entry, ok := catalog.FrameByID("otso-fenrir-stainless-rear")
	if !ok {
		t.Fatal("missing otso-fenrir-stainless-rear")
	}
	size, ok := entry.Size("L")
	if !ok {
		t.Fatal("missing size L")
	}
	frame, err := entry.InstalledFrame(size)
	if err != nil {
		t.Fatalf("InstalledFrame: %v", err)
	}
	post, err := parts.NewRigidPost(400, 100, 365, 15, 30)
	if err != nil {
		t.Fatalf("NewRigidPost: %v", err)
	}
	seatpostDoF, err := parts.MateSeatpost(frame.SeatTube(), post)
	if err != nil {
		t.Fatalf("MateSeatpost: %v", err)
	}
	clampedPost, err := seatpostDoF.Clamp(150)
	if err != nil {
		t.Fatalf("Clamp seatpost: %v", err)
	}
	cradleInWorld := clampedPost.PlaceInWorld(frame.PlaceAtBB(bounds.DynamicWorld, 0)).CradleInWorld
	const (
		clampLengthMm          = 30.0
		railOffsetMm           = 10.0
		worldPitchDeg pose.Deg = 5.0
	)
	clampDoF, err := parts.OpenRailClamp(parts.RailClampPort{
		CradleInParent: cradleInWorld,
		ClampLengthMm:  clampLengthMm,
	}, saddle)
	if err != nil {
		t.Fatalf("OpenRailClamp: %v", err)
	}
	railTurn := parts.RailTurnForWorldPitch(cradleInWorld.HeadingInDst(), worldPitchDeg)
	clampedHead, err := clampDoF.Clamp(railOffsetMm, railTurn)
	if err != nil {
		t.Fatalf("Clamp: %v", err)
	}
	saddlePlaced := clampedHead.Place(cradleInWorld)

	projected := projectPlacedNodes([]assembly.PlacedNode{
		{Transform: saddlePlaced.RailClampInTarget, Sketch: clampedHead.ClampSketch()},
		{Transform: saddlePlaced.SaddleInTarget, Sketch: saddle.LocalSketch()},
	})

	if len(projected.stemOutlines) != 0 {
		t.Fatalf("stemOutlines = %d, want 0", len(projected.stemOutlines))
	}
	if len(projected.seatOutlines) != 2 {
		t.Fatalf("seatOutlines = %d, want 2", len(projected.seatOutlines))
	}

	clampRect := projected.seatOutlines[0].rect
	wantClampOrigin := toSVG(saddlePlaced.RailClamp.Origin())
	wantClampTf := fmt.Sprintf("translate(%.2f %.2f) rotate(%.2f)", wantClampOrigin.X, wantClampOrigin.Y, -float64(worldPitchDeg))
	if clampRect.Name != "seatpost-clamp" || clampRect.X != -clampLengthMm/2.0 || clampRect.Width != clampLengthMm || clampRect.Height != seatpostClampOutlineHeight || clampRect.Transform != wantClampTf {
		t.Errorf("clamp rect = %+v, want seatpost-clamp x=%v w=%v h=%v tf=%q",
			clampRect, -clampLengthMm/2.0, clampLengthMm, seatpostClampOutlineHeight, wantClampTf)
	}

	railRect := projected.seatOutlines[1].rect
	wantRailOrigin := toSVG(saddlePlaced.RailCenter.Origin())
	wantRailTf := fmt.Sprintf("translate(%.2f %.2f) rotate(%.2f)", wantRailOrigin.X, wantRailOrigin.Y, -float64(worldPitchDeg))
	if railRect.Name != "saddle-rail" || railRect.X != -saddle.RailLengthMm()/2.0 || railRect.Width != saddle.RailLengthMm() || railRect.Height != saddleRailOutlineHeight || railRect.Transform != wantRailTf {
		t.Errorf("rail rect = %+v, want saddle-rail x=%v w=%v h=%v tf=%q",
			railRect, -saddle.RailLengthMm()/2.0, saddle.RailLengthMm(), saddleRailOutlineHeight, wantRailTf)
	}

	if len(projected.segments) != 1 {
		t.Fatalf("segments = %d, want 1", len(projected.segments))
	}
	seg := projected.segments[0]
	wantSit := toSVG(saddlePlaced.SitBones.Origin())
	wantBrp := toSVG(saddlePlaced.BRP.Origin())
	if seg.Name != "saddle-profile" || !seg.Illustrative ||
		!near(seg.X1, wantSit.X, 1e-9) || !near(seg.Y1, wantSit.Y, 1e-9) ||
		!near(seg.X2, wantBrp.X, 1e-9) || !near(seg.Y2, wantBrp.Y, 1e-9) {
		t.Errorf("saddle-profile segment = %+v, want (%v,%v) -> (%v,%v) illustrative=true",
			seg, wantSit.X, wantSit.Y, wantBrp.X, wantBrp.Y)
	}
}

func TestDiagramSubMicronRearLimitRendersFail(t *testing.T) {
	seedQuery := bikeOf("otso-fenrir-stainless", "L", "sid_d1_110")
	seedQuery.Build.Seatpost = "redshift_shockstop_pro"
	seedQuery.Target = query.BikeTarget{}
	seed := querytest.MustResolveBike(t, seedQuery)
	insBounds, railBounds, err := seed.RearBounds()
	if err != nil {
		t.Fatalf("RearBounds: %v", err)
	}
	atStopQuery := seedQuery
	atStopQuery.Build.PostInsertMm = document.Some(insBounds.Midpoint())
	atStopQuery.Build.RailOffsetMm = document.Some(railBounds.Min())
	stopPlacement := mustPlace(t, querytest.MustResolveBike(t, atStopQuery))
	stopBRP := stopPlacement.Saddle.BRP.Origin()
	stopGrip := stopPlacement.Handlebar.HandGrip.Origin()

	const tinyExceedMm = 5e-7
	stopPolar := bounds.NewBRPPolar(stopBRP)
	tinyTarget := bounds.BRPPolar{HeightMm: stopPolar.HeightMm, Heading: stopPolar.Heading.Turn(pose.Deg(tinyExceedMm / stopPolar.HeightMm * 180 / math.Pi))}.Point()
	submitted := atStopQuery
	submitted.Target = query.StartBike().Target
	submitted.Target.BRP = document.Some(targetPoint(tinyTarget))
	submitted.Target.Grip = document.Some(targetPoint(stopGrip))

	_, svg := renderBikeSVG(t, submitted, ViewBike)
	if status, _ := svg.findOne(t, `[data-target="brp"]`, byAttr("data-target", "brp")).attr("data-target-status"); status != "fail" {
		t.Errorf("sub-micron rear_limit [data-target='brp'] data-target-status = %q, want fail", status)
	}
	if status, _ := svg.findOne(t, `[data-target="grip"]`, byAttr("data-target", "grip")).attr("data-target-status"); status != "pass" {
		t.Errorf("coincident [data-target='grip'] data-target-status = %q, want pass", status)
	}
}

func TestStemCloseUpDrawsStemBodyFromBarClamp(t *testing.T) {
	_, svg := renderBikeSVG(t, query.StartBike(), ViewStem)
	bike := mustPlace(t, querytest.MustResolveBike(t, query.StartBike()))
	stemBody := svg.findOne(t, `rect[data-component="stem-body"]`, byTagAndAttr("rect", "data-component", "stem-body"))
	if x, _ := stemBody.attr("x"); x != "-60.00" {
		t.Errorf("stem-body x = %q, want -60.00", x)
	}
	clamp := bike.Stem.BarClamp
	wantTransform := fmt.Sprintf("translate(%.2f %.2f) rotate(%.2f)",
		clamp.Origin().X(), -clamp.Origin().Y(), -float64(clamp.HeadingDeg()))
	if tf, _ := stemBody.attr("transform"); tf != wantTransform {
		t.Errorf("stem-body transform = %q, want %q", tf, wantTransform)
	}
}

func TestDiagramElementsAndGroundLineMatchAssembly(t *testing.T) {
	forkQuery := bikeWith(func(q *query.Bike) {
		q.Build.Fork = "fox34_120-534x44"
		q.Build.LowerCupMm = document.Some(12.0)
		q.Settings.SagPct["fox34_120-534x44"] = 20
	})
	_, svg := renderBikeSVG(t, forkQuery, ViewBike)

	for _, name := range []string{
		"RearAxle", "RearContact", "BB", "SeatTubeTop",
		"RailPivot", "RailCenter", "BRP", "SitBones",
		"HeadTubeTop", "CoverTop", "SpacerTop", "SteererClamp", "BarClamp", "HandGrip",
		"HeadTubeBottom", "LowerCupBottom", "FrontAxle", "FrontContact",
	} {
		svg.findOne(t, fmt.Sprintf("[data-landmark=%q]", name), byAttr("data-landmark", name))
	}

	for _, comp := range []string{"upper-cover", "spacers", "steerer-clamp", "stem-body", "seatpost-clamp", "saddle-rail"} {
		svg.findOne(t, fmt.Sprintf("rect[data-component=%q]", comp), byTagAndAttr("rect", "data-component", comp))
	}

	parsed := querytest.MustResolveBike(t, forkQuery)
	bike := mustPlace(t, parsed)
	wantGroundY := fmt.Sprintf("%.2f", -bike.Frameset.RearTireContact.Origin().Y())
	groundLine := svg.findOne(t, `line[data-element="ground-line"]`, byTagAndAttr("line", "data-element", "ground-line"))
	if y1, _ := groundLine.attr("y1"); y1 != wantGroundY {
		t.Errorf("ground-line y1 = %q, want %q", y1, wantGroundY)
	}
	if y2, _ := groundLine.attr("y2"); y2 != wantGroundY {
		t.Errorf("ground-line y2 = %q, want %q", y2, wantGroundY)
	}

	for _, name := range []string{"seat-tube", "seatstay", "saddle-profile", "handlebar-rise-sweep"} {
		seg := svg.findOne(t, fmt.Sprintf("line[data-segment=%q]", name), byTagAndAttr("line", "data-segment", name))
		if ill, _ := seg.attr("data-illustrative"); ill != "true" {
			t.Errorf("segment %q data-illustrative = %q, want true", name, ill)
		}
	}
	headTube := svg.findOne(t, `line[data-segment="head-tube"]`, byTagAndAttr("line", "data-segment", "head-tube"))
	if _, hasIll := headTube.attr("data-illustrative"); hasIll {
		t.Errorf("head-tube should not be marked data-illustrative")
	}

	svg.findOne(t, `g[data-element="world-axes"]`, byTagAndAttr("g", "data-element", "world-axes"))
	svg.findOne(t, `g.component-outlines`, func(n *xmlNode) bool { return n.Name.Local == "g" && n.hasClass("component-outlines") })
}

func TestWholeBikeViewDrawingSizesAndAttributes(t *testing.T) {
	parsed := querytest.MustResolveBike(t, query.StartBike())
	res, err := parsed.Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	model := buildBikeDiagram(parsed, res, ViewBike)
	if model.DrawScale != 1 {
		t.Errorf("whole-bike DrawScale = %v, want exactly 1", model.DrawScale)
	}

	_, svg := renderBikeSVG(t, query.StartBike(), ViewBike)
	if got, _ := svg.attr("viewBox"); got != model.ViewBox {
		t.Errorf("whole-bike viewBox = %q, want %q", got, model.ViewBox)
	}

	bbGroup := svg.findOne(t, `[data-landmark="BB"]`, byAttr("data-landmark", "BB"))
	bbCircle := bbGroup.findOne(t, "BB circle", byTag("circle"))
	if got, _ := bbCircle.attr("r"); got != "5" {
		t.Errorf("BB circle r = %q, want 5", got)
	}
	if got, _ := bbCircle.attr("stroke-width"); got != "1.5" {
		t.Errorf("BB circle stroke-width = %q, want 1.5", got)
	}
	bbText := bbGroup.findOne(t, "BB text", byTag("text"))
	if got, _ := bbText.attr("x"); got != "0.00" {
		t.Errorf("BB text x = %q, want 0.00", got)
	}
	if got, _ := bbText.attr("dy"); got != "0.35em" {
		t.Errorf("BB text dy = %q, want 0.35em", got)
	}
	if got, _ := bbText.attr("text-anchor"); got != "middle" {
		t.Errorf("BB text text-anchor = %q, want middle", got)
	}

	checks := []struct {
		pred       func(*xmlNode) bool
		desc       string
		attr, want string
	}{
		{byAttr("data-element", "world-axes"), "world-axes", "stroke-width", "1.8"},
		{byAttr("data-element", "world-axes"), "world-axes", "stroke-dasharray", "6 4"},
		{byAttr("data-element", "ground-line"), "ground-line", "stroke-dasharray", "10 6"},
		{byClass("wheels"), "wheels", "stroke-width", "3"},
		{byAttr("data-segment", "chainstay"), "chainstay", "stroke-width", "6.0"},
		{byAttr("data-segment", "seat-tube"), "seat-tube", "stroke-dasharray", "12 6"},
		{byClass("component-outlines"), "component-outlines", "stroke-width", "1.5"},
	}
	for _, c := range checks {
		node := svg.findOne(t, c.desc, c.pred)
		if got, _ := node.attr(c.attr); got != c.want {
			t.Errorf("%s [%s] = %q, want %q", c.desc, c.attr, got, c.want)
		}
	}
	firstRect := svg.findAll(byTag("rect"))[0]
	if got, _ := firstRect.attr("rx"); got != "2" {
		t.Errorf("component rect rx = %q, want 2", got)
	}
	wantStyle := fmt.Sprintf("--units-per-px: %.4f;", parseViewBoxAttr(t, svg).W/nominalDiagramWidthPx)
	if got, _ := svg.attr("style"); got != wantStyle {
		t.Errorf("svg style = %q, want %q", got, wantStyle)
	}
}

func TestCloseUpViewsFrameTheirLandmarks(t *testing.T) {
	_, bikeSVG := renderBikeSVG(t, query.StartBike(), ViewBike)
	whole := parseViewBoxAttr(t, bikeSVG)
	wholeUnitsPerPx := unitsPerPx(t, bikeSVG)

	cases := []struct {
		view    View
		framing []string
		far     string
	}{
		{ViewSeat, []string{"RailPivot", "RailCenter", "BRP", "SitBones"}, "SeatTubeTop"},
		{ViewStem, []string{"CoverTop", "SpacerTop", "SteererClamp", "BarClamp", "HandGrip"}, "HeadTubeBottom"},
	}
	for _, tc := range cases {
		t.Run(string(tc.view), func(t *testing.T) {
			_, svg := renderBikeSVG(t, query.StartBike(), tc.view)
			box := parseViewBoxAttr(t, svg)
			for _, name := range tc.framing {
				if c := landmarkCentre(t, svg, name); !box.contains(c) {
					t.Errorf("viewBox %+v does not contain %s at %+v", box, name, c)
				}
			}
			if c := landmarkCentre(t, svg, tc.far); box.contains(c) {
				t.Errorf("viewBox %+v should leave out far landmark %s at %+v", box, tc.far, c)
			}
			if got, want := box.W/box.H, whole.W/whole.H; !near(got, want, 0.01) {
				t.Errorf("aspect ratio = %.4f, want whole-bike %.4f", got, want)
			}
			if box.W >= whole.W/2 {
				t.Errorf("close-up width %.1f should be well under whole-bike width %.1f", box.W, whole.W)
			}
			if got, want := unitsPerPx(t, svg), wholeUnitsPerPx*box.W/whole.W; !near(got, want, 0.001) {
				t.Errorf("--units-per-px = %.4f, want %.4f (scaled by view width)", got, want)
			}
		})
	}
}

func TestCloseUpViewBoxAndSizeFormatting(t *testing.T) {
	whole := svgViewBox{X: 0, Y: 0, W: 2000, H: 1000}
	pts := []svgPoint{{X: 900, Y: 400}, {X: 950, Y: 600}}
	box := closeUpViewBox(pts, whole, 100, 100)
	if !near(box.W/box.H, 2, 1e-9) {
		t.Errorf("aspect = %v, want 2", box.W/box.H)
	}
	pad := 100 * box.W / whole.W
	if !near(box.H, 200+2*pad, 1e-9) {
		t.Errorf("H = %v, want span 200 + 2×%v", box.H, pad)
	}
	if cx, cy := box.X+box.W/2, box.Y+box.H/2; !near(cx, 925, 1e-9) || !near(cy, 500, 1e-9) {
		t.Errorf("centre = (%v, %v), want (925, 500)", cx, cy)
	}
	if got := closeUpViewBox([]svgPoint{{X: 0, Y: 0}, {X: 2000, Y: 10}}, whole, 100, 100); got != whole {
		t.Errorf("oversized framing = %+v, want whole %+v", got, whole)
	}
	wide := closeUpViewBox([]svgPoint{{X: 900, Y: 500}, {X: 1100, Y: 510}}, whole, 300, 10)
	if padX := 300 * wide.W / whole.W; !near(wide.W, 200+2*padX, 1e-9) {
		t.Errorf("W = %v, want span 200 + 2×%v", wide.W, padX)
	}

	for in, want := range map[float64]string{18: "18", 1.5: "1.5", 0: "0", -110: "-110", 5.142857: "5.14", 0.001: "0"} {
		if got := formatSVGSize(in); got != want {
			t.Errorf("formatSVGSize(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestCloseUpsContainTheirOutlines(t *testing.T) {
	cases := []struct {
		view       View
		components []string
		landmarks  []string
	}{
		{ViewSeat, []string{"seatpost-clamp", "saddle-rail"}, nil},
		{ViewStem, []string{"upper-cover", "spacers", "steerer-clamp", "stem-body"}, []string{"HeadTubeTop"}},
	}
	for _, tc := range cases {
		for _, variant := range []struct {
			name string
			edit func(q *query.Bike)
		}{
			{"default", func(*query.Bike) {}},
			{"spacers_0", func(q *query.Bike) { q.Build.SpacersMm = 0 }},
			{"spacers_30_stem_90_+10", func(q *query.Bike) {
				q.Build.SpacersMm = 30
				q.Build.Stem = "generic-90-+10"
			}},
		} {
			t.Run(string(tc.view)+"/"+variant.name, func(t *testing.T) {
				_, svg := renderBikeSVG(t, bikeWith(variant.edit), tc.view)
				box := parseViewBoxAttr(t, svg)
				for _, name := range tc.components {
					rect := svg.findOne(t, fmt.Sprintf("rect[data-component=%q]", name), byTagAndAttr("rect", "data-component", name))
					for _, c := range renderedRectCorners(t, rect) {
						if !box.contains(c) {
							t.Errorf("viewBox %+v cuts off %s corner %+v", box, name, c)
						}
					}
				}
				for _, name := range tc.landmarks {
					if c := landmarkCentre(t, svg, name); !box.contains(c) {
						t.Errorf("viewBox %+v does not contain %s at %+v", box, name, c)
					}
				}
			})
		}
	}
}

func TestSeatCloseUpDropsClearedTarget(t *testing.T) {
	gate := brpTargetFramingPts(dynPt(-216.3, 722.4))
	outer := gate[0]
	for _, tc := range []struct {
		name      string
		brp       document.Optional[query.TargetPoint]
		wantGated bool
	}{
		{"with_target", document.Some(query.TargetPoint{XMm: -216.3, YMm: 722.4}), true},
		{"cleared", document.Optional[query.TargetPoint]{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, svg := renderBikeSVG(t, bikeWith(func(q *query.Bike) {
				q.Target = query.BikeTarget{BRP: tc.brp}
			}), ViewSeat)
			box := parseViewBoxAttr(t, svg)
			if got := box.contains(outer); got != tc.wantGated {
				t.Errorf("%s: viewBox %+v contains gate corner %+v = %v, want %v", tc.name, box, outer, got, tc.wantGated)
			}
			rail := svg.findOne(t, `rect[data-component="saddle-rail"]`, byTagAndAttr("rect", "data-component", "saddle-rail"))
			for _, c := range renderedRectCorners(t, rail) {
				if !box.contains(c) {
					t.Errorf("%s: viewBox %+v cuts off saddle rail corner %+v", tc.name, box, c)
				}
			}
		})
	}
}

func TestViewsDifferInFraming(t *testing.T) {
	for _, tc := range []struct {
		name string
		bike query.Bike
	}{
		{"with_targets", query.StartBike()},
		{"without_targets", query.StartBike().WithoutTargets()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			seen := map[string]View{}
			for _, view := range Views() {
				_, svg := renderBikeSVG(t, tc.bike, view)
				box, _ := svg.attr("viewBox")
				if prev, ok := seen[box]; ok || box == "" {
					t.Errorf("view=%s viewBox %q repeats view=%s", view, box, prev)
				}
				seen[box] = view
			}
		})
	}
}

func TestSeatViewShowsRaisedSaddleAboveRails(t *testing.T) {
	for _, pitch := range []pose.Deg{-5, 5, -15} {
		t.Run(fmt.Sprintf("saddle_top_pitch_deg=%v", float64(pitch)), func(t *testing.T) {
			pitched := bikeWith(func(q *query.Bike) { q.Settings.SaddleTopPitchDeg = pitch })
			_, seat := renderBikeSVG(t, pitched, ViewSeat)
			_, whole := renderBikeSVG(t, pitched, ViewBike)
			box := parseViewBoxAttr(t, seat)

			names := []string{"RailPivot", "RailCenter", "BRP", "SitBones"}
			for _, name := range names {
				got, want := landmarkCentre(t, seat, name), landmarkCentre(t, whole, name)
				if got != want {
					t.Errorf("%s: seat view at %+v, whole-bike view at %+v", name, got, want)
				}
				if !box.contains(got) {
					t.Errorf("viewBox %+v does not contain %s at %+v", box, name, got)
				}
			}
			for _, component := range []string{"seatpost-clamp", "saddle-rail"} {
				rect := seat.findOne(t, fmt.Sprintf("rect[data-component=%q]", component), byTagAndAttr("rect", "data-component", component))
				for _, c := range renderedRectCorners(t, rect) {
					if !box.contains(c) {
						t.Errorf("viewBox %+v cuts off %s corner %+v", box, component, c)
					}
				}
			}

			rect := seat.findOne(t, `rect[data-component="saddle-rail"]`, byTagAndAttr("rect", "data-component", "saddle-rail"))
			transform, _ := rect.attr("transform")
			var rail svgPoint
			if _, err := fmt.Sscanf(transform, "translate(%f %f)", &rail.X, &rail.Y); err != nil {
				t.Fatalf("saddle-rail transform %q: %v", transform, err)
			}
			center := landmarkCentre(t, seat, "RailCenter")
			if !near(math.Hypot(rail.X-center.X, rail.Y-center.Y), 0, 0.02) {
				t.Errorf("rail outline at %+v, RailCenter at %+v", rail, center)
			}
			brp := landmarkCentre(t, seat, "BRP")
			assertNear(t, "RailCenter to BRP", math.Hypot(brp.X-rail.X, brp.Y-rail.Y), math.Hypot(20, 37.25), 0.02)
			sit := landmarkCentre(t, seat, "SitBones")
			assertNear(t, "RailCenter to SitBones", math.Hypot(sit.X-rail.X, sit.Y-rail.Y), math.Hypot(-47, 50), 0.02)

			if pitch == -5 {
				if brp.Y >= rail.Y || sit.Y >= rail.Y {
					t.Errorf("profile (BRP y %v, SitBones y %v) is not above the rail (y %v)", brp.Y, sit.Y, rail.Y)
				}
				assertNear(t, "BRP height above the rail", rail.Y-brp.Y, 37.25, 0.02)
				assertNear(t, "SitBones height above the rail", rail.Y-sit.Y, 50, 0.02)
			}
			profile := seat.findOne(t, `line[data-segment="saddle-profile"]`, byTagAndAttr("line", "data-segment", "saddle-profile"))
			for attr, want := range map[string]svgPoint{"1": sit, "2": brp} {
				gx := parseFloatAttr(t, profile, "x"+attr)
				gy := parseFloatAttr(t, profile, "y"+attr)
				if !near(math.Hypot(gx-want.X, gy-want.Y), 0, 0.02) {
					t.Errorf("saddle-profile end %s at (%v, %v), want %+v", attr, gx, gy, want)
				}
			}
		})
	}
}

func TestGripShiftTooltipNote(t *testing.T) {
	_, coupledSVG := renderBikeSVG(t, bikeWith(func(q *query.Bike) {
		q.Build.PostInsertMm = document.Some(175.0)
		q.Build.RailOffsetMm = document.Some(0.0)
		q.Target.BRP = document.Some(query.TargetPoint{XMm: -216.3, YMm: 722.4})
		q.Target.Grip = document.Some(query.TargetPoint{XMm: 453.8, YMm: 743})
	}), ViewBike)
	const want = "moved with the saddle by (+43.6, -50.5) mm"
	title := coupledSVG.findOne(t, `[data-target-marker="grip"]`, byAttr("data-target-marker", "grip")).findOne(t, "title", byTag("title")).textContent()
	if !strings.Contains(title, want) {
		t.Errorf("grip marker title = %q, want it to contain %q", title, want)
	}

	_, fixedSVG := renderBikeSVG(t, bikeWith(func(q *query.Bike) {
		q.Target = query.BikeTarget{
			Grip:  document.Some(query.TargetPoint{XMm: 453.8, YMm: 743}),
			Hands: document.Some(query.HandsFixed),
		}
	}), ViewBike)
	title = fixedSVG.findOne(t, `[data-target-marker="grip"]`, byAttr("data-target-marker", "grip")).findOne(t, "title", byTag("title")).textContent()
	if strings.Contains(title, "moved with the saddle") {
		t.Errorf("grip marker title = %q, want no saddle-move note without a BRP target", title)
	}
}

func TestNegativeZeroDisplaySuppression(t *testing.T) {
	if got := fmt.Sprintf("%+.2f°", cleanZero(-0.001, 0.005)); got != "+0.00°" {
		t.Errorf("2-decimal -0.001 = %q, want +0.00°", got)
	}
	if got := fmt.Sprintf("%.2f°", cleanZero(-0.001, 0.005)); got != "0.00°" {
		t.Errorf("2-decimal unsigned -0.001 = %q, want 0.00°", got)
	}
	if got := fmt.Sprintf("%.2f°", cleanZero(-0.005, 0.005)); got != "-0.01°" {
		t.Errorf("2-decimal boundary -0.005 = %q, want -0.01°", got)
	}
	if got := fmt.Sprintf("%+.1f mm", cleanZero(-0.01, 0.05)); got != "+0.0 mm" {
		t.Errorf("1-decimal -0.01 = %q, want +0.0 mm", got)
	}
	if got := fmt.Sprintf("%.1f mm", cleanZero(-0.01, 0.05)); got != "0.0 mm" {
		t.Errorf("1-decimal unsigned -0.01 = %q, want 0.0 mm", got)
	}
	if got := fmt.Sprintf("%.1f mm", cleanZero(-0.05, 0.05)); got != "-0.1 mm" {
		t.Errorf("1-decimal boundary -0.05 = %q, want -0.1 mm", got)
	}
	if got := fmt.Sprintf("%+.0f°", cleanZero(-0.1, 0.5)); got != "+0°" {
		t.Errorf("0-decimal -0.1 = %q, want +0°", got)
	}
	if got := fmt.Sprintf("%.0f", cleanZero(-0.1, 0.5)); got != "0" {
		t.Errorf("0-decimal unsigned -0.1 = %q, want 0", got)
	}
	if got := fmt.Sprintf("%+.0f°", cleanZero(-0.5, 0.5)); got != "+0°" {
		t.Errorf("0-decimal -0.5 = %q, want +0°", got)
	}
	if got := fmt.Sprintf("%+.0f°", cleanZero(-0.51, 0.5)); got != "-1°" {
		t.Errorf("0-decimal boundary -0.51 = %q, want -1°", got)
	}

	// A fork and cup together 0.01 mm shorter than the charted pair leave the
	// frame's pitch nearly zero.
	cutthroat := querytest.MustResolveBike(t, bikeOf("salsa-cutthroat", "60cm", "firestarter_deluxe_483"))
	physCupMm := cutthroat.Frame.InstalledDims(cutthroat.Size).DefaultLowerCup.StackMm
	nearBasisA2cMm := cutthroat.Frame.BasisFork.BasisA2cMm() + cutthroat.Frame.BasisLowerCup.StackMm - physCupMm - 0.01
	seedBike := bikeOf("salsa-cutthroat", "60cm", "firestarter_deluxe_483")
	seedBike.Build.ForkA2cMm = document.Some(nearBasisA2cMm)
	seedBike.Build.LowerCupMm = document.Some(physCupMm)
	seedBike.Build.RailOffsetMm = document.Some(-0.01)
	seedBike.Settings.SaddleTopPitchDeg = -5.01
	seedPlaced := mustPlace(t, querytest.MustResolveBike(t, seedBike))
	nearPlacedBikeQuery := seedBike
	nearPlacedBikeQuery.Target.BRP = document.Some(query.TargetPoint{
		XMm: seedPlaced.Saddle.BRP.Origin().X() - 0.01,
		YMm: seedPlaced.Saddle.BRP.Origin().Y(),
	})
	nearPlacedBikeQuery.Target.Grip = document.Some(query.TargetPoint{
		XMm: seedPlaced.Handlebar.HandGrip.Origin().X() - 0.02,
		YMm: seedPlaced.Handlebar.HandGrip.Origin().Y(),
	})

	negZeroDisplayRe := regexp.MustCompile(`-(0\.0+([^0-9]|$)|0(°| mm|%))`)
	for _, tc := range []struct {
		name  string
		query query.Bike
	}{
		{"targets_near_zero", bikeWith(func(q *query.Bike) {
			q.Build.RailOffsetMm = document.Some(-0.01)
			q.Settings.SaddleTopPitchDeg = -5.01
			q.Target.Grip = document.Some(query.TargetPoint{XMm: -0.01, YMm: 700})
			q.Target.BRP = document.Some(query.TargetPoint{XMm: -0.01, YMm: 722.4})
		})},
		{"near_placed", nearPlacedBikeQuery},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, svg := renderBikeSVG(t, tc.query, ViewBike)
			nodes := svg.findAll(func(n *xmlNode) bool {
				return n.Name.Local == "title" || n.Name.Local == "text"
			})
			if len(nodes) == 0 {
				t.Fatalf("%s: expected <title> or <text> nodes", tc.name)
			}
			for _, node := range nodes {
				text := node.textContent()
				if m := negZeroDisplayRe.FindString(text); m != "" {
					t.Errorf("%s <%s> %q contains negative zero display %q", tc.name, node.Name.Local, text, m)
				}
			}
			if got := len(svg.findAll(func(n *xmlNode) bool {
				_, ok := n.attr("data-target-marker")
				return ok && len(n.findAll(byTag("title"))) == 1
			})); got != 2 {
				t.Errorf("%s target SVG <title> count = %d, want 2", tc.name, got)
			}
		})
	}
}
