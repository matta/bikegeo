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
  bikegeo bike [query | file | -]
  bikegeo <compare | coverage | bike> --help     fields, with their meaning
  bikegeo <compare | coverage | bike> --example  a complete starting query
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
		return runBike(args[1:], stdin, stdout, stderr)
	default:
		stderr.Printf("Unknown command %q\n%s", args[0], usage)
		return 2
	}
}

func runCompare(compareFrames func() []compare.Frame, args []string, stdin io.Reader, stdout, stderr *cliout.Writer) int {
	if handled, code := compareCommand.handleFlag(args, stdout, stderr); handled {
		return code
	}
	if len(args) > 1 {
		stderr.Println(compareCommand.usageLine())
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
	placed, err := query.SelectCompareSetups(parsed.Request, parsed.Clauses)
	if err != nil {
		stderr.Printf("Error: %v\n", err)
		return 2
	}
	result, err := parsed.ResolveResult(placed)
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

func runBike(args []string, stdin io.Reader, stdout, stderr *cliout.Writer) int {
	if handled, code := bikeCommand.handleFlag(args, stdout, stderr); handled {
		return code
	}
	if len(args) > 1 {
		stderr.Println(bikeCommand.usageLine())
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
	parsed, err := query.ResolveBike(tree)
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
