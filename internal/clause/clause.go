// Package clause returns the rows a query asks for from a stream of rows:
// ordered, then grouped, then cut per group, then cut overall. It
// works on any row type, which the caller describes with a Table and the
// columns it reads.
//
// The package knows nothing about bikes and imports nothing else from this
// module, so its hardest rule, when a row may be dropped early, can be read
// and tested on tiny rows. A fact a clause seems to need belongs in a column or
// an argument from the caller.
//
// The answer is defined as if every row were collected, sorted, and cut, in
// this order:
//
//   - Order. Rows sort first by the table's fixed first key, which no query
//     can drop or override, then by the query's order keys in turn.
//   - Missing values sort last on an order key in both directions, so a
//     descending key never puts unknown values on top. Two missing values tie
//     on that key, and the next key decides.
//   - Ties. Rows equal on the fixed key and every order key are peers, and
//     their order is unspecified. Each run shuffles them on purpose, so that
//     nobody comes to rely on one order: when every key ties, the order falls
//     to a hash of the run's random seed and the row's position in the stream.
//     The grouping and both limits see that one order, so the answer is one
//     that some order of the peers gives.
//   - Grouping keeps the first row of each group of rows equal on its columns.
//   - The per-group limit then keeps at most its count of rows for each set
//     of values of its columns.
//   - The overall limit then keeps at most its count of rows.
//
// Each cut keeps the first so many rows of each partition, where rows equal on
// the cut's columns share a partition and rows missing a value share it on
// that column. An unset cut keeps every row, and a limit of 0 keeps none.
//
// Only the answer is defined: how many rows the engine holds or drops on the
// way is not part of it.
package clause

import (
	"cmp"
	"fmt"
	"hash/maphash"
	"math/rand/v2"
	"slices"
	"sort"
)

// Table describes a row type: the fixed first key every query on it orders by
// before its own order keys.
type Table[Row any] struct {
	first func(a, b *Row) int
}

// NewTable returns a table whose rows order first by compareFirst, which
// returns a negative number when a sorts before b, positive when after, and 0
// when they tie on the fixed key.
func NewTable[Row any](compareFirst func(a, b *Row) int) Table[Row] {
	if compareFirst == nil {
		panic("clause: a table needs a fixed first key")
	}
	return Table[Row]{first: compareFirst}
}

// Query says which rows to return and in what order.
type Query[Row any] struct {
	// Order sorts rows after the table's fixed first key.
	Order []OrderKey[Row]
	// Grouping keeps the first row of each group of rows equal on these
	// columns. Empty means no grouping.
	Grouping []Column[Row]
	// PerGroup keeps at most so many rows for each set of values of its
	// columns. Nil means no per-group limit.
	PerGroup *GroupLimit[Row]
	// Limit keeps at most this many rows. Nil means no limit.
	Limit *int
}

// GroupLimit keeps at most Rows rows for each set of values of Columns.
// Columns must not be empty.
type GroupLimit[Row any] struct {
	Columns []Column[Row]
	Rows    int
}

// Clause names a part of a query, for errors.
type Clause int

const (
	// Order is Query.Order.
	Order Clause = iota + 1
	// Grouping is Query.Grouping.
	Grouping
	// PerGroup is Query.PerGroup.
	PerGroup
	// Limit is Query.Limit.
	Limit
)

func (c Clause) String() string {
	switch c {
	case Order:
		return "order"
	case Grouping:
		return "grouping"
	case PerGroup:
		return "per-group limit"
	case Limit:
		return "limit"
	}
	return fmt.Sprintf("Clause(%d)", int(c))
}

// DuplicateColumnError reports a column named twice in one clause.
type DuplicateColumnError struct {
	Clause Clause
	Column string
}

func (e *DuplicateColumnError) Error() string {
	return fmt.Sprintf("%s names column %q twice", e.Clause, e.Column)
}

// NegativeLimitError reports a limit below 0.
type NegativeLimitError struct {
	Clause Clause
	Rows   int
}

func (e *NegativeLimitError) Error() string {
	return fmt.Sprintf("%s must be 0 or more, got %d", e.Clause, e.Rows)
}

// GroupLimitWithoutColumnsError reports a per-group limit with no columns.
type GroupLimitWithoutColumnsError struct{}

func (e *GroupLimitWithoutColumnsError) Error() string {
	return "per-group limit needs at least one column"
}

// cut keeps the first rows rows of each partition, where rows equal on columns
// share a partition. With no columns, every row shares one partition.
type cut[Row any] struct {
	columns []Column[Row]
	rows    int
}

