package query_test

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

func mustParseQuery(t *testing.T, raw string) url.Values {
	t.Helper()
	q, err := url.ParseQuery(withOval(raw))
	if err != nil {
		t.Fatalf("url.ParseQuery(%q): %v", raw, err)
	}
	return q
}

func mustParseCompare(t *testing.T, raw string) query.Compare {
	t.Helper()
	c, err := query.ParseCompare(querytest.WithEntrySettings(mustParseQuery(t, raw), querytest.Compare))
	if err != nil {
		t.Fatalf("ParseCompare(%q): %v", raw, err)
	}
	return c
}

// trimFrames returns catalog frame frameID as a compare frame keeping only
// size and forkID (blank keeps every size or fork), so a test ranks a few rows
// instead of the whole catalog.
func trimFrames(t *testing.T, frameID, size, forkID string) []compare.Frame {
	t.Helper()
	for _, f := range query.CatalogFrames() {
		if f.ID != frameID {
			continue
		}
		if size != "" {
			f.Sizes = slices.DeleteFunc(f.Sizes, func(sz compare.Size) bool { return sz.Name != size })
		}
		if forkID != "" {
			f.Forks = slices.DeleteFunc(f.Forks, func(fk compare.Fork) bool { return fk.ID != forkID })
		}
		if len(f.Sizes) == 0 || len(f.Forks) == 0 {
			t.Fatalf("frame %q has no size %q or fork %q", frameID, size, forkID)
		}
		return []compare.Frame{f}
	}
	t.Fatalf("unknown frame %q", frameID)
	return nil
}

// bikeRow names one compare row: a frame, size, fork, and sag.
type bikeRow struct {
	frame, size, fork string
	sagPct            float64
}

