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
	FrameID  string
	SizeName string
	// ForkID and ForkEntryID are the fork's Fork.ID and Fork.EntryID.
	ForkID           string
	ForkEntryID      string
	ForkTravel       parts.ForkTravel
	ForkOffsetMm     float64
	ForkStaticA2cMm  float64
	ForkDynamicA2cMm float64
	SagPercent       float64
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
	// GripMissRatio is how far HandGrip lands from its target relative to the
	// request's GripOval, whose edge is 1, as fit.Build.GripMissRatio defines
	// it.
	GripMissRatio float64
	// GripMissDistanceMm is the Euclidean distance in millimeters between the
	// effective HandGrip target and HandGrip.
	GripMissDistanceMm float64

	// PostInsertMm, PostExposedMm, RailOffsetMm, and RailPitchDeg record where
	// the saddle and seatpost sit in DynamicWorld.
	PostInsertMm  float64
	PostExposedMm float64
	RailOffsetMm  float64
	RailPitchDeg  pose.Deg

	// RailRoom, InsertionRoom, and SaddleRoom hold how far each joint and BRP
	// can still move from the placed position with everything else held fixed.
	// SaddleRoom is set only when Status is not fit.StatusHeightOutOfRange.
	RailRoom      assembly.RailRoom
	InsertionRoom assembly.InsertionRoom
	SaddleRoom    assembly.SaddleRoom

	// Summary holds the dynamic frameset, handling, and rider-envelope scalars.
	Summary assembly.BuildSummary

	SpacersMm float64
	Stem      fit.StemOption

	// placer is what Place needs beyond the figures above. A setup written by
	// hand leaves it empty.
	placer *setupPlacer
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
	build, err := p.rear.PlaceCockpit(p.hands, p.oval, p.handlebar, s.SpacersMm, s.Stem)
	if err != nil {
		return fit.Build{}, fmt.Errorf("frame %q size %q fork %q at %v%% sag: %w", s.FrameID, s.SizeName, s.ForkID, s.SagPercent, err)
	}
	return build, nil
}

// VisitSetups fits each frame, size, and fork of req once, then calls visit
// once for every spacer stack and stem on that fit. It runs on one thread, in
// no order a caller may rely on. visit receives the same *Setup every time
// with its fields rewritten, so it must copy anything it keeps. An error from
// any row stops the visit and names that row's frame, size, and fork.
func VisitSetups(req Request, visit func(*Setup)) error {
	if err := req.validate(); err != nil {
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
		seated := rear.Seated()
		angleMiss, _ := rear.BRPAngleMiss()
		heightMiss, _ := rear.BRPHeightMiss()
		saddleRoom, _ := rear.SaddleRoom()
		dynamicFrameset := seated.DynamicFrameset()
		summary := assembly.BuildSummary{
			FramesetSummary:     dynamicFrameset.Summary(),
			SeatAxisToPostTopMm: seated.DynamicSeatAxisToPostTopMm(),
			BRPHeightMm:         seated.DynamicBRPHeightMm(),
		}
		setup = Setup{
			FrameID:          item.frameID,
			SizeName:         item.size.Name,
			ForkID:           item.fork.ID,
			ForkEntryID:      item.fork.EntryID,
			ForkTravel:       fs.ForkTravel(),
			ForkOffsetMm:     dynamicFrameset.ForkRakeMm,
			ForkStaticA2cMm:  fs.ForkStaticA2cMm(),
			ForkDynamicA2cMm: dynamicFrameset.EffectiveA2cMm,
			SagPercent:       item.sagPct,
			LowerCup:         fs.LowerCup(),
			BRPAngleMissDeg:  angleMiss,
			BRPHeightMissMm:  heightMiss,
			PostInsertMm:     seated.Seatpost().Insertion().Value,
			PostExposedMm:    seated.DynamicSeatpost().ExposedMm,
			RailOffsetMm:     seated.RailHead().RailOffset().Value,
			RailPitchDeg:     seated.DynamicRailPitchDeg(),
			RailRoom:         rear.RailRoom(),
			InsertionRoom:    rear.InsertionRoom(),
			SaddleRoom:       saddleRoom,
			Summary:          summary,
			placer:           placer,
		}
		err = rear.VisitCockpits(hands, req.GripOval, front, func(cockpit fit.Cockpit) {
			setup.Status = cockpit.Status
			setup.GripMissRatio = cockpit.GripMissRatio
			setup.GripMissDistanceMm = cockpit.GripMissDistanceMm
			setup.Summary.BrpToGripDistMm = cockpit.BrpToGripDistMm
			setup.Summary.SitBonesToGripRiseMm = cockpit.SitBonesToGripRiseMm
			setup.SpacersMm = cockpit.SpacersMm
			setup.Stem = cockpit.Stem
			visit(&setup)
		})
		if err != nil {
			return item.wrap(err)
		}
	}
	return nil
}
