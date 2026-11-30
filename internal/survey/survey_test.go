package survey_test

import (
	"math"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/survey"
)

func TestExampleBikeBlunderIsolationAndDOF(t *testing.T) {
	// Mirrors docs/fit-audit/solver/example-bike.yaml, verifying that:
	// 1. Planar collinearity emits 1 full-rank residual (not 3 rank-deficient rows).
	// 2. Intentional 12 mm blunder m8 is detected and auto-excluded without biasing
	//    the frame or inflating reduced chi-squared.
	m := survey.NewModel("example_bike")
	m.AddFixedPoint("bb", 0, 0, 0, true)
	m.AddCenterPoint("ht_top", 460, 640, true)
	m.AddCenterPoint("ht_bot", 510, 520, true)
	m.AddCenterPoint("rear_axle_c", -435, 65, false)
	m.AddPoint("rear_axle_ds", -435, 65, 74, survey.PointOpts{Touchable: true})
	m.AddCenterPoint("st_clamp", -120, 450, true)
	m.AddCenterPoint("st_tape", -160, 600, true)

	zero := 0.0
	boostZ := 74.0
	m.AddOffsetConstraint("c_boost", "rear_axle_c", "rear_axle_ds", &zero, &zero, &boostZ, 0.5)
	m.AddCollinearConstraint("c_st", 0.2, "bb", "st_clamp", "st_tape")

	m.ObserveDelta("m1", survey.AxisY, "bb", "ht_top", 640.5, 1.0, 0, "laser level to HT top")
	m.ObserveDist("m2", "bb", "ht_top", 788.2, 1.5, 0, "tape BB to HT top")
	m.ObserveDist("m3", "ht_bot", "ht_top", 130.0, 0.5, 0, "caliper HT length")
	m.ObserveAftTubeAngle("m4", "ht_bot", "ht_top", 67.5, 0.2, "inclinometer on HT")
	m.ObserveDist("m5", "bb", "ht_bot", 728.0, 1.5, 0, "tape BB to HT bot")

	m.ObserveDist("m6", "bb", "rear_axle_ds", 446.0, 1.5, 0, "tape BB to DS axle")
	m.ObserveDelta("m7", survey.AxisY, "bb", "rear_axle_ds", 65.0, 1.0, 0, "laser BB drop")
	m.ObserveDist("m8", "rear_axle_ds", "ht_top", 1078.0, 1.5, 0, "INTENTIONAL 12mm BLUNDER")

	m.ObserveDist("m9", "bb", "st_clamp", 465.0, 1.0, 0, "tape seat tube length")
	m.ObserveDist("m10", "st_clamp", "st_tape", 155.0, 1.0, 0, "tape clamp to mark")
	m.ObserveDist("m11", "st_tape", "ht_top", 622.5, 1.5, 0, "tape mark to HT top")
	m.ObserveAftTubeAngle("m12", "bb", "st_tape", 75.0, 0.3, "inclinometer on seatpost")

	m.OutputDelta("stack", survey.AxisY, "bb", "ht_top")
	m.OutputDelta("reach", survey.AxisX, "bb", "ht_top")
	m.OutputAftTubeAngle("hta", "ht_bot", "ht_top")
	m.OutputAftTubeAngle("sta", "bb", "st_tape")
	m.OutputDist("chainstay", "bb", "rear_axle_c")

	rep := survey.Solve(m, survey.SolveOptions{SuggestNext: true})
	t.Log("\n" + rep.FormatText())

	if rep.Status != survey.StatusConverged || rep.Status.ExitCode() != 0 {
		t.Fatalf("status = %s, want converged", rep.Status)
	}
	if rep.ConstraintRank != 4 {
		t.Fatalf("constraint rank = %d, want 4 (3 from c_boost + 1 planar from c_st)", rep.ConstraintRank)
	}
	if len(rep.Blunders) != 1 || rep.Blunders[0].ID != "m8" || !rep.Blunders[0].Excluded {
		t.Fatalf("blunders = %+v, want single auto-excluded m8", rep.Blunders)
	}
	if rep.ReducedChi2 > 2.0 {
		t.Fatalf("reduced chi2 = %.3f, expected clean inlier fit <= 2.0", rep.ReducedChi2)
	}
	// Verify virtual untouchable point rear_axle_c is never proposed in SuggestedNext.
	for _, s := range rep.SuggestedNext {
		if s.A == "rear_axle_c" || s.B == "rear_axle_c" {
			t.Fatalf("untouchable interior point rear_axle_c appeared in suggestion: %+v", s)
		}
	}
}

func TestUnderConstrainedNullspaceWhenFewerMeasurementsThanVars(t *testing.T) {
	// Regression test for m < n: 4 free variables (p1.x, p1.y, p2.x, p2.y) and only 1 measurement.
	// Full n×n normal-matrix eigendecomposition must report all 3 unconstrained modes.
	m := survey.NewModel("under_constrained")
	m.AddFixedPoint("bb", 0, 0, 0, true)
	m.AddCenterPoint("p1", 100, 200, true)
	m.AddCenterPoint("p2", 300, 400, true)
	m.ObserveDist("m1", "bb", "p1", 223.6, 1.0, 0, "single radial distance")

	rep := survey.Solve(m, survey.SolveOptions{})
	if rep.Status != survey.StatusUnderConstrained || rep.Status.ExitCode() != 1 {
		t.Fatalf("status = %s (code %d), want under_constrained (1)", rep.Status, rep.Status.ExitCode())
	}
	if len(rep.Unconstrained) != 3 {
		t.Fatalf("found %d unconstrained modes, want 3: %+v", len(rep.Unconstrained), rep.Unconstrained)
	}
}

