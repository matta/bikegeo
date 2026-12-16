package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

type jsonPoint struct {
	XMm float64 `json:"x_mm"`
	YMm float64 `json:"y_mm"`
}

// jsonPose decodes the snake_case JSON representation of pose.Pose.
type jsonPose struct {
	Origin     jsonPoint `json:"origin"`
	HeadingDeg pose.Deg  `json:"heading_deg"`
}

type jsonBoundStatus struct {
	Field   bounds.InputField `json:"field"`
	ValueMm float64           `json:"value_mm"`
	MinMm   *float64          `json:"min_mm"`
	MaxMm   *float64          `json:"max_mm"`
}

type jsonBuildBounds struct {
	SeatpostInsertion jsonBoundStatus `json:"seatpost_insertion"`
	SaddleRailOffset  jsonBoundStatus `json:"saddle_rail_offset"`
	StemSpacers       jsonBoundStatus `json:"stem_spacers"`
}

// jsonResult mirrors the query.CompareResult JSON fields the tests check.
type jsonResult struct {
	PostID string `json:"post_id"`
	Rows   []struct {
		Status        fit.Status          `json:"status"`
		FrameID       string              `json:"frame_id"`
		Size          string              `json:"size"`
		ForkID        string              `json:"fork_id"`
		SagPct        float64             `json:"sag_pct"`
		BRPTarget     jsonPoint           `json:"brp_target"`
		BRPAngleMiss  *pose.Deg           `json:"brp_angle_miss_deg"`
		BRPHeightMiss *float64            `json:"brp_height_miss_mm"`
		RearLimitedBy []bounds.InputField `json:"rear_limited_by"`
		GripTarget    jsonPoint           `json:"grip_target"`
		GripMissRatio float64             `json:"grip_miss_ratio"`
		GripMiss      jsonPoint           `json:"grip_miss"`
		Placement     struct {
			Bounds   jsonBuildBounds `json:"bounds"`
			Settings struct {
				PostInsertMm float64  `json:"post_insert_mm"`
				StemLengthMm float64  `json:"stem_length_mm"`
				StemAngleDeg pose.Deg `json:"stem_angle_deg"`
				SpacersMm    float64  `json:"spacers_mm"`
			} `json:"settings"`
			Frameset struct {
				HeadTubeTop    jsonPose `json:"head_tube_top"`
				FrontAxle      jsonPose `json:"front_axle"`
				EffectiveA2cMm float64  `json:"effective_a2c_mm"`
			} `json:"frameset"`
			Saddle struct {
				BRP jsonPose `json:"brp"`
			} `json:"saddle"`
			Handlebar struct {
				HandGrip jsonPose `json:"hand_grip"`
			} `json:"handlebar"`
		} `json:"placement"`
	} `json:"rows"`
}

// krampusXLFox34 returns the Surly Krampus as the only compare frame, trimmed
// to size XL on the Fox 34 534x44, so compare evaluates its single class-sag
// row instead of the whole catalog.
func krampusXLFox34() []compare.Frame {
	for _, f := range query.CatalogFrames() {
		if f.ID == "surly-krampus" {
			f.Sizes = slices.DeleteFunc(f.Sizes, func(sz compare.Size) bool { return sz.Name != "XL" })
			f.Forks = slices.DeleteFunc(f.Forks, func(fk compare.Fork) bool { return fk.ID != "fox34_120-534x44" })
			return []compare.Frame{f}
		}
	}
	panic("catalog has no surly-krampus")
}

// runCLI runs the CLI with compare ranking krampusXLFox34 and no stdin.
func runCLI(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = runWith(krampusXLFox34, args, nil, &out, &errOut)
	return code, out.String(), errOut.String()
}

// runQueryJSON runs command with q encoded as JSON on stdin.
func runQueryJSON(t *testing.T, command string, q any) (code int, stdout, stderr string) {
	t.Helper()
	raw, err := document.MarshalJSON(q)
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}
	var out, errOut bytes.Buffer
	code = runWith(krampusXLFox34, []string{command, "-"}, bytes.NewReader(raw), &out, &errOut)
	return code, out.String(), errOut.String()
}

// runDocStdin runs command with raw TOML or JSON on stdin.
func runDocStdin(command, raw string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = runWith(krampusXLFox34, []string{command, "-"}, strings.NewReader(raw), &out, &errOut)
	return code, out.String(), errOut.String()
}

// mustJSON encodes v as JSON, failing t on error.
func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := document.MarshalJSON(v)
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}
	return b
}

