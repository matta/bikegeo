// The fixed-height intersection: where the circle of one BRP height about BB
// meets the seatpost's reachable BRP parallelogram. A saddle moved fore-aft at
// a fixed leg extension follows that circle, so rear fitting and fit coverage
// both read the reachable BRP angles from it.

package assembly

import (
	"fmt"
	"math"
	"slices"

	"github.com/matta/bikegeo/internal/pose"
)

// BRPAngleRange spans counter-clockwise angle deltas about BB from a
// reference heading: FrontDelta is the forward (clockwise) end and RearDelta
// the rearward end, FrontDelta ≤ RearDelta.
type BRPAngleRange struct {
	FrontDelta, RearDelta pose.Deg
}

// BRPCircleReach is where the circle of one BRP height about BB meets the
// reachable BRP parallelogram. When InRange, BRPAngleRange gives the reachable
// angles as deltas from the reference heading, placed on the turn nearest it.
// Otherwise HeightMissMm is the circle's height minus the nearest reachable
// BRP height.
type BRPCircleReach struct {
	InRange bool
	BRPAngleRange
	HeightMissMm float64
}

// IntersectBRPCircle intersects the circle of radiusMm about bb with the
// parallelogram whose four corners are given in order around it, reporting
// angles as deltas from reference. The boundary events split the circle into
// arcs that each lie wholly inside or outside. A point of tangency is
// reachable even when its two arcs are not. It returns an error when the
// circle meets the parallelogram in more than one interval.
func IntersectBRPCircle(bb pose.Point, radiusMm float64, reference pose.Heading, corners [4]pose.Point) (BRPCircleReach, error) {
	roundoffMm := circleRoundoffMm(radiusMm)
	nearestMm, farthestMm := math.Inf(1), 0.0
	var crossings []pose.Deg
	addCrossing := func(radial pose.Vector) {
		if heading, ok := radial.Heading(); ok {
			crossings = append(crossings, heading.Sub(reference).Wrapped())
		}
	}
	for index, corner := range corners {
		start := corner.Sub(bb)
		end := corners[(index+1)%len(corners)].Sub(bb)
		startHeight, endHeight := start.Norm(), end.Norm()
		farthestMm = max(farthestMm, startHeight)
		startOnCircle := math.Abs(startHeight-radiusMm) <= roundoffMm
		endOnCircle := math.Abs(endHeight-radiusMm) <= roundoffMm
		if startOnCircle {
			addCrossing(start)
		}
		edge := end.Sub(start)
		lengthMm := edge.Norm()
		if lengthMm == 0 {
			nearestMm = min(nearestMm, startHeight)
			continue
		}
		direction := edge.Scale(1 / lengthMm)
		projectionMm := start.Neg().Dot(direction)
		closestMm := start.Add(direction.Scale(min(max(projectionMm, 0), lengthMm))).Norm()
		nearestMm = min(nearestMm, closestMm)
		if radiusMm < closestMm-roundoffMm || radiusMm > max(startHeight, endHeight)+roundoffMm {
			continue
		}
		addInteriorCrossing := func(alongMm float64) {
			// Vertices are already considered on their own, including when
			// adjacent edges are collinear, tangent at a vertex, or have zero length.
			if alongMm > roundoffMm && alongMm < lengthMm-roundoffMm {
				addCrossing(start.Add(direction.Scale(alongMm)))
			}
		}
		lineDistanceMm := start.Add(direction.Scale(projectionMm)).Norm()
		if math.Abs(radiusMm-lineDistanceMm) <= roundoffMm {
			if !startOnCircle && !endOnCircle {
				addInteriorCrossing(projectionMm)
			}
			continue
		}
		switch {
		case startOnCircle && endOnCircle:
			// Both intersections have already been counted as vertices.
		case startOnCircle:
			// The other intersection is the reflection of the vertex in
			// the line's closest point to BB.
			addInteriorCrossing(2 * projectionMm)
		case endOnCircle:
			addInteriorCrossing(2*projectionMm - lengthMm)
		default:
			// The line's closest point and either intersection form a right
			// triangle with BB. Factoring the difference of squares keeps the
			// short leg accurate near tangency.
			halfChordMm := math.Sqrt(radiusMm-lineDistanceMm) * math.Sqrt(radiusMm+lineDistanceMm)
			addInteriorCrossing(projectionMm - halfChordMm)
			addInteriorCrossing(projectionMm + halfChordMm)
		}
	}
	if inBRPRegion(bb, corners) {
		nearestMm = 0
	}
	switch {
	case radiusMm < nearestMm-roundoffMm:
		return BRPCircleReach{HeightMissMm: radiusMm - nearestMm}, nil
	case radiusMm > farthestMm+roundoffMm:
		return BRPCircleReach{HeightMissMm: radiusMm - farthestMm}, nil
	}

	slices.Sort(crossings)
	crossings = slices.Compact(crossings)
	angles := BRPAngleRange{FrontDelta: -180, RearDelta: 180}
	foundGap := false
	for index, before := range crossings {
		next := crossings[(index+1)%len(crossings)]
		after := next
		if index == len(crossings)-1 {
			after += 360
		}
		midpoint := bb.Add(pose.Along(reference.Turn((before+after)/2), radiusMm))
		if inBRPRegion(midpoint, corners) {
			continue
		}
		if foundGap {
			return BRPCircleReach{}, fmt.Errorf("target BRP circle meets the saddle region in multiple intervals")
		}
		foundGap = true
		// The range is the complement of the gap. Place its midpoint on the
		// turn nearest the reference, keeping a range across ±180° continuous.
		angles = BRPAngleRange{FrontDelta: next, RearDelta: before}
		if angles.RearDelta < angles.FrontDelta {
			angles.RearDelta += 360
		}
		if (angles.FrontDelta+angles.RearDelta)/2 >= 180 {
			angles.FrontDelta -= 360
			angles.RearDelta -= 360
		}
	}
	return BRPCircleReach{InRange: true, BRPAngleRange: angles}, nil
}

