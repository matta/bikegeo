// The 2026-11-30 Fenrir workshop session on Matt's Otso Fenrir Stainless: the
// bike as it was measured, its solved static landmarks, and their transfer
// into DynamicWorld.

package measurements

import (
	"fmt"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
)

// FenrirSession is what the Fenrir workshop session says about Matt's fit as
// ridden on that bike.
type FenrirSession struct {
	// Fit holds the measured BRP and HandGrip, transferred into DynamicWorld.
	Fit FitLandmarks
	// StaticFit holds the same BRP and HandGrip in StaticWorld, as surveyed.
	StaticFit FitLandmarks
	// FitUncertainty is the 1σ uncertainty of each Fit coordinate.
	FitUncertainty FitUncertainty
	// Handlebar is the Tumbleweed Persuader 20° as clamped on the bike.
	Handlebar parts.Handlebar
	// Seatpost is the installed Redshift ShockStop PRO 27.2 × 350 mm with the
	// FAIR Drop Best adapter, from its bench readings.
	Seatpost parts.LinkagePost
	// ForkStaticA2cMm and ForkRakeMm are the installed 110 mm RockShox SID as
	// it rests on the bike: the survey's solved axle to crown and the
	// published offset.
	ForkStaticA2cMm float64
	ForkRakeMm      float64
}

// Static landmarks solved by the converged least-squares survey of every
// workshop reading (go run ./cmd/geosolve fenrir), in millimeters in
// StaticWorld. Each is within about ±1.7 mm at 1σ
// (docs/fit-audit/fenrir-measurements.md).
const (
	// BRP and the hand-grip point (80 mm inward from each cut bar end) from BB.
	fenrirStaticBrpXMm  = -221.39
	fenrirStaticBrpYMm  = 725.33
	fenrirStaticGripXMm = 444.30
	fenrirStaticGripYMm = 748.65

	// Side-view displacement from bar clamp center to the hand-grip point.
	fenrirStaticClampToGripXMm = -58.68
	fenrirStaticClampToGripYMm = 35.99
)

// 1σ uncertainty of the measured landmarks, in millimeters. The survey alone
// gives BRP (±1.58, ±0.72); BRP's values add, in quadrature, 2.5 mm fore-aft
// and 0.25 mm of height for how repeatably the jig lands on the soft saddle
// (Matt's 2–3 mm estimate read as a 1σ of 2.5 mm, and the saddle's roughly
// 0.1 surface slope near BRP). The dynamic positions carry the same values;
// they leave out the uncertainty of the seatpost's inferred sag step
// (docs/RIDER_FIT.md).
const (
	fenrirBrpSigmaXMm  = 2.96
	fenrirBrpSigmaYMm  = 0.76
	fenrirGripSigmaXMm = 1.68
	fenrirGripSigmaYMm = 1.27
)

// The bike as measured.
const (
	// Fork: 110 mm RockShox SID resting 6.5 mm short of its published 521 mm
	// axle to crown (the survey's solved resting length), with 16 mm of seated
	// sag (Phase 1) and the published 44 mm offset.
	fenrirForkA2cMm     = 514.50
	fenrirForkRakeMm    = 44.0
	fenrirForkSeatedSag = 16.0
	// Wolf Tooth Premium/Performance EC44/40 published assembled lower stack,
	// from the bare head tube face to the fork crown-race seat
	// (internal/catalog/lower_cups.md). Matches the survey's frameset
	// (internal/survey/fenrir/fenrir.go). The 11 mm reading (HM81 − HM80) is
	// the visible cup projection to the cup's bottom face, excluding the crown
	// race, so it is shorter than the assembled stack by design.
	fenrirLowerCupStackMm = 12.25
	// Equal front and rear wheel radius: illustrative 29" × 2.4".
	fenrirWheelRadiusMm = 372.0
)

