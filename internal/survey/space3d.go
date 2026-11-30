// Three-dimensional points, vectors, axis rotations, and oriented reference
// planes for reconciling physical workshop measurements into planar bike coordinates.

package survey

import (
	"math"

	"github.com/matta/bikegeo/internal/pose"
)

const radPerDeg = math.Pi / 180.0

func degFromRad(rad float64) pose.Deg {
	return pose.Deg(rad / radPerDeg)
}

func sincosDeg(d pose.Deg) (sin, cos float64) {
	if d == 0 {
		return 0, 1
	}
	return math.Sincos(float64(d) * radPerDeg)
}

// Point3 is a 3D position in millimeters in the survey's right-handed 3D
// coordinate system (+X forward, +Y upward, +Z right / drive-side; Z = 0 is the
// bicycle's sagittal symmetry plane).
type Point3 struct {
	x, y, z float64
}

// NewPoint3 creates a Point3 at (x, y, z) mm.
func NewPoint3(x, y, z float64) Point3 {
	return Point3{x: x, y: y, z: z}
}

// X returns p's X coordinate in millimeters.
func (p Point3) X() float64 { return p.x }

// Y returns p's Y coordinate in millimeters.
func (p Point3) Y() float64 { return p.y }

// Z returns p's Z coordinate in millimeters.
func (p Point3) Z() float64 { return p.z }

// Sub returns the 3D displacement vector p − q.
func (p Point3) Sub(q Point3) Vector3 {
	return Vector3{x: p.x - q.x, y: p.y - q.y, z: p.z - q.z}
}

// Add returns p translated by 3D displacement vector v.
func (p Point3) Add(v Vector3) Point3 {
	return Point3{x: p.x + v.x, y: p.y + v.y, z: p.z + v.z}
}

// DistanceTo returns the 3D Euclidean distance in millimeters between p and other.
func (p Point3) DistanceTo(other Point3) float64 {
	return other.Sub(p).Norm()
}

// Midpoint3 returns the midpoint ½(a + b).
func Midpoint3(a, b Point3) Point3 {
	return Point3{
		x: 0.5 * (a.x + b.x),
		y: 0.5 * (a.y + b.y),
		z: 0.5 * (a.z + b.z),
	}
}

// Vector3 is a 3D displacement vector in millimeters. It carries no origin and
// is not unit-normalized unless returned by Unit or a unit-normal constructor.
type Vector3 struct {
	x, y, z float64
}

// NewVector3 creates a Vector3 with signed components (dx, dy, dz) mm.
func NewVector3(dx, dy, dz float64) Vector3 {
	return Vector3{x: dx, y: dy, z: dz}
}

// X returns v's X component in millimeters.
func (v Vector3) X() float64 { return v.x }

// Y returns v's Y component in millimeters.
func (v Vector3) Y() float64 { return v.y }

// Z returns v's Z component in millimeters.
func (v Vector3) Z() float64 { return v.z }

// Add returns v + w.
func (v Vector3) Add(w Vector3) Vector3 {
	return Vector3{x: v.x + w.x, y: v.y + w.y, z: v.z + w.z}
}

// Scale returns v scaled by scalar factor k.
func (v Vector3) Scale(k float64) Vector3 {
	return Vector3{x: v.x * k, y: v.y * k, z: v.z * k}
}

// Norm returns the 3D Euclidean length of v in millimeters.
func (v Vector3) Norm() float64 {
	return math.Sqrt(v.x*v.x + v.y*v.y + v.z*v.z)
}

// Dot returns the dot product v·other.
func (v Vector3) Dot(other Vector3) float64 {
	return v.x*other.x + v.y*other.y + v.z*other.z
}

// Cross returns the right-handed cross product v × other.
func (v Vector3) Cross(other Vector3) Vector3 {
	return Vector3{
		x: v.y*other.z - v.z*other.y,
		y: v.z*other.x - v.x*other.z,
		z: v.x*other.y - v.y*other.x,
	}
}

// Unit returns the unit-length direction vector along v, or ok = false when
// v.Norm() < 1e-12.
func (v Vector3) Unit() (Vector3, bool) {
	n := v.Norm()
	if n < 1e-12 {
		return Vector3{}, false
	}
	inv := 1.0 / n
	return Vector3{x: v.x * inv, y: v.y * inv, z: v.z * inv}, true
}

// OrthonormalBasisPerp constructs two unit-length vectors (e1, e2) spanning the
// 2D plane orthogonal to axis, or ok = false when axis has near-zero length.
func OrthonormalBasisPerp(axis Vector3) (e1, e2 Vector3, ok bool) {
	u, ok := axis.Unit()
	if !ok {
		return Vector3{}, Vector3{}, false
	}
	var seed Vector3
	ax, ay, az := math.Abs(u.x), math.Abs(u.y), math.Abs(u.z)
	switch {
	case ax <= ay && ax <= az:
		seed = Vector3{x: 1}
	case ay <= az:
		seed = Vector3{y: 1}
	default:
		seed = Vector3{z: 1}
	}
	e1, ok = u.Cross(seed).Unit()
	if !ok {
		return Vector3{}, Vector3{}, false
	}
	e2 = u.Cross(e1)
	return e1, e2, true
}

// WrapSignedDeg wraps d modulo 360° into the half-open interval [−180°, +180°).
func WrapSignedDeg(d pose.Deg) pose.Deg {
	wrapped := math.Mod(float64(d)+180.0, 360.0)
	if wrapped < 0 {
		wrapped += 360.0
	}
	return pose.Deg(wrapped - 180.0)
}

