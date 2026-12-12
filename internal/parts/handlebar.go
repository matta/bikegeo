// Handlebar side-view clamp-to-grip offset and rigid stem-clamp mounting.

package parts

import (
	"fmt"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/pose"
)

// Handlebar is a validated handlebar defined by its side-view clamp-to-grip
// displacement vector in HandlebarLocal (origin at BarClamp). The stem clamp
// holds the bar at one fixed turn that puts HandlebarLocal's +X axis
// horizontally forward and +Y vertically up in DynamicWorld. Construct
// instances with NewHandlebar.
//
// The vector is measured, not derived from published rise and sweep: makers'
// conventions for those differ, and bar roll, which also sets grip and wrist
// orientation, varies by rider. Fitting never adjusts roll.
type Handlebar struct {
	clampToGrip pose.Vector
	valid       bool
}

// NewHandlebar validates the sagittal clamp-to-grip displacement vector, given
// in DynamicWorld (the millimeter offset from BarClamp center to the hand-grip
// point as the bike is ridden), and returns an immutable Handlebar holding it in
// HandlebarLocal. Passing a zero-value or wrong-CoordinateSystem vector panics
// deterministically.
func NewHandlebar(clampToGrip pose.Vector) (Handlebar, error) {
	if clampToGrip.CoordinateSystem() != bounds.DynamicWorld {
		panic(fmt.Sprintf("parts: NewHandlebar requires %s vector, got %s", bounds.DynamicWorld, clampToGrip.CoordinateSystem()))
	}
	if !isFinite(clampToGrip.X()) || !isFinite(clampToGrip.Y()) {
		return Handlebar{}, fmt.Errorf("handlebar grip offset must be finite, got (%v, %v) mm", clampToGrip.X(), clampToGrip.Y())
	}
	// HandlebarLocal's axes are parallel to DynamicWorld's once clamped.
	barToDynamic := handlebarMint.UnsafeRotation(bounds.DynamicWorld, 0)
	return Handlebar{
		clampToGrip: barToDynamic.Inverse().ApplyVector(clampToGrip),
		valid:       true,
	}, nil
}

func (h Handlebar) requireValid() {
	if !h.valid {
		panic("parts: uninitialized zero-value Handlebar")
	}
}

// Valid reports whether h was constructed via NewHandlebar.
func (h Handlebar) Valid() bool {
	return h.valid
}

// ClampToGrip returns the 2D sagittal displacement vector from BarClamp center
// to the hand-grip point in HandlebarLocal.
func (h Handlebar) ClampToGrip() pose.Vector {
	h.requireValid()
	return h.clampToGrip
}

// GripInBar returns the 2D sagittal hand-grip position in HandlebarLocal.
func (h Handlebar) GripInBar() pose.Point {
	h.requireValid()
	return handlebarMint.Origin().Add(h.clampToGrip)
}

// LocalSketch returns the handlebar's sagittal schematic segment from
// BarClamp center (0, 0) to GripInBar() in HandlebarLocal.
func (h Handlebar) LocalSketch() Sketch {
	h.requireValid()
	return Sketch{
		Segments: []LocalSegment{
			{
				Kind: SegHandlebarSweep,
				From: handlebarMint.Origin(),
				To:   h.GripInBar(),
			},
		},
	}
}

// BarTurnForWorldHorizontal returns the physical clamp rotation (CCW relative
// to StemLocal's +X extension heading) that orients HandlebarLocal's +X axis
// horizontally forward (0° heading) in stemHeadingInWorld's ambient world
// coordinate system (StaticWorld or DynamicWorld). It panics deterministically
// if stemHeadingInWorld is not in StaticWorld or DynamicWorld.
func BarTurnForWorldHorizontal(stemHeadingInWorld pose.Heading) pose.Deg {
	if _, ok := bounds.LoadStateForWorld(stemHeadingInWorld.CoordinateSystem()); !ok {
		panic(fmt.Sprintf("parts: BarTurnForWorldHorizontal requires %s or %s heading, got %s",
			bounds.StaticWorld, bounds.DynamicWorld, stemHeadingInWorld.CoordinateSystem()))
	}
	return bounds.WorldHeading(stemHeadingInWorld.CoordinateSystem(), 0).Sub(stemHeadingInWorld)
}

// ClampedHandlebar is a handlebar locked at a physical rotation relative to
// StemLocal. Placing it through different barClampInTarget transforms
// (StaticWorld vs. DynamicWorld) moves the bar rigidly with the stem without
// re-leveling to gravity.
type ClampedHandlebar struct {
	bar               Handlebar
	clampTurnFromStem pose.Deg
	barInStem         pose.Transform
}

