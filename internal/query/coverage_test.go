package query_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

// resolveCoverageQuery resolves the coverage entry query with each dotted key
// in raw replacing the entry's values.
func resolveCoverageQuery(t *testing.T, raw string) (query.ResolvedCoverage, error) {
	t.Helper()
	overrides, err := url.ParseQuery(raw)
	if err != nil {
		t.Fatalf("url.ParseQuery(%q): %v", raw, err)
	}
	return querytest.ResolveCoverage(overrides)
}

func mustParseCoverage(t *testing.T, raw string) query.ResolvedCoverage {
	t.Helper()
	parsed, err := resolveCoverageQuery(t, raw)
	if err != nil {
		t.Fatalf("ResolveCoverage(%q): %v", raw, err)
	}
	return parsed
}

// coverageWith returns the coverage entry query after edit changes it. Its
// sags are a copy, so edit may set one without changing the entry query.
func coverageWith(edit func(q *query.Coverage)) query.Coverage {
	q := querytest.CoverageEntry()
	q.Settings.SagPct = maps.Clone(q.Settings.SagPct)
	edit(&q)
	return q
}

// idmatchTargets moves both coverage targets to the idmatch fit jig's.
func idmatchTargets(q *query.Coverage) {
	q.Target = querytest.IdmatchTargets()
}

// coverageError resolves q, with the entry sags of forks it does not evaluate
// dropped as querytest does, and returns its error.
func coverageError(q query.Coverage) error {
	_, err := querytest.CoverageWithEvaluatedSags(q).Resolve()
	return err
}

func TestParseCoverageDefaults(t *testing.T) {
	parsed := querytest.MustResolveCoverage(t, querytest.CoverageEntry())
	request := parsed.Request
	if parsed.Post.ID != "redshift_shockstop_pro" {
		t.Errorf("post = %q, want %q", parsed.Post.ID, "redshift_shockstop_pro")
	}
	if len(request.Frames) != len(catalog.Frames()) {
		t.Errorf("got %d frames, want all %d catalog frames", len(request.Frames), len(catalog.Frames()))
	}
	if request.Top != 0 || request.TopPerFrame != 0 {
		t.Errorf("top = %d, top_per_frame = %d; want both zero", request.Top, request.TopPerFrame)
	}
	if request.Anchor != nil {
		t.Errorf("default anchor = %+v, want none", request.Anchor)
	}
	if len(request.Scenarios) != 1 {
		t.Fatalf("got %d scenarios, want just nominal", len(request.Scenarios))
	}
	target := request.Scenarios[0]
	startBrp, startGrip := startCompareTargets()
	if target.BRP == nil || *target.BRP != startBrp ||
		target.HandGrip == nil || *target.HandGrip != startGrip {
		t.Errorf("scenario = %+v, want the starting query's targets", target)
	}
	grid, err := compare.NewFitNeighborhood(compare.DefaultNeighborhoodSpec(0.1, 1))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(request.Neighborhood, grid) {
		t.Error("neighborhood differs from the 0.1° and 1 mm reference grid")
	}
}

// TestParseCoverageScenarios checks that the uncertainty box surrounds whatever
// target the query gives, at the uncertainty the default fit's session records.
func TestParseCoverageScenarios(t *testing.T) {
	session := measurements.Fenrir2026_11_30().FitUncertainty
	sigma := compare.TargetUncertainty{BrpXMm: session.BrpXMm, BrpYMm: session.BrpYMm, GripXMm: session.GripXMm, GripYMm: session.GripYMm}
	defaultBrp, defaultGrip := startCompareTargets()
	explicitBrp, explicitGrip := dynPt(-219, 713.1), dynPt(481, 726)
	for _, target := range []struct {
		name    string
		base    query.Coverage
		nominal assembly.FitTarget
	}{
		{"default", querytest.CoverageEntry(), coupledTarget(t, defaultBrp, defaultGrip)},
		{"explicit", coverageWith(idmatchTargets), coupledTarget(t, explicitBrp, explicitGrip)},
	} {
		box, err := compare.TargetBoxScenarios(target.nominal, sigma)
		if err != nil {
			t.Fatal(err)
		}
		for _, test := range []struct {
			name      string
			scenarios document.Optional[string]
			want      []assembly.FitTarget
		}{
			{"", document.Optional[string]{}, []assembly.FitTarget{target.nominal}},
			{"&scenarios=nominal", document.Some("nominal"), []assembly.FitTarget{target.nominal}},
			{"&scenarios=uncertainty", document.Some("uncertainty"), box},
		} {
			t.Run(target.name+test.name, func(t *testing.T) {
				q := target.base
				q.Scenarios = test.scenarios
				got := querytest.MustResolveCoverage(t, q).Request.Scenarios
				if !reflect.DeepEqual(got, test.want) {
					t.Errorf("got %d scenarios, want %d around the parsed target", len(got), len(test.want))
				}
			})
		}
		// A blank scenarios value means unset, which only the dotted form can say.
		t.Run(target.name+"&scenarios=", func(t *testing.T) {
			values := document.Flatten(querytest.CoverageWithEvaluatedSags(target.base))
			values.Set("scenarios", "")
			tree, err := document.Unflatten(values)
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := query.ResolveCoverage(tree)
			if err != nil {
				t.Fatalf("ResolveCoverage(%s): %v", values.Encode(), err)
			}
			if got := parsed.Request.Scenarios; !reflect.DeepEqual(got, []assembly.FitTarget{target.nominal}) {
				t.Errorf("got %d scenarios, want just nominal", len(got))
			}
		})
	}
}

