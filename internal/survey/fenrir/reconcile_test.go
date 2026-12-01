package fenrir

import (
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/survey"
)

// TestFlagRuleDrivesVerdictAndReadings checks that a catalog gap beyond 2σ
// and beyond twice its need is labeled CHECK and gets suggested readings,
// while a gap beyond 2σ but within twice its need, a gap within 2σ, and a gap
// on an output with no need all stay OK with no readings.
func TestFlagRuleDrivesVerdictAndReadings(t *testing.T) {
	rep := survey.Solve(BuildSurvey(FrameForkCoupled), survey.SolveOptions{SuggestNext: true})
	if rep.Status != survey.StatusConverged {
		t.Fatalf("survey failed: %s (%s)", rep.Status, rep.Message)
	}
	out := func(id string) survey.OutputReport {
		t.Helper()
		o, ok := rep.Outputs[id]
		if !ok {
			t.Fatalf("no output %q", id)
		}
		return o
	}
	cases := []struct {
		name                string
		gap                 float64 // measured minus catalog
		diffSigma, chartSig float64
		wantFlag            bool
		wantLabel           string
	}{
		// need 1.5 mm: a 5 mm gap is beyond 2σ and beyond 2 × need.
		{"stack_static", 5, 0.8, 1.0, true, "[CHECK: beyond 2σ and beyond 2× need (3.00 mm)]"},
		// need 2 mm: a 3.5 mm gap is beyond 2σ but within 2 × need.
		{"wheelbase", 3.5, 0.75, 0.5, false, "[OK: beyond 2σ but within 2× need (4.00 mm)]"},
		// need 1 mm: a 0.5 mm gap is within 2σ.
		{"chainstay", 0.5, 1.0, 0.3, false, "[OK]"},
		// no need: a gap beyond 2σ still isn't worth chasing.
		{"hta_static", 1, 0.1, 0.2, false, "[OK: beyond 2σ, but no decision needs this output]"},
	}
	rr := &ReconciliationReport{}
	for _, c := range cases {
		o := out(c.name)
		comp := newComparison(c.name, o, o.Value-c.gap, c.diffSigma, 2*c.chartSig, c.chartSig)
		if comp.Flagged != c.wantFlag {
			t.Errorf("%s: flagged %v, want %v (gap %+.2f, z %+.2f)", c.name, comp.Flagged, c.wantFlag, comp.Diff, comp.ZScore)
		}
		rr.FrameComparisons = append(rr.FrameComparisons, comp)
	}

	text := rr.FormatText()
	for _, c := range cases {
		var line string
		for l := range strings.SplitSeq(text, "\n") {
			if strings.HasPrefix(l, "  - "+c.name+" ") {
				line = l
			}
		}
		if !strings.HasSuffix(line, c.wantLabel) {
			t.Errorf("%s: line %q, want label %q", c.name, line, c.wantLabel)
		}
	}

	rr.FlagDisagreements(rep)
	if len(rep.Flags) != 1 || rep.Flags[0].Output != "stack_static" || len(rep.Flags[0].Helpers) == 0 {
		t.Fatalf("flags = %+v, want only stack_static, with readings", rep.Flags)
	}
	if !strings.Contains(rep.FormatText(), "Flagged Outputs (optional readings, by gain):\n  - stack_static") {
		t.Errorf("flag missing from the survey report:\n%s", rep.FormatText())
	}
}
