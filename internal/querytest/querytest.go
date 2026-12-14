// Package querytest builds complete test queries from the starting queries,
// so a test states only the fields it is about.
package querytest

import (
	"errors"
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/matta/bikegeo/internal/document"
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
