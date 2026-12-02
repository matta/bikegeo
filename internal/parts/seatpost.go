// Rigid and linkage seatposts, seat-tube collar insertion joints, and the
// tilting fore-aft saddle rail-clamp head.

package parts

import (
	"fmt"
	"math"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/pose"
)

// Seatpost is the polymorphic physical seatpost contract shared across catalog,
// compare, and assembly (satisfied by RigidPost and LinkagePost).
type Seatpost interface {
	TotalLengthMm() float64
	InsertionLimits() bounds.BoundedRange
	RailClamp(state bounds.LoadState) RailClampPort
}

// SeatTubeSocket is the frame's seat-tube mating port in FrameLocal.
// CollarInFrame maps SeatTubeCollar ((0, 0) at SeatTubeTop, +X up the seat
// axis) into FrameLocal, and AllowedInsertion holds the frame's permitted
// insertion interval in millimeters.
type SeatTubeSocket struct {
	CollarInFrame    pose.Transform
	AllowedInsertion bounds.BoundedRange
}

// RailClampPort is a seatpost's upper mating port where a saddle attaches.
// CradleInParent maps SeatpostCradle ((0, 0) at the rail-clamp pivot, +X
// parallel to the shaft centerline) into the owner's coordinate system
// (SeatpostLocal on a standalone post, FrameLocal on a ClampedSeatpost), and
// ClampLengthMm is the fore-aft clamping footprint along the rails.
type RailClampPort struct {
	CradleInParent pose.Transform
	ClampLengthMm  float64
}

// requireCollarInFrame panics unless s.CollarInFrame maps SeatTubeCollar into
// FrameLocal.
func (s SeatTubeSocket) requireCollarInFrame() {
	if !s.CollarInFrame.Src().Valid() || !s.CollarInFrame.Dst().Valid() {
		panic("parts: SeatTubeSocket.CollarInFrame has invalid CoordinateSystem")
	}
	if s.CollarInFrame.Src() != SeatTubeCollar || s.CollarInFrame.Dst() != FrameLocal {
		panic(fmt.Sprintf("parts: SeatTubeSocket.CollarInFrame must map %s → %s, got %s → %s",
			SeatTubeCollar, FrameLocal, s.CollarInFrame.Src(), s.CollarInFrame.Dst()))
	}
}

// postTurnInCollarDeg is SeatpostLocal's fixed rotation in SeatTubeCollar: a
// post slides along the seat axis without turning. The insertion joint and
// PostRotationInFrame both read it, so the clamped post and the static-to-dynamic
// transfer cannot disagree about it.
const postTurnInCollarDeg pose.Deg = 0

// PostRotationInFrame returns the origin-free rotation carrying SeatpostLocal
// vectors into FrameLocal. A seatpost slides along the seat axis without
// turning, so SeatpostLocal's +X always points up the shaft exactly as
// SeatTubeCollar's +X does, whatever the insertion depth. That lets a
// displacement measured on the post (such as its sag step) be expressed in the
// frame before the post is clamped. It panics if s.CollarInFrame does not map
// SeatTubeCollar into FrameLocal.
func (s SeatTubeSocket) PostRotationInFrame() pose.Rotation {
	s.requireCollarInFrame()
	postInCollar := seatpostMint.UnsafeRotation(SeatTubeCollar, postTurnInCollarDeg)
	return pose.ComposeRotation(postInCollar, s.CollarInFrame.Rotation())
}

// PostSagStep returns the displacement in SeatpostLocal that moves post's
// rail-clamp pivot from its Static position to its Dynamic position: (0, 0)
// for a rigid post, the linkage chord for a parallelogram suspension post.
// Because the head translates without turning relative to the shaft, everything
// clamped to it (rails, saddle, BRP) moves by this same displacement. It
// returns an error if either rail clamp is non-finite or invalid, or if the
// head turns between Static and Dynamic, since a single displacement would
// then not describe the saddle's motion. Headings a whole number of turns
// apart (such as 0° and 360°) point the same way and do not count as turning. It panics if a rail clamp does not map
// SeatpostCradle into SeatpostLocal.
func PostSagStep(post Seatpost) (pose.Vector, error) {
	if post == nil {
		return pose.Vector{}, fmt.Errorf("seatpost must not be nil")
	}
	staticClamp := post.RailClamp(bounds.Static)
	dynamicClamp := post.RailClamp(bounds.Dynamic)
	if err := validateRailClampPort("static", staticClamp); err != nil {
		return pose.Vector{}, err
	}
	if err := validateRailClampPort("dynamic", dynamicClamp); err != nil {
		return pose.Vector{}, err
	}
	staticHeading := staticClamp.CradleInParent.HeadingInDst()
	dynamicHeading := dynamicClamp.CradleInParent.HeadingInDst()
	if turn := dynamicHeading.Sub(staticHeading).Wrapped(); turn != 0 {
		return pose.Vector{}, fmt.Errorf("seatpost rail clamp turns %v° between static and dynamic, so its sag is not a pure displacement", turn)
	}
	staticOrigin := staticClamp.CradleInParent.OriginInDst()
	dynamicOrigin := dynamicClamp.CradleInParent.OriginInDst()
	return dynamicOrigin.Sub(staticOrigin), nil
}

