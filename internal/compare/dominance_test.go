package compare_test

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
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
		ForkSagPct:   fixtureSags(),
		Wheels:       assembly.WheelSetup{RadiusMm: 372},
		UpperStackMm: 11,
		MaxSpacersMm: 30,
		Cockpit: compare.CockpitSetup{
			Seatpost: fixtureSeatpost(), Saddle: fixtureSaddle(), SaddleTopPitchDeg: 5,

			Stems: fixtureStems(), SpacerStepMm: 1, Handlebar: persuaderBar(),
			GripOval: standardOval(),
		},
		Neighborhood: mustNeighborhood(t, compare.DefaultNeighborhoodSpec(0.5, 5)),
		Scenarios:    scenarios[:9],
	}
}

// TestCompareCoverageRowsMatchFramesetReach checks every row's counts against
// FramesetReach.Cover on that row's own frameset, mated here from the fixture
// with its fork at its set sag.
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
				if row.AnchorOverlap != nil {
					t.Errorf("unanchored row %v carries overlap: %+v", key, row.AnchorOverlap)
				}
				if !slices.Equal(row.ScenarioPassed, want.ScenarioPassed) || row.SagPct != req.ForkSagPct[fork.ID] ||
					!reflect.DeepEqual(row.SaddleMap, want.SaddleMap) || row.Directions != want.Directions {
					t.Errorf("row %v = %v at %v%% sag, FramesetReach says %v at %v%%", key, row.ScenarioPassed, row.SagPct, want.ScenarioPassed, req.ForkSagPct[fork.ID])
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

// nominalPasses asks Passes about each fit directly, bypassing the walk's
// normalization and last-stem shortcut.
func nominalPasses(reach compare.FramesetReach, grid compare.FitNeighborhood, target assembly.FitTarget) []bool {
	bb := bounds.WorldOriginPose(bounds.DynamicWorld, 0).Origin()
	brp, _ := target.BRP()
	grip, _ := target.HandGrip()
	saddleHeading, saddleLength := bb.AngleTo(brp), bb.DistanceTo(brp)
	handHeading, handLength := brp.AngleTo(grip), brp.DistanceTo(grip)
	saddleDistances, handDistances, handAngles := grid.SaddleDistances(), grid.HandDistances(), grid.HandAngles()
	passes := make([]bool, 0, grid.FitCount())
	for _, saddleAngle := range grid.SaddleAngles() {
		for _, saddleDistance := range saddleDistances {
			brp := bb.Add(pose.Along(saddleHeading.Turn(saddleAngle), saddleLength+saddleDistance))
			for _, handDistance := range handDistances {
				for _, handAngle := range handAngles {
					grip := brp.Add(pose.Along(handHeading.Turn(handAngle), handLength+handDistance))
					passes = append(passes, reach.Passes(brp, grip))
				}
			}
		}
	}
	return passes
}

func TestCompareCoverageAnchorOverlap(t *testing.T) {
	req := fixtureCoverageRequest(t)
	req.Anchor = &compare.RowKey{FrameID: "surly-krampus", Size: "L", ForkID: "surly_krampus_483"}
	passes := make(map[compare.RowKey][]bool)
	for _, frame := range req.Frames {
		for _, size := range frame.Sizes {
			for _, fork := range frame.Forks {
				key := compare.RowKey{FrameID: frame.ID, Size: size.Name, ForkID: fork.ID}
				frameset := mustFrameset(t, size.Frame, fork.Build, fork.Travel, req.MaxSpacersMm)
				reach, err := compare.NewFramesetReach(frameset, req.Cockpit)
				if err != nil {
					t.Fatal(err)
				}
				passes[key] = nominalPasses(reach, req.Neighborhood, req.Scenarios[0])
			}
		}
	}
	result, err := compare.CompareCoverage(req)
	if err != nil {
		t.Fatal(err)
	}
	if result.Anchor == nil || result.Anchor.Key() != *req.Anchor {
		t.Fatalf("result.Anchor = %+v, want %v", result.Anchor, *req.Anchor)
	}
	if result.Anchor.MinFrameRank != 0 || result.Anchor.MaxFrameRank != 0 || result.Anchor.DominatedBy != nil {
		t.Errorf("result.Anchor carried row ranking fields: %+v", result.Anchor)
	}
	rows := slices.Concat(result.Shortlist, result.Dominated)
	anchorIndex := slices.IndexFunc(rows, func(row compare.CoverageRow) bool { return row.Key() == *req.Anchor })
	if anchorIndex < 0 || len(rows) != len(passes) {
		t.Fatalf("got anchor at index %d and %d rows, want anchor and %d rows", anchorIndex, len(rows), len(passes))
	}
	anchor := rows[anchorIndex]
	if result.Anchor.SagPct != anchor.SagPct || result.Anchor.Rigid != anchor.Rigid ||
		!slices.Equal(result.Anchor.ScenarioPassed, anchor.ScenarioPassed) ||
		!reflect.DeepEqual(result.Anchor.SaddleMap, anchor.SaddleMap) ||
		result.Anchor.Directions != anchor.Directions ||
		result.Anchor.AnchorOverlap == nil || *result.Anchor.AnchorOverlap != (compare.AnchorOverlap{Shared: anchor.ScenarioPassed[0]}) {
		t.Errorf("result.Anchor does not match covered anchor row")
	}
	var hasAllCategories bool
	for _, row := range rows {
		var want compare.AnchorOverlap
		for index, anchorPass := range passes[*req.Anchor] {
			buildPass := passes[row.Key()][index]
			switch {
			case anchorPass && buildPass:
				want.Shared++
			case anchorPass:
				want.AnchorOnly++
			case buildPass:
				want.BuildOnly++
			}
		}
		if want.Shared > 0 && want.AnchorOnly > 0 && want.BuildOnly > 0 {
			hasAllCategories = true
		}
		got := row.AnchorOverlap
		if got == nil || *got != want {
			t.Errorf("row %v: overlap = %+v, direct fit probes give %+v", row.Key(), got, want)
			continue
		}
		if got.Shared+got.BuildOnly != row.ScenarioPassed[0] || got.Shared+got.AnchorOnly != anchor.ScenarioPassed[0] {
			t.Errorf("row %v: overlap %+v does not account for the build's %d and anchor's %d passing fits", row.Key(), got, row.ScenarioPassed[0], anchor.ScenarioPassed[0])
		}
	}
	if !hasAllCategories {
		t.Fatal("fixture needs a build with shared and exclusive passes on both sides")
	}
}

// TestCompareCoverageExcludedAnchorStaysOutOfRanking checks that when
// ForkFilter excludes the anchor, the anchor still produces Anchor and row
// AnchorOverlap values while staying completely out of Shortlist, Dominated,
// DominatedBy, RowCount, and frame ranks.
func TestCompareCoverageExcludedAnchorStaysOutOfRanking(t *testing.T) {
	baseReq := fixtureCoverageRequest(t)
	unfiltered, err := compare.CompareCoverage(baseReq)
	if err != nil {
		t.Fatal(err)
	}
	var anchorKey compare.RowKey
	var foundDominated bool
	for _, leader := range unfiltered.Shortlist {
		for _, dom := range unfiltered.Dominated {
			if dom.ForkID != leader.ForkID && compare.Dominates(leader.ScenarioPassed, dom.ScenarioPassed) {
				anchorKey = leader.Key()
				foundDominated = true
				break
			}
		}
		if foundDominated {
			break
		}
	}
	if !foundDominated {
		t.Fatal("fixture needs a shortlist row that dominates a row with a different fork")
	}

	filter := func(fork compare.Fork) bool { return fork.ID != anchorKey.ForkID }
	unanchoredReq := baseReq
	unanchoredReq.ForkFilter = filter
	unanchored, err := compare.CompareCoverage(unanchoredReq)
	if err != nil {
		t.Fatal(err)
	}

	anchoredFilteredReq := baseReq
	anchoredFilteredReq.ForkFilter = filter
	anchoredFilteredReq.Anchor = &anchorKey
	anchoredFiltered, err := compare.CompareCoverage(anchoredFilteredReq)
	if err != nil {
		t.Fatal(err)
	}

	anchoredUnfilteredReq := baseReq
	anchoredUnfilteredReq.Anchor = &anchorKey
	anchoredUnfiltered, err := compare.CompareCoverage(anchoredUnfilteredReq)
	if err != nil {
		t.Fatal(err)
	}

	if anchoredFiltered.RowCount != unanchored.RowCount || anchoredFiltered.RowCount >= unfiltered.RowCount {
		t.Fatalf("RowCount = %d, unanchored filtered = %d, unfiltered = %d", anchoredFiltered.RowCount, unanchored.RowCount, unfiltered.RowCount)
	}
	if anchoredFiltered.Anchor == nil || !reflect.DeepEqual(anchoredFiltered.Anchor, anchoredUnfiltered.Anchor) {
		t.Fatalf("excluded anchor = %+v, want unfiltered anchor %+v", anchoredFiltered.Anchor, anchoredUnfiltered.Anchor)
	}
	if anchoredFiltered.Anchor.MinFrameRank != 0 || anchoredFiltered.Anchor.MaxFrameRank != 0 || anchoredFiltered.Anchor.DominatedBy != nil {
		t.Errorf("anchor carries row ranking fields: %+v", anchoredFiltered.Anchor)
	}

	unfilteredOverlap := make(map[compare.RowKey]*compare.AnchorOverlap)
	for _, row := range slices.Concat(anchoredUnfiltered.Shortlist, anchoredUnfiltered.Dominated) {
		unfilteredOverlap[row.Key()] = row.AnchorOverlap
	}
	unanchoredRows := slices.Concat(unanchored.Shortlist, unanchored.Dominated)
	filteredRows := slices.Concat(anchoredFiltered.Shortlist, anchoredFiltered.Dominated)
	if len(filteredRows) != len(unanchoredRows) {
		t.Fatalf("kept %d rows, unanchored filtered kept %d", len(filteredRows), len(unanchoredRows))
	}
	for i, row := range filteredRows {
		if row.Key() == anchorKey {
			t.Errorf("excluded anchor %v appeared in ranked rows", anchorKey)
		}
		if slices.Contains(row.DominatedBy, anchorKey) {
			t.Errorf("row %v DominatedBy includes excluded anchor %v", row.Key(), anchorKey)
		}
		want := unanchoredRows[i]
		if row.Key() != want.Key() || row.MinFrameRank != want.MinFrameRank || row.MaxFrameRank != want.MaxFrameRank ||
			!slices.Equal(row.DominatedBy, want.DominatedBy) || !slices.Equal(row.ScenarioPassed, want.ScenarioPassed) {
			t.Errorf("row %v ranking = (ranks %d..%d, dom %v, passed %v), unanchored = (ranks %d..%d, dom %v, passed %v)",
				row.Key(), row.MinFrameRank, row.MaxFrameRank, row.DominatedBy, row.ScenarioPassed,
				want.MinFrameRank, want.MaxFrameRank, want.DominatedBy, want.ScenarioPassed)
		}
		if !reflect.DeepEqual(row.AnchorOverlap, unfilteredOverlap[row.Key()]) {
			t.Errorf("row %v overlap = %+v, unfiltered = %+v", row.Key(), row.AnchorOverlap, unfilteredOverlap[row.Key()])
		}
	}

	// Filtering out every row still covers and returns the anchor.
	emptyReq := baseReq
	emptyReq.ForkFilter = func(compare.Fork) bool { return false }
	emptyReq.Anchor = &anchorKey
	empty, err := compare.CompareCoverage(emptyReq)
	if err != nil {
		t.Fatal(err)
	}
	if empty.RowCount != 0 || len(empty.Shortlist) != 0 || len(empty.Dominated) != 0 {
		t.Errorf("empty filtered result = (RowCount %d, Shortlist %d, Dominated %d), want all zero", empty.RowCount, len(empty.Shortlist), len(empty.Dominated))
	}
	if !reflect.DeepEqual(empty.Anchor, anchoredUnfiltered.Anchor) {
		t.Errorf("empty filtered anchor = %+v, want %+v", empty.Anchor, anchoredUnfiltered.Anchor)
	}
}

// TestCompareCoverageSelectedAnchorCoveredOnceAndRankedNormally checks that
// when ForkFilter keeps the anchor, CompareCoverage builds and covers the
// anchor once, ranks its row normally, and keeps ranking fields zero on
// result.Anchor.
func TestCompareCoverageSelectedAnchorCoveredOnceAndRankedNormally(t *testing.T) {
	req := fixtureCoverageRequest(t)
	anchorKey := compare.RowKey{FrameID: "surly-krampus", Size: "L", ForkID: "surly_krampus_483"}
	req.Anchor = &anchorKey
	req.ForkFilter = func(fork compare.Fork) bool {
		return fork.ID == anchorKey.ForkID || fork.Travel.IsSuspension()
	}

	var anchorBuilds atomic.Int64
	for fi := range req.Frames {
		if req.Frames[fi].ID != anchorKey.FrameID {
			continue
		}
		for ki := range req.Frames[fi].Forks {
			fork := &req.Frames[fi].Forks[ki]
			if fork.ID != anchorKey.ForkID {
				continue
			}
			origBuild := fork.Build
			fork.Build = func(sagPct float64) (parts.PhysicalFork, error) {
				anchorBuilds.Add(1)
				return origBuild(sagPct)
			}
		}
	}

	// Only size L should match the anchor key; other sizes of surly-krampus
	// also carry surly_krampus_483 and are covered once each.
	expectedAnchorForkBuilds := 0
	for _, frame := range req.Frames {
		if frame.ID == anchorKey.FrameID {
			expectedAnchorForkBuilds = len(frame.Sizes)
		}
	}

	result, err := compare.CompareCoverage(req)
	if err != nil {
		t.Fatal(err)
	}
	if got := int(anchorBuilds.Load()); got != expectedAnchorForkBuilds {
		t.Errorf("anchor fork built %d times across %d sizes, want once per size", got, expectedAnchorForkBuilds)
	}
	if result.Anchor == nil || result.Anchor.Key() != anchorKey {
		t.Fatalf("result.Anchor = %+v, want %v", result.Anchor, anchorKey)
	}
	if result.Anchor.MinFrameRank != 0 || result.Anchor.MaxFrameRank != 0 || result.Anchor.DominatedBy != nil {
		t.Errorf("result.Anchor carries row ranking fields: %+v", result.Anchor)
	}

	rows := slices.Concat(result.Shortlist, result.Dominated)
	var found *compare.CoverageRow
	count := 0
	for i := range rows {
		if rows[i].Key() == anchorKey {
			found = &rows[i]
			count++
		}
	}
	if count != 1 {
		t.Fatalf("anchor appeared %d times in ranked rows, want 1", count)
	}
	if found.MinFrameRank < 1 || found.MaxFrameRank < found.MinFrameRank {
		t.Errorf("selected anchor row frame ranks = (%d, %d), want >= 1", found.MinFrameRank, found.MaxFrameRank)
	}
	if found.SagPct != result.Anchor.SagPct || found.Rigid != result.Anchor.Rigid ||
		!slices.Equal(found.ScenarioPassed, result.Anchor.ScenarioPassed) ||
		!reflect.DeepEqual(found.SaddleMap, result.Anchor.SaddleMap) ||
		found.Directions != result.Anchor.Directions ||
		found.AnchorOverlap == nil || *found.AnchorOverlap != (compare.AnchorOverlap{Shared: result.Anchor.ScenarioPassed[0]}) {
		t.Errorf("selected anchor row does not match result.Anchor coverage")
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
	for _, test := range []struct {
		name   string
		anchor *compare.RowKey
	}{
		{name: "unanchored"},
		{name: "anchored", anchor: &compare.RowKey{FrameID: "surly-krampus", Size: "L", ForkID: "surly_krampus_483"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			req := fixtureCoverageRequest(t)
			req.Anchor = test.anchor
			req.Workers = 1
			serial, err := compare.CompareCoverage(req)
			if err != nil {
				t.Fatal(err)
			}
			req.Workers = 2
			parallel, err := compare.CompareCoverage(req)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(serial, parallel) {
				t.Fatal("one worker and two workers disagree")
			}
		})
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
		{"missing anchor", func(r *compare.CoverageRequest) { r.Anchor = &compare.RowKey{FrameID: "missing"} }, "names no row"},
		{"duplicate frame", func(r *compare.CoverageRequest) { r.Frames = append(r.Frames, r.Frames[0]) }, "duplicate frame"},
		{"no sizes", func(r *compare.CoverageRequest) { r.Frames[0].Sizes = nil }, "has no sizes"},
		{"duplicate size", func(r *compare.CoverageRequest) { r.Frames[0].Sizes[1].Name = r.Frames[0].Sizes[0].Name }, "duplicate size"},
		{"duplicate fork", func(r *compare.CoverageRequest) { r.Frames[0].Forks[1].ID = r.Frames[0].Forks[0].ID }, "duplicate fork"},
		{"no fork builder", func(r *compare.CoverageRequest) { r.Frames[0].Forks[0].Build = nil }, "no fork builder"},
		{"unsupported travel", func(r *compare.CoverageRequest) { r.Frames[0].Forks[0].Travel = 37 }, "unsupported travel"},
		{"no seatpost", func(r *compare.CoverageRequest) { r.Cockpit.Seatpost = nil }, "needs a seatpost"},
		{"no handlebar", func(r *compare.CoverageRequest) { r.Cockpit.Handlebar = parts.Handlebar{} }, "needs a handlebar"},
		{"no grip oval", func(r *compare.CoverageRequest) { r.Cockpit.GripOval = fit.GripOval{} }, "needs a grip oval"},
		{"no stems", func(r *compare.CoverageRequest) { r.Cockpit.Stems = nil }, "at least one stem"},
		{"zero spacer step", func(r *compare.CoverageRequest) { r.Cockpit.SpacerStepMm = 0 }, "spacer step"},
		{"invalid stem", func(r *compare.CoverageRequest) { r.Cockpit.Stems = []fit.StemOption{{ID: "invalid"}} }, "stem 0 is invalid"},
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
