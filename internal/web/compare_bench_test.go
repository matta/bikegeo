package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/matta/bikegeo/internal/query"
)

// benchmarkCase names one page request a benchmark measures.
type benchmarkCase struct {
	name   string
	target string
}

// comparePageCases are the / requests BenchmarkComparePage measures.
var comparePageCases = []benchmarkCase{
	{"start", comparePath(query.StartCompare())},
}

// bikePageCases are the /bike requests BenchmarkBikePage measures.
var bikePageCases = []benchmarkCase{
	{"default", bikePath(query.StartBike())},
	{"all_forks", bikePath(bikeWith(func(q *query.Bike) { q.Settings.ForkOptions = query.ForkOptionsAll }))},
}

// TestBenchmarkPagesServeOK checks that every benchmarked request succeeds,
// since a benchmark only runs under -bench and would otherwise measure an
// error page or fail unnoticed.
func TestBenchmarkPagesServeOK(t *testing.T) {
	for _, c := range append(comparePageCases, bikePageCases...) {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, c.target, nil)
			req.Host = "127.0.0.1:8080"
			rec := httptest.NewRecorder()
			NewHandler().ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Errorf("GET %s: status %d, want 200", c.target, rec.Code)
			}
		})
	}
}

// BenchmarkComparePage measures a full / request: query parsing, compare
// ranking, view building, and template rendering. `make profile` runs it with
// CPU and memory profiles; plain `go test ./...` skips benchmarks.
func BenchmarkComparePage(b *testing.B) {
	for _, c := range comparePageCases {
		b.Run(c.name, func(b *testing.B) {
			benchmarkPage(b, c.target)
		})
	}
}

// BenchmarkBikePage measures a full /bike request across default and all-options fitting.
func BenchmarkBikePage(b *testing.B) {
	for _, c := range bikePageCases {
		b.Run(c.name, func(b *testing.B) {
			benchmarkPage(b, c.target)
		})
	}
}

func benchmarkPage(b *testing.B, target string) {
	b.Helper()
	h := NewHandler()
	b.ReportAllocs()
	for b.Loop() {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.Host = "127.0.0.1:8080"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("GET %s: status %d", target, rec.Code)
		}
		b.SetBytes(int64(rec.Body.Len()))
	}
}
