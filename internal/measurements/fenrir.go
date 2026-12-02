// The 2026-11-30 workshop session on Matt's Otso Fenrir Stainless: the bike as
// it was measured, its static readings, and their transfer into DynamicWorld.

package measurements

import (
	"fmt"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// FenrirSession is what the Fenrir workshop session says about Matt's fit as
// ridden on that bike.
type FenrirSession struct {
	// Fit holds the measured BRP and HandGrip, transferred into DynamicWorld.
	Fit FitLandmarks
	// Handlebar is the Tumbleweed Persuader 20° as clamped on the bike.
	Handlebar parts.Handlebar
}

// Static readings worked from the manual workshop log, in millimeters in
// StaticWorld (Phase 3 in docs/fit-audit/fenrir-measurements.md).
const (
	// BRP and the hand-grip point (80 mm inward from each cut bar end) from BB.
	fenrirStaticBrpXMm  = -222.1
	fenrirStaticBrpYMm  = 725.4
	fenrirStaticGripXMm = 444.5
	fenrirStaticGripYMm = 748.8

	// Side-view displacement from bar clamp center to the hand-grip point.
	fenrirStaticClampToGripXMm = -57.7
	fenrirStaticClampToGripYMm = 36.0
)

// The bike as measured.
const (
	// Fork: 110 mm RockShox SID resting about 6 mm short of its published
	// 521 mm axle to crown (Phase 3), with 16 mm of seated sag (Phase 1) and the
	// published 44 mm offset.
	fenrirForkA2cMm     = 515.0
	fenrirForkRakeMm    = 44.0
	fenrirForkSeatedSag = 16.0
	// EC44 lower cup stack: an estimate.
	fenrirLowerCupStackMm = 12.0
	// Upper headset bearing and dust cover stack: illustrative.
	fenrirUpperStackMm = 11.0
	// Equal front and rear wheel radius: illustrative 29" × 2.4".
	fenrirWheelRadiusMm = 372.0
)

// Fenrir2026_11_30 returns the 2026-11-30 Fenrir session, moving each static
// reading into DynamicWorld with the body that carries it: the hand grip and
// the clamp-to-grip displacement ride on the frame, and BRP also moves with the
// seatpost's sag.
func Fenrir2026_11_30() FenrirSession {
	session, err := fenrirSession()
	if err != nil {
		panic(fmt.Sprintf("measurements: invalid 2026-11-30 Fenrir session: %v", err))
	}
	return session
}

func fenrirSession() (FenrirSession, error) {
	post, err := fenrirSeatpost()
	if err != nil {
		return FenrirSession{}, err
	}
	frameset, err := fenrirFrameset()
	if err != nil {
		return FenrirSession{}, err
	}
	transfer, err := assembly.NewStaticTransfer(frameset, post)
	if err != nil {
		return FenrirSession{}, err
	}
	bar, err := parts.NewHandlebar(transfer.FrameVector(
		pose.NewVector(bounds.StaticWorld, fenrirStaticClampToGripXMm, fenrirStaticClampToGripYMm)))
	if err != nil {
		return FenrirSession{}, err
	}
	return FenrirSession{
		Fit: FitLandmarks{
			BRP:      transfer.SaddlePoint(pose.NewPoint(bounds.StaticWorld, fenrirStaticBrpXMm, fenrirStaticBrpYMm)),
			HandGrip: transfer.FramePoint(pose.NewPoint(bounds.StaticWorld, fenrirStaticGripXMm, fenrirStaticGripYMm)),
		},
		Handlebar: bar,
	}, nil
}

// fenrirFrameset is the size L frame with its Tuning Chip in the rear position,
// with the fork, headset, and wheels installed during the session.
func fenrirFrameset() (*assembly.Frameset, error) {
	cup := parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: fenrirLowerCupStackMm}
	// Rear-position chart: Otso's published tube lengths, 450 mm chainstay,
	// 72 mm BB drop and maximum insertion, with reach, stack, and both angles
	// derived from the published middle position
	// (internal/catalog/frame_otso_fenrir_stainless.md).
	frame, err := parts.NewFrame(parts.FrameDimensions{
		ReachMm:            426.200,
		StackMm:            643.196,
		HeadTubeAngleDeg:   67.8395,
		HeadTubeLengthMm:   140,
		SeatTubeAngleDeg:   74.8395,
		SeatTubeLengthMm:   490,
		BbDropMm:           72,
		ChainstayMm:        450,
		LowerBore:          parts.Bore44Pressed,
		DefaultLowerCup:    cup,
		MaxPostInsertionMm: 290,
	})
	if err != nil {
		return nil, err
	}
	fork, err := parts.NewSuspensionFork(fenrirForkA2cMm, fenrirForkRakeMm, parts.Travel110,
		parts.PhysicalSteererTapered, fenrirForkSeatedSag/parts.Travel110.Mm()*100)
	if err != nil {
		return nil, err
	}
	return assembly.MateFrameset(frame, cup, fenrirUpperStackMm, fork,
		assembly.WheelSetup{RadiusMm: fenrirWheelRadiusMm})
}

// fenrirSeatpost is the installed Redshift ShockStop PRO 27.2 × 350 mm. Its
// 20% sag step is a model assumption taken from Redshift's linkage, not a
// session reading
// (internal/catalog/seatpost_redshift_shockstop_pro.md).
func fenrirSeatpost() (parts.LinkagePost, error) {
	return parts.NewLinkagePost(
		350.0, // total length
		100.0, // minimum insertion
		250.0, // maximum insertion: illustrative
		7.0,   // published rest setback
		30.0,  // rail clamp length: illustrative
		// 4.3 mm down the shaft and 5.5 mm rearward.
		pose.NewVector(parts.SeatpostLocal, -4.3, 5.5),
	)
}
