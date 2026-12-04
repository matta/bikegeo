// Upper steerer stack, spacer and stem-extension joints, and clamped stem
// geometry.

package parts

import (
	"fmt"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/pose"
)

// DefaultUpperStackMm is the upper headset stack from the head tube's top face
// to the bottom of the first spacer or stem. It is the figure for the Wolf Tooth
// ZS44/28.6 Performance or Premium Upper Headset with the low-profile cover, the
// headset type on Matt's Fenrir. Every frame uses it because the others' upper
// headsets are unknown. The source is in
// internal/catalog/frame_otso_fenrir_stainless.md. DefaultMaxSpacersMm is the
// conservative spacer stack ceiling every physical build must respect.
const (
	DefaultUpperStackMm = 6.0
	DefaultMaxSpacersMm = 30.0
)

// SteererPort is the sealed upper headset and steerer mating port in
// FrameLocal. Its fields are unexported so a port can only be constructed via
// NewSteererPort with a verified SteererLocal → FrameLocal transform, a
// non-negative upper headset stack, and a spacer ceiling at most
// DefaultMaxSpacersMm.
type SteererPort struct {
	steererInFrame pose.Transform
	upperStackMm   float64
	allowedSpacers bounds.BoundedRange
	spacersJoint   bounds.SlideJoint
}

// NewSteererPort validates and constructs a SteererPort:
//   - steererInFrame: rigid transform mapping SteererLocal ((0, 0) at
//     HeadTubeTop, +X up the steerer) into FrameLocal. Passing a zero transform
//     or any other coordinate-system pair (such as LowerHeadsetLocal →
//     FrameLocal) panics deterministically.
//   - upperStackMm: axial height of the upper headset bearing and dust cover (>= 0).
//   - maxSpacersMm: maximum spacer stack permitted above the upper cover
//     (0 <= maxSpacersMm <= DefaultMaxSpacersMm).
func NewSteererPort(steererInFrame pose.Transform, upperStackMm, maxSpacersMm float64) (SteererPort, error) {
	if !steererInFrame.Src().Valid() || !steererInFrame.Dst().Valid() {
		panic("parts: SteererPort steererInFrame has invalid CoordinateSystem")
	}
	if steererInFrame.Src() != SteererLocal || steererInFrame.Dst() != FrameLocal {
		panic(fmt.Sprintf("parts: SteererPort coordinate system mismatch (want %s → %s, got %s → %s)",
			SteererLocal, FrameLocal, steererInFrame.Src(), steererInFrame.Dst()))
	}
	if !isFinitePoint(steererInFrame.OriginInDst()) || !isFinite(float64(steererInFrame.HeadingInDst().Deg())) {
		return SteererPort{}, fmt.Errorf("steerer transform must be finite")
	}
	if !isFinite(upperStackMm) || upperStackMm < 0 {
		return SteererPort{}, fmt.Errorf("upper cover must be finite and non-negative, got %v mm", upperStackMm)
	}
	if !isFinite(maxSpacersMm) || maxSpacersMm < 0 {
		return SteererPort{}, fmt.Errorf("max spacers must be finite and non-negative, got %v mm", maxSpacersMm)
	}
	if maxSpacersMm > DefaultMaxSpacersMm {
		return SteererPort{}, fmt.Errorf("max spacers must be at most %v mm, got %v mm", DefaultMaxSpacersMm, maxSpacersMm)
	}
	allowed, err := bounds.NewBoundedRange(0, maxSpacersMm, "steerer min spacers", "steerer max spacers")
	if err != nil {
		return SteererPort{}, err
	}
	spacersJoint := bounds.NewSlideJoint(
		bounds.InputStemSpacers,
		allowed,
		steererMint.Point(upperStackMm, 0),
		steererMint.Vector(1, 0),
		0,
		spacerTopMint,
	)
	return SteererPort{
		steererInFrame: steererInFrame,
		upperStackMm:   upperStackMm,
		allowedSpacers: allowed,
		spacersJoint:   spacersJoint,
	}, nil
}

func (p SteererPort) requireValid() {
	if !p.allowedSpacers.Valid() {
		panic("parts: uninitialized zero-value SteererPort")
	}
}

// Valid reports whether p was constructed via NewSteererPort.
func (p SteererPort) Valid() bool {
	return p.allowedSpacers.Valid()
}

// SteererInFrame returns the rigid transform mapping SteererLocal into FrameLocal.
func (p SteererPort) SteererInFrame() pose.Transform {
	p.requireValid()
	return p.steererInFrame
}

