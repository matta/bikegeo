package fit_test

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

func dynPt(x, y float64) pose.Point {
	return bounds.UnsafeDynamicPoint(x, y)
}

func statPt(x, y float64) pose.Point {
	return bounds.UnsafeStaticPoint(x, y)
}

func assertNear(t *testing.T, label string, got, want, tol float64) {
	t.Helper()
	if math.IsNaN(got) || math.Abs(got-want) > tol {
		t.Errorf("%s = %.12g, want %.12g (±%v)", label, got, want, tol)
	}
}

func assertPanics(t *testing.T, label string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", label)
		}
	}()
	fn()
}

type fixture struct {
	frameset  *assembly.Frameset
	rear      *assembly.RearCockpitDoF
	handlebar parts.Handlebar
	stems     []fit.StemOption
}

func newFixture(t *testing.T, maxSpacersMm float64) fixture {
	t.Helper()
	frame, err := parts.NewFrame(parts.FrameDimensions{
		ReachMm:             428,
		StackMm:             642,
		HeadTubeLengthMm:    125,
		HeadTubeAngleDeg:    68.25,
		SeatTubeAngleDeg:    75.25,
		SeatTubeLengthMm:    510,
		BbDropMm:            68,
		ChainstayMm:         450,
		LowerBore:           parts.Bore44Pressed,
		DefaultLowerCup:     parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12.25},
		MinFrameInsertionMm: 100,
		MaxPostInsertionMm:  290,
	})
	if err != nil {
		t.Fatalf("NewFrame: %v", err)
	}
	fork, err := parts.NewRigidFork(495, 54, parts.PhysicalSteererTapered)
	if err != nil {
		t.Fatalf("NewRigidFork: %v", err)
	}
	fs, err := assembly.MateFrameset(
		frame,
		parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12.25},
		11,
		fork,
		assembly.WheelSetup{RadiusMm: 372},
	)
	if err != nil {
		t.Fatalf("MateFrameset: %v", err)
	}
	fs, err = fs.WithMaxSpacers(maxSpacersMm)
	if err != nil {
		t.Fatalf("WithMaxSpacers: %v", err)
	}
	post, err := parts.NewRigidPost(400, 100, 365, 0, 30)
	if err != nil {
		t.Fatalf("NewRigidPost: %v", err)
	}
	saddle, err := parts.NewSaddle(parts.SaddleDimensions{
		RailCenterToBrpMm:      20,
		RailCenterToSitBonesMm: -47,
		RailToBrpHeightMm:      37.25,
		SitBonesElevationMm:    12.75,
		RailLengthMm:           60,
		NoseXMm:                148,
		TailXMm:                -127,
	})
	if err != nil {
		t.Fatalf("NewSaddle: %v", err)
	}
	rear, err := assembly.OpenRearCockpit(fs, post, saddle, 5)
	if err != nil {
		t.Fatalf("OpenRearCockpit: %v", err)
	}
	bar, err := parts.NewHandlebar(bounds.UnsafeDynamicVector(-70.974118, 45.105113))
	if err != nil {
		t.Fatalf("NewHandlebar: %v", err)
	}
	return fixture{
		frameset:  fs,
		rear:      rear,
		handlebar: bar,
		stems: []fit.StemOption{
			fixtureStem(60, -6),
			fixtureStem(60, 6),
			fixtureStem(70, 0),
			fixtureStem(80, -6),
			fixtureStem(80, 6),
			fixtureStem(100, -17),
		},
	}
}

func TestGripOvalGeometryAndValidation(t *testing.T) {
	oval := standardOval()
	if oval.SemiMinorMm() != 10 || oval.SemiMajorMm() != 20 || oval.MajorAxisHeadingDeg() != 60 {
		t.Fatalf("GripOval = (%v, %v, %v), want (10, 20, 60)",
			oval.SemiMinorMm(), oval.SemiMajorMm(), oval.MajorAxisHeadingDeg())
	}

	// Hand-calculated 60° major axis (cos=0.5, sin=√3/2) and -30° minor axis (cos=√3/2, sin=-0.5).
	center := dynPt(450, 740)
	s3 := math.Sqrt(3) / 2
	assertNear(t, "center radius", oval.NormalizedRadius(center, center), 0, 1e-12)
	assertNear(t, "+major tip", oval.NormalizedRadius(center, dynPt(450+20*0.5, 740+20*s3)), 1, 1e-12)
	assertNear(t, "-major tip", oval.NormalizedRadius(center, dynPt(450-20*0.5, 740-20*s3)), 1, 1e-12)
	assertNear(t, "+minor tip", oval.NormalizedRadius(center, dynPt(450+10*s3, 740-10*0.5)), 1, 1e-12)
	assertNear(t, "3-4-5 combination (0.6 minor, 0.8 major)",
		oval.NormalizedRadius(center, dynPt(450+6*s3+16*0.5, 740-6*0.5+16*s3)), 1, 1e-12)
	minor, major := oval.Normalize(dynPt(450+6*s3+16*0.5, 740-6*0.5+16*s3).Sub(center))
	assertNear(t, "Normalize minor", minor, 0.6, 1e-12)
	assertNear(t, "Normalize major", major, 0.8, 1e-12)

	if !oval.Contains(center, dynPt(450+20*0.5, 740+20*s3)) {
		t.Error("Contains = false on major-axis boundary")
	}
	if oval.Contains(center, dynPt(450+20.01*0.5, 740+20.01*s3)) {
		t.Error("Contains = true outside major-axis boundary")
	}

	for _, tc := range []struct {
		name         string
		minor, major float64
		heading      pose.Deg
		field        bounds.InputField
	}{
		{"zero minor", 0, 20, 60, bounds.InputGripOvalMinor},
		{"below min minor", 5e-7, 20, 60, bounds.InputGripOvalMinor},
		{"negative major", 10, -20, 60, bounds.InputGripOvalMajor},
		{"minor exceeds major", 25, 10, 60, bounds.InputGripOvalMinor},
		{"NaN minor", math.NaN(), 20, 60, bounds.InputGripOvalMinor},
		{"Inf major", 10, math.Inf(1), 60, bounds.InputGripOvalMajor},
		{"NaN heading", 10, 20, pose.Deg(math.NaN()), bounds.InputGripOvalHeading},
	} {
		_, err := fit.NewGripOval(tc.minor, tc.major, tc.heading)
		var inputErr *bounds.InputError
		if !errors.As(err, &inputErr) || inputErr.Field != tc.field {
			t.Errorf("%s: error = %v, want *bounds.InputError on %q", tc.name, err, tc.field)
		}
	}

	var zeroOval fit.GripOval
	assertPanics(t, "zero GripOval Normalize", func() { _, _ = zeroOval.Normalize(bounds.UnsafeDynamicVector(1, 0)) })
	assertPanics(t, "zero GripOval NormalizedRadius", func() { _ = zeroOval.NormalizedRadius(center, center) })
	assertPanics(t, "StaticWorld center in GripOval", func() { _ = oval.NormalizedRadius(statPt(0, 0), center) })
	assertPanics(t, "StaticWorld vector in GripOval.Normalize", func() { _, _ = oval.Normalize(statPt(1, 0).Sub(statPt(0, 0))) })
}

