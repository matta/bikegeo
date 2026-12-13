// The longest forks each frame accepts. A listed fork unlocks a whole class of
// catalog forks, and a class says nothing about a particular frame maker's
// travel or axle-to-crown limit, so every concrete variant is checked here.

package catalog

// rigidLengthToleranceMm is how much longer than a frame's reference rigid
// length a rigid fork may be when the maker publishes no rigid maximum. It is
// a heuristic invented for this tool (Matt's ruling): it comes from no load
// calculation and no manufacturer's maximum.
const rigidLengthToleranceMm = 10.0

// ForkLimits are the longest forks a frame accepts. Axle-to-crown lengths are
// static, unsagged. Exactly one of MaxRigidA2cMm and RigidReferenceA2cMm is
// non-zero. The frame's source record says where each figure comes from.
type ForkLimits struct {
	// MaxTravelMm is the longest suspension travel; 0 means the frame takes no
	// suspension fork.
	MaxTravelMm float64 `toml:"max_travel_mm"`
	// MaxSuspensionA2cMm is the published suspension axle-to-crown maximum; 0
	// means unpublished.
	MaxSuspensionA2cMm float64 `toml:"max_suspension_a2c_mm"`
	// MaxRigidA2cMm is the published rigid axle-to-crown maximum; 0 means
	// unpublished.
	MaxRigidA2cMm float64 `toml:"max_rigid_a2c_mm"`
	// RigidReferenceA2cMm stands in when no rigid maximum is published: the
	// longest rigid fork the maker sells or names for the frame, otherwise its
	// stated rigid design length, otherwise the chart's basis axle-to-crown.
	RigidReferenceA2cMm float64 `toml:"rigid_reference_a2c_mm"`
}

// LongestRigidA2cMm is the longest rigid fork the frame accepts: the published
// maximum, or else the reference length plus rigidLengthToleranceMm.
func (l ForkLimits) LongestRigidA2cMm() float64 {
	if l.MaxRigidA2cMm != 0 {
		return l.MaxRigidA2cMm
	}
	return l.RigidReferenceA2cMm + rigidLengthToleranceMm
}

// Admits reports whether variant v of fork fk is within the limits.
func (l ForkLimits) Admits(fk Fork, v ForkVariant) bool {
	a2cMm := v.StaticA2cMm
	if !fk.Travel.IsSuspension() {
		return a2cMm <= l.LongestRigidA2cMm()
	}
	if fk.Travel.Mm() > l.MaxTravelMm {
		return false
	}
	return l.MaxSuspensionA2cMm == 0 || a2cMm <= l.MaxSuspensionA2cMm
}
