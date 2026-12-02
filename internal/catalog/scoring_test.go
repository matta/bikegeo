package catalog_test

import (
	"testing"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/scoring"
)

func TestDefaultScoreWeights(t *testing.T) {
	w := catalog.DefaultScoreWeights()
	want := scoring.ScoreWeights{
		HandGrip: 6, SaddleBrpY: 6, SaddleBrpX: 4, Stem: 5,
		Spacers: 2, SaddleRailOffset: 2, RcWbRatio: 2, LeveledBbDrop: 1, Trail: 1,
	}
	if w != want {
		t.Errorf("weights = %+v, want %+v", w, want)
	}
	if err := w.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := w.ActiveTotal(true); got != 29 {
		t.Errorf("ActiveTotal(true) = %v, want 29", got)
	}
	if got := w.ActiveTotal(false); got != 17 {
		t.Errorf("ActiveTotal(false) = %v, want 17", got)
	}
}
