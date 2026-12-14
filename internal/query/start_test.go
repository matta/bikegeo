package query_test

import (
	"math"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
)

func TestEntryURLsDecodeToStartingQueries(t *testing.T) {
	bikeURL, err := url.Parse(query.BikeEntryURL())
	if err != nil {
		t.Fatal(err)
	}
	var bike query.Bike
	if err := document.Decode(mustUnflatten(t, bikeURL.Query()), &bike); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(bike, query.StartBike()) {
		t.Errorf("bike entry URL decodes to %+v, want the starting query %+v", bike, query.StartBike())
	}
	if _, err := bike.Resolve(); err != nil {
		t.Errorf("bike entry URL: %v", err)
	}

	compareURL, err := url.Parse(query.CompareEntryURL())
	if err != nil {
		t.Fatal(err)
	}
	var compare query.Compare
	if err := document.Decode(mustUnflatten(t, compareURL.Query()), &compare); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(compare, query.StartCompare()) {
		t.Errorf("compare entry URL decodes to %+v, want the starting query %+v", compare, query.StartCompare())
	}
	if _, err := compare.Resolve(); err != nil {
		t.Errorf("compare entry URL: %v", err)
	}
}

// TestStartingCompareQueryHasEverySag checks that the starting compare query
// gives a sag for every suspension fork, which compare requires.
func TestStartingCompareQueryHasEverySag(t *testing.T) {
	forks := query.SuspensionForks()
	if len(forks) == 0 {
		t.Fatal("catalog has no suspension forks")
	}
	sags := query.StartCompare().Settings.SagPct
	for _, fork := range forks {
		if _, ok := sags[fork.ID()]; !ok {
			t.Errorf("starting compare query has no sag for %s", fork.ID())
		}
	}
	if len(sags) != len(forks) {
		t.Errorf("starting compare query has %d sags, want %d", len(sags), len(forks))
	}
}

// TestStartingCompareTargetsAreFenrirFit checks that the starting compare
// query's targets are Matt's BRP and HandGrip as ridden on his Fenrir, from the
// workshop session, rounded to the 0.1 mm bikegeo displays.
func TestStartingCompareTargetsAreFenrirFit(t *testing.T) {
	fit := measurements.Fenrir2026_11_30().Fit
	brp, grip := startCompareTargets()
	for _, target := range []struct {
		name            string
		start, measured pose.Point
	}{
		{"BRP", brp, fit.BRP},
		{"HandGrip", grip, fit.HandGrip},
	} {
		if miss := target.measured.Sub(target.start).Norm(); miss > math.Sqrt2*0.05 {
			t.Errorf("starting %s target %v is %.3f mm from the measured %v, more than rounding to 0.1 mm", target.name, target.start, miss, target.measured)
		}
	}
}

// pinnedBikeQueries are the bike queries whose results other tests pin, as
// dotted overrides of the starting query.
func pinnedBikeQueries() map[string]string {
	return map[string]string{
		"fenrir as surveyed": fenrirAsSurveyed + "&build.seatpost=" + dropBestPost + "&build.post_insert_mm=122.7&build.rail_offset_mm=8.5&settings.saddle_top_pitch_deg=0",
		"frame cockpits":     frameCockpitsQuery(dynPt(-216.3, 722.4), "surly-krampus", "XL", "sid_d1_110", "20"),
		"golden":             "build.fork_a2c_mm=495&build.post_insert_mm=175&build.rail_offset_mm=0&settings.saddle_top_pitch_deg=0",
		"basis":              "build.fork=basis",
		"no targets":         "target.brp.x_mm=&target.brp.y_mm=&target.grip.x_mm=&target.grip.y_mm=&target.hands=",
		"all forks":          "settings.fork_options=all",
	}
}

// TestBikeQueryRoundTrips encodes each starting and pinned bike query as a
// dotted query and decodes it back unchanged.
func TestBikeQueryRoundTrips(t *testing.T) {
	queries := map[string]query.Bike{"start": query.StartBike()}
	for name, raw := range pinnedBikeQueries() {
		queries[name] = mustParseBike(t, raw).Query
	}
	for name, want := range queries {
		var got query.Bike
		if err := document.Decode(mustUnflatten(t, document.Flatten(want)), &got); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: struct -> dotted -> struct = %+v, want %+v", name, got, want)
		}
	}
}

// TestStartingQueryFilesRoundTrip reads each starting query file, encodes it
// as a dotted query, and decodes it back unchanged.
func TestStartingQueryFilesRoundTrip(t *testing.T) {
	check := func(name string, want any, decoded any) {
		t.Helper()
		tree, err := document.ReadFile(filepath.Join("..", "..", "data", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := document.Decode(tree, want); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if err := document.Decode(mustUnflatten(t, document.Flatten(want)), decoded); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(decoded, want) {
			t.Errorf("%s: file -> struct -> dotted -> struct = %+v, want %+v", name, decoded, want)
		}
	}
	if _, err := os.Stat(filepath.Join("..", "..", "data", query.StartBikeFile)); err != nil {
		t.Fatal(err)
	}
	check(query.StartBikeFile, &query.Bike{}, &query.Bike{})
	check(query.StartCompareFile, &query.Compare{}, &query.Compare{})
}
