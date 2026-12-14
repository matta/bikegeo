package web

import (
	"fmt"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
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

// evaluatedBuilds returns the evaluated build count internal/query reports for
// the /bike query q, formatted as the page shows it.
func evaluatedBuilds(t *testing.T, q query.Bike) string {
	t.Helper()
	r, err := querytest.MustResolveBike(t, q).Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate(%s): %v", document.Flatten(q).Encode(), err)
	}
	if r.Builds == nil {
		t.Fatalf("Evaluate(%s) ranks no builds", document.Flatten(q).Encode())
	}
	return strconv.Itoa(r.Builds.Evaluated)
}

// mustPlace assembles and places a resolved bike in DynamicWorld.
func mustPlace(t *testing.T, b query.ResolvedBike) assembly.Placement {
	t.Helper()
	build, err := b.Assemble()
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	return build.Place(bounds.Dynamic)
}

// withLegacyBuild is the build earlier slices defaulted to on /bike: the
// generic zero-setback post at its insertion, with both fit targets cleared.
// Tests that pin numbers for that build pass it explicitly.
func withLegacyBuild(q *query.Bike) {
	withLegacyPost(q)
	q.Target = query.BikeTarget{}
}

// withLegacyPost sets the zero-setback post at its insertion.
func withLegacyPost(q *query.Bike) {
	q.Build.Seatpost = "setback_0"
	q.Build.PostInsertMm = document.Some(180.576)
}

func TestRootRedirectsToCompare(t *testing.T) {
	for _, test := range []struct {
		path string
		want string
	}{
		{"/", query.CompareEntryURL()},
		{"/?top=5&bar_options=all", "/compare?top=5&bar_options=all"},
	} {
		req := httptest.NewRequest(http.MethodGet, test.path, nil)
		rec := httptest.NewRecorder()
		NewHandler().ServeHTTP(rec, req)

		if rec.Code != http.StatusPermanentRedirect {
			t.Errorf("GET %s status = %d, want %d", test.path, rec.Code, http.StatusPermanentRedirect)
		}
		if location := rec.Header().Get("Location"); location != test.want {
			t.Errorf("GET %s Location = %q, want %q", test.path, location, test.want)
		}
	}
}

func TestComparePageAndNavLinks(t *testing.T) {
	status, compareDoc := loadCompareDoc(t, "/compare", krampusXLFox34)
	if status != http.StatusOK {
		t.Fatalf("GET /compare status = %d, want 200", status)
	}
	if title := compareDoc.Find("h1").Text(); !strings.Contains(title, "bikegeo") {
		t.Errorf("/compare h1 = %q, want bikegeo branding", title)
	}
	compareCurrent := compareDoc.Find(`nav.site-nav a[aria-current="page"]`)
	if compareCurrent.Length() != 1 || strings.TrimSpace(compareCurrent.Text()) != "Compare" {
		t.Errorf("/compare current nav = %d %q, want 1 Compare", compareCurrent.Length(), compareCurrent.Text())
	}
	if href, _ := compareCurrent.Attr("href"); href != query.CompareEntryURL() {
		t.Errorf("/compare current nav href = %q, want %q", href, query.CompareEntryURL())
	}
	compareBikeLink := compareDoc.Find(fmt.Sprintf("nav.site-nav a[href=%q]", query.BikeEntryURL()))
	if compareBikeLink.Length() != 1 || strings.TrimSpace(compareBikeLink.Text()) != "Bike Inspector" {
		t.Errorf("/compare /bike nav = %d %q, want 1 Bike Inspector", compareBikeLink.Length(), compareBikeLink.Text())
	}

	bikeDoc := loadBikeDoc(t, bikePath(query.StartBike()))
	if title := bikeDoc.Find("h1").Text(); !strings.Contains(title, "bikegeo") {
		t.Errorf("bike h1 = %q, want bikegeo branding", title)
	}
	bikeCurrent := bikeDoc.Find(`nav.site-nav a[aria-current="page"]`)
	if bikeCurrent.Length() != 1 || strings.TrimSpace(bikeCurrent.Text()) != "Bike Inspector" {
		t.Errorf("bike current nav = %d %q, want 1 Bike Inspector", bikeCurrent.Length(), bikeCurrent.Text())
	}
	if href, _ := bikeCurrent.Attr("href"); href != query.BikeEntryURL() {
		t.Errorf("bike current nav href = %q, want %q", href, query.BikeEntryURL())
	}
	bikeCompareLink := bikeDoc.Find(fmt.Sprintf("nav.site-nav a[href=%q]", query.CompareEntryURL()))
	if bikeCompareLink.Length() != 1 || strings.TrimSpace(bikeCompareLink.Text()) != "Compare" {
		t.Errorf("bike /compare nav = %d %q, want 1 Compare", bikeCompareLink.Length(), bikeCompareLink.Text())
	}
}

func TestStemCloseUpDrawsStemBodyFromBarClamp(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(query.StartBike())+"&view.diagram=stem")
	bike := mustPlace(t, querytest.MustResolveBike(t, query.StartBike()))
	stemBody := doc.Find(`svg.diagram rect[data-component="stem-body"]`)
	if stemBody.Length() != 1 {
		t.Fatalf("expected 1 stem-body rect, got %d", stemBody.Length())
	}
	if x, _ := stemBody.Attr("x"); x != "-60.00" {
		t.Errorf("stem-body x = %q, want -60.00", x)
	}
	clamp := bike.Stem.BarClamp
	wantTransform := fmt.Sprintf("translate(%.2f %.2f) rotate(%.2f)",
		clamp.Origin().X(), -clamp.Origin().Y(), -float64(clamp.HeadingDeg()))
	if tf, _ := stemBody.Attr("transform"); tf != wantTransform {
		t.Errorf("stem-body transform = %q, want %q", tf, wantTransform)
	}
}

func TestUnknownPathReturnsNotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/nope", nil)
	rec := httptest.NewRecorder()
	NewHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /nope status = %d, want 404", rec.Code)
	}
}

func TestBikeWorkbenchRendersAndRespondsToForkQuery(t *testing.T) {
	forkQuery := bikeWith(func(q *query.Bike) {
		q.Build.Fork = "fox34_120-534x44"
		q.Build.LowerCupMm = document.Some(12.0)
		q.Settings.SagPct["fox34_120-534x44"] = 20
	})
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+bikePath(forkQuery), nil)
	rec := httptest.NewRecorder()
	NewHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /bike status = %d, want 200", rec.Code)
	}

	doc, err := goquery.NewDocumentFromReader(rec.Body)
	if err != nil {
		t.Fatalf("parse HTML: %v", err)
	}

	if got := strings.TrimSpace(doc.Find(`[data-metric="effective-a2c"]`).Text()); got != "510.0 mm" {
		t.Errorf("effective-a2c = %q, want 510.0 mm", got)
	}

	for _, name := range []string{
		"RearAxle", "RearContact", "BB", "SeatTubeTop",
		"RailPivot", "RailCenter", "BRP", "SitBones",
		"HeadTubeTop", "CoverTop", "SpacerTop", "SteererClamp", "BarClamp", "HandGrip",
		"HeadTubeBottom", "LowerCupBottom", "FrontAxle", "FrontContact",
	} {
		sel := fmt.Sprintf(`svg.diagram [data-landmark="%s"]`, name)
		if doc.Find(sel).Length() != 1 {
			t.Errorf("expected 1 element matching %s, got %d", sel, doc.Find(sel).Length())
		}
	}

	for _, comp := range []string{"upper-cover", "spacers", "steerer-clamp", "stem-body", "seatpost-clamp", "saddle-rail"} {
		sel := fmt.Sprintf(`svg.diagram rect[data-component="%s"]`, comp)
		if doc.Find(sel).Length() != 1 {
			t.Errorf("expected 1 element matching %s, got %d", sel, doc.Find(sel).Length())
		}
	}

	// Verify the ground line matches the placed RearContact/FrontContact landmarks from assembly.
	parsed := querytest.MustResolveBike(t, forkQuery)
	bike := mustPlace(t, parsed)
	placed := bike.Frameset
	wantGroundY := fmt.Sprintf("%.2f", -placed.RearTireContact.Origin().Y())
	groundLine := doc.Find(`svg.diagram line[data-element="ground-line"]`)
	if groundLine.Length() != 1 {
		t.Fatalf("expected 1 ground-line element, got %d", groundLine.Length())
	}
	if y1, _ := groundLine.Attr("y1"); y1 != wantGroundY {
		t.Errorf("ground-line y1 = %q, want %q", y1, wantGroundY)
	}
	if y2, _ := groundLine.Attr("y2"); y2 != wantGroundY {
		t.Errorf("ground-line y2 = %q, want %q", y2, wantGroundY)
	}

	if got := strings.TrimSpace(doc.Find(`[data-metric="frame-pitch"]`).Text()); got != fmt.Sprintf("%+.2f°", placed.PitchDeg()) {
		t.Errorf("frame-pitch = %q, want %+.2f°", got, placed.PitchDeg())
	}
	if got := strings.TrimSpace(doc.Find(`[data-metric="leveled-hta"]`).Text()); got != fmt.Sprintf("%.2f°", placed.LeveledHeadTubeAngleDeg()) {
		t.Errorf("leveled-hta = %q, want %.2f°", got, placed.LeveledHeadTubeAngleDeg())
	}
	if got := strings.TrimSpace(doc.Find(`[data-metric="leveled-sta"]`).Text()); got != fmt.Sprintf("%.2f°", placed.LeveledSeatTubeAngleDeg()) {
		t.Errorf("leveled-sta = %q, want %.2f°", got, placed.LeveledSeatTubeAngleDeg())
	}
	wantPostTop := fmt.Sprintf("%.1f mm", bike.SeatAxisToPostTopMm())
	if got := strings.TrimSpace(doc.Find(`[data-metric="seat-axis-post-top"]`).Text()); got != wantPostTop {
		t.Errorf("seat-axis-post-top = %q, want %s", got, wantPostTop)
	}
	wantSaddleHeight := fmt.Sprintf("%.1f mm", bike.BRPHeightMm())
	if got := strings.TrimSpace(doc.Find(`[data-metric="brp-height"]`).Text()); got != wantSaddleHeight {
		t.Errorf("brp-height = %q, want %s", got, wantSaddleHeight)
	}
	wantBrpGripDist := fmt.Sprintf("%.1f mm", bike.BrpToGripDistMm())
	if got := strings.TrimSpace(doc.Find(`[data-metric="brp-grip-dist"]`).Text()); got != wantBrpGripDist {
		t.Errorf("brp-grip-dist = %q, want %s", got, wantBrpGripDist)
	}
	wantSitBonesGripRise := fmt.Sprintf("%+.1f mm", bike.SitBonesToGripRiseMm())
	if got := strings.TrimSpace(doc.Find(`[data-metric="sitbones-grip-rise"]`).Text()); got != wantSitBonesGripRise {
		t.Errorf("sitbones-grip-rise = %q, want %s", got, wantSitBonesGripRise)
	}

	basis, err := parsed.BasisFrameset()
	if err != nil {
		t.Fatalf("BasisFrameset: %v", err)
	}
	if got := strings.TrimSpace(doc.Find(`[data-metric="delta-pitch"]`).Text()); got != fmt.Sprintf("%+.2f°", placed.PitchDeltaDeg(basis)) {
		t.Errorf("delta-pitch = %q, want %+.2f°", got, placed.PitchDeltaDeg(basis))
	}

	for _, name := range []string{"seat-tube", "seatstay", "saddle-profile", "handlebar-rise-sweep"} {
		sel := fmt.Sprintf(`svg.diagram line[data-segment="%s"][data-illustrative="true"]`, name)
		if doc.Find(sel).Length() != 1 {
			t.Errorf("expected 1 illustrative segment matching %s, got %d", sel, doc.Find(sel).Length())
		}
	}
	if _, hasIll := doc.Find(`svg.diagram line[data-segment="head-tube"]`).Attr("data-illustrative"); hasIll {
		t.Errorf("head-tube should not be marked data-illustrative")
	}

	if n := doc.Find(`script, table.trace-table, [data-step-inspector], [data-step-id], .trace-steps, .step-frames`).Length(); n != 0 {
		t.Errorf("found %d construction-trace or script elements, want none", n)
	}
	for _, sel := range []string{`g[data-element="world-axes"]`, `g.component-outlines`, `form.controls[method="get"] button[type="submit"]`} {
		if doc.Find(sel).Length() != 1 {
			t.Errorf("expected 1 element matching %s, got %d", sel, doc.Find(sel).Length())
		}
	}
	if doc.Find("svg.diagram").Length() != 1 {
		t.Errorf("expected 1 svg.diagram, got %d", doc.Find("svg.diagram").Length())
	}
}

// A fork switch carries no previous fork: the A2C and cup a query leaves
// unset follow the chosen fork, and the page shows them as placeholders.
func TestBikeWorkbenchForkSwitchAndBasisFork(t *testing.T) {
	cases := []struct {
		name            string
		path            string
		wantCode        int
		wantA2C         string
		wantA2cValue    string
		wantA2cHint     string
		wantSagPath     string
		wantSagValue    string
		wantCupHint     string
		wantDelta       string
		wantBasisInputs bool
	}{
		{
			name: "a switch to the rigid fork leaves the old fork's sag unused",
			path: bikePathNoSags(bikeWith(func(q *query.Bike) {
				q.Build.Fork = "lithic_carbon_mountain-495x44"
				q.Settings.SagPct["fox34_120-534x44"] = 20
			})),
			wantCode:    http.StatusOK,
			wantA2C:     "495.0 mm",
			wantA2cHint: "495",
			wantCupHint: "12",
		},
		{
			name: "the SID D1 100 takes its own A2C at its 15% sag",
			path: bikePathNoSags(bikeWith(func(q *query.Bike) {
				q.Build.Fork = "sid_d1_100"
				q.Settings.SagPct["sid_d1_100"] = 15
			})),
			wantCode:     http.StatusOK,
			wantA2C:      "489.5 mm",
			wantA2cHint:  "504.5",
			wantSagPath:  "settings.sag_pct.sid_d1_100",
			wantSagValue: "15",
			wantCupHint:  "12",
		},
		{
			name: "the SID D1 110 honors a fractional measured sag",
			path: bikePathNoSags(bikeWith(func(q *query.Bike) {
				q.Build.Fork = "sid_d1_110"
				q.Settings.SagPct["sid_d1_110"] = 14.5
			})),
			wantCode:     http.StatusOK,
			wantA2C:      "498.6 mm",
			wantA2cHint:  "514.5",
			wantSagPath:  "settings.sag_pct.sid_d1_110",
			wantSagValue: "14.5",
			wantCupHint:  "12",
		},
		{
			name: "a SID honors an explicit zero sag",
			path: bikePathNoSags(bikeWith(func(q *query.Bike) {
				q.Build.Fork = "sid_d1_100"
				q.Settings.SagPct["sid_d1_100"] = 0
			})),
			wantCode:     http.StatusOK,
			wantA2C:      "504.5 mm",
			wantA2cHint:  "504.5",
			wantSagPath:  "settings.sag_pct.sid_d1_100",
			wantSagValue: "0",
			wantCupHint:  "12",
		},
		{
			name: "a typed A2C survives and takes the sag",
			path: bikePathNoSags(bikeWith(func(q *query.Bike) {
				q.Build.Fork = "sid_d1_100"
				q.Build.ForkA2cMm = document.Some(520.0)
				q.Settings.SagPct["sid_d1_100"] = 25
			})),
			wantCode:     http.StatusOK,
			wantA2C:      "495.0 mm",
			wantA2cValue: "520",
			wantSagPath:  "settings.sag_pct.sid_d1_100",
			wantSagValue: "25",
			wantCupHint:  "12",
		},
		{
			name: "a sag for a rigid fork is rejected",
			path: bikePathNoSags(bikeWith(func(q *query.Bike) {
				q.Build.Fork = "lithic_carbon_mountain-495x44"
				q.Settings.SagPct["lithic_carbon_mountain-495x44"] = 20
			})),
			wantCode: http.StatusBadRequest,
		},
		{
			name:            "the basis fork takes the chart's A2C and no cup",
			path:            BikePage{Query: query.StartBike().WithBasisFork()}.URL(),
			wantCode:        http.StatusOK,
			wantA2C:         "495.0 mm",
			wantDelta:       "+0.00°",
			wantBasisInputs: true,
		},
		{
			name: "a switch from the basis fork to a Fox 34 takes the Fox 34's A2C and the frame's cup",
			path: bikePathNoSags(bikeWith(func(q *query.Bike) {
				q.Build.Fork = "fox34_120-534x44"
				q.Settings.SagPct["fox34_120-534x44"] = 20
			})),
			wantCode:     http.StatusOK,
			wantA2C:      "510.0 mm",
			wantA2cHint:  "534",
			wantSagPath:  "settings.sag_pct.fox34_120-534x44",
			wantSagValue: "20",
			wantCupHint:  "12",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+tc.path, nil)
			rec := httptest.NewRecorder()
			NewHandler().ServeHTTP(rec, req)
			if rec.Code != tc.wantCode {
				t.Fatalf("GET %s status = %d, want %d (body: %s)", tc.path, rec.Code, tc.wantCode, rec.Body.String())
			}
			if tc.wantCode != http.StatusOK {
				return
			}
			doc, err := goquery.NewDocumentFromReader(rec.Body)
			if err != nil {
				t.Fatalf("parse HTML: %v", err)
			}
			if got := strings.TrimSpace(doc.Find(`[data-metric="effective-a2c"]`).Text()); got != tc.wantA2C {
				t.Errorf("effective-a2c = %q, want %q", got, tc.wantA2C)
			}
			if doc.Find(`[name^="prev_"]`).Length() != 0 {
				t.Error("form carries a prev_* field")
			}
			a2c, cup := doc.Find(`#ctrl-fork-a2c`), doc.Find(`#ctrl-cup`)
			if tc.wantBasisInputs {
				for _, input := range []*goquery.Selection{a2c, cup} {
					if name, ok := input.Attr("name"); ok {
						t.Errorf("basis fork input submits as %q, want no name", name)
					}
				}
			} else {
				if got, _ := a2c.Attr("value"); got != tc.wantA2cValue {
					t.Errorf("A2C value = %q, want %q", got, tc.wantA2cValue)
				}
				if got, _ := a2c.Attr("placeholder"); got != tc.wantA2cHint {
					t.Errorf("A2C placeholder = %q, want %q", got, tc.wantA2cHint)
				}
				if got, _ := cup.Attr("value"); got != "" {
					t.Errorf("cup value = %q, want unset", got)
				}
				if got, _ := cup.Attr("placeholder"); got != tc.wantCupHint {
					t.Errorf("cup placeholder = %q, want %q", got, tc.wantCupHint)
				}
			}
			sags := doc.Find(`input[name^="settings.sag_pct."]`)
			if tc.wantSagPath == "" {
				if sags.Length() != 0 {
					t.Errorf("rendered %d sag inputs, want none", sags.Length())
				}
			} else if name, _ := sags.Attr("name"); sags.Length() != 1 || name != tc.wantSagPath || sags.AttrOr("value", "") != tc.wantSagValue {
				t.Errorf("sag inputs = %d, first %q = %q; want one %s = %q", sags.Length(), name, sags.AttrOr("value", ""), tc.wantSagPath, tc.wantSagValue)
			}
			if tc.wantDelta != "" {
				if got := strings.TrimSpace(doc.Find(`[data-metric="delta-pitch"]`).Text()); got != tc.wantDelta {
					t.Errorf("delta-pitch = %q, want %q", got, tc.wantDelta)
				}
				selectedOpt := doc.Find(`select[name="build.fork"] option[selected]`)
				if val, _ := selectedOpt.Attr("value"); val != query.BasisForkID {
					t.Errorf("basis fork selected fork option = %q, want %q", val, query.BasisForkID)
				}
			}
		})
	}
}

func TestBikeWorkbenchCockpitControlsUpdateBuild(t *testing.T) {
	cockpitQuery := bikeWith(func(q *query.Bike) {
		q.Build.Fork = "sid_d1_100"
		q.Build.ForkA2cMm = document.Some(515.0)
		q.Build.LowerCupMm = document.Some(10.0)
		q.Settings.SagPct["sid_d1_100"] = 20
		q.Build.SpacersMm = 25
		q.Build.Stem = "generic-80-+7"
		q.Build.Seatpost = "setback_25"
		q.Build.PostInsertMm = document.Some(150.0)
		q.Build.RailOffsetMm = document.Some(-10.0)
		q.Settings.SaddleTopPitchDeg = -7
	})
	path := bikePath(cockpitQuery)
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+path, nil)
	rec := httptest.NewRecorder()
	NewHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want 200 (body: %s)", path, rec.Code, rec.Body.String())
	}
	doc, err := goquery.NewDocumentFromReader(rec.Body)
	if err != nil {
		t.Fatalf("parse HTML: %v", err)
	}

	if errs := doc.Find("#form-error").Length(); errs != 0 {
		t.Errorf("expected no #form-error on valid build, got %d", errs)
	}
	if invalid := doc.Find("[aria-invalid]").Length(); invalid != 0 {
		t.Errorf("expected no [aria-invalid] on valid build, got %d", invalid)
	}

	parsedBike := querytest.MustResolveBike(t, cockpitQuery)
	bike := mustPlace(t, parsedBike)

	for _, metric := range []struct {
		key  string
		want string
	}{
		{"effective-a2c", fmt.Sprintf("%.1f mm", bike.Frameset.EffectiveA2cMm)},
		{"frame-pitch", fmt.Sprintf("%+.2f°", bike.Frameset.PitchDeg())},
		{"seat-axis-post-top", fmt.Sprintf("%.1f mm", bike.SeatAxisToPostTopMm())},
		{"brp-height", fmt.Sprintf("%.1f mm", bike.BRPHeightMm())},
		{"brp-grip-dist", fmt.Sprintf("%.1f mm", bike.BrpToGripDistMm())},
		{"sitbones-grip-rise", fmt.Sprintf("%+.1f mm", bike.SitBonesToGripRiseMm())},
	} {
		got := strings.TrimSpace(doc.Find(fmt.Sprintf(`[data-metric="%s"]`, metric.key)).Text())
		if got != metric.want {
			t.Errorf("metric %s = %q, want %q", metric.key, got, metric.want)
		}
	}

	if w, _ := doc.Find(`svg.diagram rect[data-component="stem-body"]`).Attr("width"); w != "80.00" {
		t.Errorf("stem-body width = %q, want 80.00", w)
	}
	if w, _ := doc.Find(`svg.diagram rect[data-component="spacers"]`).Attr("width"); w != "25.00" {
		t.Errorf("spacers width = %q, want 25.00", w)
	}

	for name, want := range map[string]string{
		"build.fork_a2c_mm":             "515",
		"build.lower_cup_mm":            "10",
		"settings.sag_pct.sid_d1_100":   "20",
		"build.spacers_mm":              "25",
		"build.post_insert_mm":          "150",
		"build.rail_offset_mm":          "-10",
		"settings.saddle_top_pitch_deg": "-7",
	} {
		got, _ := doc.Find(fmt.Sprintf(`input[name="%s"]`, name)).Attr("value")
		if got != want {
			t.Errorf("input[name=%q] value = %q, want %q", name, got, want)
		}
	}
	if got, _ := doc.Find(`select[name="build.stem"] option[selected]`).Attr("value"); got != "generic-80-+7" {
		t.Errorf("select[name=build.stem] selected = %q, want generic-80-+7", got)
	}
	if got, _ := doc.Find(`select[name="build.seatpost"] option[selected]`).Attr("value"); got != "setback_25" {
		t.Errorf("select[name=post] selected = %q, want setback_25", got)
	}
	if got := strings.TrimSpace(doc.Find(`[data-metric="post-setback"]`).Text()); got != "25.0 mm" {
		t.Errorf("metric post-setback = %q, want 25.0 mm", got)
	}

	labels := doc.Find("form.controls label")
	if labels.Length() != 22 {
		t.Errorf("form label count = %d, want 22", labels.Length())
	}
	labels.Each(func(_ int, lbl *goquery.Selection) {
		forID, ok := lbl.Attr("for")
		if !ok || forID == "" {
			t.Errorf("label %q missing for attribute", strings.TrimSpace(lbl.Text()))
			return
		}
		if doc.Find("#"+forID).Length() != 1 {
			t.Errorf("label for=%q does not match exactly 1 control", forID)
		}
	})
}

// TestBikeFormHasEveryQueryField checks that the /bike form has an input for
// every field of a bike query, and that the error page for a rejected value
// echoes its raw text and marks it invalid. The base query picks a suspension
// fork that is not the frame's basis fork, whose cup and A2C inputs have no
// name.
func TestBikeFormHasEveryQueryField(t *testing.T) {
	const forkID = "fox34_120-534x44"
	base := bikeWith(func(q *query.Bike) {
		q.Build.Fork = forkID
		q.Settings.SagPct[forkID] = 50
	})
	for _, path := range queryFieldPaths(t, query.Bike{}, []string{forkID}) {
		t.Run(path, func(t *testing.T) {
			if n := loadBikeDoc(t, bikePath(base)).Find(fmt.Sprintf(`form [name=%q]`, path)).Length(); n != 1 {
				t.Errorf("form has %d controls named %s, want 1", n, path)
			}
			rejected := document.Flatten(querytest.BikeWithEntrySags(base))
			rejected.Set(path, rejectedFieldText)
			doc := loadBikeDocStatus(t, "/bike?"+rejected.Encode(), http.StatusBadRequest)
			assertFieldRejected(t, doc, path)
		})
	}
}

