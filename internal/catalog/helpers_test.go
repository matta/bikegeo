package catalog_test

import (
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/pose"
)

// dynPt returns the dynamic world point (x, y) mm from BB.
func dynPt(x, y float64) pose.Point {
	return bounds.UnsafeDynamicPoint(x, y)
}
