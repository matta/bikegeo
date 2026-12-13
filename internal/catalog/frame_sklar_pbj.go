// Published geometry chart, headset specification, and fork pairings for the Sklar PBJ.

package catalog

import "github.com/matta/bikegeo/internal/parts"

// sklarPbj returns the Sklar PBJ.
//
// The frame is a chromoly rigid mountain touring frame designed around the 485
// mm Sklar steel fork (52 mm offset), whose straight 1-1/8" steerer runs in an
// EC44/30 reducer cup; the basis cup is 12 mm EC44. Sliding dropouts run
// 432–452 mm. Sklar prints the M wheelbase as 1165 mm, a digit transposition;
// the catalog holds 1156 mm by Matt's ruling (2026-12-01).
// Size L needs a documented axle-height allowance.
//
// Source record: frame_sklar_pbj.md.
// Legacy notes: legacy_frame_notes.md, section sklar-pbj.
func sklarPbj() Frame {
	family := frameFamily{
		// inferred from legacy HeadsetCupType EC44; stack is legacy CupStackMm (illustrative)
		LowerBore:       parts.Bore44Pressed,
		DefaultLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12},
	}
	return Frame{
		ID:             "sklar-pbj",
		Manufacturer:   "Sklar",
		Model:          "PBJ",
		Year:           2025,
		DefaultSize:    "M",
		MaxChainstayMm: 452, // published: sliding dropouts 432–452 mm
		// hypothesis: legacy GeoHeadsetSpacerMm 12
		BasisLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12},
		// hypothesis: legacy sklar_steel_485 (rigid) → 485 mm effective
		BasisFork: mustBasisFork(485, 52),
		// inferred from published digits (legacy)
		ChartPrecision: ChartPrecision{
			ReachMm:          0.5,
			StackMm:          0.5,
			HeadTubeAngleDeg: 0.25,
			HeadTubeLengthMm: 0.5,
			BbDropMm:         0.5,
			ChainstayMm:      0.5,
			WheelbaseMm:      0.5,
			SeatTubeAngleDeg: 0.25,
			SeatTubeLengthMm: 0.5,
		},
		// catalog: compatible forks
		Forks: []Fork{mustFork("sklar_steel_485"), mustFork("sid_d1_100_sag15"), mustFork("sid_d1_110_sag15")},
		// travel: Matt's ruling; Sklar's 485 mm sold fork
		ForkLimits: ForkLimits{MaxTravelMm: 120, RigidReferenceA2cMm: 485},
		// travel: Matt's ruling (2026-12-04); Sklar's 120 mm stays in ForkLimits
		RuledMaxTravelMm: 110,
		// published
		Sizes: family.sizes(
			publishedSize{
				Name:               "XS",
				ReachMm:            411,
				StackMm:            574,
				HeadTubeAngleDeg:   68,
				SeatTubeAngleDeg:   74.5,
				HeadTubeLengthMm:   70,
				BbDropMm:           68,
				ChainstayMm:        432,
				SeatTubeLengthMm:   360,
				WheelbaseMm:        1098,
				MaxPostInsertionMm: 172,
			},
			publishedSize{
				Name:               "S",
				ReachMm:            433,
				StackMm:            588,
				HeadTubeAngleDeg:   68.5,
				SeatTubeAngleDeg:   74,
				HeadTubeLengthMm:   85,
				BbDropMm:           68,
				ChainstayMm:        432,
				SeatTubeLengthMm:   410,
				WheelbaseMm:        1124,
				MaxPostInsertionMm: 223,
			},
			publishedSize{
				Name:               "M",
				ReachMm:            461,
				StackMm:            615,
				HeadTubeAngleDeg:   69,
				SeatTubeAngleDeg:   74,
				HeadTubeLengthMm:   110,
				BbDropMm:           68,
				ChainstayMm:        432,
				SeatTubeLengthMm:   440,
				WheelbaseMm:        1156, // Matt's ruled correction of the printed 1165
				MaxPostInsertionMm: 251,
			},
			publishedSize{
				Name:               "L",
				ReachMm:            475,
				StackMm:            641,
				HeadTubeAngleDeg:   69,
				SeatTubeAngleDeg:   74,
				HeadTubeLengthMm:   140,
				BbDropMm:           68,
				ChainstayMm:        432,
				SeatTubeLengthMm:   505,
				WheelbaseMm:        1182,
				MaxPostInsertionMm: 316,
				Allowance: ChartAllowance{
					AxleHeightMm: 0.4,
					Reason:       "Size L's published Stack (641 mm) implies a 481.7 mm fork A2C with the 12 mm EC44 basis cup, 3.3 mm short of the 485 mm rigid fork; every other size is consistent within rounding.",
				},
			},
			publishedSize{
				Name:               "XL",
				ReachMm:            508,
				StackMm:            670,
				HeadTubeAngleDeg:   69,
				SeatTubeAngleDeg:   74,
				HeadTubeLengthMm:   170,
				BbDropMm:           68,
				ChainstayMm:        432,
				SeatTubeLengthMm:   530,
				WheelbaseMm:        1222,
				MaxPostInsertionMm: 340,
			},
		),
	}
}
