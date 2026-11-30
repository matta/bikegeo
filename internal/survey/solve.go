// Two-pass robust and Gauss-Markov least-squares solver, observability SVD
// check, iterative blunder snooping, covariance propagation, and Sherman-Morrison
// next-measurement ranking.

package survey

import (
	"cmp"
	"fmt"

	"math"
	"slices"

	"github.com/matta/bikegeo/internal/pose"
)

// SolveStatus classifies the outcome of Solve.
type SolveStatus string

const (
	StatusConverged        SolveStatus = "converged"
	StatusUnderConstrained SolveStatus = "under_constrained"
	StatusFailed           SolveStatus = "failed"
)

// ExitCode maps s to the CLI exit contract (0 = converged, 1 = under-constrained, 2 = failed).
func (s SolveStatus) ExitCode() int {
	switch s {
	case StatusConverged:
		return 0
	case StatusUnderConstrained:
		return 1
	case StatusFailed:
		return 2
	default:
		return 2
	}
}

// SolveOptions configures blunder detection and next-measurement ranking.
type SolveOptions struct {
	BlunderThreshold   float64 // Standardized residual threshold (default 3.0)
	SuggestNext        bool    // Rank candidate 3D dist measurements between touchable points
	CandidateSigmaMm   float64 // Assumed tape-measure sigma for candidates (default 1.5 mm)
	DisableAutoExclude bool    // Keep flagged blunders inside the L2 fit instead of iterative snooping
}

func (o SolveOptions) withDefaults() SolveOptions {
	if o.BlunderThreshold <= 0 {
		o.BlunderThreshold = 3.0
	}
	if o.CandidateSigmaMm <= 0 {
		o.CandidateSigmaMm = 1.5
	}
	return o
}

// UnconstrainedMode describes one nullspace direction of the Jacobian.
type UnconstrainedMode struct {
	ids              []string
	Variable         string   `json:"variable"`
	SingularValue    float64  `json:"singular_value"`
	CoupledVariables []string `json:"coupled_variables,omitempty"`
}

// BlunderReport summarizes a measurement flagged above BlunderThreshold.
type BlunderReport struct {
	ID          string  `json:"id"`
	Measured    float64 `json:"measured"`
	Predicted   float64 `json:"predicted"`
	Residual    float64 `json:"residual"`
	Sigma       float64 `json:"sigma"`
	StdResidual float64 `json:"std_residual"`
	Redundancy  float64 `json:"redundancy"`
	Excluded    bool    `json:"excluded"`
	Note        string  `json:"note,omitempty"`
}

// LowRedundancyReport flags an active measurement with weak cross-checking (redundancy < 0.15).
type LowRedundancyReport struct {
	ID         string  `json:"id"`
	Redundancy float64 `json:"redundancy"`
	Note       string  `json:"note,omitempty"`
}

// ObservationDiagnostic records the solved prediction, residual, leverage, and
// status of a single observation in the survey.
type ObservationDiagnostic struct {
	ID          string  `json:"id"`
	Measured    float64 `json:"measured"`
	Predicted   float64 `json:"predicted"`
	Residual    float64 `json:"residual"`
	Sigma       float64 `json:"sigma"`
	StdResidual float64 `json:"std_residual"`
	Redundancy  float64 `json:"redundancy"`
	Status      string  `json:"status"` // "inlier", "excluded_blunder", "flagged_blunder", "disabled"
	Note        string  `json:"note,omitempty"`
}

// OutputReport holds the solved value, 1-sigma uncertainty, and top variance
// contributors for one derived output.
type OutputReport struct {
	contributors    []string
	Value           float64  `json:"value"`
	Sigma           float64  `json:"sigma"`
	Unit            string   `json:"unit"`
	TopErrorSources []string `json:"top_error_sources"`
}

// SuggestedMeasurement describes a candidate 3D point-to-point distance
// measurement and its predicted percentage sigma reduction on a target output.
type SuggestedMeasurement struct {
	Type         string  `json:"type"`
	A            string  `json:"a"`
	B            string  `json:"b"`
	SpanMm       float64 `json:"span_mm"`
	Reduces      string  `json:"reduces"`
	SigmaDropPct float64 `json:"sigma_drop_pct"`
}

