package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/scoring"
)

// jsonPose decodes the exported fields of the CLI's pose JSON. The fields
// of pose.Pose are unexported and cannot be populated by json.Unmarshal.
type jsonPose struct {
	Origin struct {
		X, Y float64
	}
	HeadingDeg pose.Deg
}

// jsonResult mirrors the query.CompareResult fields the tests check.
type jsonResult struct {
	PostID        string
	BarID         string
	AllBarOptions bool
	RowCount      int
	Evaluated     int
	Rows          []struct {
		FrameID     string
		Size        string
		ForkID      string
		SagPct      float64
		HandlebarID string
		Build       struct {
			Placement struct {
				Bounds   assembly.BuildBounds
				Settings struct {
					PostInsertMm float64
					StemLengthMm float64
					StemAngleDeg pose.Deg
					SpacersMm    float64
				}
				Frameset struct {
					HeadTubeTop    jsonPose
					FrontAxle      jsonPose
					EffectiveA2cMm float64
				}
				Saddle struct {
					BRP jsonPose
				}
				Handlebar struct {
					HandGrip jsonPose
				}
			}
			Score struct {
				Tier       string
				Total      float64
				GripR      float64
				Attributes []scoring.AttributeScore
			}
		}
	}
}

// krampusXLFox34 returns the Surly Krampus as the only compare frame, trimmed
// to size XL on the Fox 34 534x44, so compare ranks its three sag rows instead
// of the whole catalog.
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

