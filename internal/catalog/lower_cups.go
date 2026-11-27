// Typical Cane Creek 40-Series lower headset cup stacks and steerer-to-bore cup
// selection rules.

package catalog

import "github.com/matta/bikegeo/internal/parts"

// TypicalLowerCup returns the typical lower headset cup for a physical cup
// standard: the Cane Creek 40-Series stack, which the /30 and /40 conversion
// rings share (lower_cups.md). The bare head tube is a chart-basis hypothesis,
// not a physical cup, so it has no typical cup.
func TypicalLowerCup(std parts.LowerCupStandard) (parts.LowerCupSetup, bool) {
	switch std {
	case parts.LowerCupEC34:
		return parts.LowerCupSetup{Standard: parts.LowerCupEC34, StackMm: 12}, true
	case parts.LowerCupEC44:
		return parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12}, true
	case parts.LowerCupZS44:
		return parts.LowerCupSetup{Standard: parts.LowerCupZS44, StackMm: 4}, true
	case parts.LowerCupZS56:
		return parts.LowerCupSetup{Standard: parts.LowerCupZS56, StackMm: 4}, true
	case parts.LowerCupIS42:
		return parts.LowerCupSetup{Standard: parts.LowerCupIS42, StackMm: 1}, true
	case parts.LowerCupIS52:
		return parts.LowerCupSetup{Standard: parts.LowerCupIS52, StackMm: 1}, true
	case parts.LowerCupBareHeadTube:
		return parts.LowerCupSetup{}, false
	default:
		return parts.LowerCupSetup{}, false
	}
}

// LowerCupFor resolves the typical lower cup a physical fork with the given
// steerer installs on a head tube with the given lower bore. defaultStd is the
// frame's default cup standard: on a 44 mm bore a straight steerer keeps a
// ZS44 default and otherwise takes EC44, while a tapered steerer always takes
// EC44. It reports false when the steerer does not fit the bore or is not a
// recognized physical steerer.
func LowerCupFor(bore parts.LowerBore, defaultStd parts.LowerCupStandard, steerer parts.PhysicalSteerer) (parts.LowerCupSetup, bool) {
	if !steerer.Valid() {
		return parts.LowerCupSetup{}, false
	}
	switch bore {
	case parts.Bore34Pressed:
		if steerer == parts.PhysicalSteererStraight118 {
			return TypicalLowerCup(parts.LowerCupEC34)
		}
		return parts.LowerCupSetup{}, false
	case parts.Bore42Integrated:
		if steerer == parts.PhysicalSteererStraight118 {
			return TypicalLowerCup(parts.LowerCupIS42)
		}
		return parts.LowerCupSetup{}, false
	case parts.Bore44Pressed:
		if steerer == parts.PhysicalSteererStraight118 && defaultStd == parts.LowerCupZS44 {
			return TypicalLowerCup(parts.LowerCupZS44)
		}
		return TypicalLowerCup(parts.LowerCupEC44)
	case parts.Bore56Pressed:
		return TypicalLowerCup(parts.LowerCupZS56)
	case parts.Bore52Integrated:
		return TypicalLowerCup(parts.LowerCupIS52)
	default:
		return parts.LowerCupSetup{}, false
	}
}
