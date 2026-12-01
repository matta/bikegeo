// Next-measurement candidates: the predicted effect of one more reading on
// every output's uncertainty, weighed against each output's needed precision.

package survey

import (
	"cmp"
	"math"
	"slices"
)

const (
	// maxSuggested caps the overall candidate list.
	maxSuggested = 8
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
	// or 0 when the output states no needed precision.
	Gain float64 `json:"gain"`
}

// SuggestedMeasurement describes a candidate reading and its predicted effect
// on every output it improves.
type SuggestedMeasurement struct {
	Type   string  `json:"type"` // "dist"
	A      string  `json:"a"`
	B      string  `json:"b"`
	SpanMm float64 `json:"span_mm"`
	// Gain is Σ (σ² − σ'²)/need² over outputs with a needed precision: the
	// candidate's progress toward those needs. It orders candidates; it isn't
	// a recommendation.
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

// suggestCandidates evaluates every untried tape between two touchable points
// against every output, using the rank-one (Sherman–Morrison) update of the
// posterior covariance covX at xHat.
func (m *Model) suggestCandidates(xHat []float64, covX [][]float64, outOrder []string, outGrads map[string][]float64, opts SolveOptions) ([]SuggestedMeasurement, []NeedGap) {
	n := len(xHat)
	if n == 0 {
		return []SuggestedMeasurement{}, []NeedGap{}
	}
	specs := make(map[string]OutputSpec, len(m.outputs))
	for _, o := range m.outputs {
		specs[o.ID()] = o
	}
	type outState struct {
		id   string
		need float64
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
		outs = append(outs, outState{id: id, need: specs[id].NeedSigma, vr: vr, cg: matVec(covX, g)})
	}

	rows := m.tapeCandidates(xHat, opts.CandidateSigmaMm)
	all := make([]SuggestedMeasurement, 0, len(rows))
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

	gaps := []NeedGap{}
	for _, o := range outs {
		sigma := math.Sqrt(o.vr)
		if o.need <= 0 || sigma <= o.need {
			continue
		}
		var helpers []SuggestedMeasurement
		for _, c := range all {
			for _, e := range c.Effects {
				if e.Output == o.id {
					helpers = append(helpers, c)
					break
				}
			}
		}
		after := func(c SuggestedMeasurement) float64 {
			for _, e := range c.Effects {
				if e.Output == o.id {
					return e.SigmaAfter
				}
			}
			return math.Inf(1)
		}
		slices.SortStableFunc(helpers, func(a, b SuggestedMeasurement) int {
			return cmp.Compare(after(a), after(b))
		})
		helpers = collapseAlternatives(helpers)
		if len(helpers) > maxHelpersPerGap {
			helpers = helpers[:maxHelpersPerGap]
		}
		gaps = append(gaps, NeedGap{
			Output: o.id, Sigma: roundTo(sigma, 3),
			NeedSigma: o.need, NeedWhy: specs[o.id].NeedWhy,
			Helpers: helpers,
		})
	}

	ranked := make([]SuggestedMeasurement, 0, len(all))
	for _, c := range all {
		if c.Gain > 0 {
			ranked = append(ranked, c)
		}
	}
	slices.SortStableFunc(ranked, func(a, b SuggestedMeasurement) int {
		return cmp.Compare(b.Gain, a.Gain)
	})
	ranked = collapseAlternatives(ranked)
	if len(ranked) > maxSuggested {
		ranked = ranked[:maxSuggested]
	}
	return ranked, gaps
}

// collapseAlternatives keeps the first of each run of candidates with the
// same predicted effects and lists the rest as its alternatives.
func collapseAlternatives(list []SuggestedMeasurement) []SuggestedMeasurement {
	var kept []SuggestedMeasurement
	for _, c := range list {
		merged := false
		for i := range kept {
			if sameEffects(kept[i], c) {
				kept[i].Alternatives = append(kept[i].Alternatives, c.A+" <-> "+c.B)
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

// tapeCandidates returns one normalized row per untried straight-line tape
// between two touchable points at least 25 mm apart. Distance gradients come
// from each point's Jacobian by the chain rule.
func (m *Model) tapeCandidates(xHat []float64, sigmaMm float64) []candidateRow {
	pts := m.touchablePts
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
			if m.directDistSet[canonicalPair(a, b)] {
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
				meta: SuggestedMeasurement{Type: "dist", A: a.ID(), B: b.ID(), SpanMm: roundTo(span, 1)},
				j:    j,
			})
		}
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
