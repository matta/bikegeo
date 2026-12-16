package query_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/document"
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

// queryTree encodes q as JSON and reads it back as a mutable decode tree so a
// decode-boundary test can mutate or delete individual fields.
func queryTree(t *testing.T, q any) map[string]any {
	t.Helper()
	raw, err := document.MarshalJSON(q)
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}
	tree, err := document.ReadJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("ReadJSON: %v", err)
	}
	return tree
}

// setPath stores value at the dotted path inside tree, creating intermediate
// maps when absent.
func setPath(tree map[string]any, path string, value any) {
	parts := strings.Split(path, ".")
	cur := tree
	for _, seg := range parts[:len(parts)-1] {
		next, ok := cur[seg].(map[string]any)
		if !ok {
			next = map[string]any{}
			cur[seg] = next
		}
		cur = next
	}
	cur[parts[len(parts)-1]] = value
}

// deletePath removes the leaf at the dotted path inside tree when present.
func deletePath(tree map[string]any, path string) {
	parts := strings.Split(path, ".")
	cur := tree
	for _, seg := range parts[:len(parts)-1] {
		next, ok := cur[seg].(map[string]any)
		if !ok {
			return
		}
		cur = next
	}
	delete(cur, parts[len(parts)-1])
}

// formatQueryJSON returns compact JSON for test failure messages.
func formatQueryJSON(q any) string {
	b, err := document.MarshalJSON(q)
	if err != nil {
		return "<unmarshalable query>"
	}
	return string(b)
}
