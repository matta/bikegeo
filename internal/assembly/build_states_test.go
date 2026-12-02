package assembly_test

import (
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

func TestBuildStaticVsDynamicRigidClamping(t *testing.T) {
	frame, err := parts.NewFrame(fenrirSizeLDims())
	if err != nil {
		t.Fatalf("NewFrame: %v", err)
	}
	fork, err := parts.NewSuspensionFork(530.0, 44.0, parts.Travel120, parts.PhysicalSteererTapered, 20.0)
	if err != nil {
		t.Fatalf("NewSuspensionFork: %v", err)
	}
	fs, err := assembly.MateFrameset(frame, fenrirEc44Cup(), parts.DefaultUpperStackMm, fork, fenrirWheels())
	if err != nil {
		t.Fatalf("MateFrameset: %v", err)
	}

	sagStep := pose.NewVector(parts.SeatpostLocal, -6.0, 5.0)
	post, err := parts.NewLinkagePost(350.0, 100.0, 250.0, 7.0, 30.0, sagStep)
	if err != nil {
		t.Fatalf("NewLinkagePost: %v", err)
	}
	saddle := catalog.DefaultSaddle().Part
	stem, err := parts.NewStem(40.0, 60.0, -6.0)
	if err != nil {
		t.Fatalf("NewStem: %v", err)
	}
	bar, err := parts.NewHandlebar(persuader800Dims())
	if err != nil {
		t.Fatalf("NewHandlebar: %v", err)
	}

	const (
		dynamicRailPitch pose.Deg = 5.0
		dynamicBarRoll   pose.Deg = 7.5
	)

	rear, err := assembly.OpenRearCockpit(fs, post, saddle, dynamicRailPitch)
	if err != nil {
		t.Fatalf("OpenRearCockpit: %v", err)
	}
	installed, err := rear.Clamp(150.0, 8.0)
	if err != nil {
		t.Fatalf("rear.Clamp: %v", err)
	}
	brpTarget := installed.DynamicSaddle().BRP.Origin()
	seated, limited, err := rear.FitToBRP(brpTarget)
	if err != nil || len(limited) != 0 {
		t.Fatalf("reachable BRP fit: limited by %v, err %v", limited, err)
	}
	build, err := seated.AttachFront(20.0, stem, bar, dynamicBarRoll)
	if err != nil {
		t.Fatalf("AttachFront: %v", err)
	}

	dyn := build.Place(bounds.Dynamic)
	stat := build.Place(bounds.Static)

	if dyn.State != bounds.Dynamic || stat.State != bounds.Static {
		t.Fatalf("States = (%q, %q), want (dynamic, static)", dyn.State, stat.State)
	}
	assertNear(t, "dynamic RailClamp heading", float64(dyn.Saddle.RailClamp.HeadingDeg()), float64(dynamicRailPitch), 1e-12)
	assertNear(t, "dynamic BRP heading", float64(dyn.Saddle.BRP.HeadingDeg()), float64(dynamicRailPitch), 1e-12)
	assertNear(t, "dynamic SitBones heading", float64(dyn.Saddle.SitBones.HeadingDeg()), float64(dynamicRailPitch), 1e-12)
	assertNear(t, "dynamic BarCenter heading", float64(dyn.Handlebar.BarCenter.HeadingDeg()), float64(-dynamicBarRoll), 1e-12)
	assertNear(t, "dynamic HandGrip heading", float64(dyn.Handlebar.HandGrip.HeadingDeg()), float64(-dynamicBarRoll), 1e-12)

	if dyn.Bounds.SeatpostInsertion.Field != bounds.InputSeatpostInsertion {
		t.Errorf("SeatpostInsertion bound = %+v", dyn.Bounds.SeatpostInsertion)
	}
	if dyn.Bounds.SaddleRailOffset.Field != bounds.InputSaddleRailOffset {
		t.Errorf("SaddleRailOffset bound = %+v", dyn.Bounds.SaddleRailOffset)
	}
	assertNear(t, "fitted insertion", dyn.Bounds.SeatpostInsertion.Value, 150, 1e-9)
	assertNear(t, "fitted rail offset", dyn.Bounds.SaddleRailOffset.Value, 8, 1e-9)
	assertNear(t, "fitted BRP miss", dyn.Saddle.BRP.Origin().DistanceTo(brpTarget), 0, 1e-9)
	railAngle := 5 * math.Pi / 180
	railCos, railSin := math.Cos(railAngle), math.Sin(railAngle)
	for _, landmark := range []struct {
		name   string
		placed pose.Point
		x, y   float64
	}{
		{"BRP", dyn.Saddle.BRP.Origin(), 20, 37.25},
		{"SitBones", dyn.Saddle.SitBones.Origin(), -47, 50},
	} {
		offset := landmark.placed.Sub(dyn.Saddle.RailCenter.Origin())
		assertNear(t, landmark.name+" offset X", offset.X(), landmark.x*railCos-landmark.y*railSin, 1e-9)
		assertNear(t, landmark.name+" offset Y", offset.Y(), landmark.x*railSin+landmark.y*railCos, 1e-9)
	}
	sliding := pose.Along(rear.Planar2DoF().AxisB.Heading, 1)
	assertNear(t, "BRP rail step X", sliding.X(), -railCos, 1e-9)
	assertNear(t, "BRP rail step Y", sliding.Y(), -railSin, 1e-9)
	if dyn.Bounds.StemSpacers.Field != bounds.InputStemSpacers || dyn.Bounds.StemSpacers.Value != 20.0 {
		t.Errorf("StemSpacers bound = %+v", dyn.Bounds.StemSpacers)
	}

	assertNear(t, "dynamic fork A2C", dyn.Frameset.LowerCupBottom.Origin().DistanceTo(dyn.Frameset.ForkSteererBase.Origin()), 506.0, 1e-12)
	assertNear(t, "static fork A2C", stat.Frameset.LowerCupBottom.Origin().DistanceTo(stat.Frameset.ForkSteererBase.Origin()), 530.0, 1e-12)
	assertNear(t, "dynamic EffectiveA2cMm", dyn.Frameset.EffectiveA2cMm, 506.0, 1e-12)
	assertNear(t, "static EffectiveA2cMm", stat.Frameset.EffectiveA2cMm, 530.0, 1e-12)
	assertNear(t, "dynamic ForkRakeMm", dyn.Frameset.ForkRakeMm, 44.0, 1e-12)
	assertNear(t, "dynamic WheelRadiusMm", dyn.Frameset.WheelRadiusMm, fenrirWheels().RadiusMm, 1e-12)
	assertNear(t, "dynamic Seatpost.ExposedMm", dyn.Seatpost.ExposedMm, 200.0, 1e-12)
	assertNear(t, "static Seatpost.ExposedMm", stat.Seatpost.ExposedMm, 200.0, 1e-12)

	// Verify Build part accessors and retained DynamicWorld placements.
	if travel, sagPct, ok := build.Fork().SagStatus(); !ok || travel != parts.Travel120 || sagPct != 20.0 {
		t.Errorf("build.Fork().SagStatus() = (%v, %v, %v), want (120mm, 20, true)", travel, sagPct, ok)
	}
	if build.Seatpost().TotalLengthMm() != 350.0 || build.Saddle().RailLengthMm() != 60 {
		t.Errorf("unexpected Seatpost or Saddle on Build")
	}
	if build.DynamicRailPitchDeg() != dynamicRailPitch || build.DynamicBarRollDeg() != dynamicBarRoll {
		t.Errorf("dynamic angles = (%v, %v), want (%v, %v)", build.DynamicRailPitchDeg(), build.DynamicBarRollDeg(), dynamicRailPitch, dynamicBarRoll)
	}
	if build.Stem().LengthMm() != 60.0 || build.Handlebar().Dimensions().BacksweepDeg != persuader800Dims().BacksweepDeg {
		t.Errorf("unexpected Stem or Handlebar on Build")
	}
	if build.DynamicFrameset().HeadTubeTop != dyn.Frameset.HeadTubeTop ||
		build.DynamicStem().BarClamp != dyn.Stem.BarClamp ||
		build.DynamicHandlebar().HandGrip != dyn.Handlebar.HandGrip {
		t.Errorf("retained Dynamic* placements disagree with Build.Place(Dynamic)")
	}

	// Verify FramesetPlacement.Nodes (3 nodes) and Placement.Nodes (9 coordinate systems).
	wantSystems := []pose.CoordinateSystem{
		parts.FrameLocal,
		parts.LowerHeadsetLocal,
		parts.ForkLocal,
		parts.SeatTubeCollar,
		parts.RailClampLocal,
		parts.SaddleLocal,
		parts.SteererLocal,
		parts.StemLocal,
		parts.HandlebarLocal,
	}
	if len(dyn.Frameset.Nodes) != 3 {
		t.Fatalf("len(dyn.Frameset.Nodes) = %d, want 3", len(dyn.Frameset.Nodes))
	}
	if len(dyn.Nodes) != len(wantSystems) || len(stat.Nodes) != len(wantSystems) {
		t.Fatalf("len(Nodes) = (%d, %d), want %d", len(dyn.Nodes), len(stat.Nodes), len(wantSystems))
	}
	for i, wantSrc := range wantSystems {
		if got := dyn.Nodes[i].Transform.Src(); got != wantSrc {
			t.Errorf("dyn.Nodes[%d].Transform.Src() = %s, want %s", i, got, wantSrc)
		}
		if got := dyn.Nodes[i].Transform.Dst(); got != bounds.DynamicWorld {
			t.Errorf("dyn.Nodes[%d].Transform.Dst() = %s, want %s", i, got, bounds.DynamicWorld)
		}
		if got := stat.Nodes[i].Transform.Src(); got != wantSrc {
			t.Errorf("stat.Nodes[%d].Transform.Src() = %s, want %s", i, got, wantSrc)
		}
		if got := stat.Nodes[i].Transform.Dst(); got != bounds.StaticWorld {
			t.Errorf("stat.Nodes[%d].Transform.Dst() = %s, want %s", i, got, bounds.StaticWorld)
		}
	}
	pitchDelta := stat.Frameset.PitchDeg() - dyn.Frameset.PitchDeg()
	if pitchDelta <= 0 {
		t.Fatalf("expected positive pitchDelta on unload, got %v°", pitchDelta)
	}

	dynToStat := pose.NewTransform(bounds.DynamicWorld, bounds.StaticWorld, pose.Origin(bounds.StaticWorld), pitchDelta)
	for _, lm := range []struct {
		name string
		dyn  pose.Pose
		stat pose.Pose
	}{
		{"RearAxle", dyn.Frameset.RearAxle, stat.Frameset.RearAxle},
		{"SeatTubeTop", dyn.Frameset.SeatTubeTop, stat.Frameset.SeatTubeTop},
		{"ShaftTop", dyn.Seatpost.ShaftTop, stat.Seatpost.ShaftTop},
		{"HeadTubeTop", dyn.Frameset.HeadTubeTop, stat.Frameset.HeadTubeTop},
		{"HeadTubeBottom", dyn.Frameset.HeadTubeBottom, stat.Frameset.HeadTubeBottom},
		{"LowerCupBottom", dyn.Frameset.LowerCupBottom, stat.Frameset.LowerCupBottom},
		{"CoverTop", dyn.Stem.CoverTop, stat.Stem.CoverTop},
		{"SpacerTop", dyn.Stem.SpacerTop, stat.Stem.SpacerTop},
		{"SteererClamp", dyn.Stem.SteererClamp, stat.Stem.SteererClamp},
		{"BarClamp", dyn.Stem.BarClamp, stat.Stem.BarClamp},
		{"BarCenter", dyn.Handlebar.BarCenter, stat.Handlebar.BarCenter},
		{"HandGrip", dyn.Handlebar.HandGrip, stat.Handlebar.HandGrip},
	} {
		want := dynToStat.ApplyPose(lm.dyn)
		assertNear(t, lm.name+".X", lm.stat.Origin().X(), want.Origin().X(), 1e-12)
		assertNear(t, lm.name+".Y", lm.stat.Origin().Y(), want.Origin().Y(), 1e-12)
		assertNear(t, lm.name+".Heading", float64(lm.stat.HeadingDeg()), float64(want.HeadingDeg()), 1e-12)
	}

	unloadInShaft := pose.NewVector(parts.SeatpostLocal, 6.0, -5.0)
	unloadInStaticWorld := stat.Seatpost.SeatTubeTop.Anchor(parts.SeatpostLocal).ApplyVector(unloadInShaft)

	// Project the nose station onto the rails because the tip height is unmeasured.
	noseStation := pose.NewPoint(parts.SaddleLocal, saddle.Dimensions().NoseXMm, 0)
	dynamicNose := dyn.Saddle.SaddleInTarget.ApplyPoint(noseStation)
	staticNose := stat.Saddle.SaddleInTarget.ApplyPoint(noseStation)
	wantStaticNose := dynToStat.ApplyPoint(dynamicNose).Add(unloadInStaticWorld)
	assertNear(t, "unloaded nose station miss", staticNose.DistanceTo(wantStaticNose), 0, 1e-9)

	for _, lm := range []struct {
		name string
		dyn  pose.Pose
		stat pose.Pose
	}{
		{"RailPivot", dyn.Seatpost.RailPivot, stat.Seatpost.RailPivot},
		{"RailClamp", dyn.Saddle.RailClamp, stat.Saddle.RailClamp},
		{"RailCenter", dyn.Saddle.RailCenter, stat.Saddle.RailCenter},
		{"BRP", dyn.Saddle.BRP, stat.Saddle.BRP},
		{"SitBones", dyn.Saddle.SitBones, stat.Saddle.SitBones},
	} {
		rotated := dynToStat.ApplyPose(lm.dyn)
		wantOrigin := rotated.Origin().Add(unloadInStaticWorld)
		assertNear(t, lm.name+".X", lm.stat.Origin().X(), wantOrigin.X(), 1e-12)
		assertNear(t, lm.name+".Y", lm.stat.Origin().Y(), wantOrigin.Y(), 1e-12)
		assertNear(t, lm.name+".Heading", float64(lm.stat.HeadingDeg()), float64(rotated.HeadingDeg()), 1e-12)
	}

	assertNear(t, "static BRP heading = dynamic + pitchDelta",
		float64(stat.Saddle.BRP.HeadingDeg()), float64(dynamicRailPitch+pitchDelta), 1e-12)
	assertNear(t, "static HandGrip heading = -dynamicBarRoll + pitchDelta",
		float64(stat.Handlebar.HandGrip.HeadingDeg()), float64(-dynamicBarRoll+pitchDelta), 1e-12)

	assertNear(t, "dyn Summary.SaddleHeightMm", dyn.Summary.SaddleHeightMm, dyn.SaddleHeightMm(), 1e-12)
	assertNear(t, "stat Summary.BrpToGripDistMm", stat.Summary.BrpToGripDistMm, stat.BrpToGripDistMm(), 1e-12)
	assertNear(t, "stat Summary.TrailMm", stat.Summary.TrailMm, stat.Frameset.TrailMm(), 1e-12)

	lenRange, err := bounds.NewBoundedRange(40, 130, "min stem", "max stem")
	if err != nil {
		t.Fatalf("NewBoundedRange: %v", err)
	}
	front, err := assembly.OpenFrontCockpit(seated, -6, 40, lenRange, bar, dynamicBarRoll)
	if err != nil {
		t.Fatalf("OpenFrontCockpit: %v", err)
	}
	gripTarget := dyn.Handlebar.HandGrip.Origin()
	fittedBuild, limited, err := front.FitToGrip(gripTarget)
	if err != nil {
		t.Fatalf("front.FitToGrip: %v", err)
	}
	if len(limited) != 0 {
		t.Fatalf("expected reachable gripTarget, limited = %v", limited)
	}
	fittedDyn := fittedBuild.Place(bounds.Dynamic)
	assertNear(t, "fitted grip miss", gripTarget.DistanceTo(fittedDyn.Handlebar.HandGrip.Origin()), 0, 1e-9)
	assertNear(t, "fitted spacers", fittedDyn.Bounds.StemSpacers.Value, 20.0, 1e-6)
	assertNear(t, "fitted stem length", fittedDyn.Settings.StemLengthMm, 60.0, 1e-6)

	assertPanics(t, "Build.Place invalid LoadState", func() {
		_ = build.Place(bounds.LoadState("bad"))
	})
	assertPanics(t, "nil Build.Place", func() {
		var nilBuild *assembly.Build
		_ = nilBuild.Place(bounds.Dynamic)
	})
	if math.IsNaN(dyn.Summary.WheelbaseMm) {
		t.Error("unexpected NaN WheelbaseMm")
	}
}

func TestOtsoFenrirRearAndFrontCockpitsIntegration(t *testing.T) {
	frame := fenrirSizeLFrame()
	wheels := fenrirWheels()
	basisFork := testForkSetup{
		Spec: testForkSpec{StaticA2cMm: 495.0, RakeMm: 54.0, Steerer: parts.SteererBasis},
	}
	postSetup := testSeatpostSetup{Spec: genericPostSpec(0), InsertionMm: 180.576}
	saddleSetup := sqlab610DefaultSaddle()

	bikeSetup := testBikeSetup{
		Frame:     frame,
		LowerCup:  parts.LowerCupSetup{Standard: parts.LowerCupBareHeadTube, StackMm: 0.0},
		Fork:      basisFork,
		Wheels:    wheels,
		Seatpost:  postSetup,
		Saddle:    saddleSetup,
		Stem:      fenrirDefaultStem(),
		Handlebar: persuader800DefaultHandlebar(),
	}
	bike, err := placeBike(bikeSetup)
	if err != nil {
		t.Fatalf("PlaceBike: %v", err)
	}
	assertNear(t, "leveled BB to post top along seat axis", bike.SeatAxisToPostTopMm(), 709.424, 1e-9)
	assertNear(t, "basis leveled |BRP - BB|", bike.SaddleHeightMm(), 746.008, 0.001)
	assertNear(t, "seat tube top to shaft top", bike.Frameset.SeatTubeTop.Origin().DistanceTo(bike.Seatpost.ShaftTop.Origin()), postSetup.ExposedMm(), 1e-9)
	assertNear(t, "RailClamp.Heading", float64(bike.Saddle.RailClamp.HeadingDeg()), float64(saddleSetup.RailPitchDeg), 1e-12)

	// Installed Lithic fork default insertion check.
	installedBike, err := placeBike(fenrirFittingSetup())
	if err != nil {
		t.Fatal(err)
	}
	assertNear(t, "installed Lithic |BRP - BB|", installedBike.SaddleHeightMm(), 745.619, 0.001)
	assertNear(t, "installed Lithic BRP.X", installedBike.Saddle.BRP.Origin().X(), -155.065, 0.001)
	assertNear(t, "installed Lithic BRP.Y", installedBike.Saddle.BRP.Origin().Y(), 729.317, 0.001)

	// Installed Fox 34 120 mm at 20% sag front cockpit check.
	foxSetup := bikeSetup
	foxSetup.LowerCup = parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12.0}
	foxSetup.Fork = testForkSetup{
		Spec:   testForkSpec{StaticA2cMm: 530.0, Travel: parts.Travel120, RakeMm: 44.0, Steerer: parts.SteererTapered},
		SagPct: 20.0,
	}
	foxSetup.Seatpost = testSeatpostSetup{Spec: genericPostSpec(0), InsertionMm: 136.5}
	foxBike, err := placeBike(foxSetup)
	if err != nil {
		t.Fatalf("PlaceBike Fox 34: %v", err)
	}
	assertNear(t, "HandLateralMm", foxBike.Handlebar.HandLateralMm, 330.0, 1e-12)
	st := foxSetup.Stem
	assertNear(t, "stack distance", foxBike.Frameset.HeadTubeTop.Origin().DistanceTo(foxBike.Stem.SteererClamp.Origin()), st.UpperStackMm+st.SpacersMm+st.ClampHeightMm/2.0, 1e-9)
	assertNear(t, "stem length", foxBike.Stem.SteererClamp.Origin().DistanceTo(foxBike.Stem.BarClamp.Origin()), st.LengthMm, 1e-9)
}
