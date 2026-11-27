// Default rider saddle model and its measured rail and landmark dimensions.

package catalog

import (
	"fmt"

	"github.com/matta/bikegeo/internal/parts"
)

// Saddle is one saddle model and its validated parts.Saddle geometry.
type Saddle struct {
	ID   string
	Name string
	Part parts.Saddle
}

func mustSaddle(dims parts.SaddleDimensions) parts.Saddle {
	s, err := parts.NewSaddle(dims)
	if err != nil {
		panic(fmt.Sprintf("catalog: invalid saddle: %v", err))
	}
	return s
}

// DefaultSaddle returns the rider's SQlab 610 (docs/RIDER_FIT.md).
func DefaultSaddle() Saddle {
	return Saddle{
		ID:   "sqlab_610",
		Name: "SQlab 610 Ergolux Active 2.1",
		Part: mustSaddle(parts.SaddleDimensions{
			RailCenterToBrpMm:      32.0,
			RailCenterToSitBonesMm: -48.0,
			// illustrative: 55 mm effective saddle height less the 10 mm measured SIT elevation
			RailToBrpHeightMm:   45.0,
			SitBonesElevationMm: 10.0,
			RailLengthMm:        60.0, // measured
		}),
	}
}
