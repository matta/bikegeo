package scoring_test

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/scoring"
)

// referenceFitBuilds is the original exhaustive FitBuilds without a limit: it
// places and scores every fork, handlebar, stem, and spacer combination and
// returns all of them sorted by CompareScoredBuilds, so FitBuilds at any limit
// must return a prefix of it. It skips input validation, so callers pass valid
// inputs only. TestFitBuildsMatchesReference holds FitBuilds to it.
func referenceFitBuilds(t *testing.T, setup testBikeSetup, target assembly.FitTarget, opts testPartOptions, weights scoring.ScoreWeights) []scoring.ScoredBuild {
	t.Helper()
	type forkChoice struct {
		fromOptions bool
		index       int
		option      testForkOption
	}
	forks := []forkChoice{{option: testForkOption{Fork: setup.Fork, LowerCup: setup.LowerCup}}}
	if len(opts.Forks) > 0 {
		forks = forks[:0]
		for i, f := range opts.Forks {
			forks = append(forks, forkChoice{fromOptions: true, index: i, option: f})
		}
	}
	type barChoice struct {
		fromOptions bool
		index       int
		setup       testHandlebarSetup
	}
	bars := []barChoice{{setup: setup.Handlebar}}
	if len(opts.Handlebars) > 0 {
		bars = bars[:0]
		for i, bar := range opts.Handlebars {
			bar.BarRollDeg = setup.Handlebar.BarRollDeg
			bars = append(bars, barChoice{fromOptions: true, index: i, setup: bar})
		}
	}
	var stacks []float64
	for spacers := 0.0; spacers <= setup.Stem.MaxSpacersMm+1e-9; spacers += opts.SpacerStepMm {
		stacks = append(stacks, min(spacers, setup.Stem.MaxSpacersMm))
	}

	enteredGrip := *target.HandGrip
	var brp *pose.Point
	if target.BRP != nil {
		p := *target.BRP
		brp = &p
	}
	var builds []scoring.ScoredBuild
	for _, fork := range forks {
		base := setup
		base.Fork, base.LowerCup = fork.option.Fork, fork.option.LowerCup
		if brp != nil {
			saddle, err := applyFitting(base, assembly.FitTarget{BRP: brp})
			if err != nil {
				t.Fatalf("reference ApplyFitting: %v", err)
			}
			base.Seatpost.InsertionMm = saddle.Placement.Settings.PostInsertMm
			base.Saddle.RailOffsetMm = saddle.Placement.Settings.RailOffsetMm
		}
		buildTarget := assembly.FitTarget{HandGrip: &enteredGrip, BRP: brp}
		for _, bar := range bars {
			for _, stem := range opts.Stems {
				for _, spacers := range stacks {
					candidate := base
					candidate.Stem.AngleDeg = stem.AngleDeg
					candidate.Stem.LengthMm = stem.LengthMm
					candidate.Stem.SpacersMm = spacers
					candidate.Handlebar = bar.setup
					buildObj, err := assembleBuild(candidate)
					if err != nil {
						t.Fatalf("reference assembleBuild: %v", err)
					}
					placement := buildObj.Place(bounds.Dynamic)
					// The hand target moves with the placed saddle: entered
					// HandGrip plus (placed BRP − BRP target), by plain arithmetic.
					grip := enteredGrip
					if brp != nil {
						placedBrp := placement.Saddle.BRP.Origin()
						grip = pose.NewPoint(bounds.DynamicWorld,
							placedBrp.X()+(enteredGrip.X()-brp.X()),
							placedBrp.Y()+(enteredGrip.Y()-brp.Y()))
					}
					score, err := scoring.ScoreBuild(buildObj, buildTarget, stem.Score, weights)
					if err != nil {
						t.Fatalf("reference ScoreBuild: %v", err)
					}
					if want := referenceGripR(grip, placement.Handlebar.HandGrip.Origin()); math.Abs(score.GripR-want) > 1e-9 {
						t.Fatalf("reference GripR = %v, ScoreBuild says %v", want, score.GripR)
					}
					builds = append(builds, scoring.ScoredBuild{
						Placement:          placement,
						Target:             grip,
						HasHandlebarOption: bar.fromOptions,
						HandlebarIndex:     bar.index,
						HasForkOption:      fork.fromOptions,
						ForkIndex:          fork.index,
						BrpTarget:          brp,
						Score:              score,
					})
				}
			}
		}
	}
	slices.SortFunc(builds, scoring.CompareScoredBuilds)
	return builds
}