func coupledTarget(t *testing.T, brp, grip pose.Point) assembly.FitTarget {
	t.Helper()
	target, err := assembly.NewFitTarget(&brp, &grip, assembly.HandsCoupled)
	if err != nil {
		t.Fatal(err)
	}
	return target
}

func TestParseCoverageBRPAngleDeltas(t *testing.T) {
	parsed := querytest.MustResolveCoverage(t, coverageWith(func(q *query.Coverage) {
		q.Landmarks.BRPAngleDeltaDeg = []pose.Deg{0.4, -1, 0}
	}))
	// A chart-angle delta grows clockwise, so compare's counter-clockwise
	// deltas are their negatives.
	if got, want := parsed.Request.BRPAngleDeltas, []pose.Deg{-0.4, 1, 0}; !slices.Equal(got, want) {
		t.Errorf("BRP angle deltas = %v, want %v in query order", got, want)
	}
}

func TestParseCoverageRejectsBRPAngleDeltas(t *testing.T) {
	const path = "landmarks.brp_angle_delta_deg"
	for _, marks := range []string{"rearward", "NaN", "Inf", "-Inf", "2&" + path + "=2.0", "0&" + path + "=-0"} {
		t.Run(marks, func(t *testing.T) {
			_, err := resolveCoverageQuery(t, path+"="+marks)
			assertFieldError(t, err, path, "")
		})
	}
}

