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
// Frameset.Place(Static) prediction.
type QuantityComparison struct {
	Name       string  `json:"name"`
	Unit       string  `json:"unit"`
	Measured   float64 `json:"measured"`
	Sigma      float64 `json:"sigma"`
	Catalog    float64 `json:"catalog"`
	Diff       float64 `json:"diff"`
	ZScore     float64 `json:"z_score"`
	Within2Sig bool    `json:"within_2sigma"`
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
	RestingForkA2cMm float64              `json:"resting_fork_a2c_mm"`
	DynamicForkA2cMm float64              `json:"dynamic_fork_a2c_mm"`
	ForkSagPitchDeg  pose.Deg             `json:"fork_sag_pitch_deg"`
	StaticBRP        LandmarkWithSigma    `json:"static_brp"`
	StaticHB         LandmarkWithSigma    `json:"static_hb"`
	DynamicBRP       LandmarkWithSigma    `json:"dynamic_brp"`
	DynamicHB        LandmarkWithSigma    `json:"dynamic_hb"`
	ClampToHBStatic  LandmarkWithSigma    `json:"clamp_to_hb_static"`
	ClampToHBDynamic LandmarkWithSigma    `json:"clamp_to_hb_dynamic"`
	FrameComparisons []QuantityComparison `json:"frame_comparisons"`
}

