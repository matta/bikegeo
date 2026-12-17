// Status-tagged, null-free JSON readouts for bikegeo bike and bikegeo compare.

package query

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/pose"
)

// BikeFit wraps a fit.SubmittedFit with status-tagged, null-free snake_case
// JSON serialization for bikegeo bike output.
type BikeFit struct {
	fit.SubmittedFit
}

type bikeFitJSON struct {
	Status    fit.SubmittedStatus `json:"status"`
	BRPTarget *pointJSON          `json:"brp_target,omitempty"`
	BRPMiss   *pointJSON          `json:"brp_miss,omitempty"`
	// BRPAngleMissDeg is the target's chart BRP angle minus the placed one,
	// positive when the target sits steeper, further forward.
	BRPAngleMissDeg *pose.Deg `json:"brp_angle_miss_deg,omitempty"`
	// BRPHeightMissMm is the target's BRP height minus the placed one.
	BRPHeightMissMm *float64            `json:"brp_height_miss_mm,omitempty"`
	RearLimitedBy   []bounds.InputField `json:"rear_limited_by,omitempty"`
	GripTarget      *pointJSON          `json:"grip_target,omitempty"`
	// GripMissRatio is how far the hands land from the HandGrip target,
	// divided by how far the grip oval reaches in that direction: 0 at the
	// target, 1 on the oval's edge, and more than 1 out of range.
	GripMissRatio *float64 `json:"grip_miss_ratio,omitempty"`
	// GripMissDistanceMm is the straight-line distance from the placed
	// HandGrip to its target.
	GripMissDistanceMm *float64   `json:"grip_miss_distance_mm,omitempty"`
	GripMiss           *pointJSON `json:"grip_miss,omitempty"`
}

// MarshalJSON serializes f as a status-tagged, null-free object carrying only
// the fields valid for its status and active targets.
func (f BikeFit) MarshalJSON() ([]byte, error) {
	if !f.Valid() {
		return nil, errors.New("query: uninitialized zero-value fit.SubmittedFit")
	}
	status := f.Status()
	out := bikeFitJSON{Status: status}
	brpTarget, hasBRP := f.BRPTarget()
	if hasBRP {
		pt := marshalPoint(brpTarget)
		out.BRPTarget = &pt
	}
	gripTarget, hasGrip := f.GripTarget()
	if hasGrip {
		gt := marshalPoint(gripTarget)
		gripMiss, _ := f.GripMiss()
		gm := marshalVector(gripMiss)
		gripMissRatio, _ := f.GripMissRatio()
		gr := normalizeZero(gripMissRatio)
		gripMissDistance, _ := f.GripMissDistanceMm()
		gd := normalizeZero(gripMissDistance)
		out.GripTarget = &gt
		out.GripMissRatio = &gr
		out.GripMissDistanceMm = &gd
		out.GripMiss = &gm
	}
	switch status {
	case fit.SubmittedReached, fit.SubmittedHandsOutOfRange:
		return json.Marshal(out)
	case fit.SubmittedRearLimit, fit.SubmittedHeightOutOfRange:
		rearLimitedBy, hasLimits := f.RearLimitedBy()
		if !hasBRP || !hasLimits || len(rearLimitedBy) == 0 {
			return nil, fmt.Errorf("query: %s BikeFit requires brp_target and non-empty rear_limited_by", status)
		}
		if angleMiss, ok := f.BRPAngleMiss(); ok {
			am := normalizeDeg(angleMiss)
			out.BRPAngleMissDeg = &am
		} else if heightMiss, ok := f.BRPHeightMiss(); ok {
			hm := normalizeZero(heightMiss)
			out.BRPHeightMissMm = &hm
		} else {
			return nil, fmt.Errorf("query: %s BikeFit requires its BRP miss", status)
		}
		out.RearLimitedBy = rearLimitedBy
		return json.Marshal(out)
	case fit.SubmittedSaddleOffTarget:
		brpMiss, hasMiss := f.BRPMiss()
		if !hasBRP || !hasMiss {
			return nil, errors.New("query: saddle_off_target BikeFit requires brp_target and brp_miss")
		}
		bm := marshalVector(brpMiss)
		out.BRPMiss = &bm
		return json.Marshal(out)
	default:
		return nil, fmt.Errorf("query: unknown BikeFit status %q", status)
	}
}