// UpperStackMm returns the axial stack of the upper headset bearing and dust cover.
func (p SteererPort) UpperStackMm() float64 {
	p.requireValid()
	return p.upperStackMm
}

// AllowedSpacers returns the legal spacer stack interval [0, maxSpacersMm].
func (p SteererPort) AllowedSpacers() bounds.BoundedRange {
	p.requireValid()
	return p.allowedSpacers
}

// SpacersJoint returns the 1-DoF translational SlideJoint in SteererLocal
// starting at CoverTop ((UpperStackMm, 0)) with unit vector (+1, 0) per +1 mm
// of steerer spacers over AllowedSpacers().
func (p SteererPort) SpacersJoint() bounds.SlideJoint {
	p.requireValid()
	return p.spacersJoint
}

// clampExtensionPose computes the shared steerer stack poses and stem extension
// axis (at UpperStackMm + spacersMm + clampHeightMm/2 in SteererLocal, turned
// −90° + angleDeg) used by both StemExtensionJoint and MountStem.
func (p SteererPort) clampExtensionPose(spacersMm, clampHeightMm float64, angleDeg pose.Deg) (
	status bounds.BoundStatus,
	coverTop pose.Pose,
	spacerTop pose.Pose,
	steererClamp pose.Pose,
	extensionAxis pose.Pose,
	err error,
) {
	if !isFinite(clampHeightMm) || clampHeightMm <= 0 {
		return bounds.BoundStatus{}, pose.Pose{}, pose.Pose{}, pose.Pose{}, pose.Pose{},
			fmt.Errorf("clamp height must be finite and positive, got %v mm", clampHeightMm)
	}
	if !isFinite(float64(angleDeg)) {
		return bounds.BoundStatus{}, pose.Pose{}, pose.Pose{}, pose.Pose{}, pose.Pose{},
			invalidInput(bounds.InputStemAngle, "stem angle must be finite, got %v°", angleDeg)
	}
	spacerTopTf, status, err := p.spacersJoint.Bind(spacersMm)
	if err != nil {
		return bounds.BoundStatus{}, pose.Pose{}, pose.Pose{}, pose.Pose{}, pose.Pose{}, err
	}
	headTubeTop := steererMint.OriginPose()
	coverTop = headTubeTop.Advance(p.upperStackMm)
	spacerTop = spacerTopTf.PoseInDst()
	steererClamp = spacerTop.Advance(clampHeightMm / 2.0)
	// Turn -90° to the 0° stem datum perpendicular to the steerer, then rotate by the stem angle.
	extensionAxis = steererClamp.Turn(-90.0 + angleDeg)
	if err := validatePlacementPoints("stem", headTubeTop.Origin(), coverTop.Origin(), spacerTop.Origin(), steererClamp.Origin()); err != nil {
		return bounds.BoundStatus{}, pose.Pose{}, pose.Pose{}, pose.Pose{}, pose.Pose{}, err
	}
	return status, coverTop, spacerTop, steererClamp, extensionAxis, nil
}

// StemExtensionJoint validates spacersMm, clampHeightMm, angleDeg, and
// lengthRange on p, returning the 1-DoF translational SlideJoint in
// SteererLocal placing StemLocal along the stem extension direction
// (−90° + angleDeg from SteererClamp center) over lengthRange alongside the
// bound spacer status.
func (p SteererPort) StemExtensionJoint(spacersMm, clampHeightMm float64, angleDeg pose.Deg, lengthRange bounds.BoundedRange) (bounds.SlideJoint, bounds.BoundStatus, error) {
	p.requireValid()
	if !lengthRange.Valid() || !isFinite(lengthRange.Min()) || !isFinite(lengthRange.Max()) || lengthRange.Min() <= 0 {
		return bounds.SlideJoint{}, bounds.BoundStatus{}, fmt.Errorf("stem length range must be finite with 0 < min <= max")
	}
	status, _, _, _, extensionAxis, err := p.clampExtensionPose(spacersMm, clampHeightMm, angleDeg)
	if err != nil {
		return bounds.SlideJoint{}, bounds.BoundStatus{}, err
	}
	joint := bounds.NewSlideJoint(
		bounds.InputStemLength,
		lengthRange,
		extensionAxis.Origin(),
		pose.Along(extensionAxis.Heading(), 1),
		extensionAxis.HeadingDeg(),
		stemMint,
	)
	return joint, status, nil
}

// BarClampPort is a stem's front mating port where a handlebar attaches.
// ClampInParent maps StemLocal ((0, 0) at BarClamp center, +X pointing along
// the stem extension axis away from SteererClamp) into the owner's coordinate
// system (FrameLocal on a ClampedStem, or a target world on a StemPlacement).
type BarClampPort struct {
	ClampInParent pose.Transform
}

