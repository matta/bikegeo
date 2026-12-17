// Planar 2-DoF affine solver for rear cockpit fitting: the bounded
// parallelogram of BRP positions that seatpost insertion and rail offset
// reach, and the exact solve for a point inside it.

package assembly

import (
	"fmt"
	"math"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/pose"
)

const (
	// fitBoundToleranceMm is how far past a bound a target may sit and still count
	// as reached exactly.
	fitBoundToleranceMm = 1e-9
	// boundaryToleranceMm is how close to a bound a point placed on the box's
	// boundary must be for that input to count as holding it there. Points
	// from the circle intersection carry more round-off near tangency than a
	// direct solve.
	boundaryToleranceMm = 1e-6
)

// LinearDoF describes one bounded scalar input whose landmark moves linearly
// along Heading in the target coordinate system (+1 mm of parameter increase
// advances the landmark by +1 mm along Heading):
//   - Field: input identifier reported in limited when clamped to a bound.
//   - Heading: unit-step movement direction of the landmark in the coordinate system.
//   - Range: legal parameter interval [Min, Max] in millimeters.
//   - Probe: parameter value corresponding to Planar2DoF.Origin.
type LinearDoF struct {
	Field   bounds.InputField
	Heading pose.Heading
	Range   bounds.BoundedRange
	Probe   float64
}

// ProjectSlideJoint maps joint's +1 mm movement direction from its parent
// coordinate system into parentToTarget's destination coordinate system,
// returning a LinearDoF anchored at probeVal whose Heading points along +1 mm
// of parameter increase. Panics on a zero SlideJoint, non-finite probeVal, or
// mismatched coordinate systems between joint.ParentSystem() and
// parentToTarget.Src().
func ProjectSlideJoint(joint bounds.SlideJoint, probeVal float64, parentToTarget pose.Transform) LinearDoF {
	stepInTarget := parentToTarget.ApplyVector(joint.StepPerMm())
	if !isFinite(probeVal) {
		panic(fmt.Sprintf("assembly: ProjectSlideJoint %q requires finite probeVal, got %v", joint.Field(), probeVal))
	}
	heading, ok := stepInTarget.Heading()
	if !ok {
		panic(fmt.Sprintf("assembly: ProjectSlideJoint %q has a zero-length step with no direction", joint.Field()))
	}
	return LinearDoF{
		Field:   joint.Field(),
		Heading: heading,
		Range:   joint.Allowed(),
		Probe:   probeVal,
	}
}

// Planar2DoF represents a 2D landmark surface parameterized affinely by two
// bounded scalar degrees of freedom (AxisA, AxisB) anchored at Origin (the
// landmark position when AxisA == AxisA.Probe and AxisB == AxisB.Probe).
type Planar2DoF struct {
	Origin pose.Point
	AxisA  LinearDoF
	AxisB  LinearDoF
}

func (d LinearDoF) paramFromTravel(travel float64) float64 {
	return d.Range.Clamp(d.Probe + travel)
}

// SolvePlanar2DoF solves for the parameter values (valA, valB) that place
// sheet's landmark exactly at target. It returns ok = false when target lies
// outside the bounded box by more than round-off, when the axes are parallel,
// or when target is not finite. Coordinate-system mismatches between Origin,
// target, and axis headings panic deterministically.
func SolvePlanar2DoF(sheet Planar2DoF, target pose.Point) (valA, valB float64, ok bool) {
	travelA, travelB, ok := sheet.travelTo(target)
	if !ok || !sheet.AxisA.contains(travelA) || !sheet.AxisB.contains(travelB) {
		return 0, 0, false
	}
	return sheet.AxisA.paramFromTravel(travelA), sheet.AxisB.paramFromTravel(travelB), true
}