// rankRow ranks raw's compare query over row's frame trimmed to its size and
// fork, and returns the parsed query, the result, and the ranked row at row's
// sag.
func rankRow(t *testing.T, raw string, row bikeRow) (query.Compare, query.CompareResult, compare.Row) {
	t.Helper()
	c := mustParseCompare(t, raw)
	c.Request.Frames = trimFrames(t, row.frame, row.size, row.fork)
	c.Request.TopPerFrame = 0
	result := mustRankAndResolve(t, c)
	for _, r := range result.Rows {
		if r.SagPct == row.sagPct {
			return c, result, r.Row
		}
	}
	t.Fatalf("%q: no %v%% sag row for %+v", raw, row.sagPct, row)
	return c, result, compare.Row{}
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

// TestCatalogFrames checks the catalog-to-compare frame adapter.
func TestCatalogFrames(t *testing.T) {
	frames := catalog.Frames()
	got := query.CatalogFrames()
	if len(got) != 17 || len(got) != len(frames) {
		t.Fatalf("got %d frames, want 17 (catalog has %d)", len(got), len(frames))
	}
	totalSizes := 0
	for i, f := range frames {
		cf := got[i]
		if cf.ID != f.ID {
			t.Errorf("frame %d ID = %q, want %q", i, cf.ID, f.ID)
		}
		if len(cf.Sizes) != len(f.Sizes) {
			t.Fatalf("%s: got %d sizes, want %d", f.ID, len(cf.Sizes), len(f.Sizes))
		}
		for j, sz := range f.Sizes {
			if cf.Sizes[j].Name != sz.Name {
				t.Errorf("%s size %d = %q, want %q", f.ID, j, cf.Sizes[j].Name, sz.Name)
			}
			wantFrame, err := f.InstalledFrame(sz)
			if err != nil {
				t.Fatalf("%s/%s InstalledFrame: %v", f.ID, sz.Name, err)
			}
			if !reflect.DeepEqual(cf.Sizes[j].Frame.Dimensions(), wantFrame.Dimensions()) {
				t.Errorf("%s size %q frame differs from InstalledFrame", f.ID, sz.Name)
			}
		}
		totalSizes += len(cf.Sizes)
		forkOpts := f.ForkOptions()
		if len(cf.Forks) != len(forkOpts) {
			t.Fatalf("%s: got %d forks, want %d", f.ID, len(cf.Forks), len(forkOpts))
		}
		for j, opt := range forkOpts {
			if cf.Forks[j].ID != opt.ID() {
				t.Errorf("%s fork %d = %q, want %q", f.ID, j, cf.Forks[j].ID, opt.ID())
			}
			if cf.Forks[j].LowerCup != opt.LowerCup {
				t.Errorf("%s fork %q cup = %+v, want %+v", f.ID, opt.ID(), cf.Forks[j].LowerCup, opt.LowerCup)
			}
			if cf.Forks[j].Travel != opt.Fork.Travel {
				t.Errorf("%s fork %q travel = %v, want %v", f.ID, opt.ID(), cf.Forks[j].Travel, opt.Fork.Travel)
			}
			fk, err := cf.Forks[j].Build(querytest.EntrySags()[opt.ID()])
			if err != nil {
				t.Errorf("%s fork %q Build: %v", f.ID, opt.ID(), err)
			} else if fk.Steerer() != opt.Fork.Steerer {
				t.Errorf("%s fork %q steerer = %q, want %q", f.ID, opt.ID(), fk.Steerer(), opt.Fork.Steerer)
			}
		}
	}
	if totalSizes != 112 {
		t.Errorf("got %d sizes, want 112", totalSizes)
	}

	havok, ok := catalog.FrameByID("binary-havok")
	if !ok {
		t.Fatal("binary-havok missing from catalog")
	}
	sz, ok := havok.Size("L")
	if !ok {
		t.Fatal("binary-havok has no size L")
	}
	if sz.ChartDims.ChainstayMm != 445 {
		t.Errorf("binary-havok L published chainstay = %v, want 445", sz.ChartDims.ChainstayMm)
	}
	for _, cf := range got {
		if cf.ID != "binary-havok" {
			continue
		}
		for _, s := range cf.Sizes {
			if s.Name == "L" && s.Frame.Dimensions().ChainstayMm != 460 {
				t.Errorf("binary-havok L installed chainstay = %v, want 460", s.Frame.Dimensions().ChainstayMm)
			}
		}
	}
}

// TestParseCompareDefaults checks the catalog compare defaults.
func TestParseCompareDefaults(t *testing.T) {
	for _, raw := range []string{"", "top_per_frame=&top="} {
		c := mustParseCompare(t, raw)
		if c.Post.ID != "redshift_shockstop_pro" {
			t.Errorf("%q: Post.ID = %q", raw, c.Post.ID)
		}
		if c.Bar.ID != "persuader" {
			t.Errorf("%q: Bar.ID = %q", raw, c.Bar.ID)
		}
		if c.BrpTarget != dynPt(-216.3, 722.4) {
			t.Errorf("%q: BrpTarget = %+v", raw, c.BrpTarget)
		}
		if c.GripTarget != dynPt(453.8, 743.0) {
			t.Errorf("%q: GripTarget = %+v", raw, c.GripTarget)
		}
		if c.TopPerFrame != 1 || c.Top != 0 {
			t.Errorf("%q: TopPerFrame = %d, Top = %d; want 1, 0", raw, c.TopPerFrame, c.Top)
		}
		if c.TopPerFrameExplicit || c.TopExplicit {
			t.Errorf("%q: TopPerFrameExplicit = %v, TopExplicit = %v; want false, false", raw, c.TopPerFrameExplicit, c.TopExplicit)
		}
		if c.Request.DynamicRailPitch != 5 {
			t.Errorf("%q: DynamicRailPitch = %v; want 5", raw, c.Request.DynamicRailPitch)
		}
		if len(c.Request.Frames) != len(catalog.Frames()) {
			t.Errorf("%q: got %d frames, want every catalog frame (%d)", raw, len(c.Request.Frames), len(catalog.Frames()))
		}
		if !c.Request.Handlebar.Valid() {
			t.Errorf("%q: Request.Handlebar not valid", raw)
		}
		if len(c.Request.Stems) != 107 {
			t.Errorf("%q: got %d stems, want 107", raw, len(c.Request.Stems))
		}
		if c.Request.SpacerStepMm != catalog.SpacerStepMm {
			t.Errorf("%q: SpacerStepMm = %v, want catalog.SpacerStepMm (%v)", raw, c.Request.SpacerStepMm, catalog.SpacerStepMm)
		}
	}
}

func TestParseCompareFlags(t *testing.T) {
	t.Run("explicit top limits", func(t *testing.T) {
		for _, raw := range []string{"top_per_frame=2&top=5", "top=5&top_per_frame=2"} {
			c := mustParseCompare(t, raw)
			if c.TopPerFrame != 2 || c.Top != 5 || c.Request.TopPerFrame != 2 || c.Request.Top != 5 {
				t.Errorf("%q: TopPerFrame %d, Top %d; want 2, 5", raw, c.TopPerFrame, c.Top)
			}
			if !c.TopPerFrameExplicit || !c.TopExplicit {
				t.Errorf("%q: TopPerFrameExplicit = %v, TopExplicit = %v; want true, true", raw, c.TopPerFrameExplicit, c.TopExplicit)
			}
		}
		c := mustParseCompare(t, "top_per_frame=0")
		if c.TopPerFrame != 0 || !c.TopPerFrameExplicit || c.TopExplicit {
			t.Errorf("top_per_frame=0: TopPerFrame = %d, TopPerFrameExplicit = %v, TopExplicit = %v; want 0, true, false", c.TopPerFrame, c.TopPerFrameExplicit, c.TopExplicit)
		}
	})

	t.Run("coordinates win over off", func(t *testing.T) {
		c := mustParseCompare(t, "brp_x=-210&brp_y=720&brp=off&grip_x=470&grip_y=730&grip=off")
		if c.BrpTarget != dynPt(-210, 720) {
			t.Errorf("BrpTarget = %+v, want {-210 720}", c.BrpTarget)
		}
		if c.GripTarget != dynPt(470, 730) {
			t.Errorf("GripTarget = %+v, want {470 730}", c.GripTarget)
		}
	})
}

func TestParseCompareRejectsInvalidQueries(t *testing.T) {
	cases := []struct {
		raw     string
		field   string
		wantErr string
	}{
		// Unknown query parameters
		{"bar_option=all", "bar_option", "unknown query parameter"},
		{"top_per_fram=0", "top_per_fram", "unknown query parameter"},
		{"stock_bars=all", "stock_bars", "unknown query parameter"},
		{"post_ext=200", "post_ext", "unknown query parameter"},
		{"z_bad=1&a_bad=2", "a_bad", `unknown query parameter "a_bad"`},

		// Duplicate single-value keys
		{"top=1&top=2", "top", "may only be specified once"},
		{"post=setback_0&post=setback_15", "post", "may only be specified once"},
		{"brp_x=-219&brp_x=-200", "brp_x", "may only be specified once"},

		// Single-bike selection keys are not accepted on compare
		{"frame=surly-krampus", "frame", "unknown query parameter"},
		{"frame=&size=&fork=&sag=", "fork", "unknown query parameter"},
		{"size=L", "size", "unknown query parameter"},
		{"sag=20", "sag", "sag must be <fork id>:<percent>"},
		{"bar_roll=10", "bar_roll", "unknown query parameter"},
		{"rail_pitch=-2", "rail_pitch", "unknown query parameter"},

		// Non-negative integer limits
		{"top_per_frame=-1", "top_per_frame", "non-negative integer"},
		{"top_per_frame=1.5", "top_per_frame", "non-negative integer"},
		{"top_per_frame=abc", "top_per_frame", "non-negative integer"},
		{"top=-1", "top", "non-negative integer"},
		{"top=abc", "top", "non-negative integer"},

		// post and removed bar keys
		{"post=nope", "post", "unknown seatpost"},
		{"bar=persuader", "bar", "unknown query parameter"},
		{"bar_options=all", "bar_options", "unknown query parameter"},

		// Target flags and coordinate pairs
		{"brp=on", "brp", `only "off" is supported`},
		{"grip=yes", "grip", `only "off" is supported`},
		{"brp_x=-219", "brp_y", "requires both"},
		{"brp_y=713.1", "brp_x", "requires both"},
		{"brp_x=-219&brp_y=", "brp_y", "requires both"},
		{"brp_x=-219&brp=off", "brp_y", "requires both"},
		{"brp_x=", "brp_y", "requires both"},
		{"brp_y=", "brp_x", "requires both"},
		{"grip_x=481", "grip_y", "requires both"},
		{"grip_y=726", "grip_x", "requires both"},
		{"grip_x=481&grip_y=", "grip_y", "requires both"},
		{"grip_x=", "grip_y", "requires both"},
		{"brp_x=abc&brp_y=713.1", "brp_x", "finite number"},
		{"brp_x=-219&brp_y=NaN", "brp_y", "finite number"},
		{"grip_x=Inf&grip_y=726", "grip_x", "finite number"},

		// Both targets are required for compare
		{"brp=off", "brp", "compare requires a BRP target"},
		{"brp_x=&brp_y=", "brp", "compare requires a BRP target"},
		{"brp=off&brp_x=&brp_y=", "brp", "compare requires a BRP target"},
		{"grip=off", "grip", "compare requires a HandGrip target"},
		{"grip_x=&grip_y=", "grip", "compare requires a HandGrip target"},
		{"grip=off&grip_x=&grip_y=", "grip", "compare requires a HandGrip target"},
	}
	for _, tc := range cases {
		_, err := query.ParseCompare(mustParseQuery(t, tc.raw))
		if err == nil {
			t.Errorf("%q: ParseCompare succeeded, want error", tc.raw)
			continue
		}
		var inputErr *query.InputError
		if !errors.As(err, &inputErr) {
			t.Errorf("%q: error %v is not an *InputError", tc.raw, err)
			continue
		}
		if inputErr.Field != tc.field {
			t.Errorf("%q: Field = %q, want %q (error: %v)", tc.raw, inputErr.Field, tc.field, err)
		}
		if !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("%q: error %q does not contain %q", tc.raw, err, tc.wantErr)
		}
	}
}

