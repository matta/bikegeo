package parts_test

import (
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

func TestPlaceHandlebarWorldOrientationAcrossAttitudesAndStems(t *testing.T) {
	const dx, dy = -57.24, 36.73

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
		bar, err := placeHandlebar(stem.BarClamp, dx, dy)
		if err != nil {
			t.Fatalf("PlaceHandlebar(hta=%v, stem=%v): %v", hta, stemAngle, err)
		}
		return stem, bar
	}

	for _, cfg := range []struct {
		hta, stem pose.Deg
	}{
		{64.0, -17.0},
		{64.0, 17.0},
		{70.0, -6.0},
		{73.5, 0.0},
		{73.5, 25.0},
	} {
		stem, bar := placeFor(cfg.hta, cfg.stem)
		assertNear(t, "dX invariant", bar.HandGrip.Origin().X()-stem.BarClamp.Origin().X(), dx, 1e-9)
		assertNear(t, "dY invariant", bar.HandGrip.Origin().Y()-stem.BarClamp.Origin().Y(), dy, 1e-9)
		assertNear(t, "BarCenter heading", float64(bar.BarCenter.HeadingDeg()), 0.0, 1e-12)
		assertNear(t, "HandGrip heading", float64(bar.HandGrip.HeadingDeg()), 0.0, 1e-12)
	}
}

func TestPlaceHandlebarValidationAndRejectsLocalPose(t *testing.T) {
	validPose := pose.NewPose(pose.NewPoint(bounds.DynamicWorld, 460, 700), -15)

	cases := []struct {
		name   string
		pose   pose.Pose
		dx, dy float64
	}{
		{"NaN origin X", pose.NewPose(pose.NewPoint(bounds.DynamicWorld, math.NaN(), 700), 0), -57.24, 36.73},
		{"Inf heading", pose.NewPose(pose.NewPoint(bounds.DynamicWorld, 460, 700), pose.Deg(math.Inf(1))), -57.24, 36.73},
		{"NaN grip offset X", validPose, math.NaN(), 36.73},
		{"Inf grip offset Y", validPose, -57.24, math.Inf(1)},
		{"translate overflow", pose.NewPose(pose.NewPoint(bounds.DynamicWorld, 0, math.MaxFloat64), 0), 0, math.MaxFloat64},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := placeHandlebar(tc.pose, tc.dx, tc.dy); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	assertPanics(t, "PlaceHandlebar SteererLocal pose", func() {
		_, _ = placeHandlebar(pose.OriginPose(parts.SteererLocal), -57.24, 36.73)
	})
	assertPanics(t, "NewHandlebar wrong coordinate system", func() {
		_, _ = parts.NewHandlebar(pose.NewVector(bounds.StaticWorld, -57.7, 36.0))
	})
	assertPanics(t, "NewHandlebar already in HandlebarLocal", func() {
		_, _ = parts.NewHandlebar(pose.NewVector(parts.HandlebarLocal, -57.24, 36.73))
	})
	assertPanics(t, "NewHandlebar zero vector", func() {
		_, _ = parts.NewHandlebar(pose.Vector{})
	})
}

func TestHandlebarIsolatedSketchAndMountHandlebar(t *testing.T) {
	bar := testHandlebar()
	if !bar.Valid() || bar.ClampToGrip().CoordinateSystem() != parts.HandlebarLocal || bar.GripInBar().CoordinateSystem() != parts.HandlebarLocal {
		t.Fatalf("unexpected Handlebar metadata")
	}
	if got := bar.ClampToGrip(); got != pose.NewVector(parts.HandlebarLocal, -57.24, 36.73) {
		t.Errorf("ClampToGrip() = %+v, want the DynamicWorld components in HandlebarLocal", got)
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

	clampTurn := parts.BarTurnForWorldHorizontal(dynStem.BarClampInWorld.HeadingInDst())
	clampedBar, err := parts.MountHandlebar(clampedStem.BarClampInFrame(), bar, clampTurn)
	if err != nil {
		t.Fatalf("MountHandlebar: %v", err)
	}
	if clampedBar.LocalSketch().Segments[0].To != bar.GripInBar() {
		t.Error("ClampedHandlebar.LocalSketch mismatch")
	}

	dynBar := clampedBar.Place(dynStem.BarClampInWorld)
	statBar := clampedBar.Place(statStem.BarClampInWorld)

	assertNear(t, "dynamic BarCenter heading", float64(dynBar.BarCenter.HeadingDeg()), 0.0, 1e-12)
	assertNear(t, "static BarCenter heading", float64(statBar.BarCenter.HeadingDeg()), 1.5, 1e-12)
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
