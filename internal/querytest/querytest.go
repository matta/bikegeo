// Package querytest builds complete test queries from the starting queries,
// so a test states only the fields it is about.
package querytest

import (
	"errors"
	"maps"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/query"
)

// BikeValues returns the dotted starting /bike query, with the entry seated
// sag of every suspension fork, and each key overrides sets replacing its
// values. A blank override leaves the key absent. On /bike a sag for a fork
// the query does not evaluate is unused, so a test that names another fork
// needs no sag of its own.
func BikeValues(overrides url.Values) url.Values {
	out := document.Flatten(query.StartBike())
	for id, pct := range EntrySags() {
		out.Set("settings.sag_pct."+id, query.FormatFloat(pct))
	}
	for key, values := range overrides {
		out[key] = slices.Clone(values)
	}
	return out
}

// ResolveBike resolves BikeValues(overrides) and reports every rejected
// field, by dotted path, as document.Errors.
func ResolveBike(overrides url.Values) (query.ResolvedBike, error) {
	tree, err := document.Unflatten(BikeValues(overrides))
	if err != nil {
		return query.ResolvedBike{}, err
	}
	return query.ResolveBike(tree)
}

// CompareValues returns the dotted starting compare query, with each key
// overrides sets replacing its values. A blank override leaves the key
// absent.
func CompareValues(overrides url.Values) url.Values {
	out := document.Flatten(query.StartCompare())
	for key, values := range overrides {
		out[key] = slices.Clone(values)
	}
	return out
}

// CoverageEntry returns a complete coverage query: the starting compare
// query's seatpost, targets, and settings, with no filter, anchor, or
// landmarks.
func CoverageEntry() query.Coverage {
	entry := query.StartCompare()
	return query.Coverage{Build: entry.Build, Target: entry.Target.Nominal(), Settings: entry.Settings}
}

// CoverageValues returns the dotted coverage query CoverageEntry encodes, with
// each key overrides sets replacing the entry's values. A blank override
// leaves the key absent. The entry's seated sag of a fork the overridden query
// does not evaluate is dropped, so a test names only the sags it is about.
func CoverageValues(overrides url.Values) url.Values {
	out := document.Flatten(CoverageEntry())
	for key, values := range overrides {
		out[key] = slices.Clone(values)
	}
	for {
		tree, err := document.Unflatten(out)
		if err != nil {
			return out
		}
		_, err = query.ResolveCoverage(tree)
		errs, ok := errors.AsType[document.Errors](err)
		if !ok {
			return out
		}
		dropped := false
		for _, fieldErr := range errs {
			if _, own := overrides[fieldErr.Path]; own || !strings.HasPrefix(fieldErr.Path, "settings.sag_pct.") ||
				!strings.Contains(fieldErr.Error(), "takes no sag") && !strings.Contains(fieldErr.Error(), "does not evaluate") {
				continue
			}
			delete(out, fieldErr.Path)
			dropped = true
		}
		if !dropped {
			return out
		}
	}
}

// ResolveCoverage resolves CoverageValues(overrides) and reports every
// rejected field, by dotted path, as document.Errors.
func ResolveCoverage(overrides url.Values) (query.ResolvedCoverage, error) {
	tree, err := document.Unflatten(CoverageValues(overrides))
	if err != nil {
		return query.ResolvedCoverage{}, err
	}
	return query.ResolveCoverage(tree)
}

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
// CoverageEntry, which has every entry sag, and narrow the filter or set an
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
	probe := CoverageEntry()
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
