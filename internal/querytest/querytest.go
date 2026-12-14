// Package querytest builds complete test queries from the starting queries,
// so a test states only the fields it is about.
package querytest

import (
	"maps"
	"testing"

	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/query"
)

// EntrySags returns the starting compare query's seated sag of every
// suspension fork, by fork ID, for tests that build requests directly.
func EntrySags() map[string]float64 {
	return maps.Clone(query.StartCompare().Settings.SagPct)
}

// IdmatchTargets returns the BRP and HandGrip of the idmatch fit-jig session
// (measurements.IdmatchJig) as query targets, the targets before the Fenrir
// survey that some tests' settings were chosen for.
func IdmatchTargets() query.NominalTarget {
	jig := measurements.IdmatchJig()
	return query.NominalTarget{
		BRP:  query.TargetPoint{XMm: jig.BRP.X(), YMm: jig.BRP.Y()},
		Grip: query.TargetPoint{XMm: jig.HandGrip.X(), YMm: jig.HandGrip.Y()},
	}
}

// BikeWithEntrySags returns q with the entry seated sag (EntrySags) of every
// suspension fork q does not give a sag itself. On /bike a sag for a fork the
// query does not evaluate is unused, so a test that names any fork needs no
// sag of its own, and a sag q sets is kept.
func BikeWithEntrySags(q query.Bike) query.Bike {
	sags := maps.Clone(q.Settings.SagPct)
	if sags == nil {
		sags = map[string]float64{}
	}
	for id, pct := range EntrySags() {
		if _, set := sags[id]; !set {
			sags[id] = pct
		}
	}
	q.Settings.SagPct = sags
	return q
}

// MustResolveBike resolves BikeWithEntrySags(q), failing t with the resolved
// query's dotted form, to paste into the browser or CLI, when it is rejected.
func MustResolveBike(t testing.TB, q query.Bike) query.ResolvedBike {
	t.Helper()
	q = BikeWithEntrySags(q)
	b, err := q.Resolve()
	if err != nil {
		t.Fatalf("resolve bike query %s: %v", document.Flatten(q).Encode(), err)
	}
	return b
}

// MustResolveCompare resolves q, failing t with its dotted form, to paste into
// the browser or CLI, when it is rejected. A compare query evaluates every
// suspension fork, so it needs no sag rule.
func MustResolveCompare(t testing.TB, q query.Compare) query.ResolvedCompare {
	t.Helper()
	c, err := q.Resolve()
	if err != nil {
		t.Fatalf("resolve compare query %s: %v", document.Flatten(q).Encode(), err)
	}
	return c
}

// MustResolveCoverage resolves q, failing t with
// the resolved query's dotted form, to paste into the browser or CLI, when it
// is rejected.
func MustResolveCoverage(t testing.TB, q query.Coverage) query.ResolvedCoverage {
	t.Helper()
	c, err := q.Resolve()
	if err != nil {
		t.Fatalf("resolve coverage query %s: %v", document.Flatten(q).Encode(), err)
	}
	return c
}
