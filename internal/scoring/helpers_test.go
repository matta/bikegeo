package scoring_test

import (
	"fmt"
	"math"
	"sort"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/scoring"
)

var (
	fitReportBRP    = pose.NewPoint(bounds.DynamicWorld, -219, 713.1)
	fitReportGrip   = pose.NewPoint(bounds.DynamicWorld, 481, 726)
	gateTradeOffBRP = pose.NewPoint(bounds.DynamicWorld, -175.242919, 710.580028)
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

func isFiniteVal(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func fenrirSizeLFrame() assembly.FrameSetup {
	return assembly.FrameSetup{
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

func genericPostSpec(setbackMm float64) assembly.SeatpostSpec {
	return assembly.SeatpostSpec{
		TotalLengthMm: 400.0, MaxInsertionMm: 365, MinInsertionMm: 100,
		SetbackMm: setbackMm, RailClampLengthMm: 30,
	}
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

func fenrirFittingSetup() assembly.BikeSetup {
	return assembly.BikeSetup{
		Frame:    fenrirSizeLFrame(),
		LowerCup: fenrirEc44Cup(),
		Fork: assembly.ForkSetup{
			Spec:   assembly.ForkSpec{StaticA2cMm: 495.0, Travel: parts.TravelRigid, RakeMm: 54.0, Steerer: parts.SteererTapered},
			SagPct: 0.0,
		},
		Wheels:    fenrirWheels(),
		Seatpost:  assembly.SeatpostSetup{Spec: genericPostSpec(0), InsertionMm: 180.576},
		Saddle:    sqlab610DefaultSaddle(),
		Stem:      fenrirDefaultStem(),
		Handlebar: persuader800DefaultHandlebar(),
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

func assembleBuild(setup assembly.BikeSetup) (*assembly.Build, error) {
	fs, post, saddle, stem, bar, err := setupToParts(setup)
	if err != nil {
		return nil, err
	}
	rear, err := assembly.OpenRearCockpit(fs, post, saddle, setup.Saddle.RailPitchDeg)
	if err != nil {
		return nil, err
	}
	seated, err := rear.Clamp(setup.Seatpost.InsertionMm, setup.Saddle.RailOffsetMm)
	if err != nil {
		return nil, err
	}
	return seated.AttachFront(setup.Stem.SpacersMm, stem, bar, setup.Handlebar.BarRollDeg)
}

func mustBuild(t *testing.T, setup assembly.BikeSetup) *assembly.Build {
	t.Helper()
	b, err := assembleBuild(setup)
	if err != nil {
		t.Fatalf("assembleBuild: %v", err)
	}
	return b
}

func placeBike(setup assembly.BikeSetup) (assembly.Placement, error) {
	b, err := assembleBuild(setup)
	if err != nil {
		return assembly.Placement{}, err
	}
	placed := b.Place(bounds.Dynamic)
	placed.Setup.Stem.MinLengthMm = setup.Stem.MinLengthMm
	placed.Setup.Stem.MaxLengthMm = setup.Stem.MaxLengthMm
	return placed, nil
}

func gripPlacement(t *testing.T, setup assembly.BikeSetup) assembly.Placement {
	t.Helper()
	p, err := placeBike(setup)
	if err != nil {
		t.Fatalf("placeBike: %v", err)
	}
	return p
}

func gripOf(t *testing.T, setup assembly.BikeSetup) pose.Point {
	t.Helper()
	return gripPlacement(t, setup).Handlebar.HandGrip.Origin()
}

func applyFitting(setup assembly.BikeSetup, target assembly.FitTarget) (assembly.Fitting, error) {
	if target.BRP == nil && target.HandGrip == nil {
		return assembly.Fitting{}, fmt.Errorf("fit target has no landmarks")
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
	stem, err := parts.NewStem(setup.Stem.ClampHeightMm, setup.Stem.LengthMm, setup.Stem.AngleDeg)
	if err != nil {
		return assembly.Fitting{}, err
	}
	build, err := seated.AttachFront(setup.Stem.SpacersMm, stem, bar, setup.Handlebar.BarRollDeg)
	if err != nil {
		return assembly.Fitting{}, err
	}
	placement := build.Place(bounds.Dynamic)
	placement.Setup.Stem.MinLengthMm = setup.Stem.MinLengthMm
	placement.Setup.Stem.MaxLengthMm = setup.Stem.MaxLengthMm
	fit := assembly.Fitting{Placement: placement, Outcome: assembly.FitReached}
	if target.BRP != nil {
		p := *target.BRP
		fit.Target.BRP = &p
	}
	if len(limitedBy) > 0 {
		fit.Outcome = assembly.FitLimited
		fit.LimitedBy = limitedBy
	}
	return fit, nil
}

func mustFit(t *testing.T, setup assembly.BikeSetup, target pose.Point) assembly.Fitting {
	t.Helper()
	fit, err := applyFitting(setup, assembly.FitTarget{BRP: &target})
	if err != nil {
		t.Fatalf("applyFitting: %v", err)
	}
	return fit
}

type testForkOption struct {
	Fork     assembly.ForkSetup
	LowerCup parts.LowerCupSetup
}

type testPartOptions struct {
	Stems        []scoring.StemOption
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

func fitBuilds(setup assembly.BikeSetup, target assembly.FitTarget, opts testPartOptions, weights scoring.ScoreWeights, limit int) (scoring.BuildRanking, error) {
	if err := opts.Validate(); err != nil {
		return scoring.BuildRanking{}, err
	}
	frame, err := parts.NewFrame(frameDims(setup.Frame))
	if err != nil {
		return scoring.BuildRanking{}, err
	}
	post, err := parts.NewRigidPost(setup.Seatpost.Spec.TotalLengthMm, setup.Seatpost.Spec.MinInsertionMm, setup.Seatpost.Spec.MaxInsertionMm, setup.Seatpost.Spec.SetbackMm, setup.Seatpost.Spec.RailClampLengthMm)
	if err != nil {
		return scoring.BuildRanking{}, err
	}
	saddle, err := parts.NewSaddle(parts.SaddleDimensions{
		RailCenterToBrpMm: setup.Saddle.RailCenterToBrpMm, RailCenterToSitBonesMm: setup.Saddle.RailCenterToSitBonesMm,
		RailToBrpHeightMm: setup.Saddle.RailToBrpHeightMm, SitBonesElevationMm: setup.Saddle.SitBonesElevationMm,
		RailLengthMm: setup.Saddle.RailLengthMm,
	})
	if err != nil {
		return scoring.BuildRanking{}, err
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
				return scoring.BuildRanking{}, err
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
			return scoring.BuildRanking{}, err
		}
		bars = []parts.Handlebar{bar}
	}
	frontOpts := scoring.FrontBuildOptions{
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
	var best []scoring.ScoredBuild
	evaluated := 0
	for _, fc := range forks {
		fm, err := forkFromSetup(fc.fork)
		if err != nil {
			return scoring.BuildRanking{}, err
		}
		fs, err := assembly.MateFrameset(frame, fc.cup, setup.Stem.UpperStackMm, fm, setup.Wheels)
		if err != nil {
			return scoring.BuildRanking{}, err
		}
		if setup.Stem.MaxSpacersMm != parts.DefaultMaxSpacersMm {
			fs, err = fs.WithMaxSpacers(setup.Stem.MaxSpacersMm)
			if err != nil {
				return scoring.BuildRanking{}, err
			}
		}
		rear, err := assembly.OpenRearCockpit(fs, post, saddle, setup.Saddle.RailPitchDeg)
		if err != nil {
			return scoring.BuildRanking{}, err
		}
		var seated *assembly.SeatedFrameset
		if target.BRP != nil {
			seated, _, err = rear.FitToBRP(*target.BRP)
		} else {
			seated, err = rear.Clamp(setup.Seatpost.InsertionMm, setup.Saddle.RailOffsetMm)
		}
		if err != nil {
			return scoring.BuildRanking{}, err
		}
		sub, err := scoring.FitFrontBuilds(seated, target, frontOpts, weights, limit)
		if err != nil {
			return scoring.BuildRanking{}, err
		}
		evaluated += sub.Evaluated
		for _, cand := range sub.Builds {
			cand.HasForkOption = fc.fromOpts
			cand.ForkIndex = fc.idx
			cand.Placement.Setup.Stem.MinLengthMm = setup.Stem.MinLengthMm
			cand.Placement.Setup.Stem.MaxLengthMm = setup.Stem.MaxLengthMm
			if len(best) == limit && scoring.CompareScoredBuilds(cand, best[len(best)-1]) >= 0 {
				continue
			}
			i := sort.Search(len(best), func(i int) bool { return scoring.CompareScoredBuilds(cand, best[i]) < 0 })
			if len(best) < limit {
				best = append(best, scoring.ScoredBuild{})
			}
			copy(best[i+1:], best[i:len(best)-1])
			best[i] = cand
		}
	}
	return scoring.BuildRanking{Builds: best, Evaluated: evaluated}, nil
}
