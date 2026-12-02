package scoring_test

import (
	"cmp"
	"errors"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/scoring"
)

func fenrirStemOptions() []scoring.StemOption {
	return []scoring.StemOption{
		{LengthMm: 60, AngleDeg: 0, Score: 95.5},
		{LengthMm: 70, AngleDeg: -6, Score: 100.0},
		{LengthMm: 70, AngleDeg: 0, Score: 100.0},
		{LengthMm: 70, AngleDeg: 6, Score: 100.0},
		{LengthMm: 90, AngleDeg: -17, Score: 62.0},
		{LengthMm: 110, AngleDeg: -17, Score: 36.25},
		{LengthMm: 120, AngleDeg: -30, Score: 0.0},
		{LengthMm: 120, AngleDeg: -20, Score: 0.0},
		{LengthMm: 120, AngleDeg: -17, Score: 24.0},
		{LengthMm: 120, AngleDeg: -10, Score: 34.5},
	}
}

func fenrirPartOptions() testPartOptions {
	return testPartOptions{Stems: fenrirStemOptions(), SpacerStepMm: 5}
}

func sqlab311Flx12x15Handlebar() testHandlebarSetup {
	return testHandlebarSetup{
		StockWidthMm: 740, CurrentWidthMm: 740, BacksweepDeg: 12, UpsweepDeg: 4,
		StatedRiseMm: 15, RiseMode: parts.RiseModeStandardKnuckle, BendStartMm: 68.5,
		GripInsetMm: 70, BarRollDeg: 0,
	}
}

func twoBarOptions() testPartOptions {
	opts := fenrirPartOptions()
	opts.Handlebars = []testHandlebarSetup{persuader800DefaultHandlebar(), sqlab311Flx12x15Handlebar()}
	return opts
}

// fenrirForkOptions returns the configurations in fixture order: Lithic
// rigid; SID at 15, 20% sag; Fox 34 at 15, 20, 25% sag; all on the EC44 12 mm cup.
func fenrirForkOptions() []testForkOption {
	lithic := testForkSpec{StaticA2cMm: 495, Travel: parts.TravelRigid, RakeMm: 54, Steerer: parts.SteererTapered}
	sid := testForkSpec{StaticA2cMm: 506, Travel: parts.Travel100, RakeMm: 44, Steerer: parts.SteererTapered}
	fox34 := testForkSpec{StaticA2cMm: 530, Travel: parts.Travel120, RakeMm: 44, Steerer: parts.SteererTapered}
	cup := fenrirEc44Cup()
	return []testForkOption{
		{Fork: testForkSetup{Spec: lithic}, LowerCup: cup},
		{Fork: testForkSetup{Spec: sid, SagPct: 15}, LowerCup: cup},
		{Fork: testForkSetup{Spec: sid, SagPct: 20}, LowerCup: cup},
		{Fork: testForkSetup{Spec: fox34, SagPct: 15}, LowerCup: cup},
		{Fork: testForkSetup{Spec: fox34, SagPct: 20}, LowerCup: cup},
		{Fork: testForkSetup{Spec: fox34, SagPct: 25}, LowerCup: cup},
	}
}

func fenrirMultiForkOptions() testPartOptions {
	opts := fenrirPartOptions()
	opts.Forks = fenrirForkOptions()
	return opts
}

func mustFitBuildsWith(t *testing.T, setup testBikeSetup, target assembly.FitTarget, opts testPartOptions, limit int) scoring.BuildRanking {
	t.Helper()
	result, err := fitBuilds(setup, target, opts, testDefaultScoreWeights(), limit)
	if err != nil {
		t.Fatalf("FitBuilds: %v", err)
	}
	return result
}

func mustFitBuilds(t *testing.T, setup testBikeSetup, target assembly.FitTarget, limit int) scoring.BuildRanking {
	t.Helper()
	return mustFitBuildsWith(t, setup, target, fenrirPartOptions(), limit)
}

func legacyGripRadius(dx, dy float64) float64 {
	sin, cos := math.Sincos(math.Pi / 6)
	return math.Hypot((dx*cos-dy*sin)/10, (dx*sin+dy*cos)/20)
}

func TestFitOval(t *testing.T) {
	oval := scoring.DefaultGripOval()
	center := pose.NewPoint(bounds.DynamicWorld, 12, -30)
	assertNear(t, "center radius", oval.NormalizedRadius(center, center), 0, 1e-12)
	for _, tc := range []struct{ heading, distance, radius float64 }{{60, 20, 1}, {-30, 10, 1}, {-30, 30, 3}} {
		sin, cos := math.Sincos(tc.heading * math.Pi / 180)
		p := pose.NewPoint(bounds.DynamicWorld, center.X()+cos*tc.distance, center.Y()+sin*tc.distance)
		assertNear(t, "axis radius", oval.NormalizedRadius(center, p), tc.radius, 1e-12)
	}
	for _, d := range []pose.Point{pose.NewPoint(bounds.DynamicWorld, 23, -4), pose.NewPoint(bounds.DynamicWorld, -6, 47), pose.NewPoint(bounds.DynamicWorld, -32, -51)} {
		p := pose.NewPoint(bounds.DynamicWorld, center.X()+d.X(), center.Y()+d.Y())
		assertNear(t, "legacy radius", oval.NormalizedRadius(center, p), legacyGripRadius(d.X(), d.Y()), 1e-12)
	}
}

type stemConfig struct {
	angle           pose.Deg
	length, spacers float64
}

func stemConfigOf(s assembly.FittedSettings) stemConfig {
	return stemConfig{s.StemAngleDeg, s.StemLengthMm, s.SpacersMm}
}

func requireStemConfig(t *testing.T, c scoring.ScoredBuild, want stemConfig) {
	t.Helper()
	if got := stemConfigOf(c.Placement.Settings); got != want {
		t.Fatalf("stem = %+v, want %+v", got, want)
	}
}

