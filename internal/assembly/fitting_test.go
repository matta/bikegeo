package assembly_test

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// fenrirFittingSetup is the default Fenrir build (Lithic Carbon Mountain fork,
// EC44 cup). Numbers copied from the web fixture it replaced; assembly tests
// must not import web code.
func fenrirFittingSetup() testBikeSetup {
	return testBikeSetup{
		Frame:    fenrirSizeLFrame(),
		LowerCup: fenrirEc44Cup(),
		Fork: testForkSetup{
			Spec:   testForkSpec{StaticA2cMm: 495.0, Travel: parts.TravelRigid, RakeMm: 54.0, Steerer: parts.SteererTapered},
			SagPct: 0.0,
		},
		Wheels:    fenrirWheels(),
		Seatpost:  testSeatpostSetup{Spec: genericPostSpec(0), InsertionMm: 180.576},
		Saddle:    sqlab610DefaultSaddle(),
		Stem:      fenrirDefaultStem(),
		Handlebar: persuader800DefaultHandlebar(),
	}
}

// fitReportBRP is Matt's idmatch fit report BRP (docs/RIDER_FIT.md).
var fitReportBRP = dynPt(-219, 713.1)

func brpOf(t *testing.T, setup testBikeSetup) pose.Point {
	t.Helper()
	p, err := placeBike(setup)
	if err != nil {
		t.Fatalf("PlaceBike: %v", err)
	}
	return p.Saddle.BRP.Origin()
}

func mustFit(t *testing.T, setup testBikeSetup, target pose.Point) testFitting {
	t.Helper()
	fit, err := applyFitting(setup, target)
	if err != nil {
		t.Fatalf("ApplyFitting: %v", err)
	}
	return fit
}

// brpMissMm returns |BrpMiss()|.
func brpMissMm(f testFitting) float64 {
	return f.BrpMiss().Norm()
}

func fittedValues(f testFitting) (ext, rail float64) {
	return f.Placement.Seatpost.ExposedMm, f.Placement.Settings.RailOffsetMm
}

func TestApplyFittingRoundTripReached(t *testing.T) {
	known := fenrirFittingSetup()
	known.Seatpost.InsertionMm = fenrirPostTotalMm - (200)
	known.Saddle.RailOffsetMm = 5
	target := brpOf(t, known)

	fit := mustFit(t, fenrirFittingSetup(), target)
	ext, rail := fittedValues(fit)
	if fit.Rear.Outcome != assembly.RearExact {
		t.Fatalf("Outcome = %v, want exact", fit.Rear.Outcome)
	}
	assertNear(t, "extension", ext, 200, 1e-9)
	assertNear(t, "rail offset", rail, 5, 1e-9)
	assertNear(t, "miss", brpMissMm(fit), 0, 1e-9)
	if fit.Rear.LimitedBy != nil {
		t.Fatalf("LimitedBy = %v, want nil", fit.Rear.LimitedBy)
	}
}

// A target placed by a build whose settings sit exactly on hardware bounds is
// reachable: round-off in the decomposition must not report it as limited.
func TestApplyFittingReachesTargetsOnBounds(t *testing.T) {
	for _, c := range []struct{ ext, rail float64 }{
		{300, 15}, {110, 15}, {300, -15}, {110, -15}, {300, 0}, {110, 0}, {200, 15}, {200, -15},
	} {
		known := fenrirFittingSetup()
		known.Seatpost.InsertionMm = fenrirPostTotalMm - (c.ext)
		known.Saddle.RailOffsetMm = c.rail
		fit := mustFit(t, fenrirFittingSetup(), brpOf(t, known))
		ext, rail := fittedValues(fit)
		if fit.Rear.Outcome != assembly.RearExact || fit.Rear.LimitedBy != nil {
			t.Errorf("ext %v rail %v: Outcome = %v, LimitedBy = %v, want exact", c.ext, c.rail, fit.Rear.Outcome, fit.Rear.LimitedBy)
		}
		assertNear(t, "extension", ext, c.ext, 1e-9)
		assertNear(t, "rail offset", rail, c.rail, 1e-9)
		assertNear(t, "miss", brpMissMm(fit), 0, 1e-9)
	}
}

// brpHeight returns the BB-to-BRP distance of a DynamicWorld point.
func brpHeight(p pose.Point) float64 { return dynPt(0, 0).DistanceTo(p) }

// sheetPoint returns where sheet's landmark sits at parameter values (a, b).
func sheetPoint(sheet assembly.Planar2DoF, a, b float64) pose.Point {
	return sheet.Origin.
		Add(pose.Along(sheet.AxisA.Heading, a-sheet.AxisA.Probe)).
		Add(pose.Along(sheet.AxisB.Heading, b-sheet.AxisB.Probe))
}