// Reconcile evaluates catalog Otso Fenrir Stainless (rear chip, size L) at the
// survey's solved resting fork A2C (or 515.0 mm fallback), compares every
// frame/fork landmark against the survey's posterior distribution, and transfers
// static BRP and HB into DynamicWorld with propagated 1-sigma bounds.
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
	frame, err := catFrame.InstalledFrame(sizeL)
	if err != nil {
		return nil, err
	}

	// Model the installed SID with restingA2c static and 16 mm seated sag (HM2).
	sagPct := (sidSeatedSagMm / parts.Travel120.Mm()) * 100.0
	fork, err := parts.NewSuspensionFork(restingA2c, sidPublishedRakeMm, parts.Travel120, parts.PhysicalSteererTapered, sagPct)
	if err != nil {
		return nil, err
	}
	cup := parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: lowerCupStackMm}
	wheels := assembly.WheelSetup{RadiusMm: catalog.WheelRadiusMm}
	fs, err := assembly.MateFrameset(frame, cup, parts.DefaultUpperStackMm, fork, wheels)
	if err != nil {
		return nil, err
	}

	staticFS := fs.Place(bounds.Static)
	dynFS := fs.Place(bounds.Dynamic)
	forkSagPitchDelta := dynFS.PitchDeltaDeg(staticFS)

	// Transfer static BRP and HB into DynamicWorld using pose.Transform + seatpost sag step (-6, +5) mm.
	staticBrpPt := pose.NewPoint(bounds.StaticWorld, rep.Outputs["brp_static.x"].Value, rep.Outputs["brp_static.y"].Value)
	staticHbPt := pose.NewPoint(bounds.StaticWorld, rep.Outputs["hb_static.x"].Value, rep.Outputs["hb_static.y"].Value)
	staticClampToHb := pose.NewVector(bounds.StaticWorld, rep.Outputs["clamp_to_hb.dx"].Value, rep.Outputs["clamp_to_hb.dy"].Value)

	forkSagXform := pose.NewTransform(bounds.StaticWorld, bounds.DynamicWorld, pose.Origin(bounds.DynamicWorld), forkSagPitchDelta)
	dynHbPt := forkSagXform.ApplyPoint(staticHbPt)
	dynClampToHb := forkSagXform.ApplyVector(staticClampToHb)

	// Seatpost sag step in SeatpostLocal: -6 mm along shaft, +5 mm perpendicular rearward (brp-transfer.md §3.C).
	forkRotatedBrp := forkSagXform.ApplyPoint(staticBrpPt)
	dynBrpPt := pose.NewPose(forkRotatedBrp, dynFS.SeatTubeTop.HeadingDeg()).TranslateLocal(-6.0, +5.0).Origin()

	// Propagate correlated 2×2 (X, Y) covariance through forkSagXform rotation.
	rotateSigmaXY := func(outX, outY string) (sx, sy float64) {
		varXX, _ := rep.OutputCovariance(outX, outX)
		varYY, _ := rep.OutputCovariance(outY, outY)
		covXY, _ := rep.OutputCovariance(outX, outY)
		// Transform unit vectors to read cos/sin without raw trig outside pose.
		ex := forkSagXform.ApplyVector(pose.NewVector(bounds.StaticWorld, 1, 0))
		c, s := ex.X(), ex.Y()
		rotVarX := c*c*varXX - 2*c*s*covXY + s*s*varYY
		rotVarY := s*s*varXX + 2*c*s*covXY + c*c*varYY
		return math.Sqrt(math.Max(0, rotVarX)), math.Sqrt(math.Max(0, rotVarY))
	}
	dynBrpSigX, dynBrpSigY := rotateSigmaXY("brp_static.x", "brp_static.y")
	dynHbSigX, dynHbSigY := rotateSigmaXY("hb_static.x", "hb_static.y")
	dynClampSigX, dynClampSigY := rotateSigmaXY("clamp_to_hb.dx", "clamp_to_hb.dy")

	type item struct {
		outKey string
		catVal float64
	}
	checks := []item{
		{"chainstay", frame.Dimensions().ChainstayMm},
		{"bb_drop", staticFS.LeveledBbDropMm()},
		{"rear_center", staticFS.RearCenterMm()},
		{"front_center", staticFS.FrontAxle.Origin().X()},
		{"wheelbase", staticFS.WheelbaseMm()},
		{"stack_static", staticFS.LeveledStackMm()},
		{"reach_static", staticFS.LeveledReachMm()},
		{"ht_length", frame.Dimensions().HeadTubeLengthMm},
		{"hta_static", float64(staticFS.LeveledHeadTubeAngleDeg())},
		{"ht_bot_static.x", staticFS.HeadTubeBottom.Origin().X()},
		{"ht_bot_static.y", staticFS.HeadTubeBottom.Origin().Y()},
		{"lower_cup_bot_static.x", staticFS.LowerCupBottom.Origin().X()},
		{"lower_cup_bot_static.y", staticFS.LowerCupBottom.Origin().Y()},
		{"st_top_static.x", staticFS.SeatTubeTop.Origin().X()},
		{"st_top_static.y", staticFS.SeatTubeTop.Origin().Y()},
		{"sta_static", float64(staticFS.LeveledSeatTubeAngleDeg())},
	}

	comps := make([]QuantityComparison, 0, len(checks))
	for _, ch := range checks {
		o, exists := rep.Outputs[ch.outKey]
		if !exists {
			continue
		}
		diff := o.Value - ch.catVal
		z := 0.0
		if o.Sigma > 1e-9 {
			z = diff / o.Sigma
		}
		comps = append(comps, QuantityComparison{
			Name:       ch.outKey,
			Unit:       o.Unit,
			Measured:   o.Value,
			Sigma:      o.Sigma,
			Catalog:    math.Round(ch.catVal*100) / 100,
			Diff:       math.Round(diff*100) / 100,
			ZScore:     math.Round(z*100) / 100,
			Within2Sig: math.Abs(z) <= 2.0,
		})
	}

	return &ReconciliationReport{
		RestingForkA2cMm: math.Round(restingA2c*100) / 100,
		DynamicForkA2cMm: math.Round((restingA2c-sidSeatedSagMm)*100) / 100,
		ForkSagPitchDeg:  pose.Deg(math.Round(float64(forkSagPitchDelta)*1000) / 1000),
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
	}, nil
}

