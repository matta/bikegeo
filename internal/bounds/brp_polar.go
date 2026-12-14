// Polar coordinates for BRP about BB. A fore-aft saddle move at a fixed BRP
// height follows a circle about BB, so a BRP given as a BRP height and a
// heading from BB changes one coordinate for that move, where Cartesian (x, y)
// changes both.

package bounds

import "github.com/matta/bikegeo/internal/pose"

// BRPPolar locates BRP in an ambient world by its BRP height, the BB-to-BRP
// distance, and the heading from BB to BRP (0° forward, positive
// counter-clockwise, so a larger heading puts BRP further rearward).
type BRPPolar struct {
	HeightMm float64
	Heading  pose.Heading
}

// NewBRPPolar returns brp as polar coordinates about its world's BB. It panics
// unless brp is in UnpitchedChart, StaticWorld, or DynamicWorld.
func NewBRPPolar(brp pose.Point) BRPPolar {
	bb := WorldOriginPose(brp.CoordinateSystem(), 0).Origin()
	return BRPPolar{HeightMm: bb.DistanceTo(brp), Heading: bb.AngleTo(brp)}
}

// Point returns the BRP that b locates, in the world of b's heading. It panics
// unless that world is UnpitchedChart, StaticWorld, or DynamicWorld.
func (b BRPPolar) Point() pose.Point {
	bb := WorldOriginPose(b.Heading.CoordinateSystem(), 0)
	return bb.Origin().Add(pose.Along(b.Heading, b.HeightMm))
}

// ChartAngle returns the BRP angle as frame geometry charts measure a seat
// tube angle: from horizontal on the forward side, so a larger angle puts BRP
// steeper, further forward. It is 180° minus the heading, wrapped into one
// turn, [−180°, 180°).
func (b BRPPolar) ChartAngle() pose.Deg {
	return (180 - b.Heading.Deg()).Wrapped()
}
