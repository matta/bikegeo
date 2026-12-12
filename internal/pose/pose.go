// Package pose provides 2D planar points, displacement vectors, fluent turtle
// poses, and rigid transforms tagged at runtime with an opaque CoordinateSystem.
//
// The types enforce three geometric invariants:
//
//  1. Affine separation (Point vs. Vector): positions and displacement vectors
//     are distinct concrete types. A Vector has no fixed origin and carries
//     signed displacements in millimeters (not unit-normalized unless explicitly
//     constructed with unit norm, such as Along(h, 1)). Subtracting two Points
//     in the same CoordinateSystem yields a Vector; adding a Vector to a Point
//     in the same CoordinateSystem yields a Point; adding two Points is
//     unrepresentable, and Euclidean length (Norm) exists only on Vector.
//
//  2. Coordinate-system isolation (CoordinateSystem): every Point, Vector,
//     Heading, Pose, and Transform carries a non-zero CoordinateSystem
//     registered via NewCoordinateSystem. CoordinateSystem identifies both a
//     coordinate system's datum origin (0, 0) and its (+X, +Y) axes.
//     Uninitialized zero-value structs have an invalid zero CoordinateSystem
//     and panic immediately on first use; operations across mismatched
//     CoordinateSystems panic with both coordinate system names. Registration
//     also returns the system's only SystemMint, the authority to create values
//     in it from raw numbers and to declare (with the Unsafe methods) how it
//     sits in another system; the tag alone can do neither. Other packages
//     derive values from ones they are handed. Tags are checked at run time
//     rather than by type parameters, which keeps the API free of generic
//     boilerplate while unit tests still catch every mix-up.
//
//  3. Fluent turtle Pose & rigid Transform: a Pose places a turtle at an
//     Origin() in its CoordinateSystem whose Heading() sets its local +X
//     direction (local +Y is 90° counter-clockwise). Advance, Turn, and Face
//     chain fluently as methods. A SystemMint's UnsafeAnchor returns a rigid
//     Transform mapping its system into a parent Pose's CoordinateSystem.
//
//  4. Origin-free Rotation: a Rotation maps Vectors (never Points or Poses)
//     from coordinate system Src into Dst by turning them through the angle
//     between the two systems' +X axes. It names a change of axes that has no
//     meaningful datum origin, such as carrying a displacement measured along
//     a seatpost shaft into a world, without inventing a fake origin.
//
// Callers build 2D placements by turning and advancing a Pose
// (p.Turn(...).Advance(...)) and chaining rigid transforms with Compose, never
// by computing angles such as 90° − seat tube angle by hand. A local Point
// offset suits a coupled 2D displacement, such as a frame's (reach, stack) from
// the bottom bracket to the head tube top, and the 2D projection of a 3D
// offset, such as a handlebar grip.
package pose

import (
	"encoding/json"
	"fmt"
	"math"
	"sync"
)

const radPerDeg = math.Pi / 180.0

var (
	systemMu    sync.RWMutex
	systemNames = []string{"<uninitialized>"}
)

// CoordinateSystem identifies a specific 2D coordinate system (both its datum
// origin and its +X/+Y axes). It is a read-only tag: holding one lets code
// compare and check systems but not create values from raw numbers, which takes
// the system's SystemMint. The zero value is invalid; register coordinate
// systems via NewCoordinateSystem.
type CoordinateSystem struct{ id uint16 }

// NewCoordinateSystem allocates a unique non-zero CoordinateSystem, records its
// human-readable name, and returns it with the only SystemMint for it.
func NewCoordinateSystem(name string) (CoordinateSystem, SystemMint) {
	if name == "" {
		panic("pose: NewCoordinateSystem requires a non-empty name")
	}
	systemMu.Lock()
	defer systemMu.Unlock()
	if len(systemNames) > math.MaxUint16 {
		panic("pose: CoordinateSystem table overflow")
	}
	id := uint16(len(systemNames))
	systemNames = append(systemNames, name)
	system := CoordinateSystem{id: id}
	return system, SystemMint{system: system}
}

