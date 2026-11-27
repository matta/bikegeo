package parts_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

func steererTransform(x, y float64, headingDeg pose.Deg) pose.Transform {
	return pose.NewPose(pose.NewPoint(bounds.DynamicWorld, x, y), headingDeg).Anchor(parts.SteererLocal)
}

func TestPlaceStemWorkedExample60DegHTA(t *testing.T) {
	got, err := placeStem(steererTransform(0, 0, 120), testStemSetup{
		UpperStackMm:  10,
		SpacersMm:     20,
		MaxSpacersMm:  30,
		ClampHeightMm: 40,
		LengthMm:      100,
		AngleDeg:      0,
	})
	if err != nil {
		t.Fatalf("PlaceStem() error = %v", err)
	}

	sqrt3 := math.Sqrt(3)
	assertNear(t, "SteererClamp.X", got.SteererClamp.Origin().X(), -25.0, 1e-9)
	assertNear(t, "SteererClamp.Y", got.SteererClamp.Origin().Y(), 25.0*sqrt3, 1e-9)
	assertNear(t, "BarClamp.X", got.BarClamp.Origin().X(), -25.0+50.0*sqrt3, 1e-9)
	assertNear(t, "BarClamp.Y", got.BarClamp.Origin().Y(), 25.0*sqrt3+50.0, 1e-9)
	assertNear(t, "BarClamp.HeadingDeg", float64(got.BarClamp.HeadingDeg()), 30.0, 1e-9)
}

func TestPlaceStemWorkedExampleNonzeroAngle(t *testing.T) {
	got, err := placeStem(steererTransform(0, 0, 120), testStemSetup{
		UpperStackMm:  10,
		SpacersMm:     20,
		MaxSpacersMm:  30,
		ClampHeightMm: 40,
		LengthMm:      100,
		AngleDeg:      30,
	})
	if err != nil {
		t.Fatalf("PlaceStem() error = %v", err)
	}

	sqrt3 := math.Sqrt(3)
	assertNear(t, "BarClamp.X", got.BarClamp.Origin().X(), 25.0, 1e-9)
	assertNear(t, "BarClamp.Y", got.BarClamp.Origin().Y(), 75.0*sqrt3, 1e-9)
	assertNear(t, "BarClamp.HeadingDeg", float64(got.BarClamp.HeadingDeg()), 60.0, 1e-9)
}

func TestPlaceStemDimensions(t *testing.T) {
	setup := testStemSetup{
		UpperStackMm:  11.0,
		SpacersMm:     20.0,
		MaxSpacersMm:  30,
		ClampHeightMm: 40.0,
		LengthMm:      60.0,
		AngleDeg:      -6.0,
	}
	heading := pose.Deg(180.0 - 68.25)
	origin := pose.NewPoint(bounds.DynamicWorld, 428.0, 642.0)

	got, err := placeStem(pose.NewPose(origin, heading).Anchor(parts.SteererLocal), setup)
	if err != nil {
		t.Fatalf("PlaceStem() error = %v", err)
	}

	assertNear(t, "stack distance", dist(origin, got.SteererClamp.Origin()), 11.0+20.0+20.0, 1e-9)
	assertNear(t, "stem length", dist(got.SteererClamp.Origin(), got.BarClamp.Origin()), 60.0, 1e-9)
	assertNear(t, "BarClamp.Heading", float64(got.BarClamp.HeadingDeg()), float64(heading)-90.0+float64(setup.AngleDeg), 1e-12)
}