func validatePostShaft(totalLengthMm, minInsertionMm, maxInsertionMm, setbackMm, railClampLengthMm float64) (bounds.BoundedRange, error) {
	for _, v := range []float64{totalLengthMm, maxInsertionMm, minInsertionMm} {
		if !isFinite(v) {
			return bounds.BoundedRange{}, fmt.Errorf("seatpost length and insertion limits must be finite, got %v, %v, %v mm", totalLengthMm, maxInsertionMm, minInsertionMm)
		}
	}
	if !(0 < minInsertionMm && minInsertionMm <= maxInsertionMm && maxInsertionMm < totalLengthMm) {
		return bounds.BoundedRange{}, fmt.Errorf("seatpost needs 0 < min insertion <= max insertion < total length, got min %v, max %v, total %v mm", minInsertionMm, maxInsertionMm, totalLengthMm)
	}
	if !isFinite(setbackMm) || setbackMm < 0 {
		return bounds.BoundedRange{}, invalidInput(bounds.InputSeatpostSetback, "seatpost setback must be finite and non-negative, got %v mm", setbackMm)
	}
	if !isFinite(railClampLengthMm) || railClampLengthMm <= 0 {
		return bounds.BoundedRange{}, fmt.Errorf("seatpost clamp length must be finite and positive, got %v mm", railClampLengthMm)
	}
	return bounds.NewBoundedRange(minInsertionMm, maxInsertionMm, "seatpost min insertion", "seatpost max insertion")
}

// RigidPost is a fixed-geometry seatpost whose rail-clamp cradle sits at a
// constant offset in SeatpostLocal across both Static and Dynamic load states.
// Construct instances with NewRigidPost.
type RigidPost struct {
	totalLengthMm     float64
	insertionLimits   bounds.BoundedRange
	setbackMm         float64
	railClampLengthMm float64
}

// NewRigidPost validates and constructs a RigidPost:
//   - totalLengthMm: nominal distance along the shaft from its bottom tip to
//     the rail-clamp pivot projected onto the shaft axis.
//   - minInsertionMm, maxInsertionMm: the post's minimum and maximum insertion
//     marks measured from the shaft bottom (0 < min <= max < total).
//   - setbackMm: perpendicular rearward (+Y in SeatpostLocal) offset from the
//     shaft centerline to the rail-clamp pivot (>= 0).
//   - railClampLengthMm: fore-aft length of the rail clamp along the rails (> 0).
func NewRigidPost(totalLengthMm, minInsertionMm, maxInsertionMm, setbackMm, railClampLengthMm float64) (RigidPost, error) {
	limits, err := validatePostShaft(totalLengthMm, minInsertionMm, maxInsertionMm, setbackMm, railClampLengthMm)
	if err != nil {
		return RigidPost{}, err
	}
	return RigidPost{
		totalLengthMm:     totalLengthMm,
		insertionLimits:   limits,
		setbackMm:         setbackMm,
		railClampLengthMm: railClampLengthMm,
	}, nil
}

// TotalLengthMm returns the nominal shaft length from bottom tip to clamp pivot.
func (p RigidPost) TotalLengthMm() float64 {
	if !p.insertionLimits.Valid() {
		panic("parts: uninitialized zero-value RigidPost")
	}
	return p.totalLengthMm
}

// InsertionLimits returns the post's own valid insertion interval.
func (p RigidPost) InsertionLimits() bounds.BoundedRange {
	if !p.insertionLimits.Valid() {
		panic("parts: uninitialized zero-value RigidPost")
	}
	return p.insertionLimits
}

// SetbackMm returns the perpendicular rearward clamp offset from the shaft centerline.
func (p RigidPost) SetbackMm() float64 {
	if !p.insertionLimits.Valid() {
		panic("parts: uninitialized zero-value RigidPost")
	}
	return p.setbackMm
}

// RailClampLengthMm returns the fore-aft footprint of the rail clamp.
func (p RigidPost) RailClampLengthMm() float64 {
	if !p.insertionLimits.Valid() {
		panic("parts: uninitialized zero-value RigidPost")
	}
	return p.railClampLengthMm
}

// RailClamp returns the rail-clamp port in SeatpostLocal. A rigid post places
// SeatpostCradle at (TotalLengthMm, SetbackMm) with 0° rotation in both Static
// and Dynamic load states.
func (p RigidPost) RailClamp(state bounds.LoadState) RailClampPort {
	if !p.insertionLimits.Valid() {
		panic("parts: uninitialized zero-value RigidPost")
	}
	switch state {
	case bounds.Static, bounds.Dynamic:
		return RailClampPort{
			CradleInParent: seatpostCradleMint.UnsafeTransform(SeatpostLocal, seatpostMint.Point(p.totalLengthMm, p.setbackMm), 0),
			ClampLengthMm:  p.railClampLengthMm,
		}
	default:
		panic(fmt.Sprintf("parts: invalid LoadState %q", state))
	}
}