// runCLI runs the CLI with compare ranking krampusXLFox34.
func runCLI(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = runWith(krampusXLFox34, args, &out, &errOut)
	return code, out.String(), errOut.String()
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

// near reports whether got is within tol of want. It is false when either
// value is NaN, so a NaN result fails the check instead of slipping through.
func near(got, want, tol float64) bool {
	return math.Abs(got-want) <= tol
}

func assertNear(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if !near(got, want, tol) {
		t.Errorf("%s = %.9f, want %.9f (tol %g)", name, got, want, tol)
	}
}

func assertScoreAttributes(t *testing.T, attributes []scoring.AttributeScore) {
	t.Helper()
	if len(attributes) != 9 {
		t.Errorf("got %d attributes, want 9", len(attributes))
	}
	for _, attr := range attributes {
		if attr.Attribute == "Seatpost insertion" || attr.Attribute == "Handlebar sweep" {
			t.Errorf("unexpected %q score", attr.Attribute)
		}
	}
}

func TestRunCompareSingleRowJSON(t *testing.T) {
	const q = "top_per_frame=0"
	code, stdout, stderr := runCLI("compare", q)
	if code != 0 || stderr != "" {
		t.Fatalf("exit %d, stderr %q; want 0, empty", code, stderr)
	}
	r := decodeResult(t, stdout)
	if r.PostID != "redshift_shockstop_pro" {
		t.Errorf("PostID %q", r.PostID)
	}
	if r.RowCount != 1 || len(r.Rows) != 1 {
		t.Fatalf("RowCount %d, %d rows; want 1, 1", r.RowCount, len(r.Rows))
	}
	row := r.Rows[sag20Row(t, r)]
	if row.FrameID != "surly-krampus" || row.Size != "XL" || row.ForkID != "fox34_120-534x44" || row.SagPct != 20 {
		t.Errorf("row = %s %s %s %v%%", row.FrameID, row.Size, row.ForkID, row.SagPct)
	}
	score := row.Build.Score
	if score.Tier != "fits_all" {
		t.Errorf("Tier = %q, want fits_all", score.Tier)
	}
	// Compare CLI JSON against direct query/compare evaluation rather than a
	// hardcoded literal tied to the default handlebar's transfer pitch.
	wantBike, err := query.ParseBike(url.Values{
		"frame": {"surly-krampus"}, "size": {"XL"}, "fork": {"fox34_120-534x44"}, "sag": {"20"},
		"post": {"redshift_shockstop_pro"},
	})
	if err != nil {
		t.Fatalf("ParseBike: %v", err)
	}
	wantEval, err := wantBike.Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	wantTop := wantEval.Builds.Builds[0].Score
	assertNear(t, "Total", score.Total, wantTop.Total, 1e-9)
	assertNear(t, "GripR", score.GripR, wantTop.GripR, 1e-9)
	assertScoreAttributes(t, score.Attributes)
	ins := row.Build.Placement.Bounds.SeatpostInsertion
	wantIns := wantEval.Builds.Builds[0].Placement.Bounds.SeatpostInsertion
	if ins.Min != wantIns.Min || ins.Max != wantIns.Max || ins.Value != row.Build.Placement.Settings.PostInsertMm {
		t.Errorf("insertion bounds = %+v for fitted insertion %v", ins, row.Build.Placement.Settings.PostInsertMm)
	}
	stem := row.Build.Placement.Settings
	want := wantEval.Builds.Builds[0].Placement.Settings
	if stem.StemLengthMm != want.StemLengthMm || stem.StemAngleDeg != want.StemAngleDeg || stem.SpacersMm != want.SpacersMm {
		t.Errorf("stem (%v, %v, %v), want (%v, %v, %v)", stem.StemLengthMm, stem.StemAngleDeg, stem.SpacersMm, want.StemLengthMm, want.StemAngleDeg, want.SpacersMm)
	}

	p := row.Build.Placement
	assertNear(t, "Saddle.BRP.Origin.Y", p.Saddle.BRP.Origin.Y, 722.4, 1e-6)
	assertNear(t, "Saddle.BRP.HeadingDeg", float64(p.Saddle.BRP.HeadingDeg), 5, 1e-9)
	assertNear(t, "Handlebar.HandGrip.HeadingDeg", float64(p.Handlebar.HandGrip.HeadingDeg), 0, 1e-9)
	if p.Frameset.HeadTubeTop.Origin.Y <= 600 {
		t.Errorf("Frameset.HeadTubeTop.Origin.Y = %v, want > 600", p.Frameset.HeadTubeTop.Origin.Y)
	}
	if p.Frameset.FrontAxle.Origin.X <= 600 {
		t.Errorf("Frameset.FrontAxle.Origin.X = %v, want > 600", p.Frameset.FrontAxle.Origin.X)
	}

	code2, stdout2, stderr2 := runCLI("compare", "?"+q)
	if code2 != 0 || stderr2 != "" || stdout2 != stdout {
		t.Errorf("leading ?: exit %d, stderr %q, identical stdout %v; want 0, empty, true", code2, stderr2, stdout2 == stdout)
	}

}

func TestRunCompareHelpAndUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"--help"}} {
		code, stdout, stderr := runCLI(args...)
		if code != 0 || stderr != "" {
			t.Errorf("%v: exit %d, stderr %q; want 0, empty", args, code, stderr)
		}
		if !strings.Contains(stdout, "serve") || !strings.Contains(stdout, "compare") {
			t.Errorf("%v: usage %q does not mention serve and compare", args, stdout)
		}
	}
	code, stdout, stderr := runCLI("compare", "--help")
	if code != 0 || stderr != "" {
		t.Errorf("compare --help: exit %d, stderr %q; want 0, empty", code, stderr)
	}
	if !strings.Contains(stdout, "bikegeo compare [query]") {
		t.Errorf("compare --help: usage %q does not mention the syntax", stdout)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestRunCompareErrors(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		code    int
		wantErr string
	}{
		{"unknown subcommand", []string{"nope"}, 2, "Unknown command"},
		{"too many args", []string{"compare", "a=1", "b=2"}, 2, "Usage: bikegeo compare [query]"},
		{"bad URL escape", []string{"compare", "frame=%zz"}, 2, "invalid query"},
		{"semicolon query", []string{"compare", "frame=surly-krampus;size=XL"}, 2, "invalid query"},
		{"unknown query key", []string{"compare", "bar_option=all"}, 2, "unknown query parameter"},
		{"cleared BRP", []string{"compare", "brp=off"}, 2, "compare requires a BRP target"},
		{"cleared HandGrip", []string{"compare", "grip=off"}, 2, "compare requires a HandGrip target"},
		{"selection key", []string{"compare", "frame=surly-krampus"}, 2, `unknown query parameter "frame"`},
		{"bar roll", []string{"compare", "bar_roll=10"}, 2, `unknown query parameter "bar_roll"`},
		{"rail pitch", []string{"compare", "rail_pitch=-2"}, 2, `unknown query parameter "rail_pitch"`},
	}
	for _, tc := range cases {
		code, stdout, stderr := runCLI(tc.args...)
		if code != tc.code || stdout != "" || !strings.Contains(stderr, tc.wantErr) {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want %d, empty, containing %q", tc.name, code, stdout, stderr, tc.code, tc.wantErr)
		}
	}

	var errOut bytes.Buffer
	code := runWith(krampusXLFox34, []string{"compare"}, failingWriter{}, &errOut)
	if code != 1 || !strings.Contains(errOut.String(), "encode JSON") {
		t.Errorf("failing stdout: exit %d, stderr %q; want 1, containing \"encode JSON\"", code, errOut.String())
	}
}

