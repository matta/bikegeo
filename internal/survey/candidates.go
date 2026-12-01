// Next-measurement candidates: the predicted effect of one more reading on
// every output's uncertainty, weighed against each output's needed precision.

package survey

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

const (
	// maxSuggested caps the overall candidate list.
	maxSuggested = 8
	// maxRetakes caps the retake list.
	maxRetakes = 5
	// maxHelpersPerGap caps the candidates listed under each output that is
	// short of its needed precision.
	maxHelpersPerGap = 3
	// minEffectFrac is the smallest relative σ drop worth listing as an effect.
	minEffectFrac = 0.02
)

// CandidateEffect is one output's predicted 1σ before and after a candidate reading.
type CandidateEffect struct {
	Output      string  `json:"output"`
	SigmaBefore float64 `json:"sigma_before"`
	SigmaAfter  float64 `json:"sigma_after"`
	// Gain is this output's share of the candidate's gain, (σ² − σ'²)/need²,
	// or 0 when the output states no needed precision or is check-only.
	Gain float64 `json:"gain"`
}

// SuggestedMeasurement describes a candidate reading and its predicted effect
// on every output it improves.
type SuggestedMeasurement struct {
	// Type is "dist" (a straight tape from point A to point B), "plane" (the
	// perpendicular distance from plane A, such as the board or the glass, to
	// point B), or "retake" (repeating existing observation A).
	Type   string  `json:"type"`
	A      string  `json:"a"`
	B      string  `json:"b,omitempty"`
	SpanMm float64 `json:"span_mm,omitempty"`
	// Sigma is the reading's assumed 1σ: CandidateSigmaMm for a new reading,
	// or the observation's own σ for a retake.
	Sigma float64 `json:"sigma"`
	// Excluded marks a retake of an observation the fit excluded as a blunder.
	Excluded bool `json:"excluded,omitempty"`
	// Indirect lists the reading's endpoints that can't be touched directly;
	// Report.Indirect says how each can be reached.
	Indirect []string `json:"indirect,omitempty"`
	// Gain is Σ (σ² − σ'²)/need² over outputs with a needed precision that
	// aren't check-only: the candidate's progress toward the needs a fit
	// target depends on. It orders candidates; it isn't a recommendation.
	Gain    float64           `json:"gain"`
	Effects []CandidateEffect `json:"effects"`
	// Alternatives are other readings with the same predicted effects, within
	// 1% of each σ, so any one of them serves; pick the most practical.
	Alternatives []string `json:"alternatives,omitempty"`
}

// NeedGap lists the candidates that most reduce the uncertainty of one output
// whose σ exceeds its needed precision.
type NeedGap struct {
	Output    string                 `json:"output"`
	Sigma     float64                `json:"sigma"`
	NeedSigma float64                `json:"need_sigma"`
	NeedWhy   string                 `json:"need_why"`
	Helpers   []SuggestedMeasurement `json:"helpers"`
}

type candidateRow struct {
	meta SuggestedMeasurement
	j    []float64 // gradient of the reading divided by its σ
}

// Label names the reading in text output.
func (c SuggestedMeasurement) Label() string {
	var label string
	switch c.Type {
	case "plane":
		label = fmt.Sprintf("plane(%s -> %s) [~%.0f mm]", c.A, c.B, c.SpanMm)
	case "retake":
		if c.Excluded {
			return fmt.Sprintf("retake(%s) [σ %.2f, excluded as a blunder]", c.A, c.Sigma)
		}
		return fmt.Sprintf("retake(%s) [σ %.2f]", c.A, c.Sigma)
	default:
		label = fmt.Sprintf("dist(%s <-> %s) [~%.0f mm]", c.A, c.B, c.SpanMm)
	}
	if len(c.Indirect) > 0 {
		label += " (indirect)"
	}
	return label
}

