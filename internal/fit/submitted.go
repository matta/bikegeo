// Evaluation of an already-placed build against active BRP and HandGrip fit
// targets without re-fitting or re-assembling the bike.

package fit

import (
	"fmt"
	"math"
	"slices"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/pose"
)

const (
	// rearMatchTol matches submitted rear settings against a fitted RearSetup
	// within lossless URL round-trip precision (mm for insertion/rail, deg for pitch).
	rearMatchTol = 1e-9
	// manualBRPTolMm matches a manually positioned saddle against an active BRP
	// target at the same sub-nanometer tolerance SolvePlanar2DoF uses.
	manualBRPTolMm = 1e-9
)

// SubmittedStatus classifies an already-placed build against the active fit
// targets.
type SubmittedStatus string

const (
	// SubmittedReached means every active target is reached (BRP at target
	// when set, and HandGrip inside the active GripOval when set).
	SubmittedReached SubmittedStatus = SubmittedStatus(StatusReached)
	// SubmittedHandsOutOfRange means BRP is reached (or unset), but HandGrip
	// landed outside the active GripOval.
	SubmittedHandsOutOfRange SubmittedStatus = SubmittedStatus(StatusHandsOutOfRange)
	// SubmittedRearLimit means the submitted rear sits at a hardware limit
	// (seatpost insertion or saddle rail stop) that holds BRP off target.
	SubmittedRearLimit SubmittedStatus = SubmittedStatus(StatusRearLimit)
	// SubmittedSaddleOffTarget means the submitted saddle settings place BRP
	// off target without matching the fitted rear stop.
	SubmittedSaddleOffTarget SubmittedStatus = "saddle_off_target"
)

func submittedStatusFromBuild(s Status) SubmittedStatus {
	switch s {
	case StatusReached:
		return SubmittedReached
	case StatusHandsOutOfRange:
		return SubmittedHandsOutOfRange
	case StatusRearLimit:
		return SubmittedRearLimit
	}
	panic(fmt.Sprintf("fit: invalid Status %q", s))
}

// SubmittedFit reports an already-placed build's evaluation against the active
// BRP and/or HandGrip targets. Construct instances with EvaluateSubmitted.
type SubmittedFit struct {
	status        SubmittedStatus
	hasBRP        bool
	brpTarget     pose.Point
	brpReached    bool
	brpMiss       pose.Vector
	rearLimitedBy []bounds.InputField
	hasGrip       bool
	enteredGrip   pose.Point // user-entered HandGrip target in DynamicWorld
	gripTarget    pose.Point // effective (coupled) HandGrip target in DynamicWorld
	gripReached   bool
	gripR         float64
	gripMiss      pose.Vector
	valid         bool
}