// jsonBike mirrors the query.BikeResult fields the bike tests check.
type jsonBike struct {
	FrameID        string
	Size           string
	ForkID         string
	BarID          string
	PostID         string
	AllBarOptions  bool
	AllForkOptions bool
	Placement      struct {
		Settings struct {
			PostInsertMm float64
			RailOffsetMm float64
			RailPitchDeg float64
		}
		Frameset struct {
			HeadTubeTop jsonPose
		}
		Saddle struct {
			BRP jsonPose
		}
	}
	Score   *scoring.BuildScore
	Fitting *struct {
		Placement struct {
			Settings struct {
				PostInsertMm float64
				RailOffsetMm float64
				RailPitchDeg float64
			}
		}
	}
	Builds *struct {
		Evaluated int
		Builds    []struct {
			HandlebarID string
			ForkID      string
			Placement   struct {
				Settings struct {
					PostInsertMm float64
					RailOffsetMm float64
					RailPitchDeg float64
				}
				Frameset struct {
					EffectiveA2cMm float64
				}
			}
			Score struct {
				Tier  string
				Total float64
			}
		}
	}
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
	code, stdout, stderr := runCLI("bike")
	if code != 0 || stderr != "" {
		t.Fatalf("bike: exit %d, stderr %q; want 0, empty", code, stderr)
	}
	r := decodeBike(t, stdout)
	if r.FrameID != "otso-fenrir-stainless" || r.Size != "L" || r.ForkID != "lithic_carbon_mountain-495x44" ||
		r.PostID != "redshift_shockstop_pro" {
		t.Errorf("IDs = %s %s %s %s", r.FrameID, r.Size, r.ForkID, r.PostID)
	}
	post, ok := catalog.SeatpostByID(catalog.DefaultSeatpostID)
	if !ok {
		t.Fatal("catalog has no default seatpost")
	}
	if want := post.Part.InsertionLimits().Midpoint(); r.Placement.Settings.PostInsertMm != want {
		t.Errorf("PostInsertMm = %v, want the %v midpoint", r.Placement.Settings.PostInsertMm, want)
	}
	assertNear(t, "default rail pitch", r.Placement.Settings.RailPitchDeg, 5, 1e-9)
	if r.Score == nil || r.Score.Tier != "fits_neither" {
		t.Fatalf("Score = %+v, want fits_neither", r.Score)
	}
	defaults, err := query.DefaultBike().Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate(default): %v", err)
	}
	assertNear(t, "Total", r.Score.Total, defaults.Score.Total, 1e-9)
	assertScoreAttributes(t, r.Score.Attributes)
	target := catalog.DefaultBrpTarget()
	assertNear(t, "BRP X miss", r.Score.BrpMissXMm, target.X()-r.Placement.Saddle.BRP.Origin.X, 1e-9)
	assertNear(t, "BRP Y miss", r.Score.BrpMissYMm, target.Y()-r.Placement.Saddle.BRP.Origin.Y, 1e-9)
	if r.Builds == nil || r.Builds.Evaluated == 0 || len(r.Builds.Builds) != 5 {
		t.Fatalf("Builds = %+v, want some evaluated, 5 builds", r.Builds)
	}
	if r.Placement.Frameset.HeadTubeTop.Origin == (struct{ X, Y float64 }{}) || r.Placement.Saddle.BRP.Origin == (struct{ X, Y float64 }{}) {
		t.Errorf("HeadTubeTop %+v / BRP %+v must be non-zero", r.Placement.Frameset.HeadTubeTop, r.Placement.Saddle.BRP)
	}

	// Submit a bike's top ranked build: it scores as it ranked.
	const selection = "frame=surly-krampus&size=XL&fork=fox34_120-534x44&sag=20&post=redshift_shockstop_pro"
	winQ, err := url.ParseQuery(selection)
	if err != nil {
		t.Fatalf("ParseQuery(selection): %v", err)
	}
	selected, err := query.ParseBike(winQ)
	if err != nil {
		t.Fatalf("ParseBike(selection): %v", err)
	}
	selectedEval, err := selected.Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate(selection): %v", err)
	}
	best := selectedEval.Builds.Builds[0]
	st := best.Placement.Settings
	for key, v := range map[string]float64{
		"post_insert": st.PostInsertMm, "rail_offset": st.RailOffsetMm, "rail_pitch": float64(st.RailPitchDeg),
		"stem_length": st.StemLengthMm, "stem_angle": float64(st.StemAngleDeg), "spacers": st.SpacersMm,
	} {
		winQ.Set(key, query.FormatFloat(v))
	}
	winning := winQ.Encode()
	code, stdout, stderr = runCLI("bike", "?"+winning)
	if code != 0 || stderr != "" {
		t.Fatalf("winning: exit %d, stderr %q; want 0, empty", code, stderr)
	}
	r = decodeBike(t, stdout)
	if r.Score == nil || r.Score.Tier != best.Score.Tier || r.Builds == nil || len(r.Builds.Builds) == 0 {
		t.Fatalf("winning = %+v", r)
	}
	assertNear(t, "winning matches ranked build", r.Score.Total, best.Score.Total, 1e-6)
	wantQ, err := url.ParseQuery(winning)
	if err != nil {
		t.Fatalf("ParseQuery(winning): %v", err)
	}
	wantBike, err := query.ParseBike(wantQ)
	if err != nil {
		t.Fatalf("ParseBike(winning): %v", err)
	}
	wantEval, err := wantBike.Evaluate(query.RankedBuildLimit)
	if err != nil {
		t.Fatalf("Evaluate(winning): %v", err)
	}
	assertNear(t, "winning Total", r.Score.Total, wantEval.Score.Total, 1e-9)
	assertNear(t, "winning top build Total", r.Builds.Builds[0].Score.Total, wantEval.Builds.Builds[0].Score.Total, 1e-9)
	assertNear(t, "winning matches top build", r.Score.Total, r.Builds.Builds[0].Score.Total, 1e-6)
	code2, stdout2, stderr2 := runCLI("bike", winning)
	if code2 != 0 || stderr2 != "" || stdout2 != stdout {
		t.Errorf("without ?: exit %d, stderr %q, identical stdout %v; want 0, empty, true", code2, stderr2, stdout2 == stdout)
	}

	code, stdout, stderr = runCLI("bike", "brp=off&grip=off")
	if code != 0 || stderr != "" {
		t.Fatalf("targets off: exit %d, stderr %q", code, stderr)
	}
	r = decodeBike(t, stdout)
	if r.Score != nil || r.Fitting != nil || r.Builds != nil {
		t.Errorf("targets off: Score %v, Fitting %v, Builds %v; want all nil", r.Score, r.Fitting, r.Builds)
	}

	code, stdout, stderr = runCLI("bike", "stem_length=65&stem_angle=-6")
	if code != 0 || stderr != "" {
		t.Fatalf("off-catalog stem: exit %d, stderr %q", code, stderr)
	}
	r = decodeBike(t, stdout)
	if r.Score != nil || r.Builds == nil {
		t.Errorf("off-catalog stem: Score %v, Builds %v; want nil, non-nil", r.Score, r.Builds)
	}
}

