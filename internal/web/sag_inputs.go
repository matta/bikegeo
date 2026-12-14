// The fork sag inputs of the /bike and /compare forms: one per fork the query
// evaluates. A /bike input submits a <fork id>:<percent> sag value, and a
// /compare input submits the percent under the fork's dotted sag path.

package web

import (
	"errors"
	"fmt"
	"strings"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/query"
)

type sagInput struct {
	ForkID  string
	Name    string // the input's query key
	Label   string
	Value   string
	Invalid bool
}

// buildSagInputs makes one input per fork. An input echoes the submitted value
// naming its fork when there is one, and otherwise shows the sag in sags.
// invalidFork marks the input of a rejected value.
func buildSagInputs(forks []catalog.ForkOption, submitted []string, sags map[string]float64, invalidFork string) []sagInput {
	inputs := make([]sagInput, 0, len(forks))
	for _, fork := range forks {
		id := fork.ID()
		value := query.SagValue(id, sags[id])
		for _, raw := range submitted {
			if raw = strings.TrimSpace(raw); strings.HasPrefix(raw, id) {
				value = raw
				break
			}
		}
		inputs = append(inputs, sagInput{ForkID: id, Name: query.SagKey, Label: sagInputLabel(fork), Value: value, Invalid: id == invalidFork})
	}
	return inputs
}

// compareSagPath is the dotted path of a fork's sag in a compare query.
func compareSagPath(forkID string) string { return "settings.sag_pct." + forkID }

// compareSagInputs makes one compare input per suspension fork, showing
// value(fork ID). invalid marks the inputs of rejected paths.
func compareSagInputs(value func(forkID string) string, invalid map[string]bool) []sagInput {
	forks := query.SuspensionForks()
	inputs := make([]sagInput, 0, len(forks))
	for _, fork := range forks {
		id := fork.ID()
		inputs = append(inputs, sagInput{
			ForkID:  id,
			Name:    compareSagPath(id),
			Label:   sagInputLabel(fork),
			Value:   value(id),
			Invalid: invalid[compareSagPath(id)],
		})
	}
	return inputs
}

// sagInputLabel names fork, with its rake when the fork comes in several.
func sagInputLabel(fork catalog.ForkOption) string {
	if fork.Fork.IsMultiVariant() {
		return fmt.Sprintf("%s, %s mm rake", fork.Fork.Name, formatTrimmedFloat(fork.Variant.RakeMm))
	}
	return fork.Fork.Name
}

// rejectedSagFork names the fork of a rejected sag value, or "".
func rejectedSagFork(err error) string {
	if sagErr, ok := errors.AsType[*query.SagError](err); ok {
		return sagErr.ForkID
	}
	return ""
}
