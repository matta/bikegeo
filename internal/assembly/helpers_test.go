package assembly_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// near reports whether got is within tol of want. It is false when either
// value is NaN, so a NaN result fails the check instead of slipping through.
func near(got, want, tol float64) bool {
	return math.Abs(got-want) <= tol
}

func assertNear(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if !near(got, want, tol) {
		t.Fatalf("%s = %.6f, want %.6f (tol %.6f)", name, got, want, tol)
	}
}

func assertPanics(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("%s: expected panic, got none", name)
		}
	}()
	fn()
}

type testFrameSetup struct {
	ReachMm             float64
	StackMm             float64
	HeadTubeAngleDeg    pose.Deg
	HeadTubeLengthMm    float64
	SeatTubeAngleDeg    pose.Deg
	SeatTubeLengthMm    float64
	BbDropMm            float64
	ChainstayMm         float64
	LowerBore           parts.LowerBore
	DefaultLowerCup     parts.LowerCupSetup
	MaxPostInsertionMm  float64
	MinFrameInsertionMm float64
}

type testForkSpec struct {
	StaticA2cMm float64
	Travel      parts.ForkTravel
	RakeMm      float64
	Steerer     parts.Steerer
}

type testForkSetup struct {
	Spec   testForkSpec
	SagPct float64
}

func (f testForkSetup) EffectiveA2cMm() float64 {
	return f.Spec.StaticA2cMm - f.Spec.Travel.Mm()*(f.SagPct/100.0)
}

type testSeatpostSpec struct {
	TotalLengthMm, MaxInsertionMm, MinInsertionMm float64
	SetbackMm, RailClampLengthMm                  float64
}

type testSeatpostSetup struct {
	Spec        testSeatpostSpec
	InsertionMm float64
}

func (s testSeatpostSetup) ExposedMm() float64 {
	return s.Spec.TotalLengthMm - s.InsertionMm
}

type testSaddleSetup struct {
	RailCenterToBrpMm      float64
	RailCenterToSitBonesMm float64
	RailToBrpHeightMm      float64
	SitBonesElevationMm    float64
	RailLengthMm           float64
	RailPitchDeg           pose.Deg
	RailOffsetMm           float64
}

type testStemSetup struct {
	UpperStackMm  float64
	SpacersMm     float64
	ClampHeightMm float64
	LengthMm      float64
	AngleDeg      pose.Deg
	MaxSpacersMm  float64
}

type testHandlebarSetup struct {
	GripOffsetXMm float64
	GripOffsetYMm float64
}

type testBikeSetup struct {
	Frame     testFrameSetup
	LowerCup  parts.LowerCupSetup
	Fork      testForkSetup
	Wheels    assembly.WheelSetup
	Seatpost  testSeatpostSetup
	Saddle    testSaddleSetup
	Stem      testStemSetup
	Handlebar testHandlebarSetup
}

func fenrirDefaultStem() testStemSetup {
	return testStemSetup{
		UpperStackMm:  11.0,
		SpacersMm:     20.0,
		MaxSpacersMm:  30,
		ClampHeightMm: 40.0,
		LengthMm:      60.0,
		AngleDeg:      -6.0,
	}
}

func persuader800DefaultHandlebar() testHandlebarSetup {
	return testHandlebarSetup{
		GripOffsetXMm: -70.974118,
		GripOffsetYMm: 45.105113,
	}
}

func sqlab610DefaultSaddle() testSaddleSetup {
	return testSaddleSetup{
		RailCenterToBrpMm:      32.0,
		RailCenterToSitBonesMm: -48.0,
		RailToBrpHeightMm:      45.0,
		SitBonesElevationMm:    10.0,
		RailLengthMm:           60.0,
		RailPitchDeg:           0.0,
		RailOffsetMm:           0.0,
	}
}

func sqlab610Dims() parts.SaddleDimensions {
	return parts.SaddleDimensions{
		RailCenterToBrpMm:      32.0,
		RailCenterToSitBonesMm: -48.0,
		RailToBrpHeightMm:      45.0,
		SitBonesElevationMm:    10.0,
		RailLengthMm:           60.0,
		NoseXMm:                150,
		TailXMm:                -130,
	}
}