func TestGripOvalWrapsMultiTurnHeadings(t *testing.T) {
	for _, tc := range []struct {
		name      string
		inHeading pose.Deg
		wantDeg   pose.Deg
	}{
		{"420 wraps to 60", 420, 60},
		{"-300 wraps to 60", -300, 60},
		{"180 wraps to -180", 180, -180},
	} {
		oval, err := fit.NewGripOval(10, 20, tc.inHeading)
		if err != nil {
			t.Fatalf("%s: NewGripOval: %v", tc.name, err)
		}
		if got := oval.MajorAxisHeadingDeg(); got != tc.wantDeg {
			t.Errorf("%s: MajorAxisHeadingDeg = %v, want %v", tc.name, got, tc.wantDeg)
		}
		majorAxis := pose.Along(bounds.WorldHeading(bounds.DynamicWorld, tc.wantDeg), 20)
		minorAxis := pose.Along(bounds.WorldHeading(bounds.DynamicWorld, tc.wantDeg).Turn(-90), 10)
		minOnMaj, majOnMaj := oval.Normalize(majorAxis)
		assertNear(t, tc.name+" minor on major axis", minOnMaj, 0, 1e-12)
		assertNear(t, tc.name+" major on major axis", majOnMaj, 1, 1e-12)
		minOnMin, majOnMin := oval.Normalize(minorAxis)
		assertNear(t, tc.name+" minor on minor axis", minOnMin, 1, 1e-12)
		assertNear(t, tc.name+" major on minor axis", majOnMin, 0, 1e-12)
	}
}

func TestRearSetupCouplingAndInvariants(t *testing.T) {
	fx := newFixture(t, 30)
	probeSeated, err := fx.rear.Clamp(185, 5)
	if err != nil {
		t.Fatalf("Clamp: %v", err)
	}
	reachableBRP := probeSeated.DynamicSaddle().BRP.Origin()
	enteredGrip := dynPt(460, 740)

	// Exact rear reach leaves CoupledGripTarget equal to enteredGrip and LimitedBy empty.
	reachedRear, err := fit.FitRear(fx.rear, reachableBRP)
	if err != nil {
		t.Fatalf("FitRear reachable: %v", err)
	}
	if len(reachedRear.LimitedBy()) != 0 {
		t.Fatalf("reachedRear limited = %v, want empty", reachedRear.LimitedBy())
	}
	if got, ok := reachedRear.BRPTarget(); !ok || got != reachableBRP {
		t.Errorf("BRPTarget = (%v, %v), want (%v, true)", got, ok, reachableBRP)
	}
	if miss, ok := reachedRear.BRPMiss(); !ok || miss.Norm() > 1e-9 {
		t.Errorf("BRPMiss = (%v, %v), want ~0", miss, ok)
	}
	coupled := reachedRear.CoupledGripTarget(enteredGrip)
	assertNear(t, "reachable coupled grip X", coupled.X(), enteredGrip.X(), 1e-9)
	assertNear(t, "reachable coupled grip Y", coupled.Y(), enteredGrip.Y(), 1e-9)

	// Unreachable rearward BRP clamps on the rear rail limit and shifts CoupledGripTarget by placed - target.
	unreachableBRP := dynPt(reachableBRP.X()-50, reachableBRP.Y())
	limitedRear, err := fit.FitRear(fx.rear, unreachableBRP)
	if err != nil {
		t.Fatalf("FitRear limited: %v", err)
	}
	if len(limitedRear.LimitedBy()) == 0 {
		t.Fatal("expected non-empty LimitedBy for unreachable BRP")
	}
	placedBRP := limitedRear.Seated().DynamicSaddle().BRP.Origin()
	shiftedGrip := limitedRear.CoupledGripTarget(enteredGrip)
	assertNear(t, "shifted coupled grip X", shiftedGrip.X(), enteredGrip.X()+(placedBRP.X()-unreachableBRP.X()), 1e-12)
	assertNear(t, "shifted coupled grip Y", shiftedGrip.Y(), enteredGrip.Y()+(placedBRP.Y()-unreachableBRP.Y()), 1e-12)

	// FixedRear carries no BRP target or limits and leaves CoupledGripTarget unchanged.
	fixed := fit.FixedRear(probeSeated)
	if len(fixed.LimitedBy()) != 0 {
		t.Fatalf("fixed limited = %v, want empty", fixed.LimitedBy())
	}
	if _, ok := fixed.BRPTarget(); ok {
		t.Error("FixedRear BRPTarget ok = true, want false")
	}
	if _, ok := fixed.BRPMiss(); ok {
		t.Error("FixedRear BRPMiss ok = true, want false")
	}
	if got := fixed.CoupledGripTarget(enteredGrip); got != enteredGrip {
		t.Errorf("FixedRear CoupledGripTarget = %v, want %v", got, enteredGrip)
	}

	var inputErr *bounds.InputError
	if _, err := fit.FitRear(fx.rear, dynPt(math.NaN(), 720)); !errors.As(err, &inputErr) || inputErr.Field != bounds.InputFitTargetBRP {
		t.Errorf("FitRear NaN err = %v, want InputFitTargetBRP", err)
	}
	stem, _ := parts.NewStem(40, 70, 0)
	if _, err := fixed.AttachAndEvaluate(10, stem, fx.handlebar, dynPt(math.Inf(1), 740), standardOval()); !errors.As(err, &inputErr) || inputErr.Field != bounds.InputFitTargetGrip {
		t.Errorf("AttachAndEvaluate Inf grip err = %v, want InputFitTargetGrip", err)
	}

	var zeroRear fit.RearSetup
	assertPanics(t, "zero RearSetup Seated", func() { _ = zeroRear.Seated() })
	assertPanics(t, "FixedRear nil", func() { _ = fit.FixedRear(nil) })
	assertPanics(t, "StaticWorld grip in CoupledGripTarget", func() { _ = fixed.CoupledGripTarget(statPt(460, 740)) })
}

