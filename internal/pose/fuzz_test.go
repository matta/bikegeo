// Fuzz tests for invariants that hold for every rigid transform, not just the
// hand-picked cases in pose_test.go.

package pose_test

import (
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/pose"
)

// fuzzMaxMm bounds fuzzed lengths to well beyond any bicycle, so round-off
// stays proportional to the inputs and the tolerance below can be relative.
const fuzzMaxMm = 1e5

// fuzzMaxDeg bounds fuzzed angles to many full turns in either direction.
const fuzzMaxDeg = 1e4

func fuzzInRange(maxAbs float64, values ...float64) bool {
	for _, v := range values {
		if math.IsNaN(v) || math.Abs(v) > maxAbs {
			return false
		}
	}
	return true
}

// FuzzTransformRoundTrip checks that a rigid transform preserves the distance
// between two points, and that its inverse brings each point back.
func FuzzTransformRoundTrip(f *testing.F) {
	f.Add(0.0, 0.0, 0.0, 0.0, 0.0, 1.0, 1.0)
	f.Add(400.0, 600.0, 73.5, -12.0, 30.0, 250.0, -40.0)
	f.Add(-1e5, 1e5, -1e4, 1e5, -1e5, 0.0, 0.0)
	f.Fuzz(func(t *testing.T, originX, originY, headingDeg, aX, aY, bX, bY float64) {
		if !fuzzInRange(fuzzMaxMm, originX, originY, aX, aY, bX, bY) || !fuzzInRange(fuzzMaxDeg, headingDeg) {
			t.Skip("input outside the fuzzed domain")
		}
		postToWorld := postLocalMint.UnsafeTransform(testWorld, testWorldMint.Point(originX, originY), pose.Deg(headingDeg))
		a := postLocalMint.Point(aX, aY)
		b := postLocalMint.Point(bX, bY)
		tol := 1e-9 * (1 + math.Abs(originX) + math.Abs(originY) + math.Abs(aX) + math.Abs(aY) + math.Abs(bX) + math.Abs(bY))

		worldA, worldB := postToWorld.ApplyPoint(a), postToWorld.ApplyPoint(b)
		if got, want := worldA.DistanceTo(worldB), a.DistanceTo(b); !near(got, want, tol) {
			t.Fatalf("distance after transform = %v, want %v (tol %v)", got, want, tol)
		}

		back := postToWorld.Inverse().ApplyPoint(worldA)
		if back.CoordinateSystem() != postLocal {
			t.Fatalf("inverse returned a point in %v, want %v", back.CoordinateSystem(), postLocal)
		}
		if !near(back.X(), aX, tol) || !near(back.Y(), aY, tol) {
			t.Fatalf("round trip = (%v, %v), want (%v, %v) (tol %v)", back.X(), back.Y(), aX, aY, tol)
		}
	})
}
