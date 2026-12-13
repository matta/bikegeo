// Published geometry chart, headset specification, and fork pairings for the Seven Custom Rev 2.

package catalog

import "github.com/matta/bikegeo/internal/parts"

// sevenCustomRev2 returns Revision 2 of the Seven Custom.
//
// The frame is Revision 2 of the rider's custom Seven titanium 29er
// (design-drawing preview 2026-11-18). Compared to Revision 1 (2026-11-11),
// it lengthens the effective top tube by 21 mm (618 → 639 mm, paired with a
// 50 mm stem and 5 mm spacer in place of 70 mm / 0 mm) and the C-C seat tube
// by 35 mm (425 → 460 mm). Its basis fork is the ENVE Mountain Boost at
// 492 mm / 52 mm rake with an 11 mm EC44 basis cup. Stack is carried from
// Revision 1's identical front-end geometry (read off its drawing); reach is
// derived from the printed effective top tube, that stack, and the seat angle;
// wheelbase is unpublished.
// Seven publishes C-C seat tubes, converted with Seven's approximate
// sevenSeatTubeTopOffsetMm.
//
// Source record: frame_seven_custom_rev2.md.
func sevenCustomRev2() Frame {
	family := frameFamily{
		// published: S1 44mm head tube with tapered steerer; EC44 lower cup stack is illustrative
		LowerBore:       parts.Bore44Pressed,
		DefaultLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12},
	}
	return Frame{
		ID:           "seven-custom-rev2",
		Manufacturer: "Seven",
		Model:        "Custom Rev 2",
		Year:         2026,
		DefaultSize:  "Custom",
		// hypothesis: EC44 11 mm lower cup, carried from Revision 1 (identical front end)
		BasisLowerCup: parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 11},
		// hypothesis: S1 specifies ENVE Mountain Fork Boost (5.2 cm rake; 492 mm A2C per forks_rigid.md)
		BasisFork: mustBasisFork(492, 52),
		// derived from published S1 digits; reach is derived from ETT, stack, and STA; wheelbase is unpublished
		ChartPrecision: ChartPrecision{
			ReachMm:            0,
			EffectiveTopTubeMm: 0.5,
			StackMm:            0.5,
			HeadTubeAngleDeg:   0.05,
			HeadTubeLengthMm:   0.5,
			BbDropMm:           0.5,
			ChainstayMm:        0.5,
			WheelbaseMm:        0,
			SeatTubeAngleDeg:   0.05,
			SeatTubeLengthMm:   0.5,
		},
		// catalog: compatible forks
		Forks: []Fork{mustFork("enve_mountain_boost"), mustFork("sid_d1_100_sag15")},
		// travel: Matt's ruling; rigid reference is the ordered ENVE fork
		ForkLimits: ForkLimits{MaxTravelMm: 100, RigidReferenceA2cMm: 492},
		Sizes: family.sizes(
			publishedSize{
				Name:                        "Custom",
				ReachFromEffectiveTopTubeMm: 639,                            // published (S1); reach derived from ETT, stack, and STA
				StackMm:                     631,                            // derived: carried from Revision 1 (identical HTA, HTL, BB drop, and fork)
				HeadTubeAngleDeg:            70,                             // published (S1: 70.0 deg)
				SeatTubeAngleDeg:            73,                             // published (S1: 73.0 deg)
				HeadTubeLengthMm:            103,                            // published (S1: 10.3 cm)
				BbDropMm:                    79,                             // published (S1: 7.9 cm)
				ChainstayMm:                 463,                            // published (S1: 46.3 cm)
				SeatTubeLengthMm:            460 + sevenSeatTubeTopOffsetMm, // published C-C (S1: 46.0 cm) + approximate C-T offset (S2)
			},
		),
	}
}
