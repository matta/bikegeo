// Fit target coupling and continuous 2-DoF rear saddle fitting outcomes.

package assembly

import (
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/pose"
)

// FitTarget holds the landmark targets for fitting and scoring, in ambient
// world coordinates (BB at origin, +X forward, +Y up, mm). A nil landmark is
// not fitted, and the inputs that would fit it are kept from the setup.
type FitTarget struct {
	BRP      *pose.Point // saddle BRP target in DynamicWorld
	HandGrip *pose.Point // handlebar HandGrip target in DynamicWorld
}

// CoupledHandGrip returns the HandGrip target the cockpit should be fit to
// when the saddle sits at placedBrp, and false when t has no HandGrip.
//
// The rider's hands are positioned relative to where they sit, not relative
// to the bottom bracket. When a hardware limit (a seat-tube insertion stop or
// a rail-slide limit) holds the saddle off its BRP target, the HandGrip
// target therefore moves with the saddle by the same displacement:
//
//	brpToHbOffset   = HandGrip target − BRP target
//	coupledHbTarget = placedBrp + brpToHbOffset
//
// placedBrp and the result are in DynamicWorld (BB at the origin, +X forward,
// +Y up, mm). When the saddle reaches its target exactly the result equals
// *t.HandGrip. When t has no BRP target (a BRP-off fit) there is nothing to
// couple to, and the result is *t.HandGrip unchanged.
func (t FitTarget) CoupledHandGrip(placedBrp pose.Point) (pose.Point, bool) {
	if t.HandGrip == nil {
		return pose.Point{}, false
	}
	if t.BRP == nil {
		return *t.HandGrip, true
	}
	brpToHbOffset := t.HandGrip.Sub(*t.BRP)
	return placedBrp.Add(brpToHbOffset), true
}

// FitGateGripNormalizedRadius is the largest normalized radius that passes
// the HandGrip gate. A radius of 1 lies on the edge of the fit oval centered
// on the coupled HandGrip target (see FitTarget.CoupledHandGrip).
const FitGateGripNormalizedRadius = 1.0

// The BRP gate requires the absolute vertical and horizontal misses to be
// within their respective limits in millimeters.
const (
	FitGateBrpYMm = 2.0
	FitGateBrpXMm = 10.0
)

// FitOutcome says whether a Fitting reached its target or stopped at a hardware limit.
type FitOutcome string

const (
	FitReached FitOutcome = "reached"
	FitLimited FitOutcome = "limited"
)

// Fitting records a continuous 2-DoF rear saddle fit setup, its forward
// placement (the final check), and which hardware limits stopped it.
type Fitting struct {
	BRPTarget pose.Point // requested saddle BRP target in DynamicWorld
	Placement Placement  // forward placement of the fitted build
	Outcome   FitOutcome
	// LimitedBy lists the fitted saddle inputs that sit on a hardware bound,
	// in the order InputSeatpostInsertion, InputSaddleRailOffset; nil when the
	// BRP target was reached.
	LimitedBy []bounds.InputField
}

// BrpMiss returns BRPTarget − placed BRP (world mm).
func (f Fitting) BrpMiss() pose.Vector {
	return f.BRPTarget.Sub(f.Placement.Saddle.BRP.Origin())
}
