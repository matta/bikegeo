package catalog

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/matta/bikegeo/internal/datafile"
)

const twoStemFamilies = `
manual_clamp_height_mm = { value = 38, source = "sample", assumed = true, note = "Manual clamp height." }

[[families]]
source = "sample"
clamp_height_mm = { value = 40, assumed = true, note = "Representative height." }
stems = [{ id = "generic", length_mm = 70, angle_deg = -6 }]

[[families]]
source = "sample"
clamp_height_mm = { value = 44 }
stems = [{ id = "measured", length_mm = 70, angle_deg = -6 }]
`

func TestReadStemsKeepsFamilyHeightsAndAssumptions(t *testing.T) {
	files := fstest.MapFS{stemsFile: {Data: []byte(twoStemFamilies)}}
	inventory, err := readStems(files, datafile.Sources{"sample": "reference"})
	if err != nil {
		t.Fatal(err)
	}
	if len(inventory.options) != 2 {
		t.Fatalf("options = %d, want 2", len(inventory.options))
	}
	for id, height := range map[string]float64{"generic": 40, "measured": 44} {
		if got := inventory.byID[id].Part.ClampHeightMm(); got != height {
			t.Errorf("%s clamp height = %g, want %g", id, got, height)
		}
	}
	if got := inventory.assumptions["generic"]; got.PartID != "generic" ||
		got.Field != "clamp_height_mm" || got.Source != "reference" || got.Note != "Representative height." {
		t.Errorf("generic stem assumption = %+v", got)
	}
	if _, exists := inventory.assumptions["measured"]; exists {
		t.Error("measured stem carries the generic stem's assumption")
	}
	if inventory.manualClampHeightMm != 38 || inventory.manualClampAssumption.Note != "Manual clamp height." {
		t.Errorf("manual clamp = %g mm, %+v", inventory.manualClampHeightMm, inventory.manualClampAssumption)
	}
}

func TestReadStemsRejectsInvalidFields(t *testing.T) {
	for _, test := range []struct {
		name, old, replacement, field string
	}{
		{"missing assumption note", `, note = "Representative height."`, "", "families[0].clamp_height_mm.note"},
		{"unknown key", "assumed = true", "estimated = true", "manual_clamp_height_mm.estimated"},
		{"case-folded duplicate", "angle_deg = -6", "angle_deg = -6, ANGLE_DEG = 30", "families.stems.ANGLE_DEG"},
		{"duplicate stem ID", `id = "measured"`, `id = "generic"`, "families[1].stems[0].id"},
		{"padded stem ID", `id = "measured"`, `id = " measured "`, "families[1].stems[0].id"},
	} {
		t.Run(test.name, func(t *testing.T) {
			data := strings.Replace(twoStemFamilies, test.old, test.replacement, 1)
			files := fstest.MapFS{stemsFile: {Data: []byte(data)}}
			_, err := readStems(files, datafile.Sources{"sample": "reference"})
			var fieldError *datafile.Error
			if !errors.As(err, &fieldError) || fieldError.File != stemsFile || fieldError.Field != test.field {
				t.Errorf("readStems error = %v, want %s field %s", err, stemsFile, test.field)
			}
		})
	}
}
