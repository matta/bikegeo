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
		tolerance := 1e-9 * (1 + math.Abs(originX) + math.Abs(originY) + math.Abs(aX) + math.Abs(aY) + math.Abs(bX) + math.Abs(bY))

		worldA, worldB := postToWorld.ApplyPoint(a), postToWorld.ApplyPoint(b)
		if got, want := worldA.DistanceTo(worldB), a.DistanceTo(b); !near(got, want, tolerance) {
			t.Fatalf("distance after transform = %v, want %v (tolerance %v)", got, want, tolerance)
		}

		back := postToWorld.Inverse().ApplyPoint(worldA)
		if back.CoordinateSystem() != postLocal {
			t.Fatalf("inverse returned a point in %v, want %v", back.CoordinateSystem(), postLocal)
		}
		if !near(back.X(), aX, tolerance) || !near(back.Y(), aY, tolerance) {
			t.Fatalf("round trip = (%v, %v), want (%v, %v) (tolerance %v)", back.X(), back.Y(), aX, aY, tolerance)
		}
	})
}

// FuzzComposeMatchesSteps checks that a composed transform maps a point where
// applying its two parts in turn does.
func FuzzComposeMatchesSteps(f *testing.F) {
	f.Add(0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 1.0, 1.0)
	f.Add(10.0, 350.0, 90.0, 400.0, 600.0, 73.5, -12.0, 30.0)
	f.Add(-1e5, 1e5, -1e4, 1e5, -1e5, 1e4, 1e5, -1e5)
	f.Fuzz(func(t *testing.T, innerX, innerY, innerDeg, outerX, outerY, outerDeg, pX, pY float64) {
		if !fuzzInRange(fuzzMaxMm, innerX, innerY, outerX, outerY, pX, pY) || !fuzzInRange(fuzzMaxDeg, innerDeg, outerDeg) {
			t.Skip("input outside the fuzzed domain")
		}
		cradleToPost := cradleLocalMint.UnsafeTransform(postLocal, postLocalMint.Point(innerX, innerY), pose.Deg(innerDeg))
		postToWorld := postLocalMint.UnsafeTransform(testWorld, testWorldMint.Point(outerX, outerY), pose.Deg(outerDeg))
		p := cradleLocalMint.Point(pX, pY)
		tolerance := 1e-9 * (1 + math.Abs(innerX) + math.Abs(innerY) + math.Abs(outerX) + math.Abs(outerY) + math.Abs(pX) + math.Abs(pY))

		composed := pose.Compose(cradleToPost, postToWorld).ApplyPoint(p)
		stepped := postToWorld.ApplyPoint(cradleToPost.ApplyPoint(p))
		if composed.CoordinateSystem() != testWorld {
			t.Fatalf("composed transform returned a point in %v, want %v", composed.CoordinateSystem(), testWorld)
		}
		if !near(composed.X(), stepped.X(), tolerance) || !near(composed.Y(), stepped.Y(), tolerance) {
			t.Fatalf("composed = (%v, %v), stepped = (%v, %v) (tolerance %v)", composed.X(), composed.Y(), stepped.X(), stepped.Y(), tolerance)
		}
	})
}

// FuzzRotationRoundTrip checks that a rotation preserves a vector's length and
// that its inverse brings the vector back.
func FuzzRotationRoundTrip(f *testing.F) {
	f.Add(0.0, 1.0, 0.0)
	f.Add(73.5, -4.3, 5.5)
	f.Add(-1e4, 1e5, -1e5)
	f.Fuzz(func(t *testing.T, headingDeg, dX, dY float64) {
		if !fuzzInRange(fuzzMaxMm, dX, dY) || !fuzzInRange(fuzzMaxDeg, headingDeg) {
			t.Skip("input outside the fuzzed domain")
		}
		postToWorld := postLocalMint.UnsafeRotation(testWorld, pose.Deg(headingDeg))
		v := postLocalMint.Vector(dX, dY)
		tolerance := 1e-9 * (1 + math.Abs(dX) + math.Abs(dY))

		inWorld := postToWorld.ApplyVector(v)
		if got, want := inWorld.Norm(), v.Norm(); !near(got, want, tolerance) {
			t.Fatalf("length after rotation = %v, want %v (tolerance %v)", got, want, tolerance)
		}
		back := postToWorld.Inverse().ApplyVector(inWorld)
		if back.CoordinateSystem() != postLocal {
			t.Fatalf("inverse returned a vector in %v, want %v", back.CoordinateSystem(), postLocal)
		}
		if !near(back.X(), dX, tolerance) || !near(back.Y(), dY, tolerance) {
			t.Fatalf("round trip = (%v, %v), want (%v, %v) (tolerance %v)", back.X(), back.Y(), dX, dY, tolerance)
		}
	})
}