func newSubmittedFit(
	status SubmittedStatus,
	hasBRP bool,
	brpTarget pose.Point,
	brpReached bool,
	brpMiss pose.Vector,
	rearLimitedBy []bounds.InputField,
	hasGrip bool,
	enteredGrip pose.Point,
	gripTarget pose.Point,
	gripReached bool,
	gripR float64,
	gripMiss pose.Vector,
) SubmittedFit {
	if !hasBRP && !hasGrip {
		panic("fit: SubmittedFit requires at least one active target")
	}
	if hasBRP && !isFinitePoint(brpTarget) {
		panic("fit: non-finite BRP target in SubmittedFit")
	}
	if hasBRP && !brpReached && (!isFinite(brpMiss.X()) || !isFinite(brpMiss.Y())) {
		panic("fit: non-finite BRP miss in SubmittedFit")
	}
	if hasGrip {
		if !isFinite(gripR) || gripR < 0 {
			panic(fmt.Sprintf("fit: invalid GripR %v", gripR))
		}
		if !isFinitePoint(enteredGrip) || !isFinitePoint(gripTarget) || !isFinite(gripMiss.X()) || !isFinite(gripMiss.Y()) {
			panic("fit: non-finite grip metrics in SubmittedFit")
		}
		if gripReached && gripR > MaxNormalizedRadius+OvalRadiusTolerance {
			panic(fmt.Sprintf("fit: reached grip has GripR %v > %v", gripR, MaxNormalizedRadius))
		}
		if !gripReached && gripR <= MaxNormalizedRadius+OvalRadiusTolerance {
			panic(fmt.Sprintf("fit: unreached grip has GripR %v <= %v", gripR, MaxNormalizedRadius))
		}
	}

	var storedBRPMiss pose.Vector
	var storedLimits []bounds.InputField
	switch status {
	case SubmittedReached:
		if (hasBRP && !brpReached) || (hasGrip && !gripReached) || len(rearLimitedBy) != 0 {
			panic("fit: SubmittedReached cannot have unmet targets or rear limits")
		}
	case SubmittedHandsOutOfRange:
		if !hasGrip || gripReached || (hasBRP && !brpReached) || len(rearLimitedBy) != 0 {
			panic("fit: SubmittedHandsOutOfRange requires unmet grip and reached or unset BRP")
		}
	case SubmittedRearLimit:
		if !hasBRP || brpReached || len(rearLimitedBy) == 0 {
			panic("fit: SubmittedRearLimit requires active unmet BRP and non-empty rear limits")
		}
		storedBRPMiss = brpMiss
		storedLimits = slices.Clone(rearLimitedBy)
	case SubmittedSaddleOffTarget:
		if !hasBRP || brpReached || len(rearLimitedBy) != 0 {
			panic("fit: SubmittedSaddleOffTarget requires active unmet BRP and empty rear limits")
		}
		storedBRPMiss = brpMiss
	default:
		panic(fmt.Sprintf("fit: invalid SubmittedStatus %q", status))
	}

	return SubmittedFit{
		status:        status,
		hasBRP:        hasBRP,
		brpTarget:     brpTarget,
		brpReached:    hasBRP && brpReached,
		brpMiss:       storedBRPMiss,
		rearLimitedBy: storedLimits,
		hasGrip:       hasGrip,
		enteredGrip:   enteredGrip,
		gripTarget:    gripTarget,
		gripReached:   hasGrip && gripReached,
		gripR:         gripR,
		gripMiss:      gripMiss,
		valid:         true,
	}
}

func (f SubmittedFit) requireValid() {
	if !f.valid {
		panic("fit: uninitialized zero-value SubmittedFit")
	}
}

// Valid reports whether f was constructed via EvaluateSubmitted.
func (f SubmittedFit) Valid() bool {
	return f.valid
}

// Status returns the submitted build's fit classification.
func (f SubmittedFit) Status() SubmittedStatus {
	f.requireValid()
	return f.status
}

// BRPTarget returns the active BRP target in DynamicWorld and true when set.
func (f SubmittedFit) BRPTarget() (pose.Point, bool) {
	f.requireValid()
	if !f.hasBRP {
		return pose.Point{}, false
	}
	return f.brpTarget, true
}

// BRPReached reports whether an active BRP target was reached by the submitted
// build.
func (f SubmittedFit) BRPReached() bool {
	f.requireValid()
	return f.hasBRP && f.brpReached
}

// BRPMiss returns BRPTarget - placed BRP and true when an active BRP target
// was missed by the submitted build.
func (f SubmittedFit) BRPMiss() (pose.Vector, bool) {
	f.requireValid()
	if !f.hasBRP || f.brpReached {
		return pose.Vector{}, false
	}
	return f.brpMiss, true
}

// RearLimitedBy returns a defensive copy of the rear joint inputs limiting BRP
// reach when Status() == SubmittedRearLimit, and false otherwise.
func (f SubmittedFit) RearLimitedBy() ([]bounds.InputField, bool) {
	f.requireValid()
	if f.status != SubmittedRearLimit {
		return nil, false
	}
	return slices.Clone(f.rearLimitedBy), true
}

