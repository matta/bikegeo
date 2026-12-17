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
	// manualBRPToleranceMm matches a manually positioned saddle against an active BRP
	// target at the same sub-nanometer tolerance SolvePlanar2DoF uses.
	manualBRPToleranceMm = 1e-9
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
	// SubmittedRearLimit means the submitted rear is the fitted one, held at
	// the BRP target's height but off its angle by a seatpost insertion or
	// saddle rail stop.
	SubmittedRearLimit SubmittedStatus = SubmittedStatus(StatusRearLimit)
	// SubmittedHeightOutOfRange means the submitted rear is the fitted one,
	// and no seatpost position reaches the BRP target's height.
	SubmittedHeightOutOfRange SubmittedStatus = SubmittedStatus(StatusHeightOutOfRange)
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
	case StatusHeightOutOfRange:
		return SubmittedHeightOutOfRange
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
	offTargetMiss pose.Vector // target − placed BRP on SubmittedSaddleOffTarget
	rear          rearMiss
	rearLimitedBy []bounds.InputField
	hasGrip       bool
	enteredGrip   pose.Point // user-entered HandGrip target in DynamicWorld
	gripTarget    pose.Point // effective (coupled) HandGrip target in DynamicWorld
	gripReached   bool
	gripMissRatio float64
	gripMiss      pose.Vector
	valid         bool
}

