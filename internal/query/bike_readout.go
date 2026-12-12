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
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/pose"
)

// SaddleFit reports the continuous 2-DoF rear saddle fit outcome on the
// selected seatpost when a BRP target is active. It is a sealed concrete value
// that serializes as a status-tagged JSON object ("reached" or "rear_limit")
// carrying only that outcome's fields and never emitting JSON null.
type SaddleFit struct {
	status    fit.Status
	target    pose.Point
	miss      pose.Vector
	limitedBy []bounds.InputField
	placement assembly.Placement
	valid     bool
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
		FrameID        string            `json:"frame_id"`
		Size           string            `json:"size"`
		ForkID         string            `json:"fork_id"`
		PostID         string            `json:"post_id"`
		AllForkOptions bool              `json:"all_fork_options"`
		Placement      placementJSON     `json:"placement"`
		SaddleFit      *SaddleFit        `json:"saddle_fit,omitempty"`
		Builds         *BikeBuildRanking `json:"builds,omitempty"`
	}{
		FrameID:        r.FrameID,
		Size:           r.Size,
		ForkID:         r.ForkID,
		PostID:         r.PostID,
		AllForkOptions: r.AllForkOptions,
		Placement:      placement,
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
			Status    string        `json:"status"`
			BRPTarget pointJSON     `json:"brp_target"`
			Placement placementJSON `json:"placement"`
		}{
			Status:    string(fit.StatusReached),
			BRPTarget: marshalPoint(s.target),
			Placement: placement,
		})
	case fit.StatusRearLimit:
		if len(s.limitedBy) == 0 {
			return nil, errors.New("query: rear_limit saddle fit requires non-empty limited_by")
		}
		return json.Marshal(struct {
			Status    string              `json:"status"`
			BRPTarget pointJSON           `json:"brp_target"`
			BRPMiss   pointJSON           `json:"brp_miss"`
			LimitedBy []bounds.InputField `json:"limited_by"`
			Placement placementJSON       `json:"placement"`
		}{
			Status:    string(fit.StatusRearLimit),
			BRPTarget: marshalPoint(s.target),
			BRPMiss:   marshalVector(s.miss),
			LimitedBy: s.limitedBy,
			Placement: placement,
		})
	case fit.StatusHandsOutOfRange:
		return nil, errors.New("query: saddle fit cannot have hands_out_of_range status")
	default:
		return nil, fmt.Errorf("query: unknown saddle fit status %q", s.status)
	}
}

func newSaddleFit(brpTarget pose.Point, placement assembly.Placement, limitedBy []bounds.InputField) *SaddleFit {
	if len(limitedBy) == 0 {
		return &SaddleFit{
			status:    fit.StatusReached,
			target:    brpTarget,
			placement: placement,
			valid:     true,
		}
	}
	return &SaddleFit{
		status:    fit.StatusRearLimit,
		target:    brpTarget,
		miss:      brpTarget.Sub(placement.Saddle.BRP.Origin()),
		limitedBy: slices.Clone(limitedBy),
		placement: placement,
		valid:     true,
	}
}

// MarshalJSON serializes b as a status-tagged object ("reached",
// "hands_out_of_range", or "rear_limit") carrying only that status's fields,
// with brp_target present whenever a BRP target was active on the query.
func (b BikeBuild) MarshalJSON() ([]byte, error) {
	placement, err := marshalPlacement(b.Placement)
	if err != nil {
		return nil, err
	}
	var brpTargetPtr *pointJSON
	if brpTarget, ok := b.BRPTarget(); ok {
		pt := marshalPoint(brpTarget)
		brpTargetPtr = &pt
	}
	switch b.Status {
	case fit.StatusReached, fit.StatusHandsOutOfRange:
		if len(b.RearLimitedBy) != 0 {
			return nil, fmt.Errorf("query: %s build cannot carry rear_limited_by", b.Status)
		}
		return json.Marshal(struct {
			Status     string        `json:"status"`
			ForkID     string        `json:"fork_id"`
			BRPTarget  *pointJSON    `json:"brp_target,omitempty"`
			GripTarget pointJSON     `json:"grip_target"`
			GripR      float64       `json:"grip_r"`
			GripMiss   pointJSON     `json:"grip_miss"`
			Placement  placementJSON `json:"placement"`
		}{
			Status:     string(b.Status),
			ForkID:     b.ForkID,
			BRPTarget:  brpTargetPtr,
			GripTarget: marshalPoint(b.GripTarget),
			GripR:      normalizeZero(b.GripR),
			GripMiss:   marshalVector(b.GripMiss),
			Placement:  placement,
		})
	case fit.StatusRearLimit:
		brpTarget, hasBrp := b.BRPTarget()
		brpMiss, hasMiss := b.BRPMiss()
		if !hasBrp || !hasMiss || len(b.RearLimitedBy) == 0 {
			return nil, errors.New("query: rear_limit build requires brp_target, brp_miss, and non-empty rear_limited_by")
		}
		return json.Marshal(struct {
			Status        string              `json:"status"`
			ForkID        string              `json:"fork_id"`
			BRPTarget     pointJSON           `json:"brp_target"`
			BRPMiss       pointJSON           `json:"brp_miss"`
			RearLimitedBy []bounds.InputField `json:"rear_limited_by"`
			GripTarget    pointJSON           `json:"grip_target"`
			GripR         float64             `json:"grip_r"`
			GripMiss      pointJSON           `json:"grip_miss"`
			Placement     placementJSON       `json:"placement"`
		}{
			Status:        string(b.Status),
			ForkID:        b.ForkID,
			BRPTarget:     marshalPoint(brpTarget),
			BRPMiss:       marshalVector(brpMiss),
			RearLimitedBy: b.RearLimitedBy,
			GripTarget:    marshalPoint(b.GripTarget),
			GripR:         normalizeZero(b.GripR),
			GripMiss:      marshalVector(b.GripMiss),
			Placement:     placement,
		})
	default:
		return nil, fmt.Errorf("query: unknown build fit status %q", b.Status)
	}
}