type buildRank struct {
	tier  scoring.FitTier
	total float64
	stem  stemConfig
	r     float64
	bar   int // -1 skips the check
	fork  int // -1 skips the check
}

func rank(tier scoring.FitTier, total float64, angle pose.Deg, length, spacers, r float64) buildRank {
	return buildRank{tier: tier, total: total, stem: stemConfig{angle, length, spacers}, r: r, bar: -1, fork: -1}
}

func (r buildRank) onBar(i int) buildRank  { r.bar = i; return r }
func (r buildRank) onFork(i int) buildRank { r.fork = i; return r }

func requireRanks(t *testing.T, fit scoring.BuildRanking, want ...buildRank) {
	t.Helper()
	if len(fit.Builds) < len(want) {
		t.Fatalf("returned %d candidates, want at least %d", len(fit.Builds), len(want))
	}
	for i, w := range want {
		c := fit.Builds[i]
		if c.Score.Tier != w.tier {
			t.Errorf("rank %d tier = %v, want %v", i+1, c.Score.Tier, w.tier)
		}
		assertNear(t, "total", c.Score.Total, w.total, 1e-5)
		requireStemConfig(t, c, w.stem)
		assertNear(t, "grip radius", c.Score.GripR, w.r, 1e-5)
		if w.bar >= 0 && (!c.HasHandlebarOption || c.HandlebarIndex != w.bar) {
			t.Errorf("rank %d bar = %d, want %d", i+1, c.HandlebarIndex, w.bar)
		}
		if w.fork >= 0 && (!c.HasForkOption || c.ForkIndex != w.fork) {
			t.Errorf("rank %d fork = %d, want %d", i+1, c.ForkIndex, w.fork)
		}
	}
}

func TestFitBuildsFreeBuild(t *testing.T) {
	known := fenrirFittingSetup()
	known.Stem.AngleDeg, known.Stem.LengthMm, known.Stem.SpacersMm = 0, 70, 10

	sid := known
	sid.Fork = sidFork(20)
	p := gripPlacement(t, sid)
	grip, brp := p.Handlebar.HandGrip.Origin(), p.Saddle.BRP.Origin()
	sidBase := sid
	sidBase.Stem.AngleDeg, sidBase.Stem.LengthMm, sidBase.Stem.SpacersMm = 0, 60, 0
	fit := mustFitBuilds(t, sidBase, assembly.FitTarget{HandGrip: &grip, BRP: &brp}, 5)
	if fit.Evaluated != 70 || len(fit.Builds) != 5 {
		t.Fatalf("evaluated %d, returned %d; want 70 and 5", fit.Evaluated, len(fit.Builds))
	}
	requireRanks(t, fit, rank(scoring.FitsAll, 100, 0, 70, 10, 0))

	lithicGrip := gripOf(t, known)
	fit = mustFitBuilds(t, fenrirFittingSetup(), assembly.FitTarget{HandGrip: &lithicGrip}, 5)
	if fit.Evaluated != 70 {
		t.Fatalf("evaluated %d, want 70", fit.Evaluated)
	}
	requireRanks(t, fit, rank(scoring.FitsGrip, 99.030822, 0, 70, 10, 0))
	if fit.Builds[0].Score.GripR >= 1e-9 {
		t.Errorf("best R = %v", fit.Builds[0].Score.GripR)
	}
	for _, a := range fit.Builds[0].Score.Attributes {
		saddle := slices.Contains([]scoring.AttributeName{scoring.AttrSaddleBrpY, scoring.AttrSaddleBrpX, scoring.AttrSaddleRailOffset}, a.Attribute)
		if a.Active == saddle {
			t.Errorf("%s Active = %v without BRP", a.Attribute, a.Active)
		}
	}
}

func TestFitBuildsReferenceBuilds(t *testing.T) {
	base := fenrirFittingSetup()
	grip := gripOf(t, base)
	fit := mustFitBuilds(t, base, assembly.FitTarget{HandGrip: &grip}, 5)
	if fit.Evaluated != 70 {
		t.Fatalf("evaluated %d, want 70", fit.Evaluated)
	}
	requireRanks(t, fit,
		rank(scoring.FitsGrip, 97.618489, 0, 60, 15, 0.095778),
		rank(scoring.FitsGrip, 97.234815, 6, 70, 10, 0.598669),
		rank(scoring.FitsGrip, 97.184331, 0, 70, 20, 0.615497),
		rank(scoring.FitsGrip, 97.051102, 6, 70, 15, 0.659907),
	)

	fit = mustFitBuilds(t, base, assembly.FitTarget{HandGrip: &fitReportGrip}, 5)
	requireRanks(t, fit,
		rank(scoring.FitsNeither, 50.382770, -30, 120, 0, 1.764743),
		rank(scoring.FitsNeither, 47.459747, -30, 120, 5, 1.873003),
		rank(scoring.FitsNeither, 46.109664, -20, 120, 0, 1.923006),
	)
	assertNear(t, "fit report miss", fit.Builds[0].GripMiss().Norm(), 31.956, 1e-3)
}

