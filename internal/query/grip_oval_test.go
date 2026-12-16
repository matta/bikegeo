// Tests of the grip oval setting across the bike, compare, and coverage
// queries. Compare's and coverage's rejections are tested with their query
// documents.
package query_test

import (
	"math"
	"testing"

	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

func TestBikeGripOvalIsRequiredWithoutAGripTarget(t *testing.T) {
	for _, path := range []string{
		"settings.grip_oval.semi_minor_mm",
		"settings.grip_oval.semi_major_mm",
		"settings.grip_oval.major_axis_heading_deg",
	} {
		tree := queryTree(t, querytest.BikeWithEntrySags(bikeWithoutTargets()))
		deletePath(tree, path)
		errs := bikeTreeErrors(t, tree)
		if !errs.Paths()[path] {
			t.Errorf("errors = %v, want one for %s", errs, path)
		}
	}
}

func TestBikeGripOvalRejectsNonPhysicalValues(t *testing.T) {
	for _, tc := range []struct {
		path  string
		value any
	}{
		{"settings.grip_oval.semi_minor_mm", 0.0},
		{"settings.grip_oval.semi_minor_mm", -10.0},
		{"settings.grip_oval.semi_minor_mm", math.NaN()},
		{"settings.grip_oval.semi_minor_mm", 25.0}, // exceeds the semi-major axis
		{"settings.grip_oval.semi_major_mm", 0.0},
		{"settings.grip_oval.semi_major_mm", -20.0},
		{"settings.grip_oval.semi_major_mm", math.Inf(1)},
		{"settings.grip_oval.major_axis_heading_deg", math.NaN()},
		{"settings.grip_oval.major_axis_heading_deg", math.Inf(-1)},
		{"settings.grip_oval.major_axis_heading_deg", "up"},
	} {
		tree := queryTree(t, querytest.BikeWithEntrySags(query.StartBike()))
		setPath(tree, tc.path, tc.value)
		errs := bikeTreeErrors(t, tree)
		if !errs.Paths()[tc.path] {
			t.Errorf("%s=%v: errors = %v, want one for %s", tc.path, tc.value, errs, tc.path)
		}
	}
}

// A custom oval reaches every evaluator and every query the readouts hand back.
func TestGripOvalSettingCarriesThrough(t *testing.T) {
	want := query.GripOvalSetting{SemiMinorMm: 5, SemiMajorMm: 8.5, MajorAxisHeadingDeg: 30}

	bikeQ := query.StartBike()
	bikeQ.Settings.GripOval = want
	bike := querytest.MustResolveBike(t, bikeQ)
	if bike.Query.Settings.GripOval != want {
		t.Errorf("bike query oval = %+v, want %+v", bike.Query.Settings.GripOval, want)
	}
	result, err := bike.Evaluate(1)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := querytest.MustResolveBike(t, query.StartBike()).Evaluate(1)
	if err != nil {
		t.Fatal(err)
	}
	gotR, _ := result.Fit.GripMissRatio()
	entryR, _ := entry.Fit.GripMissRatio()
	if gotR <= entryR {
		t.Errorf("submitted GripMissRatio on the smaller oval = %v, want more than %v", gotR, entryR)
	}

	comparedQ := compareWith(func(q *query.Compare) { q.Settings.GripOval = want })
	compared := querytest.MustResolveCompare(t, comparedQ)
	compared.Request.Frames = trimFrames(t, "surly-krampus", "L", "surly_krampus_483")
	row := mustSelectAndResolve(t, compared).Rows[0].PlacedSetup
	rowBike, err := compared.BikeForRow(row)
	if err != nil {
		t.Fatal(err)
	}
	if rowBike.Settings.GripOval != want {
		t.Errorf("compare row bike oval = %+v, want %+v", rowBike.Settings.GripOval, want)
	}

	coverageQ := coverageWith(func(q *query.Coverage) { q.Settings.GripOval = want })
	coverage := querytest.MustResolveCoverage(t, coverageQ)
	oval := coverage.Request.Cockpit.GripOval
	if oval.SemiMinorMm() != 5 || oval.SemiMajorMm() != 8.5 || oval.MajorAxisHeadingDeg() != 30 {
		t.Errorf("coverage oval = (%v, %v, %v), want (5, 8.5, 30)", oval.SemiMinorMm(), oval.SemiMajorMm(), oval.MajorAxisHeadingDeg())
	}
}