// Valid reports whether s is a registered non-zero CoordinateSystem.
func (s CoordinateSystem) Valid() bool {
	return s.id != 0
}

// String returns the coordinate system's registered name, or "<uninitialized>"
// for the zero CoordinateSystem.
func (s CoordinateSystem) String() string {
	if s.id == 0 {
		return "<uninitialized>"
	}
	systemMu.RLock()
	defer systemMu.RUnlock()
	if int(s.id) < len(systemNames) {
		return systemNames[s.id]
	}
	return fmt.Sprintf("CoordinateSystem(%d)", s.id)
}

// SystemMint is the authority to originate values in one CoordinateSystem from
// raw numbers, and to declare how that system sits in or is turned relative to
// another. A CoordinateSystem is a freely shareable tag that only identifies
// and checks; whoever registers the system holds its mint and decides what to
// expose. The zero value is invalid.
type SystemMint struct{ system CoordinateSystem }

// Point returns the Point at (x, y) mm.
func (m SystemMint) Point(x, y float64) Point {
	requireValidSystem(m.system)
	return Point{x: x, y: y, system: m.system}
}

// Vector returns the Vector with signed components (dx, dy) mm.
func (m SystemMint) Vector(dx, dy float64) Vector {
	requireValidSystem(m.system)
	return Vector{x: dx, y: dy, system: m.system}
}

// Heading returns the Heading at angle deg.
func (m SystemMint) Heading(deg Deg) Heading {
	requireValidSystem(m.system)
	return Heading{deg: deg, system: m.system}
}

// Origin returns the datum origin (0, 0).
func (m SystemMint) Origin() Point {
	return m.Point(0, 0)
}

// OriginPose returns the Pose at the datum origin (0, 0) with heading 0°.
func (m SystemMint) OriginPose() Pose {
	return NewPose(m.Origin(), 0)
}

// UnsafeTransform declares that this system's datum origin sits at originInDst
// with its +X axis along headingInDst in dst. It is an unchecked axiom about
// how two coordinate systems are placed, so prefer deriving a Transform from
// existing ones with Inverse or Compose. It panics if either system is invalid,
// originInDst is not in dst, or dst is this system.
//
// See UnsafeAnchor for the contract on what originInDst and headingInDst must
// be.
func (m SystemMint) UnsafeTransform(dst CoordinateSystem, originInDst Point, headingInDst Deg) Transform {
	requireValidSystem(m.system)
	requireValidSystem(dst)
	requireSameSystem(originInDst.system, dst)
	if m.system == dst {
		panic(fmt.Sprintf("pose: UnsafeTransform requires distinct coordinate systems (%s == %s)", m.system, dst))
	}
	sin, cos := headingInDst.sincos()
	return Transform{
		src:    m.system,
		dst:    dst,
		tx:     originInDst.x,
		ty:     originInDst.y,
		cos:    cos,
		sin:    sin,
		rotDeg: headingInDst,
	}
}

// UnsafeRotation declares that this system's +X axis points along headingInDst
// in dst. It is an unchecked axiom about how two coordinate systems are turned
// relative to each other, so prefer deriving a Rotation from a Transform,
// Inverse, or ComposeRotation. It panics if either system is invalid, dst is
// this system, or the angle is not finite.
//
// headingInDst must be the physical direction of this system's +X axis as
// expressed in dst. Declare each such fact once, next to the definition of the
// system, and derive every other use from it.
func (m SystemMint) UnsafeRotation(dst CoordinateSystem, headingInDst Deg) Rotation {
	requireValidSystem(m.system)
	requireValidSystem(dst)
	if m.system == dst {
		panic(fmt.Sprintf("pose: UnsafeRotation requires distinct coordinate systems (%s == %s)", m.system, dst))
	}
	sin, cos := headingInDst.sincos()
	requireFiniteRotation(cos, sin)
	return Rotation{src: m.system, dst: dst, cos: cos, sin: sin}
}

