// Package querytest builds complete test queries from the starting queries,
// so a test states only the fields it is about.
package querytest

import (
	"errors"
	"maps"
	"strings"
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

// CoverageWithEvaluatedSags returns q without the sag of each entry suspension
// fork (EntrySags) that q does not evaluate, since a coverage query rejects a
// sag for a fork it does not evaluate. A test can then start from
// StartCoverage, which has every entry sag, and narrow the filter or set an
// anchor without trimming sags. Sags of other fork IDs are kept for Resolve to
// reject, and a query whose filter or anchor is rejected, which leaves its
// sags unchecked, is returned unchanged. A test of the rejection of a
// suspension fork's sag the query does not evaluate resolves q directly.
func CoverageWithEvaluatedSags(q query.Coverage) query.Coverage {
	evaluated, ok := coverageSagForks(q)
	if !ok {
		return q
	}
	sags := maps.Clone(q.Settings.SagPct)
	for id := range EntrySags() {
		if !evaluated[id] {
			delete(sags, id)
		}
	}
	q.Settings.SagPct = sags
	return q
}

// coverageSagForks returns the IDs of the suspension forks q evaluates, which
// are the forks a coverage query needs a sag for. ok is false when q's filter
// or anchor is rejected, which leaves the forks undetermined. They follow from
// the filter and the anchor alone, so a probe that keeps those and gives no
// sags is rejected exactly at the sag path of each evaluated fork.
func coverageSagForks(q query.Coverage) (evaluated map[string]bool, ok bool) {
	probe := query.StartCoverage()
	probe.Filter, probe.Anchor = q.Filter, q.Anchor
	probe.Settings.SagPct = nil
	_, err := probe.Resolve()
	evaluated = map[string]bool{}
	if err == nil {
		return evaluated, true
	}
	errs, isFieldErrs := errors.AsType[document.Errors](err)
	if !isFieldErrs {
		return nil, false
	}
	for _, fieldErr := range errs {
		id, isSag := strings.CutPrefix(fieldErr.Path, sagPctPrefix)
		if !isSag {
			return nil, false
		}
		evaluated[id] = true
	}
	return evaluated, true
}

// sagPctPrefix starts the dotted path of each fork's seated sag.
const sagPctPrefix = "settings.sag_pct."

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

// MustResolveCoverage resolves CoverageWithEvaluatedSags(q), failing t with
// the resolved query's dotted form, to paste into the browser or CLI, when it
// is rejected.
func MustResolveCoverage(t testing.TB, q query.Coverage) query.ResolvedCoverage {
	t.Helper()
	q = CoverageWithEvaluatedSags(q)
	c, err := q.Resolve()
	if err != nil {
		t.Fatalf("resolve coverage query %s: %v", document.Flatten(q).Encode(), err)
	}
	return c
}
