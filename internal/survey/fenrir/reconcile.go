// Reconciliation of solved 3D Fenrir workshop coordinates against the catalog
// Otso Fenrir Stainless (rear chip, size L) placement and dynamic target transfer.

package fenrir

import (
	"fmt"
	"math"
	"strings"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/survey"
)

// QuantityComparison compares one solved workshop quantity against its catalog
// Frameset.Place(Static) prediction. The gap is judged against both the
// survey's own uncertainty and the published chart's rounding, and it is
// flagged only when it is beyond 2σ of both combined and beyond twice the
// output's needed precision, the size its decision tolerates.
type QuantityComparison struct {
	Name     string  `json:"name"`
	Unit     string  `json:"unit"`
	Measured float64 `json:"measured"`
	// Sigma is the measured output's own 1σ.
	Sigma   float64 `json:"sigma"`
	Catalog float64 `json:"catalog"`
	// Diff is the raw gap, measured minus catalog.
	Diff float64 `json:"diff"`
	// DiffSigma is the survey's 1σ of the gap. The catalog is placed at the
	// survey's solved fork length, so it includes that length's uncertainty
	// and its covariance with the measured output.
	DiffSigma float64 `json:"diff_sigma"`
	// ChartRange is the half-width of the catalog value's worst case when
	// every published chart column sits at either end of its rounding.
	ChartRange float64 `json:"chart_range"`
	// ChartSigma is the catalog value's 1σ, treating each column's rounding
	// as uniform and independent.
	ChartSigma float64 `json:"chart_sigma"`
	// CombinedSigma combines DiffSigma and ChartSigma; ZScore is Diff over it.
	CombinedSigma float64 `json:"combined_sigma"`
	ZScore        float64 `json:"z_score"`
	Within2Sig    bool    `json:"within_2sigma"`
	// NeedSigma is the output's needed precision, or 0 when none is stated.
	NeedSigma float64 `json:"need_sigma,omitempty"`
	// Flagged is set when the gap is beyond 2σ combined and beyond twice
	// NeedSigma, so it is worth a reading to test.
	Flagged bool `json:"flagged"`
}

// LandmarkWithSigma holds a 2D coordinate with 1-sigma uncertainties in X and Y.
type LandmarkWithSigma struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	SigmaX float64 `json:"sigma_x"`
	SigmaY float64 `json:"sigma_y"`
}

// ReconciliationReport pairs the solved Fenrir 3D survey with catalog frame
// agreement checks and static-to-dynamic fit target transfer.
type ReconciliationReport struct {
	RestingForkA2cMm float64  `json:"resting_fork_a2c_mm"`
	DynamicForkA2cMm float64  `json:"dynamic_fork_a2c_mm"`
	ForkSagPitchDeg  pose.Deg `json:"fork_sag_pitch_deg"`
	// PostSagAlongShaftMm and PostSagRearwardMm are the ShockStop's
	// static-to-dynamic rail-clamp step in its own coordinate system: up the
	// shaft, and rearward perpendicular to it. Dynamic BRP includes it.
	PostSagAlongShaftMm float64              `json:"post_sag_along_shaft_mm"`
	PostSagRearwardMm   float64              `json:"post_sag_rearward_mm"`
	StaticBRP           LandmarkWithSigma    `json:"static_brp"`
	StaticHB            LandmarkWithSigma    `json:"static_hb"`
	DynamicBRP          LandmarkWithSigma    `json:"dynamic_brp"`
	DynamicHB           LandmarkWithSigma    `json:"dynamic_hb"`
	ClampToHBStatic     LandmarkWithSigma    `json:"clamp_to_hb_static"`
	ClampToHBDynamic    LandmarkWithSigma    `json:"clamp_to_hb_dynamic"`
	FrameComparisons    []QuantityComparison `json:"frame_comparisons"`
	SaddlePrediction    *SaddlePrediction    `json:"saddle_prediction"`
}

// shockStopSeatpostID is the catalog entry for the post installed on the
// surveyed Fenrir: the Redshift ShockStop PRO with the FAIR Drop Best.
const shockStopSeatpostID = "redshift_shockstop_pro_drop_best"

