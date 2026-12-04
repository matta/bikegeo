package query

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/scoring"
)

// twinForkOptions lists every offered fork twice in a row, so each build has
// an exact twin that only the fork position orders.
func twinForkOptions(forks []BikeForkOption) []BikeForkOption {
	var out []BikeForkOption
	for _, f := range forks {
		out = append(out, f, f)
	}
	return out
}

// referenceForkBuilds places and scores every fork, spacer stack and stem with
// ScoreBuild, without FitFrontBuilds or the merge, and sorts them by
// CompareScoredBuilds.
func referenceForkBuilds(t *testing.T, b Bike, offered []BikeForkOption, target assembly.FitTarget, front scoring.FrontBuildOptions) []scoring.ScoredBuild {
	t.Helper()
	build, err := b.Assemble()
	if err != nil {
		t.Fatal(err)
	}
	installed, err := b.Frame.InstalledFrame(b.Size)
	if err != nil {
		t.Fatal(err)
	}
	weights := catalog.DefaultScoreWeights()
	var out []scoring.ScoredBuild
	for fi, o := range offered {
		fork, err := o.ForkOption.PhysicalFork(o.SagPct)
		if err != nil {
			t.Fatal(err)
		}
		fs, err := assembly.MateFrameset(installed, o.LowerCup, parts.DefaultUpperStackMm, fork, b.Wheels())
		if err != nil {
			t.Fatal(err)
		}
		seated, _, err := b.fitSaddle(fs, build.Saddle(), target.BRP)
		if err != nil {
			t.Fatal(err)
		}
		// The hand target moves with the placed saddle by the BRP miss.
		grip := *target.HandGrip
		var brp *pose.Point
		if target.BRP != nil {
			grip = seated.DynamicSaddle().BRP.Origin().Add(target.HandGrip.Sub(*target.BRP))
			p := *target.BRP
			brp = &p
		}
		maxSpacers := seated.Frameset().Steerer().AllowedSpacers().Max()
		for i := 0; float64(i)*front.SpacerStepMm <= maxSpacers+1e-9; i++ {
			spacers := min(float64(i)*front.SpacerStepMm, maxSpacers)
			for _, opt := range front.Stems {
				stem, err := parts.NewStem(front.StemClampHeightMm, opt.LengthMm, opt.AngleDeg)
				if err != nil {
					t.Fatal(err)
				}
				built, err := seated.AttachFront(spacers, stem, front.Handlebar)
				if err != nil {
					t.Fatal(err)
				}
				score, err := scoring.ScoreBuild(built, target, opt.Score, weights)
				if err != nil {
					t.Fatal(err)
				}
				out = append(out, scoring.ScoredBuild{
					Placement:     built.Place(bounds.Dynamic),
					Target:        grip,
					HasForkOption: true,
					ForkIndex:     fi,
					BrpTarget:     brp,
					Score:         score,
				})
			}
		}
	}
	slices.SortFunc(out, scoring.CompareScoredBuilds)
	return out
}

