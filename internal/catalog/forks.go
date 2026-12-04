// Commercial rigid and suspension fork models, published axle-to-crown/rake
// variants, and rigid-for-suspension compatibility classes.

package catalog

import (
	"fmt"
	"strconv"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/parts"
)

// ForkVariant is one published axle-to-crown and rake configuration of a Fork.
type ForkVariant struct {
	StaticA2cMm float64
	RakeMm      float64
	// PublishedA2cMm is the maker's axle-to-crown length when StaticA2cMm is a
	// measured specimen's instead; 0 means StaticA2cMm is the published length.
	PublishedA2cMm float64
}

// ratedA2cMm is the length a frame's axle-to-crown limit applies to: the
// maker's, because a specimen that rests short doesn't make a longer fork fit.
func (v ForkVariant) ratedA2cMm() float64 {
	if v.PublishedA2cMm != 0 {
		return v.PublishedA2cMm
	}
	return v.StaticA2cMm
}

// Fork is a catalog fork model with its published A2C and rake variants.
type Fork struct {
	ID      string
	Name    string
	Travel  parts.ForkTravel
	Steerer parts.PhysicalSteerer
	// RigidClass groups rigid forks by effective length for compatibility;
	// suspension forks have RigidClassNone.
	RigidClass RigidClass
	Variants   []ForkVariant
	// FrameMaker is the frame maker that sells this fork for its own frames.
	// When set, only that maker's frames (Frame.Manufacturer) offer the fork,
	// whatever rigid class their listed forks unlock. Empty means any frame
	// whose class, steerer and limits allow it.
	FrameMaker string
	// SeatedSagPctOverride is the seated sag this fork entry is placed at, in
	// place of its travel class's sag; 0 means the class's sag. A rigid fork
	// must leave it 0. Each sag is a separate entry with its own ID.
	SeatedSagPctOverride float64
}

// EffectiveSeatedSagPct returns the seated sag the fork is placed at: its own
// when SeatedSagPctOverride is set, otherwise its travel class's (0 for a
// rigid fork).
func (f Fork) EffectiveSeatedSagPct() float64 {
	if f.SeatedSagPctOverride != 0 {
		return f.SeatedSagPctOverride
	}
	return f.Travel.SeatedSagPct()
}

// RigidClass is a hand-assigned length class of commercial rigid forks.
type RigidClass string

const (
	RigidClassNone RigidClass = ""
	RigidClass440  RigidClass = "440"
	RigidClass470  RigidClass = "470"
	RigidClass485  RigidClass = "485"
	RigidClass495  RigidClass = "495"
)

// standInRigidClasses returns the rigid classes a listed suspension fork of the
// given travel also unlocks. The stand-in is one way: a rigid fork never
// unlocks a suspension travel.
func standInRigidClasses(travel parts.ForkTravel) []RigidClass {
	switch travel {
	case parts.Travel100:
		return []RigidClass{RigidClass485}
	case parts.Travel110, parts.Travel120:
		return []RigidClass{RigidClass495}
	case parts.TravelRigid, parts.Travel130:
		return nil
	default:
		return nil
	}
}

// IsMultiVariant reports whether f has more than one published variant.
func (f Fork) IsMultiVariant() bool {
	return len(f.Variants) > 1
}

// VariantID returns the query identifier for variant v of f: bare f.ID on
// single-variant models, or "<f.ID>-<StaticA2cMm>x<RakeMm>" without trailing
// ".0" on multi-variant models.
func (f Fork) VariantID(v ForkVariant) string {
	if !f.IsMultiVariant() {
		return f.ID
	}
	return fmt.Sprintf("%s-%sx%s", f.ID, formatDim(v.StaticA2cMm), formatDim(v.RakeMm))
}

func formatDim(x float64) string {
	return strconv.FormatFloat(x, 'f', -1, 64)
}

// ForkOption is one concrete fork variant (model + A2C/rake) offered by a frame.
type ForkOption struct {
	Fork    Fork
	Variant ForkVariant
	// LowerCup is the typical cup this fork installs with on the offering
	// frame's head tube.
	LowerCup parts.LowerCupSetup
}

