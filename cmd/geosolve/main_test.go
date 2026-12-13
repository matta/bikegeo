package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/survey"
)

func TestCLIBuiltinFenrirModes(t *testing.T) {
	for _, mode := range []string{"fenrir", "fenrir-catalog", "fenrir-free"} {
		t.Run(mode, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			code := run([]string{mode, "--suggest-next"}, &out, &errBuf)
			if code != 0 {
				t.Fatalf("mode %s exited %d: stderr=%s out=%s", mode, code, errBuf.String(), out.String())
			}
			if !strings.Contains(out.String(), "Status: CONVERGED") {
				t.Errorf("expected CONVERGED in text output, got:\n%s", out.String())
			}
		})
	}
}

func TestCLIJSONOutputAndUnknownTarget(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"fenrir-catalog", "--format", "json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr=%s)", code, errBuf.String())
	}
	var parsed map[string]any
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON output: %v\n%s", err, out.String())
	}
	if parsed["status"] != "converged" {
		t.Fatalf("status = %v, want converged", parsed["status"])
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"nope"}, &out, &errBuf); code != 2 {
		t.Fatalf("unknown target exited %d, want 2", code)
	}
}

func TestMeasurementLegend(t *testing.T) {
	for _, target := range []string{"", "fenrir-fork", "fenrir-catalog", "fenrir-free"} {
		args := []string{"--suggest-next", "--observations"}
		if target != "" {
			args = append(args, target)
		}
		var out, diagnostic bytes.Buffer
		if run(args, &out, &diagnostic) != 0 {
			t.Fatal(diagnostic.String())
		}
		body, legend, ok := strings.Cut(out.String(), "\nLegend\n")
		if !ok || !strings.Contains(body, "Frame & Fork Agreement") {
			t.Fatal("missing final legend")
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
		out.Reset()
		if run(append(args, "--format=json"), &out, &diagnostic) != 0 {
			t.Fatal(diagnostic.String())
		}
		var payload combinedJSON
		if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
			t.Fatal(err)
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

func TestDefaultLegendOmitsHiddenObservations(t *testing.T) {
	var out, errors bytes.Buffer
	if run(nil, &out, &errors) != 0 {
		t.Fatal(errors.String())
	}
	_, legend, ok := strings.Cut(out.String(), "\nLegend\n")
	if !ok || !strings.Contains(legend, "clamp_to_hb.dx") || !strings.Contains(legend, "HM70 ") || strings.Contains(legend, "HM8.bot ") {
		t.Fatalf("unexpected default legend:\n%s", legend)
	}
}

// TestShortfallReportedWithoutSuggestNext checks that a plain run, without
// --suggest-next, lists outputs short of their need instead of saying the
// precision goals are met. A low blunder threshold excludes enough readings
// on the free-frame survey to leave some output short; which one depends on
// the readings.
func TestShortfallReportedWithoutSuggestNext(t *testing.T) {
	for _, args := range [][]string{
		{"fenrir-free", "--blunder-threshold", "1"},
		{"fenrir-free", "--blunder-threshold", "1", "--suggest-next"},
	} {
		var out, errBuf bytes.Buffer
		if code := run(args, &out, &errBuf); code != 0 {
			t.Fatalf("%v exited %d: %s", args, code, errBuf.String())
		}
		text := out.String()
		if strings.Contains(text, "You can stop measuring") || !strings.Contains(text, "Outputs Short of Needed Precision:\n  - ") {
			t.Errorf("%v: shortfall not reported:\n%s", args, text)
		}
	}
}

func TestCLIExportsCoupledFenrirLandmarks(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"fenrir", "--format", "toml"}, &stdout, &stderr); code != 0 {
		t.Fatalf("geosolve export exited %d: %s", code, &stderr)
	}
	var exported struct {
		RestingA2cMm float64                  `toml:"resting_fork_a2c_mm"`
		BRP          measurements.Coordinates `toml:"static_brp_mm"`
		Grip         measurements.Coordinates `toml:"static_grip_mm"`
		ClampToGrip  measurements.Coordinates `toml:"static_clamp_to_grip_mm"`
	}
	if _, err := toml.Decode(stdout.String(), &exported); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"fenrir", "--format", "json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("geosolve JSON exited %d: %s", code, &stderr)
	}
	var solved survey.Report
	if err := json.Unmarshal(stdout.Bytes(), &solved); err != nil {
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