func mustRankAndResolve(t *testing.T, c query.Compare) query.CompareResult {
	t.Helper()
	ranking, err := compare.Rank(c.Request)
	if err != nil {
		t.Fatalf("compare.Rank: %v", err)
	}
	result, err := c.ResolveResult(ranking)
	if err != nil {
		t.Fatalf("ResolveResult: %v", err)
	}
	return result
}

func TestParseCompareRankAndResolve(t *testing.T) {
	cases := []struct {
		name   string
		raw    string
		row    bikeRow
		postID string
		extra  func(t *testing.T, row compare.Row)
	}{
		{name: "default bar", raw: "", row: bikeRow{"surly-krampus", "XL", "fox34_120-534x44", 20}, postID: "redshift_shockstop_pro"},
		{
			name: "sliding dropout", raw: "", row: bikeRow{"binary-havok", "L", "enve_mountain_boost-490x44", 0},
			postID: "redshift_shockstop_pro",
			extra: func(t *testing.T, row compare.Row) {
				fs := row.Build.Placement().Frameset
				if got := fs.BB.Origin().DistanceTo(fs.RearAxle.Origin()); !near(got, 460, 1e-9) {
					t.Errorf("installed chainstay = %v, want 460", got)
				}
			},
		},
		{name: "non-default post", raw: "post=setback_25", row: bikeRow{"surly-krampus", "XL", "fox34_120-534x44", 20}, postID: "setback_25"},
		{name: "custom targets", raw: "brp_x=-210&brp_y=720&grip_x=470&grip_y=730", row: bikeRow{"surly-krampus", "XL", "fox34_120-534x44", 20}, postID: "redshift_shockstop_pro"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, result, row := rankRow(t, tc.raw, tc.row)
			// One trimmed row, from every stem and spacer combination.
			if result.RowCount != 1 || len(result.Rows) != 1 || row.Evaluated == 0 {
				t.Fatalf("RowCount %d, %d rows, row Evaluated %d; want 1, 1, more than 0", result.RowCount, len(result.Rows), row.Evaluated)
			}
			if result.PostID != tc.postID {
				t.Errorf("PostID %q, want %q", result.PostID, tc.postID)
			}

			placement := row.Build.Placement()
			settings, limits := placement.Settings, placement.Bounds
			if got, b := settings.RailOffsetMm, limits.SaddleRailOffset; got < b.Min || got > b.Max {
				t.Errorf("RailOffsetMm = %v, outside [%v, %v]", got, b.Min, b.Max)
			}
			if got, b := settings.PostInsertMm, limits.SeatpostInsertion; got < b.Min || got > b.Max {
				t.Errorf("PostInsertMm = %v, outside [%v, %v]", got, b.Min, b.Max)
			}
			if got := settings.SpacersMm; got < 0 || got > c.Request.MaxSpacersMm {
				t.Errorf("SpacersMm = %v, outside [0, %v]", got, c.Request.MaxSpacersMm)
			}

			// The misses are measured from the request's targets. The
			// HandGrip target moves with the saddle, and the fit oval is 20 mm
			// along a 60° heading and 10 mm across it.
			brp := placement.Saddle.BRP.Origin()
			grip := placement.Handlebar.HandGrip.Origin()
			brpMiss, hasBrpMiss := row.Build.BRPMiss()
			if row.Build.Status() == fit.StatusRearLimit {
				if !hasBrpMiss {
					t.Fatal("rear_limit compare row missing BRP miss")
				}
				assertNear(t, "BrpMissXMm", brpMiss.X(), c.BrpTarget.X()-brp.X(), 1e-9)
				assertNear(t, "BrpMissYMm", brpMiss.Y(), c.BrpTarget.Y()-brp.Y(), 1e-9)
			} else if hasBrpMiss {
				t.Errorf("non-rear_limit compare row (%s) returned BRPMiss() ok = true", row.Build.Status())
			} else {
				assertNear(t, "reached BRP X", brp.X(), c.BrpTarget.X(), 1e-9)
				assertNear(t, "reached BRP Y", brp.Y(), c.BrpTarget.Y(), 1e-9)
			}
			dx := grip.X() - (c.GripTarget.X() + brp.X() - c.BrpTarget.X())
			dy := grip.Y() - (c.GripTarget.Y() + brp.Y() - c.BrpTarget.Y())
			sin, cos := math.Sincos(60 * math.Pi / 180)
			assertNear(t, "GripR", row.Build.GripR(), math.Hypot((dx*cos+dy*sin)/20, (dy*cos-dx*sin)/10), 1e-9)
			if row.Build.Status() == fit.StatusReached && row.Build.GripR() > fit.MaxNormalizedRadius+1e-9 {
				t.Errorf("GripR = %v, want <= 1 for StatusReached", row.Build.GripR())
			}
			if row.Build.Status() == fit.StatusHandsOutOfRange && row.Build.GripR() <= fit.MaxNormalizedRadius+1e-9 {
				t.Errorf("GripR = %v, want > 1 for StatusHandsOutOfRange", row.Build.GripR())
			}

			// The row is the build /bike ranks first for the same bike.
			bike, err := c.BikeForRow(row)
			if err != nil {
				t.Fatalf("BikeForRow: %v", err)
			}
			res, err := bike.Evaluate(query.RankedBuildLimit)
			if err != nil {
				t.Fatalf("Evaluate: %v", err)
			}
			top := res.Builds.Builds[0]
			got, want := top.Placement().Settings, settings
			if got.StemLengthMm != want.StemLengthMm || got.StemAngleDeg != want.StemAngleDeg || got.SpacersMm != want.SpacersMm {
				t.Errorf("/bike top stem (%v, %v, %v), row (%v, %v, %v)", got.StemLengthMm, got.StemAngleDeg, got.SpacersMm, want.StemLengthMm, want.StemAngleDeg, want.SpacersMm)
			}
			if top.Status() != row.Build.Status() {
				t.Errorf("/bike top status = %v, row = %v", top.Status(), row.Build.Status())
			}
			assertNear(t, "/bike top GripR", top.GripR(), row.Build.GripR(), 1e-6)
			assertNear(t, "/bike top insertion", got.PostInsertMm, want.PostInsertMm, 1e-6)
			assertNear(t, "/bike top rail offset", got.RailOffsetMm, want.RailOffsetMm, 1e-6)
			if tc.extra != nil {
				tc.extra(t, row)
			}
		})
	}
}

