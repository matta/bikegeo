package survey_test

import (
	"fmt"
	"maps"
	"slices"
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
	bb := survey.NewPointRef("bb", "center of the bottom bracket")
	htBot := survey.NewPointRef("ht_bot", "center of the head tube’s bottom face")
	htTop := survey.NewPointRef("ht_top", "center of the head tube’s top face")
	rearAxleC := survey.NewPointRef("rear_axle_c", "rear axle center")
	rearAxleDs := survey.NewPointRef("rear_axle_ds", "center of the drive-side rear axle bore")
	stClamp := survey.NewPointRef("st_clamp", "seat tube clamp")
	stTape := survey.NewPointRef("st_tape", "seat tube tape")

	m.AddFixedPoint(bb, 0, 0, 0, true)
	m.AddCenterPoint(htTop, 460, 640, true)
	m.AddCenterPoint(htBot, 510, 520, true)
	m.AddCenterPoint(rearAxleC, -435, 65, false)
	m.AddPoint(rearAxleDs, -435, 65, 74, survey.PointOpts{Touchable: true})
	m.AddCenterPoint(stClamp, -120, 450, true)
	m.AddCenterPoint(stTape, -160, 600, true)

	zero := 0.0
	boostZ := 74.0
	m.AddOffsetConstraint(survey.NewDefinition("c_boost", "center boost"), rearAxleC, rearAxleDs, &zero, &zero, &boostZ, 0.5)
	m.AddCollinearConstraint(survey.NewDefinition("c_st", "center seat tube"), 0.2, bb, stClamp, stTape)

	m.ObserveDelta(survey.NewDefinition("m1", "Laser level to head tube top."), survey.AxisY, bb, htTop, 640.5, 1.0, 0, "laser level to HT top")
	m.ObserveDist(survey.NewDefinition("m2", "Tape bottom bracket to head tube top."), bb, htTop, 788.2, 1.5, 0, "tape BB to HT top")
	m.ObserveDist(survey.NewDefinition("m3", "Caliper head tube length."), htBot, htTop, 130.0, 0.5, 0, "caliper HT length")
	m.ObserveAftTubeAngle(survey.NewDefinition("m4", "Inclinometer on head tube."), htBot, htTop, 67.5, 0.2, "inclinometer on HT")
	m.ObserveDist(survey.NewDefinition("m5", "Tape bottom bracket to head tube bot."), bb, htBot, 728.0, 1.5, 0, "tape BB to HT bot")

	m.ObserveDist(survey.NewDefinition("m6", "Tape bottom bracket to drive side axle."), bb, rearAxleDs, 446.0, 1.5, 0, "tape BB to DS axle")
	m.ObserveDelta(survey.NewDefinition("m7", "Laser bottom bracket drop."), survey.AxisY, bb, rearAxleDs, 65.0, 1.0, 0, "laser BB drop")
	m.ObserveDist(survey.NewDefinition("m8", "INTENTIONAL 12mm BLUNDER."), rearAxleDs, htTop, 1078.0, 1.5, 0, "INTENTIONAL 12mm BLUNDER")

	m.ObserveDist(survey.NewDefinition("m9", "Tape seat tube length."), bb, stClamp, 465.0, 1.0, 0, "tape seat tube length")
	m.ObserveDist(survey.NewDefinition("m10", "Tape clamp to mark."), stClamp, stTape, 155.0, 1.0, 0, "tape clamp to mark")
	m.ObserveDist(survey.NewDefinition("m11", "Tape mark to head tube top."), stTape, htTop, 622.5, 1.5, 0, "tape mark to HT top")
	m.ObserveAftTubeAngle(survey.NewDefinition("m12", "Inclinometer on seatpost."), bb, stTape, 75.0, 0.3, "inclinometer on seatpost")

	m.OutputDelta(survey.NewDefinition("stack", "stack"), survey.AxisY, bb, htTop)
	m.OutputDelta(survey.NewDefinition("reach", "reach"), survey.AxisX, bb, htTop)
	m.OutputAftTubeAngle(survey.NewDefinition("hta", "hta"), htBot, htTop)
	m.OutputAftTubeAngle(survey.NewDefinition("sta", "sta"), bb, stTape)
	m.OutputDist(survey.NewDefinition("chainstay", "Straight-line distance from the bottom bracket center to the rear axle center."), bb, rearAxleC)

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
	bb := survey.NewPointRef("bb", "center of the bottom bracket")
	p1 := survey.NewPointRef("p1", "p1")
	p2 := survey.NewPointRef("p2", "p2")

	m.AddFixedPoint(bb, 0, 0, 0, true)
	m.AddCenterPoint(p1, 100, 200, true)
	m.AddCenterPoint(p2, 300, 400, true)
	m.ObserveDist(survey.NewDefinition("m1", "Single radial distance."), bb, p1, 223.6, 1.0, 0, "single radial distance")

	rep := survey.Solve(m, survey.SolveOptions{})
	if rep.Status != survey.StatusUnderConstrained || rep.Status.ExitCode() != 1 {
		t.Fatalf("status = %s (code %d), want under_constrained (1)", rep.Status, rep.Status.ExitCode())
	}
	for _, mode := range rep.Unconstrained {
		if rep.Legend(false)[mode.Variable] == "" {
			t.Fatalf("missing coordinate definition for %s", mode.Variable)
		}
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
	bb := survey.NewPointRef("bb", "center of the bottom bracket")
	brp := survey.NewPointRef("brp", "top of the saddle on its centerline where the saddle is 70 mm wide")
	crankC := survey.NewPointRef("crank_c", "crank center")
	crankDsRef := survey.NewPointRef("crank_ds", "crank drive side")
	crankNdsRef := survey.NewPointRef("crank_nds", "crank non-drive side")
	glass := survey.NewPlaneRef("glass", "surface of the workshop window behind the rear wheel")
	glassOffset := survey.NewParamRef("glass_offset", "glass offset")
	glassTiltDeg := survey.NewParamRef("glass_tilt_deg", "glass tilt in degrees")
	glassYawDeg := survey.NewParamRef("glass_yaw_deg", "glass yaw in degrees")
	gripDs := survey.NewPointRef("grip_ds", "grip drive side")
	gripNds := survey.NewPointRef("grip_nds", "grip non-drive side")
	hb := survey.NewPointRef("hb", "center of the handlebar tube 80 mm in from the cut end, seen from the side with the steering straight")
	htBot := survey.NewPointRef("ht_bot", "center of the head tube’s bottom face")
	htTop := survey.NewPointRef("ht_top", "center of the head tube’s top face")
	steerRightDeg := survey.NewParamRef("steer_right_deg", "steer right in degrees")

	m.AddFixedPoint(bb, 0, 0, 0, false)
	m.AddFixedPoint(htBot, 465.63, 525.70, 0, false)
	m.AddFixedPoint(htTop, 409.50, 653.95, 0, false)
	m.AddFixedPoint(brp, -222.10, 725.40, 0, true)

	m.AddFixedPoint(crankC, 0, -120, 0, false)
	m.AddSymmetricPair(crankC, crankNdsRef, crankDsRef, 85.0, true)

	m.AddParam(glassOffset, -800.0, false)
	m.AddParam(glassYawDeg, 0.0, false)
	m.AddParam(glassTiltDeg, 0.0, true)
	m.AddPlanePlusX(glass, glassOffset, glassYawDeg, glassTiltDeg)

	m.AddParam(steerRightDeg, 0.0, false)
	m.AddCenterPoint(hb, 430.0, 740.0, false)
	m.AddSteeredSymmetricPair(hb, gripNds, gripDs, htTop, htBot, steerRightDeg, 330.0, true)

	// Raw glass distances (uncorrected for 1.8° yaw or 1.6° steering!).
	m.ObservePlaneDist(survey.NewDefinition("g_crank_nds", "Measurement from surface of the workshop window behind the rear wheel to crank non-drive side."), glass, crankNdsRef, glassTrue.SignedDistance(crankNds), 0.5, 0, "")
	m.ObservePlaneDist(survey.NewDefinition("g_crank_ds", "Measurement from surface of the workshop window behind the rear wheel to crank drive side."), glass, crankDsRef, glassTrue.SignedDistance(crankDs), 0.5, 0, "")
	m.ObservePlaneDist(survey.NewDefinition("g_grip_nds", "Measurement from surface of the workshop window behind the rear wheel to grip non-drive side."), glass, gripNds, glassTrue.SignedDistance(gripNdsSteered), 1.0, 0, "")
	m.ObservePlaneDist(survey.NewDefinition("g_grip_ds", "Measurement from surface of the workshop window behind the rear wheel to grip drive side."), glass, gripDs, glassTrue.SignedDistance(gripDsSteered), 1.0, 0, "")

	// Raw 3D diagonal distances and 3D elevation slopes from BRP to steered grips.
	m.ObserveDist(survey.NewDefinition("d_brp_nds", "Measurement from top of the saddle on its centerline where the saddle is 70 mm wide to grip non-drive side."), brp, gripNds, brpTrue.DistanceTo(gripNdsSteered), 1.0, 0, "")
	m.ObserveDist(survey.NewDefinition("d_brp_ds", "Measurement from top of the saddle on its centerline where the saddle is 70 mm wide to grip drive side."), brp, gripDs, brpTrue.DistanceTo(gripDsSteered), 1.0, 0, "")
	m.ObserveElevation3D(survey.NewDefinition("s_brp_nds", "Measurement from top of the saddle on its centerline where the saddle is 70 mm wide to grip non-drive side."), brp, gripNds, float64(survey.ElevationDeg3(gripNdsSteered.Sub(brpTrue))), 0.2, "")
	m.ObserveElevation3D(survey.NewDefinition("s_brp_ds", "Measurement from top of the saddle on its centerline where the saddle is 70 mm wide to grip drive side."), brp, gripDs, float64(survey.ElevationDeg3(gripDsSteered.Sub(brpTrue))), 0.2, "")

	m.OutputPointXY(survey.NewDefinition("hb", "center of the handlebar tube 80 mm in from the cut end, seen from the side with the steering straight"), hb)
	m.OutputParam(survey.NewDefinition("glass_yaw", "Angle of the workshop window in plan view relative to a plane square to the bicycle."), "deg", glassYawDeg)
	m.OutputParam(survey.NewDefinition("steer_right", "steer right"), "deg", steerRightDeg)
	m.OutputParam(survey.NewDefinition("glass_bb", "Distance from the workshop window to the bottom bracket."), "mm", glassOffset)
	m.NeedPrecision("glass_bb", 0.1, "test need")

	rep := survey.Solve(m, survey.SolveOptions{SuggestNext: true, CandidateSigmaMm: 0.5})
	if rep.Status != survey.StatusConverged {
		t.Fatalf("solve failed: %s (%s)", rep.Status, rep.Message)
	}
	if !near(rep.Outputs["hb.x"].Value, 444.50, 0.01) {
		t.Errorf("hb.x = %.3f, want 444.50", rep.Outputs["hb.x"].Value)
	}
	if !near(rep.Outputs["hb.y"].Value, 748.80, 0.01) {
		t.Errorf("hb.y = %.3f, want 748.80", rep.Outputs["hb.y"].Value)
	}
	if !near(rep.Outputs["glass_yaw"].Value, 1.80, 0.01) {
		t.Errorf("glass_yaw = %.3f, want 1.80", rep.Outputs["glass_yaw"].Value)
	}
	if !near(rep.Outputs["steer_right"].Value, 1.60, 0.01) {
		t.Errorf("steer_right = %.3f, want 1.60", rep.Outputs["steer_right"].Value)
	}

	// BRP is the only touchable point not yet read from the glass.
	if label := fmt.Sprintf("plane(glass -> brp) [~%.0f mm]", glassTrue.SignedDistance(brpTrue)); !strings.Contains(rep.FormatText(), label) {
		t.Errorf("report lacks %q:\n%s", label, rep.FormatText())
	}

	jsonOut, err := rep.FormatJSON()
	if err != nil || !strings.Contains(jsonOut, `"status": "converged"`) {
		t.Fatalf("unexpected JSON output: err=%v out=%s", err, jsonOut)
	}
}

func TestSurveyDefinitionErrors(t *testing.T) {
	point := survey.NewPointRef("rim", "outer edge of the rim")
	for _, tc := range []struct {
		name  string
		setup func(*survey.Model)
	}{
		{"duplicate", func(m *survey.Model) { m.AddCenterPoint(point, 1, 2, true) }},
		{"blank", func(m *survey.Model) { m.AddParam(survey.NewParamRef("rim_width", " "), 1, false) }},
		{"missing", func(m *survey.Model) {
			m.OutputPointXY(survey.NewDefinition("edge", "rim edge"), survey.NewPointRef("missing_rim", "second rim"))
		}},
		{"conflict", func(m *survey.Model) { m.OutputPointXY(survey.NewDefinition("rim", "different landmark"), point) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := survey.NewModel("test")
			m.AddCenterPoint(point, 0, 0, true)
			copy, ok := m.PointByName("rim")
			if !ok || copy != point {
				t.Fatal("point lookup lost its definition")
			}
			tc.setup(m)
			r := survey.Solve(m, survey.SolveOptions{})
			if r.Status.ExitCode() != 2 || !strings.Contains(r.Message, "rim") {
				t.Fatalf("unexpected diagnostic: %s %s", r.Status, r.Message)
			}
		})
	}
}

// TestSuggestedSigmaMatchesResolve checks the rank-one covariance update behind
// each candidate: adding the suggested reading and solving again must give
// the predicted σ for every output it lists.
func TestSuggestedSigmaMatchesResolve(t *testing.T) {
	bb := survey.NewPointRef("bb", "center of the bottom bracket")
	a := survey.NewPointRef("a", "point a")
	b := survey.NewPointRef("b", "point b")
	c := survey.NewPointRef("c", "point c")
	// Each reading can be added again under a suffixed ID, as a retake.
	readings := map[string]func(m *survey.Model, suffix string){
		"m1": func(m *survey.Model, x string) {
			m.ObserveDist(survey.NewDefinition("m1"+x, "bb to a"), bb, a, 400.0, 1.0, 0, "bb to a")
		},
		"m2": func(m *survey.Model, x string) {
			m.ObserveDist(survey.NewDefinition("m2"+x, "bb to b"), bb, b, 360.6, 1.0, 0, "bb to b")
		},
		"m3": func(m *survey.Model, x string) {
			m.ObserveDist(survey.NewDefinition("m3"+x, "a to b"), a, b, 360.6, 1.0, 0, "a to b")
		},
		"m4": func(m *survey.Model, x string) {
			m.ObserveDist(survey.NewDefinition("m4"+x, "bb to c"), bb, c, 316.2, 1.0, 0, "bb to c")
		},
		"m5": func(m *survey.Model, x string) {
			m.ObserveDelta(survey.NewDefinition("m5"+x, "a height"), survey.AxisY, bb, a, 0, 1.0, 0, "a height")
		},
		"m6": func(m *survey.Model, x string) {
			m.ObserveDelta(survey.NewDefinition("m6"+x, "c height"), survey.AxisY, bb, c, 100, 2.0, 0, "c height")
		},
	}
	build := func() *survey.Model {
		m := survey.NewModel("rank_one")
		m.AddFixedPoint(bb, 0, 0, 0, true)
		m.AddCenterPoint(a, 400, 0, true)
		m.AddCenterPoint(b, 200, 300, true)
		m.AddCenterPoint(c, -300, 100, true)
		for _, add := range readings {
			add(m, "")
		}
		m.OutputPointXY(survey.NewDefinition("c_pos", "position of c"), c)
		m.OutputPointXY(survey.NewDefinition("b_pos", "position of b"), b)
		m.NeedPrecision("c_pos.x", 0.5, "test need")
		m.NeedPrecision("c_pos.y", 0.5, "test need")
		return m
	}

	rep := survey.Solve(build(), survey.SolveOptions{SuggestNext: true})
	if rep.Status != survey.StatusConverged {
		t.Fatalf("status = %s (%s)", rep.Status, rep.Message)
	}
	if len(rep.SuggestedNext) == 0 || len(rep.Retakes) == 0 || len(rep.NeedGaps) == 0 {
		t.Fatalf("want candidates, retakes, and need gaps, got %+v / %+v / %+v", rep.SuggestedNext, rep.Retakes, rep.NeedGaps)
	}
	check := func(cand survey.SuggestedMeasurement, after *survey.Report) {
		t.Helper()
		for _, e := range cand.Effects {
			got := after.Outputs[e.Output].Sigma
			t.Logf("%s: %s σ %.4f → predicted %.4f, re-solved %.4f", cand.Label(), e.Output, e.SigmaBefore, e.SigmaAfter, got)
			if !near(got, e.SigmaAfter, 0.01*e.SigmaBefore) {
				t.Errorf("%s: %s predicted σ %.4f, re-solve gave %.4f", cand.Label(), e.Output, e.SigmaAfter, got)
			}
		}
	}
	retake := rep.Retakes[0]
	m := build()
	readings[retake.A](m, ".retake")
	check(retake, survey.Solve(m, survey.SolveOptions{}))

	cand := rep.SuggestedNext[0]
	refs := map[string]survey.PointRef{"bb": bb, "a": a, "b": b, "c": c}

	m = build()
	m.ObserveDist(survey.NewDefinition("added", "the suggested reading"), refs[cand.A], refs[cand.B], cand.SpanMm, 1.5, 0, "added")
	check(cand, survey.Solve(m, survey.SolveOptions{}))
}

// shortfallSurvey builds a survey with outputs short of their needed
// precision, an indirect point, ruled-out readings, and two blunders.
func shortfallSurvey() *survey.Model {
	m := survey.NewModel("shortfall")
	bb := survey.NewPointRef("bb", "center of the bottom bracket")
	a := survey.NewPointRef("a", "point a")
	b := survey.NewPointRef("b", "point b")
	c := survey.NewPointRef("c", "point c")
	d := survey.NewPointRef("d", "point d")
	e := survey.NewPointRef("e", "point e, not yet read from bb")
	f := survey.NewPointRef("f", "point f, level with bb and behind it")
	aTop := survey.NewPointRef("a_top", "top edge of a")
	// Not a tape endpoint, so a report names it only as a way to reach bb.
	bbShell := survey.NewPointRef("bb_shell", "face of the bottom bracket shell")
	m.AddFixedPoint(bb, 0, 0, 0, false)
	m.AddCenterPoint(e, 150, 150, true)
	m.AddCenterPoint(a, 400, 0, true)
	m.AddCenterPoint(b, 200, 300, true)
	m.AddCenterPoint(c, -300, 100, true)
	m.AddCenterPoint(d, -100, 400, true)
	m.AddCenterPoint(f, -200, 0, true)
	m.AddFixedPoint(bbShell, 0, 0, 34, false)
	m.AddSurfacePoint(aTop, a, survey.AxisY, 10)
	m.MarkIndirect(bb, "read to both sides and combine", bbShell)
	m.ObserveDist(survey.NewDefinition("m1", "bb to a"), bb, a, 400.0, 1.0, 0, "bb to a")
	m.ObserveDist(survey.NewDefinition("m2", "bb to b"), bb, b, 360.6, 1.0, 0, "bb to b")
	m.ObserveDist(survey.NewDefinition("m3", "a to b"), a, b, 360.6, 1.0, 0, "a to b")
	m.ObserveDist(survey.NewDefinition("m4", "bb to c"), bb, c, 316.2, 1.0, 0, "bb to c")
	m.ObserveDist(survey.NewDefinition("m5", "bb to d"), bb, d, 412.3, 1.0, 0, "bb to d")
	m.ObserveDelta(survey.NewDefinition("m6", "a height"), survey.AxisY, bb, a, 0, 1.0, 0, "a height")
	m.ObserveDelta(survey.NewDefinition("m7", "c height"), survey.AxisY, bb, c, 100, 2.0, 0, "c height")
	m.ObserveDelta(survey.NewDefinition("m8", "d height"), survey.AxisY, bb, d, 400, 2.0, 0, "d height")
	m.ObserveDist(survey.NewDefinition("m9", "a to e"), a, e, 291.5, 1.0, 0, "a to e")
	m.ObserveDist(survey.NewDefinition("m10", "b to e"), b, e, 158.1, 1.0, 0, "b to e")
	m.ObserveDist(survey.NewDefinition("f_dist", "bb to f"), bb, f, 200, 1.0, 0, "bb to f")
	m.ObserveDelta(survey.NewDefinition("f_height", "f height"), survey.AxisY, bb, f, 0, 1.0, 0, "f height")
	m.ObserveDelta(survey.NewDefinition("f_level", "a to f height"), survey.AxisY, a, f, 0, 1.0, 0, "a to f height")
	m.ObserveHeadingXY(survey.NewDefinition("f_heading", "heading from bb to f"), bb, f, -172, 0.5, "bb to f heading")
	m.ObserveHeadingXY(survey.NewDefinition("top_heading", "heading from a_top to f"), aTop, f, 172, 0.5, "a_top to f heading")
	m.OutputPointXY(survey.NewDefinition("b_pos", "position of b"), b)
	m.OutputPointXY(survey.NewDefinition("d_pos", "position of d"), d)
	m.OutputPointXY(survey.NewDefinition("e_pos", "position of e"), e)
	m.OutputPointXY(survey.NewDefinition("f_pos", "position of f"), f)
	m.NeedPrecision("b_pos.x", 0.5, "test need")
	m.NeedPrecision("d_pos.x", 0.5, "test need")
	m.NeedPrecision("e_pos.x", 0.5, "test need")
	m.NeedPrecision("e_pos.y", 0.5, "test need")
	m.NeedPrecision("f_pos.y", 0.5, "test need")
	m.RuleOutPoint(c, "c removed")
	m.RuleOutPair(b, d, "b to d blocked")
	return m
}

// TestShortfallReported checks that a report with outputs short of their
// needed precision lists them, with or without suggested readings, instead of
// saying that measuring can stop.
func TestShortfallReported(t *testing.T) {
	const heading = "\nOutputs Short of Needed Precision:\n  - b_pos.x: σ "
	plain := survey.Solve(shortfallSurvey(), survey.SolveOptions{}).FormatText()
	suggesting := survey.Solve(shortfallSurvey(), survey.SolveOptions{SuggestNext: true}).FormatText()
	for _, text := range []string{plain, suggesting} {
		if !strings.Contains(text, heading) || strings.Contains(text, "You can stop measuring") {
			t.Errorf("shortfall not reported:\n%s", text)
		}
	}
	for _, want := range []string{
		"retake(m2) [σ 1.00]: σ → ",
		"retake(f_heading) [σ 0.50, excluded as a blunder]: σ → ",
		"  - bb: read to both sides and combine\n      touchable nearby: bb_shell\n",
	} {
		if !strings.Contains(suggesting, want) {
			t.Errorf("report lacks %q:\n%s", want, suggesting)
		}
	}
}

// TestExcludedHeadingsWrap checks that excluded heading readings near ±180° are
// judged by the short way around.
func TestExcludedHeadingsWrap(t *testing.T) {
	blunders := survey.Solve(shortfallSurvey(), survey.SolveOptions{}).Blunders
	if len(blunders) != 2 || blunders[0].ID != "top_heading" || blunders[1].ID != "f_heading" || !blunders[0].Excluded || !blunders[1].Excluded {
		t.Fatalf("blunders = %+v, want top_heading and f_heading excluded", blunders)
	}
	// f is 600 mm behind a_top and 10 mm lower, a heading of -179.05°, which is
	// 8.95° past the reading of 172°. From bb, f's heading of 180° is 8° short
	// of the reading of -172°.
	if !near(blunders[0].Residual, 8.95, 0.01) || !near(blunders[1].Residual, -8, 0.01) {
		t.Errorf("residuals = %.3f° and %.3f°, want 8.95° and -8°", blunders[0].Residual, blunders[1].Residual)
	}
	// f's height comes from one reading with σ 1 mm and one through a with
	// σ √2 mm, so its σ is √(2/3) mm. At 200 mm from bb that is 0.234° of
	// heading, and the redundancy is 0.5²/(0.5² + 0.234²) = 0.820. The heading's
	// jump from 180° to -180° at f must not count as uncertainty.
	if !near(blunders[1].Redundancy, 0.820, 0.002) {
		t.Errorf("f_heading redundancy = %.3f, want 0.820", blunders[1].Redundancy)
	}
}

// TestLegendDefinesEachList checks that the legend defines exactly the IDs in
// each of a report's lists when that list is the only one.
func TestLegendDefinesEachList(t *testing.T) {
	rep := survey.Solve(shortfallSurvey(), survey.SolveOptions{SuggestNext: true})
	if len(rep.SuggestedNext) != 8 {
		t.Errorf("%d new readings suggested, want the limit of 8", len(rep.SuggestedNext))
	}
	listedIDs := func(r *survey.Report) (ids []string) {
		candidates := append(slices.Clone(r.SuggestedNext), r.Retakes...)
		for _, g := range r.NeedGaps {
			ids = append(ids, g.Output)
			candidates = append(candidates, g.Helpers...)
		}
		for _, ruledOut := range r.RuledOut {
			ids = append(ids, ruledOut.IDs...)
		}
		for _, c := range candidates {
			ids = append(ids, c.A)
			if c.B != "" {
				ids = append(ids, c.B)
			}
			for _, e := range c.Effects {
				ids = append(ids, e.Output)
			}
			if slices.Contains(c.Indirect, "bb") {
				ids = append(ids, "bb_shell")
			}
		}
		slices.Sort(ids)
		return slices.Compact(ids)
	}

	empty := *rep
	empty.Outputs, empty.Blunders, empty.LowRedundancy = nil, nil, nil
	empty.SuggestedNext, empty.Retakes, empty.RuledOut, empty.NeedGaps = nil, nil, nil, nil
	suggested, retakes, ruledOut, gaps := empty, empty, empty, empty
	suggested.SuggestedNext, retakes.Retakes, ruledOut.RuledOut, gaps.NeedGaps = rep.SuggestedNext, rep.Retakes, rep.RuledOut, rep.NeedGaps
	for name, only := range map[string]survey.Report{
		"new readings": suggested, "retakes": retakes, "ruled out": ruledOut, "need gaps": gaps,
	} {
		legend := only.Legend(false)
		maps.DeleteFunc(legend, func(_, description string) bool { return description == "" })
		if got, want := slices.Sorted(maps.Keys(legend)), listedIDs(&only); len(got) == 0 || !slices.Equal(got, want) {
			t.Errorf("%s: legend defines %q, want %q", name, got, want)
		}
	}
}

// TestIndirectSurfaceAndRuledOut checks that an untouchable center can be a
// suggested endpoint, that a surface point sits at its declared offset, and
// that ruled-out points and pairs never appear in suggestions or retakes.
func TestIndirectSurfaceAndRuledOut(t *testing.T) {
	m := shortfallSurvey()
	rep := survey.Solve(m, survey.SolveOptions{SuggestNext: true})
	if rep.Status != survey.StatusConverged {
		t.Fatalf("status = %s (%s)", rep.Status, rep.Message)
	}
	aTop, _ := m.PointByName("a_top")
	a, _ := m.PointByName("a")
	top, center := rep.Scene.Point(aTop), rep.Scene.Point(a)
	if !near(top.X(), center.X(), 1e-9) || !near(top.Y()-center.Y(), 10, 1e-9) {
		t.Errorf("a_top = (%.3f, %.3f), want 10 mm above a (%.3f, %.3f)", top.X(), top.Y(), center.X(), center.Y())
	}
	if ip := rep.Indirect["bb"]; ip.How == "" {
		t.Errorf("indirect bb missing from report: %+v", rep.Indirect)
	}
	if len(rep.RuledOut) != 2 {
		t.Errorf("ruled out = %+v, want c and b <-> d", rep.RuledOut)
	}

	var labels []string
	sawIndirect := false
	collect := func(list []survey.SuggestedMeasurement) {
		for _, s := range list {
			labels = append(labels, s.Label())
			labels = append(labels, s.Alternatives...)
			if slices.Contains(s.Indirect, "bb") {
				sawIndirect = true
			}
			for _, alt := range s.Alternatives {
				if strings.Contains(alt, "bb") {
					sawIndirect = true
				}
			}
		}
	}
	collect(rep.SuggestedNext)
	collect(rep.Retakes)
	for _, g := range rep.NeedGaps {
		collect(g.Helpers)
	}
	t.Logf("candidates: %q", labels)
	for _, l := range labels {
		for _, banned := range []string{"(c ", " c)", "<-> c", "c <->", "m4", "m7", "b <-> d", "d <-> b"} {
			if strings.Contains(l, banned) {
				t.Errorf("ruled-out reading %q suggested", l)
			}
		}
	}
	if !sawIndirect {
		t.Errorf("no candidate used the indirect bb: %q", labels)
	}

	// A flagged output lists the readings that tighten it, even though it
	// states no needed precision.
	rep.FlagOutput("b_pos.y", "disagrees with a reference")
	rep.FlagOutput("no_such_output", "ignored")
	if len(rep.Flags) != 1 || rep.Flags[0].Output != "b_pos.y" || len(rep.Flags[0].Helpers) == 0 {
		t.Fatalf("flags = %+v, want b_pos.y with helpers", rep.Flags)
	}
	if !strings.Contains(rep.FormatText(), "Flagged Outputs (optional readings, by gain):\n  - b_pos.y") {
		t.Errorf("flag missing from text report:\n%s", rep.FormatText())
	}
}

// TestCheckOnlyGainAndGoalsMet checks that a check-only output adds nothing to
// a candidate's gain, and that once every need is met no general readings are
// suggested while a flagged output still lists optional ones.
func TestCheckOnlyGainAndGoalsMet(t *testing.T) {
	bb := survey.NewPointRef("bb", "center of the bottom bracket")
	a := survey.NewPointRef("a", "point a")
	b := survey.NewPointRef("b", "point b")
	c := survey.NewPointRef("c", "point c")
	build := func(need float64) *survey.Model {
		m := survey.NewModel("goals")
		m.AddFixedPoint(bb, 0, 0, 0, true)
		m.AddCenterPoint(a, 400, 0, true)
		m.AddCenterPoint(b, 200, 300, true)
		m.AddCenterPoint(c, -300, 100, true)
		m.ObserveDist(survey.NewDefinition("m1", "bb to a"), bb, a, 400.0, 1.0, 0, "bb to a")
		m.ObserveDist(survey.NewDefinition("m2", "bb to b"), bb, b, 360.6, 1.0, 0, "bb to b")
		m.ObserveDist(survey.NewDefinition("m3", "a to b"), a, b, 360.6, 1.0, 0, "a to b")
		m.ObserveDist(survey.NewDefinition("m4", "bb to c"), bb, c, 316.2, 1.0, 0, "bb to c")
		m.ObserveDelta(survey.NewDefinition("m5", "a height"), survey.AxisY, bb, a, 0, 1.0, 0, "a height")
		m.ObserveDelta(survey.NewDefinition("m6", "c height"), survey.AxisY, bb, c, 100, 2.0, 0, "c height")
		m.OutputPointXY(survey.NewDefinition("c_pos", "position of c"), c)
		m.OutputPointXY(survey.NewDefinition("b_pos", "position of b"), b)
		for _, id := range []string{"c_pos.x", "c_pos.y", "b_pos.x", "b_pos.y"} {
			m.NeedPrecision(id, need, "test need")
		}
		m.MarkCheckOnly("b_pos.x", "b_pos.y")
		return m
	}

	// Without SuggestNext the gaps are still assessed and reported.
	plain := survey.Solve(build(0.1), survey.SolveOptions{})
	if len(plain.NeedGaps) == 0 || strings.Contains(plain.FormatText(), "Precision goals met") || strings.Contains(plain.FormatText(), "no candidate reading helps") {
		t.Fatalf("plain solve hid its gaps: %+v\n%s", plain.NeedGaps, plain.FormatText())
	}

	rep := survey.Solve(build(0.1), survey.SolveOptions{SuggestNext: true})
	if rep.Status != survey.StatusConverged || len(rep.NeedGaps) == 0 || len(rep.SuggestedNext) == 0 {
		t.Fatalf("want gaps and candidates, got %s %+v %+v", rep.Status, rep.NeedGaps, rep.SuggestedNext)
	}
	for _, cand := range append(rep.SuggestedNext, rep.Retakes...) {
		for _, e := range cand.Effects {
			if (e.Output == "b_pos.x" || e.Output == "b_pos.y") && e.Gain != 0 {
				t.Errorf("%s: check-only %s gained %.3f", cand.Label(), e.Output, e.Gain)
			}
		}
	}

	if !strings.Contains(survey.Solve(build(100), survey.SolveOptions{}).FormatText(), "Precision goals met") {
		t.Error("plain solve with every need met doesn't say so")
	}
	rep = survey.Solve(build(100), survey.SolveOptions{SuggestNext: true})
	if rep.NeedGaps == nil || len(rep.NeedGaps) != 0 || len(rep.SuggestedNext) != 0 || len(rep.Retakes) != 0 {
		t.Fatalf("goals met: want no gaps or suggestions, got %+v / %+v / %+v", rep.NeedGaps, rep.SuggestedNext, rep.Retakes)
	}
	rep.FlagOutput("c_pos.x", "test flag")
	if len(rep.Flags) != 1 || len(rep.Flags[0].Helpers) == 0 {
		t.Fatalf("flagged output lists no optional readings: %+v", rep.Flags)
	}
	text := rep.FormatText()
	if !strings.Contains(text, "Precision goals met. You can stop measuring.") || strings.Contains(text, "New Readings") {
		t.Errorf("unexpected goals-met report:\n%s", text)
	}
}
