// Command narrowing runs the frame-decision narrowing analysis from
// docs/FRAME_DECISION.md section 6: constraint funnel over Matt's ridden
// landmarks, uncertainty Pareto frontier, multi-fork versatility, handling
// summary anchored to the Fenrir, and fit-set overlap against reference builds.
package main

import (
	"cmp"
	"flag"
	"fmt"
	"io"
	"maps"
	"math"
	"net/url"
	"os"
	"slices"
	"strings"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/cliout"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
)

const (
	defaultPost      = "redshift_shockstop_pro"
	defaultScenarios = "uncertainty"
	// gripOvalQuery is the grip oval setting every coverage query here submits.
	gripOvalQuery = "grip_oval_minor=10&grip_oval_major=20&grip_oval_heading=60"
)

// krampusAnchorSagPct is the seated sag of the Krampus reference build, above
// the value the other queries submit for its fork.
const krampusAnchorSagPct = 20

// sagQuery is the seated sag setting a coverage query here submits: the entry
// value of every suspension fork, except as override replaces it.
func sagQuery(override map[string]float64) string {
	v := url.Values{}
	for _, raw := range query.EntryValues()[query.SagKey] {
		id, _, _ := strings.Cut(raw, ":")
		if pct, ok := override[id]; ok {
			raw = query.SagValue(id, pct)
		}
		v.Add(query.SagKey, raw)
	}
	return v.Encode()
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	out, errOut := cliout.New(stdout), cliout.New(stderr)
	if err := narrow(args, out, errOut); err != nil {
		errOut.Printf("narrowing: %v\n", err)
		return cliout.ExitCode(1, out, errOut)
	}
	return cliout.ExitCode(0, out, errOut)
}

func narrow(args []string, out, errOut *cliout.Writer) error {
	flags := flag.NewFlagSet("narrowing", flag.ContinueOnError)
	flags.SetOutput(errOut)
	post := flags.String("post", defaultPost, "seatpost ID")
	scenarios := flags.String("scenarios", defaultScenarios, "coverage scenarios: uncertainty or nominal")
	if err := flags.Parse(args); err != nil {
		return err
	}

	// Landmarks at the 460 mm BRP height, matching question 5's dynamic
	// headings: 450 (-0.75°), 455 (-0.38°), 460 (0°), 465 (+0.37°), 470 (+0.74°).
	mainQuery := "post=" + url.QueryEscape(*post) +
		"&scenarios=" + url.QueryEscape(*scenarios) +
		"&" + gripOvalQuery + "&" + sagQuery(nil) +
		"&anchor_frame=otso-fenrir-stainless-rear&anchor_size=L&anchor_fork=sid_d1_110" +
		"&mark_brp_angle_delta=-0.75&mark_brp_angle_delta=-0.38&mark_brp_angle_delta=0" +
		"&mark_brp_angle_delta=0.37&mark_brp_angle_delta=0.74"
	parsed, result, err := runCoverage(mainQuery)
	if err != nil {
		return err
	}

	targetPolar := bounds.NewBRPPolar(*parsed.Request.Scenarios[0].BRP)
	brpHeightMm := targetPolar.HeightMm
	rows := result.RowsByCoverage()
	fenrir := result.Anchor

	out.Printf("Target: BRP height %.2f mm, heading %.3f deg, sampled fits %d, scenarios %d\n",
		brpHeightMm, targetPolar.Heading.Deg(), result.FitTotal, len(parsed.Request.Scenarios))
	out.Printf("Fenrir anchor (%s %s %s): trail %.1f, bb_drop %.1f, rc %.1f, wb %.1f\n\n",
		fenrir.FrameID, fenrir.Size, fenrir.ForkID,
		fenrir.TrailMm, fenrir.BbDropMm, fenrir.RearCenterMm, fenrir.WheelbaseMm)

	both455And460 := printFunnel(out, rows)
	printFrontier(out, rows, fenrir, targetPolar)
	printVersatility(out, both455And460, targetPolar)
	printHandlingSummary(out, both455And460, fenrir, targetPolar)

	for _, anchor := range []struct {
		label, frame, size, fork string
		sag                      map[string]float64
	}{
		{"Krampus XL (sid_d1_110, 20% sag)", "surly-krampus", "XL", "sid_d1_110", map[string]float64{"sid_d1_110": krampusAnchorSagPct}},
		{"Seven Rev 2 (sid_d1_100, 15% sag)", "seven-custom-rev2", "Custom", "sid_d1_100", nil},
	} {
		overlapQuery := "post=" + url.QueryEscape(*post) +
			"&anchor_frame=" + url.QueryEscape(anchor.frame) +
			"&anchor_size=" + url.QueryEscape(anchor.size) +
			"&anchor_fork=" + url.QueryEscape(anchor.fork) +
			"&order=anchor_overlap&" + gripOvalQuery + "&" + sagQuery(anchor.sag)
		overlapParsed, overlapResult, err := runCoverage(overlapQuery)
		if err != nil {
			return err
		}
		printOverlap(out, anchor.label, overlapParsed.ResolveResult(overlapResult))
	}
	return nil
}