// SaddleFit reports the continuous 2-DoF rear saddle fit outcome on the
// selected seatpost when a BRP target is active. It is a sealed concrete value
// that serializes as a status-tagged JSON object ("reached", "rear_limit", or
// "height_out_of_range") carrying only that outcome's fields and never
// emitting JSON null.
type SaddleFit struct {
	assumptions []datafile.Assumption
	rear        fit.RearSetup
	placement   assembly.Placement
	valid       bool
}

func (s SaddleFit) requireValid() {
	if !s.valid {
		panic("query: uninitialized zero-value SaddleFit")
	}
}

// Status returns the rear saddle fit outcome ("reached", "rear_limit", or
// "height_out_of_range").
func (s SaddleFit) Status() fit.Status {
	s.requireValid()
	return s.rear.SaddleStatus()
}

// BRPTarget returns the active BRP target in DynamicWorld.
func (s SaddleFit) BRPTarget() pose.Point {
	s.requireValid()
	target, _ := s.rear.BRPTarget()
	return target
}

// Placement returns the dynamic bike placement with the fitted rear saddle
// settings and the query's submitted front cockpit.
func (s SaddleFit) Placement() assembly.Placement {
	s.requireValid()
	return s.placement
}

// AssumedInputs describes the assumptions used in the fitted placement and target.
func (s SaddleFit) AssumedInputs() []datafile.Assumption {
	s.requireValid()
	return slices.Clone(s.assumptions)
}

// BRPAngleMiss returns the target's chart BRP angle minus the placed one and
// true when Status() is StatusRearLimit.
func (s SaddleFit) BRPAngleMiss() (pose.Deg, bool) {
	s.requireValid()
	return s.rear.BRPAngleMiss()
}

// BRPHeightMiss returns the target's BRP height minus the placed one and true
// when Status() is StatusHeightOutOfRange.
func (s SaddleFit) BRPHeightMiss() (float64, bool) {
	s.requireValid()
	return s.rear.BRPHeightMiss()
}

// LimitedBy returns a defensive copy of the rear joint inputs clamped against a
// bound and true when the saddle missed its target, and false when reached.
func (s SaddleFit) LimitedBy() ([]bounds.InputField, bool) {
	s.requireValid()
	if s.rear.SaddleStatus() == fit.StatusReached {
		return nil, false
	}
	return s.rear.LimitedBy(), true
}

// MarshalJSON serializes r in snake_case JSON, normalizing -0.0 and mapping the
// core assembly.Placement through Layer 6 wire structs.
func (r BikeResult) MarshalJSON() ([]byte, error) {
	placement, err := marshalPlacement(r.Placement)
	if err != nil {
		return nil, err
	}
	return json.Marshal(struct {
		FrameID       string                `json:"frame_id"`
		Size          string                `json:"size"`
		ForkID        string                `json:"fork_id"`
		PostID        string                `json:"post_id"`
		StemID        string                `json:"stem_id"`
		AssumedInputs []datafile.Assumption `json:"assumed_inputs,omitempty"`
		Placement     placementJSON         `json:"placement"`
		Fit           *BikeFit              `json:"fit,omitempty"`
		SaddleFit     *SaddleFit            `json:"saddle_fit,omitempty"`
	}{
		FrameID:       r.FrameID,
		Size:          r.Size,
		ForkID:        r.ForkID,
		PostID:        r.PostID,
		StemID:        r.StemID,
		AssumedInputs: r.AssumedInputs,
		Placement:     placement,
		Fit:           r.Fit,
		SaddleFit:     r.SaddleFit,
	})
}