// Stem holds pure physical stem dimensions with unexported fields. Construct
// instances with NewStem.
type Stem struct {
	clampHeightMm float64
	lengthMm      float64
	angleDeg      pose.Deg
	valid         bool
}

// NewStem validates and constructs a Stem:
//   - clampHeightMm: axial height of the steerer clamp (> 0).
//   - lengthMm: extension from steerer axis to bar-clamp center (> 0).
//   - angleDeg: stem angle CCW from perpendicular to the steerer axis (finite).
func NewStem(clampHeightMm, lengthMm float64, angleDeg pose.Deg) (Stem, error) {
	if !isFinite(clampHeightMm) || clampHeightMm <= 0 {
		return Stem{}, fmt.Errorf("clamp height must be finite and positive, got %v mm", clampHeightMm)
	}
	if !isFinite(lengthMm) || lengthMm <= 0 {
		return Stem{}, invalidInput(bounds.InputStemLength, "stem length must be finite and positive, got %v mm", lengthMm)
	}
	if !isFinite(float64(angleDeg)) {
		return Stem{}, invalidInput(bounds.InputStemAngle, "stem angle must be finite, got %v°", angleDeg)
	}
	return Stem{
		clampHeightMm: clampHeightMm,
		lengthMm:      lengthMm,
		angleDeg:      angleDeg,
		valid:         true,
	}, nil
}

func (s Stem) requireValid() {
	if !s.valid {
		panic("parts: uninitialized zero-value Stem")
	}
}

// Valid reports whether s was constructed via NewStem.
func (s Stem) Valid() bool {
	return s.valid
}

// ClampHeightMm returns the axial height of the stem's steerer clamp.
func (s Stem) ClampHeightMm() float64 {
	s.requireValid()
	return s.clampHeightMm
}

// LengthMm returns the stem extension from steerer axis to bar-clamp center.
func (s Stem) LengthMm() float64 {
	s.requireValid()
	return s.lengthMm
}

// AngleDeg returns the stem angle CCW from perpendicular to the steerer axis.
func (s Stem) AngleDeg() pose.Deg {
	s.requireValid()
	return s.angleDeg
}

// ClampedStem is a stem mounted onto a SteererPort above a validated stack of
// steerer spacers. Its geometry is locked in FrameLocal and maps rigidly into
// any target world coordinate system through Place.
type ClampedStem struct {
	steerer           SteererPort
	stem              Stem
	spacers           bounds.BoundStatus
	coverTopLocal     pose.Pose
	spacerTopLocal    pose.Pose
	steererClampLocal pose.Pose
	barClampInSteerer pose.Transform
	barClampInFrame   pose.Transform
}

// MountStem binds spacersMm against steerer.SpacersJoint(), computes the shared
// steerer clamp-center extension pose, advances stem.LengthMm() to BarClamp,
// and composes with steerer.SteererInFrame() into FrameLocal. Sharing the
// clamp-center pose with StemExtensionJoint keeps continuous stem fitting and
// forward placement from diverging.
func MountStem(steerer SteererPort, spacersMm float64, stem Stem) (ClampedStem, error) {
	if !steerer.Valid() {
		panic("parts: invalid SteererPort")
	}
	if !stem.Valid() {
		panic("parts: invalid Stem")
	}

	status, coverTopLocal, spacerTopLocal, steererClampLocal, extensionAxis, err := steerer.clampExtensionPose(spacersMm, stem.ClampHeightMm(), stem.AngleDeg())
	if err != nil {
		return ClampedStem{}, err
	}
	barClampLocal := extensionAxis.Advance(stem.LengthMm())
	if err := validatePlacementPoints("stem", steererMint.Origin(), barClampLocal.Origin()); err != nil {
		return ClampedStem{}, err
	}

	barClampInSteerer := stemMint.UnsafeAnchor(barClampLocal)
	barClampInFrame := pose.Compose(barClampInSteerer, steerer.steererInFrame)
	if err := validatePlacementPoints("stem", steerer.steererInFrame.OriginInDst(), barClampInFrame.OriginInDst()); err != nil {
		return ClampedStem{}, err
	}

	return ClampedStem{
		steerer:           steerer,
		stem:              stem,
		spacers:           status,
		coverTopLocal:     coverTopLocal,
		spacerTopLocal:    spacerTopLocal,
		steererClampLocal: steererClampLocal,
		barClampInSteerer: barClampInSteerer,
		barClampInFrame:   barClampInFrame,
	}, nil
}

