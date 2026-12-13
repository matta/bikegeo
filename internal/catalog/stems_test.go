package catalog_test

import (
	"testing"

	"github.com/matta/bikegeo/internal/catalog"
)

func TestStemInventoryUsesIDsAndSignedAngleOrder(t *testing.T) {
	stems := catalog.StemOptions()
	if len(stems) == 0 {
		t.Fatal("catalog has no stems")
	}
	seen := make(map[string]bool, len(stems))
	for index, stem := range stems {
		if stem.ID == "" || seen[stem.ID] {
			t.Fatalf("missing or duplicate stem ID %q", stem.ID)
		}
		seen[stem.ID] = true
		if index == 0 {
			continue
		}
		previous := stems[index-1]
		if previous.Part.LengthMm() > stem.Part.LengthMm() ||
			previous.Part.LengthMm() == stem.Part.LengthMm() && previous.Part.AngleDeg() > stem.Part.AngleDeg() ||
			previous.Part.LengthMm() == stem.Part.LengthMm() && previous.Part.AngleDeg() == stem.Part.AngleDeg() && previous.ID >= stem.ID {
			t.Errorf("stem %q is out of length, signed angle, and ID order after %q", stem.ID, previous.ID)
		}
	}
}