func TestFitBuildsForwardAndRankOrder(t *testing.T) {
	base := fenrirFittingSetup()
	fit := mustFitBuilds(t, base, assembly.FitTarget{HandGrip: &fitReportGrip}, 70)
	if fit.Evaluated != 70 || len(fit.Builds) != 70 {
		t.Fatalf("evaluated %d, returned %d; want 70 each", fit.Evaluated, len(fit.Builds))
	}
	wantOrder := []scoring.AttributeName{
		scoring.AttrHandGrip, scoring.AttrSaddleBrpY, scoring.AttrSaddleBrpX, scoring.AttrStem,
		scoring.AttrHandlebarSweep, scoring.AttrSpacers, scoring.AttrSaddleRailOffset,
		scoring.AttrRcWbRatio, scoring.AttrLeveledBbDrop, scoring.AttrTrail,
	}
	for i, c := range fit.Builds {
		cand := base
		cand.Stem.AngleDeg = c.Placement.Settings.StemAngleDeg
		cand.Stem.LengthMm = c.Placement.Settings.StemLengthMm
		cand.Stem.SpacersMm = c.Placement.Settings.SpacersMm
		p, err := placeBike(cand)
		if err != nil || !reflect.DeepEqual(c.Placement, p) {
			t.Fatalf("rank %d placement differs from PlaceBike: %v", i+1, err)
		}
		got := c.Placement.Settings
		if got.ForkA2cMm != base.Fork.Spec.StaticA2cMm || got.LowerCupMm != base.LowerCup.StackMm ||
			got.SagPct != base.Fork.SagPct || got.WheelRadiusMm != base.Wheels.RadiusMm ||
			got.PostInsertMm != base.Seatpost.InsertionMm || got.RailOffsetMm != base.Saddle.RailOffsetMm ||
			got.RailPitchDeg != base.Saddle.RailPitchDeg || got.BarRollDeg != base.Handlebar.BarRollDeg {
			t.Errorf("rank %d changed fixed inputs", i+1)
		}
		if len(c.Score.Attributes) != 10 {
			t.Fatalf("rank %d has %d attributes", i+1, len(c.Score.Attributes))
		}
		for j, a := range c.Score.Attributes {
			if a.Attribute != wantOrder[j] {
				t.Errorf("rank %d attribute %d = %s, want %s", i+1, j, a.Attribute, wantOrder[j])
			}
			if saddle := j == 1 || j == 2 || j == 6; a.Active == saddle {
				t.Errorf("rank %d %s Active = %v", i+1, a.Attribute, a.Active)
			}
		}
		if i > 0 && scoring.CompareScoredBuilds(fit.Builds[i-1], c) > 0 {
			t.Errorf("rank %d sorts before rank %d", i+1, i)
		}
	}
}

// interp is piecewise-linear interpolation through (xs, ys), clamped at the ends.
func interp(x float64, xs, ys []float64) float64 {
	if x <= xs[0] {
		return ys[0]
	}
	for i := 1; i < len(xs); i++ {
		if x <= xs[i] {
			return ys[i-1] + (ys[i]-ys[i-1])*(x-xs[i-1])/(xs[i]-xs[i-1])
		}
	}
	return ys[len(ys)-1]
}

func TestFitBuildsIndependentOracle(t *testing.T) {
	base := fenrirFittingSetup()
	for _, grip := range []pose.Point{fitReportGrip, gripOf(t, base)} {
		type built struct {
			stem     stemConfig
			total, r float64
			passGrip bool
		}
		var oracle []built
		for _, stem := range fenrirStemOptions() {
			for spacers := 0.0; spacers <= 30; spacers += 5 {
				setup := base
				setup.Stem.AngleDeg, setup.Stem.LengthMm, setup.Stem.SpacersMm = stem.AngleDeg, stem.LengthMm, spacers
				p := gripPlacement(t, setup)
				g := p.Handlebar.HandGrip.Origin()
				r := legacyGripRadius(g.X()-grip.X(), g.Y()-grip.Y())
				gripScore := interp(r, []float64{0, 1, 2}, []float64{100, 90, 0})
				sweep := interp(float64(setup.Handlebar.BacksweepDeg), []float64{10, 16, 20, 26}, []float64{0, 100, 100, 0})
				spacerScore := interp(spacers, []float64{20, 30}, []float64{100, 0})
				rcwb := interp(p.Frameset.RcWbRatioPct(), []float64{34, 37, 39, 42}, []float64{0, 100, 100, 0})
				bb := interp(p.Frameset.LeveledBbDropMm(), []float64{45, 65, 75, 95}, []float64{0, 100, 100, 0})
				trail := interp(p.Frameset.TrailMm(), []float64{78, 98, 106, 126}, []float64{0, 100, 100, 0})
				total := (6*gripScore + 5*stem.Score + 3*sweep + 2*spacerScore + 2*rcwb + bb + trail) / 20
				oracle = append(oracle, built{stemConfig{stem.AngleDeg, stem.LengthMm, spacers}, total, r, r <= 1})
			}
		}
		slices.SortStableFunc(oracle, func(a, b built) int {
			if a.passGrip != b.passGrip {
				if a.passGrip {
					return -1
				}
				return 1
			}
			if !a.passGrip {
				if o := cmp.Compare(a.r, b.r); o != 0 {
					return o
				}
			}
			return cmp.Compare(b.total, a.total)
		})
		fit := mustFitBuilds(t, base, assembly.FitTarget{HandGrip: &grip}, 5)
		requireStemConfig(t, fit.Builds[0], oracle[0].stem)
		for i, c := range fit.Builds {
			assertNear(t, "oracle total", c.Score.Total, oracle[i].total, 1e-9)
		}
	}
}

func TestFitBuildsKeepsSubmittedBarByDefault(t *testing.T) {
	setup := fenrirFittingSetup()
	wantLat := gripPlacement(t, setup).Handlebar.HandLateralMm
	fit := mustFitBuilds(t, setup, assembly.FitTarget{HandGrip: &fitReportGrip}, 70)
	for i, c := range fit.Builds {
		if c.HasHandlebarOption || c.Placement.Handlebar.HandLateralMm != wantLat || c.Placement.Settings.BarRollDeg != setup.Handlebar.BarRollDeg {
			t.Errorf("rank %d did not keep the submitted handlebar", i+1)
		}
	}
}

