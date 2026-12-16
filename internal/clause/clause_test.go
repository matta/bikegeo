package clause_test

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/clause"
)

// setup is a hand-written row: a frame, size, and fork with a stem, and an
// outcome rank where 0 is best.
type setup struct {
	Name       string
	Frame      string
	Size       string
	Fork       string
	Outcome    int
	StemLength float64
}

var (
	setupTable = clause.NewTable(func(a, b *setup) int { return a.Outcome - b.Outcome })
	frame      = clause.NewTextColumn("frame", func(row *setup) clause.Optional[string] { return clause.Present(row.Frame) })
	size       = clause.NewTextColumn("size", func(row *setup) clause.Optional[string] { return clause.Present(row.Size) })
	fork       = clause.NewTextColumn("fork", func(row *setup) clause.Optional[string] { return clause.Present(row.Fork) })
	stemLength = clause.NewNumberColumn("stem_length", func(row *setup) clause.Optional[float64] { return clause.Present(row.StemLength) })
	byStem     = []clause.OrderKey[setup]{{Column: stemLength}}
)

// selectRows runs query over rows with a chosen tie seed, reusing one row
// buffer the way a producer filling rows in a loop would.
func selectRows[Row any](t *testing.T, table clause.Table[Row], query clause.Query[Row], tieSeed uint64, rows []Row) []Row {
	t.Helper()
	selection, err := clause.SelectWithSeed(table, query, tieSeed)
	if err != nil {
		t.Fatalf("SelectWithSeed: %v", err)
	}
	var buffer Row
	for _, row := range rows {
		buffer = row
		selection.Add(&buffer)
	}
	return selection.Finish()
}

func setupNames(rows []setup) string {
	names := make([]string, len(rows))
	for i, row := range rows {
		names[i] = row.Name
	}
	return strings.Join(names, ",")
}

// checkSetups runs query under several tie seeds; want is fully determined, so
// every seed must give it.
func checkSetups(t *testing.T, query clause.Query[setup], rows []setup, want string) {
	t.Helper()
	for tieSeed := range uint64(8) {
		if got := setupNames(selectRows(t, setupTable, query, tieSeed, rows)); got != want {
			t.Errorf("seed %d: got %s, want %s", tieSeed, got, want)
			return
		}
	}
}

// TestWorkedExample is the design's worked example, given the four rows its
// filter keeps: by shortest stem, one row per frame, size, and fork.
func TestWorkedExample(t *testing.T) {
	rows := []setup{
		{Name: "1", Frame: "krampus", Size: "L", Fork: "fox34", StemLength: 90},
		{Name: "2", Frame: "krampus", Size: "L", Fork: "fox34", StemLength: 100},
		{Name: "4", Frame: "krampus", Size: "XL", Fork: "rigid", StemLength: 110},
		{Name: "5", Frame: "fenrir", Size: "M", Fork: "sid", Outcome: 1, StemLength: 90},
	}
	query := clause.Query[setup]{
		Order:    byStem,
		Grouping: []clause.Column[setup]{frame, size, fork},
		PerGroup: &clause.GroupLimit[setup]{Columns: []clause.Column[setup]{frame}, Rows: 1},
	}
	// Grouping drops row 2, as row 1 has a shorter stem; one per frame drops
	// row 4; row 5 reaches nothing, so its outcome puts it last.
	checkSetups(t, query, rows, "1,5")
	// Two per frame keeps row 4, but not row 2, which grouping removed first.
	query.PerGroup.Rows = 2
	checkSetups(t, query, rows, "1,4,5")
}

// TestLaterCutsWaitForEarlierOnes covers the three pairs of cuts where
// applying the later one to the incoming rows would give a wrong answer.
func TestLaterCutsWaitForEarlierOnes(t *testing.T) {
	// In stem order: two Krampus L rows, then a Krampus XL and a Fenrir M.
	rows := []setup{
		{Name: "krampus-L-90", Frame: "krampus", Size: "L", StemLength: 90},
		{Name: "krampus-L-100", Frame: "krampus", Size: "L", StemLength: 100},
		{Name: "krampus-XL-110", Frame: "krampus", Size: "XL", StemLength: 110},
		{Name: "fenrir-M-120", Frame: "fenrir", Size: "M", StemLength: 120},
	}
	frameAndSize := []clause.Column[setup]{frame, size}
	t.Run("grouping then per-group limit", func(t *testing.T) {
		// Counting both Krampus L rows toward 2 per frame would leave the
		// Krampus XL out.
		query := clause.Query[setup]{
			Order:    byStem,
			Grouping: frameAndSize,
			PerGroup: &clause.GroupLimit[setup]{Columns: []clause.Column[setup]{frame}, Rows: 2},
		}
		checkSetups(t, query, rows, "krampus-L-90,krampus-XL-110,fenrir-M-120")
	})
	t.Run("grouping then limit", func(t *testing.T) {
		// Counting both Krampus L rows toward a limit of 2 would leave one row.
		query := clause.Query[setup]{Order: byStem, Grouping: frameAndSize, Limit: new(2)}
		checkSetups(t, query, rows, "krampus-L-90,krampus-XL-110")
	})
	t.Run("per-group limit then limit", func(t *testing.T) {
		// Counting both Krampus L rows toward a limit of 2 would leave the
		// Fenrir out.
		query := clause.Query[setup]{
			Order:    byStem,
			PerGroup: &clause.GroupLimit[setup]{Columns: []clause.Column[setup]{frame}, Rows: 1},
			Limit:    new(2),
		}
		checkSetups(t, query, rows, "krampus-L-90,fenrir-M-120")
	})
}

