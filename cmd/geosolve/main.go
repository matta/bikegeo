// Command geosolve runs the 3D bicycle metrology least-squares solver and
// diagnostic pipeline on built-in fit-audit surveys (fenrir, fenrir-catalog,
// fenrir-free).
package main

import (
	"encoding/json"
	"flag"
	"io"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/matta/bikegeo/internal/cliout"
	"github.com/matta/bikegeo/internal/survey"
	"github.com/matta/bikegeo/internal/survey/fenrir"
)

type combinedJSON struct {
	*survey.Report
	Legend         map[string]string            `json:"legend"`
	Reconciliation *fenrir.ReconciliationReport `json:"reconciliation,omitempty"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	out, errOut := cliout.New(stdout), cliout.New(stderr)
	return cliout.ExitCode(solve(args, out, errOut), out, errOut)
}

// solve parses args, solves the chosen survey, prints its report, and returns
// the exit code.
func solve(args []string, stdout, stderr *cliout.Writer) int {
	fs := flag.NewFlagSet("geosolve", flag.ContinueOnError)
	fs.SetOutput(stderr)

	format := fs.String("format", "text", "Output format: text or json")
	blunderThreshold := fs.Float64("blunder-threshold", 3.0, "Standardized residual threshold for blunder detection")
	suggestNext := fs.Bool("suggest-next", false, "Rank candidate 3D point-to-point distance measurements")
	noAutoExclude := fs.Bool("no-auto-exclude", false, "Keep flagged blunders inside the L2 fit instead of iterative snooping")
	showObs := fs.Bool("observations", false, "Include full per-observation residual listing in text output")

	// Allow flags either before or after the positional target argument.
	var flagArgs, posArgs []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			flagArgs = append(flagArgs, a)
			// Consume value token for non-boolean flags when separated by space.
			if (a == "-format" || a == "--format" || a == "-blunder-threshold" || a == "--blunder-threshold") && i+1 < len(args) {
				i++
				flagArgs = append(flagArgs, args[i])
			}
		} else {
			posArgs = append(posArgs, a)
		}
	}

	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	if *format != "text" && *format != "json" {
		stderr.Printf("invalid --format %q (want text or json)\n", *format)
		return 2
	}
	if len(posArgs) > 1 {
		stderr.Printf("usage: geosolve [fenrir|fenrir-catalog|fenrir-free] [flags]\n")
		return 2
	}

	target := "fenrir"
	if len(posArgs) == 1 {
		target = posArgs[0]
	}

	var (
		model *survey.Model
		err   error
	)
	switch target {
	case "fenrir", "fenrir-fork":
		model = fenrir.BuildSurvey(fenrir.FrameForkCoupled)
	case "fenrir-catalog":
		model = fenrir.BuildSurvey(fenrir.FrameCatalog)
	case "fenrir-free":
		model = fenrir.BuildSurvey(fenrir.FrameFree)
	default:
		stderr.Printf("geosolve: unknown survey %q (want fenrir, fenrir-catalog, or fenrir-free)\n", target)
		return 2
	}

	rep := survey.Solve(model, survey.SolveOptions{
		BlunderThreshold:   *blunderThreshold,
		SuggestNext:        *suggestNext,
		DisableAutoExclude: *noAutoExclude,
	})

	var rec *fenrir.ReconciliationReport
	if rep.Status == survey.StatusConverged {
		rec, err = fenrir.Reconcile(rep)
		if err != nil {
			stderr.Printf("geosolve: reconcile error: %v\n", err)
			return 2
		}
		rec.FlagDisagreements(rep)
	}

	if *format == "json" {
		payload := combinedJSON{Report: rep, Legend: rep.Legend(true), Reconciliation: rec}
		enc, mErr := json.MarshalIndent(payload, "", "  ")
		if mErr != nil {
			stderr.Printf("geosolve: json error: %v\n", mErr)
			return 2
		}
		stdout.Println(string(enc))
		return rep.Status.ExitCode()
	}

	stdout.Print(rep.FormatText())
	if *showObs && len(rep.Observations) > 0 {
		stdout.Println("\nAll Observations:")
		for _, o := range rep.Observations {
			stdout.Printf("  - %-16s [%-16s]: meas=%8.2f | pred=%8.2f | diff=%+7.2f (σ=%.2f, w=%+6.2fσ, red=%.2f) %s\n",
				o.ID, o.Status, o.Measured, o.Predicted, o.Residual, o.Sigma, o.StdResidual, o.Redundancy, o.Note)
		}
	}
	if rec != nil {
		stdout.Print(rec.FormatText())
	}
	stdout.Println("\nLegend")
	legend := rep.Legend(*showObs)
	if len(legend) == 0 {
		stdout.Println("  No measurement IDs in this report.")
	} else {
		stdout.Println("  Positions are relative to the bottom bracket. Forward, up, and toward the drive side are positive. Static means the bike has no rider on it.")
		for _, id := range slices.Sorted(maps.Keys(legend)) {
			stdout.Printf("  %-24s %s\n", id, legend[id])
		}
	}
	return rep.Status.ExitCode()
}
