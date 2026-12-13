// Published geometry chart, headset specification, and fork pairings for the Revel El Jefe.

package catalog

import "github.com/matta/bikegeo/internal/parts"

// revelElJefe returns the Revel El Jefe.
//
// The frame is a titanium trail hardtail with an IS52 integrated headset. Its
// basis fork is a 120 mm fork (530 mm static) at 20% sag, 506 mm effective, on
// the bare head tube. Sliding dropouts run 420–435 mm. The seat tube is bent;
// only the published effective STA is modeled.
//
// Source record: frame_revel_el_jefe.md.
// Legacy notes: legacy_frame_notes.md, section revel-el-jefe.
func revelElJefe() Frame {
	family := frameFamily{
		// inferred from legacy HeadsetCupType IS52; stack is legacy CupStackMm (illustrative)
		LowerBore:       parts.Bore52Integrated,
		DefaultLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupIS52, StackMm: 1},
	}
	return Frame{
		ID:             "revel-el-jefe",
		Manufacturer:   "Revel",
		Model:          "El Jefe",
		Year:           2024,
		DefaultSize:    "L",
		MaxChainstayMm: 435, // published: sliding dropouts 420–435 mm
		// hypothesis: legacy GeoHeadsetSpacerMm 0, the bare head tube
		BasisLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupBareHeadTube, StackMm: 0},
		// hypothesis: legacy sid_120 @ 20% sag → 506 mm effective
		BasisFork: mustBasisFork(506, 44),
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
		Forks: []Fork{mustFork("sid_d1_120_sag20"), mustFork("sid_d1_110_sag15"), mustFork("sid_d1_100_sag15"), mustFork("fox34_130")},
		// published: 130 mm maximum travel, rigid forks close to 510 mm
		ForkLimits: ForkLimits{MaxTravelMm: 130, RigidReferenceA2cMm: 510},
		// published
		Sizes: family.sizes(
			publishedSize{
				Name:               "S",
				ReachMm:            435,
				StackMm:            599,
				HeadTubeAngleDeg:   67.5,
				SeatTubeAngleDeg:   75,
				HeadTubeLengthMm:   86,
				BbDropMm:           68,
				ChainstayMm:        425,
				SeatTubeLengthMm:   374,
				WheelbaseMm:        1121,
				MaxPostInsertionMm: 180,
			},
			publishedSize{
				Name:               "M",
				ReachMm:            455,
				StackMm:            607,
				HeadTubeAngleDeg:   67.5,
				SeatTubeAngleDeg:   75,
				HeadTubeLengthMm:   96,
				BbDropMm:           68,
				ChainstayMm:        425,
				SeatTubeLengthMm:   420,
				WheelbaseMm:        1146,
				MaxPostInsertionMm: 220,
			},
			publishedSize{
				Name:               "L",
				ReachMm:            474,
				StackMm:            615,
				HeadTubeAngleDeg:   67.5,
				SeatTubeAngleDeg:   75,
				HeadTubeLengthMm:   106,
				BbDropMm:           68,
				ChainstayMm:        425,
				SeatTubeLengthMm:   455,
				WheelbaseMm:        1167,
				MaxPostInsertionMm: 245,
			},
			publishedSize{
				Name:               "XL",
				ReachMm:            499,
				StackMm:            627,
				HeadTubeAngleDeg:   67.5,
				SeatTubeAngleDeg:   75,
				HeadTubeLengthMm:   116,
				BbDropMm:           68,
				ChainstayMm:        425,
				SeatTubeLengthMm:   460,
				WheelbaseMm:        1199,
				MaxPostInsertionMm: 275,
			},
		),
	}
}
