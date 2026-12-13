// Bind provenance to the physical inputs selected for each readout.
package query

import (
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/datafile"
)

func (b Bike) placementAssumptions() []datafile.Assumption {
	inputs := catalog.BuildAssumptions(b.Post.ID)
	inputs = append(inputs, catalog.StemAssumptions(b.StemID())...)
	if b.defaultRailPitch {
		inputs = append(inputs, catalog.SaddlePitchAssumptions()...)
	}
	if b.IsBasisFork() {
		inputs = append(inputs, b.Frame.BasisAssumptions()...)
	} else if b.typicalCup {
		inputs = append(inputs, catalog.LowerCupAssumptions(b.ForkOption.LowerCup.Standard)...)
	}
	return inputs
}

func (b Bike) fittedAssumptions(forkID string) []datafile.Assumption {
	inputs := catalog.BuildAssumptions(b.Post.ID)
	inputs = append(inputs, catalog.SaddlePitchAssumptions()...)
	if b.AllForkOptions {
		inputs = append(inputs, lowerCupAssumptions(b.Frame.ID, forkID)...)
	} else if b.IsBasisFork() {
		inputs = append(inputs, b.Frame.BasisAssumptions()...)
	} else if b.typicalCup {
		inputs = append(inputs, catalog.LowerCupAssumptions(b.ForkOption.LowerCup.Standard)...)
	}
	return inputs
}

func lowerCupAssumptions(frameID, forkID string) []datafile.Assumption {
	frame, ok := catalog.FrameByID(frameID)
	if !ok {
		return nil
	}
	fork, ok := findForkOption(frame, forkID)
	if !ok {
		return nil
	}
	return catalog.LowerCupAssumptions(fork.LowerCup.Standard)
}

// RowAssumptions describes the equipment the comparison placed for this row.
func (c Compare) RowAssumptions(row compare.Row) []datafile.Assumption {
	inputs := catalog.BuildAssumptions(c.Post.ID)
	inputs = append(inputs, catalog.SaddlePitchAssumptions()...)
	inputs = append(inputs, lowerCupAssumptions(row.FrameID, row.ForkID)...)
	return append(inputs, catalog.StemAssumptions(row.Build.StemID())...)
}