func (c cut[Row]) hash(row *Row, seed maphash.Seed) uint64 {
	var combined uint64
	for _, column := range c.columns {
		combined = mix(combined ^ column.hash(row, seed))
	}
	return combined
}

func (c cut[Row]) samePartition(a, b *Row) bool {
	for _, column := range c.columns {
		if column.compare(a, b, Ascending) != 0 {
			return false
		}
	}
	return true
}

// partitionIndex finds a row's partition by hash, then confirms it against
// a representative row of each partition with that hash.
type partitionIndex[Row any] struct {
	cut    cut[Row]
	seed   maphash.Seed
	byHash map[uint64][]int
}

func newPartitionIndex[Row any](c cut[Row]) partitionIndex[Row] {
	return partitionIndex[Row]{cut: c, seed: maphash.MakeSeed(), byHash: map[uint64][]int{}}
}

// find returns the partition row belongs to, or -1 with the hash that add
// takes for a new partition.
func (p *partitionIndex[Row]) find(row *Row, representative func(partition int) *Row) (int, uint64) {
	hash := p.cut.hash(row, p.seed)
	for _, partition := range p.byHash[hash] {
		if p.cut.samePartition(row, representative(partition)) {
			return partition, hash
		}
	}
	return -1, hash
}

func (p *partitionIndex[Row]) add(hash uint64, partition int) {
	p.byHash[hash] = append(p.byHash[hash], partition)
}

// entry is a row the selection holds, with its position in the stream.
type entry[Row any] struct {
	row      Row
	position uint64
}

// Selection collects the rows a query returns from a stream. Add each row in
// turn, then call Finish once.
type Selection[Row any] struct {
	first    func(a, b *Row) int
	order    []OrderKey[Row]
	tieSeed  uint64
	cuts     []cut[Row] // the cuts the query sets, in the order they apply
	position uint64
	finished bool

	// every holds every row when the query sets no cut.
	every []entry[Row]
	// partitions holds, for each partition of the first cut, its best rows
	// so far, best first.
	partitions [][]entry[Row]
	index      partitionIndex[Row]
	// previous is the partition the previous row joined, or -1. A producer
	// that fills rows in nested loops sends a partition's rows together, so
	// checking it first usually skips the hash.
	previous int
}

// Select checks query and returns a Selection that collects its answer.
// Each Selection shuffles tied rows with a new random seed.
func (t Table[Row]) Select(query Query[Row]) (*Selection[Row], error) {
	return t.selectWithSeed(query, rand.Uint64())
}

func (t Table[Row]) selectWithSeed(query Query[Row], tieSeed uint64) (*Selection[Row], error) {
	if t.first == nil {
		panic("clause: Table must come from NewTable")
	}
	orderColumns := make([]Column[Row], len(query.Order))
	for i, key := range query.Order {
		orderColumns[i] = key.Column
	}
	if err := checkColumns(Order, orderColumns); err != nil {
		return nil, err
	}
	var cuts []cut[Row]
	if err := checkColumns(Grouping, query.Grouping); err != nil {
		return nil, err
	}
	if len(query.Grouping) > 0 {
		cuts = append(cuts, cut[Row]{columns: slices.Clone(query.Grouping), rows: 1})
	}
	if perGroup := query.PerGroup; perGroup != nil {
		if len(perGroup.Columns) == 0 {
			return nil, &GroupLimitWithoutColumnsError{}
		}
		if err := checkColumns(PerGroup, perGroup.Columns); err != nil {
			return nil, err
		}
		if perGroup.Rows < 0 {
			return nil, &NegativeLimitError{Clause: PerGroup, Rows: perGroup.Rows}
		}
		cuts = append(cuts, cut[Row]{columns: slices.Clone(perGroup.Columns), rows: perGroup.Rows})
	}
	if query.Limit != nil {
		if *query.Limit < 0 {
			return nil, &NegativeLimitError{Clause: Limit, Rows: *query.Limit}
		}
		cuts = append(cuts, cut[Row]{rows: *query.Limit})
	}
	selection := &Selection[Row]{
		first:    t.first,
		order:    slices.Clone(query.Order),
		tieSeed:  tieSeed,
		cuts:     cuts,
		previous: -1,
	}
	if len(cuts) > 0 {
		selection.index = newPartitionIndex(cuts[0])
	}
	return selection, nil
}