// shortLabel names the reading in a list of alternatives.
func (c SuggestedMeasurement) shortLabel() string {
	switch c.Type {
	case "plane":
		return c.A + " -> " + c.B
	case "retake":
		return "retake " + c.A
	default:
		return c.A + " <-> " + c.B
	}
}

// suggestCandidates evaluates candidate readings against every output: each
// untried tape between two touchable points, each untried distance from a
// reference plane to a touchable point, and a retake of each existing
// observation that isn't an assumption. It uses the rank-one (Sherman–Morrison) update of the
// posterior covariance covX at xHat.
//
// New readings and retakes are ranked in separate lists, because a retake is
// usually quicker to take but gains less. When every output meets its needed
// precision both lists are empty: measuring can stop, and only flagged outputs
// list optional readings.
//
// all holds every candidate with an effect, for later per-output lookups.
func (m *Model) suggestCandidates(xHat []float64, covX [][]float64, outOrder []string, outGrads map[string][]float64, excluded map[int]bool, opts SolveOptions) (ranked, retakes []SuggestedMeasurement, gaps []NeedGap, all []SuggestedMeasurement) {
	ranked, retakes, gaps = []SuggestedMeasurement{}, []SuggestedMeasurement{}, []NeedGap{}
	n := len(xHat)
	if n == 0 {
		return ranked, retakes, gaps, nil
	}
	specs := make(map[string]OutputSpec, len(m.outputs))
	for _, o := range m.outputs {
		specs[o.ID()] = o
	}
	type outState struct {
		id   string
		need float64 // 0 when the output adds nothing to gain
		vr   float64
		cg   []float64 // covX · grad
	}
	outs := make([]outState, 0, len(outOrder))
	for _, id := range outOrder {
		g := outGrads[id]
		vr := math.Max(0, quadForm(covX, g))
		if vr <= 1e-12 {
			continue
		}
		need := specs[id].NeedSigma
		if specs[id].CheckOnly {
			need = 0
		}
		outs = append(outs, outState{id: id, need: need, vr: vr, cg: matVec(covX, g)})
	}

	rows := m.tapeCandidates(xHat, opts.CandidateSigmaMm)
	rows = append(rows, m.planeCandidates(xHat, opts.CandidateSigmaMm)...)
	rows = append(rows, m.retakeCandidates(xHat, excluded)...)
	all = make([]SuggestedMeasurement, 0, len(rows))
	for _, row := range rows {
		cj := matVec(covX, row.j)
		denom := 1.0 + math.Max(0, dotVec(row.j, cj))
		cand := row.meta
		for _, o := range outs {
			d := dotVec(o.cg, row.j)
			newVar := math.Max(0, o.vr-d*d/denom)
			before, after := math.Sqrt(o.vr), math.Sqrt(newVar)
			if before-after < minEffectFrac*before {
				continue
			}
			gain := 0.0
			if o.need > 0 {
				gain = (o.vr - newVar) / (o.need * o.need)
			}
			cand.Gain += gain
			cand.Effects = append(cand.Effects, CandidateEffect{
				Output:      o.id,
				SigmaBefore: roundTo(before, 3),
				SigmaAfter:  roundTo(after, 3),
				Gain:        roundTo(gain, 3),
			})
		}
		if len(cand.Effects) == 0 {
			continue
		}
		slices.SortStableFunc(cand.Effects, func(a, b CandidateEffect) int {
			if c := cmp.Compare(b.Gain, a.Gain); c != 0 {
				return c
			}
			return cmp.Compare(b.SigmaBefore-b.SigmaAfter, a.SigmaBefore-a.SigmaAfter)
		})
		cand.Gain = roundTo(cand.Gain, 3)
		all = append(all, cand)
	}

	for _, o := range outs {
		sigma, need := math.Sqrt(o.vr), specs[o.id].NeedSigma
		if need <= 0 || sigma <= need {
			continue
		}
		gaps = append(gaps, NeedGap{
			Output: o.id, Sigma: roundTo(sigma, 3),
			NeedSigma: need, NeedWhy: specs[o.id].NeedWhy,
			Helpers: helpersFor(all, o.id, bySigmaAfter),
		})
	}
	if len(gaps) == 0 {
		return ranked, retakes, gaps, all
	}

	for _, c := range all {
		switch {
		case c.Gain <= 0:
		case c.Type == "retake":
			retakes = append(retakes, c)
		default:
			ranked = append(ranked, c)
		}
	}
	byGain := func(a, b SuggestedMeasurement) int { return cmp.Compare(b.Gain, a.Gain) }
	slices.SortStableFunc(ranked, byGain)
	slices.SortStableFunc(retakes, byGain)
	ranked = collapseAlternatives(ranked)
	retakes = collapseAlternatives(retakes)
	// Collapsing can swap in a direct reading with a slightly different gain, so sort again.
	slices.SortStableFunc(ranked, byGain)
	slices.SortStableFunc(retakes, byGain)
	if len(ranked) > maxSuggested {
		ranked = ranked[:maxSuggested]
	}
	if len(retakes) > maxRetakes {
		retakes = retakes[:maxRetakes]
	}
	return ranked, retakes, gaps, all
}

