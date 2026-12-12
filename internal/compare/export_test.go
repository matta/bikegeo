package compare

import "github.com/matta/bikegeo/internal/pose"

// GripAt returns where r's linear spacer model puts stem's hand grip on a
// spacersMm stack, so tests can check it against a real placement.
func (r FramesetReach) GripAt(stem int, spacersMm float64) pose.Point {
	return r.stemBaseGrips[stem].Add(pose.Along(r.spacerHeading, spacersMm))
}

// SpacerStacks returns the spacer stacks r tries.
func (r FramesetReach) SpacerStacks() []float64 {
	count := r.spacers.Count()
	stacks := make([]float64, count)
	for k := range count {
		stacks[k] = r.spacers.At(k)
	}
	return stacks
}