func TestFitFrontBuildsMatchesUnprunedBruteForceAndEvaluateBuild(t *testing.T) {
	fx := newFixture(t, 20)
	seated, err := fx.rear.Clamp(180, 0)
	if err != nil {
		t.Fatalf("Clamp: %v", err)
	}
	reachableBRP := seated.DynamicSaddle().BRP.Origin()
	oval := standardOval()
	front := fit.FrontOptions{
		Stems:        fx.stems,
		SpacerStepMm: 5,
		Handlebar:    fx.handlebar,
	}

	// Probe one stem placement so we have an exact reachable grip target, an out-of-range grip target, and a rear-limited case.
	probeStem, _ := parts.NewStem(40, 70, 0)
	probeBuild, err := seated.AttachFront(10, probeStem, fx.handlebar)
	if err != nil {
		t.Fatalf("AttachFront: %v", err)
	}
	exactGrip := probeBuild.DynamicHandlebar().HandGrip.Origin()

	cases := []struct {
		name       string
		brp        *pose.Point
		grip       pose.Point
		wantStatus fit.Status
	}{
		{"reached with BRP", &reachableBRP, exactGrip, fit.StatusReached},
		{"hands out of range with BRP", &reachableBRP, dynPt(exactGrip.X()+120, exactGrip.Y()+80), fit.StatusHandsOutOfRange},
		{"rear limit", func() *pose.Point { p := dynPt(reachableBRP.X()-60, reachableBRP.Y()); return &p }(), exactGrip, fit.StatusRearLimit},
		{"fixed rear reached", nil, exactGrip, fit.StatusReached},
		{"fixed rear hands out of range", nil, dynPt(exactGrip.X()+120, exactGrip.Y()), fit.StatusHandsOutOfRange},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var rear fit.RearSetup
			if tc.brp != nil {
				rear, err = fit.FitRear(fx.rear, *tc.brp)
				if err != nil {
					t.Fatalf("FitRear: %v", err)
				}
			} else {
				rear = fit.FixedRear(seated)
			}

			// Independent unpruned brute-force evaluation via AttachAndEvaluate across all (spacers, stem) pairs.
			var expected []fit.Build
			for spacers := 0.0; spacers <= 20+1e-9; spacers += front.SpacerStepMm {
				for _, opt := range front.Stems {
					ev, err := rear.AttachAndEvaluate(spacers, opt.Part, front.Handlebar, tc.grip, oval)
					if err != nil {
						t.Fatalf("AttachAndEvaluate: %v", err)
					}
					expected = append(expected, ev)
				}
			}
			slices.SortFunc(expected, fit.CompareBuilds)

			for _, limit := range []int{1, 3, len(expected)} {
				got, err := fit.FitFrontBuilds(rear, tc.grip, oval, front, limit)
				if err != nil {
					t.Fatalf("FitFrontBuilds(limit=%d): %v", limit, err)
				}
				if got.Evaluated != len(expected) {
					t.Errorf("limit=%d Evaluated = %d, want %d", limit, got.Evaluated, len(expected))
				}
				if len(got.Builds) != limit {
					t.Fatalf("limit=%d len(Builds) = %d, want %d", limit, len(got.Builds), limit)
				}
				if got.Builds[0].Status() != tc.wantStatus {
					t.Errorf("top status = %q, want %q", got.Builds[0].Status(), tc.wantStatus)
				}
				for i := range limit {
					g, w := got.Builds[i], expected[i]
					if g.Status() != w.Status() || g.Placement().Settings != w.Placement().Settings || math.Abs(g.GripR()-w.GripR()) > 1e-12 {
						t.Errorf("limit=%d rank %d = (%s, %+v, R=%v), want (%s, %+v, R=%v)",
							limit, i, g.Status(), g.Placement().Settings, g.GripR(), w.Status(), w.Placement().Settings, w.GripR())
					}
				}
			}
		})
	}
}

