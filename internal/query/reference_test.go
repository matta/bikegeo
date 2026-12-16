package query

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/document"
)

func queryStructs() map[string]any {
	return map[string]any{"bike": Bike{}, "compare": Compare{}, "coverage": Coverage{}}
}

// TestEveryQueryFieldHasDoc checks that each field a query takes, and each
// section it nests, has a doc comment to print in the field reference.
func TestEveryQueryFieldHasDoc(t *testing.T) {
	for name, q := range queryStructs() {
		ref := ReferenceOf(q)
		if ref.Doc == "" {
			t.Errorf("%s: no doc comment on the query struct", name)
		}
		for _, field := range ref.Fields {
			if strings.TrimSpace(field.Doc) == "" {
				t.Errorf("%s: %s has no doc comment", name, field.Path)
			}
		}
	}
}

// TestAllowedValuesNameRealFields fails when an allowed-value list names a
// field no query has, as after a rename.
func TestAllowedValuesNameRealFields(t *testing.T) {
	found := map[string]bool{}
	for _, q := range queryStructs() {
		for _, field := range document.Fields(q) {
			found[field.Owner+"."+field.Name] = true
		}
	}
	for key, list := range allowedValueLists {
		if !found[key] {
			t.Errorf("allowed values for %s, which is no query field", key)
		}
		if len(list()) == 0 {
			t.Errorf("%s: empty list of allowed values", key)
		}
	}
}

// TestStartingQueryValuesAreAllowed checks that every value the starting
// queries give a field with allowed values is on its list.
func TestStartingQueryValuesAreAllowed(t *testing.T) {
	starts := map[string]any{"bike": StartBike(), "compare": StartCompare(), "coverage": StartCoverage()}
	for name, start := range starts {
		raw, err := document.MarshalJSON(start)
		if err != nil {
			t.Fatalf("%s: MarshalJSON: %v", name, err)
		}
		tree, err := document.ReadJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("%s: ReadJSON: %v", name, err)
		}
		checked := 0
		for _, field := range ReferenceOf(start).Fields {
			if len(field.Allowed) == 0 {
				continue
			}
			if field.Keyed {
				mapPath := strings.TrimSuffix(field.Path, "."+document.KeyPlaceholder)
				rawMap, ok := lookupTreePath(tree, mapPath)
				if !ok {
					continue
				}
				entries, _ := rawMap.(map[string]any)
				for id := range entries {
					checked++
					if !slices.Contains(field.Allowed, id) {
						t.Errorf("%s: key %s is not among the allowed %s keys", name, id, field.Path)
					}
				}
				continue
			}
			rawVal, ok := lookupTreePath(tree, field.Path)
			if !ok {
				continue
			}
			switch v := rawVal.(type) {
			case string:
				checked++
				if !slices.Contains(field.Allowed, v) {
					t.Errorf("%s: %s = %q is not among the allowed values", name, field.Path, v)
				}
			case []any:
				for _, item := range v {
					s, _ := item.(string)
					checked++
					if !slices.Contains(field.Allowed, s) {
						t.Errorf("%s: %s = %q is not among the allowed values", name, field.Path, s)
					}
				}
			}
		}
		if checked == 0 {
			t.Errorf("%s: starting query has no field with allowed values", name)
		}
	}
}

func lookupTreePath(tree map[string]any, path string) (any, bool) {
	parts := strings.Split(path, ".")
	cur := tree
	for _, seg := range parts[:len(parts)-1] {
		next, ok := cur[seg].(map[string]any)
		if !ok {
			return nil, false
		}
		cur = next
	}
	v, ok := cur[parts[len(parts)-1]]
	return v, ok
}

// TestFieldUnitsFollowNameSuffix checks the unit a number is reported in.
func TestFieldUnitsFollowNameSuffix(t *testing.T) {
	want := map[string]string{
		"target.brp.x_mm": "mm",
		"settings.grip_oval.major_axis_heading_deg": "degrees",
		"settings.sag_pct.<key>":                    "percent",
		"frame":                                     "",
	}
	got := map[string]string{}
	for _, field := range ReferenceOf(Bike{}).Fields {
		got[field.Path] = field.Unit
	}
	for path, unit := range want {
		if u, ok := got[path]; !ok || u != unit {
			t.Errorf("%s: unit %q (present %v), want %q", path, u, ok, unit)
		}
	}
}

func TestStartingCoverageQueryResolves(t *testing.T) {
	if _, err := StartCoverage().Resolve(); err != nil {
		t.Fatal(err)
	}
}
