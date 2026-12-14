// Package querytest completes test queries with the settings web entry links
// submit, so a test states only the keys it is about.
package querytest

import (
	"errors"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/query"
)

// Bike parses q as /bike does, for WithEntrySettings.
func Bike(q url.Values) error {
	_, err := query.ParseBike(q)
	return err
}

// CompareValues returns the dotted compare query web entry links open, with
// each key overrides sets replacing the entry's values. A blank override
// leaves the key absent.
func CompareValues(overrides url.Values) url.Values {
	out := document.Flatten(query.CompareEntry())
	for key, values := range overrides {
		out[key] = slices.Clone(values)
	}
	return out
}

// CoverageEntry returns a complete coverage query: the compare entry's seatpost,
// targets, and settings, with no filter, anchor, or landmarks.
func CoverageEntry() query.Coverage {
	entry := query.CompareEntry()
	return query.Coverage{Build: entry.Build, Target: entry.Target, Settings: entry.Settings}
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

// WithEntrySettings returns a copy of q with the entry grip oval, when q sets
// no grip oval key, and the entry sag of every fork parse evaluates that q's
// sag values do not name. Values q sets itself are kept, right or wrong.
func WithEntrySettings(q url.Values, parse func(url.Values) error) url.Values {
	out := maps.Clone(q)
	if out == nil {
		out = url.Values{}
	}
	entry := query.EntryValues()
	if !slices.ContainsFunc(slices.Collect(maps.Keys(out)), func(key string) bool {
		return strings.HasPrefix(key, "grip_oval_")
	}) {
		for key, values := range entry {
			if key != query.SagKey {
				out[key] = slices.Clone(values)
			}
		}
	}
	own := slices.Clone(out[query.SagKey])
	var added []string
	for _, value := range entry[query.SagKey] {
		id, _, _ := strings.Cut(value, ":")
		if !slices.ContainsFunc(own, func(o string) bool { return strings.HasPrefix(o, id+":") }) {
			added = append(added, value)
		}
	}
	// Drop the added sags of forks the query turns out not to evaluate.
	for {
		if values := slices.Concat(own, added); len(values) > 0 {
			out[query.SagKey] = values
		} else {
			out.Del(query.SagKey)
		}
		var sagErr *query.SagError
		if !errors.As(parse(out), &sagErr) {
			return out
		}
		i := slices.IndexFunc(added, func(value string) bool { return strings.HasPrefix(value, sagErr.ForkID+":") })
		if i < 0 {
			return out
		}
		added = slices.Delete(added, i, i+1)
	}
}

// EntrySags returns the entry seated sag of every suspension fork, by fork ID,
// for tests that build compare requests directly.
func EntrySags() map[string]float64 {
	sags := make(map[string]float64)
	for _, value := range query.EntryValues()[query.SagKey] {
		id, raw, _ := strings.Cut(value, ":")
		pct, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			panic(err)
		}
		sags[id] = pct
	}
	return sags
}