func TestRunBikeManualRailPitchJSON(t *testing.T) {
	code, stdout, stderr := runCLI("bike", "rail_pitch=0&rail_offset=4&brp=off&fork_options=all")
	if code != 0 || stderr != "" {
		t.Fatalf("exit %d, stderr %q; want 0, empty", code, stderr)
	}
	r := decodeBike(t, stdout)
	assertNear(t, "submitted rail pitch", r.Placement.Settings.RailPitchDeg, 0, 1e-9)
	assertNear(t, "submitted BRP heading", float64(r.Placement.Saddle.BRP.HeadingDeg), 0, 1e-9)
	if r.Fitting != nil {
		t.Fatalf("brp=off Fitting = %+v, want nil", r.Fitting)
	}
	if r.Builds == nil || len(r.Builds.Builds) == 0 {
		t.Fatal("missing ranked builds")
	}
	for _, row := range r.Builds.Builds {
		assertNear(t, "ranked rail pitch", row.Placement.Settings.RailPitchDeg, 5, 1e-9)
		assertNear(t, "ranked rail offset", row.Placement.Settings.RailOffsetMm, 4, 1e-9)
		assertNear(t, "ranked insertion", row.Placement.Settings.PostInsertMm, r.Placement.Settings.PostInsertMm, 1e-9)
	}

	code, stdout, stderr = runCLI("bike", "rail_pitch=0&grip=off")
	if code != 0 || stderr != "" {
		t.Fatalf("grip=off: exit %d, stderr %q; want 0, empty", code, stderr)
	}
	rWithBrp := decodeBike(t, stdout)
	if rWithBrp.Fitting == nil {
		t.Fatal("missing saddle fit when BRP target is active")
	}
	assertNear(t, "fitted rail pitch", rWithBrp.Fitting.Placement.Settings.RailPitchDeg, 5, 1e-9)
}

