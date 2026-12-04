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
and compatible fork. Prints indented JSON with the most fits first. The
query is URL-encoded and may start with "?".

Query keys:
  top_per_frame, top       caps per frame and overall (both default to 0, keep all)
  post                    seatpost ID
  brp_x, brp_y, brp        BRP coordinates (a pair overrides brp=off)
  grip_x, grip_y, grip     HandGrip coordinates (a pair overrides grip=off)

Both targets are required and default to the Fenrir fit. Coordinates use mm
from BB (+X forward, +Y up).
All builds tied for the most fits are kept, so top=1 can return multiple builds.
Pass a build's bike_query to bikegeo bike to fit it.

Examples:
  bikegeo coverage
  bikegeo coverage 'top=10&post=setback_25'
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
