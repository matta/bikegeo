package query_test

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
)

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

// TestBikeQueryRoundTrips encodes the starting bike query as a dotted query
// and decodes it back unchanged.
func TestBikeQueryRoundTrips(t *testing.T) {
	want := query.StartBike()
	var got query.Bike
	if err := document.Decode(mustUnflatten(t, document.Flatten(want)), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("struct -> dotted -> struct = %+v, want %+v", got, want)
	}
}

// TestCoverageStartingQueryRoundTrips encodes the starting coverage query as a
// dotted query and decodes it back unchanged.
func TestCoverageStartingQueryRoundTrips(t *testing.T) {
	want := query.StartCoverage()
	var got query.Coverage
	if err := document.Decode(mustUnflatten(t, document.Flatten(want)), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("struct -> dotted -> struct = %+v, want %+v", got, want)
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

// TestStartingQueriesRoundTripJSON writes each starting query struct as JSON
// and decodes it back unchanged, verifying no nulls appear.
func TestStartingQueriesRoundTripJSON(t *testing.T) {
	check := func(name string, want, decoded any) {
		t.Helper()
		var buf bytes.Buffer
		if err := document.WriteJSON(&buf, want); err != nil {
			t.Fatalf("%s: WriteJSON: %v", name, err)
		}
		if bytes.Contains(buf.Bytes(), []byte("null")) {
			t.Errorf("%s: WriteJSON wrote null:\n%s", name, buf.String())
		}
		tree, err := document.ReadJSON(&buf)
		if err != nil {
			t.Fatalf("%s: ReadJSON: %v", name, err)
		}
		if err := document.Decode(tree, decoded); err != nil {
			t.Fatalf("%s: Decode: %v", name, err)
		}
		if !reflect.DeepEqual(reflect.ValueOf(decoded).Elem().Interface(), want) {
			t.Errorf("%s: struct -> JSON -> struct = %+v, want %+v", name, reflect.ValueOf(decoded).Elem().Interface(), want)
		}
	}
	check("bike", query.StartBike(), &query.Bike{})
	check("compare", query.StartCompare(), &query.Compare{})
	check("coverage", query.StartCoverage(), &query.Coverage{})
}
