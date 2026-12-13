// The 2026-11-30 Fenrir workshop session on Matt's Otso Fenrir Stainless: the
// bike as it was measured, its solved static landmarks, and their transfer
// into DynamicWorld.

package measurements

import (
	"fmt"
	"sync"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/partdata"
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
	Seatpost parts.Seatpost
	// ForkStaticA2cMm and ForkRakeMm are the installed 110 mm RockShox SID as
	// it rests on the bike: the survey's solved axle to crown and the
	// published offset.
	ForkStaticA2cMm float64
	ForkRakeMm      float64
}

var loadFenrirSession = sync.OnceValues(fenrirSession)

// CheckFenrir validates the survey and its recorded physical setup.
func CheckFenrir() error {
	_, err := loadFenrirSession()
	return err
}

// Fenrir2026_11_30 returns the 2026-11-30 Fenrir workshop session (readings
// taken 2026-11-29 through 2026-12-01), moving each static landmark into
// DynamicWorld with the body that carries it: the hand grip and the
// clamp-to-grip displacement ride on the frame, and BRP also moves with the
// seatpost's sag.
func Fenrir2026_11_30() FenrirSession {
	session, err := loadFenrirSession()
	if err != nil {
		panic(fmt.Sprintf("measurements: invalid 2026-11-30 Fenrir session: %v", err))
	}
	return session
}

func fenrirSession() (FenrirSession, error) {
	record, err := loadFenrir()
	if err != nil {
		return FenrirSession{}, err
	}
	post, err := fenrirSeatpost()
	if err != nil {
		return FenrirSession{}, err
	}
	frameset, err := fenrirFrameset(record)
	if err != nil {
		return FenrirSession{}, err
	}
	transfer, err := assembly.NewStaticTransfer(frameset, post)
	if err != nil {
		return FenrirSession{}, err
	}
	bar, err := parts.NewHandlebar(transfer.FrameVector(
		bounds.UnsafeStaticVector(record.ClampToGrip.XMm, record.ClampToGrip.YMm)))
	if err != nil {
		return FenrirSession{}, err
	}
	return FenrirSession{
		Fit: FitLandmarks{
			BRP:      transfer.SaddlePoint(bounds.UnsafeStaticPoint(record.StaticBRP.XMm, record.StaticBRP.YMm)),
			HandGrip: transfer.FramePoint(bounds.UnsafeStaticPoint(record.StaticGrip.XMm, record.StaticGrip.YMm)),
		},
		StaticFit: FitLandmarks{
			BRP:      bounds.UnsafeStaticPoint(record.StaticBRP.XMm, record.StaticBRP.YMm),
			HandGrip: bounds.UnsafeStaticPoint(record.StaticGrip.XMm, record.StaticGrip.YMm),
		},
		FitUncertainty:  record.FitUncertainty,
		Handlebar:       bar,
		Seatpost:        post,
		ForkStaticA2cMm: record.RestingForkA2cMm,
		ForkRakeMm:      *record.ForkRakeMm,
	}, nil
}

// fenrirFrameset is the size L frame with its Tuning Chip in the rear position,
// with the fork, headset, and wheels installed during the session.
func fenrirFrameset(record fenrirFileRecord) (*assembly.Frameset, error) {
	cup := parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: record.LowerCupStackMm}
	// Rear-position chart: Otso's published tube lengths, 450 mm chainstay,
	// 72 mm BB drop and maximum insertion, with reach, stack, and both angles
	// derived from the published middle position
	// (internal/catalog/frame_otso_fenrir_stainless.md).
	frame, err := parts.NewFrame(parts.FrameDimensions{
		ReachMm:            record.Frame.ReachMm,
		StackMm:            record.Frame.StackMm,
		HeadTubeAngleDeg:   record.Frame.HeadTubeAngleDeg,
		HeadTubeLengthMm:   record.Frame.HeadTubeLengthMm,
		SeatTubeAngleDeg:   record.Frame.SeatTubeAngleDeg,
		SeatTubeLengthMm:   record.Frame.SeatTubeLengthMm,
		BbDropMm:           record.Frame.BbDropMm,
		ChainstayMm:        record.Frame.ChainstayMm,
		LowerBore:          parts.Bore44Pressed,
		DefaultLowerCup:    cup,
		MaxPostInsertionMm: record.Frame.MaxPostInsertionMm,
	})
	if err != nil {
		return nil, err
	}
	fork, err := parts.NewSuspensionFork(record.RestingForkA2cMm, *record.ForkRakeMm, parts.Travel110,
		parts.PhysicalSteererTapered, record.SeatedForkSagMm/parts.Travel110.Mm()*100)
	if err != nil {
		return nil, err
	}
	equipment, err := partdata.Components()
	if err != nil {
		return nil, err
	}
	return assembly.MateFrameset(frame, cup, equipment.UpperStackMm, fork,
		assembly.WheelSetup{RadiusMm: equipment.WheelRadiusMm})
}

// FenrirSeatpost returns the Redshift ShockStop with the Drop Best adapter
// installed during the survey.
func FenrirSeatpost() parts.Seatpost {
	post, err := fenrirSeatpost()
	if err != nil {
		panic(err)
	}
	return post
}

// FenrirSeatpostID identifies the seatpost installed during the workshop session.
const FenrirSeatpostID = "redshift_shockstop_pro_drop_best"

func fenrirSeatpost() (parts.Seatpost, error) {
	const id = FenrirSeatpostID
	record, ok, err := partdata.SeatpostByID(id)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, &datafile.Error{File: "seatposts.toml", Field: "seatposts.id", Err: fmt.Errorf("missing surveyed seatpost %q", id)}
	}
	return record.Part, nil
}
