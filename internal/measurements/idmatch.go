// The fit landmarks reported by Matt's idmatch fit-jig session.

package measurements

import (
	"github.com/matta/bikegeo/internal/bounds"
)

// IdmatchJig returns the BRP (−219.0, 713.1) mm and HandGrip (481.0, 726.0) mm
// from the idmatch fit report (docs/RIDER_FIT.md). The jig has no suspension,
// so its readings are DynamicWorld positions as they stand. HandGrip belongs to
// the jig's flat bar.
func IdmatchJig() FitLandmarks {
	return FitLandmarks{
		BRP:      bounds.UnsafeDynamicPoint(-219.0, 713.1),
		HandGrip: bounds.UnsafeDynamicPoint(481.0, 726.0),
	}
}
