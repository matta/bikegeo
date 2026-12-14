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
    grip_oval_minor, grip_oval_major, grip_oval_heading
                            required: the HandGrip oval's semi-axes in mm and
                            its major axis's heading in degrees
    sag                     <fork id>:<seated sag percent>, repeated: required
                            for each suspension fork the filter keeps and for
                            the anchor's; any other fork is an error
    scenarios               nominal (default) or uncertainty: also cover every
                            build at the target shifted within the recorded
                            measurement uncertainty
  Reference (adds figures without adding, removing or reordering builds):
    anchor_frame            reference frame ID (supply all three anchor keys together)
    anchor_size             size on the reference frame
    anchor_fork             fork_id from a coverage build on the reference frame
    mark_brp_angle_delta    landmark in degrees at the target's BRP height.
                            Repeat with distinct finite values. Positive moves
                            BRP counter-clockwise, rearward and lower.
  Order (sorts the builds before the caps apply):
    order                   coverage (default): most fits (fit_count) first,
                            with frontier builds before the rest
                            anchor_overlap: most fits shared with the anchor
                            (overlap.shared) first; needs an anchor
  Limit (cuts the ordered list):
    top_per_frame, top      caps per frame and overall (both default to 0, keep all)

Both targets are required and default to the Fenrir fit. Coordinates use mm
from BB (+X forward, +Y up). Each suspension fork sits at its sag setting.

scenarios=uncertainty covers 49 targets: the given one, then single coordinate
shifts and box corners at 1 and 2 standard deviations of the uncertainty
recorded for the Fenrir fit measurement, whatever target the query gives. They
model how far off the measured position may be, not where the rider might move
the saddle; brp_reach and mark_brp_angle_delta answer that. No key changes the
box. It is much slower than a nominal query; a fork filter narrows it.

Output:
  target                   brp_height_mm and brp_angle_deg, measured from BB
                           with 0° forward and positive counter-clockwise
  fit_total                fits sampled around the target for every build
  row_count                builds selected by the filter, before the caps
  anchor                   full build readout for the reference, always reported
                           when anchored regardless of filter or caps; with
                           scenarios=uncertainty it has the fit range and no
                           frontier
  builds[].fork            travel_mm, sag_pct, rigid, a2c_mm and offset_mm;
                           axle-to-crown is dynamic, at the fork's sag setting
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
  builds[].min_fit_count, max_fit_count
                           with scenarios=uncertainty: fewest and most fits the
                           build reaches across the 49 targets; every other
                           figure holds at the given target
  builds[].frontier        with scenarios=uncertainty: on_frontier when no other
                           selected build reaches at least as many fits at every
                           target and more at one; beaten: beaten_by lists the
                           frontier builds that do (frame_id, size, fork_id),
                           in frontier order, even if the caps cut them
  builds[].bike_query      query that rebuilds the build in bikegeo bike
  builds[].overlap         with an anchor: anchor_only, build_only and shared,
                           the fits only the anchor, only the build, or both reach
  builds[].handling_vs_anchor
                           with an anchor: each handling value as build minus anchor

Ordering and anchor rules:
  Under order=coverage, frontier builds come first, then the rest, each by most
  fits at the given target, and the caps never cut the frontier. At that target
  alone the frontier is all builds tied for the most fits, so
  top=1 can return multiple builds. With scenarios=uncertainty, top=1 returns
  exactly the frontier.
  Under order=anchor_overlap, builds sharing equally many fits sort most fits
  first, and the caps apply uniformly in that order. Shared plus anchor-only
  fits always equal the anchor's fit_count, so this is also fewest anchor-only
  fits first.
  The anchor is a reference reported in anchor.
  It appears in builds only when the filter selects it (and the caps keep it),
  as an ordinary row with anchor_only 0 taking a cap slot by its position.

Examples (SAGS is every suspension fork's sag, set in the shell as below):
  SAGS='sag=sid_d1_100:15&sag=sid_d1_110:15&sag=sid_d1_120:20&sag=fox34_sl_120:20&sag=pike_120:20&sag=fox34_120-534x44:20&sag=fox34_120-534x51:20&sag=fox36_sl_120:20&sag=fox34_sl_130:25&sag=fox34_130-544x44:25&sag=fox34_130-544x51:25&sag=fox36_sl_130:25'
  bikegeo coverage "grip_oval_minor=10&grip_oval_major=20&grip_oval_heading=60&$SAGS"
  bikegeo coverage "top=10&post=setback_25&grip_oval_minor=10&grip_oval_major=20&grip_oval_heading=60&$SAGS"
  bikegeo coverage "mark_brp_angle_delta=-0.5&mark_brp_angle_delta=1&grip_oval_minor=10&grip_oval_major=20&grip_oval_heading=60&$SAGS"
  bikegeo coverage 'fork=rigid&fork=110&sag=sid_d1_110:15&grip_oval_minor=10&grip_oval_major=20&grip_oval_heading=60'
  bikegeo coverage 'scenarios=uncertainty&fork=rigid&top=1&grip_oval_minor=10&grip_oval_major=20&grip_oval_heading=60'
  bikegeo coverage "anchor_frame=otso-fenrir-stainless&anchor_size=L&anchor_fork=sid_d1_100&order=anchor_overlap&top=10&grip_oval_minor=10&grip_oval_major=20&grip_oval_heading=60&$SAGS"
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
