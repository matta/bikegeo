package query_test

import (
	"bytes"
	"testing"

	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

type bikeBenchCase struct {
	name string
	tree map[string]any
}

func bikeBenchmarkCases(tb testing.TB) []bikeBenchCase {
	tb.Helper()
	allForks := query.StartBike()
	allForks.Settings.ForkOptions = query.ForkOptionsAll
	queries := []struct {
		name  string
		query query.Bike
	}{
		{"default", querytest.BikeWithEntrySags(query.StartBike())},
		{"all_forks", querytest.BikeWithEntrySags(allForks)},
	}
	cases := make([]bikeBenchCase, len(queries))
	for i, tc := range queries {
		var buf bytes.Buffer
		if err := document.Write(&buf, tc.query); err != nil {
			tb.Fatalf("%s: Write: %v", tc.name, err)
		}
		tree, err := document.Read(&buf)
		if err != nil {
			tb.Fatalf("%s: Read: %v", tc.name, err)
		}
		cases[i] = bikeBenchCase{name: tc.name, tree: tree}
	}
	return cases
}

// TestBenchmarkBikeSucceeds checks that every benchmarked bike query resolves
// and evaluates cleanly, since plain `go test ./...` skips benchmarks.
func TestBenchmarkBikeSucceeds(t *testing.T) {
	for _, tc := range bikeBenchmarkCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			resolved, err := query.ResolveBike(tc.tree)
			if err != nil {
				t.Fatalf("ResolveBike: %v", err)
			}
			res, err := resolved.Evaluate(query.RankedBuildLimit)
			if err != nil {
				t.Fatalf("Evaluate: %v", err)
			}
			if res.Builds == nil || len(res.Builds.Builds) == 0 {
				t.Fatal("expected ranked builds")
			}
		})
	}
}

// BenchmarkBike measures single-bike resolution and evaluation across default
// and all-fork options against phase 6a's 100 ms target.
func BenchmarkBike(b *testing.B) {
	for _, tc := range bikeBenchmarkCases(b) {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				resolved, err := query.ResolveBike(tc.tree)
				if err != nil {
					b.Fatal(err)
				}
				res, err := resolved.Evaluate(query.RankedBuildLimit)
				if err != nil {
					b.Fatal(err)
				}
				if res.Builds == nil || len(res.Builds.Builds) == 0 {
					b.Fatal("expected ranked builds")
				}
			}
		})
	}
}