// Reconcile evaluates catalog Otso Fenrir Stainless (rear chip, size L) at the
// survey's solved resting fork A2C (or 515.0 mm fallback), compares every
// frame/fork landmark against the survey's posterior distribution, and transfers
// static BRP and HB into DynamicWorld with propagated 1-sigma bounds, moving
// BRP with the catalog ShockStop's seated sag as well as the frame's pitch.
func Reconcile(rep *survey.Report) (*ReconciliationReport, error) {
	if rep == nil || rep.Status != survey.StatusConverged {
		return nil, fmt.Errorf("cannot reconcile unconverged survey (%v)", rep.Status)
	}

	restingA2c := 515.0
	if out, ok := rep.Outputs["fork_a2c"]; ok && out.Value > 0 {
		restingA2c = out.Value
	}

	catFrame, ok := catalog.FrameByID("otso-fenrir-stainless-rear")
	if !ok {
		return nil, fmt.Errorf("catalog frame otso-fenrir-stainless-rear not found")
	}
	sizeL, ok := catFrame.Size("L")
	if !ok {
		return nil, fmt.Errorf("size L not found on otso-fenrir-stainless-rear")
	}
	dims := catFrame.InstalledDims(sizeL)
	fs, err := mateCatalogFrameset(dims, restingA2c)
	if err != nil {
		return nil, err
	}

	post, ok := catalog.SeatpostByID(shockStopSeatpostID)
	if !ok {
		return nil, fmt.Errorf("catalog seatpost %s not found", shockStopSeatpostID)
	}
	postSag, err := parts.PostSagStep(post.Part)
	if err != nil {
		return nil, err
	}
	transfer, err := assembly.NewStaticTransfer(fs, post.Part)
	if err != nil {
		return nil, err
	}
	forkSagPitchDelta := transfer.FramePitchDeltaDeg()

	// HB and the clamp-to-grip offset are fixed to the frame through the stem
	// and bar, so they move with the frame's pitch about BB. BRP is fixed to
	// the saddle, so it also moves by the ShockStop's sag step, carried from
	// the post's own coordinate system along the dynamic seat tube.
	staticBrpPt := bounds.UnsafeStaticPoint(rep.Outputs["brp_static.x"].Value, rep.Outputs["brp_static.y"].Value)
	staticHbPt := bounds.UnsafeStaticPoint(rep.Outputs["hb_static.x"].Value, rep.Outputs["hb_static.y"].Value)
	staticClampToHb := bounds.UnsafeStaticVector(rep.Outputs["clamp_to_hb.dx"].Value, rep.Outputs["clamp_to_hb.dy"].Value)
	dynBrpPt := transfer.SaddlePoint(staticBrpPt)
	dynHbPt := transfer.FramePoint(staticHbPt)
	dynClampToHb := transfer.FrameVector(staticClampToHb)

	// Propagate each correlated 2×2 (X, Y) covariance through the frame's
	// rotation. The post sag step is a fixed displacement, so it adds no
	// uncertainty of its own to BRP.
	rotateSigmaXY := func(outX, outY string) (sx, sy float64) {
		varXX, _ := rep.OutputCovariance(outX, outX)
		varYY, _ := rep.OutputCovariance(outY, outY)
		covXY, _ := rep.OutputCovariance(outX, outY)
		// Rotate a unit vector to read cos/sin without raw trig outside pose.
		ex := transfer.FrameVector(pose.Along(bounds.WorldHeading(bounds.StaticWorld, 0), 1))
		c, s := ex.X(), ex.Y()
		rotVarX := c*c*varXX - 2*c*s*covXY + s*s*varYY
		rotVarY := s*s*varXX + 2*c*s*covXY + c*c*varYY
		return math.Sqrt(math.Max(0, rotVarX)), math.Sqrt(math.Max(0, rotVarY))
	}
	dynBrpSigX, dynBrpSigY := rotateSigmaXY("brp_static.x", "brp_static.y")
	dynHbSigX, dynHbSigY := rotateSigmaXY("hb_static.x", "hb_static.y")
	dynClampSigX, dynClampSigY := rotateSigmaXY("clamp_to_hb.dx", "clamp_to_hb.dy")

	comps, err := compareWithCatalog(rep, dims, catFrame.ChartPrecision, restingA2c)
	if err != nil {
		return nil, err
	}
	saddlePrediction, err := predictInstalledSaddle(rep, fs, transfer, post)
	if err != nil {
		return nil, err
	}

	return &ReconciliationReport{
		RestingForkA2cMm:    math.Round(restingA2c*100) / 100,
		DynamicForkA2cMm:    math.Round((restingA2c-sidSeatedSagMm)*100) / 100,
		ForkSagPitchDeg:     pose.Deg(math.Round(float64(forkSagPitchDelta)*1000) / 1000),
		PostSagAlongShaftMm: roundTo(postSag.X(), 2),
		PostSagRearwardMm:   roundTo(postSag.Y(), 2),
		StaticBRP: LandmarkWithSigma{
			X:      rep.Outputs["brp_static.x"].Value,
			Y:      rep.Outputs["brp_static.y"].Value,
			SigmaX: rep.Outputs["brp_static.x"].Sigma,
			SigmaY: rep.Outputs["brp_static.y"].Sigma,
		},
		StaticHB: LandmarkWithSigma{
			X:      rep.Outputs["hb_static.x"].Value,
			Y:      rep.Outputs["hb_static.y"].Value,
			SigmaX: rep.Outputs["hb_static.x"].Sigma,
			SigmaY: rep.Outputs["hb_static.y"].Sigma,
		},
		DynamicBRP: LandmarkWithSigma{
			X:      math.Round(dynBrpPt.X()*100) / 100,
			Y:      math.Round(dynBrpPt.Y()*100) / 100,
			SigmaX: math.Round(dynBrpSigX*1000) / 1000,
			SigmaY: math.Round(dynBrpSigY*1000) / 1000,
		},
		DynamicHB: LandmarkWithSigma{
			X:      math.Round(dynHbPt.X()*100) / 100,
			Y:      math.Round(dynHbPt.Y()*100) / 100,
			SigmaX: math.Round(dynHbSigX*1000) / 1000,
			SigmaY: math.Round(dynHbSigY*1000) / 1000,
		},
		ClampToHBStatic: LandmarkWithSigma{
			X:      rep.Outputs["clamp_to_hb.dx"].Value,
			Y:      rep.Outputs["clamp_to_hb.dy"].Value,
			SigmaX: rep.Outputs["clamp_to_hb.dx"].Sigma,
			SigmaY: rep.Outputs["clamp_to_hb.dy"].Sigma,
		},
		ClampToHBDynamic: LandmarkWithSigma{
			X:      math.Round(dynClampToHb.X()*100) / 100,
			Y:      math.Round(dynClampToHb.Y()*100) / 100,
			SigmaX: math.Round(dynClampSigX*1000) / 1000,
			SigmaY: math.Round(dynClampSigY*1000) / 1000,
		},
		FrameComparisons: comps,
		SaddlePrediction: saddlePrediction,
	}, nil
}

