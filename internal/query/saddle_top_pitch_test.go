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
	compareTree := queryTree(t, query.StartCompare())
	deletePath(compareTree, saddleTopPitchPath)
	_, err := query.ResolveCompare(compareTree)
	assertFieldError(t, err, saddleTopPitchPath, "required")

	coverageTree := queryTree(t, query.StartCoverage())
	deletePath(coverageTree, saddleTopPitchPath)
	_, err = query.ResolveCoverage(coverageTree)
	assertFieldError(t, err, saddleTopPitchPath, "required")

	bikeTree := queryTree(t, querytest.BikeWithEntrySags(query.StartBike()))
	deletePath(bikeTree, saddleTopPitchPath)
	if errs := bikeTreeErrors(t, bikeTree); !errs.Paths()[saddleTopPitchPath] {
		t.Errorf("bike errors = %v, want one for %s", errs, saddleTopPitchPath)
	}
}

func TestSaddleTopPitchRejectsNonFiniteValues(t *testing.T) {
	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		bikeTree := queryTree(t, querytest.BikeWithEntrySags(query.StartBike()))
		setPath(bikeTree, saddleTopPitchPath, value)
		if errs := bikeTreeErrors(t, bikeTree); !errs.Paths()[saddleTopPitchPath] {
			t.Errorf("bike %v: errors = %v, want one for %s", value, errs, saddleTopPitchPath)
		}
		compareTree := queryTree(t, query.StartCompare())
		setPath(compareTree, saddleTopPitchPath, value)
		_, err := query.ResolveCompare(compareTree)
		assertFieldError(t, err, saddleTopPitchPath, "finite")

		coverageTree := queryTree(t, query.StartCoverage())
		setPath(coverageTree, saddleTopPitchPath, value)
		_, err = query.ResolveCoverage(coverageTree)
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
