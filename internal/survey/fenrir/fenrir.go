// Package fenrir encodes the physical 3D workshop survey (HM6–HM75) of Matt's
// size L Otso Fenrir Stainless, solves its static and dynamic fit landmarks
// with propagated uncertainties, and reconciles frame/fork landmarks against
// the catalog model.
package fenrir

import (
	"fmt"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/survey"
)

// FrameMode selects how bare-frame and fork landmarks are parameterized in the
// 3D workshop survey.
type FrameMode string

const (
	// FrameFree treats rear axle, front axle, head tube, and seat tube as
	// chart-independent 3D landmarks (without fork-offset or chart coupling).
	FrameFree FrameMode = "free"
	// FrameForkCoupled couples the front axle to the head tube via the SID's
	// settled 44 mm offset (HM1), 12 mm lower cup (HM18), and 140 mm head tube,
	// without assuming Otso's published reach, stack, HTA, STA, or chainstay.
	FrameForkCoupled FrameMode = "fork_coupled"
	// FrameCatalog places the bare frame and fork directly via catalog Otso
	// Fenrir Stainless (rear chip, size L) and assembly.Frameset.Place(Static)
	// at a solved resting fork A2C, testing every workshop reading against T4.
	FrameCatalog FrameMode = "catalog"
)

// Settled caliper and part dimensions from docs/fit-audit/fenrir-measurements-manual.md.
const (
	frontAxleBoltRadiusMm = 8.26 / 2.0  // HM11: 8.24, 8.28 mm
	rearNdsBoltRadiusMm   = 18.50 / 2.0 // HM21: 18.5 mm non-drive axle bolt
	rearDsBoreRadiusMm    = 6.18 / 2.0  // HM21: 6.18 mm drive hollow bore
	crankNdsHalfWidthMm   = 47.76 / 2.0 // HM15: 47.77, 47.92, 47.59 mm
	crankDsHalfWidthMm    = 48.39 / 2.0 // HM15: 48.17, 48.78, 48.21 mm
	headTubeRadiusMm      = 50.0 / 2.0  // HM25, HM27: 50 mm OD
	lowerCupRadiusMm      = 55.0 / 2.0  // HM25: 55 mm OD
	lowerCupStackMm       = 12.0        // HM18: 12 mm EC44 lower cup
	barClampRadiusMm      = 31.8 / 2.0  // Standard 31.8 mm bar clamp area
	gripRadiusAtHbMm      = 33.83 / 2.0 // HM65: 6-reading caliper mean (33.83 mm)
	levelHeightMm         = 57.0        // HM48: cross-laid level height
	tSquareWidthMm        = 25.6        // HM59: T-square blade width
	seatTubeRadiusMm      = 16.0        // HM73: 694 - 662 = 32 mm span
	sidPublishedRakeMm    = 44.0        // HM1: RockShox SID Ultimate 3P D1 offset
	sidSeatedSagMm        = 16.0        // HM2: R1 = 16 mm, R2 = 16 mm seated sag
)

func mustCatalogFenrirSizeL() parts.Frame {
	catFrame, ok := catalog.FrameByID("otso-fenrir-stainless-rear")
	if !ok {
		panic("fenrir: catalog frame otso-fenrir-stainless-rear not found")
	}
	sizeL, ok := catFrame.Size("L")
	if !ok {
		panic("fenrir: size L not found on otso-fenrir-stainless-rear")
	}
	frame, err := catFrame.InstalledFrame(sizeL)
	if err != nil {
		panic(fmt.Sprintf("fenrir: invalid catalog frame: %v", err))
	}
	return frame
}

func placeCatalogStaticAtA2c(frame parts.Frame, restingA2cMm float64) (assembly.FramesetPlacement, error) {
	fork, err := parts.NewRigidFork(restingA2cMm, sidPublishedRakeMm, parts.PhysicalSteererTapered)
	if err != nil {
		return assembly.FramesetPlacement{}, err
	}
	cup := parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: lowerCupStackMm}
	wheels := assembly.WheelSetup{RadiusMm: catalog.WheelRadiusMm}
	fs, err := assembly.MateFrameset(frame, cup, parts.DefaultUpperStackMm, fork, wheels)
	if err != nil {
		return assembly.FramesetPlacement{}, err
	}
	return fs.Place(bounds.Static), nil
}

