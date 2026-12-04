package compare_test

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/parts"
)

// TestDominatesIsStrictPartialOrder checks irreflexivity, asymmetry, and
// transitivity over random coverage vectors with small counts, so ties and
// trade-offs are common.
func TestDominatesIsStrictPartialOrder(t *testing.T) {
	rng := rand.New(rand.NewPCG(31, 1))
	var vectors [][]int
	for range 60 {
		v := make([]int, 3)
		for s := range v {
			v[s] = rng.IntN(3)
		}
		vectors = append(vectors, v)
	}
	dominations := 0
	for i, a := range vectors {
		if compare.Dominates(a, a) {
			t.Fatalf("%v dominates itself", a)
		}
		for j, b := range vectors {
			ab := compare.Dominates(a, b)
			if ab {
				dominations++
			}
			if ab && compare.Dominates(b, a) {
				t.Fatalf("%v and %v dominate each other", a, b)
			}
			for k, c := range vectors {
				if ab && compare.Dominates(b, c) && !compare.Dominates(a, c) {
					t.Fatalf("vectors %d, %d, %d: %v > %v > %v but not %v > %v", i, j, k, a, b, c, a, c)
				}
			}
		}
	}
	if dominations == 0 {
		t.Fatal("no vector dominates another; the check proves nothing")
	}
}

// fixtureCoverageRequest covers the two fixture frames around the Fenrir
// dynamic fit, with the fixture cockpit, a coarse neighborhood, and the nine
// nominal and 1σ single-coordinate scenarios of a 3 mm box.
func fixtureCoverageRequest(t *testing.T) compare.CoverageRequest {
	t.Helper()
	nominal := dynTarget(-216.3, 722.4, 453.8, 743.0)
	scenarios, err := compare.TargetBoxScenarios(nominal, compare.TargetUncertainty{BrpXMm: 3, BrpYMm: 3, GripXMm: 3, GripYMm: 3})
	if err != nil {
		t.Fatal(err)
	}
	return compare.CoverageRequest{
		Frames:       fixtureFrames(),
		Wheels:       assembly.WheelSetup{RadiusMm: 372},
		UpperStackMm: 11,
		MaxSpacersMm: 30,
		Cockpit: compare.CockpitSetup{
			Seatpost: fixtureSeatpost(), Saddle: fixtureSaddle(), DynamicRailPitch: 5,
			StemClampHeightMm: 40, Stems: fixtureStemSpecs(), SpacerStepMm: 1, Handlebar: persuaderBar(),
		},
		Neighborhood: mustNeighborhood(t, compare.DefaultNeighborhoodSpec(0.5, 5)),
		Scenarios:    scenarios[:9],
	}
}

// TestCompareCoverageRowsMatchFramesetReach checks every row's counts against
// FramesetReach.Cover on that row's own frameset, mated here from the fixture
// with its fork at class sag.
func TestCompareCoverageRowsMatchFramesetReach(t *testing.T) {
	req := fixtureCoverageRequest(t)
	result, err := compare.CompareCoverage(req)
	if err != nil {
		t.Fatal(err)
	}
	rows := slices.Concat(result.Shortlist, result.Dominated)
	if result.RowCount != 14 || len(rows) != 14 {
		t.Fatalf("RowCount = %d with %d rows kept, want 14 and 14", result.RowCount, len(rows))
	}
	if result.FitTotal != req.Neighborhood.FitCount() {
		t.Errorf("FitTotal = %d, want %d", result.FitTotal, req.Neighborhood.FitCount())
	}
	found := map[compare.RowKey]bool{}
	anyPass := false
	for _, frame := range req.Frames {
		for _, size := range frame.Sizes {
			for _, fork := range frame.Forks {
				key := compare.RowKey{FrameID: frame.ID, Size: size.Name, ForkID: fork.ID}
				i := slices.IndexFunc(rows, func(r compare.CoverageRow) bool { return r.Key() == key })
				if i < 0 {
					t.Fatalf("row %v missing", key)
				}
				found[key] = true
				fs := mustFrameset(t, size.Frame, fork.Build, fork.Travel, req.MaxSpacersMm)
				reach, err := compare.NewFramesetReach(fs, req.Cockpit)
				if err != nil {
					t.Fatal(err)
				}
				want, err := reach.Cover(req.Neighborhood, req.Scenarios)
				if err != nil {
					t.Fatal(err)
				}
				row := rows[i]
				if !slices.Equal(row.ScenarioPassed, want.ScenarioPassed) || row.SagPct != fork.EffectiveSeatedSagPct() ||
					!reflect.DeepEqual(row.SaddleMap, want.SaddleMap) || row.Directions != want.Directions {
					t.Errorf("row %v = %v at %v%% sag, FramesetReach says %v at %v%%", key, row.ScenarioPassed, row.SagPct, want.ScenarioPassed, fork.EffectiveSeatedSagPct())
				}
				if row.ScenarioPassed[0] > 0 {
					anyPass = true
				}
			}
		}
	}
	if len(found) != 14 {
		t.Errorf("found %d distinct rows, want 14", len(found))
	}
	if !anyPass {
		t.Fatal("no row passes a nominal fit; the fixture proves little")
	}
}