// helperOrder chooses how helpersFor ranks the readings that narrow an output.
type helperOrder int

const (
	// bySigmaAfter puts the reading that leaves the output's σ smallest
	// first: the order for closing a precision gap.
	bySigmaAfter helperOrder = iota
	// byGain puts the reading with the most gain toward fit-target needs
	// first, ties broken by the output's σ after: the order for optional
	// readings once every precision goal is met.
	byGain
)

// helpersFor returns the candidates that narrow output id's σ, ranked by
// order, with equivalent readings collapsed into alternatives.
func helpersFor(all []SuggestedMeasurement, id string, order helperOrder) []SuggestedMeasurement {
	after := func(c SuggestedMeasurement) float64 {
		for _, e := range c.Effects {
			if e.Output == id {
				return e.SigmaAfter
			}
		}
		return math.Inf(1)
	}
	var helpers []SuggestedMeasurement
	for _, c := range all {
		if !math.IsInf(after(c), 1) {
			helpers = append(helpers, c)
		}
	}
	byAfter := func(a, b SuggestedMeasurement) int { return cmp.Compare(after(a), after(b)) }
	rank := byAfter
	switch order {
	case byGain:
		rank = func(a, b SuggestedMeasurement) int {
			if c := cmp.Compare(b.Gain, a.Gain); c != 0 {
				return c
			}
			return byAfter(a, b)
		}
	case bySigmaAfter:
	}
	slices.SortStableFunc(helpers, rank)
	helpers = collapseAlternatives(helpers)
	slices.SortStableFunc(helpers, rank)
	if len(helpers) > maxHelpersPerGap {
		helpers = helpers[:maxHelpersPerGap]
	}
	return helpers
}

// OutputFlag marks an output that a caller found suspect, such as one that
// disagrees with a reference model, and lists the readings that would most
// reduce its uncertainty.
type OutputFlag struct {
	Output  string                 `json:"output"`
	Sigma   float64                `json:"sigma"`
	Note    string                 `json:"note"`
	Helpers []SuggestedMeasurement `json:"helpers"`
}

// FlagOutput records that output id is suspect, with a plain-English note,
// such as a disagreement with a catalog model. When the report was solved
// with SuggestNext, the flag lists optional readings that would narrow it,
// those with the most gain toward fit-target needs first.
func (r *Report) FlagOutput(id, note string) {
	out, ok := r.Outputs[id]
	if !ok {
		return
	}
	r.Flags = append(r.Flags, OutputFlag{Output: id, Sigma: out.Sigma, Note: note, Helpers: helpersFor(r.allCandidates, id, byGain)})
}