// FormatText renders the catalog reconciliation and dynamic fit transfer summary.
func (rr *ReconciliationReport) FormatText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "\nCatalog Reconciliation: Otso Fenrir Stainless (rear chip), Size L\n")
	fmt.Fprintf(&b, "Resting Fork A2C: %.2f mm -> Dynamic Fork A2C (16 mm sag): %.2f mm | Fork Sag Pitch Delta: %+.3f°\n",
		rr.RestingForkA2cMm, rr.DynamicForkA2cMm, rr.ForkSagPitchDeg)

	b.WriteString("\nSolved Fit Landmarks (BB = (0, 0), +X forward, +Y up; ± is 1σ, about twice that at roughly 95%):\n")
	fmt.Fprintf(&b, "  - Static BRP          : (%7.2f ± %.2f, %7.2f ± %.2f) mm at 1σ\n",
		rr.StaticBRP.X, rr.StaticBRP.SigmaX, rr.StaticBRP.Y, rr.StaticBRP.SigmaY)
	fmt.Fprintf(&b, "  - Static HB           : (%7.2f ± %.2f, %7.2f ± %.2f) mm at 1σ\n",
		rr.StaticHB.X, rr.StaticHB.SigmaX, rr.StaticHB.Y, rr.StaticHB.SigmaY)
	fmt.Fprintf(&b, "  - Dynamic BRP         : (%7.2f ± %.2f, %7.2f ± %.2f) mm at 1σ  [includes ShockStop post sag: %+.1f mm along shaft, %+.1f mm rearward]\n",
		rr.DynamicBRP.X, rr.DynamicBRP.SigmaX, rr.DynamicBRP.Y, rr.DynamicBRP.SigmaY, rr.PostSagAlongShaftMm, rr.PostSagRearwardMm)
	fmt.Fprintf(&b, "  - Dynamic HB          : (%7.2f ± %.2f, %7.2f ± %.2f) mm at 1σ\n",
		rr.DynamicHB.X, rr.DynamicHB.SigmaX, rr.DynamicHB.Y, rr.DynamicHB.SigmaY)
	fmt.Fprintf(&b, "  - Clamp -> HB (static): (%7.2f ± %.2f, %7.2f ± %.2f) mm at 1σ\n",
		rr.ClampToHBStatic.X, rr.ClampToHBStatic.SigmaX, rr.ClampToHBStatic.Y, rr.ClampToHBStatic.SigmaY)
	fmt.Fprintf(&b, "  - Clamp -> HB (dyn)   : (%7.2f ± %.2f, %7.2f ± %.2f) mm at 1σ\n",
		rr.ClampToHBDynamic.X, rr.ClampToHBDynamic.SigmaX, rr.ClampToHBDynamic.Y, rr.ClampToHBDynamic.SigmaY)

	b.WriteString("\nFrame & Fork Agreement vs. Catalog Placement:\n")
	b.WriteString("  gap = measured − catalog. survey σ is the gap's 1σ, including the solved fork length's uncertainty.\n")
	b.WriteString("  chart ± is the catalog value's worst case from published rounding. z divides the gap by both combined.\n")
	for _, c := range rr.FrameComparisons {
		unit := unitSuffix(c.Unit)
		fmt.Fprintf(&b, "  - %-22s: meas=%7.2f | model=%7.2f | gap=%+6.2f%s | survey σ %.2f, chart ±%.2f | z=%+5.2f [%s]\n",
			c.Name, c.Measured, c.Catalog, c.Diff, unit, c.DiffSigma, c.ChartRange, c.ZScore, c.verdict())
	}
	rr.SaddlePrediction.formatText(&b)
	return b.String()
}

