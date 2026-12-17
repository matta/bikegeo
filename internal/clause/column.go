// Columns are the named values a query orders and partitions rows by. Each
// one reads a typed value from a row, which may be missing, and knows how two
// rows compare on it and how to hash it for finding a row's partition.

package clause

import (
	"cmp"
	"fmt"
	"hash/maphash"
)

// Column is a named value read from a row: a number, text, or yes/no, any of
// which may be missing. Build one with NewNumberColumn, NewTextColumn, or
// NewYesNoColumn.
type Column[Row any] struct {
	name string
	// compare orders two rows by the column's value in direction. A missing
	// value sorts after every present one in both directions, and two missing
	// values tie.
	compare func(a, b *Row, direction Direction) int
	// hash returns the same number for any two rows equal on the column.
	hash func(row *Row, seed maphash.Seed) uint64
}

// Optional is a column's value in one row, which may be missing. Build one with
// Present or Missing; the zero value is missing.
type Optional[Value any] struct {
	value   Value
	present bool
}

// Present returns an Optional that holds value.
func Present[Value any](value Value) Optional[Value] {
	return Optional[Value]{value: value, present: true}
}

// Missing returns an Optional for a row that has no value in the column. The
// package comment says how missing values sort and group.
func Missing[Value any]() Optional[Value] {
	return Optional[Value]{}
}

// Get returns the value and whether it is present; a missing value comes back
// as the zero Value.
func (o Optional[Value]) Get() (Value, bool) { return o.value, o.present }

// Direction says which end of a column's values sorts first. A missing value
// sorts after every present one in both directions.
type Direction int

const (
	// Ascending sorts the smallest value first. It is the zero value.
	Ascending Direction = iota
	// Descending sorts the largest value first.
	Descending
)

// OrderKey orders rows by one column in Direction, which is Ascending when
// left unset.
type OrderKey[Row any] struct {
	Column    Column[Row]
	Direction Direction
}

// NewNumberColumn returns a column of numbers, which compare exactly, with no
// rounding. read returns a row's value, or Missing.
func NewNumberColumn[Row any](name string, read func(*Row) Optional[float64]) Column[Row] {
	return newColumn(name, read, cmp.Compare[float64])
}

// NewTextColumn returns a column of text, which sorts by its bytes. read
// returns a row's value, or Missing.
func NewTextColumn[Row any](name string, read func(*Row) Optional[string]) Column[Row] {
	return newColumn(name, read, cmp.Compare[string])
}

// NewYesNoColumn returns a column of yes/no values, where no sorts before yes.
// read returns a row's value, or Missing.
func NewYesNoColumn[Row any](name string, read func(*Row) Optional[bool]) Column[Row] {
	return newColumn(name, read, compareYesNo)
}

// Name returns the column's name, which identifies it within a query.
func (c Column[Row]) Name() string {
	return c.name
}

func (c Column[Row]) valid() bool {
	return c.compare != nil
}

func compareYesNo(a, b bool) int {
	switch {
	case a == b:
		return 0
	case b:
		return -1
	default:
		return 1
	}
}

// missingHash stands for a missing value in a partition hash. A present value
// that happens to hash the same is told apart by the equality check that
// follows every hash match.
const missingHash = 0x6d697373696e6721

func newColumn[Row any, Value comparable](name string, read func(*Row) Optional[Value], compareValues func(Value, Value) int) Column[Row] {
	if name == "" || read == nil {
		panic("clause: a column needs a name and a reader")
	}
	return Column[Row]{
		name: name,
		compare: func(a, b *Row, direction Direction) int {
			aValue, bValue := read(a), read(b)
			switch {
			case aValue.present && bValue.present:
				switch direction {
				case Ascending:
					return compareValues(aValue.value, bValue.value)
				case Descending:
					return compareValues(bValue.value, aValue.value)
				}
				panic(fmt.Sprintf("clause: invalid direction %d", direction))
			case aValue.present:
				return -1
			case bValue.present:
				return 1
			default:
				return 0
			}
		},
		hash: func(row *Row, seed maphash.Seed) uint64 {
			value := read(row)
			if !value.present {
				return missingHash
			}
			// Comparable hashes +0 and -0 alike, as == treats them.
			return maphash.Comparable(seed, value.value)
		},
	}
}
