// Published geometry chart, headset specification, and fork pairings for the Fairlight Holt 2.0.

package catalog

import "github.com/matta/bikegeo/internal/parts"

// fairlightHolt2 returns the Fairlight Holt 2.0.
//
// The frame is a Reynolds 853 steel XC/downcountry hardtail. Its basis fork is a
// 120 mm fork at 20% sag (507 mm effective) with a 12 mm EC44 basis cup. The seat
// tube is bent; only the published effective STA is modeled.
//
// Source record: frame_fairlight_holt_2.md.
// Legacy notes: legacy_frame_notes.md, section fairlight-holt-2.
func fairlightHolt2() Frame {
	family := frameFamily{
		// inferred from legacy HeadsetCupType EC44; stack is legacy CupStackMm (illustrative)
		LowerBore:       parts.Bore44Pressed,
		DefaultLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12},
	}
	return Frame{
		ID:           "fairlight-holt-2",
		Manufacturer: "Fairlight",
		Model:        "Holt 2.0",
		Year:         2025,
		DefaultSize:  "L",
		// hypothesis: legacy GeoHeadsetSpacerMm 12
		BasisLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12},
		// hypothesis: legacy pike_120 @ 20% sag → 507 mm effective
		BasisFork: mustBasisFork(507, 44),
		// lengths inferred from published digits (legacy); head angle from S2's
		// 67.0° sagged and 65.9° static readings of the same row
		ChartPrecision: ChartPrecision{
			ReachMm:          0.5,
			StackMm:          0.5,
			HeadTubeAngleDeg: 0.05,
			HeadTubeLengthMm: 0.5,
			BbDropMm:         0.5,
			ChainstayMm:      0.5,
			WheelbaseMm:      0.5,
			SeatTubeAngleDeg: 0.05,
			SeatTubeLengthMm: 0.5,
		},
		// catalog: compatible forks
		Forks: []Fork{mustFork("pike_120"), mustFork("sid_d1_110_sag15"), mustFork("sid_d1_100_sag15")},
		// published: 100 to 120 mm travel; rigid reference is the chart's basis length
		ForkLimits: ForkLimits{MaxTravelMm: 120, RigidReferenceA2cMm: 507},
		// published
		Sizes: family.sizes(
			publishedSize{
				Name:               "S",
				ReachMm:            425,
				StackMm:            616,
				HeadTubeAngleDeg:   67,
				SeatTubeAngleDeg:   75.3,
				HeadTubeLengthMm:   100,
				BbDropMm:           63,
				ChainstayMm:        435,
				SeatTubeLengthMm:   385,
				WheelbaseMm:        1138,
				MaxPostInsertionMm: 225,
			},
			publishedSize{
				Name:               "M",
				ReachMm:            450,
				StackMm:            616,
				HeadTubeAngleDeg:   67,
				SeatTubeAngleDeg:   75.3,
				HeadTubeLengthMm:   100,
				BbDropMm:           63,
				ChainstayMm:        435,
				SeatTubeLengthMm:   425,
				WheelbaseMm:        1163,
				MaxPostInsertionMm: 241,
			},
			publishedSize{
				Name:               "L",
				ReachMm:            470,
				StackMm:            625,
				HeadTubeAngleDeg:   67,
				SeatTubeAngleDeg:   75.3,
				HeadTubeLengthMm:   110,
				BbDropMm:           63,
				ChainstayMm:        435,
				SeatTubeLengthMm:   465,
				WheelbaseMm:        1187,
				MaxPostInsertionMm: 281,
			},
			publishedSize{
				Name:               "XL",
				ReachMm:            495,
				StackMm:            643,
				HeadTubeAngleDeg:   67,
				SeatTubeAngleDeg:   75.2,
				HeadTubeLengthMm:   130,
				BbDropMm:           63,
				ChainstayMm:        435,
				SeatTubeLengthMm:   510,
				WheelbaseMm:        1220,
				MaxPostInsertionMm: 325,
			},
		),
	}
}