// FlagDisagreements flags each comparison Reconcile marked Flagged, so the
// next-measurement report lists optional readings that would test it.
// Smaller or statistically unclear differences stay visible in the
// comparison, but nothing is suggested to chase them.
func (r *ReconciliationReport) FlagDisagreements(rep *survey.Report) {
	for _, c := range r.FrameComparisons {
		if !c.Flagged {
			continue
		}
		unit := unitSuffix(c.Unit)
		rep.FlagOutput(c.Name, fmt.Sprintf("differs from the catalog placement (%.2f%s) by %+.2f%s, z %+.2f with chart rounding ±%.2f%s; twice its need is %.2f%s",
			c.Catalog, unit, c.Diff, unit, c.ZScore, c.ChartRange, unit, 2*c.NeedSigma, unit))
	}
}

// verdict labels a comparison: CHECK when it is flagged, otherwise OK, saying
// why a gap beyond 2σ isn't worth chasing.
func (c QuantityComparison) verdict() string {
	unit := unitSuffix(c.Unit)
	switch {
	case c.Flagged:
		return fmt.Sprintf("CHECK: beyond 2σ and beyond 2× need (%.2f%s)", 2*c.NeedSigma, unit)
	case c.Within2Sig:
		return "OK"
	case c.NeedSigma > 0:
		return fmt.Sprintf("OK: beyond 2σ but within 2× need (%.2f%s)", 2*c.NeedSigma, unit)
	default:
		return "OK: beyond 2σ, but no decision needs this output"
	}
}

func unitSuffix(unit string) string {
	if unit == "deg" {
		return "°"
	}
	return " " + unit
}

// mateCatalogFrameset mates frame dimensions dims with the installed SID at
// static fork length a2cMm and 16 mm seated sag, the lower cup, the default
// upper stack, and catalog wheels.
func mateCatalogFrameset(dims parts.FrameDimensions, a2cMm float64) (*assembly.Frameset, error) {
	frame, err := parts.NewFrame(dims)
	if err != nil {
		return nil, err
	}
	sagPct := (sidSeatedSagMm / parts.Travel110.Mm()) * 100.0
	fork, err := parts.NewSuspensionFork(a2cMm, sidPublishedRakeMm, parts.Travel110, parts.PhysicalSteererTapered, sagPct)
	if err != nil {
		return nil, err
	}
	cup := parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: lowerHeadsetAssemblyStackMm}
	wheels := assembly.WheelSetup{RadiusMm: catalog.WheelRadiusMm()}
	return assembly.MateFrameset(frame, cup, catalog.UpperHeadsetStackMm(), fork, wheels)
}

