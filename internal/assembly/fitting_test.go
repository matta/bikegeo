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

func mustFit(t *testing.T, setup testBikeSetup, target pose.Point) assembly.Fitting {
	t.Helper()
	fit, err := applyFitting(setup, target)
	if err != nil {
		t.Fatalf("ApplyFitting: %v", err)
	}
	return fit
}

// brpMissMm returns |BrpMiss()|.
func brpMissMm(f assembly.Fitting) float64 {
	return f.BrpMiss().Norm()
}

func fittedValues(f assembly.Fitting) (ext, rail float64) {
	return f.Placement.Seatpost.ExposedMm, f.Placement.Settings.RailOffsetMm
}

func TestApplyFittingRoundTripReached(t *testing.T) {
	known := fenrirFittingSetup()
	known.Seatpost.InsertionMm = fenrirPostTotalMm - (200)
	known.Saddle.RailOffsetMm = 5
	target := brpOf(t, known)

	fit := mustFit(t, fenrirFittingSetup(), target)
	ext, rail := fittedValues(fit)
	if fit.Outcome != assembly.FitReached {
		t.Fatalf("Outcome = %v, want reached", fit.Outcome)
	}
	assertNear(t, "extension", ext, 200, 1e-9)
	assertNear(t, "rail offset", rail, 5, 1e-9)
	assertNear(t, "miss", brpMissMm(fit), 0, 1e-9)
	if fit.LimitedBy != nil {
		t.Fatalf("LimitedBy = %v, want nil", fit.LimitedBy)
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
		if fit.Outcome != assembly.FitReached || fit.LimitedBy != nil {
			t.Errorf("ext %v rail %v: Outcome = %v, LimitedBy = %v, want reached", c.ext, c.rail, fit.Outcome, fit.LimitedBy)
		}
		assertNear(t, "extension", ext, c.ext, 1e-9)
		assertNear(t, "rail offset", rail, c.rail, 1e-9)
		assertNear(t, "miss", brpMissMm(fit), 0, 1e-9)
	}
}

func TestApplyFittingFitReportBRPLimitedByRailOffset(t *testing.T) {
	fit := mustFit(t, fenrirFittingSetup(), fitReportBRP)
	ext, rail := fittedValues(fit)
	if fit.Outcome != assembly.FitLimited {
		t.Fatalf("Outcome = %v, want limited", fit.Outcome)
	}
	if want := []bounds.InputField{bounds.InputSaddleRailOffset}; !reflect.DeepEqual(fit.LimitedBy, want) {
		t.Fatalf("LimitedBy = %v, want %v", fit.LimitedBy, want)
	}
	assertNear(t, "rail offset", rail, 15, 0)
	assertNear(t, "insertion", fit.Placement.Settings.PostInsertMm, 197.387571, 1e-6)
	assertNear(t, "extension", ext, fenrirPostTotalMm-197.387571, 1e-6)
	miss := fit.BrpMiss()
	assertNear(t, "miss.X", miss.X(), -53.368222, 1e-6)
	assertNear(t, "miss.Y", miss.Y(), 0, 1e-9)
	assertNear(t, "|miss|", brpMissMm(fit), 53.368222, 1e-6)

	// Setback moves the cradle along local +Y (195.29°), lowering it.
	// Preserving BRP height pulls the post out to 190.006853 mm insertion.
	setback := fenrirFittingSetup()
	setback.Seatpost.Spec.SetbackMm = 27
	fit27 := mustFit(t, setback, fitReportBRP)
	_, rail27 := fittedValues(fit27)
	if want := []bounds.InputField{bounds.InputSaddleRailOffset}; !reflect.DeepEqual(fit27.LimitedBy, want) {
		t.Fatalf("setback LimitedBy = %v, want %v", fit27.LimitedBy, want)
	}
	assertNear(t, "setback rail offset", rail27, 15, 0)
	assertNear(t, "setback insertion", fit27.Placement.Settings.PostInsertMm, 190.006853, 1e-6)
	miss27 := fit27.BrpMiss()
	assertNear(t, "setback miss.Y", miss27.Y(), 0, 1e-9)
	assertNear(t, "setback |miss|", brpMissMm(fit27), 25.377598, 1e-6)
}