// TestParseCompareDefaultAllFrames ranks every catalog frame. It is the suite's
// one full-catalog ranking: it checks that every catalog frame ranks, so every
// other compare test ranks trimmed frames.
func TestParseCompareDefaultAllFrames(t *testing.T) {
	result := mustRankAndResolve(t, mustParseCompare(t, ""))
	// One row per size and concrete fork a frame accepts, and the best per frame.
	wantRows := 0
	for _, f := range catalog.Frames() {
		wantRows += len(f.Sizes) * len(f.ForkOptions())
	}
	if result.RowCount != wantRows || result.Evaluated < wantRows {
		t.Fatalf("RowCount %d, Evaluated %d; want %d rows from at least as many builds", result.RowCount, result.Evaluated, wantRows)
	}
	if result.PostID != "redshift_shockstop_pro" {
		t.Errorf("PostID %q, want redshift_shockstop_pro", result.PostID)
	}

	frames := catalog.Frames()
	if len(result.Rows) != len(frames) {
		t.Fatalf("got %d rows, want %d (one per catalog frame)", len(result.Rows), len(frames))
	}
	seen := make(map[string]bool, len(frames))
	for i, row := range result.Rows {
		if seen[row.FrameID] {
			t.Errorf("duplicate frame %q at row %d", row.FrameID, i)
		}
		seen[row.FrameID] = true
		if i > 0 && fit.CompareBuilds(result.Rows[i-1].Build, row.Build) > 0 {
			t.Errorf("rows %d and %d out of rank order: %+v before %+v", i-1, i, result.Rows[i-1].Build, row.Build)
		}
		if row.Build.Status() == fit.StatusReached && row.Build.GripR() > fit.MaxNormalizedRadius+1e-9 {
			t.Errorf("row %d (%s): StatusReached with GripR = %v", i, row.FrameID, row.Build.GripR())
		}
	}
	for _, f := range frames {
		if !seen[f.ID] {
			t.Errorf("catalog frame %q missing from default ranking", f.ID)
		}
	}
}