// nearestReachableTurn samples the circle of target's BRP height every
// 0.001° within 30° of target and returns the reachable sample's turn from
// target nearest 0, deciding reachability with SolvePlanar2DoF alone.
func nearestReachableTurn(t *testing.T, sheet assembly.Planar2DoF, target pose.Point) pose.Deg {
	t.Helper()
	polar := bounds.NewBRPPolar(target)
	for step := 0; step <= 30000; step++ {
		for _, turn := range []pose.Deg{pose.Deg(step) / 1000, -pose.Deg(step) / 1000} {
			moved := bounds.BRPPolar{HeightMm: polar.HeightMm, Heading: polar.Heading.Turn(turn)}
			if _, _, ok := assembly.SolvePlanar2DoF(sheet, moved.Point()); ok {
				return turn
			}
		}
	}
	t.Fatal("no reachable point within 30° on the target's height circle")
	return 0
}

// assertLimitsMatchBounds checks that LimitedBy names exactly the inputs the
// placement holds at a bound.
func assertLimitsMatchBounds(t *testing.T, fit testFitting) {
	t.Helper()
	var atBound []bounds.InputField
	for _, status := range []bounds.BoundStatus{fit.Placement.Bounds.SeatpostInsertion, fit.Placement.Bounds.SaddleRailOffset} {
		if status.AtMin(1e-6) || status.AtMax(1e-6) {
			atBound = append(atBound, status.Field)
		}
	}
	if !reflect.DeepEqual(fit.Rear.LimitedBy, atBound) {
		t.Errorf("LimitedBy = %v, placement holds %v at a bound", fit.Rear.LimitedBy, atBound)
	}
}

// assertRearLimitOnCircle checks a rear limit against the definition: BRP
// stays at the target's height, at the reachable point of that circle nearest
// the target's angle, with the chart angle miss target − placed.
func assertRearLimitOnCircle(t *testing.T, fit testFitting) {
	t.Helper()
	if fit.Rear.Outcome != assembly.RearLimit {
		t.Fatalf("Outcome = %v, want a rear limit", fit.Rear.Outcome)
	}
	placed := fit.Placement.Saddle.BRP.Origin()
	assertNear(t, "BRP height", brpHeight(placed), brpHeight(fit.BRPTarget), 1e-6)
	targetPolar, placedPolar := bounds.NewBRPPolar(fit.BRPTarget), bounds.NewBRPPolar(placed)
	wantTurn := nearestReachableTurn(t, fit.Sheet, fit.BRPTarget)
	assertNear(t, "turn to the nearer reachable end", float64(placedPolar.Heading.Sub(targetPolar.Heading)), float64(wantTurn), 0.0015)
	assertNear(t, "angle miss", float64(fit.Rear.AngleMissDeg), float64(targetPolar.ChartAngle()-placedPolar.ChartAngle()), 1e-9)
	assertLimitsMatchBounds(t, fit)
}

func TestApplyFittingRearLimitHoldsTargetHeight(t *testing.T) {
	for _, tc := range []struct {
		name   string
		post   testSeatpostSpec
		pitch  pose.Deg
		target pose.Point
		// missSign is the angle miss's sign: negative when the target sits
		// behind the reachable range, positive when ahead of it.
		missSign float64
	}{
		{"fit report BRP behind the rails, generic 0 mm", genericPostSpec(0), 0, fitReportBRP, -1},
		{"fit report BRP, synthetic 27 mm setback", genericPostSpec(27), 0, fitReportBRP, -1},
		{"fit report BRP, Redshift", redshiftPostSpec(), 0, fitReportBRP, -1},
		{"10.3 mm behind the rearward rail stop", genericPostSpec(0), 0, railLimitBRP, -1},
		{"pitched rails behind the rearward rail stop", genericPostSpec(0), 5, railLimitBRP, -1},
		{"Redshift ahead of the forward stop", redshiftPostSpec(), 0, dynPt(-150, 758.1), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setup := fenrirFittingSetup()
			setup.Seatpost = testSeatpostSetup{Spec: tc.post, InsertionMm: 150}
			setup.Saddle.RailPitchDeg = tc.pitch
			fit := mustFit(t, setup, tc.target)
			assertRearLimitOnCircle(t, fit)
			if math.Signbit(float64(fit.Rear.AngleMissDeg)) != (tc.missSign < 0) {
				t.Errorf("angle miss = %v°, want sign %v", fit.Rear.AngleMissDeg, tc.missSign)
			}
		})
	}
}

