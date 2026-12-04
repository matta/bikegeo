package compare

import (
	"slices"
	"testing"
)

func coverageRow(frameID string, sizeIndex, forkIndex int, passed ...int) CoverageRow {
	return CoverageRow{
		FrameID:        frameID,
		Size:           string(rune('S' + sizeIndex)),
		ForkID:         string(rune('F' + forkIndex)),
		ScenarioPassed: passed,
		sizeIndex:      sizeIndex,
		forkIndex:      forkIndex,
	}
}

func keysOf(rows []CoverageRow) []RowKey {
	var keys []RowKey
	for _, row := range rows {
		keys = append(keys, row.Key())
	}
	return keys
}

// syntheticCoverage is a two-scenario case worked by hand:
//   - a/S/F and a/S/G tie exactly at [5 5], and b/S/F at [6 4] trades a
//     scenario with them: all three are on the shortlist.
//   - b/T/F [4 4] is dominated by every shortlist row.
//   - c/S/G [5 3] is dominated by all three: b/S/F has 6 ≥ 5 and 4 ≥ 3.
//   - d/S/F [4 3] is also dominated by the dominated b/T/F, which its
//     DominatedBy leaves out.
//   - c/S/F [0 0] is dominated by every other row.
func syntheticCoverage() []CoverageRow {
	return []CoverageRow{
		coverageRow("a", 0, 0, 5, 5),
		coverageRow("a", 0, 1, 5, 5),
		coverageRow("b", 0, 0, 6, 4),
		coverageRow("b", 1, 0, 4, 4),
		coverageRow("c", 0, 0, 0, 0),
		coverageRow("c", 0, 1, 5, 3),
		coverageRow("d", 0, 0, 4, 3),
	}
}

func TestRankCoverageShortlistAndDominators(t *testing.T) {
	rows := syntheticCoverage()
	slices.Reverse(rows) // input order must not matter
	result := rankCoverage(rows, 0, 0)

	a0, a1, b0 := RowKey{"a", "S", "F"}, RowKey{"a", "S", "G"}, RowKey{"b", "S", "F"}
	// Shortlist by nominal coverage, then frame ID, size, and fork order.
	if got, want := keysOf(result.Shortlist), []RowKey{b0, a0, a1}; !slices.Equal(got, want) {
		t.Fatalf("Shortlist = %v, want %v", got, want)
	}
	for _, row := range result.Shortlist {
		if row.DominatedBy != nil {
			t.Errorf("shortlist row %v has DominatedBy %v", row.Key(), row.DominatedBy)
		}
	}
	all := []RowKey{b0, a0, a1}
	want := []struct {
		key         RowKey
		dominatedBy []RowKey
	}{
		{RowKey{"c", "S", "G"}, all},
		{RowKey{"b", "T", "F"}, all},
		{RowKey{"d", "S", "F"}, all},
		{RowKey{"c", "S", "F"}, all},
	}
	if len(result.Dominated) != len(want) {
		t.Fatalf("Dominated = %v, want %d rows", keysOf(result.Dominated), len(want))
	}
	for i, w := range want {
		got := result.Dominated[i]
		if got.Key() != w.key || !slices.Equal(got.DominatedBy, w.dominatedBy) {
			t.Errorf("Dominated[%d] = %v by %v, want %v by %v", i, got.Key(), got.DominatedBy, w.key, w.dominatedBy)
		}
	}
	if result.RowCount != 7 {
		t.Errorf("RowCount = %d, want 7", result.RowCount)
	}
}

// TestRankCoverageFrameRanks checks rank ranges by hand. Frame bests are
// a [5 5], b [6 4], c [5 3], d [4 3]; a row's rank in a scenario is 1 plus the
// other frames whose best is strictly higher, so a row's own frame never
// counts against it.
func TestRankCoverageFrameRanks(t *testing.T) {
	result := rankCoverage(syntheticCoverage(), 0, 0)
	want := map[RowKey][2]int{
		{"a", "S", "F"}: {1, 2}, // s0: b; s1: none
		{"a", "S", "G"}: {1, 2},
		{"b", "S", "F"}: {1, 2}, // s0: none; s1: a
		{"b", "T", "F"}: {2, 3}, // s0: a, c; s1: a
		{"c", "S", "F"}: {4, 4}, // s0 and s1: a, b, d
		{"c", "S", "G"}: {2, 3}, // s0: b; s1: a, b
		{"d", "S", "F"}: {3, 4}, // s0: a, b, c; s1: a, b
	}
	for _, row := range slices.Concat(result.Shortlist, result.Dominated) {
		if got := [2]int{row.MinFrameRank, row.MaxFrameRank}; got != want[row.Key()] {
			t.Errorf("%v frame ranks = %v, want %v", row.Key(), got, want[row.Key()])
		}
	}
}