func TestCompareBuildsOrderAndHardwareTieBreaks(t *testing.T) {
	fx := newFixture(t, 20)
	seated, err := fx.rear.Clamp(180, 0)
	if err != nil {
		t.Fatalf("Clamp: %v", err)
	}
	reachableBRP := seated.DynamicSaddle().BRP.Origin()
	oval := standardOval()

	evalAt := func(brp pose.Point, spacers, length float64, angle pose.Deg, enteredGrip pose.Point, forkIdx int) fit.Build {
		t.Helper()
		rear, err := fit.FitRear(fx.rear, brp)
		if err != nil {
			t.Fatalf("FitRear: %v", err)
		}
		stem, err := parts.NewStem(40, length, angle)
		if err != nil {
			t.Fatalf("NewStem: %v", err)
		}
		b, err := rear.AttachAndEvaluate(spacers, stem, fx.handlebar, enteredGrip, oval)
		if err != nil {
			t.Fatalf("AttachAndEvaluate: %v", err)
		}
		if forkIdx >= 0 {
			return b.WithForkOption(forkIdx)
		}
		return b
	}

	// Helper returning an enteredGrip that produces a specific effective GripR = 0 (or offset)
	// for a given (brp, spacers, length, angle), decoupling rear BRP miss from GripR.
	enteredGripForOffset := func(brp pose.Point, spacers, length float64, angle pose.Deg, gripOffsetX float64) pose.Point {
		rear, err := fit.FitRear(fx.rear, brp)
		if err != nil {
			t.Fatalf("FitRear: %v", err)
		}
		st, _ := parts.NewStem(40, length, angle)
		bObj, _ := rear.Seated().AttachFront(spacers, st, fx.handlebar)
		placedGrip := bObj.DynamicHandlebar().HandGrip.Origin()
		placedBRP := rear.Seated().DynamicSaddle().BRP.Origin()
		// CoupledGripTarget = placedBRP + (enteredGrip - brp), so setting enteredGrip = brp + (placedGrip - placedBRP) + offset gives CoupledGripTarget = placedGrip + offset.
		return brp.Add(placedGrip.Sub(placedBRP)).Add(bounds.UnsafeDynamicVector(gripOffsetX, 0))
	}

	probeStem, _ := parts.NewStem(40, 70, 0)
	probeBuild, _ := seated.AttachFront(10, probeStem, fx.handlebar)
	exactGrip := probeBuild.DynamicHandlebar().HandGrip.Origin()

	// High BRP target above min insertion (100 mm) produces a nonzero |ΔY| miss.
	minInsSeated, _ := fx.rear.Clamp(100, 15)
	topCornerBRP := minInsSeated.DynamicSaddle().BRP.Origin()

	reachedExact := evalAt(reachableBRP, 10, 70, 0, exactGrip, -1)
	reachedSlightlyOff := evalAt(reachableBRP, 10, 70, 0, dynPt(exactGrip.X()+2, exactGrip.Y()), -1)
	handsOut := evalAt(reachableBRP, 10, 70, 0, dynPt(exactGrip.X()+50, exactGrip.Y()), -1)

	// Rear-limit cases isolating:
	// (a) smaller |ΔX| with WORSE GripR beats larger |ΔX| with GripR == 0 (BRP miss beats GripR)
	brpSmallX := dynPt(reachableBRP.X()-20, reachableBRP.Y())
	brpLargeX := dynPt(reachableBRP.X()-40, reachableBRP.Y())
	rearSmallXBadGrip := evalAt(brpSmallX, 10, 70, 0, enteredGripForOffset(brpSmallX, 10, 70, 0, 50), -1)
	rearLargeXPerfectGrip := evalAt(brpLargeX, 10, 70, 0, enteredGripForOffset(brpLargeX, 10, 70, 0, 0), -1)

	// (b) smaller |ΔY| (0 mm) with larger |ΔX| (40 mm) beats larger |ΔY| (15 mm) with smaller |ΔX| (~5 mm)
	brpYMiss := dynPt(topCornerBRP.X()+5, topCornerBRP.Y()+15)
	rearYMiss := evalAt(brpYMiss, 10, 70, 0, enteredGripForOffset(brpYMiss, 10, 70, 0, 0), -1)

	ordered := []fit.Build{reachedExact, reachedSlightlyOff, handsOut, rearSmallXBadGrip, rearLargeXPerfectGrip, rearYMiss}
	for i := range len(ordered) - 1 {
		if fit.CompareBuilds(ordered[i], ordered[i+1]) >= 0 {
			mA, _ := ordered[i].BRPMiss()
			mB, _ := ordered[i+1].BRPMiss()
			t.Errorf("expected item %d (%s, brpMiss=%v, R=%.3f) ahead of item %d (%s, brpMiss=%v, R=%.3f)",
				i, ordered[i].Status(), mA, ordered[i].GripR(), i+1, ordered[i+1].Status(), mB, ordered[i+1].GripR())
		}
		if fit.CompareBuilds(ordered[i+1], ordered[i]) <= 0 {
			t.Errorf("expected reverse comparison > 0 between %d and %d", i+1, i)
		}
	}

	// Hardware tie-breaks at identical GripR = 0, giving each winner a WORSE value
	// on the next priority key so swapping any two tie-break levels fails:
	// 1. Spacers beats stem length: (0 mm spacers, 80 mm stem) beats (10 mm spacers, 70 mm stem).
	// 2. Stem length beats |angle|: (10 mm spacers, 70 mm, +17°) beats (10 mm spacers, 80 mm, 0°).
	// 3. |angle| beats + over -: (10 mm spacers, 80 mm, 0°) beats (10 mm spacers, 80 mm, +6°).
	// 4. + over - angle beats fork index: (10 mm spacers, 80 mm, +6°, fork 1) beats (10 mm spacers, 80 mm, -6°, fork 0).
	// 5. Fork index ascending: (10 mm spacers, 80 mm, -6°, fork 0) beats (10 mm spacers, 80 mm, -6°, fork 1).
	atZeroGrip := func(spacers, length float64, angle pose.Deg, forkIdx int) fit.Build {
		return evalAt(reachableBRP, spacers, length, angle, enteredGripForOffset(reachableBRP, spacers, length, angle, 0), forkIdx)
	}
	ties := []fit.Build{
		atZeroGrip(0, 80, -6, 0),
		atZeroGrip(10, 70, 17, 0),
		atZeroGrip(10, 80, 0, 0),
		atZeroGrip(10, 80, 6, 1),
		atZeroGrip(10, 80, -6, 0),
		atZeroGrip(10, 80, -6, 1),
	}
	for i := range len(ties) - 1 {
		if fit.CompareBuilds(ties[i], ties[i+1]) >= 0 {
			t.Errorf("hardware tie-break %d not ahead of %d: %+v vs %+v",
				i, i+1, ties[i].Placement().Settings, ties[i+1].Placement().Settings)
		}
	}

	if idx, ok := ties[3].ForkOption(); !ok || idx != 1 {
		t.Errorf("ForkOption = (%d, %v), want (1, true)", idx, ok)
	}
	if _, ok := reachedExact.ForkOption(); ok {
		t.Error("untagged ForkOption ok = true, want false")
	}
	assertPanics(t, "negative WithForkOption", func() { _ = reachedExact.WithForkOption(-1) })
	assertPanics(t, "InsertRankedBuild limit=0", func() { _ = fit.InsertRankedBuild(nil, reachedExact, 0) })
	trimmed := fit.InsertRankedBuild([]fit.Build{ties[1], ties[2]}, ties[0], 1)
	if len(trimmed) != 1 || trimmed[0].Placement().Settings.SpacersMm != 0 {
		t.Errorf("InsertRankedBuild trim = %d entries (%+v), want 1 entry with 0 spacers", len(trimmed), trimmed)
	}
}