// RigidSetbackJoint returns the unbounded-above [0, +Inf) 1-DoF translational
// SlideJoint in SeatpostLocal placing SeatpostCradle at (totalLengthMm, setbackMm)
// along +Y (unit vector (0, +1) per +1 mm of setback). Used when solving for
// the hypothetical rigid seatpost setback a BRP target requires.
func RigidSetbackJoint(totalLengthMm float64) (bounds.SlideJoint, error) {
	if !isFinite(totalLengthMm) || totalLengthMm <= 0 {
		return bounds.SlideJoint{}, fmt.Errorf("seatpost total length must be finite and positive, got %v mm", totalLengthMm)
	}
	allowed, err := bounds.NewBoundedRange(0, math.Inf(1), "min seatpost setback", "")
	if err != nil {
		return bounds.SlideJoint{}, err
	}
	return bounds.NewSlideJoint(
		bounds.InputSeatpostSetback,
		allowed,
		seatpostMint.Point(totalLengthMm, 0),
		seatpostMint.Vector(0, 1),
		0,
		seatpostCradleMint,
	), nil
}

// LinkagePost is a parallelogram suspension seatpost whose rail-clamp cradle
// translates by a millimeter sagStep vector in SeatpostLocal when loaded to
// Dynamic while maintaining 0° rotation relative to the shaft.
// Construct instances with NewLinkagePost.
type LinkagePost struct {
	totalLengthMm     float64
	insertionLimits   bounds.BoundedRange
	staticSetbackMm   float64
	railClampLengthMm float64
	sagStep           pose.Vector
}

// NewLinkagePost validates and constructs a LinkagePost. The sag arguments are
// the signed millimeter displacement in SeatpostLocal added to the static cradle
// position (totalLengthMm, staticSetbackMm) in the Dynamic state:
// sagAlongShaftMm is positive up the shaft (+X) and sagRearwardMm is positive
// rearward perpendicular to it (+Y). For example (-4.3, +5.5) mm shifts the
// cradle 4.3 mm down the shaft and 5.5 mm rearward.
func NewLinkagePost(totalLengthMm, minInsertionMm, maxInsertionMm, staticSetbackMm, railClampLengthMm, sagAlongShaftMm, sagRearwardMm float64) (LinkagePost, error) {
	sagStep := seatpostMint.Vector(sagAlongShaftMm, sagRearwardMm)
	dynamicCradle := seatpostMint.Point(totalLengthMm, staticSetbackMm).Add(sagStep)

	limits, err := validatePostShaft(totalLengthMm, minInsertionMm, maxInsertionMm, staticSetbackMm, railClampLengthMm)
	if err != nil {
		return LinkagePost{}, err
	}
	if !isFinite(sagStep.X()) || !isFinite(sagStep.Y()) {
		return LinkagePost{}, fmt.Errorf("seatpost sag step must be finite, got (%v, %v) mm", sagStep.X(), sagStep.Y())
	}
	if !isFinitePoint(dynamicCradle) || dynamicCradle.X() <= 0 {
		return LinkagePost{}, fmt.Errorf("seatpost dynamic cradle axial position must be finite and positive, got %v mm", dynamicCradle.X())
	}
	return LinkagePost{
		totalLengthMm:     totalLengthMm,
		insertionLimits:   limits,
		staticSetbackMm:   staticSetbackMm,
		railClampLengthMm: railClampLengthMm,
		sagStep:           sagStep,
	}, nil
}

// TotalLengthMm returns the unloaded nominal shaft length from bottom tip to clamp pivot.
func (p LinkagePost) TotalLengthMm() float64 {
	if !p.insertionLimits.Valid() {
		panic("parts: uninitialized zero-value LinkagePost")
	}
	return p.totalLengthMm
}

// InsertionLimits returns the post's own valid insertion interval.
func (p LinkagePost) InsertionLimits() bounds.BoundedRange {
	if !p.insertionLimits.Valid() {
		panic("parts: uninitialized zero-value LinkagePost")
	}
	return p.insertionLimits
}

// StaticSetbackMm returns the unloaded perpendicular rearward clamp offset.
func (p LinkagePost) StaticSetbackMm() float64 {
	if !p.insertionLimits.Valid() {
		panic("parts: uninitialized zero-value LinkagePost")
	}
	return p.staticSetbackMm
}

// SagStep returns the millimeter displacement vector in SeatpostLocal from the
// Static cradle position to the Dynamic cradle position.
func (p LinkagePost) SagStep() pose.Vector {
	if !p.insertionLimits.Valid() {
		panic("parts: uninitialized zero-value LinkagePost")
	}
	return p.sagStep
}

// RailClampLengthMm returns the fore-aft footprint of the rail clamp.
func (p LinkagePost) RailClampLengthMm() float64 {
	if !p.insertionLimits.Valid() {
		panic("parts: uninitialized zero-value LinkagePost")
	}
	return p.railClampLengthMm
}