func TestRunBikeHelpAndErrors(t *testing.T) {
	code, stdout, stderr := runCLI("--help")
	if code != 0 || stderr != "" || !strings.Contains(stdout, "serve") || !strings.Contains(stdout, "compare") || !strings.Contains(stdout, "bike") {
		t.Errorf("--help: exit %d, stderr %q, usage %q", code, stderr, stdout)
	}
	code, stdout, stderr = runCLI("bike", "--help")
	if code != 0 || stderr != "" || !strings.Contains(stdout, "bikegeo bike [query]") {
		t.Errorf("bike --help: exit %d, stderr %q, usage %q", code, stderr, stdout)
	}

	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"too many args", []string{"bike", "a=1", "b=2"}, "Usage: bikegeo bike [query]"},
		{"bad URL escape", []string{"bike", "frame=%zz"}, "invalid query"},
		{"semicolon query", []string{"bike", "frame=surly-krampus;size=XL"}, "invalid query"},
		{"unknown query key", []string{"bike", "fram=surly-krampus"}, "unknown query parameter"},
		{"retired key", []string{"bike", "post_ext=200"}, "unknown query parameter"},
		{"unknown frame", []string{"bike", "frame=nope"}, "unknown frame"},
		{"bare multi-variant fork", []string{"bike", "fork=fox34_120"}, "has multiple variants"},
		{"out-of-bounds insertion", []string{"bike", "post=redshift_shockstop_pro&post_insert=275"}, "insertion"},
		{"half target", []string{"bike", "brp_x=-219"}, "requires both"},
	}
	for _, tc := range cases {
		code, stdout, stderr := runCLI(tc.args...)
		if code != 2 || stdout != "" || !strings.Contains(stderr, tc.wantErr) {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want 2, empty, containing %q", tc.name, code, stdout, stderr, tc.wantErr)
		}
	}

	var errOut bytes.Buffer
	code = run([]string{"bike"}, failingWriter{}, &errOut)
	if code != 1 || !strings.Contains(errOut.String(), "encode JSON") {
		t.Errorf("failing stdout: exit %d, stderr %q; want 1, containing \"encode JSON\"", code, errOut.String())
	}
}

// ownSagForks are the catalog fork entries that carry their own seated sag,
// with the dynamic axle-to-crown length each places at on the bike.
var ownSagForks = []struct {
	id             string
	dynamicA2cMm   float64
	wantSagPercent float64
}{
	{"sid_d1_100_sag15", 489.5, 15}, // 504.5 mm less 15 mm
	{"sid_d1_100_sag20", 484.5, 20}, // 504.5 mm less 20 mm
	{"sid_d1_110_sag15", 498, 15},   // 514.5 mm less 16.5 mm
	{"sid_d1_110_sag20", 492.5, 20}, // 514.5 mm less 22 mm
	{"sid_d1_120_sag20", 500.5, 20}, // 524.5 mm less 24 mm
}

// TestRunBikeOwnSagForks checks `bikegeo bike` places each fork entry with its
// own sag at that sag, so its ranked builds carry the expected dynamic length.
func TestRunBikeOwnSagForks(t *testing.T) {
	for _, tc := range ownSagForks {
		code, stdout, stderr := runCLI("bike", "fork="+tc.id)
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

// TestRunCompareOwnSagForks checks the compare CLI ranks each fork entry with
// its own sag at that sag.
func TestRunCompareOwnSagForks(t *testing.T) {
	for _, tc := range ownSagForks {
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
		var out, errOut bytes.Buffer
		if code := runWith(frames, []string{"compare", "top_per_frame=0"}, &out, &errOut); code != 0 || errOut.Len() != 0 {
			t.Fatalf("compare %s: exit %d, stderr %q", tc.id, code, errOut.String())
		}
		r := decodeResult(t, out.String())
		if len(r.Rows) != 1 {
			t.Fatalf("%s: %d rows, want 1", tc.id, len(r.Rows))
		}
		row := r.Rows[0]
		assertNear(t, tc.id+" row sag", row.SagPct, tc.wantSagPercent, 1e-9)
		assertNear(t, tc.id+" row dynamic A2C", row.Build.Placement.Frameset.EffectiveA2cMm, tc.dynamicA2cMm, 1e-9)
	}
}
