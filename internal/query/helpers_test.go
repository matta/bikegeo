package query_test

import (
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
)

// dynPt returns the dynamic world point (x, y) mm from BB.
func dynPt(x, y float64) pose.Point {
	return bounds.UnsafeDynamicPoint(x, y)
}

// startCompareTargets returns the starting compare query's BRP and HandGrip
// targets.
func startCompareTargets() (brp, grip pose.Point) {
	target := query.StartCompare().Target
	return dynPt(target.BRP.XMm, target.BRP.YMm), dynPt(target.Grip.XMm, target.Grip.YMm)
}
