package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/matta/bikegeo/internal/cliout"
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/survey"
	"github.com/matta/bikegeo/internal/survey/fenrir"
)

// solvedWithSuggestions solves each survey as --suggest-next does. Solving takes
// nearly all the time these tests need, so the tests share one solve per survey.
var solvedWithSuggestions = map[string]func() (solvedSurvey, error){
	"fenrir":         solveOnce(fenrir.FrameForkCoupled),
	"fenrir-catalog": solveOnce(fenrir.FrameCatalog),
	"fenrir-free":    solveOnce(fenrir.FrameFree),
}

func solveOnce(mode fenrir.FrameMode) func() (solvedSurvey, error) {
	return sync.OnceValues(func() (solvedSurvey, error) {
		return solveSurvey(mode, survey.SolveOptions{SuggestNext: true})
	})
}

// printShared prints a shared solve with every observation.
func printShared(t *testing.T, name, format string) string {
	t.Helper()
	solved, err := solvedWithSuggestions[name]()
	if err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	if code := solved.print(format, true, cliout.New(&out), cliout.New(&errBuf)); code != 0 {
		t.Fatalf("%s as %s exited %d: %s", name, format, code, &errBuf)
	}
	return out.String()
}

// TestReadArguments checks which survey and options each command line chooses.
func TestReadArguments(t *testing.T) {
	defaults := survey.SolveOptions{BlunderThreshold: 3} // as geosolve -h states
	changed := survey.SolveOptions{BlunderThreshold: 1, SuggestNext: true, DisableAutoExclude: true}
	coupled := request{frameMode: fenrir.FrameForkCoupled, options: defaults, format: "text"}
	for args, want := range map[string]request{
		"":                             coupled,
		"fenrir":                       coupled,
		"fenrir-fork":                  coupled,
		"fenrir-catalog --format json": {frameMode: fenrir.FrameCatalog, options: defaults, format: "json"},
		"--blunder-threshold 1 --suggest-next --no-auto-exclude --observations fenrir-free": {
			frameMode: fenrir.FrameFree, options: changed, format: "text", showObservations: true,
		},
	} {
		var errBuf bytes.Buffer
		if got, ok := readArguments(strings.Fields(args), cliout.New(&errBuf)); !ok || got != want {
			t.Errorf("%q read as %+v, want %+v (stderr=%s)", args, got, want, &errBuf)
		}
	}
}

func TestUnknownTargetExits2(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"nope"}, &out, &errBuf); code != 2 {
		t.Fatalf("unknown target exited %d, want 2", code)
	}
}

func TestMeasurementLegend(t *testing.T) {
	for target := range solvedWithSuggestions {
		body, legend, ok := strings.Cut(printShared(t, target, "text"), "\nLegend\n")
		if !ok || !strings.Contains(body, "Frame & Fork Agreement") {
			t.Fatal("missing final legend")
		}
		if !strings.Contains(body, "Status: CONVERGED") {
			t.Errorf("expected CONVERGED in text output, got:\n%s", body)
		}
		rows := strings.Split(strings.TrimSpace(legend), "\n")[1:]
		last := ""
		for _, row := range rows {
			fields := strings.Fields(row)
			if len(fields) < 2 || fields[0] <= last {
				t.Fatalf("invalid or unsorted entry %q", row)
			}
			last = fields[0]
		}
		var payload combinedJSON
		if err := json.Unmarshal([]byte(printShared(t, target, "json")), &payload); err != nil {
			t.Fatal(err)
		}
		if payload.Status != survey.StatusConverged {
			t.Errorf("status = %v, want converged", payload.Status)
		}
		check := func(id string) {
			if payload.Legend[id] == "" || !strings.Contains(legend, "  "+id+" ") {
				t.Errorf("missing definition for %q", id)
			}
		}
		for id := range payload.Outputs {
			check(id)
		}
		for _, o := range payload.Observations {
			check(o.ID)
		}
		for _, s := range append(payload.SuggestedNext, payload.Retakes...) {
			check(s.A)
			if s.B != "" {
				check(s.B)
			}
			for _, e := range s.Effects {
				check(e.Output)
			}
		}
		for _, g := range payload.NeedGaps {
			check(g.Output)
		}
		for _, f := range payload.Flags {
			check(f.Output)
			for _, h := range f.Helpers {
				check(h.A)
			}
		}
		for id, want := range map[string]string{"lower_cup_bot_static.x": "lower headset cup", "clamp_to_hb.dx": "behind", "brp_static.y": "70 mm", "hb_static.x": "80 mm"} {
			if !strings.Contains(payload.Legend[id], want) {
				t.Errorf("%s: %q", id, payload.Legend[id])
			}
		}
	}
}

// TestDefaultLegendOmitsHiddenObservations also covers the whole program, from
// its arguments to its exit code.
func TestDefaultLegendOmitsHiddenObservations(t *testing.T) {
	var out, errors bytes.Buffer
	if run([]string{"fenrir", "--format", "text"}, &out, &errors) != 0 {
		t.Fatal(errors.String())
	}
	_, legend, ok := strings.Cut(out.String(), "\nLegend\n")
	if !ok || !strings.Contains(legend, "clamp_to_hb.dx") || !strings.Contains(legend, "HM70 ") || strings.Contains(legend, "HM8.bot ") {
		t.Fatalf("unexpected default legend:\n%s", legend)
	}
}

func TestCLIExportsCoupledFenrirLandmarks(t *testing.T) {
	var exported struct {
		RestingA2cMm float64                  `toml:"resting_fork_a2c_mm"`
		BRP          measurements.Coordinates `toml:"static_brp_mm"`
		Grip         measurements.Coordinates `toml:"static_grip_mm"`
		ClampToGrip  measurements.Coordinates `toml:"static_clamp_to_grip_mm"`
	}
	if _, err := toml.Decode(printShared(t, "fenrir", "toml"), &exported); err != nil {
		t.Fatal(err)
	}
	var solved survey.Report
	if err := json.Unmarshal([]byte(printShared(t, "fenrir", "json")), &solved); err != nil {
		t.Fatal(err)
	}
	for _, field := range []struct {
		name   string
		actual float64
	}{
		{"fork_a2c", exported.RestingA2cMm},
		{"brp_static.x", exported.BRP.XMm}, {"brp_static.y", exported.BRP.YMm},
		{"hb_static.x", exported.Grip.XMm}, {"hb_static.y", exported.Grip.YMm},
		{"clamp_to_hb.dx", exported.ClampToGrip.XMm}, {"clamp_to_hb.dy", exported.ClampToGrip.YMm},
	} {
		output, ok := solved.Outputs[field.name]
		if !ok || field.actual != output.Value {
			t.Errorf("exported %s = %v, solved %v (present: %t)", field.name, field.actual, output.Value, ok)
		}
	}
}