// UnsafeAnchor declares that this system's datum origin sits at
// parentPose.Origin() with its +X axis along parentPose.Heading().
//
// Nothing checks the declaration, so the call is correct only if parentPose is
// the physical landmark that defines this system's datum, expressed in the
// parent system: BB for FrameLocal, HeadTubeTop facing up the steerer for
// SteererLocal, and so on as each system's definition states. Anchoring a
// system at any other pose produces a Transform whose tags are false even when
// its numbers look right, and every value placed through it inherits the
// error. In particular:
//   - Never anchor a system at a stand-in pose to carry another part's
//     coordinates into position (for example FrameLocal at the seat tube top
//     so a collar declared at FrameLocal's origin lands there). Place each
//     system at its own landmark and derive the rest with Compose and Inverse.
//   - Declare each placement once, next to the definition of the system or the
//     part that owns it, and wrap it in a function named for the landmark
//     (Frame.PlaceAtBB). Callers outside that package use the wrapper, never
//     the mint.
func (m SystemMint) UnsafeAnchor(parentPose Pose) Transform {
	requireSameSystem(parentPose.origin.system, parentPose.heading.system)
	return m.UnsafeTransform(parentPose.origin.system, parentPose.origin, parentPose.heading.deg)
}

//go:noinline
func panicUninitializedSystem() {
	panic("pose: uninitialized zero-value CoordinateSystem")
}

//go:noinline
func panicSystemMismatch(a, b CoordinateSystem) {
	if a.id == 0 || b.id == 0 {
		panic("pose: uninitialized zero-value CoordinateSystem")
	}
	panic(fmt.Sprintf("pose: coordinate system mismatch (%s vs %s)", a, b))
}

func requireValidSystem(s CoordinateSystem) {
	if s.id == 0 {
		panicUninitializedSystem()
	}
}

func requireSameSystem(a, b CoordinateSystem) {
	if a.id == 0 || a != b {
		panicSystemMismatch(a, b)
	}
}

// Deg is a scalar angle in degrees with no bound coordinate system, used for
// catalog dimensions, relative turns, tolerances, and user inputs.
type Deg float64

func degFromRad(rad float64) Deg {
	return Deg(rad / radPerDeg)
}

func (d Deg) rad() float64 {
	return float64(d) * radPerDeg
}

func (d Deg) sincos() (sin, cos float64) {
	if d == 0 {
		return 0, 1
	}
	return math.Sincos(d.rad())
}

func (d Deg) tan() float64 {
	return math.Tan(d.rad())
}

// Wrapped returns the angle equivalent to d modulo a full turn, in
// [−180°, 180°). Two headings point the same way exactly when the wrapped
// difference between them is zero.
func (d Deg) Wrapped() Deg {
	wrapped := Deg(math.Mod(float64(d)+180, 360))
	if wrapped < 0 {
		wrapped += 360
	}
	return wrapped - 180
}

// Heading is an absolute orientation angle in degrees within a specific
// coordinate system (0° along +X, 90° along +Y; positive angles rotate
// counter-clockwise).
type Heading struct {
	deg    Deg
	system CoordinateSystem
}

// CoordinateSystem returns h's coordinate system.
func (h Heading) CoordinateSystem() CoordinateSystem {
	return h.system
}

// Deg returns h as a raw scalar degree value.
func (h Heading) Deg() Deg {
	requireValidSystem(h.system)
	return h.deg
}

// Turn returns h rotated counter-clockwise by deltaDeg in the same CoordinateSystem.
func (h Heading) Turn(deltaDeg Deg) Heading {
	requireValidSystem(h.system)
	return Heading{deg: h.deg + deltaDeg, system: h.system}
}

