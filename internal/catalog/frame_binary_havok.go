// Published geometry chart, headset specification, and fork pairings for the Binary Havok.

package catalog

import "github.com/matta/bikegeo/internal/parts"

// binaryHavok returns the Binary Havok.
//
// The frame is a titanium 29+ drop-bar adventure frame. Its basis fork is a 485
// mm rigid fork with a 10 mm EC44 basis cup. Rocker sliding dropouts run 445–460
// mm; the chart is drawn at the forward 445 mm position.
//
// Source record: frame_binary_havok.md.
// Legacy notes: legacy_frame_notes.md, section binary-havok.
func binaryHavok() Frame {
	family := frameFamily{
		// inferred from legacy HeadsetCupType EC44; stack is legacy CupStackMm (illustrative)
		LowerBore:       parts.Bore44Pressed,
		DefaultLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12},
	}
	return Frame{
		ID:             "binary-havok",
		Manufacturer:   "Binary",
		Model:          "Havok",
		Year:           2026,
		DefaultSize:    "L",
		MaxChainstayMm: 460, // published: sliding dropouts 445–460 mm
		// hypothesis: legacy GeoHeadsetSpacerMm 10
		BasisLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 10},
		// hypothesis: legacy rigid_485 (rigid) → 485 mm effective
		BasisFork: mustBasisFork(485, 45),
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
		Forks: []Fork{mustFork("sid_d1_100_sag15")},
		// published: 485 mm design; the 495 class stays open up to ForkLimits
		RigidClasses: []RigidClass{RigidClass495},
		// published 100 mm suspension correction and 485 mm rigid design length (S1)
		ForkLimits: ForkLimits{MaxTravelMm: 100, RigidReferenceA2cMm: 485},
		// published
		Sizes: family.sizes(
			publishedSize{
				Name:             "S",
				ReachMm:          367,
				StackMm:          621,
				HeadTubeAngleDeg: 68.5,
				SeatTubeAngleDeg: 74,
				HeadTubeLengthMm: 115,
				BbDropMm:         70,
				ChainstayMm:      445,
				SeatTubeLengthMm: 460,
				WheelbaseMm:      1072,
			},
			publishedSize{
				Name:             "M",
				ReachMm:          386,
				StackMm:          627,
				HeadTubeAngleDeg: 68.5,
				SeatTubeAngleDeg: 74,
				HeadTubeLengthMm: 120,
				BbDropMm:         70,
				ChainstayMm:      445,
				SeatTubeLengthMm: 480,
				WheelbaseMm:      1092,
			},
			publishedSize{
				Name:             "ML",
				ReachMm:          389,
				StackMm:          642,
				HeadTubeAngleDeg: 69,
				SeatTubeAngleDeg: 74,
				HeadTubeLengthMm: 135,
				BbDropMm:         70,
				ChainstayMm:      445,
				SeatTubeLengthMm: 500,
				WheelbaseMm:      1096,
			},
			publishedSize{
				Name:             "L",
				ReachMm:          398,
				StackMm:          656,
				HeadTubeAngleDeg: 69,
				SeatTubeAngleDeg: 74,
				HeadTubeLengthMm: 150,
				BbDropMm:         70,
				ChainstayMm:      445,
				SeatTubeLengthMm: 525,
				WheelbaseMm:      1111,
			},
			publishedSize{
				Name:             "XL",
				ReachMm:          408,
				StackMm:          670,
				HeadTubeAngleDeg: 69,
				SeatTubeAngleDeg: 74,
				HeadTubeLengthMm: 165,
				BbDropMm:         70,
				ChainstayMm:      445,
				SeatTubeLengthMm: 555,
				WheelbaseMm:      1126,
			},
		),
	}
}