// TestFitAcrossForksMatchesExhaustiveScoring checks that the /bike all-fork
// ranking returns exactly a prefix of the exhaustive sort, with and without a
// BRP target, at limits that cut between exact twins.
func TestFitAcrossForksMatchesExhaustiveScoring(t *testing.T) {
	stems := catalog.StemOptions()
	for _, tc := range []struct {
		name   string
		forks  int // 0 offers every fork
		stems  []scoring.StemOption
		limits []int
	}{
		{"every fork, every stem", 0, stems, []int{1, 2, 3, 4, 5, 6, 7, 9, 25}},
		{"three forks, a few stems, exhaustive", 3, stems[:12], []int{1, 5, 11, 84, 501, 504, 600}},
	} {
		for _, withBRP := range []bool{true, false} {
			b := DefaultBike()
			if !withBRP {
				b.BrpTarget = nil
			}
			target := b.FitTarget()
			offered := b.ForkOptions()
			if tc.forks > 0 {
				offered = offered[:tc.forks]
			}
			offered = twinForkOptions(offered)
			installed, err := b.Frame.InstalledFrame(b.Size)
			if err != nil {
				t.Fatal(err)
			}
			front := scoring.FrontBuildOptions{
				StemClampHeightMm: catalog.DefaultStemClampHeightMm,
				Stems:             tc.stems,
				SpacerStepMm:      catalog.SpacerStepMm,
				Handlebar:         b.Bar.Part,
			}
			build, err := b.Assemble()
			if err != nil {
				t.Fatal(err)
			}
			all := referenceForkBuilds(t, b, offered, target, front)
			for _, limit := range tc.limits {
				got, err := b.fitAcrossForks(installed, offered, build.Saddle(), target, front, catalog.DefaultScoreWeights(), limit)
				if err != nil {
					t.Fatal(err)
				}
				if got.Evaluated != len(all) {
					t.Fatalf("%s, BRP %v, limit %d: Evaluated %d, want %d", tc.name, withBRP, limit, got.Evaluated, len(all))
				}
				if want := all[:min(limit, len(all))]; !reflect.DeepEqual(got.Builds, want) {
					t.Fatalf("%s, BRP %v, limit %d: builds differ from the exhaustive sort", tc.name, withBRP, limit)
				}
			}
		}
	}

	b := DefaultBike()
	installed, err := b.Frame.InstalledFrame(b.Size)
	if err != nil {
		t.Fatal(err)
	}
	build, err := b.Assemble()
	if err != nil {
		t.Fatal(err)
	}
	front := scoring.FrontBuildOptions{StemClampHeightMm: catalog.DefaultStemClampHeightMm, Stems: stems, SpacerStepMm: catalog.SpacerStepMm, Handlebar: b.Bar.Part}
	for _, limit := range []int{0, -1} {
		if _, err := b.fitAcrossForks(installed, b.ForkOptions(), build.Saddle(), b.FitTarget(), front, catalog.DefaultScoreWeights(), limit); err == nil {
			t.Errorf("limit %d accepted", limit)
		}
	}
}

// TestFitAcrossForksReportsDynamicForkA2c checks the fork reading of builds
// ranked by the all-fork path, which places each offered fork itself rather
// than taking the selected bike's fork. Offering one SID at a time keeps the
// result independent of which catalog forks would otherwise lead the list.
func TestFitAcrossForksReportsDynamicForkA2c(t *testing.T) {
	b := DefaultBike()
	installed, err := b.Frame.InstalledFrame(b.Size)
	if err != nil {
		t.Fatal(err)
	}
	build, err := b.Assemble()
	if err != nil {
		t.Fatal(err)
	}
	front := scoring.FrontBuildOptions{
		StemClampHeightMm: catalog.DefaultStemClampHeightMm,
		Stems:             catalog.StemOptions(),
		SpacerStepMm:      catalog.SpacerStepMm,
		Handlebar:         b.Bar.Part,
	}
	for _, tc := range []struct {
		forkID  string
		wantA2c float64
	}{
		// 521 mm published static length, less 15% of 110 mm travel.
		{"sid_d1_110", 504.5},
		// 514.5 mm measured static length, less 15% of 110 mm travel.
		{"sid_d1_110_fenrir", 498},
	} {
		offered := slices.DeleteFunc(b.ForkOptions(), func(o BikeForkOption) bool { return o.ForkOption.ID() != tc.forkID })
		if len(offered) != 1 {
			t.Fatalf("%s: offered %d times, want 1", tc.forkID, len(offered))
		}
		got, err := b.fitAcrossForks(installed, offered, build.Saddle(), b.FitTarget(), front, catalog.DefaultScoreWeights(), RankedBuildLimit)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Builds) == 0 {
			t.Fatalf("%s: no ranked builds", tc.forkID)
		}
		for i, ranked := range got.Builds {
			fs := ranked.Placement.Frameset
			if math.Abs(fs.EffectiveA2cMm-tc.wantA2c) > 0.05 || math.Abs(fs.ForkRakeMm-44) > 0.05 {
				t.Errorf("%s ranked build %d fork = %v/%v, want %v/44", tc.forkID, i, fs.EffectiveA2cMm, fs.ForkRakeMm, tc.wantA2c)
			}
		}
	}
}
