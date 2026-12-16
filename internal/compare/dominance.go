// Fit coverage across frames: every (frame, size, fork) row's coverage in
// every target scenario, and the rows no other row beats in every scenario.
//
// A row's coverage is a count of passing fits per scenario. One row beats
// another only when it covers at least as many fits in every scenario and
// more in at least one (statewise dominance), so the comparison needs no
// weights: a row that wins some scenarios and loses others stays on the
// shortlist next to its rival, and the reader weighs the tradeoff.

package compare

import (
	"cmp"
	"fmt"
	"math/bits"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// CoverageRequest is one fit coverage comparison across frames.
type CoverageRequest struct {
	Frames []Frame
	// ForkSagPct is the seated sag of each suspension fork, by Fork.ID. Every
	// suspension fork covered needs an entry; other entries are unused.
	ForkSagPct   map[string]float64
	Wheels       assembly.WheelSetup
	UpperStackMm float64
	MaxSpacersMm float64
	Cockpit      CockpitSetup
	Neighborhood FitNeighborhood
	// Scenarios are the target fits to cover around; Scenarios[0] is the
	// nominal target, which orders rows and is mapped for each kept row.
	Scenarios []assembly.FitTarget
	// BRPAngleDeltas are nominal saddle landmarks at the target's BRP height.
	BRPAngleDeltas []pose.Deg
	// Anchor optionally names an offered (frame, size, fork) build as a
	// nominal overlap reference. It is covered once and reported in
	// CoverageResult.Anchor, and never adds or removes a row or joins
	// dominance or frame ranks when ForkFilter excludes it.
	Anchor *RowKey
	// ForkFilter optionally selects which offered forks appear as ranked rows.
	// When Anchor is excluded by ForkFilter, it is still covered for
	// CoverageResult.Anchor and AnchorOverlap, while Shortlist, Dominated,
	// RowCount, dominance, and frame ranks see only filtered rows.
	ForkFilter func(Fork) bool
	// TopPerFrame caps the kept rows of each frame, counting its shortlist
	// rows first; shortlist rows are always kept. 0 keeps all.
	TopPerFrame int
	// Top caps the kept rows overall, counting the shortlist first; shortlist
	// rows are always kept. 0 keeps all.
	Top int
	// Workers is how many rows are covered at once; 0 uses GOMAXPROCS.
	Workers int
}

// RowKey names one (frame, size, fork) row.
type RowKey struct {
	FrameID, Size, ForkID string
}

// AnchorOverlap counts the nominal fits only the anchor reaches, only this
// build reaches, and both reach.
type AnchorOverlap struct {
	AnchorOnly, BuildOnly, Shared int
}

// CoverageRow is one distinct (frame, size, fork), with its dynamic geometry
// at seated sag and its fit coverage.
type CoverageRow struct {
	LowerCup     parts.LowerCupSetup
	FrameID      string
	Size         string
	ForkID       string
	Travel       parts.ForkTravel
	SagPct       float64
	Rigid        bool
	A2cMm        float64
	OffsetMm     float64
	TrailMm      float64
	BbDropMm     float64
	RearCenterMm float64
	WheelbaseMm  float64
	// ScenarioPassed counts the passing fits in each scenario, in request order.
	ScenarioPassed []int
	// AnchorOverlap is nil when the request has no anchor.
	AnchorOverlap *AnchorOverlap
	// MinFrameRank and MaxFrameRank are the best and worst competition rank
	// this row would take against every other frame's best row across the
	// scenarios: 1 plus the number of other frames whose best row covers
	// strictly more fits in that scenario.
	MinFrameRank, MaxFrameRank int
	// DominatedBy lists the shortlist rows that dominate this row, in shortlist
	// order; nil for a shortlist row.
	DominatedBy []RowKey
	// SaddleMap, Directions, BRPReach, and Landmarks describe the nominal scenario.
	SaddleMap  SaddleMap
	Directions DirectionalCoverage
	BRPReach   BRPReach
	Landmarks  []BRPLandmark

	sizeIndex int // position of Size in Frame.Sizes for deterministic tie-breaking
	forkIndex int // position of ForkID in Frame.Forks for deterministic tie-breaking
}

// Key returns the row's frame, size, and fork.
func (r CoverageRow) Key() RowKey {
	return RowKey{FrameID: r.FrameID, Size: r.Size, ForkID: r.ForkID}
}

// CoverageResult is the result of CompareCoverage. Shortlist and Dominated
// are each ordered by nominal coverage, most first, then by frame ID and
// declared size and fork order. When the request names an Anchor, Anchor
// carries that build's coverage (with all-shared AnchorOverlap and zero
// frame ranks and DominatedBy) whether or not ForkFilter kept it as a row.
type CoverageResult struct {
	FitTotal  int           // fits sampled in each scenario
	Anchor    *CoverageRow  // covered anchor reference when requested; nil otherwise
	Shortlist []CoverageRow // filtered rows no other filtered row dominates; never pruned
	Dominated []CoverageRow // filtered dominated rows kept after pruning
	RowCount  int           // distinct filtered rows covered before pruning
}

// RowsByCoverage returns the shortlist and the kept dominated rows as one list
// in the order each of them has: nominal coverage, most first, then frame ID
// and declared size and fork order.
func (r CoverageResult) RowsByCoverage() []CoverageRow {
	rows := slices.Concat(r.Shortlist, r.Dominated)
	slices.SortFunc(rows, compareCoverageRows)
	return rows
}

// Dominates reports whether coverage a dominates coverage b: a covers at least
// as many fits as b in every scenario and more in at least one. It panics when
// a and b count different numbers of scenarios.
func Dominates(a, b []int) bool {
	if len(a) != len(b) {
		panic(fmt.Sprintf("compare: Dominates over %d and %d scenarios", len(a), len(b)))
	}
	strictly := false
	for s := range a {
		if a[s] < b[s] {
			return false
		}
		if a[s] > b[s] {
			strictly = true
		}
	}
	return strictly
}

// CompareCoverage covers the anchor (when requested, once) and every size of
// every frame with each fork ForkFilter keeps, each fork at its seated sag,
// then computes frame ranks, splits the filtered rows into Shortlist and
// Dominated, and prunes Dominated.
func CompareCoverage(req CoverageRequest) (CoverageResult, error) {
	centers, err := req.validate()
	if err != nil {
		return CoverageResult{}, err
	}
	expanded := expandRows(req.Frames, req.ForkSagPct)
	fitTotal := req.Neighborhood.FitCount()
	isAnchor := func(item expandedRow) bool {
		return req.Anchor != nil && *req.Anchor == (RowKey{
			FrameID: item.frameID, Size: item.size.Name, ForkID: item.fork.ID,
		})
	}
	var anchor *CoverageRow
	var anchorPasses fitPassSet
	if req.Anchor != nil {
		anchorIndex := slices.IndexFunc(expanded, isAnchor)
		if anchorIndex < 0 {
			return CoverageResult{}, fmt.Errorf("coverage anchor frame %q size %q fork %q names no row", req.Anchor.FrameID, req.Anchor.Size, req.Anchor.ForkID)
		}
		// Workers share this set read-only once the anchor has been covered.
		anchorPasses = newFitPassSet(fitTotal)
		covered, err := coverExpandedRow(req, expanded[anchorIndex], centers, anchorPasses)
		if err != nil {
			return CoverageResult{}, err
		}
		covered.AnchorOverlap = &AnchorOverlap{Shared: covered.ScenarioPassed[0]}
		anchor = &covered
	}
	if req.ForkFilter != nil {
		expanded = slices.DeleteFunc(expanded, func(item expandedRow) bool {
			return !req.ForkFilter(item.fork)
		})
	}
	rows := make([]CoverageRow, len(expanded))
	err = forEachRow(len(expanded), req.Workers, func(i int) error {
		if isAnchor(expanded[i]) {
			rows[i] = *anchor
			return nil
		}
		var passes fitPassSet
		if anchorPasses != nil {
			passes = newFitPassSet(fitTotal)
		}
		row, err := coverExpandedRow(req, expanded[i], centers, passes)
		if err != nil {
			return err
		}
		if anchorPasses != nil {
			shared := 0
			for word, anchorWord := range anchorPasses {
				shared += bits.OnesCount64(anchorWord & passes[word])
			}
			row.AnchorOverlap = &AnchorOverlap{
				AnchorOnly: anchor.ScenarioPassed[0] - shared,
				BuildOnly:  row.ScenarioPassed[0] - shared,
				Shared:     shared,
			}
		}
		rows[i] = row
		return nil
	})
	if err != nil {
		return CoverageResult{}, err
	}
	result := rankCoverage(rows, req.TopPerFrame, req.Top)
	result.FitTotal = fitTotal
	result.Anchor = anchor
	return result, nil
}

func (r CoverageRequest) validate() ([]polarCenter, error) {
	if err := validateFrames(r.Frames); err != nil {
		return nil, err
	}
	if err := r.Cockpit.validate(); err != nil {
		return nil, err
	}
	centers, err := coverageCenters(r.Neighborhood, r.Scenarios)
	if err != nil {
		return nil, err
	}
	for _, delta := range r.BRPAngleDeltas {
		if !isFinite(float64(delta)) {
			return nil, fmt.Errorf("BRP angle delta must be finite, got %v", delta)
		}
	}
	if r.Workers < 0 {
		return nil, fmt.Errorf("workers must be 0 or more, got %d", r.Workers)
	}
	return centers, validatePruning(r.TopPerFrame, r.Top)
}

func validatePruning(topPerFrame, top int) error {
	if topPerFrame < 0 {
		return fmt.Errorf("top per frame must be 0 or more, got %d", topPerFrame)
	}
	if top < 0 {
		return fmt.Errorf("top must be 0 or more, got %d", top)
	}
	return nil
}

func coverExpandedRow(req CoverageRequest, item expandedRow, centers []polarCenter, nominalPasses fitPassSet) (CoverageRow, error) {
	fs, err := item.mate(req.Wheels, req.UpperStackMm, req.MaxSpacersMm)
	if err != nil {
		return CoverageRow{}, err
	}
	reach, err := NewFramesetReach(fs, req.Cockpit)
	if err != nil {
		return CoverageRow{}, item.wrap(err)
	}
	brpReach, landmarks, err := reach.describeBRPReach(centers[0], req.Neighborhood, req.BRPAngleDeltas)
	if err != nil {
		return CoverageRow{}, item.wrap(err)
	}
	coverage := reach.coverCenters(req.Neighborhood, centers, nominalPasses)
	placed := fs.Place(bounds.Dynamic)
	travel := fs.ForkTravel()
	return CoverageRow{
		LowerCup:       fs.LowerCup(),
		FrameID:        item.frameID,
		Size:           item.size.Name,
		ForkID:         item.fork.ID,
		Travel:         travel,
		SagPct:         fs.ForkSagPct(),
		Rigid:          !travel.IsSuspension(),
		A2cMm:          placed.EffectiveA2cMm,
		OffsetMm:       placed.ForkRakeMm,
		TrailMm:        placed.TrailMm(),
		BbDropMm:       placed.LeveledBbDropMm(),
		RearCenterMm:   placed.RearCenterMm(),
		WheelbaseMm:    placed.WheelbaseMm(),
		ScenarioPassed: coverage.ScenarioPassed,
		SaddleMap:      coverage.SaddleMap,
		Directions:     coverage.Directions,
		BRPReach:       brpReach,
		Landmarks:      landmarks,
		sizeIndex:      item.sizeIndex,
		forkIndex:      item.forkIndex,
	}, nil
}

// forEachRow calls cover for each index below count on up to workers
// goroutines (GOMAXPROCS when workers is 0), and returns the error of the
// lowest failing index it reached. Each call writes only its own index's
// result, so the results do not depend on the number of workers.
func forEachRow(count, workers int, cover func(i int) error) error {
	if workers == 0 {
		workers = runtime.GOMAXPROCS(0)
	}
	workers = min(workers, count)
	errs := make([]error, count)
	var next atomic.Int64
	var failed atomic.Bool
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for !failed.Load() {
				i := int(next.Add(1) - 1)
				if i >= count {
					return
				}
				if err := cover(i); err != nil {
					errs[i] = err
					failed.Store(true)
					return
				}
			}
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// rankCoverage sets each row's frame rank range and dominators, splits the
// rows into the shortlist and the dominated rows, orders both, and prunes the
// dominated rows.
func rankCoverage(rows []CoverageRow, topPerFrame, top int) CoverageResult {
	setFrameRanks(rows)

	var shortlist, dominated []CoverageRow
	for i, row := range rows {
		isDominated := false
		for j, other := range rows {
			if i != j && Dominates(other.ScenarioPassed, row.ScenarioPassed) {
				isDominated = true
				break
			}
		}
		if isDominated {
			dominated = append(dominated, row)
		} else {
			shortlist = append(shortlist, row)
		}
	}
	slices.SortFunc(shortlist, compareCoverageRows)
	slices.SortFunc(dominated, compareCoverageRows)

	// Strict dominance is a finite partial order, so every dominated row has
	// a dominator that nothing dominates: one on the shortlist.
	for i := range dominated {
		for _, leader := range shortlist {
			if Dominates(leader.ScenarioPassed, dominated[i].ScenarioPassed) {
				dominated[i].DominatedBy = append(dominated[i].DominatedBy, leader.Key())
			}
		}
	}

	perFrame := make(map[string]int)
	for _, row := range shortlist {
		perFrame[row.FrameID]++
	}
	kept := make([]CoverageRow, 0, len(dominated))
	for _, row := range dominated {
		if top > 0 && len(shortlist)+len(kept) >= top {
			break
		}
		if topPerFrame > 0 && perFrame[row.FrameID] >= topPerFrame {
			continue
		}
		kept = append(kept, row)
		perFrame[row.FrameID]++
	}
	return CoverageResult{Shortlist: shortlist, Dominated: kept, RowCount: len(rows)}
}

// setFrameRanks sets each row's MinFrameRank and MaxFrameRank against the
// best row of every other frame in each scenario.
func setFrameRanks(rows []CoverageRow) {
	if len(rows) == 0 {
		return
	}
	best := make(map[string][]int)
	var frameIDs []string
	for _, row := range rows {
		frameBest, ok := best[row.FrameID]
		if !ok {
			frameBest = slices.Clone(row.ScenarioPassed)
			best[row.FrameID] = frameBest
			frameIDs = append(frameIDs, row.FrameID)
			continue
		}
		for s, passed := range row.ScenarioPassed {
			frameBest[s] = max(frameBest[s], passed)
		}
	}
	for i := range rows {
		row := &rows[i]
		row.MinFrameRank, row.MaxFrameRank = 0, 0
		for s, passed := range row.ScenarioPassed {
			rank := 1
			for _, id := range frameIDs {
				if id != row.FrameID && best[id][s] > passed {
					rank++
				}
			}
			if s == 0 {
				row.MinFrameRank, row.MaxFrameRank = rank, rank
				continue
			}
			row.MinFrameRank = min(row.MinFrameRank, rank)
			row.MaxFrameRank = max(row.MaxFrameRank, rank)
		}
	}
}

// compareCoverageRows orders rows by nominal coverage, most first, then by
// frame ID and declared size and fork order. Each fork has one row at its
// requested sag, so sag needs no tie-break.
func compareCoverageRows(a, b CoverageRow) int {
	return cmp.Or(
		cmp.Compare(b.ScenarioPassed[0], a.ScenarioPassed[0]),
		cmp.Compare(a.FrameID, b.FrameID),
		cmp.Compare(a.sizeIndex, b.sizeIndex),
		cmp.Compare(a.forkIndex, b.forkIndex),
	)
}
