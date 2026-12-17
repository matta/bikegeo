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

// TestStartingQueriesHaveEverySag checks that the starting compare and coverage
// queries each give a sag for every suspension fork.
func TestStartingQueriesHaveEverySag(t *testing.T) {
	forks := query.SuspensionForks()
	if len(forks) == 0 {
		t.Fatal("catalog has no suspension forks")
	}
	for _, tc := range []struct {
		name string
		sags map[string]float64
	}{
		{"compare", query.StartCompare().Settings.SagPct},
		{"coverage", query.StartCoverage().Settings.SagPct},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, fork := range forks {
				if _, ok := tc.sags[fork.ID()]; !ok {
					t.Errorf("starting %s query has no sag for %s", tc.name, fork.ID())
				}
			}
			if len(tc.sags) != len(forks) {
				t.Errorf("starting %s query has %d sags, want %d", tc.name, len(tc.sags), len(forks))
			}
		})
	}
}

// TestStartingTargetsAreFenrirFit checks that the starting compare and
// coverage queries' targets are Matt's BRP and HandGrip as ridden on his
// Fenrir, from the workshop session, rounded to the 0.1 mm bikegeo displays.
func TestStartingTargetsAreFenrirFit(t *testing.T) {
	fit := measurements.Fenrir2026_11_30().Fit
	compareTarget := query.StartCompare().Target
	coverageTarget := query.StartCoverage().Target
	for _, tc := range []struct {
		name      string
		brp, grip query.TargetPoint
	}{
		{"compare", compareTarget.BRP, compareTarget.Grip},
		{"coverage", coverageTarget.BRP, coverageTarget.Grip},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, target := range []struct {
				name            string
				start, measured pose.Point
			}{
				{"BRP", dynPt(tc.brp.XMm, tc.brp.YMm), fit.BRP},
				{"HandGrip", dynPt(tc.grip.XMm, tc.grip.YMm), fit.HandGrip},
			} {
				if miss := target.measured.Sub(target.start).Norm(); miss > math.Sqrt2*0.05 {
					t.Errorf("starting %s %s target %v is %.3f mm from the measured %v, more than rounding to 0.1 mm", tc.name, target.name, target.start, miss, target.measured)
				}
			}
		})
	}
}

// TestStartingQueryFilesRoundTrip reads each starting query file, encodes it
// as TOML and JSON, and decodes it back unchanged.
func TestStartingQueryFilesRoundTrip(t *testing.T) {
	check := func(name string, want, fromTOML, fromJSON any) {
		t.Helper()
		tree, err := document.ReadFile(filepath.Join("..", "..", "data", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := document.Decode(tree, want); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var tomlBuf bytes.Buffer
		if err := document.Write(&tomlBuf, want); err != nil {
			t.Fatalf("%s: Write TOML: %v", name, err)
		}
		tomlTree, err := document.Read(&tomlBuf)
		if err != nil {
			t.Fatalf("%s: Read TOML: %v", name, err)
		}
		if err := document.Decode(tomlTree, fromTOML); err != nil {
			t.Fatalf("%s: Decode TOML: %v", name, err)
		}
		if !reflect.DeepEqual(fromTOML, want) {
			t.Errorf("%s: file -> struct -> TOML -> struct = %+v, want %+v", name, fromTOML, want)
		}
		var jsonBuf bytes.Buffer
		if err := document.WriteJSON(&jsonBuf, want); err != nil {
			t.Fatalf("%s: WriteJSON: %v", name, err)
		}
		jsonTree, err := document.ReadJSON(&jsonBuf)
		if err != nil {
			t.Fatalf("%s: ReadJSON: %v", name, err)
		}
		if err := document.Decode(jsonTree, fromJSON); err != nil {
			t.Fatalf("%s: Decode JSON: %v", name, err)
		}
		if !reflect.DeepEqual(fromJSON, want) {
			t.Errorf("%s: file -> struct -> JSON -> struct = %+v, want %+v", name, fromJSON, want)
		}
	}
	if _, err := os.Stat(filepath.Join("..", "..", "data", query.StartBikeFile)); err != nil {
		t.Fatal(err)
	}
	check(query.StartBikeFile, &query.Bike{}, &query.Bike{}, &query.Bike{})
	check(query.StartCompareFile, &query.Compare{}, &query.Compare{}, &query.Compare{})
	check(query.StartCoverageFile, &query.Coverage{}, &query.Coverage{}, &query.Coverage{})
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
