// Package fenrir encodes the physical 3D workshop survey of Matt's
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
	// settled 44 mm offset (HM1), published lower headset stack, and measured 140 mm head tube,
	// without assuming Otso's published reach, stack, HTA, STA, or chainstay.
	FrameForkCoupled FrameMode = "fork_coupled"
	// FrameCatalog places the bare frame and fork directly via catalog Otso
	// Fenrir Stainless (rear chip, size L) and assembly.Frameset.Place(Static)
	// at a solved resting fork A2C, testing every workshop reading against T4.
	FrameCatalog FrameMode = "catalog"
)

// Settled caliper and part dimensions from docs/fit-audit/fenrir-measurements-manual.md.
const (
	frontAxleBoltRadiusMm       = 8.26 / 2.0  // HM11: 8.24, 8.28 mm
	rearNdsBoltRadiusMm         = 18.50 / 2.0 // HM21: 18.5 mm non-drive axle bolt
	rearDsBoreRadiusMm          = 6.18 / 2.0  // HM21: 6.18 mm drive hollow bore
	crankNdsHalfWidthMm         = 47.76 / 2.0 // HM15: 47.77, 47.92, 47.59 mm
	crankDsHalfWidthMm          = 48.39 / 2.0 // HM15: 48.17, 48.78, 48.21 mm
	headTubeRadiusMm            = 50.0 / 2.0  // HM25, HM27: 50 mm OD
	lowerCupRadiusMm            = 55.0 / 2.0  // HM25: 55 mm OD
	lowerHeadsetAssemblyStackMm = 12.25       // Wolf Tooth Premium EC assembled lower stack (internal/catalog/lower_cups.md).
	barClampRadiusMm            = 31.8 / 2.0  // Standard 31.8 mm bar clamp area
	gripRadiusAtHbMm            = 33.83 / 2.0 // HM65: 6-reading caliper mean (33.83 mm)
	levelHeightMm               = 57.0        // HM48: the long level's height
	tSquareWidthMm              = 25.6        // HM59: T-square blade width
	seatClampAboveTubeTopMm     = 3.3         // HM82: shim lip and seat clamp above the seat tube's top face
	barBesideStemLateralMm      = 25.0        // assumed: about half a stem's bar clamp width, for HM90
	seatTubeRadiusMm            = 34.9 / 2.0  // Otso S1 Frame Specs: Ø34.9 mm seatpost clamp, the seat tube's outside diameter
	sidPublishedRakeMm          = 44.0        // HM1: RockShox SID Ultimate 3P D1 offset
	sidSeatedSagMm              = 16.0        // HM2: R1 = 16 mm, R2 = 16 mm seated sag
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
	cup := parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: lowerHeadsetAssemblyStackMm}
	wheels := assembly.WheelSetup{RadiusMm: catalog.WheelRadiusMm()}
	fs, err := assembly.MateFrameset(frame, cup, catalog.UpperHeadsetStackMm(), fork, wheels)
	if err != nil {
		return assembly.FramesetPlacement{}, err
	}
	return fs.Place(bounds.Static), nil
}

