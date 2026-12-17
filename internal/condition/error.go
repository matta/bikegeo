// The errors Parse returns. One type covers them all, because every mistake in
// a condition is a problem at a place in its text.

package condition

import (
	"fmt"
	"strings"
)

// Problem is the kind of mistake Parse found.
type Problem string

const (
	// UnexpectedText is text that can't follow what comes before it, or a
	// condition that ends too soon.
	UnexpectedText Problem = "unexpected_text"
	// UnterminatedText is text with no closing quote.
	UnterminatedText Problem = "unterminated_text"
	// InvalidNumber starts like a number but isn't one, such as 60mm.
	InvalidNumber Problem = "invalid_number"
	// Unsupported is something SQL has and this package doesn't, such as
	// arithmetic.
	Unsupported Problem = "unsupported"
	// UnknownColumn is a name that no column has.
	UnknownColumn Problem = "unknown_column"
	// ValueAlone is a number or text used as if it were a condition.
	ValueAlone Problem = "value_alone"
	// NoColumn is a test of fixed values only, which is the same for every row.
	NoColumn Problem = "no_column"
	// ComparedWithNull is null used as a value, where SQL would match nothing.
	ComparedWithNull Problem = "compared_with_null"
	// ComparedYesNo is a yes-or-no column, true, or false used as a value.
	ComparedYesNo Problem = "compared_yes_no"
	// MismatchedTypes is a number compared with text.
	MismatchedTypes Problem = "mismatched_types"
	// MismatchedQuantities is a number column compared with one that measures
	// something else.
	MismatchedQuantities Problem = "mismatched_quantities"
	// UnknownValue is text that the column it is compared with can never equal.
	UnknownValue Problem = "unknown_value"
	// EmptyList is "in" with nothing between its parentheses.
	EmptyList Problem = "empty_list"
	// UpsideDownRange is "between" with the larger number first, where SQL would
	// match nothing.
	UpsideDownRange Problem = "upside_down_range"
)

// Error is the first mistake in a condition.
type Error struct {
	Problem Problem
	// Offset is where the mistake starts, in bytes from the start of the text.
	// It is the length of the text when the condition ends too soon.
	Offset int
	// Suggestion is the column name or allowed value closest to the unknown one,
	// without quotes. It is empty when none is close and for any other problem.
	Suggestion string
	message    string
}

func (e *Error) Error() string {
	return fmt.Sprintf("at offset %d: %s", e.Offset, e.message)
}

func newError(problem Problem, offset int, format string, arguments ...any) *Error {
	return &Error{Problem: problem, Offset: offset, message: fmt.Sprintf(format, arguments...)}
}

func unknownColumn(name token, columns []string) error {
	hint := "; if"
	suggestion := nearest(name.source, columns)
	if suggestion != "" {
		hint = "; did you mean " + suggestion + "? If"
	}
	err := newError(UnknownColumn, name.offset,
		"no column is named %s%s it is text, put it in single quotes", name.source, hint)
	err.Suggestion = suggestion
	return err
}

// maxListedValues is the longest list of allowed values worth printing whole.
const maxListedValues = 10

func unknownValue(column string, offset int, text string, allowed []string) error {
	hint := ""
	suggestion := nearest(text, allowed)
	if suggestion != "" {
		hint = "; did you mean " + quote(suggestion) + "?"
	} else if len(allowed) <= maxListedValues {
		quoted := make([]string, len(allowed))
		for i, value := range allowed {
			quoted[i] = quote(value)
		}
		hint = "; its values are " + strings.Join(quoted, ", ")
	}
	err := newError(UnknownValue, offset, "%s is never %s%s", column, quote(text), hint)
	err.Suggestion = suggestion
	return err
}

// quote writes text as a condition would.
func quote(text string) string {
	return "'" + strings.ReplaceAll(text, "'", "''") + "'"
}
