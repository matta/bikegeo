// Fit coverage of one frameset across target scenarios, with a saddle map and
// a directional breakdown for the nominal scenario.

package compare

import (
	"fmt"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/pose"
)

// FramesetCoverage is how much of a fit neighborhood one frameset covers.
type FramesetCoverage struct {
	// ScenarioPassed counts the passing fits in each scenario, in the order
	// the scenarios were given. Every scenario samples the same number of fits.
	ScenarioPassed []int
	// SaddleMap and Directions describe the nominal scenario, the first one.
	SaddleMap  SaddleMap
	Directions DirectionalCoverage
}

// SaddleMap shows, for each sampled saddle position of the nominal scenario,
// whether the saddle reaches it and how many hand offsets then pass.
type SaddleMap struct {
	AngleOffsetsDeg   []pose.Deg     // ascending
	DistanceOffsetsMm []float64      // ascending
	HandTotal         int            // hand offsets sampled at each saddle position
	Cells             [][]SaddleCell // indexed [angle][distance]
	// ReachableRegion is the parallelogram of BRP positions the seatpost
	// insertion and rail offset reach, as its four corners in order around it,
	// in DynamicWorld.
	ReachableRegion [4]pose.Point
}

// SaddleCell is one sampled saddle position.
type SaddleCell struct {
	BRP             pose.Point // in DynamicWorld
	SaddleReachable bool
	PassingHands    int // hand offsets that pass with the saddle here; 0 when unreachable
}

// DirectionCount counts the fits in one direction from the target, and how
// many of them pass.
type DirectionCount struct {
	Passed, Total int
}

// DirectionalCoverage breaks the nominal scenario's fits down by which way each
// offset moves from the target, so a reader can see where a frameset runs out
// of adjustment. A fit counts in a direction when that offset is nonzero in
// that direction, whatever its other offsets.
type DirectionalCoverage struct {
	// NominalCenterPasses reports whether the target fit itself passes.
	NominalCenterPasses bool
	// Saddle angle above 0 (rearward) and below 0 (forward).
	SaddleRearward, SaddleForward DirectionCount
	// Saddle distance from BB above 0 (higher) and below 0 (lower).
	SaddleHigher, SaddleLower DirectionCount
	// Hand distance from BRP above 0 (farther) and below 0 (closer).
	HandFarther, HandCloser DirectionCount
	// Hand angle above 0 (higher) and below 0 (lower).
	HandHigher, HandLower DirectionCount
}

// Cover counts the passing fits of neighborhood around each scenario and maps
// the nominal scenario, scenarios[0]. Each scenario needs both landmarks in
// DynamicWorld, far enough from BB and from each other that the smallest
// distance offsets leave both distances positive.
func (r FramesetReach) Cover(neighborhood FitNeighborhood, scenarios []assembly.FitTarget) (FramesetCoverage, error) {
	r.requireValid()
	centers, err := coverageCenters(neighborhood, scenarios)
	if err != nil {
		return FramesetCoverage{}, err
	}
	return r.coverCenters(neighborhood, centers, nil), nil
}

func coverageCenters(neighborhood FitNeighborhood, scenarios []assembly.FitTarget) ([]polarCenter, error) {
	if !neighborhood.Valid() {
		return nil, fmt.Errorf("fit coverage needs a fit neighborhood")
	}
	if len(scenarios) == 0 {
		return nil, fmt.Errorf("fit coverage needs at least one target scenario")
	}
	centers := make([]polarCenter, len(scenarios))
	for i, scenario := range scenarios {
		center, err := newPolarCenter(scenario, neighborhood)
		if err != nil {
			return nil, fmt.Errorf("target scenario %d: %w", i, err)
		}
		centers[i] = center
	}
	return centers, nil
}

// coverCenters records individual passes only when the caller needs nominal overlap.
func (r FramesetReach) coverCenters(neighborhood FitNeighborhood, centers []polarCenter, nominalPasses fitPassSet) FramesetCoverage {
	passed := make([]int, len(centers))
	var nominal scenarioWalk
	for i, center := range centers {
		if i == 0 {
			nominal = r.walk(neighborhood, center, nominalPasses)
			passed[i] = nominal.passed()
			continue
		}
		passed[i] = r.walk(neighborhood, center, nil).passed()
	}
	saddleMap, directions := r.describe(neighborhood, nominal)
	return FramesetCoverage{ScenarioPassed: passed, SaddleMap: saddleMap, Directions: directions}
}

// fitPassSet records one bit per sampled fit so rows can be compared by the
// positions they reach. The fit index runs by saddle position, then hand
// offset, independent of the frameset's reach.
type fitPassSet []uint64

func newFitPassSet(fitCount int) fitPassSet {
	return make(fitPassSet, 1+(fitCount-1)/64)
}