func TestSpacerStepBoundariesAndInputRejection(t *testing.T) {
	for _, tc := range []struct {
		name       string
		maxMm      float64
		stepMm     float64
		wantStacks []float64
	}{
		{"no spacers allowed", 0, 5, []float64{0}},
		{"exact multiple", 30, 5, []float64{0, 5, 10, 15, 20, 25, 30}},
		{"allowance just under a multiple", 30 - 5e-10, 5, []float64{0, 5, 10, 15, 20, 25, 30 - 5e-10}},
		{"allowance between steps", 27, 5, []float64{0, 5, 10, 15, 20, 25}},
		{"step larger than allowance", 30, 40, []float64{0}},
		{"sub-nanometer step larger than allowance", 0.5e-9, 1e-9, []float64{0}},
		{"sub-nanometer step exact multiple without duplicates", 4.0 / (1 << 31), 1.0 / (1 << 31), []float64{0, 1.0 / (1 << 31), 2.0 / (1 << 31), 3.0 / (1 << 31), 4.0 / (1 << 31)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fx := newFixture(t, tc.maxMm)
			seated, err := fx.rear.Clamp(180, 0)
			if err != nil {
				t.Fatalf("Clamp: %v", err)
			}
			front := fit.FrontOptions{
				Stems:        fx.stems[:1],
				SpacerStepMm: tc.stepMm,
				Handlebar:    fx.handlebar,
			}
			res, err := fit.FitFrontBuilds(fit.FixedRear(seated), dynPt(460, 740), standardOval(), front, 100)
			if err != nil {
				t.Fatalf("FitFrontBuilds: %v", err)
			}
			var got []float64
			for _, b := range res.Builds {
				got = append(got, b.Placement().Settings.SpacersMm)
			}
			slices.Sort(got)
			if res.Evaluated != len(tc.wantStacks) || !slices.Equal(got, tc.wantStacks) {
				t.Errorf("evaluated=%d stacks=%v, want %v", res.Evaluated, got, tc.wantStacks)
			}
		})
	}

	fx := newFixture(t, 30)
	seated, _ := fx.rear.Clamp(180, 0)
	rear := fit.FixedRear(seated)
	oval := standardOval()
	validFront := func() fit.FrontOptions {
		return fit.FrontOptions{
			Stems:        fx.stems,
			SpacerStepMm: 5,
			Handlebar:    fx.handlebar,
		}
	}

	var inputErr *bounds.InputError
	if _, err := fit.FitFrontBuilds(rear, dynPt(math.NaN(), 740), oval, validFront(), 5); !errors.As(err, &inputErr) || inputErr.Field != bounds.InputFitTargetGrip {
		t.Errorf("NaN grip err = %v, want InputFitTargetGrip", err)
	}
	if _, err := fit.FitFrontBuilds(rear, dynPt(460, 740), oval, validFront(), 0); err == nil {
		t.Error("limit=0: want error")
	}

	for _, tc := range []struct {
		name   string
		mutate func(*fit.FrontOptions)
	}{
		{"empty stems", func(o *fit.FrontOptions) { o.Stems = nil }},
		{"invalid stem", func(o *fit.FrontOptions) { o.Stems = []fit.StemOption{{ID: "invalid"}} }},
		{"missing stem ID", func(o *fit.FrontOptions) { o.Stems = []fit.StemOption{{Part: fixtureStem(60, -6).Part}} }},
		{"duplicate stems", func(o *fit.FrontOptions) {
			o.Stems = []fit.StemOption{fixtureStem(60, -6), fixtureStem(60, -6)}
		}},
		{"zero spacer step", func(o *fit.FrontOptions) { o.SpacerStepMm = 0 }},
		{"negative spacer step", func(o *fit.FrontOptions) { o.SpacerStepMm = -1 }},
		{"Inf spacer step", func(o *fit.FrontOptions) { o.SpacerStepMm = math.Inf(1) }},
		{"pathological tiny spacer step", func(o *fit.FrontOptions) { o.SpacerStepMm = 1e-6 }},
	} {
		f := validFront()
		tc.mutate(&f)
		if _, err := fit.FitFrontBuilds(rear, dynPt(460, 740), oval, f, 5); err == nil {
			t.Errorf("%s: want error, got nil", tc.name)
		}
	}
}

func TestSpacerLadderGeometryAndGuards(t *testing.T) {
	// Fine step (30 million stacks) succeeds in O(1) memory on SpacerLadder; the
	// 10,000-stack enumeration budget belongs to FitFrontBuilds, not the ladder.
	fine, err := fit.NewSpacerLadder(30, 1e-6)
	if err != nil {
		t.Fatalf("NewSpacerLadder(30, 1e-6): %v", err)
	}
	if fine.Count() != 30_000_001 {
		t.Fatalf("fine.Count() = %d, want 30000001", fine.Count())
	}
	assertNear(t, "fine.At(12345600)", fine.At(12_345_600), 12.3456, 1e-12)
	assertNear(t, "fine.At(last)", fine.At(fine.Count()-1), 30, 1e-12)

	ladder, err := fit.NewSpacerLadder(27, 5)
	if err != nil {
		t.Fatalf("NewSpacerLadder(27, 5): %v", err)
	}
	wantStacks := []float64{0, 5, 10, 15, 20, 25}
	if ladder.Count() != len(wantStacks) {
		t.Fatalf("Count() = %d, want %d", ladder.Count(), len(wantStacks))
	}
	for i, want := range wantStacks {
		if got := ladder.At(i); got != want {
			t.Errorf("At(%d) = %v, want %v", i, got, want)
		}
	}
	for _, tc := range []struct {
		name               string
		valueMm            float64
		wantBelow, wantTop int
	}{
		{"negative clamps to 0", -10, 0, 1},
		{"NaN clamps to 0", math.NaN(), 0, 1},
		{"exact step", 10, 2, 3},
		{"mid step", 12.3, 2, 3},
		{"above max clamps to last", 50, 5, 5},
	} {
		below, above := ladder.Around(tc.valueMm)
		if below != tc.wantBelow || above != tc.wantTop {
			t.Errorf("Around(%s = %v) = (%d, %d), want (%d, %d)", tc.name, tc.valueMm, below, above, tc.wantBelow, tc.wantTop)
		}
	}

	// Single-stack ladder (maxMm == 0) clamps Around to (0, 0).
	zeroMax, err := fit.NewSpacerLadder(0, 5)
	if err != nil {
		t.Fatalf("NewSpacerLadder(0, 5): %v", err)
	}
	if below, above := zeroMax.Around(12); below != 0 || above != 0 {
		t.Errorf("zeroMax.Around(12) = (%d, %d), want (0, 0)", below, above)
	}

	for _, tc := range []struct {
		name          string
		maxMm, stepMm float64
	}{
		{"negative max", -1, 5},
		{"NaN max", math.NaN(), 5},
		{"Inf max", math.Inf(1), 5},
		{"zero step", 30, 0},
		{"negative step", 30, -5},
		{"NaN step", 30, math.NaN()},
		{"Inf step", 30, math.Inf(1)},
		{"step too fine to index", 30, 1e-300},
	} {
		if _, err := fit.NewSpacerLadder(tc.maxMm, tc.stepMm); err == nil {
			t.Errorf("NewSpacerLadder(%s): want error, got nil", tc.name)
		}
	}

	var zeroLadder fit.SpacerLadder
	assertPanics(t, "zero SpacerLadder Count", func() { _ = zeroLadder.Count() })
	assertPanics(t, "zero SpacerLadder At", func() { _ = zeroLadder.At(0) })
	assertPanics(t, "zero SpacerLadder Around", func() { _, _ = zeroLadder.Around(0) })
	assertPanics(t, "SpacerLadder At(-1)", func() { _ = ladder.At(-1) })
	assertPanics(t, "SpacerLadder At(Count)", func() { _ = ladder.At(ladder.Count()) })
}

