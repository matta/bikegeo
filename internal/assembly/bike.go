// Rear-cockpit mating and clamping into a SeatedFrameset, front-cockpit
// attachment into a complete Build, and whole-bike world placement.

package assembly

import (
	"fmt"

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
func OpenRearCockpit(frameset *Frameset, post parts.Seatpost, saddle parts.Saddle, dynamicRailPitchDeg pose.Deg) (*RearCockpitDoF, error) {
	frameset.requireValid()
	if !saddle.Valid() {
		panic("assembly: invalid Saddle")
	}
	if !isFinite(float64(dynamicRailPitchDeg)) {
		return nil, invalidInput(bounds.InputSaddleRailPitch, "saddle rail pitch must be finite, got %v°", dynamicRailPitchDeg)
	}
	postDoF, err := parts.MateSeatpost(frameset.SeatTube(), post)
	if err != nil {
		return nil, err
	}
	railClampDoF, err := parts.OpenRailClamp(post.RailClamp(bounds.Dynamic), saddle)
	if err != nil {
		return nil, err
	}
	return &RearCockpitDoF{
		frameset:            frameset,
		postDoF:             postDoF,
		railClampDoF:        railClampDoF,
		dynamicRailPitchDeg: dynamicRailPitchDeg,
		dynFrameset:         frameset.Place(bounds.Dynamic),
	}, nil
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
	clampedHead, err := d.railClampDoF.Clamp(0, railTurn)
	if err != nil {
		panic(fmt.Sprintf("assembly: internal probe rail head Clamp failed: %v", err))
	}
	saddleDyn := clampedHead.Place(postDyn.CradleInWorld)

	return Planar2DoF{
		Origin: saddleDyn.BRP.Origin(),
		AxisA:  ProjectSlideJoint(insJoint, probeIns, postDyn.CollarInWorld),
		AxisB:  ProjectSlideJoint(d.railClampDoF.RailSlideJoint(railTurn), 0, saddleDyn.RailClampInTarget),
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
	if err := validatePlacementPoints("seatpost", d.dynFrameset.SeatTubeTop.Origin(), postDyn.ShaftTop.Origin(), postDyn.RailPivot.Origin()); err != nil {
		return nil, err
	}
	if err := validatePlacementPoints("saddle", postDyn.RailPivot.Origin(), saddleDyn.RailCenter.Origin(), saddleDyn.BRP.Origin(), saddleDyn.SitBones.Origin()); err != nil {
		return nil, err
	}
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

// FitToBRP solves the rear cockpit's Planar2DoF for target with height-first
// boundary clamping and clamps the resulting SeatedFrameset.
func (d *RearCockpitDoF) FitToBRP(target pose.Point) (*SeatedFrameset, []bounds.InputField, error) {
	d.requireValid()
	if !isFinitePoint(target) {
		return nil, nil, invalidInput(bounds.InputFitTargetBRP, "BRP fit target must be finite, got (%v, %v) mm", target.X(), target.Y())
	}
	ins, rail, limited, ok := SolvePlanar2DoF(d.Planar2DoF(), target)
	if !ok {
		return nil, nil, fmt.Errorf("saddle rail pitch is parallel to the seat axis; cannot fit the saddle")
	}
	seated, err := d.Clamp(ins, rail)
	if err != nil {
		return nil, nil, err
	}
	if len(limited) == 0 {
		if miss := target.Sub(seated.dynSaddle.BRP.Origin()); miss.Norm() > 1e-6 {
			return nil, nil, fmt.Errorf("saddle fitting forward check missed target by %v mm", miss.Norm())
		}
	}
	return seated, limited, nil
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

// AttachFront mounts spacers, stem, and handlebar onto s's steerer port,
// locking the physical handlebar clamp rotation in DynamicWorld so the bar
// keeps its riding world orientation, and returns an immutable Build.
func (s *SeatedFrameset) AttachFront(spacersMm float64, stem parts.Stem, bar parts.Handlebar) (*Build, error) {
	s.requireValid()
	if !bar.Valid() {
		panic("assembly: invalid Handlebar")
	}
	clampedStem, err := parts.MountStem(s.frameset.Steerer(), spacersMm, stem)
	if err != nil {
		return nil, err
	}
	stemDyn := clampedStem.Place(s.dynFrameset.FrameToWorld)
	if err := validatePlacementPoints("stem", stemDyn.HeadTubeTop.Origin(), stemDyn.SteererClamp.Origin(), stemDyn.BarClamp.Origin()); err != nil {
		return nil, err
	}
	clampTurn := parts.BarTurnForWorldHorizontal(stemDyn.BarClampInWorld.HeadingInDst())
	clampedBar, err := parts.MountHandlebar(clampedStem.BarClampInFrame(), bar, clampTurn)
	if err != nil {
		return nil, err
	}
	barDyn := clampedBar.Place(stemDyn.BarClampInWorld)
	if err := validatePlacementPoints("handlebar", barDyn.BarClamp.Origin(), barDyn.BarCenter.Origin(), barDyn.HandGrip.Origin()); err != nil {
		return nil, err
	}
	return &Build{
		seated:       s,
		stem:         clampedStem,
		handlebar:    clampedBar,
		dynStem:      stemDyn,
		dynHandlebar: barDyn,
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
// for lossless /bike URL reconstruction and CLI JSON output.
type FittedSettings struct {
	ForkA2cMm     float64  `json:"fork_a2c_mm"`
	LowerCupMm    float64  `json:"lower_cup_mm"`
	SagPct        float64  `json:"sag_pct"`
	WheelRadiusMm float64  `json:"wheel_radius_mm"`
	PostInsertMm  float64  `json:"post_insert_mm"`
	RailOffsetMm  float64  `json:"rail_offset_mm"`
	RailPitchDeg  pose.Deg `json:"rail_pitch_deg"`
	SpacersMm     float64  `json:"spacers_mm"`
	StemLengthMm  float64  `json:"stem_length_mm"`
	StemAngleDeg  pose.Deg `json:"stem_angle_deg"`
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
	SeatpostInsertion bounds.BoundStatus `json:"seatpost_insertion"`
	SaddleRailOffset  bounds.BoundStatus `json:"saddle_rail_offset"`
	StemSpacers       bounds.BoundStatus `json:"stem_spacers"`
}

// BuildSummary holds derived geometric readouts computed from a Placement.
type BuildSummary struct {
	PitchDeg             pose.Deg `json:"pitch_deg"`
	LeveledHeadTubeDeg   pose.Deg `json:"leveled_head_tube_deg"`
	LeveledSeatTubeDeg   pose.Deg `json:"leveled_seat_tube_deg"`
	WheelbaseMm          float64  `json:"wheelbase_mm"`
	TrailMm              float64  `json:"trail_mm"`
	RearCenterMm         float64  `json:"rear_center_mm"`
	RcWbRatioPct         float64  `json:"rc_wb_ratio_pct"`
	LeveledBbDropMm      float64  `json:"leveled_bb_drop_mm"`
	LeveledReachMm       float64  `json:"leveled_reach_mm"`
	LeveledStackMm       float64  `json:"leveled_stack_mm"`
	EttMm                float64  `json:"ett_mm"`
	SeatAxisToPostTopMm  float64  `json:"seat_axis_to_post_top_mm"`
	BRPHeightMm          float64  `json:"brp_height_mm"`
	BrpToGripDistMm      float64  `json:"brp_to_grip_dist_mm"`
	SitBonesToGripRiseMm float64  `json:"sit_bones_to_grip_rise_mm"`
}

func summarizePlacement(p Placement) BuildSummary {
	return BuildSummary{
		PitchDeg:             p.Frameset.PitchDeg(),
		LeveledHeadTubeDeg:   p.Frameset.LeveledHeadTubeAngleDeg(),
		LeveledSeatTubeDeg:   p.Frameset.LeveledSeatTubeAngleDeg(),
		WheelbaseMm:          p.Frameset.WheelbaseMm(),
		TrailMm:              p.Frameset.TrailMm(),
		RearCenterMm:         p.Frameset.RearCenterMm(),
		RcWbRatioPct:         p.Frameset.RcWbRatioPct(),
		LeveledBbDropMm:      p.Frameset.LeveledBbDropMm(),
		LeveledReachMm:       p.Frameset.LeveledReachMm(),
		LeveledStackMm:       p.Frameset.LeveledStackMm(),
		EttMm:                p.Frameset.EttMm(),
		SeatAxisToPostTopMm:  p.SeatAxisToPostTopMm(),
		BRPHeightMm:          p.BRPHeightMm(),
		BrpToGripDistMm:      p.BrpToGripDistMm(),
		SitBonesToGripRiseMm: p.SitBonesToGripRiseMm(),
	}
}

// Placement holds the leveled whole-bike landmark readouts for a LoadState
// alongside its scalar installation settings, hardware bound statuses, derived
// geometry summary, and per-coordinate-system sketch nodes (omitted from JSON).
type Placement struct {
	State     bounds.LoadState         `json:"state"`
	Settings  FittedSettings           `json:"settings"`
	Frameset  FramesetPlacement        `json:"frameset"`
	Seatpost  parts.SeatpostPlacement  `json:"seatpost"`
	Saddle    parts.SaddlePlacement    `json:"saddle"`
	Stem      parts.StemPlacement      `json:"stem"`
	Handlebar parts.HandlebarPlacement `json:"handlebar"`
	Nodes     []PlacedNode             `json:"-"`
	Bounds    BuildBounds              `json:"bounds"`
	Summary   BuildSummary             `json:"summary"`
}

// SeatAxisToPostTopMm returns the axial distance from BB along the seat tube
// axis to the top of the exposed seatpost shaft (ShaftTop).
func (b Placement) SeatAxisToPostTopMm() float64 {
	return b.Frameset.SeatAxis.Origin().DistanceTo(b.Seatpost.ShaftTop.Origin())
}

// BRPHeightMm returns the radial distance from BB to the saddle BRP (|BRP - BB|).
func (b Placement) BRPHeightMm() float64 {
	return b.Frameset.BB.Origin().DistanceTo(b.Saddle.BRP.Origin())
}

// BrpToGripDistMm returns the sagittal Euclidean distance from saddle BRP to HandGrip
// (the cockpit reach-distance reference anchor).
func (b Placement) BrpToGripDistMm() float64 {
	return b.Saddle.BRP.Origin().DistanceTo(b.Handlebar.HandGrip.Origin())
}

// SitBonesToGripRiseMm returns the vertical rise of HandGrip above SitBones.
// Measured from SitBones rather than BRP so rider-fit cockpit elevation carries
// consistently across saddles through the sit-bone contact point.
func (b Placement) SitBonesToGripRiseMm() float64 {
	return b.Saddle.SitBones.Origin().VerticalOffsetTo(b.Handlebar.HandGrip.Origin())
}
