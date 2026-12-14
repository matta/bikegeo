package compare

import (
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/pose"
)

func TestBRPCircleSyntheticRegions(t *testing.T) {
	bb := bounds.WorldOriginPose(bounds.DynamicWorld, 0).Origin()
	forward := bounds.WorldHeading(bounds.DynamicWorld, 0)
	wrapHalfWidth := pose.Deg(math.Atan2(3, 4) * 180 / math.Pi)
	cornerDelta := pose.Deg(math.Atan2(4, 3) * 180 / math.Pi)
	for _, test := range []struct {
		name           string
		left, right    float64
		bottom, top    float64
		wantRange      BRPAngleRange
		wantHeightMiss float64
		wantError      bool
	}{
		// Radius 5 gives a 3-4-5 triangle at x = -4. The arc to the
		// left of that line wraps around the signed-angle boundary.
		{"around the signed-angle boundary", -6, -4, -4, 4, BRPAngleRange{-180 - wrapHalfWidth, -180 + wrapHalfWidth}, 0, false},
		{"whole circle", -6, 6, -6, 6, BRPAngleRange{-180, 180}, 0, false},
		{"two intervals", -1, 1, -6, 6, BRPAngleRange{}, 0, true},
		{"two isolated vertices", 0, 4, -3, 3, BRPAngleRange{}, 0, true},
		{"tangent to edge", 5, 7, -2, 2, BRPAngleRange{0, 0}, 0, false},
		{"tangent to corner", 3, 4, 4, 7, BRPAngleRange{cornerDelta, cornerDelta}, 0, false},
		{"zero width", 2, 7, 0, 0, BRPAngleRange{0, 0}, 0, false},
		// The farthest corner is (3, 2), and the nearest point of the
		// exterior rectangle is the edge midpoint (7, 0).
		{"inside circle", 2, 3, 0, 2, BRPAngleRange{}, 5 - math.Sqrt(13), false},
		{"outside circle", 7, 8, -1, 1, BRPAngleRange{}, -2, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			corners := [4]pose.Point{
				bounds.UnsafeDynamicPoint(test.left, test.bottom), bounds.UnsafeDynamicPoint(test.right, test.bottom),
				bounds.UnsafeDynamicPoint(test.right, test.top), bounds.UnsafeDynamicPoint(test.left, test.top),
			}
			got, err := intersectBRPCircle(bb, 5, forward, corners)
			if test.wantError {
				if err == nil {
					t.Fatalf("intersection = %+v, want a multiple-interval error", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if test.wantHeightMiss != 0 {
				if got.InRange || math.Abs(got.HeightMissMm-test.wantHeightMiss) > 1e-10 {
					t.Errorf("intersection = %+v, want height miss %v mm", got, test.wantHeightMiss)
				}
				return
			}
			if !got.InRange || math.Abs(float64(got.FrontDelta-test.wantRange.FrontDelta)) > 1e-9 ||
				math.Abs(float64(got.RearDelta-test.wantRange.RearDelta)) > 1e-9 {
				t.Errorf("intersection = %+v, want angle range %+v", got, test.wantRange)
			}
		})
	}
}

func TestBRPCircleRotatedTangency(t *testing.T) {
	bb := bounds.WorldOriginPose(bounds.DynamicWorld, 0).Origin()
	for _, tc := range []struct {
		name                 string
		acrossMin, acrossMax float64
	}{
		// Near edge perpendicular to the radius and 5 mm from BB: touches at
		// the edge midpoint, or at a corner whose edge is tangent to the circle.
		{"edge midpoint", -2, 2},
		{"tangent vertex", 0, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for degrees := range 360 {
				heading := bounds.WorldHeading(bounds.DynamicWorld, pose.Deg(degrees))
				point := func(along, across float64) pose.Point {
					return bb.Add(pose.Along(heading, along)).Add(pose.Along(heading.Turn(90), across))
				}
				corners := [4]pose.Point{
					point(5, tc.acrossMin), point(7, tc.acrossMin),
					point(7, tc.acrossMax), point(5, tc.acrossMax),
				}
				reach, err := intersectBRPCircle(bb, 5, heading, corners)
				if err != nil || !reach.InRange || math.Abs(float64(reach.FrontDelta)) > 1e-9 || math.Abs(float64(reach.RearDelta)) > 1e-9 {
					t.Fatalf("at %d°: reach = %+v, error = %v, want tangency at delta 0°", degrees, reach, err)
				}
			}
		})
	}
}

func TestBRPCircleWrappedLandmark(t *testing.T) {
	// Region centered opposite the target so its range wraps across ±180°.
	sheet := assembly.Planar2DoF{
		Origin: bounds.UnsafeDynamicPoint(-600, -400),
		AxisA: assembly.LinearDoF{
			Field: bounds.InputSeatpostInsertion, Heading: bounds.WorldHeading(bounds.DynamicWorld, 0),
			Range: mustRange(t, 0, 200),
		},
		AxisB: assembly.LinearDoF{
			Field: bounds.InputSaddleRailOffset, Heading: bounds.WorldHeading(bounds.DynamicWorld, 90),
			Range: mustRange(t, 0, 800),
		},
	}
	spacers, err := fit.NewSpacerLadder(0, 5)
	if err != nil {
		t.Fatal(err)
	}
	reach, err := newFramesetReach(sheet, []pose.Point{bounds.UnsafeDynamicPoint(0, 0)}, bounds.WorldHeading(bounds.DynamicWorld, 0), spacers, standardOval())
	if err != nil {
		t.Fatal(err)
	}
	neighborhood, err := NewFitNeighborhood(DefaultNeighborhoodSpec(0.1, 1))
	if err != nil {
		t.Fatal(err)
	}
	// Radius 500 mm along +X (0°). Region x ∈ [-600, -400], y ∈ [-400, 400]
	// meets the circle on [-180° - atan2(3,4), -180° + atan2(3,4)].
	target := dynamicTarget(500, 0, 1000, 0)
	center, err := newPolarCenter(target, neighborhood)
	if err != nil {
		t.Fatal(err)
	}
	// +170° is equivalent to -190°, inside the wrapped range; +120° is outside.
	brpReach, landmarks, err := reach.describeBRPReach(center, neighborhood, []pose.Deg{170, 120})
	if err != nil {
		t.Fatal(err)
	}
	if !brpReach.InRange {
		t.Fatalf("reach = %+v, want in range", brpReach)
	}
	if landmarks[0].Delta != 170 || landmarks[0].Miss != 0 {
		t.Errorf("wrapped interior landmark = %+v, want delta 170° with miss 0°", landmarks[0])
	}
	wantMiss := pose.Deg(-240) - brpReach.FrontDelta // 120° wraps to -240°, past FrontDelta ≈ -216.87°
	if landmarks[1].Delta != 120 || math.Abs(float64(landmarks[1].Miss-wantMiss)) > 1e-9 {
		t.Errorf("wrapped exterior landmark = %+v, want delta 120° with miss %v°", landmarks[1], wantMiss)
	}
}

func TestBRPCircleHandsShortInterior(t *testing.T) {
	// One stem with two widely spaced stacks reaches near both ends of
	// the arc. Its two fit ovals leave an interior gap around the target.
	sheet := assembly.Planar2DoF{
		Origin: bounds.UnsafeDynamicPoint(-50, 680),
		AxisA: assembly.LinearDoF{
			Field: bounds.InputSeatpostInsertion, Heading: bounds.WorldHeading(bounds.DynamicWorld, 90),
			Range: mustRange(t, 0, 25),
		},
		AxisB: assembly.LinearDoF{
			Field: bounds.InputSaddleRailOffset, Heading: bounds.WorldHeading(bounds.DynamicWorld, 0),
			Range: mustRange(t, 0, 100),
		},
	}
	spacers, err := fit.NewSpacerLadder(80, 80)
	if err != nil {
		t.Fatal(err)
	}
	reach, err := newFramesetReach(sheet, []pose.Point{bounds.UnsafeDynamicPoint(460, 699)}, bounds.WorldHeading(bounds.DynamicWorld, 0), spacers, standardOval())
	if err != nil {
		t.Fatal(err)
	}
	neighborhood, err := NewFitNeighborhood(DefaultNeighborhoodSpec(0.1, 1))
	if err != nil {
		t.Fatal(err)
	}
	target := dynamicTarget(0, 700, 500, 700)
	center, err := newPolarCenter(target, neighborhood)
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := reach.describeBRPReach(center, neighborhood, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.HandsShort) != 1 || got.HandsShort[0].FrontDelta <= got.FrontDelta || got.HandsShort[0].RearDelta >= got.RearDelta {
		t.Fatalf("hands short = %v in %v, want one strictly interior stretch", got.HandsShort, got.BRPAngleRange)
	}
	check := func(delta pose.Deg) {
		t.Helper()
		short := got.HandsShort[0].FrontDelta <= delta && delta <= got.HandsShort[0].RearDelta
		grip, ok := target.CoupledHandGrip(center.brp(delta, 0))
		if !ok {
			t.Fatal("fixture has no coupled target")
		}
		if reaches := reach.HandReachable(grip); short == reaches {
			t.Errorf("at %v°, hands_short = %t and HandReachable = %t", delta, short, reaches)
		}
	}
	check(got.FrontDelta)
	check(got.RearDelta)
	for tenth := -1800; tenth <= 1800; tenth++ {
		delta := pose.Deg(tenth) / 10
		if got.FrontDelta <= delta && delta <= got.RearDelta {
			check(delta)
		}
	}
}

// standardOval is the 10 x 20 mm, 60 degree grip oval these tests fit with.
func standardOval() fit.GripOval {
	oval, err := fit.NewGripOval(10, 20, 60)
	if err != nil {
		panic(err)
	}
	return oval
}
