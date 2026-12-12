// Fit target coupling between saddle BRP and handlebar HandGrip.

package assembly

import (
	"github.com/matta/bikegeo/internal/pose"
)

// FitTarget holds the landmark targets for fitting, in ambient world
// coordinates (BB at origin, +X forward, +Y up, mm). A nil landmark is not
// fitted, and the inputs that would fit it are kept from the setup.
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
