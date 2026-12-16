// Where HandGrip sits for one stem and handlebar at any spacer stack, so
// fitting can try every stack on a frameset without mounting the cockpit for
// each one.

package assembly

import (
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// HandGripLine defines HandGrip's DynamicWorld position for one stem and
// handlebar on one frameset, at every spacer stack the steerer allows. Build
// it with Frameset.HandGripLine.
//
// HandGrip moves in a straight line along the steerer as spacers are added.
// Spacers slide the stem and bar rigidly up the steerer without turning them,
// so the stem's heading in DynamicWorld doesn't depend on the stack, and
// neither does the bar's clamp turn, which is set from that heading. HandGrip
// is therefore its zero-spacer position plus the stack times the steerer's
// direction per millimeter. The seatpost and saddle play no part, which is why
// the line belongs to the frameset.
//
// HandGrip computes that sum directly for each stack, never by adding up
// steps, so every caller gets the same point for the same stack. It agrees
// with the HandGrip of AttachFront's placement only to within floating-point
// round-off, because that placement composes the stack into its transforms
// rather than adding it at the end. Fit figures come from this line; a drawn
// placement may differ from them by that round-off.
type HandGripLine struct {
	atZeroSpacers pose.Point
	perSpacerMm   pose.Vector
	spacers       bounds.SlideJoint
	valid         bool
}

// HandGripLine mounts stem and bar on fs's steerer at zero spacers, through
// the same mounting AttachFront uses, and returns the line HandGrip follows as
// spacers are added. It panics if bar is invalid.
func (fs *Frameset) HandGripLine(stem parts.Stem, bar parts.Handlebar) (HandGripLine, error) {
	fs.requireValid()
	if !bar.Valid() {
		panic("assembly: invalid Handlebar")
	}
	steerer := fs.Steerer()
	front, err := mountFront(steerer, fs.FrameToWorld(bounds.Dynamic), 0, stem, bar)
	if err != nil {
		return HandGripLine{}, err
	}
	joint := steerer.SpacersJoint()
	return HandGripLine{
		atZeroSpacers: front.dynHandlebar.HandGrip.Origin(),
		perSpacerMm:   front.dynStem.SteererInWorld.ApplyVector(joint.StepPerMm()),
		spacers:       joint,
		valid:         true,
	}, nil
}

func (l HandGripLine) requireValid() {
	if !l.valid {
		panic("assembly: uninitialized HandGripLine")
	}
}

// HandGrip returns HandGrip's DynamicWorld position on a stack of spacersMm.
// It rejects a stack the steerer doesn't allow with the same input error
// AttachFront gives.
func (l HandGripLine) HandGrip(spacersMm float64) (pose.Point, error) {
	l.requireValid()
	if _, err := l.spacers.Allowed().Bind(l.spacers.Field(), spacersMm); err != nil {
		return pose.Point{}, err
	}
	return l.atZeroSpacers.Add(l.perSpacerMm.Scale(spacersMm)), nil
}
