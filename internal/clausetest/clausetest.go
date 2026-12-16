// Package clausetest answers a query on a whole table literally, as the
// package comment of internal/clause defines the answer: sort every row, then
// apply each cut to the whole sorted list in turn. Tests of internal/clause
// and of its callers check the engine's answer against this one.
//
// It shares no logic with the engine. A test describes each column twice: the
// reference reads a Value from the test's own row with a function the test
// writes, and the engine reads the column through a clause.Column. This
// package uses internal/clause only to name sort directions and to build a
// clause.Query from a query's description; its comparison, missing-value
// rule, partitions, and cuts are its own, and never call a clause column. It
// knows nothing about bikes and imports nothing else from this module.
package clausetest

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/clause"
)

// Value is a row's value in one column: text, a number, or yes/no, or
// missing. Build one with Text, Number, YesNo, or Missing.
type Value struct {
	missing bool
	text    string
	number  float64
}

// Text returns a text value, which sorts by its characters.
func Text(text string) Value { return Value{text: text} }

// Number returns a number value, which sorts exactly.
func Number(number float64) Value { return Value{number: number} }

// YesNo returns a yes/no value, where no sorts before yes.
func YesNo(yes bool) Value {
	if yes {
		return Value{number: 1}
	}
	return Value{number: 0}
}

// Missing returns the value of a row that has none in a column.
func Missing() Value { return Value{missing: true} }

// Column is one column described twice: Read is the reference's reader of a
// Ref row, and Engine is the engine's column over an Engine row. A test writes
// the two readers separately, so that a mistake in one shows as a difference.
// Ref and Engine may be the same type.
type Column[Ref, Engine any] struct {
	Read   func(Ref) Value
	Engine clause.Column[Engine]
}

// Name is the engine column's name.
func (c *Column[Ref, Engine]) Name() string { return c.Engine.Name() }

// OrderKey orders rows by one column in Direction.
type OrderKey[Ref, Engine any] struct {
	Column    *Column[Ref, Engine]
	Direction clause.Direction
}

// GroupLimit keeps at most Rows rows for each set of values of Columns.
type GroupLimit[Ref, Engine any] struct {
	Columns []*Column[Ref, Engine]
	Rows    int
}

// Query describes a query by its columns. A nil PerGroup or Limit means none.
type Query[Ref, Engine any] struct {
	Order    []OrderKey[Ref, Engine]
	Grouping []*Column[Ref, Engine]
	PerGroup *GroupLimit[Ref, Engine]
	Limit    *int
}

// Clause is the engine's query for q.
func (q Query[Ref, Engine]) Clause() clause.Query[Engine] {
	engineColumns := func(columns []*Column[Ref, Engine]) []clause.Column[Engine] {
		var list []clause.Column[Engine]
		for _, column := range columns {
			list = append(list, column.Engine)
		}
		return list
	}
	var query clause.Query[Engine]
	for _, key := range q.Order {
		query.Order = append(query.Order, clause.OrderKey[Engine]{Column: key.Column.Engine, Direction: key.Direction})
	}
	query.Grouping = engineColumns(q.Grouping)
	if q.PerGroup != nil {
		query.PerGroup = &clause.GroupLimit[Engine]{Columns: engineColumns(q.PerGroup.Columns), Rows: q.PerGroup.Rows}
	}
	if q.Limit != nil {
		query.Limit = new(*q.Limit)
	}
	return query
}

// String writes the query in a form a person can read and type back in.
func (q Query[Ref, Engine]) String() string {
	names := func(columns []*Column[Ref, Engine]) string {
		list := make([]string, len(columns))
		for i, column := range columns {
			list[i] = column.Name()
		}
		return "[" + strings.Join(list, ", ") + "]"
	}
	keys := make([]string, len(q.Order))
	for i, key := range q.Order {
		keys[i] = key.Column.Name()
		if key.Direction == clause.Descending {
			keys[i] += " desc"
		}
	}
	text := fmt.Sprintf("order = [%s], grouping = %s", strings.Join(keys, ", "), names(q.Grouping))
	if q.PerGroup != nil {
		text += fmt.Sprintf(", per group = %d by %s", q.PerGroup.Rows, names(q.PerGroup.Columns))
	}
	if q.Limit != nil {
		text += fmt.Sprintf(", limit = %d", *q.Limit)
	}
	return text
}

