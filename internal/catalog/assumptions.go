// Resolve notes for the equipment records a calculation actually selected.
package catalog

import (
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/measurements"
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

// DefaultBrpTargetAssumptions describes the post movement used to transfer
// the surveyed BRP into the dynamic fit target.
func DefaultBrpTargetAssumptions() []datafile.Assumption {
	post, ok, err := partdata.SeatpostByID(measurements.FenrirSeatpostID)
	if err != nil || !ok {
		return nil
	}
	var inputs []datafile.Assumption
	for _, input := range post.Assumptions {
		if input.Field == "sag_along_shaft_mm" || input.Field == "sag_rearward_mm" {
			inputs = append(inputs, input)
		}
	}
	return inputs
}