// Report is the complete diagnostic result of solving a survey Model.
type Report struct {
	citations      map[string][]Definition
	definitions    map[string]Definition
	Model          string                  `json:"model"`
	Status         SolveStatus             `json:"status"`
	Message        string                  `json:"message,omitempty"`
	ActiveMeas     int                     `json:"active_measurements"`
	ExcludedMeas   int                     `json:"excluded_measurements"`
	FreeVars       int                     `json:"free_variables"`
	ConstraintRank int                     `json:"constraint_rank"`
	DOF            int                     `json:"dof"`
	ReducedChi2    float64                 `json:"reduced_chi2"`
	Unconstrained  []UnconstrainedMode     `json:"unconstrained"`
	Outputs        map[string]OutputReport `json:"outputs"`
	OutputOrder    []string                `json:"-"`
	Blunders       []BlunderReport         `json:"blunders"`
	LowRedundancy  []LowRedundancyReport   `json:"low_redundancy"`
	Observations   []ObservationDiagnostic `json:"observations,omitempty"`
	SuggestedNext  []SuggestedMeasurement  `json:"suggested_next"`
	Scene          *Scene                  `json:"-"`
	varNames       []string
	covX           [][]float64
	outputGrads    map[string][]float64
}

// OutputCovariance returns the posterior covariance Cov(outA, outB) between two
// named outputs, enabling correlated 2D uncertainty propagation (such as
// rotating static landmarks into DynamicWorld).
func (r *Report) OutputCovariance(outA, outB string) (float64, bool) {
	if r == nil || r.covX == nil {
		return 0, false
	}
	ga, okA := r.outputGrads[outA]
	gb, okB := r.outputGrads[outB]
	if !okA || !okB {
		return 0, false
	}
	sum := 0.0
	for i, ai := range ga {
		if ai == 0 {
			continue
		}
		rowSum := 0.0
		for j, bj := range gb {
			rowSum += r.covX[i][j] * bj
		}
		sum += ai * rowSum
	}
	return sum, true
}

