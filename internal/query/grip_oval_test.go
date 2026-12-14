// Tests of the grip oval setting across the bike, compare, and coverage
// queries. Compare's and coverage's rejections are tested with their query
// documents.

package query_test

import (
	"errors"
	"net/url"
	"testing"

	"github.com/matta/bikegeo/internal/query"
)

// ovalParsers parses a query with each command that evaluates a grip.
var ovalParsers = map[string]func(url.Values) error{
	"bike": func(q url.Values) error { _, err := query.ParseBike(q); return err },
}

func assertOvalRejected(t *testing.T, name string, err error, key string) {
	t.Helper()
	var inputErr *query.InputError
	if !errors.As(err, &inputErr) || inputErr.Field != key {
		t.Errorf("%s: error = %v, want *InputError on %q", name, err, key)
	}
}

func TestGripOvalKeysAreRequired(t *testing.T) {
	for command, parse := range ovalParsers {
		for _, key := range []string{"grip_oval_minor", "grip_oval_major", "grip_oval_heading"} {
			q := query.EntryValues()
			q.Del(key)
			assertOvalRejected(t, command+" without "+key, parse(q), key)
			q.Set(key, "")
			assertOvalRejected(t, command+" with blank "+key, parse(q), key)
		}
		// Clearing the HandGrip target does not make the setting optional where
		// the query allows it.
		if command == "bike" {
			assertOvalRejected(t, "bike with grip=off", parse(url.Values{"grip": {"off"}}), "grip_oval_minor")
		}
	}
}

func TestGripOvalRejectsNonPhysicalValues(t *testing.T) {
	for _, tc := range []struct{ key, value string }{
		{"grip_oval_minor", "0"},
		{"grip_oval_minor", "-10"},
		{"grip_oval_minor", "NaN"},
		{"grip_oval_minor", "25"}, // exceeds the semi-major axis
		{"grip_oval_major", "0"},
		{"grip_oval_major", "-20"},
		{"grip_oval_major", "Inf"},
		{"grip_oval_heading", "NaN"},
		{"grip_oval_heading", "-Inf"},
		{"grip_oval_heading", "up"},
	} {
		for command, parse := range ovalParsers {
			q := query.EntryValues()
			q.Set(tc.key, tc.value)
			assertOvalRejected(t, command+" "+tc.key+"="+tc.value, parse(q), tc.key)
		}
	}
}

// A custom oval reaches every evaluator and every query the readouts hand back.
func TestGripOvalSettingCarriesThrough(t *testing.T) {
	const custom = "grip_oval_minor=5&grip_oval_major=8.5&grip_oval_heading=30"
	want := []string{"5", "8.5", "30"}
	assertKeys := func(name string, q url.Values) {
		t.Helper()
		for i, key := range []string{"grip_oval_minor", "grip_oval_major", "grip_oval_heading"} {
			if got := q.Get(key); got != want[i] {
				t.Errorf("%s: %s = %q, want %q", name, key, got, want[i])
			}
		}
	}

	bike := mustParseBike(t, custom)
	u, err := url.Parse(bike.URL())
	if err != nil {
		t.Fatal(err)
	}
	assertKeys("bike URL", u.Query())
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

	compared := mustParseCompare(t, "settings.grip_oval.semi_minor_mm=5&settings.grip_oval.semi_major_mm=8.5&settings.grip_oval.major_axis_heading_deg=30")
	compared.Request.Frames = trimFrames(t, "surly-krampus", "L", "surly_krampus_483")
	row := mustRankAndResolve(t, compared).Rows[0].Row
	rowURL, err := compared.RowBikeURL(row)
	if err != nil {
		t.Fatal(err)
	}
	u, err = url.Parse(rowURL)
	if err != nil {
		t.Fatal(err)
	}
	assertKeys("compare row URL", u.Query())

	coverage := mustParseCoverage(t, "settings.grip_oval.semi_minor_mm=5&settings.grip_oval.semi_major_mm=8.5&settings.grip_oval.major_axis_heading_deg=30")
	oval := coverage.Request.Cockpit.GripOval
	if oval.SemiMinorMm() != 5 || oval.SemiMajorMm() != 8.5 || oval.MajorAxisHeadingDeg() != 30 {
		t.Errorf("coverage oval = (%v, %v, %v), want (5, 8.5, 30)", oval.SemiMinorMm(), oval.SemiMajorMm(), oval.MajorAxisHeadingDeg())
	}
}
