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
		FitUncertainty:   FitUncertainty{BrpXMm: 1.5, BrpYMm: 0.75, GripXMm: 1.65, GripYMm: 1.25},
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
	// The target uncertainty includes jig repeatability in both BRP coordinates.
	want := solved.FitUncertainty
	want.BrpXMm = math.Hypot(want.BrpXMm, record.BRPRepeatability.XMm)
	want.BrpYMm = math.Hypot(want.BrpYMm, record.BRPRepeatability.YMm)
	if record.FitUncertainty != want {
		t.Errorf("uncertainty = %+v, want %+v", record.FitUncertainty, want)
	}

	line := []byte("[static_grip_mm]\n  x_mm = 444.3\n")
	if !bytes.Contains(output.Bytes(), line) {
		t.Fatalf("fixture is missing the static grip X line:\n%s", &output)
	}
	missing := bytes.Replace(output.Bytes(), line, []byte("[static_grip_mm]\n"), 1)
	_, err = readFenrir(fstest.MapFS{fenrirFile: {Data: missing}, "sources.toml": {Data: source}})
	var fieldError *datafile.Error
	if !errors.As(err, &fieldError) || fieldError.Field != "static_grip_mm.x_mm" {
		t.Errorf("missing static grip X error = %v, want static_grip_mm.x_mm", err)
	}
}
