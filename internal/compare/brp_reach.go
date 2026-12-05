// BRP reach at a fixed height and the hand targets coupled to that motion.

package compare

import (
	"fmt"
	"math"
	"slices"

	"github.com/matta/bikegeo/internal/pose"
)

// BRPAngleRange spans counter-clockwise deltas from the nominal target.
type BRPAngleRange struct {
	FrontDelta, RearDelta pose.Deg
}

// BRPReach describes the intersection of the target's BRP circle and the
// seatpost and rails' reachable region. When InRange is false, HeightMissMm
// is the target BRP height minus the closest reachable BRP height.
type BRPReach struct {
	InRange bool
	BRPAngleRange
	HeightMissMm float64
	// HandsShort spans each run of failing nominal hand targets, from the
	// first failing sample to the last in that run.
	HandsShort []BRPAngleRange
}

// BRPLandmark describes one requested delta. When the build reaches the
// target BRP height, Miss is zero if the landmark is reachable and otherwise
// gives the landmark minus the nearer end. HandsPassing counts neighborhood
// hand targets only at a reachable landmark.
type BRPLandmark struct {
	Delta, Miss  pose.Deg
	HandsPassing int
}

func (r FramesetReach) describeBRPReach(center polarCenter, neighborhood FitNeighborhood, deltas []pose.Deg) (BRPReach, []BRPLandmark, error) {
	reach, err := center.intersectBRPRegion(r.brpRegion())
	if err != nil {
		return BRPReach{}, nil, err
	}
	landmarks := make([]BRPLandmark, len(deltas))
	for index, delta := range deltas {
		landmarks[index].Delta = delta
	}
	if !reach.InRange {
		return reach, landmarks, nil
	}
	handOffset := center.handOffset(0, 0)
	reach.HandsShort = handsShort(reach.BRPAngleRange, func(delta pose.Deg) bool {
		return r.HandReachable(center.brp(delta, 0).Add(handOffset))
	})
	if len(landmarks) == 0 {
		return reach, landmarks, nil
	}
	handDistances, handAngles := neighborhood.HandDistances(), neighborhood.HandAngles()
	midpoint := (reach.FrontDelta + reach.RearDelta) / 2
	for index := range landmarks {
		landmark := &landmarks[index]
		// Place the landmark on the turn nearest the range's midpoint so a
		// range crossing ±180° agrees with circular equivalence.
		delta := midpoint + (landmark.Delta - midpoint).Wrapped()
		switch {
		case delta < reach.FrontDelta:
			landmark.Miss = delta - reach.FrontDelta
		case delta > reach.RearDelta:
			landmark.Miss = delta - reach.RearDelta
		default:
			brp := center.brp(delta, 0)
			for _, distance := range handDistances {
				for _, angle := range handAngles {
					if r.HandReachable(brp.Add(center.handOffset(distance, angle))) {
						landmark.HandsPassing++
					}
				}
			}
		}
	}
	return reach, landmarks, nil
}

func handsShort(angles BRPAngleRange, passes func(pose.Deg) bool) []BRPAngleRange {
	var stretches []BRPAngleRange
	short := false
	sample := func(delta pose.Deg) {
		if passes(delta) {
			short = false
			return
		}
		if !short {
			stretches = append(stretches, BRPAngleRange{FrontDelta: delta, RearDelta: delta})
			short = true
		}
		stretches[len(stretches)-1].RearDelta = delta
	}
	sample(angles.FrontDelta)
	// Index tenths from the nominal target, so the grid neither starts at the
	// front end nor accumulates rounding error as it advances.
	for tenth := int(math.Ceil(float64(angles.FrontDelta) * 10)); ; tenth++ {
		delta := pose.Deg(tenth) / 10
		if delta >= angles.RearDelta {
			break
		}
		if delta > angles.FrontDelta {
			sample(delta)
		}
	}
	if angles.RearDelta > angles.FrontDelta {
		sample(angles.RearDelta)
	}
	return stretches
}

// intersectBRPCircle takes the four corners in order around a parallelogram.
// The boundary events split the circle into arcs that each lie wholly inside
// or outside. A point of tangency is reachable even when its two arcs are not.
func intersectBRPCircle(bb pose.Point, radiusMm float64, target pose.Heading, corners [4]pose.Point) (BRPReach, error) {
	// Absorb roundoff when the circle meets a vertex or is tangent to an
	// edge. A few ULPs keep the ends at the actual hardware limits.
	roundoffMm := 4 * (radiusMm - math.Nextafter(radiusMm, 0))
	nearestMm, farthestMm := math.Inf(1), 0.0
	var crossings []pose.Deg
	addCrossing := func(radial pose.Vector) {
		if heading, ok := radial.Heading(); ok {
			crossings = append(crossings, heading.Sub(target).Wrapped())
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
		return BRPReach{HeightMissMm: radiusMm - nearestMm}, nil
	case radiusMm > farthestMm+roundoffMm:
		return BRPReach{HeightMissMm: radiusMm - farthestMm}, nil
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
		midpoint := bb.Add(pose.Along(target.Turn((before+after)/2), radiusMm))
		if inBRPRegion(midpoint, corners) {
			continue
		}
		if foundGap {
			return BRPReach{}, fmt.Errorf("target BRP circle meets the saddle region in multiple intervals")
		}
		foundGap = true
		// The range is the complement of the gap. Place its midpoint on the
		// turn nearest the target, keeping a range across ±180° continuous.
		angles = BRPAngleRange{FrontDelta: next, RearDelta: before}
		if angles.RearDelta < angles.FrontDelta {
			angles.RearDelta += 360
		}
		if (angles.FrontDelta+angles.RearDelta)/2 >= 180 {
			angles.FrontDelta -= 360
			angles.RearDelta -= 360
		}
	}
	return BRPReach{InRange: true, BRPAngleRange: angles}, nil
}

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
