package assembly_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

func fenrirSizeLFrame() testFrameSetup {
	return testFrameSetup{
		ReachMm:            428.0,
		StackMm:            642.0,
		HeadTubeAngleDeg:   68.25,
		SeatTubeAngleDeg:   75.25,
		HeadTubeLengthMm:   140.0,
		BbDropMm:           72.0,
		ChainstayMm:        450.0,
		SeatTubeLengthMm:   490.0,
		MaxPostInsertionMm: 290.0,
		LowerBore:          parts.Bore44Pressed,
		DefaultLowerCup:    parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12.0},
	}
}

func fenrirWheels() assembly.WheelSetup {
	return assembly.WheelSetup{RadiusMm: 372.0}
}

func fenrirBasisCup() parts.LowerCupSetup {
	return parts.LowerCupSetup{Standard: parts.LowerCupBareHeadTube, StackMm: 0.0}
}

func fenrirEc44Cup() parts.LowerCupSetup {
	return parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12.0}
}

func TestPlaceFramesetBasisForkAndInvariants(t *testing.T) {
	frame := fenrirSizeLFrame()
	basisCup := fenrirBasisCup()
	wheels := fenrirWheels()
	basisFork := testForkSetup{
		Spec: testForkSpec{
			StaticA2cMm: 495.0,
			Travel:      parts.TravelRigid,
			RakeMm:      54.0,
			Steerer:     parts.SteererBasis,
		},
		SagPct: 0.0,
	}

	placed, err := placeFrameset(frame, basisCup, basisFork, wheels)
	if err != nil {
		t.Fatalf("PlaceFrameset: %v", err)
	}

	assertNear(t, "BB.X", placed.BB.Origin().X(), 0, 1e-12)
	assertNear(t, "BB.Y", placed.BB.Origin().Y(), 0, 1e-12)
	assertNear(t, "axle Y delta", placed.FrontAxle.Origin().Y()-placed.RearAxle.Origin().Y(), 0, 1e-9)

	assertNear(t, "contact Y delta", placed.FrontTireContact.Origin().Y()-placed.RearTireContact.Origin().Y(), 0, 1e-9)
	assertNear(t, "rear contact X", placed.RearTireContact.Origin().X(), placed.RearAxle.Origin().X(), 1e-9)
	assertNear(t, "front contact X", placed.FrontTireContact.Origin().X(), placed.FrontAxle.Origin().X(), 1e-9)
	assertNear(t, "rear wheel radius", placed.RearAxle.Origin().DistanceTo(placed.RearTireContact.Origin()), wheels.RadiusMm, 1e-9)
	assertNear(t, "front wheel radius", placed.FrontAxle.Origin().DistanceTo(placed.FrontTireContact.Origin()), wheels.RadiusMm, 1e-9)
	assertNear(t, "contact span equals axle wheelbase", placed.RearTireContact.Origin().DistanceTo(placed.FrontTireContact.Origin()), placed.RearAxle.Origin().DistanceTo(placed.FrontAxle.Origin()), 1e-9)
	assertNear(t, "BB height above ground", placed.BB.Origin().Y()-placed.RearTireContact.Origin().Y(), wheels.RadiusMm-placed.RearAxle.Origin().Y(), 1e-9)

	if !near(float64(placed.PitchDeg()), 0, 0.2) {
		t.Fatalf("basis fork pitch = %.4f°, want near 0°", placed.PitchDeg())
	}
	assertNear(t, "leveled HTA", float64(placed.LeveledHeadTubeAngleDeg()), float64(frame.HeadTubeAngleDeg-placed.PitchDeg()), 1e-12)
	assertNear(t, "leveled STA", float64(placed.LeveledSeatTubeAngleDeg()), float64(frame.SeatTubeAngleDeg-placed.PitchDeg()), 1e-12)
	const publishedWheelbaseMm = 1158.0
	assertNear(t, "basis wheelbase", placed.WheelbaseMm(), publishedWheelbaseMm, 1.5)
	assertNear(t, "leveled BB drop", placed.LeveledBbDropMm(), placed.RearAxle.Origin().Y()-placed.BB.Origin().Y(), 1e-12)

	assertNear(t, "chainstay", placed.BB.Origin().DistanceTo(placed.RearAxle.Origin()), frame.ChainstayMm, 1e-9)
	assertNear(t, "head tube length", placed.HeadTubeTop.Origin().DistanceTo(placed.HeadTubeBottom.Origin()), frame.HeadTubeLengthMm, 1e-9)
	assertNear(t, "lower cup", placed.HeadTubeBottom.Origin().DistanceTo(placed.LowerCupBottom.Origin()), basisCup.StackMm, 1e-9)
	assertNear(t, "fork A2C", placed.LowerCupBottom.Origin().DistanceTo(placed.ForkSteererBase.Origin()), basisFork.EffectiveA2cMm(), 1e-9)
	assertNear(t, "fork rake", placed.ForkSteererBase.Origin().DistanceTo(placed.FrontAxle.Origin()), basisFork.Spec.RakeMm, 1e-9)
	assertNear(t, "seat tube length", placed.BB.Origin().DistanceTo(placed.SeatTubeTop.Origin()), frame.SeatTubeLengthMm, 1e-9)

	assertNear(t, "SeatAxis.X", placed.SeatAxis.Origin().X(), 0, 1e-12)
	assertNear(t, "SeatAxis.Y", placed.SeatAxis.Origin().Y(), 0, 1e-12)
	assertNear(t, "SeatAxis.Heading == SeatTubeTop.Heading", float64(placed.SeatAxis.HeadingDeg()), float64(placed.SeatTubeTop.HeadingDeg()), 1e-12)
	assertNear(t, "SeatAxis to SeatTubeTop", placed.SeatAxis.Origin().DistanceTo(placed.SeatTubeTop.Origin()), frame.SeatTubeLengthMm, 1e-9)
	assertNear(t, "SeatAxis.Heading == BB.Heading + 180 - STA", float64(placed.SeatAxis.HeadingDeg()), float64(placed.BB.HeadingDeg()+(180.0-frame.SeatTubeAngleDeg)), 1e-12)
}