// EnteredGripTarget returns the user-entered HandGrip target in DynamicWorld
// and true when a HandGrip target is active.
func (f SubmittedFit) EnteredGripTarget() (pose.Point, bool) {
	f.requireValid()
	if !f.hasGrip {
		return pose.Point{}, false
	}
	return f.enteredGrip, true
}

// GripTarget returns the effective (coupled) HandGrip target in DynamicWorld
// and true when a HandGrip target is active.
func (f SubmittedFit) GripTarget() (pose.Point, bool) {
	f.requireValid()
	if !f.hasGrip {
		return pose.Point{}, false
	}
	return f.gripTarget, true
}

// GripReached reports whether an active HandGrip target was reached inside the
// GripOval by the submitted build.
func (f SubmittedFit) GripReached() bool {
	f.requireValid()
	return f.hasGrip && f.gripReached
}

// GripR returns the submitted build's normalized elliptical distance on the
// active GripOval and true when a HandGrip target is active.
func (f SubmittedFit) GripR() (float64, bool) {
	f.requireValid()
	if !f.hasGrip {
		return 0, false
	}
	return f.gripR, true
}

// GripMiss returns GripTarget - placed HandGrip in DynamicWorld and true when
// a HandGrip target is active.
func (f SubmittedFit) GripMiss() (pose.Vector, bool) {
	f.requireValid()
	if !f.hasGrip {
		return pose.Vector{}, false
	}
	return f.gripMiss, true
}

func rearMatchesFitted(subSeated *assembly.SeatedFrameset, fitted RearSetup) bool {
	return math.Abs(subSeated.Seatpost().Insertion().Value-fitted.seated.Seatpost().Insertion().Value) <= rearMatchTol &&
		math.Abs(subSeated.RailHead().RailOffset().Value-fitted.seated.RailHead().RailOffset().Value) <= rearMatchTol &&
		math.Abs(float64(subSeated.DynamicRailPitchDeg()-fitted.seated.DynamicRailPitchDeg())) <= rearMatchTol
}

