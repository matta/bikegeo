package catalog

import (
	"errors"
	"fmt"
	"testing"
	"testing/fstest"

	"github.com/matta/bikegeo/internal/datafile"
)

func TestReadForksRejectsReservedAndCollidingIDs(t *testing.T) {
	const family = `
[[forks]]
id = "sample"
name = "Sample"
source = "example"
travel_mm = 0
steerer = "tapered"
rigid_class = "495"
variants = [{ static_a2c_mm = 490, rake_mm = 44 }, { static_a2c_mm = 492, rake_mm = 52 }]
`
	const other = `
[[forks]]
id = %q
name = "Other"
source = "example"
travel_mm = 0
steerer = "tapered"
rigid_class = "495"
variants = [{ static_a2c_mm = 495, rake_mm = 44 }]
`
	for _, test := range []struct{ id, field string }{
		{"basis", "forks[1].id"},
		{"suspension", "forks[1].id"},
		{"100", "forks[1].id"},
		{"sample-490x44", "forks[0].variants[0]"},
	} {
		t.Run(test.id, func(t *testing.T) {
			files := fstest.MapFS{forksFile: {Data: []byte(family + fmt.Sprintf(other, test.id))}}
			_, err := readForks(files, datafile.Sources{"example": "example.md"}, 514.5)
			var fieldError *datafile.Error
			if !errors.As(err, &fieldError) || fieldError.Field != test.field {
				t.Errorf("readForks error = %v, want %s", err, test.field)
			}
		})
	}
}

func TestChartPrecisionRejectsNegativeSeatTubeRounding(t *testing.T) {
	err := validateChartPrecision("frames[0]", ChartPrecision{SeatTubeLengthMm: -0.5})
	var fieldError *datafile.Error
	if !errors.As(err, &fieldError) || fieldError.Field != "frames[0].chart_precision.seat_tube_length_mm" {
		t.Errorf("validateChartPrecision error = %v, want the seat tube precision field", err)
	}
}
