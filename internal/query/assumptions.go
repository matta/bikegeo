// Bind provenance to the physical inputs selected for each readout.
package query

import (
	"net/url"
	"slices"
	"strings"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/parts"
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
		inputs = append(inputs, catalog.LowerCupAssumptions(b.ForkOption.LowerCup)...)
	}
	return inputs
}

func (b Bike) fittedAssumptions(offeredCup *parts.LowerCupSetup) []datafile.Assumption {
	inputs := catalog.BuildAssumptions(b.Post.ID)
	inputs = append(inputs, catalog.SaddlePitchAssumptions()...)
	if offeredCup != nil {
		inputs = append(inputs, catalog.LowerCupAssumptions(*offeredCup)...)
	} else if b.IsBasisFork() {
		inputs = append(inputs, b.Frame.BasisAssumptions()...)
	} else if b.typicalCup {
		inputs = append(inputs, catalog.LowerCupAssumptions(b.ForkOption.LowerCup)...)
	}
	return appendBRPTargetAssumptions(inputs, b.defaultBRP && b.BrpTarget != nil)
}

// RowAssumptions describes the equipment the comparison placed for this row.
func (c Compare) RowAssumptions(row compare.Row) []datafile.Assumption {
	inputs := catalog.BuildAssumptions(c.Post.ID)
	inputs = append(inputs, catalog.SaddlePitchAssumptions()...)
	inputs = append(inputs, catalog.LowerCupAssumptions(row.LowerCup)...)
	inputs = append(inputs, catalog.StemAssumptions(row.Build.StemID())...)
	return appendBRPTargetAssumptions(inputs, c.defaultBRP)
}

func hasDefaultBRP(query url.Values) bool {
	return strings.TrimSpace(query.Get("brp")) == "" && !query.Has("brp_x") && !query.Has("brp_y")
}

func appendBRPTargetAssumptions(inputs []datafile.Assumption, defaultBRP bool) []datafile.Assumption {
	if defaultBRP {
		for _, input := range catalog.DefaultBrpTargetAssumptions() {
			if !slices.Contains(inputs, input) {
				inputs = append(inputs, input)
			}
		}
	}
	return inputs
}
