// The text inputs of the /bike and /compare forms. Each input is named by its
// field's dotted query path, so one generic description serves every field:
// what the request entered, the raw text of a rejected value, or the value an
// unset field resolves to.

package web

import (
	"maps"
	"net/url"
	"slices"

	"github.com/matta/bikegeo/internal/document"
)

// formField is one text input of a form, named by its dotted path.
type formField struct {
	Name  string
	Value string // the text entered, or the raw text of a rejected value
	// Placeholder is the value an unset field resolves to.
	Placeholder string
	// ResetURL is the page URL without this field, when the URL has it.
	ResetURL string
	Invalid  bool
}

// formValues are what a form's text inputs show.
type formValues struct {
	entered      url.Values
	raw          map[string]string
	placeholders url.Values
}

// newFormValues describes inputs showing entered's values, except that a
// field rejected rejects shows its raw text and is invalid. An unset field
// shows its value in placeholders, which may be nil when no field resolves
// to a value of its own.
func newFormValues(entered url.Values, rejected document.Errors, placeholders url.Values) formValues {
	entered = maps.Clone(entered)
	raw := make(map[string]string, len(rejected))
	for _, fieldErr := range rejected {
		delete(entered, fieldErr.Path)
		raw[fieldErr.Path] = fieldErr.Raw
	}
	return formValues{entered: entered, raw: raw, placeholders: placeholders}
}

// field describes the input for the dotted path.
func (v formValues) field(path string) formField {
	f := formField{Name: path, Value: v.entered.Get(path)}
	if text, ok := v.raw[path]; ok {
		f.Value, f.Invalid = text, true
	} else if f.Value == "" {
		f.Placeholder = v.placeholders.Get(path)
	}
	return f
}

// rejectedPaths returns the rejected fields' paths in order.
func (v formValues) rejectedPaths() []string { return slices.Sorted(maps.Keys(v.raw)) }