// MountHandlebar clamps bar onto barClamp at physical rotation clampTurnFromStem
// (CCW from StemLocal's +X axis to HandlebarLocal's +X axis). It panics
// deterministically on a zero Handlebar or wrong-CoordinateSystem BarClampPort,
// and returns an error if barClamp.ClampInParent or clampTurnFromStem is non-finite.
func MountHandlebar(barClamp BarClampPort, bar Handlebar, clampTurnFromStem pose.Deg) (ClampedHandlebar, error) {
	if !bar.Valid() {
		panic("parts: invalid Handlebar")
	}
	if !barClamp.ClampInParent.Src().Valid() || !barClamp.ClampInParent.Dst().Valid() {
		panic("parts: BarClampPort.ClampInParent has invalid CoordinateSystem")
	}
	if barClamp.ClampInParent.Src() != StemLocal {
		panic(fmt.Sprintf("parts: MountHandlebar coordinate system mismatch (want source %s, got %s → %s)",
			StemLocal, barClamp.ClampInParent.Src(), barClamp.ClampInParent.Dst()))
	}
	if !isFinitePoint(barClamp.ClampInParent.OriginInDst()) || !isFinite(float64(barClamp.ClampInParent.HeadingInDst().Deg())) {
		return ClampedHandlebar{}, fmt.Errorf("bar clamp transform must be finite")
	}
	if !isFinite(float64(clampTurnFromStem)) {
		return ClampedHandlebar{}, fmt.Errorf("handlebar clamp rotation must be finite, got %v°", clampTurnFromStem)
	}
	barInStem := handlebarMint.UnsafeAnchor(stemMint.OriginPose().Turn(clampTurnFromStem))
	return ClampedHandlebar{
		bar:               bar,
		clampTurnFromStem: clampTurnFromStem,
		barInStem:         barInStem,
	}, nil
}

func (c ClampedHandlebar) requireValid() {
	if !c.bar.Valid() {
		panic("parts: uninitialized zero-value ClampedHandlebar")
	}
}

// Handlebar returns the mounted Handlebar specification.
func (c ClampedHandlebar) Handlebar() Handlebar {
	c.requireValid()
	return c.bar
}

// BarInStem returns the rigid transform mapping HandlebarLocal into StemLocal.
func (c ClampedHandlebar) BarInStem() pose.Transform {
	c.requireValid()
	return c.barInStem
}

// LocalSketch returns the mounted handlebar's schematic segment in HandlebarLocal.
func (c ClampedHandlebar) LocalSketch() Sketch {
	c.requireValid()
	return c.bar.LocalSketch()
}

// HandlebarPlacement holds the Pose-valued sagittal landmarks and node
// transform produced for a mounted handlebar in a target coordinate system:
//   - BarClamp: incoming stem bar-clamp attachment pose.
//   - BarCenter: the handlebar's center at BarClamp, turned by the locked clamp
//     angle relative to the stem.
//   - HandGrip: sagittal hand-grip landmark in the mounted handlebar orientation.
//   - BarInWorld: rigid transform mapping HandlebarLocal into the target
//     coordinate system (omitted from JSON snapshots).
type HandlebarPlacement struct {
	BarClamp   pose.Pose      `json:"bar_clamp"`
	BarCenter  pose.Pose      `json:"bar_center"`
	HandGrip   pose.Pose      `json:"hand_grip"`
	BarInWorld pose.Transform `json:"-"`
}

// Place maps the mounted handlebar's landmarks through barClampInTarget
// (StemLocal → target coordinate system, such as StaticWorld, DynamicWorld, or
// FrameLocal). It panics deterministically if barClampInTarget does not have
// StemLocal as its source coordinate system.
func (c ClampedHandlebar) Place(barClampInTarget pose.Transform) HandlebarPlacement {
	c.requireValid()
	barInTarget := pose.Compose(c.barInStem, barClampInTarget)
	barClampPose := barClampInTarget.PoseInDst()
	barCenter := barInTarget.PoseInDst()
	handGrip := barInTarget.ApplyPose(pose.NewPose(c.bar.GripInBar(), 0))
	return HandlebarPlacement{
		BarClamp:   barClampPose,
		BarCenter:  barCenter,
		HandGrip:   handGrip,
		BarInWorld: barInTarget,
	}
}