// Sub returns the signed counter-clockwise angle from other to h (h − other)
// in the same CoordinateSystem.
func (h Heading) Sub(other Heading) Deg {
	requireSameSystem(h.system, other.system)
	return h.deg - other.deg
}

// Point is a 2D position in millimeters in a specific coordinate system.
// Subtracting two Points yields a Vector; adding a Vector translates a Point.
type Point struct {
	x, y   float64
	system CoordinateSystem
}

// X returns p's X coordinate in millimeters.
func (p Point) X() float64 {
	requireValidSystem(p.system)
	return p.x
}

// Y returns p's Y coordinate in millimeters.
func (p Point) Y() float64 {
	requireValidSystem(p.system)
	return p.y
}

// CoordinateSystem returns p's coordinate system.
func (p Point) CoordinateSystem() CoordinateSystem {
	return p.system
}

// Sub returns the displacement vector p − q in the same CoordinateSystem.
func (p Point) Sub(q Point) Vector {
	requireSameSystem(p.system, q.system)
	return Vector{x: p.x - q.x, y: p.y - q.y, system: p.system}
}

// Add returns the position p translated by displacement vector v in the same CoordinateSystem.
func (p Point) Add(v Vector) Point {
	requireSameSystem(p.system, v.system)
	return Point{x: p.x + v.x, y: p.y + v.y, system: p.system}
}

// RoundedToTenthMm returns p with each coordinate rounded to the nearest
// 0.1 mm, the precision bikegeo displays, in the same CoordinateSystem.
// Rounding is presentation precision, so it never changes which coordinate
// system the point is in.
func (p Point) RoundedToTenthMm() Point {
	requireValidSystem(p.system)
	return Point{x: math.Round(p.x*10) / 10, y: math.Round(p.y*10) / 10, system: p.system}
}

// OffsetTo returns the displacement vector from p to other (other − p) in the same CoordinateSystem.
func (p Point) OffsetTo(other Point) Vector {
	return other.Sub(p)
}

// DistanceTo returns the Euclidean distance in millimeters between p and other.
func (p Point) DistanceTo(other Point) float64 {
	return p.OffsetTo(other).Norm()
}

// VerticalOffsetTo returns the signed +Y offset in millimeters from p to other
// (other.Y() − p.Y()) in the same CoordinateSystem.
func (p Point) VerticalOffsetTo(other Point) float64 {
	requireSameSystem(p.system, other.system)
	return other.y - p.y
}

// AngleTo returns the heading (0° along +X, positive counter-clockwise) from p to other.
func (p Point) AngleTo(other Point) Heading {
	delta := p.OffsetTo(other)
	return Heading{deg: degFromRad(math.Atan2(delta.y, delta.x)), system: p.system}
}

// MarshalJSON serializes p as {"x_mm":..., "y_mm":...}.
func (p Point) MarshalJSON() ([]byte, error) {
	requireValidSystem(p.system)
	return json.Marshal(struct {
		XMm float64 `json:"x_mm"`
		YMm float64 `json:"y_mm"`
	}{
		XMm: p.x,
		YMm: p.y,
	})
}

// Vector is a 2D displacement vector in millimeters in a specific coordinate
// system. It carries no origin and is not unit-normalized unless explicitly
// constructed with unit norm (for example via Along(heading, 1)).
type Vector struct {
	x, y   float64
	system CoordinateSystem
}

// X returns v's X component in millimeters.
func (v Vector) X() float64 {
	requireValidSystem(v.system)
	return v.x
}

// Y returns v's Y component in millimeters.
func (v Vector) Y() float64 {
	requireValidSystem(v.system)
	return v.y
}

// CoordinateSystem returns v's coordinate system.
func (v Vector) CoordinateSystem() CoordinateSystem {
	return v.system
}

// Add returns v + w in the same CoordinateSystem.
func (v Vector) Add(w Vector) Vector {
	requireSameSystem(v.system, w.system)
	return Vector{x: v.x + w.x, y: v.y + w.y, system: v.system}
}

