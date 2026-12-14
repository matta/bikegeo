package web

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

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

func parseFloatAttr(t *testing.T, sel *goquery.Selection, attr string) float64 {
	t.Helper()
	raw, ok := sel.Attr(attr)
	if !ok {
		t.Fatalf("element missing attribute %q", attr)
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		t.Fatalf("attribute %s=%q: %v", attr, raw, err)
	}
	return v
}

func TestDiagramTargetsPassFailZonesAndMissVectors(t *testing.T) {
	// Default /bike has targets active and both out of gate (fail).
	for _, view := range []string{"bike", "seat", "stem"} {
		t.Run("default_"+view, func(t *testing.T) {
			doc := loadBikeDoc(t, bikePath(query.StartBike())+"&view.diagram="+view)
			if doc.Find("svg.diagram .fit-targets").Length() != 1 {
				t.Fatalf("expected 1 .fit-targets layer")
			}
			if doc.Find(".diagram-legend").Length() != 1 {
				t.Fatalf("expected 1 .diagram-legend when targets active")
			}
			if doc.Find(".diagram-legend svg[aria-hidden='true']").Length() != 4 {
				t.Errorf("expected 4 aria-hidden decorative legend swatches, got %d", doc.Find(".diagram-legend svg[aria-hidden='true']").Length())
			}

			brpGroup := doc.Find(`[data-target="brp"]`)
			if brpGroup.Length() != 1 {
				t.Fatalf("expected 1 [data-target='brp'], got %d", brpGroup.Length())
			}
			if status, _ := brpGroup.Attr("data-target-status"); status != "fail" {
				t.Errorf("default brp data-target-status = %q, want fail", status)
			}
			if brpZone := brpGroup.Find(`[data-target-zone="brp"]`); brpZone.Length() != 0 {
				t.Errorf("expected no tolerance zone around exact BRP target, got %d", brpZone.Length())
			}
			if brpGroup.Find(`line[data-target-miss="brp"]`).Length() != 1 {
				t.Errorf("expected miss line for default brp target")
			}
			brpMarker := brpGroup.Find(`[data-target-marker="brp"]`)
			if brpMarker.Length() != 1 {
				t.Fatalf("expected [data-target-marker='brp']")
			}
			if title := strings.TrimSpace(brpMarker.Find("title").Text()); !strings.Contains(title, "Target BRP") || !strings.Contains(title, "fail") {
				t.Errorf("brp marker title = %q, want Target BRP and fail", title)
			}
			if _, hasDash := brpMarker.Find("circle").Attr("stroke-dasharray"); !hasDash {
				t.Errorf("failing brp marker ring should have stroke-dasharray")
			}

			gripGroup := doc.Find(`[data-target="grip"]`)
			if gripGroup.Length() != 1 {
				t.Fatalf("expected 1 [data-target='grip'], got %d", gripGroup.Length())
			}
			if status, _ := gripGroup.Attr("data-target-status"); status != "fail" {
				t.Errorf("default grip data-target-status = %q, want fail", status)
			}
			gripZone := gripGroup.Find(`ellipse[data-target-zone="grip"]`)
			if gripZone.Length() != 1 {
				t.Fatalf("expected ellipse[data-target-zone='grip']")
			}
			if rx, _ := gripZone.Attr("rx"); rx != "20.00" {
				t.Errorf("grip zone rx = %q, want 20.00", rx)
			}
			if ry, _ := gripZone.Attr("ry"); ry != "10.00" {
				t.Errorf("grip zone ry = %q, want 10.00", ry)
			}
			if tr, _ := gripZone.Attr("transform"); !strings.Contains(tr, "rotate(-60.00)") {
				t.Errorf("grip zone transform = %q, want rotate(-60.00)", tr)
			}
			if gripGroup.Find(`line[data-target-miss="grip"]`).Length() != 1 {
				t.Errorf("expected miss line for default grip target")
			}
			gripMarker := gripGroup.Find(`[data-target-marker="grip"]`)
			if gripMarker.Length() != 1 {
				t.Fatalf("expected [data-target-marker='grip']")
			}
			if title := strings.TrimSpace(gripMarker.Find("title").Text()); !strings.Contains(title, "Target HandGrip") || !strings.Contains(title, "fail") {
				t.Errorf("grip marker title = %q, want Target HandGrip and fail", title)
			}
		})
	}

	// Following rank 1's catalog build apply link on a build with reachable targets reaches both gates -> pass status and omitted miss lines.
	targetSetup := mustPlace(t, querytest.MustResolveBike(t, reachableSetup()))
	wantBrp := targetSetup.Saddle.BRP.Origin()
	wantGrip := targetSetup.Handlebar.HandGrip.Origin()
	reachable := query.StartBike()
	reachable.Target.BRP = document.Some(targetPoint(wantBrp))
	reachable.Target.Grip = document.Some(targetPoint(wantGrip))
	reachablePath := bikePath(reachable)
	unfittedDoc := loadBikeDoc(t, reachablePath)
	applyHref, ok := unfittedDoc.Find(`tr[data-build-rank="1"] a[data-build-apply]`).Attr("href")
	if !ok {
		t.Fatalf("missing rank 1 [data-build-apply] href")
	}
	fittedDoc := loadBikeDoc(t, applyHref)
	for _, kind := range []string{"brp", "grip"} {
		grp := fittedDoc.Find(fmt.Sprintf(`[data-target=%q]`, kind))
		if grp.Length() != 1 {
			t.Fatalf("fitted %s missing", kind)
		}
		if status, _ := grp.Attr("data-target-status"); status != "pass" {
			t.Errorf("fitted %s data-target-status = %q, want pass", kind, status)
		}
		if _, hasDash := grp.Find(fmt.Sprintf(`[data-target-marker=%q] circle`, kind)).Attr("stroke-dasharray"); hasDash {
			t.Errorf("passing %s marker ring should be solid (no stroke-dasharray)", kind)
		}
		if kind == "grip" {
			// Distinct dash pattern on HandGrip oval zone compared to default fail state.
			passDash, _ := grp.Find(fmt.Sprintf(`[data-target-zone=%q]`, kind)).Attr("stroke-dasharray")
			failDash, _ := unfittedDoc.Find(fmt.Sprintf(`[data-target-zone=%q]`, kind)).Attr("stroke-dasharray")
			if passDash == failDash {
				t.Errorf("%s pass and fail zone stroke-dasharray are identical (%q)", kind, passDash)
			}
		} else if grp.Find(`[data-target-zone]`).Length() != 0 {
			t.Errorf("fitted %s unexpectedly rendered a target zone", kind)
		}
		if fittedDoc.Find(fmt.Sprintf(`[data-target-miss=%q]`, kind)).Length() != 0 {
			t.Errorf("fitted reachable %s should omit coincident miss line", kind)
		}
	}
}

