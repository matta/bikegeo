package clause_test

import (
	"cmp"
	"math/rand/v2"
	"strconv"
	"testing"

	"github.com/matta/bikegeo/internal/clause"
	"github.com/matta/bikegeo/internal/clausetest"
)

// These tests check the engine against clausetest's literal answer over random
// rows and random queries.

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

type randomColumn = clausetest.Column[randomRow, randomRow]

var (
	randomTable     = clause.NewTable(func(a, b *randomRow) int { return cmp.Compare(a.Outcome, b.Outcome) })
	randomReference = clausetest.Reference[randomRow, randomRow]{
		First:    func(a, b randomRow) int { return a.Outcome - b.Outcome },
		Identify: func(row randomRow) string { return strconv.Itoa(row.ID) },
	}
	randomColumns = []*randomColumn{
		{
			Read: func(row randomRow) clausetest.Value {
				return referenceValue(row.Values[0], clausetest.Number(row.Values[0].Number))
			},
			Engine: clause.NewNumberColumn("width", func(row *randomRow) clause.Optional[float64] {
				return engineValue(row.Values[0], row.Values[0].Number)
			}),
		},
		{
			Read: func(row randomRow) clausetest.Value {
				return referenceValue(row.Values[1], clausetest.Number(row.Values[1].Number))
			},
			Engine: clause.NewNumberColumn("height", func(row *randomRow) clause.Optional[float64] {
				return engineValue(row.Values[1], row.Values[1].Number)
			}),
		},
		{
			Read: func(row randomRow) clausetest.Value {
				return referenceValue(row.Values[2], clausetest.Text(row.Values[2].Text))
			},
			Engine: clause.NewTextColumn("name", func(row *randomRow) clause.Optional[string] {
				return engineValue(row.Values[2], row.Values[2].Text)
			}),
		},
		{
			Read: func(row randomRow) clausetest.Value {
				return referenceValue(row.Values[3], clausetest.YesNo(row.Values[3].Yes))
			},
			Engine: clause.NewYesNoColumn("open", func(row *randomRow) clause.Optional[bool] {
				return engineValue(row.Values[3], row.Values[3].Yes)
			}),
		},
	}
	idColumn = &randomColumn{
		Read:   func(row randomRow) clausetest.Value { return clausetest.Number(float64(row.ID)) },
		Engine: clause.NewNumberColumn("id", func(row *randomRow) clause.Optional[float64] { return clause.Present(float64(row.ID)) }),
	}
)

func referenceValue(source randomValue, value clausetest.Value) clausetest.Value {
	if !source.Present {
		return clausetest.Missing()
	}
	return value
}

func engineValue[Value any](source randomValue, value Value) clause.Optional[Value] {
	if !source.Present {
		return clause.Missing[Value]()
	}
	return clause.Present(value)
}

func randomRows(random *rand.Rand, count int) []randomRow {
	rows := make([]randomRow, count)
	for i := range rows {
		rows[i] = randomRow{ID: i, Outcome: random.IntN(2)}
		for column := range rows[i].Values {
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

func randomShape(tiebreak []*randomColumn) clausetest.RandomShape[randomRow, randomRow] {
	return clausetest.RandomShape[randomRow, randomRow]{Columns: randomColumns, MaxColumns: len(randomColumns), MaxLimit: 5, Tiebreak: tiebreak}
}

// TestMatchesReference compares the engine with the literal reference over
// random queries whose last order key is unique, so the answer is exact.
func TestMatchesReference(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	var coverage clausetest.Coverage
	for range 3000 {
		rows := randomRows(random, 1+random.IntN(12))
		query := clausetest.RandomQuery(random, randomShape([]*randomColumn{idColumn}))
		want := randomReference.AnswerKey(randomReference.Answer(query, rows, &coverage))
		got := randomReference.AnswerKey(selectRows(t, randomTable, query.Clause(), random.Uint64(), rows))
		if got != want {
			t.Fatalf("query %v over %+v: got IDs %s, want %s", query, rows, got, want)
		}
	}
	coverage.RequireExercised(t)
}

// TestTiedAnswerIsOneSomePeerOrderGives checks queries with ties: the engine's
// answer must be one that some order of the peers gives.
func TestTiedAnswerIsOneSomePeerOrderGives(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	ambiguous := 0
	for range 300 {
		rows := randomRows(random, 1+random.IntN(5))
		query := clausetest.RandomQuery(random, randomShape(nil))
		valid := randomReference.EveryPeerOrderAnswer(t, query, rows)
		if len(valid) > 1 {
			ambiguous++
		}
		for range 3 {
			got := randomReference.AnswerKey(selectRows(t, randomTable, query.Clause(), random.Uint64(), rows))
			if !valid[got] {
				t.Fatalf("query %v over %+v: got IDs %s, want one of %v", query, rows, got, valid)
			}
		}
	}
	if ambiguous == 0 {
		t.Error("no case had more than one valid answer")
	}
}
