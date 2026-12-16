package fenrir_test

import (
	"math"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/survey"
	"github.com/matta/bikegeo/internal/survey/fenrir"
)

func TestFenrirForkCoupledAndCatalogSurveys(t *testing.T) {
	t.Run("fork_coupled_chart_free", func(t *testing.T) {
		m := fenrir.BuildSurvey(fenrir.FrameForkCoupled)
		rep := survey.Solve(m, survey.SolveOptions{SuggestNext: true})
		t.Log("\n" + rep.FormatText())

		if rep.Status != survey.StatusConverged {
			t.Fatalf("fork-coupled survey failed: %s (%s)", rep.Status, rep.Message)
		}
		rec, err := fenrir.Reconcile(rep)
		if err != nil {
			t.Fatalf("Reconcile failed: %v", err)
		}
		t.Log(rec.FormatText())

		checkDynamicTransfer(t, rec)

		// Matt accepted the front end's 2–3 mm difference from the catalog
		// (2026-11-30): chart rounding of the head angle alone spans ±5 mm of
		// wheelbase, so neither row is beyond 2σ once the chart counts.
		for _, c := range rec.FrameComparisons {
			if c.Flagged {
				t.Errorf("%s flagged: gap %+.2f, z %+.2f", c.Name, c.Diff, c.ZScore)
			}
			if (c.Name == "wheelbase" || c.Name == "front_center") && (c.ChartRange < 5 || !c.Within2Sig || c.DiffSigma <= 0) {
				t.Errorf("%s: chart ±%.2f, survey σ %.3f, z %+.2f; want a wide chart range inside 2σ", c.Name, c.ChartRange, c.DiffSigma, c.ZScore)
			}
		}
		if strings.Contains(rec.FormatText(), "CHECK") {
			t.Errorf("reconciliation still says CHECK:\n%s", rec.FormatText())
		}

		blunders := make(map[string]bool)
		for _, b := range rep.Blunders {
			blunders[b.ID] = true
		}
		for _, want := range []string{"HM49.nds_near", "HM64.ds", "HM45.nds"} {
			if !blunders[want] {
				t.Errorf("expected %s to be detected as a blunder, got %+v", want, rep.Blunders)
			}
		}
	})

	t.Run("catalog_frame_coupled_T4", func(t *testing.T) {
		m := fenrir.BuildSurvey(fenrir.FrameCatalog)
		rep := survey.Solve(m, survey.SolveOptions{SuggestNext: true})
		t.Log("\n" + rep.FormatText())

		if rep.Status != survey.StatusConverged {
			t.Fatalf("catalog-coupled survey failed: %s (%s)", rep.Status, rep.Message)
		}
		rec, err := fenrir.Reconcile(rep)
		if err != nil {
			t.Fatalf("Reconcile failed: %v", err)
		}
		t.Log(rec.FormatText())
		checkDynamicTransfer(t, rec)

		blunders := make(map[string]bool)
		for _, b := range rep.Blunders {
			blunders[b.ID] = true
		}
		// HM24.aft is excluded by name in the survey, so it never reaches the
		// blunder check.
		for _, want := range []string{"HM49.nds_near"} {
			if !blunders[want] {
				t.Errorf("expected %s to be detected as a blunder against catalog frame, got %+v", want, rep.Blunders)
			}
		}
		// The catalog chart places the head tube bottom and lower cup in this
		// mode, at the solved fork length, so the fork-length uncertainty
		// cancels from their gaps.
		for _, c := range rec.FrameComparisons {
			switch c.Name {
			case "ht_bot_static.x", "ht_bot_static.y", "lower_cup_bot_static.x", "lower_cup_bot_static.y":
				if c.DiffSigma > 1e-3 {
					t.Errorf("%s: survey σ of the gap %.4f mm, want it to cancel", c.Name, c.DiffSigma)
				}
			}
		}
		if rec.RestingForkA2cMm < 513.0 || rec.RestingForkA2cMm > 516.0 {
			t.Errorf("resting fork A2C = %.2f mm, expected in [513.0, 516.0] mm", rec.RestingForkA2cMm)
		}
		if rep.ReducedChi2 > 1.5 {
			t.Errorf("catalog-coupled reduced chi2 = %.3f, expected <= 1.5", rep.ReducedChi2)
		}
	})
}

// near reports whether got is within tolerance of want. It is false when either
// value is NaN, so a NaN result fails the check instead of slipping through.
func near(got, want, tolerance float64) bool {
	return math.Abs(got-want) <= tolerance
}

// rotateDeg turns (x, y) counter-clockwise about BB by deg.
func rotateDeg(x, y, deg float64) (float64, float64) {
	sin, cos := math.Sincos(deg * math.Pi / 180)
	return x*cos - y*sin, x*sin + y*cos
}

// checkDynamicTransfer checks the reconciliation's dynamic landmarks against
// the report's own static readings, using independent trigonometry. HB and
// the clamp-to-grip offset only pitch with the frame about BB. BRP also moves
// by the ShockStop's sag step, fixed to the post: up the shaft is the dynamic
// seat axis, which points back at 180° − STA in the static world and pitches
// with the frame, and rearward is 90° counter-clockwise from it. The 0.02 mm
// tolerance covers the report's rounding; a missing or obsolete sag step
// misses by several millimeters.
func checkDynamicTransfer(t *testing.T, rec *fenrir.ReconciliationReport) {
	t.Helper()
	const tolerance = 0.02
	pitch := float64(rec.ForkSagPitchDeg)
	if !near(rec.PostSagAlongShaftMm, -4.3, 1e-9) || !near(rec.PostSagRearwardMm, 5.5, 1e-9) {
		t.Errorf("post sag step = (%v, %v) mm, want the catalog ShockStop's (−4.3, +5.5) mm", rec.PostSagAlongShaftMm, rec.PostSagRearwardMm)
	}
	checkLandmark := func(name string, got fenrir.LandmarkWithSigma, wantX, wantY float64) {
		t.Helper()
		if !near(got.X, wantX, tolerance) || !near(got.Y, wantY, tolerance) {
			t.Errorf("%s = (%.3f, %.3f) mm, want (%.3f, %.3f) mm", name, got.X, got.Y, wantX, wantY)
		}
	}

	hbX, hbY := rotateDeg(rec.StaticHB.X, rec.StaticHB.Y, pitch)
	checkLandmark("dynamic HB", rec.DynamicHB, hbX, hbY)
	clampX, clampY := rotateDeg(rec.ClampToHBStatic.X, rec.ClampToHBStatic.Y, pitch)
	checkLandmark("dynamic clamp to HB", rec.ClampToHBDynamic, clampX, clampY)

	staticSTA := math.NaN()
	for _, c := range rec.FrameComparisons {
		if c.Name == "sta_static" {
			staticSTA = c.Catalog
		}
	}
	shaftDeg := 180 - staticSTA + pitch
	alongX, alongY := rotateDeg(1, 0, shaftDeg)
	rearX, rearY := rotateDeg(1, 0, shaftDeg+90)
	brpX, brpY := rotateDeg(rec.StaticBRP.X, rec.StaticBRP.Y, pitch)
	brpX += rec.PostSagAlongShaftMm*alongX + rec.PostSagRearwardMm*rearX
	brpY += rec.PostSagAlongShaftMm*alongY + rec.PostSagRearwardMm*rearY
	checkLandmark("dynamic BRP", rec.DynamicBRP, brpX, brpY)
}
