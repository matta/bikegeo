// Bind provenance to the physical inputs selected for each readout.
package query

import (
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/datafile"
	"net/url"
	"slices"
	"strings"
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
	return appendBRPTargetAssumptions(inputs, b.defaultBRP && b.BrpTarget != nil)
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
