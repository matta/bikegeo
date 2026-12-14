package querytest_test

import (
	"errors"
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

// TestCoverageWithEvaluatedSags checks that the coverage helper keeps the
// entry sag of exactly the suspension forks the filter keeps plus the
// anchor's, so the query resolves.
func TestCoverageWithEvaluatedSags(t *testing.T) {
	entry := entrySags(t)
	for _, tc := range []struct {
		name   string
		filter []string
		anchor document.Optional[query.CoverageAnchor]
		want   []string
	}{
		{name: "no filter keeps every entry sag", want: keys(entry)},
		{name: "a variant filter keeps that variant's", filter: []string{"sid_d1_110"}, want: []string{"sid_d1_110"}},
		{name: "a rigid filter keeps none", filter: []string{"rigid"}},
		{
			name:   "an anchor keeps its fork's",
			filter: []string{"rigid"},
			anchor: document.Some(query.CoverageAnchor{Frame: "otso-fenrir-stainless-rear", Size: "L", Fork: "sid_d1_110"}),
			want:   []string{"sid_d1_110"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := querytest.CoverageEntry()
			q.Filter.Fork = tc.filter
			q.Anchor = tc.anchor
			got := querytest.CoverageWithEvaluatedSags(q).Settings.SagPct
			want := make(map[string]float64, len(tc.want))
			for _, id := range tc.want {
				want[id] = entry[id]
			}
			if !maps.Equal(got, want) {
				t.Errorf("sags = %v, want %v", got, want)
			}
			querytest.MustResolveCoverage(t, q)
		})
	}
}

// TestCoverageWithEvaluatedSagsLeavesOtherSags checks that the coverage
// helper keeps a sag that names no entry suspension fork, so Resolve still
// rejects it, and leaves the sags of a query whose filter is rejected.
func TestCoverageWithEvaluatedSagsLeavesOtherSags(t *testing.T) {
	q := querytest.CoverageEntry()
	q.Filter.Fork = []string{"rigid"}
	q.Settings.SagPct = map[string]float64{"nope": 20}
	_, err := querytest.CoverageWithEvaluatedSags(q).Resolve()
	if errs, ok := errors.AsType[document.Errors](err); !ok || !hasPath(errs, "settings.sag_pct.nope") {
		t.Errorf("Resolve error = %v, want one at settings.sag_pct.nope", err)
	}

	q = querytest.CoverageEntry()
	q.Filter.Fork = []string{"no-such-fork"}
	if got := querytest.CoverageWithEvaluatedSags(q).Settings.SagPct; !maps.Equal(got, entrySags(t)) {
		t.Errorf("sags with a rejected filter = %v, want the entry's %v", got, entrySags(t))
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
