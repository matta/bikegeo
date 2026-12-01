// Published geometry chart, headset specification, and fork pairings for the Sour Pasta Party.

package catalog

import "github.com/matta/bikegeo/internal/parts"

// sourPastaParty returns the Sour Pasta Party.
//
// The frame is a CrMo steel trail hardtail. Sour's chart is drawn for a 520 mm,
// 51 mm offset fork ("based on a 120 mm suspension fork"); the basis cup is a
// 12 mm EC44. Its printed stacks and wheelbases disagree by about 5 mm along
// the steering axis, so every size carries an axle-height allowance, by Matt's
// ruling (2026-12-01).
//
// Source record: frame_sour_pasta_party.md.
// Legacy notes: legacy_frame_notes.md, section sour-pasta-party.
func sourPastaParty() Frame {
	family := frameFamily{
		// inferred from legacy HeadsetCupType EC44; stack is legacy CupStackMm (illustrative)
		LowerBore:       parts.Bore44Pressed,
		DefaultLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12},
	}
	return Frame{
		ID:           "sour-pasta-party",
		Manufacturer: "Sour",
		Model:        "Pasta Party",
		Year:         2024,
		DefaultSize:  "L",
		// hypothesis: legacy GeoHeadsetSpacerMm 12
		BasisLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12},
		// published: "Fork Length 520" and "Fork Offset 51", "based on a 120 mm
		// suspension fork" (frame_sour_pasta_party.md, S1)
		BasisFork: mustBasisFork(520, 51),
		// inferred from published digits (legacy)
		ChartPrecision: ChartPrecision{
			ReachMm:          0.5,
			StackMm:          0.5,
			HeadTubeAngleDeg: 0.05,
			HeadTubeLengthMm: 0.5,
			BbDropMm:         0.5,
			ChainstayMm:      0.5,
			WheelbaseMm:      0.5,
		},
		// catalog: compatible forks
		Forks: []Fork{fox34_120, sid100},
		// published (frame_sour_pasta_party.md, S1)
		Sizes: family.sizes(
			publishedSize{
				Name:               "S",
				ReachMm:            415,
				StackMm:            607,
				HeadTubeAngleDeg:   66.6,
				SeatTubeAngleDeg:   74,
				HeadTubeLengthMm:   85,
				BbDropMm:           65,
				ChainstayMm:        435,
				SeatTubeLengthMm:   395,
				WheelbaseMm:        1139,
				MaxPostInsertionMm: 185,
				Allowance: ChartAllowance{
					AxleHeightMm: 2.3,
					Reason:       "Sour's chart contradicts itself: its printed stacks imply a fork-plus-cup length about 4–6 mm shorter than the stated 520 mm, 51 mm fork on a 12 mm EC44 cup, while its printed wheelbases agree with that fork, so no single basis passes both checks. By Matt's ruling (2026-12-01) the stated fork stays and this allowance carries the difference (frame_sour_pasta_party.md, Discrepancy 4).",
				},
			},
			publishedSize{
				Name:               "M",
				ReachMm:            437,
				StackMm:            615,
				HeadTubeAngleDeg:   66.6,
				SeatTubeAngleDeg:   74,
				HeadTubeLengthMm:   95,
				BbDropMm:           65,
				ChainstayMm:        435,
				SeatTubeLengthMm:   435,
				WheelbaseMm:        1164,
				MaxPostInsertionMm: 215,
				Allowance: ChartAllowance{
					AxleHeightMm: 3.5,
					Reason:       "Sour's chart contradicts itself: its printed stacks imply a fork-plus-cup length about 4–6 mm shorter than the stated 520 mm, 51 mm fork on a 12 mm EC44 cup, while its printed wheelbases agree with that fork, so no single basis passes both checks. By Matt's ruling (2026-12-01) the stated fork stays and this allowance carries the difference (frame_sour_pasta_party.md, Discrepancy 4).",
				},
			},
			publishedSize{
				Name:               "L",
				ReachMm:            467,
				StackMm:            619,
				HeadTubeAngleDeg:   66.6,
				SeatTubeAngleDeg:   74,
				HeadTubeLengthMm:   100,
				BbDropMm:           65,
				ChainstayMm:        435,
				SeatTubeLengthMm:   485,
				WheelbaseMm:        1197,
				MaxPostInsertionMm: 265,
				Allowance: ChartAllowance{
					AxleHeightMm: 4.1,
					Reason:       "Sour's chart contradicts itself: its printed stacks imply a fork-plus-cup length about 4–6 mm shorter than the stated 520 mm, 51 mm fork on a 12 mm EC44 cup, while its printed wheelbases agree with that fork, so no single basis passes both checks. By Matt's ruling (2026-12-01) the stated fork stays and this allowance carries the difference (frame_sour_pasta_party.md, Discrepancy 4).",
				},
			},
			publishedSize{
				Name:               "XL",
				ReachMm:            491,
				StackMm:            630,
				HeadTubeAngleDeg:   66.6,
				SeatTubeAngleDeg:   74,
				HeadTubeLengthMm:   110,
				BbDropMm:           65,
				ChainstayMm:        435,
				SeatTubeLengthMm:   535,
				WheelbaseMm:        1225,
				MaxPostInsertionMm: 315,
				Allowance: ChartAllowance{
					AxleHeightMm: 2.3,
					Reason:       "Sour's chart contradicts itself: its printed stacks imply a fork-plus-cup length about 4–6 mm shorter than the stated 520 mm, 51 mm fork on a 12 mm EC44 cup, while its printed wheelbases agree with that fork, so no single basis passes both checks. By Matt's ruling (2026-12-01) the stated fork stays and this allowance carries the difference (frame_sour_pasta_party.md, Discrepancy 4).",
				},
			},
		),
	}
}