// Coverage counts what the reference's answers exercised, so a test can fail
// when its cases never reach what it exists to check.
type Coverage struct {
	Answers, Empty int
	// MissingDecided counts comparisons decided by an order key where one row
	// lacks the key's value and the other has it, by direction.
	MissingDecided [2]int
	// PartialCuts counts answers in which a cut dropped at least one row and
	// kept at least one, and SplitPeers those in which a cut dropped a row
	// that ties on every key with a kept row of its partition. Both count by
	// cut: grouping, the per-group limit, and the overall limit.
	PartialCuts, SplitPeers [3]int
	// CrossingLimits counts queries with a per-group limit whose columns
	// neither contain nor are contained in the grouping's.
	CrossingLimits int
	// MissingGroups counts answers in which two or more rows lacking a value
	// shared a group.
	MissingGroups int
}

// RequireExercised fails t unless the answers counted exercised every cut,
// a missing value against a present one in each direction, a crossing
// per-group limit, and a group of missing values, with fewer than a fifth of
// the answers empty.
func (c *Coverage) RequireExercised(t testing.TB) {
	t.Helper()
	for cut, name := range []string{"grouping", "per-group limit", "overall limit"} {
		if c.PartialCuts[cut] == 0 {
			t.Errorf("no query's %s both dropped a row and kept one", name)
		}
	}
	if c.MissingDecided[clause.Ascending] == 0 || c.MissingDecided[clause.Descending] == 0 {
		t.Errorf("a missing value met a present one under an ascending key %d times and a descending key %d times; want each above 0",
			c.MissingDecided[clause.Ascending], c.MissingDecided[clause.Descending])
	}
	if c.CrossingLimits == 0 {
		t.Error("no query had a per-group limit whose columns neither contain nor are contained in the grouping")
	}
	if c.MissingGroups == 0 {
		t.Error("no grouping put two rows lacking a value in one group")
	}
	if c.Answers == 0 || c.Empty*5 >= c.Answers {
		t.Errorf("%d of %d answers are empty; want fewer than a fifth", c.Empty, c.Answers)
	}
}

// Reference answers queries on tables of Ref rows.
type Reference[Ref, Engine any] struct {
	// First orders rows by the table's fixed first key, which sorts before
	// every order key.
	First func(a, b Ref) int
	// Identify names a row, uniquely within its table.
	Identify func(Ref) string
}

// AnswerKey joins the names of an answer's rows, in order.
func (r Reference[Ref, Engine]) AnswerKey(rows []Ref) string {
	names := make([]string, len(rows))
	for i, row := range rows {
		names[i] = r.Identify(row)
	}
	return strings.Join(names, " ")
}

func compareValues(a, b Value) int {
	if order := strings.Compare(a.text, b.text); order != 0 {
		return order
	}
	switch {
	case a.number < b.number:
		return -1
	case a.number > b.number:
		return 1
	}
	return 0
}

// compare orders a before b by the fixed first key, then by each order key in
// turn. A missing value sorts after a present one in either direction, and
// two missing values tie. coverage may be nil.
func (r Reference[Ref, Engine]) compare(q Query[Ref, Engine], a, b Ref, coverage *Coverage) int {
	if order := r.First(a, b); order != 0 {
		return order
	}
	for _, key := range q.Order {
		aValue, bValue := key.Column.Read(a), key.Column.Read(b)
		switch {
		case aValue.missing && bValue.missing:
			continue
		case aValue.missing || bValue.missing:
			if coverage != nil {
				coverage.MissingDecided[key.Direction]++
			}
			if aValue.missing {
				return 1
			}
			return -1
		}
		order := compareValues(aValue, bValue)
		if key.Direction == clause.Descending {
			order = -order
		}
		if order != 0 {
			return order
		}
	}
	return 0
}

// Sort sorts the whole table, keeping rows that tie on every key in the order
// the table holds them. coverage may be nil.
func (r Reference[Ref, Engine]) Sort(q Query[Ref, Engine], table []Ref, coverage *Coverage) []Ref {
	rows := slices.Clone(table)
	slices.SortStableFunc(rows, func(a, b Ref) int { return r.compare(q, a, b, coverage) })
	return rows
}