func runCoverage(rawQuery string) (query.Coverage, compare.CoverageResult, error) {
	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		return query.Coverage{}, compare.CoverageResult{}, err
	}
	parsed, err := query.ParseCoverage(values)
	if err != nil {
		return query.Coverage{}, compare.CoverageResult{}, err
	}
	result, err := compare.CompareCoverage(parsed.Request)
	if err != nil {
		return query.Coverage{}, compare.CoverageResult{}, err
	}
	return parsed, result, nil
}

func landmarkPasses(row compare.CoverageRow, index int) bool {
	landmark := row.Landmarks[index]
	return row.BRPReach.InRange && landmark.Miss == 0 && landmark.HandsPassing > 0
}

// travelMm returns the signed distance along the BRP circle from target to the
// point turned by deltaDeg (chord and arc match within 0.001 mm over a few degrees).
func travelMm(target bounds.BRPPolar, deltaDeg pose.Deg) float64 {
	moved := target
	moved.Heading = moved.Heading.Turn(deltaDeg)
	return math.Copysign(target.Point().DistanceTo(moved.Point()), float64(deltaDeg))
}

func printFunnel(out *cliout.Writer, rows []compare.CoverageRow) []compare.CoverageRow {
	out.Println("=== 1. CONSTRAINT FUNNEL ===")
	steps := []struct {
		label string
		keep  func(compare.CoverageRow) bool
	}{
		{"All catalog builds", func(compare.CoverageRow) bool { return true }},
		{"Reaches 455 mm (-0.38 deg)", func(row compare.CoverageRow) bool { return landmarkPasses(row, 1) }},
		{"Reaches 460 mm (0.00 deg)", func(row compare.CoverageRow) bool { return landmarkPasses(row, 2) }},
		{"Covers 455 AND 460 mm", func(row compare.CoverageRow) bool { return landmarkPasses(row, 1) && landmarkPasses(row, 2) }},
		{"Also reaches 465 mm (+0.37 deg)", func(row compare.CoverageRow) bool {
			return landmarkPasses(row, 1) && landmarkPasses(row, 2) && landmarkPasses(row, 3)
		}},
		{"Also reaches 470 mm (+0.74 deg)", func(row compare.CoverageRow) bool {
			return landmarkPasses(row, 1) && landmarkPasses(row, 2) && landmarkPasses(row, 4)
		}},
	}
	var previousFrames map[string]bool
	var both455And460 []compare.CoverageRow
	for _, step := range steps {
		kept := filterRows(rows, step.keep)
		if step.label == "Covers 455 AND 460 mm" {
			both455And460 = kept
		}
		frames := uniqueFrames(kept)
		out.Printf("- %s: %d builds, %d frames %v\n", step.label, len(kept), len(frames), slices.Sorted(maps.Keys(frames)))
		if previousFrames != nil {
			var dropped []string
			for frame := range previousFrames {
				if !frames[frame] {
					dropped = append(dropped, frame)
				}
			}
			slices.Sort(dropped)
			if len(dropped) > 0 {
				out.Printf("  dropped: %v\n", dropped)
			}
		}
		previousFrames = frames
	}

	out.Println("\n--- Fork filters on 455+460 mm survivors ---")
	forkFilters := []struct {
		label string
		keep  func(compare.CoverageRow) bool
	}{
		{"Any suspension fork", func(row compare.CoverageRow) bool { return !row.Rigid }},
		{"Any SID D1 (100/110/120)", func(row compare.CoverageRow) bool { return strings.HasPrefix(row.ForkID, "sid_d1_") }},
		{"SID D1 110 or 120 mm", func(row compare.CoverageRow) bool {
			return strings.HasPrefix(row.ForkID, "sid_d1_110") || strings.HasPrefix(row.ForkID, "sid_d1_120")
		}},
		{"Rigid fork", func(row compare.CoverageRow) bool { return row.Rigid }},
	}
	for _, filter := range forkFilters {
		kept := filterRows(both455And460, filter.keep)
		frames := uniqueFrames(kept)
		out.Printf("- %s: %d builds, %d frames %v\n", filter.label, len(kept), len(frames), slices.Sorted(maps.Keys(frames)))
	}
	out.Println()
	return both455And460
}

