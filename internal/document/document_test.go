package document_test

import (
	"errors"
	"math"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/document"
)

// angle stands for a named scalar type such as an angle in degrees.
type angle float64

type point struct {
	XMm float64 `json:"x_mm"`
	YMm float64 `json:"y_mm"`
}

type settings struct {
	Ratio  map[string]float64       `json:"ratio"`
	Window document.Optional[point] `json:"window"`
}

type sample struct {
	Name     string                 `json:"name"`
	Count    int                    `json:"count"`
	Heading  angle                  `json:"heading_deg"`
	Enabled  bool                   `json:"enabled"`
	Origin   point                  `json:"origin"`
	Settings settings               `json:"settings"`
	Tags     []string               `json:"tag"`
	Marks    []float64              `json:"mark"`
	Limit    document.Optional[int] `json:"limit"`
	// Hands, ForkA2CMm, and DeltaDeg mirror the query fields target.hands
	// (optional string), build.fork_a2c_mm (optional float), and
	// landmarks.brp_angle_delta_deg (slice of a named float type).
	Hands     document.Optional[string]  `json:"hands"`
	ForkA2CMm document.Optional[float64] `json:"fork_a2c_mm"`
	DeltaDeg  []angle                    `json:"delta_deg"`
	internal  int
}

// complete is a sample with every field set, including a float that only a
// lossless encoding round-trips and a negative zero.
func complete() sample {
	tenth := 0.1
	return sample{
		Name:    "a b&c",
		Count:   -3,
		Heading: angle(tenth + 0.2),
		Enabled: true,
		Origin:  point{XMm: -216.3, YMm: 722.4},
		Settings: settings{
			Ratio:  map[string]float64{"fox34-120": 20, "sid_d1_100": 1e-7},
			Window: document.Some(point{XMm: 1.5, YMm: -2}),
		},
		Tags:  []string{"first", "second"},
		Marks: []float64{-5, 5},
		Limit: document.Some(0),

		Hands:     document.Some("coupled"),
		ForkA2CMm: document.Some(375.5),
		DeltaDeg:  []angle{-2.5, 0, 7},
	}
}

func decodeValues(t *testing.T, values url.Values) (sample, error) {
	t.Helper()
	tree, err := document.Unflatten(values)
	if err != nil {
		return sample{}, err
	}
	var out sample
	return out, document.Decode(tree, &out)
}

func TestFlattenRoundTrip(t *testing.T) {
	want := complete()
	values := document.Flatten(want)
	got, err := decodeValues(t, values)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip = %+v, want %+v", got, want)
	}
	// Each leaf is one dotted key; a slice of scalars repeats its key.
	if got := values["settings.window.x_mm"]; len(got) != 1 || got[0] != "1.5" {
		t.Errorf("settings.window.x_mm = %q, want [1.5]", got)
	}
	if got := values["tag"]; !reflect.DeepEqual(got, []string{"first", "second"}) {
		t.Errorf("tag = %q, want [first second]", got)
	}
	if got := values["hands"]; !reflect.DeepEqual(got, []string{"coupled"}) {
		t.Errorf("hands = %q, want [coupled]", got)
	}
	if got := values["fork_a2c_mm"]; !reflect.DeepEqual(got, []string{"375.5"}) {
		t.Errorf("fork_a2c_mm = %q, want [375.5]", got)
	}
	if got := values["delta_deg"]; !reflect.DeepEqual(got, []string{"-2.5", "0", "7"}) {
		t.Errorf("delta_deg = %q, want [-2.5 0 7]", got)
	}
	if got := values.Get("settings.ratio.fox34-120"); got != "20" {
		t.Errorf("settings.ratio.fox34-120 = %q, want 20", got)
	}
	// Floats are written losslessly, and -0 is written as 0.
	if got := values.Get("heading_deg"); got != "0.30000000000000004" {
		t.Errorf("heading_deg = %q, want 0.30000000000000004", got)
	}
	values = document.Flatten(sample{Origin: point{XMm: math.Copysign(0, -1)}})
	if got := values.Get("origin.x_mm"); got != "0" {
		t.Errorf("origin.x_mm for -0 = %q, want 0", got)
	}
}