func TestPlaceFramesetInstalledForkPitchAndLeveling(t *testing.T) {
	frame := fenrirSizeLFrame()
	ec44Cup := fenrirEc44Cup()
	wheels := fenrirWheels()

	fox34Spec := testForkSpec{
		StaticA2cMm: 530.0,
		Travel:      parts.Travel120,
		RakeMm:      44.0,
		Steerer:     parts.SteererTapered,
	}
	fork20 := testForkSetup{Spec: fox34Spec, SagPct: 20.0}
	assertNear(t, "resolved A2C at 20% sag", fork20.EffectiveA2cMm(), 506.0, 1e-9)

	placed, err := placeFrameset(frame, ec44Cup, fork20, wheels)
	if err != nil {
		t.Fatalf("PlaceFrameset: %v", err)
	}

	assertNear(t, "axle Y delta", placed.FrontAxle.Origin().Y()-placed.RearAxle.Origin().Y(), 0, 1e-9)
	assertNear(t, "contact Y delta", placed.FrontTireContact.Origin().Y()-placed.RearTireContact.Origin().Y(), 0, 1e-9)
	assertNear(t, "rear wheel radius", placed.RearAxle.Origin().DistanceTo(placed.RearTireContact.Origin()), wheels.RadiusMm, 1e-9)
	assertNear(t, "front wheel radius", placed.FrontAxle.Origin().DistanceTo(placed.FrontTireContact.Origin()), wheels.RadiusMm, 1e-9)
	if placed.PitchDeg() <= 0 {
		t.Fatalf("frame pitch = %.4f°, want > 0° for taller front end", placed.PitchDeg())
	}
	assertNear(t, "leveled HTA", float64(placed.LeveledHeadTubeAngleDeg()), float64(frame.HeadTubeAngleDeg-placed.PitchDeg()), 1e-12)
	assertNear(t, "leveled STA", float64(placed.LeveledSeatTubeAngleDeg()), float64(frame.SeatTubeAngleDeg-placed.PitchDeg()), 1e-12)
	assertNear(t, "fork A2C", placed.LowerCupBottom.Origin().DistanceTo(placed.ForkSteererBase.Origin()), 506.0, 1e-9)
	assertNear(t, "lower cup", placed.HeadTubeBottom.Origin().DistanceTo(placed.LowerCupBottom.Origin()), 12.0, 1e-9)

	fork30 := testForkSetup{Spec: fox34Spec, SagPct: 30.0}
	assertNear(t, "resolved A2C at 30% sag", fork30.EffectiveA2cMm(), 494.0, 1e-9)
	placedMoreSag, err := placeFrameset(frame, ec44Cup, fork30, wheels)
	if err != nil {
		t.Fatalf("PlaceFrameset 30%% sag: %v", err)
	}
	assertNear(t, "fork A2C at 30% sag", placedMoreSag.LowerCupBottom.Origin().DistanceTo(placedMoreSag.ForkSteererBase.Origin()), 494.0, 1e-9)
	if placedMoreSag.PitchDeg() >= placed.PitchDeg() {
		t.Fatalf("30%% sag pitch = %.4f°, want < 20%% sag pitch %.4f°", placedMoreSag.PitchDeg(), placed.PitchDeg())
	}
	bbHeight20 := placed.BB.Origin().Y() - placed.RearTireContact.Origin().Y()
	bbHeight30 := placedMoreSag.BB.Origin().Y() - placedMoreSag.RearTireContact.Origin().Y()
	if bbHeight20 <= bbHeight30 {
		t.Fatalf("20%% sag BB height %.4f mm, want > 30%% sag BB height %.4f mm", bbHeight20, bbHeight30)
	}
}

func TestPlaceFramesetAndForkSpecRejectInvalidInputs(t *testing.T) {
	frame := fenrirSizeLFrame()
	ec44Cup := fenrirEc44Cup()
	fork := testForkSetup{
		Spec: testForkSpec{StaticA2cMm: 495, RakeMm: 54, Steerer: parts.SteererTapered},
	}
	wheels := fenrirWheels()

	badFrame := frame
	badFrame.ChainstayMm = 70
	if _, err := placeFrameset(badFrame, ec44Cup, fork, wheels); err == nil {
		t.Fatal("expected error when chainstay <= BB drop")
	}

	for _, badWheels := range []assembly.WheelSetup{
		{RadiusMm: 0},
		{RadiusMm: -10},
		{RadiusMm: math.NaN()},
	} {
		if _, err := placeFrameset(frame, ec44Cup, fork, badWheels); err == nil {
			t.Fatalf("expected error for WheelSetup %+v", badWheels)
		}
	}

	straightFork := fork
	straightFork.Spec.Steerer = parts.SteererStraight118
	for _, validCup := range []parts.LowerCupSetup{
		{Standard: parts.LowerCupZS44, StackMm: 0},
		{Standard: parts.LowerCupZS44, StackMm: 2},
	} {
		if _, err := placeFrameset(frame, validCup, straightFork, wheels); err != nil {
			t.Fatalf("expected valid LowerCupSetup %+v to pass, got %v", validCup, err)
		}
	}

	inputCases := []struct {
		name      string
		lowerCup  parts.LowerCupSetup
		fork      testForkSetup
		wantField bounds.InputField
	}{
		{"zero static A2C", ec44Cup, testForkSetup{Spec: testForkSpec{StaticA2cMm: 0, RakeMm: 54, Steerer: parts.SteererTapered}}, bounds.InputForkA2c},
		{"negative travel", ec44Cup, testForkSetup{Spec: testForkSpec{StaticA2cMm: 506, Travel: -10, RakeMm: 44, Steerer: parts.SteererTapered}}, ""},
		{"unsupported 115mm travel", ec44Cup, testForkSetup{Spec: testForkSpec{StaticA2cMm: 506, Travel: 115, RakeMm: 44, Steerer: parts.SteererTapered}}, ""},
		{"unsupported 140mm travel", ec44Cup, testForkSetup{Spec: testForkSpec{StaticA2cMm: 551, Travel: 140, RakeMm: 44, Steerer: parts.SteererTapered}}, ""},
		{"unsupported 150mm travel", ec44Cup, testForkSetup{Spec: testForkSpec{StaticA2cMm: 561, Travel: 150, RakeMm: 44, Steerer: parts.SteererTapered}}, ""},
		{"NaN rake", ec44Cup, testForkSetup{Spec: testForkSpec{StaticA2cMm: 506, RakeMm: math.NaN(), Steerer: parts.SteererTapered}}, ""},
		{"negative sag", ec44Cup, testForkSetup{Spec: testForkSpec{StaticA2cMm: 506, Travel: parts.Travel100, RakeMm: 44, Steerer: parts.SteererTapered}, SagPct: -5}, bounds.InputForkSag},
		{"sag over 100%", ec44Cup, testForkSetup{Spec: testForkSpec{StaticA2cMm: 506, Travel: parts.Travel100, RakeMm: 44, Steerer: parts.SteererTapered}, SagPct: 105}, bounds.InputForkSag},
		{"non-zero sag on rigid fork", ec44Cup, testForkSetup{Spec: testForkSpec{StaticA2cMm: 495, Travel: parts.TravelRigid, RakeMm: 54, Steerer: parts.SteererTapered}, SagPct: 20}, bounds.InputForkSag},
		{"non-positive effective A2C", ec44Cup, testForkSetup{Spec: testForkSpec{StaticA2cMm: 80, Travel: parts.Travel100, RakeMm: 44, Steerer: parts.SteererTapered}, SagPct: 90}, bounds.InputForkA2c},
		{"basis fork with travel at 0% sag", fenrirBasisCup(), testForkSetup{Spec: testForkSpec{StaticA2cMm: 506, Travel: parts.Travel100, RakeMm: 44, Steerer: parts.SteererBasis}, SagPct: 0}, ""},
		{"basis fork with travel and sag", fenrirBasisCup(), testForkSetup{Spec: testForkSpec{StaticA2cMm: 506, Travel: parts.Travel100, RakeMm: 44, Steerer: parts.SteererBasis}, SagPct: 20}, ""},
		{"basis fork with zero travel and non-zero sag", fenrirBasisCup(), testForkSetup{Spec: testForkSpec{StaticA2cMm: 495, Travel: parts.TravelRigid, RakeMm: 54, Steerer: parts.SteererBasis}, SagPct: 20}, bounds.InputForkSag},
		{"missing lower cup standard", parts.LowerCupSetup{}, fork, bounds.InputLowerCup},
		{"unknown lower cup standard", parts.LowerCupSetup{Standard: "EC99", StackMm: 12}, fork, bounds.InputLowerCup},
		{"EC44 zero stack", parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 0}, fork, bounds.InputLowerCup},
		{"EC44 negative stack", parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: -1}, fork, bounds.InputLowerCup},
		{"EC34 zero stack", parts.LowerCupSetup{Standard: parts.LowerCupEC34, StackMm: 0}, fork, bounds.InputLowerCup},
		{"BareHeadTube non-zero stack", parts.LowerCupSetup{Standard: parts.LowerCupBareHeadTube, StackMm: 12}, fork, bounds.InputLowerCup},
		{"IS52 negative stack", parts.LowerCupSetup{Standard: parts.LowerCupIS52, StackMm: -1}, fork, bounds.InputLowerCup},
		{"ZS44 negative stack", parts.LowerCupSetup{Standard: parts.LowerCupZS44, StackMm: -1}, fork, bounds.InputLowerCup},
		{"NaN lower cup stack", parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: math.NaN()}, fork, bounds.InputLowerCup},
	}
	for _, tc := range inputCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := placeFrameset(frame, tc.lowerCup, tc.fork, wheels)
			if err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			var inputErr *bounds.InputError
			if tc.wantField != "" {
				if !errors.As(err, &inputErr) || inputErr.Field != tc.wantField {
					t.Fatalf("error = %v, want InputError with field %q", err, tc.wantField)
				}
			} else if errors.As(err, &inputErr) {
				t.Fatalf("unexpected InputError tag %q on %v", inputErr.Field, err)
			}
		})
	}
}

