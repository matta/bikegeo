// Tagged coverage readouts for the saddle at the nominal BRP height and the
// landmarks a reader requested along that circle.

package query

import (
	"encoding/json"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/pose"
)

// BRPReach reports the saddle's angle range or a signed BRP height miss.
type BRPReach interface {
	json.Marshaler
	brpReach()
}

type coverageAngleRange struct {
	FrontDeltaDeg pose.Deg `json:"front_delta_deg"`
	RearDeltaDeg  pose.Deg `json:"rear_delta_deg"`
}

type brpInRange struct {
	coverageAngleRange
	HandsShort []coverageAngleRange `json:"hands_short"`
}

func (brpInRange) brpReach() {}

func (r brpInRange) MarshalJSON() ([]byte, error) {
	type fields brpInRange
	r.FrontDeltaDeg = normalizeDeg(r.FrontDeltaDeg)
	r.RearDeltaDeg = normalizeDeg(r.RearDeltaDeg)
	handsShort := make([]coverageAngleRange, len(r.HandsShort))
	for i, span := range r.HandsShort {
		handsShort[i] = coverageAngleRange{
			FrontDeltaDeg: normalizeDeg(span.FrontDeltaDeg),
			RearDeltaDeg:  normalizeDeg(span.RearDeltaDeg),
		}
	}
	r.HandsShort = handsShort
	return json.Marshal(struct {
		Status string `json:"status"`
		fields
	}{Status: "in_range", fields: fields(r)})
}

type brpHeightMiss struct {
	BRPHeightMissMm float64 `json:"brp_height_miss_mm"`
}

func (brpHeightMiss) brpReach() {}

func (r brpHeightMiss) MarshalJSON() ([]byte, error) {
	type fields brpHeightMiss
	r.BRPHeightMissMm = normalizeZero(r.BRPHeightMissMm)
	return json.Marshal(struct {
		Status string `json:"status"`
		fields
	}{Status: "height_miss", fields: fields(r)})
}

// LandmarkReach reports the result at one requested BRP angle delta.
type LandmarkReach interface {
	json.Marshaler
	landmarkReach()
}

type reachableLandmark struct {
	BRPAngleDeltaDeg pose.Deg `json:"brp_angle_delta_deg"`
	HandsPassing     int      `json:"hands_passing"`
}

func (reachableLandmark) landmarkReach() {}

func (r reachableLandmark) MarshalJSON() ([]byte, error) {
	type fields reachableLandmark
	r.BRPAngleDeltaDeg = normalizeDeg(r.BRPAngleDeltaDeg)
	return json.Marshal(struct {
		Status string `json:"status"`
		fields
	}{Status: "reachable", fields: fields(r)})
}

type outOfRangeLandmark struct {
	BRPAngleDeltaDeg pose.Deg `json:"brp_angle_delta_deg"`
	MissDeg          pose.Deg `json:"miss_deg"`
}

func (outOfRangeLandmark) landmarkReach() {}

func (r outOfRangeLandmark) MarshalJSON() ([]byte, error) {
	type fields outOfRangeLandmark
	r.BRPAngleDeltaDeg = normalizeDeg(r.BRPAngleDeltaDeg)
	r.MissDeg = normalizeDeg(r.MissDeg)
	return json.Marshal(struct {
		Status string `json:"status"`
		fields
	}{Status: "out_of_range", fields: fields(r)})
}

type heightMissLandmark struct {
	BRPAngleDeltaDeg pose.Deg `json:"brp_angle_delta_deg"`
}

func (heightMissLandmark) landmarkReach() {}

func (r heightMissLandmark) MarshalJSON() ([]byte, error) {
	type fields heightMissLandmark
	r.BRPAngleDeltaDeg = normalizeDeg(r.BRPAngleDeltaDeg)
	return json.Marshal(struct {
		Status string `json:"status"`
		fields
	}{Status: "height_miss", fields: fields(r)})
}

// coverageBRPReach reads reach's counter-clockwise deltas as chart-angle
// deltas, which grow clockwise.
func coverageBRPReach(reach compare.BRPReach) BRPReach {
	if !reach.InRange {
		return brpHeightMiss{BRPHeightMissMm: reach.HeightMissMm}
	}
	angleRange := func(span assembly.BRPAngleRange) coverageAngleRange {
		return coverageAngleRange{FrontDeltaDeg: -span.FrontDelta, RearDeltaDeg: -span.RearDelta}
	}
	handsShort := make([]coverageAngleRange, len(reach.HandsShort))
	for index, span := range reach.HandsShort {
		handsShort[index] = angleRange(span)
	}
	return brpInRange{coverageAngleRange: angleRange(reach.BRPAngleRange), HandsShort: handsShort}
}

// coverageLandmarks reads each landmark's counter-clockwise delta and miss as
// chart-angle ones, which grow clockwise.
func coverageLandmarks(reachesHeight bool, landmarks []compare.BRPLandmark) []LandmarkReach {
	readout := make([]LandmarkReach, len(landmarks))
	for index, landmark := range landmarks {
		delta := -landmark.Delta
		switch {
		case !reachesHeight:
			readout[index] = heightMissLandmark{BRPAngleDeltaDeg: delta}
		case landmark.Miss != 0:
			readout[index] = outOfRangeLandmark{BRPAngleDeltaDeg: delta, MissDeg: -landmark.Miss}
		default:
			readout[index] = reachableLandmark{BRPAngleDeltaDeg: delta, HandsPassing: landmark.HandsPassing}
		}
	}
	return readout
}
