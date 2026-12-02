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

func assertNear(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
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
	MinLengthMm   float64
	MaxLengthMm   float64
}

type testHandlebarSetup struct {
	StockWidthMm   float64
	CurrentWidthMm float64
	BacksweepDeg   pose.Deg
	UpsweepDeg     pose.Deg
	StatedRiseMm   float64
	RiseMode       parts.RiseMeasurementMode
	BendStartMm    float64
	GripInsetMm    float64
	BarRollDeg     pose.Deg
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
		MinLengthMm:   40,
		MaxLengthMm:   130,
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
		StockWidthMm:   800.0,
		CurrentWidthMm: 800.0,
		BacksweepDeg:   20.0,
		UpsweepDeg:     4.0,
		StatedRiseMm:   50.0,
		RiseMode:       parts.RiseModeBarEndCenter,
		BendStartMm:    135.0,
		GripInsetMm:    70.0,
		BarRollDeg:     0.0,
	}
}

func persuader800Dims() parts.HandlebarDimensions {
	return parts.HandlebarDimensions{
		StockWidthMm:   800.0,
		CurrentWidthMm: 800.0,
		BacksweepDeg:   20.0,
		UpsweepDeg:     4.0,
		StatedRiseMm:   50.0,
		RiseMode:       parts.RiseModeBarEndCenter,
		BendStartMm:    135.0,
		GripInsetMm:    70.0,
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

type insertionBounds struct {
	EffectiveMinInsertionMm, MaxAllowedInsertionMm float64
}

func seatTubeSocketFromSetup(frame testFrameSetup) (parts.SeatTubeSocket, error) {
	if !isFiniteVal(frame.SeatTubeLengthMm) || frame.SeatTubeLengthMm <= 0 {
		return parts.SeatTubeSocket{}, fmt.Errorf("seat tube length must be finite and positive, got %v mm", frame.SeatTubeLengthMm)
	}
	if !isFiniteVal(frame.MaxPostInsertionMm) || frame.MaxPostInsertionMm < 0 ||
		!isFiniteVal(frame.MinFrameInsertionMm) || frame.MinFrameInsertionMm < 0 {
		return parts.SeatTubeSocket{}, fmt.Errorf("frame insertion limits must be finite and non-negative")
	}
	frameCap := frame.MaxPostInsertionMm
	maxSource := "frame max insertion"
	if frameCap == 0 {
		frameCap = frame.SeatTubeLengthMm - 20.0
		maxSource = "frame seat tube clearance"
	}
	allowed, err := bounds.NewBoundedRange(frame.MinFrameInsertionMm, frameCap, "frame min insertion", maxSource)
	if err != nil {
		return parts.SeatTubeSocket{}, fmt.Errorf("frame allows no seatpost insertion: %w", err)
	}
	return parts.SeatTubeSocket{
		CollarInFrame:    pose.NewTransform(parts.SeatTubeCollar, parts.FrameLocal, pose.Origin(parts.FrameLocal), 0),
		AllowedInsertion: allowed,
	}, nil
}

func seatpostInsertionBounds(frame testFrameSetup, post testSeatpostSpec) (insertionBounds, error) {
	socket, err := seatTubeSocketFromSetup(frame)
	if err != nil {
		return insertionBounds{}, err
	}
	rigid, err := parts.NewRigidPost(post.TotalLengthMm, post.MinInsertionMm, post.MaxInsertionMm, post.SetbackMm, post.RailClampLengthMm)
	if err != nil {
		return insertionBounds{}, err
	}
	dof, err := parts.MateSeatpost(socket, rigid)
	if err != nil {
		return insertionBounds{}, err
	}
	allowed := dof.AllowedInsertion()
	return insertionBounds{EffectiveMinInsertionMm: allowed.Min(), MaxAllowedInsertionMm: allowed.Max()}, nil
}

func placeStem(steererInWorld pose.Transform, setup testStemSetup) (parts.StemPlacement, error) {
	headTubeTop := steererInWorld.ApplyPose(pose.OriginPose(parts.SteererLocal))
	if err := validateTestPose("steererUp", headTubeTop); err != nil {
		return parts.StemPlacement{}, err
	}
	port, err := parts.NewSteererPort(
		pose.NewTransform(parts.SteererLocal, parts.FrameLocal, pose.Origin(parts.FrameLocal), 0),
		setup.UpperStackMm,
		setup.MaxSpacersMm,
	)
	if err != nil {
		return parts.StemPlacement{}, err
	}
	stem, err := parts.NewStem(setup.ClampHeightMm, setup.LengthMm, setup.AngleDeg)
	if err != nil {
		return parts.StemPlacement{}, err
	}
	clamped, err := parts.MountStem(port, setup.SpacersMm, stem)
	if err != nil {
		return parts.StemPlacement{}, err
	}
	placed := clamped.Place(headTubeTop.Anchor(parts.FrameLocal))
	if err := validateTestPoints("stem", headTubeTop.Origin(), placed.SteererClamp.Origin(), placed.BarClamp.Origin()); err != nil {
		return parts.StemPlacement{}, err
	}
	return placed, nil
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
	bar, err := parts.NewHandlebar(parts.HandlebarDimensions{
		StockWidthMm:   s.Handlebar.StockWidthMm,
		CurrentWidthMm: s.Handlebar.CurrentWidthMm,
		BacksweepDeg:   s.Handlebar.BacksweepDeg,
		UpsweepDeg:     s.Handlebar.UpsweepDeg,
		StatedRiseMm:   s.Handlebar.StatedRiseMm,
		RiseMode:       s.Handlebar.RiseMode,
		BendStartMm:    s.Handlebar.BendStartMm,
		GripInsetMm:    s.Handlebar.GripInsetMm,
	})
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
	build, err := seated.AttachFront(setup.Stem.SpacersMm, stem, bar, setup.Handlebar.BarRollDeg)
	if err != nil {
		return assembly.Placement{}, err
	}
	return build.Place(bounds.Dynamic), nil
}

func applyFitting(setup testBikeSetup, target assembly.FitTarget) (assembly.Fitting, error) {
	if target.BRP == nil && target.HandGrip == nil {
		return assembly.Fitting{}, fmt.Errorf("fit target has no landmarks")
	}
	if target.BRP != nil && (!isFiniteVal(target.BRP.X()) || !isFiniteVal(target.BRP.Y())) {
		return assembly.Fitting{}, bounds.NewInputError(bounds.InputFitTargetBRP, "BRP fit target must be finite")
	}
	if target.HandGrip != nil && (!isFiniteVal(target.HandGrip.X()) || !isFiniteVal(target.HandGrip.Y())) {
		return assembly.Fitting{}, bounds.NewInputError(bounds.InputFitTargetGrip, "HandGrip fit target must be finite")
	}
	frame, err := parts.NewFrame(frameDims(setup.Frame))
	if err != nil {
		return assembly.Fitting{}, err
	}
	fm, err := forkFromSetup(setup.Fork)
	if err != nil {
		return assembly.Fitting{}, err
	}
	fs, err := assembly.MateFrameset(frame, setup.LowerCup, setup.Stem.UpperStackMm, fm, setup.Wheels)
	if err != nil {
		return assembly.Fitting{}, err
	}
	if setup.Stem.MaxSpacersMm != parts.DefaultMaxSpacersMm {
		fs, err = fs.WithMaxSpacers(setup.Stem.MaxSpacersMm)
		if err != nil {
			return assembly.Fitting{}, err
		}
	}
	post, err := parts.NewRigidPost(setup.Seatpost.Spec.TotalLengthMm, setup.Seatpost.Spec.MinInsertionMm, setup.Seatpost.Spec.MaxInsertionMm, setup.Seatpost.Spec.SetbackMm, setup.Seatpost.Spec.RailClampLengthMm)
	if err != nil {
		return assembly.Fitting{}, err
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
		return assembly.Fitting{}, err
	}
	bar, err := parts.NewHandlebar(parts.HandlebarDimensions{
		StockWidthMm:   setup.Handlebar.StockWidthMm,
		CurrentWidthMm: setup.Handlebar.CurrentWidthMm,
		BacksweepDeg:   setup.Handlebar.BacksweepDeg,
		UpsweepDeg:     setup.Handlebar.UpsweepDeg,
		StatedRiseMm:   setup.Handlebar.StatedRiseMm,
		RiseMode:       setup.Handlebar.RiseMode,
		BendStartMm:    setup.Handlebar.BendStartMm,
		GripInsetMm:    setup.Handlebar.GripInsetMm,
	})
	if err != nil {
		return assembly.Fitting{}, err
	}
	rear, err := assembly.OpenRearCockpit(fs, post, saddle, setup.Saddle.RailPitchDeg)
	if err != nil {
		return assembly.Fitting{}, err
	}
	var seated *assembly.SeatedFrameset
	var limitedBy []bounds.InputField
	if target.BRP != nil {
		var rl []bounds.InputField
		seated, rl, err = rear.FitToBRP(*target.BRP)
		if err != nil {
			return assembly.Fitting{}, err
		}
		limitedBy = append(limitedBy, rl...)
	} else {
		seated, err = rear.Clamp(setup.Seatpost.InsertionMm, setup.Saddle.RailOffsetMm)
		if err != nil {
			return assembly.Fitting{}, err
		}
	}
	var build *assembly.Build
	if target.HandGrip != nil {
		if !isFiniteVal(setup.Stem.MinLengthMm) || !isFiniteVal(setup.Stem.MaxLengthMm) || setup.Stem.MinLengthMm <= 0 || setup.Stem.MinLengthMm > setup.Stem.MaxLengthMm {
			return assembly.Fitting{}, fmt.Errorf("invalid stem length range")
		}
		lenRange, err := bounds.NewBoundedRange(setup.Stem.MinLengthMm, setup.Stem.MaxLengthMm, "min stem length", "max stem length")
		if err != nil {
			return assembly.Fitting{}, err
		}
		front, err := assembly.OpenFrontCockpit(seated, setup.Stem.AngleDeg, setup.Stem.ClampHeightMm, lenRange, bar, setup.Handlebar.BarRollDeg)
		if err != nil {
			return assembly.Fitting{}, err
		}
		var fl []bounds.InputField
		// The hand target moves with the saddle when BRP fitting left it off
		// target; the offset is applied here by plain arithmetic.
		gripGoal := *target.HandGrip
		if target.BRP != nil {
			placedBrp := seated.DynamicSaddle().BRP.Origin()
			gripGoal = pose.NewPoint(bounds.DynamicWorld,
				target.HandGrip.X()+placedBrp.X()-target.BRP.X(),
				target.HandGrip.Y()+placedBrp.Y()-target.BRP.Y())
		}
		build, fl, err = front.FitToGrip(gripGoal)
		if err != nil {
			return assembly.Fitting{}, err
		}
		limitedBy = append(limitedBy, fl...)
	} else {
		stem, err := parts.NewStem(setup.Stem.ClampHeightMm, setup.Stem.LengthMm, setup.Stem.AngleDeg)
		if err != nil {
			return assembly.Fitting{}, err
		}
		build, err = seated.AttachFront(setup.Stem.SpacersMm, stem, bar, setup.Handlebar.BarRollDeg)
		if err != nil {
			return assembly.Fitting{}, err
		}
	}
	placement := build.Place(bounds.Dynamic)
	fit := assembly.Fitting{Placement: placement, Outcome: assembly.FitReached}
	if target.BRP != nil {
		p := *target.BRP
		fit.Target.BRP = &p
	}
	if target.HandGrip != nil {
		p := *target.HandGrip
		fit.Target.HandGrip = &p
	}
	if len(limitedBy) > 0 {
		fit.Outcome = assembly.FitLimited
		fit.LimitedBy = limitedBy
	}
	return fit, nil
}

func fitPostSetback(setup testBikeSetup, brp pose.Point, railOffsetMm float64) (assembly.PostSetbackFitting, error) {
	if !isFiniteVal(brp.X()) || !isFiniteVal(brp.Y()) {
		return assembly.PostSetbackFitting{}, bounds.NewInputError(bounds.InputFitTargetBRP, "BRP fit target must be finite")
	}
	probe := setup
	probe.Seatpost.Spec.SetbackMm = 0
	insBounds, err := seatpostInsertionBounds(probe.Frame, probe.Seatpost.Spec)
	if err != nil {
		return assembly.PostSetbackFitting{}, err
	}
	probe.Seatpost.InsertionMm = insBounds.MaxAllowedInsertionMm
	probe.Saddle.RailOffsetMm = railOffsetMm
	fs, post, saddle, stem, bar, err := setupToParts(probe)
	if err != nil {
		return assembly.PostSetbackFitting{}, err
	}
	rear, err := assembly.OpenRearCockpit(fs, post, saddle, probe.Saddle.RailPitchDeg)
	if err != nil {
		return assembly.PostSetbackFitting{}, err
	}
	seated, err := rear.Clamp(probe.Seatpost.InsertionMm, probe.Saddle.RailOffsetMm)
	if err != nil {
		return assembly.PostSetbackFitting{}, err
	}
	build, err := seated.AttachFront(probe.Stem.SpacersMm, stem, bar, probe.Handlebar.BarRollDeg)
	if err != nil {
		return assembly.PostSetbackFitting{}, err
	}
	fit, err := build.FitPostSetback(brp, railOffsetMm)
	if err != nil {
		return assembly.PostSetbackFitting{}, err
	}
	return fit, nil
}
