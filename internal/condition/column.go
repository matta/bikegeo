// Columns are the named values a condition can test. Each wraps a clause.Column
// with what only a condition needs: the value itself, what a number measures,
// and which texts are possible.

package condition

import (
	"fmt"
	"slices"
	"strings"

	"github.com/matta/bikegeo/internal/clause"
)

// Column is a column a condition can name. It also holds the clause.Column that
// orders and groups rows by the same value, so one list of columns serves every
// clause. Build one with NewNumberColumn, NewTextColumn, or NewYesNoColumn.
type Column[Row any] struct {
	// ordering is unexported so that only a constructor can set it, from the
	// same function as read. Otherwise a query could filter on one value and
	// order by another.
	ordering clause.Column[Row]
	read     reader[Row]
	quantity Quantity
	allowed  []string
}

// Quantity is a label for what a number measures, such as "length". Two number
// columns compare only when their quantities are equal, so two kinds of angle
// that should never be compared need different ones.
type Quantity string

// reader reads one type of value from a row. Only the field for that type is
// set.
type reader[Row any] struct {
	number func(*Row) clause.Optional[float64]
	text   func(*Row) clause.Optional[string]
	yesNo  func(*Row) clause.Optional[bool]
}

func (r reader[Row]) valid() bool {
	return r.number != nil || r.text != nil || r.yesNo != nil
}

func (r reader[Row]) missing(row *Row) bool {
	var present bool
	switch {
	case r.number != nil:
		_, present = r.number(row).Get()
	case r.text != nil:
		_, present = r.text(row).Get()
	default:
		_, present = r.yesNo(row).Get()
	}
	return !present
}

// typeName names the type of value for an error message.
func (r reader[Row]) typeName() string {
	switch {
	case r.number != nil:
		return "a number"
	case r.text != nil:
		return "text"
	default:
		return "yes or no"
	}
}

// NewNumberColumn returns a column of numbers that measure quantity, which must
// not be empty. read returns a row's value, or Missing.
func NewNumberColumn[Row any](name string, quantity Quantity, read func(*Row) clause.Optional[float64]) Column[Row] {
	if quantity == "" {
		panic(fmt.Sprintf("condition: number column %q needs a quantity", name))
	}
	return Column[Row]{
		ordering: clause.NewNumberColumn(name, read),
		read:     reader[Row]{number: read},
		quantity: quantity,
	}
}

// NewTextColumn returns a column of text. allowed lists every value the column
// can have, so that a test for any other is an error, and is empty when any text
// is possible. read returns a row's value, or Missing.
func NewTextColumn[Row any](name string, allowed []string, read func(*Row) clause.Optional[string]) Column[Row] {
	return Column[Row]{
		ordering: clause.NewTextColumn(name, read),
		read:     reader[Row]{text: read},
		allowed:  slices.Clone(allowed),
	}
}

// NewYesNoColumn returns a column of yes-or-no values, which is a condition by
// itself. read returns a row's value, or Missing.
func NewYesNoColumn[Row any](name string, read func(*Row) clause.Optional[bool]) Column[Row] {
	return Column[Row]{
		ordering: clause.NewYesNoColumn(name, read),
		read:     reader[Row]{yesNo: read},
	}
}

// Name returns the name a condition refers to the column by.
func (c Column[Row]) Name() string { return c.ordering.Name() }

// ClauseColumn returns the column that orders and groups rows by the value a
// condition tests.
func (c Column[Row]) ClauseColumn() clause.Column[Row] { return c.ordering }

// Columns are all the columns a condition may name. Build one with NewColumns.
type Columns[Row any] struct {
	columns []Column[Row]
}

// NewColumns returns the given columns as one list. It panics on a column that no
// constructor built, and on a name that is repeated or that a condition could not
// refer to: a keyword in any case, or a name that is not letters, digits,
// underscores, and dots starting with a letter or underscore.
func NewColumns[Row any](columns ...Column[Row]) Columns[Row] {
	var list Columns[Row]
	for i, column := range columns {
		if !column.read.valid() {
			panic(fmt.Sprintf("condition: column %d must come from a column constructor", i))
		}
		name := column.Name()
		if word := scan(name, 0); word.kind != wordToken || word.source != name {
			panic(fmt.Sprintf("condition: a condition can't refer to a column named %q", name))
		}
		if _, repeated := list.find(name); repeated {
			panic(fmt.Sprintf("condition: two columns are named %q", name))
		}
		list.columns = append(list.columns, column)
	}
	return list
}

func (c Columns[Row]) find(name string) (Column[Row], bool) {
	for _, column := range c.columns {
		if column.Name() == name {
			return column, true
		}
	}
	return Column[Row]{}, false
}

func (c Columns[Row]) names() []string {
	names := make([]string, len(c.columns))
	for i, column := range c.columns {
		names[i] = column.Name()
	}
	return names
}

// keywords are the words, in lower case, that can't name a column. They include
// true and false, which have no meaning yet, so that "= true" gets an error that
// explains yes-or-no columns instead of one about an unknown column.
var keywords = []string{"and", "or", "not", "is", "null", "in", "between", "true", "false"}

func isKeyword(word string) bool {
	return slices.Contains(keywords, strings.ToLower(word))
}