// cockpit carries today's order keys for /compare after the outcome.
type cockpit struct {
	Name              string
	BRPAngleMissSize  float64
	BRPHeightMissSize float64
	GripR             float64
	Spacers           float64
	StemLength        float64
	StemAngle         float64
}

// TestTodaysOrderKeys checks that each of today's order keys decides a pair of
// rows equal on every earlier key, even though every later key points the
// other way.
func TestTodaysOrderKeys(t *testing.T) {
	number := func(name string, read func(*cockpit) float64) clause.Column[cockpit] {
		return clause.NewNumberColumn(name, func(row *cockpit) clause.Optional[float64] { return clause.Present(read(row)) })
	}
	order := []clause.OrderKey[cockpit]{
		{Column: number("brp_angle_miss_size", func(row *cockpit) float64 { return row.BRPAngleMissSize })},
		{Column: number("brp_height_miss_size", func(row *cockpit) float64 { return row.BRPHeightMissSize })},
		{Column: number("grip_r", func(row *cockpit) float64 { return row.GripR })},
		{Column: number("spacers", func(row *cockpit) float64 { return row.Spacers })},
		{Column: number("stem_length", func(row *cockpit) float64 { return row.StemLength })},
		{Column: number("stem_angle_size", func(row *cockpit) float64 { return math.Abs(row.StemAngle) })},
		{Column: number("stem_angle", func(row *cockpit) float64 { return row.StemAngle }), Direction: clause.Descending},
	}
	table := clause.NewTable(func(a, b *cockpit) int { return 0 })
	// Each pair's first row is better on the named key alone, and worse on
	// every later key.
	for _, pair := range []struct {
		key           string
		better, worse cockpit
	}{
		{"brp_angle_miss_size",
			cockpit{BRPAngleMissSize: 1, BRPHeightMissSize: 9, GripR: 9, Spacers: 20, StemLength: 110, StemAngle: -10},
			cockpit{BRPAngleMissSize: 2, BRPHeightMissSize: 0, GripR: 0, Spacers: 0, StemLength: 50, StemAngle: 0}},
		{"brp_height_miss_size",
			cockpit{BRPHeightMissSize: 1, GripR: 9, Spacers: 20, StemLength: 110, StemAngle: -10},
			cockpit{BRPHeightMissSize: 2, GripR: 0, Spacers: 0, StemLength: 50, StemAngle: 0}},
		{"grip_r",
			cockpit{GripR: 0.5, Spacers: 20, StemLength: 110, StemAngle: -10},
			cockpit{GripR: 0.6, Spacers: 0, StemLength: 50, StemAngle: 0}},
		{"spacers",
			cockpit{Spacers: 5, StemLength: 110, StemAngle: -10},
			cockpit{Spacers: 10, StemLength: 50, StemAngle: 0}},
		{"stem_length",
			cockpit{StemLength: 90, StemAngle: -10},
			cockpit{StemLength: 100, StemAngle: 0}},
		{"stem_angle_size",
			cockpit{StemLength: 90, StemAngle: -6},
			cockpit{StemLength: 90, StemAngle: 10}},
		{"stem_angle descending",
			cockpit{StemLength: 90, StemAngle: 6},
			cockpit{StemLength: 90, StemAngle: -6}},
	} {
		pair.better.Name, pair.worse.Name = "better", "worse"
		for _, rows := range [][]cockpit{{pair.better, pair.worse}, {pair.worse, pair.better}} {
			for tieSeed := range uint64(4) {
				got := selectRows(t, table, clause.Query[cockpit]{Order: order}, tieSeed, rows)
				if len(got) != 2 || got[0].Name != "better" {
					t.Errorf("%s, seed %d: got %+v, want better first", pair.key, tieSeed, got)
				}
			}
		}
	}
}

