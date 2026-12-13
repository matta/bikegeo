// Published geometry chart, headset specification, and fork pairings for the Esker Hayduke.

package catalog

import "github.com/matta/bikegeo/internal/parts"

// eskerHayduke returns the Esker Hayduke.
//
// The frame is a chromoly adventure hardtail. Its basis fork is a 120 mm fork at
// 30% sag (495 mm effective) with a 12 mm EC44 basis cup. Portage dropouts run
// 440–454 mm; the chart is drawn at 440 mm. The S4 wheelbase needs a documented
// allowance.
//
// Source record: frame_esker_hayduke.md.
// Legacy notes: legacy_frame_notes.md, section esker-hayduke.
func eskerHayduke() Frame {
	family := frameFamily{
		// inferred from legacy HeadsetCupType EC44; stack is legacy CupStackMm (illustrative)
		LowerBore:       parts.Bore44Pressed,
		DefaultLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12},
	}
	return Frame{
		ID:             "esker-hayduke",
		Manufacturer:   "Esker",
		Model:          "Hayduke",
		Year:           2024,
		DefaultSize:    "S3",
		MaxChainstayMm: 454, // published: sliding dropouts 440–454 mm
		// hypothesis: legacy GeoHeadsetSpacerMm 12
		BasisLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12},
		// hypothesis: legacy pike_120 @ 30% sag → 495 mm effective
		BasisFork: mustBasisFork(495, 44),
		// inferred from published digits (legacy)
		ChartPrecision: ChartPrecision{
			ReachMm:          0.5,
			StackMm:          0.5,
			HeadTubeAngleDeg: 0.25,
			HeadTubeLengthMm: 0.5,
			BbDropMm:         0.5,
			ChainstayMm:      0.5,
			WheelbaseMm:      0.5,
			SeatTubeAngleDeg: 0.5,
			SeatTubeLengthMm: 0.5,
		},
		// catalog: compatible forks
		Forks: []Fork{mustFork("pike_120"), mustFork("fox34_130"), mustFork("enve_mountain_boost"), mustFork("lithic_carbon_mountain")},
		// published: 120 mm travel, within 10 mm approved; Esker's 495 mm steel fork
		ForkLimits: ForkLimits{MaxTravelMm: 130, RigidReferenceA2cMm: 495},
		// published
		Sizes: family.sizes(
			publishedSize{
				Name:               "S1",
				ReachMm:            420,
				StackMm:            615,
				HeadTubeAngleDeg:   67.5,
				SeatTubeAngleDeg:   74,
				HeadTubeLengthMm:   105,
				BbDropMm:           65,
				ChainstayMm:        440,
				SeatTubeLengthMm:   380,
				WheelbaseMm:        1130,
				MaxPostInsertionMm: 260,
			},
			publishedSize{
				Name:               "S2",
				ReachMm:            450,
				StackMm:            620,
				HeadTubeAngleDeg:   67.5,
				SeatTubeAngleDeg:   74,
				HeadTubeLengthMm:   110,
				BbDropMm:           65,
				ChainstayMm:        440,
				SeatTubeLengthMm:   435,
				WheelbaseMm:        1160,
				MaxPostInsertionMm: 265,
			},
			publishedSize{
				Name:               "S3",
				ReachMm:            470,
				StackMm:            630,
				HeadTubeAngleDeg:   67.5,
				SeatTubeAngleDeg:   74,
				HeadTubeLengthMm:   120,
				BbDropMm:           65,
				ChainstayMm:        440,
				SeatTubeLengthMm:   485,
				WheelbaseMm:        1183,
				MaxPostInsertionMm: 315,
			},
			publishedSize{
				Name:               "S4",
				ReachMm:            500,
				StackMm:            645,
				HeadTubeAngleDeg:   67.5,
				SeatTubeAngleDeg:   74,
				HeadTubeLengthMm:   140,
				BbDropMm:           65,
				ChainstayMm:        440,
				SeatTubeLengthMm:   530,
				WheelbaseMm:        1218,
				MaxPostInsertionMm: 360,
				Allowance: ChartAllowance{
					WheelbaseMm: 1.2,
					Reason:      "The published S4 wheelbase is 5.42 mm longer than the declared front axle position (HTL + cup + A2C) gives, 1.11 mm beyond rounding; S1–S3 are consistent within rounding.",
				},
			},
		),
	}
}
