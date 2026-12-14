package web

import (
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

// dynPt returns the dynamic world point (x, y) mm from BB.
func dynPt(x, y float64) pose.Point {
	return bounds.UnsafeDynamicPoint(x, y)
}

// rejectedFieldText is a value no query field accepts.
const rejectedFieldText = "nope"

// queryFieldPaths returns the dotted path of every value the query type of
// zero holds, with the sag map's key replaced by each of sagForkIDs.
func queryFieldPaths(t *testing.T, zero any, sagForkIDs []string) []string {
	t.Helper()
	var paths []string
	for _, field := range document.Fields(zero) {
		switch {
		case field.Kind == document.KindSection:
		case field.Keyed:
			for _, id := range sagForkIDs {
				paths = append(paths, strings.Replace(field.Path, document.KeyPlaceholder, id, 1))
			}
		default:
			paths = append(paths, field.Path)
		}
	}
	if len(paths) == 0 {
		t.Fatalf("%T has no fields", zero)
	}
	return paths
}

// assertFieldRejected checks that the error page doc has exactly one control
// named path, marks it invalid, and shows rejectedFieldText in it.
func assertFieldRejected(t *testing.T, doc *goquery.Document, path string) {
	t.Helper()
	input := doc.Find(fmt.Sprintf(`form [name=%q]`, path))
	if input.Length() != 1 {
		t.Fatalf("error page has %d inputs named %s, want 1", input.Length(), path)
	}
	if invalid, _ := input.Attr("aria-invalid"); invalid != "true" {
		t.Errorf("aria-invalid = %q, want true", invalid)
	}
	echoed := input.AttrOr("value", "")
	if goquery.NodeName(input) == "select" {
		echoed = input.Find("option[selected]").Text()
	}
	if !strings.Contains(echoed, rejectedFieldText) {
		t.Errorf("input shows %q, want the rejected text %q", echoed, rejectedFieldText)
	}
}

// sagsCopy returns a writable copy of sags.
func sagsCopy(sags map[string]float64) map[string]float64 {
	if sags == nil {
		return map[string]float64{}
	}
	return maps.Clone(sags)
}

// bikeWith returns the starting bike query after edit changes it. Its sags
// are a copy, so edit may set one without changing the starting query.
func bikeWith(edit func(q *query.Bike)) query.Bike {
	q := query.StartBike()
	q.Settings.SagPct = sagsCopy(q.Settings.SagPct)
	edit(&q)
	return q
}

// compareWith returns the starting compare query after edit changes it. Its
// sags are a copy, so edit may set one without changing the starting query.
func compareWith(edit func(q *query.Compare)) query.Compare {
	q := query.StartCompare()
	q.Settings.SagPct = sagsCopy(q.Settings.SagPct)
	edit(&q)
	return q
}

// bikeOf returns the starting bike query on spec's frame, size, and fork.
func bikeOf(spec frameSpec) query.Bike {
	return bikeWith(func(q *query.Bike) {
		q.Frame, q.Size, q.Build.Fork = spec.frame, spec.size, spec.fork
	})
}

// bikePath returns the /bike URL that asks for q, with the entry seated sag
// of each suspension fork that querytest adds.
func bikePath(q query.Bike) string {
	return "/bike?" + document.Flatten(querytest.BikeWithEntrySags(q)).Encode()
}

// bikePathNoSags returns the /bike URL that asks for q as written, adding no
// seated sag.
func bikePathNoSags(q query.Bike) string {
	return "/bike?" + document.Flatten(q).Encode()
}

// comparePath returns the /compare URL that asks for q.
func comparePath(q query.Compare) string {
	return "/compare?" + document.Flatten(q).Encode()
}

// targetPoint returns p as a query target.
func targetPoint(p pose.Point) query.TargetPoint {
	return query.TargetPoint{XMm: p.X(), YMm: p.Y()}
}

// idmatchBRPTarget is the idmatch jig's BRP as a bike target.
func idmatchBRPTarget() document.Optional[query.TargetPoint] {
	return document.Some(querytest.IdmatchTargets().BRP)
}

// idmatchGripTarget is the idmatch jig's HandGrip as a bike target.
func idmatchGripTarget() document.Optional[query.TargetPoint] {
	return document.Some(querytest.IdmatchTargets().Grip)
}

// gripOnlyTarget fits the HandGrip to grip alone, which stays where entered
// because there is no BRP to move it with.
func gripOnlyTarget(grip query.TargetPoint) query.BikeTarget {
	return query.BikeTarget{Grip: document.Some(grip), Hands: document.Some("fixed")}
}

// idmatchGripOnlyBike is the starting bike fitted to the idmatch HandGrip
// alone, with BRP off.
func idmatchGripOnlyBike() query.Bike {
	return bikeWith(func(q *query.Bike) { q.Target = gripOnlyTarget(querytest.IdmatchTargets().Grip) })
}