// BuildSurvey constructs the declarative 3D workshop model for the Fenrir
// Phase 2 & Phase 3 measurements (HM6–HM75) under the chosen FrameMode.
func BuildSurvey(mode FrameMode) *survey.Model {
	m := survey.NewModel("fenrir_" + string(mode))

	m.AddFixedPoint("bb", 0, 0, 0, false)
	m.AddParam("steer_right_s1_deg", 1.6, false)
	m.AddParam("steer_right_s2_deg", 0.1, false)

	switch mode {
	case FrameCatalog:
		catBare := mustCatalogFenrirSizeL()
		m.AddParam("fork_a2c_mm", 515.0, false)
		liftPlaced := func(sel func(p assembly.FramesetPlacement) pose.Point) func(s *survey.Scene) (survey.Point3, error) {
			return func(s *survey.Scene) (survey.Point3, error) {
				placed, err := placeCatalogStaticAtA2c(catBare, s.Param("fork_a2c_mm"))
				if err != nil {
					return survey.Point3{}, err
				}
				pt := sel(placed)
				return survey.NewPoint3(pt.X(), pt.Y(), 0), nil
			}
		}
		m.AddDerivedPoint("rear_axle_c", false, liftPlaced(func(p assembly.FramesetPlacement) pose.Point { return p.RearAxle.Origin() }))
		m.AddDerivedPoint("front_axle_c", false, liftPlaced(func(p assembly.FramesetPlacement) pose.Point { return p.FrontAxle.Origin() }))
		m.AddDerivedPoint("ht_top", false, liftPlaced(func(p assembly.FramesetPlacement) pose.Point { return p.HeadTubeTop.Origin() }))
		m.AddDerivedPoint("ht_bot", false, liftPlaced(func(p assembly.FramesetPlacement) pose.Point { return p.HeadTubeBottom.Origin() }))
		m.AddDerivedPoint("lower_cup_bot", true, liftPlaced(func(p assembly.FramesetPlacement) pose.Point { return p.LowerCupBottom.Origin() }))
		m.AddDerivedPoint("st_top", true, liftPlaced(func(p assembly.FramesetPlacement) pose.Point { return p.SeatTubeTop.Origin() }))

	case FrameForkCoupled:
		m.AddParam("bb_drop_mm", 61.0, false)
		m.AddParam("rear_axle_x_mm", -446.0, false)
		m.AddDerivedPoint("rear_axle_c", false, func(s *survey.Scene) (survey.Point3, error) {
			return survey.NewPoint3(s.Param("rear_axle_x_mm"), s.Param("bb_drop_mm"), 0), nil
		})
		m.AddCenterPoint("ht_top", 409.5, 654.0, false)
		m.AddCenterPoint("ht_bot", 465.6, 525.7, false)
		m.AddPointAlongRay("lower_cup_bot", "ht_bot", "ht_top", -lowerCupStackMm, true)
		m.AddParam("fork_a2c_mm", 515.0, false)
		m.AddDerivedPoint("front_axle_c", false, func(s *survey.Scene) (survey.Point3, error) {
			cup := s.Point("lower_cup_bot")
			top := s.Point("ht_top")
			down, ok := cup.Sub(top).Unit()
			if !ok {
				return survey.Point3{}, fmt.Errorf("degenerate steerer axis")
			}
			rakeDir := survey.NewVector3(-down.Y(), down.X(), 0)
			return cup.Add(down.Scale(s.Param("fork_a2c_mm"))).Add(rakeDir.Scale(sidPublishedRakeMm)), nil
		})
		zero := 0.0
		m.AddOffsetConstraint("c_level_axles", "rear_axle_c", "front_axle_c", nil, &zero, nil, 0.005)
		m.AddCenterPoint("st_top", -141.0, 469.5, true)

	case FrameFree:
		m.AddParam("bb_drop_mm", 61.0, false)
		m.AddParam("rear_axle_x_mm", -446.0, false)
		m.AddParam("front_axle_x_mm", 716.0, false)
		m.AddDerivedPoint("rear_axle_c", false, func(s *survey.Scene) (survey.Point3, error) {
			return survey.NewPoint3(s.Param("rear_axle_x_mm"), s.Param("bb_drop_mm"), 0), nil
		})
		m.AddDerivedPoint("front_axle_c", false, func(s *survey.Scene) (survey.Point3, error) {
			return survey.NewPoint3(s.Param("front_axle_x_mm"), s.Param("bb_drop_mm"), 0), nil
		})
		m.AddCenterPoint("ht_top", 409.5, 654.0, false)
		m.AddCenterPoint("ht_bot", 465.6, 525.7, false)
		m.AddPointAlongRay("lower_cup_bot", "ht_bot", "ht_top", -lowerCupStackMm, true)
		m.AddCenterPoint("st_top", -141.0, 469.5, true)

	default:
		panic(fmt.Sprintf("fenrir: unknown FrameMode %q", mode))
	}

	// Shared 3D outer touchpoints on frame, crank, fork, saddle, and steered cockpit:
	m.AddSymmetricPair("rear_axle_c", "rear_axle_nds", "rear_axle_ds", 83.5, true)
	m.AddFixedPoint("bb_shell_c", 0, 0, 0, false)
	m.AddSymmetricPair("bb_shell_c", "bb_shell_nds", "bb_shell_ds", 45.0, true)
	m.AddFixedPoint("crank_arm_c", 0, -100.0, 0, false)
	m.AddSymmetricPair("crank_arm_c", "crank_arm_nds", "crank_arm_ds", 80.0, true)

	m.AddRimPoint("ht_top_aft_rim", "ht_top", "ht_bot", "ht_top", -headTubeRadiusMm, true)
	m.AddRimPoint("ht_top_fore_rim", "ht_top", "ht_bot", "ht_top", +headTubeRadiusMm, true)
	m.AddRimPoint("ht_bot_aft_rim", "ht_bot", "ht_bot", "ht_top", -headTubeRadiusMm, true)
	m.AddRimPoint("lower_cup_aft_rim", "lower_cup_bot", "ht_bot", "ht_top", -lowerCupRadiusMm, true)

	m.AddSteeredSymmetricPair("front_axle_c", "front_axle_nds", "front_axle_ds",
		"ht_top", "ht_bot", "steer_right_s1_deg", 95.0, true)
	m.AddDerivedPoint("front_axle_top_nds", true, func(s *survey.Scene) (survey.Point3, error) {
		p := s.Point("front_axle_nds")
		return survey.NewPoint3(p.X(), p.Y()+frontAxleBoltRadiusMm, p.Z()), nil
	})
	m.AddDerivedPoint("front_axle_top_ds", true, func(s *survey.Scene) (survey.Point3, error) {
		p := s.Point("front_axle_ds")
		return survey.NewPoint3(p.X(), p.Y()+frontAxleBoltRadiusMm, p.Z()), nil
	})

	// Saddle landmarks (as ridden with Drop Best installed, HM31–HM38, HM69).
	m.AddCenterPoint("brp", -222.0, 725.4, true)
	m.AddCenterPoint("saddle_tip", -88.0, 725.6, true)
	m.AddCenterPoint("saddle_tail_c", -368.0, 710.0, false)
	m.AddSymmetricPair("saddle_tail_c", "saddle_lobe_nds", "saddle_lobe_ds", 60.0, true)

	// Cockpit: unsteered center-plane BarClamp & HB, plus Session 1 and Session 2 steered 3D stations.
	m.AddCenterPoint("bar_clamp", 502.3, 712.8, false)
	m.AddCenterPoint("hb", 444.5, 748.8, false)
	m.AddParam("grip_half_span_mm", 330.0, false)
	m.AddParam("hb_string_sag_mm", 1.5, false)

	m.AddDerivedPoint("hb_mark_unsteered_nds", false, func(s *survey.Scene) (survey.Point3, error) {
		hb := s.Point("hb")
		return survey.NewPoint3(hb.X(), hb.Y()+gripRadiusAtHbMm, -s.Param("grip_half_span_mm")), nil
	})
	m.AddDerivedPoint("hb_mark_unsteered_ds", false, func(s *survey.Scene) (survey.Point3, error) {
		hb := s.Point("hb")
		return survey.NewPoint3(hb.X(), hb.Y()+gripRadiusAtHbMm, +s.Param("grip_half_span_mm")), nil
	})

	m.AddSteeredPoint("hb_mark_nds", "hb_mark_unsteered_nds", "ht_top", "ht_bot", "steer_right_s1_deg", true)
	m.AddSteeredPoint("hb_mark_ds", "hb_mark_unsteered_ds", "ht_top", "ht_bot", "steer_right_s1_deg", true)
	m.AddMidpoint("hb_marks_mid", "hb_mark_nds", "hb_mark_ds", false)
	m.AddDerivedPoint("hb_string_mid", false, func(s *survey.Scene) (survey.Point3, error) {
		mid := s.Point("hb_marks_mid")
		return survey.NewPoint3(mid.X(), mid.Y()-s.Param("hb_string_sag_mm"), mid.Z()), nil
	})
	m.AddSteeredSymmetricPair("bar_clamp", "bar_30_nds", "bar_30_ds", "ht_top", "ht_bot", "steer_right_s1_deg", 30.0, true)
	m.AddSteeredSymmetricPair("bar_clamp", "bar_90_nds", "bar_90_ds", "ht_top", "ht_bot", "steer_right_s1_deg", 90.0, true)

	m.AddSteeredPoint("hb_mark_s2_nds", "hb_mark_unsteered_nds", "ht_top", "ht_bot", "steer_right_s2_deg", false)
	m.AddSteeredPoint("hb_mark_s2_ds", "hb_mark_unsteered_ds", "ht_top", "ht_bot", "steer_right_s2_deg", false)
	m.AddSteeredSymmetricPair("bar_clamp", "bar_30_s2_nds", "bar_30_s2_ds", "ht_top", "ht_bot", "steer_right_s2_deg", 30.0, false)

	// Reference planes & auxiliary workshop levels.
	m.AddParam("glass_offset_mm", -821.0, false)
	m.AddParam("glass_yaw_deg", 1.8, false)
	m.AddParam("glass_tilt_deg", 0.05, false)
	m.AddPlanePlusX("glass", "glass_offset_mm", "glass_yaw_deg", "glass_tilt_deg")

	m.AddParam("board_offset_mm", -311.0, false)
	m.AddParam("board_pitch_deg", 0.05, false)
	m.AddParam("board_roll_deg", -0.18, false)
	m.AddPlanePlusY("board", "board_offset_mm", "board_pitch_deg", "board_roll_deg")

	m.AddParam("cross_level_roll_deg", 0.3, false)
	m.AddParam("axle_level71_y_mm", -256.0, false)

	// --- Physical Observations (HM6–HM75) ---

	// Jig orientation priors:
	// - HM57 found the window glass plumb to gravity within ~0.01°, and HM6/HM10
	//   placed the axle line ~0.05° nose-down relative to gravity (±0.08° bubble uncertainty),
	//   giving glass_tilt_deg = +0.05° ± 0.08° in the axle-leveled bike coordinate system.
	// - HM12 measured ~0.2° cross-slope on the board (lower on NDS).
	m.AddObservation(survey.Observation{
		ID: "HM6+HM57", Measured: 0.05, Sigma: 0.08, IsAngle: true, IsPrior: true,
		Note: "plumb glass (HM57 0.01°) in axle-leveled world (+0.05° ± 0.08° from HM6/HM10)",
		Eval: func(s *survey.Scene) (float64, error) { return s.Param("glass_tilt_deg"), nil },
	})
	m.AddObservation(survey.Observation{
		ID: "HM12", Measured: -0.20, Sigma: 0.10, IsAngle: true, IsPrior: true,
		Note: "Klein cross-slope on board under BB (0.2° lower on NDS)",
		Eval: func(s *survey.Scene) (float64, error) { return s.Param("board_roll_deg"), nil },
	})

	m.AddObservation(survey.Observation{
		ID: "HM7.bot", Measured: 369.0, Sigma: 1.0, Disabled: true,
		Note: "discarded 2026-11-29: 3.5 mm span with HM7.top fails 8.26 mm bolt check (HM11); replaced by HM10",
		Eval: func(s *survey.Scene) (float64, error) {
			return s.Plane("board").SignedDistance(s.Point("front_axle_nds")) + 2.17 - frontAxleBoltRadiusMm, nil
		},
	})
	m.AddObservation(survey.Observation{
		ID: "HM8.bot", Measured: 366.0, Sigma: 1.0, Disabled: true,
		Note: "superseded 2026-11-29 by HM10 retake",
		Eval: func(s *survey.Scene) (float64, error) {
			return s.Plane("board").SignedDistance(s.Point("rear_axle_nds")) - rearNdsBoltRadiusMm, nil
		},
	})

	m.ObservePlaneDist("HM9.nds_bot", "board", "bb_shell_nds", 300.0, 0.8, +1.64-12.75, "board to BB NDS bottom")
	m.ObservePlaneDist("HM9.nds_top", "board", "bb_shell_nds", 325.5, 0.8, +1.64+12.75, "board to BB NDS top")
	m.ObservePlaneDist("HM9.ds_bot", "board", "bb_shell_ds", 299.0, 0.8, +1.00-13.50, "board to BB DS bottom")
	m.ObservePlaneDist("HM9.ds_top", "board", "bb_shell_ds", 326.0, 0.8, +1.00+13.50, "board to BB DS top")

	m.ObservePlaneDist("HM10.rear_nds_bot", "board", "rear_axle_nds", 364.0, 0.8, 0.00-rearNdsBoltRadiusMm, "board to rear NDS bolt bottom")
	m.ObservePlaneDist("HM10.rear_nds_top", "board", "rear_axle_nds", 383.0, 0.8, 0.00+rearNdsBoltRadiusMm, "board to rear NDS bolt top")
	m.ObservePlaneDist("HM10.front_nds_bot", "board", "front_axle_nds", 368.5, 0.8, +2.17-frontAxleBoltRadiusMm, "board to front NDS bolt bottom")
	m.ObservePlaneDist("HM10.front_nds_top", "board", "front_axle_nds", 377.0, 0.8, +2.17+frontAxleBoltRadiusMm, "board to front NDS bolt top")
	m.ObservePlaneDist("HM10.front_ds_bot", "board", "front_axle_ds", 368.0, 0.8, +2.50-frontAxleBoltRadiusMm, "board to front DS bolt bottom")
	m.ObservePlaneDist("HM10.front_ds_top", "board", "front_axle_ds", 376.5, 0.8, +2.50+frontAxleBoltRadiusMm, "board to front DS bolt top")

	// HM14 includes ~1.5° vertical-hang eyeball uncertainty on crank arms 100 mm below BB (~2.5 mm).
	m.ObservePlaneDist("HM14.nds_near", "glass", "crank_arm_nds", 795.0, 2.5, -crankNdsHalfWidthMm, "glass to NDS crank arm near edge")
	m.ObservePlaneDist("HM14.nds_far", "glass", "crank_arm_nds", 842.0, 2.5, +crankNdsHalfWidthMm, "glass to NDS crank arm far edge")
	m.ObservePlaneDist("HM14.ds_near", "glass", "crank_arm_ds", 799.0, 2.5, -crankDsHalfWidthMm, "glass to DS crank arm near edge")
	m.ObservePlaneDist("HM14.ds_far", "glass", "crank_arm_ds", 848.0, 2.5, +crankDsHalfWidthMm, "glass to DS crank arm far edge")

	m.ObservePlaneDist("HM20.ds_near", "glass", "rear_axle_ds", 373.0, 0.8, -rearDsBoreRadiusMm, "glass to DS rear axle bore near")
	m.ObservePlaneDist("HM20.ds_far", "glass", "rear_axle_ds", 379.0, 0.8, +rearDsBoreRadiusMm, "glass to DS rear axle bore far")
	m.ObservePlaneDist("HM20.nds_near", "glass", "rear_axle_nds", 361.5, 0.8, -rearNdsBoltRadiusMm, "glass to NDS rear axle bolt near")
	m.ObservePlaneDist("HM20.nds_far", "glass", "rear_axle_nds", 380.0, 0.8, +rearNdsBoltRadiusMm, "glass to NDS rear axle bolt far")

	if mode != FrameCatalog {
		m.ObserveDist("spec_ht_len", "ht_bot", "ht_top", 140.0, 0.5, 0, "Otso Fenrir size L head tube length (140 mm)")
	}
	m.ObserveDist("HM19", "front_axle_c", "lower_cup_bot", 518.0, 4.0, 0, "rough unloaded fork diagonal (low weight)")
	m.ObserveAftTubeAngle("HM23", "ht_bot", "ht_top", 66.58, 0.35, "Klein gauge on fork (mean of 66.6, 66.4, 66.6, 66.7)")
	m.ObservePlaneDist("HM24.aft", "board", "ht_top_aft_rim", 960.0, 1.5, 0, "board to HT top aft/lowest rim point")
	m.ObservePlaneDist("HM24.fore", "board", "ht_top_fore_rim", 974.5, 1.5, 0, "board to HT top fore/highest rim point (harder to read)")
	m.ObservePlaneDist("HM26.cup", "board", "lower_cup_aft_rim", 814.0, 1.5, 0, "board to lower cup lowest point")
	m.ObservePlaneDist("HM26.ht_bot", "board", "ht_bot_aft_rim", 827.0, 1.5, 0, "board to HT bottom lowest point")

	m.ObservePlaneDist("HM31.nds", "board", "brp", 1037.5, 1.2, +2.0, "board to BRP height NDS (R1=1037, R2=1038)")
	m.ObservePlaneDist("HM31.ds", "board", "brp", 1040.0, 1.2, +1.4, "board to BRP height DS (R1=1040, R2=1040)")
	m.ObservePlaneDist("HM36.nds", "board", "brp", 1038.0, 1.2, +2.0, "board to BRP height NDS retake")
	m.ObservePlaneDist("HM36.ds", "board", "brp", 1040.0, 1.2, +1.4, "board to BRP height DS retake")

	m.ObservePlaneDist("HM32.r1", "glass", "brp", 599.0, 2.0, 0, "glass to BRP R1")
	m.ObservePlaneDist("HM32.r2", "glass", "brp", 600.0, 2.0, 0, "glass to BRP R2")
	m.ObservePlaneDist("HM32.r3", "glass", "brp", 595.9, 2.0, 0, "glass to BRP R3")

	m.ObservePlaneDist("HM33.nds", "glass", "saddle_lobe_nds", 452.0, 1.2, 0, "glass to NDS saddle rear lobe")
	m.ObservePlaneDist("HM33.ds", "glass", "saddle_lobe_ds", 456.0, 1.2, 0, "glass to DS saddle rear lobe")

	m.ObserveDist("bench_tail_brp", "saddle_tail_c", "brp", 147.0, 1.5, 0, "SQlab 610 bench tail-to-BRP distance")
	m.ObserveHeadingXY("HM38", "saddle_tail_c", "brp", 6.5, 0.8, "Klein static saddle rail angle")

	m.ObservePlaneDist("HM34", "glass", "saddle_tip", 733.0, 1.5, 0, "glass to saddle front tip")
	m.ObserveDist("HM37", "brp", "saddle_tip", 134.0, 1.5, 0, "saddle nose to BRP")
	m.ObservePlaneDist("HM69", "board", "saddle_tip", 1039.0, 1.5, +1.0, "board to saddle tip")

	m.ObserveDist("HM40.nds", "brp", "hb_mark_nds", 752.0, 1.5, 0, "BRP to left (NDS) HB mark")
	m.ObserveDist("HM40.ds", "brp", "hb_mark_ds", 740.0, 1.5, 0, "BRP to right (DS) HB mark")
	m.ObserveElevation3D("HM41.ds", "brp", "hb_mark_ds", 2.3, 0.4, "Klein slope BRP to right HB mark (spot check)")
	m.ObserveElevation3D("HM41.nds", "brp", "hb_mark_nds", 3.3, 0.4, "Klein slope BRP to left HB mark (spot check)")
	m.ObserveElevation3D("HM42", "hb_mark_ds", "hb_mark_nds", 1.2, 0.25, "Klein slope right-to-left HB marks")
	m.ObserveDist("HM43", "hb_mark_nds", "hb_mark_ds", 660.0, 1.5, 0, "HB mark to HB mark")
	m.AddObservation(survey.Observation{
		ID: "HM44", Measured: 666.0, Sigma: 2.0, Disabled: true,
		Note: "discarded: mid-air center-plane projection shorter than 668.8 mm horizontal span",
		Eval: func(s *survey.Scene) (float64, error) {
			return s.Point("brp").DistanceTo(s.Point("hb_marks_mid")), nil
		},
	})
	m.ObservePlaneDist("HM45.nds", "glass", "hb_mark_nds", 1271.0, 1.5, 0, "glass to left (NDS) HB mark")
	m.ObservePlaneDist("HM45.ds", "glass", "hb_mark_ds", 1265.0, 1.5, 0, "glass to right (DS) HB mark")

	evalCrossLevelDist := func(s *survey.Scene, ptName string) float64 {
		pt := s.Point(ptName)
		base := s.Plane("board").SignedDistance(pt) - levelHeightMm
		return base - pose.DeflectionOverSpan(pt.Z(), pose.Deg(s.Param("cross_level_roll_deg")))
	}
	m.AddObservation(survey.Observation{
		ID: "cross_level_wobble_prior", Measured: 0.0, Sigma: 1.0, IsAngle: true, IsPrior: true,
		Note: "57 mm cross-level wobble prior",
		Eval: func(s *survey.Scene) (float64, error) { return s.Param("cross_level_roll_deg"), nil },
	})
	m.AddObservation(survey.Observation{
		ID: "HM47.nds", Measured: 1030.0, Sigma: 2.5,
		Note: "57 mm cross-level top to left HB grip top (sighted by eye)",
		Eval: func(s *survey.Scene) (float64, error) { return evalCrossLevelDist(s, "hb_mark_nds"), nil },
	})
	m.AddObservation(survey.Observation{
		ID: "HM47.ds", Measured: 1010.0, Sigma: 2.5,
		Note: "57 mm cross-level top to right HB grip top (sighted by eye)",
		Eval: func(s *survey.Scene) (float64, error) { return evalCrossLevelDist(s, "hb_mark_ds"), nil },
	})
	m.AddObservation(survey.Observation{
		ID: "HM52.nds", Measured: 952.0, Sigma: 1.5,
		Note: "57 mm cross-level top to left bar underside (9 cm out)",
		Eval: func(s *survey.Scene) (float64, error) {
			return evalCrossLevelDist(s, "bar_90_nds") - barClampRadiusMm, nil
		},
	})
	m.AddObservation(survey.Observation{
		ID: "HM52.ds", Measured: 950.0, Sigma: 1.5,
		Note: "57 mm cross-level top to right bar underside (9 cm out)",
		Eval: func(s *survey.Scene) (float64, error) {
			return evalCrossLevelDist(s, "bar_90_ds") - barClampRadiusMm, nil
		},
	})

	m.ObserveDist("HM49.ds_far", "brp", "bar_30_ds", 740.5, 1.2, +barClampRadiusMm, "BRP to right bar far edge")
	m.ObserveDist("HM49.ds_near", "brp", "bar_30_ds", 709.5, 1.2, -barClampRadiusMm, "BRP to right bar near edge")
	m.ObserveDist("HM49.nds_far", "brp", "bar_30_nds", 740.5, 1.2, +barClampRadiusMm, "BRP to left bar far edge")
	m.ObserveDist("HM49.nds_near", "brp", "bar_30_nds", 719.5, 1.2, -barClampRadiusMm, "BRP to left bar near edge (21 mm span anomaly)")

	m.ObserveDist("HM50.nds", "front_axle_top_nds", "bar_90_nds", 664.3, 1.0, -barClampRadiusMm, "NDS front axle bolt top to bar underside")
	m.ObserveDist("HM50.ds", "front_axle_top_ds", "bar_90_ds", 665.0, 1.0, -barClampRadiusMm, "DS front axle bolt top to bar underside")

	m.ObserveDist("HM53.nds_near", "rear_axle_nds", "front_axle_nds", 1151.0, 1.2, -rearNdsBoltRadiusMm-frontAxleBoltRadiusMm, "NDS wheelbase rear bolt front to front bolt near")
	m.ObserveDist("HM53.nds_far", "rear_axle_nds", "front_axle_nds", 1159.0, 1.2, -rearNdsBoltRadiusMm+frontAxleBoltRadiusMm, "NDS wheelbase rear bolt front to front bolt far")
	m.ObserveDist("HM54.ds_near", "rear_axle_ds", "front_axle_ds", 1155.0, 2.0, -frontAxleBoltRadiusMm, "DS wheelbase rear center to front bolt near")
	m.ObserveDist("HM54.ds_far", "rear_axle_ds", "front_axle_ds", 1163.0, 2.0, +frontAxleBoltRadiusMm, "DS wheelbase rear center to front bolt far")

	m.AddObservation(survey.Observation{
		ID: "string_sag_prior", Measured: 1.5, Sigma: 1.5, IsPrior: true,
		Note: "HB string midpoint sag prior (0–3 mm)",
		Eval: func(s *survey.Scene) (float64, error) { return s.Param("hb_string_sag_mm"), nil },
	})
	m.ObservePlaneDist("HM58.nds", "board", "hb_string_mid", 1077.0, 2.0, 0, "board + 57 mm long level (1020+57) to HB string left")
	m.ObservePlaneDist("HM58.ds", "board", "hb_string_mid", 1072.0, 2.0, 0, "board + 57 mm long level (1015+57) to HB string right")
	m.ObserveDist("HM61", "brp", "hb_string_mid", 667.0, 1.5, 0, "BRP to HB string midpoint")
	m.AddObservation(survey.Observation{
		ID: "HM62", Measured: 66.5, Sigma: 1.2,
		Note: "bar underside near clamp vertically up to HB string",
		Eval: func(s *survey.Scene) (float64, error) {
			return s.Point("hb_string_mid").Y() - (s.Point("bar_clamp").Y() - barClampRadiusMm), nil
		},
	})

	m.ObserveDist("HM59.nds", "brp", "bar_30_nds", 765.0, 1.2, +barClampRadiusMm+tSquareWidthMm, "BRP to left bar front + 25.6 mm T-square")
	m.ObserveDist("HM59.ds", "brp", "bar_30_ds", 766.0, 1.2, +barClampRadiusMm+tSquareWidthMm, "BRP to right bar front + 25.6 mm T-square")

	m.ObserveDist("HM63.nds_near", "saddle_tip", "bar_30_s2_nds", 575.0, 1.0, -barClampRadiusMm, "saddle tip to left bar near")
	m.ObserveDist("HM63.nds_far", "saddle_tip", "bar_30_s2_nds", 606.6, 1.0, +barClampRadiusMm, "saddle tip to left bar far")
	m.ObserveDist("HM63.ds_near", "saddle_tip", "bar_30_s2_ds", 576.0, 1.0, -barClampRadiusMm, "saddle tip to right bar near")
	m.ObserveDist("HM63.ds_far", "saddle_tip", "bar_30_s2_ds", 607.0, 1.0, +barClampRadiusMm, "saddle tip to right bar far")
	m.ObserveDist("HM66", "saddle_tip", "bar_30_s2_nds", 575.0, 1.0, -barClampRadiusMm, "repeat of HM63 left near")

	m.ObserveDist("HM64.nds", "saddle_tip", "hb_mark_s2_nds", 626.0, 1.2, 0, "saddle tip to left HB mark")
	m.ObserveDist("HM64.ds", "saddle_tip", "hb_mark_s2_ds", 620.0, 1.2, 0, "saddle tip to right HB mark (initial)")
	m.ObserveDist("HM67", "hb_mark_s2_nds", "hb_mark_s2_ds", 660.0, 1.2, 0, "HB mark to HB mark retake")
	m.ObserveDist("HM68.nds", "saddle_tip", "hb_mark_s2_nds", 627.0, 1.2, 0, "saddle tip to left HB mark retake")
	m.ObserveDist("HM68.ds", "saddle_tip", "hb_mark_s2_ds", 625.0, 1.2, 0, "saddle tip to right HB mark retake")

	m.ObserveDist("HM70", "bb", "rear_axle_c", 450.0, 0.8, 0, "direct chainstay BB center to rear axle center")

	m.AddObservation(survey.Observation{
		ID: "HM71", Measured: 726.0, Sigma: 1.2,
		Note: "axle-to-axle level top to seat tube top center",
		Eval: func(s *survey.Scene) (float64, error) {
			return s.Point("st_top").Y() - s.Param("axle_level71_y_mm"), nil
		},
	})
	m.AddObservation(survey.Observation{
		ID: "HM72", Measured: 256.0, Sigma: 2.0,
		Note: "axle-to-axle level top to BB center (low confidence ±2 mm)",
		Eval: func(s *survey.Scene) (float64, error) {
			return s.Point("bb").Y() - s.Param("axle_level71_y_mm"), nil
		},
	})
	m.AddObservation(survey.Observation{
		ID: "HM74", Measured: 318.0, Sigma: 2.0,
		Note: "axle-to-axle level top to rear axle center (low confidence ±2 mm)",
		Eval: func(s *survey.Scene) (float64, error) {
			return s.Point("rear_axle_c").Y() - s.Param("axle_level71_y_mm"), nil
		},
	})
	m.ObservePlaneDist("HM73.aft", "glass", "st_top", 662.0, 1.5, -seatTubeRadiusMm, "glass to seat tube top aft edge")
	m.ObservePlaneDist("HM73.fore", "glass", "st_top", 694.0, 1.5, +seatTubeRadiusMm, "glass to seat tube top fore edge")

	m.ObserveDist("HM75", "saddle_tip", "ht_bot_aft_rim", 576.0, 1.5, 0, "saddle tip to HT bottom aft lowest rim point")

	// --- Derived 2D Center-Plane Outputs (StaticWorld, z = 0, unsteered) ---
	m.OutputPointXY("brp_static", "brp")
	m.OutputPointXY("hb_static", "hb")
	m.OutputPointXY("bar_clamp_static", "bar_clamp")
	m.OutputDelta("clamp_to_hb.dx", survey.AxisX, "bar_clamp", "hb")
	m.OutputDelta("clamp_to_hb.dy", survey.AxisY, "bar_clamp", "hb")
	m.OutputDist("clamp_to_hb.len", "bar_clamp", "hb")

	m.OutputDelta("reach_static", survey.AxisX, "bb", "ht_top")
	m.OutputDelta("stack_static", survey.AxisY, "bb", "ht_top")
	m.OutputAftTubeAngle("hta_static", "ht_bot", "ht_top")
	m.OutputDist("ht_length", "ht_bot", "ht_top")
	m.OutputPointXY("ht_bot_static", "ht_bot")
	m.OutputPointXY("lower_cup_bot_static", "lower_cup_bot")
	m.OutputPointXY("st_top_static", "st_top")
	m.OutputAftTubeAngle("sta_static", "bb", "st_top")

	m.OutputDelta("bb_drop", survey.AxisY, "bb", "rear_axle_c")
	m.OutputDist("chainstay", "bb", "rear_axle_c")
	m.OutputDelta("rear_center", survey.AxisX, "rear_axle_c", "bb")
	m.OutputDelta("front_center", survey.AxisX, "bb", "front_axle_c")
	m.OutputDist("wheelbase", "rear_axle_c", "front_axle_c")
	if mode != FrameFree {
		m.OutputParam("fork_a2c", "mm", "fork_a2c_mm")
	}
	m.OutputParam("glass_bb_offset", "mm", "glass_offset_mm")
	m.OutputParam("glass_yaw", "deg", "glass_yaw_deg")
	m.OutputParam("steer_s1_right", "deg", "steer_right_s1_deg")
	m.OutputParam("steer_s2_right", "deg", "steer_right_s2_deg")

	return m
}
