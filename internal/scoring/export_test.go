package scoring

import (
	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/pose"
)

// PruneAndFullScores scores one front option on seated both ways
// FitFrontBuilds does: the attribute-free score it prunes with, and the full
// score it stores. The ranking test holds them equal.
func PruneAndFullScores(seated *assembly.SeatedFrameset, brpTarget *pose.Point, weights ScoreWeights, gripR, stemScore, spacersMm float64) (prune, full BuildScore, err error) {
	base, err := scoreSeatedFrameset(seated, brpTarget, weights)
	if err != nil {
		return BuildScore{}, BuildScore{}, err
	}
	spacersScore := scoreSpacers(spacersMm)
	prune = base.rankScore(gripR, stemScore, spacersScore)
	full = base.buildScore(gripR, stemScore, spacersScore)
	return prune, full, nil
}
