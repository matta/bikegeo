// The fork sag inputs shared by the /bike and /compare forms: one per fork the
// query evaluates, each submitting a <fork id>:<percent> sag value.

package web

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/query"
)

type sagInput struct {
	ForkID  string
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
		label := fork.Fork.Name
		if fork.Fork.IsMultiVariant() {
			label = fmt.Sprintf("%s, %s mm rake", label, formatTrimmedFloat(fork.Variant.RakeMm))
		}
		inputs = append(inputs, sagInput{ForkID: id, Label: label, Value: value, Invalid: id == invalidFork})
	}
	return inputs
}

// entrySagInputs echoes a rejected compare query's sag values, with the entry
// value for each fork it did not name, so submitting the form completes it.
func entrySagInputs(submitted []string, invalidFork string) []sagInput {
	entry := query.EntryValues()[query.SagKey]
	return buildSagInputs(query.SuspensionForks(), append(slices.Clone(submitted), entry...), nil, invalidFork)
}

// rejectedSagFork names the fork of a rejected sag value, or "".
func rejectedSagFork(err error) string {
	if sagErr, ok := errors.AsType[*query.SagError](err); ok {
		return sagErr.ForkID
	}
	return ""
}