// RailClamp returns the rail-clamp port in SeatpostLocal for state. In Static,
// SeatpostCradle sits at (TotalLengthMm, StaticSetbackMm); in Dynamic, sagStep
// is added with 0° rotation so rail pitch stays constant relative to the shaft.
func (p LinkagePost) RailClamp(state bounds.LoadState) RailClampPort {
	if !p.insertionLimits.Valid() {
		panic("parts: uninitialized zero-value LinkagePost")
	}
	cradleOrigin := seatpostMint.Point(p.totalLengthMm, p.staticSetbackMm)
	switch state {
	case bounds.Static:
	case bounds.Dynamic:
		cradleOrigin = cradleOrigin.Add(p.sagStep)
	default:
		panic(fmt.Sprintf("parts: invalid LoadState %q", state))
	}
	return RailClampPort{
		CradleInParent: seatpostCradleMint.UnsafeTransform(SeatpostLocal, cradleOrigin, 0),
		ClampLengthMm:  p.railClampLengthMm,
	}
}

func validateRailClampPort(label string, port RailClampPort) error {
	if !port.CradleInParent.Src().Valid() || !port.CradleInParent.Dst().Valid() {
		panic(fmt.Sprintf("parts: %s RailClampPort.CradleInParent has invalid CoordinateSystem", label))
	}
	if port.CradleInParent.Src() != SeatpostCradle || port.CradleInParent.Dst() != SeatpostLocal {
		panic(fmt.Sprintf("parts: %s RailClampPort.CradleInParent must map %s → %s, got %s → %s",
			label, SeatpostCradle, SeatpostLocal, port.CradleInParent.Src(), port.CradleInParent.Dst()))
	}
	if !isFinitePoint(port.CradleInParent.OriginInDst()) || !isFinite(float64(port.CradleInParent.HeadingInDst().Deg())) {
		return fmt.Errorf("seatpost %s rail clamp transform must be finite", label)
	}
	if !isFinite(port.ClampLengthMm) || port.ClampLengthMm <= 0 {
		return fmt.Errorf("seatpost %s clamp length must be finite and positive, got %v mm", label, port.ClampLengthMm)
	}
	return nil
}

// SeatpostDoF represents a Seatpost mated into a SeatTubeSocket with shaft
// insertion still open over the intersected legal range.
type SeatpostDoF struct {
	socket         SeatTubeSocket
	post           Seatpost
	insertionJoint bounds.SlideJoint
}

// MateSeatpost mates post into socket, validates the post's shaft length and
// both load-state rail-clamp ports, intersects the post's insertion limits with
// the frame socket's allowed insertion interval, and constructs the collar
// insertion SlideJoint. It panics deterministically if socket.CollarInFrame
// does not map SeatTubeCollar into FrameLocal or a post clamp port does not map
// SeatpostCradle into SeatpostLocal, and returns an error when the insertion
// intervals do not overlap or the post dimensions are invalid.
func MateSeatpost(socket SeatTubeSocket, post Seatpost) (*SeatpostDoF, error) {
	if post == nil {
		return nil, fmt.Errorf("seatpost must not be nil")
	}
	socket.requireCollarInFrame()
	if !socket.AllowedInsertion.Valid() {
		return nil, fmt.Errorf("seat tube socket allowed insertion range is invalid")
	}
	postLimits := post.InsertionLimits()
	totalLengthMm := post.TotalLengthMm()
	staticClamp := post.RailClamp(bounds.Static)
	dynamicClamp := post.RailClamp(bounds.Dynamic)

	if err := validateRailClampPort("static", staticClamp); err != nil {
		return nil, err
	}
	if err := validateRailClampPort("dynamic", dynamicClamp); err != nil {
		return nil, err
	}
	if !isFinite(totalLengthMm) || totalLengthMm <= 0 {
		return nil, fmt.Errorf("seatpost total length must be finite and positive, got %v mm", totalLengthMm)
	}
	if !postLimits.Valid() {
		return nil, fmt.Errorf("seatpost insertion limits range is invalid")
	}
	if !isFinite(postLimits.Min()) || !isFinite(postLimits.Max()) || postLimits.Min() <= 0 || postLimits.Max() >= totalLengthMm {
		return nil, fmt.Errorf("seatpost needs 0 < min insertion <= max insertion < total length, got min %v, max %v, total %v mm",
			postLimits.Min(), postLimits.Max(), totalLengthMm)
	}
	allowed, ok := bounds.IntersectRanges(postLimits, socket.AllowedInsertion)
	if !ok {
		return nil, fmt.Errorf("frame and seatpost allow no insertion: minimum %v mm exceeds maximum %v mm",
			max(postLimits.Min(), socket.AllowedInsertion.Min()),
			min(postLimits.Max(), socket.AllowedInsertion.Max()))
	}
	insertionJoint := bounds.NewSlideJoint(
		bounds.InputSeatpostInsertion,
		allowed,
		seatTubeCollarMint.Origin(),
		seatTubeCollarMint.Vector(-1, 0),
		postTurnInCollarDeg,
		seatpostMint,
	)
	return &SeatpostDoF{
		socket:         socket,
		post:           post,
		insertionJoint: insertionJoint,
	}, nil
}

func (d *SeatpostDoF) requireValid() {
	if d == nil || d.post == nil {
		panic("parts: uninitialized SeatpostDoF")
	}
}

// Seatpost returns the mated Seatpost collaborator.
func (d *SeatpostDoF) Seatpost() Seatpost {
	d.requireValid()
	return d.post
}

// InsertionJoint returns the 1-DoF translational SlideJoint placing
// SeatpostLocal in SeatTubeCollar (unit vector (-1, 0) per +1 mm of insertion).
func (d *SeatpostDoF) InsertionJoint() bounds.SlideJoint {
	d.requireValid()
	return d.insertionJoint
}

