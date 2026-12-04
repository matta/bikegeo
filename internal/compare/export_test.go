package compare

import "github.com/matta/bikegeo/internal/pose"

// GripAt returns where r's linear spacer model puts stem's hand grip on a
// spacersMm stack, so tests can check it against a real placement.
func (r FramesetReach) GripAt(stem int, spacersMm float64) pose.Point {
	return r.stemBaseGrips[stem].Add(pose.Along(r.spacerHeading, spacersMm))
}

// SpacerStacks returns the spacer stacks r tries.
func (r FramesetReach) SpacerStacks() []float64 {
	stacks := make([]float64, 0, r.spacers.last+1)
	for k := 0; k <= r.spacers.last; k++ {
		stacks = append(stacks, r.spacers.stack(k))
	}
	return stacks
}