func TestFlattenOmitsUnsetFields(t *testing.T) {
	values := document.Flatten(sample{Name: "x"})
	for _, key := range []string{"limit", "settings.window.x_mm", "tag", "mark", "hands", "fork_a2c_mm", "delta_deg"} {
		if values.Has(key) {
			t.Errorf("Flatten wrote unset or empty %s = %q", key, values[key])
		}
	}
}

const sampleTOML = `
name = "a b&c"
count = -3
heading_deg = 0.30000000000000004
enabled = true
tag = ["first", "second"]
mark = [-5, 5.0]
limit = 0
hands = "coupled"
fork_a2c_mm = 375.5
delta_deg = [-2.5, 0, 7]

[origin]
x_mm = -216.3
y_mm = 722.4

[settings.ratio]
fox34-120 = 20
sid_d1_100 = 1e-7

[settings.window]
x_mm = 1.5
y_mm = -2
`

func TestReadDecodesToTheSameStructAsDottedQuery(t *testing.T) {
	tree, err := document.Read(strings.NewReader(sampleTOML))
	if err != nil {
		t.Fatal(err)
	}
	var fromFile sample
	if err := document.Decode(tree, &fromFile); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fromFile, complete()) {
		t.Errorf("file decodes to %+v, want %+v", fromFile, complete())
	}
	again, err := decodeValues(t, document.Flatten(fromFile))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(again, fromFile) {
		t.Errorf("file → struct → dotted → struct = %+v, want %+v", again, fromFile)
	}
}

func TestOptionalAbsentIsUnset(t *testing.T) {
	values := document.Flatten(complete())
	values.Del("limit")
	values.Del("hands")
	values.Del("fork_a2c_mm")
	values.Del("settings.window.x_mm")
	values.Del("settings.window.y_mm")
	got, err := decodeValues(t, values)
	if err != nil {
		t.Fatal(err)
	}
	if limit, set := got.Limit.Get(); set || limit != 0 {
		t.Errorf("absent limit = (%v, %v), want unset", limit, set)
	}
	if _, set := got.Settings.Window.Get(); set {
		t.Error("absent settings.window is set, want unset")
	}
	if hands, set := got.Hands.Get(); set || hands != "" {
		t.Errorf("absent hands = (%q, %v), want unset", hands, set)
	}
	if a2c, set := got.ForkA2CMm.Get(); set || a2c != 0 {
		t.Errorf("absent fork_a2c_mm = (%v, %v), want unset", a2c, set)
	}
	// An explicit zero is set, not absent.
	values.Set("limit", "0")
	got, err = decodeValues(t, values)
	if err != nil {
		t.Fatal(err)
	}
	if limit, set := got.Limit.Get(); !set || limit != 0 {
		t.Errorf("limit=0 = (%v, %v), want (0, true)", limit, set)
	}
	values.Set("fork_a2c_mm", "0")
	values.Set("hands", "independent")
	got, err = decodeValues(t, values)
	if err != nil {
		t.Fatal(err)
	}
	if a2c, set := got.ForkA2CMm.Get(); !set || a2c != 0 {
		t.Errorf("fork_a2c_mm=0 = (%v, %v), want (0, true)", a2c, set)
	}
	if hands, set := got.Hands.Get(); !set || hands != "independent" {
		t.Errorf("hands=independent = (%q, %v), want set", hands, set)
	}
}

// A form submits an empty input as an empty value, which counts as absent.
func TestBlankValueIsAbsent(t *testing.T) {
	values := document.Flatten(complete())
	values.Set("limit", " ")
	values.Set("count", "")
	_, err := decodeValues(t, values)
	assertRejects(t, err, "count", "", "required")
	assertOnlyPaths(t, err, "count")
}