// Sub returns v − w in the same CoordinateSystem.
func (v Vector) Sub(w Vector) Vector {
	requireSameSystem(v.system, w.system)
	return Vector{x: v.x - w.x, y: v.y - w.y, system: v.system}
}

// Scale returns v scaled by scalar factor k.
func (v Vector) Scale(k float64) Vector {
	requireValidSystem(v.system)
	return Vector{x: v.x * k, y: v.y * k, system: v.system}
}

// Neg returns −v.
func (v Vector) Neg() Vector {
	requireValidSystem(v.system)
	return Vector{x: -v.x, y: -v.y, system: v.system}
}

// Norm returns the Euclidean length of v in millimeters.
func (v Vector) Norm() float64 {
	requireValidSystem(v.system)
	return math.Hypot(v.x, v.y)
}

// Dot returns the dot product v·other in the same CoordinateSystem.
func (v Vector) Dot(other Vector) float64 {
	requireSameSystem(v.system, other.system)
	return v.x*other.x + v.y*other.y
}

// Heading returns the direction v points (0° along +X, positive
// counter-clockwise) in v's CoordinateSystem. A zero-length vector points
// nowhere, so it returns ok = false with a zero Heading.
func (v Vector) Heading() (h Heading, ok bool) {
	requireValidSystem(v.system)
	if v.x == 0 && v.y == 0 {
		return Heading{}, false
	}
	return Heading{deg: degFromRad(math.Atan2(v.y, v.x)), system: v.system}, true
}

// MarshalJSON serializes v as {"x_mm":..., "y_mm":...}.
func (v Vector) MarshalJSON() ([]byte, error) {
	requireValidSystem(v.system)
	return json.Marshal(struct {
		XMm float64 `json:"x_mm"`
		YMm float64 `json:"y_mm"`
	}{
		XMm: v.x,
		YMm: v.y,
	})
}

// Pose is an immutable 2D position and heading in a coordinate system whose
// heading sets the turtle's local +X direction (local +Y is 90° counter-clockwise).
type Pose struct {
	origin  Point
	heading Heading
}

// NewPose creates a Pose at origin with headingDeg in origin's CoordinateSystem.
func NewPose(origin Point, headingDeg Deg) Pose {
	requireValidSystem(origin.system)
	return Pose{
		origin:  origin,
		heading: Heading{deg: headingDeg, system: origin.system},
	}
}

// Origin returns the Pose's position in millimeters.
func (p Pose) Origin() Point {
	requireValidSystem(p.origin.system)
	return p.origin
}

// Heading returns the Pose's Heading.
func (p Pose) Heading() Heading {
	requireValidSystem(p.heading.system)
	return p.heading
}

// HeadingDeg returns the Pose's heading as a scalar Deg value.
func (p Pose) HeadingDeg() Deg {
	requireValidSystem(p.heading.system)
	return p.heading.deg
}

// CoordinateSystem returns the Pose's coordinate system.
func (p Pose) CoordinateSystem() CoordinateSystem {
	return p.origin.system
}

// Advance returns a new Pose moved distMm along its local +X direction.
func (p Pose) Advance(distMm float64) Pose {
	requireSameSystem(p.origin.system, p.heading.system)
	sin, cos := p.heading.deg.sincos()
	return Pose{
		origin: Point{
			x:      p.origin.x + distMm*cos,
			y:      p.origin.y + distMm*sin,
			system: p.origin.system,
		},
		heading: p.heading,
	}
}

// Turn returns a new Pose at p's origin rotated counter-clockwise by deltaDeg.
func (p Pose) Turn(deltaDeg Deg) Pose {
	requireSameSystem(p.origin.system, p.heading.system)
	return Pose{
		origin:  p.origin,
		heading: p.heading.Turn(deltaDeg),
	}
}