func TestFitBuildsChoosesAmongHandlebars(t *testing.T) {
	setup := fenrirFittingSetup()
	target := assembly.FitTarget{HandGrip: &fitReportGrip}
	opts := twoBarOptions()
	full := mustFitBuildsWith(t, setup, target, opts, 140)
	if full.Evaluated != 140 || len(full.Builds) != 140 {
		t.Fatalf("evaluated %d, returned %d, want 140 each", full.Evaluated, len(full.Builds))
	}
	var wantBarReach [2]float64
	for i, bs := range opts.Handlebars {
		s := setup
		s.Handlebar = bs
		p := gripPlacement(t, s)
		wantBarReach[i] = p.Handlebar.BarCenter.Origin().DistanceTo(p.Handlebar.HandGrip.Origin())
	}
	var counts [2]int
	for i, c := range full.Builds {
		index := c.HandlebarIndex
		if !c.HasHandlebarOption || index < 0 || index >= len(opts.Handlebars) {
			t.Fatalf("rank %d handlebar index = %d, want 0 or 1", i+1, index)
		}
		counts[index]++
		gotBarReach := c.Placement.Handlebar.BarCenter.Origin().DistanceTo(c.Placement.Handlebar.HandGrip.Origin())
		if math.Abs(gotBarReach-wantBarReach[index]) > 1e-9 {
			t.Errorf("rank %d did not install handlebar option %d", i+1, index)
		}
	}
	if counts != [2]int{70, 70} {
		t.Errorf("candidate count by handlebar = %v, want [70 70]", counts)
	}
	requireRanks(t, full,
		rank(scoring.FitsGrip, 71.046571, -10, 120, 0, 0.536417).onBar(1),
		rank(scoring.FitsGrip, 70.674623, -17, 110, 0, 0.806233).onBar(1),
		rank(scoring.FitsGrip, 70.183563, -17, 110, 5, 0.969920).onBar(1),
		rank(scoring.FitsGrip, 69.775448, -10, 120, 5, 0.960125).onBar(1),
		rank(scoring.FitsGrip, 69.270602, -17, 120, 5, 0.253407).onBar(1),
	)

	setup.Handlebar = sqlab311Flx12x15Handlebar()
	single := mustFitBuilds(t, setup, target, 1)
	best := slices.IndexFunc(full.Builds, func(c scoring.ScoredBuild) bool { return c.HandlebarIndex == 1 })
	requireStemConfig(t, single.Builds[0], stemConfigOf(full.Builds[best].Placement.Settings))
	assertNear(t, "single-bar score", single.Builds[0].Score.Total, full.Builds[best].Score.Total, 1e-12)
}

func TestFitBuildsScoresBarSweep(t *testing.T) {
	fit := mustFitBuildsWith(t, fenrirFittingSetup(), assembly.FitTarget{HandGrip: &fitReportGrip}, twoBarOptions(), 140)
	if fit.Evaluated != 140 {
		t.Fatalf("evaluated %d, want 140", fit.Evaluated)
	}
	want := [...]float64{100, 33.333333}
	for _, c := range fit.Builds {
		a := c.Score.Attributes[4]
		if a.Attribute != scoring.AttrHandlebarSweep {
			t.Fatalf("attribute 4 = %s", a.Attribute)
		}
		assertNear(t, "sweep score", a.Score, want[c.HandlebarIndex], 1e-5)
	}
}

func TestFitBuildsInstallsEveryBarAtSubmittedRoll(t *testing.T) {
	setup := fenrirFittingSetup()
	setup.Handlebar.BarRollDeg = 5
	fit := mustFitBuildsWith(t, setup, assembly.FitTarget{HandGrip: &fitReportGrip}, twoBarOptions(), 140)
	if fit.Evaluated != 140 {
		t.Fatalf("evaluated %d, want 140", fit.Evaluated)
	}
	for i, c := range fit.Builds {
		if roll := c.Placement.Settings.BarRollDeg; roll != 5 {
			t.Errorf("rank %d bar roll = %v, want 5", i+1, roll)
		}
	}
	requireRanks(t, fit,
		rank(scoring.FitsGrip, 71.373022, -17, 110, 0, 0.573433).onBar(1),
		rank(scoring.FitsGrip, 70.774568, -10, 120, 0, 0.627085).onBar(1),
		rank(scoring.FitsGrip, 70.650791, -17, 110, 5, 0.814177).onBar(1),
		rank(scoring.FitsGrip, 69.865805, -17, 120, 5, 0.055006).onBar(1),
		rank(scoring.FitsGrip, 68.910816, -17, 120, 10, 0.373335).onBar(1),
	)
}

func TestFitBuildsCarriesSaddleAcrossBars(t *testing.T) {
	setup := fenrirFittingSetup()
	target := assembly.FitTarget{BRP: &fitReportBRP, HandGrip: &fitReportGrip}
	fit := mustFitBuildsWith(t, setup, target, twoBarOptions(), 140)
	saddle, err := applyFitting(setup, assembly.FitTarget{BRP: &fitReportBRP})
	if err != nil {
		t.Fatal(err)
	}
	want := saddle.Placement.Settings
	for i, c := range fit.Builds {
		got := c.Placement.Settings
		if got.PostInsertMm != want.PostInsertMm || got.RailOffsetMm != want.RailOffsetMm {
			t.Errorf("rank %d did not carry the saddle fitting", i+1)
		}
	}
}

func TestFitBuildsKeepsSubmittedForkByDefault(t *testing.T) {
	setup := fenrirFittingSetup()
	fit := mustFitBuilds(t, setup, assembly.FitTarget{HandGrip: &fitReportGrip}, 70)
	for i, c := range fit.Builds {
		got := c.Placement.Settings
		if c.HasForkOption || got.ForkA2cMm != setup.Fork.Spec.StaticA2cMm || got.LowerCupMm != setup.LowerCup.StackMm ||
			got.SagPct != setup.Fork.SagPct || c.Placement.Frameset.ForkRakeMm != setup.Fork.Spec.RakeMm {
			t.Errorf("rank %d did not keep the submitted fork and lower cup", i+1)
		}
		if _, ok := c.BrpMiss(); ok {
			t.Errorf("rank %d reported a BRP miss without a target", i+1)
		}
		if c.Score.HasBrp {
			t.Errorf("rank %d scored a BRP without a target", i+1)
		}
	}
}

