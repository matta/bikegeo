package query_test

import (
	"maps"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
)

// Evidence for docs/FRAME_DECISION.md. Each test asserts the conclusions its
// question's answer states, so a failure means that answer is stale.

// Matt's Fenrir as surveyed: the rear-chip size L with the measured fork
// resting at 514.5 mm and 16 mm of seated sag, on the measured 12.25 mm lower
// cup, with the saddle rails at the surveyed 6.5° static (HM38).
const (
	fenrirAsSurveyed     = "frame=otso-fenrir-stainless-rear&size=L&fork=sid_d1_110_sag15&sag=14.545454545&cup=12.25"
	dropBestPost         = "redshift_shockstop_pro_drop_best"
	stockPost            = "redshift_shockstop_pro"
	installedInsertionMm = 122.7 // the "12" mark
	dropBestForwardMm    = -8.5  // the Drop Best's 43 mm clamp at the forward rail mark, as surveyed
	stockRearmostMm      = 8.0   // the stock 44 mm clamp at the rearward rail mark
)

// fenrirRear places a seatpost and the saddle on Matt's Fenrir as surveyed.
type fenrirRear struct {
	t            *testing.T
	dynamicPitch pose.Deg
}

// newFenrirRear finds the dynamic rail pitch /bike needs, since it sets the
// rails in DynamicWorld, to put them at the surveyed 6.5° static.
func newFenrirRear(t *testing.T) fenrirRear {
	t.Helper()
	f := fenrirRear{t, 5}
	probe, _ := f.place(dropBestPost, installedInsertionMm, dropBestForwardMm)
	f.dynamicPitch = pose.Deg(6.5) - (probe.HeadingDeg() - 5)
	if s, _ := f.place(dropBestPost, installedInsertionMm, dropBestForwardMm); math.Abs(float64(s.HeadingDeg()-6.5)) > 1e-6 {
		t.Fatalf("static rail pitch %v°, want 6.5°", s.HeadingDeg())
	}
	return f
}

// place returns BRP's static and dynamic poses, their headings the rails'.
func (f fenrirRear) place(post string, insertionMm, railOffsetMm float64) (static, dynamic pose.Pose) {
	f.t.Helper()
	bike, err := query.ParseBike(mustParseQuery(f.t, fenrirAsSurveyed+"&post="+post+
		"&post_insert="+query.FormatFloat(insertionMm)+"&rail_offset="+query.FormatFloat(railOffsetMm)+
		"&rail_pitch="+query.FormatFloat(float64(f.dynamicPitch))))
	if err != nil {
		f.t.Fatal(err)
	}
	build, err := bike.Assemble()
	if err != nil {
		f.t.Fatalf("%s at insertion %v mm, rail offset %v mm: %v", post, insertionMm, railOffsetMm, err)
	}
	return build.Place(bounds.Static).Saddle.BRP, build.Place(bounds.Dynamic).Saddle.BRP
}

// stockPostSaddleBackBRP returns question 1's BRP, the trial BRP: 10 mm,
// along the circle about BB at the measured BRP height, behind the rearmost
// BRP the stock ShockStop reaches on Matt's Fenrir, and its angle delta from
// the measured BRP (positive is rearward). The stock post's rearmost BRP is
// the measured BRP moved by the difference between two placements on the
// same frame, the stock post at its rearward rail mark and the installed Drop
// Best, so the frame chart's error cancels. Its insertion is the one that
// keeps the measured BRP height.
func stockPostSaddleBackBRP(t *testing.T) (pose.Point, pose.Deg) {
	t.Helper()
	const setbackMm = 10
	measured := measurements.Fenrir2026_11_30().Fit.BRP
	f := newFenrirRear(t)
	_, installed := f.place(dropBestPost, installedInsertionMm, dropBestForwardMm)
	chartError := measured.Sub(installed.Origin())
	stockAt := func(insertionMm float64) pose.Point {
		_, d := f.place(stockPost, insertionMm, stockRearmostMm)
		return d.Origin().Add(chartError)
	}
	measuredPolar := bounds.NewBRPPolar(measured)
	// More insertion lowers the saddle; bisect for the measured BRP height.
	lo, hi := 100.0, 260.0
	for range 60 {
		mid := (lo + hi) / 2
		if bounds.NewBRPPolar(stockAt(mid)).HeightMm > measuredPolar.HeightMm {
			lo = mid
		} else {
			hi = mid
		}
	}
	insertionMm := (lo + hi) / 2
	rearmost := bounds.NewBRPPolar(stockAt(insertionMm))
	if math.Abs(rearmost.HeightMm-measuredPolar.HeightMm) > 1e-6 {
		t.Fatalf("stock post misses the measured BRP height: %v mm against %v", rearmost.HeightMm, measuredPolar.HeightMm)
	}
	rearDelta := rearmost.Heading.Sub(measuredPolar.Heading)
	// An arc of length s on a circle of radius r turns s/r radians.
	delta := rearDelta + pose.Deg(setbackMm/measuredPolar.HeightMm*180/math.Pi)
	trial := measuredPolar
	trial.Heading = trial.Heading.Turn(delta)
	brp := trial.Point()
	t.Logf("stock-post rearmost at %.1f mm insertion: delta %.3f°; trial delta %.3f°, BRP (%.2f, %.2f); measured BRP (%.2f, %.2f)",
		insertionMm, rearDelta, delta, brp.X(), brp.Y(), measured.X(), measured.Y())
	return brp, delta
}

