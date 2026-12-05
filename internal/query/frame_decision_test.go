package query_test

import (
	"math"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
)

// Evidence for docs/FRAME_DECISION.md. Each test asserts the conclusions its
// question's answer states, so a failure means that answer is stale.

// stockPostSaddleBackBRP returns question 1's BRP: 10 mm, along the circle
// about BB at the measured BRP height, behind the rearmost BRP the stock
// ShockStop reaches on Matt's Fenrir, and its angle delta from the measured
// BRP (positive is rearward).
func stockPostSaddleBackBRP(t *testing.T) (pose.Point, pose.Deg) {
	t.Helper()
	const setbackMm = 10
	parsed := mustParseCoverage(t, "post=redshift_shockstop_pro"+
		"&anchor_frame=otso-fenrir-stainless&anchor_size=L&anchor_fork=sid_d1_110_sag15&fork=rigid")
	result, err := compare.CompareCoverage(parsed.Request)
	if err != nil {
		t.Fatal(err)
	}
	reach := result.Anchor.BRPReach
	if !reach.InRange {
		t.Fatalf("the Fenrir's stock post misses the measured BRP height by %v mm", reach.HeightMissMm)
	}
	measured := *parsed.Request.Scenarios[0].BRP
	bb := bounds.WorldOriginPose(bounds.DynamicWorld, 0).Origin()
	radiusMm := bb.DistanceTo(measured)
	// An arc of length s on a circle of radius r turns s/r radians.
	delta := reach.RearDelta + pose.Deg(setbackMm/radiusMm*180/math.Pi)
	brp := bb.Add(pose.Along(bb.AngleTo(measured).Turn(delta), radiusMm))
	t.Logf("Fenrir stock-post rearmost delta %.2f°; target delta %.2f°, BRP (%.1f, %.1f); measured BRP (%.1f, %.1f)",
		reach.RearDelta, delta, brp.X(), brp.Y(), measured.X(), measured.Y())
	return brp, delta
}

