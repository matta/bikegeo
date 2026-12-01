package catalog

import "github.com/matta/bikegeo/internal/scoring"

// DefaultScoreWeights returns the 12-attribute scoring weights (total 36;
// 23 when no BRP target is set).
//
// TODO: Remove the seatpost insertion weight and warn when insertion is near
// its minimum or maximum. If the post cannot be raised or lowered enough to
// reach the target saddle position, the saddle fit score already reflects the miss.
func DefaultScoreWeights() scoring.ScoreWeights {
	return scoring.ScoreWeights{
		HandGrip:          6,
		SaddleBrpY:        6,
		SaddleBrpX:        4,
		Stem:              5,
		HandlebarSweep:    3,
		ForkSag:           3,
		Spacers:           2,
		SaddleRailOffset:  2,
		RcWbRatio:         2,
		SeatpostInsertion: 1,
		LeveledBbDrop:     1,
		Trail:             1,
	}
}