// TestFrameDecisionTrialBRP checks question 1's BRP, the trial BRP the later
// questions reuse, in both the Cartesian form the doc states and polar form
// about BB.
func TestFrameDecisionTrialBRP(t *testing.T) {
	brp, _ := stockPostSaddleBackBRP(t)
	measured := measurements.Fenrir2026_11_30().Fit.BRP
	trial, start := bounds.NewBRPPolar(brp), bounds.NewBRPPolar(measured)
	vertical := bounds.WorldHeading(bounds.DynamicWorld, 90)
	t.Logf("trial BRP (%.2f, %.2f): BRP height %.2f mm, heading %.3f°, %.3f° behind vertical",
		brp.X(), brp.Y(), trial.HeightMm, trial.Heading.Deg(), trial.Heading.Sub(vertical))
	t.Logf("measured BRP (%.2f, %.2f): BRP height %.2f mm, heading %.3f°",
		measured.X(), measured.Y(), start.HeightMm, start.Heading.Deg())

	// Cartesian, as the doc states it to 0.1 mm.
	if math.Abs(brp.X()-(-212.6)) > 0.05 || math.Abs(brp.Y()-723.5) > 0.05 {
		t.Errorf("trial BRP = (%.2f, %.2f), want about (-212.6, 723.5)", brp.X(), brp.Y())
	}
	// A fore-aft move keeps the measured BRP height, about 754.1 mm.
	if math.Abs(trial.HeightMm-start.HeightMm) > 1e-9 {
		t.Errorf("trial BRP height %v mm, want the measured %v mm", trial.HeightMm, start.HeightMm)
	}
	if math.Abs(trial.HeightMm-754.1) > 0.05 {
		t.Errorf("trial BRP height %.2f mm, want about 754.1 mm", trial.HeightMm)
	}
	// Heading about 106.37° from forward, 16.37° behind vertical; the
	// measured BRP is at about 106.67°, 0.29° further rearward.
	if d := trial.Heading.Deg(); math.Abs(float64(d)-106.37) > 0.005 {
		t.Errorf("trial BRP heading %.3f°, want about 106.37°", d)
	}
	if d := trial.Heading.Sub(vertical); math.Abs(float64(d)-16.37) > 0.005 {
		t.Errorf("trial BRP %.3f° behind vertical, want about 16.37°", d)
	}
	if d := start.Heading.Deg(); math.Abs(float64(d)-106.67) > 0.005 {
		t.Errorf("measured BRP heading %.3f°, want about 106.67°", d)
	}
	if d := start.Heading.Sub(trial.Heading); math.Abs(float64(d)-0.29) > 0.005 {
		t.Errorf("measured BRP is %.3f° rearward of the trial BRP, want about 0.29°", d)
	}
}