// Face returns a new Pose at p's origin with its heading set directly to worldHeading.
func (p Pose) Face(worldHeading Heading) Pose {
	requireSameSystem(p.origin.system, worldHeading.system)
	return Pose{
		origin:  p.origin,
		heading: worldHeading,
	}
}

// MarshalJSON serializes a Pose's unexported origin and heading_deg for
// encoding/json CLI output.
func (p Pose) MarshalJSON() ([]byte, error) {
	requireSameSystem(p.origin.system, p.heading.system)
	return json.Marshal(struct {
		Origin     Point `json:"origin"`
		HeadingDeg Deg   `json:"heading_deg"`
	}{
		Origin:     p.origin,
		HeadingDeg: p.heading.deg,
	})
}

// Transform is a 2D rigid transformation mapping points, vectors, and poses
// from coordinate system Src into coordinate system Dst.
type Transform struct {
	src, dst CoordinateSystem
	tx, ty   float64
	cos, sin float64
	rotDeg   Deg
}

// Src returns t's source coordinate system.
func (t Transform) Src() CoordinateSystem {
	return t.src
}

// Dst returns t's destination coordinate system.
func (t Transform) Dst() CoordinateSystem {
	return t.dst
}

// ApplyPoint transforms a position from t.Src() into t.Dst() (rotation + translation).
func (t Transform) ApplyPoint(p Point) Point {
	requireValidSystem(t.dst)
	requireSameSystem(p.system, t.src)
	return Point{
		x:      t.tx + p.x*t.cos - p.y*t.sin,
		y:      t.ty + p.x*t.sin + p.y*t.cos,
		system: t.dst,
	}
}

// ApplyVector transforms a displacement vector from t.Src() into t.Dst() (rotation only).
func (t Transform) ApplyVector(v Vector) Vector {
	requireValidSystem(t.dst)
	requireSameSystem(v.system, t.src)
	return Vector{
		x:      v.x*t.cos - v.y*t.sin,
		y:      v.x*t.sin + v.y*t.cos,
		system: t.dst,
	}
}

// ApplyPose transforms a Pose from t.Src() into t.Dst().
func (t Transform) ApplyPose(p Pose) Pose {
	requireValidSystem(t.dst)
	requireSameSystem(p.origin.system, t.src)
	requireSameSystem(p.heading.system, t.src)
	return Pose{
		origin: Point{
			x:      t.tx + p.origin.x*t.cos - p.origin.y*t.sin,
			y:      t.ty + p.origin.x*t.sin + p.origin.y*t.cos,
			system: t.dst,
		},
		heading: Heading{
			deg:    p.heading.deg + t.rotDeg,
			system: t.dst,
		},
	}
}

// OriginInDst returns t.Src()'s datum origin expressed in t.Dst().
func (t Transform) OriginInDst() Point {
	requireValidSystem(t.src)
	requireValidSystem(t.dst)
	return Point{x: t.tx, y: t.ty, system: t.dst}
}

// HeadingInDst returns t.Src()'s +X heading expressed in t.Dst().
func (t Transform) HeadingInDst() Heading {
	requireValidSystem(t.src)
	requireValidSystem(t.dst)
	return Heading{deg: t.rotDeg, system: t.dst}
}

// PoseInDst returns t.Src()'s origin and +X heading as a Pose in t.Dst().
func (t Transform) PoseInDst() Pose {
	return NewPose(t.OriginInDst(), t.HeadingInDst().deg)
}

// Inverse returns the inverse rigid transformation mapping t.Dst() back into t.Src().
func (t Transform) Inverse() Transform {
	requireValidSystem(t.src)
	requireValidSystem(t.dst)
	rot := -t.rotDeg
	if rot == 0 {
		rot = 0
	}
	return Transform{
		src:    t.dst,
		dst:    t.src,
		tx:     -(t.tx*t.cos + t.ty*t.sin),
		ty:     -(-t.tx*t.sin + t.ty*t.cos),
		cos:    t.cos,
		sin:    -t.sin,
		rotDeg: rot,
	}
}

