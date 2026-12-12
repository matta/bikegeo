// Continuous 2-DoF rear and front cockpit fitting against BRP and HandGrip
// targets.

package assembly

import (
	"fmt"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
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

// Fitting records a continuous 2-DoF rear/front fit setup, its forward
// placement (the final check), and which hardware limits stopped it.
type Fitting struct {
	Target    FitTarget // copies of the requested landmark targets
	Placement Placement // forward placement of the fitted build
	Outcome   FitOutcome
	// LimitedBy lists the fitted inputs that sit on a hardware bound, in the
	// order InputSeatpostInsertion, InputSaddleRailOffset, InputStemSpacers,
	// InputStemLength; nil when every target was reached.
	LimitedBy []bounds.InputField
}

// BrpMiss returns target − placed BRP (world mm), and false when the target has no BRP.
func (f Fitting) BrpMiss() (pose.Vector, bool) {
	if f.Target.BRP == nil {
		return pose.Vector{}, false
	}
	return f.Target.BRP.Sub(f.Placement.Saddle.BRP.Origin()), true
}

// GripMiss returns coupled HandGrip target − placed HandGrip (world mm), and
// false when the target has no HandGrip. The coupled target moves with the
// placed saddle BRP (see FitTarget.CoupledHandGrip), so a saddle held off its
// target by a hardware limit does not inflate the cockpit miss; Target itself
// stays the rider's requested targets.
func (f Fitting) GripMiss() (pose.Vector, bool) {
	coupled, ok := f.Target.CoupledHandGrip(f.Placement.Saddle.BRP.Origin())
	if !ok {
		return pose.Vector{}, false
	}
	return coupled.Sub(f.Placement.Handlebar.HandGrip.Origin()), true
}

// FrontCockpitDoF represents a SeatedFrameset paired with a stem angle, clamp
// height, stem length range, and handlebar whose steerer spacer stack and
// continuous stem length are still open.
type FrontCockpitDoF struct {
	seated            *SeatedFrameset
	stemAngleDeg      pose.Deg
	stemClampHeightMm float64
	stemLenRange      bounds.BoundedRange
	stemExtJoint      bounds.SlideJoint
	bar               parts.Handlebar
	probeBuild        *Build
}

// OpenFrontCockpit validates the continuous front-cockpit parameters on seated
// and probes once at (0 mm spacers, stemLenRange.Min()) to construct the
// 2-DoF affine HandGrip sheet in DynamicWorld.
func OpenFrontCockpit(
	seated *SeatedFrameset,
	stemAngleDeg pose.Deg,
	stemClampHeightMm float64,
	stemLenRange bounds.BoundedRange,
	bar parts.Handlebar,
) (*FrontCockpitDoF, error) {
	seated.requireValid()
	if !bar.Valid() {
		panic("assembly: invalid Handlebar")
	}
	if !stemLenRange.Valid() || !isFinite(stemLenRange.Min()) || !isFinite(stemLenRange.Max()) || stemLenRange.Min() <= 0 {
		return nil, fmt.Errorf("stem length range must be finite with 0 < min <= max")
	}
	probeStem, err := parts.NewStem(stemClampHeightMm, stemLenRange.Min(), stemAngleDeg)
	if err != nil {
		return nil, err
	}
	stemExtJoint, _, err := seated.Frameset().Steerer().StemExtensionJoint(0, stemClampHeightMm, stemAngleDeg, stemLenRange)
	if err != nil {
		return nil, err
	}
	probeBuild, err := seated.AttachFront(0, probeStem, bar)
	if err != nil {
		return nil, err
	}
	return &FrontCockpitDoF{
		seated:            seated,
		stemAngleDeg:      stemAngleDeg,
		stemClampHeightMm: stemClampHeightMm,
		stemLenRange:      stemLenRange,
		stemExtJoint:      stemExtJoint,
		bar:               bar,
		probeBuild:        probeBuild,
	}, nil
}

func (d *FrontCockpitDoF) requireValid() {
	if d == nil || d.seated == nil || d.probeBuild == nil {
		panic("assembly: uninitialized FrontCockpitDoF")
	}
}

// Planar2DoF returns the 2-DoF affine HandGrip surface in DynamicWorld
// parameterized by (StemSpacers, StemLength).
func (d *FrontCockpitDoF) Planar2DoF() Planar2DoF {
	d.requireValid()
	steerer := d.seated.Frameset().Steerer()
	steererInWorld := d.probeBuild.DynamicStem().SteererInWorld
	return Planar2DoF{
		Origin: d.probeBuild.DynamicHandlebar().HandGrip.Origin(),
		AxisA:  ProjectSlideJoint(steerer.SpacersJoint(), 0, steererInWorld),
		AxisB:  ProjectSlideJoint(d.stemExtJoint, d.stemLenRange.Min(), steererInWorld),
	}
}

// Clamp locks the front cockpit at spacersMm and stemLengthMm, returning an
// immutable Build.
func (d *FrontCockpitDoF) Clamp(spacersMm, stemLengthMm float64) (*Build, error) {
	d.requireValid()
	if _, err := d.stemLenRange.Bind(bounds.InputStemLength, stemLengthMm); err != nil {
		return nil, err
	}
	stem, err := parts.NewStem(d.stemClampHeightMm, stemLengthMm, d.stemAngleDeg)
	if err != nil {
		return nil, err
	}
	return d.seated.AttachFront(spacersMm, stem, d.bar)
}

// FitToGrip solves the front cockpit's Planar2DoF for target with
// PriorityNearest and clamps the resulting Build. It fits exactly the point it
// is given; callers pass the coupled HandGrip target (FitTarget.CoupledHandGrip).
func (d *FrontCockpitDoF) FitToGrip(target pose.Point) (*Build, []bounds.InputField, error) {
	d.requireValid()
	if !isFinitePoint(target) {
		return nil, nil, invalidInput(bounds.InputFitTargetGrip, "HandGrip fit target must be finite, got (%v, %v) mm", target.X(), target.Y())
	}
	spacers, length, limited, ok := SolvePlanar2DoF(d.Planar2DoF(), target, PriorityNearest)
	if !ok {
		return nil, nil, fmt.Errorf("stem axis is parallel to the steerer; cannot fit the cockpit")
	}
	build, err := d.Clamp(spacers, length)
	if err != nil {
		return nil, nil, err
	}
	if len(limited) == 0 {
		if miss := target.Sub(build.DynamicHandlebar().HandGrip.Origin()); miss.Norm() > 1e-6 {
			return nil, nil, fmt.Errorf("cockpit fitting forward check missed target by %v mm", miss.Norm())
		}
	}
	return build, limited, nil
}