// CompareRow wraps a compared (frame, size, fork) row with status-tagged,
// null-free snake_case JSON serialization for bikegeo compare output.
type CompareRow struct {
	compare.Row
}

// MarshalJSON serializes r as a status-tagged object ("reached",
// "hands_out_of_range", or "rear_limit") carrying only that status's fields.
func (r CompareRow) MarshalJSON() ([]byte, error) {
	b := r.Build
	brpTarget, hasBrp := b.BRPTarget()
	if !hasBrp {
		return nil, fmt.Errorf("query: compare row %s/%s/%s missing brp_target", r.FrameID, r.Size, r.ForkID)
	}
	placement, err := marshalPlacement(b.Placement)
	if err != nil {
		return nil, err
	}
	switch b.Status {
	case fit.StatusReached, fit.StatusHandsOutOfRange:
		if len(b.RearLimitedBy) != 0 {
			return nil, fmt.Errorf("query: %s compare row %s/%s/%s cannot carry rear_limited_by", b.Status, r.FrameID, r.Size, r.ForkID)
		}
		return json.Marshal(struct {
			Status     string        `json:"status"`
			FrameID    string        `json:"frame_id"`
			Size       string        `json:"size"`
			ForkID     string        `json:"fork_id"`
			SagPct     float64       `json:"sag_pct"`
			Evaluated  int           `json:"evaluated"`
			BRPTarget  pointJSON     `json:"brp_target"`
			GripTarget pointJSON     `json:"grip_target"`
			GripR      float64       `json:"grip_r"`
			GripMiss   pointJSON     `json:"grip_miss"`
			Placement  placementJSON `json:"placement"`
		}{
			Status:     string(b.Status),
			FrameID:    r.FrameID,
			Size:       r.Size,
			ForkID:     r.ForkID,
			SagPct:     normalizeZero(r.SagPct),
			Evaluated:  r.Evaluated,
			BRPTarget:  marshalPoint(brpTarget),
			GripTarget: marshalPoint(b.GripTarget),
			GripR:      normalizeZero(b.GripR),
			GripMiss:   marshalVector(b.GripMiss),
			Placement:  placement,
		})
	case fit.StatusRearLimit:
		brpMiss, hasMiss := b.BRPMiss()
		if !hasMiss || len(b.RearLimitedBy) == 0 {
			return nil, fmt.Errorf("query: rear_limit compare row %s/%s/%s requires brp_miss and non-empty rear_limited_by", r.FrameID, r.Size, r.ForkID)
		}
		return json.Marshal(struct {
			Status        string              `json:"status"`
			FrameID       string              `json:"frame_id"`
			Size          string              `json:"size"`
			ForkID        string              `json:"fork_id"`
			SagPct        float64             `json:"sag_pct"`
			Evaluated     int                 `json:"evaluated"`
			BRPTarget     pointJSON           `json:"brp_target"`
			BRPMiss       pointJSON           `json:"brp_miss"`
			RearLimitedBy []bounds.InputField `json:"rear_limited_by"`
			GripTarget    pointJSON           `json:"grip_target"`
			GripR         float64             `json:"grip_r"`
			GripMiss      pointJSON           `json:"grip_miss"`
			Placement     placementJSON       `json:"placement"`
		}{
			Status:        string(b.Status),
			ForkID:        r.ForkID,
			FrameID:       r.FrameID,
			Size:          r.Size,
			SagPct:        normalizeZero(r.SagPct),
			Evaluated:     r.Evaluated,
			BRPTarget:     marshalPoint(brpTarget),
			BRPMiss:       marshalVector(brpMiss),
			RearLimitedBy: b.RearLimitedBy,
			GripTarget:    marshalPoint(b.GripTarget),
			GripR:         normalizeZero(b.GripR),
			GripMiss:      marshalVector(b.GripMiss),
			Placement:     placement,
		})
	default:
		return nil, fmt.Errorf("query: unknown compare row fit status %q", b.Status)
	}
}
