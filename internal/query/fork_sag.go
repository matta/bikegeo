// The seated sag setting: its repeatable query key, which forks each query
// needs it for, and the values web entry links and forms submit for it.

package query

import (
	"fmt"
	"slices"
	"strings"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/parts"
)

const (
	// SagKey repeats, once per suspension fork, as <fork id>:<percent>.
	SagKey = "sag"
	// prevSagForkKey repeats once for each fork the /bike form showed a sag
	// input for, so a manual switch can tell which forks are newly evaluated.
	prevSagForkKey = "prev_sag_fork"
)

// SagError identifies the fork a rejected or missing sag value names.
type SagError struct {
	ForkID string
	Err    error
}

func (e *SagError) Error() string { return e.Err.Error() }
func (e *SagError) Unwrap() error { return e.Err }

func sagError(forkID, format string, args ...any) error {
	return &InputError{Field: SagKey, Err: &SagError{ForkID: forkID, Err: fmt.Errorf(format, args...)}}
}

// SagValue encodes one fork's sag as a sag query value.
func SagValue(forkID string, pct float64) string {
	return forkID + ":" + FormatFloat(pct)
}

// entrySagPct is the seated sag web entry links submit for a suspension fork:
// the value riders typically run on its travel. No parser applies it to a
// query that omits the sag.
func entrySagPct(travel parts.ForkTravel) float64 {
	switch travel {
	case parts.Travel100, parts.Travel110:
		return 15
	case parts.Travel120:
		return 20
	case parts.Travel130:
		return 25
	case parts.TravelRigid:
	}
	panic(fmt.Sprintf("query: no entry sag for %v travel", travel))
}

func entrySagValue(fork catalog.ForkOption) string {
	return SagValue(fork.ID(), entrySagPct(fork.Fork.Travel))
}

// SuspensionForks returns every suspension fork some catalog frame offers, in
// catalog order: the forks a compare query needs a sag for.
func SuspensionForks() []catalog.ForkOption {
	offered := make(map[string]bool)
	for _, frame := range catalog.Frames() {
		for _, opt := range frame.ForkOptions() {
			offered[opt.ID()] = true
		}
	}
	var out []catalog.ForkOption
	for _, fork := range catalog.Forks() {
		if !fork.Travel.IsSuspension() {
			continue
		}
		for _, variant := range fork.Variants {
			if offered[fork.VariantID(variant)] {
				out = append(out, catalog.ForkOption{Fork: fork, Variant: variant})
			}
		}
	}
	return out
}

func isRigidForkID(id string) bool {
	return slices.ContainsFunc(catalog.Forks(), func(fork catalog.Fork) bool {
		return !fork.Travel.IsSuspension() && slices.ContainsFunc(fork.Variants, func(v catalog.ForkVariant) bool {
			return fork.VariantID(v) == id
		})
	})
}

func containsForkID(forks []catalog.ForkOption, id string) bool {
	return slices.ContainsFunc(forks, func(fork catalog.ForkOption) bool { return fork.ID() == id })
}

// parseSagValue splits one sag value into its fork ID and percentage.
func parseSagValue(raw string) (id string, pct float64, err error) {
	id, rawPct, found := strings.Cut(strings.TrimSpace(raw), ":")
	if !found || id == "" {
		return id, 0, sagError(id, "sag must be <fork id>:<percent>, got %q", raw)
	}
	pct, ok := parseFiniteFloat(rawPct)
	if !ok || pct < 0 || pct > 100 {
		return id, 0, sagError(id, "sag percent must be a number in [0, 100], got %q", raw)
	}
	return id, pct, nil
}

// parseForkSags reads the required sag of each suspension fork in evaluated,
// keyed by fork ID. A value naming any other fork is an error. Blank values
// count as absent. Every rejection is an *InputError for the sag key.
func parseForkSags(values []string, evaluated []catalog.ForkOption) (map[string]float64, error) {
	sags := make(map[string]float64, len(evaluated))
	for _, raw := range values {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		id, pct, err := parseSagValue(raw)
		if err != nil {
			return nil, err
		}
		if !containsForkID(evaluated, id) {
			if isRigidForkID(id) {
				return nil, sagError(id, "sag %q names rigid fork %q, which takes no sag", raw, id)
			}
			return nil, sagError(id, "sag %q names a fork this query does not evaluate", raw)
		}
		if _, repeated := sags[id]; repeated {
			return nil, sagError(id, "sag %q repeats fork %q", raw, id)
		}
		sags[id] = pct
	}
	for _, fork := range evaluated {
		if _, ok := sags[fork.ID()]; !ok {
			return nil, sagError(fork.ID(), "suspension fork %q needs a seated sag; add sag=%s:<percent>", fork.ID(), fork.ID())
		}
	}
	return sags, nil
}

// sagCompletion rewrites the submitted sag values of a web request before they
// are parsed strictly.
type sagCompletion func(submitted []string, evaluated []catalog.ForkOption) []string

// switchSags follows a manual switch on the /bike form, whose inputs were for
// the forks in shown: it drops the values of shown forks no longer evaluated
// and submits the entry value for newly evaluated ones. Everything else is left
// for the parser to judge.
func switchSags(shown []string) sagCompletion {
	return func(submitted []string, evaluated []catalog.ForkOption) []string {
		var out, named []string
		for _, raw := range submitted {
			id, _, found := strings.Cut(strings.TrimSpace(raw), ":")
			if found && slices.Contains(shown, id) && !containsForkID(evaluated, id) {
				continue
			}
			out, named = append(out, raw), append(named, id)
		}
		for _, fork := range evaluated {
			if !slices.Contains(shown, fork.ID()) && !slices.Contains(named, fork.ID()) {
				out = append(out, entrySagValue(fork))
			}
		}
		return out
	}
}

// entrySags keeps each usable submitted value and submits the entry value for
// every other evaluated fork.
func entrySags(submitted []string, evaluated []catalog.ForkOption) []string {
	var out, named []string
	for _, raw := range submitted {
		id, _, err := parseSagValue(raw)
		if err == nil && containsForkID(evaluated, id) && !slices.Contains(named, id) {
			out, named = append(out, raw), append(named, id)
		}
	}
	for _, fork := range evaluated {
		if !slices.Contains(named, fork.ID()) {
			out = append(out, entrySagValue(fork))
		}
	}
	return out
}