// TestRankCoveragePruning checks that pruning never drops a shortlist row,
// even when a frame's shortlist rows alone exceed TopPerFrame or the
// shortlist alone exceeds Top.
func TestRankCoveragePruning(t *testing.T) {
	shortlist := []RowKey{{"b", "S", "F"}, {"a", "S", "F"}, {"a", "S", "G"}}
	for _, tc := range []struct {
		name             string
		topPerFrame, top int
		dominated        []RowKey
	}{
		// Dominated order: c/S/G, b/T/F, d/S/F, c/S/F. Frame a's two shortlist
		// rows already exceed 1, and b's one fills it, so b/T/F and the
		// second c row drop.
		{"one per frame", 1, 0, []RowKey{{"c", "S", "G"}, {"d", "S", "F"}}},
		{"four overall", 0, 4, []RowKey{{"c", "S", "G"}}},
		{"two overall", 0, 2, nil},
		{"two per frame and five overall", 2, 5, []RowKey{{"c", "S", "G"}, {"b", "T", "F"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := rankCoverage(syntheticCoverage(), tc.topPerFrame, tc.top)
			if got := keysOf(result.Shortlist); !slices.Equal(got, shortlist) {
				t.Errorf("Shortlist = %v, want %v", got, shortlist)
			}
			if got := keysOf(result.Dominated); !slices.Equal(got, tc.dominated) {
				t.Errorf("Dominated = %v, want %v", got, tc.dominated)
			}
			if result.RowCount != 7 {
				t.Errorf("RowCount = %d, want 7", result.RowCount)
			}
		})
	}
}

func TestRankCoverageEdgeCases(t *testing.T) {
	t.Run("all rows cover nothing", func(t *testing.T) {
		result := rankCoverage([]CoverageRow{coverageRow("a", 0, 0, 0, 0), coverageRow("b", 0, 0, 0, 0)}, 0, 0)
		if len(result.Shortlist) != 2 || len(result.Dominated) != 0 {
			t.Fatalf("Shortlist %v, Dominated %v; want both rows on the shortlist", keysOf(result.Shortlist), keysOf(result.Dominated))
		}
		for _, row := range result.Shortlist {
			if row.MinFrameRank != 1 || row.MaxFrameRank != 1 {
				t.Errorf("%v frame ranks = (%d, %d), want (1, 1)", row.Key(), row.MinFrameRank, row.MaxFrameRank)
			}
		}
	})
	t.Run("an empty row loses to one passing fit", func(t *testing.T) {
		result := rankCoverage([]CoverageRow{coverageRow("a", 0, 0, 0, 0), coverageRow("b", 0, 0, 0, 1)}, 0, 0)
		if got := keysOf(result.Shortlist); !slices.Equal(got, []RowKey{{"b", "S", "F"}}) {
			t.Fatalf("Shortlist = %v, want b only", got)
		}
	})
	t.Run("one scenario", func(t *testing.T) {
		result := rankCoverage([]CoverageRow{coverageRow("a", 0, 0, 3), coverageRow("b", 0, 0, 1), coverageRow("c", 0, 0, 3)}, 0, 0)
		if got := keysOf(result.Shortlist); !slices.Equal(got, []RowKey{{"a", "S", "F"}, {"c", "S", "F"}}) {
			t.Fatalf("Shortlist = %v, want a and c", got)
		}
		if got := result.Dominated[0].DominatedBy; !slices.Equal(got, []RowKey{{"a", "S", "F"}, {"c", "S", "F"}}) {
			t.Fatalf("b DominatedBy = %v, want a and c", got)
		}
		if b := result.Dominated[0]; b.MinFrameRank != 3 || b.MaxFrameRank != 3 {
			t.Errorf("b frame ranks = (%d, %d), want (3, 3)", b.MinFrameRank, b.MaxFrameRank)
		}
	})
}