// TestPlaceFramesetHandCalculatedFrontEnd checks the direction and sign of
// every step of the front-end chain on a frame solvable by hand: a 60° head
// tube, with the BB drop chosen so the axles are already level in FrameLocal.
func TestPlaceFramesetHandCalculatedFrontEnd(t *testing.T) {
	// From BB, with (cos 60°, sin 60°) = (0.5, 0.8660254037844386):
	//   head tube top     (400, 600)
	//   head tube bottom  top + 100 × (0.5, −0.866) = (450, 513.397460)
	//   lower cup bottom  + 10 × (0.5, −0.866)      = (455, 504.737206)
	//   steerer base      + 490 × (0.5, −0.866)     = (700, 80.384758)
	//   front axle        + 40 × (0.866, 0.5)       = (734.641016, 100.384758)
	//   rear axle         (−√(450² − drop²), drop), drop = front axle height
	//   seat tube top     490 × (−cos 75°, sin 75°)
	//   trail             (372 × 0.5 − 40) / 0.866  = 168.586279
	const drop = 100.3847577293368
	frame := fenrirSizeLFrame()
	frame.ReachMm = 400
	frame.StackMm = 600
	frame.HeadTubeAngleDeg = 60
	frame.HeadTubeLengthMm = 100
	frame.SeatTubeAngleDeg = 75
	frame.SeatTubeLengthMm = 490
	frame.BbDropMm = drop
	frame.ChainstayMm = 450
	cup := parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 10}
	fork := testForkSetup{Spec: testForkSpec{StaticA2cMm: 490, RakeMm: 40, Steerer: parts.SteererTapered}}

	placed, err := placeFrameset(frame, cup, fork, assembly.WheelSetup{RadiusMm: 372})
	if err != nil {
		t.Fatalf("PlaceFrameset: %v", err)
	}

	assertNear(t, "pitch", float64(placed.PitchDeg()), 0, 1e-9)
	for _, tc := range []struct {
		name         string
		got          pose.Point
		wantX, wantY float64
	}{
		{"head tube top", placed.HeadTubeTop.Origin(), 400, 600},
		{"head tube bottom", placed.HeadTubeBottom.Origin(), 450, 513.397460},
		{"lower cup bottom", placed.LowerCupBottom.Origin(), 455, 504.737206},
		{"fork steerer base", placed.ForkSteererBase.Origin(), 700, 80.384758},
		{"front axle", placed.FrontAxle.Origin(), 734.641016, 100.384758},
		{"rear axle", placed.RearAxle.Origin(), -438.660347, 100.384758},
		{"seat tube top", placed.SeatTubeTop.Origin(), -126.821332, 473.303655},
	} {
		assertNear(t, tc.name+" X", tc.got.X(), tc.wantX, 1e-6)
		assertNear(t, tc.name+" Y", tc.got.Y(), tc.wantY, 1e-6)
	}
	assertNear(t, "trail", placed.TrailMm(), 168.586279, 1e-6)
}

func TestPlaceFramesetExactlyLevelPitch(t *testing.T) {
	frame := fenrirSizeLFrame()
	frame.HeadTubeAngleDeg = 90
	frame.StackMm = frame.HeadTubeLengthMm + 430 + frame.BbDropMm
	fork := testForkSetup{
		Spec: testForkSpec{StaticA2cMm: 430, Steerer: parts.SteererBasis},
	}

	leveled, err := placeFrameset(frame, fenrirBasisCup(), fork, fenrirWheels())
	if err != nil {
		t.Fatalf("PlaceFrameset: %v", err)
	}
	if pitch := leveled.PitchDeg(); pitch != 0 || math.Signbit(float64(pitch)) {
		t.Errorf("leveled.PitchDeg() = %v, want positive zero", pitch)
	}
}

