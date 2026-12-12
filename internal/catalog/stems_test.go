package catalog_test

import (
	"testing"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/pose"
)

func TestStems(t *testing.T) {
	want := []catalog.Stem{
		// 40 mm
		{40, -6}, {40, 0}, {40, 6},
		// 50 mm
		{50, -20}, {50, -17}, {50, -6}, {50, -5}, {50, 0}, {50, 5}, {50, 6},
		// 60 mm
		{60, -30}, {60, -20}, {60, -17}, {60, -12}, {60, -7}, {60, -6},
		{60, 0}, {60, 6}, {60, 7}, {60, 12}, {60, 17}, {60, 30},
		// 70 mm
		{70, -30}, {70, -20}, {70, -17}, {70, -15}, {70, -12}, {70, -10}, {70, -7}, {70, -6},
		{70, 0}, {70, 6}, {70, 7}, {70, 10}, {70, 12}, {70, 15}, {70, 17}, {70, 30},
		// 80 mm
		{80, -30}, {80, -20}, {80, -17}, {80, -12}, {80, -10}, {80, -7}, {80, -6},
		{80, 0}, {80, 6}, {80, 7}, {80, 10}, {80, 12}, {80, 17}, {80, 30},
		// 90 mm
		{90, -30}, {90, -20}, {90, -17}, {90, -15}, {90, -12}, {90, -10}, {90, -7}, {90, -6},
		{90, 0}, {90, 6}, {90, 7}, {90, 10}, {90, 15}, {90, 17}, {90, 30},
		// 100 mm
		{100, -30}, {100, -20}, {100, -17}, {100, -12}, {100, -10}, {100, -7}, {100, -6},
		{100, 0}, {100, 6}, {100, 7}, {100, 10}, {100, 17}, {100, 30},
		// 110 mm
		{110, -30}, {110, -20}, {110, -17}, {110, -12}, {110, -10}, {110, -7}, {110, -6},
		{110, 0}, {110, 6}, {110, 7}, {110, 10}, {110, 17}, {110, 30},
		// 120 mm
		{120, -30}, {120, -20}, {120, -17}, {120, -12}, {120, -10}, {120, -7}, {120, -6},
		{120, 0}, {120, 6}, {120, 7}, {120, 10}, {120, 12}, {120, 17}, {120, 30},
	}

	got := catalog.Stems()
	if len(got) != 107 {
		t.Fatalf("len(Stems()) = %d, want 107", len(got))
	}
	if len(got) != len(want) {
		t.Fatalf("len(Stems()) = %d, want %d", len(got), len(want))
	}

	wantCounts := map[float64]int{
		40: 3, 50: 7, 60: 12, 70: 16, 80: 14, 90: 15, 100: 13, 110: 13, 120: 14,
	}
	gotCounts := make(map[float64]int)
	type key struct {
		L float64
		A pose.Deg
	}
	seen := make(map[key]bool)

	for i, s := range got {
		gotCounts[s.LengthMm]++
		k := key{s.LengthMm, s.AngleDeg}
		if seen[k] {
			t.Fatalf("duplicate stem (%v mm, %v°)", s.LengthMm, s.AngleDeg)
		}
		seen[k] = true
		if i > 0 {
			prev := got[i-1]
			if prev.LengthMm > s.LengthMm || (prev.LengthMm == s.LengthMm && prev.AngleDeg >= s.AngleDeg) {
				t.Fatalf("stems not strictly sorted at %d: %+v then %+v", i, prev, s)
			}
		}
		if s != want[i] {
			t.Errorf("row %d: got (%v, %v), want (%v, %v)", i, s.LengthMm, s.AngleDeg, want[i].LengthMm, want[i].AngleDeg)
		}
	}

	for L, wc := range wantCounts {
		if gotCounts[L] != wc {
			t.Errorf("count for %.0f mm = %d, want %d", L, gotCounts[L], wc)
		}
	}
}

func TestStemOptions(t *testing.T) {
	stems := catalog.Stems()
	options := catalog.StemOptions()
	if len(options) != 107 || len(options) != len(stems) {
		t.Fatalf("StemOptions = %d, Stems = %d, want 107", len(options), len(stems))
	}
	for i, s := range options {
		if s.LengthMm != stems[i].LengthMm || s.AngleDeg != stems[i].AngleDeg {
			t.Errorf("stem option %d = %+v, want %+v", i, s, stems[i])
		}
		if err := s.Validate(); err != nil {
			t.Errorf("stem option %d: %v", i, err)
		}
	}
}