func TestFitBuildsChoosesAmongForks(t *testing.T) {
	setup := fenrirFittingSetup()
	opts := fenrirMultiForkOptions()
	full := mustFitBuildsWith(t, setup, assembly.FitTarget{HandGrip: &fitReportGrip}, opts, 420)
	if full.Evaluated != 420 || len(full.Builds) != 420 {
		t.Fatalf("evaluated %d, returned %d, want 420 each", full.Evaluated, len(full.Builds))
	}
	var counts [6]int
	for i, c := range full.Builds {
		index := c.ForkIndex
		if !c.HasForkOption || index < 0 || index >= len(opts.Forks) {
			t.Fatalf("rank %d has invalid fork option index %d", i+1, index)
		}
		counts[index]++
		wantFork := opts.Forks[index]
		got := c.Placement.Settings
		if got.ForkA2cMm != wantFork.Fork.Spec.StaticA2cMm || got.LowerCupMm != wantFork.LowerCup.StackMm ||
			got.SagPct != wantFork.Fork.SagPct || c.Placement.Frameset.ForkRakeMm != wantFork.Fork.Spec.RakeMm {
			t.Errorf("rank %d did not install fork configuration %d", i+1, index)
		}
	}
	if counts != [6]int{70, 70, 70, 70, 70, 70} {
		t.Errorf("candidate count by fork = %v, want 70 each", counts)
	}
	requireRanks(t, full,
		rank(scoring.FitsNeither, 55.356358, -20, 120, 0, 1.616431).onFork(2),
		rank(scoring.FitsNeither, 54.364865, -30, 120, 0, 1.653153).onFork(2),
		rank(scoring.FitsNeither, 53.387359, -30, 120, 5, 1.689357).onFork(2),
		rank(scoring.FitsNeither, 50.382770, -30, 120, 0, 1.764743).onFork(0),
		rank(scoring.FitsNeither, 51.275796, -30, 120, 0, 1.767563).onFork(1),
	)
}

func TestFitBuildsRefitsSaddlePerFork(t *testing.T) {
	setup := fenrirFittingSetup()
	target := assembly.FitTarget{BRP: &fitReportBRP, HandGrip: &fitReportGrip}
	opts := fenrirMultiForkOptions()
	full := mustFitBuildsWith(t, setup, target, opts, 420)
	if full.Evaluated != 420 || len(full.Builds) != 420 {
		t.Fatalf("evaluated %d, returned %d, want 420 each", full.Evaluated, len(full.Builds))
	}
	var saddles [6]assembly.FittedSettings
	for i, fork := range opts.Forks {
		base := setup
		base.Fork, base.LowerCup = fork.Fork, fork.LowerCup
		saddles[i] = mustFit(t, base, fitReportBRP).Placement.Settings
	}
	wantMiss := [...]float64{53.368222, 53.311080, 56.197798, 41.221376, 44.669901, 48.122963}
	wantInsertion := [...]float64{197.387571, 197.372502, 198.128305, 194.085981, 195.043299, 195.986030}
	for i, c := range full.Builds {
		index := c.ForkIndex
		got, want := c.Placement.Settings, saddles[index]
		if got.PostInsertMm != want.PostInsertMm || got.RailOffsetMm != want.RailOffsetMm {
			t.Errorf("rank %d did not carry the saddle fitting for fork %d", i+1, index)
		}
		miss, ok := c.BrpMiss()
		if !ok || !c.Score.HasBrp {
			t.Fatalf("rank %d has no BRP miss for its target", i+1)
		}
		assertNear(t, "BRP miss", miss.Norm(), wantMiss[index], 1e-6)
		assertNear(t, "scored miss", math.Hypot(c.Score.BrpMissXMm, c.Score.BrpMissYMm), wantMiss[index], 1e-6)
		assertNear(t, "fitted insertion", got.PostInsertMm, wantInsertion[index], 1e-6)
		assertNear(t, "fitted rail offset", got.RailOffsetMm, 15, 1e-9)
	}
	requireRanks(t, full,
		// Every fork's saddle stops at the rail limit well forward of the BRP
		// target, so its HandGrip target moves forward with it by that miss
		// (X by 53.4 to 56.2 mm). The moved target is beyond the longest stem,
		// so every build's grip R is far outside the oval and sits at the
		// maximum 120 mm / -30 degree reach.
		rank(scoring.FitsNeither, 46.875000, -30, 120, 0, 6.164698).onFork(2),
		rank(scoring.FitsNeither, 46.269264, -30, 120, 0, 6.193299).onFork(0),
		rank(scoring.FitsNeither, 46.875000, -30, 120, 0, 6.193902).onFork(1),
		rank(scoring.FitsNeither, 46.501562, -30, 120, 0, 6.252492).onFork(5),
		rank(scoring.FitsNeither, 45.856276, -30, 120, 0, 6.295577).onFork(4),
	)
	miss, _ := full.Builds[0].BrpMiss()
	assertNear(t, "rank 1 miss", miss.Norm(), 56.197798, 1e-6)
}

func TestFitBuildsScoresBrpMissForSubmittedFork(t *testing.T) {
	target := assembly.FitTarget{BRP: &fitReportBRP, HandGrip: &fitReportGrip}
	fit := mustFitBuilds(t, fenrirFittingSetup(), target, 5)
	if fit.Evaluated != 70 {
		t.Fatalf("evaluated %d, want 70", fit.Evaluated)
	}
	// The saddle stops 53.4 mm forward of its BRP target, which carries the
	// HandGrip target forward 53.4 mm with it: grip R grows from 1.76 to 6.19.
	requireRanks(t, fit, rank(scoring.FitsNeither, 46.269264, -30, 120, 0, 6.193299))
	best := fit.Builds[0]
	for name, want := range map[scoring.AttributeName]float64{
		scoring.AttrSaddleBrpY: 100, scoring.AttrSaddleBrpX: 0, scoring.AttrSaddleRailOffset: 0,
	} {
		assertNear(t, string(name), attrScore(t, best.Score, name).Score, want, 1e-5)
	}
}