// Compose chains ab (A → B) with bc (B → C) to produce the composite rigid
// transformation (A → C).
func Compose(ab, bc Transform) Transform {
	requireValidSystem(ab.src)
	requireValidSystem(ab.dst)
	requireValidSystem(bc.src)
	requireValidSystem(bc.dst)
	if ab.dst != bc.src {
		panic(fmt.Sprintf("pose: transform compose mismatch (%s → %s cannot compose with %s → %s)", ab.src, ab.dst, bc.src, bc.dst))
	}
	return Transform{
		src:    ab.src,
		dst:    bc.dst,
		tx:     bc.tx + ab.tx*bc.cos - ab.ty*bc.sin,
		ty:     bc.ty + ab.tx*bc.sin + ab.ty*bc.cos,
		cos:    ab.cos*bc.cos - ab.sin*bc.sin,
		sin:    ab.sin*bc.cos + ab.cos*bc.sin,
		rotDeg: ab.rotDeg + bc.rotDeg,
	}
}

// Rotation is an origin-free 2D change of axes mapping displacement Vectors
// from coordinate system Src into coordinate system Dst. Because it carries no
// translation, it cannot map Points or Poses; use a Transform when both
// systems' datum origins are meaningful. The zero value is invalid.
type Rotation struct {
	src, dst CoordinateSystem
	cos, sin float64
}

// Src returns r's source coordinate system.
func (r Rotation) Src() CoordinateSystem {
	return r.src
}

// Dst returns r's destination coordinate system.
func (r Rotation) Dst() CoordinateSystem {
	return r.dst
}

// ApplyVector expresses displacement vector v (in r.Src()) in r.Dst(). Its
// length is unchanged.
func (r Rotation) ApplyVector(v Vector) Vector {
	requireValidSystem(r.dst)
	requireSameSystem(v.system, r.src)
	return Vector{
		x:      v.x*r.cos - v.y*r.sin,
		y:      v.x*r.sin + v.y*r.cos,
		system: r.dst,
	}
}

// Inverse returns the rotation mapping r.Dst() back into r.Src().
func (r Rotation) Inverse() Rotation {
	requireValidSystem(r.src)
	requireValidSystem(r.dst)
	return Rotation{src: r.dst, dst: r.src, cos: r.cos, sin: -r.sin}
}

// ComposeRotation chains ab (A → B) with bc (B → C) to produce the composite
// rotation (A → C).
func ComposeRotation(ab, bc Rotation) Rotation {
	requireValidSystem(ab.src)
	requireValidSystem(ab.dst)
	requireValidSystem(bc.src)
	requireValidSystem(bc.dst)
	if ab.dst != bc.src {
		panic(fmt.Sprintf("pose: rotation compose mismatch (%s → %s cannot compose with %s → %s)", ab.src, ab.dst, bc.src, bc.dst))
	}
	return Rotation{
		src: ab.src,
		dst: bc.dst,
		cos: ab.cos*bc.cos - ab.sin*bc.sin,
		sin: ab.sin*bc.cos + ab.cos*bc.sin,
	}
}

// Rotation returns t without its translation: the origin-free rotation mapping
// Vectors from t.Src() into t.Dst() exactly as t.ApplyVector does.
func (t Transform) Rotation() Rotation {
	requireValidSystem(t.src)
	requireValidSystem(t.dst)
	requireFiniteRotation(t.cos, t.sin)
	return Rotation{src: t.src, dst: t.dst, cos: t.cos, sin: t.sin}
}

// requireFiniteRotation panics when a rotation's coefficients came from a NaN
// or infinite angle, which would turn every vector into (NaN, NaN).
func requireFiniteRotation(cos, sin float64) {
	if math.IsNaN(cos) || math.IsNaN(sin) || math.IsInf(cos, 0) || math.IsInf(sin, 0) {
		panic("pose: rotation angle must be finite")
	}
}