func TestPlaceUnpitchedFrameset(t *testing.T) {
	frame := fenrirSizeLFrame()
	cup := fenrirBasisCup()
	wheels := fenrirWheels()
	basisFork := testForkSetup{
		Spec: testForkSpec{StaticA2cMm: 495.0, RakeMm: 54.0, Steerer: parts.SteererBasis},
	}

	unpitched, err := placeUnpitchedFrameset(frame, cup, basisFork, wheels)
	if err != nil {
		t.Fatalf("PlaceUnpitchedFrameset: %v", err)
	}
	leveled, err := placeFrameset(frame, cup, basisFork, wheels)
	if err != nil {
		t.Fatalf("PlaceFrameset: %v", err)
	}

	if unpitched.PitchDeg() != 0 {
		t.Errorf("unpitched.PitchDeg() = %v, want exact 0", unpitched.PitchDeg())
	}
	assertNear(t, "unpitched.LevelingPitchDeg()", float64(unpitched.LevelingPitchDeg()), -0.010692172, 1e-9)
	assertNear(t, "leveled.PitchDeg() - unpitched.LevelingPitchDeg()", float64(leveled.PitchDeg()-unpitched.LevelingPitchDeg()), 0, 1e-12)
	assertNear(t, "leveled.LevelingPitchDeg()", float64(leveled.LevelingPitchDeg()), 0, 1e-12)
	assertNear(t, "axle rise", unpitched.RearAxle.Origin().VerticalOffsetTo(unpitched.FrontAxle.Origin()), 0.22, 0.005)
	assertNear(t, "wheelbase mismatch", (unpitched.FrontAxle.Origin().X()-unpitched.RearAxle.Origin().X())-1158.0, -0.34, 0.005)
	assertNear(t, "rear contact X", unpitched.RearTireContact.Origin().X(), unpitched.RearAxle.Origin().X(), 1e-9)
	assertNear(t, "rear contact Y", unpitched.RearTireContact.Origin().Y(), unpitched.RearAxle.Origin().Y()-wheels.RadiusMm, 1e-9)
	assertNear(t, "front contact X", unpitched.FrontTireContact.Origin().X(), unpitched.FrontAxle.Origin().X(), 1e-9)
	assertNear(t, "front contact Y", unpitched.FrontTireContact.Origin().Y(), unpitched.FrontAxle.Origin().Y()-wheels.RadiusMm, 1e-9)
	assertNear(t, "BB to FrontAxle distance", leveled.BB.Origin().DistanceTo(leveled.FrontAxle.Origin()), unpitched.BB.Origin().DistanceTo(unpitched.FrontAxle.Origin()), 1e-9)
	assertNear(t, "FrontAxle heading delta", float64(leveled.FrontAxle.HeadingDeg()-unpitched.FrontAxle.HeadingDeg()), -0.010692172, 1e-9)

	installedFork := testForkSetup{
		Spec:   testForkSpec{StaticA2cMm: 530.0, Travel: parts.Travel120, RakeMm: 44.0, Steerer: parts.SteererTapered},
		SagPct: 20.0,
	}
	installed, err := placeFrameset(frame, fenrirEc44Cup(), installedFork, wheels)
	if err != nil {
		t.Fatalf("PlaceFrameset installed: %v", err)
	}
	assertNear(t, "installed.PitchDeltaDeg(leveled)", float64(installed.PitchDeltaDeg(leveled)), 1.241315762, 1e-9)
	if leveled.PitchDeltaDeg(leveled) != 0 {
		t.Errorf("leveled.PitchDeltaDeg(leveled) = %v, want exact 0", leveled.PitchDeltaDeg(leveled))
	}

	for _, tc := range []struct {
		name string
		cup  parts.LowerCupSetup
		fork testForkSetup
	}{
		{"basis fork A2C 0", cup, testForkSetup{Spec: testForkSpec{StaticA2cMm: 0, RakeMm: 54.0, Steerer: parts.SteererBasis}}},
		{"rake NaN", cup, testForkSetup{Spec: testForkSpec{StaticA2cMm: 495.0, RakeMm: math.NaN(), Steerer: parts.SteererBasis}}},
		{"missing lower cup standard", parts.LowerCupSetup{}, basisFork},
		{"bare head tube with 12 mm stack", parts.LowerCupSetup{Standard: parts.LowerCupBareHeadTube, StackMm: 12}, basisFork},
		{"EC44 with 0 mm stack", parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 0}, basisFork},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := placeUnpitchedFrameset(frame, tc.cup, tc.fork, wheels); err == nil {
				t.Errorf("PlaceUnpitchedFrameset(%s): expected error", tc.name)
			}
			if _, err := placeFrameset(frame, tc.cup, tc.fork, wheels); err == nil {
				t.Errorf("PlaceFrameset(%s): expected error", tc.name)
			}
		})
	}
}

// TestLowerHeadsetInWorldIsLowerHeadsetPort checks that LowerHeadsetInWorld is
// the lower headset port, not the steerer port: it maps LowerHeadsetLocal into
// the placement's world with its origin pose at HeadTubeBottom.
func TestLowerHeadsetInWorldIsLowerHeadsetPort(t *testing.T) {
	frameset, err := placeFrameset(
		fenrirSizeLFrame(),
		fenrirEc44Cup(),
		testForkSetup{Spec: testForkSpec{StaticA2cMm: 495, RakeMm: 54, Steerer: parts.SteererTapered}},
		fenrirWheels(),
	)
	if err != nil {
		t.Fatalf("PlaceFrameset: %v", err)
	}

	tf := frameset.LowerHeadsetInWorld
	world := frameset.BB.CoordinateSystem()
	if tf.Src() != parts.LowerHeadsetLocal || tf.Dst() != world {
		t.Fatalf("LowerHeadsetInWorld maps %s -> %s, want %s -> %s", tf.Src(), tf.Dst(), parts.LowerHeadsetLocal, world)
	}
	got, want := tf.PoseInDst(), frameset.HeadTubeBottom
	assertSamePoint(t, "LowerHeadsetInWorld origin", got.Origin(), want.Origin())
	assertNear(t, "LowerHeadsetInWorld heading", float64(got.HeadingDeg()), float64(want.HeadingDeg()), 1e-9)
}

