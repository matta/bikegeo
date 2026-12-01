// Published geometry chart, headset specification, and fork pairings for the Seven Custom.

package catalog

import "github.com/matta/bikegeo/internal/parts"

// sevenSeatTubeTopOffsetMm converts Seven's published C-C seat tube lengths (bottom
// bracket center to the top tube centerline) to C-T. Seven's bikepacking pages
// say to "add about 4.5 cm" for the length from the bottom bracket center to
// the top edge of the seat tube (frame_seven_expedition_926d.md).
const sevenSeatTubeTopOffsetMm = 45.0 // published (approximate): Seven's "add about 4.5 cm"

// sevenCustom returns the Seven Custom.
//
// The frame is the rider's custom Seven titanium 29er (design-drawing preview 2026-11-11).
// Its basis fork is the ENVE Mountain Boost at 492 mm / 52 mm rake with an 11 mm
// EC44 basis cup. Stack and wheelbase come from the 1:5 design drawing; reach
// is derived from the printed effective top tube, that stack and the seat angle.
// Seven publishes C-C seat tubes, converted with Seven's approximate
// sevenSeatTubeTopOffsetMm.
//
// Source record: frame_seven_custom.md.
// Legacy notes: legacy_frame_notes.md, section seven-custom.
func sevenCustom() Frame {
	family := frameFamily{
		// inferred from legacy HeadsetCupType EC44; stack is legacy CupStackMm (illustrative)
		LowerBore:       parts.Bore44Pressed,
		DefaultLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12},
	}
	return Frame{
		ID:           "seven-custom",
		Manufacturer: "Seven",
		Model:        "Custom",
		Year:         2026,
		DefaultSize:  "Custom",
		// hypothesis: legacy GeoHeadsetSpacerMm 11
		BasisLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 11},
		// hypothesis: legacy enve_mountain_boost (rigid) → 492 mm effective
		BasisFork: mustBasisFork(492, 52),
		// inferred from published digits (legacy); reach carries the effective top
		// tube's 0.5 plus the stack's 0.5 / tan 73°, taking the seat angle as exact
		ChartPrecision: ChartPrecision{
			ReachMm:          0.65,
			StackMm:          0.5,
			HeadTubeAngleDeg: 0.05,
			HeadTubeLengthMm: 0.5,
			BbDropMm:         0.5,
			ChainstayMm:      0.5,
			WheelbaseMm:      0.05,
			SeatTubeAngleDeg: 0.05,
			SeatTubeLengthMm: 0.5,
		},
		// catalog: compatible forks
		Forks: []Fork{enveMountainBoost, sid100, fox34_120},
		// published
		Sizes: family.sizes(
			publishedSize{
				Name:             "Custom",
				ReachMm:          reachFromEffectiveTopTube(618, 631, 73), // derived: printed ETT, drawing stack, STA
				StackMm:          631,
				HeadTubeAngleDeg: 70,
				SeatTubeAngleDeg: 73,
				HeadTubeLengthMm: 103,
				BbDropMm:         79,
				ChainstayMm:      463,
				SeatTubeLengthMm: 425 + sevenSeatTubeTopOffsetMm, // published C-C
				WheelbaseMm:      1136.2,
			},
		),
	}
}
