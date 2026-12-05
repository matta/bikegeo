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

// haydukeS4Coverage covers the Hayduke S4 at question 1's fit with the Fox
// forks the tool favored, at their class sag, and the SID D1 120 at each of
// sagPcts, labeled "sid_d1_120@<sag>".
func haydukeS4Coverage(t *testing.T, brp pose.Point, sagPcts []float64) map[string]compare.CoverageRow {
	t.Helper()
	parsed := mustParseCoverage(t, "post=redshift_shockstop_pro"+
		"&brp_x="+query.FormatFloat(brp.X())+"&brp_y="+query.FormatFloat(brp.Y()))
	i := slices.IndexFunc(parsed.Request.Frames, func(f compare.Frame) bool { return f.ID == "esker-hayduke" })
	if i < 0 {
		t.Fatal("the catalog has no esker-hayduke")
	}
	frame := parsed.Request.Frames[i]
	frame.Sizes = slices.DeleteFunc(slices.Clone(frame.Sizes), func(s compare.Size) bool { return s.Name != "S4" })
	var forks []compare.Fork
	for _, fork := range frame.Forks {
		switch fork.ID {
		case "fox34_120-534x44", "fox36_sl_120", "fox36_sl_130":
			forks = append(forks, fork)
		case "sid_d1_120_sag20":
			for _, sag := range sagPcts {
				atSag := fork
				atSag.ID = "sid_d1_120@" + query.FormatFloat(sag)
				atSag.SeatedSagPctOverride = sag
				forks = append(forks, atSag)
			}
		}
	}
	if len(forks) != 3+len(sagPcts) {
		t.Fatalf("the Hayduke offers %d of the wanted forks, want all 4 (the SID D1 120 at %d sags)", len(forks), len(sagPcts))
	}
	frame.Forks = forks
	parsed.Request.Frames = []compare.Frame{frame}
	result, err := compare.CompareCoverage(parsed.Request)
	if err != nil {
		t.Fatal(err)
	}
	rows := make(map[string]compare.CoverageRow)
	for _, row := range result.RowsByCoverage() {
		rows[row.ForkID] = row
		t.Logf("%s: dynamic A2C %.1f mm, saddle range %.2f° to %.2f°, reaches the fit %v", row.ForkID,
			row.A2cMm, row.BRPReach.FrontDelta, row.BRPReach.RearDelta, row.Directions.NominalCenterPasses)
	}
	return rows
}

// haydukeS4Cockpits returns, for each catalog stem, the spacer stacks that put
// the grip inside the fit oval on the Hayduke S4 with fork at sag (empty for
// the class sag), the saddle at brp and the hands at the measured HandGrip.
// It goes through bikegeo bike's ranked builds, not coverage.
func haydukeS4Cockpits(t *testing.T, brp pose.Point, fork, sag string) map[[2]float64][]float64 {
	t.Helper()
	raw := "frame=esker-hayduke&size=S4&fork=" + fork + "&post=redshift_shockstop_pro" +
		"&brp_x=" + query.FormatFloat(brp.X()) + "&brp_y=" + query.FormatFloat(brp.Y())
	if sag != "" {
		raw += "&sag=" + sag
	}
	bike, err := query.ParseBike(mustParseQuery(t, raw))
	if err != nil {
		t.Fatal(err)
	}
	result, err := bike.Evaluate(math.MaxInt32)
	if err != nil {
		t.Fatal(err)
	}
	cockpits := make(map[[2]float64][]float64)
	for _, build := range result.Builds.Builds {
		score := build.Score
		if score.GripR > 1 || math.Abs(score.BrpMissXMm) > 0.01 || math.Abs(score.BrpMissYMm) > 0.01 {
			continue
		}
		settings := build.Placement.Settings
		stem := [2]float64{settings.StemLengthMm, float64(settings.StemAngleDeg)}
		cockpits[stem] = append(cockpits[stem], settings.SpacersMm)
	}
	label := fork + " at its class sag"
	if sag != "" {
		label = fork + " at " + sag + "% sag"
	}
	for stem, spacers := range cockpits {
		slices.Sort(spacers)
		t.Logf("%s: %.0f mm %+.0f° stem with %.0f to %.0f mm of spacers", label, stem[0], stem[1], spacers[0], spacers[len(spacers)-1])
	}
	return cockpits
}

