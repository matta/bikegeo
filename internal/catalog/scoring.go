// These weights set the relative influence of the scored fit and geometry attributes.

package catalog

import "github.com/matta/bikegeo/internal/scoring"

// DefaultScoreWeights returns the 11-attribute scoring weights (total 35;
// 23 when no BRP target is set).
func DefaultScoreWeights() scoring.ScoreWeights {
	return scoring.ScoreWeights{
		HandGrip:         6,
		SaddleBrpY:       6,
		SaddleBrpX:       4,
		Stem:             5,
		HandlebarSweep:   3,
		ForkSag:          3,
		Spacers:          2,
		SaddleRailOffset: 2,
		RcWbRatio:        2,
		LeveledBbDrop:    1,
		Trail:            1,
	}
}
