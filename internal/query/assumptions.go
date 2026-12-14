// Bind provenance to the physical inputs selected for each readout.
package query

import (
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/parts"
)

func (b ResolvedBike) placementAssumptions() []datafile.Assumption {
	inputs := catalog.BuildAssumptions(b.Post.ID)
	inputs = append(inputs, catalog.StemAssumptions(b.StemID())...)
	if b.levelRail {
		inputs = append(inputs, catalog.SaddlePitchAssumptions()...)
	}
	if b.IsBasisFork() {
		inputs = append(inputs, b.Frame.BasisAssumptions()...)
	} else if b.typicalCup {
		inputs = append(inputs, catalog.LowerCupAssumptions(b.ForkOption.LowerCup)...)
	}
	return inputs
}

func (b ResolvedBike) fittedAssumptions(offeredCup *parts.LowerCupSetup) []datafile.Assumption {
	inputs := catalog.BuildAssumptions(b.Post.ID)
	inputs = append(inputs, catalog.SaddlePitchAssumptions()...)
	if offeredCup != nil {
		inputs = append(inputs, catalog.LowerCupAssumptions(*offeredCup)...)
	} else if b.IsBasisFork() {
		inputs = append(inputs, b.Frame.BasisAssumptions()...)
	} else if b.typicalCup {
		inputs = append(inputs, catalog.LowerCupAssumptions(b.ForkOption.LowerCup)...)
	}
	return inputs
}

// RowAssumptions describes the equipment the comparison placed for this row.
func (c ResolvedCompare) RowAssumptions(row compare.Row) []datafile.Assumption {
	inputs := catalog.BuildAssumptions(c.Post.ID)
	inputs = append(inputs, catalog.SaddlePitchAssumptions()...)
	inputs = append(inputs, catalog.LowerCupAssumptions(row.LowerCup)...)
	inputs = append(inputs, catalog.StemAssumptions(row.Build.StemID())...)
	return inputs
}