// collapseAlternatives keeps the first of each run of candidates with the
// same predicted effects and lists the rest as its alternatives.
func collapseAlternatives(list []SuggestedMeasurement) []SuggestedMeasurement {
	var kept []SuggestedMeasurement
	for _, c := range list {
		merged := false
		for i := range kept {
			if sameEffects(kept[i], c) {
				// Lead with a reading that can be taken directly.
				if len(kept[i].Indirect) > 0 && len(c.Indirect) == 0 {
					alts := append(kept[i].Alternatives, kept[i].shortLabel())
					kept[i], c = c, kept[i]
					kept[i].Alternatives = alts
				} else {
					kept[i].Alternatives = append(kept[i].Alternatives, c.shortLabel())
				}
				merged = true
				break
			}
		}
		if !merged {
			c.Alternatives = nil
			kept = append(kept, c)
		}
	}
	return kept
}

// sameEffects reports whether a and b leave every affected output's σ within
// 1% of its prior value of each other.
func sameEffects(a, b SuggestedMeasurement) bool {
	type pair struct{ before, after float64 }
	byOut := make(map[string]*[2]pair)
	for i, c := range []SuggestedMeasurement{a, b} {
		for _, e := range c.Effects {
			p, ok := byOut[e.Output]
			if !ok {
				p = &[2]pair{{e.SigmaBefore, e.SigmaBefore}, {e.SigmaBefore, e.SigmaBefore}}
				byOut[e.Output] = p
			}
			p[i] = pair{e.SigmaBefore, e.SigmaAfter}
		}
	}
	for _, p := range byOut {
		if math.Abs(p[0].after-p[1].after) > 0.01*p[0].before {
			return false
		}
	}
	return true
}

// endpoints returns the landmarks a suggested reading may use: every
// touchable point and every indirect point, except ruled-out points.
func (m *Model) endpoints() []PointRef {
	var pts []PointRef
	for _, p := range append(slices.Clone(m.touchablePts), m.indirect...) {
		if _, ruled := m.ruledPoints[p.ID()]; !ruled {
			pts = append(pts, p)
		}
	}
	return pts
}

// indirectOf lists which of ids are indirect points.
func (m *Model) indirectOf(ids ...string) []string {
	var out []string
	for _, id := range ids {
		if _, ok := m.indirectHow[id]; ok {
			out = append(out, id)
		}
	}
	return out
}

// tapeCandidates returns one normalized row per untried, not ruled-out
// straight-line tape between two endpoints at least 25 mm apart. Distance
// gradients come from each point's Jacobian by the chain rule.
func (m *Model) tapeCandidates(xHat []float64, sigmaMm float64) []candidateRow {
	pts := m.endpoints()
	if len(pts) < 2 {
		return nil
	}
	sc, err := m.Unpack(xHat)
	if err != nil {
		return nil
	}
	jac := m.pointJacobians(xHat, pts)
	var rows []candidateRow
	for ia := range pts {
		a := pts[ia]
		for ib := ia + 1; ib < len(pts); ib++ {
			b := pts[ib]
			if _, ruled := m.ruledPairs[canonicalPair(a, b)]; ruled || m.directDistSet[canonicalPair(a, b)] {
				continue
			}
			pa, pb := sc.Point(a), sc.Point(b)
			span := pa.DistanceTo(pb)
			if span < 25.0 {
				continue
			}
			u := pb.Sub(pa)
			ux, uy, uz := u.x/span, u.y/span, u.z/span
			ja, jb := jac[a.ID()], jac[b.ID()]
			j := make([]float64, len(xHat))
			for k := range j {
				j[k] = (ux*(jb[0][k]-ja[0][k]) + uy*(jb[1][k]-ja[1][k]) + uz*(jb[2][k]-ja[2][k])) / sigmaMm
			}
			rows = append(rows, candidateRow{
				meta: SuggestedMeasurement{Type: "dist", A: a.ID(), B: b.ID(), SpanMm: roundTo(span, 1), Sigma: sigmaMm, Indirect: m.indirectOf(a.ID(), b.ID())},
				j:    j,
			})
		}
	}
	return rows
}

