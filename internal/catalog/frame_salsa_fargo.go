// Published geometry chart, headset specification, and fork pairings for the Salsa Fargo.

package catalog

import "github.com/matta/bikegeo/internal/parts"

// salsaFargo returns the Salsa Fargo.
//
// The frame is a steel drop-bar bikepacking frame. Salsa's 2024 chart is drawn
// for a 480 × 51 mm Firestarter Deluxe fork, which Salsa calls equivalent to a
// 100 mm fork at 20% sag; physical forks install in the 12 mm EC44 cup.
// Alternator V1.5 dropouts run 445–462 mm, and the chart prints a wheelbase
// range for each size; the catalog places the long end, 462 mm.
//
// Source record: frame_salsa_fargo.md.
// Legacy notes: legacy_frame_notes.md, section salsa-fargo.
func salsaFargo() Frame {
	family := frameFamily{
		// published ZS44 upper / EC44 lower (Cane Creek 40); stack illustrative
		LowerBore:       parts.Bore44Pressed,
		DefaultLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12},
	}
	return Frame{
		ID:             "salsa-fargo",
		Manufacturer:   "Salsa",
		Model:          "Fargo",
		Year:           2024,
		DefaultSize:    "L",
		MaxChainstayMm: 462, // published: Alternator V1.5 dropouts 445–462 mm
		// hypothesis (Q44, Q81): the stated 480 mm fork passes only with a cup
		// under it; the published stacks imply 481.3–481.7 mm A2C over a 12 mm
		// EC44 cup (Cane Creek 40 lower), and 493.3–493.7 mm over the bare head tube
		BasisLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12},
		// published: "Measurements based on: A Firestarter Deluxe Fork which is
		// 480 x 51 mm offset"
		BasisFork: mustBasisFork(480, 51),
		// inferred from published digits: whole millimeters, head angles 68.5
		// and 69.0, seat angles 73 and 74, seat tubes printed to 0.1 mm
		ChartPrecision: ChartPrecision{
			ReachMm:          0.5,
			StackMm:          0.5,
			HeadTubeAngleDeg: 0.25,
			HeadTubeLengthMm: 0.5,
			BbDropMm:         0.5,
			ChainstayMm:      0.5,
			WheelbaseMm:      0.5,
			SeatTubeAngleDeg: 0.5,
			SeatTubeLengthMm: 0.05,
		},
		// catalog: compatible forks
		Forks: []Fork{mustFork("firestarter_deluxe_483"), mustFork("sid_d1_100_sag15")},
		// published: 511 mm suspension (100 mm travel) and 486 mm rigid maximums
		ForkLimits: ForkLimits{MaxTravelMm: 100, MaxSuspensionA2cMm: 511, MaxRigidA2cMm: 486},
		// published
		Sizes: family.sizes(
			publishedSize{
				Name:             "XS",
				ReachMm:          350,
				StackMm:          594,
				HeadTubeAngleDeg: 68.5,
				SeatTubeAngleDeg: 74,
				HeadTubeLengthMm: 90,
				BbDropMm:         70,
				ChainstayMm:      462,
				SeatTubeLengthMm: 355.6,
				WheelbaseMm:      1067, // long-dropout endpoint
			},
			publishedSize{
				Name:             "S",
				ReachMm:          364,
				StackMm:          615,
				HeadTubeAngleDeg: 69,
				SeatTubeAngleDeg: 74,
				HeadTubeLengthMm: 110,
				BbDropMm:         70,
				ChainstayMm:      462,
				SeatTubeLengthMm: 406.4,
				WheelbaseMm:      1084, // long-dropout endpoint
			},
			publishedSize{
				Name:             "M",
				ReachMm:          368,
				StackMm:          643,
				HeadTubeAngleDeg: 69,
				SeatTubeAngleDeg: 73,
				HeadTubeLengthMm: 140,
				BbDropMm:         70,
				ChainstayMm:      462,
				SeatTubeLengthMm: 457.2,
				WheelbaseMm:      1100, // long-dropout endpoint
			},
			publishedSize{
				Name:             "L",
				ReachMm:          385,
				StackMm:          671,
				HeadTubeAngleDeg: 69,
				SeatTubeAngleDeg: 73,
				HeadTubeLengthMm: 170,
				BbDropMm:         70,
				ChainstayMm:      462,
				SeatTubeLengthMm: 508,
				WheelbaseMm:      1127, // long-dropout endpoint
			},
			publishedSize{
				Name:             "XL",
				ReachMm:          409,
				StackMm:          690,
				HeadTubeAngleDeg: 69,
				SeatTubeAngleDeg: 73,
				HeadTubeLengthMm: 190,
				BbDropMm:         70,
				ChainstayMm:      462,
				SeatTubeLengthMm: 558.8,
				WheelbaseMm:      1158, // long-dropout endpoint
			},
		),
	}
}