func TestCoverageBRPReachJSONCases(t *testing.T) {
	parsed := querytest.MustResolveCoverage(t, querytest.CoverageEntry())
	result := parsed.ResolveResult(compare.CoverageResult{Shortlist: []compare.CoverageRow{
		{
			Rigid:          true, // a rigid fork takes no sag, so the bike query names none
			ScenarioPassed: []int{0},
			BRPReach: compare.BRPReach{BRPCircleReach: assembly.BRPCircleReach{
				InRange:       true,
				BRPAngleRange: assembly.BRPAngleRange{FrontDelta: 0, RearDelta: 2},
			}},
			Landmarks: []compare.BRPLandmark{{Delta: 0, HandsPassing: 0}, {Delta: -1, Miss: -1}, {Delta: 3, Miss: 1}},
		},
		{
			Rigid:          true, // a rigid fork takes no sag, so the bike query names none
			ScenarioPassed: []int{0},
			BRPReach:       compare.BRPReach{BRPCircleReach: assembly.BRPCircleReach{HeightMissMm: 20}},
			Landmarks:      []compare.BRPLandmark{{Delta: 0}},
		},
	}})
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		Builds []struct {
			Reach     map[string]json.RawMessage   `json:"brp_reach"`
			Landmarks []map[string]json.RawMessage `json:"landmarks"`
		} `json:"builds"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	if len(wire.Builds[0].Landmarks) != 3 || len(wire.Builds[1].Landmarks) != 1 {
		t.Fatalf("landmarks = %v and %v, want three and one", wire.Builds[0].Landmarks, wire.Builds[1].Landmarks)
	}
	for _, test := range []struct {
		got  map[string]json.RawMessage
		want map[string]string
	}{
		// The readout's chart-angle deltas are the negatives of compare's
		// counter-clockwise ones, so the front end is the larger.
		{wire.Builds[0].Reach, map[string]string{"status": `"in_range"`, "front_delta_deg": "0", "rear_delta_deg": "-2", "hands_short": "[]"}},
		{wire.Builds[1].Reach, map[string]string{"status": `"height_miss"`, "brp_height_miss_mm": "20"}},
		{wire.Builds[0].Landmarks[0], map[string]string{"status": `"reachable"`, "brp_angle_delta_deg": "0", "hands_passing": "0"}},
		{wire.Builds[0].Landmarks[1], map[string]string{"status": `"out_of_range"`, "brp_angle_delta_deg": "1", "miss_deg": "1"}},
		{wire.Builds[0].Landmarks[2], map[string]string{"status": `"out_of_range"`, "brp_angle_delta_deg": "-3", "miss_deg": "-1"}},
		{wire.Builds[1].Landmarks[0], map[string]string{"status": `"height_miss"`, "brp_angle_delta_deg": "0"}},
	} {
		got := make(map[string]string, len(test.got))
		for key, raw := range test.got {
			got[key] = string(raw)
		}
		if !maps.Equal(got, test.want) {
			t.Errorf("case = %v, want %v", got, test.want)
		}
	}
}

// coverageAnchor is a catalog build to anchor on, found rather than named so
// catalog changes don't break the parser tests.
type coverageAnchor struct {
	frame, size, fork string
	// modelID names the anchor fork's model, which isn't itself a variant
	// the frame offers; otherFrameFork is a variant only other frames offer.
	modelID, otherFrameFork string
}

func findCoverageAnchor(t *testing.T) coverageAnchor {
	t.Helper()
	frames := catalog.Frames()
	for _, frame := range frames {
		var offered []string
		for _, opt := range frame.ForkOptions() {
			offered = append(offered, opt.ID())
		}
		for _, opt := range frame.ForkOptions() {
			if slices.Contains(offered, opt.Fork.ID) {
				continue
			}
			for _, other := range frames {
				for _, otherOpt := range other.ForkOptions() {
					if !slices.Contains(offered, otherOpt.ID()) {
						return coverageAnchor{frame.ID, frame.Sizes[0].Name, opt.ID(), opt.Fork.ID, otherOpt.ID()}
					}
				}
			}
		}
	}
	t.Fatal("catalog has no frame with a fork model distinct from its variants and a fork it doesn't offer")
	return coverageAnchor{}
}

// anchor returns the query's anchor naming the whole build.
func (a coverageAnchor) anchor() document.Optional[query.CoverageAnchor] {
	return document.Some(query.CoverageAnchor{Frame: a.frame, Size: a.size, Fork: a.fork})
}

func TestParseCoverageAnchor(t *testing.T) {
	anchor := findCoverageAnchor(t)
	want := compare.RowKey{FrameID: anchor.frame, Size: anchor.size, ForkID: anchor.fork}
	for _, test := range []struct {
		name                  string
		order                 document.Optional[string]
		coreTop, coreTopFrame int
	}{
		// The coverage order is the core's own, so the core applies the caps.
		{"", document.Optional[string]{}, 5, 2},
		{"&order=coverage", document.Some("coverage"), 5, 2},
		// Overlap order sorts after the core, so the core keeps every candidate.
		{"&order=anchor_overlap", document.Some("anchor_overlap"), 0, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := querytest.MustResolveCoverage(t, coverageWith(func(q *query.Coverage) {
				q.Anchor = anchor.anchor()
				q.Limit.Rows = document.Some(5)
				q.Limit.RowsPerFrame = document.Some(2)
				q.Order = test.order
			})).Request
			if request.Anchor == nil || *request.Anchor != want {
				t.Errorf("anchor = %+v, want %+v", request.Anchor, want)
			}
			if request.Top != test.coreTop || request.TopPerFrame != test.coreTopFrame {
				t.Errorf("core caps = %d overall, %d per frame; want %d and %d",
					request.Top, request.TopPerFrame, test.coreTop, test.coreTopFrame)
			}
		})
	}
}

// TestCoverageAnchorOverlapOrderAndCaps resolves synthetic rows, given in the
// core's most-fits-first order, so the expected orders below are worked by
// hand. The anchor reaches 80 fits, so each row's shared fits are 80 minus its
// anchor-only fits. Under order=anchor_overlap the most shared fits sort
// first, ties keep input order, and caps apply uniformly in that order. Under
// the default coverage order the anchor changes nothing: rows keep the core's
// order. Either way the anchor object reports the reference build regardless
// of caps or filter selection.
func TestCoverageAnchorOverlapOrderAndCaps(t *testing.T) {
	anchor := findCoverageAnchor(t)
	const anchorFits = 80
	row := func(frameID, size string, fits, anchorOnly int) compare.CoverageRow {
		return compare.CoverageRow{
			FrameID: frameID, Size: size, ForkID: anchor.fork,
			Rigid:          true,
			ScenarioPassed: []int{fits},
			AnchorOverlap:  &compare.AnchorOverlap{AnchorOnly: anchorOnly, BuildOnly: fits - (anchorFits - anchorOnly), Shared: anchorFits - anchorOnly},
		}
	}
	superset := row(anchor.frame, "superset", 95, 0)
	misses := row("zz-frame-b", "misses", 90, 5)
	anchorRow := row(anchor.frame, anchor.size, anchorFits, 0)
	twin := row("zz-frame-b", "twin", anchorFits, 0)
	far := row("zz-frame-c", "far", 60, 20)
	// With several scenarios a dominated row can reach more nominal fits than a
	// shortlist row it shares equally many with.
	fewer := row("zz-frame-b", "fewer", 70, 20)
	more := row("zz-frame-c", "more", 75, 20)
	split := compare.CoverageResult{
		Anchor:    &anchorRow,
		Shortlist: []compare.CoverageRow{fewer},
		Dominated: []compare.CoverageRow{more},
		RowCount:  2,
	}
	core := compare.CoverageResult{
		Anchor:    &anchorRow,
		Shortlist: []compare.CoverageRow{superset},
		Dominated: []compare.CoverageRow{misses, anchorRow, twin, far},
		RowCount:  5,
	}
	anchorOverlap := func(q *query.Coverage) { q.Order = document.Some("anchor_overlap") }
	for _, test := range []struct {
		name string
		edit func(q *query.Coverage)
		core compare.CoverageResult
		want []compare.CoverageRow
	}{
		{"&order=anchor_overlap", anchorOverlap, core, []compare.CoverageRow{superset, anchorRow, twin, misses, far}},
		{"&order=anchor_overlap&limit.rows=1", func(q *query.Coverage) {
			anchorOverlap(q)
			q.Limit.Rows = document.Some(1)
		}, core, []compare.CoverageRow{superset}},
		{"&order=anchor_overlap&limit.rows=2", func(q *query.Coverage) {
			anchorOverlap(q)
			q.Limit.Rows = document.Some(2)
		}, core, []compare.CoverageRow{superset, anchorRow}},
		{"&order=anchor_overlap&limit.rows_per_frame=1", func(q *query.Coverage) {
			anchorOverlap(q)
			q.Limit.RowsPerFrame = document.Some(1)
		}, core, []compare.CoverageRow{superset, twin, far}},
		{"&order=anchor_overlap&limit.rows=1", func(q *query.Coverage) {
			anchorOverlap(q)
			q.Limit.Rows = document.Some(1)
		}, compare.CoverageResult{Anchor: &anchorRow, RowCount: 0}, nil},
		{"", func(q *query.Coverage) {}, core, []compare.CoverageRow{superset, misses, anchorRow, twin, far}},
		{"&order=coverage", func(q *query.Coverage) { q.Order = document.Some("coverage") }, core, []compare.CoverageRow{superset, misses, anchorRow, twin, far}},
		{"&order=anchor_overlap&scenarios=uncertainty", func(q *query.Coverage) {
			anchorOverlap(q)
			q.Scenarios = document.Some("uncertainty")
		}, split, []compare.CoverageRow{more, fewer}},
	} {
		t.Run(test.name, func(t *testing.T) {
			parsed := querytest.MustResolveCoverage(t, coverageWith(func(q *query.Coverage) {
				q.Anchor = anchor.anchor()
				test.edit(q)
			}))
			result := parsed.ResolveResult(test.core)
			var got, want []string
			for _, build := range result.Builds {
				got = append(got, build.FrameID+"/"+build.Size)
			}
			for _, row := range test.want {
				want = append(want, row.FrameID+"/"+row.Size)
			}
			if result.Builds == nil {
				t.Error("Builds = nil, want non-nil slice")
			}
			if !slices.Equal(got, want) {
				t.Errorf("builds = %v, want %v", got, want)
			}
			if result.RowCount != test.core.RowCount {
				t.Errorf("RowCount = %d, want %d", result.RowCount, test.core.RowCount)
			}
			if result.Anchor == nil {
				t.Fatal("anchor = nil, want full anchor build")
			}
			if result.Anchor.Overlap != nil {
				t.Errorf("anchor.Overlap = %+v, want nil", result.Anchor.Overlap)
			}
			if result.Anchor.FrameID != anchor.frame || result.Anchor.Size != anchor.size || result.Anchor.ForkID != anchor.fork ||
				result.Anchor.Fork.SagPct != 0 || !result.Anchor.Fork.Rigid || result.Anchor.FitCount != 80 || result.Anchor.BikeQuery == "" {
				t.Errorf("anchor = %+v, want full anchor build fields", result.Anchor)
			}
			bike, err := query.ResolveBike(mustUnflatten(t, mustParseQuery(t, result.Anchor.BikeQuery)))
			if err != nil {
				t.Fatalf("anchor bike_query %q: %v", result.Anchor.BikeQuery, err)
			}
			if bike.Frame.ID != anchor.frame || bike.Size.Name != anchor.size || bike.ForkID != anchor.fork {
				t.Errorf("anchor bike_query resolved to %s %s %s, want %s %s %s",
					bike.Frame.ID, bike.Size.Name, bike.ForkID, anchor.frame, anchor.size, anchor.fork)
			}
		})
	}
}

func TestParseCoverageExplicitQuery(t *testing.T) {
	parsed := querytest.MustResolveCoverage(t, coverageWith(func(q *query.Coverage) {
		q.Build.Seatpost = "setback_25"
		q.Limit.Rows = document.Some(5)
		q.Limit.RowsPerFrame = document.Some(2)
		idmatchTargets(q)
	}))
	if parsed.Post.ID != "setback_25" {
		t.Errorf("post = %q, want setback_25", parsed.Post.ID)
	}
	request := parsed.Request
	if request.Top != 5 || request.TopPerFrame != 2 {
		t.Errorf("top = %d, top_per_frame = %d; want 5 and 2", request.Top, request.TopPerFrame)
	}
	target := request.Scenarios[0]
	if target.BRP == nil || *target.BRP != dynPt(-219, 713.1) ||
		target.HandGrip == nil || *target.HandGrip != dynPt(481, 726) {
		t.Errorf("scenario = %+v, want the explicit coordinate pairs", target)
	}
}

func TestParseCoverageUsesCompareHardware(t *testing.T) {
	coverageRequest := querytest.MustResolveCoverage(t, coverageWith(func(q *query.Coverage) {
		q.Build.Seatpost = "setback_25"
		idmatchTargets(q)
	})).Request
	compareRequest := querytest.MustResolveCompare(t, compareWith(func(q *query.Compare) {
		q.Build.Seatpost = "setback_25"
		jig := querytest.IdmatchTargets()
		q.Target.BRP, q.Target.Grip = jig.BRP, jig.Grip
	})).Request
	wantCockpit := compare.CockpitSetup{
		Seatpost:         compareRequest.Seatpost,
		Saddle:           compareRequest.Saddle,
		DynamicRailPitch: compareRequest.DynamicRailPitch,

		Stems:        compareRequest.Stems,
		SpacerStepMm: compareRequest.SpacerStepMm,
		Handlebar:    compareRequest.Handlebar,
		GripOval:     compareRequest.GripOval,
	}
	if !reflect.DeepEqual(coverageRequest.Cockpit, wantCockpit) {
		t.Error("coverage and compare install different cockpit hardware")
	}
	if coverageRequest.Wheels != compareRequest.Wheels || coverageRequest.UpperStackMm != compareRequest.UpperStackMm ||
		coverageRequest.MaxSpacersMm != compareRequest.MaxSpacersMm {
		t.Error("coverage and compare use different wheels or stack limits")
	}
}

func TestParseCoverageRejectsInvalidQueries(t *testing.T) {
	anchor := findCoverageAnchor(t)
	onlyAnchor := func(frame, size, fork string) func(q *query.Coverage) {
		return func(q *query.Coverage) {
			q.Anchor = document.Some(query.CoverageAnchor{Frame: frame, Size: size, Fork: fork})
		}
	}
	for _, test := range []struct {
		name string
		edit func(q *query.Coverage)
		path string
	}{
		{"filter.fork=basis", func(q *query.Coverage) { q.Filter.Fork = []string{"basis"} }, "filter.fork"},
		{"filter.fork=unknown", func(q *query.Coverage) { q.Filter.Fork = []string{"unknown"} }, "filter.fork"},
		{"filter.fork=90", func(q *query.Coverage) { q.Filter.Fork = []string{"90"} }, "filter.fork"},
		{"filter.fork=sid_d1_999_sag15", func(q *query.Coverage) { q.Filter.Fork = []string{"sid_d1_999_sag15"} }, "filter.fork"},
		{"build.seatpost=nope", func(q *query.Coverage) { q.Build.Seatpost = "nope" }, "build.seatpost"},
		{"limit.rows=-1", func(q *query.Coverage) { q.Limit.Rows = document.Some(-1) }, "limit.rows"},
		{"limit.rows_per_frame=-1", func(q *query.Coverage) { q.Limit.RowsPerFrame = document.Some(-1) }, "limit.rows_per_frame"},
		{"target.brp.y_mm=0", func(q *query.Coverage) { q.Target.BRP.YMm = 0 }, "target.brp.y_mm"},
		{"anchor.frame=unknown", onlyAnchor("unknown", anchor.size, anchor.fork), "anchor.frame"},
		{"anchor.size=unknown", onlyAnchor(anchor.frame, "unknown", anchor.fork), "anchor.size"},
		{"anchor.fork=otherFrameFork", onlyAnchor(anchor.frame, anchor.size, anchor.otherFrameFork), "anchor.fork"},
		{"anchor.fork=modelID", onlyAnchor(anchor.frame, anchor.size, anchor.modelID), "anchor.fork"},
		{"order=anchor_overlap", func(q *query.Coverage) { q.Order = document.Some("anchor_overlap") }, "order"},
		{"order=fit_count", func(q *query.Coverage) { q.Order = document.Some("fit_count") }, "order"},
		{"scenarios=foo", func(q *query.Coverage) { q.Scenarios = document.Some("foo") }, "scenarios"},
	} {
		t.Run(test.name, func(t *testing.T) {
			assertFieldError(t, coverageError(coverageWith(test.edit)), test.path, "")
		})
	}
	// A partial anchor is half-filled input, so it stays text: the decoder
	// must reject it as missing a required field before any catalog lookup.
	frameKey, sizeKey, forkKey := "anchor.frame="+anchor.frame, "anchor.size="+anchor.size, "anchor.fork="+anchor.fork
	for _, test := range []struct{ raw, path string }{
		{frameKey, "anchor.size"},
		{sizeKey, "anchor.frame"},
		{forkKey, "anchor.frame"},
		{sizeKey + "&" + forkKey, "anchor.frame"},
		{frameKey + "&" + forkKey, "anchor.size"},
		{frameKey + "&" + sizeKey, "anchor.fork"},
	} {
		t.Run(test.raw, func(t *testing.T) {
			_, err := resolveCoverageQuery(t, test.raw)
			assertFieldError(t, err, test.path, "required")
		})
	}
	// The rest are text: repeated keys, malformed values, and keys coverage lacks.
	for _, test := range []struct{ raw, path string }{
		{"limit.rows=1&limit.rows=2", "limit.rows"},
		{"limit.rows=many", "limit.rows"},
		{"target.brp.x_mm=bad", "target.brp.x_mm"},
		{"target.hands=coupled", "target.hands"},
		{"settings.grip_oval.semi_minor_mm=bad", "settings.grip_oval.semi_minor_mm"},
		{"frame=otso-fenrir-stainless", "frame"},
		{"brp_x=-219", "brp_x"},
		{"bogus.section=1", "bogus"},
		{"bogus=1", "bogus"},
		// A section coverage lacks.
		{"build.fork=sid_d1_100", "build.fork"},
		{"view.mode=bike", "view"},
		{"anchor.frame=" + anchor.frame + "&anchor.size=" + anchor.size + "&anchor.fork=" + anchor.fork + "&anchor.fork=" + anchor.fork, "anchor.fork"},
		{"scenarios=nominal&scenarios=uncertainty", "scenarios"},
		{"anchor.frame=" + anchor.frame + "&anchor.size=" + anchor.size + "&anchor.fork=" + anchor.fork + "&order=coverage&order=anchor_overlap", "order"},
	} {
		t.Run(test.raw, func(t *testing.T) {
			_, err := resolveCoverageQuery(t, test.raw)
			assertFieldError(t, err, test.path, "")
		})
	}
}

func TestParseCoverageForkFilter(t *testing.T) {
	// The Fox 34 variants and 485 mm Sklar rigid fork use the IDs from
	// the catalog's fork records. The two trial forks have synthetic IDs.
	const (
		rigid    = "sklar_steel_485"
		trial100 = "trial-100"
		trial110 = "trial-110"
		sid110   = "sid_d1_110"
		trialB   = "trial-110-b"
		fox44    = "fox34_120-534x44"
		fox51    = "fox34_120-534x51"
	)
	forks := []compare.Fork{
		{ID: rigid, Travel: parts.TravelRigid},
		{ID: trial100, Travel: parts.Travel100},
		{ID: trial110, Travel: parts.Travel110},
		{ID: sid110, Travel: parts.Travel110},
		{ID: trialB, Travel: parts.Travel110},
		{ID: fox44, Travel: parts.Travel120},
		{ID: fox51, Travel: parts.Travel120},
	}
	all := []string{rigid, trial100, trial110, sid110, trialB, fox44, fox51}
	for _, test := range []struct {
		name   string
		filter []string
		want   []string
	}{
		{"", nil, all},
		{"filter.fork=all", []string{"all"}, all},
		{"filter.fork=rigid", []string{"rigid"}, []string{rigid}},
		{"filter.fork=suspension", []string{"suspension"}, all[1:]},
		{"filter.fork=100", []string{"100"}, []string{trial100}},
		{"filter.fork=110", []string{"110"}, []string{trial110, sid110, trialB}},
		{"filter.fork=fox34_120", []string{"fox34_120"}, []string{fox44, fox51}},
		{"filter.fork=" + fox51, []string{fox51}, []string{fox51}},
		{"filter.fork=" + sid110, []string{sid110}, []string{sid110}},
		{"filter.fork=rigid&filter.fork=110", []string{"rigid", "110"}, []string{rigid, trial110, sid110, trialB}},
		{"filter.fork=rigid&filter.fork=all", []string{"rigid", "all"}, all},
	} {
		t.Run(test.name, func(t *testing.T) {
			filter := querytest.MustResolveCoverage(t, coverageWith(func(q *query.Coverage) {
				q.Filter.Fork = test.filter
			})).Request.ForkFilter
			var got []string
			for _, fork := range forks {
				if filter == nil || filter(fork) {
					got = append(got, fork.ID)
				}
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("matching forks = %v, want %v", got, test.want)
			}
		})
	}
}

// TestCoverageFineSpacerStepPassesMoreFits checks that coverage steps spacers
// finer than 5 mm, with one stem so other stems cannot fill the gaps between
// 5 mm stacks. Every 5 mm stack is also a stack of the 1 mm production step,
// so the parsed step never passes fewer fits in any row, and here passes more
// in the Krampus XL row.
func TestCoverageFineSpacerStepPassesMoreFits(t *testing.T) {
	coverage := func(stepMm float64) map[compare.RowKey]int {
		t.Helper()
		request := querytest.MustResolveCoverage(t, coverageWith(func(q *query.Coverage) {
			q.Build.Seatpost = "redshift_shockstop_pro"
			idmatchTargets(q)
		})).Request
		request.Frames = trimFrames(t, "surly-krampus", "XL", "fox34_120-534x44")
		stem, err := parts.NewStem(40, 120, 0)
		if err != nil {
			t.Fatal(err)
		}
		request.Cockpit.Stems = []fit.StemOption{{ID: "long-level-stem", Part: stem}}
		if stepMm > 0 {
			request.Cockpit.SpacerStepMm = stepMm
		}
		result, err := compare.CompareCoverage(request)
		if err != nil {
			t.Fatal(err)
		}
		passed := make(map[compare.RowKey]int)
		for _, row := range append(slices.Clone(result.Shortlist), result.Dominated...) {
			passed[row.Key()] = row.ScenarioPassed[0]
		}
		return passed
	}
	// 0 keeps the step the coverage query parses.
	coarse, fine := coverage(5), coverage(0)
	if len(fine) == 0 || len(fine) != len(coarse) {
		t.Fatalf("the parsed step covers %d rows, 5 mm covers %d; want the same nonzero set", len(fine), len(coarse))
	}
	gained := false
	for key, coarseFits := range coarse {
		fineFits := fine[key]
		if fineFits < coarseFits {
			t.Errorf("%v: the parsed step passes %d fits, fewer than 5 mm's %d", key, fineFits, coarseFits)
		}
		if fineFits > coarseFits {
			gained = true
		}
	}
	if !gained {
		t.Error("the parsed step passes no more fits than 5 mm in any row; coverage should step spacers by 1 mm")
	}
}

// TestResolveCoverageSettings checks the shared settings through coverage: each
// grip oval field is required and physical, and each sag names its fork.
func TestResolveCoverageSettings(t *testing.T) {
	const rigid = "lithic_carbon_mountain-495x44"
	const oval = "settings.grip_oval."
	const sag = "settings.sag_pct."
	for _, test := range []struct {
		name       string
		edit       func(q *query.Coverage)
		path, want string
	}{
		{oval + "semi_minor_mm=0", func(q *query.Coverage) { q.Settings.GripOval.SemiMinorMm = 0 }, oval + "semi_minor_mm", ""},
		{oval + "semi_minor_mm=25", func(q *query.Coverage) { q.Settings.GripOval.SemiMinorMm = 25 }, oval + "semi_minor_mm", ""},
		{oval + "semi_major_mm=-20", func(q *query.Coverage) { q.Settings.GripOval.SemiMajorMm = -20 }, oval + "semi_major_mm", ""},
		{sag + "sid_d1_100=", func(q *query.Coverage) { delete(q.Settings.SagPct, "sid_d1_100") }, sag + "sid_d1_100", `suspension fork "sid_d1_100" needs a seated sag`},
		{sag + "sid_d1_100=-1", func(q *query.Coverage) { q.Settings.SagPct["sid_d1_100"] = -1 }, sag + "sid_d1_100", "[0, 100]"},
		{sag + "sid_d1_100=101", func(q *query.Coverage) { q.Settings.SagPct["sid_d1_100"] = 101 }, sag + "sid_d1_100", "[0, 100]"},
		{sag + rigid + "=20", func(q *query.Coverage) { q.Settings.SagPct[rigid] = 20 }, sag + rigid, "names rigid fork"},
		{sag + "nope=20", func(q *query.Coverage) { q.Settings.SagPct["nope"] = 20 }, sag + "nope", "does not evaluate"},
	} {
		t.Run(test.name, func(t *testing.T) {
			assertFieldError(t, coverageError(coverageWith(test.edit)), test.path, test.want)
		})
	}
	// A fork the filter drops takes no sag. The test sets that sag itself, so
	// the query resolves without querytest dropping it.
	t.Run("filter.fork=rigid&"+sag+"pike_120=20", func(t *testing.T) {
		q := coverageWith(func(q *query.Coverage) {
			q.Filter.Fork = []string{"rigid"}
			q.Settings.SagPct = map[string]float64{"pike_120": 20}
		})
		_, err := q.Resolve()
		assertFieldError(t, err, sag+"pike_120", "does not evaluate")
	})
	// The rest are blank or malformed text, which a struct cannot hold.
	for _, test := range []struct{ raw, path, want string }{
		{oval + "semi_minor_mm=", oval + "semi_minor_mm", "required"},
		{oval + "semi_major_mm=", oval + "semi_major_mm", "required"},
		{oval + "major_axis_heading_deg=", oval + "major_axis_heading_deg", "required"},
		{oval + "major_axis_heading_deg=up", oval + "major_axis_heading_deg", "number"},
		{sag + "sid_d1_100=abc", sag + "sid_d1_100", "number"},
		{sag + "sid_d1_100=15&" + sag + "sid_d1_100=20", sag + "sid_d1_100", "one value"},
	} {
		t.Run(test.raw, func(t *testing.T) {
			_, err := resolveCoverageQuery(t, test.raw)
			assertFieldError(t, err, test.path, test.want)
		})
	}
}

// TestResolveCoverageRequiresSeatpost checks that a coverage query with no
// seatpost is rejected by path, and that every missing required field is
// reported in one pass.
func TestResolveCoverageRequiresSeatpost(t *testing.T) {
	tree, err := document.Unflatten(url.Values{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = query.ResolveCoverage(tree)
	for _, path := range []string{
		"build.seatpost", "target.brp.x_mm", "target.brp.y_mm", "target.grip.x_mm", "target.grip.y_mm",
		"settings.grip_oval.semi_minor_mm", "settings.grip_oval.semi_major_mm", "settings.grip_oval.major_axis_heading_deg",
		"settings.saddle_top_pitch_deg",
	} {
		assertFieldError(t, err, path, "required")
	}
	_, err = resolveCoverageQuery(t, "build.seatpost=")
	assertFieldError(t, err, "build.seatpost", "required")
}

func coverageQueryValues(t *testing.T, raw string) url.Values {
	t.Helper()
	overrides, err := url.ParseQuery(raw)
	if err != nil {
		t.Fatal(err)
	}
	return querytest.CoverageValues(overrides)
}

// pinnedCoverageQueries are the coverage queries tests pin results on, in
// their dotted form.
func pinnedCoverageQueries(t *testing.T) []string {
	t.Helper()
	anchor := findCoverageAnchor(t)
	const idmatchKeys = "target.brp.x_mm=-219&target.brp.y_mm=713.1&target.grip.x_mm=481&target.grip.y_mm=726"
	return []string{
		"",
		idmatchKeys,
		"build.seatpost=setback_25&limit.rows=5&limit.rows_per_frame=2&" + idmatchKeys,
		"build.seatpost=redshift_shockstop_pro&target.brp.x_mm=-216.3&target.brp.y_mm=722.4&settings.sag_pct.sid_d1_100=20&settings.sag_pct.sid_d1_110=20",
		"filter.fork=rigid&filter.fork=110&scenarios=uncertainty",
		"landmarks.brp_angle_delta_deg=0.4&landmarks.brp_angle_delta_deg=-1&landmarks.brp_angle_delta_deg=0",
		"anchor.frame=" + anchor.frame + "&anchor.size=" + anchor.size + "&anchor.fork=" + anchor.fork + "&order=anchor_overlap&limit.rows=10",
	}
}

// TestCoverageQueryRoundTrips checks that every pinned coverage query decodes
// to a struct whose dotted form decodes to the same struct, and that the same
// holds through a TOML file.
func TestCoverageQueryRoundTrips(t *testing.T) {
	decode := func(t *testing.T, tree map[string]any) query.Coverage {
		t.Helper()
		var c query.Coverage
		if err := document.Decode(tree, &c); err != nil {
			t.Fatal(err)
		}
		return c
	}
	for _, raw := range pinnedCoverageQueries(t) {
		t.Run(raw, func(t *testing.T) {
			values := coverageQueryValues(t, raw)
			tree, err := document.Unflatten(values)
			if err != nil {
				t.Fatal(err)
			}
			want := decode(t, tree)
			if _, err := want.Resolve(); err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			dotted := document.Flatten(want)
			tree, err = document.Unflatten(dotted)
			if err != nil {
				t.Fatal(err)
			}
			if got := decode(t, tree); !reflect.DeepEqual(got, want) {
				t.Errorf("struct -> dotted -> struct = %+v, want %+v", got, want)
			}

			tree, err = document.Read(strings.NewReader(coverageTOML(values)))
			if err != nil {
				t.Fatal(err)
			}
			fromFile := decode(t, tree)
			if !reflect.DeepEqual(fromFile, want) {
				t.Errorf("file -> struct = %+v, want %+v", fromFile, want)
			}
			tree, err = document.Unflatten(document.Flatten(fromFile))
			if err != nil {
				t.Fatal(err)
			}
			if got := decode(t, tree); !reflect.DeepEqual(got, want) {
				t.Errorf("file -> struct -> dotted -> struct = %+v, want %+v", got, want)
			}
		})
	}
}

// coverageTOML writes values as a TOML document of dotted keys. A repeated key
// becomes an array, and text fields are quoted even when they look like numbers.
func coverageTOML(values url.Values) string {
	var doc strings.Builder
	for _, key := range slices.Sorted(maps.Keys(values)) {
		items := make([]string, len(values[key]))
		for i, value := range values[key] {
			_, notNumber := strconv.ParseFloat(value, 64)
			if notNumber != nil || strings.HasPrefix(key, "filter.") || strings.HasPrefix(key, "anchor.") {
				value = strconv.Quote(value)
			}
			items[i] = value
		}
		value := items[0]
		if strings.HasPrefix(key, "filter.") || strings.HasPrefix(key, "landmarks.") {
			value = "[" + strings.Join(items, ", ") + "]"
		}
		fmt.Fprintf(&doc, "%s = %s\n", key, value)
	}
	return doc.String()
}
