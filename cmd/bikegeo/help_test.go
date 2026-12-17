package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/query"
)

// queryCommands lists every query command the CLI offers.
var queryCommands = []queryCommand{bikeCommand, compareCommand, coverageCommand}

// TestCommandHelpPrintsUsage checks that each query command's --help succeeds
// and prints its usage line.
func TestCommandHelpPrintsUsage(t *testing.T) {
	for _, command := range queryCommands {
		code, stdout, stderr := runCLI(command.name, "--help")
		if code != 0 || stderr != "" || !strings.Contains(stdout, command.usageLine()) {
			t.Errorf("%s --help: exit %d, stdout %q, stderr %q; want 0, the usage line, empty stderr", command.name, code, stdout, stderr)
		}
	}
	_, bikeHelp, _ := runCLI("bike", "--help")
	for _, flagName := range []string{"--svg", "--view"} {
		if !strings.Contains(bikeHelp, flagName) {
			t.Errorf("bike --help does not document %s", flagName)
		}
	}
}

// TestUsageListsCommands checks that bare bikegeo and bikegeo --help succeed
// and list every query command.
func TestUsageListsCommands(t *testing.T) {
	var names []string
	for _, command := range queryCommands {
		names = append(names, command.name)
	}
	for _, args := range [][]string{nil, {"--help"}} {
		code, stdout, stderr := runCLI(args...)
		if code != 0 || stderr != "" {
			t.Errorf("%v: exit %d, stderr %q; want 0, empty", args, code, stderr)
		}
		for _, name := range names {
			if !strings.Contains(stdout, "bikegeo "+name+" ") {
				t.Errorf("%v: usage %q does not list %s", args, stdout, name)
			}
		}
	}
}

// helpHeading matches the line that names one field in --help.
var helpHeading = regexp.MustCompile(`^(\S+)  \((.*)\)$`)

// TestHelpListsEveryFieldOnce checks that --help names each field the query
// struct has, found by reflection, once, with its required or optional status.
func TestHelpListsEveryFieldOnce(t *testing.T) {
	for _, command := range queryCommands {
		t.Run(command.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(command.name, "--help")
			if code != 0 || stderr != "" {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
			listed := map[string]string{}
			for line := range strings.SplitSeq(stdout, "\n") {
				if match := helpHeading.FindStringSubmatch(line); match != nil {
					if _, repeated := listed[match[1]]; repeated {
						t.Errorf("%s is listed twice", match[1])
					}
					listed[match[1]] = match[2]
				}
			}
			fields := document.Fields(command.start())
			if len(listed) != len(fields) {
				t.Errorf("help lists %d fields, the query struct has %d", len(listed), len(fields))
			}
			for _, field := range fields {
				status, ok := listed[field.Path]
				if !ok {
					t.Errorf("help omits %s", field.Path)
					continue
				}
				if field.Kind == document.KindSection {
					if !strings.Contains(status, "section") {
						t.Errorf("%s: status %q, want a section", field.Path, status)
					}
					continue
				}
				want := "optional"
				if field.Required {
					want = "required"
				}
				if !strings.HasSuffix(status, "; "+want) {
					t.Errorf("%s: status %q, want %q", field.Path, status, want)
				}
			}
		})
	}
}

// TestHelpMarksRequiredAndOptional spot-checks the fields whose requirement
// the query structs state: part choices are required, adjustments are not.
func TestHelpMarksRequiredAndOptional(t *testing.T) {
	_, stdout, _ := runCLI("bike", "--help")
	for path, want := range map[string]string{
		"build.stem":             "required",
		"build.post_insert_mm":   "optional",
		"settings.sag_pct.<key>": "optional",
	} {
		if !regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(path) + `  \(.*; ` + want + `\)$`).MatchString(stdout) {
			t.Errorf("bike help: %s is not marked %s", path, want)
		}
	}
	_, stdout, _ = runCLI("coverage", "--help")
	if !regexp.MustCompile(`(?m)^anchor  \(optional section`).MatchString(stdout) {
		t.Error("coverage help does not mark anchor as an optional section")
	}
}