// reachableSetup is the starting bike with the post insertion, rail offset,
// stem, and spacers a fitted build can reach its targets with.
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
	onlyGrip := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		q.Target = query.BikeTarget{Grip: grip, Hands: document.Some(query.HandsFixed)}
	})))
	if onlyGrip.Find(".fit-targets").Length() != 1 {
		t.Fatalf("a query with only a grip target should still render .fit-targets for grip")
	}
	if onlyGrip.Find(`[data-target="brp"]`).Length() != 0 {
		t.Errorf("a query with only a grip target must omit [data-target='brp']")
	}
	if onlyGrip.Find(`[data-target="grip"]`).Length() != 1 {
		t.Errorf("a query with only a grip target must keep [data-target='grip']")
	}
	if onlyGrip.Find(".diagram-legend").Length() != 1 {
		t.Errorf("a query with only a grip target should keep .diagram-legend")
	}

	brp := query.StartBike().Target.BRP
	onlyBrp := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		q.Target = query.BikeTarget{BRP: brp}
	})))
	if onlyBrp.Find(`[data-target="brp"]`).Length() != 1 {
		t.Errorf("a query with only a BRP target must keep [data-target='brp']")
	}
	if onlyBrp.Find(`[data-target="grip"]`).Length() != 0 {
		t.Errorf("a query with only a BRP target must omit [data-target='grip']")
	}

	none := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) { q.Target = query.BikeTarget{} })))
	if none.Find(".fit-targets").Length() != 0 {
		t.Errorf("a query with no targets must omit .fit-targets")
	}
	if none.Find(".diagram-legend").Length() != 0 {
		t.Errorf("a query with no targets must omit .diagram-legend")
	}
}