// Every target around the Fenrir's reachable BRP region that ends at a rear
// limit keeps its BRP height exactly.
func TestApplyFittingEveryRearLimitKeepsHeight(t *testing.T) {
	setup := fenrirFittingSetup()
	setup.Saddle.RailPitchDeg = 5
	center := brpOf(t, setup)
	counts := map[assembly.RearOutcome]int{}
	for dx := -120.0; dx <= 120; dx += 8 {
		for dy := -200.0; dy <= 200; dy += 8 {
			target := dynPt(center.X()+dx, center.Y()+dy)
			fit := mustFit(t, setup, target)
			counts[fit.Rear.Outcome]++
			if fit.Rear.Outcome != assembly.RearLimit {
				continue
			}
			placed := fit.Placement.Saddle.BRP.Origin()
			if math.Abs(brpHeight(placed)-brpHeight(target)) > 1e-6 {
				t.Errorf("target (%v, %v): placed BRP height %v mm, want %v mm", target.X(), target.Y(), brpHeight(placed), brpHeight(target))
			}
			assertLimitsMatchBounds(t, fit)
		}
	}
	for _, outcome := range []assembly.RearOutcome{assembly.RearExact, assembly.RearLimit, assembly.RearHeightOutOfRange} {
		if counts[outcome] == 0 {
			t.Errorf("no target ended with outcome %v; counts %v", outcome, counts)
		}
	}
}

func TestApplyFittingHeightOutOfRangeTakesNearestHeight(t *testing.T) {
	base := fenrirFittingSetup()
	baseBRP := brpOf(t, base)
	for _, tc := range []struct {
		name   string
		target pose.Point
	}{
		{"above every reachable height", dynPt(baseBRP.X(), baseBRP.Y()+250)},
		{"below every reachable height", dynPt(baseBRP.X(), baseBRP.Y()-250)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fit := mustFit(t, base, tc.target)
			if fit.Rear.Outcome != assembly.RearHeightOutOfRange {
				t.Fatalf("Outcome = %v, want height out of range", fit.Rear.Outcome)
			}
			placed := fit.Placement.Saddle.BRP.Origin()
			targetHeight := brpHeight(tc.target)
			assertNear(t, "height miss", fit.Rear.HeightMissMm, targetHeight-brpHeight(placed), 1e-9)
			// No grid setting comes nearer the target height.
			a, b := fit.Sheet.AxisA.Range, fit.Sheet.AxisB.Range
			best := math.Inf(1)
			for i := 0; i <= 200; i++ {
				for j := 0; j <= 200; j++ {
					p := sheetPoint(fit.Sheet, a.Min()+(a.Max()-a.Min())*float64(i)/200, b.Min()+(b.Max()-b.Min())*float64(j)/200)
					best = min(best, math.Abs(brpHeight(p)-targetHeight))
				}
			}
			if gap := math.Abs(fit.Rear.HeightMissMm); gap > best+1e-9 {
				t.Errorf("height miss %v mm, but a grid setting misses by %v mm", gap, best)
			}
			assertLimitsMatchBounds(t, fit)
		})
	}
}

func TestApplyFittingExtensionLimits(t *testing.T) {
	base := fenrirFittingSetup()
	baseBRP := brpOf(t, base)
	// The default Fenrir seat axis heading is 105.289°.
	seat := 105.289 * math.Pi / 180

	// 200 mm up the seat axis is above every reachable height, so the post is
	// fully extended.
	above := mustFit(t, base, dynPt(baseBRP.X()+200*math.Cos(seat), baseBRP.Y()+200*math.Sin(seat)))
	ext, _ := fittedValues(above)
	if above.Rear.Outcome != assembly.RearHeightOutOfRange || len(above.Rear.LimitedBy) == 0 || above.Rear.LimitedBy[0] != bounds.InputSeatpostInsertion {
		t.Fatalf("above: %+v, want height out of range starting with the seatpost extension", above.Rear)
	}
	assertNear(t, "above extension", ext, 300, 0)

	below := mustFit(t, base, dynPt(baseBRP.X()-200*math.Cos(seat), baseBRP.Y()-200*math.Sin(seat)))
	ext, _ = fittedValues(below)
	if below.Rear.Outcome != assembly.RearHeightOutOfRange || len(below.Rear.LimitedBy) == 0 || below.Rear.LimitedBy[0] != bounds.InputSeatpostInsertion {
		t.Fatalf("below: %+v, want height out of range starting with the seatpost extension", below.Rear)
	}
	assertNear(t, "below extension", ext, 110, 0)
}

func TestApplyFittingBothLimitsInOrder(t *testing.T) {
	base := fenrirFittingSetup()
	baseBRP := brpOf(t, base)
	seat := 105.289 * math.Pi / 180
	// 200 mm up the seat axis and 50 mm rearward is above every reachable
	// height. The farthest reachable BRP from BB is the post fully extended
	// with the saddle fully back.
	target := dynPt(baseBRP.X()+200*math.Cos(seat)-50, baseBRP.Y()+200*math.Sin(seat))
	fit := mustFit(t, base, target)
	want := []bounds.InputField{bounds.InputSeatpostInsertion, bounds.InputSaddleRailOffset}
	if fit.Rear.Outcome != assembly.RearHeightOutOfRange || !reflect.DeepEqual(fit.Rear.LimitedBy, want) {
		t.Fatalf("fit = %+v, want height out of range limited by %v", fit.Rear, want)
	}
	ext, rail := fittedValues(fit)
	assertNear(t, "extension", ext, 300, 0)
	assertNear(t, "rail offset", rail, -15, 0)
}