func TestBikeWorkbenchRejectsInvalidQuery(t *testing.T) {
	// One rejection found while decoding the query and one found when the
	// bike is evaluated; the rules themselves are tested in internal/query
	// and internal/document.
	cases := []struct {
		path  string
		value string
	}{
		{"build.lower_cup_mm", "NaN"},
		{"build.post_insert_mm", "290.5"},
	}

	for _, tc := range cases {
		query := "/bike?" + tc.path + "=" + tc.value
		t.Run(query, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+withStart(query), nil)
			rec := httptest.NewRecorder()
			NewHandler().ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("GET %s status = %d, want 400", query, rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
				t.Fatalf("Content-Type = %q, want text/html", ct)
			}

			doc, err := goquery.NewDocumentFromReader(rec.Body)
			if err != nil {
				t.Fatalf("parse HTML: %v", err)
			}
			banner := doc.Find(`#form-error[role="alert"]`)
			if banner.Length() != 1 || strings.TrimSpace(banner.Text()) == "" {
				t.Fatalf("expected non-empty #form-error[role=alert], got %d", banner.Length())
			}
			if doc.Find("svg.diagram").Length() != 0 {
				t.Errorf("expected no svg.diagram on HTTP 400 response")
			}
			if doc.Find(`#form-error [data-preset="error-reset"]`).Length() != 1 {
				t.Errorf("missing error-reset link in #form-error")
			}

			invalidEls := doc.Find(`[aria-invalid="true"]`)
			if invalidEls.Length() != 1 {
				t.Fatalf("expected 1 [aria-invalid=true] element, got %d", invalidEls.Length())
			}
			if !strings.Contains(banner.Text(), tc.path) {
				t.Errorf("error %q does not name %s", strings.TrimSpace(banner.Text()), tc.path)
			}
			target := doc.Find(fmt.Sprintf(`[name="%s"]`, tc.path))
			if inv, _ := target.Attr("aria-invalid"); inv != "true" {
				t.Errorf("[name=%q] aria-invalid = %q, want true", tc.path, inv)
			}
			if desc, _ := target.Attr("aria-describedby"); desc != "form-error" {
				t.Errorf("[name=%q] aria-describedby = %q, want form-error", tc.path, desc)
			}
			if _, ro := target.Attr("readonly"); ro {
				t.Errorf("invalid field [name=%q] must not be readonly", tc.path)
			}
			if val, _ := target.Attr("value"); val != tc.value {
				t.Errorf("input[name=%q] value = %q, want %q", tc.path, val, tc.value)
			}
		})
	}
}

// Each optional field's reset link is the page's URL without that field, and
// a field the URL leaves unset has no reset link.
func TestBikeWorkbenchResetLinksDropTheirField(t *testing.T) {
	paths := []string{"build.fork_a2c_mm", "build.lower_cup_mm", "build.post_insert_mm", "build.rail_offset_mm"}
	path := bikePath(bikeWith(func(q *query.Bike) {
		q.Build.ForkA2cMm = document.Some(500.0)
		q.Build.LowerCupMm = document.Some(13.0)
		q.Build.PostInsertMm = document.Some(170.0)
		q.Build.RailOffsetMm = document.Some(2.0)
	})) + "&view.diagram=seat"
	u, err := url.Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	doc := loadBikeDoc(t, path)
	for _, field := range paths {
		link := doc.Find(fmt.Sprintf(`a.field-reset[data-reset=%q]`, field))
		if link.Length() != 1 {
			t.Errorf("%s: %d reset links, want 1", field, link.Length())
			continue
		}
		got := hrefQuery(t, doc, fmt.Sprintf(`a.field-reset[data-reset=%q]`, field))
		want := maps.Clone(u.Query())
		delete(want, field)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s reset link query = %v, want the page's query without it", field, got)
		}
		next := loadBikeDoc(t, link.AttrOr("href", ""))
		if input := next.Find(fmt.Sprintf(`input[name=%q]`, field)); input.AttrOr("value", "") != "" || input.AttrOr("placeholder", "") == "" {
			t.Errorf("%s after reset: value %q placeholder %q, want unset with a placeholder", field, input.AttrOr("value", ""), input.AttrOr("placeholder", ""))
		}
	}
	if n := loadBikeDoc(t, bikePath(query.StartBike())).Find("a.field-reset").Length(); n != 0 {
		t.Errorf("starting page renders %d reset links for unset fields, want 0", n)
	}
}

func TestBikeWorkbenchAcceptsSeatpostInsertionLimits(t *testing.T) {
	for _, insertion := range []float64{100, 290} {
		extension := strconv.FormatFloat(insertion, 'f', -1, 64)
		t.Run(extension, func(t *testing.T) {
			path := bikePath(bikeWith(func(q *query.Bike) {
				q.Build.Seatpost = "setback_0"
				q.Build.PostInsertMm = document.Some(insertion)
			}))
			req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+path, nil)
			rec := httptest.NewRecorder()
			NewHandler().ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("extension %s returned %d, want 200", extension, rec.Code)
			}
			doc, err := goquery.NewDocumentFromReader(rec.Body)
			if err != nil {
				t.Fatalf("parse HTML: %v", err)
			}
			input := doc.Find(`input[name="build.post_insert_mm"]`)
			for attr, want := range map[string]string{"min": "100", "max": "290", "value": extension} {
				if got, _ := input.Attr(attr); got != want {
					t.Errorf("seatpost insertion %s = %q, want %q", attr, got, want)
				}
			}
		})
	}
}

func TestBuildBikeViewUsesPlacedDimensions(t *testing.T) {
	bikeQuery := bikeWith(func(q *query.Bike) {
		q.Build.Fork = "fox34_120-534x44"
		q.Build.LowerCupMm = document.Some(12.0)
		q.Settings.SagPct["fox34_120-534x44"] = 20
		q.Build.Seatpost = "setback_15"
		q.Build.PostInsertMm = document.Some(160.0)
		q.Build.RailOffsetMm = document.Some(8.0)
		q.Settings.SaddleTopPitchDeg = -6.5
		q.Build.SpacersMm = 15
		q.Build.Stem = "generic-70-+6"
	})
	q := document.Flatten(querytest.BikeWithEntrySags(bikeQuery))
	parsed := querytest.MustResolveBike(t, bikeQuery)
	page := BikePage{Query: parsed.Query}
	customWheels := assembly.WheelSetup{RadiusMm: 340.0}
	parsed.Params.WheelRadiusMm = customWheels.RadiusMm

	res, err := parsed.Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	bike := res.Placement
	basis, err := parsed.BasisFrameset()
	if err != nil {
		t.Fatalf("BasisFrameset: %v", err)
	}

	view := buildBikeView(q, page, parsed, res, basis)

	if view.WheelRadiusMm != customWheels.RadiusMm {
		t.Errorf("view.WheelRadiusMm = %.1f, want placed radius %.1f (not catalog %.1f)", view.WheelRadiusMm, customWheels.RadiusMm, catalog.WheelRadiusMm())
	}
	if wantGroundY := -bike.Frameset.RearTireContact.Origin().Y(); !near(view.GroundY1, wantGroundY, 1e-12) {
		t.Errorf("view.GroundY1 = %.6f, want %.6f", view.GroundY1, wantGroundY)
	}
	if gotSpan := view.GroundY1 - view.RearAxleSVG.Y; !near(gotSpan, customWheels.RadiusMm, 1e-9) {
		t.Errorf("ground-to-axle span = %.6f, want %.6f", gotSpan, customWheels.RadiusMm)
	}
	if view.LowerCupMm != bike.Settings.LowerCupMm {
		t.Errorf("view.LowerCupMm = %.1f, want %.1f", view.LowerCupMm, bike.Settings.LowerCupMm)
	}
	if view.SagPct != bike.Settings.SagPct {
		t.Errorf("view.SagPct = %.1f, want %.1f", view.SagPct, bike.Settings.SagPct)
	}
	if view.EffectiveA2cMm != bike.Frameset.EffectiveA2cMm {
		t.Errorf("view.EffectiveA2cMm = %.1f, want %.1f", view.EffectiveA2cMm, bike.Frameset.EffectiveA2cMm)
	}
	reset := func(path string) string {
		without := maps.Clone(q)
		delete(without, path)
		return bikeURL(without)
	}
	wantForm := bikeFormValues{
		ForkA2c:          formField{Name: "build.fork_a2c_mm", Placeholder: "534"},
		Cup:              formField{Name: "build.lower_cup_mm", Value: "12", ResetURL: reset("build.lower_cup_mm")},
		SagInputs:        []sagInput{{ForkID: "fox34_120-534x44", Label: "Fox Float 34 120mm, 44 mm rake", Name: "settings.sag_pct.fox34_120-534x44", Value: "20"}},
		Spacers:          formField{Name: "build.spacers_mm", Value: "15"},
		PostInsert:       formField{Name: "build.post_insert_mm", Value: "160", ResetURL: reset("build.post_insert_mm")},
		RailOffset:       formField{Name: "build.rail_offset_mm", Value: "8", ResetURL: reset("build.rail_offset_mm")},
		SaddleTopPitch:   formField{Name: "settings.saddle_top_pitch_deg", Value: "-6.5"},
		HandlebarHeading: formField{Name: "settings.handlebar_heading_deg", Value: "0"},
		BrpX:             formField{Name: "target.brp.x_mm", Value: "-216.3"},
		BrpY:             formField{Name: "target.brp.y_mm", Value: "722.4"},
		GripX:            formField{Name: "target.grip.x_mm", Value: "453.8"},
		GripY:            formField{Name: "target.grip.y_mm", Value: "743"},
		GripOvalMinor:    formField{Name: "settings.grip_oval.semi_minor_mm", Value: "10"},
		GripOvalMajor:    formField{Name: "settings.grip_oval.semi_major_mm", Value: "20"},
		GripOvalHeading:  formField{Name: "settings.grip_oval.major_axis_heading_deg", Value: "60"},
	}
	if !reflect.DeepEqual(view.Form, wantForm) {
		t.Errorf("view.Form = %+v, want %+v", view.Form, wantForm)
	}

	basisURL, err := url.Parse(view.BasisForkURL)
	if err != nil {
		t.Fatalf("parse BasisForkURL %q: %v", view.BasisForkURL, err)
	}
	basisDecoded := decodeHref(t, view.BasisForkURL)
	if want := parsed.Query.WithBasisFork(); !reflect.DeepEqual(basisDecoded.Query, want) {
		t.Errorf("decoded BasisForkURL = %+v, want %+v", basisDecoded.Query, want)
	}
	if basisURL.Query().Has("build.fork_a2c_mm") || basisURL.Query().Has("build.lower_cup_mm") {
		t.Errorf("BasisForkURL %s carries a fork A2C or cup", view.BasisForkURL)
	}
	resolved, err := basisDecoded.Query.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	if resolved.ForkID != query.BasisForkID || resolved.Params.ForkA2cMm != parsed.Frame.BasisFork.BasisA2cMm() ||
		resolved.Params.LowerCupMm != parsed.Frame.BasisLowerCup.StackMm || resolved.SagPct() != 0 {
		t.Errorf("decoded basis build = fork %q a2c %v cup %v sag %v", resolved.ForkID, resolved.Params.ForkA2cMm, resolved.Params.LowerCupMm, resolved.SagPct())
	}
	if p := resolved.Params; p.SpacersMm != 15 || p.StemLengthMm != 70 || p.StemAngleDeg != 6 || p.PostInsertMm != 160 {
		t.Errorf("decoded basis build lost the cockpit: params %+v", p)
	}
}

func TestFormatFormFloat(t *testing.T) {
	if got := formatFormFloat(math.Copysign(0, -1)); got != "0.0" {
		t.Errorf("formatFormFloat(-0.0) = %q, want 0.0", got)
	}
	if got := formatFormFloat(12.5000000001); got != "12.5000000001" {
		t.Errorf("formatFormFloat(12.5000000001) = %q, want 12.5000000001", got)
	}
}

func serializeForm(t *testing.T, form *goquery.Selection) url.Values {
	t.Helper()
	if form.Length() != 1 {
		t.Fatalf("expected 1 form, got %d", form.Length())
	}
	vals := url.Values{}
	form.Find("input, select, textarea").Each(func(_ int, el *goquery.Selection) {
		if _, disabled := el.Attr("disabled"); disabled {
			return
		}
		if el.ParentsFiltered("fieldset[disabled]").Length() > 0 {
			return
		}
		name, hasName := el.Attr("name")
		if !hasName || name == "" {
			return
		}
		switch goquery.NodeName(el) {
		case "select":
			opt := el.Find("option[selected]").First()
			if opt.Length() == 0 {
				opt = el.Find("option:not([disabled])").First()
			}
			if opt.Length() == 0 {
				return
			}
			if _, disabled := opt.Attr("disabled"); disabled {
				return
			}
			val, _ := opt.Attr("value")
			vals.Add(name, val)
		case "textarea":
			vals.Add(name, el.Text())
		default:
			typ, _ := el.Attr("type")
			switch strings.ToLower(typ) {
			case "submit", "button", "reset", "image":
				return
			case "checkbox", "radio":
				if _, checked := el.Attr("checked"); !checked {
					return
				}
			}
			val, _ := el.Attr("value")
			vals.Add(name, val)
		}
	})
	return vals
}

func submitForm(t *testing.T, doc *goquery.Document, override map[string]string) (*httptest.ResponseRecorder, *goquery.Document) {
	t.Helper()
	form := doc.Find("form.controls")
	if form.Length() != 1 {
		t.Fatalf("expected 1 form.controls, got %d", form.Length())
	}
	action, ok := form.Attr("action")
	if !ok || action == "" {
		action = "/bike"
	}
	vals := serializeForm(t, form)
	for k, v := range override {
		vals.Set(k, v)
	}
	target := "http://127.0.0.1:8080" + action + "?" + vals.Encode()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	rec := httptest.NewRecorder()
	NewHandler().ServeHTTP(rec, req)

	nextDoc, err := goquery.NewDocumentFromReader(rec.Body)
	if err != nil {
		t.Fatalf("parse response HTML for %s: %v", target, err)
	}
	return rec, nextDoc
}

func collectMetrics(doc *goquery.Document) map[string]string {
	metrics := map[string]string{}
	doc.Find("[data-metric]").Each(func(_ int, el *goquery.Selection) {
		if key, ok := el.Attr("data-metric"); ok {
			metrics[key] = strings.TrimSpace(el.Text())
		}
	})
	return metrics
}

func loadBikeDoc(t *testing.T, path string) *goquery.Document {
	t.Helper()
	return loadBikeDocStatus(t, path, http.StatusOK)
}

func loadBikeDocStatus(t *testing.T, path string, wantStatus int) *goquery.Document {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+withStart(path), nil)
	rec := httptest.NewRecorder()
	NewHandler().ServeHTTP(rec, req)
	if rec.Code != wantStatus {
		t.Fatalf("GET %s status = %d, want %d (body: %s)", path, rec.Code, wantStatus, rec.Body.String())
	}
	doc, err := goquery.NewDocumentFromReader(rec.Body)
	if err != nil {
		t.Fatalf("parse HTML for %s: %v", path, err)
	}
	return doc
}

func assertUnchangedSubmitIdempotent(t *testing.T, label string, doc *goquery.Document) *goquery.Document {
	t.Helper()
	wantMetrics := collectMetrics(doc)
	wantForm := serializeForm(t, doc.Find("form.controls"))

	rec, nextDoc := submitForm(t, doc, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s unchanged submit status = %d, want 200 (body: %s)", label, rec.Code, rec.Body.String())
	}
	gotMetrics := collectMetrics(nextDoc)
	if !maps.Equal(gotMetrics, wantMetrics) {
		t.Errorf("%s unchanged submit changed metrics:\n got: %v\nwant: %v", label, gotMetrics, wantMetrics)
	}
	gotForm := serializeForm(t, nextDoc.Find("form.controls"))
	if gotForm.Encode() != wantForm.Encode() {
		t.Errorf("%s unchanged submit changed form values:\n got: %s\nwant: %s", label, gotForm.Encode(), wantForm.Encode())
	}
	return nextDoc
}

func TestBikeWorkbenchFormRoundTripPreservesEveryBuild(t *testing.T) {
	// 1. Default build.
	defaultDoc := loadBikeDoc(t, bikePath(query.StartBike()))
	assertUnchangedSubmitIdempotent(t, "default build", defaultDoc)

	// 2. Follow Chart Basis Fork preset from default build.
	basisHref, ok := defaultDoc.Find(`a[data-preset="basis-fork"]`).Attr("href")
	if !ok || basisHref == "" {
		t.Fatalf("missing a[data-preset=basis-fork] href")
	}
	basisDoc := loadBikeDoc(t, basisHref)
	if got, _ := basisDoc.Find(`#ctrl-cup`).Attr("value"); got != "0" {
		t.Errorf("basis preset cup = %q, want 0", got)
	}
	if got := strings.TrimSpace(basisDoc.Find(`[data-metric="delta-pitch"]`).Text()); got != "+0.00°" {
		t.Errorf("basis preset delta-pitch = %q, want +0.00°", got)
	}
	assertUnchangedSubmitIdempotent(t, "basis preset from default", basisDoc)

	// 3. Fully customized build (targets off: ranking is covered by its own tests).
	customBuild := bikeWith(func(q *query.Bike) {
		q.Build.Fork = "fox34_120-534x44"
		q.Build.ForkA2cMm = document.Some(534.0)
		q.Build.LowerCupMm = document.Some(12.0)
		q.Settings.SagPct["fox34_120-534x44"] = 20
		q.Build.SpacersMm = 25
		q.Build.Stem = "generic-80-+7"
		q.Build.Seatpost = "setback_25"
		q.Build.PostInsertMm = document.Some(150.0)
		q.Build.RailOffsetMm = document.Some(10.0)
		q.Settings.SaddleTopPitchDeg = -7
		q.Settings.ForkOptions = "all"
		q.Target = query.BikeTarget{}
	})
	customDoc := loadBikeDoc(t, bikePath(customBuild))
	assertUnchangedSubmitIdempotent(t, "custom build", customDoc)

	// 4. Follow Chart Basis Fork from customized build: preserves cockpit, sets cup=0,
	//    round-trips unchanged, and keeps basis fork when spacers are later edited.
	customBasisHref, ok := customDoc.Find(`a[data-preset="basis-fork"]`).Attr("href")
	if !ok || customBasisHref == "" {
		t.Fatalf("missing a[data-preset=basis-fork] href on custom build")
	}
	customBasisDoc := loadBikeDoc(t, customBasisHref)
	if got, _ := customBasisDoc.Find(`input[name="build.spacers_mm"]`).Attr("value"); got != "25" {
		t.Errorf("basis preset spacers = %q, want 25", got)
	}
	if got := selectedValue(customBasisDoc, "build.stem"); got != "generic-80-+7" {
		t.Errorf("basis preset stem = %q, want generic-80-+7", got)
	}
	if got, _ := customBasisDoc.Find(`#ctrl-cup`).Attr("value"); got != "0" {
		t.Errorf("basis preset cup = %q, want 0", got)
	}
	if got := strings.TrimSpace(customBasisDoc.Find(`[data-metric="delta-pitch"]`).Text()); got != "+0.00°" {
		t.Errorf("basis preset delta-pitch = %q, want +0.00°", got)
	}
	assertUnchangedSubmitIdempotent(t, "basis preset from custom build", customBasisDoc)

	rec, editedDoc := submitForm(t, customBasisDoc, map[string]string{"build.spacers_mm": "30"})
	if rec.Code != http.StatusOK {
		t.Fatalf("editing spacers on basis build status = %d, want 200", rec.Code)
	}
	if got, _ := editedDoc.Find(`#ctrl-cup`).Attr("value"); got != "0" {
		t.Errorf("after spacer edit cup = %q, want 0", got)
	}
	if got, _ := editedDoc.Find(`input[name="build.spacers_mm"]`).Attr("value"); got != "30" {
		t.Errorf("after spacer edit spacers = %q, want 30", got)
	}
	if got := strings.TrimSpace(editedDoc.Find(`[data-metric="delta-pitch"]`).Text()); got != "+0.00°" {
		t.Errorf("after spacer edit delta-pitch = %q, want +0.00°", got)
	}

	// 5. Follow Reset Defaults preset link.
	defaultsHref, ok := customBasisDoc.Find(`a[data-preset="defaults"]`).Attr("href")
	if !ok || defaultsHref == "" {
		t.Fatalf("missing a[data-preset=defaults] href")
	}
	if got := decodeHref(t, defaultsHref).Query; !reflect.DeepEqual(got, query.StartBike()) {
		t.Errorf("Reset Defaults decodes to %+v, want the starting query", got)
	}
	resetDoc := loadBikeDoc(t, defaultsHref)
	cup := resetDoc.Find(`input[name="build.lower_cup_mm"]`)
	if value, hint := cup.AttrOr("value", ""), cup.AttrOr("placeholder", ""); value != "" || hint != "12" {
		t.Errorf("reset defaults cup = %q with placeholder %q, want unset with placeholder 12", value, hint)
	}
	if got, _ := resetDoc.Find(`input[name="build.spacers_mm"]`).Attr("value"); got != "20" {
		t.Errorf("reset defaults spacers = %q, want 20", got)
	}
	assertUnchangedSubmitIdempotent(t, "reset defaults", resetDoc)
}

func TestBikeWorkbenchEveryEnabledControlIsLive(t *testing.T) {
	defaultDoc := loadBikeDoc(t, bikePath(query.StartBike()))
	basisHref, _ := defaultDoc.Find(`a[data-preset="basis-fork"]`).Attr("href")
	basisDoc := loadBikeDoc(t, basisHref)
	basisMetrics := collectMetrics(basisDoc)

	// Every editable control on the basis fork page must take effect and change the build.
	mutations := []struct {
		field    string
		val      string
		isSelect bool
	}{
		{field: "frame", val: "surly-krampus", isSelect: true},
		{field: "size", val: "XL", isSelect: true},
		{field: "build.fork", val: "lithic_carbon_mountain-495x44", isSelect: true},
		{field: "build.spacers_mm", val: "30"},
		{field: "build.stem", val: "generic-80--12", isSelect: true},
		{field: "build.post_insert_mm", val: "150"},
		{field: "build.seatpost", val: "setback_25", isSelect: true},
		{field: "build.rail_offset_mm", val: "6"},
		{field: "settings.saddle_top_pitch_deg", val: "-4"},
	}
	for _, m := range mutations {
		t.Run("basis/"+m.field, func(t *testing.T) {
			rec, nextDoc := submitForm(t, basisDoc, map[string]string{m.field: m.val})
			if rec.Code != http.StatusOK {
				t.Fatalf("submit %s=%s status = %d, want 200", m.field, m.val, rec.Code)
			}
			if m.isSelect {
				got, _ := nextDoc.Find(fmt.Sprintf(`select[name="%s"] option[selected]`, m.field)).Attr("value")
				if got != m.val {
					t.Errorf("select[name=%q] selected = %q, want %q", m.field, got, m.val)
				}
				if m.field == "build.fork" {
					if cup, _ := nextDoc.Find(`input[name="build.lower_cup_mm"]`).Attr("placeholder"); cup != "12" {
						t.Errorf("cup placeholder after switching from basis to %s = %q, want 12", m.val, cup)
					}
				}
			} else {
				got, _ := nextDoc.Find(fmt.Sprintf(`input[name="%s"]`, m.field)).Attr("value")
				if got != m.val {
					t.Errorf("input[name=%q] value = %q, want %q", m.field, got, m.val)
				}
			}
			if maps.Equal(collectMetrics(nextDoc), basisMetrics) {
				t.Errorf("mutating %s=%s left all rendered metrics unchanged", m.field, m.val)
			}
		})
	}

	// On an EC44 physical fork build, cup is live for positive stacks and rejects 0.
	defaultMetrics := collectMetrics(defaultDoc)
	rec, nextCupDoc := submitForm(t, defaultDoc, map[string]string{"build.lower_cup_mm": "14"})
	if rec.Code != http.StatusOK {
		t.Fatalf("submit cup=14 on EC44 build status = %d, want 200", rec.Code)
	}
	if got, _ := nextCupDoc.Find(`input[name="build.lower_cup_mm"]`).Attr("value"); got != "14" {
		t.Errorf("EC44 cup input after submit = %q, want 14", got)
	}
	if maps.Equal(collectMetrics(nextCupDoc), defaultMetrics) {
		t.Errorf("mutating cup=14.0 left all rendered metrics unchanged")
	}
	rec, errCupDoc := submitForm(t, defaultDoc, map[string]string{"build.lower_cup_mm": "0"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("mutating cup=0 on EC44 build status = %d, want 400", rec.Code)
	}
	if inv, _ := errCupDoc.Find(`[name="build.lower_cup_mm"]`).Attr("aria-invalid"); inv != "true" {
		t.Errorf("EC44 cup=0 aria-invalid = %q, want true", inv)
	}

	// On a suspension fork build, sag is also live and changes effective A2C.
	sidDoc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		q.Build.Fork = "sid_d1_100"
		q.Build.LowerCupMm = document.Some(12.0)
		q.Settings.SagPct["sid_d1_100"] = 20
	})))
	if got := strings.TrimSpace(sidDoc.Find(`[data-metric="effective-a2c"]`).Text()); got != "484.5 mm" {
		t.Fatalf("initial SID effective-a2c = %q, want 484.5 mm", got)
	}
	rec, nextSidDoc := submitForm(t, sidDoc, map[string]string{"settings.sag_pct.sid_d1_100": "15"})
	if rec.Code != http.StatusOK {
		t.Fatalf("submit sag=15 status = %d, want 200", rec.Code)
	}
	if got, _ := nextSidDoc.Find(`input[name="settings.sag_pct.sid_d1_100"]`).Attr("value"); got != "15" {
		t.Errorf("sag input after submit = %q, want 15", got)
	}
	if got := strings.TrimSpace(nextSidDoc.Find(`[data-metric="effective-a2c"]`).Text()); got != "489.5 mm" {
		t.Errorf("SID effective-a2c after sag=15 = %q, want 489.5 mm", got)
	}
}