// AllowedInsertion returns the intersected insertion interval permitted by both
// the seatpost and the frame's seat tube socket.
func (d *SeatpostDoF) AllowedInsertion() bounds.BoundedRange {
	d.requireValid()
	return d.insertionJoint.Allowed()
}

// Clamp locks the seatpost at insertionMm into the seat tube collar. Shaft
// coordinate X = insertionMm coincides with SeatTubeCollar's origin (0, 0), so
// SeatpostLocal sits at (-insertionMm, 0) in SeatTubeCollar.
func (d *SeatpostDoF) Clamp(insertionMm float64) (*ClampedSeatpost, error) {
	d.requireValid()
	postInCollar, status, err := d.insertionJoint.Bind(insertionMm)
	if err != nil {
		return nil, err
	}
	postInFrame := pose.Compose(postInCollar, d.socket.CollarInFrame)
	return &ClampedSeatpost{
		socket:       d.socket,
		post:         d.post,
		insertion:    status,
		postInCollar: postInCollar,
		postInFrame:  postInFrame,
	}, nil
}

// ClampedSeatpost is a seatpost locked at a validated insertion depth in its
// SeatTubeSocket. It evaluates its rail-clamp port, collar-local sketch, and
// world landmarks in any LoadState without mutating the clamped installation.
type ClampedSeatpost struct {
	socket       SeatTubeSocket
	post         Seatpost
	insertion    bounds.BoundStatus
	postInCollar pose.Transform
	postInFrame  pose.Transform
}

func (c *ClampedSeatpost) requireValid() {
	if c == nil || c.post == nil {
		panic("parts: uninitialized ClampedSeatpost")
	}
}

// Seatpost returns the clamped Seatpost collaborator.
func (c *ClampedSeatpost) Seatpost() Seatpost {
	c.requireValid()
	return c.post
}

// Socket returns the mated SeatTubeSocket.
func (c *ClampedSeatpost) Socket() SeatTubeSocket {
	c.requireValid()
	return c.socket
}

// Insertion returns the clamped insertion depth and bound provenance status.
func (c *ClampedSeatpost) Insertion() bounds.BoundStatus {
	c.requireValid()
	return c.insertion
}

// ExposedMm returns the nominal shaft length above SeatTubeTop
// (TotalLengthMm − InsertionMm).
func (c *ClampedSeatpost) ExposedMm() float64 {
	c.requireValid()
	return c.post.TotalLengthMm() - c.insertion.Value
}

// PostInCollar returns the rigid transform mapping SeatpostLocal into SeatTubeCollar.
func (c *ClampedSeatpost) PostInCollar() pose.Transform {
	c.requireValid()
	return c.postInCollar
}

// CollarSketch returns the clamped seatpost's schematic segments in
// SeatTubeCollar for state: SegSeatpostShaft along [0, ExposedMm] and
// SegSeatpostSetback from (ExposedMm, 0) to state's cradle origin in SeatTubeCollar.
func (c *ClampedSeatpost) CollarSketch(state bounds.LoadState) Sketch {
	c.requireValid()
	clamp := c.post.RailClamp(state)
	cradleInCollar := pose.Compose(clamp.CradleInParent, c.postInCollar)
	shaftTop := seatTubeCollarMint.Point(c.ExposedMm(), 0)
	return Sketch{
		Segments: []LocalSegment{
			{Kind: SegSeatpostShaft, From: seatTubeCollarMint.Origin(), To: shaftTop},
			{Kind: SegSeatpostSetback, From: shaftTop, To: cradleInCollar.OriginInDst()},
		},
	}
}

// RailClampInFrame returns the rail-clamp port mapped into FrameLocal for state.
func (c *ClampedSeatpost) RailClampInFrame(state bounds.LoadState) RailClampPort {
	c.requireValid()
	clamp := c.post.RailClamp(state)
	// Compose Cradle → SeatpostLocal → SeatTubeCollar first so the axial offset
	// resolves cleanly as (TotalLengthMm - InsertionMm) before rotating into FrameLocal.
	cradleInCollar := pose.Compose(clamp.CradleInParent, c.postInCollar)
	cradleInFrame := pose.Compose(cradleInCollar, c.socket.CollarInFrame)
	return RailClampPort{
		CradleInParent: cradleInFrame,
		ClampLengthMm:  clamp.ClampLengthMm,
	}
}

// SeatpostPlacement holds the Pose-valued landmarks produced for a clamped
// seatpost in a target world coordinate system. Each landmark carries the
// leveled seat-tube orientation anchored at its own Origin() (local +X pointing
// up and rearward along the shaft; local +Y pointing 90° CCW, perpendicular
// rearward):
//   - SeatTubeTop: collar origin on the seat axis where InsertionMm extends
//     downward into the frame and ExposedMm extends upward.
//   - ShaftTop: perpendicular projection of the unloaded clamp pivot onto the
//     shaft axis (ExposedMm above SeatTubeTop along local +X).
//   - RailPivot: rail-clamp pivot where saddle rails attach and tilt for the
//     world's LoadState (StaticWorld → Static, DynamicWorld → Dynamic).
//   - ExposedMm: nominal shaft length above SeatTubeTop (TotalLengthMm − InsertionMm).
//   - CollarInWorld: rigid transform mapping SeatTubeCollar into the target
//     world coordinate system (omitted from JSON snapshots).
//   - CradleInWorld: rigid transform mapping SeatpostCradle into the target
//     world coordinate system (omitted from JSON snapshots).
type SeatpostPlacement struct {
	SeatTubeTop   pose.Pose
	ShaftTop      pose.Pose
	RailPivot     pose.Pose
	ExposedMm     float64
	CollarInWorld pose.Transform `json:"-"`
	CradleInWorld pose.Transform `json:"-"`
}

