// Coverage readouts for how each build holds up when the target shifts within
// the measurement uncertainty: its fit count range and whether another
// selected build beats it.

package query

import (
	"encoding/json"
	"slices"

	"github.com/matta/bikegeo/internal/compare"
)

// CoverageFitRange holds the fewest and most fits a build reaches across the
// covered targets.
type CoverageFitRange struct {
	MinFitCount int `json:"min_fit_count"`
	MaxFitCount int `json:"max_fit_count"`
}

// Frontier reports whether a build is on the frontier: no other selected build
// reaches at least as many fits at every covered target and more at one.
type Frontier interface {
	json.Marshaler
	frontier()
}

type onFrontier struct{}

func (onFrontier) frontier() {}

func (onFrontier) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Status string `json:"status"`
	}{Status: "on_frontier"})
}

// CoverageBuildKey names one build by frame, size, and fork.
type CoverageBuildKey struct {
	FrameID string `json:"frame_id"`
	Size    string `json:"size"`
	ForkID  string `json:"fork_id"`
}

type beaten struct {
	BeatenBy []CoverageBuildKey `json:"beaten_by"`
}

func (beaten) frontier() {}

func (b beaten) MarshalJSON() ([]byte, error) {
	type fields beaten
	return json.Marshal(struct {
		Status string `json:"status"`
		fields
	}{Status: "beaten", fields: fields(b)})
}

func coverageFitRange(passed []int) *CoverageFitRange {
	return &CoverageFitRange{MinFitCount: slices.Min(passed), MaxFitCount: slices.Max(passed)}
}

// coverageFrontier reads a filtered row's standing from the frontier builds
// that dominate it, which a frontier row has none of.
func coverageFrontier(dominators []compare.RowKey) Frontier {
	if len(dominators) == 0 {
		return onFrontier{}
	}
	keys := make([]CoverageBuildKey, len(dominators))
	for i, key := range dominators {
		keys[i] = CoverageBuildKey(key)
	}
	return beaten{BeatenBy: keys}
}
