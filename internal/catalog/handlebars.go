// Default rider handlebar model and its measured side-view clamp-to-grip vector.

package catalog

import (
	"fmt"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// Handlebar is the rider's handlebar model and its validated parts.Handlebar
// geometry.
type Handlebar struct {
	ID   string
	Name string
	Part parts.Handlebar
}

const (
	// Measured static side-view vector from bar clamp center to the hand-grip
	// reference point (80 mm inward from the cut bar end) on Matt's Otso Fenrir
	// (docs/fit-audit/fenrir-measurements.md, Phase 3).
	persuaderStaticGripOffsetXMm = -57.7
	persuaderStaticGripOffsetYMm = 36.0

	// Fenrir fork-sag pitch change from StaticWorld to DynamicWorld (0.726°
	// nose-down = clockwise = negative CCW; docs/fit-audit/fenrir-measurements.md,
	// Phase 1). Rotating the static clamp-to-HB vector by this angle gives its
	// riding-state world orientation in DynamicWorld.
	persuaderFenrirSagPitchDeltaDeg pose.Deg = -0.726
)

func mustHandlebar(clampToGrip pose.Vector) parts.Handlebar {
	bar, err := parts.NewHandlebar(clampToGrip)
	if err != nil {
		panic(fmt.Sprintf("catalog: invalid handlebar: %v", err))
	}
	return bar
}

// DefaultHandlebar returns Matt's measured Tumbleweed Persuader handlebar.
// Its ClampToGrip() vector is stored in the riding-state (DynamicWorld) world
// orientation obtained by rotating the static Fenrir clamp-to-HB vector
// (−57.7, +36.0) mm nose-down by the Fenrir's 0.726° fork-sag pitch change.
// These values were measured on the bike after installation.
//
// Each build clamps the bar at whatever stem-clamp rotation reproduces that
// riding orientation in DynamicWorld, and the clamped bar then rotates rigidly
// with the stem and frame when unloaded to StaticWorld.
func DefaultHandlebar() Handlebar {
	staticGrip := pose.NewVector(bounds.StaticWorld, persuaderStaticGripOffsetXMm, persuaderStaticGripOffsetYMm)
	dynamicGrip := staticGrip.RotateInto(parts.HandlebarLocal, persuaderFenrirSagPitchDeltaDeg)
	return Handlebar{
		ID:   "persuader",
		Name: "Tumbleweed Persuader 20°",
		Part: mustHandlebar(dynamicGrip),
	}
}