func TestBikeBasisForkURLDecodesToChartFork(t *testing.T) {
	decoded, err := decodeHref(t, BikePage{Query: query.StartBike().WithBasisFork()}.URL()).Query.Resolve()
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if decoded.ForkID != query.BasisForkID {
		t.Errorf("decoded ForkID = %q, want %q", decoded.ForkID, query.BasisForkID)
	}
	fr, err := decoded.FramePart()
	if err != nil {
		t.Fatalf("FramePart: %v", err)
	}
	if fr.Dimensions() != decoded.Size.ChartDims {
		t.Errorf("decoded Frame = %+v, want %+v", fr.Dimensions(), decoded.Size.ChartDims)
	}
	if decoded.LowerCup() != decoded.Frame.BasisLowerCup {
		t.Errorf("decoded LowerCup = %+v, want %+v", decoded.LowerCup(), decoded.Frame.BasisLowerCup)
	}
	if decoded.Params.ForkA2cMm != decoded.Frame.BasisFork.BasisA2cMm() || decoded.SagPct() != 0 {
		t.Errorf("decoded basis fork params = a2c %v sag %v, want %v 0", decoded.Params.ForkA2cMm, decoded.SagPct(), decoded.Frame.BasisFork.BasisA2cMm())
	}
	basis, err := decoded.BasisFrameset()
	if err != nil {
		t.Fatalf("BasisFrameset: %v", err)
	}
	placed := mustPlace(t, decoded).Frameset
	if gotDelta := placed.PitchDeltaDeg(basis); !near(float64(gotDelta), 0, 1e-12) {
		t.Errorf("basis PitchDeltaDeg = %.6f°, want 0°", gotDelta)
	}
}

func TestBikeWorkbenchBasisForkLockAndLabels(t *testing.T) {
	hasReadOnly := func(doc *goquery.Document, id string) bool {
		_, exists := doc.Find("#" + id).Attr("readonly")
		return exists
	}
	const sagSelector = `input[name^="settings.sag_pct."]`

	// 1. The basis fork shows the chart's A2C and cup read-only, submitting
	// neither.
	basisDoc := loadBikeDoc(t, bikePath(query.StartBike().WithBasisFork()))
	for id, want := range map[string]string{"ctrl-fork-a2c": "495", "ctrl-cup": "0"} {
		input := basisDoc.Find("#" + id)
		if got := input.AttrOr("value", ""); got != want {
			t.Errorf("%s value = %q, want %q", id, got, want)
		}
		if !hasReadOnly(basisDoc, id) {
			t.Errorf("expected %s to be readonly under fork=basis", id)
		}
		if name, ok := input.Attr("name"); ok {
			t.Errorf("%s submits as %q under fork=basis, want no name", id, name)
		}
	}
	if basisDoc.Find(sagSelector).Length() != 0 {
		t.Errorf("the basis fork takes no sag, want no sag input")
	}
	if got := strings.TrimSpace(basisDoc.Find(`[data-metric="delta-pitch"]`).Text()); got != "+0.00°" {
		t.Errorf("delta-pitch = %q, want +0.00°", got)
	}
	if hasReadOnly(basisDoc, "ctrl-spacers") {
		t.Errorf("cockpit field spacers should remain editable under fork=basis")
	}

	// A typed A2C or cup for the basis fork is rejected by its path and echoed
	// in the read-only input.
	for path, typed := range map[string]struct {
		id   string
		edit func(q *query.Bike)
	}{
		"build.lower_cup_mm": {"ctrl-cup", func(q *query.Bike) { q.Build.LowerCupMm = document.Some(12.0) }},
		"build.fork_a2c_mm":  {"ctrl-fork-a2c", func(q *query.Bike) { q.Build.ForkA2cMm = document.Some(12.0) }},
	} {
		id := typed.id
		withTyped := query.StartBike().WithBasisFork()
		typed.edit(&withTyped)
		doc := loadBikeDocStatus(t, bikePath(withTyped), http.StatusBadRequest)
		if msg := doc.Find("#form-error").Text(); !strings.Contains(msg, path) {
			t.Errorf("%s: error %q does not name the path", path, msg)
		}
		input := doc.Find("#" + id)
		if input.AttrOr("value", "") != "12" || input.AttrOr("aria-invalid", "") != "true" {
			t.Errorf("%s: input value %q aria-invalid %q, want the raw 12 marked invalid", path, input.AttrOr("value", ""), input.AttrOr("aria-invalid", ""))
		}
	}

	// 2. Only a suspension fork takes a sag input.
	rigidDoc := loadBikeDoc(t, bikePath(query.StartBike()))
	if hasReadOnly(rigidDoc, "ctrl-fork-a2c") || hasReadOnly(rigidDoc, "ctrl-cup") {
		t.Errorf("rigid physical fork should keep fork_a2c and cup editable")
	}
	if rigidDoc.Find(sagSelector).Length() != 0 {
		t.Errorf("rigid physical fork should render no sag input")
	}
	suspDoc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) { q.Build.Fork = "fox34_120-534x44" })))
	if hasReadOnly(suspDoc, "ctrl-fork-a2c") || hasReadOnly(suspDoc, "ctrl-cup") || suspDoc.Find(`input[name="settings.sag_pct.fox34_120-534x44"]`).Length() != 1 {
		t.Errorf("suspension fork should keep fork_a2c and cup editable and take one sag")
	}

	// 3. Single "Chart Basis Fork" naming, cup standard label, and data-driven note.
	basisHTML, err := basisDoc.Html()
	if err != nil {
		t.Fatalf("render HTML: %v", err)
	}
	for _, banned := range []string{"Chart Inspection", "basis Chart Reference", "chart only"} {
		if strings.Contains(basisHTML, banned) {
			t.Errorf("HTML unexpectedly contains legacy label %q", banned)
		}
	}
	if got, _ := basisDoc.Find(`select[name="build.fork"] optgroup`).Last().Attr("label"); got != "Chart Basis Fork" {
		t.Errorf("last optgroup label = %q, want %q", got, "Chart Basis Fork")
	}
	if got := strings.TrimSpace(basisDoc.Find(`label[for="ctrl-cup"]`).Text()); got != "No lower cup (bare head tube)" {
		t.Errorf("basis cup label = %q, want %q", got, "No lower cup (bare head tube)")
	}
	if got := strings.TrimSpace(rigidDoc.Find(`label[for="ctrl-cup"]`).Text()); got != "EC44 lower cup (mm, > 0)" {
		t.Errorf("physical cup label = %q, want %q", got, "EC44 lower cup (mm, > 0)")
	}
	note := strings.TrimSpace(basisDoc.Find(`[data-note="basis-fork"]`).Text())
	if !strings.Contains(note, "Chart Basis Fork") || !strings.Contains(note, "bare head tube") || !strings.Contains(note, "EC44 (12 mm)") {
		t.Errorf("unexpected basis-fork note: %q", note)
	}
	if rigidDoc.Find(`[data-note="basis-fork"]`).Length() != 0 {
		t.Errorf("basis-fork note should not render for physical forks")
	}

	// 4. A switch from the basis fork to a suspension fork asks for its sag
	// in an empty input; the A2C and cup follow the new fork.
	const fox = "fox34_120-534x44"
	rec, needsSag := submitForm(t, basisDoc, map[string]string{"build.fork": fox})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("switch basis -> %s without a sag status = %d, want 400", fox, rec.Code)
	}
	sagPath := "settings.sag_pct." + fox
	if msg := needsSag.Find("#form-error").Text(); !strings.Contains(msg, sagPath+": required") {
		t.Errorf("switch basis -> %s error = %q, want %s required", fox, msg, sagPath)
	}
	if sag := needsSag.Find(fmt.Sprintf(`input[name=%q]`, sagPath)); sag.Length() != 1 || sag.AttrOr("value", "") != "" {
		t.Errorf("switch basis -> %s renders %d sag inputs with value %q, want one empty", fox, sag.Length(), sag.AttrOr("value", ""))
	}
	if got := selectedValue(needsSag, "build.fork"); got != fox {
		t.Errorf("switch basis -> %s keeps fork %q selected", fox, got)
	}
	rec, fromBasis := submitForm(t, needsSag, map[string]string{sagPath: "20"})
	if rec.Code != http.StatusOK {
		t.Fatalf("switch basis -> %s with a sag status = %d, want 200", fox, rec.Code)
	}
	if got := fromBasis.Find(`#ctrl-cup`).AttrOr("placeholder", ""); got != "12" {
		t.Errorf("switch basis -> %s cup placeholder = %q, want 12", fox, got)
	}
	if got := fromBasis.Find(`#ctrl-fork-a2c`).AttrOr("placeholder", ""); got != "534" {
		t.Errorf("switch basis -> %s A2C placeholder = %q, want 534", fox, got)
	}
	rec, backToBasis := submitForm(t, fromBasis, map[string]string{"build.fork": "basis"})
	if rec.Code != http.StatusOK {
		t.Fatalf("switch %s -> basis status = %d, want 200", fox, rec.Code)
	}
	if got := backToBasis.Find(`#ctrl-cup`).AttrOr("value", ""); got != "0" {
		t.Errorf("switch %s -> basis cup = %q, want 0", fox, got)
	}
	if got := backToBasis.Find(`#ctrl-fork-a2c`).AttrOr("value", ""); got != "495" {
		t.Errorf("switch %s -> basis fork_a2c = %q, want 495", fox, got)
	}
}

// A rejected sag is echoed in its fork's input, so fixing it keeps the other
// settings.
func TestBikeWorkbenchRecoversFromRejectedSag(t *testing.T) {
	const fork = "fox34_120-534x44"
	const path = "settings.sag_pct." + fork
	for _, sag := range []string{"150", "Inf", "abc"} {
		t.Run(sag, func(t *testing.T) {
			errDoc := loadBikeDocStatus(t, "/bike?build.fork="+fork+"&"+path+"="+sag+"&build.spacers_mm=25", http.StatusBadRequest)
			if msg := errDoc.Find(`#form-error[role="alert"]`).Text(); !strings.Contains(msg, path) {
				t.Errorf("error = %q, want it to name %q", msg, path)
			}
			if got := inputValue(errDoc, path); got != sag {
				t.Errorf("sag value = %q, want %q", got, sag)
			}
			rec, okDoc := submitForm(t, errDoc, map[string]string{path: "22"})
			if rec.Code != http.StatusOK {
				t.Fatalf("recovery submit status = %d, want 200", rec.Code)
			}
			if got := inputValue(okDoc, path); got != "22" {
				t.Errorf("recovered sag = %q, want 22", got)
			}
			if got := inputValue(okDoc, "build.spacers_mm"); got != "25" {
				t.Errorf("recovered spacers = %q, want 25", got)
			}
		})
	}

	const rigid = "lithic_carbon_mountain-495x44"
	const rigidPath = "settings.sag_pct." + rigid
	errDoc := loadBikeDocStatus(t, bikePath(bikeWith(func(q *query.Bike) {
		q.Build.Fork = rigid
		q.Settings.SagPct[rigid] = 20
	})), http.StatusBadRequest)
	if msg := errDoc.Find(`#form-error`).Text(); !strings.Contains(msg, "names rigid fork") || !strings.Contains(msg, rigidPath) {
		t.Errorf("error = %q, want it to name rigid fork %s", msg, rigid)
	}
	if got := inputValue(errDoc, rigidPath); got != "20" {
		t.Errorf("rejected rigid sag input = %q, want the raw 20", got)
	}
	if rec, _ := submitForm(t, errDoc, map[string]string{rigidPath: ""}); rec.Code != http.StatusOK {
		t.Errorf("resubmit with the sag cleared status = %d, want 200", rec.Code)
	}
}

// activeViewHref is the resolved build URL carried by the current diagram
// view link on a successful page.
func activeViewHref(t *testing.T, doc *goquery.Document) string {
	t.Helper()
	links := doc.Find("nav.diagram-views a[aria-current]")
	if links.Length() != 1 {
		t.Fatalf("expected 1 nav.diagram-views a[aria-current], got %d", links.Length())
	}
	href, ok := links.Attr("href")
	if !ok || href == "" {
		t.Fatalf("active diagram view link has no href")
	}
	return href
}

func TestRemovedRoutesReturnNotFound(t *testing.T) {
	for _, path := range []string{"/static/workbench.js", "/static/workbench_test.js", "/static/missing.js", "/nope"} {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+withStart(path), nil)
		rec := httptest.NewRecorder()
		NewHandler().ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want 404", path, rec.Code)
		}
	}
}

func TestBikePagesHaveNoScriptOrConstructionTrace(t *testing.T) {
	const removed = `script, table.trace-table, [data-step-inspector], [data-step-id], .trace-steps, .step-frames`
	targeted := bikeWith(func(q *query.Bike) {
		q.Target.BRP = document.Some(query.TargetPoint{XMm: -219, YMm: 713.1})
		q.Target.Grip = document.Some(query.TargetPoint{XMm: 481, YMm: 726})
	})
	for _, path := range []string{
		bikePath(query.StartBike()),
		bikePath(query.StartBike()) + "&view.diagram=seat",
		bikePath(query.StartBike()) + "&view.diagram=stem",
		bikePath(targeted),
	} {
		doc := loadBikeDoc(t, path)
		if n := doc.Find(removed).Length(); n != 0 {
			t.Errorf("%s: found %d script or construction-trace elements, want none", path, n)
		}
		if n := doc.Find("svg.diagram").Length(); n != 1 {
			t.Errorf("%s: %d schematics, want 1", path, n)
		}
		if n := doc.Find(`form.controls[method="get"][action="/bike"] button[type="submit"]`).Length(); n != 1 {
			t.Errorf("%s: %d GET form submit buttons, want 1", path, n)
		}
		if n := doc.Find(`g[data-element="world-axes"]`).Length(); n != 1 {
			t.Errorf("%s: %d world-axes groups, want 1", path, n)
		}
		if n := doc.Find(`g.component-outlines rect`).Length(); n == 0 {
			t.Errorf("%s: no component outlines", path)
		}
	}
	for _, path := range []string{
		bikePath(bikeWith(func(q *query.Bike) { q.Build.LowerCupMm = document.Some(0.0) })),
		bikePath(bikeWith(func(q *query.Bike) { q.Build.SpacersMm = -1 })),
	} {
		doc := loadBikeDocStatus(t, path, http.StatusBadRequest)
		if n := doc.Find(removed).Length(); n != 0 {
			t.Errorf("%s: 400 page has %d script or trace elements, want none", path, n)
		}
	}
}

// The active view link carries the query as entered: it adds no resolved
// value for a field the query leaves unset.
func TestBikeWorkbenchActiveViewLinkCarriesEnteredQuery(t *testing.T) {
	for _, tc := range []struct{ name, path string }{
		{"default", bikePath(query.StartBike())},
		{"typed-a2c-survives-fork-switch", bikePath(bikeWith(func(q *query.Bike) {
			q.Build.Fork = "fox34_120-534x44"
			q.Build.ForkA2cMm = document.Some(495.0)
		}))},
		{"basis-fork", bikePath(query.StartBike().WithBasisFork())},
	} {
		t.Run("ok/"+tc.name, func(t *testing.T) {
			doc := loadBikeDoc(t, tc.path)
			href := activeViewHref(t, doc)
			u, err := url.Parse(href)
			if err != nil {
				t.Fatalf("parse active view href %q: %v", href, err)
			}
			if u.Path != "/bike" {
				t.Errorf("active view href path = %q, want /bike", u.Path)
			}
			for _, path := range []string{"build.lower_cup_mm", "build.post_insert_mm", "build.rail_offset_mm"} {
				if u.Query().Has(path) {
					t.Errorf("active view href %q carries the unset %s", href, path)
				}
			}
			if got, want := decodeHref(t, href).Query, decodeHref(t, tc.path).Query; !reflect.DeepEqual(got, want) {
				t.Errorf("active view link query = %+v, want the request's %+v", got, want)
			}

			form := doc.Find("form.controls")
			if form.Find(`button#ctrl-submit[type="submit"]`).Length() != 1 {
				t.Errorf("expected 1 button#ctrl-submit[type=submit] inside form.controls")
			}
			if href, ok := form.Find(`a#preset-defaults[data-preset="defaults"]`).Attr("href"); !ok || href != query.BikeEntryURL() {
				t.Errorf("a#preset-defaults href = %q (ok=%v), want %q", href, ok, query.BikeEntryURL())
			}
			if href, ok := form.Find(`a#preset-basis-fork[data-preset="basis-fork"]`).Attr("href"); !ok || !strings.HasPrefix(href, "/bike?") {
				t.Errorf("a#preset-basis-fork href = %q (ok=%v), want /bike?...", href, ok)
			}
		})
	}

	for _, rejected := range []struct {
		name string
		bike query.Bike
	}{
		{"build.lower_cup_mm=0", bikeWith(func(q *query.Bike) { q.Build.LowerCupMm = document.Some(0.0) })},
		{"build.spacers_mm=-1", bikeWith(func(q *query.Bike) { q.Build.SpacersMm = -1 })},
	} {
		t.Run("err//bike?"+rejected.name, func(t *testing.T) {
			doc := loadBikeDocStatus(t, bikePath(rejected.bike), http.StatusBadRequest)
			if n := doc.Find("nav.diagram-views").Length(); n != 0 {
				t.Errorf("HTTP 400 page renders %d diagram view navs, want none", n)
			}
		})
	}
}

func parseViewBoxAttr(t *testing.T, doc *goquery.Document) svgViewBox {
	t.Helper()
	raw, ok := doc.Find("svg.diagram").Attr("viewBox")
	if !ok {
		t.Fatalf("svg.diagram missing viewBox")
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

func landmarkCentre(t *testing.T, doc *goquery.Document, name string) svgPoint {
	t.Helper()
	circle := doc.Find(fmt.Sprintf(`.landmarks [data-landmark=%q] circle`, name))
	if circle.Length() != 1 {
		t.Fatalf("landmark %s: want 1 circle, got %d", name, circle.Length())
	}
	cx, _ := circle.Attr("cx")
	cy, _ := circle.Attr("cy")
	x, errX := strconv.ParseFloat(cx, 64)
	y, errY := strconv.ParseFloat(cy, 64)
	if errX != nil || errY != nil {
		t.Fatalf("landmark %s: bad centre (%q, %q)", name, cx, cy)
	}
	return svgPoint{X: x, Y: y}
}

func (b svgViewBox) contains(p svgPoint) bool {
	return p.X >= b.X && p.X <= b.X+b.W && p.Y >= b.Y && p.Y <= b.Y+b.H
}

// unitsPerPx reads the server's nominal --units-per-px from the diagram.
func unitsPerPx(t *testing.T, doc *goquery.Document) float64 {
	t.Helper()
	style, _ := doc.Find("svg.diagram").Attr("style")
	const key = "--units-per-px:"
	_, after, ok := strings.Cut(style, key)
	if !ok {
		t.Fatalf("svg.diagram style %q has no %s", style, key)
	}
	raw := strings.TrimSpace(strings.TrimSuffix(strings.Fields(after)[0], ";"))
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		t.Fatalf("--units-per-px %q: %v", raw, err)
	}
	return v
}

func hiddenViewValue(doc *goquery.Document) string {
	v, _ := doc.Find(`form.controls input[type="hidden"][name="view.diagram"]`).Attr("value")
	return v
}

// decodeHref decodes a rendered /bike link as the page would.
func decodeHref(t *testing.T, href string) BikePage {
	t.Helper()
	u, err := url.Parse(href)
	if err != nil {
		t.Fatalf("parse %q: %v", href, err)
	}
	page, errs := decodeBikePage(u.Query())
	if len(errs) != 0 {
		t.Fatalf("decode %q: %v", href, errs.Err())
	}
	return page
}

func TestBikeWorkbenchDefaultViewKeepsWholeBikeDrawing(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(query.StartBike()))

	canonical := activeViewHref(t, doc)
	if got := decodeHref(t, canonical).diagram(); got != diagramViewBike {
		t.Errorf("canonical URL %q view = %q, want bike", canonical, got)
	}
	if !strings.Contains(canonical, "view.diagram=bike") {
		t.Errorf("canonical URL %q must carry view.diagram=bike", canonical)
	}
	if got := hiddenViewValue(doc); got != "" {
		t.Errorf("hidden view input = %q, want none for an unset view", got)
	}

	// The whole-bike frame and drawing sizes are unchanged by the view work.
	q := document.Flatten(querytest.BikeWithEntrySags(query.StartBike()))
	parsed := querytest.MustResolveBike(t, query.StartBike())
	res, err := parsed.Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	basis, err := parsed.BasisFrameset()
	if err != nil {
		t.Fatalf("BasisFrameset: %v", err)
	}
	view := buildBikeView(q, BikePage{Query: parsed.Query}, parsed, res, basis)
	if view.DrawScale != 1 {
		t.Errorf("whole-bike DrawScale = %v, want exactly 1", view.DrawScale)
	}
	if got, _ := doc.Find("svg.diagram").Attr("viewBox"); got != view.ViewBox {
		t.Errorf("whole-bike viewBox = %q, want %q", got, view.ViewBox)
	}

	checks := []struct{ sel, attr, want string }{
		{`.landmarks [data-landmark="BB"] circle`, "r", "5"},
		{`.landmarks [data-landmark="BB"] circle`, "stroke-width", "1.5"},
		{`.landmarks [data-landmark="BB"] text`, "x", "0.00"},
		{`.landmarks [data-landmark="BB"] text`, "dy", "0.35em"},
		{`.landmarks [data-landmark="BB"] text`, "text-anchor", "middle"},
		{`[data-element="world-axes"]`, "stroke-width", "1.8"},
		{`[data-element="world-axes"]`, "stroke-dasharray", "6 4"},
		{`[data-element="ground-line"]`, "stroke-dasharray", "10 6"},
		{`.wheels`, "stroke-width", "3"},
		{`[data-segment="chainstay"]`, "stroke-width", "6.0"},
		{`[data-segment="seat-tube"]`, "stroke-dasharray", "12 6"},
		{`.component-outlines`, "stroke-width", "1.5"},
		{`.component-outlines rect`, "rx", "2"},
		{`svg.diagram`, "style", fmt.Sprintf("--units-per-px: %.4f;", parseViewBoxAttr(t, doc).W/nominalDiagramWidthPx)},
	}
	for _, c := range checks {
		if got, _ := doc.Find(c.sel).First().Attr(c.attr); got != c.want {
			t.Errorf("%s [%s] = %q, want %q", c.sel, c.attr, got, c.want)
		}
	}
	// Label font sizes come from CSS in rem, not from SVG attributes, so they
	// do not shrink with the diagram.
	doc.Find(`.landmarks text, .target-labels text, [data-element="world-axes"] text`).Each(func(_ int, el *goquery.Selection) {
		if fs, ok := el.Attr("font-size"); ok {
			t.Errorf("label %q has font-size attribute %q; size labels with CSS rem", el.Text(), fs)
		}
	})
}

func TestBikeWorkbenchCloseUpViewsFrameTheirLandmarks(t *testing.T) {
	bikeDoc := loadBikeDoc(t, bikePath(query.StartBike()))
	whole := parseViewBoxAttr(t, bikeDoc)
	wholeUnitsPerPx := unitsPerPx(t, bikeDoc)

	cases := []struct {
		view    string
		framing []string
		far     string
		label   string
	}{
		{"seat", []string{"RailPivot", "RailCenter", "BRP", "SitBones"}, "SeatTubeTop", "seat close-up"},
		{"stem", []string{"CoverTop", "SpacerTop", "SteererClamp", "BarClamp", "HandGrip"}, "HeadTubeBottom", "stem close-up"},
	}
	for _, tc := range cases {
		t.Run(tc.view, func(t *testing.T) {
			doc := loadBikeDoc(t, bikePath(query.StartBike())+"&view.diagram="+tc.view)
			box := parseViewBoxAttr(t, doc)
			for _, name := range tc.framing {
				if c := landmarkCentre(t, doc, name); !box.contains(c) {
					t.Errorf("viewBox %+v does not contain %s at %+v", box, name, c)
				}
			}
			if c := landmarkCentre(t, doc, tc.far); box.contains(c) {
				t.Errorf("viewBox %+v should leave out far landmark %s at %+v", box, tc.far, c)
			}
			if got, want := box.W/box.H, whole.W/whole.H; !near(got, want, 0.01) {
				t.Errorf("aspect ratio = %.4f, want whole-bike %.4f", got, want)
			}
			if box.W >= whole.W/2 {
				t.Errorf("close-up width %.1f should be well under whole-bike width %.1f", box.W, whole.W)
			}
			// Labels keep their on-screen size: SVG units per px scale with the
			// view width.
			if got, want := unitsPerPx(t, doc), wholeUnitsPerPx*box.W/whole.W; !near(got, want, 0.001) {
				t.Errorf("--units-per-px = %.4f, want %.4f (scaled by view width)", got, want)
			}
			if got, _ := doc.Find("svg.diagram").Attr("aria-label"); got != "Leveled bike geometry, "+tc.label {
				t.Errorf("svg aria-label = %q", got)
			}
			if got := hiddenViewValue(doc); got != tc.view {
				t.Errorf("hidden view input = %q, want %q", got, tc.view)
			}
		})
	}
}

