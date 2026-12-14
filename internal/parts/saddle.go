// Passive rigid saddle geometry and rider-contact landmarks in rail-centered
// local coordinates.

package parts

import (
	"fmt"

	"github.com/matta/bikegeo/internal/pose"
)

// SaddleDimensions specifies a saddle's intrinsic geometry in SaddleLocal
// coordinates (anchored at RailCenter):
//   - RailCenterToBrpMm: longitudinal offset along the rail line (+X toward nose) from RailCenter to BRP.
//   - RailCenterToSitBonesMm: longitudinal offset along the rail line (+X toward nose) from RailCenter to SitBones.
//   - RailToBrpHeightMm: perpendicular offset (rail +Y, 90° CCW) from the rail line up to BRP (>= 0).
//   - SitBonesElevationMm: perpendicular offset (rail +Y) of SitBones above BRP, so
//     SitBones sits RailToBrpHeightMm + SitBonesElevationMm above the rail line.
//   - RailLengthMm: straight clamping span of the saddle rails (> 0).
//   - NoseXMm and TailXMm: signed longitudinal stations of the front and rear
//     ends, projected along the rails from RailCenter. Their heights are separate.
//   - LevelRailPitchDeg: CCW angle from the forward direction of the saddle's
//     leveling surface to the forward rail direction. It is the rail heading
//     above horizontal when the leveling surface is horizontal.
type SaddleDimensions struct {
	RailCenterToBrpMm      float64
	RailCenterToSitBonesMm float64
	RailToBrpHeightMm      float64
	SitBonesElevationMm    float64
	RailLengthMm           float64
	NoseXMm                float64
	TailXMm                float64
	LevelRailPitchDeg      pose.Deg
}

// Saddle is a purely passive rigid saddle part in SaddleLocal with unexported
// fields. Head tilt and fore-aft rail clamping belong to the seatpost's rail
// clamp head (OpenRailClamp / RailClampDoF / ClampedRailHead). Construct
// instances with NewSaddle.
type Saddle struct {
	dims     SaddleDimensions
	brp      pose.Point
	sitBones pose.Point
	valid    bool
}

// NewSaddle validates dims and constructs a Saddle whose BRP and SitBones landmarks
// are precomputed in SaddleLocal.
func NewSaddle(dims SaddleDimensions) (Saddle, error) {
	if !isFinite(dims.RailCenterToBrpMm) {
		return Saddle{}, fmt.Errorf("saddle rail-center-to-BRP offset must be finite, got %v mm", dims.RailCenterToBrpMm)
	}
	if !isFinite(dims.RailCenterToSitBonesMm) {
		return Saddle{}, fmt.Errorf("saddle rail-center-to-sit-bones offset must be finite, got %v mm", dims.RailCenterToSitBonesMm)
	}
	if !isFinite(dims.RailToBrpHeightMm) || dims.RailToBrpHeightMm < 0 {
		return Saddle{}, fmt.Errorf("saddle rail-to-BRP height must be finite and non-negative, got %v mm", dims.RailToBrpHeightMm)
	}
	if !isFinite(dims.SitBonesElevationMm) {
		return Saddle{}, fmt.Errorf("saddle sit-bones elevation must be finite, got %v mm", dims.SitBonesElevationMm)
	}
	if !isFinite(dims.RailLengthMm) || dims.RailLengthMm <= 0 {
		return Saddle{}, fmt.Errorf("saddle rail length must be finite and positive, got %v mm", dims.RailLengthMm)
	}
	if !isFinite(dims.NoseXMm) || !isFinite(dims.TailXMm) || dims.NoseXMm <= dims.TailXMm {
		return Saddle{}, fmt.Errorf("saddle nose and tail must define a finite positive length, got nose %v mm and tail %v mm", dims.NoseXMm, dims.TailXMm)
	}
	if !isFinite(float64(dims.LevelRailPitchDeg)) {
		return Saddle{}, fmt.Errorf("saddle rail pitch with the leveling surface horizontal must be finite, got %v°", dims.LevelRailPitchDeg)
	}
	sitBonesHeight := dims.RailToBrpHeightMm + dims.SitBonesElevationMm
	return Saddle{
		dims:     dims,
		brp:      saddleMint.Point(dims.RailCenterToBrpMm, dims.RailToBrpHeightMm),
		sitBones: saddleMint.Point(dims.RailCenterToSitBonesMm, sitBonesHeight),
		valid:    true,
	}, nil
}

func (s Saddle) requireValid() {
	if !s.valid {
		panic("parts: uninitialized zero-value Saddle")
	}
}

// Valid reports whether s was constructed via NewSaddle.
func (s Saddle) Valid() bool {
	return s.valid
}

// BRP returns the Biomechanical Reference Point in SaddleLocal: the top surface
// on the centerline where the saddle is 70 mm wide (W70). Placed in a world,
// its X is BRP.x ("BRP X" in the UI), the horizontal position relative to BB,
// positive forward.
func (s Saddle) BRP() pose.Point {
	s.requireValid()
	return s.brp
}

// SitBones returns the sit-bone support landmark in SaddleLocal. It is a
// physical saddle reference, not a pelvic location.
func (s Saddle) SitBones() pose.Point {
	s.requireValid()
	return s.sitBones
}

// RailLengthMm returns the straight clamping span of the saddle rails.
func (s Saddle) RailLengthMm() float64 {
	s.requireValid()
	return s.dims.RailLengthMm
}

// OverallLengthMm returns the nose-to-tail length projected along the rails.
func (s Saddle) OverallLengthMm() float64 {
	s.requireValid()
	return s.dims.NoseXMm - s.dims.TailXMm
}

// RailPitchForTopPitch returns the rail pitch that puts the saddle's top
// surface at saddleTopPitchDeg, positive nose-up from horizontal. Both are
// counter-clockwise angles from forward, so the level rail pitch adds directly.
func (s Saddle) RailPitchForTopPitch(saddleTopPitchDeg pose.Deg) pose.Deg {
	s.requireValid()
	return s.dims.LevelRailPitchDeg + saddleTopPitchDeg
}

// LevelRailPitchDeg returns the rail pitch when the saddle's leveling surface
// is horizontal, positive counterclockwise from horizontal toward the nose.
func (s Saddle) LevelRailPitchDeg() pose.Deg {
	s.requireValid()
	return s.dims.LevelRailPitchDeg
}

// Dimensions returns the validated SaddleDimensions used to construct s.
func (s Saddle) Dimensions() SaddleDimensions {
	s.requireValid()
	return s.dims
}

// LocalSketch returns the passive saddle's rail span (centered at RailCenter
// (0, 0) along +X) and schematic profile segment (from SitBones to BRP) in SaddleLocal.
func (s Saddle) LocalSketch() Sketch {
	s.requireValid()
	return Sketch{
		Spans: []LocalSpan{
			{
				Kind:     SpanSaddleRail,
				Axis:     saddleMint.OriginPose(),
				StartMm:  -s.dims.RailLengthMm / 2.0,
				LengthMm: s.dims.RailLengthMm,
			},
		},
		Segments: []LocalSegment{
			{
				Kind: SegSaddleProfile,
				From: s.sitBones,
				To:   s.brp,
			},
		},
	}
}
