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
type SaddleDimensions struct {
	RailCenterToBrpMm      float64
	RailCenterToSitBonesMm float64
	RailToBrpHeightMm      float64
	SitBonesElevationMm    float64
	RailLengthMm           float64
}

// Saddle is a purely passive rigid saddle part in SaddleLocal with unexported
// fields. Head tilt and fore-aft rail clamping belong to the seatpost's rail
// clamp head (OpenRailClamp / RailClampDoF / ClampedRailHead). Construct
// instances with NewSaddle.
type Saddle struct {
	dims  SaddleDimensions
	brp   pose.Point
	sit   pose.Point
	valid bool
}

// NewSaddle validates dims and constructs a Saddle whose BRP and SIT landmarks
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
	sitHeight := dims.RailToBrpHeightMm + dims.SitBonesElevationMm
	if !isFinite(sitHeight) {
		return Saddle{}, fmt.Errorf("saddle sit-bones height must be finite, got %v mm", sitHeight)
	}
	return Saddle{
		dims:  dims,
		brp:   pose.NewPoint(SaddleLocal, dims.RailCenterToBrpMm, dims.RailToBrpHeightMm),
		sit:   pose.NewPoint(SaddleLocal, dims.RailCenterToSitBonesMm, sitHeight),
		valid: true,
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

// BRP returns the Biomechanical Reference Point in SaddleLocal.
func (s Saddle) BRP() pose.Point {
	s.requireValid()
	return s.brp
}

// SIT returns the sit-bone support landmark in SaddleLocal.
func (s Saddle) SIT() pose.Point {
	s.requireValid()
	return s.sit
}

// RailLengthMm returns the straight clamping span of the saddle rails.
func (s Saddle) RailLengthMm() float64 {
	s.requireValid()
	return s.dims.RailLengthMm
}

// Dimensions returns the validated SaddleDimensions used to construct s.
func (s Saddle) Dimensions() SaddleDimensions {
	s.requireValid()
	return s.dims
}

// LocalSketch returns the passive saddle's rail span (centered at RailCenter
// (0, 0) along +X) and schematic profile segment (from SIT to BRP) in SaddleLocal.
func (s Saddle) LocalSketch() Sketch {
	s.requireValid()
	return Sketch{
		Spans: []LocalSpan{
			{
				Kind:     SpanSaddleRail,
				Axis:     pose.OriginPose(SaddleLocal),
				StartMm:  -s.dims.RailLengthMm / 2.0,
				LengthMm: s.dims.RailLengthMm,
			},
		},
		Segments: []LocalSegment{
			{
				Kind: SegSaddleProfile,
				From: s.sit,
				To:   s.brp,
			},
		},
	}
}