func TestBikeWorkbenchViewLinks(t *testing.T) {
	path := bikePath(bikeWith(func(q *query.Bike) {
		q.Build.Fork = "fox34_120-534x44"
		q.Build.LowerCupMm = document.Some(12.0)
		q.Settings.SagPct["fox34_120-534x44"] = 20
		q.Build.SpacersMm = 30
		q.Build.Stem = "generic-70-+6"
	})) + "&view.diagram=seat"
	doc := loadBikeDoc(t, path)
	current := decodeHref(t, path)

	links := doc.Find("nav.diagram-views a")
	if links.Length() != 3 {
		t.Fatalf("view links = %d, want 3", links.Length())
	}
	if doc.Find("form.controls a[data-diagram-view]").Length() != 0 {
		t.Errorf("view links must sit in the diagram card, not the controls form")
	}
	for i, view := range []diagramView{diagramViewBike, diagramViewSeat, diagramViewStem} {
		link := links.Eq(i)
		if id, _ := link.Attr("id"); id != "view-"+string(view) {
			t.Errorf("link %d id = %q, want view-%s", i, id, view)
		}
		if dv, _ := link.Attr("data-diagram-view"); dv != string(view) {
			t.Errorf("link %d data-diagram-view = %q, want %s", i, dv, view)
		}
		if _, hasPreset := link.Attr("data-preset"); hasPreset {
			t.Errorf("view link %s must not be a data-preset link", view)
		}
		href, _ := link.Attr("href")
		want := current
		want.View.Diagram = document.Some(string(view))
		if got := decodeHref(t, href); !reflect.DeepEqual(got, want) {
			t.Errorf("view link %s href page = %+v, want %+v", view, got, want)
		}
		_, isCurrent := link.Attr("aria-current")
		if isCurrent != (view == diagramViewSeat) {
			t.Errorf("view link %s aria-current = %v, want %v", view, isCurrent, view == diagramViewSeat)
		}
	}

	// The error page has no diagram and no view links.
	errDoc := loadBikeDocStatus(t, bikePath(bikeWith(func(q *query.Bike) { q.Build.SpacersMm = -1 }))+"&view.diagram=seat", http.StatusBadRequest)
	if errDoc.Find("a[data-diagram-view]").Length() != 0 {
		t.Errorf("400 page must not render view links")
	}
}

func TestBikeWorkbenchControlChangesAndPresetsKeepView(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) { q.Build.SpacersMm = 30 }))+"&view.diagram=stem")
	canonical := activeViewHref(t, doc)
	state := decodeHref(t, canonical)
	if state.diagram() != diagramViewStem || state.Query.Build.SpacersMm != 30 {
		t.Errorf("canonical %q: view=%q spacers=%v, want stem and 30", canonical, state.diagram(), state.Query.Build.SpacersMm)
	}
	if got := hiddenViewValue(doc); got != "stem" {
		t.Errorf("hidden view input = %q, want stem", got)
	}

	// Submitting another control change from that page keeps the view.
	rec, next := submitForm(t, doc, map[string]string{"build.stem": "generic-80--6"})
	if rec.Code != http.StatusOK {
		t.Fatalf("submit status = %d", rec.Code)
	}
	if got := hiddenViewValue(next); got != "stem" {
		t.Errorf("after control change hidden view = %q, want stem", got)
	}

	defaultsHref, _ := doc.Find("a#preset-defaults").Attr("href")
	if got, want := decodeHref(t, defaultsHref), (BikePage{Query: query.StartBike(), View: state.View}); !reflect.DeepEqual(got, want) {
		t.Errorf("Reset Defaults page = %+v, want %+v", got, want)
	}
	basisHref, _ := doc.Find("a#preset-basis-fork").Attr("href")
	if got, want := decodeHref(t, basisHref), (BikePage{Query: state.Query.WithBasisFork(), View: state.View}); !reflect.DeepEqual(got, want) {
		t.Errorf("Chart Basis Fork page = %+v, want %+v", got, want)
	}
	for _, href := range []string{defaultsHref, basisHref} {
		if got := hiddenViewValue(loadBikeDoc(t, href)); got != "stem" {
			t.Errorf("following preset %q: hidden view = %q, want stem", href, got)
		}
	}
}

func TestBikeWorkbenchUnknownViewRecoversThroughPresets(t *testing.T) {
	doc := loadBikeDocStatus(t, bikePath(query.StartBike())+"&view.diagram=zoom", http.StatusBadRequest)
	if msg := doc.Find("#form-error").Text(); !strings.Contains(msg, "unknown diagram view") {
		t.Errorf("form error = %q, want unknown diagram view", msg)
	}
	if doc.Find("svg.diagram").Length() != 0 {
		t.Errorf("400 page must not render the diagram")
	}
	// A hidden field has no input to fix, so the rejected view is not
	// carried into the next submit.
	if got := hiddenViewValue(doc); got != "" {
		t.Errorf("hidden view input = %q, want none", got)
	}
	for _, id := range []string{"preset-defaults", "preset-basis-fork"} {
		href, _ := doc.Find("a#" + id).Attr("href")
		if _, set := decodeHref(t, href).View.Diagram.Get(); set {
			t.Errorf("%s href %q carries a view, want none", id, href)
		}
		next := loadBikeDoc(t, href)
		if next.Find("svg.diagram").Length() != 1 {
			t.Errorf("following %s must render the diagram", id)
		}
	}

	// A bad control with a valid view echoes and keeps the view.
	badDoc := loadBikeDocStatus(t, "/bike?view.diagram=seat&build.spacers_mm=abc", http.StatusBadRequest)
	if got := hiddenViewValue(badDoc); got != "seat" {
		t.Errorf("bad control: hidden view = %q, want seat", got)
	}
	// The basis fork link carries the page's accepted fields only, so it
	// leaves the rejected spacers unset.
	for _, id := range []string{"preset-defaults", "preset-basis-fork"} {
		href, _ := badDoc.Find("a#" + id).Attr("href")
		u, err := url.Parse(href)
		if err != nil {
			t.Fatal(err)
		}
		if page, _ := decodeBikePage(u.Query()); page.diagram() != diagramViewSeat {
			t.Errorf("bad control: %s view = %q, want seat", id, page.diagram())
		}
		if _, next := servePage(t, href); hiddenViewValue(next) != "seat" {
			t.Errorf("bad control: following %s: hidden view = %q, want seat", id, hiddenViewValue(next))
		}
	}
}

func TestCloseUpViewBoxAndSizeFormatting(t *testing.T) {
	whole := svgViewBox{X: 0, Y: 0, W: 2000, H: 1000}
	pts := []svgPoint{{X: 900, Y: 400}, {X: 950, Y: 600}}
	box := closeUpViewBox(pts, whole, 100, 100)
	if !near(box.W/box.H, 2, 1e-9) {
		t.Errorf("aspect = %v, want 2", box.W/box.H)
	}
	// Height-limited: the vertical pad is padMm scaled by the zoom.
	pad := 100 * box.W / whole.W
	if !near(box.H, 200+2*pad, 1e-9) {
		t.Errorf("H = %v, want span 200 + 2×%v", box.H, pad)
	}
	if cx, cy := box.X+box.W/2, box.Y+box.H/2; !near(cx, 925, 1e-9) || !near(cy, 500, 1e-9) {
		t.Errorf("centre = (%v, %v), want (925, 500)", cx, cy)
	}
	// A framing as large as the whole view falls back to the whole view.
	if got := closeUpViewBox([]svgPoint{{X: 0, Y: 0}, {X: 2000, Y: 10}}, whole, 100, 100); got != whole {
		t.Errorf("oversized framing = %+v, want whole %+v", got, whole)
	}
	// Width-limited: the side pad uses padX, independent of padY.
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

// renderedRectCorners returns the four corners, in SVG user units, of a
// rendered rect with a "translate(x y) rotate(a)" transform.
func renderedRectCorners(t *testing.T, rect *goquery.Selection) []svgPoint {
	t.Helper()
	attr := func(name string) float64 {
		raw, _ := rect.Attr(name)
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			t.Fatalf("rect %s = %q: %v", name, raw, err)
		}
		return v
	}
	x, y, w, h := attr("x"), attr("y"), attr("width"), attr("height")
	transform, _ := rect.Attr("transform")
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

func TestBikeWorkbenchCloseUpsContainTheirOutlines(t *testing.T) {
	cases := []struct {
		view       string
		components []string
		landmarks  []string
	}{
		{"seat", []string{"seatpost-clamp", "saddle-rail"}, nil},
		// The upper cover outline starts at HeadTubeTop, so that end of the
		// stack stays in view even though the head tube is not framed.
		{"stem", []string{"upper-cover", "spacers", "steerer-clamp", "stem-body"}, []string{"HeadTubeTop"}},
	}
	for _, tc := range cases {
		for _, variant := range []struct {
			name string
			edit func(q *query.Bike)
		}{
			{"", func(*query.Bike) {}},
			{"&build.spacers_mm=0", func(q *query.Bike) { q.Build.SpacersMm = 0 }},
			{"&build.spacers_mm=30&build.stem=generic-90-%2B10", func(q *query.Bike) {
				q.Build.SpacersMm = 30
				q.Build.Stem = "generic-90-+10"
			}},
		} {
			t.Run(tc.view+variant.name, func(t *testing.T) {
				doc := loadBikeDoc(t, bikePath(bikeWith(variant.edit))+"&view.diagram="+tc.view)
				box := parseViewBoxAttr(t, doc)
				for _, name := range tc.components {
					rect := doc.Find(fmt.Sprintf(`.component-outlines rect[data-component=%q]`, name))
					if rect.Length() != 1 {
						t.Fatalf("component %s: want 1 rect, got %d", name, rect.Length())
					}
					for _, c := range renderedRectCorners(t, rect) {
						if !box.contains(c) {
							t.Errorf("viewBox %+v cuts off %s corner %+v", box, name, c)
						}
					}
				}
				for _, name := range tc.landmarks {
					if c := landmarkCentre(t, doc, name); !box.contains(c) {
						t.Errorf("viewBox %+v does not contain %s at %+v", box, name, c)
					}
				}
			})
		}
	}
}

// The seat close-up makes room for the BRP gate only while a BRP target is set.
func TestBikeWorkbenchSeatCloseUpDropsClearedTarget(t *testing.T) {
	// This gate sits well behind and above the default build's saddle.
	gate := brpTargetFramingPts(dynPt(-216.3, 722.4))
	outer := gate[0] // rearmost, highest corner in SVG coordinates
	for _, tc := range []struct {
		targets   string
		brp       document.Optional[query.TargetPoint]
		wantGated bool
	}{
		{"target.brp.x_mm=-216.3&target.brp.y_mm=722.4", document.Some(query.TargetPoint{XMm: -216.3, YMm: 722.4}), true},
		{"target.brp.x_mm=&target.brp.y_mm=", document.Optional[query.TargetPoint]{}, false},
	} {
		doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
			q.Target = query.BikeTarget{BRP: tc.brp}
		}))+"&view.diagram=seat")
		box := parseViewBoxAttr(t, doc)
		if got := box.contains(outer); got != tc.wantGated {
			t.Errorf("%s: viewBox %+v contains gate corner %+v = %v, want %v", tc.targets, box, outer, got, tc.wantGated)
		}
		rail := doc.Find(`.component-outlines rect[data-component="saddle-rail"]`)
		if rail.Length() != 1 {
			t.Fatalf("%s: want 1 saddle-rail rect, got %d", tc.targets, rail.Length())
		}
		for _, c := range renderedRectCorners(t, rail) {
			if !box.contains(c) {
				t.Errorf("%s: viewBox %+v cuts off saddle rail corner %+v", tc.targets, box, c)
			}
		}
	}
}

// Every view draws the same build: the readouts match across views, and only
// the framing changes.
func TestBikeWorkbenchViewsShareReadoutsAndDifferInFraming(t *testing.T) {
	for _, withTargets := range []struct {
		label string
		bike  query.Bike
	}{
		{"", query.StartBike()},
		{"&target.brp.x_mm=&target.brp.y_mm=&target.grip.x_mm=&target.grip.y_mm=&target.hands=", query.StartBike().WithoutTargets()},
	} {
		targets := withTargets.label
		base := loadBikeDoc(t, bikePath(withTargets.bike)+"&view.diagram=bike")
		seen := map[string]string{}
		for _, view := range []string{"bike", "seat", "stem"} {
			doc := loadBikeDoc(t, bikePath(withTargets.bike)+"&view.diagram="+view)
			for _, k := range []string{"wheelbase", "brp-grip-dist"} {
				if got, want := metricText(doc, k), metricText(base, k); got != want || got == "" {
					t.Errorf("view.diagram=%s%s %s = %q, want %q", view, targets, k, got, want)
				}
			}
			box, _ := doc.Find("svg.diagram").Attr("viewBox")
			if prev, ok := seen[box]; ok || box == "" {
				t.Errorf("view.diagram=%s%s viewBox %q repeats view=%s", view, targets, box, prev)
			}
			seen[box] = view
			if got := hiddenViewValue(doc); got != view {
				t.Errorf("hidden view input = %q, want %q", got, view)
			}
		}
	}
}

func fittingTestTarget(t *testing.T, q query.Bike) (x, y float64) {
	t.Helper()
	bike := mustPlace(t, querytest.MustResolveBike(t, q))
	brp := bike.Saddle.BRP.Origin()
	return brp.X(), brp.Y()
}

// mustBikeLink resolves the bike that the rendered link href opens.
func mustBikeLink(t *testing.T, href string) query.ResolvedBike {
	t.Helper()
	return querytest.MustResolveBike(t, decodeHref(t, href).Query)
}

// hrefBike resolves the bike that the link selector finds in doc opens.
func hrefBike(t *testing.T, doc *goquery.Document, selector string) query.ResolvedBike {
	t.Helper()
	href, ok := doc.Find(selector).Attr("href")
	if !ok {
		t.Fatalf("%s has no href", selector)
	}
	return mustBikeLink(t, href)
}

func hrefQuery(t *testing.T, doc *goquery.Document, selector string) url.Values {
	t.Helper()
	href, ok := doc.Find(selector).Attr("href")
	if !ok {
		t.Fatalf("%s has no href", selector)
	}
	u, err := url.Parse(href)
	if err != nil {
		t.Fatalf("parse %q: %v", href, err)
	}
	return u.Query()
}

func TestBikeWorkbenchWithoutBrpTargetHasNoFitting(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(query.StartBike().WithoutTargets()))
	if n := doc.Find("[data-fitting]").Length(); n != 0 {
		t.Errorf("fitting rows = %d, want 0", n)
	}
	if n := doc.Find("#apply-fitting").Length(); n != 0 {
		t.Errorf("apply-fitting links = %d, want 0", n)
	}
	for _, id := range []string{"ctrl-brp-x", "ctrl-brp-y"} {
		if v, _ := doc.Find("#" + id).Attr("value"); v != "" {
			t.Errorf("#%s value = %q, want blank", id, v)
		}
		if _, ok := doc.Find("#" + id).Attr("placeholder"); ok {
			t.Errorf("#%s has a placeholder; the example belongs in the note", id)
		}
	}
}

func TestBikeWorkbenchFitsFitReportBrpAtRailLimit(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		withLegacyBuild(q)
		q.Target.BRP = document.Some(query.TargetPoint{XMm: -219, YMm: 713.1})
	}))+"&view.diagram=seat")
	metric := func(name string) string {
		return strings.TrimSpace(doc.Find(`[data-metric="` + name + `"]`).Text())
	}
	if got := metric("fit-saddle-outcome"); got != "limited by saddle rail offset" {
		t.Errorf("fit-saddle-outcome = %q", got)
	}
	if got := metric("fit-rail-offset"); got != "-10.0 mm" {
		t.Errorf("fit-rail-offset = %q, want -10.0 mm", got)
	}
	// At the rail stop the saddle keeps the target's 746.0 mm BRP height, so
	// it sits 9.8 mm above the target's Y and the post rises to match.
	if got := metric("fit-insertion"); got != "179.0 mm" {
		t.Errorf("fit-insertion = %q, want 179.0 mm", got)
	}
	q := hrefQuery(t, doc, "a#apply-fitting")
	if got := q.Get("build.rail_offset_mm"); got != "-10" {
		t.Errorf("apply rail_offset = %q, want -10", got)
	}
	if ext, err := strconv.ParseFloat(q.Get("build.post_insert_mm"), 64); err != nil || !near(ext, 178.998658, 1e-6) {
		t.Errorf("apply post_insert = %q (%v), want ≈178.998658", q.Get("build.post_insert_mm"), err)
	}
	if q.Get("target.brp.x_mm") != "-219" || q.Get("target.brp.y_mm") != "713.1" || q.Has("target.grip.x_mm") {
		t.Errorf("apply link lost the targets: %v", q)
	}
	if got, _ := doc.Find("a#apply-fitting").Attr("data-preset"); got != "apply-fitting" {
		t.Errorf("apply-fitting data-preset = %q", got)
	}
	// The diagram and form still show the submitted build, not the fitted one.
	if got, _ := doc.Find("#ctrl-post-insert").Attr("value"); got != "180.576" {
		t.Errorf("post_insert echo = %q, want the submitted 180.576", got)
	}
}

func TestBikeWorkbenchApplyFittingReachesReachableTarget(t *testing.T) {
	x, y := fittingTestTarget(t, bikeWith(func(q *query.Bike) {
		q.Build.PostInsertMm = document.Some(200.0)
		q.Build.RailOffsetMm = document.Some(5.0)
	}))
	doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		q.Target.BRP = document.Some(query.TargetPoint{XMm: x, YMm: y})
	})))
	if got := strings.TrimSpace(doc.Find(`[data-metric="fit-saddle-outcome"]`).Text()); got != "reached" {
		t.Fatalf("fit-saddle-outcome = %q, want reached", got)
	}
	applied, _ := doc.Find("a#apply-fitting").Attr("href")
	doc = loadBikeDoc(t, applied)
	if got := strings.TrimSpace(doc.Find(`[data-metric="fit-brp-miss"]`).Text()); got != "0.0 mm" {
		t.Errorf("fit-brp-miss after applying = %q, want 0.0 mm", got)
	}
	if got := strings.TrimSpace(doc.Find(`[data-metric="fit-saddle-outcome"]`).Text()); got != "reached" {
		t.Errorf("fit-saddle-outcome after applying = %q, want reached", got)
	}
}

// A half-entered target is rejected: the missing coordinate is marked
// invalid and the typed value stays in its box.
func TestBikeWorkbenchHalfEnteredTargetIsRejected(t *testing.T) {
	for _, c := range []struct{ path, typedID, typed, missingID string }{
		{"/bike?target.brp.x_mm=&target.brp.y_mm=710", "ctrl-brp-y", "710", "ctrl-brp-x"},
		{"/bike?target.brp.x_mm=-219&target.brp.y_mm=", "ctrl-brp-x", "-219", "ctrl-brp-y"},
		{"/bike?target.grip.x_mm=&target.grip.y_mm=726", "ctrl-grip-y", "726", "ctrl-grip-x"},
		{"/bike?target.grip.x_mm=481&target.grip.y_mm=", "ctrl-grip-x", "481", "ctrl-grip-y"},
		{"/bike?target.brp.x_mm=&target.brp.y_mm=710&target.grip.x_mm=481&target.grip.y_mm=726", "ctrl-brp-y", "710", "ctrl-brp-x"},
	} {
		doc := loadBikeDocStatus(t, c.path, http.StatusBadRequest)
		if n := doc.Find("[data-fitting]").Length(); n != 0 {
			t.Errorf("%s: fitting shown for a half target", c.path)
		}
		if v, _ := doc.Find("#" + c.typedID).Attr("value"); v != c.typed {
			t.Errorf("%s: #%s value = %q, want %q", c.path, c.typedID, v, c.typed)
		}
		if n := doc.Find("[aria-invalid]").Length(); n != 1 {
			t.Errorf("%s: %d invalid controls, want 1", c.path, n)
		}
		if v, _ := doc.Find("#" + c.missingID).Attr("aria-invalid"); v != "true" {
			t.Errorf("%s: #%s aria-invalid = %q, want true", c.path, c.missingID, v)
		}
	}
}

func TestBikeWorkbenchBrpTargetPresetLinks(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		q.Target.BRP = document.Some(query.TargetPoint{XMm: -200, YMm: 710})
	})))
	defaults := hrefBike(t, doc, "a#preset-defaults")
	if defaults.BrpTarget == nil || *defaults.BrpTarget != *querytest.MustResolveBike(t, query.StartBike()).BrpTarget {
		t.Errorf("Reset Defaults restores the starting target, got %v", defaults.BrpTarget)
	}
	q := hrefQuery(t, doc, "a#preset-basis-fork")
	if q.Get("target.brp.x_mm") != "-200" || q.Get("target.brp.y_mm") != "710" {
		t.Errorf("Chart Basis Fork lost the target: %v", q)
	}
	if v := activeViewHref(t, doc); !strings.Contains(v, "target.brp.x_mm=-200") {
		t.Errorf("canonical URL = %q, want it to keep the target", v)
	}

	cleared := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		q.Target.BRP = document.Optional[query.TargetPoint]{}
		q.Target.Hands = document.Some("fixed")
	})))
	if n := cleared.Find("a#apply-fitting").Length(); n != 0 {
		t.Errorf("apply-fitting links without BRP target = %d, want 0", n)
	}
	for _, sel := range []string{"a#preset-basis-fork", "a#view-seat"} {
		q := hrefQuery(t, cleared, sel)
		if q.Has("target.brp.x_mm") || q.Has("target.brp.y_mm") {
			t.Errorf("%s dropped the cleared BRP target: %v", sel, q)
		}
	}
}

func TestBikeWorkbenchRailOffsetRange(t *testing.T) {
	// A 40 mm clamp on the saddle's 60 mm marked rail span slides ±10 mm.
	railPath := func(seatpost string, railOffsetMm float64) string {
		return bikePath(bikeWith(func(q *query.Bike) {
			q.Build.Seatpost = seatpost
			q.Build.RailOffsetMm = document.Some(railOffsetMm)
		}))
	}
	post := bikePath(bikeWith(func(q *query.Bike) { q.Build.Seatpost = "setback_0" }))
	doc := loadBikeDoc(t, post)
	rail := doc.Find("#ctrl-rail-offset")
	if min, _ := rail.Attr("min"); min != "-10" {
		t.Errorf("rail offset min = %q, want -10", min)
	}
	if max, _ := rail.Attr("max"); max != "10" {
		t.Errorf("rail offset max = %q, want 10", max)
	}
	loadBikeDoc(t, railPath("setback_0", 10))
	doc = loadBikeDocStatus(t, railPath("setback_0", 15), http.StatusBadRequest)
	if v, _ := doc.Find("#ctrl-rail-offset").Attr("aria-invalid"); v != "true" {
		t.Errorf("ctrl-rail-offset aria-invalid = %q, want true", v)
	}

	// The stock Redshift's measured 44 mm clamp slides ±8 mm on the same span.
	stock := bikePath(bikeWith(func(q *query.Bike) { q.Build.Seatpost = "redshift_shockstop_pro" }))
	rail = loadBikeDoc(t, stock).Find("#ctrl-rail-offset")
	if min, _ := rail.Attr("min"); min != "-8" {
		t.Errorf("stock rail offset min = %q, want -8", min)
	}
	if max, _ := rail.Attr("max"); max != "8" {
		t.Errorf("stock rail offset max = %q, want 8", max)
	}
	loadBikeDoc(t, railPath("redshift_shockstop_pro", 8))
	doc = loadBikeDocStatus(t, railPath("redshift_shockstop_pro", 8.5), http.StatusBadRequest)
	if v, _ := doc.Find("#ctrl-rail-offset").Attr("aria-invalid"); v != "true" {
		t.Errorf("stock ctrl-rail-offset aria-invalid = %q, want true", v)
	}
}

func TestBikeWorkbenchSpacersMax(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(query.StartBike()))
	if v, _ := doc.Find("#ctrl-spacers").Attr("max"); v != "30" {
		t.Errorf("ctrl-spacers max = %q, want 30", v)
	}
	loadBikeDocStatus(t, bikePath(bikeWith(func(q *query.Bike) { q.Build.SpacersMm = 30 })), http.StatusOK)
	doc = loadBikeDocStatus(t, bikePath(bikeWith(func(q *query.Bike) { q.Build.SpacersMm = 31 })), http.StatusBadRequest)
	if v, _ := doc.Find("#ctrl-spacers").Attr("aria-invalid"); v != "true" {
		t.Errorf("ctrl-spacers aria-invalid = %q, want true", v)
	}
	if v, _ := doc.Find("#ctrl-spacers").Attr("max"); v != "30" {
		t.Errorf("error page ctrl-spacers max = %q, want 30", v)
	}
}

func gripTestTarget(t *testing.T, q query.Bike) (x, y float64) {
	t.Helper()
	bike := mustPlace(t, querytest.MustResolveBike(t, q))
	grip := bike.Handlebar.HandGrip.Origin()
	return grip.X(), grip.Y()
}

func metricText(doc *goquery.Document, name string) string {
	return strings.TrimSpace(doc.Find(`[data-metric="` + name + `"]`).Text())
}

func TestBikeWorkbenchWithoutGripTargetHasNoCockpitFitting(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(query.StartBike().WithoutTargets()))
	if n := doc.Find("[data-fitting]").Length() + doc.Find("#apply-fitting").Length(); n != 0 {
		t.Errorf("fitting elements = %d, want 0", n)
	}
	for _, id := range []string{"ctrl-grip-x", "ctrl-grip-y"} {
		if v, _ := doc.Find("#" + id).Attr("value"); v != "" {
			t.Errorf("#%s value = %q, want blank", id, v)
		}
		if _, ok := doc.Find("#" + id).Attr("placeholder"); ok {
			t.Errorf("#%s has a placeholder; the example belongs in the note", id)
		}
	}
}