func TestHeadsetPairingMatrixOnFrameset(t *testing.T) {
	type pairing struct {
		std      parts.LowerCupStandard
		bore     parts.LowerBore
		straight bool
		tapered  bool
	}
	matrix := []pairing{
		{parts.LowerCupEC34, parts.Bore34Pressed, true, false},
		{parts.LowerCupEC44, parts.Bore44Pressed, true, true},
		{parts.LowerCupZS44, parts.Bore44Pressed, true, false},
		{parts.LowerCupZS56, parts.Bore56Pressed, true, true},
		{parts.LowerCupIS42, parts.Bore42Integrated, true, false},
		{parts.LowerCupIS52, parts.Bore52Integrated, true, true},
	}
	bores := []parts.LowerBore{
		parts.Bore34Pressed, parts.Bore44Pressed, parts.Bore56Pressed,
		parts.Bore42Integrated, parts.Bore52Integrated,
	}
	wheels := fenrirWheels()
	place := func(bore parts.LowerBore, cup parts.LowerCupSetup, steerer parts.Steerer) error {
		frame := fenrirSizeLFrame()
		frame.LowerBore = bore
		for _, p := range matrix {
			if p.bore == bore {
				frame.DefaultLowerCup = parts.LowerCupSetup{Standard: p.std, StackMm: 12}
				break
			}
		}
		fork := testForkSetup{Spec: testForkSpec{StaticA2cMm: 495, RakeMm: 54, Steerer: steerer}}
		_, err := placeFrameset(frame, cup, fork, wheels)
		return err
	}
	for _, p := range matrix {
		cup := parts.LowerCupSetup{Standard: p.std, StackMm: 12}
		for _, bore := range bores {
			for _, steerer := range []parts.Steerer{parts.SteererStraight118, parts.SteererTapered, parts.SteererBasis} {
				want := bore == p.bore
				switch steerer {
				case parts.SteererStraight118:
					want = want && p.straight
				case parts.SteererTapered:
					want = want && p.tapered
				case parts.SteererBasis:
				}
				err := place(bore, cup, steerer)
				if want && err != nil {
					t.Errorf("%s on %s with %s steerer: %v", p.std, bore, steerer, err)
				}
				if !want {
					var inputErr *bounds.InputError
					if !errors.As(err, &inputErr) || inputErr.Field != bounds.InputLowerCup {
						t.Errorf("%s on %s with %s steerer: error = %v, want InputLowerCup", p.std, bore, steerer, err)
					}
				}
			}
		}
	}
}

func TestFrameDefaultLowerCupMustBePhysicalAndFitBore(t *testing.T) {
	for _, tc := range []struct {
		name string
		cup  parts.LowerCupSetup
	}{
		{"bare head tube", fenrirBasisCup()},
		{"wrong bore", parts.LowerCupSetup{Standard: parts.LowerCupIS52, StackMm: 0}},
		{"invalid stack", parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 0}},
	} {
		frame := fenrirSizeLFrame()
		frame.DefaultLowerCup = tc.cup
		fork := testForkSetup{Spec: testForkSpec{StaticA2cMm: 495, RakeMm: 54, Steerer: parts.SteererTapered}}
		var inputErr *bounds.InputError
		if _, err := placeFrameset(frame, fenrirEc44Cup(), fork, fenrirWheels()); !errors.As(err, &inputErr) || inputErr.Field != bounds.InputLowerCup {
			t.Errorf("%s: PlaceFrameset error = %v, want InputLowerCup", tc.name, err)
		}
	}
}

func TestMismatchedBasisCupFailsUnpitchedPlacement(t *testing.T) {
	frame := fenrirSizeLFrame()
	basisFork := testForkSetup{
		Spec: testForkSpec{StaticA2cMm: 495.0, RakeMm: 54.0, Steerer: parts.SteererBasis},
	}
	badCup := parts.LowerCupSetup{Standard: parts.LowerCupIS52, StackMm: 0}
	var inputErr *bounds.InputError
	if _, err := placeUnpitchedFrameset(frame, badCup, basisFork, fenrirWheels()); !errors.As(err, &inputErr) || inputErr.Field != bounds.InputLowerCup {
		t.Errorf("PlaceUnpitchedFrameset error = %v, want InputLowerCup", err)
	}
	if _, err := placeUnpitchedFrameset(frame, fenrirEc44Cup(), basisFork, fenrirWheels()); err != nil {
		t.Errorf("matching cup rejected: %v", err)
	}
}

const fenrirPostTotalMm = 400.0

func genericPostSpec(setbackMm float64) testSeatpostSpec {
	return testSeatpostSpec{
		TotalLengthMm: fenrirPostTotalMm, MaxInsertionMm: 365, MinInsertionMm: 100,
		SetbackMm: setbackMm, RailClampLengthMm: 30,
	}
}

func TestFramesetHandlingReadouts(t *testing.T) {
	frame := fenrirSizeLFrame()
	wheels := fenrirWheels()

	cases := []struct {
		name      string
		cup       parts.LowerCupSetup
		fork      testForkSetup
		wantTrail float64
		wantRC    float64
		wantRatio float64
		wantWB    float64
		wantReach float64
		wantStack float64
		wantEtt   float64
	}{
		{
			name:      "Lithic (rigid)",
			cup:       fenrirEc44Cup(),
			fork:      testForkSetup{Spec: testForkSpec{StaticA2cMm: 495, RakeMm: 54, Steerer: parts.SteererTapered}, SagPct: 0},
			wantTrail: 94.123289,
			wantRC:    444.860145,
			wantRatio: 38.278721,
			wantWB:    1162.160430,
			wantReach: 421.943304877,
			wantStack: 645.996785959,
			wantEtt:   598.532949715,
		},
		{
			name:      "Fox 34 at 20%",
			cup:       fenrirEc44Cup(),
			fork:      testForkSetup{Spec: testForkSpec{StaticA2cMm: 530, Travel: parts.Travel120, RakeMm: 44, Steerer: parts.SteererTapered}, SagPct: 20},
			wantTrail: 109.963183,
			wantRC:    445.646528,
			wantRatio: 38.511960,
			wantWB:    1157.163974,
			wantReach: 414.113186529,
			wantStack: 651.043983723,
			wantEtt:   600.558793289,
		},
		{
			name:      "basis",
			cup:       fenrirBasisCup(),
			fork:      testForkSetup{Spec: testForkSpec{StaticA2cMm: 495, RakeMm: 54, Steerer: parts.SteererBasis}, SagPct: 0},
			wantTrail: 90.197878,
			wantRC:    444.189213,
			wantRatio: 38.369496,
			wantWB:    1157.662365,
			wantReach: 428.119798484,
			wantStack: 641.920118197,
			wantEtt:   596.995173525,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			placed, err := placeFrameset(frame, tc.cup, tc.fork, wheels)
			if err != nil {
				t.Fatalf("PlaceFrameset: %v", err)
			}
			assertNear(t, "TrailMm", placed.TrailMm(), tc.wantTrail, 1e-5)
			assertNear(t, "RearCenterMm", placed.RearCenterMm(), tc.wantRC, 1e-5)
			assertNear(t, "RcWbRatioPct", placed.RcWbRatioPct(), tc.wantRatio, 1e-5)
			assertNear(t, "WheelbaseMm", placed.WheelbaseMm(), tc.wantWB, 1e-5)
			assertNear(t, "RcWbRatioPct identity", placed.RcWbRatioPct(), 100.0*placed.RearCenterMm()/placed.WheelbaseMm(), 1e-12)
			assertNear(t, "RearCenterMm == -RearAxle.X", placed.RearCenterMm(), -placed.RearAxle.Origin().X(), 1e-12)
			assertNear(t, "LeveledReachMm", placed.LeveledReachMm(), tc.wantReach, 1e-6)
			assertNear(t, "LeveledStackMm", placed.LeveledStackMm(), tc.wantStack, 1e-6)
			assertNear(t, "EttMm", placed.EttMm(), tc.wantEtt, 1e-6)
			assertNear(t, "LeveledReachMm == HeadTubeTop.X", placed.LeveledReachMm(), placed.HeadTubeTop.Origin().X(), 1e-12)
			assertNear(t, "LeveledStackMm == HeadTubeTop.Y", placed.LeveledStackMm(), placed.HeadTubeTop.Origin().Y(), 1e-12)
		})
	}
}

