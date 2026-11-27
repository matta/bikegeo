package parts_test

import (
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

func TestPlaceHandlebarWorkedExamplesAndRiseModes(t *testing.T) {
	knuckle := parts.HandlebarDimensions{
		StockWidthMm: 800.0,
		BacksweepDeg: 16.0,
		UpsweepDeg:   4.0,
		StatedRiseMm: 30.0,
		RiseMode:     parts.RiseModeStandardKnuckle,
		BendStartMm:  85.0,
		GripInsetMm:  65.0,
	}

	steerer := pose.NewPose(pose.NewPoint(bounds.DynamicWorld, 400, 600), 180.0-70.0).Anchor(parts.SteererLocal)
	stem, err := placeStem(steerer, testStemSetup{
		UpperStackMm:  10,
		SpacersMm:     15,
		MaxSpacersMm:  30,
		ClampHeightMm: 40,
		LengthMm:      80,
		AngleDeg:      -6,
	})
	if err != nil {
		t.Fatalf("PlaceStem: %v", err)
	}
	bar, err := placeHandlebar(stem.BarClamp, knuckle, 10.0)
	if err != nil {
		t.Fatalf("PlaceHandlebar knuckle(+10°): %v", err)
	}

	dx0 := -250.0 * math.Tan(16.0*math.Pi/180.0)
	dy0 := 30.0 + 250.0*math.Tan(4.0*math.Pi/180.0)
	c10, s10 := math.Cos(10.0*math.Pi/180.0), math.Sin(10.0*math.Pi/180.0)
	wantDX := dx0*c10 + dy0*s10
	wantDY := -dx0*s10 + dy0*c10

	assertNear(t, "HandLateralMm", bar.HandLateralMm, 335.0, 1e-12)
	assertNear(t, "HandGrip.X", bar.HandGrip.Origin().X(), stem.BarClamp.Origin().X()+wantDX, 1e-9)
	assertNear(t, "HandGrip.Y", bar.HandGrip.Origin().Y(), stem.BarClamp.Origin().Y()+wantDY, 1e-9)
	assertNear(t, "BarCenter.HeadingDeg", float64(bar.BarCenter.HeadingDeg()), -10.0, 1e-12)
	assertNear(t, "HandGrip.HeadingDeg", float64(bar.HandGrip.HeadingDeg()), -10.0, 1e-12)

	barNeg, err := placeHandlebar(stem.BarClamp, knuckle, -10.0)
	if err != nil {
		t.Fatalf("PlaceHandlebar knuckle(-10°): %v", err)
	}
	assertNear(t, "HandGrip(-10°).X", barNeg.HandGrip.Origin().X(), stem.BarClamp.Origin().X()+(dx0*c10-dy0*s10), 1e-9)
	assertNear(t, "HandGrip(-10°).Y", barNeg.HandGrip.Origin().Y(), stem.BarClamp.Origin().Y()+(dx0*s10+dy0*c10), 1e-9)

	cutBarEnd := parts.HandlebarDimensions{
		StockWidthMm:   800.0,
		CurrentWidthMm: 760.0,
		BacksweepDeg:   20.0,
		UpsweepDeg:     4.0,
		StatedRiseMm:   50.0,
		RiseMode:       parts.RiseModeBarEndCenter,
		BendStartMm:    135.0,
		GripInsetMm:    65.0,
	}
	barCut, err := placeHandlebar(stem.BarClamp, cutBarEnd, 0.0)
	if err != nil {
		t.Fatalf("PlaceHandlebar cut bar-end: %v", err)
	}
	yk := 50.0 - 265.0*math.Tan(4.0*math.Pi/180.0)
	wantCutDX := -180.0 * math.Tan(20.0*math.Pi/180.0)
	wantCutDY := yk + 180.0*math.Tan(4.0*math.Pi/180.0)
	assertNear(t, "cut bar-end HandLateralMm", barCut.HandLateralMm, 315.0, 1e-12)
	assertNear(t, "cut bar-end HandGrip.X", barCut.HandGrip.Origin().X(), stem.BarClamp.Origin().X()+wantCutDX, 1e-9)
	assertNear(t, "cut bar-end HandGrip.Y", barCut.HandGrip.Origin().Y(), stem.BarClamp.Origin().Y()+wantCutDY, 1e-9)

	narrow := knuckle
	narrow.CurrentWidthMm = 280.0
	barNarrow, err := placeHandlebar(stem.BarClamp, narrow, 0.0)
	if err != nil {
		t.Fatalf("PlaceHandlebar narrow: %v", err)
	}
	assertNear(t, "narrow HandLateralMm", barNarrow.HandLateralMm, 75.0, 1e-12)
	assertNear(t, "narrow HandGrip.X", barNarrow.HandGrip.Origin().X(), stem.BarClamp.Origin().X(), 1e-12)
	assertNear(t, "narrow HandGrip.Y", barNarrow.HandGrip.Origin().Y(), stem.BarClamp.Origin().Y()+30.0, 1e-12)
}

func TestPlaceHandlebarWorldRelativeRollAcrossAttitudesAndStems(t *testing.T) {
	dims := persuader800Dims()
	const barRollDeg pose.Deg = -7.5

	placeFor := func(hta, stemAngle pose.Deg) (parts.StemPlacement, parts.HandlebarPlacement) {
		steerer := pose.NewPose(pose.NewPoint(bounds.DynamicWorld, 430, 625), 180.0-hta).Anchor(parts.SteererLocal)
		stem, err := placeStem(steerer, testStemSetup{
			UpperStackMm:  11,
			SpacersMm:     15,
			MaxSpacersMm:  30,
			ClampHeightMm: 40,
			LengthMm:      80,
			AngleDeg:      stemAngle,
		})
		if err != nil {
			t.Fatalf("PlaceStem(hta=%v, stem=%v): %v", hta, stemAngle, err)
		}
		bar, err := placeHandlebar(stem.BarClamp, dims, barRollDeg)
		if err != nil {
			t.Fatalf("PlaceHandlebar(hta=%v, stem=%v): %v", hta, stemAngle, err)
		}
		return stem, bar
	}

	refStem, refBar := placeFor(70.0, -6.0)
	refDX := refBar.HandGrip.Origin().X() - refStem.BarClamp.Origin().X()
	refDY := refBar.HandGrip.Origin().Y() - refStem.BarClamp.Origin().Y()

	for _, cfg := range []struct {
		hta, stem pose.Deg
	}{
		{64.0, -17.0},
		{64.0, 17.0},
		{73.5, 0.0},
		{73.5, 25.0},
	} {
		stem, bar := placeFor(cfg.hta, cfg.stem)
		assertNear(t, "dX invariant", bar.HandGrip.Origin().X()-stem.BarClamp.Origin().X(), refDX, 1e-9)
		assertNear(t, "dY invariant", bar.HandGrip.Origin().Y()-stem.BarClamp.Origin().Y(), refDY, 1e-9)
		assertNear(t, "HandGrip heading", float64(bar.HandGrip.HeadingDeg()), 7.5, 1e-12)
	}
}

func TestPlaceHandlebarValidationAndRejectsLocalPose(t *testing.T) {
	validPose := pose.NewPose(pose.NewPoint(bounds.DynamicWorld, 460, 700), -15)
	valid := persuader800Dims()

	mut := func(fn func(*parts.HandlebarDimensions)) parts.HandlebarDimensions {
		d := valid
		fn(&d)
		return d
	}

	cases := []struct {
		name string
		pose pose.Pose
		dims parts.HandlebarDimensions
		roll pose.Deg
	}{
		{"NaN origin X", pose.NewPose(pose.NewPoint(bounds.DynamicWorld, math.NaN(), 700), 0), valid, 0},
		{"Inf heading", pose.NewPose(pose.NewPoint(bounds.DynamicWorld, 460, 700), pose.Deg(math.Inf(1))), valid, 0},
		{"zero effective width", validPose, mut(func(d *parts.HandlebarDimensions) { d.StockWidthMm = 0; d.CurrentWidthMm = 0 }), 0},
		{"negative current width", validPose, mut(func(d *parts.HandlebarDimensions) { d.CurrentWidthMm = -10 }), 0},
		{"current width exceeds stock", validPose, mut(func(d *parts.HandlebarDimensions) { d.CurrentWidthMm = 820 }), 0},
		{"negative stock width in knuckle mode", validPose, mut(func(d *parts.HandlebarDimensions) {
			d.RiseMode = parts.RiseModeStandardKnuckle
			d.StockWidthMm = -10
			d.CurrentWidthMm = 760
		}), 0},
		{"empty rise mode", validPose, mut(func(d *parts.HandlebarDimensions) { d.RiseMode = "" }), 0},
		{"unsupported rise mode", validPose, mut(func(d *parts.HandlebarDimensions) { d.RiseMode = "unknown_mode" }), 0},
		{"bar-end mode without stock width", validPose, mut(func(d *parts.HandlebarDimensions) { d.StockWidthMm = 0; d.CurrentWidthMm = 760 }), 0},
		{"bar-end mode bend exceeds stock half-width", validPose, mut(func(d *parts.HandlebarDimensions) { d.BendStartMm = 405 }), 0},
		{"negative bend start", validPose, mut(func(d *parts.HandlebarDimensions) { d.BendStartMm = -1 }), 0},
		{"NaN stated rise", validPose, mut(func(d *parts.HandlebarDimensions) { d.StatedRiseMm = math.NaN() }), 0},
		{"backsweep 90 deg", validPose, mut(func(d *parts.HandlebarDimensions) { d.BacksweepDeg = 90 }), 0},
		{"upsweep -90 deg", validPose, mut(func(d *parts.HandlebarDimensions) { d.UpsweepDeg = -90 }), 0},
		{"zero grip inset", validPose, mut(func(d *parts.HandlebarDimensions) { d.GripInsetMm = 0 }), 0},
		{"grip inset >= half width", validPose, mut(func(d *parts.HandlebarDimensions) { d.GripInsetMm = 400 }), 0},
		{"Inf bar roll", validPose, valid, pose.Deg(math.Inf(1))},
		{"translate overflow", pose.NewPose(pose.NewPoint(bounds.DynamicWorld, 0, math.MaxFloat64), 0), parts.HandlebarDimensions{
			StockWidthMm: 800,
			StatedRiseMm: math.MaxFloat64,
			RiseMode:     parts.RiseModeStandardKnuckle,
			GripInsetMm:  70,
		}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := placeHandlebar(tc.pose, tc.dims, tc.roll); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	assertPanics(t, "PlaceHandlebar SteererLocal pose", func() {
		_, _ = placeHandlebar(pose.OriginPose(parts.SteererLocal), valid, 0)
	})
}

func TestHandlebarIsolatedSketchAndMountHandlebar(t *testing.T) {
	bar, err := parts.NewHandlebar(persuader800Dims())
	if err != nil {
		t.Fatalf("NewHandlebar: %v", err)
	}
	if !bar.Valid() || bar.GripInBar().CoordinateSystem() != parts.HandlebarLocal {
		t.Fatalf("unexpected Handlebar metadata")
	}
	sketch := bar.LocalSketch()
	if len(sketch.Spans) != 0 || len(sketch.Segments) != 1 ||
		sketch.Segments[0].Kind != parts.SegHandlebarSweep ||
		sketch.Segments[0].From != pose.Origin(parts.HandlebarLocal) ||
		sketch.Segments[0].To != bar.GripInBar() {
		t.Errorf("unexpected Handlebar LocalSketch: %+v", sketch)
	}

	steererInFrame := pose.NewPose(pose.NewPoint(parts.FrameLocal, 428, 642), 111.75).Anchor(parts.SteererLocal)
	port, err := parts.NewSteererPort(steererInFrame, 11, 30)
	if err != nil {
		t.Fatalf("NewSteererPort: %v", err)
	}
	stem, err := parts.NewStem(40, 60, -6)
	if err != nil {
		t.Fatalf("NewStem: %v", err)
	}
	clampedStem, err := parts.MountStem(port, 20, stem)
	if err != nil {
		t.Fatalf("MountStem: %v", err)
	}

	frameToDynamic := pose.NewTransform(parts.FrameLocal, bounds.DynamicWorld, pose.Origin(bounds.DynamicWorld), -2.0)
	frameToStatic := pose.NewTransform(parts.FrameLocal, bounds.StaticWorld, pose.Origin(bounds.StaticWorld), -0.5)
	dynStem := clampedStem.Place(frameToDynamic)
	statStem := clampedStem.Place(frameToStatic)

	rollTurn := parts.BarTurnForWorldRoll(dynStem.BarClampInWorld.HeadingInDst(), 7.5)
	clampedBar, err := parts.MountHandlebar(clampedStem.BarClampInFrame(), bar, rollTurn)
	if err != nil {
		t.Fatalf("MountHandlebar: %v", err)
	}
	if clampedBar.LocalSketch().Segments[0].To != bar.GripInBar() {
		t.Error("ClampedHandlebar.LocalSketch mismatch")
	}

	dynBar := clampedBar.Place(dynStem.BarClampInWorld)
	statBar := clampedBar.Place(statStem.BarClampInWorld)

	assertNear(t, "dynamic BarCenter heading", float64(dynBar.BarCenter.HeadingDeg()), -7.5, 1e-12)
	assertNear(t, "static BarCenter heading", float64(statBar.BarCenter.HeadingDeg()), -6.0, 1e-12)
	assertNear(t, "BarClamp→HandGrip distance preserved",
		statBar.BarClamp.Origin().DistanceTo(statBar.HandGrip.Origin()),
		dynBar.BarClamp.Origin().DistanceTo(dynBar.HandGrip.Origin()), 1e-12)

	var zeroBar parts.Handlebar
	if zeroBar.Valid() {
		t.Error("zero Handlebar should not be Valid")
	}
	assertPanics(t, "zero Handlebar LocalSketch", func() { _ = zeroBar.LocalSketch() })
	assertPanics(t, "zero ClampedHandlebar Place", func() {
		var zeroClamped parts.ClampedHandlebar
		_ = zeroClamped.Place(dynStem.BarClampInWorld)
	})
}