func TestFitBuildsFourTiersAndBasisFork(t *testing.T) {
	setback := fenrirFittingSetup()
	setback.Seatpost.Spec = genericPostSpec(25)
	brp := pose.NewPoint(bounds.DynamicWorld, -189, 713.1)
	target := assembly.FitTarget{BRP: &brp, HandGrip: &fitReportGrip}

	fit := mustFitBuilds(t, setback, target, 5)
	if fit.Evaluated != 70 {
		t.Fatalf("evaluated %d, want 70", fit.Evaluated)
	}
	requireRanks(t, fit, rank(scoring.FitsBRP, 64.332370, -30, 120, 0, 1.764743))
	assertNear(t, "rail offset score", attrScore(t, fit.Builds[0].Score, scoring.AttrSaddleRailOffset).Score, 25.490222, 1e-5)

	two := mustFitBuildsWith(t, setback, target, twoBarOptions(), 5)
	if two.Evaluated != 140 {
		t.Fatalf("evaluated %d, want 140", two.Evaluated)
	}
	requireRanks(t, two, rank(scoring.FitsAll, 77.247246, -10, 120, 0, 0.536417).onBar(1))

	basis := mustFitBuilds(t, basisSetup(), assembly.FitTarget{HandGrip: &fitReportGrip}, 5)
	requireRanks(t, basis, rank(scoring.FitsNeither, 64.444792, -20, 120, 0, 1.207581))
	assertNear(t, "basis trail", attrScore(t, basis.Builds[0].Score, scoring.AttrTrail).Score, 60.989388, 1e-5)
}

func TestCompareScoredBuildsTieBreaks(t *testing.T) {
	score := scoring.BuildScore{Tier: scoring.FitsGrip, Total: 90, GripR: 0.5}
	mk := func(spacers, length float64, angle pose.Deg, bar, fork int) scoring.ScoredBuild {
		var c scoring.ScoredBuild
		c.Score = score
		c.Placement.Settings = assembly.FittedSettings{SpacersMm: spacers, StemLengthMm: length, StemAngleDeg: angle}
		c.HandlebarIndex, c.ForkIndex = bar, fork
		return c
	}
	base := mk(10, 70, 6, 1, 1)
	for _, tc := range []struct {
		name   string
		better scoring.ScoredBuild
		worse  scoring.ScoredBuild
	}{
		{"fewer spacers", mk(5, 120, 17, 5, 5), base},
		{"shorter stem", mk(10, 60, 17, 5, 5), base},
		{"smaller |angle|", mk(10, 70, 0, 5, 5), base},
		{"+angle over -angle", base, mk(10, 70, -6, 0, 0)},
		{"handlebar order", mk(10, 70, 6, 0, 5), base},
		{"fork order", mk(10, 70, 6, 1, 0), base},
	} {
		if got := scoring.CompareScoredBuilds(tc.better, tc.worse); got >= 0 {
			t.Errorf("%s: Compare(better, worse) = %d", tc.name, got)
		}
		if got := scoring.CompareScoredBuilds(tc.worse, tc.better); got <= 0 {
			t.Errorf("%s: Compare(worse, better) = %d", tc.name, got)
		}
	}
	if got := scoring.CompareScoredBuilds(base, base); got != 0 {
		t.Errorf("Compare(x, x) = %d", got)
	}
	better := base
	better.Score.Tier = scoring.FitsAll
	if scoring.CompareScoredBuilds(better, mk(0, 40, 0, 0, 0)) >= 0 {
		t.Error("fit rank must dominate cockpit tie-breaks")
	}

	setup := fenrirFittingSetup()
	forward := mustFitBuildsWith(t, setup, assembly.FitTarget{HandGrip: &fitReportGrip}, twoBarOptions(), 140)
	reversedOptions := twoBarOptions()
	slices.Reverse(reversedOptions.Stems)
	reversed := mustFitBuildsWith(t, setup, assembly.FitTarget{HandGrip: &fitReportGrip}, reversedOptions, 140)
	for i := range forward.Builds {
		a, b := forward.Builds[i], reversed.Builds[i]
		if stemConfigOf(a.Placement.Settings) != stemConfigOf(b.Placement.Settings) || a.HandlebarIndex != b.HandlebarIndex {
			t.Fatalf("rank %d differs after reversing stems", i+1)
		}
	}
}

func TestFitBuildsZeroSpacers(t *testing.T) {
	base := fenrirFittingSetup()
	base.Stem.SpacersMm, base.Stem.MaxSpacersMm = 0, 0
	fit := mustFitBuilds(t, base, assembly.FitTarget{HandGrip: &fitReportGrip}, 350)
	if fit.Evaluated != 10 || len(fit.Builds) != 10 {
		t.Fatalf("evaluated %d, returned %d; want 10 each", fit.Evaluated, len(fit.Builds))
	}
	for _, c := range fit.Builds {
		if c.Placement.Settings.SpacersMm != 0 {
			t.Errorf("spacers = %v, want zero", c.Placement.Settings.SpacersMm)
		}
	}
}

func TestFitBuildsStepsAtHardwareLimits(t *testing.T) {
	setup := fenrirFittingSetup()
	setup.Stem.MaxSpacersMm = 30 - 5e-10
	fit := mustFitBuilds(t, setup, assembly.FitTarget{HandGrip: &fitReportGrip}, 71)
	if fit.Evaluated != 70 || len(fit.Builds) != 70 {
		t.Fatalf("evaluated %d, returned %d; want 70 each", fit.Evaluated, len(fit.Builds))
	}
	for _, c := range fit.Builds {
		if c.Placement.Settings.SpacersMm > setup.Stem.MaxSpacersMm {
			t.Errorf("candidate exceeded the spacer limit: %+v", c.Placement.Settings)
		}
	}
	if !slices.ContainsFunc(fit.Builds, func(c scoring.ScoredBuild) bool {
		return c.Placement.Settings.SpacersMm == setup.Stem.MaxSpacersMm
	}) {
		t.Error("no candidate landed exactly on the spacer limit")
	}
}

