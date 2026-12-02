// Carries workshop measurements taken on a static bike into the dynamic world,
// one physical body at a time, so frame-fixed and saddle-fixed readings each
// move the way their parts actually move under rider weight.

package assembly

import (
	"fmt"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// Going from Static to Dynamic, rider weight does two separate things to a
// measured bike:
//
//   - The fork compresses by its sag, so the whole frame pitches about BB
//     (which stays at the world origin). Everything bolted rigidly to the
//     frame (stem, handlebar, grips, HB) moves with it, so frame-fixed points
//     and vectors map through the frame's static-to-dynamic rigid motion.
//   - A suspension seatpost also compresses. Its rail-clamp head translates
//     without turning relative to the shaft, so everything clamped to it
//     (rails, saddle, BRP) moves by the frame motion plus the post's sag step,
//     carried from SeatpostLocal into DynamicWorld through the seat tube's
//     dynamic orientation.
//
// StaticTransfer keeps these two motions apart and offers one method per body,
// rather than exporting a bare StaticWorld → DynamicWorld transform that would
// let a caller apply frame-only motion to a saddle-fixed point unnoticed.

// StaticTransfer maps points and vectors measured on a modeled bike in
// StaticWorld to where they sit in DynamicWorld, according to which physical
// body carries them. Construct instances with NewStaticTransfer; the zero
// value is invalid.
type StaticTransfer struct {
	frameMotion        pose.Transform
	postSagInDynamic   pose.Vector
	framePitchDeltaDeg pose.Deg
	valid              bool
}

// NewStaticTransfer builds the static-to-dynamic transfer for frameset with
// post installed in its seat tube. The frameset supplies the frame pitch from
// fork sag; post supplies its rail-clamp sag step in SeatpostLocal. It returns
// an error if post is nil, a rail clamp has non-finite geometry or clamp
// length, or the clamp head turns under sag. It panics on an uninitialized
// frameset or when a rail clamp does not map SeatpostCradle into
// SeatpostLocal, since that is a programming error in the Seatpost
// implementation rather than bad measurement data.
func NewStaticTransfer(frameset *Frameset, post parts.Seatpost) (StaticTransfer, error) {
	frameset.requireValid()
	postSag, err := parts.PostSagStep(post)
	if err != nil {
		return StaticTransfer{}, err
	}
	staticPlaced := frameset.Place(bounds.Static)
	dynamicPlaced := frameset.Place(bounds.Dynamic)
	frameMotion := pose.Compose(staticPlaced.FrameToWorld.Inverse(), dynamicPlaced.FrameToWorld)
	postInDynamic := pose.ComposeRotation(frameset.SeatTube().PostRotationInFrame(), dynamicPlaced.FrameToWorld.Rotation())
	return StaticTransfer{
		frameMotion:        frameMotion,
		postSagInDynamic:   postInDynamic.ApplyVector(postSag),
		framePitchDeltaDeg: dynamicPlaced.PitchDeltaDeg(staticPlaced),
		valid:              true,
	}, nil
}

func (s StaticTransfer) requireValid() {
	if !s.valid {
		panic("assembly: uninitialized StaticTransfer")
	}
}

func requireStaticWorld(method string, system pose.CoordinateSystem) {
	if system != bounds.StaticWorld {
		panic(fmt.Sprintf("assembly: StaticTransfer.%s requires a %s input, got %s", method, bounds.StaticWorld, system))
	}
}

// FramePoint returns where a point fixed to the frame (or to anything rigidly
// bolted to it, such as the stem and handlebar) sits in DynamicWorld, given
// its StaticWorld position. It panics unless staticPt is in StaticWorld.
func (s StaticTransfer) FramePoint(staticPt pose.Point) pose.Point {
	s.requireValid()
	requireStaticWorld("FramePoint", staticPt.CoordinateSystem())
	return s.frameMotion.ApplyPoint(staticPt)
}

// FrameVector returns a displacement fixed to the frame (such as a measured
// clamp-to-grip offset) expressed in DynamicWorld, given its StaticWorld
// components. Its length is unchanged. It panics unless staticVec is in
// StaticWorld.
func (s StaticTransfer) FrameVector(staticVec pose.Vector) pose.Vector {
	s.requireValid()
	requireStaticWorld("FrameVector", staticVec.CoordinateSystem())
	return s.frameMotion.ApplyVector(staticVec)
}

// SaddlePoint returns where a point fixed to the saddle (or anything clamped
// in the seatpost head, such as BRP) sits in DynamicWorld, given its
// StaticWorld position: the frame motion plus the seatpost's sag step. It
// panics unless staticPt is in StaticWorld.
func (s StaticTransfer) SaddlePoint(staticPt pose.Point) pose.Point {
	s.requireValid()
	requireStaticWorld("SaddlePoint", staticPt.CoordinateSystem())
	return s.frameMotion.ApplyPoint(staticPt).Add(s.postSagInDynamic)
}

// FramePitchDeltaDeg returns the frame's dynamic pitch minus its static pitch
// about BB: negative when fork sag drops the front end.
func (s StaticTransfer) FramePitchDeltaDeg() pose.Deg {
	s.requireValid()
	return s.framePitchDeltaDeg
}
