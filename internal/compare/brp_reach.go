// BRP reach at a fixed height and the hand targets coupled to that motion.

package compare

import (
	"math"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/pose"
)

// BRPReach describes the intersection of the target's BRP circle and the
// seatpost and rails' reachable region, as rear fitting finds it, with angles
// as counter-clockwise deltas from the target's.
type BRPReach struct {
	assembly.BRPCircleReach
	// HandsShort spans each run of failing nominal hand targets, from the
	// first failing sample to the last in that run.
	HandsShort []assembly.BRPAngleRange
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
	circle, err := center.intersectBRPRegion(r.brpRegion())
	if err != nil {
		return BRPReach{}, nil, err
	}
	reach := BRPReach{BRPCircleReach: circle}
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

func handsShort(angles assembly.BRPAngleRange, passes func(pose.Deg) bool) []assembly.BRPAngleRange {
	var stretches []assembly.BRPAngleRange
	short := false
	sample := func(delta pose.Deg) {
		if passes(delta) {
			short = false
			return
		}
		if !short {
			stretches = append(stretches, assembly.BRPAngleRange{FrontDelta: delta, RearDelta: delta})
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