// partitionKey is a row's set of values in columns, with every missing value
// alike. It reports whether any value is missing.
func partitionKey[Ref, Engine any](row Ref, columns []*Column[Ref, Engine]) (key string, hasMissing bool) {
	var text strings.Builder
	for _, column := range columns {
		value := column.Read(row)
		if value.missing {
			text.WriteString("missing|")
			hasMissing = true
			continue
		}
		fmt.Fprintf(&text, "%q %v|", value.text, value.number)
	}
	return text.String(), hasMissing
}

// keepFirst keeps the first rowsPerPartition rows of each set of values of
// columns, in the order sorted holds them. It reports whether it dropped a
// row that ties on every key with a kept row of its partition, and whether
// two rows lacking a value shared a partition.
func (r Reference[Ref, Engine]) keepFirst(q Query[Ref, Engine], sorted []Ref, columns []*Column[Ref, Engine], rowsPerPartition int) (kept []Ref, splitPeers, missingShared bool) {
	seen := map[string]int{}
	lastKept := map[string]Ref{}
	for _, row := range sorted {
		key, hasMissing := partitionKey(row, columns)
		seen[key]++
		missingShared = missingShared || (hasMissing && seen[key] >= 2)
		if seen[key] <= rowsPerPartition {
			lastKept[key] = row
			kept = append(kept, row)
			continue
		}
		// Peers sit together in sorted, so a dropped row that ties with any
		// kept row of its partition ties with the last one kept.
		if last, hasKept := lastKept[key]; hasKept && r.compare(q, last, row, nil) == 0 {
			splitPeers = true
		}
	}
	return kept, splitPeers, missingShared
}

// cut applies each cut the query sets, in turn, to the whole sorted table.
// coverage may be nil.
func (r Reference[Ref, Engine]) cut(q Query[Ref, Engine], sorted []Ref, coverage *Coverage) []Ref {
	if coverage == nil {
		coverage = &Coverage{}
	}
	rows := sorted
	apply := func(which int, kept []Ref, splitPeers bool) {
		if len(kept) < len(rows) && len(kept) > 0 {
			coverage.PartialCuts[which]++
		}
		if splitPeers {
			coverage.SplitPeers[which]++
		}
		rows = kept
	}
	if len(q.Grouping) > 0 {
		kept, splitPeers, missingShared := r.keepFirst(q, rows, q.Grouping, 1)
		if missingShared {
			coverage.MissingGroups++
		}
		apply(0, kept, splitPeers)
	}
	if q.PerGroup != nil {
		kept, splitPeers, _ := r.keepFirst(q, rows, q.PerGroup.Columns, q.PerGroup.Rows)
		apply(1, kept, splitPeers)
	}
	if q.Limit != nil {
		limit := *q.Limit
		splitPeers := limit > 0 && limit < len(rows) && r.compare(q, rows[limit-1], rows[limit], nil) == 0
		apply(2, rows[:min(len(rows), limit)], splitPeers)
	}
	return rows
}

// Answer is the query's answer on the table: the whole table sorted, with
// rows that tie on every key in the order the table holds them, then cut.
// coverage may be nil.
func (r Reference[Ref, Engine]) Answer(q Query[Ref, Engine], table []Ref, coverage *Coverage) []Ref {
	answer := r.cut(q, r.Sort(q, table, coverage), coverage)
	if coverage != nil {
		coverage.Answers++
		if len(answer) == 0 {
			coverage.Empty++
		}
		if q.PerGroup != nil && len(q.Grouping) > 0 && !isSubset(q.Grouping, q.PerGroup.Columns) && !isSubset(q.PerGroup.Columns, q.Grouping) {
			coverage.CrossingLimits++
		}
	}
	return answer
}

func isSubset[Ref, Engine any](inner, outer []*Column[Ref, Engine]) bool {
	for _, column := range inner {
		if !slices.Contains(outer, column) {
			return false
		}
	}
	return true
}

// PeerRuns returns the sorted table split into runs of peers: rows that tie
// on every key.
func (r Reference[Ref, Engine]) PeerRuns(q Query[Ref, Engine], table []Ref) [][]Ref {
	sorted := r.Sort(q, table, nil)
	var runs [][]Ref
	for start := 0; start < len(sorted); {
		end := start + 1
		for end < len(sorted) && r.compare(q, sorted[start], sorted[end], nil) == 0 {
			end++
		}
		runs = append(runs, sorted[start:end])
		start = end
	}
	return runs
}