// PlaceInWorld maps the clamped seatpost landmarks through frameToWorld
// (FrameLocal → StaticWorld or DynamicWorld), selecting the seatpost's LoadState
// directly from frameToWorld.Dst() so sag state and world coordinate system
// cannot disagree. It panics deterministically if frameToWorld does not map
// FrameLocal into StaticWorld or DynamicWorld.
func (c *ClampedSeatpost) PlaceInWorld(frameToWorld pose.Transform) SeatpostPlacement {
	c.requireValid()
	state, ok := bounds.LoadStateForWorld(frameToWorld.Dst())
	if !ok {
		panic(fmt.Sprintf("parts: PlaceInWorld requires frameToWorld destination %s or %s, got %s",
			bounds.StaticWorld, bounds.DynamicWorld, frameToWorld.Dst()))
	}
	collarInWorld := pose.Compose(c.socket.CollarInFrame, frameToWorld)
	seatTubeTop := collarInWorld.PoseInDst()
	exposedMm := c.ExposedMm()
	shaftTop := collarInWorld.ApplyPose(pose.NewPose(seatTubeCollarMint.Point(exposedMm, 0), 0))

	cradleInFrame := c.RailClampInFrame(state).CradleInParent
	cradleInWorld := pose.Compose(cradleInFrame, frameToWorld)
	railPivot := cradleInWorld.PoseInDst()

	return SeatpostPlacement{
		SeatTubeTop:   seatTubeTop,
		ShaftTop:      shaftTop,
		RailPivot:     railPivot,
		ExposedMm:     exposedMm,
		CollarInWorld: collarInWorld,
		CradleInWorld: cradleInWorld,
	}
}

// RailTurnForWorldPitch returns the physical head-clamp rotation (CCW relative
// to SeatpostCradle's +X shaft-parallel heading) that sets RailClampLocal (and
// the clamped saddle rails) to worldPitchDeg in cradleHeadingInWorld's ambient
// world coordinate system (StaticWorld or DynamicWorld). Positive worldPitchDeg
// raises the nose CCW. It panics deterministically if cradleHeadingInWorld is
// not in StaticWorld or DynamicWorld.
func RailTurnForWorldPitch(cradleHeadingInWorld pose.Heading, worldPitchDeg pose.Deg) pose.Deg {
	if _, ok := bounds.LoadStateForWorld(cradleHeadingInWorld.CoordinateSystem()); !ok {
		panic(fmt.Sprintf("parts: RailTurnForWorldPitch requires %s or %s heading, got %s",
			bounds.StaticWorld, bounds.DynamicWorld, cradleHeadingInWorld.CoordinateSystem()))
	}
	return bounds.WorldHeading(cradleHeadingInWorld.CoordinateSystem(), worldPitchDeg).Sub(cradleHeadingInWorld)
}

// RailClampDoF represents a passive Saddle placed into a seatpost's
// RailClampPort with head tilt (orienting RailClampLocal in SeatpostCradle) and
// fore-aft rail offset (sliding SaddleLocal in RailClampLocal) still open.
type RailClampDoF struct {
	saddle        Saddle
	clampLengthMm float64
	railJoint     bounds.SlideJoint
}

// OpenRailClamp mates a passive Saddle into clamp, verifying that
// clamp.CradleInParent maps SeatpostCradle into a valid parent coordinate
// system and that clamp.ClampLengthMm <= saddle.RailLengthMm(). It panics
// deterministically on a zero Saddle or wrong-CoordinateSystem RailClampPort.
func OpenRailClamp(clamp RailClampPort, saddle Saddle) (*RailClampDoF, error) {
	if !saddle.Valid() {
		panic("parts: invalid Saddle")
	}
	if !clamp.CradleInParent.Src().Valid() || !clamp.CradleInParent.Dst().Valid() {
		panic("parts: RailClampPort.CradleInParent has invalid CoordinateSystem")
	}
	if clamp.CradleInParent.Src() != SeatpostCradle {
		panic(fmt.Sprintf("parts: OpenRailClamp coordinate system mismatch (want source %s, got %s → %s)",
			SeatpostCradle, clamp.CradleInParent.Src(), clamp.CradleInParent.Dst()))
	}
	if !isFinitePoint(clamp.CradleInParent.OriginInDst()) || !isFinite(float64(clamp.CradleInParent.HeadingInDst().Deg())) {
		return nil, fmt.Errorf("rail clamp transform must be finite")
	}
	if !isFinite(clamp.ClampLengthMm) || clamp.ClampLengthMm <= 0 {
		return nil, fmt.Errorf("seatpost clamp length must be finite and positive, got %v mm", clamp.ClampLengthMm)
	}
	limit, err := railOffsetLimitMm(saddle.RailLengthMm(), clamp.ClampLengthMm)
	if err != nil {
		return nil, err
	}
	allowed, err := bounds.NewBoundedRange(-limit, limit, "saddle rail forward limit", "saddle rail rearward limit")
	if err != nil {
		return nil, err
	}
	railJoint := bounds.NewSlideJoint(
		bounds.InputSaddleRailOffset,
		allowed,
		railClampMint.Origin(),
		railClampMint.Vector(-1, 0),
		0,
		saddleMint,
	)
	return &RailClampDoF{
		saddle:        saddle,
		clampLengthMm: clamp.ClampLengthMm,
		railJoint:     railJoint,
	}, nil
}