// TestCompareCoverageInvariants checks the shortlist and dominator
// relationships, the order, and the frame rank ranges on the fixture.
func TestCompareCoverageInvariants(t *testing.T) {
	req := fixtureCoverageRequest(t)
	result, err := compare.CompareCoverage(req)
	if err != nil {
		t.Fatal(err)
	}
	all := slices.Concat(result.Shortlist, result.Dominated)
	if len(result.Shortlist) == 0 || len(result.Dominated) == 0 {
		t.Fatalf("%d shortlist and %d dominated rows; want both", len(result.Shortlist), len(result.Dominated))
	}
	for _, row := range result.Shortlist {
		for _, other := range all {
			if compare.Dominates(other.ScenarioPassed, row.ScenarioPassed) {
				t.Errorf("shortlist row %v is dominated by %v", row.Key(), other.Key())
			}
		}
	}
	for _, row := range result.Dominated {
		var want []compare.RowKey
		for _, leader := range result.Shortlist {
			if compare.Dominates(leader.ScenarioPassed, row.ScenarioPassed) {
				want = append(want, leader.Key())
			}
		}
		if len(want) == 0 || !slices.Equal(row.DominatedBy, want) {
			t.Errorf("row %v DominatedBy = %v, want %v (non-empty)", row.Key(), row.DominatedBy, want)
		}
	}
	for _, list := range [][]compare.CoverageRow{result.Shortlist, result.Dominated} {
		for i := 1; i < len(list); i++ {
			a, b := list[i-1], list[i]
			if a.ScenarioPassed[0] < b.ScenarioPassed[0] ||
				a.ScenarioPassed[0] == b.ScenarioPassed[0] && a.FrameID > b.FrameID {
				t.Errorf("rows %v then %v are out of order", a.Key(), b.Key())
			}
		}
	}
	for _, row := range all {
		if row.MinFrameRank < 1 || row.MinFrameRank > row.MaxFrameRank || row.MaxFrameRank > len(req.Frames) {
			t.Errorf("row %v frame ranks (%d, %d) outside 1 ≤ min ≤ max ≤ %d", row.Key(), row.MinFrameRank, row.MaxFrameRank, len(req.Frames))
		}
	}
}

// TestCompareCoverageWorkersAgree checks that one worker and GOMAXPROCS
// workers give the same result.
func TestCompareCoverageWorkersAgree(t *testing.T) {
	req := fixtureCoverageRequest(t)
	req.Workers = 1
	serial, err := compare.CompareCoverage(req)
	if err != nil {
		t.Fatal(err)
	}
	req.Workers = 0
	parallel, err := compare.CompareCoverage(req)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(serial, parallel) {
		t.Fatal("one worker and GOMAXPROCS workers disagree")
	}
}

