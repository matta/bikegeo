// Visiting every setup a Request describes, one at a time, without ranking
// them. A setup is one combination of a frame, size, fork at its requested
// sag, spacer stack, and stem, fitted to the request's targets. Nothing here
// chooses a setup: ordering, grouping, and limiting are the caller's.

package compare

import (
	"fmt"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// Setup is one combination of a frame, size, fork at its sag, spacer stack,
// and stem, with the figures a query reads from it. Every figure is an
// exported field, so a test can write a setup by hand. Place needs more than
// those figures, and only a setup from VisitSetups has it.
type Setup struct {
	FrameID    string
	SizeName   string
	ForkID     string
	SagPercent float64
	// LowerCup is the lower headset cup the frameset was mated with: the
	// fork's own cup, or the frame's default when the fork names none.
	LowerCup parts.LowerCupSetup

	// Status is the fit outcome of the whole setup.
	Status fit.Status
	// BRPAngleMissDeg is the target BRP's angle about BB minus the placed BRP's
	// angle about BB. It is set only when Status is fit.StatusRearLimit, and 0
	// otherwise.
	BRPAngleMissDeg pose.Deg
	// BRPHeightMissMm is the target BRP's height minus the placed BRP's height.
	// It is set only when Status is fit.StatusHeightOutOfRange, and 0
	// otherwise.
	BRPHeightMissMm float64
	// GripRadius is HandGrip's normalized radius on the request's GripOval.
	GripRadius float64

	SpacersMm    float64
	StemID       string
	StemLengthMm float64
	StemAngleDeg pose.Deg

	// placer and stem are what Place needs beyond the figures above. A setup
	// written by hand leaves them empty.
	placer *setupPlacer
	stem   fit.StemOption
}

// setupPlacer is what every setup of one frame, size, and fork shares for
// mounting its cockpit.
type setupPlacer struct {
	rear      fit.RearSetup
	hands     assembly.HandRelation
	oval      fit.GripOval
	handlebar parts.Handlebar
}

// Place mounts the setup's stem and spacers on its fitted rear and returns the
// build that places every part of the bike. The build's figures equal the
// setup's. It panics on a setup that did not come from VisitSetups.
func (s *Setup) Place() (fit.Build, error) {
	if s.placer == nil {
		panic("compare: Setup.Place needs a setup from VisitSetups; a hand-written setup has no bike to place")
	}
	p := s.placer
	build, err := p.rear.PlaceCockpit(p.hands, p.oval, p.handlebar, s.SpacersMm, s.stem)
	if err != nil {
		return fit.Build{}, fmt.Errorf("frame %q size %q fork %q at %v%% sag: %w", s.FrameID, s.SizeName, s.ForkID, s.SagPercent, err)
	}
	return build, nil
}

// VisitSetups fits each frame, size, and fork of req once, then calls visit
// once for every spacer stack and stem on that fit. It runs on one thread, in
// no order a caller may rely on. It ignores req's limits, which cut a ranking
// and not a visit of every setup. visit receives the same *Setup every time
// with its fields rewritten, so it must copy anything it keeps. An error from
// any row stops the visit and names that row's frame, size, and fork.
func VisitSetups(req Request, visit func(*Setup)) error {
	// The limits are neither applied nor checked here.
	checked := req
	checked.TopPerFrame, checked.Top = 0, 0
	if err := checked.validate(); err != nil {
		return err
	}
	front := fit.FrontOptions{
		Stems:        req.Stems,
		SpacerStepMm: req.SpacerStepMm,
		Handlebar:    req.Handlebar,
	}
	targetBRP, _ := req.Target.BRP() // validate guarantees a BRP target
	hands := req.Target.Hands()

	var setup Setup
	for _, item := range expandRows(req.Frames, req.ForkSagPct) {
		fs, err := item.mate(req.Wheels, req.UpperStackMm, req.MaxSpacersMm)
		if err != nil {
			return err
		}
		rearDoF, err := assembly.OpenRearCockpit(fs, req.Seatpost, req.Saddle, req.SaddleTopPitchDeg)
		if err != nil {
			return item.wrap(err)
		}
		rear, err := fit.FitRear(rearDoF, targetBRP)
		if err != nil {
			return item.wrap(err)
		}
		placer := &setupPlacer{rear: rear, hands: hands, oval: req.GripOval, handlebar: req.Handlebar}
		angleMiss, _ := rear.BRPAngleMiss()
		heightMiss, _ := rear.BRPHeightMiss()
		setup = Setup{
			FrameID:         item.frameID,
			SizeName:        item.size.Name,
			ForkID:          item.fork.ID,
			SagPercent:      item.sagPct,
			LowerCup:        fs.LowerCup(),
			BRPAngleMissDeg: angleMiss,
			BRPHeightMissMm: heightMiss,
			placer:          placer,
		}
		err = rear.VisitCockpits(hands, req.GripOval, front, func(cockpit fit.Cockpit) {
			setup.Status = cockpit.Status
			setup.GripRadius = cockpit.GripR
			setup.SpacersMm = cockpit.SpacersMm
			setup.StemID = cockpit.Stem.ID
			setup.StemLengthMm = cockpit.Stem.Part.LengthMm()
			setup.StemAngleDeg = cockpit.Stem.Part.AngleDeg()
			setup.stem = cockpit.Stem
			visit(&setup)
		})
		if err != nil {
			return item.wrap(err)
		}
	}
	return nil
}
