package query_test

import (
	"reflect"
	"testing"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

// TestSelectCompareSetupsMatchesRank is a differential test, deleted together
// with compare.Rank. It checks that SelectCompareSetups keeps the same rows as
// compare.Rank, in the same order, with the same stem, spacers, outcome, exact
// HandGrip radius, and BRP misses, for every catalog seatpost. The seatposts
// differ in whether the saddle reaches the target, so together they give every
// outcome and both kinds of BRP miss.
func TestSelectCompareSetupsMatchesRank(t *testing.T) {
	posts := catalog.Seatposts()
	if len(posts) == 0 {
		t.Fatal("the catalog has no seatposts")
	}
	limits := []struct {
		name  string
		limit query.Limit
	}{
		{"no limits", query.Limit{RowsPerFrame: document.Some(0), Rows: document.Some(0)}},
		{"the starting query's limits", query.StartCompare().Limit},
		{"several rows per frame and an overall limit", query.Limit{RowsPerFrame: document.Some(3), Rows: document.Some(40)}},
	}
	seenOutcomes := map[fit.Status]bool{}
	for _, post := range posts {
		for _, tc := range limits {
			t.Run(post.ID+"/"+tc.name, func(t *testing.T) {
				q := compareWith(func(q *query.Compare) {
					q.Build.Seatpost = post.ID
					q.Limit = tc.limit
				})
				request := querytest.MustResolveCompare(t, q).Request
				want, err := compare.Rank(request)
				if err != nil {
					t.Fatalf("compare.Rank: %v", err)
				}
				got, err := query.SelectCompareSetups(request)
				if err != nil {
					t.Fatalf("SelectCompareSetups: %v", err)
				}
				if len(want.Rows) == 0 {
					t.Fatal("compare.Rank kept no rows")
				}
				if len(got) != len(want.Rows) {
					t.Fatalf("kept %d rows, compare.Rank kept %d", len(got), len(want.Rows))
				}
				for i, row := range want.Rows {
					g := got[i]
					seenOutcomes[g.Build.Status()] = true
					if g.Setup.FrameID != row.FrameID || g.Setup.SizeName != row.Size || g.Setup.ForkID != row.ForkID || g.Setup.SagPercent != row.SagPct {
						t.Fatalf("row %d is %s %s %s at %v%%, compare.Rank has %s %s %s at %v%%", i,
							g.Setup.FrameID, g.Setup.SizeName, g.Setup.ForkID, g.Setup.SagPercent,
							row.FrameID, row.Size, row.ForkID, row.SagPct)
					}
					settings, wantSettings := g.Build.Placement().Settings, row.Build.Placement().Settings
					angle, hasAngle := g.Build.BRPAngleMiss()
					wantAngle, wantHasAngle := row.Build.BRPAngleMiss()
					height, hasHeight := g.Build.BRPHeightMiss()
					wantHeight, wantHasHeight := row.Build.BRPHeightMiss()
					switch {
					case g.Build.StemID() != row.Build.StemID(),
						settings.SpacersMm != wantSettings.SpacersMm,
						g.Build.Status() != row.Build.Status(),
						g.Build.GripR() != row.Build.GripR(),
						angle != wantAngle || hasAngle != wantHasAngle,
						height != wantHeight || hasHeight != wantHasHeight,
						g.Setup.StemID != row.Build.StemID(),
						g.Setup.SpacersMm != wantSettings.SpacersMm,
						g.Setup.Status != row.Build.Status(),
						g.Setup.GripRadius != row.Build.GripR(),
						g.Setup.BRPAngleMissDeg != wantAngle,
						g.Setup.BRPHeightMissMm != wantHeight:
						t.Fatalf("row %d (%s %s %s) differs from compare.Rank's:\n got %s %s %v mm R=%v angle %v height %v\nwant %s %s %v mm R=%v angle %v height %v",
							i, row.FrameID, row.Size, row.ForkID,
							g.Build.Status(), g.Build.StemID(), settings.SpacersMm, g.Build.GripR(), angle, height,
							row.Build.Status(), row.Build.StemID(), wantSettings.SpacersMm, row.Build.GripR(), wantAngle, wantHeight)
					}
					if !reflect.DeepEqual(g.Build, row.Build) {
						t.Fatalf("row %d (%s %s %s): placed build differs from compare.Rank's", i, row.FrameID, row.Size, row.ForkID)
					}
				}
			})
		}
	}
	for _, outcome := range fit.AllStatuses() {
		if !seenOutcomes[outcome] {
			t.Errorf("no kept row had outcome %s, so the comparison never checked one", outcome)
		}
	}
}

// BenchmarkSelectCompareSetups runs the starting compare query's setups
// (about 3 million) through the enumeration and the clauses on one thread. The
// target is 1 second.
func BenchmarkSelectCompareSetups(b *testing.B) {
	request := querytest.MustResolveCompare(b, query.StartCompare()).Request
	b.ReportAllocs()
	for b.Loop() {
		placed, err := query.SelectCompareSetups(request)
		if err != nil {
			b.Fatal(err)
		}
		if len(placed) == 0 {
			b.Fatal("no rows kept")
		}
	}
}