// mutateQueryJSON encodes base as JSON, applies edit to its decoded map, and
// re-encodes as JSON.
func mutateQueryJSON(t *testing.T, base any, edit func(map[string]any)) string {
	t.Helper()
	tree, err := document.ReadJSON(bytes.NewReader(mustJSON(t, base)))
	if err != nil {
		t.Fatal(err)
	}
	edit(tree)
	out, err := json.Marshal(tree)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func deleteTreePath(tree map[string]any, path string) {
	parts := strings.Split(path, ".")
	cur := tree
	for _, seg := range parts[:len(parts)-1] {
		next, ok := cur[seg].(map[string]any)
		if !ok {
			return
		}
		cur = next
	}
	delete(cur, parts[len(parts)-1])
}

func setTreePath(tree map[string]any, path string, value any) {
	parts := strings.Split(path, ".")
	cur := tree
	for _, seg := range parts[:len(parts)-1] {
		next, ok := cur[seg].(map[string]any)
		if !ok {
			next = map[string]any{}
			cur[seg] = next
		}
		cur = next
	}
	cur[parts[len(parts)-1]] = value
}

// sag20Row returns r's 20% sag row.
func sag20Row(t *testing.T, r jsonResult) int {
	t.Helper()
	for i, row := range r.Rows {
		if row.SagPct == 20 {
			return i
		}
	}
	t.Fatalf("no 20%% sag row in %d rows", len(r.Rows))
	return -1
}

func decodeResult(t *testing.T, stdout string) jsonResult {
	t.Helper()
	var r jsonResult
	if err := json.Unmarshal([]byte(stdout), &r); err != nil {
		t.Fatalf("decode JSON: %v\n%s", err, stdout)
	}
	return r
}

// near reports whether got is within tolerance of want. It is false when either
// value is NaN, so a NaN result fails the check instead of slipping through.
func near(got, want, tolerance float64) bool {
	return math.Abs(got-want) <= tolerance
}

func assertNear(t *testing.T, name string, got, want, tolerance float64) {
	t.Helper()
	if !near(got, want, tolerance) {
		t.Errorf("%s = %.9f, want %.9f (tolerance %g)", name, got, want, tolerance)
	}
}

func isSnakeCaseKey(key string) bool {
	if key == "" || key[0] < 'a' || key[0] > 'z' {
		return false
	}
	for i := 0; i < len(key); i++ {
		c := key[i]
		isLower := c >= 'a' && c <= 'z'
		isDigit := c >= '0' && c <= '9'
		if !isLower && !isDigit && c != '_' {
			return false
		}
	}
	return !strings.HasSuffix(key, "_") && !strings.Contains(key, "__")
}

// assertNullFreeSnakeCaseJSON walks an entire decoded JSON value and fails if
// any value is JSON null or any object key is not lowercase snake_case.
func assertNullFreeSnakeCaseJSON(t *testing.T, raw string) map[string]any {
	t.Helper()
	var root any
	if err := json.Unmarshal([]byte(raw), &root); err != nil {
		t.Fatalf("unmarshal JSON tree: %v\n%s", err, raw)
	}
	var walk func(path string, v any)
	walk = func(path string, v any) {
		if v == nil {
			t.Errorf("%s is JSON null", path)
			return
		}
		switch node := v.(type) {
		case map[string]any:
			for k, child := range node {
				childPath := k
				if path != "" {
					childPath = path + "." + k
				}
				if !isSnakeCaseKey(k) {
					t.Errorf("%s: key %q is not snake_case", childPath, k)
				}
				walk(childPath, child)
			}
		case []any:
			for i, child := range node {
				walk(fmt.Sprintf("%s[%d]", path, i), child)
			}
		}
	}
	walk("", root)
	obj, ok := root.(map[string]any)
	if !ok {
		t.Fatalf("top-level JSON is %T, want object", root)
	}
	return obj
}

func TestRunCompareSingleRowJSON(t *testing.T) {
	const (
		brpX, brpY   = -216.2, 714.0
		gripX, gripY = 472.7, 689.1
	)
	compareQuery := query.StartCompare()
	compareQuery.Limit.RowsPerFrame = document.Some(0)
	compareQuery.Target.BRP = query.TargetPoint{XMm: brpX, YMm: brpY}
	compareQuery.Target.Grip = query.TargetPoint{XMm: gripX, YMm: gripY}
	code, stdout, stderr := runQueryJSON(t, "compare", compareQuery)
	if code != 0 || stderr != "" {
		t.Fatalf("exit %d, stderr %q; want 0, empty", code, stderr)
	}
	assertNullFreeSnakeCaseJSON(t, stdout)
	r := decodeResult(t, stdout)
	if r.PostID != "redshift_shockstop_pro" {
		t.Errorf("PostID %q", r.PostID)
	}
	if len(r.Rows) != 1 {
		t.Fatalf("%d rows, want 1", len(r.Rows))
	}
	row := r.Rows[sag20Row(t, r)]
	if row.FrameID != "surly-krampus" || row.Size != "XL" || row.ForkID != "fox34_120-534x44" || row.SagPct != 20 {
		t.Errorf("row = %s %s %s %v%%", row.FrameID, row.Size, row.ForkID, row.SagPct)
	}
	if row.Status != fit.StatusReached {
		t.Errorf("Status = %q, want %q", row.Status, fit.StatusReached)
	}
	if row.BRPAngleMiss != nil || row.BRPHeightMiss != nil || len(row.RearLimitedBy) != 0 {
		t.Errorf("reached row emitted BRP misses %v, %v and RearLimitedBy=%v, want all omitted", row.BRPAngleMiss, row.BRPHeightMiss, row.RearLimitedBy)
	}
	// Compare CLI JSON against direct query/compare evaluation rather than a
	// hardcoded literal tied to the default handlebar's transfer pitch.
	wantBikeQuery := query.StartBike()
	wantBikeQuery.Frame, wantBikeQuery.Size = "surly-krampus", "XL"
	wantBikeQuery.Build.Fork = "fox34_120-534x44"
	wantBikeQuery.Build.Seatpost = "redshift_shockstop_pro"
	wantBikeQuery.Settings.SagPct = map[string]float64{"fox34_120-534x44": 20}
	wantBikeQuery.Target.BRP = document.Some(query.TargetPoint{XMm: brpX, YMm: brpY})
	wantBikeQuery.Target.Grip = document.Some(query.TargetPoint{XMm: gripX, YMm: gripY})
	wantBike := querytest.MustResolveBike(t, wantBikeQuery)
	wantEval, err := wantBike.Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	wantTop := wantEval.Builds.Builds[0]
	assertNear(t, "GripMissRatio", row.GripMissRatio, wantTop.GripMissRatio(), 1e-9)
	ins := row.Placement.Bounds.SeatpostInsertion
	wantIns := wantTop.Placement().Bounds.SeatpostInsertion
	if ins.MinMm == nil || ins.MaxMm == nil || *ins.MinMm != wantIns.Min || *ins.MaxMm != wantIns.Max || ins.ValueMm != row.Placement.Settings.PostInsertMm {
		t.Errorf("insertion bounds = %+v for fitted insertion %v", ins, row.Placement.Settings.PostInsertMm)
	}
	stem := row.Placement.Settings
	want := wantTop.Placement().Settings
	if stem.StemLengthMm != want.StemLengthMm || stem.StemAngleDeg != want.StemAngleDeg || stem.SpacersMm != want.SpacersMm {
		t.Errorf("stem (%v, %v, %v), want (%v, %v, %v)", stem.StemLengthMm, stem.StemAngleDeg, stem.SpacersMm, want.StemLengthMm, want.StemAngleDeg, want.SpacersMm)
	}

	p := row.Placement
	assertNear(t, "Saddle.BRP.Origin.XMm", p.Saddle.BRP.Origin.XMm, brpX, 1e-6)
	assertNear(t, "Saddle.BRP.Origin.YMm", p.Saddle.BRP.Origin.YMm, brpY, 1e-6)
	assertNear(t, "BRPTarget.XMm", row.BRPTarget.XMm, brpX, 1e-9)
	assertNear(t, "BRPTarget.YMm", row.BRPTarget.YMm, brpY, 1e-9)
	assertNear(t, "GripTarget.XMm", row.GripTarget.XMm, gripX, 1e-9)
	assertNear(t, "GripTarget.YMm", row.GripTarget.YMm, gripY, 1e-9)
	assertNear(t, "Saddle.BRP.HeadingDeg", float64(p.Saddle.BRP.HeadingDeg), 5, 1e-9)
	assertNear(t, "Handlebar.HandGrip.HeadingDeg", float64(p.Handlebar.HandGrip.HeadingDeg), 0, 1e-9)
	if p.Frameset.HeadTubeTop.Origin.YMm <= 600 {
		t.Errorf("Frameset.HeadTubeTop.Origin.YMm = %v, want > 600", p.Frameset.HeadTubeTop.Origin.YMm)
	}
	if p.Frameset.FrontAxle.Origin.XMm <= 600 {
		t.Errorf("Frameset.FrontAxle.Origin.XMm = %v, want > 600", p.Frameset.FrontAxle.Origin.XMm)
	}
}

// A TOML file, a JSON file, TOML on stdin, and JSON on stdin all give the same
// readout.
func TestRunCompareReadsFileAndStdin(t *testing.T) {
	q := query.StartCompare()
	q.Limit.RowsPerFrame = document.Some(0)
	q.Target.BRP = query.TargetPoint{XMm: -216.2, YMm: 714.0}
	q.Target.Grip = query.TargetPoint{XMm: 472.7, YMm: 689.1}

	var tomlBuf bytes.Buffer
	if err := document.Write(&tomlBuf, q); err != nil {
		t.Fatal(err)
	}
	jsonDoc := mustJSON(t, q)

	dir := t.TempDir()
	tomlPath := filepath.Join(dir, "compare.toml")
	jsonPath := filepath.Join(dir, "compare.json")
	if err := os.WriteFile(tomlPath, tomlBuf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(jsonPath, jsonDoc, 0o600); err != nil {
		t.Fatal(err)
	}

	run := func(name string, args []string, stdin io.Reader) string {
		t.Helper()
		var out, errOut bytes.Buffer
		if code := runWith(krampusXLFox34, args, stdin, &out, &errOut); code != 0 || errOut.Len() != 0 || out.Len() == 0 {
			t.Fatalf("%s: exit %d, stderr %q; want 0 with output", name, code, errOut.String())
		}
		return out.String()
	}
	want := run("toml file", []string{"compare", tomlPath}, nil)
	if got := run("json file", []string{"compare", jsonPath}, nil); got != want {
		t.Errorf("JSON file readout differs from TOML file's")
	}
	if got := run("toml stdin", []string{"compare", "-"}, bytes.NewReader(tomlBuf.Bytes())); got != want {
		t.Errorf("TOML stdin readout differs from TOML file's")
	}
	if got := run("json stdin", []string{"compare", "-"}, bytes.NewReader(jsonDoc)); got != want {
		t.Errorf("JSON stdin readout differs from TOML file's")
	}

	var out, errOut bytes.Buffer
	code := runWith(krampusXLFox34, []string{"compare", "-"}, strings.NewReader("[build]\nseatpost = 5\n"), &out, &errOut)
	if code != 2 || !strings.Contains(errOut.String(), "build.seatpost: want text, got 5") {
		t.Errorf("stdin type mismatch: exit %d, stderr %q; want 2 naming build.seatpost", code, errOut.String())
	}
	errOut.Reset()
	code = runWith(krampusXLFox34, []string{"compare", "-"}, strings.NewReader(`{"build":{"seatpost":null}}`), &out, &errOut)
	if code != 2 || !strings.Contains(errOut.String(), "build.seatpost: must not be null") {
		t.Errorf("stdin JSON null: exit %d, stderr %q; want 2 naming build.seatpost", code, errOut.String())
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

// TestRunQueryCommandsReportErrors checks the behavior the query commands
// share through readDocument and their run functions: how a bad argument,
// query, or file is reported. Which values each rule rejects is tested in
// internal/document, internal/query, and internal/compare.
func TestRunQueryCommandsReportErrors(t *testing.T) {
	type errorCase struct {
		name    string
		args    []string
		stdin   string
		wantErr string
	}
	cases := []errorCase{{"unknown subcommand", []string{"nope"}, "", "Unknown command"}}
	// Which rejection each command reports for a decode, resolve, or evaluate
	// failure depends on its own query fields.
	bikeBase := querytest.BikeWithEntrySags(query.StartBike())
	ownRejections := map[string][]errorCase{
		"bike": {
			{"bike decode rejection", []string{"bike", "-"}, mutateQueryJSON(t, bikeBase, func(m map[string]any) { setTreePath(m, "fram", "surly-krampus") }), "fram: unknown key"},
			{"bike resolve rejection", []string{"bike", "-"}, mutateQueryJSON(t, bikeBase, func(m map[string]any) { setTreePath(m, "frame", "nope") }), "frame: "},
			{"bike evaluate rejection", []string{"bike", "-"}, mutateQueryJSON(t, bikeBase, func(m map[string]any) { setTreePath(m, "build.post_insert_mm", 290.5) }), "build.post_insert_mm: "},
		},
		"compare": {
			{"compare decode rejection", []string{"compare", "-"}, mutateQueryJSON(t, query.StartCompare(), func(m map[string]any) { setTreePath(m, "bar_option", "all") }), "bar_option: unknown key"},
			{"compare resolve rejection", []string{"compare", "-"}, mutateQueryJSON(t, query.StartCompare(), func(m map[string]any) { deleteTreePath(m, "target.brp.x_mm") }), "target.brp.x_mm: required"},
		},
		"coverage": {
			{"coverage decode rejection", []string{"coverage", "-"}, mutateQueryJSON(t, query.StartCoverage(), func(m map[string]any) { setTreePath(m, "top", 1) }), "top: unknown key"},
			{"coverage resolve rejection", []string{"coverage", "-"}, mutateQueryJSON(t, query.StartCoverage(), func(m map[string]any) { setTreePath(m, "filter.fork", []any{"unknown"}) }), "filter.fork"},
			{"coverage evaluate rejection", []string{"coverage", "-"}, mutateQueryJSON(t, query.StartCoverage(), func(m map[string]any) {
				setTreePath(m, "target.brp", map[string]any{"x_mm": -200.0, "y_mm": 700.0})
				setTreePath(m, "target.grip", map[string]any{"x_mm": -200.0, "y_mm": 700.0})
			}), "BRP to HandGrip distance"},
		},
	}
	for _, command := range queryCommands {
		name := command.name
		cases = append(cases,
			errorCase{name + " missing arg", []string{name}, "", command.usageLine()},
			errorCase{name + " too many args", []string{name, "a.toml", "b.toml"}, "", command.usageLine()},
			errorCase{name + " bad JSON stdin", []string{name, "-"}, "{not json", "read JSON document"},
			errorCase{name + " bad TOML stdin", []string{name, "-"}, "frame = [", "read TOML document"},
			errorCase{name + " missing file", []string{name, "no-such-query.toml"}, "", "no-such-query.toml"},
		)
		cases = append(cases, ownRejections[name]...)
	}
	for _, tc := range cases {
		var stdout, stderr bytes.Buffer
		var in io.Reader
		if tc.stdin != "" {
			in = strings.NewReader(tc.stdin)
		}
		code := runWith(krampusXLFox34, tc.args, in, &stdout, &stderr)
		if code != 2 || stdout.Len() != 0 || !strings.Contains(stderr.String(), tc.wantErr) {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want 2, empty, containing %q", tc.name, code, stdout.String(), stderr.String(), tc.wantErr)
		}
	}
}

// TestRunQueryCommandsReportFailedWrite checks that a result that cannot be
// written exits 1, not 2: the query was fine.
func TestRunQueryCommandsReportFailedWrite(t *testing.T) {
	for _, command := range queryCommands {
		var errOut bytes.Buffer
		raw := mustJSON(t, command.start())
		code := runWith(krampusXLFox34, []string{command.name, "-"}, bytes.NewReader(raw), failingWriter{}, &errOut)
		if code != 1 || !strings.Contains(errOut.String(), "encode JSON") {
			t.Errorf("%s: exit %d, stderr %q; want 1, containing \"encode JSON\"", command.name, code, errOut.String())
		}
	}
}

// jsonBike mirrors the query.BikeResult JSON fields the bike tests check.
type jsonBike struct {
	FrameID        string `json:"frame_id"`
	Size           string `json:"size"`
	ForkID         string `json:"fork_id"`
	PostID         string `json:"post_id"`
	AllForkOptions bool   `json:"all_fork_options"`
	Placement      struct {
		Settings struct {
			PostInsertMm float64  `json:"post_insert_mm"`
			RailOffsetMm float64  `json:"rail_offset_mm"`
			RailPitchDeg pose.Deg `json:"rail_pitch_deg"`
			StemLengthMm float64  `json:"stem_length_mm"`
			StemAngleDeg pose.Deg `json:"stem_angle_deg"`
			SpacersMm    float64  `json:"spacers_mm"`
		} `json:"settings"`
		Frameset struct {
			HeadTubeTop jsonPose `json:"head_tube_top"`
		} `json:"frameset"`
		Saddle struct {
			BRP jsonPose `json:"brp"`
		} `json:"saddle"`
		Handlebar struct {
			HandGrip jsonPose `json:"hand_grip"`
		} `json:"handlebar"`
	} `json:"placement"`
	Fit *struct {
		Status        fit.SubmittedStatus `json:"status"`
		BRPTarget     *jsonPoint          `json:"brp_target"`
		BRPMiss       *jsonPoint          `json:"brp_miss"`
		BRPAngleMiss  *pose.Deg           `json:"brp_angle_miss_deg"`
		BRPHeightMiss *float64            `json:"brp_height_miss_mm"`
		RearLimitedBy []bounds.InputField `json:"rear_limited_by"`
		GripTarget    *jsonPoint          `json:"grip_target"`
		GripMissRatio *float64            `json:"grip_miss_ratio"`
		GripMiss      *jsonPoint          `json:"grip_miss"`
	} `json:"fit"`
	SaddleFit *struct {
		Status        fit.Status          `json:"status"`
		BRPTarget     jsonPoint           `json:"brp_target"`
		BRPAngleMiss  *pose.Deg           `json:"brp_angle_miss_deg"`
		BRPHeightMiss *float64            `json:"brp_height_miss_mm"`
		LimitedBy     []bounds.InputField `json:"limited_by"`
		Placement     struct {
			Settings struct {
				PostInsertMm float64  `json:"post_insert_mm"`
				RailOffsetMm float64  `json:"rail_offset_mm"`
				RailPitchDeg pose.Deg `json:"rail_pitch_deg"`
			} `json:"settings"`
		} `json:"placement"`
	} `json:"saddle_fit"`
	Builds *struct {
		Evaluated int `json:"evaluated"`
		Builds    []struct {
			ForkID        string              `json:"fork_id"`
			Status        fit.Status          `json:"status"`
			BRPTarget     *jsonPoint          `json:"brp_target"`
			BRPAngleMiss  *pose.Deg           `json:"brp_angle_miss_deg"`
			BRPHeightMiss *float64            `json:"brp_height_miss_mm"`
			RearLimitedBy []bounds.InputField `json:"rear_limited_by"`
			GripTarget    jsonPoint           `json:"grip_target"`
			GripMissRatio float64             `json:"grip_miss_ratio"`
			GripMiss      jsonPoint           `json:"grip_miss"`
			Placement     struct {
				Settings struct {
					PostInsertMm float64  `json:"post_insert_mm"`
					RailOffsetMm float64  `json:"rail_offset_mm"`
					RailPitchDeg pose.Deg `json:"rail_pitch_deg"`
					StemLengthMm float64  `json:"stem_length_mm"`
					StemAngleDeg pose.Deg `json:"stem_angle_deg"`
					SpacersMm    float64  `json:"spacers_mm"`
				} `json:"settings"`
				Frameset struct {
					EffectiveA2cMm float64 `json:"effective_a2c_mm"`
				} `json:"frameset"`
			} `json:"placement"`
		} `json:"builds"`
	} `json:"builds"`
}

func decodeBike(t *testing.T, stdout string) jsonBike {
	t.Helper()
	var r jsonBike
	if err := json.Unmarshal([]byte(stdout), &r); err != nil {
		t.Fatalf("decode JSON: %v\n%s", err, stdout)
	}
	return r
}

func TestRunBikeDefaultAndWinningBuildJSON(t *testing.T) {
	code, stdout, stderr := runQueryJSON(t, "bike", query.StartBike())
	if code != 0 || stderr != "" {
		t.Fatalf("bike: exit %d, stderr %q; want 0, empty", code, stderr)
	}
	assertNullFreeSnakeCaseJSON(t, stdout)
	r := decodeBike(t, stdout)
	if r.FrameID != query.StartBike().Frame || r.Size != "L" || r.ForkID != "lithic_carbon_mountain-495x44" ||
		r.PostID != "redshift_shockstop_pro" {
		t.Errorf("IDs = %s %s %s %s", r.FrameID, r.Size, r.ForkID, r.PostID)
	}
	post, ok := catalog.SeatpostByID("redshift_shockstop_pro")
	if !ok {
		t.Fatal("catalog has no default seatpost")
	}
	if want := post.Part.InsertionLimits().Midpoint(); r.Placement.Settings.PostInsertMm != want {
		t.Errorf("PostInsertMm = %v, want the %v midpoint", r.Placement.Settings.PostInsertMm, want)
	}
	assertNear(t, "default rail pitch", float64(r.Placement.Settings.RailPitchDeg), float64(catalog.DefaultSaddle().Part.LevelRailPitchDeg()), 1e-9)
	start, err := query.StartBike().Resolve()
	if err != nil {
		t.Fatalf("StartBike().Resolve: %v", err)
	}
	wantDefault, err := start.Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("StartBike Evaluate: %v", err)
	}
	wantBrp := *start.BrpTarget
	if r.Fit == nil || r.Fit.Status != wantDefault.Fit.Status() || r.Fit.GripMissRatio == nil {
		t.Fatalf("default Fit = %+v, want status %q with grip_miss_ratio", r.Fit, wantDefault.Fit.Status())
	}
	wantDefaultGripMissRatio, _ := wantDefault.Fit.GripMissRatio()
	assertNear(t, "default Fit.GripMissRatio", *r.Fit.GripMissRatio, wantDefaultGripMissRatio, 1e-9)
	if r.SaddleFit == nil || r.SaddleFit.Status != wantDefault.SaddleFit.Status() {
		t.Fatalf("default SaddleFit = %+v, want status %q", r.SaddleFit, wantDefault.SaddleFit.Status())
	}
	switch r.SaddleFit.Status {
	case fit.StatusRearLimit:
		if r.SaddleFit.BRPAngleMiss == nil || r.SaddleFit.BRPHeightMiss != nil || len(r.SaddleFit.LimitedBy) == 0 {
			t.Fatalf("rear_limit SaddleFit = %+v, want brp_angle_miss_deg and limited_by alone", r.SaddleFit)
		}
	case fit.StatusReached:
		if r.SaddleFit.BRPAngleMiss != nil || r.SaddleFit.BRPHeightMiss != nil || len(r.SaddleFit.LimitedBy) != 0 {
			t.Fatalf("reached SaddleFit = %+v, want no BRP miss and empty limited_by", r.SaddleFit)
		}
	case fit.StatusHandsOutOfRange, fit.StatusHeightOutOfRange:
		t.Fatalf("unexpected SaddleFit status %q", r.SaddleFit.Status)
	}
	assertNear(t, "default SaddleFit.BRPTarget.X", r.SaddleFit.BRPTarget.XMm, wantBrp.X(), 1e-9)
	assertNear(t, "default SaddleFit.BRPTarget.Y", r.SaddleFit.BRPTarget.YMm, wantBrp.Y(), 1e-9)
	if r.Builds == nil || r.Builds.Evaluated <= 0 || r.Builds.Evaluated != wantDefault.Builds.Evaluated || len(r.Builds.Builds) != query.RankedBuildLimit {
		t.Fatalf("Builds = %+v, want > 0 (%d) evaluated, %d builds", r.Builds, wantDefault.Builds.Evaluated, query.RankedBuildLimit)
	}
	top := r.Builds.Builds[0]
	if top.Status != wantDefault.Builds.Builds[0].Status() {
		t.Errorf("default top build Status = %q, want %q", top.Status, wantDefault.Builds.Builds[0].Status())
	}
	startGrip := *start.GripTarget
	wantGripX, wantGripY := startGrip.X(), startGrip.Y()
	switch top.Status {
	case fit.StatusRearLimit:
		if top.BRPAngleMiss == nil || len(top.RearLimitedBy) == 0 {
			t.Fatalf("rear_limit top build = %+v, want brp_angle_miss_deg and rear_limited_by", top)
		}
		// The coupled HandGrip target moves by placed − target BRP.
		placed := wantDefault.Builds.Builds[0].Placement().Saddle.BRP.Origin()
		wantGripX += placed.X() - wantBrp.X()
		wantGripY += placed.Y() - wantBrp.Y()
		wantAngleMiss := bounds.NewBRPPolar(wantBrp).ChartAngle() - bounds.NewBRPPolar(placed).ChartAngle()
		assertNear(t, "default top build brp_angle_miss_deg", float64(*top.BRPAngleMiss), float64(wantAngleMiss), 1e-9)
	case fit.StatusReached, fit.StatusHandsOutOfRange:
		if top.BRPAngleMiss != nil || top.BRPHeightMiss != nil || len(top.RearLimitedBy) != 0 {
			t.Fatalf("%s top build = %+v, want no BRP miss and empty rear_limited_by", top.Status, top)
		}
	case fit.StatusHeightOutOfRange:
		t.Fatalf("default top build = %+v, want the starting target's BRP height reachable", top)
	}
	assertNear(t, "default top build GripTarget.X vs the starting grip target", top.GripTarget.XMm, wantGripX, 1e-9)
	assertNear(t, "default top build GripTarget.Y vs the starting grip target", top.GripTarget.YMm, wantGripY, 1e-9)
	wantGrip := wantDefault.Builds.Builds[0].GripTarget()
	assertNear(t, "default top build GripTarget.X", top.GripTarget.XMm, wantGrip.X(), 1e-9)
	assertNear(t, "default top build GripTarget.Y", top.GripTarget.YMm, wantGrip.Y(), 1e-9)
	if r.Placement.Frameset.HeadTubeTop.Origin == (jsonPoint{}) || r.Placement.Saddle.BRP.Origin == (jsonPoint{}) {
		t.Errorf("HeadTubeTop %+v / BRP %+v must be non-zero", r.Placement.Frameset.HeadTubeTop, r.Placement.Saddle.BRP)
	}

	// Submit a bike's top candidate build: it matches query evaluation and rank 1 stays unchanged.
	selection := query.StartBike()
	selection.Frame, selection.Size = "surly-krampus", "XL"
	selection.Build.Fork = "fox34_120-534x44"
	selection.Build.Seatpost = "redshift_shockstop_pro"
	selection.Settings.SagPct = map[string]float64{"fox34_120-534x44": 20}
	selection.Target.BRP = document.Some(query.TargetPoint{XMm: -216.2, YMm: 714.0})
	selection.Target.Grip = document.Some(query.TargetPoint{XMm: 472.7, YMm: 689.1})
	selected := querytest.MustResolveBike(t, selection)
	selectedEval, err := selected.Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate(selection): %v", err)
	}
	best := selectedEval.Builds.Builds[0]
	st := best.Placement().Settings
	winningQuery := selection
	winningQuery.Build.PostInsertMm = document.Some(st.PostInsertMm)
	winningQuery.Build.RailOffsetMm = document.Some(st.RailOffsetMm)
	winningQuery.Build.SpacersMm = st.SpacersMm
	winningQuery.Build.Stem = best.StemID()
	code, stdout, stderr = runQueryJSON(t, "bike", querytest.BikeWithEntrySags(winningQuery))
	if code != 0 || stderr != "" {
		t.Fatalf("winning: exit %d, stderr %q; want 0, empty", code, stderr)
	}
	assertNullFreeSnakeCaseJSON(t, stdout)
	r = decodeBike(t, stdout)
	if r.Builds == nil || len(r.Builds.Builds) == 0 || r.Builds.Builds[0].Status != best.Status() {
		t.Fatalf("winning = %+v", r)
	}
	if r.Fit == nil || r.Fit.Status != fit.SubmittedReached || r.Fit.BRPMiss != nil || r.Fit.BRPAngleMiss != nil || len(r.Fit.RearLimitedBy) != 0 || r.Fit.GripMissRatio == nil {
		t.Fatalf("winning Fit = %+v, want reached with grip_miss_ratio and no brp_miss or rear_limited_by", r.Fit)
	}
	assertNear(t, "winning submitted Fit.GripMissRatio", *r.Fit.GripMissRatio, best.GripMissRatio(), 1e-9)
	if r.SaddleFit == nil || r.SaddleFit.Status != fit.StatusReached || r.SaddleFit.BRPAngleMiss != nil || len(r.SaddleFit.LimitedBy) != 0 {
		t.Fatalf("winning SaddleFit = %+v, want reached without brp_miss or limited_by", r.SaddleFit)
	}
	assertNear(t, "winning submitted PostInsertMm", r.Placement.Settings.PostInsertMm, st.PostInsertMm, 1e-9)
	assertNear(t, "winning submitted RailOffsetMm", r.Placement.Settings.RailOffsetMm, st.RailOffsetMm, 1e-9)
	assertNear(t, "winning submitted RailPitchDeg", float64(r.Placement.Settings.RailPitchDeg), float64(st.RailPitchDeg), 1e-9)
	assertNear(t, "winning submitted StemLengthMm", r.Placement.Settings.StemLengthMm, st.StemLengthMm, 1e-9)
	assertNear(t, "winning submitted StemAngleDeg", float64(r.Placement.Settings.StemAngleDeg), float64(st.StemAngleDeg), 1e-9)
	assertNear(t, "winning submitted SpacersMm", r.Placement.Settings.SpacersMm, st.SpacersMm, 1e-9)
	assertNear(t, "winning submitted BRP X", r.Placement.Saddle.BRP.Origin.XMm, best.Placement().Saddle.BRP.Origin().X(), 1e-6)
	assertNear(t, "winning submitted BRP Y", r.Placement.Saddle.BRP.Origin.YMm, best.Placement().Saddle.BRP.Origin().Y(), 1e-6)
	assertNear(t, "winning submitted HandGrip X", r.Placement.Handlebar.HandGrip.Origin.XMm, best.Placement().Handlebar.HandGrip.Origin().X(), 1e-6)
	assertNear(t, "winning submitted HandGrip Y", r.Placement.Handlebar.HandGrip.Origin.YMm, best.Placement().Handlebar.HandGrip.Origin().Y(), 1e-6)
	wantBike := querytest.MustResolveBike(t, winningQuery)
	wantEval, err := wantBike.Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate(winning): %v", err)
	}
	assertNear(t, "winning top build GripMissRatio", r.Builds.Builds[0].GripMissRatio, wantEval.Builds.Builds[0].GripMissRatio(), 1e-9)

	noTargets := query.StartBike()
	noTargets.Target = query.BikeTarget{}
	code, stdout, stderr = runQueryJSON(t, "bike", noTargets)
	if code != 0 || stderr != "" {
		t.Fatalf("targets off: exit %d, stderr %q", code, stderr)
	}
	assertNullFreeSnakeCaseJSON(t, stdout)
	r = decodeBike(t, stdout)
	if r.Fit != nil || r.SaddleFit != nil || r.Builds != nil {
		t.Errorf("targets off: Fit %v, SaddleFit %v, Builds %v; want all nil", r.Fit, r.SaddleFit, r.Builds)
	}

}

func assertPlacementJSONContract(t *testing.T, path string, raw any) {
	t.Helper()
	sortedKeys := func(obj map[string]any) []string {
		return slices.Sorted(maps.Keys(obj))
	}
	requireObj := func(subPath string, v any) map[string]any {
		t.Helper()
		obj, ok := v.(map[string]any)
		if !ok {
			t.Fatalf("%s is %T, want JSON object", subPath, v)
		}
		return obj
	}
	assertKeys := func(subPath string, obj map[string]any, want []string) {
		t.Helper()
		if got := sortedKeys(obj); !slices.Equal(got, want) {
			t.Errorf("%s keys = %v, want %v", subPath, got, want)
		}
	}

	p := requireObj(path, raw)
	assertKeys(path, p, []string{
		"bounds", "frameset", "handlebar", "saddle", "seatpost", "settings", "state", "stem", "summary",
	})
	assertKeys(path+".settings", requireObj(path+".settings", p["settings"]), []string{
		"fork_a2c_mm", "lower_cup_mm", "post_insert_mm", "rail_offset_mm", "rail_pitch_deg",
		"sag_pct", "spacers_mm", "stem_angle_deg", "stem_length_mm", "wheel_radius_mm",
	})
	frameset := requireObj(path+".frameset", p["frameset"])
	assertKeys(path+".frameset", frameset, []string{
		"bb", "effective_a2c_mm", "fork_rake_mm", "fork_steerer_base", "front_axle",
		"front_tire_contact", "head_tube_bottom", "head_tube_top", "lower_cup_bottom",
		"rear_axle", "rear_tire_contact", "seat_axis", "seat_tube_top", "wheel_radius_mm",
	})
	bbPose := requireObj(path+".frameset.bb", frameset["bb"])
	assertKeys(path+".frameset.bb", bbPose, []string{"heading_deg", "origin"})
	assertKeys(path+".frameset.bb.origin", requireObj(path+".frameset.bb.origin", bbPose["origin"]), []string{"x_mm", "y_mm"})

	assertKeys(path+".seatpost", requireObj(path+".seatpost", p["seatpost"]), []string{
		"exposed_mm", "rail_pivot", "seat_tube_top", "shaft_top",
	})
	assertKeys(path+".saddle", requireObj(path+".saddle", p["saddle"]), []string{
		"brp", "rail_center", "rail_clamp", "rail_pivot", "sit_bones",
	})
	assertKeys(path+".stem", requireObj(path+".stem", p["stem"]), []string{
		"bar_clamp", "cover_top", "head_tube_top", "spacer_top", "steerer_clamp",
	})
	assertKeys(path+".handlebar", requireObj(path+".handlebar", p["handlebar"]), []string{
		"bar_center", "bar_clamp", "hand_grip",
	})

	boundsObj := requireObj(path+".bounds", p["bounds"])
	assertKeys(path+".bounds", boundsObj, []string{
		"saddle_rail_offset", "seatpost_insertion", "stem_spacers",
	})
	for _, bk := range []string{"saddle_rail_offset", "seatpost_insertion", "stem_spacers"} {
		assertKeys(path+".bounds."+bk, requireObj(path+".bounds."+bk, boundsObj[bk]), []string{
			"field", "max_mm", "min_mm", "value_mm",
		})
	}

	assertKeys(path+".summary", requireObj(path+".summary", p["summary"]), []string{
		"brp_height_mm", "brp_to_grip_dist_mm", "ett_mm", "leveled_bb_drop_mm",
		"leveled_head_tube_deg", "leveled_reach_mm", "leveled_seat_tube_deg", "leveled_stack_mm",
		"pitch_deg", "rc_wb_ratio_pct", "rear_center_mm", "seat_axis_to_post_top_mm",
		"sit_bones_to_grip_rise_mm", "trail_mm", "wheelbase_mm",
	})
}

func TestRunBikeAndCompareStatusTaggedNullFreeJSONContract(t *testing.T) {
	sortedKeys := func(obj map[string]any) []string {
		return slices.Sorted(maps.Keys(obj))
	}

	bikeBase := func(frame, size, fork, post string) query.Bike {
		q := querytest.BikeWithEntrySags(query.StartBike())
		q.Frame, q.Size = frame, size
		q.Build.Fork, q.Build.Seatpost = fork, post
		q.Target = query.BikeTarget{}
		return q
	}
	krampusBase := func() query.Bike {
		return bikeBase("surly-krampus", "XL", "fox34_120-534x44", "setback_15")
	}
	fenrirBase := func() query.Bike {
		return bikeBase("otso-fenrir-stainless", "L", "sid_d1_110", "redshift_shockstop_pro")
	}
	reachableBRP := query.TargetPoint{XMm: -216.2, YMm: 714.0}
	clampedBRP := query.TargetPoint{XMm: -260.0, YMm: 714.0}
	reachableHnd := query.TargetPoint{XMm: 472.7, YMm: 689.1}
	farHnd := query.TargetPoint{XMm: 700.0, YMm: 743.0}

	// Build a fitted Krampus query whose submitted saddle and front cockpit
	// reach both targets so we cover the submitted-build "reached" and
	// "hands_out_of_range" statuses directly in addition to unfitted
	// "saddle_off_target" and "rear_limit".
	krampusSeedQ := krampusBase()
	krampusSeedQ.Target = query.BikeTarget{
		BRP:   document.Some(reachableBRP),
		Grip:  document.Some(reachableHnd),
		Hands: document.Some(query.HandsCoupled),
	}
	krampusSeed := querytest.MustResolveBike(t, krampusSeedQ)
	krampusEval, err := krampusSeed.Evaluate(1)
	if err != nil {
		t.Fatalf("Evaluate(krampusSeed): %v", err)
	}
	krampusTop := krampusEval.Builds.Builds[0]
	krampusWin := krampusTop.Placement().Settings
	withKrampusFittedRear := func(q query.Bike) query.Bike {
		q.Build.PostInsertMm = document.Some(krampusWin.PostInsertMm)
		q.Build.RailOffsetMm = document.Some(krampusWin.RailOffsetMm)
		return q
	}
	withKrampusFittedFront := func(q query.Bike) query.Bike {
		q.Build.Stem = krampusTop.StemID()
		q.Build.SpacersMm = krampusWin.SpacersMm
		return q
	}

	fenrirSeedQ := fenrirBase()
	fenrirSeedQ.Target.BRP = document.Some(clampedBRP)
	fenrirSeed := querytest.MustResolveBike(t, fenrirSeedQ)
	fenrirEval, err := fenrirSeed.Evaluate(1)
	if err != nil {
		t.Fatalf("Evaluate(fenrirSeed): %v", err)
	}
	fenrirStop := fenrirEval.SaddleFit.Placement().Settings
	withFenrirFittedRear := func(q query.Bike) query.Bike {
		q.Build.PostInsertMm = document.Some(fenrirStop.PostInsertMm)
		q.Build.RailOffsetMm = document.Some(fenrirStop.RailOffsetMm)
		return q
	}
	withTargets := func(q query.Bike, brp, grip *query.TargetPoint, hands string) query.Bike {
		if brp != nil {
			q.Target.BRP = document.Some(*brp)
		}
		if grip != nil {
			q.Target.Grip = document.Some(*grip)
		}
		if hands != "" {
			q.Target.Hands = document.Some(hands)
		}
		return q
	}

	// 1. bikegeo bike across all target combinations and statuses using explicit
	// build and target inputs (independent of catalog defaults).
	bikeCases := []struct {
		name             string
		query            query.Bike
		wantTopKeys      []string
		wantFitKeys      []string
		wantFitStatus    string
		wantSaddleKeys   []string
		wantSaddleStatus string
		wantBuildKeys    []string
		wantBuildStatus  string
	}{
		{
			name:        "both targets off",
			query:       krampusBase(),
			wantTopKeys: []string{"all_fork_options", "assumed_inputs", "fork_id", "frame_id", "placement", "post_id", "size", "stem_id"},
		},
		{
			name:             "grip off, saddle unfitted off target",
			query:            withTargets(krampusBase(), &reachableBRP, nil, ""),
			wantTopKeys:      []string{"all_fork_options", "assumed_inputs", "fit", "fork_id", "frame_id", "placement", "post_id", "saddle_fit", "size", "stem_id"},
			wantFitKeys:      []string{"brp_miss", "brp_target", "status"},
			wantFitStatus:    "saddle_off_target",
			wantSaddleKeys:   []string{"assumed_inputs", "brp_target", "placement", "status"},
			wantSaddleStatus: "reached",
		},
		{
			name:             "grip off, saddle fitted reached",
			query:            withTargets(withKrampusFittedRear(krampusBase()), &reachableBRP, nil, ""),
			wantTopKeys:      []string{"all_fork_options", "assumed_inputs", "fit", "fork_id", "frame_id", "placement", "post_id", "saddle_fit", "size", "stem_id"},
			wantFitKeys:      []string{"brp_target", "status"},
			wantFitStatus:    "reached",
			wantSaddleKeys:   []string{"assumed_inputs", "brp_target", "placement", "status"},
			wantSaddleStatus: "reached",
		},
		{
			name:             "grip off, unfitted saddle on rear_limit frame",
			query:            withTargets(fenrirBase(), &clampedBRP, nil, ""),
			wantTopKeys:      []string{"all_fork_options", "assumed_inputs", "fit", "fork_id", "frame_id", "placement", "post_id", "saddle_fit", "size", "stem_id"},
			wantFitKeys:      []string{"brp_miss", "brp_target", "status"},
			wantFitStatus:    "saddle_off_target",
			wantSaddleKeys:   []string{"assumed_inputs", "brp_angle_miss_deg", "brp_target", "limited_by", "placement", "status"},
			wantSaddleStatus: "rear_limit",
		},
		{
			name:             "grip off, fitted saddle rear_limit",
			query:            withTargets(withFenrirFittedRear(fenrirBase()), &clampedBRP, nil, ""),
			wantTopKeys:      []string{"all_fork_options", "assumed_inputs", "fit", "fork_id", "frame_id", "placement", "post_id", "saddle_fit", "size", "stem_id"},
			wantFitKeys:      []string{"brp_angle_miss_deg", "brp_target", "rear_limited_by", "status"},
			wantFitStatus:    "rear_limit",
			wantSaddleKeys:   []string{"assumed_inputs", "brp_angle_miss_deg", "brp_target", "limited_by", "placement", "status"},
			wantSaddleStatus: "rear_limit",
		},
		{
			name:            "brp off, hands reached",
			query:           withTargets(withKrampusFittedFront(krampusBase()), nil, &reachableHnd, query.HandsFixed),
			wantTopKeys:     []string{"all_fork_options", "assumed_inputs", "builds", "fit", "fork_id", "frame_id", "placement", "post_id", "size", "stem_id"},
			wantFitKeys:     []string{"grip_miss", "grip_miss_ratio", "grip_target", "status"},
			wantFitStatus:   "reached",
			wantBuildKeys:   []string{"assumed_inputs", "fork_id", "grip_miss", "grip_miss_ratio", "grip_target", "placement", "status", "stem_id"},
			wantBuildStatus: "reached",
		},
		{
			name:            "brp off, hands_out_of_range",
			query:           withTargets(fenrirBase(), nil, &farHnd, query.HandsFixed),
			wantTopKeys:     []string{"all_fork_options", "assumed_inputs", "builds", "fit", "fork_id", "frame_id", "placement", "post_id", "size", "stem_id"},
			wantFitKeys:     []string{"grip_miss", "grip_miss_ratio", "grip_target", "status"},
			wantFitStatus:   "hands_out_of_range",
			wantBuildKeys:   []string{"assumed_inputs", "fork_id", "grip_miss", "grip_miss_ratio", "grip_target", "placement", "status", "stem_id"},
			wantBuildStatus: "hands_out_of_range",
		},
		{
			name:             "both targets active, unfitted saddle_off_target",
			query:            withTargets(krampusBase(), &reachableBRP, &reachableHnd, query.HandsCoupled),
			wantTopKeys:      []string{"all_fork_options", "assumed_inputs", "builds", "fit", "fork_id", "frame_id", "placement", "post_id", "saddle_fit", "size", "stem_id"},
			wantFitKeys:      []string{"brp_miss", "brp_target", "grip_miss", "grip_miss_ratio", "grip_target", "status"},
			wantFitStatus:    "saddle_off_target",
			wantSaddleKeys:   []string{"assumed_inputs", "brp_target", "placement", "status"},
			wantSaddleStatus: "reached",
			wantBuildKeys:    []string{"assumed_inputs", "brp_target", "fork_id", "grip_miss", "grip_miss_ratio", "grip_target", "placement", "status", "stem_id"},
			wantBuildStatus:  "reached",
		},
		{
			name:             "both targets active, fitted reached",
			query:            withTargets(withKrampusFittedFront(withKrampusFittedRear(krampusBase())), &reachableBRP, &reachableHnd, query.HandsCoupled),
			wantTopKeys:      []string{"all_fork_options", "assumed_inputs", "builds", "fit", "fork_id", "frame_id", "placement", "post_id", "saddle_fit", "size", "stem_id"},
			wantFitKeys:      []string{"brp_target", "grip_miss", "grip_miss_ratio", "grip_target", "status"},
			wantFitStatus:    "reached",
			wantSaddleKeys:   []string{"assumed_inputs", "brp_target", "placement", "status"},
			wantSaddleStatus: "reached",
			wantBuildKeys:    []string{"assumed_inputs", "brp_target", "fork_id", "grip_miss", "grip_miss_ratio", "grip_target", "placement", "status", "stem_id"},
			wantBuildStatus:  "reached",
		},
		{
			name:             "both targets active, fitted hands_out_of_range",
			query:            withTargets(withKrampusFittedRear(krampusBase()), &reachableBRP, &farHnd, query.HandsCoupled),
			wantTopKeys:      []string{"all_fork_options", "assumed_inputs", "builds", "fit", "fork_id", "frame_id", "placement", "post_id", "saddle_fit", "size", "stem_id"},
			wantFitKeys:      []string{"brp_target", "grip_miss", "grip_miss_ratio", "grip_target", "status"},
			wantFitStatus:    "hands_out_of_range",
			wantSaddleKeys:   []string{"assumed_inputs", "brp_target", "placement", "status"},
			wantSaddleStatus: "reached",
			wantBuildKeys:    []string{"assumed_inputs", "brp_target", "fork_id", "grip_miss", "grip_miss_ratio", "grip_target", "placement", "status", "stem_id"},
			wantBuildStatus:  "hands_out_of_range",
		},
		{
			name:             "both targets active, fitted rear_limit",
			query:            withTargets(withFenrirFittedRear(fenrirBase()), &clampedBRP, &reachableHnd, query.HandsCoupled),
			wantTopKeys:      []string{"all_fork_options", "assumed_inputs", "builds", "fit", "fork_id", "frame_id", "placement", "post_id", "saddle_fit", "size", "stem_id"},
			wantFitKeys:      []string{"brp_angle_miss_deg", "brp_target", "grip_miss", "grip_miss_ratio", "grip_target", "rear_limited_by", "status"},
			wantFitStatus:    "rear_limit",
			wantSaddleKeys:   []string{"assumed_inputs", "brp_angle_miss_deg", "brp_target", "limited_by", "placement", "status"},
			wantSaddleStatus: "rear_limit",
			wantBuildKeys:    []string{"assumed_inputs", "brp_angle_miss_deg", "brp_target", "fork_id", "grip_miss", "grip_miss_ratio", "grip_target", "placement", "rear_limited_by", "status", "stem_id"},
			wantBuildStatus:  "rear_limit",
		},
		{
			// A BRP target 1 m above BB is beyond every seatpost extension.
			name:             "both targets active, unfitted saddle at height_out_of_range",
			query:            withTargets(fenrirBase(), &query.TargetPoint{XMm: -216, YMm: 1000}, &reachableHnd, query.HandsCoupled),
			wantTopKeys:      []string{"all_fork_options", "assumed_inputs", "builds", "fit", "fork_id", "frame_id", "placement", "post_id", "saddle_fit", "size", "stem_id"},
			wantFitKeys:      []string{"brp_miss", "brp_target", "grip_miss", "grip_miss_ratio", "grip_target", "status"},
			wantFitStatus:    "saddle_off_target",
			wantSaddleKeys:   []string{"assumed_inputs", "brp_height_miss_mm", "brp_target", "limited_by", "placement", "status"},
			wantSaddleStatus: "height_out_of_range",
			wantBuildKeys:    []string{"assumed_inputs", "brp_height_miss_mm", "brp_target", "fork_id", "grip_miss", "grip_miss_ratio", "grip_target", "placement", "rear_limited_by", "status", "stem_id"},
			wantBuildStatus:  "height_out_of_range",
		},
	}

	for _, tc := range bikeCases {
		t.Run("bike/"+tc.name, func(t *testing.T) {
			code, stdout, stderr := runQueryJSON(t, "bike", tc.query)
			if code != 0 || stderr != "" {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
			root := assertNullFreeSnakeCaseJSON(t, stdout)
			if got := sortedKeys(root); !slices.Equal(got, tc.wantTopKeys) {
				t.Errorf("top-level keys = %v, want %v", got, tc.wantTopKeys)
			}
			assertPlacementJSONContract(t, "placement", root["placement"])

			if tc.wantFitKeys != nil {
				bf, _ := root["fit"].(map[string]any)
				if got := sortedKeys(bf); !slices.Equal(got, tc.wantFitKeys) {
					t.Errorf("fit keys = %v, want %v", got, tc.wantFitKeys)
				}
				if got, _ := bf["status"].(string); got != tc.wantFitStatus {
					t.Errorf("fit.status = %q, want %q", got, tc.wantFitStatus)
				}
			}

			if tc.wantSaddleKeys != nil {
				sf, _ := root["saddle_fit"].(map[string]any)
				if got := sortedKeys(sf); !slices.Equal(got, tc.wantSaddleKeys) {
					t.Errorf("saddle_fit keys = %v, want %v", got, tc.wantSaddleKeys)
				}
				if got, _ := sf["status"].(string); got != tc.wantSaddleStatus {
					t.Errorf("saddle_fit.status = %q, want %q", got, tc.wantSaddleStatus)
				}
				assertPlacementJSONContract(t, "saddle_fit.placement", sf["placement"])
			}
			if tc.wantBuildKeys != nil {
				buildsWrap, _ := root["builds"].(map[string]any)
				if got := sortedKeys(buildsWrap); !slices.Equal(got, []string{"builds", "evaluated"}) {
					t.Errorf("builds wrapper keys = %v, want [builds evaluated]", got)
				}
				rows, _ := buildsWrap["builds"].([]any)
				if len(rows) == 0 {
					t.Fatal("builds.builds is empty")
				}
				for i, rawRow := range rows {
					row, _ := rawRow.(map[string]any)
					if got := sortedKeys(row); !slices.Equal(got, tc.wantBuildKeys) {
						t.Errorf("build[%d] keys = %v, want %v", i, got, tc.wantBuildKeys)
					}
					assertPlacementJSONContract(t, fmt.Sprintf("builds.builds[%d].placement", i), row["placement"])
				}
				first, _ := rows[0].(map[string]any)
				if got, _ := first["status"].(string); got != tc.wantBuildStatus {
					t.Errorf("build[0].status = %q, want %q", got, tc.wantBuildStatus)
				}
			}
		})
	}

	// 2. bikegeo compare across all 3 row statuses using explicit inputs.
	compareWith := func(post string, brp, grip query.TargetPoint) query.Compare {
		q := query.StartCompare()
		q.Build.Seatpost = post
		q.Limit.RowsPerFrame = document.Some(0)
		q.Target.BRP = brp
		q.Target.Grip = grip
		return q
	}
	compareCases := []struct {
		name        string
		query       query.Compare
		wantStatus  string
		wantRowKeys []string
	}{
		{
			name:        "reached",
			query:       compareWith("setback_15", reachableBRP, reachableHnd),
			wantStatus:  "reached",
			wantRowKeys: []string{"assumed_inputs", "brp_target", "fork_id", "frame_id", "grip_miss", "grip_miss_ratio", "grip_target", "placement", "sag_pct", "size", "status", "stem_id"},
		},
		{
			name:        "hands_out_of_range",
			query:       compareWith("setback_15", reachableBRP, farHnd),
			wantStatus:  "hands_out_of_range",
			wantRowKeys: []string{"assumed_inputs", "brp_target", "fork_id", "frame_id", "grip_miss", "grip_miss_ratio", "grip_target", "placement", "sag_pct", "size", "status", "stem_id"},
		},
		{
			name:        "rear_limit",
			query:       compareWith("redshift_shockstop_pro", query.TargetPoint{XMm: -320.0, YMm: 714.0}, reachableHnd),
			wantStatus:  "rear_limit",
			wantRowKeys: []string{"assumed_inputs", "brp_angle_miss_deg", "brp_target", "fork_id", "frame_id", "grip_miss", "grip_miss_ratio", "grip_target", "placement", "rear_limited_by", "sag_pct", "size", "status", "stem_id"},
		},
	}

	for _, tc := range compareCases {
		t.Run("compare/"+tc.name, func(t *testing.T) {
			code, stdout, stderr := runQueryJSON(t, "compare", tc.query)
			if code != 0 || stderr != "" {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
			root := assertNullFreeSnakeCaseJSON(t, stdout)
			wantTop := []string{"post_id", "rows"}
			if got := sortedKeys(root); !slices.Equal(got, wantTop) {
				t.Errorf("compare top-level keys = %v, want %v", got, wantTop)
			}
			rows, _ := root["rows"].([]any)
			if len(rows) != 1 {
				t.Fatalf("len(rows) = %d, want 1", len(rows))
			}
			first, _ := rows[0].(map[string]any)
			if got := sortedKeys(first); !slices.Equal(got, tc.wantRowKeys) {
				t.Errorf("compare row keys = %v, want %v", got, tc.wantRowKeys)
			}
			if got, _ := first["status"].(string); got != tc.wantStatus {
				t.Errorf("compare row status = %q, want %q", got, tc.wantStatus)
			}
			assertPlacementJSONContract(t, "rows[0].placement", first["placement"])
		})
	}
}

func TestRunBikeSaddleTopPitchSetsEveryBuildRailPitchJSON(t *testing.T) {
	q := querytest.BikeWithEntrySags(query.StartBike())
	q.Settings.SaddleTopPitchDeg = -5
	q.Build.RailOffsetMm = document.Some(4.0)
	q.Target.BRP = document.Optional[query.TargetPoint]{}
	q.Target.Hands = document.Some(query.HandsFixed)
	q.Settings.ForkOptions = query.ForkOptionsAll
	code, stdout, stderr := runQueryJSON(t, "bike", q)
	if code != 0 || stderr != "" {
		t.Fatalf("exit %d, stderr %q; want 0, empty", code, stderr)
	}
	assertNullFreeSnakeCaseJSON(t, stdout)
	r := decodeBike(t, stdout)
	assertNear(t, "submitted rail pitch", float64(r.Placement.Settings.RailPitchDeg), 0, 1e-9)
	assertNear(t, "submitted BRP heading", float64(r.Placement.Saddle.BRP.HeadingDeg), 0, 1e-9)
	if r.SaddleFit != nil {
		t.Fatalf("no BRP target SaddleFit = %+v, want nil", r.SaddleFit)
	}
	if r.Builds == nil || len(r.Builds.Builds) == 0 {
		t.Fatal("missing candidate builds")
	}
	for _, row := range r.Builds.Builds {
		assertNear(t, "ranked rail pitch", float64(row.Placement.Settings.RailPitchDeg), 0, 1e-9)
		assertNear(t, "ranked rail offset", row.Placement.Settings.RailOffsetMm, 4, 1e-9)
		assertNear(t, "ranked insertion", row.Placement.Settings.PostInsertMm, r.Placement.Settings.PostInsertMm, 1e-9)
	}

	qBrp := querytest.BikeWithEntrySags(query.StartBike())
	qBrp.Settings.SaddleTopPitchDeg = -5
	qBrp.Target.Grip = document.Optional[query.TargetPoint]{}
	qBrp.Target.Hands = document.Optional[string]{}
	code, stdout, stderr = runQueryJSON(t, "bike", qBrp)
	if code != 0 || stderr != "" {
		t.Fatalf("no grip target: exit %d, stderr %q; want 0, empty", code, stderr)
	}
	assertNullFreeSnakeCaseJSON(t, stdout)
	rWithBrp := decodeBike(t, stdout)
	if rWithBrp.SaddleFit == nil {
		t.Fatal("missing saddle fit when BRP target is active")
	}
	assertNear(t, "fitted rail pitch", float64(rWithBrp.SaddleFit.Placement.Settings.RailPitchDeg), 0, 1e-9)
}

// sagCases are SID D1 forks at a set seated sag, with the dynamic
// axle-to-crown length each places at on the bike.
var sagCases = []struct {
	id             string
	dynamicA2cMm   float64
	wantSagPercent float64
}{
	{"sid_d1_100", 489.5, 15}, // 504.5 mm less 15 mm
	{"sid_d1_100", 484.5, 20}, // 504.5 mm less 20 mm
	{"sid_d1_110", 498, 15},   // 514.5 mm less 16.5 mm
	{"sid_d1_110", 492.5, 20}, // 514.5 mm less 22 mm
	{"sid_d1_120", 500.5, 20}, // 524.5 mm less 24 mm

}

// TestRunBikeSetSag checks `bikegeo bike` places a fork at the sag the query
// sets, so its ranked builds carry the expected dynamic length.
func TestRunBikeSetSag(t *testing.T) {
	for _, tc := range sagCases {
		q := querytest.BikeWithEntrySags(query.StartBike())
		q.Build.Fork = tc.id
		q.Settings.SagPct[tc.id] = tc.wantSagPercent
		code, stdout, stderr := runQueryJSON(t, "bike", q)
		if code != 0 || stderr != "" {
			t.Fatalf("bike fork=%s: exit %d, stderr %q", tc.id, code, stderr)
		}
		r := decodeBike(t, stdout)
		if r.ForkID != tc.id || r.Builds == nil || len(r.Builds.Builds) == 0 {
			t.Fatalf("%s: fork %q, builds %+v", tc.id, r.ForkID, r.Builds)
		}
		for _, build := range r.Builds.Builds {
			assertNear(t, tc.id+" ranked build dynamic A2C", build.Placement.Frameset.EffectiveA2cMm, tc.dynamicA2cMm, 1e-9)
		}
	}
}

// TestRunCompareSetSag checks the compare CLI evaluates a fork at the sag the
// query sets.
func TestRunCompareSetSag(t *testing.T) {
	for _, tc := range sagCases {
		frames := func() []compare.Frame {
			for _, f := range query.CatalogFrames() {
				if f.ID == "otso-fenrir-stainless" {
					f.Sizes = slices.DeleteFunc(f.Sizes, func(sz compare.Size) bool { return sz.Name != "L" })
					f.Forks = slices.DeleteFunc(f.Forks, func(fk compare.Fork) bool { return fk.ID != tc.id })
					return []compare.Frame{f}
				}
			}
			panic("catalog has no otso-fenrir-stainless")
		}
		q := query.StartCompare()
		q.Limit.RowsPerFrame = document.Some(0)
		q.Settings.SagPct = maps.Clone(q.Settings.SagPct)
		q.Settings.SagPct[tc.id] = tc.wantSagPercent
		var out, errOut bytes.Buffer
		if code := runWith(frames, []string{"compare", "-"}, bytes.NewReader(mustJSON(t, q)), &out, &errOut); code != 0 || errOut.Len() != 0 {
			t.Fatalf("compare %s: exit %d, stderr %q", tc.id, code, errOut.String())
		}
		r := decodeResult(t, out.String())
		if len(r.Rows) != 1 {
			t.Fatalf("%s: %d rows, want 1", tc.id, len(r.Rows))
		}
		row := r.Rows[0]
		assertNear(t, tc.id+" row sag", row.SagPct, tc.wantSagPercent, 1e-9)
		assertNear(t, tc.id+" row dynamic A2C", row.Placement.Frameset.EffectiveA2cMm, tc.dynamicA2cMm, 1e-9)
	}
}

// The CLI applies no setting of its own, so an incomplete query is rejected.
func TestRunRejectsQueriesMissingGripOval(t *testing.T) {
	starts := map[string]any{
		"bike":     querytest.BikeWithEntrySags(query.StartBike()),
		"compare":  query.StartCompare(),
		"coverage": query.StartCoverage(),
	}
	for command, base := range starts {
		for _, path := range []string{"settings.grip_oval.semi_minor_mm", "settings.grip_oval.semi_major_mm", "settings.grip_oval.major_axis_heading_deg"} {
			raw := mutateQueryJSON(t, base, func(m map[string]any) { deleteTreePath(m, path) })
			code, stdout, stderr := runDocStdin(command, raw)
			if code != 2 || stdout != "" || !strings.Contains(stderr, path+": required") {
				t.Errorf("%s without %s: exit %d, stderr %q; want 2 naming the path", command, path, code, stderr)
			}
		}
	}
	code, stdout, stderr := runDocStdin("bike", "{}")
	if code != 2 || stdout != "" || !strings.Contains(stderr, "frame: required") {
		t.Errorf("empty bike JSON: exit %d, stderr %q; want 2 naming frame", code, stderr)
	}
}

// The CLI applies no seated sag of its own, so a query that evaluates a
// suspension fork without one is rejected, naming the fork.
func TestRunRejectsMissingSag(t *testing.T) {
	bikeSID := querytest.BikeWithEntrySags(query.StartBike())
	bikeSID.Build.Fork = "sid_d1_100"
	starts := map[string]any{
		"bike":     bikeSID,
		"compare":  query.StartCompare(),
		"coverage": query.StartCoverage(),
	}
	for command, base := range starts {
		raw := mutateQueryJSON(t, base, func(m map[string]any) { deleteTreePath(m, "settings.sag_pct.sid_d1_100") })
		var stdout, stderr bytes.Buffer
		code := runWith(query.CatalogFrames, []string{command, "-"}, strings.NewReader(raw), &stdout, &stderr)
		if want := `settings.sag_pct.sid_d1_100: required: suspension fork "sid_d1_100" needs a seated sag`; code != 2 || stdout.Len() != 0 || !strings.Contains(stderr.String(), want) {
			t.Errorf("%s: exit %d, stderr %q; want 2 naming %q", command, code, stderr.String(), want)
		}
	}
}

// TestRunBikeReadsEveryDocumentForm runs the starting bike query as a TOML
// file, a JSON file, TOML on stdin, and JSON on stdin, and gets the same
// readout from each.
func TestRunBikeReadsEveryDocumentForm(t *testing.T) {
	tomlPath := filepath.Join("..", "..", "data", query.StartBikeFile)
	tomlBytes, err := os.ReadFile(tomlPath)
	if err != nil {
		t.Fatal(err)
	}
	jsonBytes := mustJSON(t, query.StartBike())
	jsonPath := filepath.Join(t.TempDir(), "bike.json")
	if err := os.WriteFile(jsonPath, jsonBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	outputs := map[string]string{}
	for name, tc := range map[string]struct {
		arg   string
		stdin io.Reader
	}{
		"toml file":  {tomlPath, nil},
		"json file":  {jsonPath, nil},
		"toml stdin": {"-", bytes.NewReader(tomlBytes)},
		"json stdin": {"-", bytes.NewReader(jsonBytes)},
	} {
		var stdout, stderr bytes.Buffer
		if code := runWith(krampusXLFox34, []string{"bike", tc.arg}, tc.stdin, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
			t.Fatalf("%s: exit %d, stderr %q", name, code, stderr.String())
		}
		outputs[name] = stdout.String()
	}
	want := outputs["toml file"]
	for name, got := range outputs {
		if got != want {
			t.Errorf("%s gave a different readout from toml file", name)
		}
	}
}

func TestRunBikeSVG(t *testing.T) {
	startFile := filepath.Join("..", "..", "data", query.StartBikeFile)

	var plainOut, plainErr bytes.Buffer
	if code := runWith(krampusXLFox34, []string{"bike", startFile}, nil, &plainOut, &plainErr); code != 0 || plainErr.Len() != 0 {
		t.Fatalf("plain bike: exit %d, stderr %q", code, plainErr.String())
	}

	// Default view ("bike") and explicit "seat" / "stem" views write standalone SVG and keep JSON stdout.
	viewBoxes := map[string]string{}
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"default", []string{"--svg"}, "bike"},
		{"seat", []string{"--view", "seat", "--svg"}, "seat"},
		{"stem", []string{"--view", "stem", "--svg"}, "stem"},
	} {
		t.Run("ok/"+tc.name, func(t *testing.T) {
			svgPath := filepath.Join(t.TempDir(), tc.name+".svg")
			args := append([]string{"bike"}, tc.args...)
			args = append(args, svgPath, startFile)
			var stdout, stderr bytes.Buffer
			if code := runWith(krampusXLFox34, args, nil, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
				t.Fatalf("exit %d, stderr %q", code, stderr.String())
			}
			if stdout.String() != plainOut.String() {
				t.Errorf("JSON stdout with --svg differs from plain bike stdout")
			}
			rawSVG, err := os.ReadFile(svgPath)
			if err != nil {
				t.Fatalf("ReadFile(%s): %v", svgPath, err)
			}
			var doc struct {
				XMLName xml.Name `xml:"svg"`
				View    string   `xml:"data-diagram-view,attr"`
				ViewBox string   `xml:"viewBox,attr"`
				Style   string   `xml:"style"`
			}
			if err := xml.Unmarshal(rawSVG, &doc); err != nil {
				t.Fatalf("invalid SVG XML: %v\n%s", err, rawSVG)
			}
			if doc.XMLName.Space != "http://www.w3.org/2000/svg" {
				t.Errorf("SVG namespace = %q, want http://www.w3.org/2000/svg", doc.XMLName.Space)
			}
			if doc.View != tc.want {
				t.Errorf("data-diagram-view = %q, want %q", doc.View, tc.want)
			}
			if !strings.Contains(doc.Style, "svg.diagram") {
				t.Errorf("embedded <style> missing svg.diagram rule")
			}
			viewBoxes[tc.want] = doc.ViewBox
		})
	}
	if len(viewBoxes) != 3 || viewBoxes["bike"] == viewBoxes["seat"] || viewBoxes["bike"] == viewBoxes["stem"] || viewBoxes["seat"] == viewBoxes["stem"] {
		t.Errorf("expected distinct viewBoxes across views, got %+v", viewBoxes)
	}

	// Rejection cases exit 2 and never create an SVG file.
	badBike := mutateQueryJSON(t, querytest.BikeWithEntrySags(query.StartBike()), func(m map[string]any) { setTreePath(m, "frame", "nope") })
	for _, tc := range []struct {
		name    string
		args    func(svgPath string) []string
		stdin   string
		wantErr string
	}{
		{
			name:    "view_without_svg",
			args:    func(string) []string { return []string{"bike", "--view", "seat", startFile} },
			wantErr: "--view requires --svg",
		},
		{
			name:    "default_view_without_svg",
			args:    func(string) []string { return []string{"bike", "--view", "bike", startFile} },
			wantErr: "--view requires --svg",
		},
		{
			name:    "unknown_view",
			args:    func(p string) []string { return []string{"bike", "--svg", p, "--view", "zoom", startFile} },
			wantErr: "unknown diagram view",
		},
		{
			name:    "invalid_query",
			args:    func(p string) []string { return []string{"bike", "--svg", p, "-"} },
			stdin:   badBike,
			wantErr: "frame: unknown frame",
		},
		{
			name:    "missing_query",
			args:    func(p string) []string { return []string{"bike", "--svg", p} },
			wantErr: bikeCommand.usageLine(),
		},
		{
			name:    "empty_svg_path",
			args:    func(string) []string { return []string{"bike", "--svg", "", startFile} },
			wantErr: "--svg requires a file path",
		},
	} {
		t.Run("reject/"+tc.name, func(t *testing.T) {
			svgPath := filepath.Join(t.TempDir(), "should-not-exist.svg")
			var stdout, stderr bytes.Buffer
			var in io.Reader
			if tc.stdin != "" {
				in = strings.NewReader(tc.stdin)
			}
			code := runWith(krampusXLFox34, tc.args(svgPath), in, &stdout, &stderr)
			if code != 2 || stdout.Len() != 0 || !strings.Contains(stderr.String(), tc.wantErr) {
				t.Errorf("exit %d, stdout %q, stderr %q; want 2, empty, containing %q", code, stdout.String(), stderr.String(), tc.wantErr)
			}
			if _, err := os.Stat(svgPath); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("SVG file %s created on error (stat err = %v)", svgPath, err)
			}
		})
	}
}