func TestCompareRowBikeURLRoundTrip(t *testing.T) {
	requiredKeys := []string{
		"frame", "size", "fork", "post", "post_insert", "rail_offset",
		"stem", "spacers", "grip_x", "grip_y",
		"fork_options",
	}
	cases := []struct {
		raw           string
		row           bikeRow
		wantChainstay float64
	}{
		{
			raw: "",
			row: bikeRow{"surly-krampus", "XL", "fox34_120-534x44", 20},
		},
		{
			raw:           "",
			row:           bikeRow{"binary-havok", "L", "enve_mountain_boost-490x44", 0},
			wantChainstay: 460,
		},
		{
			raw: "post=setback_25&brp_x=-210&brp_y=720&grip_x=470&grip_y=730",
			row: bikeRow{"surly-krampus", "XL", "fox34_120-534x44", 20},
		},
	}

	for _, tc := range cases {
		t.Run(fmt.Sprintf("%s/%+v", tc.raw, tc.row), func(t *testing.T) {
			c, _, row := rankRow(t, tc.raw, tc.row)
			u, err := c.RowBikeURL(row)
			if err != nil {
				t.Fatalf("RowBikeURL: %v", err)
			}
			parsedURL, err := url.Parse(u)
			if err != nil {
				t.Fatalf("url.Parse(%q): %v", u, err)
			}
			q := parsedURL.Query()
			if wantExplicit := strings.Contains(tc.raw, "brp_x="); q.Has("brp_x") != wantExplicit || q.Has("brp_y") != wantExplicit {
				t.Errorf("RowBikeURL changed the BRP target source: %s", u)
			}
			for _, key := range requiredKeys {
				if !q.Has(key) {
					t.Errorf("RowBikeURL missing key %q in %q", key, u)
				}
			}
			if rigid := tc.row.sagPct == 0; q.Has(query.SagKey) == rigid {
				t.Errorf("RowBikeURL sag = %q for a row at %v%% sag", q[query.SagKey], tc.row.sagPct)
			}
			if got := q.Get("fork_options"); got != query.ForkOptionsSelected {
				t.Errorf("fork_options = %q, want %q", got, query.ForkOptionsSelected)
			}
			if got := q.Get("stem"); got != row.Build.StemID() || q.Has("stem_length") || q.Has("stem_angle") {
				t.Errorf("row query stem = %q, want only the stem ID %q", got, row.Build.StemID())
			}
			b, err := query.ParseBike(q)
			if err != nil {
				t.Fatalf("ParseBike(%q): %v", u, err)
			}
			if b.BrpTarget == nil || *b.BrpTarget != c.BrpTarget {
				t.Errorf("RowBikeURL did not reproduce the BRP target: %s", u)
			}
			if q.Has("cup") || q.Has("rail_pitch") {
				t.Errorf("RowBikeURL converted modeled cup or saddle pitch into a numeric override: %s", u)
			}
			if tc.wantChainstay != 0 {
				fr, err := b.FramePart()
				if err != nil {
					t.Fatalf("FramePart: %v", err)
				}
				if fr.Dimensions().ChainstayMm != tc.wantChainstay {
					t.Errorf("Frame.ChainstayMm = %v, want %v", fr.Dimensions().ChainstayMm, tc.wantChainstay)
				}
			}
			res, err := b.Evaluate(query.RankedBuildLimit)
			if err != nil {
				t.Fatalf("Evaluate: %v", err)
			}
			rowPlacement := row.Build.Placement()
			if res.Placement.Settings != rowPlacement.Settings {
				t.Errorf("submitted Placement.Settings = %+v, want %+v", res.Placement.Settings, rowPlacement.Settings)
			}
			assertNear(t, "submitted BRP distance", res.Placement.Saddle.BRP.Origin().DistanceTo(rowPlacement.Saddle.BRP.Origin()), 0, 1e-9)
			assertNear(t, "submitted HandGrip distance", res.Placement.Handlebar.HandGrip.Origin().DistanceTo(rowPlacement.Handlebar.HandGrip.Origin()), 0, 1e-9)
			if res.Builds == nil || len(res.Builds.Builds) == 0 {
				t.Fatal("Builds is empty")
			}
			top := res.Builds.Builds[0]
			if top.Status() != row.Build.Status() {
				t.Errorf("Builds[0].Status = %q, want %q", top.Status(), row.Build.Status())
			}
			assertNear(t, "Builds[0].GripR", top.GripR(), row.Build.GripR(), 1e-6)
			if top.Placement().Settings != rowPlacement.Settings {
				t.Errorf("Builds[0].Settings = %+v, want %+v", top.Placement().Settings, rowPlacement.Settings)
			}
		})
	}

	t.Run("negative cases", func(t *testing.T) {
		c := mustParseCompare(t, "")
		badRows := []struct {
			row     compare.Row
			wantErr string
		}{
			{compare.Row{FrameID: "nope"}, "unknown frame"},
			{compare.Row{FrameID: "surly-krampus", Size: "XXL"}, "has no size"},
			{compare.Row{FrameID: "surly-krampus", Size: "XL", ForkID: "nope"}, "has no fork"},
		}
		for _, tc := range badRows {
			if _, err := c.BikeForRow(tc.row); err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("BikeForRow(%+v) err = %v, want containing %q", tc.row, err, tc.wantErr)
			}
			if _, err := c.RowBikeURL(tc.row); err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("RowBikeURL(%+v) err = %v, want containing %q", tc.row, err, tc.wantErr)
			}
		}
	})
}

