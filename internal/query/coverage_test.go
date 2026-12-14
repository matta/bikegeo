package query_test

import (
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

func mustParseCoverage(t *testing.T, raw string) query.Coverage {
	t.Helper()
	parsed, err := query.ParseCoverage(querytest.WithEntrySettings(mustParseQuery(t, raw), querytest.Coverage))
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func TestParseCoverageDefaults(t *testing.T) {
	parsed := mustParseCoverage(t, "")
	request := parsed.Request
	if parsed.Post.ID != catalog.DefaultSeatpostID {
		t.Errorf("post = %q, want %q", parsed.Post.ID, catalog.DefaultSeatpostID)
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
	if target.BRP == nil || *target.BRP != catalog.DefaultBrpTarget() ||
		target.HandGrip == nil || *target.HandGrip != catalog.DefaultGripTarget() {
		t.Errorf("scenario = %+v, want the default Fenrir fit", target)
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
	defaultBrp, defaultGrip := catalog.DefaultBrpTarget(), catalog.DefaultGripTarget()
	explicitBrp, explicitGrip := dynPt(-219, 713.1), dynPt(481, 726)
	for _, target := range []struct {
		name, raw string
		nominal   assembly.FitTarget
	}{
		{"default", "", assembly.FitTarget{BRP: &defaultBrp, HandGrip: &defaultGrip}},
		{"explicit", idmatchTargets, assembly.FitTarget{BRP: &explicitBrp, HandGrip: &explicitGrip}},
	} {
		box, err := compare.TargetBoxScenarios(target.nominal, sigma)
		if err != nil {
			t.Fatal(err)
		}
		for _, test := range []struct {
			scenarios string
			want      []assembly.FitTarget
		}{
			{"", []assembly.FitTarget{target.nominal}},
			{"&scenarios=", []assembly.FitTarget{target.nominal}},
			{"&scenarios=nominal", []assembly.FitTarget{target.nominal}},
			{"&scenarios=uncertainty", box},
		} {
			t.Run(target.name+test.scenarios, func(t *testing.T) {
				got := mustParseCoverage(t, target.raw+test.scenarios).Request.Scenarios
				if !reflect.DeepEqual(got, test.want) {
					t.Errorf("got %d scenarios, want %d around the parsed target", len(got), len(test.want))
				}
			})
		}
	}
}

func TestParseCoverageBRPAngleDeltas(t *testing.T) {
	parsed := mustParseCoverage(t, "mark_brp_angle_delta=0.4&mark_brp_angle_delta=-1&mark_brp_angle_delta=0")
	if got, want := parsed.Request.BRPAngleDeltas, []pose.Deg{0.4, -1, 0}; !slices.Equal(got, want) {
		t.Errorf("BRP angle deltas = %v, want %v in query order", got, want)
	}
}

func TestParseCoverageRejectsBRPAngleDeltas(t *testing.T) {
	for _, marks := range []string{"", "rearward", "NaN", "Inf", "-Inf", "2&mark_brp_angle_delta=2.0", "0&mark_brp_angle_delta=-0"} {
		t.Run(marks, func(t *testing.T) {
			_, err := query.ParseCoverage(mustParseQuery(t, "mark_brp_angle_delta="+marks))
			if input, ok := errors.AsType[*query.InputError](err); !ok || input.Field != "mark_brp_angle_delta" {
				t.Errorf("error = %v, want an input error for mark_brp_angle_delta", err)
			}
		})
	}
}

func TestCoverageBRPReachJSONCases(t *testing.T) {
	parsed := mustParseCoverage(t, "")
	result := parsed.ResolveResult(compare.CoverageResult{Shortlist: []compare.CoverageRow{
		{
			ScenarioPassed: []int{0},
			BRPReach: compare.BRPReach{
				InRange:       true,
				BRPAngleRange: compare.BRPAngleRange{FrontDelta: 0, RearDelta: 2},
			},
			Landmarks: []compare.BRPLandmark{{Delta: 0, HandsPassing: 0}, {Delta: -1, Miss: -1}, {Delta: 3, Miss: 1}},
		},
		{
			ScenarioPassed: []int{0},
			BRPReach:       compare.BRPReach{HeightMissMm: 20},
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
		{wire.Builds[0].Reach, map[string]string{"status": `"in_range"`, "front_delta_deg": "0", "rear_delta_deg": "2", "hands_short": "[]"}},
		{wire.Builds[1].Reach, map[string]string{"status": `"height_miss"`, "brp_height_miss_mm": "20"}},
		{wire.Builds[0].Landmarks[0], map[string]string{"status": `"reachable"`, "brp_angle_delta_deg": "0", "hands_passing": "0"}},
		{wire.Builds[0].Landmarks[1], map[string]string{"status": `"out_of_range"`, "brp_angle_delta_deg": "-1", "miss_deg": "-1"}},
		{wire.Builds[0].Landmarks[2], map[string]string{"status": `"out_of_range"`, "brp_angle_delta_deg": "3", "miss_deg": "1"}},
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

func (a coverageAnchor) frameKey() string { return "anchor_frame=" + a.frame }
func (a coverageAnchor) sizeKey() string  { return "anchor_size=" + a.size }
func (a coverageAnchor) forkKey() string  { return "anchor_fork=" + a.fork }
func (a coverageAnchor) query() string    { return a.frameKey() + "&" + a.sizeKey() + "&" + a.forkKey() }

func TestParseCoverageAnchor(t *testing.T) {
	anchor := findCoverageAnchor(t)
	const caps = "&top=5&top_per_frame=2"
	want := compare.RowKey{FrameID: anchor.frame, Size: anchor.size, ForkID: anchor.fork}
	for _, test := range []struct {
		order                 string
		coreTop, coreTopFrame int
	}{
		// The coverage order is the core's own, so the core applies the caps.
		{"", 5, 2},
		{"&order=coverage", 5, 2},
		// Overlap order sorts after the core, so the core keeps every candidate.
		{"&order=anchor_overlap", 0, 0},
	} {
		t.Run(test.order, func(t *testing.T) {
			request := mustParseCoverage(t, anchor.query()+caps+test.order).Request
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
	for _, test := range []struct {
		query string
		core  compare.CoverageResult
		want  []compare.CoverageRow
	}{
		{"&order=anchor_overlap", core, []compare.CoverageRow{superset, anchorRow, twin, misses, far}},
		{"&order=anchor_overlap&top=1", core, []compare.CoverageRow{superset}},
		{"&order=anchor_overlap&top=2", core, []compare.CoverageRow{superset, anchorRow}},
		{"&order=anchor_overlap&top_per_frame=1", core, []compare.CoverageRow{superset, twin, far}},
		{"&order=anchor_overlap&top=1", compare.CoverageResult{Anchor: &anchorRow, RowCount: 0}, nil},
		{"", core, []compare.CoverageRow{superset, misses, anchorRow, twin, far}},
		{"&order=coverage", core, []compare.CoverageRow{superset, misses, anchorRow, twin, far}},
		{"&order=anchor_overlap&scenarios=uncertainty", split, []compare.CoverageRow{more, fewer}},
	} {
		t.Run(test.query, func(t *testing.T) {
			parsed := mustParseCoverage(t, anchor.query()+test.query)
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
			bike, err := query.ParseBike(mustParseQuery(t, result.Anchor.BikeQuery))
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
	parsed := mustParseCoverage(t, "post=setback_25&top=5&top_per_frame=2&"+idmatchTargets+"&brp=off&grip=off")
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
	const raw = "post=setback_25&" + idmatchTargets
	coverageRequest := mustParseCoverage(t, raw).Request
	compareRequest := mustParseCompare(t, "build.seatpost=setback_25&target.brp.x_mm=-219&target.brp.y_mm=713.1&target.grip.x_mm=481&target.grip.y_mm=726").Request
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
	for _, test := range []struct{ raw, field string }{
		{"fork=basis", "fork"},
		{"fork=", "fork"},
		{"fork=unknown", "fork"},
		{"fork=90", "fork"},
		{"fork=sid_d1_999_sag15", "fork"},
		{"fork=all&fork=", "fork"},
		{"top=1&top=2", "top"},
		{"post=nope", "post"},
		{"top=-1", "top"},
		{"top_per_frame=-1", "top_per_frame"},
		{"brp_x=bad&brp_y=700", "brp_x"},
		{"brp=off", "brp"},
		{"grip=off", "grip"},
		{anchor.frameKey(), "anchor_size"},
		{anchor.sizeKey(), "anchor_frame"},
		{anchor.forkKey(), "anchor_frame"},
		{anchor.sizeKey() + "&" + anchor.forkKey(), "anchor_frame"},
		{anchor.frameKey() + "&" + anchor.forkKey(), "anchor_size"},
		{anchor.frameKey() + "&" + anchor.sizeKey(), "anchor_fork"},
		{"anchor_frame=unknown&" + anchor.sizeKey() + "&" + anchor.forkKey(), "anchor_frame"},
		{anchor.frameKey() + "&anchor_size=unknown&" + anchor.forkKey(), "anchor_size"},
		{anchor.frameKey() + "&" + anchor.sizeKey() + "&anchor_fork=" + anchor.otherFrameFork, "anchor_fork"},
		{anchor.frameKey() + "&" + anchor.sizeKey() + "&anchor_fork=" + anchor.modelID, "anchor_fork"},
		{anchor.frameKey() + "&" + anchor.sizeKey() + "&anchor_fork=+", "anchor_fork"},
		{anchor.query() + "&" + anchor.forkKey(), "anchor_fork"},
		{"order=anchor_overlap", "order"},
		{"order=fit_count", "order"},
		{"scenarios=foo", "scenarios"},
		{"scenarios=nominal&scenarios=uncertainty", "scenarios"},
		{anchor.query() + "&order=coverage&order=anchor_overlap", "order"},
	} {
		t.Run(test.raw, func(t *testing.T) {
			_, err := query.ParseCoverage(mustParseQuery(t, test.raw))
			var inputErr *query.InputError
			if !errors.As(err, &inputErr) || inputErr.Field != test.field {
				t.Errorf("error = %v, want *query.InputError for %q", err, test.field)
			}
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
		query string
		want  []string
	}{
		{"", all},
		{"fork=all", all},
		{"fork=rigid", []string{rigid}},
		{"fork=suspension", all[1:]},
		{"fork=100", []string{trial100}},
		{"fork=110", []string{trial110, sid110, trialB}},
		{"fork=fox34_120", []string{fox44, fox51}},
		{"fork=" + fox51, []string{fox51}},
		{"fork=" + sid110, []string{sid110}},
		{"fork=rigid&fork=110", []string{rigid, trial110, sid110, trialB}},
		{"fork=rigid&fork=all", all},
	} {
		t.Run(test.query, func(t *testing.T) {
			filter := mustParseCoverage(t, test.query).Request.ForkFilter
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
	const raw = "post=redshift_shockstop_pro&" + idmatchTargets
	coverage := func(stepMm float64) map[compare.RowKey]int {
		t.Helper()
		request := mustParseCoverage(t, raw).Request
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