func TestBikeWorkbenchGripOnlyShowsCurrentGripMiss(t *testing.T) {
	gripOnly := idmatchGripOnlyBike()
	doc := loadBikeDoc(t, bikePath(gripOnly)+"&view.diagram=stem")
	wantEval := mustEvaluate(t, gripOnly)
	hands := wantEval.Placement.Handlebar.HandGrip.Origin()
	wantMiss := fmt.Sprintf("%.1f mm", math.Hypot(481-hands.X(), 726-hands.Y()))
	if got := metricText(doc, "fit-grip-miss"); got != wantMiss {
		t.Errorf("fit-grip-miss = %q, want %q", got, wantMiss)
	}
	if n := doc.Find(`[data-metric="fit-saddle-outcome"]`).Length(); n != 0 {
		t.Errorf("saddle block present without a BRP target")
	}
	if n := doc.Find("a#apply-fitting").Length(); n != 0 {
		t.Errorf("apply-fitting present without a BRP target: %d", n)
	}

	// A tilted saddle top with BRP off still shows no #apply-fitting.
	pitched := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		*q = idmatchGripOnlyBike()
		q.Settings.SaddleTopPitchDeg = -5
	})))
	if n := pitched.Find("a#apply-fitting").Length(); n != 0 {
		t.Errorf("apply-fitting present with brp=off&settings.saddle_top_pitch_deg=-5: %d", n)
	}
}

func TestBikeWorkbenchBothFitTargets(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		withLegacyPost(q)
		q.Build.SpacersMm = 13
		q.Build.Stem = "generic-70--10"
		q.Target.BRP = idmatchBRPTarget()
		q.Target.Grip = idmatchGripTarget()
	})))
	if doc.Find(`[data-metric="fit-saddle-outcome"]`).Length() != 1 || doc.Find(`[data-metric="fit-grip-miss"]`).Length() != 1 {
		t.Fatal("want both saddle fitting and HandGrip target blocks")
	}
	if n := doc.Find("a#apply-fitting").Length(); n != 1 {
		t.Fatalf("apply links = %d, want 1", n)
	}
	q := hrefQuery(t, doc, "a#apply-fitting")
	// Applying the saddle fit updates post_insert and rail_offset while preserving the submitted stem and spacers.
	if q.Get("build.rail_offset_mm") != "-10" || q.Get("build.spacers_mm") != "13" || q.Get("build.stem") != "generic-70--10" {
		t.Errorf("apply link values: %v", q)
	}
	if ext, err := strconv.ParseFloat(q.Get("build.post_insert_mm"), 64); err != nil || !near(ext, 178.998658, 1e-6) {
		t.Errorf("apply post_insert = %q, want ≈178.998658", q.Get("build.post_insert_mm"))
	}
	for _, k := range []string{"target.brp.x_mm", "target.brp.y_mm", "target.grip.x_mm", "target.grip.y_mm"} {
		if !q.Has(k) {
			t.Errorf("apply link lost %s: %v", k, q)
		}
	}
}

func TestBikeWorkbenchFitTargetsPresetLinks(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		q.Target.BRP = document.Some(query.TargetPoint{XMm: -200, YMm: 710})
		q.Target.Grip = document.Some(query.TargetPoint{XMm: 470, YMm: 720})
	})))
	q := hrefQuery(t, doc, "a#preset-defaults")
	defaults := hrefBike(t, doc, "a#preset-defaults")
	start := querytest.MustResolveBike(t, query.StartBike())
	if defaults.BrpTarget == nil || *defaults.BrpTarget != *start.BrpTarget ||
		defaults.GripTarget == nil || *defaults.GripTarget != *start.GripTarget {
		t.Errorf("Reset Defaults did not restore both targets: %v", q)
	}
	for _, sel := range []string{"a#preset-basis-fork", "a#view-seat"} {
		q = hrefQuery(t, doc, sel)
		if q.Get("target.grip.x_mm") != "470" || q.Get("target.grip.y_mm") != "720" || q.Get("target.brp.x_mm") != "-200" {
			t.Errorf("%s lost a target: %v", sel, q)
		}
	}
	if v := activeViewHref(t, doc); !strings.Contains(v, "target.grip.x_mm=470") {
		t.Errorf("canonical URL = %q, want it to keep the grip target", v)
	}
}

func buildCell(row *goquery.Selection, name string) string {
	return strings.TrimSpace(row.Find(`[data-build-cell="` + name + `"]`).Text())
}

func TestBikeWorkbenchBuildRankingRequiresGrip(t *testing.T) {
	for _, path := range []string{
		bikePath(query.StartBike().WithoutTargets()),
		bikePath(bikeWith(func(q *query.Bike) { q.Target = query.BikeTarget{BRP: q.Target.BRP} })),
		bikePath(bikeWith(func(q *query.Bike) { q.Target = query.BikeTarget{BRP: idmatchBRPTarget()} })),
	} {
		if n := loadBikeDoc(t, path).Find("[data-build-ranking]").Length(); n != 0 {
			t.Errorf("%s: got %d build ranking blocks, want none", path, n)
		}
	}
}

func TestBikeWorkbenchRanksBuilds(t *testing.T) {
	// Rank discrete catalog stem and spacer combinations against the idmatch HandGrip target with BRP off.
	doc := loadBikeDoc(t, bikePath(idmatchGripOnlyBike())+"&view.diagram=stem")
	rows := doc.Find("tr[data-build-rank]")
	if rows.Length() != 5 {
		t.Fatalf("build rows = %d, want 5", rows.Length())
	}
	evaluated := evaluatedBuilds(t, idmatchGripOnlyBike())
	if got := doc.Find("[data-build-evaluated]").Text(); got != evaluated {
		t.Errorf("evaluated = %q, want %q from internal/query", got, evaluated)
	}
	const summaryTail = " stem and spacer combinations placed; top 5 by fit status, BRP miss, Oval R, and cockpit tie-breaks. The saddle fit is kept."
	if got := doc.Find("[data-build-summary]").Text(); got != evaluated+summaryTail {
		t.Errorf("build summary = %q, want the evaluated count %q then the fixed wording", got, evaluated)
	}
	if n := doc.Find("[data-fit-status-legend] dt").Length(); n != 4 {
		t.Errorf("status legend items = %d, want 4", n)
	}
	builds := mustEvaluate(t, idmatchGripOnlyBike()).Builds.Builds
	best := builds[0]
	gripMiss := best.GripMiss()
	for name, want := range map[string]string{
		"status": "Reached", "brp-miss": "—",
		"grip-miss": fmt.Sprintf("(%+.1f, %+.1f) mm · %.1f mm", gripMiss.X(), gripMiss.Y(), gripMiss.Norm()),
	} {
		if got := buildCell(rows.First(), name); got != want {
			t.Errorf("row 1 %s = %q, want %q", name, got, want)
		}
	}
	assertBuildRowsShowRanking(t, doc, idmatchGripOnlyBike())
	headers := doc.Find("table.build-table thead th")
	if headers.Length() != 9 {
		t.Fatalf("build table headers = %d, want 9", headers.Length())
	}
	if got := headers.Eq(1).Text(); got != "Action" {
		t.Errorf("header 2 = %q, want Action", got)
	}
	if got := headers.Eq(2).Text(); got != "Status" {
		t.Errorf("header 3 = %q, want Status", got)
	}
	if got := headers.Eq(3).Text(); got != "Stem" {
		t.Errorf("header 4 = %q, want Stem", got)
	}
	if n := doc.Find(`[data-build-breakdown], [data-build-attr], [data-submitted-score]`).Length(); n != 0 {
		t.Errorf("legacy score elements = %d, want 0", n)
	}

	firstCells := rows.First().Children()
	if firstCells.Eq(1).Find("a[data-build-apply]").Length() != 1 {
		t.Error("row 1 cell 2 has no apply link")
	}
	if got, _ := firstCells.Eq(2).Attr("data-build-cell"); got != "status" {
		t.Errorf("row 1 cell 3 = %q, want status", got)
	}
	if got, _ := firstCells.Eq(3).Attr("data-build-cell"); got != "stem" {
		t.Errorf("row 1 cell 4 = %q, want stem", got)
	}
	links := doc.Find("a[data-build-apply]")
	if links.Length() != 5 {
		t.Fatalf("build apply links = %d, want 5", links.Length())
	}
	links.Each(func(i int, link *goquery.Selection) {
		if got, _ := link.Attr("data-preset"); got != "apply-build" {
			t.Errorf("link %d data-preset = %q, want apply-build", i+1, got)
		}
	})
	q := hrefQuery(t, doc, `tr[data-build-rank="1"] a[data-build-apply]`)
	bestSettings := best.Placement().Settings
	for k, want := range map[string]string{
		"build.stem":       best.StemID(),
		"build.spacers_mm": query.FormatFloat(bestSettings.SpacersMm),
		"target.grip.x_mm": "481",
		"target.grip.y_mm": "726",
		"view.diagram":     "stem",
	} {
		if got := q.Get(k); got != want {
			t.Errorf("build apply %s = %q, want %q", k, got, want)
		}
	}
	if q.Has("target.brp.x_mm") || q.Has("target.brp.y_mm") {
		t.Errorf("build apply link contains a BRP target: %v", q)
	}
}

func TestBikeWorkbenchAppliesCandidateBuild(t *testing.T) {
	x, y := gripTestTarget(t, bikeWith(func(q *query.Bike) {
		q.Build.Stem = "generic-70-+0"
		q.Build.SpacersMm = 10
	}))
	doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		q.Target = gripOnlyTarget(query.TargetPoint{XMm: x, YMm: y})
	})))
	const rankOne = `tr[data-build-rank="1"]`
	row := doc.Find(rankOne)
	for name, want := range map[string]string{"stem": "70 mm, +0°", "spacers": "10 mm", "oval-r": "0.00", "status": "Reached"} {
		if got := buildCell(row, name); got != want {
			t.Errorf("row 1 %s = %q, want %q", name, got, want)
		}
	}
	applied, ok := row.Find("a[data-build-apply]").Attr("href")
	if !ok {
		t.Fatal("missing rank 1 apply link")
	}
	doc = loadBikeDoc(t, applied)
	if got := metricText(doc, "fit-grip-miss"); got != "0.0 mm" {
		t.Errorf("HandGrip miss after applying = %q, want 0.0 mm", got)
	}
	if got := buildCell(doc.Find(rankOne), "stem"); got != "70 mm, +0°" {
		t.Errorf("row 1 stem after applying = %q, want 70 mm, +0°", got)
	}
}

func TestBikeWorkbenchBuildRankingKeepsSaddleFitAndTargets(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		withLegacyPost(q)
		q.Target.BRP = idmatchBRPTarget()
		q.Target.Grip = idmatchGripTarget()
	})))
	row := doc.Find(`tr[data-build-rank="1"]`)
	// The saddle stops at the rail limit on the target's BRP height circle,
	// 2.78° forward of the target's 72.93° chart angle.
	for name, want := range map[string]string{"status": "Rear limit", "brp-miss": "2.78° fwd"} {
		if got := buildCell(row, name); got != want {
			t.Errorf("row 1 %s = %q, want %q", name, got, want)
		}
	}
	q := hrefQuery(t, doc, `tr[data-build-rank="1"] a[data-build-apply]`)
	for k, want := range map[string]string{
		"build.rail_offset_mm": "-10", "build.spacers_mm": "0",
		"target.brp.x_mm": "-219", "target.brp.y_mm": "713.1", "target.grip.x_mm": "481", "target.grip.y_mm": "726",
	} {
		if got := q.Get(k); got != want {
			t.Errorf("build apply %s = %q, want %q", k, got, want)
		}
	}
	if ext, err := strconv.ParseFloat(q.Get("build.post_insert_mm"), 64); err != nil || !near(ext, 178.998658, 1e-6) {
		t.Errorf("build apply post_insert = %q, want ≈178.998658", q.Get("build.post_insert_mm"))
	}
	if n := doc.Find("#apply-fitting").Length(); n != 1 {
		t.Errorf("continuous apply links = %d, want 1", n)
	}
}

func TestWorkbenchHandlebarReferenceHandGrip(t *testing.T) {
	entryURL, err := url.Parse(query.BikeEntryURL())
	if err != nil {
		t.Fatal(err)
	}
	placed := mustPlace(t, querytest.MustResolveBike(t, decodeHref(t, entryURL.String()).Query))
	grip := placed.Handlebar.HandGrip.Origin()
	clamp := placed.Handlebar.BarClamp.Origin()
	wantOffset := catalog.DefaultHandlebar().Part.GripInBar()
	if !near(grip.X()-clamp.X(), wantOffset.X(), 1e-6) || !near(grip.Y()-clamp.Y(), wantOffset.Y(), 1e-6) {
		t.Errorf("clamp->HandGrip = (%.6f, %.6f), want (%.6f, %.6f)",
			grip.X()-clamp.X(), grip.Y()-clamp.Y(), wantOffset.X(), wantOffset.Y())
	}
}

func TestBikeWorkbenchDefaultHandlebar(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(query.StartBike()))
	for _, sel := range []string{`select[name="bar"]`, `select[name="bar_options"]`, `input[name="bar_roll"]`} {
		if n := doc.Find(sel).Length(); n != 0 {
			t.Errorf("found %d %s controls, want 0", n, sel)
		}
	}
	if label := doc.Find(`[data-metric="brp-grip-dist"]`).Parent().Text(); !strings.Contains(label, "Tumbleweed Persuader 20°") {
		t.Errorf("BRP to HandGrip label = %q, want Tumbleweed Persuader 20°", label)
	}
	canonical := activeViewHref(t, doc)
	u, err := url.Parse(canonical)
	if err != nil {
		t.Fatalf("parse canonical URL: %v", err)
	}
	for _, key := range []string{"bar", "bar_roll", "bar_options"} {
		if u.Query().Has(key) {
			t.Errorf("canonical URL %q unexpectedly contains %q", canonical, key)
		}
	}
}

func TestBikeWorkbenchSeatpostSelect(t *testing.T) {
	posts := catalog.Seatposts()
	doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) { q.Build.Seatpost = "setback_0" })))

	options := doc.Find(`select[name="build.seatpost"] option`)
	if options.Length() != len(posts) {
		t.Fatalf("seatpost option count = %d, want %d", options.Length(), len(posts))
	}
	for i, want := range posts {
		opt := options.Eq(i)
		if got, _ := opt.Attr("value"); got != want.ID {
			t.Errorf("option %d value = %q, want %q", i, got, want.ID)
		}
	}
	if got, _ := doc.Find(`select[name="build.seatpost"] option[selected]`).Attr("value"); got != "setback_0" {
		t.Errorf("selected seatpost = %q, want setback_0", got)
	}
	if got := strings.TrimSpace(doc.Find(`[data-metric="post-setback"]`).Text()); got != "0.0 mm" {
		t.Errorf("post-setback = %q, want 0.0 mm", got)
	}
	if note := doc.Find(`[data-note="post-setback"]`).Text(); !strings.Contains(note, "insertion 100–290 mm (frame and post) · length 400 mm · clamp 40 mm") {
		t.Errorf("post-setback note = %q, want insertion 100–290 mm (frame and post) · length 400 mm · clamp 40 mm", note)
	}
	canonHref := activeViewHref(t, doc)
	if canonURL, err := url.Parse(canonHref); err != nil || canonURL.Query().Get("build.seatpost") != "setback_0" || canonURL.Query().Has("post_setback") {
		t.Errorf("canonical URL = %q, want post=setback_0 and no post_setback", canonHref)
	}

	defaultDoc := loadBikeDoc(t, bikePath(query.StartBike()))
	if got, _ := defaultDoc.Find(`select[name="build.seatpost"] option[selected]`).Attr("value"); got != "redshift_shockstop_pro" {
		t.Errorf("default selected seatpost = %q, want redshift_shockstop_pro", got)
	}
	redshiftBike := bikeWith(func(q *query.Bike) { q.Build.Seatpost = "redshift_shockstop_pro" })
	redshiftDoc := loadBikeDoc(t, bikePath(redshiftBike))
	if got := strings.TrimSpace(redshiftDoc.Find(`[data-metric="post-setback"]`).Text()); got != "12.5 mm" {
		t.Errorf("redshift post-setback = %q, want 12.5 mm", got)
	}
	bike := mustPlace(t, querytest.MustResolveBike(t, redshiftBike))
	wantHeight := fmt.Sprintf("%.1f mm", bike.BRPHeightMm())
	if got := strings.TrimSpace(redshiftDoc.Find(`[data-metric="brp-height"]`).Text()); got != wantHeight {
		t.Errorf("redshift brp-height = %q, want %q", got, wantHeight)
	}
}

func TestBikeWorkbenchSeatpostSurvivesLinks(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		q.Build.Seatpost = "setback_15"
		q.Target.BRP = idmatchBRPTarget()
		q.Target.Grip = idmatchGripTarget()
	}))+"&view.diagram=seat")
	assertHasPost := func(label, href string) {
		t.Helper()
		u, err := url.Parse(href)
		if err != nil {
			t.Fatalf("%s invalid URL %q: %v", label, href, err)
		}
		if got := u.Query().Get("build.seatpost"); got != "setback_15" {
			t.Errorf("%s post = %q, want setback_15 (%s)", label, got, href)
		}
	}
	canon := activeViewHref(t, doc)
	assertHasPost("canonical", canon)
	doc.Find(`a[data-diagram-view]`).Each(func(i int, s *goquery.Selection) {
		href, _ := s.Attr("href")
		assertHasPost(fmt.Sprintf("diagram-view %d", i), href)
	})
	basisHref, _ := doc.Find(`a[data-preset="basis-fork"]`).Attr("href")
	assertHasPost("basis-fork", basisHref)
	applyHref, _ := doc.Find(`#apply-fitting`).Attr("href")
	assertHasPost("apply-fitting", applyHref)
	buildLinks := doc.Find(`[data-build-apply]`)
	if buildLinks.Length() == 0 {
		t.Fatal("expected [data-build-apply] links")
	}
	buildLinks.Each(func(i int, s *goquery.Selection) {
		href, _ := s.Attr("href")
		assertHasPost(fmt.Sprintf("build-apply %d", i), href)
	})
	defaultsHref, _ := doc.Find(`a[data-preset="defaults"]`).Attr("href")
	if u, err := url.Parse(defaultsHref); err != nil || u.Query().Get("build.seatpost") != "redshift_shockstop_pro" {
		t.Errorf("defaults href = %q, want post=%s", defaultsHref, "redshift_shockstop_pro")
	}
}

// An unknown query key is rejected, not silently ignored.
func TestBikeWorkbenchRejectsUnknownAndRetiredKeys(t *testing.T) {
	for _, key := range []string{"bar_option"} {
		t.Run(key, func(t *testing.T) {
			doc := loadBikeDocStatus(t, "/bike?"+key+"=all", http.StatusBadRequest)
			msg := strings.TrimSpace(doc.Find("#form-error").Text())
			if !strings.Contains(msg, key+": unknown key") {
				t.Errorf("#form-error = %q, want %s: unknown key", msg, key)
			}
			if doc.Find("svg.diagram").Length() != 0 {
				t.Errorf("400 page must not render the diagram")
			}
			if doc.Find("form.controls").Length() != 1 {
				t.Errorf("400 page must keep the editable controls form")
			}
		})
	}
}

func TestBikeWorkbenchSaddleFitKeepsSelectedPost(t *testing.T) {
	for _, tc := range []struct {
		name, post  string
		brp         query.TargetPoint
		wantOutcome string
	}{
		{"rail limit", "setback_0", querytest.IdmatchTargets().BRP, "limited by saddle rail offset"},
		{"reached", "setback_25", query.TargetPoint{XMm: -189, YMm: 713.1}, "reached"},
		{"insertion and rail limit", "redshift_shockstop_pro", query.TargetPoint{XMm: -156.97, YMm: 757.49}, "limited by seatpost insertion, saddle rail offset"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
				q.Build.Seatpost = tc.post
				q.Target = query.BikeTarget{BRP: document.Some(tc.brp)}
			})))
			if got := metricText(doc, "fit-saddle-outcome"); got != tc.wantOutcome {
				t.Errorf("fit-saddle-outcome = %q, want %q", got, tc.wantOutcome)
			}
			applyHref, _ := doc.Find(`#apply-fitting`).Attr("href")
			if u, err := url.Parse(applyHref); err != nil || u.Query().Get("build.seatpost") != tc.post {
				t.Errorf("#apply-fitting href = %q, want post=%s", applyHref, tc.post)
			}
		})
	}
}

func assertSelectedForkOptions(t *testing.T, doc *goquery.Document, want string) {
	t.Helper()
	selected := doc.Find(`select[name="settings.fork_options"] option[selected]`)
	if got, _ := selected.Attr("value"); got != want || selected.Length() != 1 {
		t.Errorf("selected fork_options = %q (%d selected options), want %q", got, selected.Length(), want)
	}
}

func TestBikeWorkbenchForkOptionsDefaultKeepsSubmittedFork(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(q *query.Bike)
		fork string
	}{
		{"rigid", func(*query.Bike) {}, "Lithic Carbon Mountain (495/44)"},
		{"suspension", func(q *query.Bike) {
			q.Build.Fork = "sid_d1_100"
			q.Settings.SagPct["sid_d1_100"] = 25
		}, "RockShox SID D1 100mm (from Matt's fork), 25% sag (479.5/44)"},
		{"Basis", func(q *query.Bike) { *q = q.WithBasisFork() }, "Chart Basis Fork (495/51)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fitted := bikeWith(func(q *query.Bike) {
				q.Target.BRP = document.Optional[query.TargetPoint]{}
				q.Target.Hands = document.Some("fixed")
				tc.edit(q)
			})
			doc := loadBikeDoc(t, bikePath(fitted))
			options := doc.Find(`select[name="settings.fork_options"] option`)
			if options.Length() != 2 || options.Eq(1).Text() != "All 12 fork setups" {
				t.Errorf("fork_options options = %v, want Selected fork only and All 12 fork setups", options.Map(func(_ int, option *goquery.Selection) string { return option.Text() }))
			}
			assertSelectedForkOptions(t, doc, "selected")
			if got := doc.Find("[data-build-evaluated]").Text(); got == "" {
				t.Errorf("evaluated count is empty")
			}
			rows := doc.Find("tr[data-build-rank]")
			if rows.Length() != 5 {
				t.Fatalf("build rows = %d, want 5", rows.Length())
			}
			first := buildCell(rows.First(), "fork")
			rows.Each(func(i int, row *goquery.Selection) {
				if got := buildCell(row, "fork"); got != first || (tc.fork != "" && got != tc.fork) {
					t.Errorf("row %d fork = %q, want %q", i+1, got, first)
				}
				q := hrefQuery(t, doc, fmt.Sprintf(`tr[data-build-rank="%d"] a[data-build-apply]`, i+1))
				if got := q.Get("settings.fork_options"); got != query.ForkOptionsSelected {
					t.Errorf("row %d Apply fork_options = %q, want %s", i+1, got, query.ForkOptionsSelected)
				}
			})
			best := mustEvaluate(t, fitted).Builds.Builds[0]
			st := best.Placement().Settings
			_, statusLabel := fitStatusPresentation(best.Status())
			for cell, want := range map[string]string{
				"status": statusLabel,
				"oval-r": fmt.Sprintf("%.2f", best.GripR()),
				"stem":   fmt.Sprintf("%.0f mm, %+.0f°", st.StemLengthMm, float64(st.StemAngleDeg)),
			} {
				if got := buildCell(rows.First(), cell); got != want {
					t.Errorf("row 1 %s = %q, want %q", cell, got, want)
				}
			}
		})
	}
}

const (
	forkLithic      = "Lithic Carbon Mountain (495/44)"
	firstBuildApply = `tr[data-build-rank="1"] a[data-build-apply]`
)

func mustEvaluate(t *testing.T, q query.Bike) query.BikeResult {
	t.Helper()
	res, err := querytest.MustResolveBike(t, q).Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate(%s): %v", document.Flatten(q).Encode(), err)
	}
	return res
}

// assertBuildRowsShowRanking checks that each rendered build row shows the
// query's build of the same rank.
func assertBuildRowsShowRanking(t *testing.T, doc *goquery.Document, q query.Bike) {
	t.Helper()
	builds := mustEvaluate(t, q).Builds.Builds
	rows := doc.Find("tr[data-build-rank]")
	if rows.Length() != len(builds) {
		t.Fatalf("build rows = %d, want %d", rows.Length(), len(builds))
	}
	for i, b := range builds {
		placement := b.Placement()
		st := placement.Settings
		onFork := q
		onFork.Build.Fork = b.ForkID
		fork := querytest.MustResolveBike(t, onFork).ForkOption.Fork
		_, statusLabel := fitStatusPresentation(b.Status())
		for cell, want := range map[string]string{
			"fork":    forkCellName(fork.Name, fork.Travel.IsSuspension(), st.SagPct, placement.Frameset.EffectiveA2cMm, placement.Frameset.ForkRakeMm),
			"stem":    fmt.Sprintf("%.0f mm, %+.0f°", st.StemLengthMm, float64(st.StemAngleDeg)),
			"spacers": fmt.Sprintf("%.0f mm", st.SpacersMm),
			"oval-r":  fmt.Sprintf("%.2f", b.GripR()),
			"status":  statusLabel,
		} {
			if got := buildCell(rows.Eq(i), cell); got != want {
				t.Errorf("row %d %s = %q, want %q", i+1, cell, got, want)
			}
		}
	}
}

