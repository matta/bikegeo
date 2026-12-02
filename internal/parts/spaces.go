// Local 2D coordinate systems for individual bicycle components and mating ports.

package parts

import "github.com/matta/bikegeo/internal/pose"

// Component and mating-port local coordinate systems (1 unit = 1 mm, +Y is 90°
// counter-clockwise from +X). Each system's mint stays private, so only this
// package creates part-local values from raw numbers.
var (
	// FrameLocal has datum origin (0, 0) at BB, +X along chart reach, and +Y along chart stack.
	FrameLocal, frameMint = pose.NewCoordinateSystem("part:frame")

	// SteererLocal has datum origin (0, 0) at HeadTubeTop, +X pointing up and rearward along the steerer, and +Y 90° CCW.
	SteererLocal, steererMint = pose.NewCoordinateSystem("part:steerer")

	// LowerHeadsetLocal has datum origin (0, 0) at HeadTubeBottom, +X pointing down and forward along the steerer, and +Y 90° CCW.
	LowerHeadsetLocal, lowerHeadsetMint = pose.NewCoordinateSystem("part:lower_headset")

	// ForkLocal has datum origin (0, 0) at the crown race seat (LowerCupBottom), +X pointing down the steerer axis, and +Y 90° CCW in the forward rake direction.
	ForkLocal, forkMint = pose.NewCoordinateSystem("part:fork")

	// SeatTubeCollar has datum origin (0, 0) at SeatTubeTop (top of the frame's seat tube collar), +X pointing up and rearward along the seat axis, and +Y 90° CCW (perpendicular rearward).
	SeatTubeCollar, seatTubeCollarMint = pose.NewCoordinateSystem("part:seat_tube_collar")

	// SeatpostLocal has datum origin (0, 0) at the bottom tip of the seatpost shaft, +X pointing up along the shaft centerline, and +Y 90° CCW (perpendicular rearward).
	SeatpostLocal, seatpostMint = pose.NewCoordinateSystem("part:seatpost")

	// SeatpostCradle has datum origin (0, 0) at the rail-clamp pivot (where saddle rails sit and tilt), +X parallel to the shaft centerline, and +Y 90° CCW (perpendicular rearward).
	SeatpostCradle, seatpostCradleMint = pose.NewCoordinateSystem("part:seatpost_cradle")

	// RailClampLocal has datum origin (0, 0) at the rail-clamp pivot, +X pointing forward along the tilted rail-clamp jaws, and +Y 90° CCW (perpendicular upward from the jaws).
	RailClampLocal, railClampMint = pose.NewCoordinateSystem("part:rail_clamp")

	// SaddleLocal has datum origin (0, 0) at RailCenter (midpoint of the straight rail clamping span), +X pointing forward along the rails toward the nose, and +Y 90° CCW (perpendicular upward from the rail line).
	SaddleLocal, saddleMint = pose.NewCoordinateSystem("part:saddle")

	// StemLocal has datum origin (0, 0) at BarClamp center, +X pointing along the stem extension direction away from SteererClamp, and +Y 90° CCW.
	StemLocal, stemMint = pose.NewCoordinateSystem("part:stem")

	// HandlebarLocal has datum origin (0, 0) at BarClamp center, +X pointing horizontally forward in DynamicWorld as the stem clamps the bar, and +Y 90° CCW (upward along rise and upsweep).
	HandlebarLocal, handlebarMint = pose.NewCoordinateSystem("part:handlebar")

	// spacerTopLocal is the internal child coordinate system carried by SteererPort.SpacersJoint,
	// with datum origin (0, 0) at SpacerTop and +X pointing up the steerer.
	spacerTopLocal, spacerTopMint = pose.NewCoordinateSystem("part:spacer_top")
)
