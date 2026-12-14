// The bikegeo entry point dispatches catalog queries and starts the local web app.

package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/cliout"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/web"
)

const usage = `Usage:
  bikegeo serve [--port N] [--open]
  bikegeo compare [query | file | -]
  bikegeo coverage [query | file | -]
  bikegeo bike [query]
`

const compareUsage = `Usage: bikegeo compare [query | file | -]

Ranks every size and compatible fork of every catalog frame for the compare
query and prints indented JSON. The query is a TOML file, "-" to read TOML from
stdin, or a URL-encoded dotted query (any argument containing "="; a leading
"?" is ignored). To refine one bike's size, fork, sag, or rail pitch, use
bikegeo bike.

Fields (dotted query keys; TOML tables nest the same paths):
  build.seatpost                        required: seatpost ID
  target.brp.x_mm, target.brp.y_mm      required: BRP target
  target.grip.x_mm, target.grip.y_mm    required: HandGrip target
  settings.grip_oval.semi_minor_mm, settings.grip_oval.semi_major_mm,
  settings.grip_oval.major_axis_heading_deg
                                        required: the HandGrip oval's semi-axes
                                        and its major axis's heading
  settings.sag_pct.<fork id>            required for every suspension fork in
                                        the catalog: its seated sag percent.
                                        Rigid forks take none.
  limit.rows_per_frame, limit.rows      most rows kept per frame (default 1) /
                                        overall (default 0, which keeps all)

Targets use mm from BB (+X forward, +Y up).

Example file:
  [build]
  seatpost = "redshift_shockstop_pro"

  [target.brp]
  x_mm = -216.3
  y_mm = 722.4

  [target.grip]
  x_mm = 453.8
  y_mm = 743

  [settings.grip_oval]
  semi_minor_mm = 10
  semi_major_mm = 20
  major_axis_heading_deg = 60

  [settings.sag_pct]
  sid_d1_100 = 15
  # ... one per suspension fork

  [limit]
  rows_per_frame = 0
  rows = 10
`