func TestBikeWorkbenchFitsBuildsAcrossAllForks(t *testing.T) {
	allForks := bikeWith(func(q *query.Bike) {
		q.Settings.ForkOptions = "all"
		q.Target.BRP = document.Optional[query.TargetPoint]{}
		q.Target.Hands = document.Some("fixed")
	})
	doc := loadBikeDoc(t, bikePath(allForks)+"&view.diagram=stem")
	evaluated := doc.Find("[data-build-evaluated]")
	if got, want := evaluated.Text(), evaluatedBuilds(t, allForks); got != want {
		t.Errorf("evaluated = %q, want %q from internal/query", got, want)
	}
	if got := evaluated.Parent().Text(); !strings.Contains(got, "fork, stem, and spacer combinations") || !strings.Contains(got, "The saddle is refitted for each fork.") {
		t.Errorf("build count note = %q", got)
	}
	assertBuildRowsShowRanking(t, doc, allForks)
	best := mustEvaluate(t, allForks).Builds.Builds[0]
	st := best.Placement().Settings
	// Applying a build selects its fork with the a2c and cup that choosing the
	// fork by hand gives.
	chosen := querytest.MustResolveBike(t, bikeWith(func(q *query.Bike) { q.Build.Fork = best.ForkID })).Params
	q := hrefQuery(t, doc, firstBuildApply)
	for key, want := range map[string]string{
		"build.fork": best.ForkID, "build.stem": best.StemID(),
		"build.spacers_mm": query.FormatFloat(st.SpacersMm), "settings.fork_options": "all", "build.seatpost": "redshift_shockstop_pro",
	} {
		if got := q.Get(key); got != want {
			t.Errorf("row 1 Apply %s = %q, want %q", key, got, want)
		}
	}
	if q.Has("build.fork_a2c_mm") || q.Has("build.lower_cup_mm") {
		t.Errorf("row 1 Apply carries the fork's A2C or cup, want both unset: %v", q)
	}
	if st.SagPct != 0 {
		if got, want := q.Get("settings.sag_pct."+best.ForkID), query.FormatFloat(st.SagPct); got != want {
			t.Errorf("row 1 Apply sag = %q, want %q", got, want)
		}
	}
	if got := hrefBike(t, doc, firstBuildApply).Params.LowerCupMm; got != chosen.LowerCupMm {
		t.Errorf("row 1 Apply reopens with %.2f mm lower stack, want %.2f mm", got, chosen.LowerCupMm)
	}
}

func TestBikeWorkbenchForkOptionsWithSaddle(t *testing.T) {
	allForks := bikeWith(func(q *query.Bike) {
		withLegacyPost(q)
		q.Settings.ForkOptions = "all"
		q.Target.BRP = idmatchBRPTarget()
		q.Target.Grip = idmatchGripTarget()
	})
	doc := loadBikeDoc(t, bikePath(allForks))
	// Every fork's saddle stops at the rail limit forward of the BRP target,
	// which moves the HandGrip target forward with it (by 41 to 56 mm). Every
	// build then reaches at maximum stem length and the forks rank by how
	// little the moved target pulls away.
	assertBuildRowsShowRanking(t, doc, allForks)
	builds := mustEvaluate(t, allForks).Builds.Builds
	for i := range builds {
		row := doc.Find("tr[data-build-rank]").Eq(i)
		for cell, want := range map[string]string{"status": "Rear limit", "stem": "120 mm, -30°"} {
			if got := buildCell(row, cell); got != want {
				t.Errorf("row %d %s = %q, want %q", i+1, cell, got, want)
			}
		}
	}
	best := builds[0]
	// The saddle sits forward of the target at its BRP height, so the
	// target's chart angle is smaller than the placed one.
	bestAngleMiss, ok := best.BRPAngleMiss()
	if !ok || !(bestAngleMiss < 0) {
		t.Fatalf("best BRPAngleMiss = (%v, %v), want negative", bestAngleMiss, ok)
	}
	wantMiss := fmt.Sprintf("%.2f° fwd", -float64(bestAngleMiss))
	if got := buildCell(doc.Find(`tr[data-build-rank="1"]`), "brp-miss"); got != wantMiss {
		t.Errorf("row 1 BRP miss = %q, want %q", got, wantMiss)
	}
	q := hrefQuery(t, doc, firstBuildApply)
	for key, value := range map[string]string{"build.fork": best.ForkID, "build.rail_offset_mm": "-10"} {
		if got := q.Get(key); got != value {
			t.Errorf("row 1 Apply %s = %q, want %q", key, got, value)
		}
	}
	wantIns := best.Placement().Settings.PostInsertMm
	if ins, err := strconv.ParseFloat(q.Get("build.post_insert_mm"), 64); err != nil || !near(ins, wantIns, 1e-5) {
		t.Errorf("row 1 Apply post_insert = %q, want %v", q.Get("build.post_insert_mm"), wantIns)
	}
	href, _ := doc.Find(firstBuildApply).Attr("href")
	applied := loadBikeDoc(t, href)
	if got, _ := applied.Find(`select[name="build.fork"] option[selected]`).Attr("value"); got != best.ForkID {
		t.Errorf("applied fork = %q, want %q", got, best.ForkID)
	}
	assertSelectedForkOptions(t, applied, "all")
	// Applying the top build keeps the same ranking.
	before := doc.Find("tr[data-build-rank] [data-build-cell=oval-r]").Text()
	if got := applied.Find("tr[data-build-rank] [data-build-cell=oval-r]").Text(); got != before {
		t.Errorf("applied oval-r values = %q, want %q", got, before)
	}
}

func workbenchCanonicalQuery(t *testing.T, doc *goquery.Document) url.Values {
	t.Helper()
	u, err := url.Parse(activeViewHref(t, doc))
	if err != nil {
		t.Fatalf("parse canonical URL: %v", err)
	}
	return u.Query()
}

func TestBikeWorkbenchKeepsForkOptionsWithoutTarget(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		q.Settings.ForkOptions = "all"
		q.Target = query.BikeTarget{}
	}))+"&view.diagram=seat")
	if n := doc.Find("[data-build-ranking]").Length(); n != 0 {
		t.Errorf("build ranking blocks = %d, want none", n)
	}
	assertSelectedForkOptions(t, doc, "all")
	if got := workbenchCanonicalQuery(t, doc).Get("settings.fork_options"); got != "all" {
		t.Errorf("canonical fork_options = %q, want all", got)
	}
	for _, sel := range []string{"#view-bike", "#view-seat", "#view-stem", "#preset-basis-fork"} {
		if got := hrefQuery(t, doc, sel).Get("settings.fork_options"); got != "all" {
			t.Errorf("%s fork_options = %q, want all", sel, got)
		}
	}
	if got := hrefQuery(t, doc, "#preset-defaults").Get("settings.fork_options"); got != query.ForkOptionsSelected {
		t.Errorf("Reset Defaults fork_options = %q, want the starting %s", got, query.ForkOptionsSelected)
	}
}

func TestBikeWorkbenchForkOptionsErrorPage(t *testing.T) {
	doc := loadBikeDocStatus(t, bikePath(bikeWith(func(q *query.Bike) {
		q.Settings.ForkOptions = "all"
		q.Build.SpacersMm = -1
	})), http.StatusBadRequest)
	assertSelectedForkOptions(t, doc, "all")
	if got := hrefQuery(t, doc, "#preset-basis-fork").Get("settings.fork_options"); got != "all" {
		t.Errorf("error-page basis preset fork_options = %q, want all", got)
	}
}

func TestBikeWorkbenchShowsInsertionBoundsAndExposedLength(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) { q.Build.Seatpost = "setback_0" })))
	input := doc.Find("#ctrl-post-insert")
	for attr, want := range map[string]string{"min": "100", "max": "290", "value": "", "placeholder": "195"} {
		if got, _ := input.Attr(attr); got != want {
			t.Errorf("generic post insertion %s = %q, want %q", attr, got, want)
		}
	}
	if got := metricText(doc, "post-exposed"); got != "205.0 mm" {
		t.Errorf("exposed length = %q, want 205.0 mm", got)
	}

	// The Redshift's own limits are inside the default frame's, so they bound
	// the input, and insertion defaults to their midpoint.
	post := stockRedshift(t)
	limits, mid := post.Part.InsertionLimits(), post.Part.InsertionLimits().Midpoint()
	redshift := loadBikeDoc(t, bikePath(query.StartBike()))
	input = redshift.Find("#ctrl-post-insert")
	for attr, want := range map[string]string{"min": fmt.Sprintf("%.0f", limits.Min()), "max": fmt.Sprintf("%.0f", limits.Max()), "value": "", "placeholder": query.FormatFloat(mid)} {
		if got, _ := input.Attr(attr); got != want {
			t.Errorf("Redshift insertion %s = %q, want %q", attr, got, want)
		}
	}
	if got, want := metricText(redshift, "post-exposed"), fmt.Sprintf("%.1f mm", post.TotalLengthMm()-mid); got != want {
		t.Errorf("Redshift exposed length = %q, want %q", got, want)
	}
}

func stockRedshift(t *testing.T) catalog.Seatpost {
	t.Helper()
	post, ok := catalog.SeatpostByID("redshift_shockstop_pro")
	if !ok {
		t.Fatal("catalog has no redshift_shockstop_pro")
	}
	return post
}

// Switching to a shorter-travel post keeps the submitted insertion and
// validates it against the new post, never clamping it; the correction link
// path uses its bounds.
func TestBikeWorkbenchPostSwitchKeepsInsertionAndRecovers(t *testing.T) {
	// 275 mm is legal for the generic post (100–290) but beyond the Redshift's
	// maximum.
	post := stockRedshift(t)
	maxIns := post.Part.InsertionLimits().Max()
	maxExposed := fmt.Sprintf("%.1f mm", post.TotalLengthMm()-maxIns)
	withPostInsertion := func(seatpost string, insertionMm float64) query.Bike {
		return bikeWith(func(q *query.Bike) {
			q.Build.Seatpost = seatpost
			q.Build.PostInsertMm = document.Some(insertionMm)
		})
	}
	generic := loadBikeDoc(t, bikePath(withPostInsertion("setback_0", 275)))
	if got := metricText(generic, "post-exposed"); got != "125.0 mm" {
		t.Errorf("generic exposed length = %q, want 125.0 mm", got)
	}
	errDoc := loadBikeDocStatus(t, bikePath(withPostInsertion("redshift_shockstop_pro", 275)), http.StatusBadRequest)
	input := errDoc.Find("#ctrl-post-insert")
	if got, _ := input.Attr("value"); got != "275" {
		t.Errorf("error echo = %q, want the submitted 275", got)
	}
	if inv, _ := input.Attr("aria-invalid"); inv != "true" {
		t.Errorf("aria-invalid = %q, want true", inv)
	}
	if got, want := input.AttrOr("max", ""), fmt.Sprintf("%.0f", maxIns); got != want {
		t.Errorf("error page max = %q, want the Redshift's %q", got, want)
	}
	if got, _ := errDoc.Find(`select[name="build.seatpost"] option[selected]`).Attr("value"); got != "redshift_shockstop_pro" {
		t.Errorf("selected post = %q, want redshift_shockstop_pro", got)
	}

	fixed := loadBikeDoc(t, bikePath(withPostInsertion("redshift_shockstop_pro", maxIns)))
	if got := metricText(fixed, "post-exposed"); got != maxExposed {
		t.Errorf("corrected exposed length = %q, want %q", got, maxExposed)
	}

	// Switching the post in the form keeps the typed insertion and reports
	// it against the new post's bounds.
	rec, switched := submitForm(t, generic, map[string]string{"build.seatpost": "redshift_shockstop_pro"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("post switch status = %d, want 400", rec.Code)
	}
	assertTypedValueReported(t, "post switch", switched, "build.post_insert_mm", "#ctrl-post-insert", "275")

	// A typed rail offset beyond the rails survives a frame switch the same
	// way.
	railErr := loadBikeDocStatus(t, bikePath(bikeWith(func(q *query.Bike) { q.Build.RailOffsetMm = document.Some(15.0) })), http.StatusBadRequest)
	assertTypedValueReported(t, "rail offset", railErr, "build.rail_offset_mm", "#ctrl-rail-offset", "15")
	rec, railSwitched := submitForm(t, railErr, map[string]string{"frame": "surly-krampus", "size": "L", "build.fork": "surly_krampus_483"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("frame switch with a typed rail offset status = %d, want 400", rec.Code)
	}
	if got := selectedValue(railSwitched, "frame"); got != "surly-krampus" {
		t.Errorf("frame after switch = %q, want surly-krampus", got)
	}
	assertTypedValueReported(t, "rail offset frame switch", railSwitched, "build.rail_offset_mm", "#ctrl-rail-offset", "15")
}

// assertTypedValueReported checks an error page names path and echoes the
// typed value, unclamped, in the invalid input.
func assertTypedValueReported(t *testing.T, label string, doc *goquery.Document, path, selector, typed string) {
	t.Helper()
	if msg := doc.Find("#form-error").Text(); !strings.Contains(msg, path) {
		t.Errorf("%s: error %q does not name %s", label, msg, path)
	}
	input := doc.Find(selector)
	if got := input.AttrOr("value", ""); got != typed {
		t.Errorf("%s: %s value = %q, want the typed %s", label, path, got, typed)
	}
	if got := input.AttrOr("aria-invalid", ""); got != "true" {
		t.Errorf("%s: %s aria-invalid = %q, want true", label, path, got)
	}
}

// An applied fitted build keeps its exact insertion through view links and reload.
func TestBikeWorkbenchAppliedFitSurvivesNavigationAndReload(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) { q.Target.BRP = idmatchBRPTarget() })))
	applyHref, _ := doc.Find("#apply-fitting").Attr("href")
	applied := loadBikeDoc(t, applyHref)
	want, _ := applied.Find("#ctrl-post-insert").Attr("value")
	if want == "" {
		t.Fatal("applied build has no post_insert value")
	}
	canon := activeViewHref(t, applied)
	for _, href := range []string{canon, applyHref} {
		reloaded := loadBikeDoc(t, href)
		if got, _ := reloaded.Find("#ctrl-post-insert").Attr("value"); got != want {
			t.Errorf("reload of %s: post_insert = %q, want %q", href, got, want)
		}
	}
	applied.Find(`a[data-diagram-view]`).Each(func(i int, s *goquery.Selection) {
		href, _ := s.Attr("href")
		view := loadBikeDoc(t, href)
		if got, _ := view.Find("#ctrl-post-insert").Attr("value"); got != want {
			t.Errorf("view link %d: post_insert = %q, want %q", i, got, want)
		}
	})
}

// railCenterOf reads the saddle-rail outline's origin (its RailCenter) from its transform.
func railCenterOf(t *testing.T, doc *goquery.Document) svgPoint {
	t.Helper()
	rect := doc.Find(`.component-outlines rect[data-component="saddle-rail"]`)
	transform, _ := rect.Attr("transform")
	var p svgPoint
	if _, err := fmt.Sscanf(transform, "translate(%f %f)", &p.X, &p.Y); err != nil {
		t.Fatalf("saddle-rail transform %q: %v", transform, err)
	}
	return p
}

// The seat close-up draws the rail at RailCenter and the saddle profile through
// the raised BRP and SitBones, frames every landmark and outline for level and
// pitched rails, and uses the same coordinates as the whole-bike view.
func TestBikeWorkbenchSeatViewShowsRaisedSaddleAboveRails(t *testing.T) {
	for _, pitch := range []pose.Deg{-5, 5, -15} {
		t.Run(fmt.Sprintf("settings.saddle_top_pitch_deg=%v", float64(pitch)), func(t *testing.T) {
			pitched := bikePath(bikeWith(func(q *query.Bike) { q.Settings.SaddleTopPitchDeg = pitch }))
			seat := loadBikeDoc(t, pitched+"&view.diagram=seat")
			whole := loadBikeDoc(t, pitched+"&view.diagram=bike")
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
				rect := seat.Find(fmt.Sprintf(`.component-outlines rect[data-component=%q]`, component))
				for _, c := range renderedRectCorners(t, rect) {
					if !box.contains(c) {
						t.Errorf("viewBox %+v cuts off %s corner %+v", box, component, c)
					}
				}
			}

			// The rail outline sits at RailCenter, and BRP is 20 mm along and 37.25 mm
			// above it along the rails' +Y, whatever the pitch.
			rail := railCenterOf(t, seat)
			center := landmarkCentre(t, seat, "RailCenter")
			if !near(math.Hypot(rail.X-center.X, rail.Y-center.Y), 0, 0.02) {
				t.Errorf("rail outline at %+v, RailCenter at %+v", rail, center)
			}
			brp := landmarkCentre(t, seat, "BRP")
			assertWebNear(t, "RailCenter to BRP", math.Hypot(brp.X-rail.X, brp.Y-rail.Y), math.Hypot(20, 37.25), 0.02)
			sit := landmarkCentre(t, seat, "SitBones")
			assertWebNear(t, "RailCenter to SitBones", math.Hypot(sit.X-rail.X, sit.Y-rail.Y), math.Hypot(-47, 50), 0.02)

			if pitch == -5 {
				// Level rails: the whole saddle profile is drawn above (smaller SVG Y than) the rail.
				if brp.Y >= rail.Y || sit.Y >= rail.Y {
					t.Errorf("profile (BRP y %v, SitBones y %v) is not above the rail (y %v)", brp.Y, sit.Y, rail.Y)
				}
				assertWebNear(t, "BRP height above the rail", rail.Y-brp.Y, 37.25, 0.02)
				assertWebNear(t, "SitBones height above the rail", rail.Y-sit.Y, 50, 0.02)
			}
			profile := seat.Find(`.bike-segments line[data-segment="saddle-profile"]`)
			for attr, want := range map[string]svgPoint{"1": sit, "2": brp} {
				x, _ := profile.Attr("x" + attr)
				y, _ := profile.Attr("y" + attr)
				gx, _ := strconv.ParseFloat(x, 64)
				gy, _ := strconv.ParseFloat(y, 64)
				if !near(math.Hypot(gx-want.X, gy-want.Y), 0, 0.02) {
					t.Errorf("saddle-profile end %s at (%v, %v), want %+v", attr, gx, gy, want)
				}
			}
		})
	}
}

// near reports whether got is within tol of want. It is false when either
// value is NaN, so a NaN result fails the check instead of slipping through.
func near(got, want, tol float64) bool {
	return math.Abs(got-want) <= tol
}

func assertWebNear(t *testing.T, label string, got, want, tol float64) {
	t.Helper()
	if !near(got, want, tol) {
		t.Errorf("%s = %v, want %v (±%v)", label, got, want, tol)
	}
}

// Insertion defaults to the midpoint of its allowed range, and the default
// build is placed there.
func TestBikeWorkbenchDefaultInsertionMidpointQ109(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(query.StartBike()))
	if got, _ := doc.Find(`select[name="build.seatpost"] option[selected]`).Attr("value"); got != "redshift_shockstop_pro" {
		t.Errorf("selected post = %q, want redshift_shockstop_pro", got)
	}
	post := stockRedshift(t)
	mid := post.Part.InsertionLimits().Midpoint()
	if got, want := doc.Find("#ctrl-post-insert").AttrOr("placeholder", ""), query.FormatFloat(mid); got != want {
		t.Errorf("post_insert placeholder = %q, want the %q midpoint", got, want)
	}
	if got, want := metricText(doc, "post-exposed"), fmt.Sprintf("%.1f mm", post.TotalLengthMm()-mid); got != want {
		t.Errorf("exposed length = %q, want %q", got, want)
	}
	atMid := mustPlace(t, querytest.MustResolveBike(t, bikeWith(func(q *query.Bike) { q.Build.PostInsertMm = document.Some(mid) })))
	if got, want := metricText(doc, "brp-height"), fmt.Sprintf("%.1f mm", atMid.BRPHeightMm()); got != want {
		t.Errorf("BRP height = %q, want %q", got, want)
	}
	brp, want := mustPlace(t, querytest.MustResolveBike(t, query.StartBike())).Saddle.BRP.Origin(), atMid.Saddle.BRP.Origin()
	assertWebNear(t, "BRP.X", brp.X(), want.X(), 1e-9)
	assertWebNear(t, "BRP.Y", brp.Y(), want.Y(), 1e-9)

	setback := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) { q.Build.Seatpost = "setback_0" })))
	if got, _ := setback.Find("#ctrl-post-insert").Attr("placeholder"); got != "195" {
		t.Errorf("setback_0 post_insert placeholder = %q, want the 195 midpoint", got)
	}
	if got := metricText(setback, "post-exposed"); got != "205.0 mm" {
		t.Errorf("setback_0 exposed length = %q, want 205.0 mm", got)
	}
}

func TestBikeWorkbenchFrameHandlingReadouts(t *testing.T) {
	cases := []struct {
		name      string
		path      string
		wantTrail string
		wantRC    string
		wantRatio string
	}{
		{
			name:      "default Lithic",
			path:      bikePath(query.StartBike()),
			wantTrail: "107.0 mm",
			wantRC:    "435.1 mm",
			wantRatio: "38.0%",
		},
		{
			name: "Fox 34 at 20%",
			path: bikePath(bikeWith(func(q *query.Bike) {
				q.Build.Fork = "fox34_120-534x44"
				q.Settings.SagPct["fox34_120-534x44"] = 20
			})),
			wantTrail: "112.0 mm",
			wantRC:    "435.8 mm",
			wantRatio: "37.9%",
		},
		{
			name:      "basis",
			path:      bikePath(query.StartBike().WithBasisFork()),
			wantTrail: "94.5 mm",
			wantRC:    "434.3 mm",
			wantRatio: "37.8%",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := loadBikeDoc(t, tc.path)
			if got := metricText(doc, "trail"); got != tc.wantTrail {
				t.Errorf("trail = %q, want %q", got, tc.wantTrail)
			}
			if got := metricText(doc, "rear-center"); got != tc.wantRC {
				t.Errorf("rear-center = %q, want %q", got, tc.wantRC)
			}
			if got := metricText(doc, "rc-wb"); got != tc.wantRatio {
				t.Errorf("rc-wb = %q, want %q", got, tc.wantRatio)
			}
		})
	}
}

func TestBikeWorkbenchBuildStatusesAndLegend(t *testing.T) {
	reached := bikeWith(func(q *query.Bike) {
		q.Build.Seatpost = "setback_25"
		q.Target.BRP = document.Some(query.TargetPoint{XMm: -189, YMm: 713.1})
		q.Target.Grip = idmatchGripTarget()
	})
	doc := loadBikeDoc(t, bikePath(reached))
	row := doc.Find(`tr[data-build-rank="1"]`)
	if got, _ := row.Find("[data-fit-status]").Attr("data-fit-status"); got != "reached" {
		t.Errorf("row 1 data-fit-status = %q, want reached", got)
	}
	topBuild := mustEvaluate(t, reached).Builds.Builds[0]
	for name, want := range map[string]string{
		"status":   "Reached",
		"oval-r":   fmt.Sprintf("%.2f", topBuild.GripR()),
		"brp-miss": "On target",
	} {
		if got := buildCell(row, name); got != want {
			t.Errorf("row 1 %s = %q, want %q", name, got, want)
		}
	}

	legend := doc.Find("[data-fit-status-legend]")
	labels := legend.Find("dt").Map(func(_ int, dt *goquery.Selection) string { return strings.TrimSpace(dt.Text()) })
	if want := []string{"Reached", "Hands out of range", "Rear limit", "Height out of range"}; !slices.Equal(labels, want) {
		t.Errorf("legend labels = %v, want %v", labels, want)
	}
	if got := strings.TrimSpace(legend.Find("dd").First().Text()); !strings.Contains(got, "R ≤ 1.0") {
		t.Errorf("Reached definition = %q", got)
	}

	// No candidate builds or legend without targets.
	plain := loadBikeDoc(t, bikePath(query.StartBike().WithoutTargets()))
	if n := plain.Find("[data-build-ranking], [data-fit-status-legend]").Length(); n != 0 {
		t.Errorf("/bike without targets shows %d build/status blocks, want none", n)
	}
}

// selectedValue returns the value of the selected option of select[name].
func selectedValue(doc *goquery.Document, name string) string {
	v, _ := doc.Find(fmt.Sprintf(`select[name=%q] option[selected]`, name)).Attr("value")
	return v
}

// inputValue returns the value of input[name].
func inputValue(doc *goquery.Document, name string) string {
	v, _ := doc.Find(fmt.Sprintf(`input[name=%q]`, name)).Attr("value")
	return v
}