func TestApplyFittingErrors(t *testing.T) {
	var inputErr *bounds.InputError
	for _, bad := range []pose.Point{dynPt(math.NaN(), 700), dynPt(-200, math.Inf(1)), dynPt(-200, 0), dynPt(-200, -5)} {
		_, err := applyFitting(fenrirFittingSetup(), bad)
		if !errors.As(err, &inputErr) || inputErr.Field != bounds.InputFitTargetBRP {
			t.Fatalf("target %v: err = %v, want InputFitTargetBRP", bad, err)
		}
	}

	longClamp := fenrirFittingSetup()
	longClamp.Seatpost.Spec.RailClampLengthMm = 70
	if _, err := applyFitting(longClamp, fitReportBRP); err == nil {
		t.Fatal("clamp longer than rails: want error")
	}

	badFrame := fenrirFittingSetup()
	badFrame.Frame.ReachMm = math.NaN()
	_, fitErr := applyFitting(badFrame, fitReportBRP)
	_, placeErr := placeBike(badFrame)
	if fitErr == nil || placeErr == nil || fitErr.Error() != placeErr.Error() {
		t.Fatalf("fit error %v, want PlaceBike error %v", fitErr, placeErr)
	}

	illegalSubmittedIns := fenrirFittingSetup()
	illegalSubmittedIns.Seatpost.InsertionMm = 999
	fit, err := applyFitting(illegalSubmittedIns, fitReportBRP)
	if err != nil {
		t.Fatalf("ApplyFitting with illegal submitted insertion: %v", err)
	}
	if got := fit.Placement.Settings.PostInsertMm; got < 100 || got > 290 {
		t.Errorf("fitted insertion = %v, want within [100, 290]", got)
	}
}

// railLimitBRP is 10.3 mm behind the default Fenrir BRP at 200 mm insertion
// and the rearward rail stop, at the same height above BB.
var railLimitBRP = dynPt(-175.242919, 710.580028)

func TestApplyFittingDegenerateBox(t *testing.T) {
	setup := fenrirFittingSetup()
	setup.Frame.MaxPostInsertionMm = 100
	setup.Seatpost.InsertionMm = 100
	setup.Saddle.RailLengthMm = 30
	setup.Seatpost.Spec.RailClampLengthMm = 30
	brp := brpOf(t, setup)

	// The only reachable BRP is one point, so a target at another height
	// gets that point.
	fit := mustFit(t, setup, dynPt(brp.X()-20, brp.Y()+5))
	want := []bounds.InputField{bounds.InputSeatpostInsertion, bounds.InputSaddleRailOffset}
	if fit.Rear.Outcome != assembly.RearHeightOutOfRange || !reflect.DeepEqual(fit.Rear.LimitedBy, want) {
		t.Fatalf("fit = %+v, want height out of range limited by %v", fit.Rear, want)
	}
	assertNear(t, "insertion", fit.Placement.Settings.PostInsertMm, 100, 0)
	assertNear(t, "rail offset", fit.Placement.Settings.RailOffsetMm, 0, 0)
	assertNear(t, "placed BRP", fit.Placement.Saddle.BRP.Origin().DistanceTo(brp), 0, 1e-9)

	fit = mustFit(t, setup, brp)
	if fit.Rear.Outcome != assembly.RearExact || fit.Rear.LimitedBy != nil {
		t.Fatalf("fit = %+v, want exact", fit.Rear)
	}
	assertNear(t, "reachable miss", brpMissMm(fit), 0, 1e-9)
}

func redshiftPostSpec() testSeatpostSpec {
	return testSeatpostSpec{
		TotalLengthMm:     350.0,
		MaxInsertionMm:    250.0,
		MinInsertionMm:    100.0,
		SetbackMm:         12.0,
		RailClampLengthMm: 30.0,
	}
}

func TestApplyFitting25mmPostReachesForwardTarget(t *testing.T) {
	setup := fenrirFittingSetup()
	setup.Seatpost = testSeatpostSetup{Spec: genericPostSpec(25), InsertionMm: 150}
	fit := mustFit(t, setup, dynPt(-189, 713.1))
	if fit.Rear.Outcome != assembly.RearExact {
		t.Fatalf("fit = %+v, want exact", fit.Rear)
	}
	assertNear(t, "insertion", fit.Placement.Settings.PostInsertMm, 190.553573, 1e-6)
	assertNear(t, "rail offset", fit.Placement.Settings.RailOffsetMm, -12.450978, 1e-6)
}

