package scoring_test

import (
	"math"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/scoring"
)

// sign returns -1, 0 or +1 for a comparator result.
func sign(order int) int {
	switch {
	case order < 0:
		return -1
	case order > 0:
		return 1
	}
	return 0
}

// checkStrictWeakOrder checks that compare is a strict weak ordering on items:
// every item is equivalent to itself, swapping the arguments flips the sign,
// and both "ranks ahead of" and "is equivalent to" are transitive. Sorting
// and top-k pruning rely on all three.
func checkStrictWeakOrder[T any](t *testing.T, items []T, compare func(a, b T) int) {
	t.Helper()
	for i, a := range items {
		if got := compare(a, a); got != 0 {
			t.Fatalf("item %d: compare(x, x) = %d, want 0", i, got)
		}
		for j, b := range items {
			ab := sign(compare(a, b))
			if ba := sign(compare(b, a)); ab != -ba {
				t.Fatalf("items %d, %d: compare signs %d and %d are not opposite", i, j, ab, ba)
			}
			for k, c := range items {
				bc := sign(compare(b, c))
				if ab == bc && ab != 0 && sign(compare(a, c)) != ab {
					t.Fatalf("items %d, %d, %d: ordering is not transitive", i, j, k)
				}
				if ab == 0 && bc == 0 && compare(a, c) != 0 {
					t.Fatalf("items %d, %d, %d: equivalence is not transitive", i, j, k)
				}
			}
		}
	}
}

// fitRankGrid returns build scores across every tier, with and without a BRP
// target, where each tie-break field (total, grip radius, |BRP miss Y|,
// |BRP miss X|) takes repeated and distinct values, including misses of equal
// magnitude and opposite sign.
func fitRankGrid() []scoring.BuildScore {
	var out []scoring.BuildScore
	for _, tier := range []scoring.FitTier{scoring.FitsAll, scoring.FitsBRP, scoring.FitsGrip, scoring.FitsNeither} {
		for _, total := range []float64{80, 90} {
			for _, r := range []float64{0.5, 1.2} {
				out = append(out, scoring.BuildScore{Tier: tier, Total: total, GripR: r})
				for _, mx := range []float64{-3, 0, 3} {
					for _, my := range []float64{-1, 0.5, 1} {
						out = append(out, scoring.BuildScore{Tier: tier, Total: total, GripR: r, HasBrp: true, BrpMissXMm: mx, BrpMissYMm: my})
					}
				}
			}
		}
	}
	return out
}

func TestCompareFitRankIsStrictWeakOrder(t *testing.T) {
	checkStrictWeakOrder(t, fitRankGrid(), scoring.CompareFitRank)
}

// TestCompareScoredBuildsIsStrictWeakOrder checks the full build order and
// that its cockpit tie-breaks leave no two distinct cockpits equivalent, so
// a top-k list is a unique prefix of the sorted builds. Builds that differ
// only in remaining seatpost insertion are equivalent.
func TestCompareScoredBuildsIsStrictWeakOrder(t *testing.T) {
	scores := []scoring.BuildScore{
		{Tier: scoring.FitsAll, Total: 90, GripR: 0.5, HasBrp: true},
		{Tier: scoring.FitsAll, Total: 90, GripR: 0.5, HasBrp: true, BrpMissXMm: -1},
		{Tier: scoring.FitsGrip, Total: 95, GripR: 0.2},
	}
	type cockpit struct {
		spacers, length float64
		angle           pose.Deg
		fork            int
	}
	var builds []scoring.ScoredBuild
	var keys []cockpit
	for _, s := range scores {
		for _, spacers := range []float64{0, 5} {
			for _, length := range []float64{60, 70} {
				for _, angle := range []pose.Deg{-6, 0, 6} {
					for _, fork := range []int{0, 1} {
						var b scoring.ScoredBuild
						b.Score = s
						b.Placement.Settings = assembly.FittedSettings{SpacersMm: spacers, StemLengthMm: length, StemAngleDeg: angle}
						b.ForkIndex = fork
						builds = append(builds, b)
						keys = append(keys, cockpit{spacers, length, angle, fork})
					}
				}
			}
		}
	}
	checkStrictWeakOrder(t, builds, scoring.CompareScoredBuilds)
	for i, a := range builds {
		for j, b := range builds {
			if i != j && scoring.CompareScoredBuilds(a, b) == 0 {
				t.Fatalf("builds %d (%+v) and %d (%+v) are equivalent", i, keys[i], j, keys[j])
			}
		}
	}

	roomy := builds[0]
	tight := roomy
	roomy.Placement.Bounds.SeatpostInsertion = bounds.BoundStatus{Field: bounds.InputSeatpostInsertion, Value: 150, Min: 100, Max: 290}
	tight.Placement.Bounds.SeatpostInsertion = bounds.BoundStatus{Field: bounds.InputSeatpostInsertion, Value: 150, Min: 100, Max: 151}
	if scoring.CompareScoredBuilds(roomy, tight) != 0 || scoring.CompareScoredBuilds(tight, roomy) != 0 {
		t.Error("builds that differ only in remaining insertion are not equivalent")
	}
}