func TestFitBuildsIgnoresContinuousStemLengthRange(t *testing.T) {
	setup := fenrirFittingSetup()
	setup.Stem.MinLengthMm = 0
	fit := mustFitBuilds(t, setup, assembly.FitTarget{HandGrip: &fitReportGrip}, 5)
	if fit.Evaluated != 70 {
		t.Fatalf("evaluated %d, want 70", fit.Evaluated)
	}
}

func TestFitBuildsErrors(t *testing.T) {
	nan := pose.NewPoint(bounds.DynamicWorld, math.NaN(), 0)
	w := testDefaultScoreWeights()
	for _, tc := range []struct {
		name    string
		target  assembly.FitTarget
		limit   int
		weights scoring.ScoreWeights
		field   bounds.InputField
	}{
		{"missing grip", assembly.FitTarget{}, 5, w, ""},
		{"invalid grip", assembly.FitTarget{HandGrip: &nan}, 5, w, bounds.InputFitTargetGrip},
		{"invalid BRP", assembly.FitTarget{HandGrip: &fitReportGrip, BRP: &nan}, 5, w, bounds.InputFitTargetBRP},
		{"zero limit", assembly.FitTarget{HandGrip: &fitReportGrip}, 0, w, ""},
		{"invalid weights", assembly.FitTarget{HandGrip: &fitReportGrip}, 5, scoring.ScoreWeights{Stem: -1}, ""},
		{"saddle-only weights", assembly.FitTarget{HandGrip: &fitReportGrip}, 5, scoring.ScoreWeights{SaddleBrpY: 1}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fitBuilds(fenrirFittingSetup(), tc.target, fenrirPartOptions(), tc.weights, tc.limit)
			if err == nil {
				t.Fatal("expected build fitting error")
			}
			if tc.field != "" {
				var input *bounds.InputError
				if !errors.As(err, &input) || input.Field != tc.field {
					t.Errorf("error = %v, want InputError for %q", err, tc.field)
				}
			}
		})
	}

	target := assembly.FitTarget{HandGrip: &fitReportGrip}
	for _, maxSpacers := range []float64{-1, math.Inf(1)} {
		base := fenrirFittingSetup()
		base.Stem.MaxSpacersMm = maxSpacers
		_, want := placeBike(base)
		if _, err := fitBuilds(base, target, fenrirPartOptions(), w, 5); err == nil || want == nil || err.Error() != want.Error() {
			t.Errorf("invalid base error = %v, want %v", err, want)
		}
	}
}

func TestPartOptionsValidation(t *testing.T) {
	for _, step := range []float64{0, -5, math.NaN(), math.Inf(1)} {
		opts := fenrirPartOptions()
		opts.SpacerStepMm = step
		if opts.Validate() == nil {
			t.Errorf("accepted spacer step %v", step)
		}
	}
	opts := fenrirPartOptions()
	opts.Stems = nil
	if opts.Validate() == nil {
		t.Error("accepted empty stems")
	}
	opts = fenrirPartOptions()
	opts.Stems = append(opts.Stems, scoring.StemOption{LengthMm: 70, AngleDeg: 0, Score: 50})
	if err := opts.Validate(); err == nil || !strings.Contains(err.Error(), "duplicates") {
		t.Errorf("expected duplicate stem error, got %v", err)
	}
	opts = fenrirPartOptions()
	opts.Stems[0].Score = 101
	if opts.Validate() == nil {
		t.Error("accepted invalid stem")
	}
	if err := twoBarOptions().Validate(); err != nil {
		t.Errorf("valid handlebars: %v", err)
	}
	opts = twoBarOptions()
	opts.Handlebars[0].BarRollDeg = 5
	if err := opts.Validate(); err == nil || !strings.Contains(err.Error(), "BarRollDeg") {
		t.Errorf("expected BarRollDeg error, got %v", err)
	}
	opts = twoBarOptions()
	opts.Handlebars[0].GripInsetMm = 0
	_, want := parts.NewHandlebar(parts.HandlebarDimensions{
		StockWidthMm: opts.Handlebars[0].StockWidthMm, CurrentWidthMm: opts.Handlebars[0].CurrentWidthMm,
		BacksweepDeg: opts.Handlebars[0].BacksweepDeg, UpsweepDeg: opts.Handlebars[0].UpsweepDeg,
		StatedRiseMm: opts.Handlebars[0].StatedRiseMm, RiseMode: opts.Handlebars[0].RiseMode,
		BendStartMm: opts.Handlebars[0].BendStartMm, GripInsetMm: opts.Handlebars[0].GripInsetMm,
	})
	if err := opts.Validate(); want == nil || err == nil || !strings.Contains(err.Error(), want.Error()) {
		t.Errorf("handlebar option grip inset error = %v, want %v", err, want)
	}
	opts = fenrirMultiForkOptions()
	if err := opts.Validate(); err != nil {
		t.Errorf("valid fork configurations: %v", err)
	}
	opts.Forks[1].Fork.SagPct = 150
	if err := opts.Validate(); err == nil || !strings.Contains(err.Error(), "fork option 1: fork sag") {
		t.Errorf("expected fork option sag error, got %v", err)
	}
	opts = fenrirMultiForkOptions()
	opts.Forks[0].LowerCup.StackMm = 0
	if err := opts.Validate(); err == nil || !strings.Contains(err.Error(), "fork option 0 lower cup") {
		t.Errorf("expected fork option lower cup error, got %v", err)
	}
}