// BuildSurvey constructs the declarative 3D workshop model for the Fenrir
// Phase 2 & Phase 3 measurements under the chosen FrameMode.
func BuildSurvey(mode FrameMode) *survey.Model {
	m := survey.NewModel("fenrir_" + string(mode))
	levelOffsetMm := survey.NewParamRef("long_level_offset_mm", "how far the long level's top reads above 57 mm over the board plane where it rests, shared by its placements")
	level77NdsMm := survey.NewParamRef("level77_nds_mm", "extra height of the long level's HM77 and HM79 non-drive-side placement over its HM71 placement")
	level77DsMm := survey.NewParamRef("level77_ds_mm", "extra height of the long level's HM77 and HM79 drive-side placement over its HM71 placement")
	bar30Ds := survey.NewPointRef("bar_30_ds", "center of the handlebar tube 30 mm from the clamp center on the drive side during the first session")
	bar30Nds := survey.NewPointRef("bar_30_nds", "center of the handlebar tube 30 mm from the clamp center on the non-drive side during the first session")
	bar30S2Ds := survey.NewPointRef("bar_30_s2_ds", "center of the handlebar tube 30 mm from the clamp center on the drive side during the second session")
	bar30S2Nds := survey.NewPointRef("bar_30_s2_nds", "center of the handlebar tube 30 mm from the clamp center on the non-drive side during the second session")
	bar90Ds := survey.NewPointRef("bar_90_ds", "center of the handlebar tube 90 mm from the clamp center on the drive side during the first session")
	bar90Nds := survey.NewPointRef("bar_90_nds", "center of the handlebar tube 90 mm from the clamp center on the non-drive side during the first session")
	barClamp := survey.NewPointRef("bar_clamp", "center of the handlebar tube inside the stem clamp")
	bb := survey.NewPointRef("bb", "center of the bottom bracket")
	bbDropMm := survey.NewParamRef("bb_drop_mm", "bottom bracket drop in millimeters")
	bbShellC := survey.NewPointRef("bb_shell_c", "bottom bracket shell center")
	bbShellDs := survey.NewPointRef("bb_shell_ds", "bottom bracket shell drive side")
	bbShellNds := survey.NewPointRef("bb_shell_nds", "bottom bracket shell non-drive side")
	board := survey.NewPlaneRef("board", "surface of the workshop board beneath the wheels")
	boardOffsetMm := survey.NewParamRef("board_offset_mm", "board offset in millimeters")
	boardPitchDeg := survey.NewParamRef("board_pitch_deg", "board pitch in degrees")
	boardRollDeg := survey.NewParamRef("board_roll_deg", "board roll in degrees")
	brp := survey.NewPointRef("brp", "top of the saddle on its centerline where the saddle is 70 mm wide")
	crankArmC := survey.NewPointRef("crank_arm_c", "crank arm center")
	crankArmDs := survey.NewPointRef("crank_arm_ds", "center of the drive-side crank arm 100 mm below the bottom bracket")
	crankArmNds := survey.NewPointRef("crank_arm_nds", "center of the non-drive-side crank arm 100 mm below the bottom bracket")
	crossLevelRollDeg := survey.NewParamRef("cross_level_roll_deg", "cross level roll in degrees")
	forkA2cMm := survey.NewParamRef("fork_a2c_mm", "fork axle-to-crown length in millimeters")
	frontAxleC := survey.NewPointRef("front_axle_c", "front axle center")
	frontAxleDs := survey.NewPointRef("front_axle_ds", "front axle drive side")
	frontAxleNds := survey.NewPointRef("front_axle_nds", "front axle non-drive side")
	frontAxleTopDs := survey.NewPointRef("front_axle_top_ds", "top edge of the drive-side front axle bolt")
	frontAxleTopNds := survey.NewPointRef("front_axle_top_nds", "top edge of the non-drive-side front axle bolt")
	frontAxleXMm := survey.NewParamRef("front_axle_x_mm", "front axle x in millimeters")
	glass := survey.NewPlaneRef("glass", "surface of the workshop window behind the rear wheel")
	glassOffsetMm := survey.NewParamRef("glass_offset_mm", "glass offset in millimeters")
	glassTiltDeg := survey.NewParamRef("glass_tilt_deg", "glass tilt in degrees")
	glassYawDeg := survey.NewParamRef("glass_yaw_deg", "glass yaw in degrees")
	gripHalfSpanMm := survey.NewParamRef("grip_half_span_mm", "half the sideways distance between the two grip marks with the steering straight")
	hbRef := survey.NewPointRef("hb", "center of the handlebar tube 80 mm in from the cut end, seen from the side with the steering straight")
	hbMarkDs := survey.NewPointRef("hb_mark_ds", "mark on top of the drive-side grip, 80 mm in from the cut bar end")
	hbMarkNds := survey.NewPointRef("hb_mark_nds", "mark on top of the non-drive-side grip, 80 mm in from the cut bar end")
	hbMarkS2Ds := survey.NewPointRef("hb_mark_s2_ds", "grip reference mark second session drive side")
	hbMarkS2Nds := survey.NewPointRef("hb_mark_s2_nds", "grip reference mark second session non-drive side")
	hbMarkUnsteeredDs := survey.NewPointRef("hb_mark_unsteered_ds", "grip reference mark with steering straight drive side")
	hbMarkUnsteeredNds := survey.NewPointRef("hb_mark_unsteered_nds", "grip reference mark with steering straight non-drive side")
	hbMarksMid := survey.NewPointRef("hb_marks_mid", "midpoint of the straight line joining the two grip marks")
	hbStringMid := survey.NewPointRef("hb_string_mid", "midpoint of the string between the grip marks, including its downward droop")
	hbStringSagMm := survey.NewParamRef("hb_string_sag_mm", "downward droop at the midpoint of the string stretched between grip marks")
	htBot := survey.NewPointRef("ht_bot", "center of the head tube’s bottom face")
	htBotAftRim := survey.NewPointRef("ht_bot_aft_rim", "rearmost point on the outer edge of the head tube’s bottom face")
	htTop := survey.NewPointRef("ht_top", "center of the head tube’s top face")
	htTopAftRim := survey.NewPointRef("ht_top_aft_rim", "rearmost point on the outer edge of the head tube’s top face")
	htTopForeRim := survey.NewPointRef("ht_top_fore_rim", "frontmost point on the outer edge of the head tube’s top face")
	lowerCupAftRim := survey.NewPointRef("lower_cup_aft_rim", "rearmost point on the bottom rim of the lower headset cup")
	lowerCupBot := survey.NewPointRef("lower_cup_bot", "center of the bottom face of the lower headset cup")
	rearAxleC := survey.NewPointRef("rear_axle_c", "rear axle center")
	rearAxleDs := survey.NewPointRef("rear_axle_ds", "center of the drive-side rear axle bore")
	rearAxleNds := survey.NewPointRef("rear_axle_nds", "center of the non-drive-side rear axle bolt")
	rearAxleXMm := survey.NewParamRef("rear_axle_x_mm", "rear axle x in millimeters")
	saddleLobeDs := survey.NewPointRef("saddle_lobe_ds", "saddle lobe drive side")
	saddleLobeNds := survey.NewPointRef("saddle_lobe_nds", "saddle lobe non-drive side")
	saddleTailC := survey.NewPointRef("saddle_tail_c", "saddle tail center")
	saddleTip := survey.NewPointRef("saddle_tip", "saddle tip")
	stTop := survey.NewPointRef("st_top", "center of the seat tube’s top face")
	stTopAftRim := survey.NewPointRef("st_top_aft_rim", "rearmost point on the outer edge of the seat tube’s top face")
	stTopForeRim := survey.NewPointRef("st_top_fore_rim", "frontmost point on the outer edge of the seat tube’s top face")
	steerRightS1Deg := survey.NewParamRef("steer_right_s1_deg", "steer right first session in degrees")
	steerRightS2Deg := survey.NewParamRef("steer_right_s2_deg", "steer right second session in degrees")

	axleLevel := survey.NewDefinition("HM6", "Check of the axle line against horizontal.")
	windowPlumb := survey.NewDefinition("HM57", "Check of the window glass against vertical.")
	boltHeights := survey.NewDefinition("HM10", "Retaken axle bolt heights above the workshop board.")
	m.AddFixedPoint(bb, 0, 0, 0, false)
	m.AddParam(steerRightS1Deg, 1.6, false)
	m.AddParam(steerRightS2Deg, 0.1, false)

	switch mode {
	case FrameCatalog:
		catBare := mustCatalogFenrirSizeL()
		m.AddParam(forkA2cMm, 515.0, false)
		liftPlaced := func(sel func(p assembly.FramesetPlacement) pose.Point) func(s *survey.Scene) (survey.Point3, error) {
			return func(s *survey.Scene) (survey.Point3, error) {
				placed, err := placeCatalogStaticAtA2c(catBare, s.Param(forkA2cMm))
				if err != nil {
					return survey.Point3{}, err
				}
				pt := sel(placed)
				return survey.NewPoint3(pt.X(), pt.Y(), 0), nil
			}
		}
		m.AddDerivedPoint(rearAxleC, false, liftPlaced(func(p assembly.FramesetPlacement) pose.Point { return p.RearAxle.Origin() }))
		m.AddDerivedPoint(frontAxleC, false, liftPlaced(func(p assembly.FramesetPlacement) pose.Point { return p.FrontAxle.Origin() }))
		m.AddDerivedPoint(htTop, false, liftPlaced(func(p assembly.FramesetPlacement) pose.Point { return p.HeadTubeTop.Origin() }))
		m.AddDerivedPoint(htBot, false, liftPlaced(func(p assembly.FramesetPlacement) pose.Point { return p.HeadTubeBottom.Origin() }))
		m.AddDerivedPoint(stTop, true, liftPlaced(func(p assembly.FramesetPlacement) pose.Point { return p.SeatTubeTop.Origin() }))

	case FrameForkCoupled:
		m.AddParam(bbDropMm, 61.0, false)
		m.AddParam(rearAxleXMm, -446.0, false)
		m.AddDerivedPoint(rearAxleC, false, func(s *survey.Scene) (survey.Point3, error) {
			return survey.NewPoint3(s.Param(rearAxleXMm), s.Param(bbDropMm), 0), nil
		})
		m.AddCenterPoint(htTop, 409.5, 654.0, false)
		m.AddCenterPoint(htBot, 465.6, 525.7, false)
		m.AddParam(forkA2cMm, 515.0, false)
		m.AddDerivedPoint(frontAxleC, false, func(s *survey.Scene) (survey.Point3, error) {
			bottom := s.Point(htBot)
			top := s.Point(htTop)
			down, ok := bottom.Sub(top).Unit()
			if !ok {
				return survey.Point3{}, fmt.Errorf("degenerate steerer axis")
			}
			rakeDir := survey.NewVector3(-down.Y(), down.X(), 0)
			crownRaceSeat := bottom.Add(down.Scale(lowerHeadsetAssemblyStackMm))
			return crownRaceSeat.Add(down.Scale(s.Param(forkA2cMm))).Add(rakeDir.Scale(sidPublishedRakeMm)), nil
		})
		zero := 0.0
		m.AddOffsetConstraint(survey.NewDefinition("c_level_axles", "The front and rear axle centers are at the same height."), rearAxleC, frontAxleC, nil, &zero, nil, 0.005)
		m.AddCenterPoint(stTop, -141.0, 469.5, true)

	case FrameFree:
		m.AddParam(bbDropMm, 61.0, false)
		m.AddParam(rearAxleXMm, -446.0, false)
		m.AddParam(frontAxleXMm, 716.0, false)
		m.AddDerivedPoint(rearAxleC, false, func(s *survey.Scene) (survey.Point3, error) {
			return survey.NewPoint3(s.Param(rearAxleXMm), s.Param(bbDropMm), 0), nil
		})
		m.AddDerivedPoint(frontAxleC, false, func(s *survey.Scene) (survey.Point3, error) {
			return survey.NewPoint3(s.Param(frontAxleXMm), s.Param(bbDropMm), 0), nil
		})
		m.AddCenterPoint(htTop, 409.5, 654.0, false)
		m.AddCenterPoint(htBot, 465.6, 525.7, false)
		m.AddCenterPoint(stTop, -141.0, 469.5, true)

	default:
		panic(fmt.Sprintf("fenrir: unknown FrameMode %q", mode))
	}

	// Both readings share the bare top face. Their difference seeds the
	// projection; the individual readings below supply its survey weight.
	lowerCupProjectionMm := survey.NewParamRef("lower_cup_projection_mm", "distance down the steerer from the bare lower frame face to the visible cup bottom")
	m.AddParam(lowerCupProjectionMm, 11, false)
	m.AddDerivedPoint(lowerCupBot, true, func(s *survey.Scene) (survey.Point3, error) {
		bottom := s.Point(htBot)
		down, ok := bottom.Sub(s.Point(htTop)).Unit()
		if !ok {
			return survey.Point3{}, fmt.Errorf("degenerate head tube")
		}
		return bottom.Add(down.Scale(s.Param(lowerCupProjectionMm))), nil
	})

	// Shared 3D outer touchpoints on frame, crank, fork, saddle, and steered cockpit:
	m.AddSymmetricPair(rearAxleC, rearAxleNds, rearAxleDs, 83.5, true)
	m.AddFixedPoint(bbShellC, 0, 0, 0, false)
	m.AddSymmetricPair(bbShellC, bbShellNds, bbShellDs, 45.0, true)
	m.AddFixedPoint(crankArmC, 0, -100.0, 0, false)
	m.AddSymmetricPair(crankArmC, crankArmNds, crankArmDs, 80.0, true)

	m.AddRimPoint(htTopAftRim, htTop, htBot, htTop, -headTubeRadiusMm, true)
	// Seat tube top rim points, exactly 2 × seatTubeRadiusMm apart. The real top
	// face is square to the seat tube's own axis, which isn't measured and is
	// close to, but not along, the BB-to-seat-tube-top line used here as a
	// proxy. A tilt δ between them moves the fore and aft rim points by
	// r·sin δ in opposite directions along the tube. That cancels in their
	// mean, and HM76's tapes run nearly square to the tube. Tilting this axis
	// ±5° moved no solved output by more than 0.01 mm (2026-11-30).
	m.AddRimPoint(stTopAftRim, stTop, bb, stTop, -seatTubeRadiusMm, true)
	m.AddRimPoint(stTopForeRim, stTop, bb, stTop, +seatTubeRadiusMm, true)
	m.AddRimPoint(htTopForeRim, htTop, htBot, htTop, +headTubeRadiusMm, true)
	m.AddRimPoint(htBotAftRim, htBot, htBot, htTop, -headTubeRadiusMm, true)
	m.AddRimPoint(lowerCupAftRim, lowerCupBot, htBot, htTop, -lowerCupRadiusMm, true)

	m.AddSteeredSymmetricPair(frontAxleC, frontAxleNds, frontAxleDs, htTop, htBot, steerRightS1Deg, 95.0, true)
	m.AddDerivedPoint(frontAxleTopNds, true, func(s *survey.Scene) (survey.Point3, error) {
		p := s.Point(frontAxleNds)
		return survey.NewPoint3(p.X(), p.Y()+frontAxleBoltRadiusMm, p.Z()), nil
	})
	m.AddDerivedPoint(frontAxleTopDs, true, func(s *survey.Scene) (survey.Point3, error) {
		p := s.Point(frontAxleDs)
		return survey.NewPoint3(p.X(), p.Y()+frontAxleBoltRadiusMm, p.Z()), nil
	})

	// Saddle landmarks (as ridden with Drop Best installed, HM31–HM38, HM69).
	m.AddCenterPoint(brp, -222.0, 725.4, true)
	m.AddCenterPoint(saddleTip, -88.0, 725.6, true)
	m.AddCenterPoint(saddleTailC, -368.0, 710.0, false)
	m.AddSymmetricPair(saddleTailC, saddleLobeNds, saddleLobeDs, 60.0, true)

	// Cockpit: unsteered center-plane BarClamp & HB, plus Session 1 and Session 2 steered 3D stations.
	m.AddCenterPoint(barClamp, 502.3, 712.8, false)
	m.AddCenterPoint(hbRef, 444.5, 748.8, false)
	m.AddParam(gripHalfSpanMm, 330.0, false)
	m.AddParam(hbStringSagMm, 1.5, false)

	m.AddDerivedPoint(hbMarkUnsteeredNds, false, func(s *survey.Scene) (survey.Point3, error) {
		hb := s.Point(hbRef)
		return survey.NewPoint3(hb.X(), hb.Y()+gripRadiusAtHbMm, -s.Param(gripHalfSpanMm)), nil
	})
	m.AddDerivedPoint(hbMarkUnsteeredDs, false, func(s *survey.Scene) (survey.Point3, error) {
		hb := s.Point(hbRef)
		return survey.NewPoint3(hb.X(), hb.Y()+gripRadiusAtHbMm, +s.Param(gripHalfSpanMm)), nil
	})

	m.AddSteeredPoint(hbMarkNds, hbMarkUnsteeredNds, htTop, htBot, steerRightS1Deg, true)
	m.AddSteeredPoint(hbMarkDs, hbMarkUnsteeredDs, htTop, htBot, steerRightS1Deg, true)
	m.AddMidpoint(hbMarksMid, hbMarkNds, hbMarkDs, false)
	m.AddDerivedPoint(hbStringMid, false, func(s *survey.Scene) (survey.Point3, error) {
		mid := s.Point(hbMarksMid)
		return survey.NewPoint3(mid.X(), mid.Y()-s.Param(hbStringSagMm), mid.Z()), nil
	})
	m.AddSteeredSymmetricPair(barClamp, bar30Nds, bar30Ds, htTop, htBot, steerRightS1Deg, 30.0, true)
	m.AddSteeredSymmetricPair(barClamp, bar90Nds, bar90Ds, htTop, htBot, steerRightS1Deg, 90.0, true)

	m.AddSteeredPoint(hbMarkS2Nds, hbMarkUnsteeredNds, htTop, htBot, steerRightS2Deg, false)
	m.AddSteeredPoint(hbMarkS2Ds, hbMarkUnsteeredDs, htTop, htBot, steerRightS2Deg, false)
	m.AddSteeredSymmetricPair(barClamp, bar30S2Nds, bar30S2Ds, htTop, htBot, steerRightS2Deg, 30.0, false)

	// Top cap and today's saddle position (2026-12-05, HM87–HM92). The top cap's
	// hex socket sits on the steering axis, so steering doesn't move it, and
	// distances from it to the bar don't depend on the steering angle. The
	// saddle slid forward along its rails from the surveyed position; the line
	// from the saddle tail to BRP stands in for the rail direction, as HM38 does.
	capCenter := survey.NewPointRef("cap_center", "center of the top cap's hex socket on the steerer")
	capHeightMm := survey.NewParamRef("cap_height_mm", "distance along the steerer from the head tube's top face to the top cap's hex socket")
	seatClampTop := survey.NewPointRef("seat_clamp_top", "center of the seat tube at the top of the seat clamp")
	barBesideStem := survey.NewPointRef("bar_beside_stem", "center of the handlebar tube just beside the stem's bar clamp")
	saddleSlideMm := survey.NewParamRef("saddle_slide_mm", "how far the saddle slid forward along its rails from the surveyed position for the 2026-12-05 readings")
	brpSlid := survey.NewPointRef("brp_slid", "BRP with the saddle slid forward for the 2026-12-05 readings")
	saddleTipSlid := survey.NewPointRef("saddle_tip_slid", "saddle tip with the saddle slid forward for the 2026-12-05 readings")
	m.AddParam(capHeightMm, 82, false)
	m.AddDerivedPoint(capCenter, true, func(s *survey.Scene) (survey.Point3, error) {
		top := s.Point(htTop)
		up, ok := top.Sub(s.Point(htBot)).Unit()
		if !ok {
			return survey.Point3{}, fmt.Errorf("degenerate head tube")
		}
		return top.Add(up.Scale(s.Param(capHeightMm))), nil
	})
	m.AddDerivedPoint(seatClampTop, true, func(s *survey.Scene) (survey.Point3, error) {
		top := s.Point(stTop)
		up, ok := top.Sub(s.Point(bb)).Unit()
		if !ok {
			return survey.Point3{}, fmt.Errorf("degenerate seat tube")
		}
		return top.Add(up.Scale(seatClampAboveTubeTopMm)), nil
	})
	// The tube center is out of a tape's reach; HM90 reads the near surface
	// with the bar's radius subtracted.
	m.AddDerivedPoint(barBesideStem, false, func(s *survey.Scene) (survey.Point3, error) {
		c := s.Point(barClamp)
		return survey.NewPoint3(c.X(), c.Y(), c.Z()-barBesideStemLateralMm), nil
	})
	m.AddParam(saddleSlideMm, 5, false)
	slid := func(p survey.PointRef) func(s *survey.Scene) (survey.Point3, error) {
		return func(s *survey.Scene) (survey.Point3, error) {
			forward, ok := s.Point(brp).Sub(s.Point(saddleTailC)).Unit()
			if !ok {
				return survey.Point3{}, fmt.Errorf("degenerate saddle")
			}
			return s.Point(p).Add(forward.Scale(s.Param(saddleSlideMm))), nil
		}
	}
	m.AddDerivedPoint(brpSlid, false, slid(brp))
	m.AddDerivedPoint(saddleTipSlid, false, slid(saddleTip))

	// Reference planes & auxiliary workshop levels.
	m.AddParam(glassOffsetMm, -821.0, false)
	m.AddParam(glassYawDeg, 1.8, false)
	m.AddParam(glassTiltDeg, 0.05, false)
	m.AddPlanePlusX(glass, glassOffsetMm, glassYawDeg, glassTiltDeg)

	m.AddParam(boardOffsetMm, -311.0, false)
	m.AddParam(boardPitchDeg, 0.05, false)
	m.AddParam(boardRollDeg, -0.18, false)
	m.AddPlanePlusY(board, boardOffsetMm, boardPitchDeg, boardRollDeg)

	m.AddParam(crossLevelRollDeg, 0.3, false)
	m.AddParam(levelOffsetMm, 0.0, false)
	m.AddParam(level77NdsMm, 0.0, false)
	m.AddParam(level77DsMm, 0.0, false)

	// --- Physical Observations ---

	// Jig orientation priors:
	// - HM57 found the window glass plumb to gravity within ~0.01°, and HM6/HM10
	//   placed the axle line ~0.05° nose-down relative to gravity (±0.08° bubble uncertainty),
	//   giving glass_tilt_deg = +0.05° ± 0.08° in the axle-leveled bike coordinate system.
	// - HM12 measured ~0.2° cross-slope on the board (lower on NDS).
	m.AddObservation(survey.Observation{
		Definition: survey.NewDefinition("HM6+HM57", "Combined axle-level and window-plumb readings used to estimate window tilt relative to the bicycle."), Measured: 0.05, Sigma: 0.08, IsAngle: true, IsPrior: true,
		References: []survey.Definition{axleLevel, windowPlumb, boltHeights},
		Note:       "plumb glass (HM57 0.01°) in axle-leveled world (+0.05° ± 0.08° from HM6/HM10)",
		Eval:       func(s *survey.Scene) (float64, error) { return s.Param(glassTiltDeg), nil },
	})
	m.AddObservation(survey.Observation{
		Definition: survey.NewDefinition("HM12", "Klein cross-slope on board under bottom bracket (0.2° lower on non-drive side)."), Measured: -0.20, Sigma: 0.10, IsAngle: true, IsPrior: true,
		Note: "Klein cross-slope on board under BB (0.2° lower on NDS)",
		Eval: func(s *survey.Scene) (float64, error) { return s.Param(boardRollDeg), nil },
	})

	m.AddObservation(survey.Observation{
		Definition: survey.NewDefinition("HM7.bot", "Height from the board to the bottom of the non-drive-side front axle bolt."), Measured: 369.0, Sigma: 1.0, Disabled: true,
		References: []survey.Definition{boltHeights, survey.NewDefinition("HM7.top", "Original board height of the top of the front axle bolt."), survey.NewDefinition("HM11", "Caliper measurement of the front axle bolt diameter.")},
		Note:       "discarded 2026-11-29: 3.5 mm span with HM7.top fails 8.26 mm bolt check (HM11); replaced by HM10",
		Eval: func(s *survey.Scene) (float64, error) {
			return s.Plane(board).SignedDistance(s.Point(frontAxleNds)) + 2.17 - frontAxleBoltRadiusMm, nil
		},
	})
	m.AddObservation(survey.Observation{
		Definition: survey.NewDefinition("HM8.bot", "Height from the board to the bottom of the non-drive-side rear axle bolt."), Measured: 366.0, Sigma: 1.0, Disabled: true,
		References: []survey.Definition{boltHeights},
		Note:       "superseded 2026-11-29 by HM10 retake",
		Eval: func(s *survey.Scene) (float64, error) {
			return s.Plane(board).SignedDistance(s.Point(rearAxleNds)) - rearNdsBoltRadiusMm, nil
		},
	})

	m.ObservePlaneDist(survey.NewDefinition("HM9.nds_bot", "Board to bottom bracket non-drive side bottom."), board, bbShellNds, 300.0, 0.8, +1.64-12.75, "board to BB NDS bottom")
	m.ObservePlaneDist(survey.NewDefinition("HM9.nds_top", "Board to bottom bracket non-drive side top."), board, bbShellNds, 325.5, 0.8, +1.64+12.75, "board to BB NDS top")
	m.ObservePlaneDist(survey.NewDefinition("HM9.ds_bot", "Board to bottom bracket drive side bottom."), board, bbShellDs, 299.0, 0.8, +1.00-13.50, "board to BB DS bottom")
	m.ObservePlaneDist(survey.NewDefinition("HM9.ds_top", "Board to bottom bracket drive side top."), board, bbShellDs, 326.0, 0.8, +1.00+13.50, "board to BB DS top")

	m.ObservePlaneDist(survey.NewDefinition("HM10.rear_nds_bot", "Height from the workshop board to the bottom edge of the non-drive-side rear axle bolt."), board, rearAxleNds, 364.0, 0.8, 0.00-rearNdsBoltRadiusMm, "board to rear NDS bolt bottom")
	m.ObservePlaneDist(survey.NewDefinition("HM10.rear_nds_top", "Height from the workshop board to the top edge of the non-drive-side rear axle bolt."), board, rearAxleNds, 383.0, 0.8, 0.00+rearNdsBoltRadiusMm, "board to rear NDS bolt top")
	m.ObservePlaneDist(survey.NewDefinition("HM10.front_nds_bot", "Height from the workshop board to the bottom edge of the non-drive-side front axle bolt."), board, frontAxleNds, 368.5, 0.8, +2.17-frontAxleBoltRadiusMm, "board to front NDS bolt bottom")
	m.ObservePlaneDist(survey.NewDefinition("HM10.front_nds_top", "Height from the workshop board to the top edge of the non-drive-side front axle bolt."), board, frontAxleNds, 377.0, 0.8, +2.17+frontAxleBoltRadiusMm, "board to front NDS bolt top")
	m.ObservePlaneDist(survey.NewDefinition("HM10.front_ds_bot", "Height from the workshop board to the bottom edge of the drive-side front axle bolt."), board, frontAxleDs, 368.0, 0.8, +2.50-frontAxleBoltRadiusMm, "board to front DS bolt bottom")
	m.ObservePlaneDist(survey.NewDefinition("HM10.front_ds_top", "Height from the workshop board to the top edge of the drive-side front axle bolt."), board, frontAxleDs, 376.5, 0.8, +2.50+frontAxleBoltRadiusMm, "board to front DS bolt top")

	// HM14 includes ~1.5° vertical-hang eyeball uncertainty on crank arms 100 mm below BB (~2.5 mm).
	m.ObservePlaneDist(survey.NewDefinition("HM14.nds_near", "Distance from the window glass to the near edge of the non-drive-side crank arm."), glass, crankArmNds, 795.0, 2.5, -crankNdsHalfWidthMm, "glass to NDS crank arm near edge")
	m.ObservePlaneDist(survey.NewDefinition("HM14.nds_far", "Distance from the window glass to the far edge of the non-drive-side crank arm."), glass, crankArmNds, 842.0, 2.5, +crankNdsHalfWidthMm, "glass to NDS crank arm far edge")
	m.ObservePlaneDist(survey.NewDefinition("HM14.ds_near", "Distance from the window glass to the near edge of the drive-side crank arm."), glass, crankArmDs, 799.0, 2.5, -crankDsHalfWidthMm, "glass to DS crank arm near edge")
	m.ObservePlaneDist(survey.NewDefinition("HM14.ds_far", "Distance from the window glass to the far edge of the drive-side crank arm."), glass, crankArmDs, 848.0, 2.5, +crankDsHalfWidthMm, "glass to DS crank arm far edge")

	m.ObservePlaneDist(survey.NewDefinition("HM20.ds_near", "Distance from the window glass to the near edge of the drive-side rear axle bore."), glass, rearAxleDs, 373.0, 0.8, -rearDsBoreRadiusMm, "glass to DS rear axle bore near")
	m.ObservePlaneDist(survey.NewDefinition("HM20.ds_far", "Distance from the window glass to the far edge of the drive-side rear axle bore."), glass, rearAxleDs, 379.0, 0.8, +rearDsBoreRadiusMm, "glass to DS rear axle bore far")
	m.ObservePlaneDist(survey.NewDefinition("HM20.nds_near", "Distance from the window glass to the near edge of the non-drive-side rear axle bolt."), glass, rearAxleNds, 361.5, 0.8, -rearNdsBoltRadiusMm, "glass to NDS rear axle bolt near")
	m.ObservePlaneDist(survey.NewDefinition("HM20.nds_far", "Distance from the window glass to the far edge of the non-drive-side rear axle bolt."), glass, rearAxleNds, 380.0, 0.8, +rearNdsBoltRadiusMm, "glass to NDS rear axle bolt far")

	// HM80 was reported to whole millimeters; 0.5 mm is the assumed survey sigma.
	m.ObserveDist(survey.NewDefinition("HM80", "Distance between the bare head tube faces."), htBot, htTop, 140.0, 0.5, 0, "bare head tube bottom face to top face")
	// The visible cup edge is harder to locate than the bare frame face.
	m.ObserveDist(survey.NewDefinition("HM81", "Distance from the lower cup bottom to the bare upper head tube face."), lowerCupBot, htTop, 151.0, 1.0, 0, "lower cup bottom to bare head tube top")
	m.ObserveDist(survey.NewDefinition("HM19", "Approximate straight-line distance from the front axle center to the bottom center of the lower headset cup on the static bike."), frontAxleC, lowerCupBot, 518.0, 4.0, 0, "rough unloaded fork diagonal (low weight)")
	m.ObserveAftTubeAngle(survey.NewDefinition("HM23", "Steering-axis angle above horizontal, measured with an angle gauge on the fork."), htBot, htTop, 66.58, 0.35, "Klein gauge on fork (mean of 66.6, 66.4, 66.6, 66.7)")
	// HM24.aft is excluded by name: its rim points read 14.5 mm apart where the
	// 50 mm head tube needs 20.1 mm, and the rear one is the misread, by about
	// 5.6 mm (docs/fit-audit/fenrir-measurements.md). It sits near the 3σ
	// blunder cut, so leaving it to the cut let unrelated readings decide it.
	m.AddObservation(survey.Observation{
		Definition: survey.NewDefinition("HM24.aft", "Board to head tube top aft/lowest rim point."), Measured: 960.0, Sigma: 1.5, Disabled: true,
		Note: "discarded: misread by about 5.6 mm against the head tube's rim geometry and HM24.fore",
		Eval: func(s *survey.Scene) (float64, error) {
			return s.Plane(board).SignedDistance(s.Point(htTopAftRim)), nil
		},
	})
	m.ObservePlaneDist(survey.NewDefinition("HM24.fore", "Board to head tube top fore/highest rim point (harder to read)."), board, htTopForeRim, 974.5, 1.5, 0, "board to HT top fore/highest rim point (harder to read)")
	m.ObservePlaneDist(survey.NewDefinition("HM26.cup", "Board to lower cup lowest point."), board, lowerCupAftRim, 814.0, 1.5, 0, "board to lower cup lowest point")
	m.ObservePlaneDist(survey.NewDefinition("HM26.ht_bot", "Board to head tube bottom lowest point."), board, htBotAftRim, 827.0, 1.5, 0, "board to HT bottom lowest point")

	m.ObservePlaneDist(survey.NewDefinition("HM31.nds", "Height from the workshop board to the saddle reference point, measured from the non-drive side."), board, brp, 1037.5, 1.2, +2.0, "board to BRP height NDS (R1=1037, R2=1038)")
	m.ObservePlaneDist(survey.NewDefinition("HM31.ds", "Height from the workshop board to the saddle reference point, measured from the drive side."), board, brp, 1040.0, 1.2, +1.4, "board to BRP height DS (R1=1040, R2=1040)")
	m.ObservePlaneDist(survey.NewDefinition("HM36.nds", "Repeated height from the workshop board to the saddle reference point, measured from the non-drive side."), board, brp, 1038.0, 1.2, +2.0, "board to BRP height NDS retake")
	m.ObservePlaneDist(survey.NewDefinition("HM36.ds", "Repeated height from the workshop board to the saddle reference point, measured from the drive side."), board, brp, 1040.0, 1.2, +1.4, "board to BRP height DS retake")

	m.ObservePlaneDist(survey.NewDefinition("HM32.r1", "Glass to saddle reference point R1."), glass, brp, 599.0, 2.0, 0, "glass to BRP R1")
	m.ObservePlaneDist(survey.NewDefinition("HM32.r2", "Glass to saddle reference point R2."), glass, brp, 600.0, 2.0, 0, "glass to BRP R2")
	m.ObservePlaneDist(survey.NewDefinition("HM32.r3", "Glass to saddle reference point R3."), glass, brp, 595.9, 2.0, 0, "glass to BRP R3")

	m.ObservePlaneDist(survey.NewDefinition("HM33.nds", "Glass to non-drive side saddle rear lobe."), glass, saddleLobeNds, 452.0, 1.2, 0, "glass to NDS saddle rear lobe")
	m.ObservePlaneDist(survey.NewDefinition("HM33.ds", "Glass to drive side saddle rear lobe."), glass, saddleLobeDs, 456.0, 1.2, 0, "glass to DS saddle rear lobe")

	m.ObserveDist(survey.NewDefinition("bench_tail_brp", "SQlab 610 bench tail-to-saddle reference point distance."), saddleTailC, brp, 147.0, 1.5, 0, "SQlab 610 bench tail-to-BRP distance")
	m.ObserveHeadingXY(survey.NewDefinition("HM38", "Klein static saddle rail angle."), saddleTailC, brp, 6.5, 0.8, "Klein static saddle rail angle")

	m.ObservePlaneDist(survey.NewDefinition("HM34", "Glass to saddle front tip."), glass, saddleTip, 733.0, 1.5, 0, "glass to saddle front tip")
	m.ObserveDist(survey.NewDefinition("HM37", "Saddle nose to saddle reference point."), brp, saddleTip, 134.0, 1.5, 0, "saddle nose to BRP")
	m.ObservePlaneDist(survey.NewDefinition("HM69", "Board to saddle tip."), board, saddleTip, 1039.0, 1.5, +1.0, "board to saddle tip")

	m.ObserveDist(survey.NewDefinition("HM40.nds", "Saddle reference point to left (non-drive side) handlebar grip mark."), brp, hbMarkNds, 752.0, 1.5, 0, "BRP to left (NDS) HB mark")
	m.ObserveDist(survey.NewDefinition("HM40.ds", "Saddle reference point to right (drive side) handlebar grip mark."), brp, hbMarkDs, 740.0, 1.5, 0, "BRP to right (DS) HB mark")
	m.ObserveElevation3D(survey.NewDefinition("HM41.ds", "Klein slope saddle reference point to right handlebar grip mark (spot check)."), brp, hbMarkDs, 2.3, 0.4, "Klein slope BRP to right HB mark (spot check)")
	m.ObserveElevation3D(survey.NewDefinition("HM41.nds", "Klein slope saddle reference point to left handlebar grip mark (spot check)."), brp, hbMarkNds, 3.3, 0.4, "Klein slope BRP to left HB mark (spot check)")
	m.ObserveElevation3D(survey.NewDefinition("HM42", "Slope of the line from the right grip mark to the left, measured with an angle gauge."), hbMarkDs, hbMarkNds, 1.2, 0.25, "Klein slope right-to-left HB marks")
	m.ObserveDist(survey.NewDefinition("HM43", "Handlebar grip mark to handlebar grip mark."), hbMarkNds, hbMarkDs, 660.0, 1.5, 0, "HB mark to HB mark")
	m.AddObservation(survey.Observation{
		Definition: survey.NewDefinition("HM44", "Distance from the saddle reference point to the midpoint between the grip marks."), Measured: 666.0, Sigma: 2.0, Disabled: true,
		Note: "discarded: mid-air center-plane projection shorter than 668.8 mm horizontal span",
		Eval: func(s *survey.Scene) (float64, error) {
			return s.Point(brp).DistanceTo(s.Point(hbMarksMid)), nil
		},
	})
	m.ObservePlaneDist(survey.NewDefinition("HM45.nds", "Glass to left (non-drive side) handlebar grip mark."), glass, hbMarkNds, 1271.0, 1.5, 0, "glass to left (NDS) HB mark")
	m.ObservePlaneDist(survey.NewDefinition("HM45.ds", "Glass to right (drive side) handlebar grip mark."), glass, hbMarkDs, 1265.0, 1.5, 0, "glass to right (DS) HB mark")

	evalCrossLevelDist := func(s *survey.Scene, ptName survey.PointRef) float64 {
		pt := s.Point(ptName)
		base := s.Plane(board).SignedDistance(pt) - levelHeightMm
		return base - pose.DeflectionOverSpan(pt.Z(), pose.Deg(s.Param(crossLevelRollDeg)))
	}
	m.AddObservation(survey.Observation{
		Definition: survey.NewDefinition("cross_level_wobble_prior", "Estimated side-to-side tilt of the level laid across the workshop board."), Measured: 0.0, Sigma: 1.0, IsAngle: true, IsPrior: true,
		Note: "57 mm cross-level wobble prior",
		Eval: func(s *survey.Scene) (float64, error) { return s.Param(crossLevelRollDeg), nil },
	})
	m.AddObservation(survey.Observation{
		Definition: survey.NewDefinition("HM47.nds", "Height from the top of the crosswise level to the mark on top of the non-drive-side grip."), Measured: 1030.0, Sigma: 2.5,
		Note: "57 mm cross-level top to left HB grip top (sighted by eye)",
		Eval: func(s *survey.Scene) (float64, error) { return evalCrossLevelDist(s, hbMarkNds), nil },
	})
	m.AddObservation(survey.Observation{
		Definition: survey.NewDefinition("HM47.ds", "Height from the top of the crosswise level to the mark on top of the drive-side grip."), Measured: 1010.0, Sigma: 2.5,
		Note: "57 mm cross-level top to right HB grip top (sighted by eye)",
		Eval: func(s *survey.Scene) (float64, error) { return evalCrossLevelDist(s, hbMarkDs), nil },
	})
	m.AddObservation(survey.Observation{
		Definition: survey.NewDefinition("HM52.nds", "57 mm cross-level top to left bar underside (9 cm out)."), Measured: 952.0, Sigma: 1.5,
		Note: "57 mm cross-level top to left bar underside (9 cm out)",
		Eval: func(s *survey.Scene) (float64, error) {
			return evalCrossLevelDist(s, bar90Nds) - barClampRadiusMm, nil
		},
	})
	m.AddObservation(survey.Observation{
		Definition: survey.NewDefinition("HM52.ds", "57 mm cross-level top to right bar underside (9 cm out)."), Measured: 950.0, Sigma: 1.5,
		Note: "57 mm cross-level top to right bar underside (9 cm out)",
		Eval: func(s *survey.Scene) (float64, error) {
			return evalCrossLevelDist(s, bar90Ds) - barClampRadiusMm, nil
		},
	})

	m.ObserveDist(survey.NewDefinition("HM49.ds_far", "Distance from the saddle reference point to the far surface of the handlebar, 30 mm from the clamp center on the drive side."), brp, bar30Ds, 740.5, 1.2, +barClampRadiusMm, "BRP to right bar far edge")
	m.ObserveDist(survey.NewDefinition("HM49.ds_near", "Distance from the saddle reference point to the near surface of the handlebar, 30 mm from the clamp center on the drive side."), brp, bar30Ds, 709.5, 1.2, -barClampRadiusMm, "BRP to right bar near edge")
	m.ObserveDist(survey.NewDefinition("HM49.nds_far", "Distance from the saddle reference point to the far surface of the handlebar, 30 mm from the clamp center on the non-drive side."), brp, bar30Nds, 740.5, 1.2, +barClampRadiusMm, "BRP to left bar far edge")
	m.ObserveDist(survey.NewDefinition("HM49.nds_near", "Distance from the saddle reference point to the near surface of the handlebar, 30 mm from the clamp center on the non-drive side."), brp, bar30Nds, 719.5, 1.2, -barClampRadiusMm, "BRP to left bar near edge (21 mm span anomaly)")

	m.ObserveDist(survey.NewDefinition("HM50.nds", "Non-drive side front axle bolt top to bar underside."), frontAxleTopNds, bar90Nds, 664.3, 1.0, -barClampRadiusMm, "NDS front axle bolt top to bar underside")
	m.ObserveDist(survey.NewDefinition("HM50.ds", "Drive side front axle bolt top to bar underside."), frontAxleTopDs, bar90Ds, 665.0, 1.0, -barClampRadiusMm, "DS front axle bolt top to bar underside")

	m.ObserveDist(survey.NewDefinition("HM53.nds_near", "Non-drive side wheelbase rear bolt front to front bolt near."), rearAxleNds, frontAxleNds, 1151.0, 1.2, -rearNdsBoltRadiusMm-frontAxleBoltRadiusMm, "NDS wheelbase rear bolt front to front bolt near")
	m.ObserveDist(survey.NewDefinition("HM53.nds_far", "Non-drive side wheelbase rear bolt front to front bolt far."), rearAxleNds, frontAxleNds, 1159.0, 1.2, -rearNdsBoltRadiusMm+frontAxleBoltRadiusMm, "NDS wheelbase rear bolt front to front bolt far")
	m.ObserveDist(survey.NewDefinition("HM54.ds_near", "Drive side wheelbase rear center to front bolt near."), rearAxleDs, frontAxleDs, 1155.0, 2.0, -frontAxleBoltRadiusMm, "DS wheelbase rear center to front bolt near")
	m.ObserveDist(survey.NewDefinition("HM54.ds_far", "Drive side wheelbase rear center to front bolt far."), rearAxleDs, frontAxleDs, 1163.0, 2.0, +frontAxleBoltRadiusMm, "DS wheelbase rear center to front bolt far")

	m.AddObservation(survey.Observation{
		Definition: survey.NewDefinition("string_sag_prior", "Estimated downward droop at the midpoint of the string between the two grip marks."), Measured: 1.5, Sigma: 1.5, IsPrior: true,
		Note: "HB string midpoint sag prior (0–3 mm)",
		Eval: func(s *survey.Scene) (float64, error) { return s.Param(hbStringSagMm), nil },
	})
	m.ObservePlaneDist(survey.NewDefinition("HM58.nds", "Board + 57 mm long level (1020+57) to handlebar grip string left."), board, hbStringMid, 1077.0, 2.0, 0, "board + 57 mm long level (1020+57) to HB string left")
	m.ObservePlaneDist(survey.NewDefinition("HM58.ds", "Board + 57 mm long level (1015+57) to handlebar grip string right."), board, hbStringMid, 1072.0, 2.0, 0, "board + 57 mm long level (1015+57) to HB string right")
	m.ObserveDist(survey.NewDefinition("HM61", "Saddle reference point to handlebar grip string midpoint."), brp, hbStringMid, 667.0, 1.5, 0, "BRP to HB string midpoint")
	m.AddObservation(survey.Observation{
		Definition: survey.NewDefinition("HM62", "Bar underside near clamp vertically up to handlebar grip string."), Measured: 66.5, Sigma: 1.2,
		Note: "bar underside near clamp vertically up to HB string",
		Eval: func(s *survey.Scene) (float64, error) {
			return s.Point(hbStringMid).Y() - (s.Point(barClamp).Y() - barClampRadiusMm), nil
		},
	})

	m.ObserveDist(survey.NewDefinition("HM59.nds", "Saddle reference point to left bar front + 25.6 mm T-square."), brp, bar30Nds, 765.0, 1.2, +barClampRadiusMm+tSquareWidthMm, "BRP to left bar front + 25.6 mm T-square")
	m.ObserveDist(survey.NewDefinition("HM59.ds", "Saddle reference point to right bar front + 25.6 mm T-square."), brp, bar30Ds, 766.0, 1.2, +barClampRadiusMm+tSquareWidthMm, "BRP to right bar front + 25.6 mm T-square")

	leftBarNear := survey.NewDefinition("HM63.nds_near", "Distance from the saddle tip to the near surface of the handlebar, 30 mm from the clamp center on the non-drive side.")
	m.ObserveDist(leftBarNear, saddleTip, bar30S2Nds, 575.0, 1.0, -barClampRadiusMm, "saddle tip to left bar near")
	m.ObserveDist(survey.NewDefinition("HM63.nds_far", "Distance from the saddle tip to the far surface of the handlebar, 30 mm from the clamp center on the non-drive side."), saddleTip, bar30S2Nds, 606.6, 1.0, +barClampRadiusMm, "saddle tip to left bar far")
	m.ObserveDist(survey.NewDefinition("HM63.ds_near", "Distance from the saddle tip to the near surface of the handlebar, 30 mm from the clamp center on the drive side."), saddleTip, bar30S2Ds, 576.0, 1.0, -barClampRadiusMm, "saddle tip to right bar near")
	m.ObserveDist(survey.NewDefinition("HM63.ds_far", "Distance from the saddle tip to the far surface of the handlebar, 30 mm from the clamp center on the drive side."), saddleTip, bar30S2Ds, 607.0, 1.0, +barClampRadiusMm, "saddle tip to right bar far")
	m.ObserveDist(survey.NewDefinition("HM66", "Repeated distance from the saddle tip to the near surface of the bar on the non-drive side."), saddleTip, bar30S2Nds, 575.0, 1.0, -barClampRadiusMm, "Repeat of HM63.nds_near.", leftBarNear)

	m.ObserveDist(survey.NewDefinition("HM64.nds", "Saddle tip to left handlebar grip mark."), saddleTip, hbMarkS2Nds, 626.0, 1.2, 0, "saddle tip to left HB mark")
	m.ObserveDist(survey.NewDefinition("HM64.ds", "Saddle tip to right handlebar grip mark (initial)."), saddleTip, hbMarkS2Ds, 620.0, 1.2, 0, "saddle tip to right HB mark (initial)")
	m.ObserveDist(survey.NewDefinition("HM67", "Handlebar grip mark to handlebar grip mark retake."), hbMarkS2Nds, hbMarkS2Ds, 660.0, 1.2, 0, "HB mark to HB mark retake")
	m.ObserveDist(survey.NewDefinition("HM68.nds", "Saddle tip to left handlebar grip mark retake."), saddleTip, hbMarkS2Nds, 627.0, 1.2, 0, "saddle tip to left HB mark retake")
	m.ObserveDist(survey.NewDefinition("HM68.ds", "Saddle tip to right handlebar grip mark retake."), saddleTip, hbMarkS2Ds, 625.0, 1.2, 0, "saddle tip to right HB mark retake")

	m.ObserveDist(survey.NewDefinition("HM70", "Direct chainstay bottom bracket center to rear axle center."), bb, rearAxleC, 450.0, 1.5, 0, "direct chainstay BB center to rear axle center, both centers sighted by eye")

	// The long level (HM48: 57 mm tall) rests on the board, whose plane in this
	// survey is the level's resting line: warp is the shim gap under it. Its
	// top is 57 mm over the plane plus a shared offset, which absorbs any
	// tape-on-level reading offset, plus how much a later placement sits
	// higher than the HM71 one. It lay just outside the chainstays.
	const levelSideZMm = 80.0
	levelTopY := func(s *survey.Scene, x, z float64, placement *survey.ParamRef) float64 {
		top := levelHeightMm + s.Param(levelOffsetMm) - s.Plane(board).SignedDistance(survey.NewPoint3(x, 0, z))
		if placement != nil {
			top += s.Param(*placement)
		}
		return top
	}
	type levelReading struct {
		id, desc  string
		pt        survey.PointRef
		mm, sigma float64
		z         float64
		placement *survey.ParamRef
	}
	for _, r := range []levelReading{
		{"HM71", "Axle-to-axle level top to seat tube top center.", stTop, 726.0, 1.2, -levelSideZMm, nil},
		{"HM72", "Axle-to-axle level top to bottom bracket center (low confidence ±2 mm).", bb, 256.0, 2.0, -levelSideZMm, nil},
		{"HM74", "Axle-to-axle level top to rear axle center (low confidence ±2 mm).", rearAxleC, 318.0, 2.0, -levelSideZMm, nil},
		{"HM77.nds_fore", "Non-drive-side level top to the front of the seat tube collar.", stTopForeRim, 730.0, 1.5, -levelSideZMm, &level77NdsMm},
		{"HM77.nds_aft", "Non-drive-side level top to the rear of the seat tube collar.", stTopAftRim, 721.0, 1.5, -levelSideZMm, &level77NdsMm},
		{"HM77.ds_fore", "Drive-side level top to the front of the seat tube collar.", stTopForeRim, 729.0, 1.5, +levelSideZMm, &level77DsMm},
		{"HM77.ds_aft", "Drive-side level top to the rear of the seat tube collar.", stTopAftRim, 720.0, 1.5, +levelSideZMm, &level77DsMm},
		// HM79 is assumed to share HM77's placement on each side. Each side
		// averages two readings to the BB's axial circles.
		{"HM79.nds", "Non-drive-side level top to the BB center, averaged from its axial circles.", bb, 257.0, 1.2, -levelSideZMm, &level77NdsMm},
		{"HM79.ds", "Drive-side level top to the BB center, averaged from its axial circles.", bb, 255.0, 1.2, +levelSideZMm, &level77DsMm},
	} {
		m.AddObservation(survey.Observation{
			Definition: survey.NewDefinition(r.id, r.desc), Measured: r.mm, Sigma: r.sigma,
			Note: "long level top to landmark, sighted horizontally",
			Eval: func(s *survey.Scene) (float64, error) {
				pt := s.Point(r.pt)
				return pt.Y() - levelTopY(s, pt.X(), r.z, r.placement), nil
			},
		})
	}
	// Placing the level again, on either side, is assumed to land within
	// 0.5 mm of the HM71 placement.
	for _, p := range []struct {
		id, desc string
		param    survey.ParamRef
	}{
		{"level77_nds_prior", "Assumed extra height of the level's HM77 non-drive-side placement over its HM71 placement.", level77NdsMm},
		{"level77_ds_prior", "Assumed extra height of the level's HM77 drive-side placement over its HM71 placement.", level77DsMm},
	} {
		m.ObserveParam(survey.NewDefinition(p.id, p.desc), p.param, 0, 0.5, false, "level re-placed; assumed within 0.5 mm")
	}
	m.MarkAssumption("level77_nds_prior", "level77_ds_prior")

	// HM78: board to the front of the seat tube top. The warp there is
	// interpolated between the gaps under the saddle (HM35) and at the BB
	// (HM9): 1.84 mm on the non-drive side, 1.23 mm on the drive side.
	m.ObservePlaneDist(survey.NewDefinition("HM78.nds", "Height from the board to the front of the seat tube top, non-drive side."), board, stTopForeRim, 788.0, 1.5, +1.84, "board to seat tube top front, NDS")
	m.ObservePlaneDist(survey.NewDefinition("HM78.ds", "Height from the board to the front of the seat tube top, drive side."), board, stTopForeRim, 787.0, 1.5, +1.23, "board to seat tube top front, DS")

	m.ObservePlaneDist(survey.NewDefinition("HM73.aft", "Glass to seat tube top aft edge."), glass, stTopAftRim, 662.0, 1.5, 0, "glass to seat tube top aft edge")
	m.ObservePlaneDist(survey.NewDefinition("HM73.fore", "Glass to seat tube top fore edge."), glass, stTopForeRim, 694.0, 1.5, 0, "glass to seat tube top fore edge")

	// HM75 (saddle tip to head tube bottom aft rim, 576 mm) is excluded: it put
	// the head tube about 6 mm forward of what the fork, wheelbase, and direct
	// chainstay allow, and Matt judged it a likely misread (2026-11-30). The
	// bottom rim's aft point is hard to sight at the down tube junction.
	m.ObserveDist(survey.NewDefinition("HM76.fore", "Head tube top aft rim to seat tube top fore rim."), htTopAftRim, stTopForeRim, 538.0, 1.0, 0, "HT top aft rim to seat tube top fore rim")
	m.ObserveDist(survey.NewDefinition("HM76.aft", "Head tube top aft rim to seat tube top aft rim."), htTopAftRim, stTopAftRim, 572.0, 1.0, 0, "HT top aft rim to seat tube top aft rim")

	// 2026-12-05, with the saddle slid forward (HM87–HM92). The cap's height
	// adds the upper headset (HM84), the stem's steerer clamp (HM85), and the
	// spacers and cap above the stem (HM87); the hex socket's depth is unknown.
	// The Drop Best's 43 mm clamp ran from the rails' −30 mark to +13 at the
	// surveyed position, so HM88's front edge at +8 is a 5 mm slide forward.
	m.ObserveParam(survey.NewDefinition("HM87", "Stack from the head tube's top face to the top cap's hex socket: upper headset, stem clamp, spacers and cap."), capHeightMm, 7.11+41.11+34.0, 1.5, false, "HM84 7.11 + HM85 41.11 + HM87 34 mm")
	m.ObserveParam(survey.NewDefinition("HM88", "Saddle slide forward from the surveyed position, from the Drop Best clamp's front edge on the rail marks."), saddleSlideMm, 13.0-8.0, 1.0, false, "front edge at +8 against +13 at the surveyed position")
	m.ObserveDist(survey.NewDefinition("HM89", "Saddle tip to top cap center, saddle slid forward."), saddleTipSlid, capCenter, 455.0, 1.5, 0, "tape tab in the cap's hex socket, sighted above the saddle tip")
	m.ObserveDist(survey.NewDefinition("HM90", "Top cap center to the near surface of the handlebar just beside the stem clamp."), capCenter, barBesideStem, 115.0, 3.5, -barClampRadiusMm, "shortest distance; lateral station assumed, see barBesideStemLateralMm")
	m.ObserveDist(survey.NewDefinition("HM91", "Seat clamp top center to top cap center."), seatClampTop, capCenter, 580.0, 2.0, 0, "seat tube center at the top of the seat clamp to the cap's hex socket")
	m.ObserveDelta(survey.NewDefinition("HM92", "Horizontal distance from the saddle reference point to the top cap center, saddle slid forward."), survey.AxisX, brpSlid, capCenter, 589.0, 2.0, 0, "BRP to top cap center, horizontal")

	// --- Derived 2D Center-Plane Outputs (StaticWorld, z = 0, unsteered) ---
	m.OutputPointXY(survey.NewDefinition("brp_static", brp.Description()+" on the static bike"), brp)
	m.OutputPointXY(survey.NewDefinition("hb_static", hbRef.Description()+" on the static bike"), hbRef)
	m.OutputPointXY(survey.NewDefinition("bar_clamp_static", barClamp.Description()+" on the static bike"), barClamp)
	m.OutputDelta(survey.NewDefinition("clamp_to_hb.dx", "Horizontal offset from the stem’s handlebar clamp center to the grip reference point. Negative means the grip is behind the clamp."), survey.AxisX, barClamp, hbRef)
	m.OutputDelta(survey.NewDefinition("clamp_to_hb.dy", "Vertical offset from the stem’s handlebar clamp center to the grip reference point. Positive means the grip is higher."), survey.AxisY, barClamp, hbRef)
	m.OutputDist(survey.NewDefinition("clamp_to_hb.len", "Straight-line distance in side view from the handlebar clamp center to the grip reference point."), barClamp, hbRef)

	m.OutputDelta(survey.NewDefinition("reach_static", "Horizontal distance from the bottom bracket to the center of the head tube’s top face on the static bike."), survey.AxisX, bb, htTop)
	m.OutputDelta(survey.NewDefinition("stack_static", "Height of the head tube’s top center above the bottom bracket on the static bike."), survey.AxisY, bb, htTop)
	m.OutputAftTubeAngle(survey.NewDefinition("hta_static", "Angle of the head tube above horizontal on the static bike."), htBot, htTop)
	m.OutputDist(survey.NewDefinition("ht_length", "Distance between the centers of the head tube’s top and bottom faces."), htBot, htTop)
	m.OutputPointXY(survey.NewDefinition("ht_bot_static", htBot.Description()+" on the static bike"), htBot)
	m.OutputParam(survey.NewDefinition("lower_cup_projection", lowerCupProjectionMm.Description()), "mm", lowerCupProjectionMm)
	m.OutputPointXY(survey.NewDefinition("lower_cup_bot_static", lowerCupBot.Description()+" on the static bike"), lowerCupBot)
	m.OutputPointXY(survey.NewDefinition("st_top_static", stTop.Description()+" on the static bike"), stTop)
	m.OutputAftTubeAngle(survey.NewDefinition("sta_static", "Angle above horizontal of the line from the bottom bracket to the seat tube’s top center on the static bike."), bb, stTop)

	m.OutputDelta(survey.NewDefinition("bb_drop", "Height of the rear axle center above the bottom bracket center."), survey.AxisY, bb, rearAxleC)
	m.OutputDist(survey.NewDefinition("chainstay", "Straight-line distance from the bottom bracket center to the rear axle center."), bb, rearAxleC)
	m.OutputDelta(survey.NewDefinition("rear_center", "Horizontal distance from the rear axle center to the bottom bracket."), survey.AxisX, rearAxleC, bb)
	m.OutputDelta(survey.NewDefinition("front_center", "Horizontal distance from the bottom bracket to the front axle center."), survey.AxisX, bb, frontAxleC)
	m.OutputDist(survey.NewDefinition("wheelbase", "Distance between the front and rear axle centers."), rearAxleC, frontAxleC)
	if mode != FrameFree {
		m.OutputParam(survey.NewDefinition("fork_a2c", "Static fork length measured parallel to the steering axis from the crown race seat to axle height along that axis."), "mm", forkA2cMm)
	}
	m.OutputParam(survey.NewDefinition("long_level_offset", "How far readings from the long level's top sit above what its 57 mm height over the board plane predicts. Positive means the readings start higher."), "mm", levelOffsetMm)

	// Manufacturer figures and estimates, never suggested for retaking.
	m.MarkAssumption("cross_level_wobble_prior", "string_sag_prior")

	// Centers nobody can touch, offered as endpoints for suggested readings.
	m.MarkIndirect(bb, "the BB axle hides it; read to both sides, such as the BB cups or crank arms, and let the survey combine them", bbShellNds, bbShellDs, crankArmNds, crankArmDs)
	m.MarkIndirect(rearAxleC, "between the axle ends; read to each end and let the survey combine them", rearAxleNds, rearAxleDs)
	m.MarkIndirect(frontAxleC, "between the axle ends; read to each end and let the survey combine them", frontAxleNds, frontAxleDs)

	// Readings Matt and the agent judged impractical.
	for _, p := range []survey.PointRef{brp, saddleTip, saddleLobeDs, saddleLobeNds, saddleTailC} {
		m.RuleOutPoint(p, "saddle removed after Phase 3 (2026-11-30)")
	}
	for _, axle := range []survey.PointRef{rearAxleNds, rearAxleDs, rearAxleC} {
		for _, ht := range []survey.PointRef{htTopAftRim, htTopForeRim, htBotAftRim, lowerCupBot, lowerCupAftRim} {
			m.RuleOutPair(axle, ht, "frame in the way: the axle ends are outboard and the head tube is on the center plane (2026-11-30)")
		}
	}

	// Needed precision: the 1σ each output needs for the decision it feeds.
	// Mostly the per-fact precisions in docs/fit-audit/fenrir-measurements.md.
	for _, need := range []struct {
		ids   []string
		sigma float64
		why   string
	}{
		{[]string{"brp_static.x", "brp_static.y", "hb_static.x", "hb_static.y"}, 2.0, "plan: static BRP and HB to ±2 mm"},
		{[]string{"bar_clamp_static.y", "clamp_to_hb.dx", "clamp_to_hb.dy"}, 1.5, "plan: bar clamp to ±1.5 mm for the clamp-to-HB vector"},
		{[]string{"bar_clamp_static.x"}, 2.0, "Phase 5 cockpit check compares predicted and measured clamp; the clamp-to-HB vector is measured relative (Matt, 2026-11-30)"},
		{[]string{"bb_drop", "chainstay"}, 1.0, "plan: BB position and BB to each axle to ±1 mm"},
		{[]string{"rear_center", "stack_static"}, 1.5, "plan: BB to rear axle and head tube position to ±1.5 mm"},
		{[]string{"reach_static"}, 2.0, "frame check and Phase 5 cockpit check; Matt accepts 2–3 mm for the frame (2026-11-30)"},
		{[]string{"front_center", "wheelbase"}, 2.0, "frame-model check only; Matt accepts the front end's 2–3 mm difference from the catalog (2026-11-30)"},
		{[]string{"st_top_static.y"}, 1.0, "Phase 4 saddle prediction needs the seat tube top to ±1 mm"},
		{[]string{"st_top_static.x"}, 2.0, "Phase 4 saddle prediction fore-aft, where the plan wants BRP to ±2 mm (Matt, 2026-11-30)"},
	} {
		for _, id := range need.ids {
			m.NeedPrecision(id, need.sigma, need.why)
		}
	}
	if mode != FrameFree {
		m.NeedPrecision("fork_a2c", 1.5, "plan: fork static A2C to ±1.5 mm")
	}
	// Front center and wheelbase only check the frame model against the
	// catalog chart; no fit target depends on them, so readings that narrow
	// them earn no gain.
	m.MarkCheckOnly("front_center", "wheelbase")
	m.OutputParam(survey.NewDefinition("glass_bb_offset", "Signed offset of the workshop window plane from the bottom bracket along the window’s normal."), "mm", glassOffsetMm)
	m.OutputParam(survey.NewDefinition("glass_yaw", "Angle of the workshop window in plan view relative to a plane square to the bicycle."), "deg", glassYawDeg)
	m.OutputParam(survey.NewDefinition("steer_s1_right", "Steering angle during the first measurement session, positive to the rider’s right."), "deg", steerRightS1Deg)
	m.OutputParam(survey.NewDefinition("steer_s2_right", "Steering angle during the second measurement session, positive to the rider’s right."), "deg", steerRightS2Deg)

	return m
}
