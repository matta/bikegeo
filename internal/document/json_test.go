package document_test

import (
	"bytes"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/document"
)

func TestJSONRoundTripMatchesTOML(t *testing.T) {
	want := complete()
	want.Settings.Ratio["lithic_carbon_mountain-498x51.5"] = 0

	compact, err := document.MarshalJSON(want)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(compact), `\u0026`) {
		t.Errorf("MarshalJSON HTML-escaped '&': %s", compact)
	}
	if strings.Contains(string(compact), "null") {
		t.Errorf("MarshalJSON wrote null: %s", compact)
	}

	var indented bytes.Buffer
	if err := document.WriteJSON(&indented, want); err != nil {
		t.Fatal(err)
	}
	for name, raw := range map[string]string{
		"MarshalJSON": string(compact),
		"WriteJSON":   indented.String(),
	} {
		tree, err := document.ReadJSON(strings.NewReader(raw))
		if err != nil {
			t.Fatalf("%s: ReadJSON: %v\n%s", name, err, raw)
		}
		var got sample
		if err := document.Decode(tree, &got); err != nil {
			t.Fatalf("%s: Decode: %v\n%s", name, err, raw)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s round trip:\ngot  %+v\nwant %+v\nJSON:\n%s", name, got, want, raw)
		}
	}

	// -0.0 writes as 0, never -0.
	negZero := complete()
	negZero.Origin.XMm = math.Copysign(0, -1)
	raw, err := document.MarshalJSON(negZero)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"origin":{"x_mm":0,`) {
		t.Errorf("MarshalJSON did not normalize -0 to 0: %s", raw)
	}
}

func TestJSONCompoundTypesAndOmission(t *testing.T) {
	type optBox struct {
		Note document.Optional[string] `json:"note"`
	}
	type compoundDoc struct {
		Filter     []string                  `json:"filter"`
		EmptyPlain optBox                    `json:"empty_plain"`
		SetOpt     document.Optional[optBox] `json:"set_opt"`
		UnsetOpt   document.Optional[optBox] `json:"unset_opt"`
		Items      []optBox                  `json:"items"`
		Boxes      map[string]optBox         `json:"boxes"`
	}

	want := compoundDoc{
		Filter: []string{"stem.length_mm <= 90", "fork.kind <> 'rigid'"},
		SetOpt: document.Some(optBox{}),
		Items:  []optBox{{}, {Note: document.Some("second")}},
		Boxes: map[string]optBox{
			"plain":     {Note: document.Some("kept")},
			"a.b":       {},
			"odd key.1": {Note: document.Some("quoted")},
		},
	}

	raw, err := document.MarshalJSON(want)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if strings.Contains(text, "empty_plain") {
		t.Errorf("omitted non-Optional empty struct was written: %s", text)
	}
	if strings.Contains(text, "unset_opt") {
		t.Errorf("unset Optional struct was written: %s", text)
	}
	if !strings.Contains(text, `"set_opt":{}`) {
		t.Errorf("set Optional empty struct missing {}: %s", text)
	}
	if strings.Contains(text, `\u003c`) || strings.Contains(text, `\u003e`) {
		t.Errorf("filter operators were HTML-escaped: %s", text)
	}

	tree, err := document.ReadJSON(strings.NewReader(text))
	if err != nil {
		t.Fatalf("ReadJSON: %v\n%s", err, text)
	}
	var got compoundDoc
	if err := document.Decode(tree, &got); err != nil {
		t.Fatalf("Decode: %v\n%s", err, text)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip:\ngot  %+v\nwant %+v\nJSON: %s", got, want, text)
	}

	// Empty lists and maps decode the same as omitted, and marshal to {}.
	emptyTree, err := document.ReadJSON(strings.NewReader(`{"filter":[],"items":[],"boxes":{}}`))
	if err != nil {
		t.Fatal(err)
	}
	var emptyGot compoundDoc
	if err := document.Decode(emptyTree, &emptyGot); err != nil {
		t.Fatalf("empty collections: %v", err)
	}
	if !reflect.DeepEqual(emptyGot, compoundDoc{}) {
		t.Errorf("empty collections decoded to %+v, want zero value", emptyGot)
	}
	emptyJSON, err := document.MarshalJSON(compoundDoc{})
	if err != nil {
		t.Fatal(err)
	}
	if string(emptyJSON) != "{}" {
		t.Errorf("MarshalJSON(empty) = %s, want {}", emptyJSON)
	}
}

func TestJSONWholeNumbersDistinctFromDecimals(t *testing.T) {
	type numDoc struct {
		Signed   int64   `json:"signed"`
		Unsigned uint64  `json:"unsigned"`
		Float    float64 `json:"float"`
	}

	for _, tc := range []struct {
		name string
		json string
		want numDoc
	}{
		{"whole numbers everywhere", `{"signed":-9007199254740991,"unsigned":9007199254740991,"float":42}`, numDoc{-9007199254740991, 9007199254740991, 42}},
		{"decimal and exponent for float", `{"signed":0,"unsigned":0,"float":1.5e-2}`, numDoc{0, 0, 0.015}},
	} {
		t.Run("accept "+tc.name, func(t *testing.T) {
			tree, err := document.ReadJSON(strings.NewReader(tc.json))
			if err != nil {
				t.Fatal(err)
			}
			var got numDoc
			if err := document.Decode(tree, &got); err != nil {
				t.Fatalf("Decode: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}

	for _, tc := range []struct {
		name string
		json string
		path string
		want string
	}{
		{"decimal .0 for signed int", `{"signed":1.0,"unsigned":0,"float":0}`, "signed", "want an integer"},
		{"decimal .5 for signed int", `{"signed":1.5,"unsigned":0,"float":0}`, "signed", "want an integer"},
		{"exponent for signed int", `{"signed":1e3,"unsigned":0,"float":0}`, "signed", "want an integer"},
		{"decimal .0 for unsigned int", `{"signed":0,"unsigned":2.0,"float":0}`, "unsigned", "want a non-negative integer"},
		{"signed above 2^53-1", `{"signed":9007199254740992,"unsigned":0,"float":0}`, "signed", "want an integer within"},
		{"signed below -(2^53-1)", `{"signed":-9007199254740992,"unsigned":0,"float":0}`, "signed", "want an integer within"},
		{"unsigned above 2^53-1", `{"signed":0,"unsigned":9007199254740992,"float":0}`, "unsigned", "want a non-negative integer within"},
		{"huge integer overflow for int", `{"signed":99999999999999999999,"unsigned":0,"float":0}`, "signed", "want an integer"},
		{"float overflow", `{"signed":0,"unsigned":0,"float":1e400}`, "float", "want a finite number"},
	} {
		t.Run("reject "+tc.name, func(t *testing.T) {
			tree, err := document.ReadJSON(strings.NewReader(tc.json))
			if err != nil {
				t.Fatalf("ReadJSON failed before Decode: %v", err)
			}
			var got numDoc
			err = document.Decode(tree, &got)
			fieldErrs, ok := errors.AsType[document.Errors](err)
			if !ok {
				t.Fatalf("error %v is not document.Errors", err)
			}
			assertOnlyPaths(t, err, tc.path)
			if !strings.Contains(fieldErrs[0].Err.Error(), tc.want) {
				t.Errorf("%s error %q does not contain %q", tc.path, fieldErrs[0].Err, tc.want)
			}
		})
	}
}

func TestJSONRejectsNullWithFieldPaths(t *testing.T) {
	type nullDoc struct {
		Name   string                   `json:"name"`
		Limit  document.Optional[int]   `json:"limit"`
		Origin point                    `json:"origin"`
		Window document.Optional[point] `json:"window"`
		Ratio  map[string]float64       `json:"ratio"`
		Tags   []string                 `json:"tags"`
		Items  []point                  `json:"items"`
	}

	input := `{
		"name": null,
		"limit": null,
		"origin": null,
		"window": null,
		"ratio": {"sid": null},
		"tags": ["ok", null],
		"items": [null],
		"bogus": null
	}`
	tree, err := document.ReadJSON(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	var got nullDoc
	err = document.Decode(tree, &got)
	fieldErrs, ok := errors.AsType[document.Errors](err)
	if !ok {
		t.Fatalf("error %v is not document.Errors", err)
	}
	wantPaths := []string{"bogus", "items[0]", "limit", "name", "origin", "ratio.sid", "tags[1]", "window"}
	assertOnlyPaths(t, err, wantPaths...)
	for _, fe := range fieldErrs {
		wantMsg := "must not be null"
		if fe.Path == "bogus" {
			wantMsg = "unknown key"
		}
		if !strings.Contains(fe.Err.Error(), wantMsg) {
			t.Errorf("%s error %q does not contain %q", fe.Path, fe.Err, wantMsg)
		}
	}
}

func TestReadJSONRejectsInvalidStructure(t *testing.T) {
	for _, tc := range []struct {
		name string
		json string
		want string
	}{
		{"empty", "", "empty input"},
		{"whitespace", "   \n\t ", "empty input"},
		{"null root", "null", "root must be a JSON object"},
		{"array root", "[1, 2]", "root must be a JSON object"},
		{"number root", "42", "root must be a JSON object"},
		{"string root", `"hello"`, "root must be a JSON object"},
		{"bool root", "true", "root must be a JSON object"},
		{"trailing object", "{}{}", "trailing token"},
		{"trailing number", "{} 1", "trailing token"},
		{"trailing garbage", "{} nope", "read JSON document"},
		{"duplicate root key", `{"a": 1, "a": 2}`, `duplicate key "a"`},
		{"duplicate nested key", `{"origin": {"x_mm": 1, "x_mm": 2}}`, `duplicate key "origin.x_mm"`},
		{"duplicate key in array", `{"items": [{"x_mm": 1, "x_mm": 2}]}`, `duplicate key "items[0].x_mm"`},
		{"syntax error", `{"a": }`, "read JSON document"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := document.ReadJSON(strings.NewReader(tc.json))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("ReadJSON(%q) err = %v, want containing %q", tc.json, err, tc.want)
			}
		})
	}
}

func TestMarshalJSONRejectsUnrepresentableValues(t *testing.T) {
	type numDoc struct {
		Signed   int64   `json:"signed"`
		Unsigned uint64  `json:"unsigned"`
		Float    float64 `json:"float"`
	}
	const tooBig = int64(1 << 53)
	for _, tc := range []struct {
		name string
		doc  numDoc
		want string
	}{
		{"NaN", numDoc{Float: math.NaN()}, "non-finite"},
		{"+Inf", numDoc{Float: math.Inf(1)}, "non-finite"},
		{"-Inf", numDoc{Float: math.Inf(-1)}, "non-finite"},
		{"signed above 2^53-1", numDoc{Signed: tooBig}, "exceeds"},
		{"signed below -(2^53-1)", numDoc{Signed: -tooBig}, "exceeds"},
		{"unsigned above 2^53-1", numDoc{Unsigned: uint64(tooBig)}, "exceeds"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := document.MarshalJSON(tc.doc)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("MarshalJSON(%s) err = %v, want containing %q", tc.name, err, tc.want)
			}
		})
	}
}

func TestReadAndReadFileHandleTOMLAndJSON(t *testing.T) {
	want := complete()
	jsonBytes, err := document.MarshalJSON(want)
	if err != nil {
		t.Fatal(err)
	}
	var tomlBuf bytes.Buffer
	if err := document.Write(&tomlBuf, want); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "query.json")
	tomlPath := filepath.Join(dir, "query.toml")
	extlessJSON := filepath.Join(dir, "query")
	if err := os.WriteFile(jsonPath, jsonBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tomlPath, tomlBuf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(extlessJSON, append([]byte("  \n"), jsonBytes...), 0o600); err != nil {
		t.Fatal(err)
	}

	for name, load := range map[string]func() (map[string]any, error){
		"Read JSON": func() (map[string]any, error) {
			return document.Read(bytes.NewReader(append([]byte("\n\t"), jsonBytes...)))
		},
		"Read TOML":       func() (map[string]any, error) { return document.Read(bytes.NewReader(tomlBuf.Bytes())) },
		"ReadFile .json":  func() (map[string]any, error) { return document.ReadFile(jsonPath) },
		"ReadFile .toml":  func() (map[string]any, error) { return document.ReadFile(tomlPath) },
		"ReadFile no ext": func() (map[string]any, error) { return document.ReadFile(extlessJSON) },
	} {
		t.Run(name, func(t *testing.T) {
			tree, err := load()
			if err != nil {
				t.Fatal(err)
			}
			var got sample
			if err := document.Decode(tree, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}

	// A .json file with non-object JSON gets a JSON error, not a TOML error.
	badJSON := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(badJSON, []byte("[1, 2]"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := document.ReadFile(badJSON); err == nil || !strings.Contains(err.Error(), "root must be a JSON object") {
		t.Errorf("ReadFile(bad.json) = %v, want JSON root error", err)
	}
}