// catalogValue is one survey output's prediction from a static catalog placement.
type catalogValue struct {
	outKey string
	value  float64
}

// catalogPredictions places dims statically at fork length a2cMm and returns
// the prediction for every survey output compared against the catalog.
func catalogPredictions(dims parts.FrameDimensions, a2cMm, lowerCupProjectionMm float64) ([]catalogValue, error) {
	fs, err := mateCatalogFrameset(dims, a2cMm)
	if err != nil {
		return nil, err
	}
	p := fs.Place(bounds.Static)
	return []catalogValue{
		{"chainstay", dims.ChainstayMm},
		{"bb_drop", p.LeveledBbDropMm()},
		{"rear_center", p.RearCenterMm()},
		{"front_center", p.FrontAxle.Origin().X()},
		{"wheelbase", p.WheelbaseMm()},
		{"stack_static", p.LeveledStackMm()},
		{"reach_static", p.LeveledReachMm()},
		{"ht_length", dims.HeadTubeLengthMm},
		{"hta_static", float64(p.LeveledHeadTubeAngleDeg())},
		{"ht_bot_static.x", p.HeadTubeBottom.Origin().X()},
		{"ht_bot_static.y", p.HeadTubeBottom.Origin().Y()},
		{"lower_cup_bot_static.x", p.HeadTubeBottom.Advance(lowerCupProjectionMm).Origin().X()},
		{"lower_cup_bot_static.y", p.HeadTubeBottom.Advance(lowerCupProjectionMm).Origin().Y()},
		{"st_top_static.x", p.SeatTubeTop.Origin().X()},
		{"st_top_static.y", p.SeatTubeTop.Origin().Y()},
		{"sta_static", float64(p.LeveledSeatTubeAngleDeg())},
	}, nil
}

// chartColumn is one published chart column the placement reads, with its
// rounding half-width and how to move dims along it.
type chartColumn struct {
	halfWidth float64
	nudge     func(d *parts.FrameDimensions, delta float64)
}

// chartColumns lists the placement's chart columns that have a rounding
// half-width. Wheelbase is printed but not placed, so it has no column here.
func chartColumns(prec catalog.ChartPrecision) []chartColumn {
	all := []chartColumn{
		{prec.ReachMm, func(d *parts.FrameDimensions, v float64) { d.ReachMm += v }},
		{prec.StackMm, func(d *parts.FrameDimensions, v float64) { d.StackMm += v }},
		{float64(prec.HeadTubeAngleDeg), func(d *parts.FrameDimensions, v float64) { d.HeadTubeAngleDeg += pose.Deg(v) }},
		{prec.HeadTubeLengthMm, func(d *parts.FrameDimensions, v float64) { d.HeadTubeLengthMm += v }},
		{prec.BbDropMm, func(d *parts.FrameDimensions, v float64) { d.BbDropMm += v }},
		{prec.ChainstayMm, func(d *parts.FrameDimensions, v float64) { d.ChainstayMm += v }},
		{float64(prec.SeatTubeAngleDeg), func(d *parts.FrameDimensions, v float64) { d.SeatTubeAngleDeg += pose.Deg(v) }},
		{prec.SeatTubeLengthMm, func(d *parts.FrameDimensions, v float64) { d.SeatTubeLengthMm += v }},
	}
	var cols []chartColumn
	for _, c := range all {
		if c.halfWidth > 0 {
			cols = append(cols, c)
		}
	}
	return cols
}