func TestBuildSealedInvariantsAndAlignedBRPMiss(t *testing.T) {
	fx := newFixture(t, 20)
	seated, err := fx.rear.Clamp(180, 0)
	if err != nil {
		t.Fatalf("Clamp: %v", err)
	}
	reachableBRP := seated.DynamicSaddle().BRP.Origin()
	stem, err := parts.NewStem(40, 70, 0)
	if err != nil {
		t.Fatalf("NewStem: %v", err)
	}
	probe, err := seated.AttachFront(10, stem, fx.handlebar)
	if err != nil {
		t.Fatalf("AttachFront: %v", err)
	}
	exactGrip := probe.DynamicHandlebar().HandGrip.Origin()
	oval := standardOval()

	reachedRear, err := fit.FitRear(fx.rear, reachableBRP)
	if err != nil {
		t.Fatalf("FitRear reachable: %v", err)
	}
	reached, err := reachedRear.AttachAndEvaluate(10, stem, fx.handlebar, exactGrip, oval)
	if err != nil {
		t.Fatalf("AttachAndEvaluate reached: %v", err)
	}
	if !reached.Valid() || reached.Status() != fit.StatusReached {
		t.Fatalf("reached = (valid=%v, status=%q), want (true, %q)", reached.Valid(), reached.Status(), fit.StatusReached)
	}
	if !reached.HasBRPTarget() {
		t.Error("reached.HasBRPTarget() = false, want true")
	}
	if _, ok := reached.BRPMiss(); ok {
		t.Error("reached.BRPMiss() ok = true, want false")
	}
	if lim := reached.RearLimitedBy(); lim != nil {
		t.Errorf("reached.RearLimitedBy() = %v, want nil", lim)
	}

	outOfRange, err := reachedRear.AttachAndEvaluate(10, stem, fx.handlebar, dynPt(exactGrip.X()+120, exactGrip.Y()), oval)
	if err != nil {
		t.Fatalf("AttachAndEvaluate hands_out_of_range: %v", err)
	}
	if outOfRange.Status() != fit.StatusHandsOutOfRange {
		t.Fatalf("outOfRange.Status() = %q, want %q", outOfRange.Status(), fit.StatusHandsOutOfRange)
	}
	if _, ok := outOfRange.BRPMiss(); ok {
		t.Error("hands_out_of_range.BRPMiss() ok = true, want false")
	}
	if lim := outOfRange.RearLimitedBy(); lim != nil {
		t.Errorf("hands_out_of_range.RearLimitedBy() = %v, want nil", lim)
	}

	unreachBRP := dynPt(reachableBRP.X()-60, reachableBRP.Y())
	limitedRear, err := fit.FitRear(fx.rear, unreachBRP)
	if err != nil {
		t.Fatalf("FitRear rear_limit: %v", err)
	}
	rearLim, err := limitedRear.AttachAndEvaluate(10, stem, fx.handlebar, exactGrip, oval)
	if err != nil {
		t.Fatalf("AttachAndEvaluate rear_limit: %v", err)
	}
	if rearLim.Status() != fit.StatusRearLimit {
		t.Fatalf("rearLim.Status() = %q, want %q", rearLim.Status(), fit.StatusRearLimit)
	}
	miss, ok := rearLim.BRPMiss()
	if !ok {
		t.Fatal("rear_limit.BRPMiss() ok = false, want true")
	}
	wantMiss := unreachBRP.Sub(rearLim.Placement().Saddle.BRP.Origin())
	if math.Abs(miss.X()-wantMiss.X()) > 1e-9 || math.Abs(miss.Y()-wantMiss.Y()) > 1e-9 {
		t.Errorf("rearLim.BRPMiss() = %v, want %v", miss, wantMiss)
	}
	lim := rearLim.RearLimitedBy()
	if len(lim) == 0 {
		t.Fatal("rearLim.RearLimitedBy() empty, want non-empty")
	}
	orig := lim[0]
	lim[0] = bounds.InputStemSpacers
	if got := rearLim.RearLimitedBy()[0]; got != orig {
		t.Errorf("mutating RearLimitedBy() mutated Build: got %v, want %v", got, orig)
	}

	fixed, err := fit.FixedRear(seated).AttachAndEvaluate(10, stem, fx.handlebar, exactGrip, oval)
	if err != nil {
		t.Fatalf("AttachAndEvaluate fixed: %v", err)
	}
	if fixed.HasBRPTarget() {
		t.Error("fixed.HasBRPTarget() = true, want false")
	}
	if _, ok := fixed.BRPTarget(); ok {
		t.Error("fixed.BRPTarget() ok = true, want false")
	}
	if _, ok := fixed.BRPMiss(); ok {
		t.Error("fixed.BRPMiss() ok = true, want false")
	}

	// AllStatuses returns every status in strictly ascending Rank order.
	statuses := fit.AllStatuses()
	if len(statuses) != 3 {
		t.Fatalf("len(AllStatuses()) = %d, want 3", len(statuses))
	}
	for i := range len(statuses) - 1 {
		if statuses[i].Rank() >= statuses[i+1].Rank() {
			t.Errorf("AllStatuses out of rank order: %q (%d) before %q (%d)",
				statuses[i], statuses[i].Rank(), statuses[i+1], statuses[i+1].Rank())
		}
	}

	// Zero-value Build reports Valid() == false and panics on all methods.
	var zero fit.Build
	if zero.Valid() {
		t.Error("zero Build.Valid() = true, want false")
	}
	assertPanics(t, "zero Build.Status", func() { _ = zero.Status() })
	assertPanics(t, "zero Build.Placement", func() { _ = zero.Placement() })
	assertPanics(t, "zero Build.GripTarget", func() { _ = zero.GripTarget() })
	assertPanics(t, "zero Build.GripMiss", func() { _ = zero.GripMiss() })
	assertPanics(t, "zero Build.GripR", func() { _ = zero.GripR() })
	assertPanics(t, "zero Build.RearLimitedBy", func() { _ = zero.RearLimitedBy() })
	assertPanics(t, "zero Build.HasBRPTarget", func() { _ = zero.HasBRPTarget() })
	assertPanics(t, "zero Build.BRPTarget", func() { _, _ = zero.BRPTarget() })
	assertPanics(t, "zero Build.BRPMiss", func() { _, _ = zero.BRPMiss() })
	assertPanics(t, "zero Build.ForkOption", func() { _, _ = zero.ForkOption() })
	assertPanics(t, "zero Build.WithForkOption", func() { _ = zero.WithForkOption(0) })
	assertPanics(t, "CompareBuilds(zero, reached)", func() { _ = fit.CompareBuilds(zero, reached) })
	assertPanics(t, "CompareBuilds(reached, zero)", func() { _ = fit.CompareBuilds(reached, zero) })
	assertPanics(t, "InsertRankedBuild(zero)", func() { _ = fit.InsertRankedBuild(nil, zero, 1) })
}

