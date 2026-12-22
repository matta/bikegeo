// Fit targets and the relation that places the HandGrip target when the
// saddle is held off its BRP target.

package assembly

import (
	"errors"

	"github.com/matta/bikegeo/internal/pose"
)

// FitTarget holds the landmark targets for fitting, in ambient world
// coordinates (BB at origin, +X forward, +Y up, mm). A landmark that is not
// set is not fitted, and the inputs that would fit it are kept from the setup.
//
// Targets are points because that is how they are measured. A BRP height and
// angle would name the same point, and would turn measured coordinates into
// decimals nobody measured. The rear fit needs only the point's distance and
// heading from BB.
//
// NewFitTarget is the only way to build a non-empty FitTarget; its fields are
// unexported so a target cannot disagree with the hand relation it carries.
// The zero value is the empty target, which fits nothing. The hand relation
// says where the HandGrip target sits once the saddle is placed, and exists
// exactly when a HandGrip target is set.
type FitTarget struct {
	brp      *pose.Point // saddle BRP target in DynamicWorld
	handGrip *pose.Point // handlebar HandGrip target in DynamicWorld
	hands    HandRelation
}

// BRP returns the saddle BRP target in DynamicWorld, and false when none is
// set.
func (t FitTarget) BRP() (pose.Point, bool) {
	if t.brp == nil {
		return pose.Point{}, false
	}
	return *t.brp, true
}

// HandGrip returns the handlebar HandGrip target in DynamicWorld as entered,
// and false when none is set.
func (t FitTarget) HandGrip() (pose.Point, bool) {
	if t.handGrip == nil {
		return pose.Point{}, false
	}
	return *t.handGrip, true
}

// Hands returns the relation that places the HandGrip target once the saddle
// is placed. It is non-nil exactly when HandGrip reports a target.
func (t FitTarget) Hands() HandRelation { return t.hands }

// HandsMode names how the HandGrip target relates to the saddle.
type HandsMode int

const (
	// HandsNone is the mode of a target with no HandGrip target.
	HandsNone HandsMode = iota
	// HandsCoupled moves the HandGrip target with the placed saddle.
	HandsCoupled
	// HandsFixed keeps the HandGrip target where it was entered.
	HandsFixed
)

// Reasons NewFitTarget rejects a combination of targets and hand mode.
var (
	// ErrGripWithoutHands means a HandGrip target came without a hand mode.
	ErrGripWithoutHands = errors.New("a grip target needs a hands mode")
	// ErrHandsWithoutGrip means a hand mode came without a HandGrip target.
	ErrHandsWithoutGrip = errors.New("a hands mode needs a grip target")
	// ErrCoupledWithoutBRP means coupled hands came without a BRP target to
	// couple to.
	ErrCoupledWithoutBRP = errors.New("coupled hands need a BRP target")
)

// NewFitTarget returns the FitTarget for the given targets, copying them, with
// the hand relation mode selects. It rejects a mode that does not match the
// targets: a grip target needs HandsCoupled or HandsFixed, those modes need a
// grip target, and HandsCoupled also needs a BRP target.
func NewFitTarget(brp, grip *pose.Point, mode HandsMode) (FitTarget, error) {
	var t FitTarget
	if brp != nil {
		p := *brp
		t.brp = &p
	}
	switch {
	case grip == nil && mode != HandsNone:
		return FitTarget{}, ErrHandsWithoutGrip
	case grip == nil:
		return t, nil
	case mode == HandsNone:
		return FitTarget{}, ErrGripWithoutHands
	}
	g := *grip
	t.handGrip = &g
	switch mode {
	case HandsCoupled:
		if brp == nil {
			return FitTarget{}, ErrCoupledWithoutBRP
		}
		t.hands = CoupledToBRP(*brp, g)
	case HandsFixed:
		t.hands = FixedHands(g)
	case HandsNone:
		// Unreachable: a grip target with HandsNone returned above.
		return FitTarget{}, ErrGripWithoutHands
	}
	return t, nil
}

// HandRelation gives the HandGrip target the cockpit should be fit to once the
// saddle is placed. Build one with CoupledToBRP or FixedHands.
type HandRelation interface {
	// GripTarget returns the HandGrip target for a saddle whose BRP sits at
	// placedBRP, in DynamicWorld.
	GripTarget(placedBRP pose.Point) pose.Point
	sealed()
}

type coupledToBRP struct{ brpToGrip pose.Vector }

// CoupledToBRP returns the relation in which the rider's hands are positioned
// relative to where they sit, not relative to the bottom bracket. When a
// hardware limit (a seat-tube insertion stop or a rail-slide limit) holds the
// saddle off its BRP target, the HandGrip target moves with the saddle by the
// same displacement:
//
//	brpToGrip = grip − brp
//	GripTarget(placedBRP) = placedBRP + brpToGrip
//
// When the saddle reaches its target exactly the result equals grip.
func CoupledToBRP(brp, grip pose.Point) HandRelation {
	return coupledToBRP{brpToGrip: grip.Sub(brp)}
}

func (c coupledToBRP) GripTarget(placedBRP pose.Point) pose.Point {
	return placedBRP.Add(c.brpToGrip)
}

func (coupledToBRP) sealed() {}

type fixedHands struct{ grip pose.Point }

// FixedHands returns the relation in which the HandGrip target stays where it
// was entered however the saddle is placed.
func FixedHands(grip pose.Point) HandRelation { return fixedHands{grip: grip} }

func (f fixedHands) GripTarget(pose.Point) pose.Point { return f.grip }

func (fixedHands) sealed() {}
