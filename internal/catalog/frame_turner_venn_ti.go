// Published geometry chart, headset specification, and fork pairings for the Turner Venn Ti.

package catalog

import "github.com/matta/bikegeo/internal/parts"

// turnerVennTi returns the Turner Venn Ti.
//
// The frame is a titanium trail hardtail with a ZS56 semi-integrated headset.
// Its basis fork is a 130 mm fork published unweighted (541 mm, 0% sag) on the
// bare head tube. Turner prints the XL stack as 670 mm, an error: the XL head
// tube is 30 mm longer than L's. The catalog holds 690 mm by Matt's ruling
// (2026-12-01). Turner publishes no reach; each size's reach is derived from
// its published effective top tube, stack and seat tube angle.
//
// Source record: frame_turner_venn_ti.md.
// Legacy notes: legacy_frame_notes.md, section turner-venn-ti.
func turnerVennTi() Frame {
	family := frameFamily{
		// inferred from legacy HeadsetCupType ZS56; stack is legacy CupStackMm (illustrative)
		LowerBore:       parts.Bore56Pressed,
		DefaultLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupZS56, StackMm: 4},
	}
	return Frame{
		ID:           "turner-venn-ti",
		Manufacturer: "Turner",
		Model:        "Venn Ti",
		Year:         2024,
		DefaultSize:  "L",
		// hypothesis: legacy GeoHeadsetSpacerMm 0, the bare head tube
		BasisLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupBareHeadTube, StackMm: 0},
		// hypothesis: legacy fox34_130 @ 0% sag → 541 mm effective
		BasisFork: mustBasisFork(541, 44),
		// inferred from published digits (legacy); reach is derived, so its
		// rounding comes from the effective top tube, stack and whole-degree seat
		// angles
		ChartPrecision: ChartPrecision{
			ReachMm:            0,
			EffectiveTopTubeMm: 0.5,
			StackMm:            0.5,
			HeadTubeAngleDeg:   0.5,
			HeadTubeLengthMm:   0.5,
			BbDropMm:           0.5,
			ChainstayMm:        0.5,
			WheelbaseMm:        0.5,
			SeatTubeAngleDeg:   0.5,
			SeatTubeLengthMm:   0.5,
		},
		// catalog: compatible forks
		Forks: []Fork{mustFork("fox34_130"), mustFork("fox34_120")},
		// published: 140 mm maximum travel; rigid reference is the chart's basis length
		ForkLimits: ForkLimits{MaxTravelMm: 140, RigidReferenceA2cMm: 541},
		// published
		Sizes: family.sizes(
			publishedSize{
				Name:                        "S",
				ReachFromEffectiveTopTubeMm: 590, // published ETT; reach derived from it, the stack and the STA
				StackMm:                     628,
				HeadTubeAngleDeg:            67,
				SeatTubeAngleDeg:            74,
				HeadTubeLengthMm:            90,
				BbDropMm:                    65,
				ChainstayMm:                 445,
				SeatTubeLengthMm:            410,
				WheelbaseMm:                 1137,
				MaxPostInsertionMm:          270,
			},
			publishedSize{
				Name:                        "M",
				ReachFromEffectiveTopTubeMm: 620, // published ETT; reach derived from it, the stack and the STA
				StackMm:                     645,
				HeadTubeAngleDeg:            67,
				SeatTubeAngleDeg:            74,
				HeadTubeLengthMm:            110,
				BbDropMm:                    65,
				ChainstayMm:                 445,
				SeatTubeLengthMm:            450,
				WheelbaseMm:                 1170,
				MaxPostInsertionMm:          380,
			},
			publishedSize{
				Name:                        "L",
				ReachFromEffectiveTopTubeMm: 650, // published ETT; reach derived from it, the stack and the STA
				StackMm:                     662,
				HeadTubeAngleDeg:            67,
				SeatTubeAngleDeg:            73,
				HeadTubeLengthMm:            130,
				BbDropMm:                    62,
				ChainstayMm:                 445,
				SeatTubeLengthMm:            490,
				WheelbaseMm:                 1190,
			},
			publishedSize{
				Name:                        "XL",
				ReachFromEffectiveTopTubeMm: 680, // published ETT; reach derived from it, the stack and the STA
				StackMm:                     690, // Matt's ruled correction of the printed 670
				HeadTubeAngleDeg:            67,
				SeatTubeAngleDeg:            73,
				HeadTubeLengthMm:            160,
				BbDropMm:                    62,
				ChainstayMm:                 445,
				SeatTubeLengthMm:            530,
				WheelbaseMm:                 1224,
			},
		),
	}
}
