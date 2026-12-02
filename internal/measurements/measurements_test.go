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

// TestFenrir2026_11_30 checks the session's solved static landmarks after
// transfer into DynamicWorld (a 0.726° nose-down frame pitch for all three,
// plus the ShockStop's sag step for BRP) against the transfer the survey's own
// reconciliation prints (go run ./cmd/geosolve fenrir), to its 0.01 mm
// printing.
func TestFenrir2026_11_30(t *testing.T) {
	session := measurements.Fenrir2026_11_30()
	assertPoint(t, "BRP", session.Fit.BRP, -216.29, 722.44, 0.005)
	assertPoint(t, "HandGrip", session.Fit.HandGrip, 453.75, 742.96, 0.005)

	grip := session.Handlebar.GripInBar()
	if grip.CoordinateSystem() != parts.HandlebarLocal {
		t.Fatalf("GripInBar system = %s, want %s", grip.CoordinateSystem(), parts.HandlebarLocal)
	}
	if !(math.Abs(grip.X()+58.22) <= 0.005 && math.Abs(grip.Y()-36.73) <= 0.005) {
		t.Errorf("GripInBar = (%.6f, %.6f), want (−58.22, 36.73)", grip.X(), grip.Y())
	}
	if got, want := session.Handlebar.ClampToGrip().Norm(), math.Hypot(58.68, 35.99); !(math.Abs(got-want) <= 1e-9) {
		t.Errorf("clamp-to-grip length = %v, want the static reading's %v", got, want)
	}
}