func TestThreeDimensionalPlaneAndSteerRecovery(t *testing.T) {
	// Ground-truth synthetic bike in Static 3D:
	// - Porch glass at offset -821 mm with +1.8° yaw and 0° tilt.
	// - Head tube from (465.63, 525.70, 0) to (409.50, 653.95, 0).
	// - True unsteered HB at (444.50, 748.80, 0) with grips at z = ±330 mm.
	// - Handlebars steered +1.6° to the right around the steerer axis!
	glassTrue := survey.PlaneFacingPlusX(-821.0, 1.8, 0.0)
	htBotTrue := survey.NewPoint3(465.63, 525.70, 0)
	htTopTrue := survey.NewPoint3(409.50, 653.95, 0)
	steererDown := htBotTrue.Sub(htTopTrue)
	brpTrue := survey.NewPoint3(-222.10, 725.40, 0)

	gripNdsRaw := survey.NewPoint3(444.50, 748.80, -330.0)
	gripDsRaw := survey.NewPoint3(444.50, 748.80, +330.0)
	gripNdsSteered, _ := survey.RotateAroundAxis3(gripNdsRaw, htTopTrue, steererDown, 1.6)
	gripDsSteered, _ := survey.RotateAroundAxis3(gripDsRaw, htTopTrue, steererDown, 1.6)

	crankNds := survey.NewPoint3(0, -120, -85)
	crankDs := survey.NewPoint3(0, -120, +85)

	// Build survey model from perturbed initial guesses and feed ONLY raw 3D observations.
	m := survey.NewModel("synth_3d")
	m.AddFixedPoint("bb", 0, 0, 0, false)
	m.AddFixedPoint("ht_bot", 465.63, 525.70, 0, false)
	m.AddFixedPoint("ht_top", 409.50, 653.95, 0, false)
	m.AddFixedPoint("brp", -222.10, 725.40, 0, true)

	m.AddFixedPoint("crank_c", 0, -120, 0, false)
	m.AddSymmetricPair("crank_c", "crank_nds", "crank_ds", 85.0, true)

	m.AddParam("glass_offset", -800.0, false)
	m.AddParam("glass_yaw_deg", 0.0, false)
	m.AddParam("glass_tilt_deg", 0.0, true)
	m.AddPlanePlusX("glass", "glass_offset", "glass_yaw_deg", "glass_tilt_deg")

	m.AddParam("steer_right_deg", 0.0, false)
	m.AddCenterPoint("hb", 430.0, 740.0, false)
	m.AddSteeredSymmetricPair("hb", "grip_nds", "grip_ds", "ht_top", "ht_bot", "steer_right_deg", 330.0, true)

	// Raw glass distances (uncorrected for 1.8° yaw or 1.6° steering!).
	m.ObservePlaneDist("g_crank_nds", "glass", "crank_nds", glassTrue.SignedDistance(crankNds), 0.5, 0, "")
	m.ObservePlaneDist("g_crank_ds", "glass", "crank_ds", glassTrue.SignedDistance(crankDs), 0.5, 0, "")
	m.ObservePlaneDist("g_grip_nds", "glass", "grip_nds", glassTrue.SignedDistance(gripNdsSteered), 1.0, 0, "")
	m.ObservePlaneDist("g_grip_ds", "glass", "grip_ds", glassTrue.SignedDistance(gripDsSteered), 1.0, 0, "")

	// Raw 3D diagonal distances and 3D elevation slopes from BRP to steered grips.
	m.ObserveDist("d_brp_nds", "brp", "grip_nds", brpTrue.DistanceTo(gripNdsSteered), 1.0, 0, "")
	m.ObserveDist("d_brp_ds", "brp", "grip_ds", brpTrue.DistanceTo(gripDsSteered), 1.0, 0, "")
	m.ObserveElevation3D("s_brp_nds", "brp", "grip_nds", float64(survey.ElevationDeg3(gripNdsSteered.Sub(brpTrue))), 0.2, "")
	m.ObserveElevation3D("s_brp_ds", "brp", "grip_ds", float64(survey.ElevationDeg3(gripDsSteered.Sub(brpTrue))), 0.2, "")

	m.OutputPointXY("hb", "hb")
	m.OutputParam("glass_yaw", "deg", "glass_yaw_deg")
	m.OutputParam("steer_right", "deg", "steer_right_deg")

	rep := survey.Solve(m, survey.SolveOptions{})
	if rep.Status != survey.StatusConverged {
		t.Fatalf("solve failed: %s (%s)", rep.Status, rep.Message)
	}
	if math.Abs(rep.Outputs["hb.x"].Value-444.50) > 0.01 {
		t.Errorf("hb.x = %.3f, want 444.50", rep.Outputs["hb.x"].Value)
	}
	if math.Abs(rep.Outputs["hb.y"].Value-748.80) > 0.01 {
		t.Errorf("hb.y = %.3f, want 748.80", rep.Outputs["hb.y"].Value)
	}
	if math.Abs(rep.Outputs["glass_yaw"].Value-1.80) > 0.01 {
		t.Errorf("glass_yaw = %.3f, want 1.80", rep.Outputs["glass_yaw"].Value)
	}
	if math.Abs(rep.Outputs["steer_right"].Value-1.60) > 0.01 {
		t.Errorf("steer_right = %.3f, want 1.60", rep.Outputs["steer_right"].Value)
	}

	jsonOut, err := rep.FormatJSON()
	if err != nil || !strings.Contains(jsonOut, `"status": "converged"`) {
		t.Fatalf("unexpected JSON output: err=%v out=%s", err, jsonOut)
	}
}