// MarshalJSON serializes s as a status-tagged object ("reached",
// "rear_limit", or "height_out_of_range") carrying only that outcome's fields.
func (s SaddleFit) MarshalJSON() ([]byte, error) {
	if !s.valid {
		return nil, errors.New("query: uninitialized zero-value SaddleFit")
	}
	placement, err := marshalPlacement(s.placement)
	if err != nil {
		return nil, err
	}
	status := s.rear.SaddleStatus()
	type reachedJSON struct {
		AssumedInputs []datafile.Assumption `json:"assumed_inputs,omitempty"`
		Status        string                `json:"status"`
		BRPTarget     pointJSON             `json:"brp_target"`
		Placement     placementJSON         `json:"placement"`
	}
	reached := reachedJSON{
		AssumedInputs: s.assumptions,
		Status:        string(status),
		BRPTarget:     marshalPoint(s.BRPTarget()),
		Placement:     placement,
	}
	limitedBy := s.rear.LimitedBy()
	switch status {
	case fit.StatusReached:
		return json.Marshal(reached)
	case fit.StatusRearLimit:
		angleMiss, _ := s.rear.BRPAngleMiss()
		return json.Marshal(struct {
			reachedJSON
			BRPAngleMissDeg pose.Deg            `json:"brp_angle_miss_deg"`
			LimitedBy       []bounds.InputField `json:"limited_by"`
		}{reached, normalizeDeg(angleMiss), limitedBy})
	case fit.StatusHeightOutOfRange:
		heightMiss, _ := s.rear.BRPHeightMiss()
		return json.Marshal(struct {
			reachedJSON
			BRPHeightMissMm float64             `json:"brp_height_miss_mm"`
			LimitedBy       []bounds.InputField `json:"limited_by"`
		}{reached, normalizeZero(heightMiss), limitedBy})
	case fit.StatusHandsOutOfRange:
		return nil, fmt.Errorf("query: saddle fit status %q is not a rear outcome", status)
	default:
		return nil, fmt.Errorf("query: unknown saddle fit status %q", status)
	}
}

func newSaddleFit(rear fit.RearSetup, placement assembly.Placement) *SaddleFit {
	if _, ok := rear.BRPTarget(); !ok {
		panic("query: newSaddleFit requires a RearSetup with an active BRP target")
	}
	return &SaddleFit{rear: rear, placement: placement, valid: true}
}

type railRoomJSON struct {
	ForwardMm float64 `json:"forward_mm"`
	BackMm    float64 `json:"back_mm"`
	MinMm     float64 `json:"min_mm"`
}

type insertionRoomJSON struct {
	DeeperMm    float64 `json:"deeper_mm"`
	ShallowerMm float64 `json:"shallower_mm"`
	MinMm       float64 `json:"min_mm"`
}

type saddleRoomJSON struct {
	ForwardDeg pose.Deg `json:"forward_deg"`
	BackDeg    pose.Deg `json:"back_deg"`
	MinDeg     pose.Deg `json:"min_deg"`
}

type adjustmentRoomJSON struct {
	Rail      railRoomJSON      `json:"rail"`
	Insertion insertionRoomJSON `json:"insertion"`
	Saddle    *saddleRoomJSON   `json:"saddle,omitempty"`
}

func marshalAdjustmentRoom(b fit.Build) adjustmentRoomJSON {
	rail := b.RailRoom()
	ins := b.InsertionRoom()
	out := adjustmentRoomJSON{
		Rail: railRoomJSON{
			ForwardMm: normalizeZero(rail.ForwardMm),
			BackMm:    normalizeZero(rail.BackMm),
			MinMm:     normalizeZero(rail.MinMm()),
		},
		Insertion: insertionRoomJSON{
			DeeperMm:    normalizeZero(ins.DeeperMm),
			ShallowerMm: normalizeZero(ins.ShallowerMm),
			MinMm:       normalizeZero(ins.MinMm()),
		},
	}
	if saddle, ok := b.SaddleRoom(); ok {
		out.Saddle = &saddleRoomJSON{
			ForwardDeg: normalizeDeg(saddle.ForwardDeg),
			BackDeg:    normalizeDeg(saddle.BackDeg),
			MinDeg:     normalizeDeg(saddle.MinDeg()),
		}
	}
	return out
}

// buildOutcomeJSON is the status-tagged, null-free wire representation of how a
// fit.Build met its BRP and HandGrip targets.
type buildOutcomeJSON struct {
	AssumedInputs []datafile.Assumption `json:"assumed_inputs,omitempty"`
	StemID        string                `json:"stem_id,omitempty"`
	Status        fit.Status            `json:"status"`
	BRPTarget     pointJSON             `json:"brp_target"`
	// BRPAngleMissDeg is the target's chart BRP angle minus the placed one,
	// positive when the target sits steeper, further forward.
	BRPAngleMissDeg *pose.Deg `json:"brp_angle_miss_deg,omitempty"`
	// BRPHeightMissMm is the target's BRP height minus the placed one.
	BRPHeightMissMm *float64            `json:"brp_height_miss_mm,omitempty"`
	RearLimitedBy   []bounds.InputField `json:"rear_limited_by,omitempty"`
	GripTarget      pointJSON           `json:"grip_target"`
	// GripMissRatio is how far the hands land from the HandGrip target,
	// divided by how far the grip oval reaches in that direction: 0 at the
	// target, 1 on the oval's edge, and more than 1 out of range.
	GripMissRatio float64 `json:"grip_miss_ratio"`
	// GripMissDistanceMm is the straight-line distance from the placed
	// HandGrip to its target.
	GripMissDistanceMm float64            `json:"grip_miss_distance_mm"`
	GripMiss           pointJSON          `json:"grip_miss"`
	Room               adjustmentRoomJSON `json:"room"`
	Placement          placementJSON      `json:"placement"`
}

