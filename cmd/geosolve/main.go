// Command geosolve runs the 3D bicycle metrology least-squares solver and
// diagnostic pipeline on built-in fit-audit surveys (fenrir, fenrir-catalog,
// fenrir-free) or declarative JSON model files.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/matta/bikegeo/internal/survey"
	"github.com/matta/bikegeo/internal/survey/fenrir"
)

type combinedJSON struct {
	*survey.Report
	Reconciliation *fenrir.ReconciliationReport `json:"reconciliation,omitempty"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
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
		fmt.Fprintf(stderr, "invalid --format %q (want text or json)\n", *format)
		return 2
	}
	if len(posArgs) > 1 {
		fmt.Fprintf(stderr, "usage: geosolve [fenrir|fenrir-catalog|fenrir-free|model.json] [flags]\n")
		return 2
	}

	target := "fenrir"
	if len(posArgs) == 1 {
		target = posArgs[0]
	}

	var (
		model    *survey.Model
		isFenrir bool
		err      error
	)
	switch target {
	case "fenrir", "fenrir-fork":
		model = fenrir.BuildSurvey(fenrir.FrameForkCoupled)
		isFenrir = true
	case "fenrir-catalog":
		model = fenrir.BuildSurvey(fenrir.FrameCatalog)
		isFenrir = true
	case "fenrir-free":
		model = fenrir.BuildSurvey(fenrir.FrameFree)
		isFenrir = true
	default:
		raw, readErr := os.ReadFile(target)
		if readErr != nil {
			fmt.Fprintf(stderr, "geosolve: cannot read %q: %v\n", target, readErr)
			return 2
		}
		base := strings.TrimSuffix(filepath.Base(target), filepath.Ext(target))
		model, err = survey.ParseJSONModel(base, raw)
		if err != nil {
			fmt.Fprintf(stderr, "geosolve: %v\n", err)
			return 2
		}
	}

	rep := survey.Solve(model, survey.SolveOptions{
		BlunderThreshold:   *blunderThreshold,
		SuggestNext:        *suggestNext,
		DisableAutoExclude: *noAutoExclude,
	})

	var rec *fenrir.ReconciliationReport
	if isFenrir && rep.Status == survey.StatusConverged {
		rec, err = fenrir.Reconcile(rep)
		if err != nil {
			fmt.Fprintf(stderr, "geosolve: reconcile error: %v\n", err)
			return 2
		}
	}

	if *format == "json" {
		payload := combinedJSON{Report: rep, Reconciliation: rec}
		enc, mErr := json.MarshalIndent(payload, "", "  ")
		if mErr != nil {
			fmt.Fprintf(stderr, "geosolve: json error: %v\n", mErr)
			return 2
		}
		fmt.Fprintln(stdout, string(enc))
		return rep.Status.ExitCode()
	}

	fmt.Fprint(stdout, rep.FormatText())
	if *showObs && len(rep.Observations) > 0 {
		fmt.Fprintln(stdout, "\nAll Observations:")
		for _, o := range rep.Observations {
			fmt.Fprintf(stdout, "  - %-16s [%-16s]: meas=%8.2f | pred=%8.2f | diff=%+7.2f (σ=%.2f, w=%+6.2fσ, red=%.2f) %s\n",
				o.ID, o.Status, o.Measured, o.Predicted, o.Residual, o.Sigma, o.StdResidual, o.Redundancy, o.Note)
		}
	}
	if rec != nil {
		fmt.Fprint(stdout, rec.FormatText())
	}
	return rep.Status.ExitCode()
}