func TestInsertionTravelDoesNotImproveFitScore(t *testing.T) {
	roomy := withCockpit(fenrirFittingSetup(), 70, 0, 10)
	tight := roomy
	tight.Frame.MaxPostInsertionMm = 190
	placed := gripPlacement(t, roomy)
	grip, brp := placed.Handlebar.HandGrip.Origin(), placed.Saddle.BRP.Origin()
	target := assembly.FitTarget{HandGrip: &grip, BRP: &brp}

	direct := func(setup testBikeSetup) scoring.BuildScore {
		return mustScore(t, mustBuild(t, setup), target, 100)
	}
	if a, b := direct(roomy), direct(tight); !reflect.DeepEqual(a, b) || scoring.CompareFitRank(a, b) != 0 {
		t.Fatalf("different insertion limits changed the same build's score: %v and %v", a.Total, b.Total)
	}
	options := fenrirPartOptions()
	wide := mustFitBuildsWith(t, roomy, target, options, 5)
	narrow := mustFitBuildsWith(t, tight, target, options, 5)
	if len(wide.Builds) != 5 || len(narrow.Builds) != 5 {
		t.Fatalf("got %d roomy and %d tight builds, want 5 each", len(wide.Builds), len(narrow.Builds))
	}
	for i, ranked := range wide.Builds {
		other := narrow.Builds[i]
		wideMargin := ranked.Placement.Bounds.SeatpostInsertion.MarginMm()
		narrowMargin := other.Placement.Bounds.SeatpostInsertion.MarginMm()
		if wideMargin <= 30 || narrowMargin >= 30 {
			t.Fatalf("expected different insertion travel, got %.2f and %.2f mm", wideMargin, narrowMargin)
		}
		if ranked.Score.Tier != other.Score.Tier {
			t.Errorf("build %d tier differs", i+1)
		}
		requireStemConfig(t, other, stemConfigOf(ranked.Placement.Settings))
		assertNear(t, "ranked score", other.Score.Total, ranked.Score.Total, 1e-9)
		assertNear(t, "ranked grip radius", other.Score.GripR, ranked.Score.GripR, 1e-9)
		assertNear(t, "ranked BRP X miss", other.Score.BrpMissXMm, ranked.Score.BrpMissXMm, 1e-9)
		assertNear(t, "ranked BRP Y miss", other.Score.BrpMissYMm, ranked.Score.BrpMissYMm, 1e-9)
	}

	deeper := roomy
	deeper.Seatpost.InsertionMm = 225
	brp = gripPlacement(t, deeper).Saddle.BRP.Origin()
	reached := mustFitBuildsWith(t, roomy, target, options, 1).Builds[0]
	limited := mustFitBuildsWith(t, tight, target, options, 1).Builds[0]
	assertNear(t, "limited insertion", limited.Placement.Settings.PostInsertMm, tight.Frame.MaxPostInsertionMm, 1e-9)
	limitedBRP := limited.Placement.Saddle.BRP.Origin()
	assertNear(t, "signed horizontal miss", limited.Score.BrpMissXMm, target.BRP.X()-limitedBRP.X(), 1e-9)
	assertNear(t, "signed vertical miss", limited.Score.BrpMissYMm, target.BRP.Y()-limitedBRP.Y(), 1e-9)
	if limited.Score.BrpMissYMm >= 0 || limited.Score.Total >= reached.Score.Total {
		t.Errorf("insertion stop should lower the score through a negative BRP Y miss, got %+v", limited.Score)
	}
	exactY := attrScore(t, reached.Score, scoring.AttrSaddleBrpY).Score
	limitedY := attrScore(t, limited.Score, scoring.AttrSaddleBrpY).Score
	if exactY != 100 || limitedY >= exactY {
		t.Errorf("BRP Y scores = %.2f reached, %.2f limited", exactY, limitedY)
	}
}

// A BRP target far above the tallest saddle the post allows leaves the saddle
// held down by the insertion stop. The HandGrip target then moves with the
// saddle, and ScoreBuild applies the same move to the same build.
func TestFitBuildsMovesGripTargetWithInsertionLimitedSaddle(t *testing.T) {
	setup := fenrirFittingSetup()
	brp := pose.NewPoint(bounds.DynamicWorld, fitReportBRP.X(), 900)
	grip := fitReportGrip
	target := assembly.FitTarget{BRP: &brp, HandGrip: &grip}
	fit := mustFitBuilds(t, setup, target, 5)
	best := fit.Builds[0]

	brpMiss, ok := best.BrpMiss()
	if !ok || math.Abs(brpMiss.Y()) < 20 {
		t.Fatalf("BRP miss = %v, %v; want a large vertical miss from the insertion stop", brpMiss, ok)
	}
	placedBrp := best.Placement.Saddle.BRP.Origin()
	wantX := grip.X() + (placedBrp.X() - brp.X())
	wantY := grip.Y() + (placedBrp.Y() - brp.Y())
	assertNear(t, "Target.X", best.Target.X(), wantX, 1e-9)
	assertNear(t, "Target.Y", best.Target.Y(), wantY, 1e-9)

	placedGrip := best.Placement.Handlebar.HandGrip.Origin()
	assertNear(t, "GripR", best.Score.GripR, legacyGripRadius(placedGrip.X()-wantX, placedGrip.Y()-wantY), 1e-9)
	miss := best.GripMiss()
	assertNear(t, "GripMiss.X", miss.X(), wantX-placedGrip.X(), 1e-9)
	assertNear(t, "GripMiss.Y", miss.Y(), wantY-placedGrip.Y(), 1e-9)

	s := best.Placement.Settings
	built := setup
	built.Seatpost.InsertionMm, built.Saddle.RailOffsetMm = s.PostInsertMm, s.RailOffsetMm
	built = withCockpit(built, s.StemLengthMm, s.StemAngleDeg, s.SpacersMm)
	stemScore := 0.0
	for _, opt := range fenrirStemOptions() {
		if opt.LengthMm == s.StemLengthMm && opt.AngleDeg == s.StemAngleDeg {
			stemScore = opt.Score
		}
	}
	scored := mustScore(t, mustBuild(t, built), target, stemScore)
	assertNear(t, "ScoreBuild GripR", scored.GripR, best.Score.GripR, 1e-9)
	assertNear(t, "ScoreBuild total", scored.Total, best.Score.Total, 1e-9)
	if scored.Tier != best.Score.Tier {
		t.Errorf("ScoreBuild tier = %v, FitFrontBuilds tier = %v", scored.Tier, best.Score.Tier)
	}
}
