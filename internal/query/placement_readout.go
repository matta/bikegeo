// CLI JSON wire adapters for core geometry, bound status, and bike placement
// types so Layers 0-3 remain free of wire serialization tags and negative zero
// normalizes to 0 at the JSON boundary.

package query

import (
	"errors"
	"fmt"
	"math"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// normalizeZero converts IEEE 754 negative zero (-0.0) to +0.0 so JSON
// readouts emit 0 rather than -0. Non-finite values are left untouched so
// encoding/json rejects them.
func normalizeZero(v float64) float64 {
	if v == 0 {
		return 0
	}
	return v
}

func normalizeDeg(v pose.Deg) pose.Deg {
	if v == 0 {
		return 0
	}
	return v
}

type pointJSON struct {
	XMm float64 `json:"x_mm"`
	YMm float64 `json:"y_mm"`
}

func marshalPoint(p pose.Point) pointJSON {
	return pointJSON{
		XMm: normalizeZero(p.X()),
		YMm: normalizeZero(p.Y()),
	}
}

func marshalVector(v pose.Vector) pointJSON {
	return pointJSON{
		XMm: normalizeZero(v.X()),
		YMm: normalizeZero(v.Y()),
	}
}

type poseJSON struct {
	Origin     pointJSON `json:"origin"`
	HeadingDeg pose.Deg  `json:"heading_deg"`
}

func marshalPose(p pose.Pose) poseJSON {
	return poseJSON{
		Origin:     marshalPoint(p.Origin()),
		HeadingDeg: normalizeDeg(p.HeadingDeg()),
	}
}

type boundStatusJSON struct {
	Field     bounds.InputField `json:"field"`
	ValueMm   float64           `json:"value_mm"`
	MinMm     *float64          `json:"min_mm,omitempty"`
	MaxMm     *float64          `json:"max_mm,omitempty"`
	MinSource string            `json:"min_source,omitempty"`
	MaxSource string            `json:"max_source,omitempty"`
}

// marshalBoundStatus validates b and encodes it for snake_case JSON, omitting
// -Inf min_mm/min_source and +Inf max_mm/max_source rather than emitting null.
func marshalBoundStatus(b bounds.BoundStatus) (boundStatusJSON, error) {
	if b.Field == "" {
		return boundStatusJSON{}, errors.New("query: BoundStatus.Field must not be empty")
	}
	rng, err := bounds.NewBoundedRange(b.Min, b.Max, b.MinSource, b.MaxSource)
	if err != nil {
		return boundStatusJSON{}, fmt.Errorf("query: invalid BoundStatus bounds: %w", err)
	}
	if _, err := rng.Bind(b.Field, b.Value); err != nil {
		return boundStatusJSON{}, fmt.Errorf("query: invalid BoundStatus value: %w", err)
	}
	var minPtr, maxPtr *float64
	minSrc, maxSrc := b.MinSource, b.MaxSource
	if math.IsInf(b.Min, -1) {
		minSrc = ""
	} else {
		v := normalizeZero(b.Min)
		minPtr = &v
	}
	if math.IsInf(b.Max, 1) {
		maxSrc = ""
	} else {
		v := normalizeZero(b.Max)
		maxPtr = &v
	}
	return boundStatusJSON{
		Field:     b.Field,
		ValueMm:   normalizeZero(b.Value),
		MinMm:     minPtr,
		MaxMm:     maxPtr,
		MinSource: minSrc,
		MaxSource: maxSrc,
	}, nil
}

type fittedSettingsJSON struct {
	ForkA2cMm     float64  `json:"fork_a2c_mm"`
	LowerCupMm    float64  `json:"lower_cup_mm"`
	SagPct        float64  `json:"sag_pct"`
	WheelRadiusMm float64  `json:"wheel_radius_mm"`
	PostInsertMm  float64  `json:"post_insert_mm"`
	RailOffsetMm  float64  `json:"rail_offset_mm"`
	RailPitchDeg  pose.Deg `json:"rail_pitch_deg"`
	SpacersMm     float64  `json:"spacers_mm"`
	StemLengthMm  float64  `json:"stem_length_mm"`
	StemAngleDeg  pose.Deg `json:"stem_angle_deg"`
}

func marshalFittedSettings(s assembly.FittedSettings) fittedSettingsJSON {
	return fittedSettingsJSON{
		ForkA2cMm:     normalizeZero(s.ForkA2cMm),
		LowerCupMm:    normalizeZero(s.LowerCupMm),
		SagPct:        normalizeZero(s.SagPct),
		WheelRadiusMm: normalizeZero(s.WheelRadiusMm),
		PostInsertMm:  normalizeZero(s.PostInsertMm),
		RailOffsetMm:  normalizeZero(s.RailOffsetMm),
		RailPitchDeg:  normalizeDeg(s.RailPitchDeg),
		SpacersMm:     normalizeZero(s.SpacersMm),
		StemLengthMm:  normalizeZero(s.StemLengthMm),
		StemAngleDeg:  normalizeDeg(s.StemAngleDeg),
	}
}

type framesetPlacementJSON struct {
	BB               poseJSON `json:"bb"`
	RearAxle         poseJSON `json:"rear_axle"`
	RearTireContact  poseJSON `json:"rear_tire_contact"`
	SeatAxis         poseJSON `json:"seat_axis"`
	SeatTubeTop      poseJSON `json:"seat_tube_top"`
	HeadTubeTop      poseJSON `json:"head_tube_top"`
	HeadTubeBottom   poseJSON `json:"head_tube_bottom"`
	LowerCupBottom   poseJSON `json:"lower_cup_bottom"`
	ForkSteererBase  poseJSON `json:"fork_steerer_base"`
	FrontAxle        poseJSON `json:"front_axle"`
	FrontTireContact poseJSON `json:"front_tire_contact"`
	EffectiveA2cMm   float64  `json:"effective_a2c_mm"`
	ForkRakeMm       float64  `json:"fork_rake_mm"`
	WheelRadiusMm    float64  `json:"wheel_radius_mm"`
}

func marshalFramesetPlacement(f assembly.FramesetPlacement) framesetPlacementJSON {
	return framesetPlacementJSON{
		BB:               marshalPose(f.BB),
		RearAxle:         marshalPose(f.RearAxle),
		RearTireContact:  marshalPose(f.RearTireContact),
		SeatAxis:         marshalPose(f.SeatAxis),
		SeatTubeTop:      marshalPose(f.SeatTubeTop),
		HeadTubeTop:      marshalPose(f.HeadTubeTop),
		HeadTubeBottom:   marshalPose(f.HeadTubeBottom),
		LowerCupBottom:   marshalPose(f.LowerCupBottom),
		ForkSteererBase:  marshalPose(f.ForkSteererBase),
		FrontAxle:        marshalPose(f.FrontAxle),
		FrontTireContact: marshalPose(f.FrontTireContact),
		EffectiveA2cMm:   normalizeZero(f.EffectiveA2cMm),
		ForkRakeMm:       normalizeZero(f.ForkRakeMm),
		WheelRadiusMm:    normalizeZero(f.WheelRadiusMm),
	}
}

type seatpostPlacementJSON struct {
	SeatTubeTop poseJSON `json:"seat_tube_top"`
	ShaftTop    poseJSON `json:"shaft_top"`
	RailPivot   poseJSON `json:"rail_pivot"`
	ExposedMm   float64  `json:"exposed_mm"`
}

func marshalSeatpostPlacement(s parts.SeatpostPlacement) seatpostPlacementJSON {
	return seatpostPlacementJSON{
		SeatTubeTop: marshalPose(s.SeatTubeTop),
		ShaftTop:    marshalPose(s.ShaftTop),
		RailPivot:   marshalPose(s.RailPivot),
		ExposedMm:   normalizeZero(s.ExposedMm),
	}
}

type saddlePlacementJSON struct {
	RailPivot  poseJSON `json:"rail_pivot"`
	RailClamp  poseJSON `json:"rail_clamp"`
	RailCenter poseJSON `json:"rail_center"`
	BRP        poseJSON `json:"brp"`
	SitBones   poseJSON `json:"sit_bones"`
}

func marshalSaddlePlacement(s parts.SaddlePlacement) saddlePlacementJSON {
	return saddlePlacementJSON{
		RailPivot:  marshalPose(s.RailPivot),
		RailClamp:  marshalPose(s.RailClamp),
		RailCenter: marshalPose(s.RailCenter),
		BRP:        marshalPose(s.BRP),
		SitBones:   marshalPose(s.SitBones),
	}
}

type stemPlacementJSON struct {
	HeadTubeTop  poseJSON `json:"head_tube_top"`
	CoverTop     poseJSON `json:"cover_top"`
	SpacerTop    poseJSON `json:"spacer_top"`
	SteererClamp poseJSON `json:"steerer_clamp"`
	BarClamp     poseJSON `json:"bar_clamp"`
}

func marshalStemPlacement(s parts.StemPlacement) stemPlacementJSON {
	return stemPlacementJSON{
		HeadTubeTop:  marshalPose(s.HeadTubeTop),
		CoverTop:     marshalPose(s.CoverTop),
		SpacerTop:    marshalPose(s.SpacerTop),
		SteererClamp: marshalPose(s.SteererClamp),
		BarClamp:     marshalPose(s.BarClamp),
	}
}

type handlebarPlacementJSON struct {
	BarClamp  poseJSON `json:"bar_clamp"`
	BarCenter poseJSON `json:"bar_center"`
	HandGrip  poseJSON `json:"hand_grip"`
}

func marshalHandlebarPlacement(h parts.HandlebarPlacement) handlebarPlacementJSON {
	return handlebarPlacementJSON{
		BarClamp:  marshalPose(h.BarClamp),
		BarCenter: marshalPose(h.BarCenter),
		HandGrip:  marshalPose(h.HandGrip),
	}
}

type buildBoundsJSON struct {
	SeatpostInsertion boundStatusJSON `json:"seatpost_insertion"`
	SaddleRailOffset  boundStatusJSON `json:"saddle_rail_offset"`
	StemSpacers       boundStatusJSON `json:"stem_spacers"`
}

func marshalBuildBounds(b assembly.BuildBounds) (buildBoundsJSON, error) {
	seatpost, err := marshalBoundStatus(b.SeatpostInsertion)
	if err != nil {
		return buildBoundsJSON{}, err
	}
	rail, err := marshalBoundStatus(b.SaddleRailOffset)
	if err != nil {
		return buildBoundsJSON{}, err
	}
	spacers, err := marshalBoundStatus(b.StemSpacers)
	if err != nil {
		return buildBoundsJSON{}, err
	}
	return buildBoundsJSON{
		SeatpostInsertion: seatpost,
		SaddleRailOffset:  rail,
		StemSpacers:       spacers,
	}, nil
}

type buildSummaryJSON struct {
	PitchDeg             pose.Deg `json:"pitch_deg"`
	LeveledHeadTubeDeg   pose.Deg `json:"leveled_head_tube_deg"`
	LeveledSeatTubeDeg   pose.Deg `json:"leveled_seat_tube_deg"`
	WheelbaseMm          float64  `json:"wheelbase_mm"`
	TrailMm              float64  `json:"trail_mm"`
	RearCenterMm         float64  `json:"rear_center_mm"`
	RcWbRatioPct         float64  `json:"rc_wb_ratio_pct"`
	LeveledBbDropMm      float64  `json:"leveled_bb_drop_mm"`
	LeveledReachMm       float64  `json:"leveled_reach_mm"`
	LeveledStackMm       float64  `json:"leveled_stack_mm"`
	EttMm                float64  `json:"ett_mm"`
	SeatAxisToPostTopMm  float64  `json:"seat_axis_to_post_top_mm"`
	BRPHeightMm          float64  `json:"brp_height_mm"`
	BrpToGripDistMm      float64  `json:"brp_to_grip_dist_mm"`
	SitBonesToGripRiseMm float64  `json:"sit_bones_to_grip_rise_mm"`
}

func marshalBuildSummary(s assembly.BuildSummary) buildSummaryJSON {
	return buildSummaryJSON{
		PitchDeg:             normalizeDeg(s.PitchDeg),
		LeveledHeadTubeDeg:   normalizeDeg(s.LeveledHeadTubeDeg),
		LeveledSeatTubeDeg:   normalizeDeg(s.LeveledSeatTubeDeg),
		WheelbaseMm:          normalizeZero(s.WheelbaseMm),
		TrailMm:              normalizeZero(s.TrailMm),
		RearCenterMm:         normalizeZero(s.RearCenterMm),
		RcWbRatioPct:         normalizeZero(s.RcWbRatioPct),
		LeveledBbDropMm:      normalizeZero(s.LeveledBbDropMm),
		LeveledReachMm:       normalizeZero(s.LeveledReachMm),
		LeveledStackMm:       normalizeZero(s.LeveledStackMm),
		EttMm:                normalizeZero(s.EttMm),
		SeatAxisToPostTopMm:  normalizeZero(s.SeatAxisToPostTopMm),
		BRPHeightMm:          normalizeZero(s.BRPHeightMm),
		BrpToGripDistMm:      normalizeZero(s.BrpToGripDistMm),
		SitBonesToGripRiseMm: normalizeZero(s.SitBonesToGripRiseMm),
	}
}

type placementJSON struct {
	State     bounds.LoadState       `json:"state"`
	Settings  fittedSettingsJSON     `json:"settings"`
	Frameset  framesetPlacementJSON  `json:"frameset"`
	Seatpost  seatpostPlacementJSON  `json:"seatpost"`
	Saddle    saddlePlacementJSON    `json:"saddle"`
	Stem      stemPlacementJSON      `json:"stem"`
	Handlebar handlebarPlacementJSON `json:"handlebar"`
	Bounds    buildBoundsJSON        `json:"bounds"`
	Summary   buildSummaryJSON       `json:"summary"`
}

func marshalPlacement(p assembly.Placement) (placementJSON, error) {
	b, err := marshalBuildBounds(p.Bounds)
	if err != nil {
		return placementJSON{}, err
	}
	return placementJSON{
		State:     p.State,
		Settings:  marshalFittedSettings(p.Settings),
		Frameset:  marshalFramesetPlacement(p.Frameset),
		Seatpost:  marshalSeatpostPlacement(p.Seatpost),
		Saddle:    marshalSaddlePlacement(p.Saddle),
		Stem:      marshalStemPlacement(p.Stem),
		Handlebar: marshalHandlebarPlacement(p.Handlebar),
		Bounds:    b,
		Summary:   marshalBuildSummary(p.Summary),
	}, nil
}
