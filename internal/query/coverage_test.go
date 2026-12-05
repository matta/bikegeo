package query_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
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

const (
	coverageAnchorFrame = "anchor_frame=otso-fenrir-stainless"
	coverageAnchorSize  = "anchor_size=L"
	coverageAnchorFork  = "anchor_fork=lithic_carbon_mountain-495x44"
)

func TestParseCoverageAnchor(t *testing.T) {
	parsed := mustParseCoverage(t, coverageAnchorFrame+"&"+coverageAnchorSize+"&"+coverageAnchorFork+"&top=5&top_per_frame=2")
	request := parsed.Request
	want := compare.RowKey{FrameID: "otso-fenrir-stainless", Size: "L", ForkID: "lithic_carbon_mountain-495x44"}
	if request.Anchor == nil || *request.Anchor != want {
		t.Errorf("anchor = %+v, want %+v", request.Anchor, want)
	}
	if request.Top != 0 || request.TopPerFrame != 0 {
		t.Errorf("anchored core caps = %d overall, %d per frame; want all candidates available to the readout", request.Top, request.TopPerFrame)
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
	for _, test := range []struct{ raw, field string }{
		{"fork=basis", "fork"},
		{"top=1&top=2", "top"},
		{"post=nope", "post"},
		{"top=-1", "top"},
		{"top_per_frame=-1", "top_per_frame"},
		{"brp_x=bad&brp_y=700", "brp_x"},
		{"brp=off", "brp"},
		{"grip=off", "grip"},
		{coverageAnchorFrame, "anchor_size"},
		{coverageAnchorSize, "anchor_frame"},
		{coverageAnchorFork, "anchor_frame"},
		{coverageAnchorSize + "&" + coverageAnchorFork, "anchor_frame"},
		{coverageAnchorFrame + "&" + coverageAnchorFork, "anchor_size"},
		{coverageAnchorFrame + "&" + coverageAnchorSize, "anchor_fork"},
		{"anchor_frame=unknown&" + coverageAnchorSize + "&" + coverageAnchorFork, "anchor_frame"},
		{coverageAnchorFrame + "&anchor_size=unknown&" + coverageAnchorFork, "anchor_size"},
		{coverageAnchorFrame + "&" + coverageAnchorSize + "&anchor_fork=surly_krampus_483", "anchor_fork"},
		{coverageAnchorFrame + "&" + coverageAnchorSize + "&anchor_fork=lithic_carbon_mountain", "anchor_fork"},
		{coverageAnchorFrame + "&" + coverageAnchorSize + "&anchor_fork=+", "anchor_fork"},
		{coverageAnchorFrame + "&" + coverageAnchorSize + "&" + coverageAnchorFork + "&" + coverageAnchorFork, "anchor_fork"},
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