func (d *RailClampDoF) requireValid() {
	if d == nil || !d.saddle.valid {
		panic("parts: uninitialized RailClampDoF")
	}
}

// AllowedRailOffset returns the legal fore-aft rail offset interval
// [−(RailLengthMm − ClampLengthMm)/2, +(RailLengthMm − ClampLengthMm)/2].
func (d *RailClampDoF) AllowedRailOffset() bounds.BoundedRange {
	d.requireValid()
	return d.railJoint.Allowed()
}

// RailClampInCradle returns the rigid transform orienting RailClampLocal in
// SeatpostCradle at physical bolt angle railTurnFromCradle (CCW relative to
// SeatpostCradle's +X axis).
func (d *RailClampDoF) RailClampInCradle(railTurnFromCradle pose.Deg) (pose.Transform, error) {
	d.requireValid()
	if !isFinite(float64(railTurnFromCradle)) {
		return pose.Transform{}, invalidInput(bounds.InputSaddleRailPitch, "saddle rail pitch must be finite, got %v°", railTurnFromCradle)
	}
	return railClampMint.UnsafeAnchor(seatpostCradleMint.OriginPose().Turn(railTurnFromCradle)), nil
}

// RailSlideJoint returns the 1-DoF translational SlideJoint sliding SaddleLocal
// in RailClampLocal (unit vector (-1, 0) per +1 mm of rearward rail offset over
// [−limit, +limit]). The physical head-clamp angle railTurnFromCradle is
// validated to be finite (panicking if non-finite) and orients RailClampLocal
// in SeatpostCradle via RailClampInCradle(railTurnFromCradle).
func (d *RailClampDoF) RailSlideJoint(railTurnFromCradle pose.Deg) bounds.SlideJoint {
	d.requireValid()
	if !isFinite(float64(railTurnFromCradle)) {
		panic(fmt.Sprintf("parts: RailSlideJoint requires finite railTurnFromCradle, got %v°", railTurnFromCradle))
	}
	return d.railJoint
}

// Clamp locks the seatpost rail-clamp head at physical bolt angle
// railTurnFromCradle (orienting RailClampLocal in SeatpostCradle) and clamps
// the saddle rails at railOffsetMm (positive slides the saddle rearward,
// placing RailCenter at (-railOffsetMm, 0) in RailClampLocal).
func (d *RailClampDoF) Clamp(railOffsetMm float64, railTurnFromCradle pose.Deg) (*ClampedRailHead, error) {
	d.requireValid()
	railClampInCradle, err := d.RailClampInCradle(railTurnFromCradle)
	if err != nil {
		return nil, err
	}
	saddleInClamp, status, err := d.railJoint.Bind(railOffsetMm)
	if err != nil {
		return nil, err
	}
	saddleInCradle := pose.Compose(saddleInClamp, railClampInCradle)
	return &ClampedRailHead{
		saddle:             d.saddle,
		clampLengthMm:      d.clampLengthMm,
		railOffset:         status,
		railTurnFromCradle: railTurnFromCradle,
		railClampInCradle:  railClampInCradle,
		saddleInClamp:      saddleInClamp,
		saddleInCradle:     saddleInCradle,
	}, nil
}

// ClampedRailHead is a seatpost rail-clamp head locked at a physical tilt angle
// in SeatpostCradle and clamping a passive Saddle at a validated fore-aft rail
// offset in RailClampLocal. Placing it through different cradleInTarget
// transforms (StaticWorld vs. DynamicWorld) moves both the clamp jaws and the
// saddle rigidly with the post cradle without re-leveling to gravity.
type ClampedRailHead struct {
	saddle             Saddle
	clampLengthMm      float64
	railOffset         bounds.BoundStatus
	railTurnFromCradle pose.Deg
	railClampInCradle  pose.Transform
	saddleInClamp      pose.Transform
	saddleInCradle     pose.Transform
}

func (c *ClampedRailHead) requireValid() {
	if c == nil || !c.saddle.valid {
		panic("parts: uninitialized ClampedRailHead")
	}
}

// Saddle returns the clamped passive Saddle part.
func (c *ClampedRailHead) Saddle() Saddle {
	c.requireValid()
	return c.saddle
}

// ClampLengthMm returns the fore-aft clamping footprint of the rail-clamp jaws.
func (c *ClampedRailHead) ClampLengthMm() float64 {
	c.requireValid()
	return c.clampLengthMm
}

