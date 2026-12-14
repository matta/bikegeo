package querytest_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

// TestBikeWithEntrySags checks that the bike helper gives every suspension
// fork the query leaves without a sag its entry sag, and keeps a sag the query
// sets.
func TestBikeWithEntrySags(t *testing.T) {
	const fork = "sid_d1_110"
	entry := entrySags(t)
	if _, ok := entry[fork]; !ok {
		t.Fatalf("entry sags %v have no %s", entry, fork)
	}
	own := entry[fork] + 7
	q := query.StartBike()
	q.Settings.SagPct = map[string]float64{fork: own}

	got := querytest.BikeWithEntrySags(q).Settings.SagPct

	want := maps.Clone(entry)
	want[fork] = own
	if !maps.Equal(got, want) {
		t.Errorf("sags = %v, want %v", got, want)
	}
	if len(q.Settings.SagPct) != 1 {
		t.Errorf("the query's own sags changed to %v", q.Settings.SagPct)
	}
}

func entrySags(t *testing.T) map[string]float64 {
	t.Helper()
	sags := querytest.EntrySags()
	if len(sags) == 0 {
		t.Fatal("no entry sags")
	}
	return sags
}

func keys(m map[string]float64) []string {
	return slices.Collect(maps.Keys(m))
}

func hasPath(errs document.Errors, path string) bool {
	_, ok := errs.Paths()[path]
	return ok
}
