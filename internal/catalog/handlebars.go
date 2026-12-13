// Default rider handlebar model.

package catalog

import (
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/parts"
)

// Handlebar is the rider's handlebar model and its validated parts.Handlebar
// geometry.
type Handlebar struct {
	ID   string
	Name string
	Part parts.Handlebar
}

// DefaultHandlebar returns Matt's Tumbleweed Persuader 20° handlebar as
// measured on his Fenrir (measurements.Fenrir2026_11_30). Its ClampToGrip()
// vector holds the riding (DynamicWorld) orientation. Each build clamps the bar
// at whatever stem-clamp turn reproduces that orientation in DynamicWorld, and
// the clamped bar then rotates rigidly with the stem and frame when unloaded to
// StaticWorld.
func DefaultHandlebar() Handlebar {
	equipment := components()
	return Handlebar{
		ID:   equipment.BarID,
		Name: equipment.BarName,
		Part: measurements.Fenrir2026_11_30().Handlebar,
	}
}
