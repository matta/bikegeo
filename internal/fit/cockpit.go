// This file judges every combination of a spacer stack and a stem on one
// fitted rear without mounting the cockpit, and mounts one chosen combination.
// A caller that needs only the figures of millions of combinations can skip the
// mounting; one that then needs the whole bike mounts just the combinations it
// keeps.

package fit

import (
	"fmt"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/parts"
)

// Cockpit is one combination of a spacer stack and a stem option on a fitted
// rear, judged without mounting the stem on the bike. It holds how far
// HandGrip lands from the HandGrip target and the fit outcome that distance
// gives.
type Cockpit struct {
	// Status is the fit outcome of the combination, the same one the build
	// from PlaceCockpit reports.
	Status Status
	// GripR is HandGrip's normalized radius on the GripOval.
	GripR     float64
	SpacersMm float64
	Stem      StemOption
}

// VisitCockpits calls visit once for every combination of a spacer stack and a
// stem option of front on r, in no order a caller may rely on. It mounts
// nothing. HandGrip comes from each stem's
// assembly.HandGripLine, and the status from the same rule FitFrontBuilds
// uses, so a Cockpit and the build PlaceCockpit returns for it agree exactly.
// It rejects the inputs FitFrontBuilds rejects, and an error from HandGrip
// stops the visit.
func (r RearSetup) VisitCockpits(
	hands assembly.HandRelation,
	oval GripOval,
	front FrontOptions,
	visit func(Cockpit),
) error {
	r.requireValid()
	oval.requireValid()
	if !front.Handlebar.Valid() {
		panic("fit: invalid Handlebar")
	}
	effectiveGrip, err := r.GripTarget(hands)
	if err != nil {
		return err
	}
	maxSpacers := r.seated.Frameset().Steerer().AllowedSpacers().Max()
	ladder, err := NewSpacerLadder(maxSpacers, front.SpacerStepMm)
	if err != nil {
		return err
	}
	if ladder.Count() > maxFitSpacerStacks {
		return fmt.Errorf("spacer step %v mm produces more than %d stacks up to %v mm", front.SpacerStepMm, maxFitSpacerStacks, maxSpacers)
	}
	if err := ValidateStemOptions(front.Stems); err != nil {
		return err
	}
	frameset := r.seated.Frameset()
	lines := make([]assembly.HandGripLine, len(front.Stems))
	for i, stem := range front.Stems {
		if lines[i], err = frameset.HandGripLine(stem.Part, front.Handlebar); err != nil {
			return err
		}
	}
	for stackIndex := range ladder.Count() {
		spacers := ladder.At(stackIndex)
		for i, stem := range front.Stems {
			placedGrip, err := lines[i].HandGrip(spacers)
			if err != nil {
				return err
			}
			gripR := oval.NormalizedRadius(effectiveGrip, placedGrip)
			if !isFinite(gripR) {
				return fmt.Errorf("build fit metric is not finite")
			}
			visit(Cockpit{
				Status:    classifyStatus(r.rearStatus, gripR),
				GripR:     gripR,
				SpacersMm: spacers,
				Stem:      stem,
			})
		}
	}
	return nil
}

// PlaceCockpit mounts stem and spacersMm on r and returns the build for that
// combination. The build equals the one FitFrontBuilds returns for the same
// combination, and its StemID is the stem's ID.
func (r RearSetup) PlaceCockpit(
	hands assembly.HandRelation,
	oval GripOval,
	bar parts.Handlebar,
	spacersMm float64,
	stem StemOption,
) (Build, error) {
	build, err := r.AttachAndEvaluate(spacersMm, stem.Part, bar, hands, oval)
	if err != nil {
		return Build{}, err
	}
	build.stem = stem
	return build, nil
}
