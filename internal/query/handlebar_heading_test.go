// Tests of the handlebar heading setting across the bike, compare, and
// coverage queries: it sets the DynamicWorld heading of the submitted and
// every fitted build's handlebar, and a missing or non-finite value names its
// path.
package query_test

import (
	"math"
	"testing"
)

const handlebarHeadingPath = "settings.handlebar_heading_deg"

func TestHandlebarHeadingIsRequiredByEveryQuery(t *testing.T) {
	_, err := resolveCompareQuery(t, handlebarHeadingPath+"=")
	assertFieldError(t, err, handlebarHeadingPath, "required")
	_, err = resolveCoverageQuery(t, handlebarHeadingPath+"=")
	assertFieldError(t, err, handlebarHeadingPath, "required")
	if errs := bikeErrors(t, handlebarHeadingPath+"="); !errs.Paths()[handlebarHeadingPath] {
		t.Errorf("bike errors = %v, want one for %s", errs, handlebarHeadingPath)
	}
}

func TestHandlebarHeadingRejectsNonFiniteValues(t *testing.T) {
	for _, value := range []string{"NaN", "Inf", "-Inf"} {
		if errs := bikeErrors(t, handlebarHeadingPath+"="+value); !errs.Paths()[handlebarHeadingPath] {
			t.Errorf("bike %s: errors = %v, want one for %s", value, errs, handlebarHeadingPath)
		}
		_, err := resolveCompareQuery(t, handlebarHeadingPath+"="+value)
		assertFieldError(t, err, handlebarHeadingPath, "finite")
		_, err = resolveCoverageQuery(t, handlebarHeadingPath+"="+value)
		assertFieldError(t, err, handlebarHeadingPath, "finite")
	}
}

// A nonzero handlebar heading reaches the submitted build's placed bar, every
// ranked build's bar, and the compare and coverage requests.
func TestHandlebarHeadingTurnsEveryBuildsBar(t *testing.T) {
	const heading = 4.0
	near := func(got float64) bool { return math.Abs(got-heading) < 1e-9 }

	bike := mustParseBike(t, handlebarHeadingPath+"=4")
	if got := float64(bike.Params.HandlebarHeadingDeg); !near(got) {
		t.Errorf("submitted handlebar heading = %v, want %v", got, heading)
	}
	result, err := bike.Evaluate(2)
	if err != nil {
		t.Fatal(err)
	}
	if got := float64(result.Placement.Handlebar.HandGrip.HeadingDeg()); !near(got) {
		t.Errorf("submitted placed HandGrip heading = %v, want %v", got, heading)
	}
	if result.Builds == nil || len(result.Builds.Builds) == 0 {
		t.Fatal("starting bike query has no ranked builds")
	}
	for _, build := range result.Builds.Builds {
		if got := float64(build.Placement().Handlebar.HandGrip.HeadingDeg()); !near(got) {
			t.Errorf("ranked build HandGrip heading = %v, want %v", got, heading)
		}
	}

	if got := float64(mustParseCompare(t, handlebarHeadingPath+"=4").Request.HandlebarHeadingDeg); !near(got) {
		t.Errorf("compare handlebar heading = %v, want %v", got, heading)
	}
	if got := float64(mustParseCoverage(t, handlebarHeadingPath+"=4").Request.Cockpit.HandlebarHeadingDeg); !near(got) {
		t.Errorf("coverage handlebar heading = %v, want %v", got, heading)
	}
}