func checkColumns[Row any](clause Clause, columns []Column[Row]) error {
	for i, column := range columns {
		if !column.valid() {
			panic(fmt.Sprintf("clause: %s column %d must come from a column constructor", clause, i))
		}
		for _, earlier := range columns[:i] {
			if earlier.name == column.name {
				return &DuplicateColumnError{Clause: clause, Column: column.name}
			}
		}
	}
	return nil
}

// Add offers one row. It copies the row, so the caller may reuse its buffer.
//
// Only the first cut the query sets drops rows here; the later cuts wait
// for Finish. The first cut may drop a row early because the row can never
// be in the answer: its partition is fixed by its own values, and it is
// already outranked by that cut's count of rows of its own partition, which
// later rows can only replace with better ones. A later cut may not drop rows
// early, because its counts depend on which rows the earlier cuts keep. With
// grouping by maker and model and 2 rows per maker, a maker's two best rows
// may share a model; counting them toward the per-maker limit before grouping
// drops one would leave the maker with one row instead of two.
func (s *Selection[Row]) Add(row *Row) {
	if s.finished {
		panic("clause: Add after Finish")
	}
	position := s.position
	s.position++
	if len(s.cuts) == 0 {
		s.every = append(s.every, entry[Row]{row: *row, position: position})
		return
	}
	first := s.cuts[0]
	if first.rows == 0 {
		return
	}
	partition := s.previous
	if partition < 0 || !first.samePartition(row, &s.partitions[partition][0].row) {
		var hash uint64
		partition, hash = s.index.find(row, func(partition int) *Row { return &s.partitions[partition][0].row })
		if partition < 0 {
			partition = len(s.partitions)
			s.index.add(hash, partition)
			s.partitions = append(s.partitions, nil)
		}
		s.previous = partition
	}
	kept := s.partitions[partition]
	if len(kept) == first.rows {
		if s.compare(row, position, &kept[len(kept)-1]) > 0 {
			return
		}
		kept = kept[:len(kept)-1]
	}
	at := sort.Search(len(kept), func(i int) bool { return s.compare(row, position, &kept[i]) < 0 })
	s.partitions[partition] = slices.Insert(kept, at, entry[Row]{row: *row, position: position})
}

// Finish returns the answer, best first. The Selection takes no more rows.
func (s *Selection[Row]) Finish() []Row {
	if s.finished {
		panic("clause: Finish called twice")
	}
	s.finished = true
	var kept []*entry[Row]
	for i := range s.every {
		kept = append(kept, &s.every[i])
	}
	for _, partition := range s.partitions {
		for i := range partition {
			kept = append(kept, &partition[i])
		}
	}
	slices.SortFunc(kept, func(a, b *entry[Row]) int { return s.compare(&a.row, a.position, b) })
	if len(s.cuts) > 1 {
		for _, later := range s.cuts[1:] {
			kept = applyCut(later, kept)
		}
	}
	rows := make([]Row, len(kept))
	for i, kept := range kept {
		rows[i] = kept.row
	}
	return rows
}

// applyCut keeps the first c.rows rows of each partition of the sorted rows.
func applyCut[Row any](c cut[Row], sorted []*entry[Row]) []*entry[Row] {
	index := newPartitionIndex(c)
	var representatives []*Row
	var counts []int
	var kept []*entry[Row]
	for _, candidate := range sorted {
		partition, hash := index.find(&candidate.row, func(partition int) *Row { return representatives[partition] })
		if partition < 0 {
			partition = len(counts)
			index.add(hash, partition)
			representatives = append(representatives, &candidate.row)
			counts = append(counts, 0)
		}
		if counts[partition] < c.rows {
			counts[partition]++
			kept = append(kept, candidate)
		}
	}
	return kept
}

// compare orders a row at a position against a held entry: by the fixed
// first key, the order keys, then, only when all of those tie, the shuffle.
// Positions are unique, so it returns 0 only for an entry and itself.
func (s *Selection[Row]) compare(row *Row, position uint64, other *entry[Row]) int {
	if order := s.first(row, &other.row); order != 0 {
		return order
	}
	for _, key := range s.order {
		if order := key.Column.compare(row, &other.row, key.Direction); order != 0 {
			return order
		}
	}
	rowHash, otherHash := mix(s.tieSeed^mix(position)), mix(s.tieSeed^mix(other.position))
	return cmp.Or(cmp.Compare(rowHash, otherHash), cmp.Compare(position, other.position))
}

// mix scrambles the bits of x, so that nearby inputs give unrelated outputs.
// It is the finalizer of SplitMix64, a well-studied 64-bit mixer.
func mix(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}