func fenrirSizeLDims() parts.FrameDimensions {
	return parts.FrameDimensions{
		ReachMm:            428.0,
		StackMm:            642.0,
		HeadTubeAngleDeg:   68.25,
		SeatTubeAngleDeg:   75.25,
		HeadTubeLengthMm:   140.0,
		BbDropMm:           72.0,
		ChainstayMm:        450.0,
		SeatTubeLengthMm:   490.0,
		MaxPostInsertionMm: 290.0,
		LowerBore:          parts.Bore44Pressed,
		DefaultLowerCup:    parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12.0},
	}
}

type badSystemFork struct {
	axle pose.Point
}

func (f badSystemFork) CheckHeadset(parts.LowerBore, parts.LowerCupSetup) error { return nil }
func (f badSystemFork) AxleInFork(bounds.LoadState) pose.Point                  { return f.axle }
func (f badSystemFork) SagStatus() (parts.ForkTravel, float64, bool) {
	return parts.TravelRigid, 0, false
}

func TestMateFramesetSinglePassStaticVsDynamic(t *testing.T) {
	frame, err := parts.NewFrame(fenrirSizeLDims())
	if err != nil {
		t.Fatalf("NewFrame: %v", err)
	}
	fork, err := parts.NewSuspensionFork(530, 44, parts.Travel120, parts.PhysicalSteererTapered, 20)
	if err != nil {
		t.Fatalf("NewSuspensionFork: %v", err)
	}

	fs, err := assembly.MateFrameset(frame, fenrirEc44Cup(), parts.DefaultUpperStackMm, fork, fenrirWheels())
	if err != nil {
		t.Fatalf("MateFrameset: %v", err)
	}
	if fs.Fork() != parts.Fork(fork) || fs.ForkTravel() != parts.Travel120 || fs.ForkSagPct() != 20 {
		t.Errorf("unexpected Frameset fork delegation: travel=%v sag=%v", fs.ForkTravel(), fs.ForkSagPct())
	}

	dynPlaced := fs.Place(bounds.Dynamic)
	statPlaced := fs.Place(bounds.Static)
	unpitched := fs.Unpitched()

	if dynPlaced.BB.CoordinateSystem() != bounds.DynamicWorld {
		t.Errorf("Dynamic BB system = %s, want %s", dynPlaced.BB.CoordinateSystem(), bounds.DynamicWorld)
	}
	if statPlaced.BB.CoordinateSystem() != bounds.StaticWorld {
		t.Errorf("Static BB system = %s, want %s", statPlaced.BB.CoordinateSystem(), bounds.StaticWorld)
	}
	if unpitched.BB.CoordinateSystem() != bounds.UnpitchedChart {
		t.Errorf("Unpitched BB system = %s, want %s", unpitched.BB.CoordinateSystem(), bounds.UnpitchedChart)
	}
	if dynPlaced.FrameToWorld.Src() != parts.FrameLocal || dynPlaced.FrameToWorld.Dst() != bounds.DynamicWorld {
		t.Errorf("Dynamic FrameToWorld = %s -> %s", dynPlaced.FrameToWorld.Src(), dynPlaced.FrameToWorld.Dst())
	}
	if statPlaced.FrameToWorld.Src() != parts.FrameLocal || statPlaced.FrameToWorld.Dst() != bounds.StaticWorld {
		t.Errorf("Static FrameToWorld = %s -> %s", statPlaced.FrameToWorld.Src(), statPlaced.FrameToWorld.Dst())
	}

	assertNear(t, "dynamic A2C", dynPlaced.LowerCupBottom.Origin().DistanceTo(dynPlaced.ForkSteererBase.Origin()), 506.0, 1e-9)
	assertNear(t, "static A2C", statPlaced.LowerCupBottom.Origin().DistanceTo(statPlaced.ForkSteererBase.Origin()), 530.0, 1e-9)
	assertNear(t, "dynamic leveled axles", dynPlaced.FrontAxle.Origin().Y()-dynPlaced.RearAxle.Origin().Y(), 0, 1e-9)
	assertNear(t, "static leveled axles", statPlaced.FrontAxle.Origin().Y()-statPlaced.RearAxle.Origin().Y(), 0, 1e-9)
	if statPlaced.PitchDeg() <= dynPlaced.PitchDeg() {
		t.Errorf("static pitch %.4f° should exceed dynamic pitch %.4f° (unloaded fork is taller)",
			statPlaced.PitchDeg(), dynPlaced.PitchDeg())
	}

	stem, err := parts.NewStem(40, 60, -6)
	if err != nil {
		t.Fatalf("NewStem: %v", err)
	}
	if _, err := parts.MountStem(fs.Steerer(), 20, stem); err != nil {
		t.Fatalf("MountStem(fs.Steerer()): %v", err)
	}
	post, err := parts.NewRigidPost(400, 100, 365, 0, 30)
	if err != nil {
		t.Fatalf("NewRigidPost: %v", err)
	}
	if _, err := parts.MateSeatpost(fs.SeatTube(), post); err != nil {
		t.Fatalf("MateSeatpost(fs.SeatTube()): %v", err)
	}

	if _, err := assembly.MateFrameset(frame, fenrirEc44Cup(), parts.DefaultUpperStackMm, nil, fenrirWheels()); err == nil {
		t.Error("nil fork: want error")
	}
	assertPanics(t, "zero Frame MateFrameset", func() {
		_, _ = assembly.MateFrameset(parts.Frame{}, fenrirEc44Cup(), parts.DefaultUpperStackMm, fork, fenrirWheels())
	})
	assertPanics(t, "wrong CoordinateSystem fork axle", func() {
		_, _ = assembly.MateFrameset(frame, fenrirEc44Cup(), parts.DefaultUpperStackMm, badSystemFork{axle: frame.RearAxle()}, fenrirWheels())
	})
	assertPanics(t, "zero CoordinateSystem fork axle", func() {
		_, _ = assembly.MateFrameset(frame, fenrirEc44Cup(), parts.DefaultUpperStackMm, badSystemFork{}, fenrirWheels())
	})
	assertPanics(t, "nil Frameset Place", func() {
		var nilFS *assembly.Frameset
		_ = nilFS.Place(bounds.Dynamic)
	})
}

