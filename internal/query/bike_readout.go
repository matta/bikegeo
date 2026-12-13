// Status-tagged, null-free JSON readouts for bikegeo bike and bikegeo compare.

package query

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/pose"
)

// BikeFit wraps a fit.SubmittedFit with status-tagged, null-free snake_case
// JSON serialization for bikegeo bike output.
type BikeFit struct {
	fit.SubmittedFit
	AssumedInputs []datafile.Assumption
}

type bikeFitJSON struct {
	AssumedInputs []datafile.Assumption `json:"assumed_inputs,omitempty"`
	Status        fit.SubmittedStatus   `json:"status"`
	BRPTarget     *pointJSON            `json:"brp_target,omitempty"`
	BRPMiss       *pointJSON            `json:"brp_miss,omitempty"`
	RearLimitedBy []bounds.InputField   `json:"rear_limited_by,omitempty"`
	GripTarget    *pointJSON            `json:"grip_target,omitempty"`
	GripR         *float64              `json:"grip_r,omitempty"`
	GripMiss      *pointJSON            `json:"grip_miss,omitempty"`
}

// MarshalJSON serializes f as a status-tagged, null-free object carrying only
// the fields valid for its status and active targets.
func (f BikeFit) MarshalJSON() ([]byte, error) {
	if !f.Valid() {
		return nil, errors.New("query: uninitialized zero-value fit.SubmittedFit")
	}
	status := f.Status()
	out := bikeFitJSON{Status: status, AssumedInputs: f.AssumedInputs}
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
		gripR, _ := f.GripR()
		gr := normalizeZero(gripR)
		out.GripTarget = &gt
		out.GripR = &gr
		out.GripMiss = &gm
	}
	switch status {
	case fit.SubmittedReached, fit.SubmittedHandsOutOfRange:
		return json.Marshal(out)
	case fit.SubmittedRearLimit:
		brpMiss, hasMiss := f.BRPMiss()
		rearLimitedBy, hasLimits := f.RearLimitedBy()
		if !hasBRP || !hasMiss || !hasLimits || len(rearLimitedBy) == 0 {
			return nil, errors.New("query: rear_limit BikeFit requires brp_target, brp_miss, and non-empty rear_limited_by")
		}
		bm := marshalVector(brpMiss)
		out.BRPMiss = &bm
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
// that serializes as a status-tagged JSON object ("reached" or "rear_limit")
// carrying only that outcome's fields and never emitting JSON null.
type SaddleFit struct {
	assumptions []datafile.Assumption
	status      fit.Status
	target      pose.Point
	miss        pose.Vector
	limitedBy   []bounds.InputField
	placement   assembly.Placement
	valid       bool
}

func (s SaddleFit) requireValid() {
	if !s.valid {
		panic("query: uninitialized zero-value SaddleFit")
	}
}

// Status returns the rear saddle fit outcome ("reached" or "rear_limit").
func (s SaddleFit) Status() fit.Status {
	s.requireValid()
	return s.status
}

// BRPTarget returns the active BRP target in WorldLeveled coordinates.
func (s SaddleFit) BRPTarget() pose.Point {
	s.requireValid()
	return s.target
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

// BRPMiss returns target - placed_BRP when Status() == StatusRearLimit, and
// false when the BRP target was reached exactly.
func (s SaddleFit) BRPMiss() (pose.Vector, bool) {
	s.requireValid()
	if s.status != fit.StatusRearLimit {
		return pose.Vector{}, false
	}
	return s.miss, true
}

// LimitedBy returns a defensive copy of the rear joint inputs clamped against a
// bound when Status() == StatusRearLimit, and false when reached.
func (s SaddleFit) LimitedBy() ([]bounds.InputField, bool) {
	s.requireValid()
	if s.status != fit.StatusRearLimit {
		return nil, false
	}
	return slices.Clone(s.limitedBy), true
}

// MarshalJSON serializes r in snake_case JSON, normalizing -0.0 and mapping the
// core assembly.Placement through Layer 6 wire structs.
func (r BikeResult) MarshalJSON() ([]byte, error) {
	placement, err := marshalPlacement(r.Placement)
	if err != nil {
		return nil, err
	}
	return json.Marshal(struct {
		FrameID        string                `json:"frame_id"`
		Size           string                `json:"size"`
		ForkID         string                `json:"fork_id"`
		PostID         string                `json:"post_id"`
		StemID         string                `json:"stem_id,omitempty"`
		AssumedInputs  []datafile.Assumption `json:"assumed_inputs,omitempty"`
		AllForkOptions bool                  `json:"all_fork_options"`
		Placement      placementJSON         `json:"placement"`
		Fit            *BikeFit              `json:"fit,omitempty"`
		SaddleFit      *SaddleFit            `json:"saddle_fit,omitempty"`
		Builds         *BikeBuildRanking     `json:"builds,omitempty"`
	}{
		FrameID:        r.FrameID,
		Size:           r.Size,
		ForkID:         r.ForkID,
		PostID:         r.PostID,
		StemID:         r.StemID,
		AssumedInputs:  r.AssumedInputs,
		AllForkOptions: r.AllForkOptions,
		Placement:      placement,
		Fit:            r.Fit,
		SaddleFit:      r.SaddleFit,
		Builds:         r.Builds,
	})
}

// MarshalJSON serializes s as a status-tagged object ("reached" or
// "rear_limit") carrying only that outcome's fields.
func (s SaddleFit) MarshalJSON() ([]byte, error) {
	if !s.valid {
		return nil, errors.New("query: uninitialized zero-value SaddleFit")
	}
	placement, err := marshalPlacement(s.placement)
	if err != nil {
		return nil, err
	}
	switch s.status {
	case fit.StatusReached:
		if len(s.limitedBy) != 0 {
			return nil, errors.New("query: reached saddle fit cannot carry limited_by")
		}
		return json.Marshal(struct {
			AssumedInputs []datafile.Assumption `json:"assumed_inputs,omitempty"`
			Status        string                `json:"status"`
			BRPTarget     pointJSON             `json:"brp_target"`
			Placement     placementJSON         `json:"placement"`
		}{
			AssumedInputs: s.assumptions,
			Status:        string(fit.StatusReached),
			BRPTarget:     marshalPoint(s.target),
			Placement:     placement,
		})
	case fit.StatusRearLimit:
		if len(s.limitedBy) == 0 {
			return nil, errors.New("query: rear_limit saddle fit requires non-empty limited_by")
		}
		return json.Marshal(struct {
			AssumedInputs []datafile.Assumption `json:"assumed_inputs,omitempty"`
			Status        string                `json:"status"`
			BRPTarget     pointJSON             `json:"brp_target"`
			BRPMiss       pointJSON             `json:"brp_miss"`
			LimitedBy     []bounds.InputField   `json:"limited_by"`
			Placement     placementJSON         `json:"placement"`
		}{
			AssumedInputs: s.assumptions,
			Status:        string(fit.StatusRearLimit),
			BRPTarget:     marshalPoint(s.target),
			BRPMiss:       marshalVector(s.miss),
			LimitedBy:     s.limitedBy,
			Placement:     placement,
		})
	case fit.StatusHandsOutOfRange:
		return nil, errors.New("query: saddle fit cannot have hands_out_of_range status")
	default:
		return nil, fmt.Errorf("query: unknown saddle fit status %q", s.status)
	}
}

func newSaddleFit(rear fit.RearSetup, placement assembly.Placement) *SaddleFit {
	brpTarget, ok := rear.BRPTarget()
	if !ok {
		panic("query: newSaddleFit requires a RearSetup with an active BRP target")
	}
	limitedBy := rear.LimitedBy()
	if len(limitedBy) == 0 {
		return &SaddleFit{
			status:    fit.StatusReached,
			target:    brpTarget,
			placement: placement,
			valid:     true,
		}
	}
	miss, _ := rear.BRPMiss()
	return &SaddleFit{
		status:    fit.StatusRearLimit,
		target:    brpTarget,
		miss:      miss,
		limitedBy: limitedBy,
		placement: placement,
		valid:     true,
	}
}

// buildOutcomeJSON is the shared status-tagged, null-free wire representation
// of a fit.Build outcome embedded by both BikeBuild and CompareRow.
type buildOutcomeJSON struct {
	AssumedInputs []datafile.Assumption `json:"assumed_inputs,omitempty"`
	StemID        string                `json:"stem_id,omitempty"`
	Status        fit.Status            `json:"status"`
	BRPTarget     *pointJSON            `json:"brp_target,omitempty"`
	BRPMiss       *pointJSON            `json:"brp_miss,omitempty"`
	RearLimitedBy []bounds.InputField   `json:"rear_limited_by,omitempty"`
	GripTarget    pointJSON             `json:"grip_target"`
	GripR         float64               `json:"grip_r"`
	GripMiss      pointJSON             `json:"grip_miss"`
	Placement     placementJSON         `json:"placement"`
}

func marshalBuildOutcome(b fit.Build, requireBRP bool, assumptions []datafile.Assumption) (buildOutcomeJSON, error) {
	if !b.Valid() {
		return buildOutcomeJSON{}, errors.New("query: uninitialized zero-value fit.Build")
	}
	var brpTargetPtr *pointJSON
	brpTarget, hasBrp := b.BRPTarget()
	if requireBRP && !hasBrp {
		return buildOutcomeJSON{}, errors.New("missing brp_target")
	}
	if hasBrp {
		pt := marshalPoint(brpTarget)
		brpTargetPtr = &pt
	}
	placement, err := marshalPlacement(b.Placement())
	if err != nil {
		return buildOutcomeJSON{}, err
	}
	status := b.Status()
	outcome := buildOutcomeJSON{
		AssumedInputs: assumptions,
		StemID:        b.StemID(),
		Status:        status,
		BRPTarget:     brpTargetPtr,
		GripTarget:    marshalPoint(b.GripTarget()),
		GripR:         normalizeZero(b.GripR()),
		GripMiss:      marshalVector(b.GripMiss()),
		Placement:     placement,
	}
	if outcome.StemID != "" {
		if _, err := resolveFittedStem(b); err != nil {
			return buildOutcomeJSON{}, err
		}
	}
	switch status {
	case fit.StatusReached, fit.StatusHandsOutOfRange:
		return outcome, nil
	case fit.StatusRearLimit:
		brpMiss, hasMiss := b.BRPMiss()
		rearLimitedBy := b.RearLimitedBy()
		if !hasBrp || !hasMiss || len(rearLimitedBy) == 0 {
			return buildOutcomeJSON{}, errors.New("rear_limit build requires brp_target, brp_miss, and non-empty rear_limited_by")
		}
		missPt := marshalVector(brpMiss)
		outcome.BRPMiss = &missPt
		outcome.RearLimitedBy = rearLimitedBy
		return outcome, nil
	default:
		return buildOutcomeJSON{}, fmt.Errorf("unknown build fit status %q", status)
	}
}

type bikeBuildJSON struct {
	buildOutcomeJSON
	ForkID string `json:"fork_id"`
}

// MarshalJSON serializes b as a status-tagged object ("reached",
// "hands_out_of_range", or "rear_limit") carrying only that status's fields,
// with brp_target present whenever a BRP target was active on the query.
func (b BikeBuild) MarshalJSON() ([]byte, error) {
	outcome, err := marshalBuildOutcome(b.Build, false, b.AssumedInputs)
	if err != nil {
		return nil, fmt.Errorf("query: bike build: %w", err)
	}
	return json.Marshal(bikeBuildJSON{
		buildOutcomeJSON: outcome,
		ForkID:           b.ForkID,
	})
}

// CompareRow wraps a compared (frame, size, fork) row with status-tagged,
// null-free snake_case JSON serialization for bikegeo compare output.
type CompareRow struct {
	compare.Row
	AssumedInputs []datafile.Assumption
}

type compareRowJSON struct {
	buildOutcomeJSON
	FrameID   string  `json:"frame_id"`
	Size      string  `json:"size"`
	ForkID    string  `json:"fork_id"`
	SagPct    float64 `json:"sag_pct"`
	Evaluated int     `json:"evaluated"`
}

// MarshalJSON serializes r as a status-tagged object ("reached",
// "hands_out_of_range", or "rear_limit") carrying only that status's fields.
func (r CompareRow) MarshalJSON() ([]byte, error) {
	outcome, err := marshalBuildOutcome(r.Build, true, r.AssumedInputs)
	if err != nil {
		return nil, fmt.Errorf("query: compare row %s/%s/%s: %w", r.FrameID, r.Size, r.ForkID, err)
	}
	return json.Marshal(compareRowJSON{
		buildOutcomeJSON: outcome,
		FrameID:          r.FrameID,
		Size:             r.Size,
		ForkID:           r.ForkID,
		SagPct:           normalizeZero(r.SagPct),
		Evaluated:        r.Evaluated,
	})
}