// FormatText renders the catalog reconciliation and dynamic fit transfer summary.
func (rr *ReconciliationReport) FormatText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "\nCatalog Reconciliation: Otso Fenrir Stainless (rear chip), Size L\n")
	fmt.Fprintf(&b, "Resting Fork A2C: %.2f mm -> Dynamic Fork A2C (16 mm sag): %.2f mm | Fork Sag Pitch Delta: %+.3f°\n",
		rr.RestingForkA2cMm, rr.DynamicForkA2cMm, rr.ForkSagPitchDeg)

	b.WriteString("\nSolved Fit Landmarks (BB = (0, 0), +X forward, +Y up, ±1σ):\n")
	fmt.Fprintf(&b, "  - Static BRP          : (%7.2f ± %.2f, %7.2f ± %.2f) mm\n",
		rr.StaticBRP.X, rr.StaticBRP.SigmaX, rr.StaticBRP.Y, rr.StaticBRP.SigmaY)
	fmt.Fprintf(&b, "  - Static HB           : (%7.2f ± %.2f, %7.2f ± %.2f) mm\n",
		rr.StaticHB.X, rr.StaticHB.SigmaX, rr.StaticHB.Y, rr.StaticHB.SigmaY)
	fmt.Fprintf(&b, "  - Dynamic BRP         : (%7.2f ± %.2f, %7.2f ± %.2f) mm  [includes Redshift (-6, +5) mm post sag]\n",
		rr.DynamicBRP.X, rr.DynamicBRP.SigmaX, rr.DynamicBRP.Y, rr.DynamicBRP.SigmaY)
	fmt.Fprintf(&b, "  - Dynamic HB          : (%7.2f ± %.2f, %7.2f ± %.2f) mm\n",
		rr.DynamicHB.X, rr.DynamicHB.SigmaX, rr.DynamicHB.Y, rr.DynamicHB.SigmaY)
	fmt.Fprintf(&b, "  - Clamp -> HB (static): (%7.2f ± %.2f, %7.2f ± %.2f) mm\n",
		rr.ClampToHBStatic.X, rr.ClampToHBStatic.SigmaX, rr.ClampToHBStatic.Y, rr.ClampToHBStatic.SigmaY)
	fmt.Fprintf(&b, "  - Clamp -> HB (dyn)   : (%7.2f ± %.2f, %7.2f ± %.2f) mm\n",
		rr.ClampToHBDynamic.X, rr.ClampToHBDynamic.SigmaX, rr.ClampToHBDynamic.Y, rr.ClampToHBDynamic.SigmaY)

	b.WriteString("\nFrame & Fork Agreement vs. Catalog Placement:\n")
	for _, c := range rr.FrameComparisons {
		flag := "OK"
		if !c.Within2Sig {
			flag = "CHECK (>2σ)"
		}
		unit := c.Unit
		if unit == "deg" {
			unit = "°"
		} else {
			unit = " " + unit
		}
		fmt.Fprintf(&b, "  - %-22s: meas=%7.2f ± %.2f | model=%7.2f | diff=%+6.2f%s (%+5.2fσ) [%s]\n",
			c.Name, c.Measured, c.Sigma, c.Catalog, c.Diff, unit, c.ZScore, flag)
	}
	return b.String()
}

// FlagDisagreements flags each survey output whose difference from the
// catalog placement is beyond 2σ and also beyond twice its needed precision,
// the size its decision tolerates. The next-measurement report then lists the
// readings that would test it. Smaller or statistically unclear differences
// stay visible in the comparison, but nothing is suggested to chase them.
func (r *ReconciliationReport) FlagDisagreements(rep *survey.Report) {
	for _, c := range r.FrameComparisons {
		need := rep.Outputs[c.Name].NeedSigma
		if c.Within2Sig || need <= 0 || math.Abs(c.Diff) <= 2*need {
			continue
		}
		unit := " " + c.Unit
		if c.Unit == "deg" {
			unit = "°"
		}
		rep.FlagOutput(c.Name, fmt.Sprintf("differs from the catalog placement (%.2f%s) by %+.2f%s, %+.2fσ", c.Catalog, unit, c.Diff, unit, c.ZScore))
	}
}