func TestBikeMultiFrameSelectAndSwitching(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(query.StartBike()))
	frames := catalog.Frames()
	options := doc.Find(`select[name="frame"] option`)
	if options.Length() != 17 || len(frames) != 17 {
		t.Fatalf("frame options = %d (catalog %d), want 17", options.Length(), len(frames))
	}
	for i, f := range frames {
		opt := options.Eq(i)
		if got, _ := opt.Attr("value"); got != f.ID {
			t.Errorf("frame option %d = %q, want %q", i, got, f.ID)
		}
		if want := fmt.Sprintf("%s %s (%d)", f.Manufacturer, f.Model, f.Year); strings.TrimSpace(opt.Text()) != want {
			t.Errorf("frame option %d label = %q, want %q", i, strings.TrimSpace(opt.Text()), want)
		}
	}
	if got := selectedValue(doc, "frame"); got != "otso-fenrir-stainless" {
		t.Errorf("selected frame = %q, want otso-fenrir-stainless", got)
	}
	fenrir, _ := catalog.FrameByID("otso-fenrir-stainless")
	sizeOptions := doc.Find(`select[name="size"] option`)
	if sizeOptions.Length() != len(fenrir.Sizes) {
		t.Fatalf("size options = %d, want %d", sizeOptions.Length(), len(fenrir.Sizes))
	}
	for i, sz := range fenrir.Sizes {
		if got, _ := sizeOptions.Eq(i).Attr("value"); got != sz.Name {
			t.Errorf("size option %d = %q, want %q", i, got, sz.Name)
		}
	}
	if got := selectedValue(doc, "size"); got != "L" {
		t.Errorf("selected size = %q, want L", got)
	}
	if n := doc.Find(`[name^="prev_"]`).Length(); n != 0 {
		t.Errorf("form carries %d prev_* fields, want none", n)
	}

	// submitStatus submits the form with overrides and checks the status.
	submitStatus := func(t *testing.T, doc *goquery.Document, override map[string]string, want int) *goquery.Document {
		t.Helper()
		rec, next := submitForm(t, doc, override)
		if rec.Code != want {
			t.Fatalf("submit %v status = %d, want %d (error %q)", override, rec.Code, want, strings.TrimSpace(next.Find("#form-error").Text()))
		}
		return next
	}
	// assertRejectedChoice checks a part choice the new frame lacks is
	// rejected by its path and echoed in its select.
	assertRejectedChoice := func(t *testing.T, doc *goquery.Document, path, raw string) {
		t.Helper()
		if msg := doc.Find("#form-error").Text(); !strings.Contains(msg, path+": ") {
			t.Errorf("error %q does not name %s", msg, path)
		}
		sel := doc.Find(fmt.Sprintf(`select[name=%q]`, path))
		if sel.AttrOr("aria-invalid", "") != "true" || strings.TrimSpace(sel.Find("option[selected]").Text()) != "Invalid: "+raw {
			t.Errorf("%s select = invalid %q, selected %q; want the rejected %q", path, sel.AttrOr("aria-invalid", ""), sel.Find("option[selected]").Text(), raw)
		}
	}

	t.Run("switch to esker-hayduke keeps lithic and asks for a size", func(t *testing.T) {
		next := submitStatus(t, doc, map[string]string{"frame": "esker-hayduke", "build.stem": "generic-80--6"}, http.StatusBadRequest)
		assertRejectedChoice(t, next, "size", "L")
		if got := next.Find(`select[name="size"] option:not([value=""])`).Map(func(_ int, o *goquery.Selection) string { return strings.TrimSpace(o.Text()) }); !slices.Equal(got, []string{"S1", "S2", "S3", "S4"}) {
			t.Errorf("esker sizes = %v, want S1–S4", got)
		}
		next = submitStatus(t, next, map[string]string{"size": "S3"}, http.StatusOK)
		for name, want := range map[string]string{"frame": "esker-hayduke", "size": "S3", "build.fork": "lithic_carbon_mountain-495x44", "build.stem": "generic-80--6"} {
			if got := selectedValue(next, name); got != want {
				t.Errorf("selected %s = %q, want %q", name, got, want)
			}
		}
		for id, want := range map[string]string{"ctrl-fork-a2c": "495", "ctrl-cup": "12"} {
			if got := next.Find("#"+id).AttrOr("placeholder", ""); got != want {
				t.Errorf("%s placeholder = %q, want %q", id, got, want)
			}
		}
		if n := next.Find(`input[name^="settings.sag_pct."]`).Length(); n != 0 {
			t.Errorf("rigid fork renders %d sag inputs, want none", n)
		}
	})
	t.Run("switch to esker-hayduke from sid asks for a fork and its sag", func(t *testing.T) {
		sidDoc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
			q.Build.Fork = "sid_d1_100"
			q.Build.LowerCupMm = document.Some(12.0)
			q.Settings.SagPct["sid_d1_100"] = 20
		})))
		next := submitStatus(t, sidDoc, map[string]string{"frame": "esker-hayduke", "size": "S3"}, http.StatusBadRequest)
		assertRejectedChoice(t, next, "build.fork", "sid_d1_100")
		next = submitStatus(t, next, map[string]string{"build.fork": "pike_120"}, http.StatusBadRequest)
		if msg := next.Find("#form-error").Text(); !strings.Contains(msg, "settings.sag_pct.pike_120: required") {
			t.Errorf("error %q, want the pike's sag required", msg)
		}
		next = submitStatus(t, next, map[string]string{"settings.sag_pct.pike_120": "20"}, http.StatusOK)
		if got := next.Find("#ctrl-fork-a2c").AttrOr("placeholder", ""); got != "531" {
			t.Errorf("fork A2C placeholder = %q, want 531", got)
		}
		if got := inputValue(next, "build.lower_cup_mm"); got != "12" {
			t.Errorf("typed cup = %q, want the carried 12", got)
		}
	})
	t.Run("switch to surly-krampus keeps size and the compatible fork", func(t *testing.T) {
		enve := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
			q.Build.Fork = "enve_mountain_boost-490x44"
			q.Build.LowerCupMm = document.Some(12.0)
		})))
		next := submitStatus(t, enve, map[string]string{"frame": "surly-krampus"}, http.StatusOK)
		if got := selectedValue(next, "size"); got != "L" {
			t.Errorf("selected size = %q, want L", got)
		}
		// the Krampus lists fox34_120, which unlocks the 495 rigid class up to 493 mm.
		if got := selectedValue(next, "build.fork"); got != "enve_mountain_boost-490x44" {
			t.Errorf("selected fork = %q, want enve_mountain_boost-490x44", got)
		}
		if got := next.Find("#ctrl-fork-a2c").AttrOr("placeholder", ""); got != "490" {
			t.Errorf("fork A2C placeholder = %q, want 490", got)
		}
		if n := next.Find(`input[name^="settings.sag_pct."]`).Length(); n != 0 {
			t.Errorf("rigid fork renders %d sag inputs, want none", n)
		}
	})
	t.Run("switch to surly-ecr rejects a tapered fork", func(t *testing.T) {
		next := submitStatus(t, doc, map[string]string{"frame": "surly-ecr"}, http.StatusBadRequest)
		assertRejectedChoice(t, next, "build.fork", "lithic_carbon_mountain-495x44")
	})
	t.Run("switch to salsa-cutthroat keeps the shared fork and its sag", func(t *testing.T) {
		sid := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
			q.Build.Fork = "sid_d1_100"
			q.Settings.SagPct["sid_d1_100"] = 25
		})))
		next := submitStatus(t, sid, map[string]string{"frame": "salsa-cutthroat"}, http.StatusBadRequest)
		assertRejectedChoice(t, next, "size", "L")
		next = submitStatus(t, next, map[string]string{"size": "56cm"}, http.StatusOK)
		if got := selectedValue(next, "build.fork"); got != "sid_d1_100" {
			t.Errorf("selected fork = %q, want sid_d1_100", got)
		}
		if got := next.Find("#ctrl-cup").AttrOr("placeholder", ""); got != "1" {
			t.Errorf("IS52 cup placeholder = %q, want 1", got)
		}
		// The frame's own cup is a placeholder, not a value in the URL.
		canonical := workbenchCanonicalQuery(t, next)
		for _, path := range []string{"build.fork_a2c_mm", "build.lower_cup_mm", "build.post_insert_mm", "build.rail_offset_mm"} {
			if canonical.Has(path) {
				t.Errorf("URL after the frame switch carries the resolved %s", path)
			}
		}
		if got := inputValue(next, "settings.sag_pct.sid_d1_100"); got != "25" {
			t.Errorf("sag = %q, want the set 25", got)
		}
	})
	t.Run("unknown frame and size", func(t *testing.T) {
		frameDoc := loadBikeDocStatus(t, bikePath(bikeWith(func(q *query.Bike) { q.Frame = "nope" })), http.StatusBadRequest)
		if got, _ := frameDoc.Find(`select[name="frame"]`).Attr("aria-invalid"); got != "true" {
			t.Errorf("frame aria-invalid = %q, want true", got)
		}
		selFrame := frameDoc.Find(`select[name="frame"] option[selected]`)
		if selFrame.Length() != 1 || strings.TrimSpace(selFrame.Text()) != "Invalid: nope" {
			t.Errorf("unknown frame selected = %d %q, want 1 'Invalid: nope'", selFrame.Length(), selFrame.Text())
		}
		if got := frameDoc.Find(`select[name="frame"] option`).Length(); got != 18 {
			t.Errorf("error page frame options = %d, want 18", got)
		}
		sizeDoc := loadBikeDocStatus(t, bikePath(bikeWith(func(q *query.Bike) { q.Size = "XXL" })), http.StatusBadRequest)
		if got, _ := sizeDoc.Find(`select[name="size"]`).Attr("aria-invalid"); got != "true" {
			t.Errorf("size aria-invalid = %q, want true", got)
		}
		selSize := sizeDoc.Find(`select[name="size"] option[selected]`)
		if selSize.Length() != 1 || strings.TrimSpace(selSize.Text()) != "Invalid: XXL" {
			t.Errorf("unknown size selected = %d %q, want 1 'Invalid: XXL'", selSize.Length(), selSize.Text())
		}
		if got := sizeDoc.Find(`select[name="size"] option`).Length(); got != len(fenrir.Sizes)+1 {
			t.Errorf("error page size options = %d, want %d", got, len(fenrir.Sizes)+1)
		}
	})
}

func TestBikeSlidingDropoutsAndUnpublishedWheelbase(t *testing.T) {
	// The Havok lists the SID D1 100, at its starting 15% sag.
	physical := loadBikeDoc(t, bikePath(bikeOf(frameSpec{"binary-havok", "L", "sid_d1_100"})))
	for name, want := range map[string]string{
		"wheelbase": "1127.2 mm", "rear-center": "455.0 mm", "leveled-reach": "394.2 mm",
		"leveled-stack": "658.3 mm", "ett": "587.1 mm", "delta-pitch": "+0.33°",
	} {
		if got := metricText(physical, name); got != want {
			t.Errorf("physical %s = %q, want %q", name, got, want)
		}
	}
	note := physical.Find(`[data-note="sliding-dropouts"]`).Text()
	if !strings.Contains(note, "460 mm") || !strings.Contains(note, "445 mm") {
		t.Errorf("sliding-dropouts note = %q, want it to mention 460 mm and 445 mm", note)
	}

	basis := loadBikeDoc(t, bikePath(bikeOf(frameSpec{"binary-havok", "L", query.BasisForkID})))
	for name, want := range map[string]string{"wheelbase": "1110.6 mm", "rear-center": "439.5 mm", "delta-pitch": "+0.00°"} {
		if got := metricText(basis, name); got != want {
			t.Errorf("basis %s = %q, want %q", name, got, want)
		}
	}
	if got := basis.Find("#ctrl-cup").AttrOr("value", ""); got != "10" {
		t.Errorf("basis cup = %q, want 10", got)
	}
	if _, ro := basis.Find("#ctrl-cup").Attr("readonly"); !ro {
		t.Error("basis cup must be readonly")
	}
	if strings.TrimSpace(basis.Find(`[data-note="basis-fork"]`).Text()) == "" {
		t.Error("basis-fork note is empty")
	}
	if basis.Find(`[data-note="sliding-dropouts"]`).Length() != 1 {
		t.Error("basis page must explain the published chainstay")
	}

	fenrir := loadBikeDoc(t, bikePath(query.StartBike()))
	if strings.Contains(fenrir.Text(), "(Published") {
		t.Error("Fenrir unpublished wheelbase must not print (Published ...)")
	}
	if fenrir.Find(`[data-note="sliding-dropouts"]`).Length() != 0 {
		t.Error("Fenrir Tuning Chip frame must not print sliding-dropouts note")
	}
	krampus := loadBikeDoc(t, bikePath(bikeOf(frameSpec{"surly-krampus", "L", "surly_krampus_483"})))
	if !strings.Contains(krampus.Text(), "(Published 1138.0 mm)") {
		t.Error("published wheelbase must print (Published 1138.0 mm)")
	}
}

func TestBikeLeveledReadouts(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(query.StartBike()))
	for name, want := range map[string]string{"leveled-reach": "421.6 mm", "leveled-stack": "646.2 mm", "ett": "601.7 mm"} {
		if got := metricText(doc, name); got != want {
			t.Errorf("default %s = %q, want %q", name, got, want)
		}
	}
	basis := loadBikeDoc(t, bikePath(query.StartBike().WithBasisFork()))
	for name, want := range map[string]string{"leveled-reach": "429.3 mm", "leveled-stack": "641.1 mm", "ett": "599.7 mm"} {
		if got := metricText(basis, name); got != want {
			t.Errorf("basis %s = %q, want %q", name, got, want)
		}
	}
}

func TestBikeWorkbenchSaddleTopPitchSetsSubmittedAndFittedRailPitch(t *testing.T) {
	defaultDoc := loadBikeDoc(t, bikePath(query.StartBike()))
	levelRailPitch := float64(catalog.DefaultSaddle().Part.LevelRailPitchDeg())
	for _, tc := range []struct {
		name      string
		bike      query.Bike
		saddleTop float64
	}{
		{"settings.saddle_top_pitch_deg=2", bikeWith(func(q *query.Bike) { q.Settings.SaddleTopPitchDeg = 2 }), 2},
		{"settings.saddle_top_pitch_deg=-4&settings.fork_options=all", bikeWith(func(q *query.Bike) {
			q.Settings.SaddleTopPitchDeg = -4
			q.Settings.ForkOptions = "all"
		}), -4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := loadBikeDoc(t, bikePath(tc.bike))
			got, _ := doc.Find("#ctrl-saddle-top-pitch").Attr("value")
			pitch, err := strconv.ParseFloat(got, 64)
			if err != nil || pitch != tc.saddleTop {
				t.Errorf("saddle-top pitch field = %q, want %v", got, tc.saddleTop)
			}
			if got := querytest.MustResolveBike(t, tc.bike).Params.RailPitchDeg; float64(got) != levelRailPitch+tc.saddleTop {
				t.Errorf("submitted rail pitch = %v, want %v", got, levelRailPitch+tc.saddleTop)
			}
			if got := metricText(doc, "fit-brp-miss"); got == "" || got == metricText(defaultDoc, "fit-brp-miss") {
				t.Errorf("current BRP miss %q ignored the saddle-top pitch", got)
			}
			for _, selector := range []string{"#apply-fitting", firstBuildApply} {
				if got := hrefBike(t, doc, selector).Params.RailPitchDeg; float64(got) != levelRailPitch+tc.saddleTop {
					t.Errorf("%s rail pitch = %v, want %v", selector, got, levelRailPitch+tc.saddleTop)
				}
			}
		})
	}
}

func TestBikeApplyingTopBuild(t *testing.T) {
	// Applying a bike's top candidate build submits its saddle and cockpit
	// settings to the inspector and keeps rank 1 unchanged.
	baseQuery := bikeOf(frameSpec{"surly-krampus", "XL", "fox34_120-534x44"})
	baseQuery.Settings.SagPct["fox34_120-534x44"] = 20
	baseQuery.Build.Seatpost = "redshift_shockstop_pro"
	ranked := loadBikeDoc(t, bikePath(baseQuery))
	best := ranked.Find(`tr[data-build-rank="1"]`)
	href, ok := ranked.Find(firstBuildApply).Attr("href")
	if !ok {
		t.Fatal("rank 1 build has no Apply link")
	}
	wantTop := mustEvaluate(t, baseQuery).Builds.Builds[0]
	wantSettings := wantTop.Placement().Settings
	win := loadBikeDoc(t, href)
	for inputSelector, wantVal := range map[string]float64{
		`input[name="build.post_insert_mm"]`: wantSettings.PostInsertMm,
		`input[name="build.rail_offset_mm"]`: wantSettings.RailOffsetMm,
		`input[name="build.spacers_mm"]`:     wantSettings.SpacersMm,
	} {
		// A setting equal to its unset value stays unset, shown as the
		// placeholder.
		input := win.Find(inputSelector)
		rawVal := input.AttrOr("value", "")
		if rawVal == "" {
			rawVal = input.AttrOr("placeholder", "")
		}
		gotVal, err := strconv.ParseFloat(rawVal, 64)
		if err != nil || !near(gotVal, wantVal, 1e-6) {
			t.Errorf("applied %s = %q, want %v", inputSelector, rawVal, wantVal)
		}
	}
	if got := selectedValue(win, "build.stem"); got != wantTop.StemID() {
		t.Errorf("applied stem = %q, want %q", got, wantTop.StemID())
	}
	if got := metricText(win, "fit-brp-miss"); got != "0.0 mm" {
		t.Errorf("applied fit-brp-miss = %q, want 0.0 mm", got)
	}
	for _, targetKind := range []string{"brp", "grip"} {
		if st, _ := win.Find(fmt.Sprintf(`[data-target=%q]`, targetKind)).Attr("data-target-status"); st != "pass" {
			t.Errorf("applied [data-target=%q] status = %q, want pass", targetKind, st)
		}
	}
	top := win.Find(`tr[data-build-rank="1"]`)
	for _, cell := range []string{"status", "stem", "spacers", "oval-r", "brp-miss"} {
		if got, want := buildCell(top, cell), buildCell(best, cell); got != want {
			t.Errorf("applied rank 1 %s = %q, want %q", cell, got, want)
		}
	}
}

func TestBikeDurableClearedTargets(t *testing.T) {
	clearedState := func(t *testing.T, doc *goquery.Document) {
		t.Helper()
		for _, sel := range []string{"[data-fitting]", "[data-build-ranking]", "a#preset-clear-targets"} {
			if n := doc.Find(sel).Length(); n != 0 {
				t.Errorf("cleared page renders %d %s elements, want 0", n, sel)
			}
		}
		for _, id := range []string{"ctrl-brp-x", "ctrl-brp-y", "ctrl-grip-x", "ctrl-grip-y"} {
			if v, ok := doc.Find("#" + id).Attr("value"); !ok || v != "" {
				t.Errorf("#%s value = %q (present %v), want empty", id, v, ok)
			}
		}
	}
	keepsOff := func(t *testing.T, label string, q url.Values, targets ...string) {
		t.Helper()
		for _, target := range targets {
			if q.Has("target."+target+".x_mm") || q.Has("target."+target+".y_mm") {
				t.Errorf("%s restored the cleared %s target: %v", label, target, q)
			}
		}
	}

	def := loadBikeDoc(t, bikePath(query.StartBike()))
	clearHref, ok := def.Find("a#preset-clear-targets").Attr("href")
	if !ok {
		t.Fatal("default /bike has no Clear Targets link")
	}
	cleared := loadBikeDoc(t, clearHref)
	clearedState(t, cleared)
	keepsOff(t, "clear link", hrefQuery(t, cleared, "#preset-basis-fork"), "brp", "grip")

	rec, edited := submitForm(t, cleared, map[string]string{"build.stem": "generic-80--6"})
	if rec.Code != http.StatusOK {
		t.Fatalf("edit of cleared page status = %d, want 200", rec.Code)
	}
	clearedState(t, edited)
	if got := selectedValue(edited, "build.stem"); got != "generic-80--6" {
		t.Errorf("edited stem = %q, want generic-80--6", got)
	}
	for _, sel := range []string{"#view-seat", "#view-stem", "#preset-basis-fork"} {
		keepsOff(t, sel, hrefQuery(t, edited, sel), "brp", "grip")
	}
	reloaded := loadBikeDoc(t, activeViewHref(t, edited))
	clearedState(t, reloaded)

	t.Run("clear BRP only", func(t *testing.T) {
		doc := loadBikeDoc(t, bikePath(idmatchGripOnlyBike()))
		if n := doc.Find("#apply-fitting").Length(); n != 0 {
			t.Errorf("apply-fitting present without BRP target: %d", n)
		}
		for _, sel := range []string{`tr[data-build-rank="1"] a[data-build-apply]`, "#view-seat", "#preset-basis-fork"} {
			q := hrefQuery(t, doc, sel)
			keepsOff(t, sel, q, "brp")
			if q.Get("target.grip.x_mm") != "481" {
				t.Errorf("%s lost the HandGrip target: %v", sel, q)
			}
			next := loadBikeDoc(t, "/bike?"+q.Encode())
			if next.Find(`[data-metric="fit-saddle-outcome"]`).Length() != 0 || next.Find(`[data-metric="fit-grip-miss"]`).Length() != 1 {
				t.Errorf("following %s lost the cleared BRP state", sel)
			}
		}
	})
	t.Run("clear HandGrip only", func(t *testing.T) {
		doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) { q.Target = query.BikeTarget{BRP: q.Target.BRP} })))
		for _, sel := range []string{"#apply-fitting", "#view-seat", "#preset-basis-fork"} {
			q := hrefQuery(t, doc, sel)
			keepsOff(t, sel, q, "grip")
			next := loadBikeDoc(t, "/bike?"+q.Encode())
			if next.Find(`[data-metric="fit-grip-miss"]`).Length() != 0 {
				t.Errorf("following %s lost the cleared HandGrip state", sel)
			}
		}
	})
}

// A rejected part choice shows no choice selected, so resubmitting the form
// unchanged reports it as required rather than retrying the rejected value,
// and choosing valid parts recovers.
func TestBikeWorkbenchRecoversFromRejectedSelects(t *testing.T) {
	for _, tc := range []struct {
		name  string
		edit  func(q *query.Bike)
		field string
	}{
		{"/bike?frame=nope", func(q *query.Bike) { q.Frame = "nope" }, "frame"},
		{"/bike?build.fork=nope", func(q *query.Bike) { q.Build.Fork = "nope" }, "build.fork"},
		{"/bike?size=XXL", func(q *query.Bike) { q.Size = "XXL" }, "size"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			errDoc := loadBikeDocStatus(t, bikePath(bikeWith(tc.edit)), http.StatusBadRequest)
			rec, again := submitForm(t, errDoc, nil)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("unchanged resubmit status = %d, want 400", rec.Code)
			}
			if msg := again.Find("#form-error").Text(); !strings.Contains(msg, tc.field+": required") {
				t.Errorf("unchanged resubmit error = %q, want %s required", msg, tc.field)
			}
			rec, next := submitForm(t, errDoc, map[string]string{"frame": "esker-hayduke", "size": "S3", "build.fork": "lithic_carbon_mountain-495x44"})
			if rec.Code != http.StatusOK {
				t.Fatalf("switch to esker-hayduke status = %d, want 200 (error %q)", rec.Code, next.Find("#form-error").Text())
			}
			if got := selectedValue(next, "size"); got != "S3" {
				t.Errorf("selected size = %q, want S3", got)
			}
		})
	}
}

// optgroupLabels returns the labels of a select's option groups in order.
func optgroupLabels(sel *goquery.Selection) []string {
	return sel.Find("optgroup").Map(func(_ int, g *goquery.Selection) string {
		label, _ := g.Attr("label")
		return label
	})
}

// TestBikeForkSelectGroupsListedAndOtherForks checks listed/other fork optgroup grouping on /bike.
func TestBikeForkSelectGroupsListedAndOtherForks(t *testing.T) {
	for _, tc := range []struct {
		path string
		want []string
	}{
		{bikePath(query.StartBike()), []string{"Listed Forks", "Other Compatible Forks", "Chart Basis Fork"}},
		{bikePath(bikeOf(frameSpec{"surly-krampus", "L", query.BasisForkID})), []string{"Listed Forks", "Other Compatible Forks", "Chart Basis Fork"}},
		{bikePath(bikeOf(frameSpec{"surly-ecr", "L", query.BasisForkID})), []string{"Listed Forks", "Chart Basis Fork"}},
		{bikePath(bikeOf(frameSpec{"tumbleweed-sunliner", "L", query.BasisForkID})), []string{"Listed Forks", "Chart Basis Fork"}},
	} {
		doc := loadBikeDoc(t, tc.path)
		if got := optgroupLabels(doc.Find(`select[name="build.fork"]`)); !slices.Equal(got, tc.want) {
			t.Errorf("%s fork optgroups = %v, want %v", tc.path, got, tc.want)
		}
	}
	doc := loadBikeDoc(t, bikePath(bikeOf(frameSpec{"surly-krampus", "L", query.BasisForkID})))
	if n := doc.Find(`select[name="build.fork"] optgroup[label="Other Compatible Forks"] option[value="pike_120"]`).Length(); n != 1 {
		t.Errorf("pike_120 under Other Compatible Forks = %d options, want 1", n)
	}
	if n := doc.Find(`select[name="build.fork"] optgroup[label="Listed Forks"] option[value="surly_krampus_483"]`).Length(); n != 1 {
		t.Errorf("surly_krampus_483 under Listed Forks = %d options, want 1", n)
	}
	fenrirDoc := loadBikeDoc(t, bikePath(query.StartBike()))
	if n := fenrirDoc.Find(`select[name="build.fork"] optgroup[label="Listed Forks"] option[value="enve_mountain_boost-490x44"]`).Length(); n != 1 {
		t.Errorf("enve_mountain_boost-490x44 under Fenrir Listed Forks = %d, want 1", n)
	}
	if n := fenrirDoc.Find(`select[name="build.fork"] optgroup[label="Other Compatible Forks"] option[value="enve_mountain_boost-490x44"]`).Length(); n != 0 {
		t.Errorf("enve_mountain_boost-490x44 under Fenrir Other Compatible Forks = %d, want 0", n)
	}
}

func TestBikeWorkbenchLayoutAndDisclosures(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(query.StartBike()))
	if got := strings.TrimSpace(doc.Find("head title").Text()); got != "Otso Fenrir Stainless (2024, Size L) — bikegeo" {
		t.Errorf("title = %q, want Otso Fenrir Stainless (2024, Size L) — bikegeo", got)
	}
	if n := doc.Find(".diagram-panel nav.diagram-views").Length(); n != 1 {
		t.Errorf("got %d .diagram-panel nav.diagram-views, want 1", n)
	}
	if n := doc.Find("form.controls nav.diagram-views").Length(); n != 0 {
		t.Errorf("got %d nav.diagram-views inside form.controls, want 0", n)
	}

	notesDrawer := doc.Find("[data-notes-drawer]")
	if notesDrawer.Length() != 1 {
		t.Fatalf("got %d [data-notes-drawer], want 1", notesDrawer.Length())
	}
	if _, open := notesDrawer.Attr("open"); open {
		t.Error("[data-notes-drawer] should be closed by default")
	}
	if sum := strings.TrimSpace(notesDrawer.Find("summary").Text()); sum != "Build & model notes" {
		t.Errorf("notes drawer summary = %q, want Build & model notes", sum)
	}
	if n := doc.Find(`[data-note="redshift-mixed-state"]`).Length(); n != 0 {
		t.Errorf("got %d redshift-mixed-state notes, want 0: the default target is already dynamic", n)
	}
	if n := notesDrawer.Find(`[data-note="post-setback"]`).Length(); n != 1 {
		t.Errorf("got %d post-setback notes, want 1", n)
	}

	statusDefs := doc.Find("[data-status-definitions]")
	if statusDefs.Length() != 1 {
		t.Fatalf("got %d [data-status-definitions], want 1", statusDefs.Length())
	}
	if _, open := statusDefs.Attr("open"); open {
		t.Error("[data-status-definitions] should be closed by default")
	}
}