func TestEvaluateSubmittedOutcomesAndGuards(t *testing.T) {
	fx := newFixture(t, 30)
	oval := standardOval()
	stem, err := parts.NewStem(40, 70, 0)
	if err != nil {
		t.Fatalf("NewStem: %v", err)
	}

	// Build a reachable seated setup and a far-off manual setup.
	probeSeated, err := fx.rear.Clamp(185, 5)
	if err != nil {
		t.Fatalf("Clamp probe: %v", err)
	}
	reachableBRP := probeSeated.DynamicSaddle().BRP.Origin()
	probeBuild, err := probeSeated.AttachFront(10, stem, fx.handlebar)
	if err != nil {
		t.Fatalf("AttachFront probe: %v", err)
	}
	probePlacement := probeBuild.Place(bounds.Dynamic)
	exactGrip := probePlacement.Handlebar.HandGrip.Origin()
	farGrip := dynPt(exactGrip.X()+120, exactGrip.Y())

	reachedRear, err := fit.FitRear(fx.rear, reachableBRP)
	if err != nil {
		t.Fatalf("FitRear reachable: %v", err)
	}

	// Fitted rear + reachable grip -> SubmittedReached.
	subReached, err := fit.EvaluateSubmitted(probeBuild, testTarget(t, &reachableBRP, &exactGrip), oval, &reachedRear)
	if err != nil {
		t.Fatalf("EvaluateSubmitted reached: %v", err)
	}
	if !subReached.Valid() || subReached.Status() != fit.SubmittedReached || !subReached.BRPReached() || !subReached.GripReached() {
		t.Fatalf("subReached = valid %v status %q brpReached %v gripReached %v", subReached.Valid(), subReached.Status(), subReached.BRPReached(), subReached.GripReached())
	}
	if _, ok := subReached.BRPMiss(); ok {
		t.Error("subReached.BRPMiss() ok = true, want false")
	}
	if _, ok := subReached.RearLimitedBy(); ok {
		t.Error("subReached.RearLimitedBy() ok = true, want false")
	}

	// Fitted rear + BRP-only (HandGrip == nil) -> SubmittedReached with no grip fields.
	brpOnlyReached, err := fit.EvaluateSubmitted(probeBuild, assembly.FitTarget{BRP: &reachableBRP}, oval, &reachedRear)
	if err != nil {
		t.Fatalf("EvaluateSubmitted BRP-only reached: %v", err)
	}
	if brpOnlyReached.Status() != fit.SubmittedReached || !brpOnlyReached.BRPReached() || brpOnlyReached.GripReached() {
		t.Fatalf("brpOnlyReached = status %q brpReached %v gripReached %v", brpOnlyReached.Status(), brpOnlyReached.BRPReached(), brpOnlyReached.GripReached())
	}
	if _, ok := brpOnlyReached.GripTarget(); ok {
		t.Error("brpOnlyReached.GripTarget() ok = true, want false")
	}

	// Fitted rear + out-of-range grip -> SubmittedHandsOutOfRange.
	subHands, err := fit.EvaluateSubmitted(probeBuild, testTarget(t, &reachableBRP, &farGrip), oval, &reachedRear)
	if err != nil {
		t.Fatalf("EvaluateSubmitted hands_out_of_range: %v", err)
	}
	if subHands.Status() != fit.SubmittedHandsOutOfRange || !subHands.BRPReached() || subHands.GripReached() {
		t.Fatalf("subHands = status %q brpReached %v gripReached %v", subHands.Status(), subHands.BRPReached(), subHands.GripReached())
	}

	// Unfitted rear against an unreachable rear_limit target -> SubmittedSaddleOffTarget (NO rear_limited_by).
	unreachableBRP := dynPt(reachableBRP.X()-50, reachableBRP.Y())
	limitedRear, err := fit.FitRear(fx.rear, unreachableBRP)
	if err != nil {
		t.Fatalf("FitRear limited: %v", err)
	}
	unfittedOff, err := fit.EvaluateSubmitted(probeBuild, testTarget(t, &unreachableBRP, &exactGrip), oval, &limitedRear)
	if err != nil {
		t.Fatalf("EvaluateSubmitted unfitted on rear_limit: %v", err)
	}
	if unfittedOff.Status() != fit.SubmittedSaddleOffTarget || unfittedOff.BRPReached() {
		t.Fatalf("unfittedOff = status %q brpReached %v, want saddle_off_target / false", unfittedOff.Status(), unfittedOff.BRPReached())
	}
	if _, ok := unfittedOff.RearLimitedBy(); ok {
		t.Error("unfittedOff.RearLimitedBy() ok = true, want false (must not report counterfactual rear limits)")
	}
	if miss, ok := unfittedOff.BRPMiss(); !ok || miss.Norm() < 40 {
		t.Errorf("unfittedOff.BRPMiss() = (%v, %v), want ~50 mm miss", miss, ok)
	}

	// Fitted rear at the stop -> SubmittedRearLimit with defensive copy of RearLimitedBy.
	stopBuild, err := limitedRear.Seated().AttachFront(10, stem, fx.handlebar)
	if err != nil {
		t.Fatalf("AttachFront stop: %v", err)
	}
	subLimited, err := fit.EvaluateSubmitted(stopBuild, testTarget(t, &unreachableBRP, &exactGrip), oval, &limitedRear)
	if err != nil {
		t.Fatalf("EvaluateSubmitted rear_limit: %v", err)
	}
	if subLimited.Status() != fit.SubmittedRearLimit || subLimited.BRPReached() {
		t.Fatalf("subLimited = status %q brpReached %v, want rear_limit / false", subLimited.Status(), subLimited.BRPReached())
	}
	lim, ok := subLimited.RearLimitedBy()
	if !ok || len(lim) == 0 {
		t.Fatalf("subLimited.RearLimitedBy() = (%v, %v), want non-empty", lim, ok)
	}
	origLim := lim[0]
	lim[0] = bounds.InputStemSpacers
	if limAgain, _ := subLimited.RearLimitedBy(); limAgain[0] != origLim {
		t.Errorf("mutating RearLimitedBy() mutated SubmittedFit: got %v, want %v", limAgain[0], origLim)
	}
	if entered, ok := subLimited.EnteredGripTarget(); !ok || entered != exactGrip {
		t.Errorf("subLimited.EnteredGripTarget() = (%v, %v), want (%v, true)", entered, ok, exactGrip)
	}

	// Fitted rear at the stop with BRP-only (HandGrip == nil) -> SubmittedRearLimit.
	brpOnlyLimited, err := fit.EvaluateSubmitted(stopBuild, assembly.FitTarget{BRP: &unreachableBRP}, oval, &limitedRear)
	if err != nil {
		t.Fatalf("EvaluateSubmitted BRP-only rear_limit: %v", err)
	}
	if brpOnlyLimited.Status() != fit.SubmittedRearLimit || brpOnlyLimited.BRPReached() {
		t.Fatalf("brpOnlyLimited = status %q brpReached %v, want rear_limit / false", brpOnlyLimited.Status(), brpOnlyLimited.BRPReached())
	}
	if _, ok := brpOnlyLimited.GripTarget(); ok {
		t.Error("brpOnlyLimited.GripTarget() ok = true, want false")
	}

	// Grip-only (BRP == nil) evaluates directly without fittedRear.
	gripOnly, err := fit.EvaluateSubmitted(probeBuild, testTarget(t, nil, &exactGrip), oval, nil)
	if err != nil {
		t.Fatalf("EvaluateSubmitted grip-only: %v", err)
	}
	if gripOnly.Status() != fit.SubmittedReached || gripOnly.BRPReached() || !gripOnly.GripReached() {
		t.Fatalf("gripOnly = status %q brpReached %v gripReached %v", gripOnly.Status(), gripOnly.BRPReached(), gripOnly.GripReached())
	}
	if _, ok := gripOnly.BRPTarget(); ok {
		t.Error("gripOnly.BRPTarget() ok = true, want false")
	}

	// Non-finite grip target returns InputFitTargetGrip; nil build, zero-value, and mismatched inputs guard properly.
	nanGrip := dynPt(math.NaN(), 740)
	var inputErr *bounds.InputError
	if _, err := fit.EvaluateSubmitted(probeBuild, testTarget(t, nil, &nanGrip), oval, nil); !errors.As(err, &inputErr) || inputErr.Field != bounds.InputFitTargetGrip {
		t.Errorf("EvaluateSubmitted NaN grip err = %v, want InputFitTargetGrip", err)
	}
	if _, err := fit.EvaluateSubmitted(probeBuild, assembly.FitTarget{}, oval, nil); err == nil {
		t.Error("EvaluateSubmitted with no targets succeeded, want error")
	}
	assertPanics(t, "EvaluateSubmitted nil build", func() {
		_, _ = fit.EvaluateSubmitted(nil, testTarget(t, nil, &exactGrip), oval, nil)
	})
	assertPanics(t, "EvaluateSubmitted BRP without fittedRear", func() {
		_, _ = fit.EvaluateSubmitted(probeBuild, assembly.FitTarget{BRP: &reachableBRP}, oval, nil)
	})
	assertPanics(t, "EvaluateSubmitted fittedRear without BRP", func() {
		_, _ = fit.EvaluateSubmitted(probeBuild, testTarget(t, nil, &exactGrip), oval, &reachedRear)
	})
	assertPanics(t, "EvaluateSubmitted mismatched fittedRear BRP", func() {
		_, _ = fit.EvaluateSubmitted(probeBuild, assembly.FitTarget{BRP: &unreachableBRP}, oval, &reachedRear)
	})
	otherFx := newFixture(t, 20)
	otherRear, err := fit.FitRear(otherFx.rear, reachableBRP)
	if err != nil {
		t.Fatalf("FitRear otherFx: %v", err)
	}
	assertPanics(t, "EvaluateSubmitted mismatched fittedRear hardware", func() {
		_, _ = fit.EvaluateSubmitted(probeBuild, assembly.FitTarget{BRP: &reachableBRP}, oval, &otherRear)
	})

	var zeroSub fit.SubmittedFit
	if zeroSub.Valid() {
		t.Error("zero SubmittedFit.Valid() = true, want false")
	}
	assertPanics(t, "zero SubmittedFit.Status", func() { _ = zeroSub.Status() })
	assertPanics(t, "zero SubmittedFit.BRPTarget", func() { _, _ = zeroSub.BRPTarget() })
	assertPanics(t, "zero SubmittedFit.BRPReached", func() { _ = zeroSub.BRPReached() })
	assertPanics(t, "zero SubmittedFit.BRPMiss", func() { _, _ = zeroSub.BRPMiss() })
	assertPanics(t, "zero SubmittedFit.RearLimitedBy", func() { _, _ = zeroSub.RearLimitedBy() })
	assertPanics(t, "zero SubmittedFit.EnteredGripTarget", func() { _, _ = zeroSub.EnteredGripTarget() })
	assertPanics(t, "zero SubmittedFit.GripTarget", func() { _, _ = zeroSub.GripTarget() })
	assertPanics(t, "zero SubmittedFit.GripReached", func() { _ = zeroSub.GripReached() })
	assertPanics(t, "zero SubmittedFit.GripR", func() { _, _ = zeroSub.GripR() })
	assertPanics(t, "zero SubmittedFit.GripMiss", func() { _, _ = zeroSub.GripMiss() })
}

