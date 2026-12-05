// The coverage command evaluates fit freedom around a rider's nominal target.

package main

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/cliout"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/query"
)

const coverageUsage = `Usage: bikegeo coverage [query]

Counts passing fits around the nominal target for each catalog frame, size,
and compatible fork. Prints indented JSON. The query is URL-encoded and may
start with "?".

Query keys (each key has one role):
  Filter (Different filter keys combine with AND; repeats of one key with OR):
    fork                    all (default), rigid, suspension, suspension travel in mm,
                            catalog model ID, or variant ID. Repeat to keep any match.
  Setting (changes how every build is fitted):
    post                    seatpost ID
    brp_x, brp_y, brp       BRP coordinates (a pair overrides brp=off)
    grip_x, grip_y, grip    HandGrip coordinates (a pair overrides grip=off)
  Reference (adds figures without adding, removing or reordering builds):
    anchor_frame            reference frame ID (supply all three anchor keys together)
    anchor_size             size on the reference frame
    anchor_fork             fork_id from a coverage build on the reference frame
    mark_brp_angle_delta    landmark in degrees at the target's BRP height.
                            Repeat with distinct finite values. Positive moves
                            BRP counter-clockwise, rearward and lower.
  Order (sorts the builds before the caps apply):
    order                   coverage (default): most fits (fit_count) first
                            anchor_overlap: most fits shared with the anchor
                            (overlap.shared) first; needs an anchor
  Limit (cuts the ordered list):
    top_per_frame, top      caps per frame and overall (both default to 0, keep all)

Both targets are required and default to the Fenrir fit. Coordinates use mm
from BB (+X forward, +Y up). Each fork sits at its own seated sag.

Output:
  target                   brp_height_mm and brp_angle_deg, measured from BB
                           with 0° forward and positive counter-clockwise
  fit_total                fits sampled around the target for every build
  row_count                builds selected by the filter, before the caps
  anchor                   full build readout for the reference, always reported
                           when anchored regardless of filter or caps
  builds[].fork            travel_mm, sag_pct, rigid, a2c_mm and offset_mm;
                           axle-to-crown is dynamic, at the fork's seated sag
  builds[].handling        dynamic trail_mm, leveled bb_drop_mm,
                           horizontal rear_center_mm and wheelbase_mm
  builds[].brp_reach       in_range: front_delta_deg and rear_delta_deg at the
                           target BRP height, plus hands_short stretches sampled
                           at each tenth of a degree and both exact ends;
                           height_miss: brp_height_miss_mm, target minus nearest
  builds[].landmarks       requested brp_angle_delta_deg values in query order;
                           reachable: hands_passing in the hand neighborhood;
                           out_of_range: miss_deg, landmark minus nearer end;
                           height_miss: the target BRP height is out of reach
  builds[].fit_count       sampled fits the build reaches
  builds[].bike_query      query that rebuilds the build in bikegeo bike
  builds[].overlap         with an anchor: anchor_only, build_only and shared,
                           the fits only the anchor, only the build, or both reach
  builds[].handling_vs_anchor
                           with an anchor: each handling value as build minus anchor

Ordering and anchor rules:
  Under order=coverage, all builds tied for the most fits are kept,
  so top=1 can return multiple builds.
  Under order=anchor_overlap, builds sharing equally many fits sort most fits
  first, and the caps apply uniformly in that order. Shared plus anchor-only
  fits always equal the anchor's fit_count, so this is also fewest anchor-only
  fits first.
  The anchor is a reference reported in anchor.
  It appears in builds only when the filter selects it (and the caps keep it),
  as an ordinary row with anchor_only 0 taking a cap slot by its position.

Examples:
  bikegeo coverage
  bikegeo coverage 'top=10&post=setback_25'
  bikegeo coverage 'mark_brp_angle_delta=-0.5&mark_brp_angle_delta=1'
  bikegeo coverage 'fork=rigid&fork=110'
  bikegeo coverage 'anchor_frame=otso-fenrir-stainless&anchor_size=L&anchor_fork=sid_d1_100_sag20&order=anchor_overlap&top=10'
`

func runCoverage(compareFrames func() []compare.Frame, args []string, stdout, stderr *cliout.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		stdout.Print(coverageUsage)
		return 0
	}
	if len(args) > 1 {
		stderr.Println("Usage: bikegeo coverage [query]")
		return 2
	}
	raw := ""
	if len(args) == 1 {
		raw = strings.TrimPrefix(args[0], "?")
	}
	values, err := url.ParseQuery(raw)
	if err != nil {
		stderr.Printf("Error: invalid query: %v\n", err)
		return 2
	}
	parsed, err := query.ParseCoverage(values)
	if err != nil {
		stderr.Printf("Error: %v\n", err)
		if _, ok := errors.AsType[*query.InputError](err); ok {
			return 2
		}
		return 1
	}
	parsed.Request.Frames = compareFrames()
	result, err := compare.CompareCoverage(parsed.Request)
	if err != nil {
		stderr.Printf("Error: %v\n", err)
		if input, ok := errors.AsType[*bounds.InputError](err); ok &&
			(input.Field == bounds.InputFitTargetBRP || input.Field == bounds.InputFitTargetGrip) {
			return 2
		}
		return 1
	}

	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(parsed.ResolveResult(result)); err != nil {
		stderr.Printf("Error: encode JSON: %v\n", err)
		return 1
	}
	return 0
}
