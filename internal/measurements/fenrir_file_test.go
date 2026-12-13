package measurements

import (
	"bytes"
	"errors"
	"io/fs"
	"math"
	"testing"
	"testing/fstest"

	"github.com/matta/bikegeo/data"
	"github.com/matta/bikegeo/internal/datafile"
)

func TestSolvedFenrirTOMLRoundTrip(t *testing.T) {
	solved := SolvedLandmarks{
		RestingForkA2cMm: 515,
		StaticBRP:        Coordinates{XMm: -222.25, YMm: 725.15},
		StaticGrip:       Coordinates{XMm: 444.3, YMm: 748.1},
		ClampToGrip:      Coordinates{XMm: -58.5, YMm: 35.5},
		FitUncertainty:   FitUncertainty{BrpXMm: 6, BrpYMm: 0.6, GripXMm: 1.65, GripYMm: 1.25},
	}
	var output bytes.Buffer
	if err := WriteSolvedFenrir(&output, solved); err != nil {
		t.Fatal(err)
	}
	source, err := fs.ReadFile(data.Files(), "sources.toml")
	if err != nil {
		t.Fatal(err)
	}
	record, err := readFenrir(fstest.MapFS{fenrirFile: {Data: output.Bytes()}, "sources.toml": {Data: source}})
	if err != nil {
		t.Fatal(err)
	}
	if record.RestingForkA2cMm != solved.RestingForkA2cMm || record.StaticBRP != solved.StaticBRP ||
		record.StaticGrip != solved.StaticGrip || record.ClampToGrip != solved.ClampToGrip {
		t.Fatalf("settled TOML decode did not retain new outputs: %+v", record)
	}
	// The workshop's 2.5 mm and 0.25 mm repeatability combine with 6 mm
	// and 0.6 mm to form two scaled 5–12–13 triangles.
	want := FitUncertainty{BrpXMm: 6.5, BrpYMm: 0.65, GripXMm: 1.65, GripYMm: 1.25}
	got := record.FitUncertainty
	if math.Abs(got.BrpXMm-want.BrpXMm) > 0.0005 || math.Abs(got.BrpYMm-want.BrpYMm) > 0.0005 ||
		got.GripXMm != want.GripXMm || got.GripYMm != want.GripYMm {
		t.Errorf("uncertainty = %+v, want %+v", record.FitUncertainty, want)
	}
}

func TestFenrirTOMLRequiresStaticGripX(t *testing.T) {
	const missingCoordinate = `
seated_fork_sag_mm = 16
static_brp_mm = { x_mm = -222, y_mm = 725 }
static_grip_mm = { y_mm = 749 }
`
	_, err := readFenrir(fstest.MapFS{fenrirFile: {Data: []byte(missingCoordinate)}})
	var fieldError *datafile.Error
	if !errors.As(err, &fieldError) || fieldError.Field != "static_grip_mm.x_mm" {
		t.Errorf("missing static grip X error = %v, want static_grip_mm.x_mm", err)
	}
}