// compareWithCatalog compares every survey output the catalog predicts. The
// gap includes the joint covariance of the surveyed landmark, fork length,
// and visible cup projection because both placements share those dimensions.
// The chart term moves each rounded column by its half-width: the worst case
// sums each column's effect, and the 1σ treats each as uniform rounding.
func compareWithCatalog(rep *survey.Report, dims parts.FrameDimensions, prec catalog.ChartPrecision, a2cMm float64) ([]QuantityComparison, error) {
	projection := rep.Outputs["lower_cup_projection"].Value
	nominal, err := catalogPredictions(dims, a2cMm, projection)
	if err != nil {
		return nil, err
	}
	// centralEffect is half the change in each prediction between two placements.
	centralEffect := func(plus, minus parts.FrameDimensions, a2cPlus, a2cMinus, projectionPlus, projectionMinus float64) ([]float64, error) {
		hi, err := catalogPredictions(plus, a2cPlus, projectionPlus)
		if err != nil {
			return nil, err
		}
		lo, err := catalogPredictions(minus, a2cMinus, projectionMinus)
		if err != nil {
			return nil, err
		}
		out := make([]float64, len(nominal))
		for i := range out {
			out[i] = (hi[i].value - lo[i].value) / 2
		}
		return out, nil
	}

	const a2cStepMm = 1.0
	forkSensitivity, err := centralEffect(dims, dims, a2cMm+a2cStepMm, a2cMm-a2cStepMm, projection, projection)
	if err != nil {
		return nil, err
	}
	// A 1 mm step gives the change per mm of fitted cup projection.
	projectionSensitivity, err := centralEffect(dims, dims, a2cMm, a2cMm, projection+1, projection-1)
	if err != nil {
		return nil, err
	}
	varProjection, _ := rep.OutputCovariance("lower_cup_projection", "lower_cup_projection")
	covForkProjection, _ := rep.OutputCovariance("fork_a2c", "lower_cup_projection")
	varA2c, haveA2c := rep.OutputCovariance("fork_a2c", "fork_a2c")

	worstCase := make([]float64, len(nominal))
	chartVar := make([]float64, len(nominal))
	for _, col := range chartColumns(prec) {
		plus, minus := dims, dims
		col.nudge(&plus, col.halfWidth)
		col.nudge(&minus, -col.halfWidth)
		effect, err := centralEffect(plus, minus, a2cMm, a2cMm, projection, projection)
		if err != nil {
			return nil, err
		}
		for i, e := range effect {
			worstCase[i] += math.Abs(e)
			chartVar[i] += e * e / 3
		}
	}

	comps := make([]QuantityComparison, 0, len(nominal))
	for i, pred := range nominal {
		o, exists := rep.Outputs[pred.outKey]
		if !exists {
			continue
		}
		// Use the full-precision posterior variance, not the reported σ, which
		// is rounded: near cancellation that rounding would leave a spurious
		// remainder.
		diffVar, ok := rep.OutputCovariance(pred.outKey, pred.outKey)
		if !ok {
			diffVar = o.Sigma * o.Sigma
		}
		p := projectionSensitivity[i]
		covYProjection, _ := rep.OutputCovariance(pred.outKey, "lower_cup_projection")
		diffVar += p*p*varProjection - 2*p*covYProjection
		if haveA2c {
			k := forkSensitivity[i] / a2cStepMm
			covYA, _ := rep.OutputCovariance(pred.outKey, "fork_a2c")
			diffVar += -2*k*covYA + k*k*varA2c + 2*k*p*covForkProjection
		}
		comps = append(comps, newComparison(pred.outKey, o, pred.value, math.Sqrt(math.Max(0, diffVar)), worstCase[i], math.Sqrt(chartVar[i])))
	}
	return comps, nil
}

// newComparison judges measured output o against catalog value catalogValue,
// given the gap's survey σ and the chart's worst-case range and σ. This is
// the one place the flag rule lives, so the printed verdict and the readings
// suggested for a flagged row always agree.
func newComparison(name string, o survey.OutputReport, catalogValue, diffSigma, chartRange, chartSigma float64) QuantityComparison {
	combined := math.Hypot(diffSigma, chartSigma)
	diff := o.Value - catalogValue
	z := 0.0
	if combined > 1e-9 {
		z = diff / combined
	}
	within := math.Abs(z) <= 2.0
	return QuantityComparison{
		Name:          name,
		Unit:          o.Unit,
		Measured:      o.Value,
		Sigma:         o.Sigma,
		Catalog:       roundTo(catalogValue, 2),
		Diff:          roundTo(diff, 2),
		DiffSigma:     roundTo(diffSigma, 3),
		ChartRange:    roundTo(chartRange, 2),
		ChartSigma:    roundTo(chartSigma, 3),
		CombinedSigma: roundTo(combined, 3),
		ZScore:        roundTo(z, 2),
		Within2Sig:    within,
		NeedSigma:     o.NeedSigma,
		Flagged:       !within && o.NeedSigma > 0 && math.Abs(diff) > 2*o.NeedSigma,
	}
}

func roundTo(v float64, places int) float64 {
	scale := math.Pow(10, float64(places))
	return math.Round(v*scale) / scale
}
