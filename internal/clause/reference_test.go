package clause_test

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/clause"
)

// The reference answer below is computed literally, as the package comment
// defines it: sort every row, then apply each cut in turn to the whole sorted
// list. It shares no code with the engine: its comparison, missing-value
// handling, and partition keys are its own.

// randomRow has four columns: two numbers, one text, and one yes/no, each of
// which may be missing. ID is unique.
type randomRow struct {
	ID      int
	Outcome int
	Values  [4]randomValue
}

type randomValue struct {
	Present bool
	Number  float64
	Text    string
	Yes     bool
}

const (
	widthColumn = iota
	heightColumn
	nameColumn
	openColumn
	columnCount
)

var (
	randomTable   = clause.NewTable(func(a, b *randomRow) int { return cmp.Compare(a.Outcome, b.Outcome) })
	randomColumns = [columnCount]clause.Column[randomRow]{
		widthColumn: clause.NewNumberColumn("width", func(row *randomRow) clause.Optional[float64] {
			return readRandomValue(row.Values[widthColumn], row.Values[widthColumn].Number)
		}),
		heightColumn: clause.NewNumberColumn("height", func(row *randomRow) clause.Optional[float64] {
			return readRandomValue(row.Values[heightColumn], row.Values[heightColumn].Number)
		}),
		nameColumn: clause.NewTextColumn("name", func(row *randomRow) clause.Optional[string] {
			return readRandomValue(row.Values[nameColumn], row.Values[nameColumn].Text)
		}),
		openColumn: clause.NewYesNoColumn("open", func(row *randomRow) clause.Optional[bool] {
			return readRandomValue(row.Values[openColumn], row.Values[openColumn].Yes)
		}),
	}
	idColumn = clause.NewNumberColumn("id", func(row *randomRow) clause.Optional[float64] { return clause.Present(float64(row.ID)) })
)

var directions = []clause.Direction{clause.Ascending, clause.Descending}

type randomKey struct {
	column    int
	direction clause.Direction
}

// randomQuery describes a query by column numbers, so the reference can
// evaluate it without the engine's columns.
type randomQuery struct {
	order        []randomKey
	byID         bool // a last order key on the unique ID, so no rows tie
	grouping     []int
	perGroup     []int // nil means no per-group limit
	perGroupRows int
	limit        int
	hasLimit     bool
}

// readRandomValue returns value when the row has one in the column source
// describes, and Missing otherwise.
func readRandomValue[Value any](source randomValue, value Value) clause.Optional[Value] {
	if !source.Present {
		return clause.Missing[Value]()
	}
	return clause.Present(value)
}

func (q randomQuery) engineQuery() clause.Query[randomRow] {
	var query clause.Query[randomRow]
	for _, key := range q.order {
		query.Order = append(query.Order, clause.OrderKey[randomRow]{Column: randomColumns[key.column], Direction: key.direction})
	}
	if q.byID {
		query.Order = append(query.Order, clause.OrderKey[randomRow]{Column: idColumn})
	}
	for _, column := range q.grouping {
		query.Grouping = append(query.Grouping, randomColumns[column])
	}
	if q.perGroup != nil {
		limit := clause.GroupLimit[randomRow]{Rows: q.perGroupRows}
		for _, column := range q.perGroup {
			limit.Columns = append(limit.Columns, randomColumns[column])
		}
		query.PerGroup = &limit
	}
	if q.hasLimit {
		query.Limit = new(q.limit)
	}
	return query
}

func referenceCompareValues(column int, a, b randomValue, direction clause.Direction) int {
	switch {
	case !a.Present && !b.Present:
		return 0
	case !a.Present:
		return 1
	case !b.Present:
		return -1
	}
	var order int
	switch column {
	case widthColumn, heightColumn:
		if a.Number < b.Number {
			order = -1
		} else if a.Number > b.Number {
			order = 1
		}
	case nameColumn:
		order = strings.Compare(a.Text, b.Text)
	case openColumn:
		if !a.Yes && b.Yes {
			order = -1
		} else if a.Yes && !b.Yes {
			order = 1
		}
	}
	if direction == clause.Descending {
		return -order
	}
	return order
}

func referenceCompare(query randomQuery, a, b randomRow) int {
	if a.Outcome != b.Outcome {
		return a.Outcome - b.Outcome
	}
	for _, key := range query.order {
		if order := referenceCompareValues(key.column, a.Values[key.column], b.Values[key.column], key.direction); order != 0 {
			return order
		}
	}
	if query.byID {
		return a.ID - b.ID
	}
	return 0
}

func referencePartition(row randomRow, columns []int) string {
	var key strings.Builder
	for _, column := range columns {
		value := row.Values[column]
		if !value.Present {
			key.WriteString("missing|")
			continue
		}
		switch column {
		case widthColumn, heightColumn:
			fmt.Fprintf(&key, "%v|", value.Number)
		case nameColumn:
			fmt.Fprintf(&key, "%q|", value.Text)
		case openColumn:
			fmt.Fprintf(&key, "%v|", value.Yes)
		}
	}
	return key.String()
}

// referenceCut keeps the first rows rows of each partition of sorted.
func referenceCut(sorted []randomRow, columns []int, rows int) []randomRow {
	counts := map[string]int{}
	var kept []randomRow
	for _, row := range sorted {
		key := referencePartition(row, columns)
		if counts[key] < rows {
			counts[key]++
			kept = append(kept, row)
		}
	}
	return kept
}

