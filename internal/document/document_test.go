package document_test

import (
	"bytes"
	"errors"
	"math"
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
// lossless encoding round-trips.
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

func sampleTree(t *testing.T, s sample) map[string]any {
	t.Helper()
	raw, err := document.MarshalJSON(s)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := document.ReadJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func TestReadTOMLDecodesComplete(t *testing.T) {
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
	var written strings.Builder
	if err := document.Write(&written, fromFile); err != nil {
		t.Fatal(err)
	}
	againTree, err := document.Read(strings.NewReader(written.String()))
	if err != nil {
		t.Fatal(err)
	}
	var again sample
	if err := document.Decode(againTree, &again); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(again, fromFile) {
		t.Errorf("file -> struct -> TOML -> struct = %+v, want %+v", again, fromFile)
	}
}

func TestOptionalAbsentIsUnset(t *testing.T) {
	tree := sampleTree(t, complete())
	delete(tree, "limit")
	delete(tree, "hands")
	delete(tree, "fork_a2c_mm")
	delete(tree["settings"].(map[string]any), "window")
	var got sample
	if err := document.Decode(tree, &got); err != nil {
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
	tree["limit"] = int64(0)
	tree["fork_a2c_mm"] = float64(0)
	tree["hands"] = "independent"
	got = sample{}
	if err := document.Decode(tree, &got); err != nil {
		t.Fatal(err)
	}
	if limit, set := got.Limit.Get(); !set || limit != 0 {
		t.Errorf("limit=0 = (%v, %v), want (0, true)", limit, set)
	}
	if a2c, set := got.ForkA2CMm.Get(); !set || a2c != 0 {
		t.Errorf("fork_a2c_mm=0 = (%v, %v), want (0, true)", a2c, set)
	}
	if hands, set := got.Hands.Get(); !set || hands != "independent" {
		t.Errorf("hands=independent = (%q, %v), want set", hands, set)
	}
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
		var got sample
		if err := document.Decode(sampleTree(t, want), &got); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: round trip = %+v, want %+v", name, got.Settings.Window, want.Settings.Window)
		}
	}
	tree := sampleTree(t, complete())
	delete(tree["settings"].(map[string]any)["window"].(map[string]any), "y_mm")
	var out sample
	err := document.Decode(tree, &out)
	assertRejects(t, err, "settings.window.y_mm", "required")
	assertOnlyPaths(t, err, "settings.window.y_mm")
}

// assertRejects checks that err rejects path with a message containing want.
func assertRejects(t *testing.T, err error, path, want string) {
	t.Helper()
	fieldErrs, ok := errors.AsType[document.Errors](err)
	if !ok {
		t.Fatalf("error %v is not document.Errors", err)
	}
	for _, fieldErr := range fieldErrs {
		if fieldErr.Path != path {
			continue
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

func TestDecodeRejectsMissingRequiredFields(t *testing.T) {
	tree := sampleTree(t, complete())
	delete(tree, "name")
	delete(tree["origin"].(map[string]any), "y_mm")
	var out sample
	err := document.Decode(tree, &out)
	assertRejects(t, err, "name", "required")
	assertRejects(t, err, "origin.y_mm", "required")
	assertOnlyPaths(t, err, "name", "origin.y_mm")

	// A missing section names each of its required fields.
	delete(tree, "origin")
	err = document.Decode(tree, &out)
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
			assertRejects(t, err, tc.path, tc.want)
			assertOnlyPaths(t, err, tc.path)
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
			assertRejects(t, err, tc.path, tc.want)
			assertOnlyPaths(t, err, tc.path)
		})
	}
}

func TestDecodeRejectsFileTypeMismatches(t *testing.T) {
	for _, tc := range []struct {
		name, from, to string
		path, want     string
	}{
		{"number for text", `name = "a b&c"`, "name = 5", "name", "want text"},
		{"text for a number", "count = -3", `count = "-3"`, "count", "want an integer"},
		{"float for an integer", "count = -3", "count = 1.5", "count", "want an integer"},
		{"list for a single value", "count = -3", "count = [1, 2]", "count", "takes one value, got 2"},
		{"non-finite float", "heading_deg = 0.30000000000000004", "heading_deg = nan", "heading_deg", "want a finite number"},
		{"scalar for a text list", `tag = ["first", "second"]`, `tag = "first"`, "tag", "want a list"},
		{"scalar for a number list", "mark = [-5, 5.0]", "mark = 5", "mark", "want a list"},
		{"bad element in scalar list", "mark = [-5, 5.0]", `mark = [-5, "x"]`, "mark[1]", "want a number"},
		{"bool mismatch", "enabled = true", `enabled = "yes"`, "enabled", "want true or false"},
		{"scalar for section", "[settings.window]\nx_mm = 1.5\ny_mm = -2", "[settings]\nwindow = 5", "settings.window", "want a section"},
		{"unknown dotted struct key", `name = "a b&c"`, `name = "a b&c"` + "\n" + `"a.b" = 1`, "a.b", "unknown key"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree, err := document.Read(strings.NewReader(strings.Replace(sampleTOML, tc.from, tc.to, 1)))
			if err != nil {
				t.Fatal(err)
			}
			var out sample
			err = document.Decode(tree, &out)
			assertRejects(t, err, tc.path, tc.want)
			assertOnlyPaths(t, err, tc.path)
		})
	}
}

// One pass reports every rejected field, ordered by path.
func TestDecodeCollectsEveryError(t *testing.T) {
	tree := sampleTree(t, complete())
	tree["zz"] = int64(1)
	tree["count"] = "x"
	delete(tree["origin"].(map[string]any), "x_mm")
	tree["settings"].(map[string]any)["ratio"].(map[string]any)["sid_d1_100"] = math.NaN()
	var out sample
	err := document.Decode(tree, &out)
	assertOnlyPaths(t, err, "count", "origin.x_mm", "settings.ratio.sid_d1_100", "zz")
}

func TestUnsupportedTypesPanic(t *testing.T) {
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
		t.Run(name+"/MarshalJSON", func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("MarshalJSON did not panic")
				}
			}()
			_, _ = document.MarshalJSON(v)
		})
	}
}