// scenarioWalk tallies the passing fits of one scenario.
type scenarioWalk struct {
	brps []pose.Point // by saddle position: angle-major, then distance
	// reachable and cellPassed are by saddle position; handPassed counts, for
	// each hand offset (distance-major, then angle), the saddle positions at
	// which it passes.
	reachable  []bool
	cellPassed []int
	handPassed []int
	// centerPassed reports whether the all-zero offset fit passes.
	centerPassed bool
}

func (w scenarioWalk) passed() int {
	total := 0
	for _, n := range w.cellPassed {
		total += n
	}
	return total
}

// walk tests every fit of neighborhood around center. Normalized oval
// coordinates are linear, so each hand grip's coordinates are its BRP's plus
// its hand offset's, and each hand offset is normalized once per scenario.
// Neighboring fits are usually reached by the same stem, so each test tries
// the stem that reached the last passing fit first.
func (r FramesetReach) walk(n FitNeighborhood, center polarCenter, passes fitPassSet) scenarioWalk {
	handOffsets := make([]normalPoint, 0, n.HandCount())
	for _, distance := range n.handDistances {
		for _, angle := range n.handAngles {
			handOffsets = append(handOffsets, r.oval.normalize(center.handOffset(distance, angle)))
		}
	}
	zeroHand := indexOfZero(n.handDistances)*len(n.handAngles) + indexOfZero(n.handAngles)
	zeroSaddle := indexOfZero(n.saddleAngles)*len(n.saddleDistances) + indexOfZero(n.saddleDistances)

	w := scenarioWalk{
		brps:       make([]pose.Point, 0, n.SaddleCount()),
		reachable:  make([]bool, 0, n.SaddleCount()),
		cellPassed: make([]int, 0, n.SaddleCount()),
		handPassed: make([]int, len(handOffsets)),
	}
	lastStem := 0
	for _, angle := range n.saddleAngles {
		for _, distance := range n.saddleDistances {
			saddleIndex := len(w.brps)
			brp := center.brp(angle, distance)
			reachable := r.SaddleReachable(brp)
			passing := 0
			if reachable {
				base := r.oval.normalize(brp.Sub(r.bb))
				for j, hand := range handOffsets {
					if stem := r.reachingStem(normalPoint{base.minor + hand.minor, base.major + hand.major}, lastStem); stem >= 0 {
						lastStem = stem
						passing++
						w.handPassed[j]++
						if passes != nil {
							fitIndex := saddleIndex*len(handOffsets) + j
							passes[fitIndex/64] |= uint64(1) << (fitIndex % 64)
						}
						if saddleIndex == zeroSaddle && j == zeroHand {
							w.centerPassed = true
						}
					}
				}
			}
			w.brps = append(w.brps, brp)
			w.reachable = append(w.reachable, reachable)
			w.cellPassed = append(w.cellPassed, passing)
		}
	}
	return w
}

func indexOfZero[T ~float64](values []T) int {
	for i, v := range values {
		if v == 0 {
			return i
		}
	}
	panic("compare: fit neighborhood axis without 0")
}

// describe turns the nominal scenario's walk into its saddle map and
// directional breakdown.
func (r FramesetReach) describe(n FitNeighborhood, w scenarioWalk) (SaddleMap, DirectionalCoverage) {
	handTotal := n.HandCount()
	m := SaddleMap{
		AngleOffsetsDeg:   n.SaddleAngles(),
		DistanceOffsetsMm: n.SaddleDistances(),
		HandTotal:         handTotal,
		Cells:             make([][]SaddleCell, len(n.saddleAngles)),
		ReachableRegion:   r.brpRegion(),
	}
	d := DirectionalCoverage{NominalCenterPasses: w.centerPassed}
	tally := func(c *DirectionCount, passed, total int) {
		c.Passed += passed
		c.Total += total
	}
	cell := 0
	for i, angle := range n.saddleAngles {
		m.Cells[i] = make([]SaddleCell, len(n.saddleDistances))
		for j, distance := range n.saddleDistances {
			passed := w.cellPassed[cell]
			m.Cells[i][j] = SaddleCell{BRP: w.brps[cell], SaddleReachable: w.reachable[cell], PassingHands: passed}
			switch {
			case angle > 0:
				tally(&d.SaddleRearward, passed, handTotal)
			case angle < 0:
				tally(&d.SaddleForward, passed, handTotal)
			}
			switch {
			case distance > 0:
				tally(&d.SaddleHigher, passed, handTotal)
			case distance < 0:
				tally(&d.SaddleLower, passed, handTotal)
			}
			cell++
		}
	}
	saddleTotal := n.SaddleCount()
	hand := 0
	for _, distance := range n.handDistances {
		for _, angle := range n.handAngles {
			passed := w.handPassed[hand]
			switch {
			case distance > 0:
				tally(&d.HandFarther, passed, saddleTotal)
			case distance < 0:
				tally(&d.HandCloser, passed, saddleTotal)
			}
			switch {
			case angle > 0:
				tally(&d.HandHigher, passed, saddleTotal)
			case angle < 0:
				tally(&d.HandLower, passed, saddleTotal)
			}
			hand++
		}
	}
	return m, d
}
