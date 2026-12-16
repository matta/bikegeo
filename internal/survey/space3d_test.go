package survey_test

import (
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/survey"
)

// near reports whether got is within tolerance of want. It is false when either
// value is NaN, so a NaN result fails the check instead of slipping through.
func near(got, want, tolerance float64) bool {
	return math.Abs(got-want) <= tolerance
}

func assertNear3D(t *testing.T, name string, got, want, tolerance float64) {
	t.Helper()
	if !near(got, want, tolerance) {
		t.Fatalf("%s = %.6f, want %.6f (tolerance %.6f)", name, got, want, tolerance)
	}
}

func TestPoint3AndVector3Operations(t *testing.T) {
	a := survey.NewPoint3(10, 20, -30)
	b := survey.NewPoint3(13, 24, -18)
	v := b.Sub(a)

	assertNear3D(t, "v.X", v.X(), 3, 1e-12)
	assertNear3D(t, "v.Y", v.Y(), 4, 1e-12)
	assertNear3D(t, "v.Z", v.Z(), 12, 1e-12)
	assertNear3D(t, "norm", v.Norm(), 13, 1e-12)
	assertNear3D(t, "dist", a.DistanceTo(b), 13, 1e-12)

	mid := survey.Midpoint3(a, b)
	assertNear3D(t, "mid.X", mid.X(), 11.5, 1e-12)
	assertNear3D(t, "mid.Y", mid.Y(), 22.0, 1e-12)
	assertNear3D(t, "mid.Z", mid.Z(), -24.0, 1e-12)

	u, ok := v.Unit()
	if !ok {
		t.Fatal("expected non-zero vector to normalize")
	}
	assertNear3D(t, "unit norm", u.Norm(), 1.0, 1e-12)

	e1, e2, ok := survey.OrthonormalBasisPerp(v)
	if !ok {
		t.Fatal("expected orthonormal basis")
	}
	assertNear3D(t, "e1.v", e1.Dot(u), 0, 1e-12)
	assertNear3D(t, "e2.v", e2.Dot(u), 0, 1e-12)
	assertNear3D(t, "e1.e2", e1.Dot(e2), 0, 1e-12)
	assertNear3D(t, "e1 norm", e1.Norm(), 1, 1e-12)
	assertNear3D(t, "e2 norm", e2.Norm(), 1, 1e-12)
}

func TestSteerRotationAndRimGeometry(t *testing.T) {
	htaRad := 66.365 * math.Pi / 180.0
	htBot := survey.NewPoint3(465.63, 525.70, 0)
	htTop := survey.NewPoint3(465.63-140*math.Cos(htaRad), 525.70+140*math.Sin(htaRad), 0)

	steererDown := htBot.Sub(htTop)
	leftGrip := survey.NewPoint3(444.5, 748.8, -330.0)
	rightGrip := survey.NewPoint3(444.5, 748.8, +330.0)

	rotL, ok := survey.RotateAroundAxis3(leftGrip, htTop, steererDown, 2.0)
	if !ok {
		t.Fatal("expected valid axis rotation")
	}
	rotR, ok := survey.RotateAroundAxis3(rightGrip, htTop, steererDown, 2.0)
	if !ok {
		t.Fatal("expected valid axis rotation")
	}
	dxL := rotL.X() - leftGrip.X()
	dyL := rotL.Y() - leftGrip.Y()
	if dxL <= 0 || dyL <= 0 {
		t.Fatalf("expected right turn to move left grip forward and up, got dx=%.3f dy=%.3f", dxL, dyL)
	}
	assertNear3D(t, "dy/dx ratio", dyL/dxL, math.Cos(htaRad)/math.Sin(htaRad), 1e-3)

	rotMid, ok := survey.RotateAroundAxis3(survey.Midpoint3(leftGrip, rightGrip), htTop, steererDown, 2.0)
	if !ok {
		t.Fatal("expected valid midpoint rotation")
	}
	mid := survey.Midpoint3(rotL, rotR)
	assertNear3D(t, "steered midpoint X", mid.X(), rotMid.X(), 1e-9)
	assertNear3D(t, "steered midpoint Y", mid.Y(), rotMid.Y(), 1e-9)
	assertNear3D(t, "steered midpoint Z", mid.Z(), rotMid.Z(), 1e-9)

	aftRim, ok := survey.RimPointInSymmetryPlane(htBot, htBot, htTop, -25.0)
	if !ok {
		t.Fatal("expected valid rim point")
	}
	assertNear3D(t, "aftRim dx", aftRim.X()-htBot.X(), -25.0*math.Sin(htaRad), 1e-9)
	assertNear3D(t, "aftRim dy", aftRim.Y()-htBot.Y(), -25.0*math.Cos(htaRad), 1e-9)
}

func TestReferencePlanesAndAngles(t *testing.T) {
	glass := survey.PlaneFacingPlusX(-821.0, 1.8, 0.0)
	nds := survey.NewPoint3(0, -100, -80)
	ds := survey.NewPoint3(0, -100, +80)
	dNds := glass.SignedDistance(nds)
	dDs := glass.SignedDistance(ds)
	assertNear3D(t, "mean glass distance cancels yaw", 0.5*(dNds+dDs), 821.0, 1e-9)
	if dDs <= dNds {
		t.Fatalf("expected drive side farther from glass at +1.8° yaw: ds=%.2f nds=%.2f", dDs, dNds)
	}

	board := survey.PlaneFacingPlusY(-312.6, 0.0, -0.15)
	assertNear3D(t, "BB height above board", board.SignedDistance(survey.NewPoint3(0, 0, 0)), 312.6, 1e-9)

	assertNear3D(t, "wrap +181", float64(survey.WrapSignedDeg(181)), -179, 1e-9)
	assertNear3D(t, "wrap -181", float64(survey.WrapSignedDeg(-181)), 179, 1e-9)

	diag := survey.NewVector3(600, 30, 330)
	wantElev := math.Atan2(30, math.Hypot(600, 330)) * 180.0 / math.Pi
	assertNear3D(t, "3D elevation", float64(survey.ElevationDeg3(diag)), wantElev, 1e-9)

	ang, ok := survey.AngleBetween3(survey.NewVector3(1, 0, 0), survey.NewVector3(0, 1, 0))
	if !ok {
		t.Fatal("expected valid 3D angle")
	}
	assertNear3D(t, "right angle", float64(ang), 90.0, 1e-9)
	assertNear3D(t, "aft tube angle", float64(survey.AftTubeAngleXY3(survey.NewVector3(-1, math.Sqrt(3), 0))), 60.0, 1e-9)
}