func TestHandRelations(t *testing.T) {
	at := func(x, y float64) pose.Point { return dynPt(x, y) }
	brpTarget, gripTarget := at(-219, 713.1), at(481, 726)

	t.Run("coupled at the target leaves the grip unchanged", func(t *testing.T) {
		got := assembly.CoupledToBRP(brpTarget, gripTarget).GripTarget(brpTarget)
		assertNear(t, "x", got.X(), gripTarget.X(), 1e-12)
		assertNear(t, "y", got.Y(), gripTarget.Y(), 1e-12)
	})
	t.Run("coupled carries the grip by the saddle displacement", func(t *testing.T) {
		dx, dy := -53.4, -12.25
		got := assembly.CoupledToBRP(brpTarget, gripTarget).GripTarget(at(brpTarget.X()+dx, brpTarget.Y()+dy))
		assertNear(t, "x", got.X(), gripTarget.X()+dx, 1e-12)
		assertNear(t, "y", got.Y(), gripTarget.Y()+dy, 1e-12)
	})
	t.Run("fixed ignores the placed saddle", func(t *testing.T) {
		got := assembly.FixedHands(gripTarget).GripTarget(at(-300, 650))
		if got != gripTarget {
			t.Fatalf("got %v, want %v", got, gripTarget)
		}
	})
}

func TestNewFitTarget(t *testing.T) {
	brp, grip := dynPt(-219, 713.1), dynPt(481, 726)
	tests := []struct {
		name string
		brp  *pose.Point
		grip *pose.Point
		mode assembly.HandsMode
		want error
	}{
		{"grip without hands", &brp, &grip, assembly.HandsNone, assembly.ErrGripWithoutHands},
		{"hands without grip", &brp, nil, assembly.HandsFixed, assembly.ErrHandsWithoutGrip},
		{"coupled without BRP", nil, &grip, assembly.HandsCoupled, assembly.ErrCoupledWithoutBRP},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := assembly.NewFitTarget(tt.brp, tt.grip, tt.mode); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
	t.Run("BRP only has no hands", func(t *testing.T) {
		target, err := assembly.NewFitTarget(&brp, nil, assembly.HandsNone)
		_, hasGrip := target.HandGrip()
		if err != nil || target.Hands() != nil || hasGrip {
			t.Fatalf("got %+v, %v", target, err)
		}
	})
	t.Run("fixed grip without BRP", func(t *testing.T) {
		target, err := assembly.NewFitTarget(nil, &grip, assembly.HandsFixed)
		_, hasBRP := target.BRP()
		if err != nil || target.Hands() == nil || hasBRP {
			t.Fatalf("got %+v, %v", target, err)
		}
	})
}

// Each BRP target comes from a forward build across varied head/seat angles.
// Inverting the rear sheet must recover insertion and rail offset even at stops.
func TestRearCockpitSheetRecoversForwardSettings(t *testing.T) {
	for _, angles := range []struct{ head, seat pose.Deg }{{63, 70}, {68.25, 75.25}, {74, 80}} {
		setup := fenrirFittingSetup()
		setup.Frame.HeadTubeAngleDeg, setup.Frame.SeatTubeAngleDeg = angles.head, angles.seat
		setup.Saddle.RailPitchDeg = 5
		for _, settings := range []struct{ insertion, rail float64 }{
			{100, -15}, {173, 7}, {290, 15},
		} {
			known := setup
			known.Seatpost.InsertionMm, known.Saddle.RailOffsetMm = settings.insertion, settings.rail
			brp := brpOf(t, known)
			fit, err := applyFitting(setup, brp)
			if err != nil || fit.Rear.LimitedBy != nil {
				t.Fatalf("angles %+v, settings %+v: limited %v, err %v", angles, settings, fit.Rear.LimitedBy, err)
			}
			got := fit.Placement.Settings
			assertNear(t, "insertion", got.PostInsertMm, settings.insertion, 1e-9)
			assertNear(t, "rail offset", got.RailOffsetMm, settings.rail, 1e-9)
		}
	}
}

func TestRearCockpitPlanar2DoFProbesMidpointAndZeroPlay(t *testing.T) {
	for _, tc := range []struct {
		name              string
		railLengthMm      float64
		railClampLengthMm float64
		railPitchDeg      pose.Deg
		setbackMm         float64
	}{
		{"standard play pitched rails", 60, 30, 5, 25},
		{"zero-play rails", 30, 30, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setup := fenrirFittingSetup()
			setup.Saddle.RailLengthMm = tc.railLengthMm
			setup.Seatpost.Spec.RailClampLengthMm = tc.railClampLengthMm
			setup.Saddle.RailPitchDeg = tc.railPitchDeg
			setup.Seatpost.Spec.SetbackMm = tc.setbackMm

			fs, post, saddle, _, _, err := setupToParts(setup)
			if err != nil {
				t.Fatalf("setupToParts: %v", err)
			}
			rear, err := assembly.OpenRearCockpit(fs, post, saddle, setup.Saddle.RailPitchDeg)
			if err != nil {
				t.Fatalf("OpenRearCockpit: %v", err)
			}
			sheet := rear.Planar2DoF()
			wantMidRail := (sheet.AxisB.Range.Min() + sheet.AxisB.Range.Max()) / 2.0
			assertNear(t, "AxisB.Probe", sheet.AxisB.Probe, wantMidRail, 0)

			seatedProbe, err := rear.Clamp(sheet.AxisA.Probe, sheet.AxisB.Probe)
			if err != nil {
				t.Fatalf("rear.Clamp at probes: %v", err)
			}
			assertNear(t, "Planar2DoF Origin miss", seatedProbe.DynamicSaddle().BRP.Origin().DistanceTo(sheet.Origin), 0, 1e-12)

			if tc.railLengthMm == tc.railClampLengthMm {
				if sheet.AxisB.Range.Min() != 0 || sheet.AxisB.Range.Max() != 0 {
					t.Fatalf("zero-play rail range = [%v, %v], want [0, 0]", sheet.AxisB.Range.Min(), sheet.AxisB.Range.Max())
				}
				// Along the insertion axis from the probe: reachable without limits.
				onAxisTarget := sheet.Origin.Add(pose.Along(sheet.AxisA.Heading, -50))
				fitted, err := rear.FitToBRP(onAxisTarget)
				if err != nil || fitted.Outcome != assembly.RearExact {
					t.Fatalf("zero-play on-axis FitToBRP: %+v err=%v", fitted, err)
				}
				assertNear(t, "zero-play on-axis miss", fitted.Seated.DynamicSaddle().BRP.Origin().DistanceTo(onAxisTarget), 0, 1e-9)

				// Off-axis along the rails: rail offset stays at 0, and BRP
				// moves along the target's height circle to the seat axis.
				offAxisTarget := onAxisTarget.Add(pose.Along(sheet.AxisB.Heading, 10))
				fitted, err = rear.FitToBRP(offAxisTarget)
				if err != nil {
					t.Fatalf("zero-play off-axis FitToBRP: %v", err)
				}
				if fitted.Outcome != assembly.RearLimit || !reflect.DeepEqual(fitted.LimitedBy, []bounds.InputField{bounds.InputSaddleRailOffset}) {
					t.Fatalf("zero-play off-axis fit = %+v, want a rear limit by [%s]", fitted, bounds.InputSaddleRailOffset)
				}
				assertNear(t, "zero-play clamped rail", fitted.Seated.RailHead().RailOffset().Value, 0, 0)
				bb := dynPt(0, 0)
				assertNear(t, "zero-play BRP height", bb.DistanceTo(fitted.Seated.DynamicSaddle().BRP.Origin()), bb.DistanceTo(offAxisTarget), 1e-6)
				if fitted.SaddleRoom.ForwardDeg != 0 || fitted.SaddleRoom.BackDeg != 0 || fitted.SaddleRoom.MinDeg() != 0 {
					t.Errorf("zero-play off-axis saddle room = %+v, want all 0", fitted.SaddleRoom)
				}
			}
		})
	}
}