type evalResult struct {
	residuals         []float64
	numConstraintRows int
	obsIndices        []int // maps measurement residual offset -> index in m.observations
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func (m *Model) evalActive(x []float64, activeObs []bool) (evalResult, error) {
	sc, err := m.Unpack(x)
	if err != nil {
		return evalResult{}, err
	}
	var res []float64
	for _, c := range m.constraints {
		rows, err := c.eval(sc)
		if err != nil {
			return evalResult{}, err
		}
		for _, row := range rows {
			if !isFinite(row.value) {
				return evalResult{}, fmt.Errorf("non-finite residual in constraint %q", c.id)
			}
			res = append(res, row.value)
		}
	}
	numC := len(res)
	var obsIdx []int
	for i, obs := range m.observations {
		if obs.Disabled || !activeObs[i] {
			continue
		}
		pred, err := obs.Eval(sc)
		if err != nil {
			return evalResult{}, err
		}
		diff := pred - obs.Measured
		if obs.IsAngle {
			diff = float64(WrapSignedDeg(pose.Deg(diff)))
		}
		rVal := diff / obs.Sigma
		if !isFinite(rVal) {
			return evalResult{}, fmt.Errorf("non-finite residual in observation %q", obs.ID())
		}
		res = append(res, rVal)
		obsIdx = append(obsIdx, i)
	}
	return evalResult{
		residuals:         res,
		numConstraintRows: numC,
		obsIndices:        obsIdx,
	}, nil
}

func (m *Model) numericalJacobian(x []float64, activeObs []bool) ([][]float64, evalResult, error) {
	base, err := m.evalActive(x, activeObs)
	if err != nil {
		return nil, evalResult{}, err
	}
	rows := len(base.residuals)
	n := len(x)
	jac := make([][]float64, rows)
	for i := range rows {
		jac[i] = make([]float64, n)
	}
	const eps = 1e-6
	xPert := make([]float64, n)
	copy(xPert, x)
	for j := range n {
		orig := x[j]
		step := eps * math.Max(1.0, math.Abs(orig)*1e-3)
		xPert[j] = orig + step
		plus, err := m.evalActive(xPert, activeObs)
		if err != nil {
			return nil, evalResult{}, err
		}
		xPert[j] = orig - step
		minus, err := m.evalActive(xPert, activeObs)
		if err != nil {
			return nil, evalResult{}, err
		}
		xPert[j] = orig
		inv2 := 1.0 / (2.0 * step)
		for i := range rows {
			jac[i][j] = (plus.residuals[i] - minus.residuals[i]) * inv2
		}
	}
	return jac, base, nil
}

func objectiveValue(ev evalResult, softL1Meas bool) float64 {
	sum := 0.0
	for i, r := range ev.residuals {
		if !softL1Meas || i < ev.numConstraintRows {
			sum += 0.5 * r * r
		} else {
			// Pseudo-Huber / soft_l1 loss: sqrt(1 + r^2) - 1 (matches ½ * 2*(sqrt(1+r^2)-1)).
			sum += math.Sqrt(1.0+r*r) - 1.0
		}
	}
	return sum
}

func irlsWeights(ev evalResult, softL1Meas bool) []float64 {
	w := make([]float64, len(ev.residuals))
	for i, r := range ev.residuals {
		if !softL1Meas || i < ev.numConstraintRows {
			w[i] = 1.0
		} else {
			w[i] = 1.0 / math.Sqrt(1.0+r*r)
		}
	}
	return w
}

func (m *Model) minimizeLM(xInit []float64, activeObs []bool, softL1Meas bool) ([]float64, error) {
	n := len(xInit)
	x := make([]float64, n)
	copy(x, xInit)
	if n == 0 {
		_, err := m.evalActive(x, activeObs)
		return x, err
	}

	lambda := 1e-3
	const maxIter = 200
	for range maxIter {
		jac, ev, err := m.numericalJacobian(x, activeObs)
		if err != nil {
			return nil, err
		}
		curObj := objectiveValue(ev, softL1Meas)
		weights := irlsWeights(ev, softL1Meas)
		ata := normalMatrix(jac, weights, n)

		rhs := make([]float64, n)
		maxGrad := 0.0
		for rowIdx, row := range jac {
			wr := weights[rowIdx] * ev.residuals[rowIdx]
			for j := range n {
				rhs[j] -= row[j] * wr
			}
		}
		for j := range n {
			if abs := math.Abs(rhs[j]); abs > maxGrad {
				maxGrad = abs
			}
		}
		if maxGrad < 1e-10 {
			return x, nil
		}

		accepted := false
		xCand := make([]float64, n)
		for range 25 {
			dx := solveDampedNormal(ata, rhs, lambda)
			maxStep := 0.0
			for j := range n {
				xCand[j] = x[j] + dx[j]
				if abs := math.Abs(dx[j]); abs > maxStep {
					maxStep = abs
				}
			}
			if maxStep < 1e-10 {
				accepted = true
				copy(x, xCand)
				return x, nil
			}
			candEv, err := m.evalActive(xCand, activeObs)
			if err == nil {
				candObj := objectiveValue(candEv, softL1Meas)
				if candObj <= curObj+1e-13 {
					copy(x, xCand)
					lambda = math.Max(1e-9, lambda*0.3)
					accepted = true
					if math.Abs(curObj-candObj) < 1e-13 && maxStep < 1e-7 {
						return x, nil
					}
					break
				}
			}
			lambda *= 4.0
			if lambda > 1e12 {
				break
			}
		}
		if !accepted {
			return x, nil
		}
	}
	return x, nil
}

func findUnconstrainedModes(jac [][]float64, varNames []string, tol float64) []UnconstrainedMode {
	n := len(varNames)
	if n == 0 {
		return nil
	}
	vals, vecs := jacobiEigenSym(normalMatrix(jac, nil, n))
	var modes []UnconstrainedMode
	for k := n - 1; k >= 0; k-- {
		sv := math.Sqrt(math.Max(vals[k], 0))
		if sv >= tol {
			continue
		}
		bestIdx := 0
		bestAbs := -1.0
		var ids, coupled []string
		for i := range n {
			amp := math.Abs(vecs[i][k])
			if amp > bestAbs {
				bestAbs = amp
				bestIdx = i
			}
			if amp >= 0.20 {
				ids = append(ids, varNames[i])
				coupled = append(coupled, fmt.Sprintf("%s (%+.2f)", varNames[i], vecs[i][k]))
			}
		}
		modes = append(modes, UnconstrainedMode{
			ids: ids, Variable: varNames[bestIdx],
			SingularValue:    sv,
			CoupledVariables: coupled,
		})
	}
	return modes
}

// Solve runs the two-pass robust + Gauss-Markov least-squares adjustment and
// full metrology diagnostic pipeline on m.
func Solve(m *Model, opts SolveOptions) (report *Report) {
	definitions, err := m.reportDefinitions()
	if err != nil {
		return &Report{Model: m.name, Status: StatusFailed, Message: err.Error()}
	}
	defer func() {
		if e := recover(); e != nil {
			if issue, ok := e.(lookupError); ok {
				report = &Report{Model: m.name, Status: StatusFailed, Message: issue.Error()}
			} else {
				panic(e)
			}
		}
		report.definitions = definitions
		report.citations = make(map[string][]Definition)
		for _, o := range m.observations {
			if len(o.References) > 0 {
				report.citations[o.ID()] = o.References
			}
		}
	}()
	if m.err != nil {
		return &Report{Model: m.name, Status: StatusFailed, Message: m.err.Error()}
	}
	// An under-constrained model can return before output and disabled reading
	// callbacks are used. Check their references at the initial scene as well.
	if scene, err := m.Unpack(m.x0); err == nil {
		for _, out := range m.outputs {
			_, _ = out.Eval(scene)
		}
		for _, obs := range m.observations {
			if obs.Disabled {
				_, _ = obs.Eval(scene)
			}
		}
	}
	opts = opts.withDefaults()
	n := len(m.x0)

	activeAll := make([]bool, len(m.observations))
	enabledCount := 0
	for i, obs := range m.observations {
		if !obs.Disabled {
			activeAll[i] = true
			enabledCount++
		}
	}

	if len(m.points) == 0 && len(m.params) == 0 {
		return &Report{
			Model:         m.name,
			Status:        StatusFailed,
			Message:       "survey model has no points or parameters",
			Unconstrained: []UnconstrainedMode{},
			Outputs:       map[string]OutputReport{},
			Blunders:      []BlunderReport{},
			LowRedundancy: []LowRedundancyReport{},
			SuggestedNext: []SuggestedMeasurement{},
		}
	}

	// Check initial scene evaluation and full-set observability before or after Pass 1.
	xRobust, err := m.minimizeLM(m.x0, activeAll, true)
	if err != nil {
		return &Report{
			Model:         m.name,
			Status:        StatusFailed,
			Message:       err.Error(),
			Unconstrained: []UnconstrainedMode{},
			Outputs:       map[string]OutputReport{},
			Blunders:      []BlunderReport{},
			LowRedundancy: []LowRedundancyReport{},
			SuggestedNext: []SuggestedMeasurement{},
		}
	}

	jacAll, evAll, err := m.numericalJacobian(xRobust, activeAll)
	if err != nil {
		return &Report{
			Model:         m.name,
			Status:        StatusFailed,
			Message:       err.Error(),
			Unconstrained: []UnconstrainedMode{},
			Outputs:       map[string]OutputReport{},
			Blunders:      []BlunderReport{},
			LowRedundancy: []LowRedundancyReport{},
			SuggestedNext: []SuggestedMeasurement{},
		}
	}

	const svTol = 1e-6
	modes := findUnconstrainedModes(jacAll, m.varNames, svTol)
	if len(modes) > 0 || len(evAll.residuals) < n {
		rawDOF := len(evAll.residuals) - n
		return &Report{
			Model:         m.name,
			Status:        StatusUnderConstrained,
			ActiveMeas:    enabledCount,
			FreeVars:      n,
			DOF:           rawDOF,
			Unconstrained: modes,
			Outputs:       map[string]OutputReport{},
			Blunders:      []BlunderReport{},
			LowRedundancy: []LowRedundancyReport{},
			SuggestedNext: []SuggestedMeasurement{},
		}
	}

	// Pass 2: Iterative L2 data snooping seeded from Pass 1's robust estimate.
	activeInliers := make([]bool, len(m.observations))
	copy(activeInliers, activeAll)
	excludedSet := make(map[int]bool)
	xHat := make([]float64, n)
	copy(xHat, xRobust)

	var (
		jacInlier [][]float64
		evInlier  evalResult
		covX      [][]float64
	)

	for {
		xSolved, err := m.minimizeLM(xHat, activeInliers, false)
		if err != nil {
			return &Report{
				Model:   m.name,
				Status:  StatusFailed,
				Message: err.Error(),
			}
		}
		xHat = xSolved
		jacInlier, evInlier, err = m.numericalJacobian(xHat, activeInliers)
		if err != nil {
			return &Report{
				Model:   m.name,
				Status:  StatusFailed,
				Message: err.Error(),
			}
		}
		if n > 0 {
			vals, vecs := jacobiEigenSym(normalMatrix(jacInlier, nil, n))
			covX = invertFromEigen(vals, vecs)
		} else {
			covX = [][]float64{}
		}

		if opts.DisableAutoExclude {
			break
		}

		worstIdx := -1
		worstAbs := opts.BlunderThreshold
		for k, obsIdx := range evInlier.obsIndices {
			if m.observations[obsIdx].IsPrior {
				continue
			}
			row := jacInlier[evInlier.numConstraintRows+k]
			hii := 0.0
			if n > 0 {
				hii = quadForm(covX, row)
			}
			red := math.Max(0.0, 1.0-hii)
			if red < 0.10 {
				continue
			}
			stdRes := evInlier.residuals[evInlier.numConstraintRows+k] / math.Sqrt(red)
			if abs := math.Abs(stdRes); abs > worstAbs {
				worstAbs = abs
				worstIdx = obsIdx
			}
		}
		if worstIdx < 0 {
			break
		}

		// Verify removing worstIdx preserves full observability.
		activeInliers[worstIdx] = false
		jacTest, evTest, err := m.numericalJacobian(xHat, activeInliers)
		if err != nil || len(evTest.residuals) < n || len(findUnconstrainedModes(jacTest, m.varNames, 1e-5)) > 0 {
			activeInliers[worstIdx] = true
			break
		}
		excludedSet[worstIdx] = true
	}

	scHat, err := m.Unpack(xHat)
	if err != nil {
		return &Report{
			Model:   m.name,
			Status:  StatusFailed,
			Message: err.Error(),
		}
	}

	// Effective rank of structural constraints reduces free state dimension.
	constraintRank := 0
	if n > 0 && evInlier.numConstraintRows > 0 {
		cVals, _ := jacobiEigenSym(normalMatrix(jacInlier[:evInlier.numConstraintRows], nil, n))
		for _, ev := range cVals {
			if math.Sqrt(math.Max(ev, 0)) > 1e-4 {
				constraintRank++
			}
		}
	}
	effectiveVars := n - constraintRank
	numActiveMeas := len(evInlier.obsIndices)
	dof := numActiveMeas - effectiveVars

	chi2 := 0.0
	inlierRowByObs := make(map[int]int, numActiveMeas)
	for k, obsIdx := range evInlier.obsIndices {
		rIdx := evInlier.numConstraintRows + k
		inlierRowByObs[obsIdx] = rIdx
		rVal := evInlier.residuals[rIdx]
		chi2 += rVal * rVal
	}
	reducedChi2 := 0.0
	if dof > 0 {
		reducedChi2 = chi2 / float64(dof)
	}

	// Compile per-observation diagnostics, blunders, and low-redundancy warnings.
	blunders := []BlunderReport{}
	lowRed := []LowRedundancyReport{}
	obsDiags := make([]ObservationDiagnostic, 0, len(m.observations))

	for i, obs := range m.observations {
		if obs.Disabled {
			pred, _ := obs.Eval(scHat)
			diff := pred - obs.Measured
			if obs.IsAngle {
				diff = float64(WrapSignedDeg(pose.Deg(diff)))
			}
			obsDiags = append(obsDiags, ObservationDiagnostic{
				ID:        obs.ID(),
				Measured:  obs.Measured,
				Predicted: pred,
				Residual:  diff,
				Sigma:     obs.Sigma,
				Status:    "disabled",
				Note:      obs.Note,
			})
			continue
		}

		if rIdx, ok := inlierRowByObs[i]; ok {
			pred, _ := obs.Eval(scHat)
			diff := pred - obs.Measured
			if obs.IsAngle {
				diff = float64(WrapSignedDeg(pose.Deg(diff)))
			}
			hii := 0.0
			if n > 0 {
				hii = quadForm(covX, jacInlier[rIdx])
			}
			red := math.Max(0.0, 1.0-hii)
			stdRes := evInlier.residuals[rIdx] / math.Sqrt(math.Max(red, 1e-9))
			status := "inlier"
			if math.Abs(stdRes) > opts.BlunderThreshold {
				status = "flagged_blunder"
				blunders = append(blunders, BlunderReport{
					ID:          obs.ID(),
					Measured:    roundTo(obs.Measured, 3),
					Predicted:   roundTo(pred, 3),
					Residual:    roundTo(diff, 3),
					Sigma:       obs.Sigma,
					StdResidual: roundTo(stdRes, 2),
					Redundancy:  roundTo(red, 3),
					Excluded:    false,
					Note:        obs.Note,
				})
			}
			if red < 0.15 {
				lowRed = append(lowRed, LowRedundancyReport{
					ID:         obs.ID(),
					Redundancy: roundTo(red, 3),
					Note:       obs.Note,
				})
			}
			obsDiags = append(obsDiags, ObservationDiagnostic{
				ID:          obs.ID(),
				Measured:    roundTo(obs.Measured, 3),
				Predicted:   roundTo(pred, 3),
				Residual:    roundTo(diff, 3),
				Sigma:       obs.Sigma,
				StdResidual: roundTo(stdRes, 2),
				Redundancy:  roundTo(red, 3),
				Status:      status,
				Note:        obs.Note,
			})
			continue
		}

		// Excluded blunder: evaluate clean prediction and Sherman-Morrison hypothetical leverage.
		pred, _ := obs.Eval(scHat)
		diff := pred - obs.Measured
		if obs.IsAngle {
			diff = float64(WrapSignedDeg(pose.Deg(diff)))
		}
		jRow := m.scalarGrad(xHat, func(sc *Scene) (float64, error) {
			val, err := obs.Eval(sc)
			if err != nil {
				return 0, err
			}
			d := val - obs.Measured
			if obs.IsAngle {
				d = float64(WrapSignedDeg(pose.Deg(d)))
			}
			return d / obs.Sigma, nil
		})
		q := 0.0
		if n > 0 {
			q = math.Max(0.0, quadForm(covX, jRow))
		}
		// Hypothetical inclusion leverage h = q/(1+q) => redundancy 1-h = 1/(1+q).
		red := 1.0 / (1.0 + q)
		stdRes := (diff / obs.Sigma) / math.Sqrt(1.0+q)
		blunders = append(blunders, BlunderReport{
			ID:          obs.ID(),
			Measured:    roundTo(obs.Measured, 3),
			Predicted:   roundTo(pred, 3),
			Residual:    roundTo(diff, 3),
			Sigma:       obs.Sigma,
			StdResidual: roundTo(stdRes, 2),
			Redundancy:  roundTo(red, 3),
			Excluded:    excludedSet[i],
			Note:        obs.Note,
		})
		obsDiags = append(obsDiags, ObservationDiagnostic{
			ID:          obs.ID(),
			Measured:    roundTo(obs.Measured, 3),
			Predicted:   roundTo(pred, 3),
			Residual:    roundTo(diff, 3),
			Sigma:       obs.Sigma,
			StdResidual: roundTo(stdRes, 2),
			Redundancy:  roundTo(red, 3),
			Status:      "excluded_blunder",
			Note:        obs.Note,
		})
	}

	slices.SortFunc(blunders, func(a, b BlunderReport) int {
		return cmp.Compare(math.Abs(b.StdResidual), math.Abs(a.StdResidual))
	})

	// Outputs, uncertainty propagation, and variance error budgets.
	outputsMap := make(map[string]OutputReport, len(m.outputs))
	outOrder := make([]string, 0, len(m.outputs))
	outGrads := make(map[string][]float64, len(m.outputs))

	// Map each row of jacInlier to its constraint/observation ID for error-budget attribution.
	rowIDs := make([]string, 0, len(evInlier.residuals))
	for _, c := range m.constraints {
		rows, _ := c.eval(scHat)
		for range rows {
			rowIDs = append(rowIDs, c.id.ID())
		}
	}
	for _, obsIdx := range evInlier.obsIndices {
		rowIDs = append(rowIDs, m.observations[obsIdx].ID())
	}

	for _, outSpec := range m.outputs {
		val, err := outSpec.Eval(scHat)
		if err != nil {
			continue
		}
		grad := m.scalarGrad(xHat, outSpec.Eval)
		outGrads[outSpec.ID()] = grad
		varG := 0.0
		if n > 0 {
			varG = math.Max(0.0, quadForm(covX, grad))
		}
		sigmaG := math.Sqrt(varG)

		var contributors, topSources []string
		if n > 0 && varG > 1e-12 {
			// covGrad = covX · grad
			covGrad := make([]float64, n)
			for i := range n {
				for j := range n {
					covGrad[i] += covX[i][j] * grad[j]
				}
			}
			contribByID := make(map[string]float64)
			for rIdx, row := range jacInlier {
				sens := 0.0
				for j := range n {
					sens += covGrad[j] * row[j]
				}
				contribByID[rowIDs[rIdx]] += (sens * sens) / varG
			}
			type srcEntry struct {
				id   string
				frac float64
			}
			entries := make([]srcEntry, 0, len(contribByID))
			for id, frac := range contribByID {
				if frac >= 0.01 {
					entries = append(entries, srcEntry{id: id, frac: frac})
				}
			}
			slices.SortFunc(entries, func(a, b srcEntry) int {
				if c := cmp.Compare(b.frac, a.frac); c != 0 {
					return c
				}
				return cmp.Compare(a.id, b.id)
			})
			if len(entries) > 3 {
				entries = entries[:3]
			}
			for _, e := range entries {
				contributors = append(contributors, e.id)
				topSources = append(topSources, fmt.Sprintf("%s (%.0f%%)", e.id, e.frac*100.0))
			}
		}

		outOrder = append(outOrder, outSpec.ID())
		outputsMap[outSpec.ID()] = OutputReport{
			Value:           roundTo(val, 2),
			Sigma:           roundTo(sigmaG, 3),
			Unit:            outSpec.Unit,
			TopErrorSources: topSources, contributors: contributors,
		}
	}

	// Optional: Sherman-Morrison next-best 3D distance measurement between touchable points.
	suggested := []SuggestedMeasurement{}
	if opts.SuggestNext && n > 0 && len(m.touchablePts) >= 2 && len(outOrder) > 0 {
		// Target the length ("mm") output with the largest uncertainty; fall back to any output.
		targetName := ""
		targetSigma := -1.0
		for _, name := range outOrder {
			rep := outputsMap[name]
			if rep.Unit == "mm" && rep.Sigma > targetSigma {
				targetSigma = rep.Sigma
				targetName = name
			}
		}
		if targetName == "" {
			for _, name := range outOrder {
				rep := outputsMap[name]
				if rep.Sigma > targetSigma {
					targetSigma = rep.Sigma
					targetName = name
				}
			}
		}
		if targetSigma > 1e-6 {
			targetGrad := outGrads[targetName]
			covTarget := make([]float64, n)
			for i := range n {
				for j := range n {
					covTarget[i] += covX[i][j] * targetGrad[j]
				}
			}
			targetVar := math.Max(0.0, quadForm(covX, targetGrad))
			actualSigma := math.Sqrt(targetVar)

			for idxA := 0; idxA < len(m.touchablePts); idxA++ {
				a := m.touchablePts[idxA]
				for idxB := idxA + 1; idxB < len(m.touchablePts); idxB++ {
					b := m.touchablePts[idxB]
					if m.directDistSet[canonicalPair(a, b)] {
						continue
					}
					span := scHat.Point(a).DistanceTo(scHat.Point(b))
					if span < 25.0 {
						continue
					}
					jCand := m.scalarGrad(xHat, func(sc *Scene) (float64, error) {
						return sc.Point(a).DistanceTo(sc.Point(b)) / opts.CandidateSigmaMm, nil
					})
					denom := 1.0 + math.Max(0.0, quadForm(covX, jCand))
					dot := 0.0
					for j := range n {
						dot += covTarget[j] * jCand[j]
					}
					newVar := math.Max(0.0, targetVar-(dot*dot)/denom)
					dropPct := (1.0 - math.Sqrt(newVar)/actualSigma) * 100.0
					if dropPct > 1.0 {
						suggested = append(suggested, SuggestedMeasurement{
							Type:         "dist",
							A:            a.ID(),
							B:            b.ID(),
							SpanMm:       roundTo(span, 1),
							Reduces:      targetName,
							SigmaDropPct: roundTo(dropPct, 1),
						})
					}
				}
			}
			slices.SortFunc(suggested, func(a, b SuggestedMeasurement) int {
				return cmp.Compare(b.SigmaDropPct, a.SigmaDropPct)
			})
			if len(suggested) > 5 {
				suggested = suggested[:5]
			}
		}
	}

	return &Report{
		Model:          m.name,
		Status:         StatusConverged,
		ActiveMeas:     numActiveMeas,
		ExcludedMeas:   len(excludedSet),
		FreeVars:       n,
		ConstraintRank: constraintRank,
		DOF:            dof,
		ReducedChi2:    roundTo(reducedChi2, 3),
		Unconstrained:  []UnconstrainedMode{},
		Outputs:        outputsMap,
		OutputOrder:    outOrder,
		Blunders:       blunders,
		LowRedundancy:  lowRed,
		Observations:   obsDiags,
		SuggestedNext:  suggested,
		Scene:          scHat,
		varNames:       m.varNames,
		covX:           covX,
		outputGrads:    outGrads,
	}
}

func (m *Model) scalarGrad(x []float64, fn func(sc *Scene) (float64, error)) []float64 {
	n := len(x)
	grad := make([]float64, n)
	const eps = 1e-6
	xPert := make([]float64, n)
	copy(xPert, x)
	for j := range n {
		orig := x[j]
		step := eps * math.Max(1.0, math.Abs(orig)*1e-3)
		xPert[j] = orig + step
		scPlus, errP := m.Unpack(xPert)
		vPlus := 0.0
		if errP == nil {
			vPlus, errP = fn(scPlus)
		}
		xPert[j] = orig - step
		scMinus, errM := m.Unpack(xPert)
		vMinus := 0.0
		if errM == nil {
			vMinus, errM = fn(scMinus)
		}
		xPert[j] = orig
		if errP == nil && errM == nil {
			grad[j] = (vPlus - vMinus) / (2.0 * step)
		}
	}
	return grad
}

func roundTo(val float64, decimals int) float64 {
	pow := math.Pow(10, float64(decimals))
	return math.Round(val*pow) / pow
}
