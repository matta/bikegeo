// Human-readable text and JSON formatting for survey diagnostic reports.

package survey

import (
	"encoding/json"
	"fmt"
	"slices"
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
			need := ""
			if o.NeedSigma > 0 {
				need = fmt.Sprintf(" (need %.2f)", o.NeedSigma)
				if o.Sigma > o.NeedSigma {
					need = fmt.Sprintf(" (need %.2f, SHORT)", o.NeedSigma)
				}
			}
			fmt.Fprintf(&b, "  - %-22s: %8.2f ± %.3f%s%s   [error budget: %s]\n",
				name, o.Value, o.Sigma, unit, need, srcs)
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

	if r.NeedGaps != nil {
		if len(r.NeedGaps) == 0 {
			b.WriteString("\nPrecision goals met. You can stop measuring.\n")
		} else {
			b.WriteString("\nOutputs Short of Needed Precision:\n")
		}
		for _, g := range r.NeedGaps {
			fmt.Fprintf(&b, "  - %s: σ %.3f against need %.2f (%s)\n", g.Output, g.Sigma, g.NeedSigma, g.NeedWhy)
			if len(g.Helpers) == 0 && r.candidatesRanked {
				b.WriteString("      no candidate reading helps\n")
			}
			for _, c := range g.Helpers {
				for _, e := range c.Effects {
					if e.Output == g.Output {
						fmt.Fprintf(&b, "      %s: σ → %.3f\n", c.Label(), e.SigmaAfter)
						writeAlternatives(&b, "      ", c)
					}
				}
			}
		}
	}

	if len(r.Flags) > 0 {
		b.WriteString("\nFlagged Outputs (optional readings, by gain):\n")
		for _, f := range r.Flags {
			fmt.Fprintf(&b, "  - %s: σ %.3f; %s\n", f.Output, f.Sigma, f.Note)
			for _, c := range f.Helpers {
				for _, e := range c.Effects {
					if e.Output == f.Output {
						fmt.Fprintf(&b, "      %s: σ → %.3f, gain %.2f\n", c.Label(), e.SigmaAfter, c.Gain)
						writeAlternatives(&b, "      ", c)
					}
				}
			}
		}
	}

	flagHelpers := slices.ContainsFunc(r.Flags, func(f OutputFlag) bool { return len(f.Helpers) > 0 })
	if len(r.SuggestedNext) > 0 || len(r.Retakes) > 0 || flagHelpers {
		b.WriteString("\nGain is the sum of (σ² − σ'²)/need² over outputs with a stated need, except check-only outputs that no fit target depends on. It orders candidates; it isn't a recommendation.\n")
	}
	writeCandidates(&b, "New Readings, by Gain", r.SuggestedNext)
	writeCandidates(&b, "Retakes, by Gain", r.Retakes)

	if shown := r.shownIndirect(); len(shown) > 0 {
		b.WriteString("\nIndirect Points (can't be touched directly):\n")
		for _, id := range shown {
			ip := r.Indirect[id]
			fmt.Fprintf(&b, "  - %s: %s\n", id, ip.How)
			if len(ip.Proxies) > 0 {
				fmt.Fprintf(&b, "      touchable nearby: %s\n", strings.Join(ip.Proxies, ", "))
			}
		}
	}

	if len(r.RuledOut) > 0 {
		b.WriteString("\nRuled Out (not suggested):\n")
		var whys []string
		byWhy := make(map[string][]string)
		for _, ro := range r.RuledOut {
			if _, ok := byWhy[ro.Why]; !ok {
				whys = append(whys, ro.Why)
			}
			byWhy[ro.Why] = append(byWhy[ro.Why], strings.Join(ro.IDs, " <-> "))
		}
		for _, why := range whys {
			fmt.Fprintf(&b, "  - %s: %s\n", why, strings.Join(byWhy[why], ", "))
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
	addCandidate := func(c SuggestedMeasurement) {
		add(c.A)
		if c.B != "" {
			add(c.B)
		}
		for _, e := range c.Effects {
			add(e.Output)
		}
	}
	for _, c := range r.SuggestedNext {
		addCandidate(c)
	}
	for _, c := range r.Retakes {
		addCandidate(c)
	}
	for _, id := range r.shownIndirect() {
		add(id)
		for _, p := range r.Indirect[id].Proxies {
			add(p)
		}
	}
	for _, ro := range r.RuledOut {
		for _, id := range ro.IDs {
			add(id)
		}
	}
	for _, g := range r.NeedGaps {
		add(g.Output)
		for _, c := range g.Helpers {
			addCandidate(c)
		}
	}
	for _, f := range r.Flags {
		add(f.Output)
		for _, c := range f.Helpers {
			addCandidate(c)
		}
	}
	if allObservations {
		for _, o := range r.Observations {
			add(o.ID)
		}
	}
	return entries
}

// writeCandidates lists candidates with their largest effects.
func writeCandidates(b *strings.Builder, title string, list []SuggestedMeasurement) {
	if len(list) == 0 {
		return
	}
	fmt.Fprintf(b, "\n%s:\n", title)
	for _, c := range list {
		const shown = 3
		parts := make([]string, 0, shown)
		for i, e := range c.Effects {
			if i == shown {
				break
			}
			parts = append(parts, fmt.Sprintf("%s %.2f→%.2f", e.Output, e.SigmaBefore, e.SigmaAfter))
		}
		more := ""
		if len(c.Effects) > shown {
			more = fmt.Sprintf(" (+%d more)", len(c.Effects)-shown)
		}
		fmt.Fprintf(b, "  - %s gain %.2f: %s%s\n", c.Label(), c.Gain, strings.Join(parts, ", "), more)
		writeAlternatives(b, "    ", c)
	}
}

// writeAlternatives lists a candidate's equivalent readings on their own line.
func writeAlternatives(b *strings.Builder, indent string, c SuggestedMeasurement) {
	if len(c.Alternatives) > 0 {
		fmt.Fprintf(b, "%s  or equivalently: %s\n", indent, strings.Join(c.Alternatives, ", "))
	}
}

// shownIndirect lists, in order of first appearance, the indirect points that
// a listed candidate uses.
func (r *Report) shownIndirect() []string {
	var ids []string
	seen := make(map[string]bool)
	visit := func(c SuggestedMeasurement) {
		for _, id := range c.Indirect {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	for _, g := range r.NeedGaps {
		for _, c := range g.Helpers {
			visit(c)
		}
	}
	for _, f := range r.Flags {
		for _, c := range f.Helpers {
			visit(c)
		}
	}
	for _, c := range append(slices.Clone(r.SuggestedNext), r.Retakes...) {
		visit(c)
	}
	return ids
}