// travelTo returns the signed travel from each probe that places sheet's
// landmark at target, ignoring bounds.
func (sheet Planar2DoF) travelTo(target pose.Point) (travelA, travelB float64, ok bool) {
	sheet.AxisA.requireValid()
	sheet.AxisB.requireValid()
	delta := target.Sub(sheet.Origin)
	travelA, travelB, ok = pose.DecomposeAlong(delta, sheet.AxisA.Heading, sheet.AxisB.Heading)
	if !ok || !isFinite(delta.X()) || !isFinite(delta.Y()) {
		return 0, 0, false
	}
	return travelA, travelB, true
}

// pointAt evaluates sheet's landmark at parameter values (valA, valB).
func (sheet Planar2DoF) pointAt(valA, valB float64) pose.Point {
	return sheet.Origin.
		Add(pose.Along(sheet.AxisA.Heading, valA-sheet.AxisA.Probe)).
		Add(pose.Along(sheet.AxisB.Heading, valB-sheet.AxisB.Probe))
}

// Corners returns the four corners of sheet's bounded box in order around it:
// (AxisA min, AxisB min), (AxisA max, AxisB min), (AxisA max, AxisB max), and
// (AxisA min, AxisB max).
func (sheet Planar2DoF) Corners() [4]pose.Point {
	a, b := sheet.AxisA.Range, sheet.AxisB.Range
	return [4]pose.Point{
		sheet.pointAt(a.Min(), b.Min()),
		sheet.pointAt(a.Max(), b.Min()),
		sheet.pointAt(a.Max(), b.Max()),
		sheet.pointAt(a.Min(), b.Max()),
	}
}

// boundaryParams returns the parameter values for point, a point on sheet's
// box boundary up to round-off, clamped into the box, and the inputs it holds
// at a bound in (AxisA, AxisB) order. The second result is never empty.
func (sheet Planar2DoF) boundaryParams(point pose.Point) (valA, valB float64, limited []bounds.InputField, ok bool) {
	travelA, travelB, ok := sheet.travelTo(point)
	if !ok {
		return 0, 0, nil, false
	}
	valA, valB = sheet.AxisA.paramFromTravel(travelA), sheet.AxisB.paramFromTravel(travelB)
	gapA, gapB := boundGap(sheet.AxisA.Range, valA), boundGap(sheet.AxisB.Range, valB)
	limitA, limitB := gapA <= boundaryToleranceMm, gapB <= boundaryToleranceMm
	if !limitA && !limitB {
		// The point came from the box's boundary, so the input nearer its
		// bound is the one holding it there.
		limitA, limitB = gapA <= gapB, gapA > gapB
	}
	// A limited input sits exactly at its bound, so round-off in solving
	// for the point never reports a setting a hair inside or past the stop.
	if limitA {
		valA = nearerBound(sheet.AxisA.Range, valA)
		limited = append(limited, sheet.AxisA.Field)
	}
	if limitB {
		valB = nearerBound(sheet.AxisB.Range, valB)
		limited = append(limited, sheet.AxisB.Field)
	}
	return valA, valB, limited, true
}

// nearerBound returns whichever bound of r lies nearer value.
func nearerBound(r bounds.BoundedRange, value float64) float64 {
	if math.Abs(value-r.Min()) <= math.Abs(value-r.Max()) {
		return r.Min()
	}
	return r.Max()
}

func (d LinearDoF) requireValid() {
	if !d.Range.Valid() {
		panic(fmt.Sprintf("assembly: LinearDoF %q has invalid BoundedRange", d.Field))
	}
	if !isFinite(d.Probe) {
		panic(fmt.Sprintf("assembly: LinearDoF %q requires finite Probe, got %v", d.Field, d.Probe))
	}
}

func (d LinearDoF) contains(travel float64) bool {
	value := d.Probe + travel
	return value >= d.Range.Min()-fitBoundToleranceMm && value <= d.Range.Max()+fitBoundToleranceMm
}

// boundGap returns how far value lies from the nearer bound of r.
func boundGap(r bounds.BoundedRange, value float64) float64 {
	return min(math.Abs(value-r.Min()), math.Abs(value-r.Max()))
}