// planeCandidates returns one normalized row per untried, not ruled-out
// perpendicular distance from a reference plane to an endpoint.
func (m *Model) planeCandidates(xHat []float64, sigmaMm float64) []candidateRow {
	sc, err := m.Unpack(xHat)
	if err != nil {
		return nil
	}
	var rows []candidateRow
	for _, pl := range m.planes {
		for _, p := range m.endpoints() {
			if _, ruled := m.ruledPairs[sortedPair(pl.name.ID(), p.ID())]; ruled || m.directPlaneSet[[2]string{pl.name.ID(), p.ID()}] {
				continue
			}
			plane, pt := pl.name, p
			eval := func(s *Scene) (float64, error) {
				return s.Plane(plane).SignedDistance(s.Point(pt)), nil
			}
			span, _ := eval(sc)
			j := m.scalarGrad(xHat, eval)
			for k := range j {
				j[k] /= sigmaMm
			}
			rows = append(rows, candidateRow{
				meta: SuggestedMeasurement{Type: "plane", A: plane.ID(), B: pt.ID(), SpanMm: roundTo(math.Abs(span), 1), Sigma: sigmaMm, Indirect: m.indirectOf(pt.ID())},
				j:    j,
			})
		}
	}
	return rows
}

// retakeCandidates returns one normalized row per enabled observation that
// isn't an assumption and doesn't read a ruled-out point, at the
// observation's own σ. A retake of an observation
// excluded as a blunder adds a reading the fit doesn't yet have.
func (m *Model) retakeCandidates(xHat []float64, excluded map[int]bool) []candidateRow {
	var rows []candidateRow
	for i, obs := range m.observations {
		if obs.Disabled || obs.Assumption || obs.Sigma <= 0 || slices.ContainsFunc(obs.points, func(id string) bool {
			_, ruled := m.ruledPoints[id]
			return ruled
		}) {
			continue
		}
		j := m.scalarGrad(xHat, obs.Eval)
		for k := range j {
			j[k] /= obs.Sigma
		}
		rows = append(rows, candidateRow{
			meta: SuggestedMeasurement{Type: "retake", A: obs.ID(), Sigma: obs.Sigma, Excluded: excluded[i]},
			j:    j,
		})
	}
	return rows
}

// pointJacobians returns ∂(x, y, z)/∂state for each named point at x, by
// central differences with the same step rule as scalarGrad.
func (m *Model) pointJacobians(x []float64, pts []PointRef) map[string][3][]float64 {
	n := len(x)
	jac := make(map[string][3][]float64, len(pts))
	for _, p := range pts {
		jac[p.ID()] = [3][]float64{make([]float64, n), make([]float64, n), make([]float64, n)}
	}
	xPert := slices.Clone(x)
	const eps = 1e-6
	for k := range n {
		orig := x[k]
		step := eps * math.Max(1.0, math.Abs(orig)*1e-3)
		xPert[k] = orig + step
		scPlus, errP := m.Unpack(xPert)
		xPert[k] = orig - step
		scMinus, errM := m.Unpack(xPert)
		xPert[k] = orig
		if errP != nil || errM != nil {
			continue
		}
		for _, p := range pts {
			plus, minus := scPlus.Point(p), scMinus.Point(p)
			col := jac[p.ID()]
			col[0][k] = (plus.x - minus.x) / (2 * step)
			col[1][k] = (plus.y - minus.y) / (2 * step)
			col[2][k] = (plus.z - minus.z) / (2 * step)
		}
	}
	return jac
}

func matVec(a [][]float64, v []float64) []float64 {
	out := make([]float64, len(a))
	for i, row := range a {
		out[i] = dotVec(row, v)
	}
	return out
}

func dotVec(a, b []float64) float64 {
	s := 0.0
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}
