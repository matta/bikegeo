// Test-only fixtures for this package's external tests. They exist only in the
// parts test binary.
//
// The part mints stay private here too. Tests get two kinds of helper instead:
//   - Value makers (FramePoint, SeatpostVector, ...) create part-local values
//     from raw numbers. They declare nothing about how systems sit relative to
//     each other.
//   - Placements (FrameAtBB, SteererAtHeadTubeTop, ...) declare where a part
//     system sits, and each name says which physical landmark the given pose
//     must be: the system's own datum. A test that wants a part somewhere
//     passes that part's datum landmark, never a stand-in pose that only makes
//     the numbers come out right.

package parts

import (
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/pose"
)

// FramePoint returns (x, y) mm from BB in FrameLocal.
func FramePoint(x, y float64) pose.Point { return frameMint.Point(x, y) }

// FrameBB returns BB, FrameLocal's datum origin.
func FrameBB() pose.Point { return frameMint.Origin() }

// FrameBBPose returns the FrameLocal pose at BB with heading 0° (chart +X).
func FrameBBPose() pose.Pose { return frameMint.OriginPose() }

// FrameHeading returns the direction deg in FrameLocal.
func FrameHeading(deg pose.Deg) pose.Heading { return frameMint.Heading(deg) }

// SteererHeadTubeTopPose returns SteererLocal's datum pose: HeadTubeTop, facing
// up the steerer.
func SteererHeadTubeTopPose() pose.Pose { return steererMint.OriginPose() }

// ForkPoint returns (x, y) mm from the crown race seat in ForkLocal.
func ForkPoint(x, y float64) pose.Point { return forkMint.Point(x, y) }

// SeatpostPoint returns (x, y) mm from the shaft's bottom tip in SeatpostLocal.
func SeatpostPoint(x, y float64) pose.Point { return seatpostMint.Point(x, y) }

// SeatpostVector returns the displacement (dx, dy) mm in SeatpostLocal.
func SeatpostVector(dx, dy float64) pose.Vector { return seatpostMint.Vector(dx, dy) }

// HandlebarClampCenter returns HandlebarLocal's datum origin, the bar clamp
// center.
func HandlebarClampCenter() pose.Point { return handlebarMint.Origin() }

// HandlebarVector returns the displacement (dx, dy) mm in HandlebarLocal.
func HandlebarVector(dx, dy float64) pose.Vector { return handlebarMint.Vector(dx, dy) }

// FrameAtBB places FrameLocal in world with BB at world's datum and the frame's
// chart +X axis at pitchDeg, as Frame.PlaceAtBB does.
func FrameAtBB(world pose.CoordinateSystem, pitchDeg pose.Deg) pose.Transform {
	return frameMint.UnsafeAnchor(bounds.WorldOriginPose(world, pitchDeg))
}

// SteererAtHeadTubeTop places SteererLocal with its datum at headTubeTop: the
// top of the head tube, heading up the steerer, in the parent system.
func SteererAtHeadTubeTop(headTubeTop pose.Pose) pose.Transform {
	return steererMint.UnsafeAnchor(headTubeTop)
}

// LowerHeadsetAtHeadTubeBottom places LowerHeadsetLocal with its datum at
// headTubeBottom: the bottom of the head tube, heading down the steerer, in the
// parent system.
func LowerHeadsetAtHeadTubeBottom(headTubeBottom pose.Pose) pose.Transform {
	return lowerHeadsetMint.UnsafeAnchor(headTubeBottom)
}

// CollarAtSeatTubeTop places SeatTubeCollar with its datum at seatTubeTop: the
// top of the seat tube collar, heading up the seat axis, in the parent system.
func CollarAtSeatTubeTop(seatTubeTop pose.Pose) pose.Transform {
	return seatTubeCollarMint.UnsafeAnchor(seatTubeTop)
}

// CradleAtRailPivot places SeatpostCradle with its datum at railPivot: the
// rail-clamp pivot, heading parallel to the shaft, in the parent system.
func CradleAtRailPivot(railPivot pose.Pose) pose.Transform {
	return seatpostCradleMint.UnsafeAnchor(railPivot)
}

// StemAtBarClamp places StemLocal with its datum at barClamp: the bar clamp
// center, heading along the stem extension, in the parent system.
func StemAtBarClamp(barClamp pose.Pose) pose.Transform {
	return stemMint.UnsafeAnchor(barClamp)
}
