package query_test

import (
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/compare"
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

// mustNeighborhood returns the default ranges of fits sampled at the given
// steps. Coarse steps make a coverage test cheap when its fit counts need not
// match what a coverage query reports.
func mustNeighborhood(t *testing.T, angleStepDeg pose.Deg, distanceStepMm float64) compare.FitNeighborhood {
	t.Helper()
	neighborhood, err := compare.NewFitNeighborhood(compare.DefaultNeighborhoodSpec(angleStepDeg, distanceStepMm))
	if err != nil {
		t.Fatal(err)
	}
	return neighborhood
}
