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
func LowerCupAssumptions(cup parts.LowerCupSetup) []datafile.Assumption {
	if typical, ok := TypicalLowerCup(cup.Standard); !ok || typical != cup {
		return nil
	}
	if assumption, ok := components().Assumption(string(cup.Standard)); ok {
		return []datafile.Assumption{assumption}
	}
	return nil
}

// FrameSizeAssumptions describes any unmeasured dimensions used to build the
// named catalog frame size.
func FrameSizeAssumptions(frameID, sizeName string) []datafile.Assumption {
	frame, ok := FrameByID(frameID)
	if !ok {
		return nil
	}
	size, ok := frame.Size(sizeName)
	if !ok {
		return nil
	}
	return size.Assumptions()
}
