// Commercial rigid and suspension fork models, their axle-to-crown/rake
// variants, and rigid-for-suspension compatibility classes.

package catalog

import (
	"fmt"
	"strconv"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
)

// BasisForkID selects the chart's reference fork geometry in bike queries.
const BasisForkID = "basis"

// ForkVariant is one axle-to-crown and rake configuration of a Fork.
// StaticA2cMm is the fork's one static length, chosen at ingestion: geometry
// places the fork at it and frame limits judge the fork by it.
type ForkVariant struct {
	StaticA2cMm float64
	RakeMm      float64
}

// Fork is a catalog fork model with its A2C and rake variants.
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

// IsMultiVariant reports whether f has more than one variant.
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
// parts.SuspensionFork for o at sagPct using o's StaticA2cMm.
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
