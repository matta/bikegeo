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

// ForkVariant is one axle-to-crown and rake configuration of a Fork.
// StaticA2cMm is the fork's one static length, chosen at ingestion: geometry
// places the fork at it and frame limits judge the fork by it.
type ForkVariant struct {
	StaticA2cMm float64
	RakeMm      float64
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

// The 20 fork models and their variants: published, except the SID D1
// entries, which derive from Matt's measured fork (sidD1).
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
	sidD1_100Sag15 = sidD1(parts.Travel100, 15)
	sidD1_100Sag20 = sidD1(parts.Travel100, 20)
	sidD1_110Sag15 = sidD1(parts.Travel110, 15)
	sidD1_110Sag20 = sidD1(parts.Travel110, 20)
	sidD1_120Sag20 = sidD1(parts.Travel120, 20)

	fox34SL120 = Fork{
		ID: "fox34_sl_120", Name: "Fox 34 SL 120mm", Travel: parts.Travel120, Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{StaticA2cMm: 530.5, RakeMm: 44}},
	} // published (fork_fox_34_sl.md)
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

// Forks returns the 20 fork models in catalog order.
func Forks() []Fork {
	return []Fork{
		sunliner440, surlyEcr468, firestarterDeluxe483, surlyKrampus483,
		sklarSteel485, enveMountainBoost, lithicCarbonMountain,
		sid100, sidD1_100Sag15, sidD1_100Sag20, sidD1_110Sag15, sidD1_110Sag20, sidD1_120Sag20, fox34SL120, pike120, fox34_120, fox36SL120,
		fox34SL130, fox34_130, fox36SL130,
	}
}

// sidD1A2cPerTravelStepMm is how much longer RockShox publishes the 29-inch
// SID Ultimate 3P D1 per 10 mm travel step: 511, 521 and 531 mm at 100, 110
// and 120 mm (fork_rockshox_sid.md).
const sidD1A2cPerTravelStepMm = 10

// sidD1 returns the SID D1 entry at travel and seated sag. Every D1 entry
// derives from Matt's own SID Ultimate 3P D1 110 mm as it rests on his Fenrir
// (2026-11-30 workshop survey): that resting length is how a D1 rests (Matt's
// ruling, 2026-12-04), and other travels move it by RockShox's published step.
// The offset is RockShox's 44 mm, as the session records it.
func sidD1(travel parts.ForkTravel, sagPct float64) Fork {
	session := measurements.Fenrir2026_11_30()
	steps := (travel.Mm() - parts.Travel110.Mm()) / 10
	return Fork{
		ID:      fmt.Sprintf("sid_d1_%d_sag%d", int(travel.Mm()), int(sagPct)),
		Name:    fmt.Sprintf("RockShox SID D1 %dmm, %d%% sag (from Matt's fork)", int(travel.Mm()), int(sagPct)),
		Travel:  travel,
		Steerer: parts.PhysicalSteererTapered,
		Variants: []ForkVariant{{
			StaticA2cMm: session.ForkStaticA2cMm + steps*sidD1A2cPerTravelStepMm,
			RakeMm:      session.ForkRakeMm,
		}},
		SeatedSagPctOverride: sagPct,
	} // derived from measured (fork_rockshox_sid.md)
}