// TestFrameDecisionHaydukeS4SID is question 2: whether the Hayduke S4 reaches
// question 1's fit with Matt's SID D1 set to 120 mm, its saddle range, and the
// cockpits that put his hands where he measured them.
func TestFrameDecisionHaydukeS4SID(t *testing.T) {
	brp, _ := stockPostSaddleBackBRP(t)
	sags := []float64{10, 15, 20, 25, 30}
	rows := haydukeS4Coverage(t, brp, sags)

	// A longer fork tilts the frame back and moves the saddle range rearward:
	// the range's rear end moves forward with every increase in sag.
	for i := 1; i < len(sags); i++ {
		softer, firmer := rows["sid_d1_120@"+query.FormatFloat(sags[i])], rows["sid_d1_120@"+query.FormatFloat(sags[i-1])]
		if softer.BRPReach.RearDelta >= firmer.BRPReach.RearDelta {
			t.Errorf("SID rear end at %v%% sag %.3f°, not ahead of %.3f° at %v%%", sags[i], softer.BRPReach.RearDelta, firmer.BRPReach.RearDelta, sags[i-1])
		}
	}
	// The SID reaches the fit at 10% and 15% sag and misses it from 20% on.
	for _, sag := range sags {
		row := rows["sid_d1_120@"+query.FormatFloat(sag)]
		if want := sag <= 15; row.Directions.NominalCenterPasses != want {
			t.Errorf("SID at %v%% sag reaches the fit = %v, want %v", sag, row.Directions.NominalCenterPasses, want)
		}
	}
	// At 15% sag it has under 0.1° (about 1.3 mm) of saddle travel behind the
	// target; each Fox fork has more than 0.15° (about 2 mm).
	if rear := rows["sid_d1_120@15"].BRPReach.RearDelta; rear < 0 || rear >= 0.1 {
		t.Errorf("SID at 15%% sag rear end %.3f°, want 0 to 0.1° behind the target", rear)
	}
	for _, id := range []string{"fox34_120-534x44", "fox36_sl_120", "fox36_sl_130"} {
		if rear := rows[id].BRPReach.RearDelta; rear <= 0.15 {
			t.Errorf("%s rear end %.3f°, want more than 0.15° behind the target", id, rear)
		}
	}

	// Cockpits: every passing stem is 60 mm or shorter. With the SID at 15%
	// sag fewer stacks pass than with any Fox fork, and each stem that passes
	// with both it and the Fox 34 120 needs at least as many spacers, the
	// 40 mm 0° stem strictly more. At 20% sag none pass.
	fox34 := haydukeS4Cockpits(t, brp, "fox34_120-534x44", "")
	sid15 := haydukeS4Cockpits(t, brp, "sid_d1_120_sag20", "15")
	count := func(cockpits map[[2]float64][]float64) int {
		n := 0
		for stem, spacers := range cockpits {
			if stem[0] > 60 {
				t.Errorf("a %.0f mm %+.0f° stem passes, want none longer than 60 mm", stem[0], stem[1])
			}
			n += len(spacers)
		}
		return n
	}
	sidCount := count(sid15)
	for _, fork := range []string{"fox34_120-534x44", "fox36_sl_120", "fox36_sl_130"} {
		cockpits := fox34
		if fork != "fox34_120-534x44" {
			cockpits = haydukeS4Cockpits(t, brp, fork, "")
		}
		if n := count(cockpits); n <= sidCount {
			t.Errorf("%s passes %d stem and spacer stacks, want more than the SID at 15%% sag's %d", fork, n, sidCount)
		}
	}
	for stem, spacers := range sid15 {
		if other, ok := fox34[stem]; ok && spacers[0] < other[0] {
			t.Errorf("%.0f mm %+.0f° stem: SID at 15%% sag needs %.0f mm of spacers, the Fox 34 120 %.0f mm, want at least as many", stem[0], stem[1], spacers[0], other[0])
		}
	}
	if s, f := sid15[[2]float64{40, 0}], fox34[[2]float64{40, 0}]; len(s) == 0 || len(f) == 0 || s[0] <= f[0] {
		t.Errorf("40 mm 0° stem: SID at 15%% sag needs spacers %v, the Fox 34 120 %v, want strictly more", s, f)
	}
	if n := count(haydukeS4Cockpits(t, brp, "sid_d1_120_sag20", "20")); n != 0 {
		t.Errorf("%d stacks pass with the SID at 20%% sag, want none", n)
	}
}
