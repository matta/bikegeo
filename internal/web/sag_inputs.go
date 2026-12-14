// The fork sag inputs of the /bike and /compare forms: one per fork the query
// evaluates, each submitting the percent under the fork's dotted sag path.

package web

import (
	"fmt"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/query"
)

type sagInput struct {
	ForkID string
	Label  string
	formField
}

// compareSagPath is the dotted path of a fork's sag in a compare query.
func compareSagPath(forkID string) string { return "settings.sag_pct." + forkID }

// compareSagInputs makes one compare input per suspension fork, showing what
// values gives its sag path.
func compareSagInputs(values formValues) []sagInput {
	forks := query.SuspensionForks()
	inputs := make([]sagInput, 0, len(forks))
	for _, fork := range forks {
		id := fork.ID()
		inputs = append(inputs, sagInput{ForkID: id, Label: sagInputLabel(fork), formField: values.field(compareSagPath(id))})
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
