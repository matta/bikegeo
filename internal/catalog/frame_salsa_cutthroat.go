// Published geometry chart, headset specification, and fork pairings for the Salsa Cutthroat.

package catalog

import "github.com/matta/bikegeo/internal/parts"

// salsaCutthroat returns the Salsa Cutthroat.
//
// The frame is a carbon drop-bar endurance frame with an IS52 integrated
// headset. The published geometry is drawn around the 483 mm Cutthroat Carbon
// fork (51 mm offset), on the bare head tube.
//
// Source record: frame_salsa_cutthroat.md.
// Legacy notes: legacy_frame_notes.md, section salsa-cutthroat.
func salsaCutthroat() Frame {
	family := frameFamily{
		// inferred from legacy HeadsetCupType IS52; stack is legacy CupStackMm (illustrative)
		LowerBore:       parts.Bore52Integrated,
		DefaultLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupIS52, StackMm: 1},
	}
	return Frame{
		ID:           "salsa-cutthroat",
		Manufacturer: "Salsa",
		Model:        "Cutthroat",
		Year:         2024,
		DefaultSize:  "56cm",
		// hypothesis: legacy GeoHeadsetSpacerMm 0, the bare head tube
		BasisLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupBareHeadTube, StackMm: 0},
		// published: "Fork Length Axle to Crown 483.0", "Fork Offset 51.0", the
		// Cutthroat Carbon fork (frame_salsa_cutthroat.md, S1 and S2)
		BasisFork: mustBasisFork(483, 51),
		// reach, stack and wheelbase: half the 0.01 mm print step of the 2024 chart
		// (frame_salsa_cutthroat.md, S1); other columns legacy
		ChartPrecision: ChartPrecision{
			ReachMm:          0.005,
			StackMm:          0.005,
			HeadTubeAngleDeg: 0.5,
			HeadTubeLengthMm: 0.5,
			BbDropMm:         0.5,
			ChainstayMm:      0.5,
			WheelbaseMm:      0.005,
			SeatTubeAngleDeg: 0.125,
			SeatTubeLengthMm: 0.05,
		},
		// catalog: compatible forks
		Forks: []Fork{mustFork("firestarter_deluxe_483"), mustFork("sid_d1_100_sag15")},
		// published: suspension up to 506 mm (typically 100 mm travel); 483 mm rigid fork
		ForkLimits: ForkLimits{MaxTravelMm: 100, MaxSuspensionA2cMm: 506, RigidReferenceA2cMm: 483},
		// published
		Sizes: family.sizes(
			publishedSize{
				Name:             "52cm",
				ReachMm:          357.77,
				StackMm:          584.98,
				HeadTubeAngleDeg: 69,
				SeatTubeAngleDeg: 74.5,
				HeadTubeLengthMm: 90,
				BbDropMm:         70,
				ChainstayMm:      445,
				SeatTubeLengthMm: 355.6,
				WheelbaseMm:      1049.54,
			},
			publishedSize{
				Name:             "54cm",
				ReachMm:          372.91,
				StackMm:          592.45,
				HeadTubeAngleDeg: 69,
				SeatTubeAngleDeg: 74.25,
				HeadTubeLengthMm: 98,
				BbDropMm:         70,
				ChainstayMm:      445,
				SeatTubeLengthMm: 419.1,
				WheelbaseMm:      1067.55,
			},
			publishedSize{
				Name:             "56cm",
				ReachMm:          385.28,
				StackMm:          619.53,
				HeadTubeAngleDeg: 69,
				SeatTubeAngleDeg: 74.25,
				HeadTubeLengthMm: 127,
				BbDropMm:         70,
				ChainstayMm:      445,
				SeatTubeLengthMm: 508.0,
				WheelbaseMm:      1090.31,
			},
			publishedSize{
				Name:             "58cm",
				ReachMm:          395.13,
				StackMm:          644.73,
				HeadTubeAngleDeg: 69,
				SeatTubeAngleDeg: 74,
				HeadTubeLengthMm: 154,
				BbDropMm:         70,
				ChainstayMm:      445,
				SeatTubeLengthMm: 558.8,
				WheelbaseMm:      1109.83,
			},
			publishedSize{
				Name:             "60cm",
				ReachMm:          406.36,
				StackMm:          664.34,
				HeadTubeAngleDeg: 69,
				SeatTubeAngleDeg: 73.75,
				HeadTubeLengthMm: 175,
				BbDropMm:         70,
				ChainstayMm:      445,
				SeatTubeLengthMm: 584.2,
				WheelbaseMm:      1128.6,
			},
		),
	}
}
