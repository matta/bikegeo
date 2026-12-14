// Tests of the saddle-top pitch setting across the bike, compare, and
// coverage queries: it sets the rail pitch of the submitted and every fitted
// build, and a missing or non-finite value names its path.
package query_test

import (
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

const saddleTopPitchPath = "settings.saddle_top_pitch_deg"

func TestSaddleTopPitchIsRequiredByEveryQuery(t *testing.T) {
	_, err := resolveCompareQuery(t, saddleTopPitchPath+"=")
	assertFieldError(t, err, saddleTopPitchPath, "required")
	_, err = resolveCoverageQuery(t, saddleTopPitchPath+"=")
	assertFieldError(t, err, saddleTopPitchPath, "required")
	if errs := bikeErrors(t, saddleTopPitchPath+"="); !errs.Paths()[saddleTopPitchPath] {
		t.Errorf("bike errors = %v, want one for %s", errs, saddleTopPitchPath)
	}
}

func TestSaddleTopPitchRejectsNonFiniteValues(t *testing.T) {
	for _, value := range []string{"NaN", "Inf", "-Inf"} {
		if errs := bikeErrors(t, saddleTopPitchPath+"="+value); !errs.Paths()[saddleTopPitchPath] {
			t.Errorf("bike %s: errors = %v, want one for %s", value, errs, saddleTopPitchPath)
		}
		_, err := resolveCompareQuery(t, saddleTopPitchPath+"="+value)
		assertFieldError(t, err, saddleTopPitchPath, "finite")
		_, err = resolveCoverageQuery(t, saddleTopPitchPath+"="+value)
		assertFieldError(t, err, saddleTopPitchPath, "finite")
	}
}

// A nose-up saddle-top pitch adds to the saddle's level rail pitch for the
// submitted build, the fitted saddle, and every ranked cockpit build.
func TestSaddleTopPitchSetsEveryBuildRailPitch(t *testing.T) {
	const saddleTop = 3.0
	levelRail := float64(catalog.DefaultSaddle().Part.LevelRailPitchDeg())
	want := levelRail + saddleTop
	near := func(got float64) bool { return math.Abs(got-want) < 1e-9 }

	bikeQuery := query.StartBike()
	bikeQuery.Settings.SaddleTopPitchDeg = saddleTop
	bike := querytest.MustResolveBike(t, bikeQuery)
	if got := float64(bike.Params.SaddleTopPitchDeg); got != saddleTop {
		t.Errorf("submitted rail pitch = %v, want %v", got, float64(saddleTop))
	}
	result, err := bike.Evaluate(2)
	if err != nil {
		t.Fatal(err)
	}
	if got := float64(result.Placement.Settings.RailPitchDeg); !near(got) {
		t.Errorf("submitted placement rail pitch = %v, want %v", got, want)
	}
	if result.SaddleFit == nil || result.Builds == nil || len(result.Builds.Builds) == 0 {
		t.Fatal("starting bike query has no fitted saddle or ranked builds")
	}
	if got := float64(result.SaddleFit.Placement().Settings.RailPitchDeg); !near(got) {
		t.Errorf("fitted saddle rail pitch = %v, want %v", got, want)
	}
	for _, build := range result.Builds.Builds {
		if got := float64(build.Placement().Settings.RailPitchDeg); !near(got) {
			t.Errorf("ranked build rail pitch = %v, want %v", got, want)
		}
	}

	compareQuery := query.StartCompare()
	compareQuery.Settings.SaddleTopPitchDeg = saddleTop
	if got := float64(querytest.MustResolveCompare(t, compareQuery).Request.SaddleTopPitchDeg); got != saddleTop {
		t.Errorf("compare saddle-top pitch = %v, want %v", got, saddleTop)
	}
	coverageQuery := query.StartCoverage()
	coverageQuery.Settings.SaddleTopPitchDeg = saddleTop
	if got := float64(querytest.MustResolveCoverage(t, coverageQuery).Request.Cockpit.SaddleTopPitchDeg); got != saddleTop {
		t.Errorf("coverage saddle-top pitch = %v, want %v", got, saddleTop)
	}
}
