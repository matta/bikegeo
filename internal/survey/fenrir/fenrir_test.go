package fenrir_test

import (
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
		for _, want := range []string{"HM49.nds_near", "HM75", "HM24.aft"} {
			if !blunders[want] {
				t.Errorf("expected %s to be detected as a blunder against catalog frame, got %+v", want, rep.Blunders)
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
