package clause_test

import (
	"cmp"
	"fmt"
	"testing"

	"github.com/matta/bikegeo/internal/clause"
)

// benchmarkRow is shaped like a /compare setup: five columns that name a
// frame, size, and fork at a sag, an outcome, and today's seven order keys.
type benchmarkRow struct {
	Frame, Size, ForkModel string
	ForkOffset, Sag        float64
	Outcome                int
	Keys                   [7]float64
}

// BenchmarkStartingCompareShape runs about 3 million cheap rows shaped like
// the starting /compare query through the engine: 902 frame, size, and fork
// groups of 3,317 rows each, arriving a group at a time as nested loops
// produce them, ordered by seven keys, grouped by five columns, and cut to 1
// per frame.
func BenchmarkStartingCompareShape(b *testing.B) {
	const (
		frames         = 82
		groupsPerFrame = 11 // 82 × 11 = 902 groups
		rowsPerGroup   = 3317
	)
	table := clause.NewTable(func(a, b *benchmarkRow) int { return cmp.Compare(a.Outcome, b.Outcome) })
	var order []clause.OrderKey[benchmarkRow]
	for key := range 7 {
		direction := clause.Ascending
		if key == 6 {
			direction = clause.Descending
		}
		order = append(order, clause.OrderKey[benchmarkRow]{
			Column:    clause.NewNumberColumn(fmt.Sprint("key", key), func(row *benchmarkRow) clause.Optional[float64] { return clause.Present(row.Keys[key]) }),
			Direction: direction,
		})
	}
	frame := clause.NewTextColumn("frame", func(row *benchmarkRow) clause.Optional[string] { return clause.Present(row.Frame) })
	query := clause.Query[benchmarkRow]{
		Order: order,
		Grouping: []clause.Column[benchmarkRow]{
			frame,
			clause.NewTextColumn("size", func(row *benchmarkRow) clause.Optional[string] { return clause.Present(row.Size) }),
			clause.NewTextColumn("fork_model", func(row *benchmarkRow) clause.Optional[string] { return clause.Present(row.ForkModel) }),
			clause.NewNumberColumn("fork_offset", func(row *benchmarkRow) clause.Optional[float64] { return clause.Present(row.ForkOffset) }),
			clause.NewNumberColumn("sag", func(row *benchmarkRow) clause.Optional[float64] { return clause.Present(row.Sag) }),
		},
		PerGroup: &clause.GroupLimit[benchmarkRow]{Columns: []clause.Column[benchmarkRow]{frame}, Rows: 1},
	}
	frameNames := make([]string, frames)
	for i := range frameNames {
		frameNames[i] = fmt.Sprintf("frame-%02d", i)
	}
	sizeNames := []string{"S", "M", "L", "XL"}
	forkModels := []string{"rigid", "fox34", "sid"}

	b.ReportAllocs()
	for b.Loop() {
		selection, err := table.Select(query)
		if err != nil {
			b.Fatal(err)
		}
		state := uint64(1)
		var row benchmarkRow
		for frameIndex := range frames {
			row.Frame = frameNames[frameIndex]
			for group := range groupsPerFrame {
				row.Size = sizeNames[group%len(sizeNames)]
				row.ForkModel = forkModels[group%len(forkModels)]
				row.ForkOffset = float64(40 + group)
				row.Sag = 0.25
				for range rowsPerGroup {
					// A cheap linear congruential generator gives each row
					// varied keys; the low bits are poor but unimportant here.
					state = state*6364136223846793005 + 1442695040888963407
					row.Outcome = int(state>>61) % 5
					for key := range row.Keys {
						row.Keys[key] = float64((state >> (8 * key)) & 0x3f)
					}
					selection.Add(&row)
				}
			}
		}
		if got := len(selection.Finish()); got != frames {
			b.Fatalf("got %d rows, want %d", got, frames)
		}
	}
}
