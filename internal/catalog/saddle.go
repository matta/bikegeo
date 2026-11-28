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
		// Owner's measurements of the 14 cm saddle are recorded in docs/SQLAB_SADDLE.md.
		Part: mustSaddle(parts.SaddleDimensions{
			RailCenterToBrpMm:      20,
			RailCenterToSitBonesMm: -47,
			RailToBrpHeightMm:      37.25,
			SitBonesElevationMm:    12.75,
			RailLengthMm:           60,
			NoseXMm:                148,
			TailXMm:                -127,
			LevelRailPitchDeg:      5, // owner estimate with the flat nose horizontal
		}),
	}
}