// FuzzAdvanceDistance checks that Advance moves a pose exactly its distance,
// and that turning around and advancing the same distance returns it to where
// it started.
func FuzzAdvanceDistance(f *testing.F) {
	f.Add(0.0, 0.0, 0.0, 1.0)
	f.Add(400.0, 600.0, 106.5, 120.0)
	f.Add(-1e5, 1e5, -1e4, -1e5)
	f.Fuzz(func(t *testing.T, originX, originY, headingDeg, distMm float64) {
		if !fuzzInRange(fuzzMaxMm, originX, originY, distMm) || !fuzzInRange(fuzzMaxDeg, headingDeg) {
			t.Skip("input outside the fuzzed domain")
		}
		start := pose.NewPose(testWorldMint.Point(originX, originY), pose.Deg(headingDeg))
		tolerance := 1e-9 * (1 + math.Abs(originX) + math.Abs(originY) + math.Abs(distMm))

		moved := start.Advance(distMm)
		if got, want := start.Origin().DistanceTo(moved.Origin()), math.Abs(distMm); !near(got, want, tolerance) {
			t.Fatalf("Advance(%v) moved %v, want %v (tolerance %v)", distMm, got, want, tolerance)
		}
		back := moved.Turn(180).Advance(distMm).Origin()
		if !near(back.X(), originX, tolerance) || !near(back.Y(), originY, tolerance) {
			t.Fatalf("there and back = (%v, %v), want (%v, %v) (tolerance %v)", back.X(), back.Y(), originX, originY, tolerance)
		}
	})
}

// FuzzDecomposeAlongRebuilds checks that the coefficients DecomposeAlong
// returns rebuild the vector it was given. Nearly parallel headings give large
// coefficients, so the tolerance grows with them.
func FuzzDecomposeAlongRebuilds(f *testing.F) {
	f.Add(1.0, 1.0, 0.0, 90.0)
	f.Add(-4.3, 5.5, 73.5, 163.5)
	f.Add(1e5, -1e5, -1e4, 1e4-0.5)
	f.Fuzz(func(t *testing.T, dX, dY, headingADeg, headingBDeg float64) {
		if !fuzzInRange(fuzzMaxMm, dX, dY) || !fuzzInRange(fuzzMaxDeg, headingADeg, headingBDeg) {
			t.Skip("input outside the fuzzed domain")
		}
		v := testWorldMint.Vector(dX, dY)
		headingA := testWorldMint.Heading(pose.Deg(headingADeg))
		headingB := testWorldMint.Heading(pose.Deg(headingBDeg))
		a, b, ok := pose.DecomposeAlong(v, headingA, headingB)
		if !ok {
			t.Skip("parallel headings have no decomposition")
		}
		rebuilt := pose.Along(headingA, a).Add(pose.Along(headingB, b))
		tolerance := 1e-9 * (1 + math.Abs(dX) + math.Abs(dY) + math.Abs(a) + math.Abs(b))
		if !near(rebuilt.X(), dX, tolerance) || !near(rebuilt.Y(), dY, tolerance) {
			t.Fatalf("rebuilt = (%v, %v), want (%v, %v) (a %v, b %v, tolerance %v)", rebuilt.X(), rebuilt.Y(), dX, dY, a, b, tolerance)
		}
	})
}