// maxPeerOrders bounds how many orders of the peers EveryPeerOrderAnswer
// tries, so a table with too many ties fails instead of running for hours.
const maxPeerOrders = 200_000

// EveryPeerOrderAnswer returns the AnswerKey of every answer some order of the
// peers gives. The answer is as if the whole table were sorted once with its
// peers in some order and the cuts then used that one order, so it tries
// every order of every run of peers. It fails t when the table has more than
// 200,000 such orders.
func (r Reference[Ref, Engine]) EveryPeerOrderAnswer(t testing.TB, q Query[Ref, Engine], table []Ref) map[string]bool {
	t.Helper()
	runs := r.PeerRuns(q, table)
	orders := 1
	for _, run := range runs {
		for count := 2; count <= len(run); count++ {
			orders *= count
			if orders > maxPeerOrders {
				t.Fatalf("the table has more than %d orders of its peers under %v", maxPeerOrders, q)
			}
		}
	}
	answers := map[string]bool{}
	var visit func(run int, prefix []Ref)
	visit = func(run int, prefix []Ref) {
		if run == len(runs) {
			answers[r.AnswerKey(r.cut(q, prefix, nil))] = true
			return
		}
		for _, order := range permutations(runs[run]) {
			visit(run+1, slices.Concat(prefix, order))
		}
	}
	visit(0, nil)
	return answers
}

// permutations returns every order of rows.
func permutations[Row any](rows []Row) [][]Row {
	if len(rows) <= 1 {
		return [][]Row{slices.Clone(rows)}
	}
	var all [][]Row
	for i := range rows {
		for _, tail := range permutations(slices.Concat(rows[:i], rows[i+1:])) {
			all = append(all, append([]Row{rows[i]}, tail...))
		}
	}
	return all
}

// RandomShape says what RandomQuery draws from.
type RandomShape[Ref, Engine any] struct {
	// Columns are the columns a query may name.
	Columns []*Column[Ref, Engine]
	// MaxColumns bounds the order keys, the grouping, and the per-group
	// limit's columns, each drawn separately.
	MaxColumns int
	// MaxLimit bounds the overall limit. The per-group limit is 0 to 3, and
	// rarely 0, so that few answers are empty.
	MaxLimit int
	// Tiebreak lists ascending keys that end every order, each one the order
	// doesn't already name, so that no two rows tie. Empty leaves ties.
	Tiebreak []*Column[Ref, Engine]
}

// RandomQuery returns a random query: order keys in random directions, and
// each of grouping, a per-group limit, and an overall limit set half the time.
func RandomQuery[Ref, Engine any](random *rand.Rand, shape RandomShape[Ref, Engine]) Query[Ref, Engine] {
	columns := func(atLeast int) []*Column[Ref, Engine] {
		permutation := random.Perm(len(shape.Columns))
		list := make([]*Column[Ref, Engine], atLeast+random.IntN(shape.MaxColumns-atLeast+1))
		for i := range list {
			list[i] = shape.Columns[permutation[i]]
		}
		return list
	}
	var q Query[Ref, Engine]
	directions := []clause.Direction{clause.Ascending, clause.Descending}
	for _, column := range columns(0) {
		q.Order = append(q.Order, OrderKey[Ref, Engine]{Column: column, Direction: directions[random.IntN(2)]})
	}
	for _, column := range shape.Tiebreak {
		if !slices.ContainsFunc(q.Order, func(key OrderKey[Ref, Engine]) bool { return key.Column == column }) {
			q.Order = append(q.Order, OrderKey[Ref, Engine]{Column: column})
		}
	}
	if random.IntN(2) == 0 {
		q.Grouping = columns(1)
	}
	if random.IntN(2) == 0 {
		q.PerGroup = &GroupLimit[Ref, Engine]{Columns: columns(1), Rows: []int{0, 1, 1, 2, 2, 3}[random.IntN(6)]}
	}
	if random.IntN(2) == 0 {
		q.Limit = new(random.IntN(shape.MaxLimit + 1))
	}
	return q
}
