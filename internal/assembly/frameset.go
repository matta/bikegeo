// Mated frame, lower headset cup, fork, and wheels leveled onto the ground line
// in StaticWorld, DynamicWorld, or unpitched chart coordinates.

package assembly

import (
	"fmt"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// WheelSetup specifies the wheel radius used to locate tire-ground contact
// points below the leveled axles. One radius serves both wheels in both load
// states; tire compression under load is not modeled.
type WheelSetup struct {
	RadiusMm float64
}

func validateWheels(wheels WheelSetup) error {
	if !isFinite(wheels.RadiusMm) || wheels.RadiusMm <= 0 {
		return fmt.Errorf("wheel radius must be finite and positive, got %v mm", wheels.RadiusMm)
	}
	return nil
}

// Frameset is an immutable mated frame, lower headset cup, fork, and wheelset.
// Place(Static) and Place(Dynamic) level the frameset into StaticWorld or
// DynamicWorld in a single pass from FrameLocal.
type Frameset struct {
	frame              parts.Frame
	lowerCup           parts.LowerCupSetup
	wheels             WheelSetup
	steererPort        parts.SteererPort
	fork               parts.Fork
	forkInFrame        pose.Transform
	staticAxleInFork   pose.Point
	dynamicAxleInFork  pose.Point
	staticAxleInFrame  pose.Point
	dynamicAxleInFrame pose.Point
	valid              bool
}

func validateForkAxle(label string, p pose.Point) error {
	if !p.CoordinateSystem().Valid() {
		panic(fmt.Sprintf("assembly: %s fork axle has invalid CoordinateSystem", label))
	}
	if p.CoordinateSystem() != parts.ForkLocal {
		panic(fmt.Sprintf("assembly: %s fork axle coordinate system mismatch (want %s, got %s)",
			label, parts.ForkLocal, p.CoordinateSystem()))
	}
	if !isFinitePoint(p) || p.X() <= 0 {
		return invalidInput(bounds.InputForkA2c, "fork %s effective A2C must be finite and positive, got (%v, %v) mm", label, p.X(), p.Y())
	}
	return nil
}

// MateFrameset validates SHIS compatibility between frame, lowerCup, and fork,
// builds the frame's upper SteererPort (with upperStackMm and
// parts.DefaultMaxSpacersMm), validates the fork's Static and Dynamic axle
// positions in ForkLocal, and precomputes the fork-to-frame transform so
// Unpitched and Place(Static|Dynamic) level in one pass.
func MateFrameset(frame parts.Frame, lowerCup parts.LowerCupSetup, upperStackMm float64, fork parts.Fork, wheels WheelSetup) (*Frameset, error) {
	fs, err := mateFrameset(frame, lowerCup, upperStackMm, fork, wheels)
	if err != nil {
		return nil, err
	}
	return &fs, nil
}

func mateFrameset(frame parts.Frame, lowerCup parts.LowerCupSetup, upperStackMm float64, fork parts.Fork, wheels WheelSetup) (Frameset, error) {
	if !frame.Valid() {
		panic("assembly: invalid Frame")
	}
	if fork == nil {
		return Frameset{}, fmt.Errorf("fork must not be nil")
	}
	if err := fork.CheckHeadset(frame.LowerBore(), lowerCup); err != nil {
		return Frameset{}, err
	}
	if err := validateWheels(wheels); err != nil {
		return Frameset{}, err
	}
	steererPort, err := parts.NewSteererPort(frame.HeadTube().SteererInFrame(), upperStackMm, parts.DefaultMaxSpacersMm)
	if err != nil {
		return Frameset{}, err
	}

	staticAxle := fork.AxleInFork(bounds.Static)
	dynamicAxle := fork.AxleInFork(bounds.Dynamic)
	if err := validateForkAxle("static", staticAxle); err != nil {
		return Frameset{}, err
	}
	if err := validateForkAxle("dynamic", dynamicAxle); err != nil {
		return Frameset{}, err
	}

	forkInFrame := pose.Compose(lowerCup.ForkInLowerHeadset(), frame.HeadTube().LowerHeadsetInFrame())

	staticAxleInFrame := forkInFrame.ApplyPoint(staticAxle)
	dynamicAxleInFrame := forkInFrame.ApplyPoint(dynamicAxle)
	for _, axle := range []struct {
		label string
		pt    pose.Point
	}{
		{"static", staticAxleInFrame},
		{"dynamic", dynamicAxleInFrame},
	} {
		unpitchedWb := frame.RearAxle().OffsetTo(axle.pt).X()
		if unpitchedWb <= 0 {
			return Frameset{}, invalidInput(bounds.InputForkA2c, "fork %s placement does not leave front axle ahead of rear axle (unpitched wheelbase %v mm)", axle.label, unpitchedWb)
		}
	}

	fs := Frameset{
		frame:              frame,
		lowerCup:           lowerCup,
		wheels:             wheels,
		steererPort:        steererPort,
		fork:               fork,
		forkInFrame:        forkInFrame,
		staticAxleInFork:   staticAxle,
		dynamicAxleInFork:  dynamicAxle,
		staticAxleInFrame:  staticAxleInFrame,
		dynamicAxleInFrame: dynamicAxleInFrame,
		valid:              true,
	}
	if err := validateLeveledFrameset("static", fs.Place(bounds.Static)); err != nil {
		return Frameset{}, err
	}
	if err := validateLeveledFrameset("dynamic", fs.Place(bounds.Dynamic)); err != nil {
		return Frameset{}, err
	}
	return fs, nil
}

func validateLeveledFrameset(label string, p FramesetPlacement) error {
	hta := p.LeveledHeadTubeAngleDeg()
	if hta <= 0 || hta >= 180 {
		return invalidInput(bounds.InputForkA2c, "fork %s placement pitches leveled head tube angle out of (0°, 180°) (%v°)", label, hta)
	}
	if _, _, ok := pose.DecomposeAlong(
		p.HeadTubeTop.Origin().OffsetTo(p.FrontTireContact.Origin()),
		p.HeadTubeTop.Turn(180.0).Heading(),
		bounds.WorldHeading(p.HeadTubeTop.CoordinateSystem(), 0),
	); !ok {
		return invalidInput(bounds.InputForkA2c, "fork %s placement pitches steering axis horizontal (%v°)", label, hta)
	}
	sta := p.LeveledSeatTubeAngleDeg()
	if sta <= 0 || sta >= 180 {
		return invalidInput(bounds.InputForkA2c, "fork %s placement pitches leveled seat tube angle out of (0°, 180°) (%v°)", label, sta)
	}
	_, ett, ok := pose.DecomposeAlong(
		p.SeatAxis.Origin().OffsetTo(p.HeadTubeTop.Origin()),
		p.SeatAxis.Heading(),
		bounds.WorldHeading(p.SeatAxis.CoordinateSystem(), 0),
	)
	if !ok || ett <= 0 {
		return invalidInput(bounds.InputForkA2c, "fork %s placement leaves invalid leveled effective top tube (%v mm at %v°)", label, ett, sta)
	}
	return nil
}

func (fs *Frameset) requireValid() {
	if fs == nil || !fs.valid {
		panic("assembly: uninitialized Frameset")
	}
}

// Frame returns the mated bare Frame.
func (fs *Frameset) Frame() parts.Frame {
	fs.requireValid()
	return fs.frame
}

// Fork returns the mated Fork collaborator.
func (fs *Frameset) Fork() parts.Fork {
	fs.requireValid()
	return fs.fork
}

// LowerCup returns the mated lower headset cup setup.
func (fs *Frameset) LowerCup() parts.LowerCupSetup {
	fs.requireValid()
	return fs.lowerCup
}

// Wheels returns the mated wheel setup.
func (fs *Frameset) Wheels() WheelSetup {
	fs.requireValid()
	return fs.wheels
}

// SeatTube returns the frame's SeatTubeSocket in FrameLocal.
func (fs *Frameset) SeatTube() parts.SeatTubeSocket {
	fs.requireValid()
	return fs.frame.SeatTube()
}

// Steerer returns the frameset's sealed upper SteererPort in FrameLocal.
func (fs *Frameset) Steerer() parts.SteererPort {
	fs.requireValid()
	return fs.steererPort
}

// WithMaxSpacers returns a copy of fs whose upper SteererPort caps steerer
// spacers at maxSpacersMm (0 <= maxSpacersMm <= parts.DefaultMaxSpacersMm).
func (fs *Frameset) WithMaxSpacers(maxSpacersMm float64) (*Frameset, error) {
	fs.requireValid()
	port, err := parts.NewSteererPort(fs.steererPort.SteererInFrame(), fs.steererPort.UpperStackMm(), maxSpacersMm)
	if err != nil {
		return nil, err
	}
	copyFS := *fs
	copyFS.steererPort = port
	return &copyFS, nil
}

// ForkTravel returns the mated fork's suspension travel class (TravelRigid for
// rigid and basis forks).
func (fs *Frameset) ForkTravel() parts.ForkTravel {
	fs.requireValid()
	travel, _, _ := fs.fork.SagStatus()
	return travel
}

// ForkSagPct returns the mated fork's seated sag percentage (0 for rigid and
// basis forks).
func (fs *Frameset) ForkSagPct() float64 {
	fs.requireValid()
	_, sagPct, _ := fs.fork.SagStatus()
	return sagPct
}

// ForkStaticA2cMm returns the mated fork's axle-to-crown length before sag.
func (fs *Frameset) ForkStaticA2cMm() float64 {
	fs.requireValid()
	return fs.staticAxleInFork.X()
}

func (fs *Frameset) axleForState(state bounds.LoadState) (inFork, inFrame pose.Point) {
	switch state {
	case bounds.Static:
		return fs.staticAxleInFork, fs.staticAxleInFrame
	case bounds.Dynamic:
		return fs.dynamicAxleInFork, fs.dynamicAxleInFrame
	default:
		panic(fmt.Sprintf("assembly: invalid LoadState %q", state))
	}
}

// FrameToWorld returns the single-pass rigid transform mapping FrameLocal into
// state's leveled world coordinate system (StaticWorld or DynamicWorld) with
// RearAxle.Y == FrontAxle.Y.
func (fs *Frameset) FrameToWorld(state bounds.LoadState) pose.Transform {
	fs.requireValid()
	_, frontInFrame := fs.axleForState(state)
	// Add +0° to normalize -0° when the axle line is already level.
	pitch := 0 - fs.frame.RearAxle().AngleTo(frontInFrame).Deg()
	world := state.WorldSystem()
	return fs.frame.PlaceAtBB(world, pitch)
}

// Unpitched places the frameset in UnpitchedChart at 0° frame pitch using the
// fork's dynamic axle position (identical to static for rigid and basis forks).
func (fs *Frameset) Unpitched() FramesetPlacement {
	fs.requireValid()
	frameToChart := fs.frame.PlaceAtBB(bounds.UnpitchedChart, 0)
	return fs.placeWithTransform(frameToChart, fs.dynamicAxleInFork)
}

// Place levels the frameset into state's world coordinate system (StaticWorld
// or DynamicWorld) in a single pass from FrameLocal.
func (fs *Frameset) Place(state bounds.LoadState) FramesetPlacement {
	fs.requireValid()
	axleInFork, _ := fs.axleForState(state)
	return fs.placeWithTransform(fs.FrameToWorld(state), axleInFork)
}

func (fs *Frameset) placeWithTransform(frameToWorld pose.Transform, axleInFork pose.Point) FramesetPlacement {
	world := frameToWorld.Dst()
	bb := frameToWorld.PoseInDst()
	rearAxle := frameToWorld.ApplyPose(pose.NewPose(fs.frame.RearAxle(), 0))

	seatAxis := frameToWorld.ApplyPose(fs.frame.SeatAxis())
	seatTubeTop := pose.Compose(fs.frame.SeatTube().CollarInFrame, frameToWorld).PoseInDst()

	steererInWorld := pose.Compose(fs.frame.HeadTube().SteererInFrame(), frameToWorld)
	headTubeTop := steererInWorld.PoseInDst()
	lowerHeadsetInWorld := pose.Compose(fs.frame.HeadTube().LowerHeadsetInFrame(), frameToWorld)
	headTubeBottom := lowerHeadsetInWorld.PoseInDst()

	forkInWorld := pose.Compose(fs.forkInFrame, frameToWorld)
	lowerCupBottom := forkInWorld.PoseInDst()
	forkSteererBase := forkInWorld.ApplyPose(pose.NewPose(parts.ForkSteererBase(axleInFork), 0))
	// Turning 90° from steerer-down (+X in ForkLocal) points along +Y: the fork rake direction.
	frontAxle := forkInWorld.ApplyPose(pose.NewPose(axleInFork, 90.0))

	// Face straight down (-90°), then advance one wheel radius to the ground.
	plumbDown := bounds.WorldHeading(world, -90.0)
	rearTireContact := rearAxle.Face(plumbDown).Advance(fs.wheels.RadiusMm)
	frontTireContact := frontAxle.Face(plumbDown).Advance(fs.wheels.RadiusMm)

	nodes := []PlacedNode{
		{Transform: frameToWorld, Sketch: fs.frame.LocalSketch()},
		{Transform: lowerHeadsetInWorld, Sketch: fs.lowerCup.LocalSketch()},
		{Transform: forkInWorld, Sketch: parts.ForkSketch(axleInFork)},
	}

	return FramesetPlacement{
		BB:               bb,
		RearAxle:         rearAxle,
		RearTireContact:  rearTireContact,
		SeatAxis:         seatAxis,
		SeatTubeTop:      seatTubeTop,
		HeadTubeTop:      headTubeTop,
		HeadTubeBottom:   headTubeBottom,
		LowerCupBottom:   lowerCupBottom,
		ForkSteererBase:  forkSteererBase,
		FrontAxle:        frontAxle,
		FrontTireContact: frontTireContact,
		EffectiveA2cMm:   axleInFork.X(),
		ForkRakeMm:       axleInFork.Y(),
		WheelRadiusMm:    fs.wheels.RadiusMm,
		FrameToWorld:     frameToWorld,
		SteererInWorld:   steererInWorld,
		Nodes:            nodes,

		LowerHeadsetInWorld: lowerHeadsetInWorld,
	}
}

// PlacedNode pairs a part's local millimeter Sketch with the rigid Transform
// placing it into the placement's world coordinate system (StaticWorld,
// DynamicWorld, or UnpitchedChart).
type PlacedNode struct {
	Transform pose.Transform
	Sketch    parts.Sketch
}

// FramesetPlacement holds frame, fork, lower headset cup, and wheel-ground
// contact landmark poses in a world coordinate system (UnpitchedChart,
// StaticWorld, or DynamicWorld), anchored with BB at (0, 0) (+X forward, +Y up).
//
// Each landmark carries the Pose along its construction path:
//   - BB and RearAxle carry the leveled frame heading (world PitchDeg).
//   - SeatAxis (anchored at BB) and SeatTubeTop point up and rearward along
//     the seat axis (180° − SeatTubeAngleDeg from the frame).
//   - HeadTubeTop points up and rearward along the steerer (180° −
//     HeadTubeAngleDeg); HeadTubeBottom, LowerCupBottom, and ForkSteererBase
//     point down the steerer (−HeadTubeAngleDeg).
//   - FrontAxle points forward and up perpendicular to the steerer (90° −
//     HeadTubeAngleDeg).
//   - RearTireContact and FrontTireContact point straight down (−90°).
//   - EffectiveA2cMm, ForkRakeMm, and WheelRadiusMm carry the placed fork and
//     wheel measurements for this load state.
//   - FrameToWorld, SteererInWorld, and LowerHeadsetInWorld map FrameLocal,
//     SteererLocal ((0, 0) at HeadTubeTop, +X up the steerer), and
//     LowerHeadsetLocal ((0, 0) at HeadTubeBottom, +X down the steerer) into the
//     placement's world coordinate system, and Nodes holds the FrameLocal,
//     LowerHeadsetLocal, and ForkLocal sketch nodes.
type FramesetPlacement struct {
	BB               pose.Pose
	RearAxle         pose.Pose
	RearTireContact  pose.Pose
	SeatAxis         pose.Pose
	SeatTubeTop      pose.Pose
	HeadTubeTop      pose.Pose
	HeadTubeBottom   pose.Pose
	LowerCupBottom   pose.Pose
	ForkSteererBase  pose.Pose
	FrontAxle        pose.Pose
	FrontTireContact pose.Pose
	EffectiveA2cMm   float64
	ForkRakeMm       float64
	WheelRadiusMm    float64
	FrameToWorld     pose.Transform
	SteererInWorld   pose.Transform
	Nodes            []PlacedNode

	LowerHeadsetInWorld pose.Transform
}

// PitchDeg returns the counter-clockwise frame leveling pitch applied at BB.
func (f FramesetPlacement) PitchDeg() pose.Deg {
	return f.BB.HeadingDeg()
}

// LevelingPitchDeg returns the counter-clockwise rotation about BB that
// would put the axles level: nonzero on an unpitched placement whose fork
// and cup differ from the chart's basis, and 0 (to rounding) on a leveled
// placement.
func (f FramesetPlacement) LevelingPitchDeg() pose.Deg {
	return -f.RearAxle.Origin().AngleTo(f.FrontAxle.Origin()).Deg()
}

// PitchDeltaDeg returns f's leveling pitch minus reference's wrapped into
// [−180°, 180°): positive when f's front end sits higher, as an installed fork
// does against the basis fork.
func (f FramesetPlacement) PitchDeltaDeg(reference FramesetPlacement) pose.Deg {
	return (f.PitchDeg() - reference.PitchDeg()).Wrapped()
}

// LeveledHeadTubeAngleDeg returns the leveled head tube angle in degrees.
func (f FramesetPlacement) LeveledHeadTubeAngleDeg() pose.Deg {
	return 180.0 - f.HeadTubeTop.HeadingDeg()
}

// LeveledSeatTubeAngleDeg returns the leveled seat tube angle in degrees.
func (f FramesetPlacement) LeveledSeatTubeAngleDeg() pose.Deg {
	return 180.0 - f.SeatAxis.HeadingDeg()
}

// WheelbaseMm returns the signed horizontal distance (FrontAxle.X - RearAxle.X)
// from the rear axle to the front axle: the leveled wheelbase on Place, and the
// unpitched horizontal axle span on Unpitched.
func (f FramesetPlacement) WheelbaseMm() float64 {
	return f.RearAxle.Origin().OffsetTo(f.FrontAxle.Origin()).X()
}

// LeveledBbDropMm returns the vertical drop from the leveled axle line to BB.
func (f FramesetPlacement) LeveledBbDropMm() float64 {
	return f.BB.Origin().VerticalOffsetTo(f.RearAxle.Origin())
}

// BBHeightMm returns the height of BB above the ground at RearTireContact.
func (f FramesetPlacement) BBHeightMm() float64 {
	return f.RearTireContact.Origin().VerticalOffsetTo(f.BB.Origin())
}

// TrailMm returns the ground trail: the horizontal distance on the ground from
// the front tire contact back to where the leveled steering axis meets the
// ground. Positive when the contact sits behind that point.
func (f FramesetPlacement) TrailMm() float64 {
	steererDown := f.HeadTubeTop.Turn(180.0).Heading()
	worldHoriz := bounds.WorldHeading(f.HeadTubeTop.CoordinateSystem(), 0)
	_, ahead, ok := pose.DecomposeAlong(f.HeadTubeTop.Origin().OffsetTo(f.FrontTireContact.Origin()), steererDown, worldHoriz)
	if !ok {
		panic("assembly: horizontal steering axis in TrailMm")
	}
	return -ahead
}

// RearCenterMm returns the horizontal distance from the rear axle to BB on the
// leveled bike (the RC in RC / WB).
func (f FramesetPlacement) RearCenterMm() float64 {
	return f.RearAxle.Origin().OffsetTo(f.BB.Origin()).X()
}

// RcWbRatioPct returns RearCenterMm as a percentage of WheelbaseMm.
func (f FramesetPlacement) RcWbRatioPct() float64 {
	return 100.0 * f.RearCenterMm() / f.WheelbaseMm()
}

// LeveledReachMm returns the horizontal distance from BB to HeadTubeTop on the
// leveled bike. It differs from the chart's reach by the leveling pitch.
func (f FramesetPlacement) LeveledReachMm() float64 {
	return f.BB.Origin().OffsetTo(f.HeadTubeTop.Origin()).X()
}

// LeveledStackMm returns the vertical distance from BB to HeadTubeTop on the
// leveled bike.
func (f FramesetPlacement) LeveledStackMm() float64 {
	return f.BB.Origin().VerticalOffsetTo(f.HeadTubeTop.Origin())
}

// EttMm returns the effective top tube: the horizontal distance, at
// HeadTubeTop's height, from the leveled seat axis through BB to HeadTubeTop.
func (f FramesetPlacement) EttMm() float64 {
	worldHoriz := bounds.WorldHeading(f.SeatAxis.CoordinateSystem(), 0)
	_, ett, ok := pose.DecomposeAlong(f.SeatAxis.Origin().OffsetTo(f.HeadTubeTop.Origin()), f.SeatAxis.Heading(), worldHoriz)
	if !ok {
		panic("assembly: horizontal seat axis in EttMm")
	}
	return ett
}

// FramesetSummary holds the scalar geometry readouts derived from a
// FramesetPlacement.
type FramesetSummary struct {
	PitchDeg           pose.Deg
	LeveledHeadTubeDeg pose.Deg
	LeveledSeatTubeDeg pose.Deg
	WheelbaseMm        float64
	TrailMm            float64
	RearCenterMm       float64
	RcWbRatioPct       float64
	LeveledBbDropMm    float64
	BBHeightMm         float64
	LeveledReachMm     float64
	LeveledStackMm     float64
	EttMm              float64
}

// Summary computes the scalar geometry readouts for f.
func (f FramesetPlacement) Summary() FramesetSummary {
	return FramesetSummary{
		PitchDeg:           f.PitchDeg(),
		LeveledHeadTubeDeg: f.LeveledHeadTubeAngleDeg(),
		LeveledSeatTubeDeg: f.LeveledSeatTubeAngleDeg(),
		WheelbaseMm:        f.WheelbaseMm(),
		TrailMm:            f.TrailMm(),
		RearCenterMm:       f.RearCenterMm(),
		RcWbRatioPct:       f.RcWbRatioPct(),
		LeveledBbDropMm:    f.LeveledBbDropMm(),
		BBHeightMm:         f.BBHeightMm(),
		LeveledReachMm:     f.LeveledReachMm(),
		LeveledStackMm:     f.LeveledStackMm(),
		EttMm:              f.EttMm(),
	}
}