// A rejected part choice echoes its raw text in a selected, valueless
// leading option.
func TestBikeWorkbenchErrorInvalidSelectOptions(t *testing.T) {
	for _, key := range []string{"frame", "size", "build.fork", "build.seatpost", "build.stem", "settings.fork_options"} {
		t.Run(key, func(t *testing.T) {
			doc := loadBikeDocStatus(t, "/bike?"+key+"=nope", http.StatusBadRequest)
			if got := strings.TrimSpace(doc.Find("title").Text()); !strings.HasPrefix(got, "Error — ") {
				t.Errorf("400 title = %q, want Error — prefix", got)
			}
			if msg := doc.Find(`#form-error[role="alert"]`).Text(); !strings.Contains(msg, key+": ") {
				t.Fatalf("#form-error = %q, want it to name %s", msg, key)
			}
			if doc.Find(`#form-error [data-preset="error-reset"]`).Length() != 1 {
				t.Errorf("missing error-reset link in #form-error")
			}
			sel := doc.Find(fmt.Sprintf(`select[name=%q]`, key))
			if inv, _ := sel.Attr("aria-invalid"); inv != "true" {
				t.Errorf("select[name=%q] aria-invalid = %q, want true", key, inv)
			}
			selected := sel.Find("option[selected]")
			if selected.Length() != 1 {
				t.Fatalf("select[name=%q] selected options = %d, want 1", key, selected.Length())
			}
			if val, _ := selected.Attr("value"); val != "" {
				t.Errorf("selected value = %q, want empty", val)
			}
			if got := strings.TrimSpace(selected.Text()); got != "Invalid: nope" {
				t.Errorf("selected text = %q, want 'Invalid: nope'", got)
			}
			if !sel.Find("option").First().Is("option[selected]") {
				t.Errorf("the rejected choice is not the first option")
			}
		})
	}
}

func TestBikeHTMLAccessibilityAndNoJS(t *testing.T) {
	for _, tc := range []struct {
		rawPath    string
		wantStatus int
	}{
		{bikePath(query.StartBike()), http.StatusOK},
		{bikePath(query.StartBike()) + "&view.diagram=seat", http.StatusOK},
		{bikePath(query.StartBike().WithoutTargets()), http.StatusOK},
		{bikePath(bikeWith(func(q *query.Bike) { q.Frame = "nope" })), http.StatusBadRequest},
		{bikePath(bikeWith(func(q *query.Bike) { q.Build.SpacersMm = -1 })), http.StatusBadRequest},
	} {
		t.Run(tc.rawPath, func(t *testing.T) {
			doc := loadBikeDocStatus(t, tc.rawPath, tc.wantStatus)
			if n := doc.Find("script").Length(); n != 0 {
				t.Errorf("found %d <script> tags, want 0", n)
			}
			doc.Find("[style]").Each(func(i int, el *goquery.Selection) {
				if !el.Is("svg.diagram") {
					t.Errorf("non-diagram element %d has inline style attribute", i)
				}
			})
			for _, attr := range []string{"onclick", "onchange", "onsubmit"} {
				if n := doc.Find(fmt.Sprintf("[%s]", attr)).Length(); n != 0 {
					t.Errorf("found %d [%s] attributes, want 0", n, attr)
				}
			}
			doc.Find("form.controls fieldset").Each(func(i int, fs *goquery.Selection) {
				leg := fs.ChildrenFiltered("legend")
				if leg.Length() != 1 || strings.TrimSpace(leg.Text()) == "" {
					t.Errorf("fieldset %d missing non-empty direct <legend>", i)
				}
			})
			doc.Find("[aria-describedby]").Each(func(i int, el *goquery.Selection) {
				rawIDs, _ := el.Attr("aria-describedby")
				for id := range strings.FieldsSeq(rawIDs) {
					if doc.Find("#"+id).Length() == 0 {
						t.Errorf("element %d references missing aria-describedby #%s", i, id)
					}
				}
			})
			doc.Find("table.data-table").Each(func(i int, tbl *goquery.Selection) {
				capSel := tbl.Find("caption")
				if capSel.Length() != 1 || strings.TrimSpace(capSel.Text()) == "" {
					t.Errorf("table %d missing non-empty <caption>", i)
				}
				tbl.Find("thead th").Each(func(j int, th *goquery.Selection) {
					if scope, _ := th.Attr("scope"); scope != "col" {
						t.Errorf("table %d th %d scope = %q, want col", i, j, scope)
					}
					if strings.TrimSpace(th.Text()) == "" {
						t.Errorf("table %d th %d is empty", i, j)
					}
				})
			})
			doc.Find(".table-scroll").Each(func(i int, sc *goquery.Selection) {
				if ti, _ := sc.Attr("tabindex"); ti != "0" {
					t.Errorf(".table-scroll %d tabindex = %q, want 0", i, ti)
				}
				if role, _ := sc.Attr("role"); role != "region" {
					t.Errorf(".table-scroll %d role = %q, want region", i, role)
				}
				lb, _ := sc.Attr("aria-labelledby")
				lbl, _ := sc.Attr("aria-label")
				if strings.TrimSpace(lb) == "" && strings.TrimSpace(lbl) == "" {
					t.Errorf(".table-scroll %d missing aria-labelledby or aria-label", i)
				}
				for id := range strings.FieldsSeq(lb) {
					if doc.Find("#"+id).Length() == 0 {
						t.Errorf(".table-scroll %d references missing aria-labelledby #%s", i, id)
					}
				}
			})
			if n := doc.Find("details summary").Find("h1, h2, h3, h4, h5, h6").Length(); n != 0 {
				t.Errorf("found %d heading(s) inside details summary, want 0", n)
			}
			seenLabels := make(map[string]bool)
			doc.Find("a[data-build-apply]").Each(func(i int, a *goquery.Selection) {
				lbl, _ := a.Attr("aria-label")
				lbl = strings.TrimSpace(lbl)
				if lbl == "" || !strings.Contains(lbl, "Apply") {
					t.Errorf("apply link %d aria-label = %q, want non-empty containing 'Apply'", i, lbl)
				}
				if seenLabels[lbl] {
					t.Errorf("duplicate apply link aria-label %q", lbl)
				}
				seenLabels[lbl] = true
			})
		})
	}
}

func TestBikeSelectedInsertionWarning(t *testing.T) {
	for _, tc := range []struct {
		insertionMm float64
		want        string
	}{
		{100, "0.0 mm to minimum insertion"},
		{130, "30.0 mm to minimum insertion"},
		{130.1, ""},
		{259.9, ""},
		{260, "30.0 mm to maximum insertion"},
		{290, "0.0 mm to maximum insertion"},
	} {
		t.Run(strconv.FormatFloat(tc.insertionMm, 'f', -1, 64), func(t *testing.T) {
			doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
				q.Build.Seatpost = "setback_0"
				q.Target = query.BikeTarget{}
				q.Build.PostInsertMm = document.Some(tc.insertionMm)
			})))
			note := doc.Find(`[data-note="post-insertion-warning"]`)
			if tc.want == "" {
				if note.Length() != 0 {
					t.Errorf("unexpected warning %q", note.Text())
				}
				return
			}
			want := "Check seatpost insertion · " + tc.want + " (limits approximate, ±5 mm)"
			if got := note.Text(); got != want {
				t.Errorf("warning = %q, want %q", got, want)
			}
		})
	}
}

func TestBikeSelectedSaddleRailWarning(t *testing.T) {
	for _, tc := range []struct {
		offsetMm float64
		want     string
	}{
		{-10, "0.0 mm to rearward stop"},
		{-5, "5.0 mm to rearward stop"},
		{-4.9, ""},
		{4.9, ""},
		{5, "5.0 mm to forward stop"},
		{7, "3.0 mm to forward stop"},
		{10, "0.0 mm to forward stop"},
	} {
		t.Run(strconv.FormatFloat(tc.offsetMm, 'f', -1, 64), func(t *testing.T) {
			doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
				q.Build.Seatpost = "setback_0"
				q.Target = query.BikeTarget{}
				q.Build.RailOffsetMm = document.Some(tc.offsetMm)
			})))
			note := doc.Find(`[data-note="saddle-rail-warning"]`)
			if tc.want == "" {
				if note.Length() != 0 {
					t.Errorf("unexpected warning %q", note.Text())
				}
				return
			}
			if want := "Check saddle rail slide · " + tc.want; note.Text() != want {
				t.Errorf("warning = %q, want %q", note.Text(), want)
			}
			if got, _ := doc.Find("#ctrl-rail-offset").Attr("aria-describedby"); got != "saddle-rail-warning" {
				t.Errorf("rail offset aria-describedby = %q, want saddle-rail-warning", got)
			}
		})
	}
}

// A saddle held off its BRP target carries the HandGrip target with it, and
// the cockpit readout and diagram tooltip say so; with no BRP target nothing
// moves.
func TestBikeWorkbenchSaysGripTargetMovedWithSaddle(t *testing.T) {
	// The default bike with its saddle held at 175 mm insertion, centered.
	doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		q.Build.PostInsertMm = document.Some(175.0)
		q.Build.RailOffsetMm = document.Some(0.0)
		q.Target.BRP = document.Some(query.TargetPoint{XMm: -216.3, YMm: 722.4})
		q.Target.Grip = document.Some(query.TargetPoint{XMm: 453.8, YMm: 743})
	})))
	const want = "moved with the saddle by (+43.6, -50.5) mm"
	if got := metricText(doc, "fit-grip-shift"); !strings.Contains(got, want) {
		t.Errorf("fit-grip-shift = %q, want it to contain %q", got, want)
	}
	title := strings.TrimSpace(doc.Find(`[data-target-marker="grip"] title`).Text())
	if !strings.Contains(title, want) {
		t.Errorf("grip marker title = %q, want it to contain %q", title, want)
	}

	// This BRP target is beyond the stock post's limits on both axes, so the
	// fitted cockpit aims at the entered HandGrip moved in both X and Y.
	limited := bikeWith(func(q *query.Bike) {
		q.Build.Seatpost = "redshift_shockstop_pro"
		q.Target.BRP = document.Some(query.TargetPoint{XMm: -156.97, YMm: 757.49})
		q.Target.Grip = document.Some(query.TargetPoint{XMm: 453.8, YMm: 743})
	})
	doc = loadBikeDoc(t, bikePath(limited))
	res, err := querytest.MustResolveBike(t, limited).Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	brp := res.SaddleFit.Placement().Saddle.BRP.Origin()
	dx, dy := brp.X()-(-156.97), brp.Y()-757.49
	if math.Abs(dx) < 1 || math.Abs(dy) < 1 {
		t.Fatalf("fitted saddle displacement = (%v, %v), want a visible miss on both axes", dx, dy)
	}
	for k, want := range map[string]string{
		"fit-grip-target-x": fmt.Sprintf("%.1f", 453.8+dx),
		"fit-grip-target-y": fmt.Sprintf("%.1f", 743+dy),
	} {
		if got := metricText(doc, k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}

	doc = loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		q.Target = gripOnlyTarget(query.TargetPoint{XMm: 453.8, YMm: 743})
	})))
	if x, y := metricText(doc, "fit-grip-target-x"), metricText(doc, "fit-grip-target-y"); x != "453.8" || y != "743.0" {
		t.Errorf("fitted grip target without BRP = (%s, %s), want the entered (453.8, 743.0)", x, y)
	}
	if n := doc.Find(`[data-metric="fit-grip-shift"]`).Length(); n != 0 {
		t.Errorf("fit-grip-shift present without a BRP target")
	}
	title = strings.TrimSpace(doc.Find(`[data-target-marker="grip"] title`).Text())
	if strings.Contains(title, "moved with the saddle") {
		t.Errorf("grip marker title = %q, want no saddle-move note without a BRP target", title)
	}
}

func TestFitStatusPresentationPanicsOnInvalidStatus(t *testing.T) {
	for _, s := range fit.AllStatuses() {
		class, label := fitStatusPresentation(s)
		if class == "" || label == "" {
			t.Errorf("fitStatusPresentation(%q) = (%q, %q), want non-empty", s, class, label)
		}
		if def := fitStatusDefinition(s, "in", "out"); def == "" {
			t.Errorf("fitStatusDefinition(%q) empty", s)
		}
	}
	for _, bad := range []fit.Status{"", fit.Status("bogus")} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("fitStatusPresentation(%q) did not panic", bad)
				}
			}()
			_, _ = fitStatusPresentation(bad)
		}()
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("fitStatusDefinition(%q) did not panic", bad)
				}
			}()
			_ = fitStatusDefinition(bad, "in", "out")
		}()
	}
	for _, s := range []fit.SubmittedStatus{
		fit.SubmittedReached,
		fit.SubmittedHandsOutOfRange,
		fit.SubmittedRearLimit,
		fit.SubmittedSaddleOffTarget,
	} {
		class, label := submittedFitStatusPresentation(s)
		if class == "" || label == "" {
			t.Errorf("submittedFitStatusPresentation(%q) = (%q, %q), want non-empty", s, class, label)
		}
	}
	for _, bad := range []fit.SubmittedStatus{"", fit.SubmittedStatus("bogus")} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("submittedFitStatusPresentation(%q) did not panic", bad)
				}
			}()
			_, _ = submittedFitStatusPresentation(bad)
		}()
	}
}

func TestBikeForkSelectLabelsDynamicA2cAndRigid(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, withStart("http://127.0.0.1:8080/bike?frame=otso-fenrir-stainless"), nil)
	rec := httptest.NewRecorder()
	NewHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /bike?frame=otso-fenrir-stainless status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	if strings.Contains(body, "static A2C") {
		t.Errorf("/bike?frame=otso-fenrir-stainless HTML unexpectedly contains %q", "static A2C")
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		t.Fatalf("parse /bike?frame=otso-fenrir-stainless HTML: %v", err)
	}

	optText := func(id string) string {
		sel := doc.Find(fmt.Sprintf(`#ctrl-fork option[value=%q]`, id))
		if sel.Length() != 1 {
			t.Fatalf("#ctrl-fork option[value=%q] count = %d, want 1", id, sel.Length())
		}
		return strings.TrimSpace(sel.Text())
	}

	// A fork's label states its static length: the sag that shortens it is a
	// query setting, shown in that fork's own input.
	if got, wantSub := optText("sid_d1_110"), "(110 mm travel, 514.5 mm A2C / 44 mm rake)"; !strings.Contains(got, wantSub) {
		t.Errorf("sid_d1_110 label = %q, want substring %q", got, wantSub)
	}
	if got, wantSub := optText("enve_mountain_boost-490x44"), "(Rigid, 490 mm A2C / 44 mm rake)"; !strings.Contains(got, wantSub) {
		t.Errorf("enve_mountain_boost-490x44 label = %q, want substring %q", got, wantSub)
	}

	fenrir, ok := catalog.FrameByID("otso-fenrir-stainless")
	if !ok {
		t.Fatal("missing otso-fenrir-stainless frame")
	}
	byID := make(map[string]catalog.ForkOption)
	for _, opt := range fenrir.ForkOptions() {
		byID[opt.ID()] = opt
	}
	doc.Find(`#ctrl-fork option`).Each(func(_ int, sel *goquery.Selection) {
		val := sel.AttrOr("value", "")
		if val == query.BasisForkID {
			return
		}
		text := strings.TrimSpace(sel.Text())
		if strings.Contains(text, "static A2C") {
			t.Errorf("option %q contains %q", val, "static A2C")
		}
		opt, ok := byID[val]
		if !ok {
			t.Fatalf("unexpected #ctrl-fork option %q", val)
		}
		if opt.Fork.Travel.IsSuspension() {
			if !strings.Contains(text, " mm travel, ") || strings.Contains(text, "% sag") {
				t.Errorf("suspension option %q label = %q, want travel and no sag", val, text)
			}
		} else if !strings.Contains(text, "Rigid, ") || !strings.Contains(text, " mm A2C / ") {
			t.Errorf("rigid option %q label = %q, want Rigid, ... mm A2C", val, text)
		}
	})

	tenthOpt := makeForkOption(catalog.ForkOption{
		Fork: catalog.Fork{
			ID:       "tenth_mm_test",
			Name:     "Test 110mm Fork",
			Travel:   parts.Travel110,
			Steerer:  parts.PhysicalSteererTapered,
			Variants: []catalog.ForkVariant{{StaticA2cMm: 520.3, RakeMm: 44}},
		},
		Variant: catalog.ForkVariant{StaticA2cMm: 520.3, RakeMm: 44},
	}, false)
	if !strings.Contains(tenthOpt.Label, "520.3 mm A2C") {
		t.Errorf("makeForkOption(520.3 mm) label = %q, want substring %q", tenthOpt.Label, "520.3 mm A2C")
	}
}

func TestNegativeZeroDisplaySuppression(t *testing.T) {
	// Boundary behavior of cleanZero at 2-decimal, 1-decimal, and 0-decimal precisions.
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

	negZeroDisplayRe := regexp.MustCompile(`-(0\.0+([^0-9]|$)|0(°| mm|%))`)
	assertNoNegativeZeroHTML := func(label, rawHTML string) *goquery.Document {
		t.Helper()
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(rawHTML))
		if err != nil {
			t.Fatalf("%s: parse HTML: %v", label, err)
		}
		mainSel := doc.Find("main")
		if mainSel.Length() != 1 {
			t.Fatalf("%s: <main> count = %d, want 1", label, mainSel.Length())
		}
		mainSel.Find("svg title, svg text").Each(func(_ int, sel *goquery.Selection) {
			text := sel.Text()
			if m := negZeroDisplayRe.FindString(text); m != "" {
				t.Errorf("%s <svg> text/title %q contains negative zero display %q", label, text, m)
			}
		})
		mainWithoutSVG := mainSel.Clone()
		mainWithoutSVG.Find("svg").Remove()
		mainHTML, err := mainWithoutSVG.Html()
		if err != nil {
			t.Fatalf("%s: <main> Html(): %v", label, err)
		}
		if m := negZeroDisplayRe.FindString(mainHTML); m != "" {
			t.Errorf("%s <main> HTML contains negative zero display %q", label, m)
		}
		if m := negZeroDisplayRe.FindString(mainWithoutSVG.Text()); m != "" {
			t.Errorf("%s <main> text contains negative zero display %q", label, m)
		}
		return doc
	}

	// Build a second real /bike query on a fixed-dropout frame whose basis rake
	// matches the selected fork's rake, with fork A2C 0.01 mm below basis A2C
	// and targets shifted unequally (-0.01 mm BRP, -0.02 mm HandGrip) so
	// negative-near-zero pitch delta, BRP miss, coupled HandGrip miss (-0.01 mm),
	// and Oval R flow through buildBikeView, buildFittingView,
	// makeBuildRankingView, and diagram.go tooltips.
	seedBasis := querytest.MustResolveBike(t, bikeOf(frameSpec{"salsa-cutthroat", "60cm", query.BasisForkID}))
	physCupMm := seedBasis.Frame.InstalledDims(seedBasis.Size).DefaultLowerCup.StackMm
	nearBasisA2cMm := seedBasis.Frame.BasisFork.BasisA2cMm() + seedBasis.Frame.BasisLowerCup.StackMm - physCupMm - 0.01
	seedBike := bikeOf(frameSpec{"salsa-cutthroat", "60cm", "firestarter_deluxe_483"})
	seedBike.Build.ForkA2cMm = document.Some(nearBasisA2cMm)
	seedBike.Build.LowerCupMm = document.Some(physCupMm)
	seedBike.Build.RailOffsetMm = document.Some(-0.01)
	seedBike.Settings.SaddleTopPitchDeg = -5.01
	seed := querytest.MustResolveBike(t, seedBike)
	seedPlaced := mustPlace(t, seed)
	nearPlacedBikeQuery := seedBike
	nearPlacedBikeQuery.Target.BRP = document.Some(query.TargetPoint{
		XMm: seedPlaced.Saddle.BRP.Origin().X() - 0.01,
		YMm: seedPlaced.Saddle.BRP.Origin().Y(),
	})
	nearPlacedBikeQuery.Target.Grip = document.Some(query.TargetPoint{
		XMm: seedPlaced.Handlebar.HandGrip.Origin().X() - 0.02,
		YMm: seedPlaced.Handlebar.HandGrip.Origin().Y(),
	})
	nearPlacedBike := querytest.MustResolveBike(t, nearPlacedBikeQuery)
	nearBasis, err := nearPlacedBike.BasisFrameset()
	if err != nil {
		t.Fatalf("nearPlacedBike.BasisFrameset: %v", err)
	}
	nearRes, err := nearPlacedBike.Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("nearPlacedBike.Evaluate: %v", err)
	}
	if rawDeltaPitchDeg := float64(nearRes.Placement.Frameset.PitchDeltaDeg(nearBasis)); !(rawDeltaPitchDeg > -0.005 && rawDeltaPitchDeg < 0) {
		t.Fatalf("nearPlacedBike raw DeltaPitchDeg = %v, want in (-0.005, 0)", rawDeltaPitchDeg)
	}
	rawGripMiss, hasGripMiss := nearRes.Fit.GripMiss()
	if !hasGripMiss {
		t.Fatal("nearPlacedBike.Fit.GripMiss() missing")
	}
	if !(rawGripMiss.X() > -0.05 && rawGripMiss.X() < 0) {
		t.Fatalf("nearPlacedBike raw gripMiss.X = %v, want in (-0.05, 0)", rawGripMiss.X())
	}

	handler := newHandler(trimmedFrames(t, comparePageFrames...))
	for _, path := range []string{
		bikePath(bikeWith(func(q *query.Bike) {
			*q = q.WithBasisFork()
			q.Build.RailOffsetMm = document.Some(-0.01)
			q.Settings.SaddleTopPitchDeg = -5.01
			q.Target.Grip = document.Some(query.TargetPoint{XMm: -0.01, YMm: 700})
			q.Target.BRP = document.Some(query.TargetPoint{XMm: -0.01, YMm: 722.4})
		})),
		bikePath(nearPlacedBikeQuery),
	} {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d", path, rec.Code)
		}
		rawHTML := rec.Body.String()
		doc := assertNoNegativeZeroHTML(path, rawHTML)
		if n := doc.Find("main svg [data-target-marker] title").Length(); n != 2 {
			t.Errorf("GET %s target SVG <title> count = %d, want 2", path, n)
		}
		if n := doc.Find("main [data-build-rank]").Length(); n == 0 {
			t.Errorf("GET %s ranked build rows = 0, want > 0", path)
		}
	}

	for _, path := range []string{
		comparePath(compareWith(func(q *query.Compare) {
			q.Target.Grip = query.TargetPoint{XMm: -0.01, YMm: 700}
			q.Target.BRP = query.TargetPoint{XMm: -0.01, YMm: 722.4}
		})),
		comparePath(compareWith(func(q *query.Compare) {
			q.Target.Grip = query.TargetPoint{XMm: -0.01, YMm: 700}
			q.Target.BRP = query.TargetPoint{
				XMm: seedPlaced.Saddle.BRP.Origin().X() - 0.01,
				YMm: seedPlaced.Saddle.BRP.Origin().Y(),
			}
		})),
	} {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d", path, rec.Code)
		}
		doc := assertNoNegativeZeroHTML(path, rec.Body.String())
		if n := doc.Find(`main [data-compare-table="fit"] tbody tr`).Length(); n == 0 {
			t.Errorf("GET %s compare fit rows = 0, want > 0", path)
		}
	}
}

func TestBikeReportsAssumptionsForChartComparisonAndFittedSaddle(t *testing.T) {
	doc := loadBikeDoc(t, bikePath(bikeWith(func(q *query.Bike) {
		q.Frame, q.Size = "seven-expedition-926d", "S 58cm"
		q.Settings.SaddleTopPitchDeg = -5
		q.Target = query.BikeTarget{BRP: q.Target.BRP}
	})))
	basis := doc.Find(`[data-notes-drawer] [data-assumed-input="basis_fork.a2c_mm"]`)
	if basis.Length() != 1 || !strings.Contains(basis.Text(), "Chart basis for ΔPitch") {
		t.Errorf("pitch comparison basis assumption = %q", basis.Text())
	}
	// The saddle's level rail pitch sets the submitted and fitted rail pitch alike,
	// so the notes list it once.
	if got := doc.Find(`[data-notes-drawer] [data-assumed-input="level_rail_pitch_deg"]`).Length(); got != 1 {
		t.Errorf("saddle level rail pitch assumptions = %d, want 1", got)
	}
}

// withStart completes a test path of boundary text, whose keys a query
// struct cannot encode, with its page's starting query's values for every key
// it leaves out, and a /bike path with the starting compare query's seated
// sags too. A blank value leaves its key absent. A /bike path that already
// names every part choice, as every link the page renders and every path
// built from a query struct does, is served as written, so a target or
// setting it leaves out stays out.
func withStart(path string) string {
	base, raw, _ := strings.Cut(path, "?")
	q, err := url.ParseQuery(raw)
	if err != nil {
		panic(err)
	}
	var full url.Values
	switch {
	case strings.HasSuffix(base, "/compare"):
		full = document.Flatten(query.StartCompare())
	case strings.HasSuffix(base, "/bike"):
		complete := true
		for _, key := range []string{"frame", "size", "build.fork", "build.stem", "build.seatpost", "build.spacers_mm", "settings.fork_options"} {
			complete = complete && q.Has(key)
		}
		if complete {
			return path
		}
		full = document.Flatten(querytest.BikeWithEntrySags(query.StartBike()))
	default:
		return path
	}
	for key, values := range q {
		full[key] = slices.Clone(values)
	}
	return base + "?" + full.Encode()
}