func TestPlaceStemValidationAndCeiling(t *testing.T) {
	validSteerer := steererTransform(0, 0, 111.75)
	validSetup := testStemSetup{
		UpperStackMm:  11,
		SpacersMm:     20,
		MaxSpacersMm:  30,
		ClampHeightMm: 40,
		LengthMm:      60,
		AngleDeg:      -6,
	}

	cases := []struct {
		name    string
		steerer pose.Transform
		setup   testStemSetup
	}{
		{"NaN origin X", steererTransform(math.NaN(), 0, 111.75), validSetup},
		{"Inf heading", steererTransform(0, 0, pose.Deg(math.Inf(1))), validSetup},
		{"negative cover", validSteerer, testStemSetup{UpperStackMm: -1, SpacersMm: 20, MaxSpacersMm: 30, ClampHeightMm: 40, LengthMm: 60, AngleDeg: -6}},
		{"negative spacers", validSteerer, testStemSetup{UpperStackMm: 11, SpacersMm: -1, MaxSpacersMm: 30, ClampHeightMm: 40, LengthMm: 60, AngleDeg: -6}},
		{"zero clamp height", validSteerer, testStemSetup{UpperStackMm: 11, SpacersMm: 20, MaxSpacersMm: 30, ClampHeightMm: 0, LengthMm: 60, AngleDeg: -6}},
		{"zero length", validSteerer, testStemSetup{UpperStackMm: 11, SpacersMm: 20, MaxSpacersMm: 30, ClampHeightMm: 40, LengthMm: 0, AngleDeg: -6}},
		{"spacers over max", validSteerer, testStemSetup{UpperStackMm: 11, SpacersMm: 31, MaxSpacersMm: 30, ClampHeightMm: 40, LengthMm: 60, AngleDeg: -6}},
		{"negative max spacers", validSteerer, testStemSetup{UpperStackMm: 11, SpacersMm: 0, MaxSpacersMm: -1, ClampHeightMm: 40, LengthMm: 60, AngleDeg: -6}},
		{"NaN max spacers", validSteerer, testStemSetup{UpperStackMm: 11, SpacersMm: 0, MaxSpacersMm: math.NaN(), ClampHeightMm: 40, LengthMm: 60, AngleDeg: -6}},
		{"max spacers above ceiling", validSteerer, testStemSetup{UpperStackMm: 11, SpacersMm: 0, MaxSpacersMm: parts.DefaultMaxSpacersMm + 1, ClampHeightMm: 40, LengthMm: 60, AngleDeg: -6}},
		{"NaN angle", validSteerer, testStemSetup{UpperStackMm: 11, SpacersMm: 20, MaxSpacersMm: 30, ClampHeightMm: 40, LengthMm: 60, AngleDeg: pose.Deg(math.NaN())}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := placeStem(tc.steerer, tc.setup); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	_, err := placeStem(validSteerer, testStemSetup{UpperStackMm: 11, SpacersMm: 31, MaxSpacersMm: 30, ClampHeightMm: 40, LengthMm: 60})
	var inputErr *bounds.InputError
	if !errors.As(err, &inputErr) || inputErr.Field != bounds.InputStemSpacers {
		t.Fatalf("err = %v, want InputStemSpacers", err)
	}
	if _, err := placeStem(validSteerer, testStemSetup{UpperStackMm: 11, SpacersMm: 30, MaxSpacersMm: 30, ClampHeightMm: 40, LengthMm: 60}); err != nil {
		t.Fatalf("PlaceStem at max spacers: %v", err)
	}
}

func TestSteererPortIsolatedAndLowerHeadsetSafeguard(t *testing.T) {
	steererInFrame := pose.NewPose(pose.NewPoint(parts.FrameLocal, 428, 642), 111.75).Anchor(parts.SteererLocal)
	port, err := parts.NewSteererPort(steererInFrame, parts.DefaultUpperStackMm, parts.DefaultMaxSpacersMm)
	if err != nil {
		t.Fatalf("NewSteererPort: %v", err)
	}
	if !port.Valid() || port.UpperStackMm() != parts.DefaultUpperStackMm {
		t.Errorf("UpperStackMm = %v, want %v", port.UpperStackMm(), parts.DefaultUpperStackMm)
	}

	spacersJoint := port.SpacersJoint()
	if spacersJoint.Field() != bounds.InputStemSpacers ||
		spacersJoint.ParentSystem() != parts.SteererLocal ||
		spacersJoint.StepPerMm().X() != 1 || spacersJoint.StepPerMm().Y() != 0 {
		t.Errorf("unexpected SpacersJoint: %+v", spacersJoint)
	}
	assertNear(t, "SpacersJoint origin at 0", spacersJoint.TransformAt(0).OriginInDst().X(), parts.DefaultUpperStackMm, 1e-12)
	assertNear(t, "SpacersJoint origin at 20", spacersJoint.TransformAt(20).OriginInDst().X(), parts.DefaultUpperStackMm+20, 1e-12)

	t.Run("rejects LowerHeadsetLocal to FrameLocal", func(t *testing.T) {
		lowerInFrame := pose.NewPose(pose.NewPoint(parts.FrameLocal, 460, 560), -68.25).Anchor(parts.LowerHeadsetLocal)
		defer func() {
			r := recover()
			if r == nil {
				t.Fatal("expected NewSteererPort(LowerHeadsetLocal -> FrameLocal) to panic")
			}
			msg, ok := r.(string)
			if !ok || !strings.Contains(msg, "coordinate system mismatch") {
				t.Fatalf("panic = %v, want coordinate system mismatch", r)
			}
		}()
		_, _ = parts.NewSteererPort(lowerInFrame, 11, 30)
	})

	var zeroPort parts.SteererPort
	if zeroPort.Valid() {
		t.Error("zero SteererPort should not be Valid")
	}
	assertPanics(t, "zero SteererPort SpacersJoint", func() { _ = zeroPort.SpacersJoint() })
}

func TestStemExtensionJointMatchesMountStemAndSketches(t *testing.T) {
	steererInFrame := pose.NewPose(pose.NewPoint(parts.FrameLocal, 428, 642), 111.75).Anchor(parts.SteererLocal)
	// Use a non-zero UpperStackMm (13.5 mm) to prove UpperStackMm is shared identically.
	port, err := parts.NewSteererPort(steererInFrame, 13.5, 30)
	if err != nil {
		t.Fatalf("NewSteererPort: %v", err)
	}
	lenRange, err := bounds.NewBoundedRange(40, 130, "min stem length", "max stem length")
	if err != nil {
		t.Fatalf("lenRange: %v", err)
	}

	for _, tc := range []struct {
		spacers float64
		clampH  float64
		angle   pose.Deg
		length  float64
	}{
		{0, 40, -6, 60},
		{15, 38, 0, 80},
		{30, 42, 17, 110},
		{7.5, 40, -20, 45},
	} {
		extJoint, spacerStatus, err := port.StemExtensionJoint(tc.spacers, tc.clampH, tc.angle, lenRange)
		if err != nil {
			t.Fatalf("StemExtensionJoint(%+v): %v", tc, err)
		}
		if spacerStatus.Value != tc.spacers || extJoint.Field() != bounds.InputStemLength ||
			extJoint.ParentSystem() != parts.SteererLocal || extJoint.ChildSystem() != parts.StemLocal {
			t.Fatalf("unexpected StemExtensionJoint metadata: %+v", extJoint)
		}

		jointTf, lenStatus, err := extJoint.Bind(tc.length)
		if err != nil || lenStatus.Value != tc.length {
			t.Fatalf("extJoint.Bind(%v): %v", tc.length, err)
		}

		stem, err := parts.NewStem(tc.clampH, tc.length, tc.angle)
		if err != nil {
			t.Fatalf("NewStem: %v", err)
		}
		mounted, err := parts.MountStem(port, tc.spacers, stem)
		if err != nil {
			t.Fatalf("MountStem: %v", err)
		}

		assertNear(t, "BarClampInSteerer.X", jointTf.OriginInDst().X(), mounted.BarClampInSteerer().OriginInDst().X(), 1e-12)
		assertNear(t, "BarClampInSteerer.Y", jointTf.OriginInDst().Y(), mounted.BarClampInSteerer().OriginInDst().Y(), 1e-12)
		assertNear(t, "BarClampInSteerer.Heading", float64(jointTf.HeadingInDst().Deg()), float64(mounted.BarClampInSteerer().HeadingInDst().Deg()), 1e-12)
	}

	// Verify SteererSketch and StemSketch match diagram outline conventions.
	stem, _ := parts.NewStem(40, 70, -6)
	clamped, err := parts.MountStem(port, 20, stem)
	if err != nil {
		t.Fatalf("MountStem: %v", err)
	}
	steererSketch := clamped.SteererSketch()
	if len(steererSketch.Spans) != 3 || len(steererSketch.Segments) != 0 {
		t.Fatalf("SteererSketch = %+v", steererSketch)
	}
	if steererSketch.Spans[0].Kind != parts.SpanUpperCover || steererSketch.Spans[0].StartMm != 0 || steererSketch.Spans[0].LengthMm != 13.5 {
		t.Errorf("SpanUpperCover = %+v", steererSketch.Spans[0])
	}
	if steererSketch.Spans[1].Kind != parts.SpanSpacers || steererSketch.Spans[1].Axis.Origin().X() != 13.5 || steererSketch.Spans[1].LengthMm != 20 {
		t.Errorf("SpanSpacers = %+v", steererSketch.Spans[1])
	}
	if steererSketch.Spans[2].Kind != parts.SpanSteererClamp || steererSketch.Spans[2].Axis.Origin().X() != 53.5 ||
		steererSketch.Spans[2].StartMm != -20 || steererSketch.Spans[2].LengthMm != 40 {
		t.Errorf("SpanSteererClamp = %+v", steererSketch.Spans[2])
	}

	stemSketch := clamped.StemSketch()
	if len(stemSketch.Spans) != 1 || stemSketch.Spans[0].Kind != parts.SpanStemBody ||
		stemSketch.Spans[0].Axis.CoordinateSystem() != parts.StemLocal ||
		stemSketch.Spans[0].StartMm != -70 || stemSketch.Spans[0].LengthMm != 70 {
		t.Errorf("StemSketch = %+v", stemSketch)
	}

	// Validation errors on StemExtensionJoint.
	var inputErr *bounds.InputError
	if _, _, err := port.StemExtensionJoint(35, 40, 0, lenRange); !errors.As(err, &inputErr) || inputErr.Field != bounds.InputStemSpacers {
		t.Errorf("spacers > max = %v, want InputStemSpacers", err)
	}
	if _, _, err := port.StemExtensionJoint(10, 40, pose.Deg(math.NaN()), lenRange); !errors.As(err, &inputErr) || inputErr.Field != bounds.InputStemAngle {
		t.Errorf("NaN angle = %v, want InputStemAngle", err)
	}
	badLenRange, _ := bounds.NewBoundedRange(0, 100, "min", "max")
	if _, _, err := port.StemExtensionJoint(10, 40, 0, badLenRange); err == nil {
		t.Error("zero min stem length range: want error")
	}

	var zeroStem parts.Stem
	assertPanics(t, "zero Stem LengthMm", func() { _ = zeroStem.LengthMm() })
	assertPanics(t, "MountStem zero Stem", func() { _, _ = parts.MountStem(port, 10, zeroStem) })
	assertPanics(t, "nil ClampedStem Place", func() {
		var nilStem *parts.ClampedStem
		_ = nilStem.Place(pose.NewTransform(parts.FrameLocal, bounds.DynamicWorld, pose.Origin(bounds.DynamicWorld), 0))
	})
}