func printFrontier(out *cliout.Writer, rows []compare.CoverageRow, fenrir *compare.CoverageRow, target bounds.BRPPolar) {
	out.Println("=== 2. PARETO FRONTIER (sorted by worst-case min_fits) ===")
	var frontier []compare.CoverageRow
	for _, row := range rows {
		if len(row.DominatedBy) == 0 {
			frontier = append(frontier, row)
		}
	}
	slices.SortStableFunc(frontier, func(first, second compare.CoverageRow) int {
		if order := cmp.Compare(slices.Min(second.ScenarioPassed), slices.Min(first.ScenarioPassed)); order != 0 {
			return order
		}
		return cmp.Compare(second.ScenarioPassed[0], first.ScenarioPassed[0])
	})
	out.Printf("Frontier count: %d builds across %d frames\n", len(frontier), len(uniqueFrames(frontier)))
	for _, row := range frontier {
		minFits, maxFits := slices.Min(row.ScenarioPassed), slices.Max(row.ScenarioPassed)
		rearMm := travelMm(target, row.BRPReach.RearDelta)
		frontMm := travelMm(target, -row.BRPReach.FrontDelta)
		out.Printf("  %-24s %-7s %-30s | min=%6d nom=%6d max=%6d | behind460=%5.1fmm ahead460=%5.1fmm | lms=%s | trail=%.1f(%+.1f) bb=%.1f(%+.1f) rc=%.1f(%+.1f) wb=%.1f(%+.1f)\n",
			row.FrameID, row.Size, row.ForkID,
			minFits, row.ScenarioPassed[0], maxFits,
			rearMm, frontMm, landmarkMask(row),
			row.TrailMm, row.TrailMm-fenrir.TrailMm,
			row.BbDropMm, row.BbDropMm-fenrir.BbDropMm,
			row.RearCenterMm, row.RearCenterMm-fenrir.RearCenterMm,
			row.WheelbaseMm, row.WheelbaseMm-fenrir.WheelbaseMm)
	}
	out.Println()
}

func printVersatility(out *cliout.Writer, survivors []compare.CoverageRow, target bounds.BRPPolar) {
	out.Println("=== 3. FRAME+SIZE MULTI-FORK VERSATILITY (455+460 mm) ===")
	type frameSize struct{ frame, size string }
	grouped := map[frameSize][]compare.CoverageRow{}
	for _, row := range survivors {
		key := frameSize{row.FrameID, row.Size}
		grouped[key] = append(grouped[key], row)
	}
	keys := slices.Collect(maps.Keys(grouped))
	slices.SortFunc(keys, func(first, second frameSize) int {
		if order := cmp.Compare(first.frame, second.frame); order != 0 {
			return order
		}
		return cmp.Compare(first.size, second.size)
	})
	for _, key := range keys {
		group := grouped[key]
		var rigids, suspensions, sids []string
		bestMin := -1
		maxRearMm := -math.MaxFloat64
		for _, row := range group {
			if row.Rigid {
				rigids = append(rigids, row.ForkID)
			} else {
				suspensions = append(suspensions, row.ForkID)
				if strings.HasPrefix(row.ForkID, "sid_d1_") {
					sids = append(sids, row.ForkID)
				}
			}
			if minFits := slices.Min(row.ScenarioPassed); minFits > bestMin {
				bestMin = minFits
			}
			if rearMm := travelMm(target, row.BRPReach.RearDelta); rearMm > maxRearMm {
				maxRearMm = rearMm
			}
		}
		out.Printf("  %-24s %-7s: %d rigid, %d susp (SIDs: %v) | best min_fits=%d, max behind460=%.1fmm\n",
			key.frame, key.size, len(rigids), len(suspensions), sids, bestMin, maxRearMm)
		if len(rigids) > 0 && len(suspensions) > 0 {
			out.Printf("    BOTH rigid & susp! rigid=%v susp=%v\n", rigids, suspensions)
		}
	}
	out.Println()
}

