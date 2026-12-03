package catalog_test

import (
	"testing"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/scoring"
)

func TestDefaultScoreWeights(t *testing.T) {
	w := catalog.DefaultScoreWeights()
	want := scoring.ScoreWeights{
		HandGrip: 6, SaddleBrpY: 6, SaddleBrpX: 4, Stem: 1,
		Spacers: 2, SaddleRailOffset: 2, RcWbRatio: 2, LeveledBbDrop: 1, Trail: 1,
	}
	if w != want {
		t.Errorf("weights = %+v, want %+v", w, want)
	}
	if err := w.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := w.ActiveTotal(true); got != 25 {
		t.Errorf("ActiveTotal(true) = %v, want 25", got)
	}
	if got := w.ActiveTotal(false); got != 13 {
		t.Errorf("ActiveTotal(false) = %v, want 13", got)
	}
}
