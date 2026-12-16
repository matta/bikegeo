// Columns are the named values a query orders and partitions rows by. Each
// one reads a typed value from a row, which may be missing, and knows how two
// rows compare on it and how to hash it for finding a row's partition.

package clause

import (
	"cmp"
	"hash/maphash"
)

// Column is a named value read from a row: a number, text, or yes/no, any of
// which may be missing. Build one with NewNumberColumn, NewTextColumn, or
// NewYesNoColumn.
type Column[Row any] struct {
	name string
	// compare orders two rows by the column's value, smallest first or, when
	// descending, largest first. A missing value sorts after every present
	// one in both directions, and two missing values tie.
	compare func(a, b *Row, descending bool) int
	// hash returns the same number for any two rows equal on the column.
	hash func(row *Row, seed maphash.Seed) uint64
}

// OrderKey orders rows by one column, smallest first unless Descending.
type OrderKey[Row any] struct {
	Column     Column[Row]
	Descending bool
}

// NewNumberColumn returns a column of numbers, which compare exactly, with no
// rounding. read reports false when the row has no value.
func NewNumberColumn[Row any](name string, read func(*Row) (float64, bool)) Column[Row] {
	return newColumn(name, read, cmp.Compare[float64])
}

// NewTextColumn returns a column of text, which sorts by its bytes. read
// reports false when the row has no value.
func NewTextColumn[Row any](name string, read func(*Row) (string, bool)) Column[Row] {
	return newColumn(name, read, cmp.Compare[string])
}

// NewYesNoColumn returns a column of yes/no values, where no sorts before yes.
// read reports false when the row has no value.
func NewYesNoColumn[Row any](name string, read func(*Row) (bool, bool)) Column[Row] {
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

func newColumn[Row any, Value comparable](name string, read func(*Row) (Value, bool), compareValues func(Value, Value) int) Column[Row] {
	if name == "" || read == nil {
		panic("clause: a column needs a name and a reader")
	}
	return Column[Row]{
		name: name,
		compare: func(a, b *Row, descending bool) int {
			aValue, aPresent := read(a)
			bValue, bPresent := read(b)
			switch {
			case aPresent && bPresent:
				if descending {
					return compareValues(bValue, aValue)
				}
				return compareValues(aValue, bValue)
			case aPresent:
				return -1
			case bPresent:
				return 1
			default:
				return 0
			}
		},
		hash: func(row *Row, seed maphash.Seed) uint64 {
			value, present := read(row)
			if !present {
				return missingHash
			}
			// Comparable hashes +0 and -0 alike, as == treats them.
			return maphash.Comparable(seed, value)
		},
	}
}
