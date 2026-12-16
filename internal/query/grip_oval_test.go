// Tests of the grip oval setting across the bike, compare, and coverage
// queries. Compare's and coverage's rejections are tested with their query
// documents.
package query_test

import (
	"net/url"
	"testing"

	"github.com/matta/bikegeo/internal/document"
)

func TestBikeGripOvalIsRequiredWithoutAGripTarget(t *testing.T) {
	for _, path := range []string{
		"settings.grip_oval.semi_minor_mm",
		"settings.grip_oval.semi_major_mm",
		"settings.grip_oval.major_axis_heading_deg",
	} {
		errs := bikeErrors(t, path+"=&target.grip.x_mm=&target.grip.y_mm=&target.hands=")
		if !errs.Paths()[path] {
			t.Errorf("errors = %v, want one for %s", errs, path)
		}
	}
}

func TestBikeGripOvalRejectsNonPhysicalValues(t *testing.T) {
	for _, tc := range []struct{ path, value string }{
		{"settings.grip_oval.semi_minor_mm", "0"},
		{"settings.grip_oval.semi_minor_mm", "-10"},
		{"settings.grip_oval.semi_minor_mm", "NaN"},
		{"settings.grip_oval.semi_minor_mm", "25"}, // exceeds the semi-major axis
		{"settings.grip_oval.semi_major_mm", "0"},
		{"settings.grip_oval.semi_major_mm", "-20"},
		{"settings.grip_oval.semi_major_mm", "Inf"},
		{"settings.grip_oval.major_axis_heading_deg", "NaN"},
		{"settings.grip_oval.major_axis_heading_deg", "-Inf"},
		{"settings.grip_oval.major_axis_heading_deg", "up"},
	} {
		errs := bikeErrors(t, tc.path+"="+tc.value)
		if !errs.Paths()[tc.path] {
			t.Errorf("%s=%s: errors = %v, want one for %s", tc.path, tc.value, errs, tc.path)
		}
	}
}

// A custom oval reaches every evaluator and every query the readouts hand back.
func TestGripOvalSettingCarriesThrough(t *testing.T) {
	const custom = "settings.grip_oval.semi_minor_mm=5&settings.grip_oval.semi_major_mm=8.5&settings.grip_oval.major_axis_heading_deg=30"
	want := []string{"5", "8.5", "30"}
	assertKeys := func(name string, q url.Values) {
		t.Helper()
		for i, key := range []string{"settings.grip_oval.semi_minor_mm", "settings.grip_oval.semi_major_mm", "settings.grip_oval.major_axis_heading_deg"} {
			if got := q.Get(key); got != want[i] {
				t.Errorf("%s: %s = %q, want %q", name, key, got, want[i])
			}
		}
	}

	bike := mustParseBike(t, custom)
	assertKeys("bike query", document.Flatten(bike.Query))
	result, err := bike.Evaluate(1)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := mustParseBike(t, "").Evaluate(1)
	if err != nil {
		t.Fatal(err)
	}
	gotR, _ := result.Fit.GripR()
	entryR, _ := entry.Fit.GripR()
	if gotR <= entryR {
		t.Errorf("submitted GripR on the smaller oval = %v, want more than %v", gotR, entryR)
	}

	compared := mustParseCompare(t, custom)
	compared.Request.Frames = trimFrames(t, "surly-krampus", "L", "surly_krampus_483")
	row := mustSelectAndResolve(t, compared).Rows[0].PlacedSetup
	rowURL, err := compared.RowBikeURL(row)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(rowURL)
	if err != nil {
		t.Fatal(err)
	}
	assertKeys("compare row URL", u.Query())

	coverage := mustParseCoverage(t, custom)
	oval := coverage.Request.Cockpit.GripOval
	if oval.SemiMinorMm() != 5 || oval.SemiMajorMm() != 8.5 || oval.MajorAxisHeadingDeg() != 30 {
		t.Errorf("coverage oval = (%v, %v, %v), want (5, 8.5, 30)", oval.SemiMinorMm(), oval.SemiMajorMm(), oval.MajorAxisHeadingDeg())
	}
}