func TestApplyFittingExtensionLimits(t *testing.T) {
	base := fenrirFittingSetup()
	baseBRP := brpOf(t, base)
	// The default Fenrir seat axis heading is 105.289°.
	seat := 105.289 * math.Pi / 180

	above := mustFit(t, base, dynPt(baseBRP.X()+200*math.Cos(seat), baseBRP.Y()+200*math.Sin(seat)))
	ext, _ := fittedValues(above)
	if len(above.LimitedBy) == 0 || above.LimitedBy[0] != bounds.InputSeatpostInsertion {
		t.Fatalf("above LimitedBy = %v, want it to start with the seatpost extension", above.LimitedBy)
	}
	assertNear(t, "above extension", ext, 300, 0)

	below := mustFit(t, base, dynPt(baseBRP.X()-200*math.Cos(seat), baseBRP.Y()-200*math.Sin(seat)))
	ext, _ = fittedValues(below)
	if len(below.LimitedBy) == 0 || below.LimitedBy[0] != bounds.InputSeatpostInsertion {
		t.Fatalf("below LimitedBy = %v, want it to start with the seatpost extension", below.LimitedBy)
	}
	assertNear(t, "below extension", ext, 110, 0)
}

func TestApplyFittingBothLimitsInOrder(t *testing.T) {
	base := fenrirFittingSetup()
	baseBRP := brpOf(t, base)
	seat := 105.289 * math.Pi / 180
	// 200 mm up the seat axis plus 50 mm of rail offset (level rails: BRP moves -X).
	target := dynPt(baseBRP.X()+200*math.Cos(seat)-50, baseBRP.Y()+200*math.Sin(seat))
	fit := mustFit(t, base, target)
	want := []bounds.InputField{bounds.InputSeatpostInsertion, bounds.InputSaddleRailOffset}
	if !reflect.DeepEqual(fit.LimitedBy, want) {
		t.Fatalf("LimitedBy = %v, want %v", fit.LimitedBy, want)
	}
	ext, rail := fittedValues(fit)
	assertNear(t, "extension", ext, 300, 0)
	assertNear(t, "rail offset", rail, 15, 0)
}

func TestApplyFittingErrors(t *testing.T) {
	var inputErr *bounds.InputError
	for _, bad := range []pose.Point{dynPt(math.NaN(), 700), dynPt(-200, math.Inf(1))} {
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

var (
	gateTradeOffBRP     = dynPt(-175.242919, 710.580028)
	pitchedInsertionBRP = dynPt(-180.355237, 819.658647)
)

func TestApplyFittingIsMinimalOverGrid(t *testing.T) {
	const tol = 1e-6
	inGate := func(miss pose.Vector) bool {
		return math.Abs(miss.Y()) <= assembly.FitGateBrpYMm+1e-9 && math.Abs(miss.X()) <= assembly.FitGateBrpXMm+1e-9
	}
	for _, tc := range []struct {
		name   string
		target pose.Point
		pitch  pose.Deg
	}{
		{"fit report outside gate", fitReportBRP, 0},
		{"gate trade-off", gateTradeOffBRP, 0},
		{"pitched rails at insertion bound", pitchedInsertionBRP, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setup := fenrirFittingSetup()
			setup.Saddle.RailPitchDeg = tc.pitch
			fit := mustFit(t, setup, tc.target)
			if fit.Outcome != assembly.FitLimited {
				t.Fatalf("Outcome = %v, want limited", fit.Outcome)
			}
			best := fit.BrpMiss()
			bestInGate := inGate(best)
			for ext := 110.0; ext <= 300; ext++ {
				for rail := -15.0; rail <= 15; rail++ {
					setup.Seatpost.InsertionMm = fenrirPostTotalMm - ext
					setup.Saddle.RailOffsetMm = rail
					miss := tc.target.Sub(brpOf(t, setup))
					dy := math.Abs(miss.Y()) - math.Abs(best.Y())
					dx := math.Abs(miss.X()) - math.Abs(best.X())
					gridInGate := inGate(miss)
					if (gridInGate && !bestInGate) || (gridInGate == bestInGate && (dy < -tol || (math.Abs(dy) <= tol && dx < -tol))) {
						t.Fatalf("grid point ext %v rail %v misses by %v, beating the fitting's %v", ext, rail, miss, best)
					}
				}
			}
		})
	}
}

func TestApplyFittingGateAwareTradeOff(t *testing.T) {
	// At 200 mm insertion and +15 mm rail offset, BRP is (-164.942919, 710.580028).
	// A target 10.3 mm behind that point permits a small height trade-off.
	// At 10.6 mm behind, entering the gate would require over 2 mm of height miss.
	for _, tc := range []struct {
		name      string
		target    pose.Point
		insertion float64
		missX     float64
		missY     float64
		inGate    bool
	}{
		{"gate passing", gateTradeOffBRP, 198.862281, -10, -1.097454, true},
		{"outside gate", dynPt(-175.542919, 710.580028), 200, -10.6, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fit := mustFit(t, fenrirFittingSetup(), tc.target)
			want := []bounds.InputField{bounds.InputSaddleRailOffset}
			if fit.Outcome != assembly.FitLimited || !reflect.DeepEqual(fit.LimitedBy, want) {
				t.Fatalf("Outcome = %v, LimitedBy = %v, want limited by %v", fit.Outcome, fit.LimitedBy, want)
			}
			assertNear(t, "insertion", fit.Placement.Settings.PostInsertMm, tc.insertion, 1e-5)
			assertNear(t, "rail offset", fit.Placement.Settings.RailOffsetMm, 15, 0)
			miss := fit.BrpMiss()
			if tc.inGate {
				assertNear(t, "miss.X", miss.X(), tc.missX, 1e-6)
				assertNear(t, "miss.Y", miss.Y(), tc.missY, 1e-5)
				if !near(miss.Y(), 0, assembly.FitGateBrpYMm) || !near(miss.X(), 0, assembly.FitGateBrpXMm+1e-9) {
					t.Errorf("miss %v fails the BRP gate", miss)
				}
			} else {
				assertNear(t, "miss.X", miss.X(), tc.missX, 1e-5)
				assertNear(t, "miss.Y", miss.Y(), tc.missY, 1e-9)
			}
		})
	}
}