func TestFitFrontBuildsKeepsStemsWithDifferentClampHeights(t *testing.T) {
	fx := newFixture(t, 20)
	seated, err := fx.rear.Clamp(180, 0)
	if err != nil {
		t.Fatal(err)
	}
	short := fixtureStem(70, -6)
	tall, err := parts.NewStem(44, short.Part.LengthMm(), short.Part.AngleDeg())
	if err != nil {
		t.Fatal(err)
	}
	setup, err := seated.AttachFront(0, short.Part, fx.handlebar)
	if err != nil {
		t.Fatal(err)
	}
	ranking, err := fit.FitFrontBuilds(fit.FixedRear(seated), setup.DynamicHandlebar().HandGrip.Origin(), standardOval(), fit.FrontOptions{
		Stems:        []fit.StemOption{{ID: "tall-clamp", Part: tall}, short},
		SpacerStepMm: 25,
		Handlebar:    fx.handlebar,
	}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if ranking.Evaluated != 2 || len(ranking.Builds) != 2 {
		t.Fatalf("evaluated %d placements and kept %d, want two of each", ranking.Evaluated, len(ranking.Builds))
	}
	best, other := ranking.Builds[0], ranking.Builds[1]
	if best.StemID() != short.ID || other.StemID() != "tall-clamp" {
		t.Fatalf("ranked stems = %q, %q, want %q, tall-clamp", best.StemID(), other.StemID(), short.ID)
	}
	// The steerer clamp center moves by half the height difference.
	if got := other.GripMiss().Norm(); math.Abs(got-2) > 1e-9 {
		t.Errorf("taller clamp shifts the grip %g mm, want 2 mm", got)
	}
}

func fixtureStem(lengthMm float64, angleDeg pose.Deg) fit.StemOption {
	part, err := parts.NewStem(40, lengthMm, angleDeg)
	if err != nil {
		panic(err)
	}
	return fit.StemOption{ID: fmt.Sprintf("fixture-%g-%+g", lengthMm, angleDeg), Part: part}
}

// standardOval is the 10 x 20 mm, 60 degree grip oval these tests fit with.
func standardOval() fit.GripOval {
	oval, err := fit.NewGripOval(10, 20, 60)
	if err != nil {
		panic(err)
	}
	return oval
}

// testTarget builds a fit target with coupled hands when it has a BRP target
// and fixed hands otherwise.
func testTarget(t *testing.T, brp, grip *pose.Point) assembly.FitTarget {
	t.Helper()
	mode := assembly.HandsFixed
	if brp != nil {
		mode = assembly.HandsCoupled
	}
	target, err := assembly.NewFitTarget(brp, grip, mode)
	if err != nil {
		t.Fatal(err)
	}
	return target
}