func marshalBuildOutcome(b fit.Build, assumptions []datafile.Assumption) (buildOutcomeJSON, error) {
	if !b.Valid() {
		return buildOutcomeJSON{}, errors.New("query: uninitialized zero-value fit.Build")
	}
	brpTarget, hasBrp := b.BRPTarget()
	if !hasBrp {
		return buildOutcomeJSON{}, errors.New("missing brp_target")
	}
	placement, err := marshalPlacement(b.Placement())
	if err != nil {
		return buildOutcomeJSON{}, err
	}
	status := b.Status()
	outcome := buildOutcomeJSON{
		AssumedInputs:      assumptions,
		StemID:             b.StemID(),
		Status:             status,
		BRPTarget:          marshalPoint(brpTarget),
		GripTarget:         marshalPoint(b.GripTarget()),
		GripMissRatio:      normalizeZero(b.GripMissRatio()),
		GripMissDistanceMm: normalizeZero(b.GripMissDistanceMm()),
		GripMiss:           marshalVector(b.GripMiss()),
		Room:               marshalAdjustmentRoom(b),
		Placement:          placement,
	}
	if outcome.StemID != "" {
		if _, err := resolveFittedStem(b); err != nil {
			return buildOutcomeJSON{}, err
		}
	}
	switch status {
	case fit.StatusReached, fit.StatusHandsOutOfRange:
		return outcome, nil
	case fit.StatusRearLimit, fit.StatusHeightOutOfRange:
		rearLimitedBy := b.RearLimitedBy()
		if len(rearLimitedBy) == 0 {
			return buildOutcomeJSON{}, fmt.Errorf("%s build requires non-empty rear_limited_by", status)
		}
		if angleMiss, ok := b.BRPAngleMiss(); ok {
			am := normalizeDeg(angleMiss)
			outcome.BRPAngleMissDeg = &am
		} else if heightMiss, ok := b.BRPHeightMiss(); ok {
			hm := normalizeZero(heightMiss)
			outcome.BRPHeightMissMm = &hm
		} else {
			return buildOutcomeJSON{}, fmt.Errorf("%s build requires its BRP miss", status)
		}
		outcome.RearLimitedBy = rearLimitedBy
		return outcome, nil
	default:
		return buildOutcomeJSON{}, fmt.Errorf("unknown build fit status %q", status)
	}
}

// CompareRow wraps a compared (frame, size, fork) row with status-tagged,
// null-free snake_case JSON serialization for bikegeo compare output.
type CompareRow struct {
	PlacedSetup
	AssumedInputs []datafile.Assumption
}

type compareRowJSON struct {
	buildOutcomeJSON
	FrameID string  `json:"frame_id"`
	Size    string  `json:"size"`
	ForkID  string  `json:"fork_id"`
	SagPct  float64 `json:"sag_pct"`
}

// MarshalJSON serializes r as a status-tagged object ("reached",
// "hands_out_of_range", "rear_limit", or "height_out_of_range") carrying only
// that status's fields.
func (r CompareRow) MarshalJSON() ([]byte, error) {
	outcome, err := marshalBuildOutcome(r.Build, r.AssumedInputs)
	if err != nil {
		return nil, fmt.Errorf("query: compare row %s/%s/%s: %w", r.Setup.FrameID, r.Setup.SizeName, r.Setup.ForkID, err)
	}
	return json.Marshal(compareRowJSON{
		buildOutcomeJSON: outcome,
		FrameID:          r.Setup.FrameID,
		Size:             r.Setup.SizeName,
		ForkID:           r.Setup.ForkID,
		SagPct:           normalizeZero(r.Setup.SagPercent),
	})
}
