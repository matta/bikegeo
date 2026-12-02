package measurements_test

import (
	"math"
	"testing"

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

// TestFenrir2026_11_30 checks the session's static readings after transfer into
// DynamicWorld (a 0.726° nose-down frame pitch for all three, plus the
// ShockStop's sag step for BRP) against the transfer recorded under "Analysis
// after measuring" in docs/fit-audit/fenrir-measurements.md, to its 0.1 mm
// printing.
func TestFenrir2026_11_30(t *testing.T) {
	session := measurements.Fenrir2026_11_30()
	assertPoint(t, "BRP", session.Fit.BRP, -217.0, 722.5, 0.05)
	assertPoint(t, "HandGrip", session.Fit.HandGrip, 454.0, 743.1, 0.05)

	grip := session.Handlebar.GripInBar()
	if grip.CoordinateSystem() != parts.HandlebarLocal {
		t.Fatalf("GripInBar system = %s, want %s", grip.CoordinateSystem(), parts.HandlebarLocal)
	}
	if !(math.Abs(grip.X()+57.23921) <= 1e-5 && math.Abs(grip.Y()-36.72822) <= 1e-5) {
		t.Errorf("GripInBar = (%.6f, %.6f), want (−57.23921, 36.72822)", grip.X(), grip.Y())
	}
	if got, want := session.Handlebar.ClampToGrip().Norm(), math.Hypot(57.7, 36.0); !(math.Abs(got-want) <= 1e-9) {
		t.Errorf("clamp-to-grip length = %v, want the static reading's %v", got, want)
	}
}
