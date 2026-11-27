// Styling-free 2D geometry primitives in part-local millimeters so components
// can describe their physical tubes and clamp outlines without coupling to SVG
// or screen coordinates.

package parts

import "github.com/matta/bikegeo/internal/pose"

// SpanKind identifies a component outline span in a part's local Sketch.
type SpanKind string

const (
	SpanUpperCover   SpanKind = "upper_cover"
	SpanSpacers      SpanKind = "spacers"
	SpanSteererClamp SpanKind = "steerer_clamp"
	SpanStemBody     SpanKind = "stem_body"
	SpanRailClamp    SpanKind = "rail_clamp"
	SpanSaddleRail   SpanKind = "saddle_rail"
)

// LocalSpan describes an axial component span in a part's local CoordinateSystem:
// starting at StartMm along Axis's +X direction (from Axis.Origin()) and
// extending LengthMm along +X, with zero SVG/color/pixel fields.
type LocalSpan struct {
	Kind     SpanKind
	Axis     pose.Pose
	StartMm  float64
	LengthMm float64
}

// SegmentKind identifies a structural or schematic line segment in a part's
// local Sketch.
type SegmentKind string

const (
	SegChainstay       SegmentKind = "chainstay"
	SegSeatTube        SegmentKind = "seat_tube"
	SegSeatstay        SegmentKind = "seatstay"
	SegHeadTube        SegmentKind = "head_tube"
	SegLowerCup        SegmentKind = "lower_cup"
	SegForkSteerer     SegmentKind = "fork_steerer"
	SegForkRake        SegmentKind = "fork_rake"
	SegSeatpostShaft   SegmentKind = "seatpost_shaft"
	SegSeatpostSetback SegmentKind = "seatpost_setback"
	SegSaddleProfile   SegmentKind = "saddle_profile"
	SegHandlebarSweep  SegmentKind = "handlebar_sweep"
)

// LocalSegment describes a millimeter line segment between two points in the
// same part-local CoordinateSystem, with zero SVG/color/pixel fields.
type LocalSegment struct {
	Kind SegmentKind
	From pose.Point
	To   pose.Point
}

// Sketch holds the schematic millimeter spans and segments owned by a part or
// clamp in a single part-local CoordinateSystem.
type Sketch struct {
	Spans    []LocalSpan
	Segments []LocalSegment
}