// AngleBetween3 returns the interior angle in [0°, 180°] between two non-zero
// 3D vectors, or ok = false if either is degenerate.
func AngleBetween3(u, v Vector3) (pose.Deg, bool) {
	nu, nv := u.Norm(), v.Norm()
	if nu < 1e-12 || nv < 1e-12 {
		return 0, false
	}
	cosAngle := u.Dot(v) / (nu * nv)
	if cosAngle > 1 {
		cosAngle = 1
	} else if cosAngle < -1 {
		cosAngle = -1
	}
	return degFromRad(math.Acos(cosAngle)), true
}

// HeadingXY3 returns the 2D XY-plane heading angle (0° along +X, +90° along +Y)
// of v's projection onto Z = 0.
func HeadingXY3(v Vector3) pose.Deg {
	return degFromRad(math.Atan2(v.y, v.x))
}

// AftTubeAngleXY3 returns the angle in degrees from rearward horizontal (−X)
// clockwise toward +Y (atan2(dy, −dx)), matching the bicycle geometry convention
// for head-tube and seat-tube angles measured from bottom to top.
func AftTubeAngleXY3(v Vector3) pose.Deg {
	return degFromRad(math.Atan2(v.y, -v.x))
}

// ElevationDeg3 returns the signed inclination angle in [−90°, +90°] of v
// relative to the horizontal XZ plane (atan2(dy, hypot(dx, dz))), matching an
// inclinometer resting along a 3D line.
func ElevationDeg3(v Vector3) pose.Deg {
	return degFromRad(math.Atan2(v.y, math.Hypot(v.x, v.z)))
}

// RotateAroundAxis3 rotates p by angleDeg counter-clockwise (right-hand rule)
// around the directed 3D axis passing through axisOrigin along axisDir. Returns
// ok = false when axisDir has near-zero length.
func RotateAroundAxis3(p, axisOrigin Point3, axisDir Vector3, angleDeg pose.Deg) (Point3, bool) {
	u, ok := axisDir.Unit()
	if !ok {
		return Point3{}, false
	}
	if angleDeg == 0 {
		return p, true
	}
	sAng, cAng := sincosDeg(angleDeg)
	r := p.Sub(axisOrigin)
	term1 := r.Scale(cAng)
	term2 := u.Cross(r).Scale(sAng)
	term3 := u.Scale(u.Dot(r) * (1.0 - cAng))
	return axisOrigin.Add(term1.Add(term2).Add(term3)), true
}

// RimPointInSymmetryPlane locates the fore/upper (+signedRadiusMm) or aft/lower
// (−signedRadiusMm) edge of a circular tube rim of radius |signedRadiusMm|
// centered at center and perpendicular to the axis from axisBottom to axisTop in
// the Z = 0 symmetry plane. Returns ok = false if the XY projection of the axis
// is degenerate.
func RimPointInSymmetryPlane(center, axisBottom, axisTop Point3, signedRadiusMm float64) (Point3, bool) {
	dx := axisTop.x - axisBottom.x
	dy := axisTop.y - axisBottom.y
	norm := math.Hypot(dx, dy)
	if norm < 1e-12 {
		return Point3{}, false
	}
	scale := signedRadiusMm / norm
	return Point3{
		x: center.x + dy*scale,
		y: center.y - dx*scale,
		z: center.z,
	}, true
}

// Plane3 is an oriented 3D plane parameterized by a unit-length normal vector n
// and signed origin offset dMm (locus of points where n·p = dMm).
type Plane3 struct {
	normal   Vector3
	offsetMm float64
}

// PlaneFacingPlusX constructs a near-vertical reference plane whose normal
// points along +X when yawDeg == 0° and tiltDeg == 0°:
//
//	n = (cos(tilt)·cos(yaw), sin(tilt), cos(tilt)·sin(yaw))
func PlaneFacingPlusX(offsetMm float64, yawDeg, tiltDeg pose.Deg) Plane3 {
	sYaw, cYaw := sincosDeg(yawDeg)
	sTilt, cTilt := sincosDeg(tiltDeg)
	return Plane3{
		normal: Vector3{
			x: cTilt * cYaw,
			y: sTilt,
			z: cTilt * sYaw,
		},
		offsetMm: offsetMm,
	}
}

// PlaneFacingPlusY constructs a near-horizontal reference plane whose normal
// points along +Y when pitchDeg == 0° and rollDeg == 0°:
//
//	n = (−sin(pitch), cos(pitch)·cos(roll), cos(pitch)·sin(roll))
func PlaneFacingPlusY(offsetMm float64, pitchDeg, rollDeg pose.Deg) Plane3 {
	sPitch, cPitch := sincosDeg(pitchDeg)
	sRoll, cRoll := sincosDeg(rollDeg)
	return Plane3{
		normal: Vector3{
			x: -sPitch,
			y: cPitch * cRoll,
			z: cPitch * sRoll,
		},
		offsetMm: offsetMm,
	}
}

// SignedDistance returns the perpendicular signed distance n·p − offsetMm in
// millimeters from pl to p.
func (pl Plane3) SignedDistance(p Point3) float64 {
	return pl.normal.x*p.x + pl.normal.y*p.y + pl.normal.z*p.z - pl.offsetMm
}