const bikeUsage = `Usage: bikegeo bike [query]

Evaluates one catalog bike for the /bike query and prints indented JSON.
The query is URL-encoded; a leading "?" is ignored. The grip oval keys are
required; with only those, the default Otso Fenrir Stainless L build is
evaluated against the default fit targets.

Query keys:
  frame, size                 catalog frame ID and size name
  fork, fork_a2c, cup         fork ID ("basis" selects the chart basis fork), static A2C, lower cup stack
  sag                         <fork id>:<seated sag percent>, required for each suspension fork
                              evaluated: the selected one, or with fork_options=all and a
                              HandGrip target every one the frame offers (repeat the key).
                              Any other fork is an error.
  spacers, stem (or stem_length, stem_angle)
                              spacer stack, stem length and angle
  post, post_insert, rail_offset, rail_pitch
                              seatpost ID, insertion, saddle rail offset and pitch
  brp_x, brp_y, brp            BRP target X and Y. Use brp=off to clear the target.
  grip_x, grip_y, grip         HandGrip target X and Y. Use grip=off to clear the target.
  grip_oval_minor, grip_oval_major, grip_oval_heading
                              required: the HandGrip oval's semi-axes in mm and
                              its major axis's heading in degrees
  fork_options                "selected" (default) or "all"
  view                        diagram view: bike, seat, or stem

Both targets use mm from BB (+X forward, +Y up).

Examples:
  bikegeo bike 'grip_oval_minor=10&grip_oval_major=20&grip_oval_heading=60'
  bikegeo bike 'frame=surly-krampus&size=XL&fork=fox34_120-534x44&sag=fox34_120-534x44:20&grip_oval_minor=10&grip_oval_major=20&grip_oval_heading=60'
  bikegeo bike 'frame=binary-havok&size=L&brp=off&grip=off&grip_oval_minor=10&grip_oval_major=20&grip_oval_heading=60'
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run runs the CLI with every catalog frame available for comparison.
func run(args []string, stdout, stderr io.Writer) int {
	return runWith(query.CatalogFrames, args, os.Stdin, stdout, stderr)
}

// runWith uses compareFrames for ranking and coverage. Tests pass a few
// catalog frames trimmed to specific sizes and forks.
func runWith(compareFrames func() []compare.Frame, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	out, errOut := cliout.New(stdout), cliout.New(stderr)
	return cliout.ExitCode(dispatch(compareFrames, args, stdin, out, errOut), out, errOut)
}

// dispatch runs the subcommand args names and returns its exit code.
func dispatch(compareFrames func() []compare.Frame, args []string, stdin io.Reader, stdout, stderr *cliout.Writer) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		stdout.Print(usage)
		return 0
	}
	switch args[0] {
	case "serve":
		return runServe(args[1:], stdout, stderr)
	case "compare":
		return runCompare(compareFrames, args[1:], stdin, stdout, stderr)
	case "coverage":
		return runCoverage(compareFrames, args[1:], stdin, stdout, stderr)
	case "bike":
		return runBike(args[1:], stdout, stderr)
	default:
		stderr.Printf("Unknown command %q\n%s", args[0], usage)
		return 2
	}
}

func runCompare(compareFrames func() []compare.Frame, args []string, stdin io.Reader, stdout, stderr *cliout.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		stdout.Print(compareUsage)
		return 0
	}
	if len(args) > 1 {
		stderr.Println("Usage: bikegeo compare [query | file | -]")
		return 2
	}
	arg := ""
	if len(args) == 1 {
		arg = args[0]
	}
	tree, err := readDocument(arg, stdin)
	if err != nil {
		stderr.Printf("Error: %v\n", err)
		return 2
	}
	parsed, err := query.ResolveCompare(tree)
	if err != nil {
		stderr.Printf("Error: %v\n", err)
		return 2
	}
	parsed.Request.Frames = compareFrames()
	ranking, err := compare.Rank(parsed.Request)
	if err != nil {
		stderr.Printf("Error: %v\n", err)
		return 2
	}
	result, err := parsed.ResolveResult(ranking)
	if err != nil {
		stderr.Printf("Error: %v\n", err)
		return 1
	}

	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(result); err != nil {
		stderr.Printf("Error: encode JSON: %v\n", err)
		return 1
	}
	return 0
}

// readDocument reads a query document's tree from the one argument a query
// command takes: "-" reads TOML from stdin, an argument containing "=" (or
// none) is a dotted URL query, and anything else names a TOML file.
func readDocument(arg string, stdin io.Reader) (map[string]any, error) {
	switch {
	case arg == "-":
		return document.Read(stdin)
	case arg == "" || strings.Contains(arg, "="):
		values, err := url.ParseQuery(strings.TrimPrefix(arg, "?"))
		if err != nil {
			return nil, fmt.Errorf("invalid query: %w", err)
		}
		return document.Unflatten(values)
	default:
		return document.ReadFile(arg)
	}
}

func runBike(args []string, stdout, stderr *cliout.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		stdout.Print(bikeUsage)
		return 0
	}
	if len(args) > 1 {
		stderr.Println("Usage: bikegeo bike [query]")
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
	parsed, err := query.ParseBike(values)
	if err != nil {
		stderr.Printf("Error: %v\n", err)
		return 2
	}
	result, err := parsed.Evaluate(query.RankedBuildLimit)
	if err != nil {
		stderr.Printf("Error: %v\n", err)
		return 2
	}

	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(result); err != nil {
		stderr.Printf("Error: encode JSON: %v\n", err)
		return 1
	}
	return 0
}

func runServe(args []string, stdout, stderr *cliout.Writer) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	port := fs.Int("port", 8080, "TCP port to listen on (0 picks a free port)")
	open := fs.Bool("open", false, "Open the default browser once the server is listening")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *port < 0 || *port > 65535 {
		stderr.Printf("Error: invalid port %d\n", *port)
		return 2
	}
	if err := catalog.Check(); err != nil {
		stderr.Printf("Error: %v\n", err)
		return 1
	}

	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(*port)))
	if err != nil {
		stderr.Printf("Error: %v\n", err)
		return 1
	}
	url := "http://" + ln.Addr().String() + query.CompareEntryURL()
	stdout.Printf("bikegeo serving on %s (Ctrl-C to stop)\n", url)
	if *open {
		if err := openBrowser(url); err != nil {
			stderr.Printf("Warning: could not open browser: %v\n", err)
		}
	}

	if err := http.Serve(ln, web.NewHandler()); err != nil && !errors.Is(err, http.ErrServerClosed) {
		stderr.Printf("Error: %v\n", err)
		return 1
	}
	return 0
}

func openBrowser(url string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", url).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	default:
		return exec.Command("xdg-open", url).Start()
	}
}
