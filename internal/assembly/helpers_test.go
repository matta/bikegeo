package assembly_test

import (
	"fmt"
	"math"
	"sort"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

func dist(a, b pose.Point) float64 {
	return a.DistanceTo(b)
}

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

func fenrirDefaultStem() assembly.StemSetup {
	return assembly.StemSetup{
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

func persuader800DefaultHandlebar() assembly.HandlebarSetup {
	return assembly.HandlebarSetup{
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

func sqlab610DefaultSaddle() assembly.SaddleSetup {
	return assembly.SaddleSetup{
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
	}
}

func frameDims(f assembly.FrameSetup) parts.FrameDimensions {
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

func validateForkSetup(f assembly.ForkSetup) error {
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

func forkFromSetup(f assembly.ForkSetup) (parts.Fork, error) {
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

func placeUnpitchedFrameset(frame assembly.FrameSetup, lowerCup parts.LowerCupSetup, fork assembly.ForkSetup, wheels assembly.WheelSetup) (assembly.FramesetPlacement, error) {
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

func placeFrameset(frame assembly.FrameSetup, lowerCup parts.LowerCupSetup, fork assembly.ForkSetup, wheels assembly.WheelSetup) (assembly.FramesetPlacement, error) {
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

func seatTubeSocketFromSetup(frame assembly.FrameSetup) (parts.SeatTubeSocket, error) {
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

func seatpostInsertionBounds(frame assembly.FrameSetup, post assembly.SeatpostSpec) (insertionBounds, error) {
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

func placeSeatpost(seatTubeTop pose.Pose, frame assembly.FrameSetup, setup assembly.SeatpostSetup) (parts.SeatpostPlacement, error) {
	if err := validateTestPose("seatTubeTop", seatTubeTop); err != nil {
		return parts.SeatpostPlacement{}, err
	}
	socket, err := seatTubeSocketFromSetup(frame)
	if err != nil {
		return parts.SeatpostPlacement{}, err
	}
	rigid, err := parts.NewRigidPost(setup.Spec.TotalLengthMm, setup.Spec.MinInsertionMm, setup.Spec.MaxInsertionMm, setup.Spec.SetbackMm, setup.Spec.RailClampLengthMm)
	if err != nil {
		return parts.SeatpostPlacement{}, err
	}
	dof, err := parts.MateSeatpost(socket, rigid)
	if err != nil {
		return parts.SeatpostPlacement{}, err
	}
	clamped, err := dof.Clamp(setup.InsertionMm)
	if err != nil {
		return parts.SeatpostPlacement{}, err
	}
	placed := clamped.PlaceInWorld(seatTubeTop.Anchor(parts.FrameLocal))
	if err := validateTestPoints("seatpost", seatTubeTop.Origin(), placed.ShaftTop.Origin(), placed.RailPivot.Origin()); err != nil {
		return parts.SeatpostPlacement{}, err
	}
	return placed, nil
}

func placeSaddle(railPivot pose.Pose, clampLengthMm float64, setup assembly.SaddleSetup) (parts.SaddlePlacement, error) {
	railTurn := parts.RailTurnForWorldPitch(railPivot.Heading(), setup.RailPitchDeg)
	if err := validateTestPose("RailPivot", railPivot); err != nil {
		return parts.SaddlePlacement{}, err
	}
	saddle, err := parts.NewSaddle(parts.SaddleDimensions{
		RailCenterToBrpMm:      setup.RailCenterToBrpMm,
		RailCenterToSitBonesMm: setup.RailCenterToSitBonesMm,
		RailToBrpHeightMm:      setup.RailToBrpHeightMm,
		SitBonesElevationMm:    setup.SitBonesElevationMm,
		RailLengthMm:           setup.RailLengthMm,
	})
	if err != nil {
		return parts.SaddlePlacement{}, err
	}
	cradleInWorld := railPivot.Anchor(parts.SeatpostCradle)
	dof, err := parts.OpenRailClamp(parts.RailClampPort{
		CradleInParent: cradleInWorld,
		ClampLengthMm:  clampLengthMm,
	}, saddle)
	if err != nil {
		return parts.SaddlePlacement{}, err
	}
	clamped, err := dof.Clamp(setup.RailOffsetMm, railTurn)
	if err != nil {
		return parts.SaddlePlacement{}, err
	}
	placed := clamped.Place(cradleInWorld)
	if err := validateTestPoints("saddle", railPivot.Origin(), placed.RailCenter.Origin(), placed.BRP.Origin(), placed.SitBones.Origin()); err != nil {
		return parts.SaddlePlacement{}, err
	}
	return placed, nil
}

func placeStem(steererInWorld pose.Transform, setup assembly.StemSetup) (parts.StemPlacement, error) {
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

func placeHandlebar(barClamp pose.Pose, setup assembly.HandlebarSetup) (parts.HandlebarPlacement, error) {
	rollTurn := parts.BarTurnForWorldRoll(barClamp.Heading(), setup.BarRollDeg)
	if err := validateTestPose("barClamp", barClamp); err != nil {
		return parts.HandlebarPlacement{}, err
	}
	bar, err := parts.NewHandlebar(parts.HandlebarDimensions{
		StockWidthMm:   setup.StockWidthMm,
		CurrentWidthMm: setup.CurrentWidthMm,
		BacksweepDeg:   setup.BacksweepDeg,
		UpsweepDeg:     setup.UpsweepDeg,
		StatedRiseMm:   setup.StatedRiseMm,
		RiseMode:       setup.RiseMode,
		BendStartMm:    setup.BendStartMm,
		GripInsetMm:    setup.GripInsetMm,
	})
	if err != nil {
		return parts.HandlebarPlacement{}, err
	}
	barClampInWorld := barClamp.Anchor(parts.StemLocal)
	clamped, err := parts.MountHandlebar(parts.BarClampPort{ClampInParent: barClampInWorld}, bar, rollTurn)
	if err != nil {
		return parts.HandlebarPlacement{}, err
	}
	placed := clamped.Place(barClampInWorld)
	if err := validateTestPoints("handlebar", barClamp.Origin(), placed.BarCenter.Origin(), placed.HandGrip.Origin()); err != nil {
		return parts.HandlebarPlacement{}, err
	}
	return placed, nil
}

func setupToParts(s assembly.BikeSetup) (*assembly.Frameset, parts.RigidPost, parts.Saddle, parts.Stem, parts.Handlebar, error) {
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

func placeBike(setup assembly.BikeSetup) (assembly.Placement, error) {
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
	placed := build.Place(bounds.Dynamic)
	placed.Setup.Stem.MinLengthMm = setup.Stem.MinLengthMm
	placed.Setup.Stem.MaxLengthMm = setup.Stem.MaxLengthMm
	return placed, nil
}

func applyFitting(setup assembly.BikeSetup, target assembly.FitTarget) (assembly.Fitting, error) {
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
		build, fl, err = front.FitToGrip(*target.HandGrip)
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
	placement.Setup.Stem.MinLengthMm = setup.Stem.MinLengthMm
	placement.Setup.Stem.MaxLengthMm = setup.Stem.MaxLengthMm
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

func fitPostSetback(setup assembly.BikeSetup, brp pose.Point, railOffsetMm float64) (assembly.PostSetbackFitting, error) {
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
	fit.Placement.Setup.Stem.MinLengthMm = setup.Stem.MinLengthMm
	fit.Placement.Setup.Stem.MaxLengthMm = setup.Stem.MaxLengthMm
	return fit, nil
}

type testForkOption struct {
	Fork     assembly.ForkSetup
	LowerCup parts.LowerCupSetup
}

type testPartOptions struct {
	Stems        []assembly.StemOption
	SpacerStepMm float64
	Handlebars   []assembly.HandlebarSetup
	Forks        []testForkOption
}

func (p testPartOptions) Validate() error {
	if !isFiniteVal(p.SpacerStepMm) || p.SpacerStepMm <= 0 {
		return fmt.Errorf("spacer step must be positive and finite")
	}
	if len(p.Stems) == 0 {
		return fmt.Errorf("build fitting needs at least one stem option")
	}
	type stemKey struct {
		length float64
		angle  pose.Deg
	}
	seen := make(map[stemKey]bool, len(p.Stems))
	for i, stem := range p.Stems {
		if err := stem.Validate(); err != nil {
			return fmt.Errorf("stem option %d: %w", i, err)
		}
		key := stemKey{stem.LengthMm, stem.AngleDeg}
		if seen[key] {
			return fmt.Errorf("stem option %d duplicates %v mm at %v°", i, stem.LengthMm, stem.AngleDeg)
		}
		seen[key] = true
	}
	for i, bar := range p.Handlebars {
		if bar.BarRollDeg != 0 {
			return fmt.Errorf("handlebar option %d must not set BarRollDeg", i)
		}
		if _, err := parts.NewHandlebar(parts.HandlebarDimensions{
			StockWidthMm: bar.StockWidthMm, CurrentWidthMm: bar.CurrentWidthMm,
			BacksweepDeg: bar.BacksweepDeg, UpsweepDeg: bar.UpsweepDeg,
			StatedRiseMm: bar.StatedRiseMm, RiseMode: bar.RiseMode,
			BendStartMm: bar.BendStartMm, GripInsetMm: bar.GripInsetMm,
		}); err != nil {
			return fmt.Errorf("handlebar option %d: %w", i, err)
		}
	}
	for i, f := range p.Forks {
		if err := validateForkSetup(f.Fork); err != nil {
			return fmt.Errorf("fork option %d: %w", i, err)
		}
		if err := f.LowerCup.Validate(); err != nil {
			return fmt.Errorf("fork option %d lower cup: %w", i, err)
		}
	}
	return nil
}

func fitBuilds(setup assembly.BikeSetup, target assembly.FitTarget, opts testPartOptions, weights assembly.ScoreWeights, limit int) (assembly.BuildRanking, error) {
	if err := opts.Validate(); err != nil {
		return assembly.BuildRanking{}, err
	}
	frame, err := parts.NewFrame(frameDims(setup.Frame))
	if err != nil {
		return assembly.BuildRanking{}, err
	}
	post, err := parts.NewRigidPost(setup.Seatpost.Spec.TotalLengthMm, setup.Seatpost.Spec.MinInsertionMm, setup.Seatpost.Spec.MaxInsertionMm, setup.Seatpost.Spec.SetbackMm, setup.Seatpost.Spec.RailClampLengthMm)
	if err != nil {
		return assembly.BuildRanking{}, err
	}
	saddle, err := parts.NewSaddle(parts.SaddleDimensions{
		RailCenterToBrpMm: setup.Saddle.RailCenterToBrpMm, RailCenterToSitBonesMm: setup.Saddle.RailCenterToSitBonesMm,
		RailToBrpHeightMm: setup.Saddle.RailToBrpHeightMm, SitBonesElevationMm: setup.Saddle.SitBonesElevationMm,
		RailLengthMm: setup.Saddle.RailLengthMm,
	})
	if err != nil {
		return assembly.BuildRanking{}, err
	}
	var bars []parts.Handlebar
	hasBarOpts := len(opts.Handlebars) > 0
	if hasBarOpts {
		for _, bs := range opts.Handlebars {
			bar, err := parts.NewHandlebar(parts.HandlebarDimensions{
				StockWidthMm: bs.StockWidthMm, CurrentWidthMm: bs.CurrentWidthMm,
				BacksweepDeg: bs.BacksweepDeg, UpsweepDeg: bs.UpsweepDeg,
				StatedRiseMm: bs.StatedRiseMm, RiseMode: bs.RiseMode,
				BendStartMm: bs.BendStartMm, GripInsetMm: bs.GripInsetMm,
			})
			if err != nil {
				return assembly.BuildRanking{}, err
			}
			bars = append(bars, bar)
		}
	} else {
		bar, err := parts.NewHandlebar(parts.HandlebarDimensions{
			StockWidthMm: setup.Handlebar.StockWidthMm, CurrentWidthMm: setup.Handlebar.CurrentWidthMm,
			BacksweepDeg: setup.Handlebar.BacksweepDeg, UpsweepDeg: setup.Handlebar.UpsweepDeg,
			StatedRiseMm: setup.Handlebar.StatedRiseMm, RiseMode: setup.Handlebar.RiseMode,
			BendStartMm: setup.Handlebar.BendStartMm, GripInsetMm: setup.Handlebar.GripInsetMm,
		})
		if err != nil {
			return assembly.BuildRanking{}, err
		}
		bars = []parts.Handlebar{bar}
	}
	frontOpts := assembly.FrontBuildOptions{
		StemClampHeightMm: setup.Stem.ClampHeightMm,
		Stems:             opts.Stems,
		SpacerStepMm:      opts.SpacerStepMm,
		Handlebars:        bars,
		HasHandlebarOpts:  hasBarOpts,
		DynamicBarRollDeg: setup.Handlebar.BarRollDeg,
	}
	type forkChoice struct {
		fromOpts bool
		idx      int
		fork     assembly.ForkSetup
		cup      parts.LowerCupSetup
	}
	forks := []forkChoice{{fork: setup.Fork, cup: setup.LowerCup}}
	if len(opts.Forks) > 0 {
		forks = make([]forkChoice, len(opts.Forks))
		for i, f := range opts.Forks {
			forks[i] = forkChoice{fromOpts: true, idx: i, fork: f.Fork, cup: f.LowerCup}
		}
	}
	var best []assembly.ScoredBuild
	evaluated := 0
	for _, fc := range forks {
		fm, err := forkFromSetup(fc.fork)
		if err != nil {
			return assembly.BuildRanking{}, err
		}
		fs, err := assembly.MateFrameset(frame, fc.cup, setup.Stem.UpperStackMm, fm, setup.Wheels)
		if err != nil {
			return assembly.BuildRanking{}, err
		}
		if setup.Stem.MaxSpacersMm != parts.DefaultMaxSpacersMm {
			fs, err = fs.WithMaxSpacers(setup.Stem.MaxSpacersMm)
			if err != nil {
				return assembly.BuildRanking{}, err
			}
		}
		rear, err := assembly.OpenRearCockpit(fs, post, saddle, setup.Saddle.RailPitchDeg)
		if err != nil {
			return assembly.BuildRanking{}, err
		}
		var seated *assembly.SeatedFrameset
		if target.BRP != nil {
			seated, _, err = rear.FitToBRP(*target.BRP)
		} else {
			seated, err = rear.Clamp(setup.Seatpost.InsertionMm, setup.Saddle.RailOffsetMm)
		}
		if err != nil {
			return assembly.BuildRanking{}, err
		}
		sub, err := assembly.FitFrontBuilds(seated, target, frontOpts, weights, limit)
		if err != nil {
			return assembly.BuildRanking{}, err
		}
		evaluated += sub.Evaluated
		for _, cand := range sub.Builds {
			cand.HasForkOption = fc.fromOpts
			cand.ForkIndex = fc.idx
			cand.Placement.Setup.Stem.MinLengthMm = setup.Stem.MinLengthMm
			cand.Placement.Setup.Stem.MaxLengthMm = setup.Stem.MaxLengthMm
			if len(best) == limit && assembly.CompareScoredBuilds(cand, best[len(best)-1]) >= 0 {
				continue
			}
			i := sort.Search(len(best), func(i int) bool { return assembly.CompareScoredBuilds(cand, best[i]) < 0 })
			if len(best) < limit {
				best = append(best, assembly.ScoredBuild{})
			}
			copy(best[i+1:], best[i:len(best)-1])
			best[i] = cand
		}
	}
	return assembly.BuildRanking{Builds: best, Evaluated: evaluated}, nil
}