// seatedFenrir clamps the Fenrir fitting setup's saddle at its submitted
// insertion and rail offset and returns the seated frameset and handlebar.
func seatedFenrir(t *testing.T, setup testBikeSetup) (*assembly.SeatedFrameset, parts.Handlebar) {
	t.Helper()
	fs, post, saddle, _, bar, err := setupToParts(setup)
	if err != nil {
		t.Fatal(err)
	}
	rear, err := assembly.OpenRearCockpit(fs, post, saddle, setup.Saddle.RailPitchDeg)
	if err != nil {
		t.Fatal(err)
	}
	seated, err := rear.Clamp(setup.Seatpost.InsertionMm, setup.Saddle.RailOffsetMm)
	if err != nil {
		t.Fatal(err)
	}
	return seated, bar
}

// TestPruneScoreMatchesStoredScore holds FitFrontBuilds' pruning score to
// the score it stores, bit for bit. Any difference, even in the last bit of
// the total, could prune a build that ties or beats the kept ones.
func TestPruneScoreMatchesStoredScore(t *testing.T) {
	seated, _ := seatedFenrir(t, fenrirFittingSetup())
	placed := seated.DynamicSaddle().BRP.Origin()
	reached := placed
	farBRP := dynPt(placed.X()-17.3, placed.Y()+3.1)
	defaults := testDefaultScoreWeights()
	gripOnly := scoring.ScoreWeights{HandGrip: 1}
	uneven := scoring.ScoreWeights{HandGrip: 0.3, SaddleBrpY: 7.1, SaddleBrpX: 0.9, Stem: 2.2, Spacers: 0.7, SaddleRailOffset: 1.3, RcWbRatio: 0.1, LeveledBbDrop: 3.3, Trail: 0.01}
	for _, brp := range []*pose.Point{nil, &reached, &farBRP} {
		for _, w := range []scoring.ScoreWeights{defaults, gripOnly, uneven} {
			for _, gripR := range []float64{0, 0.37, 1, 1 + 5e-10, 1.4, 2, 3.5} {
				for _, stemScore := range []float64{0, 36.25, 95.5, 100} {
					for _, spacers := range []float64{0, 5, 20, 25, 30} {
						prune, full, err := scoring.PruneAndFullScores(seated, brp, w, gripR, stemScore, spacers)
						if err != nil {
							t.Fatal(err)
						}
						if prune.Tier != full.Tier || prune.Total != full.Total || prune.GripR != full.GripR ||
							prune.HasBrp != full.HasBrp || prune.BrpMissXMm != full.BrpMissXMm || prune.BrpMissYMm != full.BrpMissYMm {
							t.Fatalf("brp %v weights %+v R %v stem %v spacers %v: prune %+v, stored %+v", brp, w, gripR, stemScore, spacers, prune, full)
						}
					}
				}
			}
		}
	}
}

