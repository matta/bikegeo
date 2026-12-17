// Package condition parses the text of one filter condition, such as
// "length >= 60 and not (kind = 'plain')", and says whether it holds for a row.
// It works on any row type, which the caller describes with a list of columns.
//
// The package knows nothing about bikes. It imports internal/clause, because a
// condition's columns are the ones rows are ordered and grouped by, and nothing
// else from this module. A fact a condition seems to need belongs in a column.
//
// A condition means what SQL means by the same text:
//
//   - "not" applies before "and", and "and" before "or".
//   - Keywords ignore case, and column names don't.
//   - Text goes in single quotes, with two single quotes for one inside it, and
//     compares by its bytes.
//   - A comparison with a missing value is undecided. So is "not" of an undecided
//     condition, but a false side settles "and" and a true side settles "or"
//     whatever the other side is. A row is kept only when the whole condition
//     is true. "is null" and "is not null" are always true or false.
//   - "x in (a, b)" is "x = a or x = b", and "x between a and b" is
//     "x >= a and x <= b", missing values included.
//
// Some conditions SQL accepts are errors here, because they would run and
// quietly match the wrong rows: comparing with null is the main one.
package condition

import (
	"cmp"

	"github.com/matta/bikegeo/internal/clause"
)

// Condition is a parsed condition on a row. Build one with Parse.
type Condition[Row any] struct {
	root node[Row]
}

// Holds reports whether the condition is true for row. It is false both when
// the condition is false and when a missing value leaves it undecided.
func (c Condition[Row]) Holds(row *Row) bool {
	return c.root.evaluate(row) == yes
}

// truth is the outcome of a condition on one row. The values are ordered so
// that "and" is the smaller of its sides and "or" the larger.
type truth int

const (
	no truth = iota
	undecided
	yes
)

func truthOf(holds bool) truth {
	if holds {
		return yes
	}
	return no
}

// node is a condition or a part of one. Nodes keep the columns they read, not
// only functions that read them, so that a condition can be inspected.
type node[Row any] interface {
	evaluate(row *Row) truth
}

type both[Row any] struct{ left, right node[Row] }

func (b *both[Row]) evaluate(row *Row) truth {
	left := b.left.evaluate(row)
	if left == no {
		return no
	}
	return min(left, b.right.evaluate(row))
}

type either[Row any] struct{ left, right node[Row] }

func (e *either[Row]) evaluate(row *Row) truth {
	left := e.left.evaluate(row)
	if left == yes {
		return yes
	}
	return max(left, e.right.evaluate(row))
}

type negation[Row any] struct{ of node[Row] }

func (n *negation[Row]) evaluate(row *Row) truth {
	return yes - n.of.evaluate(row)
}

// isNull holds for a row with no value in the column.
type isNull[Row any] struct{ column Column[Row] }

func (i *isNull[Row]) evaluate(row *Row) truth {
	return truthOf(i.column.read.missing(row))
}

// isYes holds for a row whose yes-or-no column says yes.
type isYes[Row any] struct{ column Column[Row] }

func (i *isYes[Row]) evaluate(row *Row) truth {
	value, present := i.column.read.yesNo(row).Get()
	if !present {
		return undecided
	}
	return truthOf(value)
}

// comparison compares two numbers or two texts; the parser rejects any other
// pair.
type comparison[Row any] struct {
	left, right value[Row]
	operator    operator
}

func (c *comparison[Row]) evaluate(row *Row) truth {
	if c.left.read.number != nil {
		return compare(c.left.read.number(row), c.right.read.number(row), c.operator)
	}
	return compare(c.left.read.text(row), c.right.read.text(row), c.operator)
}

func compare[Value cmp.Ordered](left, right clause.Optional[Value], operator operator) truth {
	leftValue, leftPresent := left.Get()
	rightValue, rightPresent := right.Get()
	if !leftPresent || !rightPresent {
		return undecided
	}
	switch order := cmp.Compare(leftValue, rightValue); {
	case order < 0:
		return truthOf(operator.less)
	case order > 0:
		return truthOf(operator.greater)
	default:
		return truthOf(operator.equal)
	}
}

// operator says whether a comparison holds when its left side is less than,
// equal to, or greater than its right side.
type operator struct{ less, equal, greater bool }

// testsEquality is whether the operator is = or <>, for which text that a column
// never has is a mistake.
func (o operator) testsEquality() bool { return o.less == o.greater }

var operators = map[string]operator{
	"=":  {equal: true},
	"<>": {less: true, greater: true},
	"!=": {less: true, greater: true},
	"<":  {less: true},
	"<=": {less: true, equal: true},
	">":  {greater: true},
	">=": {equal: true, greater: true},
}
