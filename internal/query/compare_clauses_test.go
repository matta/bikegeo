package query_test

import (
	"testing"

	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

// BenchmarkSelectCompareSetups runs the starting compare query's setups
// (about 3 million) through the enumeration and the clauses on one thread. The
// target is 1 second.
func BenchmarkSelectCompareSetups(b *testing.B) {
	resolved := querytest.MustResolveCompare(b, query.StartCompare())
	b.ReportAllocs()
	for b.Loop() {
		placed, err := query.SelectCompareSetups(resolved.Request, resolved.Clauses)
		if err != nil {
			b.Fatal(err)
		}
		if len(placed) == 0 {
			b.Fatal("no rows kept")
		}
	}
}