// circleRoundoffMm absorbs roundoff when the circle meets a vertex or is
// tangent to an edge. A few ULPs keep the ends at the actual hardware limits.
func circleRoundoffMm(radiusMm float64) float64 {
	return 4 * (radiusMm - math.Nextafter(radiusMm, 0))
}

// nearestToBRPCircle returns the point of the parallelogram whose distance
// from bb is nearest radiusMm, for a circle that misses it. A circle too small
// takes the parallelogram's point nearest BB, which is unique because the
// region is convex. A circle too large takes its farthest corner, and corners
// equally far are told apart by the one at the smaller angle from reference.
func nearestToBRPCircle(bb pose.Point, radiusMm float64, reference pose.Heading, corners [4]pose.Point) pose.Point {
	roundoffMm := circleRoundoffMm(radiusMm)
	var best pose.Point
	bestGap, bestTurn := math.Inf(1), pose.Deg(0)
	consider := func(point pose.Point) {
		gap := math.Abs(bb.DistanceTo(point) - radiusMm)
		var turn pose.Deg
		if heading, ok := point.Sub(bb).Heading(); ok {
			turn = pose.Deg(math.Abs(float64(heading.Sub(reference).Wrapped())))
		}
		if gap < bestGap-roundoffMm || (gap <= bestGap+roundoffMm && turn < bestTurn) {
			best, bestGap, bestTurn = point, gap, turn
		}
	}
	for index, corner := range corners {
		consider(corner)
		start := corner.Sub(bb)
		edge := corners[(index+1)%len(corners)].Sub(corner)
		lengthMm := edge.Norm()
		if lengthMm == 0 {
			continue
		}
		direction := edge.Scale(1 / lengthMm)
		if projectionMm := start.Neg().Dot(direction); projectionMm > 0 && projectionMm < lengthMm {
			consider(corner.Add(direction.Scale(projectionMm)))
		}
	}
	return best
}

// inBRPRegion reports whether point lies in the parallelogram whose four
// corners are given in order around it.
func inBRPRegion(point pose.Point, corners [4]pose.Point) bool {
	insertion, rails := corners[1].Sub(corners[0]), corners[3].Sub(corners[0])
	insertionHeading, insertionOK := insertion.Heading()
	railHeading, railOK := rails.Heading()
	if !insertionOK || !railOK {
		return false // A zero-area region can contribute points, but no arcs.
	}
	insertionMm, railMm, ok := pose.DecomposeAlong(point.Sub(corners[0]), insertionHeading, railHeading)
	return ok && insertionMm >= 0 && insertionMm <= insertion.Norm() && railMm >= 0 && railMm <= rails.Norm()
}