func TestApplyFittingPitchedRailsInsertionBound(t *testing.T) {
	setup := fenrirFittingSetup()
	setup.Saddle.RailPitchDeg = 5
	// At minimum insertion, moving the pitched rails forward raises the BRP
	// toward the target while increasing the horizontal miss.
	fit := mustFit(t, setup, pitchedInsertionBRP)
	want := []bounds.InputField{bounds.InputSeatpostInsertion, bounds.InputSaddleRailOffset}
	if fit.Outcome != assembly.FitLimited || !reflect.DeepEqual(fit.LimitedBy, want) {
		t.Fatalf("Outcome = %v, LimitedBy = %v, want limited by %v", fit.Outcome, fit.LimitedBy, want)
	}
	assertNear(t, "insertion", fit.Placement.Settings.PostInsertMm, 100, 0)
	assertNear(t, "rail offset", fit.Placement.Settings.RailOffsetMm, -15, 0)
	miss := fit.BrpMiss()
	assertNear(t, "miss.X", miss.X(), -14.942920, 1e-5)
	assertNear(t, "miss.Y", miss.Y(), 8.692664, 1e-5)
}

func TestApplyFittingDegenerateBox(t *testing.T) {
	setup := fenrirFittingSetup()
	setup.Frame.MaxPostInsertionMm = 100
	setup.Seatpost.InsertionMm = 100
	setup.Saddle.RailLengthMm = 30
	setup.Seatpost.Spec.RailClampLengthMm = 30
	brp := brpOf(t, setup)

	fit := mustFit(t, setup, dynPt(brp.X()-20, brp.Y()+5))
	want := []bounds.InputField{bounds.InputSeatpostInsertion, bounds.InputSaddleRailOffset}
	if fit.Outcome != assembly.FitLimited || !reflect.DeepEqual(fit.LimitedBy, want) {
		t.Fatalf("Outcome = %v, LimitedBy = %v, want limited by %v", fit.Outcome, fit.LimitedBy, want)
	}
	assertNear(t, "insertion", fit.Placement.Settings.PostInsertMm, 100, 0)
	assertNear(t, "rail offset", fit.Placement.Settings.RailOffsetMm, 0, 0)
	missMag := brpMissMm(fit)
	if math.IsNaN(missMag) || math.IsInf(missMag, 0) {
		t.Fatalf("miss = %v, want finite", missMag)
	}

	fit = mustFit(t, setup, brp)
	if fit.Outcome != assembly.FitReached || fit.LimitedBy != nil {
		t.Fatalf("Outcome = %v, LimitedBy = %v, want reached", fit.Outcome, fit.LimitedBy)
	}
	assertNear(t, "reachable miss", brpMissMm(fit), 0, 1e-9)
}

func TestFitGateConstants(t *testing.T) {
	assertNear(t, "HandGrip normalized radius", assembly.FitGateGripNormalizedRadius, 1, 0)
	assertNear(t, "BRP Y", assembly.FitGateBrpYMm, 2, 0)
	assertNear(t, "BRP X", assembly.FitGateBrpXMm, 10, 0)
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

// Independent reference values for the 45 mm raised BRP (Fenrir L, Lithic,
// level rails, target (-219, 713.1)).
func TestApplyFittingReferencePosts(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		spec                     testSeatpostSpec
		insertion, setback, miss float64
	}{
		{"generic 0 mm", genericPostSpec(0), 197.387571, 0, 53.368222},
		{"generic with synthetic 27 mm setback", genericPostSpec(27), 190.006853, 27, 25.377598},
		{"Redshift", redshiftPostSpec(), 144.107252, 12, 40.927945},
	} {
		setup := fenrirFittingSetup()
		setup.Seatpost = testSeatpostSetup{Spec: tc.spec, InsertionMm: 150}
		fit := mustFit(t, setup, fitReportBRP)
		got := fit.Placement.Settings
		assertNear(t, tc.name+" insertion", got.PostInsertMm, tc.insertion, 1e-6)
		assertNear(t, tc.name+" rail offset", got.RailOffsetMm, 15, 1e-9)
		assertNear(t, tc.name+" setback", fit.Placement.Seatpost.ShaftTop.Origin().DistanceTo(fit.Placement.Seatpost.RailPivot.Origin()), tc.setback, 1e-9)
		assertNear(t, tc.name+" miss", brpMissMm(fit), tc.miss, 1e-6)
		miss := fit.BrpMiss()
		assertNear(t, tc.name+" miss.Y", miss.Y(), 0, 1e-9)
	}
}

