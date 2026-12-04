package compare

import (
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/scoring"
)

func TestCompareRowsTieBreaks(t *testing.T) {
	shared := scoring.ScoredBuild{Score: scoring.BuildScore{Tier: scoring.FitsAll, Total: 50}}
	better := scoring.ScoredBuild{Score: scoring.BuildScore{Tier: scoring.FitsAll, Total: 60}}

	// Build in expected sorted order, then reverse before sorting so every tie-break is exercised.
	expected := []Row{
		{FrameID: "z", sizeIndex: 9, forkIndex: 9, SagPct: 0, Build: better},
		{FrameID: "a", sizeIndex: 0, forkIndex: 0, SagPct: 20, Build: shared},
		{FrameID: "a", sizeIndex: 0, forkIndex: 1, SagPct: 20, Build: shared},
		{FrameID: "a", sizeIndex: 1, forkIndex: 0, SagPct: 20, Build: shared},
		{FrameID: "b", sizeIndex: 0, forkIndex: 0, SagPct: 20, Build: shared},
	}

	rows := slices.Clone(expected)
	slices.Reverse(rows)
	slices.SortFunc(rows, compareRows)

	for i := range expected {
		if rows[i].FrameID != expected[i].FrameID ||
			rows[i].sizeIndex != expected[i].sizeIndex ||
			rows[i].forkIndex != expected[i].forkIndex ||
			rows[i].SagPct != expected[i].SagPct ||
			rows[i].Build.Score.Total != expected[i].Build.Score.Total {
			t.Fatalf("row %d = %+v, want %+v", i, rows[i], expected[i])
		}
	}
}

// TestCompareRowsIsStrictWeakOrder checks that the row order is a strict
// weak ordering (each row equivalent to itself, swapped arguments flip the
// sign, ordering and equivalence transitive) and that no two rows with
// different frame, size or fork positions are equivalent, so sorting and
// pruning give one deterministic result.
func TestCompareRowsIsStrictWeakOrder(t *testing.T) {
	sign := func(order int) int { return min(max(order, -1), 1) }
	var rows []Row
	for _, score := range []scoring.BuildScore{
		{Tier: scoring.FitsAll, Total: 90, GripR: 0.5, HasBrp: true},
		{Tier: scoring.FitsAll, Total: 80, GripR: 0.5, HasBrp: true},
		{Tier: scoring.FitsGrip, Total: 95, GripR: 0.2, HasBrp: true, BrpMissXMm: -12},
		{Tier: scoring.FitsGrip, Total: 95, GripR: 0.2, HasBrp: true, BrpMissXMm: 12},
	} {
		for _, frameID := range []string{"a", "b"} {
			for _, size := range []int{0, 1} {
				for _, fork := range []int{0, 1} {
					rows = append(rows, Row{FrameID: frameID, sizeIndex: size, forkIndex: fork, Build: scoring.ScoredBuild{Score: score}})
				}
			}
		}
	}
	for i, a := range rows {
		if compareRows(a, a) != 0 {
			t.Fatalf("row %d: compareRows(x, x) != 0", i)
		}
		for j, b := range rows {
			ab := sign(compareRows(a, b))
			if ab != -sign(compareRows(b, a)) {
				t.Fatalf("rows %d, %d: swapped comparisons do not flip sign", i, j)
			}
			sameScore := scoring.CompareFitRank(a.Build.Score, b.Build.Score) == 0
			samePosition := a.FrameID == b.FrameID && a.sizeIndex == b.sizeIndex && a.forkIndex == b.forkIndex
			if (ab == 0) != (sameScore && samePosition) {
				t.Fatalf("rows %d, %d: compareRows = %d with equal fit rank %v and position %v", i, j, ab, sameScore, samePosition)
			}
			for k, c := range rows {
				bc := sign(compareRows(b, c))
				if ab == bc && sign(compareRows(a, c)) != ab {
					t.Fatalf("rows %d, %d, %d: order is not transitive", i, j, k)
				}
			}
		}
	}
}