// TestTiedRowsAreShuffled uses the design's example: a Havok S, a Havok M,
// and a Krampus L tie on every key, so one per frame gives the Krampus and
// either Havok, in either order, and different seeds give different answers.
func TestTiedRowsAreShuffled(t *testing.T) {
	rows := []setup{
		{Name: "havok-S", Frame: "havok", Size: "S"},
		{Name: "havok-M", Frame: "havok", Size: "M"},
		{Name: "krampus-L", Frame: "krampus", Size: "L"},
	}
	query := clause.Query[setup]{
		Order:    byStem,
		PerGroup: &clause.GroupLimit[setup]{Columns: []clause.Column[setup]{frame}, Rows: 1},
	}
	valid := []string{"havok-S,krampus-L", "havok-M,krampus-L", "krampus-L,havok-S", "krampus-L,havok-M"}
	seen := map[string]bool{}
	for tieSeed := range uint64(32) {
		got := setupNames(selectRows(t, setupTable, query, tieSeed, rows))
		if !slices.Contains(valid, got) {
			t.Fatalf("seed %d: got %s, want the Krampus and one Havok", tieSeed, got)
		}
		seen[got] = true
	}
	if len(seen) < 2 {
		t.Errorf("32 seeds gave only %v; tied rows must be shuffled", seen)
	}
}

func TestRejections(t *testing.T) {
	cases := []struct {
		name  string
		query clause.Query[setup]
		check func(err error) bool
	}{
		{"order names a column twice",
			clause.Query[setup]{Order: []clause.OrderKey[setup]{{Column: frame}, {Column: frame, Direction: clause.Descending}}},
			duplicate(clause.Order, "frame")},
		{"grouping names a column twice",
			clause.Query[setup]{Grouping: []clause.Column[setup]{frame, size, frame}},
			duplicate(clause.Grouping, "frame")},
		{"per-group limit names a column twice",
			clause.Query[setup]{PerGroup: &clause.GroupLimit[setup]{Columns: []clause.Column[setup]{size, size}, Rows: 1}},
			duplicate(clause.PerGroup, "size")},
		{"per-group limit has no columns",
			clause.Query[setup]{PerGroup: &clause.GroupLimit[setup]{Rows: 1}},
			func(err error) bool {
				var target *clause.GroupLimitWithoutColumnsError
				return errors.As(err, &target)
			}},
		{"per-group limit is negative",
			clause.Query[setup]{PerGroup: &clause.GroupLimit[setup]{Columns: []clause.Column[setup]{frame}, Rows: -1}},
			negative(clause.PerGroup)},
		{"limit is negative",
			clause.Query[setup]{Limit: new(-1)},
			negative(clause.Limit)},
	}
	for _, tc := range cases {
		if _, err := setupTable.Select(tc.query); !tc.check(err) {
			t.Errorf("%s: got %v", tc.name, err)
		}
	}
}

func duplicate(want clause.Clause, column string) func(error) bool {
	return func(err error) bool {
		var target *clause.DuplicateColumnError
		return errors.As(err, &target) && target.Clause == want && target.Column == column
	}
}

func negative(want clause.Clause) func(error) bool {
	return func(err error) bool {
		var target *clause.NegativeLimitError
		return errors.As(err, &target) && target.Clause == want
	}
}

// TestMissingValuesSortLast checks that a row missing the order key's value
// comes after the others whichever way the key runs, but that the fixed first
// key still outranks it.
func TestMissingValuesSortLast(t *testing.T) {
	room := clause.NewNumberColumn("room", func(row *setup) clause.Optional[float64] {
		if row.StemLength == 0 {
			return clause.Missing[float64]()
		}
		return clause.Present(row.StemLength)
	})
	rows := []setup{
		{Name: "missing"},
		{Name: "missed-fit", Outcome: 1, StemLength: 15},
		{Name: "small", StemLength: 10},
		{Name: "large", StemLength: 20},
	}
	checkSetups(t, clause.Query[setup]{Order: []clause.OrderKey[setup]{{Column: room}}}, rows, "small,large,missing,missed-fit")
	checkSetups(t, clause.Query[setup]{Order: []clause.OrderKey[setup]{{Column: room, Direction: clause.Descending}}}, rows, "large,small,missing,missed-fit")
}

func TestZeroLimitsReturnNoRows(t *testing.T) {
	rows := []setup{{Name: "a", Frame: "krampus"}, {Name: "b", Frame: "fenrir"}}
	for _, query := range []clause.Query[setup]{
		{Limit: new(0)},
		{PerGroup: &clause.GroupLimit[setup]{Columns: []clause.Column[setup]{frame}, Rows: 0}},
		{Grouping: []clause.Column[setup]{frame}, Limit: new(0)},
	} {
		if got := selectRows(t, setupTable, query, 1, rows); len(got) != 0 {
			t.Errorf("query %+v: got %d rows, want none", query, len(got))
		}
	}
}