// ID returns the concrete query identifier for o.
func (o ForkOption) ID() string {
	return o.Fork.VariantID(o.Variant)
}

// PhysicalFork constructs the concrete parts.RigidFork or
// parts.SuspensionFork for o at sagPct using o's published StaticA2cMm.
func (o ForkOption) PhysicalFork(sagPct float64) (parts.PhysicalFork, error) {
	return o.PhysicalForkWithA2c(o.Variant.StaticA2cMm, sagPct)
}

// PhysicalForkWithA2c constructs the concrete parts.RigidFork or
// parts.SuspensionFork for o with staticA2cMm and sagPct (allowing /bike
// custom fork_a2c overrides while rejecting non-zero sag on rigid forks).
func (o ForkOption) PhysicalForkWithA2c(staticA2cMm, sagPct float64) (parts.PhysicalFork, error) {
	if o.Fork.Travel.IsSuspension() {
		return parts.NewSuspensionFork(staticA2cMm, o.Variant.RakeMm, o.Fork.Travel, o.Fork.Steerer, sagPct)
	}
	fork, err := parts.NewRigidFork(staticA2cMm, o.Variant.RakeMm, o.Fork.Steerer)
	if err != nil {
		return nil, err
	}
	if sagPct != 0 {
		return nil, bounds.NewInputError(bounds.InputForkSag, "rigid fork cannot sag (sag must be 0%%), got %v%%", sagPct)
	}
	return fork, nil
}

// RockShox's published axle-to-crown lengths for the SID Ultimate 3P D1 at 110
// and 100 mm travel (fork_rockshox_sid.md).
const (
	sidD1PublishedA2c110Mm = 521
	sidD1PublishedA2c100Mm = 511
)