func (c *ClampedStem) requireValid() {
	if c == nil || !c.stem.Valid() {
		panic("parts: uninitialized ClampedStem")
	}
}

// Stem returns the mounted Stem specification.
func (c *ClampedStem) Stem() Stem {
	c.requireValid()
	return c.stem
}

// Spacers returns the bound spacer stack and its provenance status.
func (c *ClampedStem) Spacers() bounds.BoundStatus {
	c.requireValid()
	return c.spacers
}

// BarClampInSteerer returns the rigid transform mapping StemLocal into SteererLocal.
func (c *ClampedStem) BarClampInSteerer() pose.Transform {
	c.requireValid()
	return c.barClampInSteerer
}

// BarClampInFrame returns the stem's front BarClampPort mapped into FrameLocal.
func (c *ClampedStem) BarClampInFrame() BarClampPort {
	c.requireValid()
	return BarClampPort{ClampInParent: c.barClampInFrame}
}

// SteererSketch returns the mounted stem stack's three axial spans in
// SteererLocal: SpanUpperCover ([0, UpperStackMm] from HeadTubeTop),
// SpanSpacers ([0, SpacersMm] from CoverTop), and SpanSteererClamp
// ([−ClampHeightMm/2, +ClampHeightMm/2] centered on SteererClamp).
func (c *ClampedStem) SteererSketch() Sketch {
	c.requireValid()
	return Sketch{
		Spans: []LocalSpan{
			{
				Kind:     SpanUpperCover,
				Axis:     steererMint.OriginPose(),
				StartMm:  0,
				LengthMm: c.steerer.upperStackMm,
			},
			{
				Kind:     SpanSpacers,
				Axis:     c.coverTopLocal,
				StartMm:  0,
				LengthMm: c.spacers.Value,
			},
			{
				Kind:     SpanSteererClamp,
				Axis:     c.steererClampLocal,
				StartMm:  -c.stem.clampHeightMm / 2.0,
				LengthMm: c.stem.clampHeightMm,
			},
		},
	}
}

// StemSketch returns the mounted stem body's span in StemLocal: SpanStemBody
// anchored at StemLocal (0, 0) (BarClamp) with StartMm = −LengthMm and
// LengthMm = LengthMm.
func (c *ClampedStem) StemSketch() Sketch {
	c.requireValid()
	return Sketch{
		Spans: []LocalSpan{
			{
				Kind:     SpanStemBody,
				Axis:     stemMint.OriginPose(),
				StartMm:  -c.stem.lengthMm,
				LengthMm: c.stem.lengthMm,
			},
		},
	}
}

// StemPlacement holds the Pose-valued landmarks produced for a mounted stem in
// a target coordinate system. Each landmark carries its local orientation
// anchored at its Origin():
//   - HeadTubeTop, CoverTop, SpacerTop, SteererClamp: oriented along +X up the steerer.
//   - BarClamp: oriented along the stem extension direction away from SteererClamp.
//   - SteererInWorld: rigid transform mapping SteererLocal into the target
//     coordinate system (omitted from JSON snapshots).
//   - BarClampInWorld: rigid transform mapping StemLocal into the target
//     coordinate system (omitted from JSON snapshots).
type StemPlacement struct {
	HeadTubeTop     pose.Pose
	CoverTop        pose.Pose
	SpacerTop       pose.Pose
	SteererClamp    pose.Pose
	BarClamp        pose.Pose
	SteererInWorld  pose.Transform `json:"-"`
	BarClampInWorld pose.Transform `json:"-"`
}

// Place maps the mounted stem's landmarks through frameToWorld
// (FrameLocal → target coordinate system, such as StaticWorld or DynamicWorld).
// It panics deterministically if frameToWorld does not have FrameLocal as its
// source coordinate system.
func (c *ClampedStem) Place(frameToWorld pose.Transform) StemPlacement {
	c.requireValid()
	steererInWorld := pose.Compose(c.steerer.steererInFrame, frameToWorld)
	barClampInWorld := pose.Compose(c.barClampInSteerer, steererInWorld)
	return StemPlacement{
		HeadTubeTop:     steererInWorld.PoseInDst(),
		CoverTop:        steererInWorld.ApplyPose(c.coverTopLocal),
		SpacerTop:       steererInWorld.ApplyPose(c.spacerTopLocal),
		SteererClamp:    steererInWorld.ApplyPose(c.steererClampLocal),
		BarClamp:        barClampInWorld.PoseInDst(),
		SteererInWorld:  steererInWorld,
		BarClampInWorld: barClampInWorld,
	}
}
