package document_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/document"
)

type refInner struct {
	// Length is a length.
	Length float64 `json:"length_mm"`
	Label  string  `json:"label"`
}

type refDoc struct {
	Name    string                      `json:"name"`
	Count   document.Optional[int]      `json:"count"`
	Inner   refInner                    `json:"inner"`
	Maybe   document.Optional[refInner] `json:"maybe"`
	Weights map[string]float64          `json:"weights"`
	Tags    []string                    `json:"tags"`
	Skipped string                      `json:"-"`
	Flag    document.Optional[bool]     `json:"flag"`
}

func TestFieldsDescribeWhatDecodeEnforces(t *testing.T) {
	type want struct {
		kind               document.FieldKind
		required, optional bool
	}
	wants := map[string]want{
		"name":            {document.KindText, true, false},
		"count":           {document.KindInteger, false, true},
		"inner":           {document.KindSection, false, false},
		"inner.length_mm": {document.KindNumber, true, false},
		"inner.label":     {document.KindText, true, false},
		"maybe":           {document.KindSection, false, true},
		"maybe.length_mm": {document.KindNumber, true, false},
		"maybe.label":     {document.KindText, true, false},
		"weights.<key>":   {document.KindNumber, false, true},
		"tags":            {document.KindText, false, true},
		"flag":            {document.KindBoolean, false, true},
	}
	fields := document.Fields(refDoc{})
	if len(fields) != len(wants) {
		t.Fatalf("got %d fields, want %d: %+v", len(fields), len(wants), fields)
	}
	for _, field := range fields {
		w, ok := wants[field.Path]
		if !ok {
			t.Errorf("unexpected field %s", field.Path)
			continue
		}
		if field.Kind != w.kind || field.Required != w.required || field.Optional != w.optional {
			t.Errorf("%s: %+v, want %+v", field.Path, field, w)
		}
	}
	if fields[0].Path != "name" || fields[len(fields)-1].Path != "flag" {
		t.Errorf("fields are not in declaration order: %+v", fields)
	}
	// Required must agree with Decode: a document lacking only an optional
	// field decodes, and one lacking a required field does not.
	var decoded refDoc
	if err := document.Decode(map[string]any{"name": "x", "inner": map[string]any{"length_mm": 1.0, "label": "l"}}, &decoded); err != nil {
		t.Errorf("document without optional fields: %v", err)
	}
	if err := document.Decode(map[string]any{"inner": map[string]any{"length_mm": 1.0, "label": "l"}}, &decoded); err == nil {
		t.Error("document without the required name decoded")
	}
}

func TestWriteRoundTripsAndCommentsUnsetOptionals(t *testing.T) {
	original := refDoc{
		Name:    "a",
		Inner:   refInner{Length: 12.5, Label: `say "hi"`},
		Weights: map[string]float64{"plain-key_1": 1, "odd key": 2},
		Tags:    []string{"x", "y"},
		Maybe:   document.Some(refInner{Length: 3, Label: "m"}),
	}
	var out strings.Builder
	if err := document.Write(&out, original); err != nil {
		t.Fatal(err)
	}
	tree, err := document.Read(strings.NewReader(out.String()))
	if err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	var got refDoc
	if err := document.Decode(tree, &got); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if !reflect.DeepEqual(got, original) {
		t.Errorf("round trip = %+v, want %+v\n%s", got, original, out.String())
	}
	for _, line := range []string{"# count = 0", "# flag = false"} {
		if !strings.Contains(out.String(), line+"\n") {
			t.Errorf("document lacks the commented unset field %q:\n%s", line, out.String())
		}
	}
}