func TestDiagramTargetAwareFraming(t *testing.T) {
	def := querytest.MustResolveBike(t, query.StartBike())
	oval := standardOval()

	// Seat view contains Target BRP.
	seatDoc := loadBikeDoc(t, bikePath(query.StartBike())+"&view.diagram=seat")
	seatBox := parseViewBoxAttr(t, seatDoc)
	for _, c := range brpTargetFramingPts(*def.BrpTarget) {
		if !seatBox.contains(c) {
			t.Errorf("seat viewBox %+v does not contain Target BRP %+v", seatBox, c)
		}
	}

	// Stem view contains the Target Grip the bike is judged against (the
	// entered target moved with the placed saddle) and all 4 oriented corners
	// of its fit oval.
	stemDoc := loadBikeDoc(t, bikePath(query.StartBike())+"&view.diagram=stem")
	stemBox := parseViewBoxAttr(t, stemDoc)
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
	for _, view := range []string{"bike", "seat", "stem"} {
		extreme := bikeWith(func(q *query.Bike) {
			q.Target.BRP = document.Some(query.TargetPoint{XMm: -650, YMm: 1200})
			q.Target.Grip = document.Some(query.TargetPoint{XMm: 950, YMm: 1150})
		})
		path := bikePath(extreme) + "&view.diagram=" + view
		doc := loadBikeDoc(t, path)
		box := parseViewBoxAttr(t, doc)
		if !(box.W > 0 && box.H > 0) || math.IsNaN(box.X) || math.IsNaN(box.Y) {
			t.Fatalf("%s extreme viewBox invalid: %+v", view, box)
		}
		if view == "bike" || view == "seat" {
			for _, c := range brpTargetFramingPts(dynPt(-650, 1200)) {
				if !box.contains(c) {
					t.Errorf("%s extreme viewBox %+v does not contain BRP corner %+v", view, box, c)
				}
			}
		}
		if view == "bike" || view == "stem" {
			for _, c := range gripTargetFramingPts(dynPt(950, 1150), oval) {
				if !box.contains(c) {
					t.Errorf("%s extreme viewBox %+v does not contain Grip corner %+v", view, box, c)
				}
			}
		}
	}

	// Verify miss line endpoints match placed landmark to target marker center.
	bikeDoc := loadBikeDoc(t, bikePath(query.StartBike()))
	brpPlaced := landmarkCentre(t, bikeDoc, "BRP")
	brpMiss := bikeDoc.Find(`line[data-target-miss="brp"]`)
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

func TestWebPackageUsesNoRawTrig(t *testing.T) {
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

	startPath := bikePath(query.StartBike())
	seatBRPOnly := bikeWith(func(q *query.Bike) { q.Target.BRP = document.Some(query.TargetPoint{XMm: -219, YMm: 450}) })
	cases := []struct {
		name          string
		path          string
		wantLandmarks []string
		wantTargets   []string
	}{
		{
			name: "bike",
			path: startPath,
			wantLandmarks: []string{
				"RearAxle", "RearContact", "BB", "SeatTubeTop",
				"BRP", "SitBones", "HeadTubeTop", "HandGrip",
				"FrontAxle", "FrontContact",
			},
			wantTargets: []string{"Target BRP", "Target Grip"},
		},
		{
			name:          "seat",
			path:          startPath + "&view.diagram=seat",
			wantLandmarks: []string{"RailPivot", "RailCenter", "BRP", "SitBones"},
			wantTargets:   []string{"Target BRP"},
		},
		{
			name:          "stem",
			path:          startPath + "&view.diagram=stem",
			wantLandmarks: []string{"HeadTubeTop", "CoverTop", "SpacerTop", "SteererClamp", "BarClamp", "HandGrip"},
			wantTargets:   []string{"Target Grip"},
		},
		{
			name:          "seat_brp_target",
			path:          bikePath(seatBRPOnly) + "&view.diagram=seat",
			wantLandmarks: []string{"SeatTubeTop", "RailPivot", "RailCenter", "BRP", "SitBones"},
			wantTargets:   []string{"Target BRP"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := loadBikeDoc(t, tc.path)
			// Every one of the 18 landmark dots + <title> tooltip stays in DOM.
			if n := doc.Find("svg.diagram .landmarks [data-landmark]").Length(); n != len(allLandmarks) {
				t.Fatalf("landmark count = %d, want %d", n, len(allLandmarks))
			}
			var gotLandmarks []string
			for _, name := range allLandmarks {
				g := doc.Find(fmt.Sprintf(`svg.diagram .landmarks [data-landmark=%q]`, name))
				if g.Length() != 1 {
					t.Fatalf("missing [data-landmark=%q]", name)
				}
				if g.Find("circle").Length() != 1 {
					t.Errorf("%s missing <circle>", name)
				}
				if title := strings.TrimSpace(g.Find("title").Text()); title != name {
					t.Errorf("%s <title> = %q, want %q", name, title, name)
				}
				if txt := g.Find("text"); txt.Length() == 1 {
					gotLandmarks = append(gotLandmarks, strings.TrimSpace(txt.Text()))
				}
			}
			if !slices.Equal(gotLandmarks, tc.wantLandmarks) {
				t.Errorf("visible landmark labels = %v, want %v", gotLandmarks, tc.wantLandmarks)
			}

			var gotTargets []string
			doc.Find("svg.diagram .target-labels text").Each(func(_ int, el *goquery.Selection) {
				gotTargets = append(gotTargets, strings.TrimSpace(el.Text()))
			})
			if !slices.Equal(gotTargets, tc.wantTargets) {
				t.Errorf("visible target labels = %v, want %v", gotTargets, tc.wantTargets)
			}

			doc.Find("svg.diagram text").Each(func(_ int, el *goquery.Selection) {
				if fs, ok := el.Attr("font-size"); ok {
					t.Errorf("text %q has font-size=%q; must use CSS rem", el.Text(), fs)
				}
			})
		})
	}

	// In view=bike, detail dots render smaller (r="3") and subdued.
	bikeDoc := loadBikeDoc(t, bikePath(query.StartBike()))
	for _, detail := range []string{"RailPivot", "RailCenter", "CoverTop", "SpacerTop", "SteererClamp", "BarClamp", "HeadTubeBottom", "LowerCupBottom"} {
		g := bikeDoc.Find(fmt.Sprintf(`svg.diagram .landmarks [data-landmark=%q]`, detail))
		if d, _ := g.Attr("data-landmark-detail"); d != "true" {
			t.Errorf("bike view %s data-landmark-detail = %q, want true", detail, d)
		}
		if r, _ := g.Find("circle").Attr("r"); r != "3" {
			t.Errorf("bike view detail %s circle r = %q, want 3", detail, r)
		}
	}
}

func TestDiagramZeroLabelCollisionsAndViewBoxContainment(t *testing.T) {
	// Build a reachable fitted URL so BRP == Target BRP and HandGrip == Target Grip.
	targetSetup := mustPlace(t, querytest.MustResolveBike(t, reachableSetup()))
	wantBrp := targetSetup.Saddle.BRP.Origin()
	wantGrip := targetSetup.Handlebar.HandGrip.Origin()
	fitted := reachableSetup()
	fitted.Target.BRP = document.Some(targetPoint(wantBrp))
	fitted.Target.Grip = document.Some(targetPoint(wantGrip))
	fittedURL := bikePath(fitted)
	setup := func(edit func(q *query.Bike)) string { return bikePath(bikeWith(edit)) }

	builds := []struct {
		name string
		base string
	}{
		{"default", setup(func(*query.Bike) {})},
		{"cleared_targets", setup(func(q *query.Bike) { q.Target = query.BikeTarget{} })},
		{"fitted_coincident", fittedURL},
		{"spacers_zero", setup(func(q *query.Bike) { q.Build.SpacersMm = 0 })},
		{"rail_offset_zero", setup(func(q *query.Bike) { q.Build.RailOffsetMm = document.Some(0.0) })},
		{"basis_fork", setup(func(q *query.Bike) { q.Build.Fork = query.BasisForkID })},
		{"swept_bar_short_stem", setup(func(q *query.Bike) {
			q.Build.Stem = "generic-40--6"
			q.Build.SpacersMm = 0
		})},
		{"xs_frame", setup(func(q *query.Bike) { q.Frame, q.Size = "otso-fenrir-stainless", "XS" })},
		{"xl_frame", setup(func(q *query.Bike) { q.Frame, q.Size = "otso-fenrir-stainless", "XL" })},
	}

	for _, b := range builds {
		for _, view := range []string{"bike", "seat", "stem"} {
			t.Run(b.name+"/"+view, func(t *testing.T) {
				doc := loadBikeDoc(t, b.base+"&view.diagram="+view)
				vb := parseViewBoxAttr(t, doc)
				upp := unitsPerPx(t, doc)
				viewW := vb.W / upp
				viewH := vb.H / upp

				// Pure Web 1.0 checks.
				if doc.Find("script").Length() != 0 {
					t.Errorf("unexpected <script> element")
				}
				doc.Find("[style]").Each(func(_ int, el *goquery.Selection) {
					if !el.Is("svg.diagram") {
						t.Errorf("unexpected inline style outside svg.diagram")
					}
				})

				type placedLabel struct {
					name   string
					box    screenBox
					ptPxX  float64
					ptPxY  float64
					leader *goquery.Selection
				}
				var placed []placedLabel

				recordLabel := func(name string, ptSVG svgPoint, textSel, leaderSel *goquery.Selection) {
					lx := parseFloatAttr(t, textSel, "x")
					ly := parseFloatAttr(t, textSel, "y")
					anchor, _ := textSel.Attr("text-anchor")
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
						if leaderSel.Length() != 1 {
							t.Errorf("displaced label %q (dist=%.1f px) missing .label-leader", name, dist)
						} else {
							x1 := parseFloatAttr(t, leaderSel, "x1")
							y1 := parseFloatAttr(t, leaderSel, "y1")
							if !near(x1, ptSVG.X, 0.05) || !near(y1, ptSVG.Y, 0.05) {
								t.Errorf("leader %q start (%.2f, %.2f) != point (%.2f, %.2f)", name, x1, y1, ptSVG.X, ptSVG.Y)
							}
						}
					} else if leaderSel.Length() != 0 {
						t.Errorf("undisplaced label %q (dist=%.1f px) emitted unexpected .label-leader", name, dist)
					}

					placed = append(placed, placedLabel{name: name, box: box, ptPxX: ptPxX, ptPxY: ptPxY, leader: leaderSel})
				}

				doc.Find("svg.diagram .landmarks [data-landmark]").Each(func(_ int, g *goquery.Selection) {
					txt := g.Find("text")
					if txt.Length() == 0 {
						return
					}
					name, _ := g.Attr("data-landmark")
					ptSVG := landmarkCentre(t, doc, name)
					recordLabel(name, ptSVG, txt, g.Find("line.label-leader"))
				})

				doc.Find("svg.diagram .target-labels [data-target-label-group]").Each(func(_ int, g *goquery.Selection) {
					txt := g.Find("text")
					if txt.Length() == 0 {
						return
					}
					kind, _ := g.Attr("data-target-label-group")
					marker := doc.Find(fmt.Sprintf(`[data-target-marker=%q]`, kind))
					tr, _ := marker.Attr("transform")
					var tx, ty float64
					if _, err := fmt.Sscanf(tr, "translate(%g %g)", &tx, &ty); err != nil {
						t.Fatalf("parse target transform %q: %v", tr, err)
					}
					recordLabel(strings.TrimSpace(txt.Text()), svgPoint{X: tx, Y: ty}, txt, g.Find("line.label-leader"))
				})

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
	// Place a rigid post in a real frame to get a tilted cradle in DynamicWorld.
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

	// Project only RailClampLocal and SaddleLocal PlacedNodes with no Build.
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

func TestDiagramSubMicronRearLimitRendersFailAndSurfacesSubmittedFit(t *testing.T) {
	// Place a bike at its rearward rail stop, then set Target BRP 5e-7 mm
	// further rearward at the same BRP height (inside (1e-9, 1e-6] mm). The evaluated outcome is
	// rear_limit, so the SVG Target BRP must render as "fail" (never green
	// "pass" from a local 1e-6 mm re-derivation) and the page must surface the
	// submitted-build status badge and Oval R.
	seedQuery := bikeOf(frameSpec{"otso-fenrir-stainless", "L", "sid_d1_110"})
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
	reqPath := bikePath(submitted)
	doc := loadBikeDoc(t, reqPath)

	if status, _ := doc.Find(`[data-target="brp"]`).Attr("data-target-status"); status != "fail" {
		t.Errorf("sub-micron rear_limit [data-target='brp'] data-target-status = %q, want fail", status)
	}
	if status, _ := doc.Find(`[data-target="grip"]`).Attr("data-target-status"); status != "pass" {
		t.Errorf("coincident [data-target='grip'] data-target-status = %q, want pass", status)
	}
	if status, _ := doc.Find(`[data-submitted-fit-status]`).Attr("data-submitted-fit-status"); status != string(fit.SubmittedRearLimit) {
		t.Errorf("[data-submitted-fit-status] = %q, want %q", status, fit.SubmittedRearLimit)
	}
	if got := strings.TrimSpace(doc.Find(`[data-metric="submitted-grip-r"]`).Text()); got != "0.00" {
		t.Errorf("[data-metric='submitted-grip-r'] = %q, want 0.00", got)
	}
	if got := strings.TrimSpace(doc.Find(`[data-metric="fit-grip-r"]`).Text()); got != "0.00" {
		t.Errorf("[data-metric='fit-grip-r'] = %q, want 0.00", got)
	}

	// BRP-only mode omits Oval R while still surfacing the submitted-build status badge.
	brpOnly := atStopQuery
	brpOnly.Target = query.BikeTarget{BRP: document.Some(targetPoint(tinyTarget))}
	brpOnlyPath := bikePath(brpOnly)
	brpOnlyDoc := loadBikeDoc(t, brpOnlyPath)
	if status, _ := brpOnlyDoc.Find(`[data-submitted-fit-status]`).Attr("data-submitted-fit-status"); status != string(fit.SubmittedRearLimit) {
		t.Errorf("brp-only [data-submitted-fit-status] = %q, want %q", status, fit.SubmittedRearLimit)
	}
	if brpOnlyDoc.Find(`[data-metric="submitted-grip-r"]`).Length() != 0 {
		t.Error("brp-only mode unexpectedly rendered [data-metric='submitted-grip-r']")
	}
}

// standardOval is the 10 x 20 mm, 60 degree grip oval these tests fit with.
func standardOval() fit.GripOval {
	oval, err := fit.NewGripOval(10, 20, 60)
	if err != nil {
		panic(err)
	}
	return oval
}
