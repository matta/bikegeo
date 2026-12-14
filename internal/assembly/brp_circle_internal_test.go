package assembly

import (
	"math"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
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
			got, err := IntersectBRPCircle(bb, 5, forward, rectangle(test.left, test.right, test.bottom, test.top))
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
				reach, err := IntersectBRPCircle(bb, 5, heading, rotatedRectangle(heading, 5, 7, tc.acrossMin, tc.acrossMax))
				if err != nil || !reach.InRange || math.Abs(float64(reach.FrontDelta)) > 1e-9 || math.Abs(float64(reach.RearDelta)) > 1e-9 {
					t.Fatalf("at %d°: reach = %+v, error = %v, want tangency at delta 0°", degrees, reach, err)
				}
			}
		})
	}
}

// TestFitSheetAtTangencyAndVertices fits targets past both ends of a
// reachable range whose ends are a tangent point or vertices on the circle,
// and checks the saddle lands on that point at the target's height.
func TestFitSheetAtTangencyAndVertices(t *testing.T) {
	bb := bounds.WorldOriginPose(bounds.DynamicWorld, 0).Origin()
	for _, tc := range []struct {
		name string
		// The sheet spans along [alongMin, alongMax] and across
		// [acrossMin, acrossMax] in the frame turned to heading 70°, and
		// targets on the radius-5 circle sit at 70° ± turn.
		alongMin, alongMax, acrossMin, acrossMax float64
		turn                                     pose.Deg
		// wantFront and wantRear are the placed ends, as (along, across).
		wantFront, wantRear [2]float64
		wantLimited         [2][]bounds.InputField
	}{
		{
			name:     "tangent to the near edge",
			alongMin: 5, alongMax: 7, acrossMin: -2, acrossMax: 2, turn: 20,
			wantFront: [2]float64{5, 0}, wantRear: [2]float64{5, 0},
			wantLimited: [2][]bounds.InputField{{bounds.InputSeatpostInsertion}, {bounds.InputSeatpostInsertion}},
		},
		{
			name:     "tangent at a vertex",
			alongMin: 5, alongMax: 7, acrossMin: 0, acrossMax: 2, turn: 20,
			wantFront: [2]float64{5, 0}, wantRear: [2]float64{5, 0},
			wantLimited: [2][]bounds.InputField{
				{bounds.InputSeatpostInsertion, bounds.InputSaddleRailOffset},
				{bounds.InputSeatpostInsertion, bounds.InputSaddleRailOffset},
			},
		},
		{
			// Corners (3, ±4) lie on the circle, which runs inside between
			// them, 53.13° either side of the frame's heading.
			name:     "through a vertex at each end",
			alongMin: 3, alongMax: 6, acrossMin: -4, acrossMax: 4, turn: 70,
			wantFront: [2]float64{3, -4}, wantRear: [2]float64{3, 4},
			wantLimited: [2][]bounds.InputField{
				{bounds.InputSeatpostInsertion, bounds.InputSaddleRailOffset},
				{bounds.InputSeatpostInsertion, bounds.InputSaddleRailOffset},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			heading := bounds.WorldHeading(bounds.DynamicWorld, 70)
			sheet := Planar2DoF{
				Origin: bb,
				AxisA:  LinearDoF{Field: bounds.InputSeatpostInsertion, Heading: heading, Range: testRange(t, tc.alongMin, tc.alongMax)},
				AxisB:  LinearDoF{Field: bounds.InputSaddleRailOffset, Heading: heading.Turn(90), Range: testRange(t, tc.acrossMin, tc.acrossMax)},
			}
			for end, turn := range []pose.Deg{-tc.turn, tc.turn} {
				target := bb.Add(pose.Along(heading.Turn(turn), 5))
				fitted, err := fitSheetToBRP(sheet, target)
				if err != nil {
					t.Fatal(err)
				}
				want := [2]float64{tc.wantFront[0], tc.wantFront[1]}
				if end == 1 {
					want = tc.wantRear
				}
				if fitted.outcome != RearLimit || !slices.Equal(fitted.limited, tc.wantLimited[end]) {
					t.Errorf("target at %v°: fit = %+v, want a rear limit by %v", turn, fitted, tc.wantLimited[end])
				}
				if math.Abs(fitted.valA-want[0]) > 1e-6 || math.Abs(fitted.valB-want[1]) > 1e-6 {
					t.Errorf("target at %v°: placed at (%v, %v), want %v", turn, fitted.valA, fitted.valB, want)
				}
				placed := sheet.Origin.Add(pose.Along(heading, fitted.valA)).Add(pose.Along(heading.Turn(90), fitted.valB))
				if height := bb.DistanceTo(placed); math.Abs(height-5) > 1e-6 {
					t.Errorf("target at %v°: placed BRP height %v mm, want 5 mm", turn, height)
				}
			}
		})
	}
}

// TestNearestToBRPCircleBreaksTiesByAngle checks that two corners equally far
// from BB, both beyond a small circle's reach, are told apart by the one at
// the smaller angle from the target.
func TestNearestToBRPCircleBreaksTiesByAngle(t *testing.T) {
	bb := bounds.WorldOriginPose(bounds.DynamicWorld, 0).Origin()
	// Corners (11, ±1) are the farthest from BB, at equal distances.
	corners := rectangle(9, 11, -1, 1)
	for _, tc := range []struct {
		headingDeg pose.Deg
		want       pose.Point
	}{
		{3, bounds.UnsafeDynamicPoint(11, 1)},
		{-3, bounds.UnsafeDynamicPoint(11, -1)},
	} {
		got := nearestToBRPCircle(bb, 100, bounds.WorldHeading(bounds.DynamicWorld, tc.headingDeg), corners)
		if got.DistanceTo(tc.want) > 1e-12 {
			t.Errorf("reference %v°: nearest = (%v, %v), want (%v, %v)", tc.headingDeg, got.X(), got.Y(), tc.want.X(), tc.want.Y())
		}
	}
	// A circle too small takes the region's point nearest BB, the near edge's
	// midpoint (9, 0).
	got := nearestToBRPCircle(bb, 2, bounds.WorldHeading(bounds.DynamicWorld, 30), corners)
	if got.DistanceTo(bounds.UnsafeDynamicPoint(9, 0)) > 1e-12 {
		t.Errorf("small circle: nearest = (%v, %v), want (9, 0)", got.X(), got.Y())
	}
}

func rectangle(left, right, bottom, top float64) [4]pose.Point {
	return [4]pose.Point{
		bounds.UnsafeDynamicPoint(left, bottom), bounds.UnsafeDynamicPoint(right, bottom),
		bounds.UnsafeDynamicPoint(right, top), bounds.UnsafeDynamicPoint(left, top),
	}
}

// rotatedRectangle returns the rectangle spanning [alongMin, alongMax] along
// heading from BB and [acrossMin, acrossMax] across it.
func rotatedRectangle(heading pose.Heading, alongMin, alongMax, acrossMin, acrossMax float64) [4]pose.Point {
	bb := bounds.WorldOriginPose(bounds.DynamicWorld, 0).Origin()
	point := func(along, across float64) pose.Point {
		return bb.Add(pose.Along(heading, along)).Add(pose.Along(heading.Turn(90), across))
	}
	return [4]pose.Point{point(alongMin, acrossMin), point(alongMax, acrossMin), point(alongMax, acrossMax), point(alongMin, acrossMax)}
}

func testRange(t *testing.T, lo, hi float64) bounds.BoundedRange {
	t.Helper()
	r, err := bounds.NewBoundedRange(lo, hi)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