// The 22 fork models and their variants: published, except Matt's SID as
// measured on his Fenrir and its derived 100 mm conversion.
var (
	sunliner440 = Fork{
		ID: "sunliner_440", Name: "Tumbleweed Chromoly Steel Unicrown 440mm", Steerer: parts.PhysicalSteererStraight118, RigidClass: RigidClass440,
		Variants: []ForkVariant{{StaticA2cMm: 440, RakeMm: 55}},
	} // catalog
	surlyEcr468 = Fork{
		ID: "surly_ecr_468", Name: "Surly ECR 4130 Chromoly 468mm", Steerer: parts.PhysicalSteererStraight118, RigidClass: RigidClass470,
		Variants: []ForkVariant{{StaticA2cMm: 468, RakeMm: 43}},
	} // catalog
	firestarterDeluxe483 = Fork{
		ID: "firestarter_deluxe_483", Name: "Salsa Firestarter / Cutthroat Carbon Deluxe 483mm", Steerer: parts.PhysicalSteererTapered, RigidClass: RigidClass485,
		FrameMaker: "Salsa",
		Variants:   []ForkVariant{{StaticA2cMm: 483, RakeMm: 51}},
	} // catalog
	surlyKrampus483 = Fork{
		ID: "surly_krampus_483", Name: "Surly Krampus 4130 Chromoly 483mm", Steerer: parts.PhysicalSteererStraight118, RigidClass: RigidClass485,
		FrameMaker: "Surly",
		Variants:   []ForkVariant{{StaticA2cMm: 483, RakeMm: 47}},
	} // catalog
	sklarSteel485 = Fork{
		ID: "sklar_steel_485", Name: "Sklar Chromoly Steel 485mm", Steerer: parts.PhysicalSteererStraight118, RigidClass: RigidClass485,
		FrameMaker: "Sklar",
		Variants:   []ForkVariant{{StaticA2cMm: 485, RakeMm: 52}},
	} // catalog
	enveMountainBoost = Fork{
		ID: "enve_mountain_boost", Name: "ENVE Mountain Carbon Boost", Steerer: parts.PhysicalSteererTapered, RigidClass: RigidClass495,
		Variants: []ForkVariant{{StaticA2cMm: 490, RakeMm: 44}, {StaticA2cMm: 492, RakeMm: 52}},
	} // published (S5)
	lithicCarbonMountain = Fork{
		ID: "lithic_carbon_mountain", Name: "Lithic Carbon Mountain", Steerer: parts.PhysicalSteererTapered, RigidClass: RigidClass495,
		Variants: []ForkVariant{{StaticA2cMm: 495, RakeMm: 44}, {StaticA2cMm: 498, RakeMm: 51.5}},
	} // published (S6)
	sid100 = Fork{
		ID: "sid_100", Name: "RockShox SID 100mm", Travel: parts.Travel100, Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{StaticA2cMm: 506, RakeMm: 44}, {StaticA2cMm: 506, RakeMm: 51}},
	} // catalog
	// Matt's measured SID D1 converted to 100 mm travel. RockShox publishes the
	// D1 10 mm shorter at 100 mm than at 110 mm (511 and 521 mm), so the static
	// length is the measured resting length less that difference: derived, not
	// measured. Placed at the 100 mm class's 15% seated sag.
	sidD1_100Fenrir = Fork{
		ID: "sid_d1_100_fenrir", Name: "RockShox SID D1 100mm, Matt's Fenrir fork converted from 110mm (derived)", Travel: parts.Travel100, Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{
			StaticA2cMm:    measurements.Fenrir2026_11_30().ForkStaticA2cMm - (sidD1PublishedA2c110Mm - sidD1PublishedA2c100Mm),
			RakeMm:         measurements.Fenrir2026_11_30().ForkRakeMm,
			PublishedA2cMm: sidD1PublishedA2c100Mm,
		}},
	} // derived (fork_rockshox_sid.md)
	// The same converted fork at 20% seated sag, 20 mm of the 100 mm travel.
	sidD1_100FenrirSag20 = Fork{
		ID: "sid_d1_100_fenrir_sag20", Name: "RockShox SID D1 100mm, Matt's Fenrir fork converted from 110mm (derived), seated at 20%", Travel: parts.Travel100, Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{
			StaticA2cMm:    measurements.Fenrir2026_11_30().ForkStaticA2cMm - (sidD1PublishedA2c110Mm - sidD1PublishedA2c100Mm),
			RakeMm:         measurements.Fenrir2026_11_30().ForkRakeMm,
			PublishedA2cMm: sidD1PublishedA2c100Mm,
		}},
		SeatedSagPctOverride: 20,
	} // derived (fork_rockshox_sid.md)
	sidD1_110 = Fork{
		ID: "sid_d1_110", Name: "RockShox SID D1 110mm", Travel: parts.Travel110, Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{StaticA2cMm: sidD1PublishedA2c110Mm, RakeMm: 44}},
	} // published (fork_rockshox_sid.md)
	// Matt's SID D1 110 as it rests on his Fenrir, 6.5 mm short of the
	// published length, from the 2026-11-30 workshop survey. It is placed at
	// the 110 mm class's 15% sag, against his measured 14.5%.
	sidD1_110Fenrir = Fork{
		ID: "sid_d1_110_fenrir", Name: "RockShox SID D1 110mm, as measured on Matt's Fenrir", Travel: parts.Travel110, Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{
			StaticA2cMm: measurements.Fenrir2026_11_30().ForkStaticA2cMm,
			RakeMm:      measurements.Fenrir2026_11_30().ForkRakeMm,
			// published SID D1 110 length, as on sidD1_110
			PublishedA2cMm: sidD1PublishedA2c110Mm,
		}},
	} // measured (fork_rockshox_sid.md)
	// The same measured SID held at Matt's measured 16 mm of seated sag (HM2),
	// which is 14.5% of the 110 mm travel, against the 15% sag of the entry
	// above. The sag is read from the session record so it is written once.
	sidD1_110FenrirSag16mm = Fork{
		ID: "sid_d1_110_fenrir_sag16mm", Name: "RockShox SID D1 110mm, as measured on Matt's Fenrir, seated at 16 mm", Travel: parts.Travel110, Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{
			StaticA2cMm: measurements.Fenrir2026_11_30().ForkStaticA2cMm,
			RakeMm:      measurements.Fenrir2026_11_30().ForkRakeMm,
			// published SID D1 110 length, as on sidD1_110
			PublishedA2cMm: sidD1PublishedA2c110Mm,
		}},
		SeatedSagPctOverride: measurements.Fenrir2026_11_30().ForkSeatedSagMm / parts.Travel110.Mm() * 100,
	} // measured (fork_rockshox_sid.md)
	// The same measured SID held at 20% seated sag, 22 mm of the 110 mm travel.
	sidD1_110FenrirSag20 = Fork{
		ID: "sid_d1_110_fenrir_sag20", Name: "RockShox SID D1 110mm, as measured on Matt's Fenrir, seated at 20%", Travel: parts.Travel110, Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{
			StaticA2cMm: measurements.Fenrir2026_11_30().ForkStaticA2cMm,
			RakeMm:      measurements.Fenrir2026_11_30().ForkRakeMm,
			// published SID D1 110 length, as on sidD1_110
			PublishedA2cMm: sidD1PublishedA2c110Mm,
		}},
		SeatedSagPctOverride: 20,
	} // measured (fork_rockshox_sid.md)
	fox34SL120 = Fork{
		ID: "fox34_sl_120", Name: "Fox 34 SL 120mm", Travel: parts.Travel120, Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{StaticA2cMm: 530.5, RakeMm: 44}},
	} // published (fork_fox_34_sl.md)
	sid120 = Fork{
		ID: "sid_120", Name: "RockShox SID 120mm", Travel: parts.Travel120, Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{StaticA2cMm: 530, RakeMm: 44}, {StaticA2cMm: 534, RakeMm: 44}},
	} // catalog
	pike120 = Fork{
		ID: "pike_120", Name: "RockShox Pike 120mm", Travel: parts.Travel120, Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{StaticA2cMm: 531, RakeMm: 44}},
	} // catalog
	fox34_120 = Fork{
		ID: "fox34_120", Name: "Fox Float 34 120mm", Travel: parts.Travel120, Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{StaticA2cMm: 534, RakeMm: 44}, {StaticA2cMm: 534, RakeMm: 51}},
	} // published (fork_fox_34.md)
	fox36SL120 = Fork{
		ID: "fox36_sl_120", Name: "Fox 36 SL 120mm", Travel: parts.Travel120, Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{StaticA2cMm: 536, RakeMm: 44}},
	} // published (fork_fox_36_sl.md)
	fox34SL130 = Fork{
		ID: "fox34_sl_130", Name: "Fox 34 SL 130mm", Travel: parts.Travel130, Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{StaticA2cMm: 540.5, RakeMm: 44}},
	} // published (fork_fox_34_sl.md)
	fox34_130 = Fork{
		ID: "fox34_130", Name: "Fox Float 34 130mm", Travel: parts.Travel130, Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{StaticA2cMm: 544, RakeMm: 44}, {StaticA2cMm: 544, RakeMm: 51}},
	} // published (fork_fox_34.md)
	fox36SL130 = Fork{
		ID: "fox36_sl_130", Name: "Fox 36 SL 130mm", Travel: parts.Travel130, Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{StaticA2cMm: 546, RakeMm: 44}},
	} // published (fork_fox_36_sl.md)
)

// Forks returns the 22 fork models in catalog order.
func Forks() []Fork {
	return []Fork{
		sunliner440, surlyEcr468, firestarterDeluxe483, surlyKrampus483,
		sklarSteel485, enveMountainBoost, lithicCarbonMountain,
		sid100, sidD1_100Fenrir, sidD1_100FenrirSag20, sidD1_110, sidD1_110Fenrir, sidD1_110FenrirSag16mm, sidD1_110FenrirSag20, fox34SL120, sid120, pike120, fox34_120, fox36SL120,
		fox34SL130, fox34_130, fox36SL130,
	}
}