// A blank key that names no field, or that is malformed, is still rejected.
func TestBlankUnknownOrMalformedKeyIsRejected(t *testing.T) {
	for _, tc := range []struct{ key, want string }{
		{"frame", "unknown key"},
		{"bogus.key", "unknown key"},
		{"origin.z_mm", "unknown key"},
		{"a..b", "empty path segment"},
	} {
		values := document.Flatten(complete())
		values.Set(tc.key, "")
		_, err := decodeValues(t, values)
		path := tc.key
		if tc.key == "bogus.key" {
			path = "bogus"
		}
		assertRejects(t, err, path, "", tc.want)
		assertOnlyPaths(t, err, path)
	}
}

// A blank optional field, scalar or section, decodes as unset.
func TestBlankOptionalIsUnset(t *testing.T) {
	values := document.Flatten(complete())
	values.Set("limit", "")
	values.Set("settings.window.x_mm", "")
	values.Set("settings.window.y_mm", " ")
	values.Set("settings.ratio.sid_d1_100", "")
	got, err := decodeValues(t, values)
	if err != nil {
		t.Fatal(err)
	}
	if _, set := got.Limit.Get(); set {
		t.Error("blank limit is set, want unset")
	}
	if _, set := got.Settings.Window.Get(); set {
		t.Error("blank settings.window is set, want unset")
	}
	if _, present := got.Settings.Ratio["sid_d1_100"]; present {
		t.Error("blank settings.ratio.sid_d1_100 is present, want absent")
	}
	// A blank section still has its unknown keys rejected.
	values.Set("settings.window.z_mm", "")
	_, err = decodeValues(t, values)
	assertRejects(t, err, "settings.window.z_mm", "", "unknown key")
	assertOnlyPaths(t, err, "settings.window.z_mm")
}

// An Optional of a struct round-trips set and unset, and a partly given one
// names its missing field.
func TestOptionalStruct(t *testing.T) {
	for name, window := range map[string]document.Optional[point]{
		"set":   document.Some(point{XMm: -216.3, YMm: 0}),
		"unset": {},
	} {
		want := complete()
		want.Settings.Window = window
		got, err := decodeValues(t, document.Flatten(want))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: round trip = %+v, want %+v", name, got.Settings.Window, want.Settings.Window)
		}
	}
	values := document.Flatten(complete())
	values.Del("settings.window.y_mm")
	_, err := decodeValues(t, values)
	assertRejects(t, err, "settings.window.y_mm", "", "required")
	assertOnlyPaths(t, err, "settings.window.y_mm")
}

// assertRejects checks that err rejects path with the raw text and a message
// containing want.
func assertRejects(t *testing.T, err error, path, raw, want string) {
	t.Helper()
	fieldErrs, ok := errors.AsType[document.Errors](err)
	if !ok {
		t.Fatalf("error %v is not document.Errors", err)
	}
	for _, fieldErr := range fieldErrs {
		if fieldErr.Path != path {
			continue
		}
		if fieldErr.Raw != raw {
			t.Errorf("%s raw = %q, want %q", path, fieldErr.Raw, raw)
		}
		if !strings.Contains(fieldErr.Err.Error(), want) {
			t.Errorf("%s error %q does not contain %q", path, fieldErr.Err, want)
		}
		return
	}
	t.Errorf("error %v does not reject %s", err, path)
}

func assertOnlyPaths(t *testing.T, err error, paths ...string) {
	t.Helper()
	fieldErrs, _ := errors.AsType[document.Errors](err)
	got := make([]string, len(fieldErrs))
	for i, fieldErr := range fieldErrs {
		got[i] = fieldErr.Path
	}
	if !reflect.DeepEqual(got, paths) {
		t.Errorf("rejected paths = %q, want %q", got, paths)
	}
}

