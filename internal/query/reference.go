// The field reference of each query: every field's path, type, unit, allowed
// values, whether it is required, and doc comment, and the columns its clauses
// may name, for bikegeo <command>
// --help. The structure comes from reflection over the query struct, and the
// doc text from the file go generate writes from its doc comments.

package query

//go:generate go run ../../cmd/fielddocs

import (
	"cmp"
	"slices"
	"strings"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/document"
)

// FieldReference describes one field of a query.
type FieldReference struct {
	// Field is the field's path, kind, and whether it is required.
	document.Field
	// Unit is the unit of a number, "" for a field without one. It follows
	// from the field name's unit suffix.
	Unit string
	// Allowed lists the values the field takes, or, for a keyed field, its
	// keys. It is empty when the field takes any value of its type.
	Allowed []string
	// Doc is the field's doc comment, or for a section without one, its
	// struct's.
	Doc string
}

// ColumnReference describes one column that a clause such as order may name. A
// column is a value each row of the query has, not a field of the query.
type ColumnReference struct {
	Name string
	// Meaning is a phrase that explains the column's value to someone writing a
	// query.
	Meaning string
}

// Reference is the field reference of one query.
type Reference struct {
	// Doc is the query struct's doc comment.
	Doc    string
	Fields []FieldReference
	// Columns lists every column the query's clauses may name. Only a Compare
	// has any: no field of a Bike or Coverage takes a column name.
	Columns []ColumnReference
}

// ReferenceOf describes the fields of the query struct v, which is a Bike,
// Compare, or Coverage.
func ReferenceOf(v any) Reference {
	fields := document.Fields(v)
	out := Reference{Fields: make([]FieldReference, len(fields))}
	for i, field := range fields {
		doc := fieldDocs[field.Owner+"."+field.Name]
		if doc == "" && field.Kind == document.KindSection {
			doc = fieldDocs[field.Struct]
		}
		out.Fields[i] = FieldReference{
			Field:   field,
			Unit:    unitOf(field),
			Allowed: allowedValues(field),
			Doc:     doc,
		}
	}
	name := queryStructName(v)
	out.Doc = fieldDocs[name]
	if name == "Compare" {
		for _, column := range setupColumns {
			out.Columns = append(out.Columns, ColumnReference{Name: column.Name(), Meaning: column.meaning})
		}
	}
	return out
}

// queryStructName returns the Go name of the struct v holds.
func queryStructName(v any) string {
	switch v.(type) {
	case Bike, *Bike:
		return "Bike"
	case Compare, *Compare:
		return "Compare"
	case Coverage, *Coverage:
		return "Coverage"
	}
	panic("query: ReferenceOf needs a Bike, Compare, or Coverage")
}

// unitSuffixes names the unit a field's name ends in, by that suffix.
var unitSuffixes = map[string]string{
	"_mm":  "mm",
	"_deg": "degrees",
	"_pct": "percent",
}

func unitOf(field document.Field) string {
	for suffix, unit := range unitSuffixes {
		if field.Kind == document.KindNumber && strings.HasSuffix(field.Name, suffix) {
			return unit
		}
	}
	return ""
}

// allowedValueLists gives the values of each field that takes a closed set or
// a catalog ID, by its struct and field name.
var allowedValueLists = map[string]func() []string{
	"Bike.frame":                frameIDs,
	"CoverageAnchor.frame":      frameIDs,
	"BikeSetup.fork":            forkIDs,
	"BikeSetup.stem":            stemIDs,
	"BikeSetup.seatpost":        seatpostIDs,
	"ComparisonBuild.seatpost":  seatpostIDs,
	"BikeSettings.sag_pct":      suspensionForkIDs,
	"Settings.sag_pct":          suspensionForkIDs,
	"BikeSettings.fork_options": func() []string { return []string{ForkOptionsSelected, ForkOptionsAll} },
	"Coverage.scenarios": func() []string {
		return []string{string(coverageScenariosNominal), string(coverageScenariosUncertainty)}
	},
	"Coverage.order": func() []string { return []string{string(coverageOrderCoverage), string(coverageOrderAnchorOverlap)} },
}

func allowedValues(field document.Field) []string {
	list, ok := allowedValueLists[field.Owner+"."+field.Name]
	if !ok {
		return nil
	}
	return list()
}

func frameIDs() []string {
	frames := catalog.Frames()
	ids := make([]string, len(frames))
	for i, frame := range frames {
		ids[i] = frame.ID
	}
	return ids
}

// forkIDs lists the basis fork and every fork variant some frame offers.
func forkIDs() []string {
	ids := []string{BasisForkID}
	for _, frame := range catalog.Frames() {
		for _, option := range frame.ForkOptions() {
			ids = append(ids, option.ID())
		}
	}
	slices.Sort(ids[1:])
	return slices.Compact(ids)
}

func stemIDs() []string {
	stems := catalog.StemOptions()
	ids := make([]string, len(stems))
	for i, stem := range stems {
		ids[i] = stem.ID
	}
	slices.SortFunc(ids, cmp.Compare[string])
	return ids
}

func seatpostIDs() []string {
	posts := catalog.Seatposts()
	ids := make([]string, len(posts))
	for i, post := range posts {
		ids[i] = post.ID
	}
	return ids
}

func suspensionForkIDs() []string {
	forks := SuspensionForks()
	ids := make([]string, len(forks))
	for i, fork := range forks {
		ids[i] = fork.ID()
	}
	return ids
}
