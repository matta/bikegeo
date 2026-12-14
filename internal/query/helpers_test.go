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

// idmatchTargets is the URL query for the idmatch fit-jig BRP and HandGrip
// targets (measurements.IdmatchJig), the defaults before the Fenrir survey.
// Tests whose settings were chosen for those targets pass them explicitly.
const idmatchTargets = "target.brp.x_mm=-219&target.brp.y_mm=713.1&target.grip.x_mm=481&target.grip.y_mm=726"

// idmatchCoverageTargets is idmatchTargets as dotted compare and coverage keys.
const idmatchCoverageTargets = "target.brp.x_mm=-219&target.brp.y_mm=713.1&target.grip.x_mm=481&target.grip.y_mm=726"

// startCompareTargets returns the starting compare query's BRP and HandGrip
// targets.
func startCompareTargets() (brp, grip pose.Point) {
	target := query.StartCompare().Target
	return dynPt(target.BRP.XMm, target.BRP.YMm), dynPt(target.Grip.XMm, target.Grip.YMm)
}