func newSubmittedFit(
	status SubmittedStatus,
	hasBRP bool,
	brpTarget pose.Point,
	brpReached bool,
	offTargetMiss pose.Vector,
	rear rearMiss,
	rearLimitedBy []bounds.InputField,
	hasGrip bool,
	enteredGrip pose.Point,
	gripTarget pose.Point,
	gripReached bool,
	gripMissRatio float64,
	gripMiss pose.Vector,
) SubmittedFit {
	if !hasBRP && !hasGrip {
		panic("fit: SubmittedFit requires at least one active target")
	}
	if hasBRP && !isFinitePoint(brpTarget) {
		panic("fit: non-finite BRP target in SubmittedFit")
	}
	if status == SubmittedSaddleOffTarget && (!isFinite(offTargetMiss.X()) || !isFinite(offTargetMiss.Y())) {
		panic("fit: non-finite BRP miss in SubmittedFit")
	}
	if hasGrip {
		if !isFinite(gripMissRatio) || gripMissRatio < 0 {
			panic(fmt.Sprintf("fit: invalid GripMissRatio %v", gripMissRatio))
		}
		if !isFinitePoint(enteredGrip) || !isFinitePoint(gripTarget) || !isFinite(gripMiss.X()) || !isFinite(gripMiss.Y()) {
			panic("fit: non-finite grip metrics in SubmittedFit")
		}
		if gripReached && gripMissRatio > MaxNormalizedRadius+OvalRadiusTolerance {
			panic(fmt.Sprintf("fit: reached grip has GripMissRatio %v > %v", gripMissRatio, MaxNormalizedRadius))
		}
		if !gripReached && gripMissRatio <= MaxNormalizedRadius+OvalRadiusTolerance {
			panic(fmt.Sprintf("fit: unreached grip has GripMissRatio %v <= %v", gripMissRatio, MaxNormalizedRadius))
		}
	}

	var storedOffTarget pose.Vector
	storedRear := rearMiss{rearStatus: StatusReached}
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
	case SubmittedRearLimit, SubmittedHeightOutOfRange:
		if !hasBRP || brpReached || len(rearLimitedBy) == 0 || SubmittedStatus(rear.rearStatus) != status {
			panic(fmt.Sprintf("fit: %s requires active unmet BRP missed the same way and non-empty rear limits", status))
		}
		storedRear = rear
		storedLimits = slices.Clone(rearLimitedBy)
	case SubmittedSaddleOffTarget:
		if !hasBRP || brpReached || len(rearLimitedBy) != 0 {
			panic("fit: SubmittedSaddleOffTarget requires active unmet BRP and empty rear limits")
		}
		storedOffTarget = offTargetMiss
	default:
		panic(fmt.Sprintf("fit: invalid SubmittedStatus %q", status))
	}

	return SubmittedFit{
		status:        status,
		hasBRP:        hasBRP,
		brpTarget:     brpTarget,
		brpReached:    hasBRP && brpReached,
		offTargetMiss: storedOffTarget,
		rear:          storedRear,
		rearLimitedBy: storedLimits,
		hasGrip:       hasGrip,
		enteredGrip:   enteredGrip,
		gripTarget:    gripTarget,
		gripReached:   hasGrip && gripReached,
		gripMissRatio: gripMissRatio,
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

// BRPMiss returns BRPTarget − placed BRP and true when Status() is
// SubmittedSaddleOffTarget: the submitted saddle settings place BRP off
// target, away from any fitted rear stop.
func (f SubmittedFit) BRPMiss() (pose.Vector, bool) {
	f.requireValid()
	if f.status != SubmittedSaddleOffTarget {
		return pose.Vector{}, false
	}
	return f.offTargetMiss, true
}

// BRPAngleMiss returns the BRP target's chart angle minus the placed BRP's and
// true when Status() is SubmittedRearLimit, as RearSetup.BRPAngleMiss
// describes.
func (f SubmittedFit) BRPAngleMiss() (pose.Deg, bool) {
	f.requireValid()
	return f.rear.angleMiss()
}

// BRPHeightMiss returns the BRP target's height minus the placed BRP's and
// true when Status() is SubmittedHeightOutOfRange.
func (f SubmittedFit) BRPHeightMiss() (float64, bool) {
	f.requireValid()
	return f.rear.heightMiss()
}

// RearLimitedBy returns a defensive copy of the rear joint inputs limiting BRP
// reach when Status() is SubmittedRearLimit or SubmittedHeightOutOfRange, and
// false otherwise.
func (f SubmittedFit) RearLimitedBy() ([]bounds.InputField, bool) {
	f.requireValid()
	if f.status != SubmittedRearLimit && f.status != SubmittedHeightOutOfRange {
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

// GripMissRatio returns how far the submitted build's HandGrip lies from its
// target relative to the active GripOval, whose edge is 1, as
// Build.GripMissRatio defines it. It returns false when the query gave no
// HandGrip target, since there is nothing to miss.
func (f SubmittedFit) GripMissRatio() (float64, bool) {
	f.requireValid()
	if !f.hasGrip {
		return 0, false
	}
	return f.gripMissRatio, true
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

// GripMissDistanceMm returns the Euclidean distance in millimeters between
// GripTarget and the placed HandGrip, and true when a HandGrip target is
// active.
func (f SubmittedFit) GripMissDistanceMm() (float64, bool) {
	f.requireValid()
	if !f.hasGrip {
		return 0, false
	}
	return f.gripMiss.Norm(), true
}

func rearMatchesFitted(subSeated *assembly.SeatedFrameset, fitted RearSetup) bool {
	return math.Abs(subSeated.Seatpost().Insertion().Value-fitted.seated.Seatpost().Insertion().Value) <= rearMatchTol &&
		math.Abs(subSeated.RailHead().RailOffset().Value-fitted.seated.RailHead().RailOffset().Value) <= rearMatchTol &&
		math.Abs(float64(subSeated.DynamicRailPitchDeg()-fitted.seated.DynamicRailPitchDeg())) <= rearMatchTol
}

// EvaluateSubmitted evaluates an already-assembled build against target and
// oval in the Dynamic state. When target has a BRP target, fittedRear must be the
// RearSetup produced by FitRear for that BRP target on build's frameset,
// seatpost, and saddle; when it has none, fittedRear must be nil.
// Panics if build is nil/uninitialized, oval is uninitialized, or fittedRear
// disagrees with build or target's BRP.
func EvaluateSubmitted(
	build *assembly.Build,
	target assembly.FitTarget,
	oval GripOval,
	fittedRear *RearSetup,
) (SubmittedFit, error) {
	subSeated := build.SeatedFrameset()
	oval.requireValid()
	targetBRP, hasTargetBRP := target.BRP()
	targetGrip, hasTargetGrip := target.HandGrip()
	if !hasTargetBRP && !hasTargetGrip {
		return SubmittedFit{}, fmt.Errorf("submitted build evaluation requires at least one active fit target")
	}
	if hasTargetBRP {
		if fittedRear == nil {
			panic("fit: EvaluateSubmitted requires fittedRear when BRP target is active")
		}
		fittedRear.requireValid()
		fittedBRP, hasBRP := fittedRear.BRPTarget()
		if !hasBRP || fittedBRP != targetBRP {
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
	if hasTargetGrip && !isFinitePoint(targetGrip) {
		return SubmittedFit{}, bounds.NewInputError(bounds.InputFitTargetGrip, "HandGrip fit target must be finite, got (%v, %v) mm", targetGrip.X(), targetGrip.Y())
	}

	// When the submitted build's rear matches fittedRear, classify directly
	// through fittedRear (and AttachAndEvaluate when HandGrip is active) so
	// sub-micron rear outcomes stay identical to VisitCockpits and PlaceCockpit.
	if hasTargetBRP && rearMatchesFitted(subSeated, *fittedRear) {
		brpReached := fittedRear.rearStatus == StatusReached
		if hasTargetGrip {
			ev, err := fittedRear.AttachAndEvaluate(
				build.Bounds().StemSpacers.Value,
				build.Stem(),
				build.Handlebar(),
				target.Hands(),
				oval,
			)
			if err != nil {
				return SubmittedFit{}, err
			}
			gripReached := insideOval(ev.GripMissRatio())
			return newSubmittedFit(
				submittedStatusFromBuild(ev.Status()),
				true, targetBRP, brpReached, pose.Vector{}, fittedRear.rearMiss, ev.RearLimitedBy(),
				true, targetGrip, ev.GripTarget(), gripReached, ev.GripMissRatio(), ev.GripMiss(),
			), nil
		}
		return newSubmittedFit(
			SubmittedStatus(fittedRear.rearStatus),
			true, targetBRP, brpReached, pose.Vector{}, fittedRear.rearMiss, fittedRear.limitedBy,
			false, pose.Point{}, pose.Point{}, false, 0, pose.Vector{},
		), nil
	}

	// Otherwise evaluate directly from build's precomputed Dynamic saddle
	// without invoking FitRear at a custom pitch. HandGrip comes from the
	// frameset's HandGripLine, the one definition every grip figure uses, so
	// this build's grip figures match those of the same cockpit fitted above.
	submittedBRP := subSeated.DynamicSaddle().BRP.Origin()
	var (
		hasBRP     bool
		brpTarget  pose.Point
		brpReached bool
		brpMiss    pose.Vector
	)
	if hasTargetBRP {
		hasBRP = true
		brpTarget = targetBRP
		brpMiss = brpTarget.Sub(submittedBRP)
		if !isFinite(brpMiss.X()) || !isFinite(brpMiss.Y()) {
			return SubmittedFit{}, fmt.Errorf("submitted BRP miss is not finite")
		}
		brpReached = brpMiss.Norm() <= manualBRPToleranceMm
	}

	var (
		hasGrip       bool
		enteredGrip   pose.Point
		gripTarget    pose.Point
		gripReached   bool
		gripMissRatio float64
		gripMiss      pose.Vector
	)
	if hasTargetGrip {
		hasGrip = true
		enteredGrip = targetGrip
		gripTarget = target.Hands().GripTarget(submittedBRP)
		line, err := subSeated.Frameset().HandGripLine(build.Stem(), build.Handlebar())
		if err != nil {
			return SubmittedFit{}, err
		}
		placedGrip, err := line.HandGrip(build.Bounds().StemSpacers.Value)
		if err != nil {
			return SubmittedFit{}, err
		}
		gripMiss = gripTarget.Sub(placedGrip)
		gripMissRatio = oval.NormalizedRadius(gripTarget, placedGrip)
		if !isFinite(gripMissRatio) || !isFinite(gripMiss.X()) || !isFinite(gripMiss.Y()) {
			return SubmittedFit{}, fmt.Errorf("submitted grip fit metric is not finite")
		}
		gripReached = insideOval(gripMissRatio)
	}

	var status SubmittedStatus
	switch {
	case hasBRP && !brpReached:
		status = SubmittedSaddleOffTarget
	case hasGrip:
		status = submittedStatusFromBuild(classifyStatus(StatusReached, gripMissRatio))
	default:
		status = SubmittedReached
	}
	return newSubmittedFit(
		status,
		hasBRP, brpTarget, brpReached, brpMiss, rearMiss{rearStatus: StatusReached}, nil,
		hasGrip, enteredGrip, gripTarget, gripReached, gripMissRatio, gripMiss,
	), nil
}