// TestParseCompareOpenForkChoice selects a compatible fork a frame does not
// list and counts the open fork rows.
func TestParseCompareOpenForkChoice(t *testing.T) {
	c := mustParseCompare(t, "top_per_frame=0")
	c.Request.Frames = trimFrames(t, "surly-krampus", "", "pike_120")
	result := mustRankAndResolve(t, c)
	if result.RowCount != 4 || len(result.Rows) != 4 {
		t.Errorf("krampus pike_120 RowCount %d, %d rows; want 4, 4 (4 sizes at the entry sag)", result.RowCount, len(result.Rows))
	}
	for _, row := range result.Rows {
		if row.ForkID != "pike_120" {
			t.Errorf("row fork = %q, want pike_120", row.ForkID)
		}
	}
	forks := 0
	for _, f := range query.CatalogFrames() {
		forks += len(f.Forks)
	}
	wantForks := 0
	for _, f := range catalog.Frames() {
		wantForks += len(f.ForkOptions())
	}
	if forks != wantForks {
		t.Errorf("catalog frames carry %d fork variants, want %d", forks, wantForks)
	}
}

// ovalQuery is the grip oval setting these tests submit.
const ovalQuery = "grip_oval_minor=10&grip_oval_major=20&grip_oval_heading=60"

// withOval adds ovalQuery to a raw query that sets no grip oval key.
func withOval(raw string) string {
	switch {
	case strings.Contains(raw, "grip_oval_"):
		return raw
	case raw == "":
		return ovalQuery
	default:
		return raw + "&" + ovalQuery
	}
}