// RailOffset returns the clamped fore-aft rail offset and its bound provenance.
func (c *ClampedRailHead) RailOffset() bounds.BoundStatus {
	c.requireValid()
	return c.railOffset
}

// RailTurnFromCradle returns the locked physical bolt turn from SeatpostCradle
// to RailClampLocal.
func (c *ClampedRailHead) RailTurnFromCradle() pose.Deg {
	c.requireValid()
	return c.railTurnFromCradle
}

// RailClampInCradle returns the rigid transform mapping RailClampLocal into SeatpostCradle.
func (c *ClampedRailHead) RailClampInCradle() pose.Transform {
	c.requireValid()
	return c.railClampInCradle
}

// SaddleInClamp returns the rigid transform mapping SaddleLocal into RailClampLocal.
func (c *ClampedRailHead) SaddleInClamp() pose.Transform {
	c.requireValid()
	return c.saddleInClamp
}

// SaddleInCradle returns the composite rigid transform mapping SaddleLocal into SeatpostCradle.
func (c *ClampedRailHead) SaddleInCradle() pose.Transform {
	c.requireValid()
	return c.saddleInCradle
}

// ClampSketch returns the tilted rail-clamp head's jaw span in RailClampLocal
// (SpanRailClamp of length ClampLengthMm centered at (0, 0) along +X).
func (c *ClampedRailHead) ClampSketch() Sketch {
	c.requireValid()
	return Sketch{
		Spans: []LocalSpan{
			{
				Kind:     SpanRailClamp,
				Axis:     railClampMint.OriginPose(),
				StartMm:  -c.clampLengthMm / 2.0,
				LengthMm: c.clampLengthMm,
			},
		},
	}
}

// SaddlePlacement holds the Pose-valued landmarks and node transforms produced
// for a ClampedRailHead in a target coordinate system:
//   - RailPivot: incoming cradle attachment pose (oriented along the seatpost shaft).
//   - RailClamp: the seatpost's rail clamp jaws, centered on RailPivot and
//     turned to lie along RailClampLocal's +X orientation.
//   - RailCenter: midpoint of the straight rail clamping section (SaddleLocal origin).
//   - BRP: Biomechanical Reference Point (+RailCenterToBrpMm, +RailToBrpHeightMm) in SaddleLocal.
//   - SitBones: modeled sit-bone support landmark (RailCenterToSitBonesMm,
//     RailToBrpHeightMm + SitBonesElevationMm) in SaddleLocal.
//   - RailClampInTarget: rigid transform mapping RailClampLocal into the target
//     coordinate system (omitted from JSON snapshots).
//   - SaddleInTarget: rigid transform mapping SaddleLocal into the target
//     coordinate system (omitted from JSON snapshots).
//
// RailClamp, RailCenter, BRP, and SitBones all point forward along the rail
// toward the nose (local +Y 90° CCW, perpendicular upward), anchored at each
// landmark's own Origin().
type SaddlePlacement struct {
	RailPivot         pose.Pose
	RailClamp         pose.Pose
	RailCenter        pose.Pose
	BRP               pose.Pose
	SitBones          pose.Pose
	RailClampInTarget pose.Transform `json:"-"`
	SaddleInTarget    pose.Transform `json:"-"`
}

// Place maps the clamped rail head's clamp jaws (RailClampLocal) and passive
// saddle landmarks (SaddleLocal) through cradleInTarget (SeatpostCradle →
// target coordinate system, such as StaticWorld, DynamicWorld, or FrameLocal).
// It panics deterministically if cradleInTarget does not have SeatpostCradle as
// its source coordinate system.
func (c *ClampedRailHead) Place(cradleInTarget pose.Transform) SaddlePlacement {
	c.requireValid()
	railClampInTarget := pose.Compose(c.railClampInCradle, cradleInTarget)
	saddleInTarget := pose.Compose(c.saddleInCradle, cradleInTarget)
	railPivot := cradleInTarget.PoseInDst()
	railClamp := railClampInTarget.PoseInDst()
	railCenter := saddleInTarget.PoseInDst()
	brp := saddleInTarget.ApplyPose(pose.NewPose(c.saddle.BRP(), 0))
	sitBones := saddleInTarget.ApplyPose(pose.NewPose(c.saddle.SitBones(), 0))
	return SaddlePlacement{
		RailPivot:         railPivot,
		RailClamp:         railClamp,
		RailCenter:        railCenter,
		BRP:               brp,
		SitBones:          sitBones,
		RailClampInTarget: railClampInTarget,
		SaddleInTarget:    saddleInTarget,
	}
}

// railOffsetLimitMm returns the symmetric rail offset bound
// (railLengthMm − clampLengthMm)/2: the clamp head must stay on the rails.
func railOffsetLimitMm(railLengthMm, clampLengthMm float64) (float64, error) {
	limit := (railLengthMm - clampLengthMm) / 2
	if !isFinite(limit) || limit < 0 {
		return 0, fmt.Errorf("seatpost clamp length %v mm exceeds saddle rail length %v mm", clampLengthMm, railLengthMm)
	}
	return limit, nil
}