// referenceAnswer sorts rows stably, so rows that tie keep their given order,
// then applies each cut the query sets. It reports which cuts dropped rows.
func referenceAnswer(query randomQuery, rows []randomRow) (answer []randomRow, dropped [3]bool) {
	sorted := slices.Clone(rows)
	slices.SortStableFunc(sorted, func(a, b randomRow) int { return referenceCompare(query, a, b) })
	before := len(sorted)
	if len(query.grouping) > 0 {
		sorted = referenceCut(sorted, query.grouping, 1)
		dropped[0], before = len(sorted) < before, len(sorted)
	}
	if query.perGroup != nil {
		sorted = referenceCut(sorted, query.perGroup, query.perGroupRows)
		dropped[1] = len(sorted) < before
	}
	if query.hasLimit && len(sorted) > query.limit {
		sorted = sorted[:query.limit]
		dropped[2] = true
	}
	return sorted, dropped
}

func randomRows(random *rand.Rand, count int) []randomRow {
	rows := make([]randomRow, count)
	for i := range rows {
		rows[i] = randomRow{ID: i, Outcome: random.IntN(2)}
		for column := range columnCount {
			if random.IntN(4) == 0 {
				continue
			}
			rows[i].Values[column] = randomValue{
				Present: true,
				Number:  float64(random.IntN(3)),
				Text:    []string{"a", "b", "c"}[random.IntN(3)],
				Yes:     random.IntN(2) == 0,
			}
		}
	}
	return rows
}

// randomColumnList returns up to columnCount distinct columns in random order.
func randomColumnList(random *rand.Rand, atLeast int) []int {
	columns := random.Perm(columnCount)
	return columns[:atLeast+random.IntN(columnCount+1-atLeast)]
}

func randomQueryFor(random *rand.Rand, byID bool) randomQuery {
	query := randomQuery{byID: byID}
	for _, column := range randomColumnList(random, 0) {
		query.order = append(query.order, randomKey{column: column, direction: directions[random.IntN(len(directions))]})
	}
	if random.IntN(2) == 0 {
		query.grouping = randomColumnList(random, 1)
	}
	if random.IntN(2) == 0 {
		query.perGroup = randomColumnList(random, 1)
		query.perGroupRows = random.IntN(4)
	}
	if random.IntN(2) == 0 {
		query.hasLimit, query.limit = true, random.IntN(6)
	}
	return query
}

func ids(rows []randomRow) string {
	var text strings.Builder
	for _, row := range rows {
		fmt.Fprintf(&text, "%d,", row.ID)
	}
	return text.String()
}

// TestMatchesReference compares the engine with the literal reference over
// random queries whose last order key is unique, so the answer is exact.
func TestMatchesReference(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	var dropsByCut [3]int
	var missingAscending, missingDescending, missingPartition int
	for range 3000 {
		rows := randomRows(random, random.IntN(13))
		query := randomQueryFor(random, true)
		want, dropped := referenceAnswer(query, rows)
		got := selectRows(t, randomTable, query.engineQuery(), random.Uint64(), rows)
		if ids(got) != ids(want) {
			t.Fatalf("query %+v over %+v: got IDs %s, want %s", query, rows, ids(got), ids(want))
		}
		for cut, didDrop := range dropped {
			if didDrop {
				dropsByCut[cut]++
			}
		}
		for _, key := range query.order {
			if missingAndPresent(rows, key.column) {
				if key.direction == clause.Descending {
					missingDescending++
				} else {
					missingAscending++
				}
			}
		}
		for _, column := range slices.Concat(query.grouping, query.perGroup) {
			if missingTwice(rows, column) {
				missingPartition++
			}
		}
	}
	// Fail closed: the random cases must exercise what they exist to check.
	for cut, count := range dropsByCut {
		if count == 0 {
			t.Errorf("no case dropped a row at cut %d", cut)
		}
	}
	if missingAscending == 0 || missingDescending == 0 || missingPartition == 0 {
		t.Errorf("cases with missing values: ascending key %d, descending key %d, partition column %d; want each above 0",
			missingAscending, missingDescending, missingPartition)
	}
}

func missingAndPresent(rows []randomRow, column int) bool {
	var missing, present bool
	for _, row := range rows {
		missing = missing || !row.Values[column].Present
		present = present || row.Values[column].Present
	}
	return missing && present
}

func missingTwice(rows []randomRow, column int) bool {
	count := 0
	for _, row := range rows {
		if !row.Values[column].Present {
			count++
		}
	}
	return count >= 2
}

// TestTiedAnswerIsOneSomePeerOrderGives checks queries with ties: the engine's
// answer must equal the reference answer for some order of the input rows,
// since a stable sort of each order puts the peers in every possible order.
func TestTiedAnswerIsOneSomePeerOrderGives(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	ambiguous := 0
	for range 300 {
		rows := randomRows(random, 1+random.IntN(5))
		query := randomQueryFor(random, false)
		valid := map[string]bool{}
		for _, order := range permutations(rows) {
			answer, _ := referenceAnswer(query, order)
			valid[ids(answer)] = true
		}
		if len(valid) > 1 {
			ambiguous++
		}
		for range 3 {
			got := ids(selectRows(t, randomTable, query.engineQuery(), random.Uint64(), rows))
			if !valid[got] {
				t.Fatalf("query %+v over %+v: got IDs %s, want one of %v", query, rows, got, valid)
			}
		}
	}
	if ambiguous == 0 {
		t.Error("no case had more than one valid answer")
	}
}

func permutations(rows []randomRow) [][]randomRow {
	if len(rows) <= 1 {
		return [][]randomRow{slices.Clone(rows)}
	}
	var all [][]randomRow
	for i := range rows {
		rest := slices.Concat(rows[:i], rows[i+1:])
		for _, tail := range permutations(rest) {
			all = append(all, append([]randomRow{rows[i]}, tail...))
		}
	}
	return all
}
