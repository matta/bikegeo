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

Query keys:
  top_per_frame, top       caps per frame and overall (both default to 0, keep all)
  post                    seatpost ID
  fork                    all (default), rigid, suspension, suspension travel in mm,
                          catalog model ID, or variant ID. Repeat to keep any match.
  brp_x, brp_y, brp        BRP coordinates (a pair overrides brp=off)
  grip_x, grip_y, grip     HandGrip coordinates (a pair overrides grip=off)
  anchor_frame            reference frame ID (supply all three anchor keys together)
  anchor_size             size on the reference frame
  anchor_fork             fork_id from a coverage build on the reference frame

Both targets are required and default to the Fenrir fit. Coordinates use mm
from BB (+X forward, +Y up). Each fork sits at its own seated sag.

Output:
  fit_total                fits sampled around the target for every build
  row_count                builds covered before the caps
  anchor                   the anchor's frame_id, size, fork_id and fit_count
  builds[].fit_count       sampled fits the build reaches
  builds[].bike_query      query that rebuilds the build in bikegeo bike
  builds[].overlap         with an anchor: anchor_only, build_only and shared,
                           the fits only the anchor, only the build, or both reach

Without an anchor, most fits sort first. All builds tied for the most fits
are kept, so top=1 can return multiple builds.
With an anchor, fewest anchor-only fits sort first, with the unanchored order
breaking ties, and the caps apply in that order. The anchor stays in the list
even when its fork falls outside the filter. It takes a cap slot only when
its position falls within the caps.

Examples:
  bikegeo coverage
  bikegeo coverage 'top=10&post=setback_25'
  bikegeo coverage 'fork=rigid&fork=110'
  bikegeo coverage 'anchor_frame=otso-fenrir-stainless&anchor_size=L&anchor_fork=sid_d1_100_sag20&top=10'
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
