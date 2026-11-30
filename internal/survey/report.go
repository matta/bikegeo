// Human-readable text and JSON formatting for survey diagnostic reports.

package survey

import (
	"encoding/json"
	"fmt"
	"strings"
)

// FormatJSON renders r as indented JSON for deterministic programmatic consumption.
func (r *Report) FormatJSON() (string, error) {
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// FormatText renders r as a concise human-readable diagnostic summary.
func (r *Report) FormatText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Survey: %s | Status: %s\n", r.Model, strings.ToUpper(string(r.Status)))
	if r.Status == StatusFailed {
		fmt.Fprintf(&b, "Error: %s\n", r.Message)
		return b.String()
	}

	fmt.Fprintf(&b, "Active Measurements: %d (excluded blunders: %d) | Free Vars: %d (constraint rank: %d) | DOF: %d | Reduced Chi2: %.3f\n",
		r.ActiveMeas, r.ExcludedMeas, r.FreeVars, r.ConstraintRank, r.DOF, r.ReducedChi2)

	if len(r.Unconstrained) > 0 {
		b.WriteString("\nUnconstrained Modes:\n")
		for _, u := range r.Unconstrained {
			if len(u.CoupledVariables) > 1 {
				fmt.Fprintf(&b, "  - %s (sv=%.2e) [mode: %s]\n", u.Variable, u.SingularValue, strings.Join(u.CoupledVariables, ", "))
			} else {
				fmt.Fprintf(&b, "  - %s (sv=%.2e)\n", u.Variable, u.SingularValue)
			}
		}
		return b.String()
	}

	if len(r.OutputOrder) > 0 {
		b.WriteString("\nDerived Outputs (value ± 1σ):\n")
		for _, name := range r.OutputOrder {
			o := r.Outputs[name]
			srcs := "exact / fixed"
			if len(o.TopErrorSources) > 0 {
				srcs = strings.Join(o.TopErrorSources, ", ")
			}
			unit := o.Unit
			if unit == "deg" {
				unit = "°"
			} else if unit != "" {
				unit = " " + unit
			}
			fmt.Fprintf(&b, "  - %-22s: %8.2f ± %.3f%s   [error budget: %s]\n",
				name, o.Value, o.Sigma, unit, srcs)
		}
	}

	b.WriteString("\nSuspect Measurements (Blunders):\n")
	if len(r.Blunders) == 0 {
		b.WriteString("  None\n")
	} else {
		for _, bl := range r.Blunders {
			tag := "flagged"
			if bl.Excluded {
				tag = "auto-excluded"
			}
			fmt.Fprintf(&b, "  - %-14s [%s]: meas=%.2f vs pred=%.2f (diff=%+.2f, std_res=%+.2fσ, red=%.2f) %s\n",
				bl.ID, tag, bl.Measured, bl.Predicted, bl.Residual, bl.StdResidual, bl.Redundancy, bl.Note)
		}
	}

	if len(r.LowRedundancy) > 0 {
		b.WriteString("\nLow Redundancy (Weak Cross-Check, < 0.15):\n")
		for _, lr := range r.LowRedundancy {
			fmt.Fprintf(&b, "  - %-14s: redundancy=%.3f %s\n", lr.ID, lr.Redundancy, lr.Note)
		}
	}

	if len(r.SuggestedNext) > 0 {
		b.WriteString("\nSuggested Next 3D Point-to-Point Measurements:\n")
		for _, s := range r.SuggestedNext {
			fmt.Fprintf(&b, "  - dist(%s <-> %s) [~%.0f mm]: reduces '%s' σ by %.1f%%\n",
				s.A, s.B, s.SpanMm, s.Reduces, s.SigmaDropPct)
		}
	}

	return b.String()
}

// Legend resolves the stable IDs visible in a report. JSON always includes
// the full observation list, while the text command makes that list optional.
func (r *Report) Legend(allObservations bool) map[string]string {
	entries := make(map[string]string)
	add := func(id string) {
		d := r.definitions[id]
		entries[id] = d.Description()
		for _, ref := range r.citations[id] {
			entries[ref.ID()] = ref.Description()
		}
	}
	for id, output := range r.Outputs {
		add(id)
		for _, source := range output.contributors {
			add(source)
		}
	}
	for _, mode := range r.Unconstrained {
		add(mode.Variable)
		for _, id := range mode.ids {
			add(id)
		}
	}
	for _, b := range r.Blunders {
		add(b.ID)
	}
	for _, b := range r.LowRedundancy {
		add(b.ID)
	}
	for _, s := range r.SuggestedNext {
		add(s.A)
		add(s.B)
		add(s.Reduces)
	}
	if allObservations {
		for _, o := range r.Observations {
			add(o.ID)
		}
	}
	return entries
}
