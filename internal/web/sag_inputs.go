// The fork sag inputs of the /bike and /compare forms: one per fork the query
// evaluates, each submitting the percent under the fork's dotted sag path.

package web

import (
	"fmt"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/query"
)

type sagInput struct {
	ForkID  string
	Name    string // the input's dotted path
	Label   string
	Value   string
	Invalid bool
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
