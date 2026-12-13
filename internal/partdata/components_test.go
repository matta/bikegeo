package partdata

import (
	"errors"
	"testing"
	"testing/fstest"

	"github.com/matta/bikegeo/internal/datafile"
)

func TestSaddleHeightMustBeAuthored(t *testing.T) {
	files := fstest.MapFS{componentsFile: {Data: []byte(`
[saddle]
rail_center_to_brp_mm = 0
rail_center_to_sit_bones_mm = -47
sit_bones_elevation_mm = 12.75
rail_length_mm = 60
nose_x_mm = 148
tail_x_mm = -127
`)}}
	_, err := readComponents(files, nil)
	var inputError *datafile.Error
	if !errors.As(err, &inputError) || inputError.File != componentsFile || inputError.Field != "saddle.rail_to_brp_height_mm" {
		t.Errorf("readComponents error = %v, want saddle.rail_to_brp_height_mm", err)
	}
}