func TestBBHeightAndFramesetSummary(t *testing.T) {
	setup := fenrirFittingSetup()
	fs, post, saddle, stem, bar, err := setupToParts(setup)
	if err != nil {
		t.Fatalf("setupToParts: %v", err)
	}
	rear, err := assembly.OpenRearCockpit(fs, post, saddle, setup.Saddle.RailPitchDeg)
	if err != nil {
		t.Fatalf("OpenRearCockpit: %v", err)
	}
	seated, err := rear.Clamp(180, 0)
	if err != nil {
		t.Fatalf("Clamp: %v", err)
	}
	build, err := seated.AttachFront(10, stem, bar)
	if err != nil {
		t.Fatalf("AttachFront: %v", err)
	}
	dyn := build.Place(bounds.Dynamic)
	wantBBHeight := dyn.Frameset.WheelRadiusMm - dyn.Frameset.LeveledBbDropMm()
	assertNear(t, "BBHeightMm vs wheel radius - drop", dyn.Frameset.BBHeightMm(), wantBBHeight, 1e-12)
	if dyn.Summary.BBHeightMm != dyn.Frameset.BBHeightMm() {
		t.Errorf("Summary.BBHeightMm = %v, want %v", dyn.Summary.BBHeightMm, dyn.Frameset.BBHeightMm())
	}
	if dyn.Summary.FramesetSummary != dyn.Frameset.Summary() {
		t.Errorf("Summary.FramesetSummary = %+v, want %+v", dyn.Summary.FramesetSummary, dyn.Frameset.Summary())
	}
	if dyn.Summary.SeatAxisToPostTopMm != seated.DynamicSeatAxisToPostTopMm() {
		t.Errorf("Summary.SeatAxisToPostTopMm = %v, want %v", dyn.Summary.SeatAxisToPostTopMm, seated.DynamicSeatAxisToPostTopMm())
	}
	if dyn.Summary.BRPHeightMm != seated.DynamicBRPHeightMm() {
		t.Errorf("Summary.BRPHeightMm = %v, want %v", dyn.Summary.BRPHeightMm, seated.DynamicBRPHeightMm())
	}
}