// TestFrameDecisionStockPostSaddleBack is question 1: with the stock post,
// the saddle 10 mm behind its rearmost position on the Fenrir and the hands
// where Matt measured them, which builds reach that fit, and how much room
// each has in the coverage neighborhood around it.
func TestFrameDecisionStockPostSaddleBack(t *testing.T) {
	brp, delta := stockPostSaddleBackBRP(t)
	// The target sits about 0.67° (about 9 mm) ahead of the measured BRP.
	if delta > -0.6 || delta < -0.75 {
		t.Errorf("target delta = %.3f°, want about -0.67° (ahead of the measured BRP)", delta)
	}

	parsed := mustParseCoverage(t, "post=redshift_shockstop_pro"+
		"&brp_x="+query.FormatFloat(brp.X())+"&brp_y="+query.FormatFloat(brp.Y()))
	result, err := compare.CompareCoverage(parsed.Request)
	if err != nil {
		t.Fatal(err)
	}

	// Candidates reach the fit itself; they are listed by room, most first.
	var candidates []compare.CoverageRow
	frames := map[string]bool{}
	for _, row := range result.RowsByCoverage() {
		if row.Directions.NominalCenterPasses {
			candidates = append(candidates, row)
			frames[row.FrameID] = true
		}
	}
	slices.SortStableFunc(candidates, func(a, b compare.CoverageRow) int { return b.ScenarioPassed[0] - a.ScenarioPassed[0] })
	for _, row := range candidates {
		t.Logf("%s %s %s: %d fits, rearward %d, forward %d", row.FrameID, row.Size, row.ForkID,
			row.ScenarioPassed[0], row.Directions.SaddleRearward.Passed, row.Directions.SaddleForward.Passed)
	}

	if len(candidates) != 76 || len(frames) != 10 {
		t.Errorf("%d builds from %d frames reach the fit, want 76 from 10", len(candidates), len(frames))
	}
	if frames["otso-fenrir-stainless"] || frames["otso-fenrir-stainless-rear"] {
		t.Error("a Fenrir build reaches the fit, want none")
	}

	// The most room any candidate has, with every reachable saddle position
	// passing every hand position: the stock post's rails and insertion,
	// not the frame or cockpit, set the limit.
	leaders := []compare.RowKey{
		{FrameID: "esker-hayduke", Size: "S4", ForkID: "fox34_120-534x44"},
		{FrameID: "esker-hayduke", Size: "S4", ForkID: "fox36_sl_120"},
		{FrameID: "seven-custom-rev2", Size: "Custom", ForkID: "enve_mountain_boost-490x44"},
		{FrameID: "seven-custom-rev2", Size: "Custom", ForkID: "sid_d1_100_sag15"},
		{FrameID: "sklar-pbj", Size: "L", ForkID: "sid_d1_110_sag15"},
		{FrameID: "sklar-pbj", Size: "L", ForkID: "sid_d1_110_sag20"},
		{FrameID: "sklar-pbj", Size: "L", ForkID: "lithic_carbon_mountain-495x44"},
		{FrameID: "surly-krampus", Size: "XL", ForkID: "surly_krampus_483"},
		{FrameID: "surly-krampus", Size: "XL", ForkID: "enve_mountain_boost-492x52"},
		{FrameID: "surly-krampus", Size: "XL", ForkID: "sid_d1_100_sag20"},
		{FrameID: "tumbleweed-sunliner", Size: "XL", ForkID: "sunliner_440"},
	}
	leaderFits := 0
	for _, key := range leaders {
		i := slices.IndexFunc(candidates, func(row compare.CoverageRow) bool { return row.Key() == key })
		if i < 0 {
			t.Errorf("%v does not reach the fit", key)
			continue
		}
		row := candidates[i]
		if leaderFits == 0 {
			leaderFits = row.ScenarioPassed[0]
		}
		if row.ScenarioPassed[0] != leaderFits {
			t.Errorf("%v has %d fits, want %d like the other leaders", key, row.ScenarioPassed[0], leaderFits)
		}
		for _, cells := range row.SaddleMap.Cells {
			for _, cell := range cells {
				if cell.SaddleReachable && cell.PassingHands != row.SaddleMap.HandTotal {
					t.Errorf("%v passes %d of %d hand positions at BRP (%.1f, %.1f), want all", key,
						cell.PassingHands, row.SaddleMap.HandTotal, cell.BRP.X(), cell.BRP.Y())
				}
			}
		}
	}
	// No build has more than 1% more room than the leaders.
	for _, row := range candidates {
		if float64(row.ScenarioPassed[0]) > 1.01*float64(leaderFits) {
			t.Errorf("%v has %d fits, more than 1%% above the leaders' %d", row.Key(), row.ScenarioPassed[0], leaderFits)
		}
	}

	// Where the room lies differs among the leaders: the Krampus XL with the
	// ENVE 492/52 keeps most of its room rearward, the Hayduke S4 with the
	// Fox 34 120 almost none.
	rearward := func(key compare.RowKey) int {
		i := slices.IndexFunc(candidates, func(row compare.CoverageRow) bool { return row.Key() == key })
		if i < 0 {
			t.Fatalf("%v does not reach the fit", key)
		}
		return candidates[i].Directions.SaddleRearward.Passed
	}
	krampus := rearward(compare.RowKey{FrameID: "surly-krampus", Size: "XL", ForkID: "enve_mountain_boost-492x52"})
	hayduke := rearward(compare.RowKey{FrameID: "esker-hayduke", Size: "S4", ForkID: "fox34_120-534x44"})
	if krampus < 5*hayduke {
		t.Errorf("rearward fits: Krampus XL ENVE 492/52 %d, Hayduke S4 Fox 34 120 %d, want the Krampus at least 5 times more", krampus, hayduke)
	}
}
