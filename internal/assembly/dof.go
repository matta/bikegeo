// Planar 2-DoF affine solver and height-first boundary-clamping rules for rear
// cockpit fitting.

package assembly

import (
	"fmt"
	"math"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/pose"
)

const (
	fitBoundTolMm   = 1e-9
	fitDirectionTol = 1e-12 // treat vertical trig round-off on a horizontal direction as zero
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

func (d LinearDoF) toAdjustment() fitAdjustment {
	if !d.Range.Valid() {
		panic(fmt.Sprintf("assembly: LinearDoF %q has invalid BoundedRange", d.Field))
	}
	if !isFinite(d.Probe) {
		panic(fmt.Sprintf("assembly: LinearDoF %q requires finite Probe, got %v", d.Field, d.Probe))
	}
	return fitAdjustment{
		heading: d.Heading,
		lo:      d.Range.Min() - d.Probe,
		hi:      d.Range.Max() - d.Probe,
		field:   d.Field,
	}
}

func (d LinearDoF) paramFromTravel(travel float64) float64 {
	return d.Range.Clamp(d.Probe + travel)
}

// SolvePlanar2DoF solves for parameter values (valA, valB) inside sheet's
// bounded box so the affine landmark reaches target. When target lies outside
// the feasible box, it clamps to the boundary point that minimizes vertical
// miss |ΔY| first, breaking ties by horizontal miss |ΔX|. For a reachable
// target, limited is nil (including at a bound within round-off); otherwise
// limited lists the limiting inputs in (AxisA, AxisB) order. Parallel axes and
// non-finite targets return ok = false. Coordinate-system mismatches between
// Origin, target, and axis headings panic deterministically.
func SolvePlanar2DoF(sheet Planar2DoF, target pose.Point) (valA, valB float64, limited []bounds.InputField, ok bool) {
	delta := target.Sub(sheet.Origin)
	adjA := sheet.AxisA.toAdjustment()
	adjB := sheet.AxisB.toAdjustment()
	travelA, travelB, limited, ok := fitBox(delta, adjA, adjB)
	if !ok {
		return 0, 0, nil, false
	}
	return sheet.AxisA.paramFromTravel(travelA), sheet.AxisB.paramFromTravel(travelB), limited, true
}

// fitInterval is a closed range of signed travel values in millimeters.
type fitInterval struct{ lo, hi float64 }

func (r fitInterval) clamp(value float64) float64 { return min(max(value, r.lo), r.hi) }

func (r fitInterval) contains(value float64) bool {
	return value >= r.lo-fitBoundTolMm && value <= r.hi+fitBoundTolMm
}

// heightFirst returns the multiplier in r (in mm) that brings travel*direction
// closest to target in Y, breaking ties by distance in X. direction is a
// unit-length direction vector in target's coordinate system.
func (r fitInterval) heightFirst(target, direction pose.Vector) float64 {
	// A tiny slope can still change height appreciably over a long slide.
	// Break the height tie by X only if the whole edge is effectively level.
	slope := direction.Y()
	width := r.hi - r.lo
	if math.Abs(slope) >= fitDirectionTol || (!math.IsInf(width, 0) && math.Abs(slope)*width > fitBoundTolMm) {
		return r.clamp(target.Y() / slope)
	}
	return r.clamp(target.X() / direction.X())
}

// fitAdjustment is one fitting input in travel coordinates relative to the probe
// landmark.
type fitAdjustment struct {
	heading pose.Heading
	fitInterval
	field bounds.InputField
}

// fitEdge holds one input at a finite bound and lets the other input vary.
type fitEdge struct {
	fixed, moving fitAdjustment
	bound         float64
}

func (edge fitEdge) clampHeightFirst(delta pose.Vector) float64 {
	fixedDir := pose.Along(edge.fixed.heading, 1)
	target := delta.Sub(fixedDir.Scale(edge.bound))
	movingDir := pose.Along(edge.moving.heading, 1)
	return edge.moving.heightFirst(target, movingDir)
}

func boundaryMiss(delta pose.Vector, adjustments [2]fitAdjustment, travel [2]float64) pose.Vector {
	dirA, dirB := pose.Along(adjustments[0].heading, 1), pose.Along(adjustments[1].heading, 1)
	return delta.Sub(dirA.Scale(travel[0]).Add(dirB.Scale(travel[1])))
}

func prefersHeightFirst(miss, best pose.Vector) bool {
	x, y := math.Abs(miss.X()), math.Abs(miss.Y())
	bestX, bestY := math.Abs(best.X()), math.Abs(best.Y())
	if math.Abs(y-bestY) > fitBoundTolMm {
		return y < bestY
	}
	return x < bestX-fitBoundTolMm
}

// fitBox returns signed travel (in mm) along directions a and b to reach delta.
func fitBox(delta pose.Vector, a, b fitAdjustment) (da, db float64, limited []bounds.InputField, ok bool) {
	da, db, ok = pose.DecomposeAlong(delta, a.heading, b.heading)
	if !ok || !isFinite(delta.X()) || !isFinite(delta.Y()) {
		return 0, 0, nil, false
	}
	if a.contains(da) && b.contains(db) {
		return a.clamp(da), b.clamp(db), nil, true
	}

	adjustments := [2]fitAdjustment{a, b}
	var best [2]float64
	var bestMiss pose.Vector
	haveBest := false
	for fixed, adj := range adjustments {
		moving := 1 - fixed
		for _, bound := range [...]float64{adj.lo, adj.hi} {
			if math.IsInf(bound, 0) {
				continue
			}
			edge := fitEdge{fixed: adj, moving: adjustments[moving], bound: bound}
			travel := edge.clampHeightFirst(delta)
			var setting [2]float64
			setting[fixed], setting[moving] = bound, travel
			miss := boundaryMiss(delta, adjustments, setting)
			if !haveBest || prefersHeightFirst(miss, bestMiss) {
				best, bestMiss, haveBest = setting, miss, true
			}
		}
	}

	for i, adj := range adjustments {
		if math.Abs(best[i]-adj.lo) <= fitBoundTolMm || math.Abs(best[i]-adj.hi) <= fitBoundTolMm {
			limited = append(limited, adj.field)
		}
	}
	return best[0], best[1], limited, true
}
