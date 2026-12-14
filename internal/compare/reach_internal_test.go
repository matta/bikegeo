package compare

import (
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/pose"
)

func mustRange(t *testing.T, lo, hi float64) bounds.BoundedRange {
	t.Helper()
	r, err := bounds.NewBoundedRange(lo, hi)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// TestFramesetReachHandWorked covers a frameset reduced to geometry simple
// enough to count by hand:
//   - The saddle reaches the axis-aligned rectangle x ∈ [−15, 5], y ∈ [680,
//     705] mm: insertion moves BRP straight down 0 to 25 mm from (−15, 705),
//     and the rails move it forward 0 to 20 mm.
//   - One stem's hand grip rises straight up from (500, 600) in 1 mm spacer
//     stacks up to 200 mm, so the grip can sit anywhere near x = 500 at the
//     heights the hands are tested at.
//
// The target puts BRP straight above BB at 700 mm and HandGrip 500 mm straight
// ahead of it. The neighborhood samples saddle angles −1°, 0°, +1° and
// distances −10, 0, +10 mm, and hand distances −10, 0, +10 mm at one hand
// angle.
//
// Saddle positions, with BRP = (−r sin α, r cos α):
//   - α = −1° puts x = +12.0 to +12.4, forward of the rectangle: none reach.
//   - r = 710 mm puts y = 709.9 or 710, above it: none reach.
//   - α = 0° and +1° at r = 690 and 700 mm reach: x = 0 or −12.04 to −12.22,
//     y = 689.9 to 700.
//
// Hand grips sit at BRP + (500 + hand distance, 0), so dx, their distance
// ahead of the spacer line, is BRP x + hand distance. With the grip free to
// slide along the vertical line, the fit oval (10 mm semi-minor and 20 mm
// semi-major, the major axis 60° above forward) reaches it while |dx| ≤
// 13.23 mm: in oval coordinates u = (0.866 dx − 0.5 e)/10 and v = (0.5 dx +
// 0.866 e)/20 for a vertical miss e, minimized at e = 0.742 dx, where the
// normalized radius is 0.0756 |dx|. One-millimeter stacks add at most
// 0.5 mm × 0.066 in quadrature, which moves no case below across 1.
//   - At α = 0°: dx = −10, 0, +10 all pass (radius at most 0.76).
//   - At α = +1°: dx = −22.2 fails (1.68), −12.2 passes (0.92), −2.2 passes.
func TestFramesetReachHandWorked(t *testing.T) {
	sheet := assembly.Planar2DoF{
		Origin: bounds.UnsafeDynamicPoint(-15, 705),
		AxisA: assembly.LinearDoF{
			Field: bounds.InputSeatpostInsertion, Heading: bounds.WorldHeading(bounds.DynamicWorld, 270),
			Range: mustRange(t, 100, 125), Probe: 100,
		},
		AxisB: assembly.LinearDoF{
			Field: bounds.InputSaddleRailOffset, Heading: bounds.WorldHeading(bounds.DynamicWorld, 0),
			Range: mustRange(t, -10, 10), Probe: -10,
		},
	}
	spacers, err := fit.NewSpacerLadder(200, 1)
	if err != nil {
		t.Fatal(err)
	}
	reach, err := newFramesetReach(sheet, []pose.Point{bounds.UnsafeDynamicPoint(500, 600)},
		bounds.WorldHeading(bounds.DynamicWorld, 90), spacers, standardOval())
	if err != nil {
		t.Fatal(err)
	}
	n, err := NewFitNeighborhood(NeighborhoodSpec{
		SaddleAngleMinDeg: -1, SaddleAngleMaxDeg: 1, SaddleAngleStepDeg: 1,
		SaddleDistanceMinMm: -10, SaddleDistanceMaxMm: 10, SaddleDistanceStepMm: 10,
		HandDistanceMinMm: -10, HandDistanceMaxMm: 10, HandDistanceStepMm: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	nominal := dynamicTarget(0, 700, 500, 700)
	unreachable := dynamicTarget(0, 800, 500, 800) // every BRP at y ≥ 790: above the rectangle
	coverage, err := reach.Cover(n, []assembly.FitTarget{nominal, unreachable})
	if err != nil {
		t.Fatal(err)
	}

	if got := coverage.ScenarioPassed; len(got) != 2 || got[0] != 3+3+2+2 || got[1] != 0 {
		t.Errorf("ScenarioPassed = %v, want [10 0]", got)
	}

	m := coverage.SaddleMap
	if m.HandTotal != 3 {
		t.Errorf("HandTotal = %d, want 3", m.HandTotal)
	}
	// [angle −1°, 0°, +1°][distance −10, 0, +10 mm]
	wantPassing := [3][3]int{{0, 0, 0}, {3, 3, 0}, {2, 2, 0}}
	wantReachable := [3][3]bool{{false, false, false}, {true, true, false}, {true, true, false}}
	rad := math.Pi / 180
	for i, angle := range []float64{-1, 0, 1} {
		for j, distance := range []float64{-10, 0, 10} {
			c := m.Cells[i][j]
			if c.PassingHands != wantPassing[i][j] || c.SaddleReachable != wantReachable[i][j] {
				t.Errorf("cell (%v°, %v mm) = %d passing, reachable %v; want %d, %v",
					angle, distance, c.PassingHands, c.SaddleReachable, wantPassing[i][j], wantReachable[i][j])
			}
			r := 700 + distance
			if wantX, wantY := -r*math.Sin(angle*rad), r*math.Cos(angle*rad); math.Abs(c.BRP.X()-wantX) > 1e-9 || math.Abs(c.BRP.Y()-wantY) > 1e-9 {
				t.Errorf("cell (%v°, %v mm) BRP = (%v, %v), want (%v, %v)", angle, distance, c.BRP.X(), c.BRP.Y(), wantX, wantY)
			}
		}
	}
	wantCorners := [4][2]float64{{-15, 705}, {-15, 680}, {5, 680}, {5, 705}}
	for i, corner := range m.ReachableRegion {
		if math.Abs(corner.X()-wantCorners[i][0]) > 1e-9 || math.Abs(corner.Y()-wantCorners[i][1]) > 1e-9 {
			t.Errorf("ReachableRegion[%d] = (%v, %v), want %v", i, corner.X(), corner.Y(), wantCorners[i])
		}
	}

	want := DirectionalCoverage{
		NominalCenterPasses: true,
		SaddleRearward:      DirectionCount{Passed: 2 + 2, Total: 9},
		SaddleForward:       DirectionCount{Passed: 0, Total: 9},
		SaddleHigher:        DirectionCount{Passed: 0, Total: 9},
		SaddleLower:         DirectionCount{Passed: 3 + 2, Total: 9},
		HandFarther:         DirectionCount{Passed: 2 + 2, Total: 9},
		HandCloser:          DirectionCount{Passed: 2, Total: 9},
		HandHigher:          DirectionCount{Passed: 0, Total: 0},
		HandLower:           DirectionCount{Passed: 0, Total: 0},
	}
	if coverage.Directions != want {
		t.Errorf("Directions = %+v,\nwant %+v", coverage.Directions, want)
	}
}

func dynamicTarget(brpX, brpY, gripX, gripY float64) assembly.FitTarget {
	brp, grip := bounds.UnsafeDynamicPoint(brpX, brpY), bounds.UnsafeDynamicPoint(gripX, gripY)
	return mustFitTargetInternal(&brp, &grip, assembly.HandsCoupled)
}

// TestFramesetReachHandAngleWorked covers hand angles above and below the
// target with different expected counts, so a swap of higher and lower hands
// fails. One saddle position: BRP (0, 700) mm, inside the same reachable
// rectangle as TestFramesetReachHandWorked. HandGrip targets sit 500 mm from
// BRP at hand angles −4°, −2°, 0°, +2°, +4°, so 500 sin β above BRP: −34.9,
// −17.4, 0, +17.4, +34.9 mm, and 500 (1 − cos β) = 0.30 or 1.22 mm behind
// x = 500.
//
// One stem's grip rises straight up along x = 500 from 40 mm below BRP's
// height to 5 mm above it (0 to 45 mm of spacers). Hands within that span
// lie 0.3 or 1.2 mm from the line, well inside the 10 mm semi-minor axis, so
// −4°, −2° and 0° pass. Above the top stack the miss is d = (dx, dy) from it,
// with the oval's minor direction (0.866, −0.5) over 10 mm and major
// direction (0.5, 0.866) over 20 mm:
//   - +2°: d = (−0.30, 12.45); normalized (−0.649, 0.532), radius 0.84: passes.
//   - +4°: d = (−1.22, 29.88); normalized (−1.600, 1.263), radius 2.04: fails.
func TestFramesetReachHandAngleWorked(t *testing.T) {
	sheet := assembly.Planar2DoF{
		Origin: bounds.UnsafeDynamicPoint(-15, 705),
		AxisA: assembly.LinearDoF{
			Field: bounds.InputSeatpostInsertion, Heading: bounds.WorldHeading(bounds.DynamicWorld, 270),
			Range: mustRange(t, 100, 125), Probe: 100,
		},
		AxisB: assembly.LinearDoF{
			Field: bounds.InputSaddleRailOffset, Heading: bounds.WorldHeading(bounds.DynamicWorld, 0),
			Range: mustRange(t, -10, 10), Probe: -10,
		},
	}
	spacers, err := fit.NewSpacerLadder(45, 1)
	if err != nil {
		t.Fatal(err)
	}
	reach, err := newFramesetReach(sheet, []pose.Point{bounds.UnsafeDynamicPoint(500, 660)},
		bounds.WorldHeading(bounds.DynamicWorld, 90), spacers, standardOval())
	if err != nil {
		t.Fatal(err)
	}
	n, err := NewFitNeighborhood(NeighborhoodSpec{HandAngleMinDeg: -4, HandAngleMaxDeg: 4, HandAngleStepDeg: 2})
	if err != nil {
		t.Fatal(err)
	}
	coverage, err := reach.Cover(n, []assembly.FitTarget{dynamicTarget(0, 700, 500, 700)})
	if err != nil {
		t.Fatal(err)
	}
	if got := coverage.ScenarioPassed[0]; got != 4 {
		t.Errorf("ScenarioPassed = %d, want 4 of 5", got)
	}
	want := DirectionalCoverage{
		NominalCenterPasses: true,
		HandHigher:          DirectionCount{Passed: 1, Total: 2},
		HandLower:           DirectionCount{Passed: 2, Total: 2},
	}
	if coverage.Directions != want {
		t.Errorf("Directions = %+v,\nwant %+v", coverage.Directions, want)
	}
}

// mustFitTargetInternal builds a FitTarget through NewFitTarget, panicking when the
// combination is rejected, since tests pass only valid combinations.
func mustFitTargetInternal(brp, grip *pose.Point, mode assembly.HandsMode) assembly.FitTarget {
	target, err := assembly.NewFitTarget(brp, grip, mode)
	if err != nil {
		panic(err)
	}
	return target
}