func TestCompareCoveragePruningKeepsShortlist(t *testing.T) {
	req := fixtureCoverageRequest(t)
	full, err := compare.CompareCoverage(req)
	if err != nil {
		t.Fatal(err)
	}
	req.TopPerFrame, req.Top = 1, 1
	pruned, err := compare.CompareCoverage(req)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(pruned.Shortlist, full.Shortlist) {
		t.Errorf("pruning changed the shortlist")
	}
	if len(full.Shortlist) >= 1 && len(pruned.Dominated) != 0 {
		t.Errorf("Top 1 kept %d dominated rows beside a %d-row shortlist", len(pruned.Dominated), len(full.Shortlist))
	}
	if pruned.RowCount != full.RowCount {
		t.Errorf("RowCount = %d after pruning, want %d", pruned.RowCount, full.RowCount)
	}
}

func TestCompareCoverageRejects(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*compare.CoverageRequest)
		want   string
	}{
		{"no frames", func(r *compare.CoverageRequest) { r.Frames = nil }, "at least one frame"},
		{"duplicate frame", func(r *compare.CoverageRequest) { r.Frames = append(r.Frames, r.Frames[0]) }, "duplicate frame"},
		{"no sizes", func(r *compare.CoverageRequest) { r.Frames[0].Sizes = nil }, "has no sizes"},
		{"duplicate size", func(r *compare.CoverageRequest) { r.Frames[0].Sizes[1].Name = r.Frames[0].Sizes[0].Name }, "duplicate size"},
		{"duplicate fork", func(r *compare.CoverageRequest) { r.Frames[0].Forks[1].ID = r.Frames[0].Forks[0].ID }, "duplicate fork"},
		{"no fork builder", func(r *compare.CoverageRequest) { r.Frames[0].Forks[0].Build = nil }, "no fork builder"},
		{"unsupported travel", func(r *compare.CoverageRequest) { r.Frames[0].Forks[0].Travel = 37 }, "unsupported travel"},
		{"no seatpost", func(r *compare.CoverageRequest) { r.Cockpit.Seatpost = nil }, "needs a seatpost"},
		{"no handlebar", func(r *compare.CoverageRequest) { r.Cockpit.Handlebar = parts.Handlebar{} }, "needs a handlebar"},
		{"no stems", func(r *compare.CoverageRequest) { r.Cockpit.Stems = nil }, "at least one stem"},
		{"zero spacer step", func(r *compare.CoverageRequest) { r.Cockpit.SpacerStepMm = 0 }, "spacer step"},
		{"negative clamp height", func(r *compare.CoverageRequest) { r.Cockpit.StemClampHeightMm = -1 }, "clamp height"},
		{"no neighborhood", func(r *compare.CoverageRequest) { r.Neighborhood = compare.FitNeighborhood{} }, "needs a fit neighborhood"},
		{"no scenarios", func(r *compare.CoverageRequest) { r.Scenarios = nil }, "at least one target scenario"},
		{"collapsing scenario", func(r *compare.CoverageRequest) {
			r.Scenarios = append(r.Scenarios, dynTarget(-200, 700, -195, 700))
		}, "target scenario 9: BRP to HandGrip distance"},
		{"negative top", func(r *compare.CoverageRequest) { r.Top = -1 }, "top must be 0 or more"},
		{"negative top per frame", func(r *compare.CoverageRequest) { r.TopPerFrame = -1 }, "top per frame must be 0 or more"},
		{"negative workers", func(r *compare.CoverageRequest) { r.Workers = -1 }, "workers must be 0 or more"},
		{"fork that fails to build", func(r *compare.CoverageRequest) {
			r.Frames[1].Forks[2].Build = func(float64) (parts.PhysicalFork, error) { return nil, fmt.Errorf("no such fork") }
		}, `frame "otso-fenrir-stainless" size "L" fork "sid_100-506x44" at`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := fixtureCoverageRequest(t)
			tc.change(&req)
			_, err := compare.CompareCoverage(req)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("CompareCoverage error = %v, want one containing %q", err, tc.want)
			}
		})
	}
}