func frameDims(f testFrameSetup) parts.FrameDimensions {
	return parts.FrameDimensions{
		ReachMm:             f.ReachMm,
		StackMm:             f.StackMm,
		HeadTubeAngleDeg:    f.HeadTubeAngleDeg,
		HeadTubeLengthMm:    f.HeadTubeLengthMm,
		SeatTubeAngleDeg:    f.SeatTubeAngleDeg,
		SeatTubeLengthMm:    f.SeatTubeLengthMm,
		BbDropMm:            f.BbDropMm,
		ChainstayMm:         f.ChainstayMm,
		LowerBore:           f.LowerBore,
		DefaultLowerCup:     f.DefaultLowerCup,
		MaxPostInsertionMm:  f.MaxPostInsertionMm,
		MinFrameInsertionMm: f.MinFrameInsertionMm,
	}
}

func isFiniteVal(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func validateTestPoints(component string, pts ...pose.Point) error {
	for _, p := range pts {
		if !isFiniteVal(p.X()) || !isFiniteVal(p.Y()) {
			return fmt.Errorf("%s placement overflow", component)
		}
	}
	return nil
}

func validateTestPose(name string, p pose.Pose) error {
	if !isFiniteVal(p.Origin().X()) || !isFiniteVal(p.Origin().Y()) || !isFiniteVal(float64(p.HeadingDeg())) {
		return fmt.Errorf("%s pose must be finite", name)
	}
	return nil
}

func validateForkSetup(f testForkSetup) error {
	if !isFiniteVal(f.Spec.StaticA2cMm) || f.Spec.StaticA2cMm <= 0 {
		return bounds.NewInputError(bounds.InputForkA2c, "fork static A2C must be finite and positive, got %v mm", f.Spec.StaticA2cMm)
	}
	if !f.Spec.Travel.Valid() {
		return fmt.Errorf("unsupported fork travel %d mm", f.Spec.Travel)
	}
	if f.Spec.Steerer == parts.SteererBasis && f.Spec.Travel != parts.TravelRigid {
		return fmt.Errorf("basis fork cannot have travel, got %d mm", f.Spec.Travel)
	}
	if !isFiniteVal(f.SagPct) || f.SagPct < 0 || f.SagPct > 100 {
		return bounds.NewInputError(bounds.InputForkSag, "fork sag must be in [0%%, 100%%], got %v%%", f.SagPct)
	}
	if f.Spec.Travel == parts.TravelRigid && f.SagPct != 0 {
		return bounds.NewInputError(bounds.InputForkSag, "rigid fork (0 mm travel) cannot have non-zero sag, got %v%%", f.SagPct)
	}
	eff := f.EffectiveA2cMm()
	if !isFiniteVal(eff) || eff <= 0 {
		return bounds.NewInputError(bounds.InputForkA2c, "fork effective A2C must be finite and positive, got %v mm", eff)
	}
	if !isFiniteVal(f.Spec.RakeMm) {
		return fmt.Errorf("fork rake must be finite, got %v mm", f.Spec.RakeMm)
	}
	return nil
}

func forkFromSetup(f testForkSetup) (parts.Fork, error) {
	if err := validateForkSetup(f); err != nil {
		return nil, err
	}
	switch f.Spec.Steerer {
	case parts.SteererBasis:
		return parts.NewBasisFork(f.Spec.StaticA2cMm, f.Spec.RakeMm)
	case parts.SteererStraight118:
		if f.Spec.Travel.IsSuspension() {
			return parts.NewSuspensionFork(f.Spec.StaticA2cMm, f.Spec.RakeMm, f.Spec.Travel, parts.PhysicalSteererStraight118, f.SagPct)
		}
		return parts.NewRigidFork(f.Spec.StaticA2cMm, f.Spec.RakeMm, parts.PhysicalSteererStraight118)
	case parts.SteererTapered:
		if f.Spec.Travel.IsSuspension() {
			return parts.NewSuspensionFork(f.Spec.StaticA2cMm, f.Spec.RakeMm, f.Spec.Travel, parts.PhysicalSteererTapered, f.SagPct)
		}
		return parts.NewRigidFork(f.Spec.StaticA2cMm, f.Spec.RakeMm, parts.PhysicalSteererTapered)
	default:
		return nil, bounds.NewInputError(bounds.InputLowerCup, "unknown or missing fork steerer %q", f.Spec.Steerer)
	}
}

func placeUnpitchedFrameset(frame testFrameSetup, lowerCup parts.LowerCupSetup, fork testForkSetup, wheels assembly.WheelSetup) (assembly.FramesetPlacement, error) {
	f, err := parts.NewFrame(frameDims(frame))
	if err != nil {
		return assembly.FramesetPlacement{}, err
	}
	fm, err := forkFromSetup(fork)
	if err != nil {
		return assembly.FramesetPlacement{}, err
	}
	fs, err := assembly.MateFrameset(f, lowerCup, parts.DefaultUpperStackMm, fm, wheels)
	if err != nil {
		return assembly.FramesetPlacement{}, err
	}
	return fs.Unpitched(), nil
}

func placeFrameset(frame testFrameSetup, lowerCup parts.LowerCupSetup, fork testForkSetup, wheels assembly.WheelSetup) (assembly.FramesetPlacement, error) {
	f, err := parts.NewFrame(frameDims(frame))
	if err != nil {
		return assembly.FramesetPlacement{}, err
	}
	fm, err := forkFromSetup(fork)
	if err != nil {
		return assembly.FramesetPlacement{}, err
	}
	fs, err := assembly.MateFrameset(f, lowerCup, parts.DefaultUpperStackMm, fm, wheels)
	if err != nil {
		return assembly.FramesetPlacement{}, err
	}
	return fs.Place(bounds.Dynamic), nil
}

func handlebarFromSetup(h testHandlebarSetup) (parts.Handlebar, error) {
	return parts.NewHandlebar(bounds.UnsafeDynamicVector(h.GripOffsetXMm, h.GripOffsetYMm))
}

func setupToParts(s testBikeSetup) (*assembly.Frameset, parts.RigidPost, parts.Saddle, parts.Stem, parts.Handlebar, error) {
	frame, err := parts.NewFrame(frameDims(s.Frame))
	if err != nil {
		return nil, parts.RigidPost{}, parts.Saddle{}, parts.Stem{}, parts.Handlebar{}, err
	}
	fm, err := forkFromSetup(s.Fork)
	if err != nil {
		return nil, parts.RigidPost{}, parts.Saddle{}, parts.Stem{}, parts.Handlebar{}, err
	}
	fs, err := assembly.MateFrameset(frame, s.LowerCup, s.Stem.UpperStackMm, fm, s.Wheels)
	if err != nil {
		return nil, parts.RigidPost{}, parts.Saddle{}, parts.Stem{}, parts.Handlebar{}, err
	}
	if s.Stem.MaxSpacersMm != parts.DefaultMaxSpacersMm {
		fs, err = fs.WithMaxSpacers(s.Stem.MaxSpacersMm)
		if err != nil {
			return nil, parts.RigidPost{}, parts.Saddle{}, parts.Stem{}, parts.Handlebar{}, err
		}
	}
	post, err := parts.NewRigidPost(s.Seatpost.Spec.TotalLengthMm, s.Seatpost.Spec.MinInsertionMm, s.Seatpost.Spec.MaxInsertionMm, s.Seatpost.Spec.SetbackMm, s.Seatpost.Spec.RailClampLengthMm)
	if err != nil {
		return nil, parts.RigidPost{}, parts.Saddle{}, parts.Stem{}, parts.Handlebar{}, err
	}
	saddle, err := parts.NewSaddle(parts.SaddleDimensions{
		RailCenterToBrpMm:      s.Saddle.RailCenterToBrpMm,
		RailCenterToSitBonesMm: s.Saddle.RailCenterToSitBonesMm,
		RailToBrpHeightMm:      s.Saddle.RailToBrpHeightMm,
		SitBonesElevationMm:    s.Saddle.SitBonesElevationMm,
		RailLengthMm:           s.Saddle.RailLengthMm,
		NoseXMm:                150,
		TailXMm:                -130,
	})
	if err != nil {
		return nil, parts.RigidPost{}, parts.Saddle{}, parts.Stem{}, parts.Handlebar{}, err
	}
	stem, err := parts.NewStem(s.Stem.ClampHeightMm, s.Stem.LengthMm, s.Stem.AngleDeg)
	if err != nil {
		return nil, parts.RigidPost{}, parts.Saddle{}, parts.Stem{}, parts.Handlebar{}, err
	}
	bar, err := handlebarFromSetup(s.Handlebar)
	if err != nil {
		return nil, parts.RigidPost{}, parts.Saddle{}, parts.Stem{}, parts.Handlebar{}, err
	}
	return fs, post, saddle, stem, bar, nil
}

func placeBike(setup testBikeSetup) (assembly.Placement, error) {
	fs, post, saddle, stem, bar, err := setupToParts(setup)
	if err != nil {
		return assembly.Placement{}, err
	}
	rear, err := assembly.OpenRearCockpit(fs, post, saddle, setup.Saddle.RailPitchDeg)
	if err != nil {
		return assembly.Placement{}, err
	}
	seated, err := rear.Clamp(setup.Seatpost.InsertionMm, setup.Saddle.RailOffsetMm)
	if err != nil {
		return assembly.Placement{}, err
	}
	build, err := seated.AttachFront(setup.Stem.SpacersMm, stem, bar)
	if err != nil {
		return assembly.Placement{}, err
	}
	return build.Place(bounds.Dynamic), nil
}

type testFitOutcome string

const (
	testFitReached testFitOutcome = "reached"
	testFitLimited testFitOutcome = "limited"
)

type testFitting struct {
	BRPTarget pose.Point
	Placement assembly.Placement
	Outcome   testFitOutcome
	LimitedBy []bounds.InputField
}

func (f testFitting) BrpMiss() pose.Vector {
	return f.BRPTarget.Sub(f.Placement.Saddle.BRP.Origin())
}

func applyFitting(setup testBikeSetup, brpTarget pose.Point) (testFitting, error) {
	if !isFiniteVal(brpTarget.X()) || !isFiniteVal(brpTarget.Y()) {
		return testFitting{}, bounds.NewInputError(bounds.InputFitTargetBRP, "BRP fit target must be finite")
	}
	frame, err := parts.NewFrame(frameDims(setup.Frame))
	if err != nil {
		return testFitting{}, err
	}
	fm, err := forkFromSetup(setup.Fork)
	if err != nil {
		return testFitting{}, err
	}
	fs, err := assembly.MateFrameset(frame, setup.LowerCup, setup.Stem.UpperStackMm, fm, setup.Wheels)
	if err != nil {
		return testFitting{}, err
	}
	if setup.Stem.MaxSpacersMm != parts.DefaultMaxSpacersMm {
		fs, err = fs.WithMaxSpacers(setup.Stem.MaxSpacersMm)
		if err != nil {
			return testFitting{}, err
		}
	}
	post, err := parts.NewRigidPost(setup.Seatpost.Spec.TotalLengthMm, setup.Seatpost.Spec.MinInsertionMm, setup.Seatpost.Spec.MaxInsertionMm, setup.Seatpost.Spec.SetbackMm, setup.Seatpost.Spec.RailClampLengthMm)
	if err != nil {
		return testFitting{}, err
	}
	saddle, err := parts.NewSaddle(parts.SaddleDimensions{
		RailCenterToBrpMm:      setup.Saddle.RailCenterToBrpMm,
		RailCenterToSitBonesMm: setup.Saddle.RailCenterToSitBonesMm,
		RailToBrpHeightMm:      setup.Saddle.RailToBrpHeightMm,
		SitBonesElevationMm:    setup.Saddle.SitBonesElevationMm,
		RailLengthMm:           setup.Saddle.RailLengthMm,
		NoseXMm:                150,
		TailXMm:                -130,
	})
	if err != nil {
		return testFitting{}, err
	}
	bar, err := handlebarFromSetup(setup.Handlebar)
	if err != nil {
		return testFitting{}, err
	}
	rear, err := assembly.OpenRearCockpit(fs, post, saddle, setup.Saddle.RailPitchDeg)
	if err != nil {
		return testFitting{}, err
	}
	seated, limitedBy, err := rear.FitToBRP(brpTarget)
	if err != nil {
		return testFitting{}, err
	}
	stem, err := parts.NewStem(setup.Stem.ClampHeightMm, setup.Stem.LengthMm, setup.Stem.AngleDeg)
	if err != nil {
		return testFitting{}, err
	}
	build, err := seated.AttachFront(setup.Stem.SpacersMm, stem, bar)
	if err != nil {
		return testFitting{}, err
	}
	placement := build.Place(bounds.Dynamic)
	fit := testFitting{
		BRPTarget: brpTarget,
		Placement: placement,
		Outcome:   testFitReached,
	}
	if len(limitedBy) > 0 {
		fit.Outcome = testFitLimited
		fit.LimitedBy = limitedBy
	}
	return fit, nil
}

// dynPt returns the dynamic world point (x, y) mm from BB.
func dynPt(x, y float64) pose.Point {
	return bounds.UnsafeDynamicPoint(x, y)
}

// statPt returns the static world point (x, y) mm from BB.
func statPt(x, y float64) pose.Point {
	return bounds.UnsafeStaticPoint(x, y)
}
