// Default rider saddle model and its measured rail and landmark dimensions.

package catalog

import "github.com/matta/bikegeo/internal/parts"

// Saddle is one saddle model and its validated parts.Saddle geometry.
type Saddle struct {
	ID   string
	Name string
	Part parts.Saddle
}

// DefaultSaddle returns the rider's SQlab 610 (docs/RIDER_FIT.md).
func DefaultSaddle() Saddle {
	equipment := components()
	return Saddle{ID: equipment.SaddleID, Name: equipment.SaddleName, Part: equipment.Saddle}
}