func TestDecodeRejectsDottedQueries(t *testing.T) {
	for _, tc := range []struct {
		name, key string
		values    []string
		path, raw string
		want      string
	}{
		{"unknown key", "colour", []string{"red"}, "colour", "red", "unknown key"},
		{"unknown nested key", "origin.z_mm", []string{"1"}, "origin.z_mm", "1", "unknown key"},
		{"integer mismatch", "count", []string{"1.5"}, "count", "1.5", "want an integer"},
		{"float mismatch", "origin.x_mm", []string{"abc"}, "origin.x_mm", "abc", "want a finite number"},
		{"not finite", "heading_deg", []string{"NaN"}, "heading_deg", "NaN", "want a finite number"},
		{"infinite", "origin.y_mm", []string{"-Inf"}, "origin.y_mm", "-Inf", "want a finite number"},
		{"bool mismatch", "enabled", []string{"yes"}, "enabled", "yes", "want true or false"},
		{"map value mismatch", "settings.ratio.fox34-120", []string{"x"}, "settings.ratio.fox34-120", "x", "want a finite number"},
		{"value for a section", "settings.window", []string{"5"}, "settings.window", "5", "want a section"},
		{"repeated single-valued key", "count", []string{"1", "2"}, "count", "1, 2", "takes one value, got 2"},
		{"repeated optional key", "limit", []string{"1", "2"}, "limit", "1, 2", "takes one value, got 2"},
		{"slice element mismatch", "mark", []string{"1", "x"}, "mark", "x", "want a finite number"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := document.Flatten(complete())
			if tc.path == "settings.window" {
				values.Del("settings.window.x_mm")
				values.Del("settings.window.y_mm")
			}
			values[tc.key] = tc.values
			_, err := decodeValues(t, values)
			assertRejects(t, err, tc.path, tc.raw, tc.want)
			assertOnlyPaths(t, err, tc.path)
		})
	}
}

func TestDecodeRejectsMissingRequiredFields(t *testing.T) {
	values := document.Flatten(complete())
	values.Del("name")
	values.Del("origin.y_mm")
	_, err := decodeValues(t, values)
	assertRejects(t, err, "name", "", "required")
	assertRejects(t, err, "origin.y_mm", "", "required")
	assertOnlyPaths(t, err, "name", "origin.y_mm")

	// A missing section names each of its required fields.
	values.Del("origin.x_mm")
	_, err = decodeValues(t, values)
	assertOnlyPaths(t, err, "name", "origin.x_mm", "origin.y_mm")
}

