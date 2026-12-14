package query

import (
	"maps"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/fit"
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

// referenceForkBuilds places and evaluates every fork, spacer stack, and stem
// without FitFrontBuilds or InsertRankedBuild, and sorts them by
// fit.CompareBuilds.
func referenceForkBuilds(t *testing.T, b ResolvedBike, offered []BikeForkOption, target assembly.FitTarget, oval fit.GripOval, front fit.FrontOptions) []fit.Build {
	t.Helper()
	build, err := b.Assemble()
	if err != nil {
		t.Fatal(err)
	}
	installed, err := b.Frame.InstalledFrame(b.Size)
	if err != nil {
		t.Fatal(err)
	}
	var out []fit.Build
	for fi, o := range offered {
		fork, err := o.ForkOption.PhysicalFork(o.SagPct)
		if err != nil {
			t.Fatal(err)
		}
		fs, err := assembly.MateFrameset(installed, o.LowerCup, catalog.UpperHeadsetStackMm(), fork, b.Wheels())
		if err != nil {
			t.Fatal(err)
		}
		rearDoF, err := assembly.OpenRearCockpit(fs, b.Post.Part, build.Saddle(), build.Saddle().LevelRailPitchDeg())
		if err != nil {
			t.Fatal(err)
		}
		rear, err := b.openRearSetup(rearDoF, target.BRP)
		if err != nil {
			t.Fatal(err)
		}
		maxSpacers := fs.Steerer().AllowedSpacers().Max()
		for i := 0; float64(i)*front.SpacerStepMm <= maxSpacers+1e-9; i++ {
			spacers := min(float64(i)*front.SpacerStepMm, maxSpacers)
			for _, opt := range front.Stems {
				evaluated, err := rear.AttachAndEvaluate(spacers, opt.Part, front.Handlebar, *target.HandGrip, oval)
				if err != nil {
					t.Fatal(err)
				}
				out = append(out, evaluated.WithForkOption(fi))
			}
		}
	}
	slices.SortFunc(out, fit.CompareBuilds)
	return out
}

// TestFitAcrossForksMatchesExhaustiveReference checks that the /bike all-fork
// evaluation returns a prefix of the exhaustive sort, with and without a BRP
// target, at limits that cut between exact twins.
func TestFitAcrossForksMatchesExhaustiveReference(t *testing.T) {
	stems := catalog.StemOptions()
	oval := standardOval()
	for _, tc := range []struct {
		name   string
		forks  int // 0 offers every fork
		stems  []fit.StemOption
		limits []int
	}{
		{"every fork, every stem", 0, stems, []int{1, 2, 3, 4, 5, 6, 7, 9, 25}},
		{"three forks, a few stems, exhaustive", 3, stems[:12], []int{1, 5, 11, 84, 501, 504, 600}},
	} {
		for _, withBRP := range []bool{true, false} {
			b := defaultBikeWithForkSags()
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
			front := fit.FrontOptions{
				Stems:        tc.stems,
				SpacerStepMm: catalog.SpacerStepMm,
				Handlebar:    b.Bar.Part,
			}
			build, err := b.Assemble()
			if err != nil {
				t.Fatal(err)
			}
			all := referenceForkBuilds(t, b, offered, target, oval, front)
			for _, limit := range tc.limits {
				got, err := b.fitAcrossForks(installed, offered, build.Saddle(), target, oval, front, limit)
				if err != nil {
					t.Fatal(err)
				}
				if got.Evaluated != len(all) {
					t.Fatalf("%s, BRP %v, limit %d: Evaluated %d, want %d", tc.name, withBRP, limit, got.Evaluated, len(all))
				}
				want := all[:min(limit, len(all))]
				if !slices.EqualFunc(got.Builds, want, func(actual, expected fit.Build) bool {
					actualFork, actualHasFork := actual.ForkOption()
					expectedFork, expectedHasFork := expected.ForkOption()
					return actualFork == expectedFork && actualHasFork == expectedHasFork &&
						actual.Status() == expected.Status() && actual.GripR() == expected.GripR() &&
						reflect.DeepEqual(actual.Placement(), expected.Placement())
				}) {
					t.Fatalf("%s, BRP %v, limit %d: builds differ from the exhaustive sort", tc.name, withBRP, limit)
				}
			}
		}
	}

	b := defaultBikeWithForkSags()
	installed, err := b.Frame.InstalledFrame(b.Size)
	if err != nil {
		t.Fatal(err)
	}
	build, err := b.Assemble()
	if err != nil {
		t.Fatal(err)
	}
	front := fit.FrontOptions{Stems: stems, SpacerStepMm: catalog.SpacerStepMm, Handlebar: b.Bar.Part}
	for _, limit := range []int{0, -1} {
		if _, err := b.fitAcrossForks(installed, b.ForkOptions(), build.Saddle(), b.FitTarget(), oval, front, limit); err == nil {
			t.Errorf("limit %d accepted", limit)
		}
	}
}

// TestFitAcrossForksReportsDynamicForkA2c checks the fork reading of builds
// evaluated by the all-fork path, which places each offered fork itself rather
// than taking the selected bike's fork. Offering one SID at a time keeps the
// result independent of which catalog forks would otherwise lead the list.
func TestFitAcrossForksReportsDynamicForkA2c(t *testing.T) {
	b := defaultBikeWithForkSags()
	installed, err := b.Frame.InstalledFrame(b.Size)
	if err != nil {
		t.Fatal(err)
	}
	build, err := b.Assemble()
	if err != nil {
		t.Fatal(err)
	}
	front := fit.FrontOptions{
		Stems:        catalog.StemOptions(),
		SpacerStepMm: catalog.SpacerStepMm,
		Handlebar:    b.Bar.Part,
	}
	oval := standardOval()
	for _, tc := range []struct {
		forkID  string
		sagPct  float64
		wantA2c float64
	}{
		// Matt's fork, 514.5 mm static, less 15% of 110 mm travel.
		{"sid_d1_110", 15, 498},
		// The same fork less 20% of 110 mm travel.
		{"sid_d1_110", 20, 492.5},
	} {
		b.ForkSagPct[tc.forkID] = tc.sagPct
		offered := slices.DeleteFunc(b.ForkOptions(), func(o BikeForkOption) bool { return o.ForkOption.ID() != tc.forkID })
		if len(offered) != 1 {
			t.Fatalf("%s: offered %d times, want 1", tc.forkID, len(offered))
		}
		got, err := b.fitAcrossForks(installed, offered, build.Saddle(), b.FitTarget(), oval, front, RankedBuildLimit)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Builds) == 0 {
			t.Fatalf("%s: no ranked builds", tc.forkID)
		}
		for i, ranked := range got.Builds {
			fs := ranked.Placement().Frameset
			if math.Abs(fs.EffectiveA2cMm-tc.wantA2c) > 0.05 || math.Abs(fs.ForkRakeMm-44) > 0.05 {
				t.Errorf("%s ranked build %d fork = %v/%v, want %v/44", tc.forkID, i, fs.EffectiveA2cMm, fs.ForkRakeMm, tc.wantA2c)
			}
		}
	}
}

// standardOval is the 10 x 20 mm, 60 degree grip oval these tests fit with.
func standardOval() fit.GripOval {
	oval, err := fit.NewGripOval(10, 20, 60)
	if err != nil {
		panic(err)
	}
	return oval
}

// defaultBikeWithForkSags is the starting bike with every suspension fork at
// the starting compare query's sag, so any offered fork can be evaluated.
func defaultBikeWithForkSags() ResolvedBike {
	b, err := StartBike().Resolve()
	if err != nil {
		panic(err)
	}
	b.ForkSagPct = maps.Clone(StartCompare().Settings.SagPct)
	return b
}