func TestApplyFitting25mmPostReachesForwardTarget(t *testing.T) {
	setup := fenrirFittingSetup()
	setup.Seatpost = testSeatpostSetup{Spec: genericPostSpec(25), InsertionMm: 150}
	fit := mustFit(t, setup, dynPt(-189, 713.1))
	if fit.Outcome != assembly.FitReached {
		t.Fatalf("Outcome = %v, LimitedBy = %v, want reached", fit.Outcome, fit.LimitedBy)
	}
	assertNear(t, "insertion", fit.Placement.Settings.PostInsertMm, 190.553573, 1e-6)
	assertNear(t, "rail offset", fit.Placement.Settings.RailOffsetMm, 12.450978, 1e-6)
}

func TestApplyFittingRedshiftForwardLimit(t *testing.T) {
	setup := fenrirFittingSetup()
	setup.Seatpost = testSeatpostSetup{Spec: redshiftPostSpec(), InsertionMm: 150}
	target := dynPt(-150, 758.1)
	fit := mustFit(t, setup, target)
	assertNear(t, "rail offset", fit.Placement.Settings.RailOffsetMm, -15, 1e-9)
	assertNear(t, "insertion", fit.Placement.Settings.PostInsertMm, 100, 1e-9)
	want := []bounds.InputField{bounds.InputSeatpostInsertion, bounds.InputSaddleRailOffset}
	if !reflect.DeepEqual(fit.LimitedBy, want) {
		t.Fatalf("LimitedBy = %v, want %v", fit.LimitedBy, want)
	}
	miss := fit.BrpMiss()
	assertNear(t, "miss.X", miss.X(), 9.702493, 1e-6)
	assertNear(t, "miss.Y", miss.Y(), 2.453759, 1e-6)
}

func TestCoupledHandGrip(t *testing.T) {
	at := func(x, y float64) pose.Point { return dynPt(x, y) }
	brpTarget, gripTarget := at(-219, 713.1), at(481, 726)

	t.Run("no HandGrip target", func(t *testing.T) {
		got, ok := assembly.FitTarget{BRP: &brpTarget}.CoupledHandGrip(at(-200, 700))
		if ok {
			t.Fatalf("ok = true, point %v; want false", got)
		}
	})
	t.Run("no BRP target leaves HandGrip unchanged", func(t *testing.T) {
		got, ok := assembly.FitTarget{HandGrip: &gripTarget}.CoupledHandGrip(at(-200, 700))
		if !ok || got != gripTarget {
			t.Fatalf("got %v, %v; want %v, true", got, ok, gripTarget)
		}
	})
	t.Run("saddle on target leaves HandGrip unchanged", func(t *testing.T) {
		got, ok := assembly.FitTarget{BRP: &brpTarget, HandGrip: &gripTarget}.CoupledHandGrip(brpTarget)
		if !ok {
			t.Fatal("ok = false")
		}
		assertNear(t, "x", got.X(), gripTarget.X(), 1e-12)
		assertNear(t, "y", got.Y(), gripTarget.Y(), 1e-12)
	})
	t.Run("displaced saddle carries HandGrip by the same displacement", func(t *testing.T) {
		dx, dy := -53.4, -12.25
		got, ok := assembly.FitTarget{BRP: &brpTarget, HandGrip: &gripTarget}.CoupledHandGrip(at(brpTarget.X()+dx, brpTarget.Y()+dy))
		if !ok {
			t.Fatal("ok = false")
		}
		assertNear(t, "x", got.X(), gripTarget.X()+dx, 1e-12)
		assertNear(t, "y", got.Y(), gripTarget.Y()+dy, 1e-12)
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
			if err != nil || fit.LimitedBy != nil {
				t.Fatalf("angles %+v, settings %+v: limited %v, err %v", angles, settings, fit.LimitedBy, err)
			}
			got := fit.Placement.Settings
			assertNear(t, "insertion", got.PostInsertMm, settings.insertion, 1e-9)
			assertNear(t, "rail offset", got.RailOffsetMm, settings.rail, 1e-9)
		}
	}
}