func TestFramesetPitchDeltaWrapsAcrossBranchCut(t *testing.T) {
	pos := assembly.FramesetPlacement{BB: pose.NewPose(bounds.UnsafeDynamicPoint(0, 0), 179)}
	neg := assembly.FramesetPlacement{BB: pose.NewPose(bounds.UnsafeDynamicPoint(0, 0), -179)}
	assertNear(t, "+179 minus -179 wraps to -2", float64(pos.PitchDeltaDeg(neg)), -2, 1e-12)
	assertNear(t, "-179 minus +179 wraps to +2", float64(neg.PitchDeltaDeg(pos)), 2, 1e-12)
	zero := pos.PitchDeltaDeg(pos)
	if zero != 0 || math.Signbit(float64(zero)) {
		t.Errorf("self PitchDeltaDeg = %v, want +0", zero)
	}

	// Independent modular reductions: float64(1e20) mod 360 == 280 -> -80,
	// so -80 - 10 == -90; MaxFloat64 == (2^53 - 1)*2^971 ≡ 128 (mod 360),
	// so 128 - (-128) == 256 -> -104.
	huge := assembly.FramesetPlacement{BB: pose.NewPose(bounds.UnsafeDynamicPoint(0, 0), 1e20)}
	refTen := assembly.FramesetPlacement{BB: pose.NewPose(bounds.UnsafeDynamicPoint(0, 0), 10)}
	if got := huge.PitchDeltaDeg(refTen); got != -90 {
		t.Errorf("1e20 minus 10 PitchDeltaDeg = %v, want -90", got)
	}
	maxPos := assembly.FramesetPlacement{BB: pose.NewPose(bounds.UnsafeDynamicPoint(0, 0), math.MaxFloat64)}
	maxNeg := assembly.FramesetPlacement{BB: pose.NewPose(bounds.UnsafeDynamicPoint(0, 0), -math.MaxFloat64)}
	if got := maxPos.PitchDeltaDeg(maxNeg); got != -104 {
		t.Errorf("MaxFloat64 minus -MaxFloat64 PitchDeltaDeg = %v, want -104", got)
	}
}

func TestUnpitchedWheelbaseMmIsHorizontalSpan(t *testing.T) {
	frame := fenrirSizeLFrame()
	fork := testForkSetup{
		Spec:   testForkSpec{StaticA2cMm: 530.0, Travel: parts.Travel120, RakeMm: 44.0, Steerer: parts.SteererTapered},
		SagPct: 20.0,
	}
	unpitched, err := placeUnpitchedFrameset(frame, fenrirEc44Cup(), fork, fenrirWheels())
	if err != nil {
		t.Fatalf("placeUnpitchedFrameset: %v", err)
	}
	if unpitched.FrontAxle.Origin().Y() == unpitched.RearAxle.Origin().Y() {
		t.Fatalf("expected non-level axles on unpitched frameset, got Y=%v", unpitched.FrontAxle.Origin().Y())
	}
	horizontal := unpitched.FrontAxle.Origin().X() - unpitched.RearAxle.Origin().X()
	euclidean := unpitched.RearAxle.Origin().DistanceTo(unpitched.FrontAxle.Origin())
	assertNear(t, "Unpitched().WheelbaseMm()", unpitched.WheelbaseMm(), horizontal, 1e-12)
	if !(unpitched.WheelbaseMm() < euclidean) {
		t.Errorf("Unpitched().WheelbaseMm() = %v, want < Euclidean %v", unpitched.WheelbaseMm(), euclidean)
	}
}

type splitStateFork struct {
	staticAxle  pose.Point
	dynamicAxle pose.Point
}

func (f splitStateFork) CheckHeadset(parts.LowerBore, parts.LowerCupSetup) error { return nil }
func (f splitStateFork) AxleInFork(state bounds.LoadState) pose.Point {
	if state == bounds.Static {
		return f.staticAxle
	}
	return f.dynamicAxle
}
func (f splitStateFork) SagStatus() (parts.ForkTravel, float64, bool) {
	return parts.Travel130, 25, true
}