// referenceGripR is the normalized radius of placed around the grip target in
// the standard oval (10 mm semi-minor, 20 mm semi-major, major axis at a 60°
// world heading), written with plain math rather than the scoring package.
func referenceGripR(center, placed pose.Point) float64 {
	dx, dy := placed.X()-center.X(), placed.Y()-center.Y()
	heading := 60 * math.Pi / 180
	major := dx*math.Cos(heading) + dy*math.Sin(heading)
	minor := -dx*math.Sin(heading) + dy*math.Cos(heading)
	return math.Hypot(major/20, minor/10)
}

// TestFitBuildsMatchesReference checks that FitBuilds returns exactly the
// builds, in exactly the order, that the exhaustive sort returns, across
// submitted and offered forks and bars, targets that land in every fit tier,
// and limits from one build to every build.
func TestFitBuildsMatchesReference(t *testing.T) {
	setback := fenrirFittingSetup()
	setback.Seatpost.Spec = genericPostSpec(25)
	setups := map[string]testBikeSetup{"fenrir": fenrirFittingSetup(), "setback": setback}

	multi := twoBarOptions()
	multi.Forks = fenrirForkOptions()
	partSets := map[string]testPartOptions{
		"stems":          fenrirPartOptions(),
		"bars":           twoBarOptions(),
		"forks":          fenrirMultiForkOptions(),
		"bars_and_forks": multi,
	}

	setbackBRP := pose.NewPoint(bounds.DynamicWorld, -189, 713.1)
	farBRP := pose.NewPoint(bounds.DynamicWorld, -260, 640)
	brps := map[string]*pose.Point{"no_brp": nil, "report_brp": &fitReportBRP, "setback_brp": &setbackBRP, "far_brp": &farBRP}

	grips := []pose.Point{
		pose.NewPoint(bounds.DynamicWorld, fitReportGrip.X()-60, fitReportGrip.Y()-60),
		fitReportGrip,
		pose.NewPoint(bounds.DynamicWorld, fitReportGrip.X()+60, fitReportGrip.Y()+60),
	}

	const everyBuild = 1 << 20
	defaultLimits := []int{1, 5}
	fullLimits := []int{1, 2, 5, 23, everyBuild}

	weights := testDefaultScoreWeights()
	winningTiers := map[scoring.FitTier]bool{}
	for setupName, setup := range setups {
		for partsName, opts := range partSets {
			for brpName, brp := range brps {
				for gi, grip := range grips {
					target := assembly.FitTarget{HandGrip: &grip, BRP: brp}
					all := referenceFitBuilds(t, setup, target, opts, weights)
					winningTiers[all[0].Score.Tier] = true
					limits := defaultLimits
					if setupName == "fenrir" && (brpName == "no_brp" || brpName == "report_brp") && gi == 1 {
						limits = fullLimits
					}
					for _, limit := range limits {
						got, err := fitBuilds(setup, target, opts, weights, limit)
						if err != nil {
							t.Fatalf("%s/%s/%s grip %v limit %d: FitBuilds: %v", setupName, partsName, brpName, grip, limit, err)
						}
						if got.Evaluated != len(all) {
							t.Fatalf("%s/%s/%s grip %v limit %d: Evaluated = %d, want %d", setupName, partsName, brpName, grip, limit, got.Evaluated, len(all))
						}
						if want := all[:min(limit, len(all))]; !reflect.DeepEqual(got.Builds, want) {
							t.Fatalf("%s/%s/%s grip %v limit %d: builds differ from the exhaustive sort", setupName, partsName, brpName, grip, limit)
						}
					}
				}
			}
		}
	}
	for _, tier := range []scoring.FitTier{scoring.FitsAll, scoring.FitsBRP, scoring.FitsGrip, scoring.FitsNeither} {
		if !winningTiers[tier] {
			t.Errorf("no case's winning build is in tier %v; widen the targets so every tie-break chain decides a winner", tier)
		}
	}
}
