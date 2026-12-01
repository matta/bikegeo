package fenrir_test

import (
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

		blunders := make(map[string]bool)
		for _, b := range rep.Blunders {
			blunders[b.ID] = true
		}
		for _, want := range []string{"HM49.nds_near", "HM24.aft"} {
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
