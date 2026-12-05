package query_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/query"
)

func mustParseCoverage(t *testing.T, raw string) query.Coverage {
	t.Helper()
	parsed, err := query.ParseCoverage(mustParseQuery(t, raw))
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
	parsed := mustParseCoverage(t, anchor.query()+"&top=5&top_per_frame=2")
	request := parsed.Request
	want := compare.RowKey{FrameID: anchor.frame, Size: anchor.size, ForkID: anchor.fork}
	if request.Anchor == nil || *request.Anchor != want {
		t.Errorf("anchor = %+v, want %+v", request.Anchor, want)
	}
	if request.Top != 0 || request.TopPerFrame != 0 {
		t.Errorf("anchored core caps = %d overall, %d per frame; want all candidates available to the readout", request.Top, request.TopPerFrame)
	}
}

// TestCoverageAnchoredOrderAndCaps resolves synthetic rows, given in the
// core's most-fits-first order, so the expected orders below are worked by
// hand from the anchored rule: fewest anchor-only fits first, ties in input
// order, and caps applied uniformly in that order while the anchor object
// reports the reference build regardless of caps or filter selection.
func TestCoverageAnchoredOrderAndCaps(t *testing.T) {
	anchor := findCoverageAnchor(t)
	row := func(frameID, size string, fits, anchorOnly int) compare.CoverageRow {
		return compare.CoverageRow{
			FrameID: frameID, Size: size, ForkID: anchor.fork,
			SagPct:         15,
			ScenarioPassed: []int{fits},
			AnchorOverlap:  &compare.AnchorOverlap{AnchorOnly: anchorOnly, Shared: fits},
		}
	}
	superset := row(anchor.frame, "superset", 95, 0)
	misses := row("frame-b", "misses", 90, 5)
	anchorRow := row(anchor.frame, anchor.size, 80, 0)
	narrow := row("frame-b", "narrow", 70, 0)
	far := row("frame-c", "far", 60, 5)
	core := compare.CoverageResult{
		Anchor:    &anchorRow,
		Shortlist: []compare.CoverageRow{superset},
		Dominated: []compare.CoverageRow{misses, anchorRow, narrow, far},
		RowCount:  5,
	}
	for _, test := range []struct {
		caps string
		core compare.CoverageResult
		want []compare.CoverageRow
	}{
		{"", core, []compare.CoverageRow{superset, anchorRow, narrow, misses, far}},
		{"&top=1", core, []compare.CoverageRow{superset}},
		{"&top=2", core, []compare.CoverageRow{superset, anchorRow}},
		{"&top_per_frame=1", core, []compare.CoverageRow{superset, narrow, far}},
		{"&top=1", compare.CoverageResult{Anchor: &anchorRow, RowCount: 0}, nil},
	} {
		t.Run(test.caps, func(t *testing.T) {
			parsed := mustParseCoverage(t, anchor.query()+test.caps)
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
				result.Anchor.SagPct != 15 || result.Anchor.Rigid || result.Anchor.FitCount != 80 || result.Anchor.BikeQuery == "" {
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
	compareRequest := mustParseCompare(t, raw).Request
	stems := make([]compare.StemSpec, len(compareRequest.Stems))
	for i, stem := range compareRequest.Stems {
		stems[i] = compare.StemSpec{LengthMm: stem.LengthMm, AngleDeg: stem.AngleDeg}
	}
	wantCockpit := compare.CockpitSetup{
		Seatpost:          compareRequest.Seatpost,
		Saddle:            compareRequest.Saddle,
		DynamicRailPitch:  compareRequest.DynamicRailPitch,
		StemClampHeightMm: compareRequest.StemClampHeightMm,
		Stems:             stems,
		SpacerStepMm:      compareRequest.SpacerStepMm,
		Handlebar:         compareRequest.Handlebar,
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
		sid15    = "sid_d1_110_sag15"
		sid20    = "sid_d1_110_sag20"
		fox44    = "fox34_120-534x44"
		fox51    = "fox34_120-534x51"
	)
	forks := []compare.Fork{
		{ID: rigid, Travel: parts.TravelRigid},
		{ID: trial100, Travel: parts.Travel100},
		{ID: trial110, Travel: parts.Travel110},
		{ID: sid15, Travel: parts.Travel110},
		{ID: sid20, Travel: parts.Travel110},
		{ID: fox44, Travel: parts.Travel120},
		{ID: fox51, Travel: parts.Travel120},
	}
	all := []string{rigid, trial100, trial110, sid15, sid20, fox44, fox51}
	for _, test := range []struct {
		query string
		want  []string
	}{
		{"", all},
		{"fork=all", all},
		{"fork=rigid", []string{rigid}},
		{"fork=suspension", all[1:]},
		{"fork=100", []string{trial100}},
		{"fork=110", []string{trial110, sid15, sid20}},
		{"fork=fox34_120", []string{fox44, fox51}},
		{"fork=" + fox51, []string{fox51}},
		{"fork=" + sid15, []string{sid15}},
		{"fork=rigid&fork=110", []string{rigid, trial110, sid15, sid20}},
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
