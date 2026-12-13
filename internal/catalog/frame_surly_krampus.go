// Published geometry chart, headset specification, and fork pairings for the Surly Krampus.

package catalog

import "github.com/matta/bikegeo/internal/parts"

// surlyKrampus returns the Surly Krampus.
//
// The frame is a chromoly 29+ trail hardtail designed around the 483 mm Krampus
// fork (47 mm offset) with a 12 mm EC44 basis cup.
//
// Source record: frame_surly_krampus.md.
// Legacy notes: legacy_frame_notes.md, section surly-krampus.
func surlyKrampus() Frame {
	family := frameFamily{
		// inferred from legacy HeadsetCupType EC44; stack is legacy CupStackMm (illustrative)
		LowerBore:       parts.Bore44Pressed,
		DefaultLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12},
	}
	return Frame{
		ID:           "surly-krampus",
		Manufacturer: "Surly",
		Model:        "Krampus",
		Year:         2024,
		DefaultSize:  "L",
		// hypothesis: legacy GeoHeadsetSpacerMm 12
		BasisLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12},
		// hypothesis: legacy surly_krampus_483 (rigid) → 483 mm effective
		BasisFork: mustBasisFork(483, 47),
		// inferred from published digits (legacy)
		ChartPrecision: ChartPrecision{
			ReachMm:          0.5,
			StackMm:          0.5,
			HeadTubeAngleDeg: 0.5,
			HeadTubeLengthMm: 0.5,
			BbDropMm:         0.5,
			ChainstayMm:      0.5,
			WheelbaseMm:      0.5,
			SeatTubeAngleDeg: 0.5,
			SeatTubeLengthMm: 0.5,
		},
		// catalog: compatible forks
		Forks: []Fork{mustFork("surly_krampus_483"), mustFork("sid_d1_100_sag15"), mustFork("sid_d1_110_sag15"), mustFork("fox34_120")},
		// published: suspension up to 550 mm (120 mm); 483 mm sold rigid fork
		ForkLimits: ForkLimits{MaxTravelMm: 120, MaxSuspensionA2cMm: 550, RigidReferenceA2cMm: 483},
		// published
		Sizes: family.sizes(
			publishedSize{
				Name:             "S",
				ReachMm:          404,
				StackMm:          593,
				HeadTubeAngleDeg: 69,
				SeatTubeAngleDeg: 73,
				HeadTubeLengthMm: 90,
				BbDropMm:         65,
				ChainstayMm:      435,
				SeatTubeLengthMm: 368,
				WheelbaseMm:      1087,
			},
			publishedSize{
				Name:             "M",
				ReachMm:          426,
				StackMm:          602,
				HeadTubeAngleDeg: 69,
				SeatTubeAngleDeg: 73,
				HeadTubeLengthMm: 100,
				BbDropMm:         65,
				ChainstayMm:      435,
				SeatTubeLengthMm: 419,
				WheelbaseMm:      1113,
			},
			publishedSize{
				Name:             "L",
				ReachMm:          448,
				StackMm:          612,
				HeadTubeAngleDeg: 69,
				SeatTubeAngleDeg: 73,
				HeadTubeLengthMm: 110,
				BbDropMm:         65,
				ChainstayMm:      435,
				SeatTubeLengthMm: 470,
				WheelbaseMm:      1138,
			},
			publishedSize{
				Name:             "XL",
				ReachMm:          470,
				StackMm:          621,
				HeadTubeAngleDeg: 69,
				SeatTubeAngleDeg: 73,
				HeadTubeLengthMm: 120,
				BbDropMm:         65,
				ChainstayMm:      435,
				SeatTubeLengthMm: 521,
				WheelbaseMm:      1164,
			},
		),
	}
}
