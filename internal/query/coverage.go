// Coverage query parsing builds a nominal fit coverage request with the same
// hardware as the frame ranking and makes each build inspectable in bikegeo bike.

package query

import (
	"fmt"
	"net/url"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
)

// Coverage holds the selected seatpost and the ready-to-run coverage request.
type Coverage struct {
	Post    catalog.Seatpost
	Request compare.CoverageRequest
}

// CoverageBuild is the nominal coverage of one frame, size, and fork.
type CoverageBuild struct {
	FrameID   string  `json:"frame_id"`
	Size      string  `json:"size"`
	ForkID    string  `json:"fork_id"`
	SagPct    float64 `json:"sag_pct"`
	Rigid     bool    `json:"rigid"`
	FitCount  int     `json:"fit_count"`
	BikeQuery string  `json:"bike_query"`
}

// CoverageResult is the CLI JSON readout for a nominal coverage request.
type CoverageResult struct {
	FitTotal int             `json:"fit_total"` // fits sampled per build
	RowCount int             `json:"row_count"` // builds before applying caps
	Builds   []CoverageBuild `json:"builds"`    // kept builds, most fits first
}

// ParseCoverage parses a coverage query at the nominal target, using the
// reference grid and keeping all builds by default. It reports rejected query
// keys as *InputError.
func ParseCoverage(q url.Values) (Coverage, error) {
	if err := checkKnownKeys(q, comparisonKeys); err != nil {
		return Coverage{}, err
	}
	if err := checkSingleValueKeys(q, comparisonKeys); err != nil {
		return Coverage{}, err
	}
	topPerFrame, err := parseNonNegInt(q, "top_per_frame", 0)
	if err != nil {
		return Coverage{}, err
	}
	top, err := parseNonNegInt(q, "top", 0)
	if err != nil {
		return Coverage{}, err
	}
	post, err := parseSeatpost(q)
	if err != nil {
		return Coverage{}, err
	}
	target, err := parseComparisonTarget(q, "coverage")
	if err != nil {
		return Coverage{}, err
	}

	neighborhood, err := compare.NewFitNeighborhood(compare.DefaultNeighborhoodSpec(0.1, 1))
	if err != nil {
		return Coverage{}, fmt.Errorf("reference fit neighborhood: %w", err)
	}
	hardware, _ := defaultCompareHardware(post)
	stems := make([]compare.StemSpec, len(hardware.Stems))
	for i, stem := range hardware.Stems {
		stems[i] = compare.StemSpec{LengthMm: stem.LengthMm, AngleDeg: stem.AngleDeg}
	}
	return Coverage{
		Post: post,
		Request: compare.CoverageRequest{
			Frames:       CatalogFrames(),
			Wheels:       hardware.Wheels,
			UpperStackMm: hardware.UpperStackMm,
			MaxSpacersMm: hardware.MaxSpacersMm,
			Cockpit: compare.CockpitSetup{
				Seatpost:          hardware.Seatpost,
				Saddle:            hardware.Saddle,
				DynamicRailPitch:  hardware.DynamicRailPitch,
				StemClampHeightMm: hardware.StemClampHeightMm,
				Stems:             stems,
				SpacerStepMm:      hardware.SpacerStepMm,
				Handlebar:         hardware.Handlebar,
			},
			Neighborhood: neighborhood,
			Scenarios:    []assembly.FitTarget{target},
			TopPerFrame:  topPerFrame,
			Top:          top,
		},
	}, nil
}

// ResolveResult reports the kept rows of the nominal comparison. With one
// scenario, every shortlist row ties for the highest coverage, so the core's
// shortlist followed by its dominated rows is already ordered by fit count.
func (c Coverage) ResolveResult(result compare.CoverageResult) CoverageResult {
	target := c.Request.Scenarios[0]
	values := url.Values{}
	values.Set("post", c.Post.ID)
	values.Set("brp_x", FormatFloat(target.BRP.X()))
	values.Set("brp_y", FormatFloat(target.BRP.Y()))
	values.Set("grip_x", FormatFloat(target.HandGrip.X()))
	values.Set("grip_y", FormatFloat(target.HandGrip.Y()))
	values.Set("fork_options", ForkOptionsSelected)

	builds := make([]CoverageBuild, 0, len(result.Shortlist)+len(result.Dominated))
	for _, rows := range [][]compare.CoverageRow{result.Shortlist, result.Dominated} {
		for _, row := range rows {
			values.Set("frame", row.FrameID)
			values.Set("size", row.Size)
			values.Set("fork", row.ForkID)
			builds = append(builds, CoverageBuild{
				FrameID:   row.FrameID,
				Size:      row.Size,
				ForkID:    row.ForkID,
				SagPct:    row.SagPct,
				Rigid:     row.Rigid,
				FitCount:  row.ScenarioPassed[0],
				BikeQuery: values.Encode(),
			})
		}
	}
	return CoverageResult{FitTotal: result.FitTotal, RowCount: result.RowCount, Builds: builds}
}