func TestRearAdjustmentRoom(t *testing.T) {
	setup := fenrirFittingSetup()
	fs, post, saddle, _, _, err := setupToParts(setup)
	if err != nil {
		t.Fatalf("setupToParts: %v", err)
	}
	rear, err := assembly.OpenRearCockpit(fs, post, saddle, setup.Saddle.RailPitchDeg)
	if err != nil {
		t.Fatalf("OpenRearCockpit: %v", err)
	}
	sheet := rear.Planar2DoF()
	insRange := sheet.AxisA.Range
	railRange := sheet.AxisB.Range

	t.Run("rail and insertion room at interior and bounds", func(t *testing.T) {
		midIns := insRange.Min() + 25
		midRail := railRange.Min() + 6
		seated, err := rear.Clamp(midIns, midRail)
		if err != nil {
			t.Fatalf("Clamp interior: %v", err)
		}
		rail := seated.RailRoom()
		assertNear(t, "rail forward", rail.ForwardMm, railRange.Max()-midRail, 1e-12)
		assertNear(t, "rail back", rail.BackMm, midRail-railRange.Min(), 1e-12)
		assertNear(t, "rail min", rail.MinMm(), min(railRange.Max()-midRail, midRail-railRange.Min()), 1e-12)

		ins := seated.InsertionRoom()
		assertNear(t, "insertion deeper", ins.DeeperMm, insRange.Max()-midIns, 1e-12)
		assertNear(t, "insertion shallower", ins.ShallowerMm, midIns-insRange.Min(), 1e-12)
		assertNear(t, "insertion min", ins.MinMm(), min(insRange.Max()-midIns, midIns-insRange.Min()), 1e-12)

		atMax, err := rear.Clamp(insRange.Max(), railRange.Max())
		if err != nil {
			t.Fatalf("Clamp max: %v", err)
		}
		if r := atMax.RailRoom(); r.ForwardMm != 0 || r.BackMm != railRange.Max()-railRange.Min() || r.MinMm() != 0 {
			t.Errorf("rail room at max = %+v", r)
		}
		if i := atMax.InsertionRoom(); i.DeeperMm != 0 || i.ShallowerMm != insRange.Max()-insRange.Min() || i.MinMm() != 0 {
			t.Errorf("insertion room at max = %+v", i)
		}

		atMin, err := rear.Clamp(insRange.Min(), railRange.Min())
		if err != nil {
			t.Fatalf("Clamp min: %v", err)
		}
		if r := atMin.RailRoom(); r.BackMm != 0 || r.ForwardMm != railRange.Max()-railRange.Min() || r.MinMm() != 0 {
			t.Errorf("rail room at min = %+v", r)
		}
		if i := atMin.InsertionRoom(); i.ShallowerMm != 0 || i.DeeperMm != insRange.Max()-insRange.Min() || i.MinMm() != 0 {
			t.Errorf("insertion room at min = %+v", i)
		}
	})

	// Pick an interior BRP height and verify saddle room across RearExact,
	// boundary RearExact, front-blocked RearLimit, rear-blocked RearLimit, and
	// RearHeightOutOfRange.
	midSeated, err := rear.Clamp(insRange.Midpoint(), railRange.Midpoint())
	if err != nil {
		t.Fatalf("Clamp mid: %v", err)
	}
	midBRP := midSeated.DynamicSaddle().BRP.Origin()
	midPolar := bounds.NewBRPPolar(midBRP)
	bb := dynPt(0, 0)
	fullReach, err := assembly.IntersectBRPCircle(bb, midPolar.HeightMm, midPolar.Heading, sheet.Corners())
	if err != nil || !fullReach.InRange {
		t.Fatalf("IntersectBRPCircle at mid height: %+v, err=%v", fullReach, err)
	}
	fullSpan := fullReach.RearDelta - fullReach.FrontDelta
	if fullSpan <= 0 {
		t.Fatalf("expected positive reachable arc span, got %v°", fullSpan)
	}

	t.Run("RearExact interior", func(t *testing.T) {
		fitted, err := rear.FitToBRP(midBRP)
		if err != nil || fitted.Outcome != assembly.RearExact {
			t.Fatalf("FitToBRP(mid): outcome=%v, err=%v", fitted.Outcome, err)
		}
		assertNear(t, "forward room", float64(fitted.SaddleRoom.ForwardDeg), float64(-fullReach.FrontDelta), 1e-9)
		assertNear(t, "back room", float64(fitted.SaddleRoom.BackDeg), float64(fullReach.RearDelta), 1e-9)
		assertNear(t, "sum equals span", float64(fitted.SaddleRoom.ForwardDeg+fitted.SaddleRoom.BackDeg), float64(fullSpan), 1e-9)
		if fitted.SaddleRoom.ForwardDeg <= 0 || fitted.SaddleRoom.BackDeg <= 0 {
			t.Errorf("interior saddle room should be positive both ways, got %+v", fitted.SaddleRoom)
		}
		assertNear(t, "min room", float64(fitted.SaddleRoom.MinDeg()), float64(min(fitted.SaddleRoom.ForwardDeg, fitted.SaddleRoom.BackDeg)), 0)
	})

	t.Run("RearExact on front boundary", func(t *testing.T) {
		frontPoint := bounds.BRPPolar{HeightMm: midPolar.HeightMm, Heading: midPolar.Heading.Turn(fullReach.FrontDelta)}.Point()
		fitted, err := rear.FitToBRP(frontPoint)
		if err != nil || fitted.Outcome != assembly.RearExact {
			t.Fatalf("FitToBRP(front boundary): outcome=%v, err=%v", fitted.Outcome, err)
		}
		assertNear(t, "front boundary forward room", float64(fitted.SaddleRoom.ForwardDeg), 0, 1e-9)
		assertNear(t, "front boundary back room", float64(fitted.SaddleRoom.BackDeg), float64(fullSpan), 1e-9)
		if fitted.SaddleRoom.ForwardDeg < 0 || fitted.SaddleRoom.BackDeg < 0 {
			t.Errorf("negative room at front boundary: %+v", fitted.SaddleRoom)
		}
	})

	t.Run("RearLimit front blocked", func(t *testing.T) {
		// Target 5° further forward (clockwise = negative delta) than reachable.
		tooSteep := bounds.BRPPolar{HeightMm: midPolar.HeightMm, Heading: midPolar.Heading.Turn(fullReach.FrontDelta - 5)}.Point()
		fitted, err := rear.FitToBRP(tooSteep)
		if err != nil || fitted.Outcome != assembly.RearLimit {
			t.Fatalf("FitToBRP(too steep): outcome=%v, err=%v", fitted.Outcome, err)
		}
		if fitted.SaddleRoom.ForwardDeg != 0 {
			t.Errorf("front-blocked forward room = %v°, want 0", fitted.SaddleRoom.ForwardDeg)
		}
		assertNear(t, "front-blocked back room", float64(fitted.SaddleRoom.BackDeg), float64(fullSpan), 1e-9)
		if fitted.SaddleRoom.MinDeg() != 0 {
			t.Errorf("front-blocked min room = %v°, want 0", fitted.SaddleRoom.MinDeg())
		}
	})

	t.Run("RearLimit rear blocked", func(t *testing.T) {
		// Target 5° further back (counter-clockwise = positive delta) than reachable.
		tooSlack := bounds.BRPPolar{HeightMm: midPolar.HeightMm, Heading: midPolar.Heading.Turn(fullReach.RearDelta + 5)}.Point()
		fitted, err := rear.FitToBRP(tooSlack)
		if err != nil || fitted.Outcome != assembly.RearLimit {
			t.Fatalf("FitToBRP(too slack): outcome=%v, err=%v", fitted.Outcome, err)
		}
		if fitted.SaddleRoom.BackDeg != 0 {
			t.Errorf("rear-blocked back room = %v°, want 0", fitted.SaddleRoom.BackDeg)
		}
		assertNear(t, "rear-blocked forward room", float64(fitted.SaddleRoom.ForwardDeg), float64(fullSpan), 1e-9)
		if fitted.SaddleRoom.MinDeg() != 0 {
			t.Errorf("rear-blocked min room = %v°, want 0", fitted.SaddleRoom.MinDeg())
		}
	})

	t.Run("RearHeightOutOfRange has zero saddle room", func(t *testing.T) {
		tooHigh := dynPt(midBRP.X(), midBRP.Y()+400)
		fitted, err := rear.FitToBRP(tooHigh)
		if err != nil || fitted.Outcome != assembly.RearHeightOutOfRange {
			t.Fatalf("FitToBRP(too high): outcome=%v, err=%v", fitted.Outcome, err)
		}
		if fitted.SaddleRoom != (assembly.SaddleRoom{}) {
			t.Errorf("height-out-of-range saddle room = %+v, want zero", fitted.SaddleRoom)
		}
	})
}