// TestFrameDecisionStockPostSaddleBack is question 1: with the stock post,
// the saddle 10 mm behind its rearmost position on the Fenrir and the hands
// where Matt measured them, which builds reach that fit, and each one's
// coverage around it.
func TestFrameDecisionStockPostSaddleBack(t *testing.T) {
	brp, delta := stockPostSaddleBackBRP(t)
	// The target sits about 0.29° (about 4 mm) ahead of the measured BRP.
	if delta > -0.25 || delta < -0.35 {
		t.Errorf("target delta = %.3f°, want about -0.29° (ahead of the measured BRP)", delta)
	}

	parsed := mustParseCoverage(t, "post=redshift_shockstop_pro"+
		"&brp_x="+query.FormatFloat(brp.X())+"&brp_y="+query.FormatFloat(brp.Y()))
	result, err := compare.CompareCoverage(parsed.Request)
	if err != nil {
		t.Fatal(err)
	}

	// Candidates reach the fit itself; they are listed by coverage, most first.
	var candidates []compare.CoverageRow
	frames := map[string]bool{}
	for _, row := range result.RowsByCoverage() {
		if row.Directions.NominalCenterPasses {
			candidates = append(candidates, row)
			frames[row.FrameID] = true
		}
	}
	slices.SortStableFunc(candidates, func(a, b compare.CoverageRow) int { return b.ScenarioPassed[0] - a.ScenarioPassed[0] })
	// Saddle travel along the circle about BB, behind and ahead of the target.
	radiusMm := bounds.NewBRPPolar(brp).HeightMm
	travelMm := func(d pose.Deg) float64 { return float64(d) * math.Pi / 180 * radiusMm }
	for _, row := range candidates {
		t.Logf("%s %s %s: %d fits, rearward %d, forward %d; saddle travel %.1f mm behind, %.1f mm ahead", row.FrameID, row.Size, row.ForkID,
			row.ScenarioPassed[0], row.Directions.SaddleRearward.Passed, row.Directions.SaddleForward.Passed,
			travelMm(row.BRPReach.RearDelta), -travelMm(row.BRPReach.FrontDelta))
	}

	if len(candidates) != 76 || len(frames) != 7 {
		t.Errorf("%d builds from %d frames reach the fit, want 76 from 7", len(candidates), len(frames))
	}
	if frames["otso-fenrir-stainless"] || frames["otso-fenrir-stainless-rear"] {
		t.Error("a Fenrir build reaches the fit, want none")
	}

	// The most coverage any candidate has, with every reachable saddle position
	// passing every hand position: the stock post's rails and insertion,
	// not the frame or cockpit, set the limit.
	leaders := []compare.RowKey{
		{FrameID: "seven-custom-rev2", Size: "Custom", ForkID: "enve_mountain_boost-490x44"},
		{FrameID: "seven-custom-rev2", Size: "Custom", ForkID: "enve_mountain_boost-492x52"},
		{FrameID: "seven-custom-rev2", Size: "Custom", ForkID: "sid_d1_100_sag15"},
		{FrameID: "seven-expedition-926f", Size: "S 63cm", ForkID: "enve_mountain_boost-490x44"},
		{FrameID: "surly-ecr", Size: "L", ForkID: "surly_ecr_468"},
		{FrameID: "surly-ecr", Size: "XL", ForkID: "surly_ecr_468"},
		{FrameID: "surly-krampus", Size: "XL", ForkID: "surly_krampus_483"},
		{FrameID: "surly-krampus", Size: "XL", ForkID: "enve_mountain_boost-490x44"},
		{FrameID: "surly-krampus", Size: "XL", ForkID: "sid_d1_110_sag20"},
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
	// No build has more than 1% more coverage than the leaders.
	for _, row := range candidates {
		if float64(row.ScenarioPassed[0]) > 1.01*float64(leaderFits) {
			t.Errorf("%v has %d fits, more than 1%% above the leaders' %d", row.Key(), row.ScenarioPassed[0], leaderFits)
		}
	}

	// Where the coverage lies differs among the leaders: the Seven Expedition
	// 926f S 63cm with the ENVE 490/44 has most of its coverage rearward, the
	// Rev2 with the same fork little.
	rearward := func(key compare.RowKey) int {
		i := slices.IndexFunc(candidates, func(row compare.CoverageRow) bool { return row.Key() == key })
		if i < 0 {
			t.Fatalf("%v does not reach the fit", key)
		}
		return candidates[i].Directions.SaddleRearward.Passed
	}
	seven := rearward(compare.RowKey{FrameID: "seven-expedition-926f", Size: "S 63cm", ForkID: "enve_mountain_boost-490x44"})
	rev2 := rearward(compare.RowKey{FrameID: "seven-custom-rev2", Size: "Custom", ForkID: "enve_mountain_boost-490x44"})
	if seven < 5*rev2 {
		t.Errorf("rearward fits: 926f S 63cm ENVE 490/44 %d, Rev2 ENVE 490/44 %d, want the 926f at least 5 times more", seven, rev2)
	}
}

// sagSweep places one catalog fork at each of several sags, labeling each
// "<label>@<sag>".
type sagSweep struct {
	forkID, label string
	sagPcts       []float64
}

// realisticSag reports whether a fork sag is one Matt would run: 15% to 25%
// for 100 to 120 mm of travel (docs/FRAME_DECISION.md, section 0). Answers
// may probe other sags, but only these count as working.
func realisticSag(sagPct float64) bool { return sagPct >= 15 && sagPct <= 25 }

// frameSizeCoverage covers one frame size at question 1's fit with forks at
// their class sag and each sweep's fork at each of its sags. Rows are keyed by
// fork ID, or by sweep label for swept forks.
func frameSizeCoverage(t *testing.T, brp pose.Point, frameID, size string, forkIDs []string, sweeps []sagSweep) map[string]compare.CoverageRow {
	t.Helper()
	parsed := mustParseCoverage(t, "post=redshift_shockstop_pro"+
		"&brp_x="+query.FormatFloat(brp.X())+"&brp_y="+query.FormatFloat(brp.Y()))
	i := slices.IndexFunc(parsed.Request.Frames, func(f compare.Frame) bool { return f.ID == frameID })
	if i < 0 {
		t.Fatalf("the catalog has no %s", frameID)
	}
	frame := parsed.Request.Frames[i]
	frame.Sizes = slices.DeleteFunc(slices.Clone(frame.Sizes), func(s compare.Size) bool { return s.Name != size })
	want := len(forkIDs)
	for _, sweep := range sweeps {
		want += len(sweep.sagPcts)
	}
	var forks []compare.Fork
	for _, fork := range frame.Forks {
		if slices.Contains(forkIDs, fork.ID) {
			forks = append(forks, fork)
		}
		for _, sweep := range sweeps {
			if fork.ID != sweep.forkID {
				continue
			}
			for _, sag := range sweep.sagPcts {
				atSag := fork
				atSag.ID = sweep.label + "@" + query.FormatFloat(sag)
				atSag.SeatedSagPctOverride = sag
				forks = append(forks, atSag)
			}
		}
	}
	if len(frame.Sizes) != 1 || len(forks) != want {
		t.Fatalf("%s %s offers %d of the %d wanted fork settings", frameID, size, len(forks), want)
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

// frameCockpits returns, for each catalog stem, the spacer stacks that put the
// grip inside the fit oval on one frame size with fork at sag (empty for the
// class sag), the saddle at brp and the hands at the measured HandGrip. It goes
// through bikegeo bike's ranked builds, not coverage.
func frameCockpits(t *testing.T, brp pose.Point, frameID, size, fork, sag string) map[[2]float64][]float64 {
	t.Helper()
	raw := "frame=" + frameID + "&size=" + size + "&fork=" + fork + "&post=redshift_shockstop_pro" +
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
		t.Logf("%s %s, %s: %.0f mm %+.0f° stem with %.0f to %.0f mm of spacers", frameID, size, label, stem[0], stem[1], spacers[0], spacers[len(spacers)-1])
	}
	return cockpits
}

// countCockpits returns how many stem and spacer stacks pass.
func countCockpits(cockpits map[[2]float64][]float64) int {
	n := 0
	for _, spacers := range cockpits {
		n += len(spacers)
	}
	return n
}

// TestFrameDecisionHaydukeS4SID is question 2: whether the Hayduke S4 reaches
// question 1's fit with Matt's SID D1 set to 120 mm, its saddle range, and the
// cockpits that put his hands where he measured them.
func TestFrameDecisionHaydukeS4SID(t *testing.T) {
	brp, _ := stockPostSaddleBackBRP(t)
	sags := []float64{10, 15, 20, 25, 30}
	rows := frameSizeCoverage(t, brp, "esker-hayduke", "S4",
		[]string{"fox34_120-534x44", "fox36_sl_120", "fox36_sl_130"},
		[]sagSweep{{forkID: "sid_d1_120_sag20", label: "sid_d1_120", sagPcts: sags}})

	// A longer fork tilts the frame back and moves the saddle range rearward:
	// the range's rear end moves forward with every increase in sag.
	for i := 1; i < len(sags); i++ {
		softer, firmer := rows["sid_d1_120@"+query.FormatFloat(sags[i])], rows["sid_d1_120@"+query.FormatFloat(sags[i-1])]
		if softer.BRPReach.RearDelta >= firmer.BRPReach.RearDelta {
			t.Errorf("SID rear end at %v%% sag %.3f°, not ahead of %.3f° at %v%%", sags[i], softer.BRPReach.RearDelta, firmer.BRPReach.RearDelta, sags[i-1])
		}
	}
	// No fork reaches the fit at any sag swept: each range's rear end stops ahead of
	// the target. The Fox forks miss by under 0.25° (about 3.3 mm), the SID at
	// 15% sag by more than 0.3° (about 4 mm).
	radiusMm := bounds.NewBRPPolar(brp).HeightMm
	for _, key := range slices.Sorted(maps.Keys(rows)) {
		row := rows[key]
		if row.Directions.NominalCenterPasses {
			t.Errorf("%s reaches the fit, want no Hayduke S4 build to", key)
		}
		t.Logf("%s misses the target by %.1f mm", key, -float64(row.BRPReach.RearDelta)*math.Pi/180*radiusMm)
	}
	for _, id := range []string{"fox34_120-534x44", "fox36_sl_120", "fox36_sl_130"} {
		if rear := rows[id].BRPReach.RearDelta; rear >= 0 || rear <= -0.25 {
			t.Errorf("%s rear end %.3f°, want 0 to 0.25° ahead of the target", id, rear)
		}
	}
	if rear := rows["sid_d1_120@15"].BRPReach.RearDelta; rear >= -0.3 {
		t.Errorf("SID at 15%% sag rear end %.3f°, want more than 0.3° ahead of the target", rear)
	}

	// Cockpits: with the saddle short of the target, no stem and spacer stack
	// passes, with the Fox 34 120 or the SID at 15% sag.
	for _, c := range []struct{ forkID, sag string }{{"fox34_120-534x44", ""}, {"sid_d1_120_sag20", "15"}} {
		if n := len(frameCockpits(t, brp, "esker-hayduke", "S4", c.forkID, c.sag)); n != 0 {
			t.Errorf("%d stems pass with %s at sag %q, want none", n, c.forkID, c.sag)
		}
	}
}

// TestFrameDecisionKrampusXL is question 3: the SID D1 sags at which the
// Krampus XL reaches question 1's fit, and the cockpit at each.
func TestFrameDecisionKrampusXL(t *testing.T) {
	brp, _ := stockPostSaddleBackBRP(t)
	var sags []float64
	for sag := 5.0; sag <= 35; sag++ {
		sags = append(sags, sag)
	}
	base := map[string]string{"100": "sid_d1_100_sag15", "110": "sid_d1_110_sag15", "120": "sid_d1_120_sag20"}
	var sweeps []sagSweep
	for _, travel := range []string{"100", "110", "120"} {
		sweeps = append(sweeps, sagSweep{forkID: base[travel], label: travel, sagPcts: sags})
	}
	rows := frameSizeCoverage(t, brp, "surly-krampus", "XL", []string{"surly_krampus_483"}, sweeps)
	sid := func(travel string, sag float64) compare.CoverageRow {
		return rows[travel+"@"+query.FormatFloat(sag)]
	}

	// Only the dynamic axle-to-crown matters: settings with equal A2C have
	// equal saddle ranges, and the fit is reached exactly when the A2C is
	// between about 478.3 and 505.5 mm.
	for a, rowA := range rows {
		if rowA.Directions.NominalCenterPasses != (rowA.A2cMm >= 478.3 && rowA.A2cMm <= 505.5) {
			t.Errorf("%s at %.1f mm A2C reaches the fit = %v, want it exactly between 478.3 and 505.5 mm", a, rowA.A2cMm, rowA.Directions.NominalCenterPasses)
		}
		for b, rowB := range rows {
			if a < b && math.Abs(rowA.A2cMm-rowB.A2cMm) < 0.05 && rowA.ForkID != "surly_krampus_483" && rowB.ForkID != "surly_krampus_483" &&
				(math.Abs(float64(rowA.BRPReach.FrontDelta-rowB.BRPReach.FrontDelta)) > 0.01 || math.Abs(float64(rowA.BRPReach.RearDelta-rowB.BRPReach.RearDelta)) > 0.01) {
				t.Errorf("%s and %s share %.1f mm A2C but not their saddle range", a, b, rowA.A2cMm)
			}
		}
	}
	// In sag, swept from 5% to 35% in 1% steps: the SID at 100 mm reaches the
	// fit from 5% to 26%, at 110 mm from 9% to 32%, at 120 mm from 16%.
	window := map[string][2]float64{"100": {5, 26}, "110": {9, 32}, "120": {16, 35}}
	for travel, w := range window {
		for _, sag := range sags {
			if got, want := sid(travel, sag).Directions.NominalCenterPasses, sag >= w[0] && sag <= w[1]; got != want {
				t.Errorf("SID %s at %v%% sag reaches the fit = %v, want %v", travel, sag, got, want)
			}
		}
	}
	// Firmer sag leaves more saddle travel behind the target and less ahead.
	// At realistic sag the two are nearly equal only at 110 mm, at 21%; at
	// 100 mm more is ahead at every realistic sag, and at 120 mm more is
	// behind at every realistic sag that reaches the fit.
	radiusMm := bounds.NewBRPPolar(brp).HeightMm
	travelMm := func(d pose.Deg) float64 { return float64(d) * math.Pi / 180 * radiusMm }
	best, bestGap := 0.0, math.Inf(1)
	for _, sag := range sags {
		if !realisticSag(sag) {
			continue
		}
		for _, travel := range []string{"100", "110", "120"} {
			row := sid(travel, sag)
			if !row.Directions.NominalCenterPasses {
				continue
			}
			t.Logf("SID %s at %v%% sag: saddle travel %.1f mm behind, %.1f mm ahead", travel, sag,
				travelMm(row.BRPReach.RearDelta), -travelMm(row.BRPReach.FrontDelta))
			moreBehind := row.BRPReach.RearDelta+row.BRPReach.FrontDelta > 0
			if travel == "100" && moreBehind || travel == "120" && !moreBehind {
				t.Errorf("SID %s at %v%% sag: %.3f° behind, %.3f° ahead, want more %s", travel, sag,
					row.BRPReach.RearDelta, -row.BRPReach.FrontDelta, map[string]string{"100": "ahead", "120": "behind"}[travel])
			}
		}
		row := sid("110", sag)
		if gap := math.Abs(float64(row.BRPReach.RearDelta + row.BRPReach.FrontDelta)); gap < bestGap {
			best, bestGap = sag, gap
		}
	}
	if best != 21 {
		t.Errorf("SID 110 is most nearly centered at %v%% sag, want 21%%", best)
	}

	// Cockpits at 15%, 20% and 25% sag: every passing stem is 60 to 90 mm.
	// Softer sag lowers the bars, so within each travel a 70 mm 0° stem needs
	// more spacers. Where the fit isn't reached, nothing passes.
	flat70 := [2]float64{70, 0}
	for _, travel := range []string{"100", "110", "120"} {
		previousFlat := -1.0
		for _, sag := range []float64{15, 20, 25} {
			cockpits := frameCockpits(t, brp, "surly-krampus", "XL", base[travel], query.FormatFloat(sag))
			n := countCockpits(cockpits)
			reached := sid(travel, sag).Directions.NominalCenterPasses
			if !reached {
				if n != 0 {
					t.Errorf("SID %s at %v%% sag misses the fit but passes %d stacks", travel, sag, n)
				}
				continue
			}
			for stem := range cockpits {
				if stem[0] < 60 || stem[0] > 90 {
					t.Errorf("SID %s at %v%% sag: a %.0f mm %+.0f° stem passes, want 60 to 90 mm", travel, sag, stem[0], stem[1])
				}
			}
			flat := cockpits[flat70]
			t.Logf("SID %s at %v%% sag: %d stacks pass, 70 mm 0° stem with %v mm of spacers", travel, sag, n, flat)
			if len(flat) == 0 || flat[0] <= previousFlat {
				t.Errorf("SID %s at %v%% sag: 70 mm 0° stem spacers %v, want more than %v mm at the firmer sag", travel, sag, flat, previousFlat)
				continue
			}
			previousFlat = flat[0]
		}
	}
}

// TestFrameDecisionPBJ is question 4: the SID D1 sags at which the Sklar PBJ
// L and XL reach question 1's fit, and the cockpit at each.
func TestFrameDecisionPBJ(t *testing.T) {
	brp, _ := stockPostSaddleBackBRP(t)
	var sags []float64
	for sag := 5.0; sag <= 35; sag++ {
		sags = append(sags, sag)
	}
	base := map[string]string{"100": "sid_d1_100_sag15", "110": "sid_d1_110_sag15"}
	var sweeps []sagSweep
	for _, travel := range []string{"100", "110"} {
		sweeps = append(sweeps, sagSweep{forkID: base[travel], label: travel, sagPcts: sags})
	}
	rows := map[string]map[string]compare.CoverageRow{}
	for _, size := range []string{"L", "XL"} {
		rows[size] = frameSizeCoverage(t, brp, "sklar-pbj", size, []string{"sklar_steel_485"}, sweeps)
	}
	sid := func(size, travel string, sag float64) compare.CoverageRow {
		return rows[size][travel+"@"+query.FormatFloat(sag)]
	}

	// A longer fork moves the saddle range rearward: for each size and fork,
	// the saddle travel behind the target shrinks with every 1% softer sag.
	for _, size := range []string{"L", "XL"} {
		for _, travel := range []string{"100", "110"} {
			for i := 1; i < len(sags); i++ {
				if softer, firmer := sid(size, travel, sags[i]), sid(size, travel, sags[i-1]); softer.BRPReach.RearDelta >= firmer.BRPReach.RearDelta {
					t.Errorf("%s SID %s rear end at %v%% sag %.3f°, not ahead of %.3f° at %v%%", size, travel, sags[i], softer.BRPReach.RearDelta, firmer.BRPReach.RearDelta, sags[i-1])
				}
			}
		}
	}
	// On each size the saddle reaches back to the target exactly when the
	// dynamic A2C is at least a threshold, about 499 mm on the L and 501 mm on
	// the XL, and that alone decides the fit; Sklar's 485 mm rigid fork
	// misses.
	threshold := map[string]float64{"L": 498.8, "XL": 500.8}
	for _, size := range []string{"L", "XL"} {
		for id, row := range rows[size] {
			if want := row.A2cMm >= threshold[size]; row.Directions.NominalCenterPasses != want || (row.BRPReach.RearDelta >= 0) != want {
				t.Errorf("%s %s at %.1f mm A2C reaches the fit = %v with rear end %.3f°, want both exactly from %.1f mm", size, id, row.A2cMm, row.Directions.NominalCenterPasses, row.BRPReach.RearDelta, threshold[size])
			}
		}
	}
	// Sag windows, swept from 5% to 35% in 1% steps: each fork reaches the
	// fit from 5% up to its softest sag, and the XL with the SID at 100 mm
	// never does. None reaches at realistic sag.
	window := map[string]map[string]float64{
		"L":  {"100": 5, "110": 14},
		"XL": {"100": 0, "110": 12},
	}
	for size, bySize := range window {
		for travel, softest := range bySize {
			for _, sag := range sags {
				if got, want := sid(size, travel, sag).Directions.NominalCenterPasses, sag <= softest; got != want {
					t.Errorf("%s SID %s at %v%% sag reaches the fit = %v, want %v", size, travel, sag, got, want)
				}
			}
		}
	}
	// How far the saddle stops short of the target at Matt's 15% sag with the
	// SID at 110 mm: under 0.05° (about 0.7 mm) on the L, 0.05° to 0.15°
	// (about 0.7 to 2 mm) on the XL.
	radiusMm := bounds.NewBRPPolar(brp).HeightMm
	for _, size := range []string{"L", "XL"} {
		for _, travel := range []string{"100", "110"} {
			for _, sag := range []float64{15, 20, 25} {
				t.Logf("%s SID %s at %v%% sag misses the target by %.1f mm", size, travel, sag,
					-float64(sid(size, travel, sag).BRPReach.RearDelta)*math.Pi/180*radiusMm)
			}
		}
	}
	if rear := sid("L", "110", 15).BRPReach.RearDelta; rear >= 0 || rear < -0.05 {
		t.Errorf("L SID 110 at 15%% sag rear end %.3f°, want 0 to 0.05° ahead of the target", rear)
	}
	if rear := sid("XL", "110", 15).BRPReach.RearDelta; rear > -0.05 || rear < -0.15 {
		t.Errorf("XL SID 110 at 15%% sag rear end %.3f°, want 0.05° to 0.15° ahead of the target", rear)
	}

	// Cockpits: with the saddle short of the target, no stem and spacer stack
	// passes on either size with the SID at 110 mm and 15% sag.
	for _, size := range []string{"L", "XL"} {
		if n := countCockpits(frameCockpits(t, brp, "sklar-pbj", size, base["110"], "15")); n != 0 {
			t.Errorf("%s SID 110 at 15%% sag: %d stacks pass, want none", size, n)
		}
	}
}

// fitTest is one of question 5's saddle fore-aft tests: the tip-to-steerer
// measure Matt wrote down, and where its BRP sits.
type fitTest struct {
	measureMm        float64
	static, dynamic  pose.Point
	staticRailOffset float64 // the rail offset the test's own post would be clamped at
}

// question5Tests returns question 5's BRP for each test, static and dynamic.
// The 460 mm test is the surveyed configuration, so its BRP is the session's
// measured BRP. Each other Drop Best test slides the saddle along its rails by
// the change in the measure, a shorter measure sliding it forward; the rails'
// direction in each load state comes from placing the installed build. The
// 445 mm test swaps in the stock post at the same "12" insertion with the
// saddle at its rearmost marked rail position; it moves BRP by the difference
// between the two posts' placements on the same frame, so the frame chart's
// error cancels.
func question5Tests(t *testing.T) (anchor fitTest, tests []fitTest) {
	t.Helper()
	session := measurements.Fenrir2026_11_30()
	f := newFenrirRear(t)
	place := func(post string, railOffsetMm float64) (static, dynamic pose.Pose) {
		return f.place(post, installedInsertionMm, railOffsetMm)
	}
	const forwardLimitMm = dropBestForwardMm
	modelStatic, modelDynamic := place(dropBestPost, forwardLimitMm)
	anchor = fitTest{460, session.StaticFit.BRP, session.Fit.BRP, forwardLimitMm}
	slide := func(measureMm float64) fitTest {
		forwardMm := anchor.measureMm - measureMm
		return fitTest{
			measureMm:        measureMm,
			static:           anchor.static.Add(pose.Along(modelStatic.Heading(), forwardMm)),
			dynamic:          anchor.dynamic.Add(pose.Along(modelDynamic.Heading(), forwardMm)),
			staticRailOffset: forwardLimitMm - forwardMm,
		}
	}
	stockStatic, stockDynamic := place(stockPost, stockRearmostMm)
	tests = []fitTest{
		{
			measureMm:        445,
			static:           anchor.static.Add(stockStatic.Origin().Sub(modelStatic.Origin())),
			dynamic:          anchor.dynamic.Add(stockDynamic.Origin().Sub(modelDynamic.Origin())),
			staticRailOffset: stockRearmostMm,
		},
		slide(449), slide(450), slide(455), anchor, slide(470),
	}

	// The slide along the rails is the placement code's own: where a slide
	// stays within the rail marks, clamping the saddle there moves BRP the
	// same way.
	for _, test := range tests[1:] {
		if test.staticRailOffset < forwardLimitMm || test.measureMm == 445 {
			continue
		}
		s, d := place(dropBestPost, test.staticRailOffset)
		gotS := s.Origin().Sub(modelStatic.Origin())
		gotD := d.Origin().Sub(modelDynamic.Origin())
		wantS := test.static.Sub(anchor.static)
		wantD := test.dynamic.Sub(anchor.dynamic)
		if gotS.Sub(wantS).Norm() > 1e-6 || gotD.Sub(wantD).Norm() > 1e-6 {
			t.Errorf("%v mm: clamped move static %v dynamic %v, slide %v and %v", test.measureMm, gotS, gotD, wantS, wantD)
		}
	}
	return anchor, tests
}

// TestFrameDecisionFitTests is question 5: the BRP of each saddle fore-aft
// test, static and dynamic, Cartesian and polar.
func TestFrameDecisionFitTests(t *testing.T) {
	anchor, tests := question5Tests(t)
	vertical := map[bool]pose.Heading{
		false: bounds.WorldHeading(bounds.StaticWorld, 90),
		true:  bounds.WorldHeading(bounds.DynamicWorld, 90),
	}
	for _, test := range tests {
		for _, dynamic := range []bool{false, true} {
			p := test.static
			if dynamic {
				p = test.dynamic
			}
			polar := bounds.NewBRPPolar(p)
			t.Logf("%v mm dynamic=%v: (%.1f, %.1f); BRP height %.1f mm, heading %.2f° (%.2f° behind vertical)",
				test.measureMm, dynamic, p.X(), p.Y(), polar.HeightMm, polar.Heading.Deg(), polar.Heading.Sub(vertical[dynamic]))
		}
	}

	// The 460 mm test is the measured BRP.
	if anchor.static.DistanceTo(measurements.Fenrir2026_11_30().StaticFit.BRP) != 0 {
		t.Error("460 mm test is not the measured static BRP")
	}

	// Drop Best tests: each mm shorter on the tape moves BRP 1 mm forward along
	// the rails, and each mm longer 1 mm rearward.
	for _, test := range tests[1:] {
		forward := anchor.measureMm - test.measureMm
		move := test.static.Sub(anchor.static)
		if math.Abs(move.Norm()-math.Abs(forward)) > 1e-9 {
			t.Errorf("%v mm: static move %.3f mm, want %.3f", test.measureMm, move.Norm(), math.Abs(forward))
		}
		if forward != 0 && math.Signbit(move.X()) != math.Signbit(forward) {
			t.Errorf("%v mm: static move %v, want it %s", test.measureMm, move, map[bool]string{true: "forward", false: "rearward"}[forward > 0])
		}
	}

	// 445 mm, the stock post: about 14.5 mm ahead of the measured BRP at
	// practically the same height. The tape had it 15 mm ahead, and the tape
	// line runs within a few degrees of horizontal.
	stock := tests[0]
	move := stock.static.Sub(anchor.static)
	if math.Abs(move.X()-14.45) > 0.05 || math.Abs(move.Y()) > 0.1 {
		t.Errorf("445 mm: static move %v, want about (+14.45, 0)", move)
	}
	if math.Abs(move.X()-15) > 1.5 {
		t.Errorf("445 mm: %.2f mm forward against the tape's 15 mm", move.X())
	}
}

// TestFrameDecisionNarrowing is question 6: narrowing the catalog against
// question 5's ridden landmarks (450 to 470 mm), the 49-scenario uncertainty
// frontier around 460 mm, handling archetypes anchored to the Fenrir, and
// fit-set overlap against the Krampus XL and Seven Custom Rev 2.
func TestFrameDecisionNarrowing(t *testing.T) {
	// Landmarks at the 460 mm BRP height, matching question 5's dynamic
	// headings: 450 (-0.75°), 455 (-0.38°), 460 (0°), 465 (+0.37°), 470 (+0.74°).
	parsed := mustParseCoverage(t, "post="+stockPost+"&scenarios=uncertainty"+
		"&anchor_frame=otso-fenrir-stainless-rear&anchor_size=L&anchor_fork=sid_d1_110_sag15"+
		"&mark_brp_angle_delta=-0.75&mark_brp_angle_delta=-0.38&mark_brp_angle_delta=0"+
		"&mark_brp_angle_delta=0.37&mark_brp_angle_delta=0.74")
	res, err := compare.CompareCoverage(parsed.Request)
	if err != nil {
		t.Fatal(err)
	}
	radius := bounds.NewBRPPolar(*parsed.Request.Scenarios[0].BRP).HeightMm
	degToMm := func(deg pose.Deg) float64 { return float64(deg) * math.Pi / 180 * radius }
	passes := func(r compare.CoverageRow, idx int) bool {
		lm := r.Landmarks[idx]
		return r.BRPReach.InRange && lm.Miss == 0 && lm.HandsPassing > 0
	}

	rows := res.RowsByCoverage()
	var both455_460, through465, sid110_120 []compare.CoverageRow
	frames455_460 := map[string]bool{}
	frames465 := map[string]bool{}
	framesSID110_120 := map[string]bool{}
	type frameSize struct{ frame, size string }
	hasRigid := map[frameSize]bool{}
	hasSID := map[frameSize]bool{}

	var bestMin compare.CoverageRow
	bestMinCount := -1
	var krampus110_15, rev2SID100, seven926f492 *compare.CoverageRow
	rev2MaxRearMm := -1e9
	for i := range rows {
		r := &rows[i]
		minPassed := slices.Min(r.ScenarioPassed)
		if minPassed > bestMinCount {
			bestMin = *r
			bestMinCount = minPassed
		}
		if r.FrameID == "surly-krampus" && r.Size == "XL" && r.ForkID == "sid_d1_110_sag15" {
			krampus110_15 = r
		}
		if r.FrameID == "seven-custom-rev2" && r.ForkID == "sid_d1_100_sag15" {
			rev2SID100 = r
		}
		if r.FrameID == "seven-expedition-926f" && r.Size == "S 63cm" && r.ForkID == "enve_mountain_boost-492x52" {
			seven926f492 = r
		}
		if passes(*r, 1) && passes(*r, 2) {
			both455_460 = append(both455_460, *r)
			frames455_460[r.FrameID] = true
			fs := frameSize{r.FrameID, r.Size}
			if r.Rigid {
				hasRigid[fs] = true
			} else if strings.HasPrefix(r.ForkID, "sid_d1_") {
				hasSID[fs] = true
			}
			if r.FrameID == "seven-custom-rev2" {
				if mm := degToMm(r.BRPReach.RearDelta); mm > rev2MaxRearMm {
					rev2MaxRearMm = mm
				}
			}
			if passes(*r, 3) {
				through465 = append(through465, *r)
				frames465[r.FrameID] = true
			}
			if strings.HasPrefix(r.ForkID, "sid_d1_110") || strings.HasPrefix(r.ForkID, "sid_d1_120") {
				sid110_120 = append(sid110_120, *r)
				framesSID110_120[r.FrameID] = true
			}
		}
	}

	t.Logf("455+460 mm: %d builds across %v", len(both455_460), slices.Sorted(maps.Keys(frames455_460)))
	t.Logf("455+460+465 mm: %d builds across %v", len(through465), slices.Sorted(maps.Keys(frames465)))
	t.Logf("455+460 mm with SID 110/120: %d builds across %v", len(sid110_120), slices.Sorted(maps.Keys(framesSID110_120)))
	t.Logf("highest worst-case coverage: %s %s %s (min %d, nom %d)", bestMin.FrameID, bestMin.Size, bestMin.ForkID, bestMinCount, bestMin.ScenarioPassed[0])

	// Constraint funnel.
	want455_460 := []string{"salsa-fargo", "seven-custom-rev2", "seven-expedition-926d", "seven-expedition-926f", "surly-ecr", "surly-krampus"}
	if got := slices.Sorted(maps.Keys(frames455_460)); !slices.Equal(got, want455_460) || len(both455_460) != 54 {
		t.Errorf("455+460 mm: %d builds across %v, want 54 builds across %v", len(both455_460), got, want455_460)
	}
	want465 := []string{"seven-expedition-926d", "seven-expedition-926f", "surly-krampus"}
	if got := slices.Sorted(maps.Keys(frames465)); !slices.Equal(got, want465) || len(through465) != 27 {
		t.Errorf("455+460+465 mm: %d builds across %v, want 27 builds across %v", len(through465), got, want465)
	}
	if got := slices.Sorted(maps.Keys(framesSID110_120)); !slices.Equal(got, []string{"surly-krampus"}) || len(sid110_120) != 3 {
		t.Errorf("SID 110/120 covering 455+460 mm: %d builds across %v, want 3 builds on surly-krampus only", len(sid110_120), got)
	}

	// Only Krampus XL and Seven 926d cover 455+460 mm with both rigid and SID forks.
	bothForkTypes := map[string]bool{}
	for fs := range hasRigid {
		if hasSID[fs] {
			bothForkTypes[fs.frame] = true
		}
	}
	if got := slices.Sorted(maps.Keys(bothForkTypes)); !slices.Equal(got, []string{"seven-expedition-926d", "surly-krampus"}) {
		t.Errorf("frames covering 455+460 mm on both rigid and SID forks: %v, want [seven-expedition-926d surly-krampus]", got)
	}

	// Uncertainty frontier leader: Krampus XL with Matt's SID 110 at 15% sag.
	if krampus110_15 == nil || seven926f492 == nil || rev2SID100 == nil {
		t.Fatal("missing expected builds in coverage result")
	}
	if bestMin.FrameID != "surly-krampus" || bestMin.Size != "XL" || bestMin.ForkID != "sid_d1_110_sag15" {
		t.Errorf("highest worst-case build = %s %s %s, want surly-krampus XL sid_d1_110_sag15", bestMin.FrameID, bestMin.Size, bestMin.ForkID)
	}
	if len(krampus110_15.DominatedBy) != 0 {
		t.Errorf("Krampus XL SID 110 15%% dominated by %v, want on frontier", krampus110_15.DominatedBy)
	}
	if len(seven926f492.DominatedBy) != 0 || slices.Min(seven926f492.ScenarioPassed) >= bestMinCount {
		t.Errorf("Seven 926f S 63cm ENVE 492: dominated=%v min=%d, want on frontier below Krampus %d",
			seven926f492.DominatedBy, slices.Min(seven926f492.ScenarioPassed), bestMinCount)
	}

	// Seven Custom Rev 2 with SID 100 at 15% misses 460 mm, and its rigid
	// builds leave under 2 mm behind 460 mm.
	if passes(*rev2SID100, 2) {
		t.Error("Seven Custom Rev 2 SID 100 15% reaches 460 mm, want it short")
	}
	if rev2MaxRearMm >= 2.0 {
		t.Errorf("Seven Custom Rev 2 max rearward margin behind 460 mm = %.1f mm, want < 2 mm", rev2MaxRearMm)
	}

	// Anchor-and-delta overlap at 460 mm.
	krampusAnchor := mustParseCoverage(t, "post="+stockPost+
		"&anchor_frame=surly-krampus&anchor_size=XL&anchor_fork=sid_d1_110_sag20&order=anchor_overlap")
	krampusRes, err := compare.CompareCoverage(krampusAnchor.Request)
	if err != nil {
		t.Fatal(err)
	}
	var ecrXL *compare.CoverageRow
	for _, r := range krampusRes.RowsByCoverage() {
		if r.FrameID == "surly-ecr" && r.Size == "XL" && r.ForkID == "surly_ecr_468" {
			ecrXL = &r
			break
		}
	}
	if ecrXL == nil || ecrXL.AnchorOverlap == nil || ecrXL.AnchorOverlap.AnchorOnly != 0 || ecrXL.AnchorOverlap.BuildOnly != 0 {
		t.Errorf("ECR XL vs Krampus XL SID 110 20%% overlap = %+v, want identical fit sets", ecrXL)
	}

	rev2Anchor := mustParseCoverage(t, "post="+stockPost+
		"&anchor_frame=seven-custom-rev2&anchor_size=Custom&anchor_fork=sid_d1_100_sag15&order=anchor_overlap")
	rev2Res, err := compare.CompareCoverage(rev2Anchor.Request)
	if err != nil {
		t.Fatal(err)
	}
	var krampus100_20 *compare.CoverageRow
	for _, r := range rev2Res.RowsByCoverage() {
		if r.FrameID == "surly-krampus" && r.Size == "XL" && r.ForkID == "sid_d1_100_sag20" {
			krampus100_20 = &r
			break
		}
	}
	if krampus100_20 == nil || krampus100_20.AnchorOverlap == nil || krampus100_20.AnchorOverlap.AnchorOnly != 0 || krampus100_20.AnchorOverlap.BuildOnly <= 0 {
		t.Errorf("Krampus XL SID 100 20%% vs Seven Rev 2 SID 100 15%% overlap = %+v, want strict superset", krampus100_20)
	}
}
