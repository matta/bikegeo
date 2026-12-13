// Resolve notes for the equipment records a calculation actually selected.
package catalog

import (
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/partdata"
	"github.com/matta/bikegeo/internal/parts"
)

// BuildAssumptions returns assumptions common to a placed build.
func BuildAssumptions(postID string) []datafile.Assumption {
	var inputs []datafile.Assumption
	for _, component := range []string{"wheel", "upper_headset"} {
		if assumption, ok := components().Assumption(component); ok {
			inputs = append(inputs, assumption)
		}
	}
	if post, ok, err := partdata.SeatpostByID(postID); err == nil && ok {
		inputs = append(inputs, post.Assumptions...)
	}
	return inputs
}

// SaddlePitchAssumptions describes the leveling angle when it supplies the
// installed rail pitch.
func SaddlePitchAssumptions() []datafile.Assumption {
	equipment := components()
	if assumption, ok := equipment.Assumption("saddle"); ok {
		assumption.PartID = equipment.SaddleID
		return []datafile.Assumption{assumption}
	}
	return nil
}

// LowerCupAssumptions describes the standard's representative stack.
func LowerCupAssumptions(standard parts.LowerCupStandard) []datafile.Assumption {
	if assumption, ok := components().Assumption(string(standard)); ok {
		return []datafile.Assumption{assumption}
	}
	return nil
}
