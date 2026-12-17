// Rear-cockpit mating and clamping into a SeatedFrameset, front-cockpit
// attachment into a complete Build, and whole-bike world placement.

package assembly

import (
	"fmt"
	"math"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// RearCockpitDoF represents a Frameset mated with a seatpost and passive saddle
// whose shaft insertion depth and fore-aft rail offset are still open. Dynamic
// saddle rail pitch is carried so Clamp and FitToBRP lock the physical head
// clamp angle in DynamicWorld.
type RearCockpitDoF struct {
	frameset            *Frameset
	postDoF             *parts.SeatpostDoF
	railClampDoF        *parts.RailClampDoF
	dynamicRailPitchDeg pose.Deg
	dynFrameset         FramesetPlacement
}

// OpenRearCockpit mates post and saddle onto frameset's seat-tube socket and
// rail-clamp head, validating insertion and rail-clamp compatibility immediately.
//
// saddleTopPitchDeg is the saddle's top surface heading in DynamicWorld, from
// horizontal and positive nose-up; the rail pitch follows from the saddle. A
// pitch that makes the saddle's rail travel parallel to the seat axis leaves
// the saddle nowhere to move and is rejected as invalid input.
func OpenRearCockpit(frameset *Frameset, post parts.Seatpost, saddle parts.Saddle, saddleTopPitchDeg pose.Deg) (*RearCockpitDoF, error) {
	frameset.requireValid()
	if !saddle.Valid() {
		panic("assembly: invalid Saddle")
	}
	if !isFinite(float64(saddleTopPitchDeg)) {
		return nil, invalidInput(bounds.InputSaddleRailPitch, "saddle-top pitch must be finite, got %v°", saddleTopPitchDeg)
	}
	postDoF, err := parts.MateSeatpost(frameset.SeatTube(), post)
	if err != nil {
		return nil, err
	}
	railClampDoF, err := parts.OpenRailClamp(post.RailClamp(bounds.Dynamic), saddle)
	if err != nil {
		return nil, err
	}
	d := &RearCockpitDoF{
		frameset:            frameset,
		postDoF:             postDoF,
		railClampDoF:        railClampDoF,
		dynamicRailPitchDeg: saddle.RailPitchForTopPitch(saddleTopPitchDeg),
		dynFrameset:         frameset.Place(bounds.Dynamic),
	}
	sheet := d.Planar2DoF()
	if _, _, ok := sheet.travelTo(sheet.Origin); !ok {
		return nil, invalidInput(bounds.InputSaddleRailPitch, "saddle-top pitch %v° makes the saddle rails parallel to the seat axis; cannot fit the saddle", saddleTopPitchDeg)
	}
	return d, nil
}

func (d *RearCockpitDoF) requireValid() {
	if d == nil || d.frameset == nil || d.postDoF == nil || d.railClampDoF == nil {
		panic("assembly: uninitialized RearCockpitDoF")
	}
}

// Planar2DoF returns the 2-DoF affine BRP surface in DynamicWorld parameterized
// by (SeatpostInsertion, SaddleRailOffset).
func (d *RearCockpitDoF) Planar2DoF() Planar2DoF {
	d.requireValid()
	insJoint := d.postDoF.InsertionJoint()
	probeIns := insJoint.Allowed().Max()
	clampedPost, err := d.postDoF.Clamp(probeIns)
	if err != nil {
		panic(fmt.Sprintf("assembly: internal probe Clamp(%v) failed: %v", probeIns, err))
	}
	postDyn := clampedPost.PlaceInWorld(d.dynFrameset.FrameToWorld)
	railTurn := parts.RailTurnForWorldPitch(postDyn.CradleInWorld.HeadingInDst(), d.dynamicRailPitchDeg)
	probeRail := d.railClampDoF.AllowedRailOffset().Midpoint()
	clampedHead, err := d.railClampDoF.Clamp(probeRail, railTurn)
	if err != nil {
		panic(fmt.Sprintf("assembly: internal probe rail head Clamp(%v) failed: %v", probeRail, err))
	}
	saddleDyn := clampedHead.Place(postDyn.CradleInWorld)

	return Planar2DoF{
		Origin: saddleDyn.BRP.Origin(),
		AxisA:  ProjectSlideJoint(insJoint, probeIns, postDyn.CollarInWorld),
		AxisB:  ProjectSlideJoint(d.railClampDoF.RailSlideJoint(railTurn), probeRail, saddleDyn.RailClampInTarget),
	}
}

// Clamp locks the seatpost at insertionMm and the rail-clamp head at
// railOffsetMm with its physical tilt angle solved in DynamicWorld to achieve
// dynamicRailPitchDeg, returning an immutable SeatedFrameset.
func (d *RearCockpitDoF) Clamp(insertionMm, railOffsetMm float64) (*SeatedFrameset, error) {
	d.requireValid()
	clampedPost, err := d.postDoF.Clamp(insertionMm)
	if err != nil {
		return nil, err
	}
	postDyn := clampedPost.PlaceInWorld(d.dynFrameset.FrameToWorld)
	railTurn := parts.RailTurnForWorldPitch(postDyn.CradleInWorld.HeadingInDst(), d.dynamicRailPitchDeg)
	clampedHead, err := d.railClampDoF.Clamp(railOffsetMm, railTurn)
	if err != nil {
		return nil, err
	}
	saddleDyn := clampedHead.Place(postDyn.CradleInWorld)
	return &SeatedFrameset{
		frameset:            d.frameset,
		seatpost:            clampedPost,
		railHead:            clampedHead,
		dynamicRailPitchDeg: d.dynamicRailPitchDeg,
		dynFrameset:         d.dynFrameset,
		dynSeatpost:         postDyn,
		dynSaddle:           saddleDyn,
	}, nil
}

// RearOutcome says how a rear cockpit fit met its BRP target.
type RearOutcome int

const (
	// RearExact places BRP exactly at the target.
	RearExact RearOutcome = iota + 1
	// RearLimit holds BRP at the target's BRP height, at the end of the
	// reachable angle range nearer the target's angle.
	RearLimit
	// RearHeightOutOfRange means no seatpost position reaches the target's BRP
	// height, and BRP sits at the reachable height nearest it.
	RearHeightOutOfRange
)

// RailRoom is how far the saddle can still slide along its rails from the
// placed offset, in millimeters.
type RailRoom struct {
	ForwardMm float64
	BackMm    float64
}

// MinMm returns the smaller of forward and back rail room.
func (r RailRoom) MinMm() float64 {
	return min(r.ForwardMm, r.BackMm)
}

// InsertionRoom is how far the seatpost can still move deeper or shallower in
// the seat tube from the placed insertion, in millimeters.
type InsertionRoom struct {
	DeeperMm    float64
	ShallowerMm float64
}

// MinMm returns the smaller of deeper and shallower insertion room.
func (r InsertionRoom) MinMm() float64 {
	return min(r.DeeperMm, r.ShallowerMm)
}

// SaddleRoom is how far BRP can still move forward or back along the target
// BRP-height circle about BB from the placed BRP, in degrees.
type SaddleRoom struct {
	ForwardDeg pose.Deg
	BackDeg    pose.Deg
}

// MinDeg returns the smaller of forward and back saddle room.
func (r SaddleRoom) MinDeg() pose.Deg {
	return min(r.ForwardDeg, r.BackDeg)
}

// RearFit is a rear cockpit fitted to a BRP target. Construct it with
// RearCockpitDoF.FitToBRP.
type RearFit struct {
	Seated  *SeatedFrameset
	Outcome RearOutcome
	// LimitedBy lists the rear inputs held at a bound, seatpost insertion
	// before rail offset. It is empty exactly when Outcome is RearExact.
	LimitedBy []bounds.InputField
	// AngleMissDeg, on RearLimit, is the target's chart BRP angle minus the
	// placed one, so it is positive when the target sits steeper, further
	// forward, than the saddle reaches.
	AngleMissDeg pose.Deg
	// HeightMissMm, on RearHeightOutOfRange, is the target BRP height minus the
	// placed one.
	HeightMissMm float64
	// SaddleRoom, on RearExact and RearLimit, is how far BRP can still move
	// forward or back along the target BRP-height circle from the placed BRP.
	// It is unset on RearHeightOutOfRange.
	SaddleRoom SaddleRoom
}

// FitToBRP places the saddle for target in polar coordinates about BB, so a
// saddle that cannot reach target keeps the target's leg extension whenever
// it can. The circle of target's BRP height meets the reachable BRP
// parallelogram in a range of angles:
//   - When target's angle is in range, BRP is placed exactly (RearExact).
//   - Otherwise BRP moves along that circle to the nearer end of the range
//     (RearLimit). Ends equally near take the front end.
//   - When the circle misses, BRP goes to the reachable point whose height is
//     nearest the target's (RearHeightOutOfRange).
//
// It returns an input error when target is not finite or not above BB.
func (d *RearCockpitDoF) FitToBRP(target pose.Point) (RearFit, error) {
	d.requireValid()
	if !isFinitePoint(target) {
		return RearFit{}, invalidInput(bounds.InputFitTargetBRP, "BRP fit target must be finite, got (%v, %v) mm", target.X(), target.Y())
	}
	bb := bounds.WorldOriginPose(target.CoordinateSystem(), 0).Origin()
	if bb.VerticalOffsetTo(target) <= 0 {
		return RearFit{}, invalidInput(bounds.InputFitTargetBRP, "BRP fit target must be above BB, got %v mm", target.Y())
	}
	sheetFit, err := fitSheetToBRP(d.Planar2DoF(), target)
	if err != nil {
		return RearFit{}, err
	}
	seated, err := d.Clamp(sheetFit.valA, sheetFit.valB)
	if err != nil {
		return RearFit{}, err
	}
	placed := seated.dynSaddle.BRP.Origin()
	fitted := RearFit{
		Seated:     seated,
		Outcome:    sheetFit.outcome,
		LimitedBy:  sheetFit.limited,
		SaddleRoom: sheetFit.saddleRoom,
	}
	targetPolar, placedPolar := bounds.NewBRPPolar(target), bounds.NewBRPPolar(placed)
	switch sheetFit.outcome {
	case RearExact:
		if miss := target.Sub(placed); miss.Norm() > 1e-6 {
			return RearFit{}, fmt.Errorf("saddle fitting forward check missed target by %v mm", miss.Norm())
		}
	case RearLimit:
		fitted.AngleMissDeg = (targetPolar.ChartAngle() - placedPolar.ChartAngle()).Wrapped()
	case RearHeightOutOfRange:
		fitted.HeightMissMm = targetPolar.HeightMm - placedPolar.HeightMm
	}
	return fitted, nil
}

// saddleRoomRoundoffDeg clamps tiny negative round-off when a placed BRP sits
// right on a boundary of the reachable parallelogram without hiding a real
// negative discrepancy.
const saddleRoomRoundoffDeg pose.Deg = 1e-6

func saddleRoomFromReach(angles BRPAngleRange) (SaddleRoom, error) {
	forward := -angles.FrontDelta
	back := angles.RearDelta
	if forward < -saddleRoomRoundoffDeg || back < -saddleRoomRoundoffDeg {
		return SaddleRoom{}, fmt.Errorf("placed BRP lies outside its reachable arc (%v° to %v°)", angles.FrontDelta, angles.RearDelta)
	}
	if forward < 0 {
		forward = 0
	}
	if back < 0 {
		back = 0
	}
	return SaddleRoom{ForwardDeg: forward, BackDeg: back}, nil
}

// sheetFit is where fitSheetToBRP places a landmark on a Planar2DoF.
type sheetFit struct {
	valA, valB float64
	outcome    RearOutcome
	limited    []bounds.InputField
	saddleRoom SaddleRoom
}

// fitSheetToBRP places sheet's landmark for target as FitToBRP describes,
// with BB at its world's origin.
func fitSheetToBRP(sheet Planar2DoF, target pose.Point) (sheetFit, error) {
	corners := sheet.Corners()
	for _, corner := range corners {
		if !isFinitePoint(corner) {
			return sheetFit{}, fmt.Errorf("saddle travel must be bounded to fit the saddle")
		}
	}
	bb := bounds.WorldOriginPose(target.CoordinateSystem(), 0).Origin()
	if valA, valB, ok := SolvePlanar2DoF(sheet, target); ok {
		placedPolar := bounds.NewBRPPolar(sheet.pointAt(valA, valB))
		reach, err := IntersectBRPCircle(bb, placedPolar.HeightMm, placedPolar.Heading, corners)
		if err != nil {
			return sheetFit{}, err
		}
		if !reach.InRange {
			return sheetFit{}, fmt.Errorf("placed BRP height %v mm missed the saddle region", placedPolar.HeightMm)
		}
		room, err := saddleRoomFromReach(reach.BRPAngleRange)
		if err != nil {
			return sheetFit{}, err
		}
		return sheetFit{valA: valA, valB: valB, outcome: RearExact, saddleRoom: room}, nil
	}
	polar := bounds.NewBRPPolar(target)
	reach, err := IntersectBRPCircle(bb, polar.HeightMm, polar.Heading, corners)
	if err != nil {
		return sheetFit{}, err
	}
	outcome := RearHeightOutOfRange
	var placed pose.Point
	var room SaddleRoom
	if reach.InRange {
		outcome = RearLimit
		span := reach.RearDelta - reach.FrontDelta
		if span < 0 {
			return sheetFit{}, fmt.Errorf("invalid reachable BRP arc (%v° to %v°)", reach.FrontDelta, reach.RearDelta)
		}
		end := reach.FrontDelta
		room = SaddleRoom{ForwardDeg: 0, BackDeg: span}
		if math.Abs(float64(reach.RearDelta.Wrapped())) < math.Abs(float64(end.Wrapped())) {
			end = reach.RearDelta
			room = SaddleRoom{ForwardDeg: span, BackDeg: 0}
		}
		placed = bounds.BRPPolar{HeightMm: polar.HeightMm, Heading: polar.Heading.Turn(end)}.Point()
	} else {
		placed = nearestToBRPCircle(bb, polar.HeightMm, polar.Heading, corners)
	}
	valA, valB, limited, ok := sheet.boundaryParams(placed)
	if !ok {
		return sheetFit{}, fmt.Errorf("saddle fitting could not place BRP at (%v, %v) mm", placed.X(), placed.Y())
	}
	return sheetFit{valA: valA, valB: valB, outcome: outcome, limited: limited, saddleRoom: room}, nil
}

// SeatedFrameset is an immutable frameset with its seatpost and rail-clamp head
// clamped at validated bounds and locked physical clamp angle.
type SeatedFrameset struct {
	frameset            *Frameset
	seatpost            *parts.ClampedSeatpost
	railHead            *parts.ClampedRailHead
	dynamicRailPitchDeg pose.Deg
	dynFrameset         FramesetPlacement
	dynSeatpost         parts.SeatpostPlacement
	dynSaddle           parts.SaddlePlacement
}

func (s *SeatedFrameset) requireValid() {
	if s == nil || s.frameset == nil || s.seatpost == nil || s.railHead == nil {
		panic("assembly: uninitialized SeatedFrameset")
	}
}

// Frameset returns the underlying mated Frameset.
func (s *SeatedFrameset) Frameset() *Frameset {
	s.requireValid()
	return s.frameset
}

// Seatpost returns the clamped seatpost.
func (s *SeatedFrameset) Seatpost() *parts.ClampedSeatpost {
	s.requireValid()
	return s.seatpost
}

// RailHead returns the clamped seatpost rail head holding the passive saddle.
func (s *SeatedFrameset) RailHead() *parts.ClampedRailHead {
	s.requireValid()
	return s.railHead
}

// Saddle returns the passive Saddle part held in the rail head.
func (s *SeatedFrameset) Saddle() parts.Saddle {
	s.requireValid()
	return s.railHead.Saddle()
}

// DynamicRailPitchDeg returns the fitted saddle rail pitch in DynamicWorld.
func (s *SeatedFrameset) DynamicRailPitchDeg() pose.Deg {
	s.requireValid()
	return s.dynamicRailPitchDeg
}

// DynamicFrameset returns the frameset's DynamicWorld placement.
func (s *SeatedFrameset) DynamicFrameset() FramesetPlacement {
	s.requireValid()
	return s.dynFrameset
}

// DynamicSeatpost returns the clamped seatpost's DynamicWorld placement.
func (s *SeatedFrameset) DynamicSeatpost() parts.SeatpostPlacement {
	s.requireValid()
	return s.dynSeatpost
}

// DynamicSaddle returns the clamped saddle's DynamicWorld placement.
func (s *SeatedFrameset) DynamicSaddle() parts.SaddlePlacement {
	s.requireValid()
	return s.dynSaddle
}

// RailRoom returns how far the saddle can still slide along its rails from the
// clamped offset.
func (s *SeatedFrameset) RailRoom() RailRoom {
	s.requireValid()
	rail := s.railHead.RailOffset()
	return RailRoom{ForwardMm: rail.Max - rail.Value, BackMm: rail.Value - rail.Min}
}

// InsertionRoom returns how far the seatpost can still slide deeper or
// shallower from the clamped insertion.
func (s *SeatedFrameset) InsertionRoom() InsertionRoom {
	s.requireValid()
	ins := s.seatpost.Insertion()
	return InsertionRoom{DeeperMm: ins.Max - ins.Value, ShallowerMm: ins.Value - ins.Min}
}

// DynamicSeatAxisToPostTopMm returns the axial distance from BB along the seat
// tube axis to the top of the exposed seatpost shaft in DynamicWorld.
func (s *SeatedFrameset) DynamicSeatAxisToPostTopMm() float64 {
	s.requireValid()
	return SeatAxisToPostTopMm(s.dynFrameset.SeatAxis.Origin(), s.dynSeatpost.ShaftTop.Origin())
}

// DynamicBRPHeightMm returns the radial distance from BB to the saddle BRP in
// DynamicWorld.
func (s *SeatedFrameset) DynamicBRPHeightMm() float64 {
	s.requireValid()
	return BRPHeightMm(s.dynFrameset.BB.Origin(), s.dynSaddle.BRP.Origin())
}

// AttachFront mounts spacers, stem, and handlebar onto s's steerer port,
// locking the physical handlebar clamp rotation in DynamicWorld so the bar
// keeps its riding world orientation, and returns an immutable Build.
func (s *SeatedFrameset) AttachFront(spacersMm float64, stem parts.Stem, bar parts.Handlebar) (*Build, error) {
	s.requireValid()
	if !bar.Valid() {
		panic("assembly: invalid Handlebar")
	}
	front, err := mountFront(s.frameset.Steerer(), s.dynFrameset.FrameToWorld, spacersMm, stem, bar)
	if err != nil {
		return nil, err
	}
	return &Build{
		seated:       s,
		stem:         front.stem,
		handlebar:    front.handlebar,
		dynStem:      front.dynStem,
		dynHandlebar: front.dynHandlebar,
	}, nil
}

// mountedFront is the stem and handlebar clamped onto a steerer, with their
// DynamicWorld placements.
type mountedFront struct {
	stem         parts.ClampedStem
	handlebar    parts.ClampedHandlebar
	dynStem      parts.StemPlacement
	dynHandlebar parts.HandlebarPlacement
}

// mountFront mounts spacers and stem on steerer and clamps bar to the stem,
// turned so the bar keeps its riding orientation in DynamicWorld.
// dynFrameToWorld maps FrameLocal into DynamicWorld. Both AttachFront and
// Frameset.HandGripLine place the cockpit through it, so they share one
// definition of where the bar sits.
func mountFront(steerer parts.SteererPort, dynFrameToWorld pose.Transform, spacersMm float64, stem parts.Stem, bar parts.Handlebar) (mountedFront, error) {
	clampedStem, err := parts.MountStem(steerer, spacersMm, stem)
	if err != nil {
		return mountedFront{}, err
	}
	stemDyn := clampedStem.Place(dynFrameToWorld)
	clampTurn := parts.BarTurnForWorldHorizontal(stemDyn.BarClampInWorld.HeadingInDst())
	clampedBar, err := parts.MountHandlebar(clampedStem.BarClampInFrame(), bar, clampTurn)
	if err != nil {
		return mountedFront{}, err
	}
	return mountedFront{
		stem:         clampedStem,
		handlebar:    clampedBar,
		dynStem:      stemDyn,
		dynHandlebar: clampedBar.Place(stemDyn.BarClampInWorld),
	}, nil
}

// Build is a complete, immutable, physically clamped bicycle assembly whose
// joints move rigidly across Static and Dynamic load states.
type Build struct {
	seated       *SeatedFrameset
	stem         parts.ClampedStem
	handlebar    parts.ClampedHandlebar
	dynStem      parts.StemPlacement
	dynHandlebar parts.HandlebarPlacement
}

func (b *Build) requireValid() {
	if b == nil || b.seated == nil {
		panic("assembly: uninitialized Build")
	}
}

// SeatedFrameset returns the rear sub-assembly of b.
func (b *Build) SeatedFrameset() *SeatedFrameset {
	b.requireValid()
	return b.seated
}

// Fork returns the fork installed on b.
func (b *Build) Fork() parts.Fork {
	b.requireValid()
	return b.seated.Frameset().Fork()
}

// Seatpost returns the seatpost installed on b.
func (b *Build) Seatpost() parts.Seatpost {
	b.requireValid()
	return b.seated.Seatpost().Seatpost()
}

// Saddle returns the saddle mounted in b's rail clamp.
func (b *Build) Saddle() parts.Saddle {
	b.requireValid()
	return b.seated.Saddle()
}

// DynamicRailPitchDeg returns the fitted saddle rail pitch in DynamicWorld.
func (b *Build) DynamicRailPitchDeg() pose.Deg {
	b.requireValid()
	return b.seated.DynamicRailPitchDeg()
}

// Stem returns the stem mounted on b.
func (b *Build) Stem() parts.Stem {
	b.requireValid()
	return b.stem.Stem()
}

// Handlebar returns the handlebar mounted on b.
func (b *Build) Handlebar() parts.Handlebar {
	b.requireValid()
	return b.handlebar.Handlebar()
}

// DynamicFrameset returns b's precomputed DynamicWorld frameset placement.
func (b *Build) DynamicFrameset() FramesetPlacement {
	b.requireValid()
	return b.seated.DynamicFrameset()
}

// DynamicStem returns b's precomputed DynamicWorld stem placement.
func (b *Build) DynamicStem() parts.StemPlacement {
	b.requireValid()
	return b.dynStem
}

// DynamicHandlebar returns b's precomputed DynamicWorld handlebar placement.
func (b *Build) DynamicHandlebar() parts.HandlebarPlacement {
	b.requireValid()
	return b.dynHandlebar
}

// Bounds returns the clamped hardware bound statuses for b's three bounded inputs.
func (b *Build) Bounds() BuildBounds {
	b.requireValid()
	return BuildBounds{
		SeatpostInsertion: b.seated.seatpost.Insertion(),
		SaddleRailOffset:  b.seated.railHead.RailOffset(),
		StemSpacers:       b.stem.Spacers(),
	}
}

// Place runs the unified forward transform chain for state (Static or Dynamic),
// moving all clamped saddle, stem, and handlebar joints rigidly with the
// frameset pitch and seatpost cradle motion.
func (b *Build) Place(state bounds.LoadState) Placement {
	b.requireValid()
	var fsPlaced FramesetPlacement
	var postPlaced parts.SeatpostPlacement
	var saddlePlaced parts.SaddlePlacement
	var stemPlaced parts.StemPlacement
	var barPlaced parts.HandlebarPlacement
	switch state {
	case bounds.Dynamic:
		fsPlaced = b.seated.dynFrameset
		postPlaced = b.seated.dynSeatpost
		saddlePlaced = b.seated.dynSaddle
		stemPlaced = b.dynStem
		barPlaced = b.dynHandlebar
	case bounds.Static:
		fsPlaced = b.seated.frameset.Place(bounds.Static)
		postPlaced = b.seated.seatpost.PlaceInWorld(fsPlaced.FrameToWorld)
		saddlePlaced = b.seated.railHead.Place(postPlaced.CradleInWorld)
		stemPlaced = b.stem.Place(fsPlaced.FrameToWorld)
		barPlaced = b.handlebar.Place(stemPlaced.BarClampInWorld)
	default:
		panic(fmt.Sprintf("assembly: invalid LoadState %q", state))
	}

	nodes := make([]PlacedNode, 0, len(fsPlaced.Nodes)+6)
	nodes = append(nodes, fsPlaced.Nodes...)
	nodes = append(nodes,
		PlacedNode{Transform: postPlaced.CollarInWorld, Sketch: b.seated.seatpost.CollarSketch(state)},
		PlacedNode{Transform: saddlePlaced.RailClampInTarget, Sketch: b.seated.railHead.ClampSketch()},
		PlacedNode{Transform: saddlePlaced.SaddleInTarget, Sketch: b.seated.railHead.Saddle().LocalSketch()},
		PlacedNode{Transform: stemPlaced.SteererInWorld, Sketch: b.stem.SteererSketch()},
		PlacedNode{Transform: stemPlaced.BarClampInWorld, Sketch: b.stem.StemSketch()},
		PlacedNode{Transform: barPlaced.BarInWorld, Sketch: b.handlebar.LocalSketch()},
	)

	p := Placement{
		State:     state,
		Settings:  b.fittedSettings(),
		Frameset:  fsPlaced,
		Seatpost:  postPlaced,
		Saddle:    saddlePlaced,
		Stem:      stemPlaced,
		Handlebar: barPlaced,
		Nodes:     nodes,
		Bounds:    b.Bounds(),
	}
	p.Summary = summarizePlacement(p)
	return p
}

// FittedSettings records the scalar installation inputs of a placed Build
// for lossless /bike URL reconstruction.
type FittedSettings struct {
	ForkA2cMm     float64
	LowerCupMm    float64
	SagPct        float64
	WheelRadiusMm float64
	PostInsertMm  float64
	RailOffsetMm  float64
	RailPitchDeg  pose.Deg
	SpacersMm     float64
	StemLengthMm  float64
	StemAngleDeg  pose.Deg
}

func (b *Build) fittedSettings() FittedSettings {
	fs := b.seated.frameset
	stem := b.stem.Stem()
	return FittedSettings{
		ForkA2cMm:     fs.staticAxleInFork.X(),
		LowerCupMm:    fs.LowerCup().StackMm,
		SagPct:        fs.ForkSagPct(),
		WheelRadiusMm: fs.Wheels().RadiusMm,
		PostInsertMm:  b.seated.seatpost.Insertion().Value,
		RailOffsetMm:  b.seated.railHead.RailOffset().Value,
		RailPitchDeg:  b.seated.dynamicRailPitchDeg,
		SpacersMm:     b.stem.Spacers().Value,
		StemLengthMm:  stem.LengthMm(),
		StemAngleDeg:  stem.AngleDeg(),
	}
}

// BuildBounds holds the BoundStatus snapshots for a build's bounded hardware inputs.
type BuildBounds struct {
	SeatpostInsertion bounds.BoundStatus
	SaddleRailOffset  bounds.BoundStatus
	StemSpacers       bounds.BoundStatus
}

// BuildSummary holds derived geometric readouts computed from a Placement.
type BuildSummary struct {
	FramesetSummary
	SeatAxisToPostTopMm  float64
	BRPHeightMm          float64
	BrpToGripDistMm      float64
	SitBonesToGripRiseMm float64
}

func summarizePlacement(p Placement) BuildSummary {
	return BuildSummary{
		FramesetSummary:      p.Frameset.Summary(),
		SeatAxisToPostTopMm:  p.SeatAxisToPostTopMm(),
		BRPHeightMm:          p.BRPHeightMm(),
		BrpToGripDistMm:      p.BrpToGripDistMm(),
		SitBonesToGripRiseMm: p.SitBonesToGripRiseMm(),
	}
}

// Placement holds the leveled whole-bike landmark readouts for a LoadState
// alongside its scalar installation settings, hardware bound statuses, derived
// geometry summary, and per-coordinate-system sketch nodes.
type Placement struct {
	State     bounds.LoadState
	Settings  FittedSettings
	Frameset  FramesetPlacement
	Seatpost  parts.SeatpostPlacement
	Saddle    parts.SaddlePlacement
	Stem      parts.StemPlacement
	Handlebar parts.HandlebarPlacement
	Nodes     []PlacedNode
	Bounds    BuildBounds
	Summary   BuildSummary
}

// SeatAxisToPostTopMm returns the axial distance from BB along the seat tube
// axis to the top of the exposed seatpost shaft (shaftTop).
func SeatAxisToPostTopMm(seatAxis, shaftTop pose.Point) float64 {
	return seatAxis.DistanceTo(shaftTop)
}

// BRPHeightMm returns the radial distance from BB to the saddle BRP.
func BRPHeightMm(bb, brp pose.Point) float64 {
	return bb.DistanceTo(brp)
}

// BrpToGripDistMm returns the sagittal Euclidean distance from saddle BRP to
// HandGrip (the cockpit reach-distance reference anchor).
func BrpToGripDistMm(brp, handGrip pose.Point) float64 {
	return brp.DistanceTo(handGrip)
}

// SitBonesToGripRiseMm returns the vertical rise of HandGrip above SitBones.
// Measured from SitBones rather than BRP so rider-fit cockpit elevation carries
// consistently across saddles through the sit-bone contact point.
func SitBonesToGripRiseMm(sitBones, handGrip pose.Point) float64 {
	return sitBones.VerticalOffsetTo(handGrip)
}

// SeatAxisToPostTopMm returns the axial distance from BB along the seat tube
// axis to the top of the exposed seatpost shaft (ShaftTop).
func (b Placement) SeatAxisToPostTopMm() float64 {
	return SeatAxisToPostTopMm(b.Frameset.SeatAxis.Origin(), b.Seatpost.ShaftTop.Origin())
}

// BRPHeightMm returns the radial distance from BB to the saddle BRP (|BRP - BB|).
func (b Placement) BRPHeightMm() float64 {
	return BRPHeightMm(b.Frameset.BB.Origin(), b.Saddle.BRP.Origin())
}

// BrpToGripDistMm returns the sagittal Euclidean distance from saddle BRP to HandGrip
// (the cockpit reach-distance reference anchor).
func (b Placement) BrpToGripDistMm() float64 {
	return BrpToGripDistMm(b.Saddle.BRP.Origin(), b.Handlebar.HandGrip.Origin())
}

// SitBonesToGripRiseMm returns the vertical rise of HandGrip above SitBones.
// Measured from SitBones rather than BRP so rider-fit cockpit elevation carries
// consistently across saddles through the sit-bone contact point.
func (b Placement) SitBonesToGripRiseMm() float64 {
	return SitBonesToGripRiseMm(b.Saddle.SitBones.Origin(), b.Handlebar.HandGrip.Origin())
}