// TestScoreBuildGateBoundaries puts each gated miss on its gate, within the
// scorer's 1e-9 allowance beyond it, and 1e-6 beyond it. The targets move
// with the placed build so the other gate stays passed exactly.
func TestScoreBuildGateBoundaries(t *testing.T) {
	b := mustBuild(t, withCockpit(fenrirFittingSetup(), 70, 0, 10))
	brp := b.SeatedFrameset().DynamicSaddle().BRP.Origin()
	grip := b.DynamicHandlebar().HandGrip.Origin()
	w := testDefaultScoreWeights()
	score := func(target assembly.FitTarget) scoring.BuildScore {
		t.Helper()
		s, err := scoring.ScoreBuild(b, target, 100, w)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	// The BRP target sits miss away from the placed BRP; the entered grip
	// target moves by the same miss, so the coupled grip target is the
	// placed grip and R stays 0.
	for _, c := range []struct {
		name   string
		gateMm float64
		along  func(d float64) pose.Vector
	}{
		{"BRP Y", assembly.FitGateBrpYMm, func(d float64) pose.Vector { return dynVec(0, d) }},
		{"BRP X", assembly.FitGateBrpXMm, func(d float64) pose.Vector { return dynVec(d, 0) }},
	} {
		for _, side := range []float64{-1, 1} {
			for _, m := range []struct {
				overMm float64
				want   scoring.FitTier
			}{{0, scoring.FitsAll}, {5e-10, scoring.FitsAll}, {1e-6, scoring.FitsGrip}, {-1e-6, scoring.FitsAll}} {
				miss := c.along(side * (c.gateMm + m.overMm))
				target, entered := brp.Add(miss), grip.Add(miss)
				s := score(assembly.FitTarget{BRP: &target, HandGrip: &entered})
				if s.Tier != m.want || s.GripR > 1e-9 {
					t.Errorf("%s miss %+g mm beyond the gate on side %+g: tier %v R %v, want %v", c.name, m.overMm, side, s.Tier, s.GripR, m.want)
				}
			}
		}
	}

	// Without a BRP target the entered grip target is the oval's center.
	// The oval is 20 mm along a 60° world heading and 10 mm across it.
	for _, c := range []struct {
		name      string
		semiMm    float64
		headingRd float64
	}{
		{"major axis", 20, math.Pi / 3},
		{"minor axis", 10, -math.Pi / 6},
	} {
		for _, m := range []struct {
			over float64
			want scoring.FitTier
		}{{0, scoring.FitsGrip}, {5e-10, scoring.FitsGrip}, {1e-6, scoring.FitsNeither}, {-1e-6, scoring.FitsGrip}} {
			r := c.semiMm * (1 + m.over)
			target := grip.Add(dynVec(r*math.Cos(c.headingRd), r*math.Sin(c.headingRd)))
			s := score(assembly.FitTarget{HandGrip: &target})
			if s.Tier != m.want {
				t.Errorf("grip on the %s at R = 1%+g: tier %v (R %v), want %v", c.name, m.over, s.Tier, s.GripR, m.want)
			}
		}
	}
}

// TestScoreBuildRenormalizesWithoutBRP checks that without a BRP target the
// total is the weighted mean over the six non-saddle attributes alone, so
// the saddle weights cannot change it.
func TestScoreBuildRenormalizesWithoutBRP(t *testing.T) {
	b := mustBuild(t, withCockpit(fenrirFittingSetup(), 90, -17, 5))
	grip := dynPt(fitReportGrip.X(), fitReportGrip.Y())
	base := testDefaultScoreWeights()
	heavySaddle := base
	heavySaddle.SaddleBrpY, heavySaddle.SaddleBrpX, heavySaddle.SaddleRailOffset = 500, 300, 200
	noSaddle := base
	noSaddle.SaddleBrpY, noSaddle.SaddleBrpX, noSaddle.SaddleRailOffset = 0, 0, 0
	saddle := map[scoring.AttributeName]bool{scoring.AttrSaddleBrpY: true, scoring.AttrSaddleBrpX: true, scoring.AttrSaddleRailOffset: true}

	var totals []float64
	for _, w := range []scoring.ScoreWeights{base, heavySaddle, noSaddle} {
		s, err := scoring.ScoreBuild(b, assembly.FitTarget{HandGrip: &grip}, 62, w)
		if err != nil {
			t.Fatal(err)
		}
		var sum, weight float64
		for _, a := range s.Attributes {
			if a.Active == saddle[a.Attribute] {
				t.Fatalf("weights %+v: %s active = %v", w, a.Attribute, a.Active)
			}
			if a.Active {
				sum += a.Weight * a.Score
				weight += a.Weight
			}
		}
		assertNear(t, "total", s.Total, sum/weight, 1e-12)
		totals = append(totals, s.Total)
	}
	if !slices.Equal(totals, []float64{totals[0], totals[0], totals[0]}) {
		t.Errorf("saddle weights changed the total without a BRP target: %v", totals)
	}
}

// TestFitFrontBuildsRejectsInvalidOptions calls FitFrontBuilds directly with
// each invalid option, limit, or weight set.
func TestFitFrontBuildsRejectsInvalidOptions(t *testing.T) {
	seated, bar := seatedFenrir(t, fenrirFittingSetup())
	target := assembly.FitTarget{HandGrip: &fitReportGrip}
	valid := func() scoring.FrontBuildOptions {
		return scoring.FrontBuildOptions{StemClampHeightMm: 40, Stems: fenrirStemOptions(), SpacerStepMm: 5, Handlebar: bar}
	}
	if _, err := scoring.FitFrontBuilds(seated, target, valid(), testDefaultScoreWeights(), 5); err != nil {
		t.Fatalf("valid options: %v", err)
	}
	for _, tc := range []struct {
		name     string
		mutate   func(*scoring.FrontBuildOptions)
		weights  scoring.ScoreWeights
		limit    int
		limitSet bool
	}{
		{name: "no stems", mutate: func(o *scoring.FrontBuildOptions) { o.Stems = nil }},
		{name: "duplicate stem", mutate: func(o *scoring.FrontBuildOptions) { o.Stems = append(o.Stems, o.Stems[2]) }},
		{name: "zero stem length", mutate: func(o *scoring.FrontBuildOptions) { o.Stems[0].LengthMm = 0 }},
		{name: "NaN stem angle", mutate: func(o *scoring.FrontBuildOptions) { o.Stems[0].AngleDeg = pose.Deg(math.NaN()) }},
		{name: "stem score over 100", mutate: func(o *scoring.FrontBuildOptions) { o.Stems[0].Score = 101 }},
		{name: "zero spacer step", mutate: func(o *scoring.FrontBuildOptions) { o.SpacerStepMm = 0 }},
		{name: "negative spacer step", mutate: func(o *scoring.FrontBuildOptions) { o.SpacerStepMm = -5 }},
		{name: "NaN spacer step", mutate: func(o *scoring.FrontBuildOptions) { o.SpacerStepMm = math.NaN() }},
		{name: "infinite spacer step", mutate: func(o *scoring.FrontBuildOptions) { o.SpacerStepMm = math.Inf(1) }},
		{name: "zero clamp height", mutate: func(o *scoring.FrontBuildOptions) { o.StemClampHeightMm = 0 }},
		{name: "NaN clamp height", mutate: func(o *scoring.FrontBuildOptions) { o.StemClampHeightMm = math.NaN() }},
		{name: "zero limit", limit: 0, limitSet: true},
		{name: "negative limit", limit: -1, limitSet: true},
		{name: "negative weight", weights: scoring.ScoreWeights{HandGrip: 1, Stem: -1}},
		{name: "saddle-only weights without BRP", weights: scoring.ScoreWeights{SaddleBrpY: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := valid()
			if tc.mutate != nil {
				tc.mutate(&opts)
			}
			weights, limit := testDefaultScoreWeights(), 5
			if tc.weights != (scoring.ScoreWeights{}) {
				weights = tc.weights
			}
			if tc.limitSet {
				limit = tc.limit
			}
			if _, err := scoring.FitFrontBuilds(seated, target, opts, weights, limit); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
	assertPanics(t, "zero handlebar", func() {
		opts := valid()
		opts.Handlebar = parts.Handlebar{}
		_, _ = scoring.FitFrontBuilds(seated, target, opts, testDefaultScoreWeights(), 5)
	})
}

// TestFitFrontBuildsSpacerStacks checks the spacer stacks fitting tries: every
// whole step from zero up to the steerer's allowance, ending exactly on the
// allowance when it is a multiple of the step (to within 1e-9 mm) and on the
// last whole step below it otherwise. Expected stacks are hand arithmetic.
func TestFitFrontBuildsSpacerStacks(t *testing.T) {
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
		{"step that does not divide", 30, 7, []float64{0, 7, 14, 21, 28}},
		{"step larger than the allowance", 30, 40, []float64{0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setup := fenrirFittingSetup()
			setup.Stem.MaxSpacersMm = tc.maxMm
			setup.Stem.SpacersMm = 0
			opts := testPartOptions{Stems: fenrirStemOptions()[:1], SpacerStepMm: tc.stepMm}
			fit := mustFitBuildsWith(t, setup, assembly.FitTarget{HandGrip: &fitReportGrip}, opts, 100)
			var stacks []float64
			for _, c := range fit.Builds {
				stacks = append(stacks, c.Placement.Settings.SpacersMm)
			}
			slices.Sort(stacks)
			if fit.Evaluated != len(tc.wantStacks) || !slices.Equal(stacks, tc.wantStacks) {
				t.Errorf("evaluated %d, stacks %v; want %v", fit.Evaluated, stacks, tc.wantStacks)
			}
		})
	}
}