func TestMateFramesetRejectsHorizontalOrInvertedLeveledAxes(t *testing.T) {
	wheels := fenrirWheels()
	cup := fenrirEc44Cup()

	// Flat seat tube (STA 35°, HTA 85°): a 994.69 mm A2C pitches STA to horizontal.
	// With 130 mm travel at 25% sag (32.5 mm sag), 1005 mm static pitches STA past
	// horizontal while 972.5 mm dynamic remains valid.
	flatSeatFrame := fenrirSizeLFrame()
	flatSeatFrame.ReachMm = 400
	flatSeatFrame.StackMm = 500
	flatSeatFrame.HeadTubeAngleDeg = 85
	flatSeatFrame.SeatTubeAngleDeg = 35
	flatSeatFrame.HeadTubeLengthMm = 120

	// Confirm the dynamic sagged A2C (972.5 mm) is valid on its own.
	if _, err := placeFrameset(flatSeatFrame, cup, testForkSetup{
		Spec: testForkSpec{StaticA2cMm: 972.5, RakeMm: 44, Steerer: parts.SteererTapered},
	}, wheels); err != nil {
		t.Fatalf("expected 972.5 mm dynamic A2C to be valid on its own: %v", err)
	}

	// Slack head tube (HTA 5°, STA 75°, HeadTubeTop below RearAxle -444.2,72 along -5°):
	// a 500 mm A2C keeps FrontAxle ahead of RearAxle in FrameLocal while pitching
	// leveled HTA past 0°.
	slackHeadFrame := fenrirSizeLFrame()
	slackHeadFrame.ReachMm = 50
	slackHeadFrame.StackMm = 10
	slackHeadFrame.HeadTubeAngleDeg = 5
	slackHeadFrame.SeatTubeAngleDeg = 75
	slackHeadFrame.HeadTubeLengthMm = 10

	// Steep head tube past vertical (HTA 135°, STA 75°): 788 mm A2C keeps
	// FrontAxle ahead of RearAxle in FrameLocal while pitching leveled HTA past 180°.
	steepHeadFrame := fenrirSizeLFrame()
	steepHeadFrame.ReachMm = 200
	steepHeadFrame.StackMm = 900
	steepHeadFrame.HeadTubeAngleDeg = 135
	steepHeadFrame.SeatTubeAngleDeg = 75
	steepHeadFrame.HeadTubeLengthMm = 100

	// Rearward front axle: with HTA 135°, STA 110°, Reach 400, Stack 200,
	// HeadTubeLength 100, and a 1150 mm fork, FrontAxle sits behind RearAxle
	// in FrameLocal (unpitched wheelbase < 0).
	rearwardAxleFrame := fenrirSizeLFrame()
	rearwardAxleFrame.ReachMm = 400
	rearwardAxleFrame.StackMm = 200
	rearwardAxleFrame.HeadTubeAngleDeg = 135
	rearwardAxleFrame.SeatTubeAngleDeg = 110
	rearwardAxleFrame.HeadTubeLengthMm = 100

	// Coincident axles: at HTA 135° with HeadTubeTop - RearAxle = (644.202656, 644.202656)
	// and rake 0, steerer span 644.202656 * sqrt(2) lands FrontAxle on RearAxle (wheelbase 0).
	coincidentFrame := fenrirSizeLFrame()
	coincidentFrame.ReachMm = 200
	coincidentFrame.StackMm = 72 + 200 + pose.RightTriangleLeg(450, 72)
	coincidentFrame.HeadTubeAngleDeg = 135
	coincidentFrame.SeatTubeAngleDeg = 75
	coincidentFrame.HeadTubeLengthMm = 100
	coincidentA2c := (200+pose.RightTriangleLeg(450, 72))*math.Sqrt2 - 100 - 12

	cases := []struct {
		name    string
		frame   testFrameSetup
		fork    testForkSetup
		wantErr string
	}{
		{
			name:  "rigid fork pitches leveled STA past horizontal",
			frame: flatSeatFrame,
			fork: testForkSetup{
				Spec: testForkSpec{StaticA2cMm: 1005, RakeMm: 44, Steerer: parts.SteererTapered},
			},
			wantErr: "leveled seat tube angle",
		},
		{
			name:  "suspension fork valid at dynamic sag but static pitches STA past horizontal",
			frame: flatSeatFrame,
			fork: testForkSetup{
				Spec:   testForkSpec{StaticA2cMm: 1005, Travel: parts.Travel130, RakeMm: 44, Steerer: parts.SteererTapered},
				SagPct: 25,
			},
			wantErr: "leveled seat tube angle",
		},
		{
			name:  "rigid fork pitches leveled HTA past horizontal",
			frame: slackHeadFrame,
			fork: testForkSetup{
				Spec: testForkSpec{StaticA2cMm: 500, RakeMm: 0, Steerer: parts.SteererTapered},
			},
			wantErr: "leveled head tube angle",
		},
		{
			name:  "rigid fork pitches leveled HTA past 180 deg",
			frame: steepHeadFrame,
			fork: testForkSetup{
				Spec: testForkSpec{StaticA2cMm: 788, RakeMm: 0, Steerer: parts.SteererTapered},
			},
			wantErr: "leveled head tube angle",
		},
		{
			name:  "coincident rear and front axles leave zero wheelbase",
			frame: coincidentFrame,
			fork: testForkSetup{
				Spec: testForkSpec{StaticA2cMm: coincidentA2c, RakeMm: 0, Steerer: parts.SteererTapered},
			},
			wantErr: "ahead of rear axle (unpitched wheelbase",
		},
		{
			name:  "fork places front axle behind rear axle in FrameLocal",
			frame: rearwardAxleFrame,
			fork: testForkSetup{
				Spec: testForkSpec{StaticA2cMm: 1150, RakeMm: 44, Steerer: parts.SteererTapered},
			},
			wantErr: "ahead of rear axle (unpitched wheelbase",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := placeFrameset(tc.frame, cup, tc.fork, wheels)
			var inputErr *bounds.InputError
			if !errors.As(err, &inputErr) || inputErr.Field != bounds.InputForkA2c {
				t.Fatalf("error = %v, want *bounds.InputError with Field %q", err, bounds.InputForkA2c)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tc.wantErr)
			}
		})
	}

	// Dynamic-only failure: static A2C is valid while dynamic A2C pitches STA past horizontal.
	t.Run("static valid but dynamic pitches STA past horizontal", func(t *testing.T) {
		f, err := parts.NewFrame(frameDims(flatSeatFrame))
		if err != nil {
			t.Fatalf("NewFrame: %v", err)
		}
		validAxle, err := parts.NewRigidFork(972.5, 44, parts.PhysicalSteererTapered)
		if err != nil {
			t.Fatalf("NewRigidFork valid: %v", err)
		}
		badAxle, err := parts.NewRigidFork(1005, 44, parts.PhysicalSteererTapered)
		if err != nil {
			t.Fatalf("NewRigidFork bad: %v", err)
		}
		fk := splitStateFork{
			staticAxle:  validAxle.AxleInFork(bounds.Static),
			dynamicAxle: badAxle.AxleInFork(bounds.Dynamic),
		}
		_, err = assembly.MateFrameset(f, cup, parts.DefaultUpperStackMm, fk, wheels)
		var inputErr *bounds.InputError
		if !errors.As(err, &inputErr) || inputErr.Field != bounds.InputForkA2c {
			t.Fatalf("error = %v, want *bounds.InputError with Field %q", err, bounds.InputForkA2c)
		}
		if !strings.Contains(err.Error(), "leveled seat tube angle") {
			t.Fatalf("error = %q, want substring %q", err.Error(), "leveled seat tube angle")
		}
	})

	// TrailMm and EttMm panic on unvalidated horizontal axes.
	assertPanics(t, "TrailMm horizontal steering axis", func() {
		p := assembly.FramesetPlacement{
			HeadTubeTop:      pose.NewPose(bounds.UnsafeDynamicPoint(400, 600), 180),
			FrontTireContact: pose.NewPose(bounds.UnsafeDynamicPoint(700, 0), -90),
		}
		_ = p.TrailMm()
	})
	assertPanics(t, "EttMm horizontal seat axis", func() {
		p := assembly.FramesetPlacement{
			SeatAxis:    pose.NewPose(bounds.UnsafeDynamicPoint(0, 0), 180),
			HeadTubeTop: pose.NewPose(bounds.UnsafeDynamicPoint(400, 600), 110),
		}
		_ = p.EttMm()
	})
}
