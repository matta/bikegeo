// Published geometry chart, headset specification, and fork pairings for the Otso Fenrir Stainless.

package catalog

import "github.com/matta/bikegeo/internal/parts"

// otsoFenrirStainlessMiddle returns the Otso Fenrir Stainless.
//
// The frame is a stainless bikepacking frame. S1's geometry chart is transcribed
// at the nominal middle Tuning Chip position (68° HTA, 75° STA, 70 mm BB drop,
// 440 mm chainstay), with unpublished exact wheelbases and all five
// published seatpost insertion depths. Chart consistency passes on the
// bare head tube with S1's printed 495 mm A2C / 51 mm offset basis fork;
// physical forks install in the typical 12 mm EC44 cup.
//
// Source record: frame_otso_fenrir_stainless.md.
// Legacy notes: legacy_frame_notes.md, section otso-fenrir-stainless.
func otsoFenrirStainlessMiddle() Frame {
	return fenrirStainlessChart("otso-fenrir-stainless", "Fenrir Stainless",
		publishedSize{
			Name:               "XS",
			ReachMm:            387,
			StackMm:            595,
			HeadTubeAngleDeg:   68,
			SeatTubeAngleDeg:   75,
			HeadTubeLengthMm:   90,
			BbDropMm:           70,  // derived: midpoint of published 68–72 mm range
			ChainstayMm:        440, // derived: midpoint of published 430–450 mm range
			SeatTubeLengthMm:   360,
			MaxPostInsertionMm: 170, // published (S1, S3)
		},
		publishedSize{
			Name:               "S",
			ReachMm:            403,
			StackMm:            605,
			HeadTubeAngleDeg:   68,
			SeatTubeAngleDeg:   75,
			HeadTubeLengthMm:   100,
			BbDropMm:           70,
			ChainstayMm:        440,
			SeatTubeLengthMm:   400,
			MaxPostInsertionMm: 210, // published (S1, S3)
		},
		publishedSize{
			Name:               "M",
			ReachMm:            416,
			StackMm:            623,
			HeadTubeAngleDeg:   68,
			SeatTubeAngleDeg:   75,
			HeadTubeLengthMm:   120,
			BbDropMm:           70,
			ChainstayMm:        440,
			SeatTubeLengthMm:   450,
			MaxPostInsertionMm: 260, // published (S1, S3)
		},
		publishedSize{
			Name:               "L",
			ReachMm:            428,
			StackMm:            642,
			HeadTubeAngleDeg:   68,
			SeatTubeAngleDeg:   75,
			HeadTubeLengthMm:   140,
			BbDropMm:           70,
			ChainstayMm:        440,
			SeatTubeLengthMm:   490,
			MaxPostInsertionMm: 290, // published (S1, S3)
		},
		publishedSize{
			Name:               "XL",
			ReachMm:            441,
			StackMm:            660,
			HeadTubeAngleDeg:   68,
			SeatTubeAngleDeg:   75,
			HeadTubeLengthMm:   160,
			BbDropMm:           70,
			ChainstayMm:        440,
			SeatTubeLengthMm:   530,
			MaxPostInsertionMm: 330, // published (S1, S3)
		},
	)
}

// The rear chart uses Otso's 450 mm chainstay and 72 mm BB drop endpoints.
// Reach, stack, and both angles are derived for each size in the source record.
// Tube lengths and maximum insertion depths are Otso's published dimensions.
func otsoFenrirStainlessRear() Frame {
	return fenrirStainlessChart("otso-fenrir-stainless-rear", "Fenrir Stainless (rear chip)",
		publishedSize{
			Name:    "XS",
			ReachMm: 385.179, StackMm: 596.181,
			HeadTubeAngleDeg: 67.8248, SeatTubeAngleDeg: 74.8248,
			BbDropMm: 72, ChainstayMm: 450,
			HeadTubeLengthMm: 90, SeatTubeLengthMm: 360, MaxPostInsertionMm: 170,
		},
		publishedSize{
			Name:    "S",
			ReachMm: 401.203, StackMm: 606.193,
			HeadTubeAngleDeg: 67.8300, SeatTubeAngleDeg: 74.8300,
			BbDropMm: 72, ChainstayMm: 450,
			HeadTubeLengthMm: 100, SeatTubeLengthMm: 400, MaxPostInsertionMm: 210,
		},
		publishedSize{
			Name:    "M",
			ReachMm: 414.204, StackMm: 624.196,
			HeadTubeAngleDeg: 67.8350, SeatTubeAngleDeg: 74.8350,
			BbDropMm: 72, ChainstayMm: 450,
			HeadTubeLengthMm: 120, SeatTubeLengthMm: 450, MaxPostInsertionMm: 260,
		},
		publishedSize{
			Name:    "L",
			ReachMm: 426.200, StackMm: 643.196,
			HeadTubeAngleDeg: 67.8395, SeatTubeAngleDeg: 74.8395,
			BbDropMm: 72, ChainstayMm: 450,
			HeadTubeLengthMm: 140, SeatTubeLengthMm: 490, MaxPostInsertionMm: 290,
		},
		publishedSize{
			Name:    "XL",
			ReachMm: 439.201, StackMm: 661.199,
			HeadTubeAngleDeg: 67.8439, SeatTubeAngleDeg: 74.8439,
			BbDropMm: 72, ChainstayMm: 450,
			HeadTubeLengthMm: 160, SeatTubeLengthMm: 530, MaxPostInsertionMm: 330,
		},
	)
}

// Both charts describe the same frame, headset and fork options. Their precision
// comes from the original printed chart, including the rounded drop endpoints.
func fenrirStainlessChart(id, model string, sizes ...publishedSize) Frame {
	family := frameFamily{
		// published standard S1 (ZS44/28.6 upper, EC44/40.0 lower); stack is Cane Creek 40 typical EC44 (illustrative)
		LowerBore:       parts.Bore44Pressed,
		DefaultLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12},
	}
	return Frame{
		ID:           id,
		Manufacturer: "Otso",
		Model:        model,
		Year:         2024, // catalog (chart dates to 2022, S2/S4)
		DefaultSize:  "L",
		// hypothesis: bare head tube (S1 omits lower cup stack)
		BasisLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupBareHeadTube, StackMm: 0},
		// hypothesis: S1 chart printed rigid fork 495 mm A2C / 51 mm offset
		BasisFork: mustBasisFork(495, 51),
		// derived from published S1 digits (68° integer HTA, whole-mm lengths)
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
		Forks: []Fork{mustFork("lithic_carbon_mountain"), mustFork("enve_mountain_boost"), mustFork("sid_d1_100_sag15"), mustFork("sid_d1_110_sag15"), mustFork("fox34_120")},
		// published: sold with 100 and 120 mm forks; rigid reference is the 498 mm Lithic position
		ForkLimits: ForkLimits{MaxTravelMm: 120, RigidReferenceA2cMm: 498},
		Sizes:      family.sizes(sizes...),
	}
}