func TestMapKeysMayContainDot(t *testing.T) {
	doc := strings.Replace(sampleTOML, "fox34-120 = 20", `"lithic_carbon_mountain-498x51.5" = 20`, 1)
	tree, err := document.Read(strings.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	var out sample
	if err := document.Decode(tree, &out); err != nil {
		t.Fatalf("Decode rejected dotted map key: %v", err)
	}
	if got := out.Settings.Ratio["lithic_carbon_mountain-498x51.5"]; got != 20 {
		t.Errorf("settings.ratio[dotted] = %v, want 20", got)
	}
	var written strings.Builder
	if err := document.Write(&written, out); err != nil {
		t.Fatal(err)
	}
	roundTree, err := document.Read(strings.NewReader(written.String()))
	if err != nil {
		t.Fatalf("Read written TOML: %v\n%s", err, written.String())
	}
	var round sample
	if err := document.Decode(roundTree, &round); err != nil {
		t.Fatalf("Decode written TOML: %v\n%s", err, written.String())
	}
	if !reflect.DeepEqual(round, out) {
		t.Errorf("round trip = %+v, want %+v", round, out)
	}
}

func TestStructSlicesAndMaps(t *testing.T) {
	type optBox struct {
		Note document.Optional[string] `json:"note"`
	}
	type forkDef struct {
		Model string                   `json:"model"`
		Sub   point                    `json:"sub"`
		Extra document.Optional[point] `json:"extra"`
	}
	type compoundDoc struct {
		Forks   []forkDef         `json:"forks"`
		Boxes   map[string]optBox `json:"boxes"`
		Named   map[string]point  `json:"named"`
		OptList []optBox          `json:"opt_list"`
	}

	want := compoundDoc{
		Forks: []forkDef{
			{Model: "custom_1", Sub: point{XMm: 10, YMm: 20}, Extra: document.Some(point{XMm: 1, YMm: 2})},
			{Model: "custom_2", Sub: point{XMm: -5, YMm: 0}},
		},
		Boxes: map[string]optBox{
			"plain":     {Note: document.Some("kept")},
			"a.b":       {},
			"odd key.1": {Note: document.Some("quoted")},
		},
		Named: map[string]point{
			"fork-498x51.5": {XMm: 498, YMm: 51.5},
		},
		OptList: []optBox{{}, {Note: document.Some("second")}},
	}

	var buf strings.Builder
	if err := document.Write(&buf, want); err != nil {
		t.Fatal(err)
	}
	tree, err := document.Read(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatalf("Read TOML: %v\n%s", err, buf.String())
	}
	var got compoundDoc
	if err := document.Decode(tree, &got); err != nil {
		t.Fatalf("Decode TOML: %v\n%s", err, buf.String())
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TOML round trip:\ngot  %+v\nwant %+v\nTOML:\n%s", got, want, buf.String())
	}

	// Empty slice and empty map decode the same as absent (nil).
	emptyTree, err := document.Read(strings.NewReader("forks = []\n[named]\n"))
	if err != nil {
		t.Fatal(err)
	}
	var emptyGot compoundDoc
	if err := document.Decode(emptyTree, &emptyGot); err != nil {
		t.Fatalf("empty collections: %v", err)
	}
	if emptyGot.Forks != nil || emptyGot.Named != nil {
		t.Errorf("empty collections decoded as non-nil: %+v", emptyGot)
	}

	// Rejection paths inside lists and maps of structs name the index or key.
	for _, tc := range []struct {
		name string
		tree map[string]any
		path string
		want string
	}{
		{
			name: "missing required field in struct slice",
			tree: map[string]any{"forks": []any{map[string]any{"model": "a", "sub": map[string]any{"x_mm": 1.0}}}},
			path: "forks[0].sub.y_mm",
			want: "required",
		},
		{
			name: "unknown key in second slice element",
			tree: map[string]any{"forks": []any{
				map[string]any{"model": "a", "sub": map[string]any{"x_mm": 1.0, "y_mm": 2.0}},
				map[string]any{"model": "b", "sub": map[string]any{"x_mm": 1.0, "y_mm": 2.0}, "bogus": 3},
			}},
			path: "forks[1].bogus",
			want: "unknown key",
		},
		{
			name: "non-section element in struct slice",
			tree: map[string]any{"forks": []any{int64(7)}},
			path: "forks[0]",
			want: "want a section",
		},
		{
			name: "non-list for struct slice",
			tree: map[string]any{"forks": map[string]any{"model": "a"}},
			path: "forks",
			want: "want a list of sections",
		},
		{
			name: "missing field in dotted map-of-structs key",
			tree: map[string]any{"named": map[string]any{"fork.1": map[string]any{"x_mm": 1.0}}},
			path: "named.fork.1.y_mm",
			want: "required",
		},
		{
			name: "non-section value in map of structs",
			tree: map[string]any{"named": map[string]any{"fork.1": int64(5)}},
			path: "named.fork.1",
			want: "want a section",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out compoundDoc
			err := document.Decode(tc.tree, &out)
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

func TestWholeNumberBounds(t *testing.T) {
	type intDoc struct {
		Signed   int64  `json:"signed"`
		Unsigned uint64 `json:"unsigned"`
	}
	const maxSafe = int64(1<<53 - 1)

	for _, tc := range []struct {
		name string
		s    int64
		u    int64
	}{
		{"upper bound", maxSafe, maxSafe},
		{"lower bound", -maxSafe, 0},
	} {
		t.Run("accept "+tc.name, func(t *testing.T) {
			var out intDoc
			if err := document.Decode(map[string]any{"signed": tc.s, "unsigned": tc.u}, &out); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if out.Signed != tc.s || out.Unsigned != uint64(tc.u) {
				t.Errorf("got %+v, want (%d, %d)", out, tc.s, tc.u)
			}
		})
	}

	for _, tc := range []struct {
		name string
		tree map[string]any
		path string
		want string
	}{
		{"signed above 2^53-1", map[string]any{"signed": maxSafe + 1, "unsigned": int64(0)}, "signed", "want an integer within"},
		{"signed below -(2^53-1)", map[string]any{"signed": -(maxSafe + 1), "unsigned": int64(0)}, "signed", "want an integer within"},
		{"unsigned above 2^53-1", map[string]any{"signed": int64(0), "unsigned": maxSafe + 1}, "unsigned", "want a non-negative integer within"},
		{"fraction for integer", map[string]any{"signed": float64(1.0), "unsigned": int64(0)}, "signed", "want an integer"},
	} {
		t.Run("reject "+tc.name, func(t *testing.T) {
			var out intDoc
			err := document.Decode(tc.tree, &out)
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

func TestDecodeRejectsFileTypeMismatches(t *testing.T) {
	for _, tc := range []struct {
		name, from, to  string
		path, raw, want string
	}{
		{"number for text", `name = "a b&c"`, "name = 5", "name", "5", "want text"},
		{"text for a number", "count = -3", `count = "-3"`, "count", "-3", "want an integer"},
		{"float for an integer", "count = -3", "count = 1.5", "count", "1.5", "want an integer"},
		{"list for a single value", "count = -3", "count = [1, 2]", "count", "1, 2", "takes one value, got 2"},
		{"non-finite float", "heading_deg = 0.30000000000000004", "heading_deg = nan", "heading_deg", "NaN", "want a finite number"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree, err := document.Read(strings.NewReader(strings.Replace(sampleTOML, tc.from, tc.to, 1)))
			if err != nil {
				t.Fatal(err)
			}
			var out sample
			err = document.Decode(tree, &out)
			assertRejects(t, err, tc.path, tc.raw, tc.want)
			assertOnlyPaths(t, err, tc.path)
		})
	}
}

// One pass reports every rejected field, ordered by path.
func TestDecodeCollectsEveryError(t *testing.T) {
	values := document.Flatten(complete())
	values.Set("zz", "1")
	values.Set("count", "x")
	values.Del("origin.x_mm")
	values.Set("settings.ratio.sid_d1_100", "y")
	_, err := decodeValues(t, values)
	assertOnlyPaths(t, err, "count", "origin.x_mm", "settings.ratio.sid_d1_100", "zz")
}

func TestUnflattenRejectsMalformedKeys(t *testing.T) {
	for _, tc := range []struct {
		values url.Values
		path   string
		want   string
	}{
		{url.Values{"origin..x_mm": {"1"}}, "origin..x_mm", "empty path segment"},
		{url.Values{".count": {"1"}}, ".count", "empty path segment"},
		{url.Values{"origin": {"1"}, "origin.x_mm": {"2"}}, "origin.x_mm", "both a value and a section"},
	} {
		_, err := document.Unflatten(tc.values)
		assertRejects(t, err, tc.path, tc.values.Get(tc.path), tc.want)
	}
}

func TestUnsupportedTypesPanic(t *testing.T) {
	type item struct {
		XMm float64 `json:"x_mm"`
	}
	for name, v := range map[string]any{
		"slice of slices": &struct {
			Matrix [][]int `json:"matrix"`
		}{},
		"slice of maps": &struct {
			Rows []map[string]int `json:"rows"`
		}{},
		"map of slices": &struct {
			Groups map[string][]int `json:"groups"`
		}{},
		"map of maps": &struct {
			Nested map[string]map[string]int `json:"nested"`
		}{},
		"optional slice": &struct {
			Tags document.Optional[[]string] `json:"tags"`
		}{},
		"optional map": &struct {
			Ratio document.Optional[map[string]float64] `json:"ratio"`
		}{},
		"field without a json tag": &struct{ Name string }{},
		"pointer field": &struct {
			Name *string `json:"name"`
		}{},
		"map with non-string keys": &struct {
			Ratio map[int]float64 `json:"ratio"`
		}{},
	} {
		t.Run(name+"/Decode", func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("Decode did not panic")
				}
			}()
			_ = document.Decode(map[string]any{}, v)
		})
		t.Run(name+"/Flatten", func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("Flatten did not panic")
				}
			}()
			document.Flatten(v)
		})
	}
	t.Run("slice of structs/Flatten", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("Flatten did not panic on slice of structs")
			}
		}()
		document.Flatten(&struct {
			Items []item `json:"items"`
		}{})
	})
}
