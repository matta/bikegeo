package measurements_test

import (
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

func assertPoint(t *testing.T, name string, got pose.Point, x, y, tol float64) {
	t.Helper()
	if got.CoordinateSystem() != bounds.DynamicWorld {
		t.Fatalf("%s coordinate system = %s, want %s", name, got.CoordinateSystem(), bounds.DynamicWorld)
	}
	if !(math.Abs(got.X()-x) <= tol && math.Abs(got.Y()-y) <= tol) {
		t.Errorf("%s = (%.6f, %.6f), want (%v, %v) ± %v", name, got.X(), got.Y(), x, y, tol)
	}
}

func TestIdmatchJig(t *testing.T) {
	fit := measurements.IdmatchJig()
	assertPoint(t, "BRP", fit.BRP, -219.0, 713.1, 0)
	assertPoint(t, "HandGrip", fit.HandGrip, 481.0, 726.0, 0)
}

// TestFenrir2026_11_30 checks the session's solved static landmarks after
// transfer into DynamicWorld (a 0.726° nose-down frame pitch for all three,
// plus the ShockStop's sag step for BRP) against the transfer the survey's own
// reconciliation prints (go run ./cmd/geosolve fenrir), to its 0.01 mm
// printing.
func TestFenrir2026_11_30(t *testing.T) {
	session := measurements.Fenrir2026_11_30()
	assertPoint(t, "BRP", session.Fit.BRP, -216.29, 722.44, 0.005)
	assertPoint(t, "HandGrip", session.Fit.HandGrip, 453.75, 742.96, 0.005)
	// The survey BRP sits atan(722.44 / 216.29) ≈ 73.33° up from horizontal
	// behind BB, read as a geometry chart reads a seat tube angle.
	if got := bounds.NewBRPPolar(session.Fit.BRP).ChartAngle(); math.Abs(float64(got)-73.33) > 0.01 {
		t.Errorf("BRP chart angle = %.4f°, want 73.33°", got)
	}

	grip := session.Handlebar.GripInBar()
	if grip.CoordinateSystem() != parts.HandlebarLocal {
		t.Fatalf("GripInBar system = %s, want %s", grip.CoordinateSystem(), parts.HandlebarLocal)
	}
	if !(math.Abs(grip.X()+58.22) <= 0.005 && math.Abs(grip.Y()-36.73) <= 0.005) {
		t.Errorf("GripInBar = (%.6f, %.6f), want (−58.22, 36.73)", grip.X(), grip.Y())
	}
	if got, want := session.Handlebar.ClampToGrip().Norm(), measurements.FenrirStaticClampToGrip().Norm(); !(math.Abs(got-want) <= 1e-9) {
		t.Errorf("clamp-to-grip length = %v, want the static reading's %v", got, want)
	}
}

// TestFenrirHandlebarRoundTrip clamps the session's handlebar on the session's
// own frameset and checks both halves of the round trip through a real Build:
// placed dynamic, the bar sits at the transferred clamp-to-grip vector it was
// built from (the bar's clamp-to-grip components, stored in HandlebarLocal
// with its axes leveled to DynamicWorld); placed static, it unloads back to the
// measured static reading.
// The bar is clamped rigidly and only the frame's pitch changes between the
// two states, so both hold to floating-point precision.
func TestFenrirHandlebarRoundTrip(t *testing.T) {
	session := measurements.Fenrir2026_11_30()
	frameset, err := measurements.FenrirFrameset()
	if err != nil {
		t.Fatalf("FenrirFrameset: %v", err)
	}
	post := session.Seatpost
	// The saddle, its clamping, the spacers and the stem are illustrative:
	// the session didn't record the stem, and the bar is leveled in the
	// dynamic state whatever its clamp heading, so none of them move the
	// clamp-to-grip vector.
	saddle, err := parts.NewSaddle(parts.SaddleDimensions{
		RailCenterToBrpMm:      20,
		RailCenterToSitBonesMm: -47,
		RailToBrpHeightMm:      37,
		SitBonesElevationMm:    13,
		RailLengthMm:           60,
		NoseXMm:                150,
		TailXMm:                -125,
	})
	if err != nil {
		t.Fatalf("NewSaddle: %v", err)
	}
	rear, err := assembly.OpenRearCockpit(frameset, post, saddle, saddle.LevelRailPitchDeg())
	if err != nil {
		t.Fatalf("OpenRearCockpit: %v", err)
	}
	seated, err := rear.Clamp(126, 0)
	if err != nil {
		t.Fatalf("Clamp rear: %v", err)
	}
	stem, err := parts.NewStem(40, 90, 6)
	if err != nil {
		t.Fatalf("NewStem: %v", err)
	}
	build, err := seated.AttachFront(20, stem, session.Handlebar, 0)
	if err != nil {
		t.Fatalf("AttachFront: %v", err)
	}

	for _, tc := range []struct {
		state bounds.LoadState
		want  pose.Vector
	}{
		{bounds.Dynamic, session.Handlebar.ClampToGrip()},
		{bounds.Static, measurements.FenrirStaticClampToGrip()},
	} {
		bar := build.Place(tc.state).Handlebar
		got := bar.HandGrip.Origin().Sub(bar.BarClamp.Origin())
		if got.CoordinateSystem() != tc.state.WorldSystem() {
			t.Fatalf("%v clamp->HB system = %s, want %s", tc.state, got.CoordinateSystem(), tc.state.WorldSystem())
		}
		if !(math.Abs(got.X()-tc.want.X()) <= 1e-9 && math.Abs(got.Y()-tc.want.Y()) <= 1e-9) {
			t.Errorf("%v clamp->HB = (%.9f, %.9f) mm, want (%.9f, %.9f) mm", tc.state, got.X(), got.Y(), tc.want.X(), tc.want.Y())
		}
	}
}

// TestFenrir2026_11_30Uncertainty checks the session's 1σ target uncertainty
// against the dynamic positions recorded in docs/RIDER_FIT.md: BRP
// (±2.96, ±0.76) mm and HandGrip (±1.68, ±1.27) mm. The session only copies
// these values, so they compare exactly.
func TestFenrir2026_11_30Uncertainty(t *testing.T) {
	got := measurements.Fenrir2026_11_30().FitUncertainty
	want := measurements.FitUncertainty{BrpXMm: 2.96, BrpYMm: 0.76, GripXMm: 1.68, GripYMm: 1.27}
	if got != want {
		t.Errorf("FitUncertainty = %+v, want %+v", got, want)
	}
}