// TestCompareHelpListsEveryColumn checks that compare --help explains every
// column a query may name, since nothing else the CLI prints lists them all.
func TestCompareHelpListsEveryColumn(t *testing.T) {
	columns := query.ReferenceOf(query.StartCompare()).Columns
	if len(columns) == 0 {
		t.Fatal("the compare reference has no columns")
	}
	_, stdout, _ := runCLI("compare", "--help")
	for _, column := range columns {
		meaningStart, _, _ := strings.Cut(column.Meaning, " ")
		if !strings.Contains(stdout, "\n"+column.Name+"\n    "+meaningStart+" ") {
			t.Errorf("compare --help does not list column %s with its meaning", column.Name)
		}
	}
}

// commentedKey matches a field written as a comment in --example, and
// tableHeaderLine a table header, commented out or not.
var (
	commentedKey    = regexp.MustCompile(`^# ([A-Za-z0-9_-]+) = `)
	tableHeaderLine = regexp.MustCompile(`^(?:# )?\[(.+)\]$`)
)

// TestExampleRoundTrips decodes each command's --example back to its starting
// query, and checks that its commented-out fields are exactly the unset
// optional ones.
func TestExampleRoundTrips(t *testing.T) {
	for _, command := range queryCommands {
		t.Run(command.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(command.name, "--example")
			if code != 0 || stderr != "" {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
			tree, err := document.Read(strings.NewReader(stdout))
			if err != nil {
				t.Fatal(err)
			}
			start := command.start()
			got := reflect.New(reflect.TypeOf(start))
			if err := document.Decode(tree, got.Interface()); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.Elem().Interface(), start) {
				t.Errorf("example decodes to %+v, want the starting query %+v", got.Elem().Interface(), start)
			}

			var commented []string
			table := ""
			for line := range strings.SplitSeq(stdout, "\n") {
				if match := tableHeaderLine.FindStringSubmatch(line); match != nil {
					table = match[1]
				} else if match := commentedKey.FindStringSubmatch(line); match != nil {
					commented = append(commented, strings.TrimPrefix(table+"."+match[1], "."))
				}
			}
			// A leaf absent from the JSON encoding is an unset Optional, when
			// it is not a list or a map, which may be empty.
			rawJSON, err := document.MarshalJSON(start)
			if err != nil {
				t.Fatal(err)
			}
			jsonTree, err := document.ReadJSON(bytes.NewReader(rawJSON))
			if err != nil {
				t.Fatal(err)
			}
			var unset []string
			for _, field := range document.Fields(start) {
				if field.Kind == document.KindSection || field.Keyed || field.Repeated {
					continue
				}
				if !hasTreePath(jsonTree, field.Path) {
					unset = append(unset, field.Path)
				}
			}
			slices.Sort(commented)
			slices.Sort(unset)
			if len(unset) == 0 {
				t.Fatal("the starting query leaves no optional field unset; the test would prove nothing")
			}
			if !slices.Equal(commented, unset) {
				t.Errorf("commented fields %v, want the unset optional fields %v", commented, unset)
			}
		})
	}
}

// TestReadmeShowsBikeExample fails when the README's example drifts from what
// bikegeo bike --example prints.
func TestReadmeShowsBikeExample(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, example, _ := runCLI("bike", "--example")
	if !strings.Contains(string(readme), "```toml\n"+example+"```") {
		t.Error("README.md does not hold the output of bikegeo bike --example; paste it in")
	}
}

func hasTreePath(tree map[string]any, path string) bool {
	parts := strings.Split(path, ".")
	cur := tree
	for _, seg := range parts[:len(parts)-1] {
		next, ok := cur[seg].(map[string]any)
		if !ok {
			return false
		}
		cur = next
	}
	_, ok := cur[parts[len(parts)-1]]
	return ok
}
