// The --help and --example flags of the query commands: the field reference
// generated from the query struct and its doc comments, and the command's
// starting query.

package main

import (
	"fmt"
	"strings"

	"github.com/matta/bikegeo/internal/cliout"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/query"
)

// queryCommand is a command whose query is a document.
type queryCommand struct {
	name       string
	flagsUsage string
	flagsHelp  string
	// start is the command's starting query, a struct of the command's query
	// type.
	start func() any
}

var (
	bikeCommand = queryCommand{
		name:       "bike",
		flagsUsage: "[--svg <file>] [--view bike|seat|stem] ",
		flagsHelp: strings.Join([]string{
			"Flags:",
			"  --svg <file>           write a standalone SVG diagram to <file> (JSON still prints to stdout)",
			"  --view bike|seat|stem  diagram framing for --svg: whole bike, seat close-up, or stem close-up (default bike)",
		}, "\n"),
		start: func() any { return query.StartBike() },
	}
	compareCommand  = queryCommand{name: "compare", start: func() any { return query.StartCompare() }}
	coverageCommand = queryCommand{name: "coverage", start: func() any { return query.StartCoverage() }}
)

// handleFlag prints the command's field reference for --help or its starting
// query for --example, and reports whether args asked for one of them.
func (c queryCommand) handleFlag(args []string, stdout, stderr *cliout.Writer) (handled bool, code int) {
	if len(args) != 1 {
		return false, 0
	}
	switch args[0] {
	case "-h", "--help", "help":
		stdout.Print(c.help())
		return true, 0
	case "--example":
		if err := document.Write(stdout, c.start()); err != nil {
			stderr.Printf("Error: write example: %v\n", err)
			return true, 1
		}
		return true, 0
	}
	return false, 0
}

// usageLine is the command's syntax.
func (c queryCommand) usageLine() string {
	return "Usage: bikegeo " + c.name + " " + c.flagsUsage + "<file | ->"
}

const helpWidth = 78

// help returns the command's field reference.
func (c queryCommand) help() string {
	ref := query.ReferenceOf(c.start())
	var out strings.Builder
	fmt.Fprintf(&out, "%s\n       bikegeo %s --example\n\n", c.usageLine(), c.name)
	out.WriteString(ref.Doc + "\n\n")
	if c.flagsHelp != "" {
		out.WriteString(c.flagsHelp + "\n\n")
	}
	out.WriteString(wrap("The query is a TOML or JSON file, or \"-\" to read TOML or JSON from stdin. Each field path below names nested TOML tables or JSON objects. --example prints a complete TOML query, with the fields it leaves unset as comments.", "") + "\n\n")
	out.WriteString("Fields:\n")
	for _, field := range ref.Fields {
		out.WriteString("\n" + fieldHeading(field) + "\n")
		if field.Doc != "" {
			out.WriteString(indent(field.Doc, "    ") + "\n")
		}
		if len(field.Allowed) > 0 {
			label := "values"
			if field.Keyed {
				label = "keys"
			}
			out.WriteString(wrap(label+": "+strings.Join(field.Allowed, ", "), "    ") + "\n")
		}
	}
	if len(ref.Columns) > 0 {
		out.WriteString("\nColumns:\n")
		for _, column := range ref.Columns {
			out.WriteString("\n" + column.Name + "\n" + wrap(column.Meaning, "    ") + "\n")
		}
	}
	return out.String()
}

// fieldHeading is the line naming a field, its type and unit, and whether it
// is required.
func fieldHeading(field query.FieldReference) string {
	if field.Kind == document.KindSection {
		if field.Optional {
			return field.Path + "  (optional section: give all of its fields or none)"
		}
		return field.Path + "  (section)"
	}
	kind := string(field.Kind)
	switch {
	case field.Repeated:
		kind = "list of " + kind + "s"
	case field.Keyed:
		kind += " per key"
	}
	if field.Unit != "" {
		kind += " in " + field.Unit
	}
	status := "optional"
	if field.Required {
		status = "required"
	}
	return field.Path + "  (" + kind + "; " + status + ")"
}

// indent indents every line of text.
func indent(text, prefix string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = prefix + line
		}
	}
	return strings.Join(lines, "\n")
}

// wrap breaks text into lines of at most helpWidth columns, each indented.
func wrap(text, prefix string) string {
	var lines []string
	line := prefix
	for word := range strings.FieldsSeq(text) {
		if len(line) > len(prefix) && len(line)+1+len(word) > helpWidth {
			lines = append(lines, line)
			line = prefix
		}
		if len(line) > len(prefix) {
			line += " "
		}
		line += word
	}
	lines = append(lines, line)
	return strings.Join(lines, "\n")
}
