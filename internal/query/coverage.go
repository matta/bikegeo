// Coverage query parsing builds a nominal fit coverage request with the same
// hardware as the frame ranking.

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