// EvaluateSubmitted evaluates an already-assembled build against target and
// oval in the Dynamic state. When target.BRP is active, fittedRear must be the
// RearSetup produced by FitRear for that BRP target on build's frameset,
// seatpost, and saddle; when target.BRP is nil, fittedRear must be nil.
// Panics if build is nil/uninitialized, oval is uninitialized, a HandGrip target
// has no hand relation, or fittedRear
// disagrees with build or target.BRP.
func EvaluateSubmitted(
	build *assembly.Build,
	target assembly.FitTarget,
	oval GripOval,
	fittedRear *RearSetup,
) (SubmittedFit, error) {
	subSeated := build.SeatedFrameset()
	oval.requireValid()
	if target.BRP == nil && target.HandGrip == nil {
		return SubmittedFit{}, fmt.Errorf("submitted build evaluation requires at least one active fit target")
	}
	if target.BRP != nil {
		if fittedRear == nil {
			panic("fit: EvaluateSubmitted requires fittedRear when BRP target is active")
		}
		fittedRear.requireValid()
		fittedBRP, hasBRP := fittedRear.BRPTarget()
		if !hasBRP || fittedBRP != *target.BRP {
			panic("fit: EvaluateSubmitted fittedRear BRP target does not match target.BRP")
		}
		if subSeated.Frameset() != fittedRear.seated.Frameset() ||
			subSeated.Seatpost().Seatpost() != fittedRear.seated.Seatpost().Seatpost() ||
			subSeated.Saddle() != fittedRear.seated.Saddle() {
			panic("fit: EvaluateSubmitted fittedRear hardware does not match build")
		}
	} else if fittedRear != nil {
		panic("fit: EvaluateSubmitted received fittedRear without an active BRP target")
	}
	if target.HandGrip != nil && !isFinitePoint(*target.HandGrip) {
		return SubmittedFit{}, bounds.NewInputError(bounds.InputFitTargetGrip, "HandGrip fit target must be finite, got (%v, %v) mm", target.HandGrip.X(), target.HandGrip.Y())
	}

	// When the submitted build's rear matches fittedRear, classify directly
	// through fittedRear (and AttachAndEvaluate when HandGrip is active) so
	// sub-micron rear_limit outcomes stay identical to FitFrontBuilds.
	if target.BRP != nil && rearMatchesFitted(subSeated, *fittedRear) {
		if target.HandGrip != nil {
			ev, err := fittedRear.AttachAndEvaluate(
				build.Bounds().StemSpacers.Value,
				build.Stem(),
				build.Handlebar(),
				*target.HandGrip,
				oval,
			)
			if err != nil {
				return SubmittedFit{}, err
			}
			brpReached := len(fittedRear.limitedBy) == 0
			brpMiss, _ := ev.BRPMiss()
			gripReached := oval.Contains(ev.GripTarget(), ev.Placement().Handlebar.HandGrip.Origin())
			return newSubmittedFit(
				submittedStatusFromBuild(ev.Status()),
				true, *target.BRP, brpReached, brpMiss, ev.RearLimitedBy(),
				true, *target.HandGrip, ev.GripTarget(), gripReached, ev.GripR(), ev.GripMiss(),
			), nil
		}
		if len(fittedRear.limitedBy) > 0 {
			return newSubmittedFit(
				SubmittedRearLimit,
				true, *target.BRP, false, fittedRear.brpMiss, fittedRear.limitedBy,
				false, pose.Point{}, pose.Point{}, false, 0, pose.Vector{},
			), nil
		}
		return newSubmittedFit(
			SubmittedReached,
			true, *target.BRP, true, pose.Vector{}, nil,
			false, pose.Point{}, pose.Point{}, false, 0, pose.Vector{},
		), nil
	}

	// Otherwise evaluate directly from build's precomputed Dynamic landmarks
	// without re-assembling the front cockpit or invoking FitRear at a custom pitch.
	submittedBRP := subSeated.DynamicSaddle().BRP.Origin()
	var (
		hasBRP     bool
		brpTarget  pose.Point
		brpReached bool
		brpMiss    pose.Vector
	)
	if target.BRP != nil {
		hasBRP = true
		brpTarget = *target.BRP
		brpMiss = brpTarget.Sub(submittedBRP)
		if !isFinite(brpMiss.X()) || !isFinite(brpMiss.Y()) {
			return SubmittedFit{}, fmt.Errorf("submitted BRP miss is not finite")
		}
		brpReached = brpMiss.Norm() <= manualBRPTolMm
	}

	var (
		hasGrip     bool
		enteredGrip pose.Point
		gripTarget  pose.Point
		gripReached bool
		gripR       float64
		gripMiss    pose.Vector
	)
	if target.HandGrip != nil {
		hasGrip = true
		enteredGrip = *target.HandGrip
		if target.Hands == nil {
			panic("fit: EvaluateSubmitted requires target.Hands when a HandGrip target is active")
		}
		gripTarget = target.Hands.GripTarget(submittedBRP)
		placedGrip := build.DynamicHandlebar().HandGrip.Origin()
		gripMiss = gripTarget.Sub(placedGrip)
		gripR = oval.NormalizedRadius(gripTarget, placedGrip)
		if !isFinite(gripR) || !isFinite(gripMiss.X()) || !isFinite(gripMiss.Y()) {
			return SubmittedFit{}, fmt.Errorf("submitted grip fit metric is not finite")
		}
		gripReached = oval.Contains(gripTarget, placedGrip)
	}

	var status SubmittedStatus
	switch {
	case hasBRP && !brpReached:
		status = SubmittedSaddleOffTarget
	case hasGrip:
		status = submittedStatusFromBuild(classifyStatus(false, gripR))
	default:
		status = SubmittedReached
	}
	return newSubmittedFit(
		status,
		hasBRP, brpTarget, brpReached, brpMiss, nil,
		hasGrip, enteredGrip, gripTarget, gripReached, gripR, gripMiss,
	), nil
}