func printHandlingSummary(out *cliout.Writer, survivors []compare.CoverageRow, fenrir *compare.CoverageRow, target bounds.BRPPolar) {
	out.Println("=== 4. HANDLING SUMMARY BY FRAME (455+460 mm survivors, deltas vs Fenrir) ===")
	grouped := map[string][]compare.CoverageRow{}
	for _, row := range survivors {
		grouped[row.FrameID] = append(grouped[row.FrameID], row)
	}
	for _, frameID := range slices.Sorted(maps.Keys(grouped)) {
		group := grouped[frameID]
		out.Printf("  %-24s (%2d builds): trail=%s (%s), bb_drop=%s (%s), rc=%s (%s), wb=%s (%s) | behind460=%s mm | min_fits=%d..%d\n",
			frameID, len(group),
			floatRange(group, func(r compare.CoverageRow) float64 { return r.TrailMm }, false),
			floatRange(group, func(r compare.CoverageRow) float64 { return r.TrailMm - fenrir.TrailMm }, true),
			floatRange(group, func(r compare.CoverageRow) float64 { return r.BbDropMm }, false),
			floatRange(group, func(r compare.CoverageRow) float64 { return r.BbDropMm - fenrir.BbDropMm }, true),
			floatRange(group, func(r compare.CoverageRow) float64 { return r.RearCenterMm }, false),
			floatRange(group, func(r compare.CoverageRow) float64 { return r.RearCenterMm - fenrir.RearCenterMm }, true),
			floatRange(group, func(r compare.CoverageRow) float64 { return r.WheelbaseMm }, false),
			floatRange(group, func(r compare.CoverageRow) float64 { return r.WheelbaseMm - fenrir.WheelbaseMm }, true),
			floatRange(group, func(r compare.CoverageRow) float64 { return travelMm(target, r.BRPReach.RearDelta) }, false),
			minOf(group, func(r compare.CoverageRow) int { return slices.Min(r.ScenarioPassed) }),
			maxOf(group, func(r compare.CoverageRow) int { return slices.Min(r.ScenarioPassed) }))
	}
	out.Println()
}

func printOverlap(out *cliout.Writer, label string, result query.CoverageResult) {
	out.Printf("=== 5. ANCHOR OVERLAP VS %s AT 460 MM ===\n", label)
	out.Printf("Anchor: %s %s %s fits=%d\n", result.Anchor.FrameID, result.Anchor.Size, result.Anchor.ForkID, result.Anchor.FitCount)
	seen := map[string]bool{}
	for _, build := range result.Builds {
		if seen[build.FrameID] {
			continue
		}
		seen[build.FrameID] = true
		overlap := build.Overlap
		delta := build.HandlingVsAnchor
		out.Printf("  %-24s %-7s %-30s: fits=%6d | shared=%6d anchor_only=%6d build_only=%6d | vs anchor: trail%+.1f bb%+.1f rc%+.1f wb%+.1f\n",
			build.FrameID, build.Size, build.ForkID,
			build.FitCount, overlap.Shared, overlap.AnchorOnly, overlap.BuildOnly,
			delta.TrailMm, delta.BbDropMm, delta.RearCenterMm, delta.WheelbaseMm)
		if len(seen) >= 10 {
			break
		}
	}
	out.Println()
}

func filterRows(rows []compare.CoverageRow, keep func(compare.CoverageRow) bool) []compare.CoverageRow {
	var kept []compare.CoverageRow
	for _, row := range rows {
		if keep(row) {
			kept = append(kept, row)
		}
	}
	return kept
}

func uniqueFrames(rows []compare.CoverageRow) map[string]bool {
	frames := map[string]bool{}
	for _, row := range rows {
		frames[row.FrameID] = true
	}
	return frames
}

func landmarkMask(row compare.CoverageRow) string {
	labels := [5]byte{'0', '5', '6', '5', '7'}
	var mask [5]byte
	for index := range labels {
		if landmarkPasses(row, index) {
			mask[index] = labels[index]
		} else {
			mask[index] = '.'
		}
	}
	return string(mask[:])
}

func floatRange(rows []compare.CoverageRow, value func(compare.CoverageRow) float64, signed bool) string {
	low, high := math.MaxFloat64, -math.MaxFloat64
	for _, row := range rows {
		current := value(row)
		low = min(low, current)
		high = max(high, current)
	}
	if signed {
		return fmt.Sprintf("%+.1f..%+.1f", low, high)
	}
	return fmt.Sprintf("%.1f..%.1f", low, high)
}

func minOf(rows []compare.CoverageRow, value func(compare.CoverageRow) int) int {
	low := value(rows[0])
	for _, row := range rows[1:] {
		low = min(low, value(row))
	}
	return low
}

func maxOf(rows []compare.CoverageRow, value func(compare.CoverageRow) int) int {
	high := value(rows[0])
	for _, row := range rows[1:] {
		high = max(high, value(row))
	}
	return high
}