// Fenrir2026_11_30 returns the 2026-11-30 Fenrir workshop session (readings
// taken 2026-11-29 through 2026-12-01), moving each static landmark into
// DynamicWorld with the body that carries it: the hand grip and the
// clamp-to-grip displacement ride on the frame, and BRP also moves with the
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
		bounds.UnsafeStaticVector(fenrirStaticClampToGripXMm, fenrirStaticClampToGripYMm)))
	if err != nil {
		return FenrirSession{}, err
	}
	return FenrirSession{
		Fit: FitLandmarks{
			BRP:      transfer.SaddlePoint(bounds.UnsafeStaticPoint(fenrirStaticBrpXMm, fenrirStaticBrpYMm)),
			HandGrip: transfer.FramePoint(bounds.UnsafeStaticPoint(fenrirStaticGripXMm, fenrirStaticGripYMm)),
		},
		StaticFit: FitLandmarks{
			BRP:      bounds.UnsafeStaticPoint(fenrirStaticBrpXMm, fenrirStaticBrpYMm),
			HandGrip: bounds.UnsafeStaticPoint(fenrirStaticGripXMm, fenrirStaticGripYMm),
		},
		FitUncertainty: FitUncertainty{
			BrpXMm:  fenrirBrpSigmaXMm,
			BrpYMm:  fenrirBrpSigmaYMm,
			GripXMm: fenrirGripSigmaXMm,
			GripYMm: fenrirGripSigmaYMm,
		},
		Handlebar:       bar,
		Seatpost:        post,
		ForkStaticA2cMm: fenrirForkA2cMm,
		ForkRakeMm:      fenrirForkRakeMm,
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
	return assembly.MateFrameset(frame, cup, parts.DefaultUpperStackMm, fork,
		assembly.WheelSetup{RadiusMm: fenrirWheelRadiusMm})
}

// Redshift ShockStop PRO shaft and linkage constants shared between the stock
// post in the catalog and Matt's Drop Best assembly.
const (
	// ShockStopMinInsertionMm is the minimum insertion matching the 100 mm
	// Cane Creek ST27316 shim (published).
	ShockStopMinInsertionMm = 100.0
	// ShockStopSagAlongShaftMm and ShockStopSagRearwardMm are the
	// parallelogram linkage's chord at 20% of its 35 mm travel, in
	// SeatpostLocal (+X up the shaft, +Y rearward perpendicular to it),
	// inferred from Redshift's dimension photo. The head translates without
	// tilting, so everything clamped to it moves by this step.
	ShockStopSagAlongShaftMm = -4.3
	ShockStopSagRearwardMm   = 5.5
)

// FenrirSeatpost returns the installed Redshift ShockStop PRO 27.2 × 350 mm
// with the FAIR Drop Best bolted onto the linkage head in place of Redshift's
// clamp, from the 2026-11-24 bench readings
// (internal/catalog/seatpost_redshift_shockstop_pro_drop_best.md). Both the
// catalog entry and the 2026-11-30 session transfer (which uses its sag step,
// internal/catalog/seatpost_redshift_shockstop_pro.md) read from here.
func FenrirSeatpost() parts.LinkagePost {
	post, err := fenrirSeatpost()
	if err != nil {
		panic(fmt.Sprintf("measurements: invalid Fenrir Drop Best seatpost: %v", err))
	}
	return post
}

func fenrirSeatpost() (parts.LinkagePost, error) {
	return parts.NewLinkagePost(
		357.0,                    // measured (2026-11-24): shaft bottom to rail-clamp center, along the shaft
		ShockStopMinInsertionMm,  // published: matches the 100 mm Cane Creek ST27316 shim
		260.0,                    // published: Redshift's 350 mm drawing, shaft bottom to linkage flare
		37.1,                     // derived from 2026-11-24 bench readings: rail-clamp center behind the shaft centerline
		43.0,                     // measured (2026-12-05): rail clamp length along the rails
		ShockStopSagAlongShaftMm, // inferred: sag along the shaft, 4.3 mm down
		ShockStopSagRearwardMm,   // inferred: sag rearward, perpendicular to the shaft
	)
}
