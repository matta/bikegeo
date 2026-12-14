package query_test

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

func mustParseQuery(t *testing.T, raw string) url.Values {
	t.Helper()
	q, err := url.ParseQuery(raw)
	if err != nil {
		t.Fatalf("url.ParseQuery(%q): %v", raw, err)
	}
	return q
}

// resolveCompareQuery resolves the compare entry query with each dotted key in
// raw replacing the entry's values.
func resolveCompareQuery(t *testing.T, raw string) (query.ResolvedCompare, error) {
	t.Helper()
	overrides, err := url.ParseQuery(raw)
	if err != nil {
		t.Fatalf("url.ParseQuery(%q): %v", raw, err)
	}
	tree, err := document.Unflatten(querytest.CompareValues(overrides))
	if err != nil {
		return query.ResolvedCompare{}, err
	}
	return query.ResolveCompare(tree)
}

func mustParseCompare(t *testing.T, raw string) query.ResolvedCompare {
	t.Helper()
	c, err := resolveCompareQuery(t, raw)
	if err != nil {
		t.Fatalf("ResolveCompare(%q): %v", raw, err)
	}
	return c
}

// compareWith returns the starting compare query after edit changes it. Its
// sags are a copy, so edit may set one without changing the starting query.
func compareWith(edit func(q *query.Compare)) query.Compare {
	q := query.StartCompare()
	q.Settings.SagPct = maps.Clone(q.Settings.SagPct)
	edit(&q)
	return q
}

// customTargets moves both fit targets off the starting query's.
func customTargets(q *query.Compare) {
	q.Target.BRP = query.TargetPoint{XMm: -210, YMm: 720}
	q.Target.Grip = query.TargetPoint{XMm: 470, YMm: 730}
}

// assertFieldError checks that err rejects path with a message containing
// want.
func assertFieldError(t *testing.T, err error, path, want string) {
	t.Helper()
	fieldErrs, ok := errors.AsType[document.Errors](err)
	if !ok {
		t.Errorf("error %v is not document.Errors, want one rejecting %s", err, path)
		return
	}
	for _, fieldErr := range fieldErrs {
		if fieldErr.Path == path {
			if !strings.Contains(fieldErr.Error(), want) {
				t.Errorf("%s error %q does not contain %q", path, fieldErr, want)
			}
			return
		}
	}
	t.Errorf("error %v does not reject %s", err, path)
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

// rankRow ranks the compare query q over row's frame trimmed to its size and
// fork, and returns the resolved query, the result, and the ranked row at
// row's sag.
func rankRow(t *testing.T, q query.Compare, row bikeRow) (query.ResolvedCompare, query.CompareResult, compare.Row) {
	t.Helper()
	c := querytest.MustResolveCompare(t, q)
	c.Request.Frames = trimFrames(t, row.frame, row.size, row.fork)
	c.Request.TopPerFrame = 0
	result := mustRankAndResolve(t, c)
	for _, r := range result.Rows {
		if r.SagPct == row.sagPct {
			return c, result, r.Row
		}
	}
	t.Fatalf("%s: no %v%% sag row for %+v", document.Flatten(q).Encode(), row.sagPct, row)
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

// TestResolveCompareEntry checks the entry query and the catalog compare
// hardware.
func TestResolveCompareEntry(t *testing.T) {
	for _, entry := range []struct {
		name     string
		resolved query.ResolvedCompare
	}{
		{"starting query", querytest.MustResolveCompare(t, query.StartCompare())},
		// A blank limit means unset, so this text form is the entry query.
		{"blank limits", mustParseCompare(t, "limit.rows_per_frame=&limit.rows=")},
	} {
		raw, c := entry.name, entry.resolved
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
		if c.Request.TopPerFrame != 1 || c.Request.Top != 0 {
			t.Errorf("%q: TopPerFrame = %d, Top = %d; want 1, 0", raw, c.Request.TopPerFrame, c.Request.Top)
		}
		_, rowsPerFrameSet := c.Query.Limit.RowsPerFrame.Get()
		_, rowsSet := c.Query.Limit.Rows.Get()
		if rowsPerFrameSet || rowsSet {
			t.Errorf("%q: limit.rows_per_frame set %v, limit.rows set %v; want both unset", raw, rowsPerFrameSet, rowsSet)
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

func TestResolveCompareLimits(t *testing.T) {
	limits := compareWith(func(q *query.Compare) {
		q.Limit.RowsPerFrame = document.Some(2)
		q.Limit.Rows = document.Some(5)
	})
	c := querytest.MustResolveCompare(t, limits)
	if c.Request.TopPerFrame != 2 || c.Request.Top != 5 {
		t.Errorf("TopPerFrame %d, Top %d; want 2, 5", c.Request.TopPerFrame, c.Request.Top)
	}
	noRowsPerFrame := compareWith(func(q *query.Compare) { q.Limit.RowsPerFrame = document.Some(0) })
	c = querytest.MustResolveCompare(t, noRowsPerFrame)
	rowsPerFrame, rowsPerFrameSet := c.Query.Limit.RowsPerFrame.Get()
	_, rowsSet := c.Query.Limit.Rows.Get()
	if c.Request.TopPerFrame != 0 || rowsPerFrame != 0 || !rowsPerFrameSet || rowsSet {
		t.Errorf("limit.rows_per_frame=0: TopPerFrame = %d, set %v, limit.rows set %v; want 0, true, false", c.Request.TopPerFrame, rowsPerFrameSet, rowsSet)
	}
}

func TestResolveCompareRejectsInvalidQueries(t *testing.T) {
	const rigid = "lithic_carbon_mountain-495x44"
	// Text no query struct encodes: unknown and retired keys, repeated keys,
	// values that are not numbers or integers, and blank required fields.
	textCases := []struct {
		raw     string
		path    string
		wantErr string
	}{
		// Unknown keys, including every key of the old compare query
		{"bar_option=all", "bar_option", "unknown key"},
		{"build.stem=x", "build.stem", "unknown key"},
		{"target.hands.x_mm=1", "target.hands.x_mm", "both a value and a section"},
		{"top_per_frame=0", "top_per_frame", "unknown key"},
		{"top=0", "top", "unknown key"},
		{"post=setback_0", "post", "unknown key"},
		{"brp_x=-219", "brp_x", "unknown key"},
		{"grip=off", "grip", "unknown key"},
		{"grip_oval_minor=10", "grip_oval_minor", "unknown key"},
		{"sag=sid_d1_100:20", "sag", "unknown key"},
		{"frame=surly-krampus", "frame", "unknown key"},
		{"rail_pitch=-2", "rail_pitch", "unknown key"},

		// Repeated single-valued keys
		{"limit.rows=1&limit.rows=2", "limit.rows", "takes one value"},
		{"build.seatpost=setback_0&build.seatpost=setback_15", "build.seatpost", "takes one value"},
		{"settings.sag_pct.sid_d1_100=15&settings.sag_pct.sid_d1_100=20", "settings.sag_pct.sid_d1_100", "takes one value"},

		// Type mismatches
		{"limit.rows_per_frame=1.5", "limit.rows_per_frame", "want an integer"},
		{"limit.rows=abc", "limit.rows", "want an integer"},
		{"target.brp.x_mm=abc", "target.brp.x_mm", "finite number"},
		{"target.brp.y_mm=NaN", "target.brp.y_mm", "finite number"},
		{"target.grip.x_mm=Inf", "target.grip.x_mm", "finite number"},
		{"target.brp=5", "target.brp.x_mm", "both a value and a section"},
		{"frame=", "frame", "unknown key"},
		{"target..x_mm=", "target..x_mm", "empty path segment"},
		{"settings.sag_pct.sid_d1_100=abc", "settings.sag_pct.sid_d1_100", "finite number"},

		// Missing required fields
		{"build.seatpost=", "build.seatpost", "required"},
		{"target.brp.x_mm=", "target.brp.x_mm", "required"},
		{"target.grip.y_mm=", "target.grip.y_mm", "required"},
		{"target.hands=", "target.hands", "required"},
		{"settings.grip_oval.semi_minor_mm=", "settings.grip_oval.semi_minor_mm", "required"},
		{"settings.grip_oval.major_axis_heading_deg=", "settings.grip_oval.major_axis_heading_deg", "required"},
		{"settings.sag_pct.sid_d1_100=", "settings.sag_pct.sid_d1_100", `required: suspension fork "sid_d1_100" needs a seated sag`},

		{"settings.grip_oval.major_axis_heading_deg=up", "settings.grip_oval.major_axis_heading_deg", "finite number"},
	}
	for _, tc := range textCases {
		_, err := resolveCompareQuery(t, tc.raw)
		if err == nil {
			t.Errorf("%q: ResolveCompare succeeded, want error", tc.raw)
			continue
		}
		assertFieldError(t, err, tc.path, tc.wantErr)
	}

	// Values the catalog or the domain rejects.
	domainCases := []struct {
		edit    func(q *query.Compare)
		path    string
		wantErr string
	}{
		{func(q *query.Compare) { q.Build.Seatpost = "nope" }, "build.seatpost", "unknown seatpost"},
		{func(q *query.Compare) { q.Target.Hands = "sticky" }, "target.hands", `want "coupled" or "fixed"`},
		{func(q *query.Compare) { q.Target.BRP.YMm = 0 }, "target.brp.y_mm", "must be above BB"},
		{func(q *query.Compare) { q.Target.BRP.YMm = -5 }, "target.brp.y_mm", "must be above BB"},
		{func(q *query.Compare) { q.Limit.RowsPerFrame = document.Some(-1) }, "limit.rows_per_frame", "non-negative integer"},
		{func(q *query.Compare) { q.Limit.Rows = document.Some(-1) }, "limit.rows", "non-negative integer"},
		{func(q *query.Compare) { q.Settings.GripOval.SemiMinorMm = 30 }, "settings.grip_oval.semi_minor_mm", "must not exceed"},
		{func(q *query.Compare) { q.Settings.GripOval.SemiMajorMm = 0 }, "settings.grip_oval.semi_major_mm", "semi-major"},
		{func(q *query.Compare) { q.Settings.GripOval.SemiMinorMm = -10 }, "settings.grip_oval.semi_minor_mm", "semi-minor"},
		{func(q *query.Compare) { q.Settings.SagPct[rigid] = 20 }, "settings.sag_pct." + rigid, "names rigid fork"},
		{func(q *query.Compare) { q.Settings.SagPct["nope"] = 20 }, "settings.sag_pct.nope", "does not evaluate"},
		{func(q *query.Compare) { q.Settings.SagPct["sid_d1_100"] = -1 }, "settings.sag_pct.sid_d1_100", "[0, 100]"},
		{func(q *query.Compare) { q.Settings.SagPct["sid_d1_100"] = 101 }, "settings.sag_pct.sid_d1_100", "[0, 100]"},
	}
	for _, tc := range domainCases {
		q := compareWith(tc.edit)
		_, err := q.Resolve()
		if err == nil {
			t.Errorf("%s: Resolve succeeded, want error", document.Flatten(q).Encode())
			continue
		}
		assertFieldError(t, err, tc.path, tc.wantErr)
	}
}

// One pass reports every field Decode rejects.
func TestResolveCompareReportsEveryDecodeError(t *testing.T) {
	_, err := resolveCompareQuery(t, "z_bad=1&a_bad=2&build.seatpost=&limit.rows=abc")
	assertFieldError(t, err, "a_bad", "unknown key")
	assertFieldError(t, err, "z_bad", "unknown key")
	assertFieldError(t, err, "build.seatpost", "required")
	assertFieldError(t, err, "limit.rows", "want an integer")
}

func mustRankAndResolve(t *testing.T, c query.ResolvedCompare) query.CompareResult {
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
		query  query.Compare
		row    bikeRow
		postID string
		extra  func(t *testing.T, row compare.Row)
	}{
		{name: "default bar", query: query.StartCompare(), row: bikeRow{"surly-krampus", "XL", "fox34_120-534x44", 20}, postID: "redshift_shockstop_pro"},
		{
			name: "sliding dropout", query: query.StartCompare(), row: bikeRow{"binary-havok", "L", "enve_mountain_boost-490x44", 0},
			postID: "redshift_shockstop_pro",
			extra: func(t *testing.T, row compare.Row) {
				fs := row.Build.Placement().Frameset
				if got := fs.BB.Origin().DistanceTo(fs.RearAxle.Origin()); !near(got, 460, 1e-9) {
					t.Errorf("installed chainstay = %v, want 460", got)
				}
			},
		},
		{name: "non-default post", query: compareWith(func(q *query.Compare) { q.Build.Seatpost = "setback_25" }), row: bikeRow{"surly-krampus", "XL", "fox34_120-534x44", 20}, postID: "setback_25"},
		{name: "custom targets", query: compareWith(customTargets), row: bikeRow{"surly-krampus", "XL", "fox34_120-534x44", 20}, postID: "redshift_shockstop_pro"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, result, row := rankRow(t, tc.query, tc.row)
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
			angleMiss, hasAngleMiss := row.Build.BRPAngleMiss()
			heightMiss, hasHeightMiss := row.Build.BRPHeightMiss()
			targetPolar, placedPolar := bounds.NewBRPPolar(c.BrpTarget), bounds.NewBRPPolar(brp)
			switch {
			case row.Build.Status() == fit.StatusRearLimit:
				if !hasAngleMiss || hasHeightMiss {
					t.Fatal("rear_limit compare row needs an angle miss alone")
				}
				assertNear(t, "BRP height", placedPolar.HeightMm, targetPolar.HeightMm, 1e-6)
				assertNear(t, "BRP angle miss", float64(angleMiss), float64(targetPolar.ChartAngle()-placedPolar.ChartAngle()), 1e-9)
			case row.Build.Status() == fit.StatusHeightOutOfRange:
				if !hasHeightMiss || hasAngleMiss {
					t.Fatal("height_out_of_range compare row needs a height miss alone")
				}
				assertNear(t, "BRP height miss", heightMiss, targetPolar.HeightMm-placedPolar.HeightMm, 1e-9)
			case hasAngleMiss || hasHeightMiss:
				t.Errorf("%s compare row carries a BRP miss", row.Build.Status())
			default:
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
			resolved, err := bike.Resolve()
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			res, err := resolved.Evaluate(query.RankedBuildLimit)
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
	result := mustRankAndResolve(t, querytest.MustResolveCompare(t, query.StartCompare()))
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
		"frame", "size", "build.fork", "build.seatpost", "build.stem", "build.spacers_mm",
		"target.brp.x_mm", "target.brp.y_mm", "target.grip.x_mm", "target.grip.y_mm",
		"settings.fork_options",
	}
	cases := []struct {
		name          string
		query         query.Compare
		row           bikeRow
		wantChainstay float64
	}{
		{
			name:  "starting query",
			query: query.StartCompare(),
			row:   bikeRow{"surly-krampus", "XL", "fox34_120-534x44", 20},
		},
		{
			name:          "starting query on a sliding dropout",
			query:         query.StartCompare(),
			row:           bikeRow{"binary-havok", "L", "enve_mountain_boost-490x44", 0},
			wantChainstay: 460,
		},
		{
			name: "non-default post and custom targets",
			query: compareWith(func(q *query.Compare) {
				q.Build.Seatpost = "setback_25"
				customTargets(q)
			}),
			row: bikeRow{"surly-krampus", "XL", "fox34_120-534x44", 20},
		},
	}

	for _, tc := range cases {
		t.Run(fmt.Sprintf("%s/%+v", tc.name, tc.row), func(t *testing.T) {
			c, _, row := rankRow(t, tc.query, tc.row)
			u, err := c.RowBikeURL(row)
			if err != nil {
				t.Fatalf("RowBikeURL: %v", err)
			}
			parsedURL, err := url.Parse(u)
			if err != nil {
				t.Fatalf("url.Parse(%q): %v", u, err)
			}
			q := parsedURL.Query()
			for _, key := range requiredKeys {
				if !q.Has(key) {
					t.Errorf("RowBikeURL missing key %q in %q", key, u)
				}
			}
			sagPath := "settings.sag_pct." + tc.row.fork
			if rigid := tc.row.sagPct == 0; q.Has(sagPath) == rigid {
				t.Errorf("RowBikeURL %s = %q for a row at %v%% sag", sagPath, q.Get(sagPath), tc.row.sagPct)
			}
			if got := q.Get("settings.fork_options"); got != query.ForkOptionsSelected {
				t.Errorf("settings.fork_options = %q, want %q", got, query.ForkOptionsSelected)
			}
			if got := q.Get("build.stem"); got != row.Build.StemID() {
				t.Errorf("row query stem = %q, want the stem ID %q", got, row.Build.StemID())
			}
			b, err := query.ResolveBike(mustUnflatten(t, q))
			if err != nil {
				t.Fatalf("ResolveBike(%q): %v", u, err)
			}
			if b.BrpTarget == nil || *b.BrpTarget != c.BrpTarget {
				t.Errorf("RowBikeURL did not reproduce the BRP target: %s", u)
			}
			if q.Has("build.lower_cup_mm") || q.Has("build.rail_pitch_deg") {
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
		c := querytest.MustResolveCompare(t, query.StartCompare())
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
	openFork := compareWith(func(q *query.Compare) { q.Limit.RowsPerFrame = document.Some(0) })
	c := querytest.MustResolveCompare(t, openFork)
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

// customTargetsQuery moves both fit targets off the entry query's.
const customTargetsQuery = "target.brp.x_mm=-210&target.brp.y_mm=720&target.grip.x_mm=470&target.grip.y_mm=730"

// compareTestQueries are the dotted compare queries the compare tests submit,
// as overrides of the entry query.
var compareTestQueries = []string{
	"",
	"limit.rows_per_frame=2&limit.rows=5",
	"limit.rows_per_frame=0",
	"build.seatpost=setback_25&" + customTargetsQuery,
	"build.seatpost=setback_15&limit.rows_per_frame=0&target.brp.x_mm=-216.2&target.brp.y_mm=714.0&target.grip.x_mm=700.0&target.grip.y_mm=743.0",
	"build.seatpost=setback_0&target.brp.x_mm=-212.5&target.brp.y_mm=713.71&target.grip.x_mm=-0.01&target.grip.y_mm=700",
	"settings.grip_oval.semi_minor_mm=5&settings.grip_oval.semi_major_mm=8.5&settings.grip_oval.major_axis_heading_deg=30",
	"settings.sag_pct.sid_d1_100=20&settings.sag_pct.fox34_120-534x44=17.5",
}

func decodeCompareValues(t *testing.T, values url.Values) query.Compare {
	t.Helper()
	tree, err := document.Unflatten(values)
	if err != nil {
		t.Fatalf("Unflatten(%s): %v", values.Encode(), err)
	}
	var c query.Compare
	if err := document.Decode(tree, &c); err != nil {
		t.Fatalf("Decode(%s): %v", values.Encode(), err)
	}
	return c
}

// compareTOML writes values as a TOML document of dotted keys, quoting the
// values that are not numbers.
func compareTOML(values url.Values) string {
	var doc strings.Builder
	for _, key := range slices.Sorted(maps.Keys(values)) {
		value := values.Get(key)
		if _, err := strconv.ParseFloat(value, 64); err != nil {
			value = strconv.Quote(value)
		}
		fmt.Fprintf(&doc, "%s = %s\n", key, value)
	}
	return doc.String()
}

// Every compare test query survives struct → dotted → struct and
// file → struct → dotted → struct unchanged.
func TestCompareQueryRoundTrips(t *testing.T) {
	for _, raw := range compareTestQueries {
		overrides, err := url.ParseQuery(raw)
		if err != nil {
			t.Fatal(err)
		}
		values := querytest.CompareValues(overrides)
		want := decodeCompareValues(t, values)
		if _, err := want.Resolve(); err != nil {
			t.Fatalf("%q: Resolve: %v", raw, err)
		}
		if got := decodeCompareValues(t, document.Flatten(want)); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: struct → dotted → struct = %+v, want %+v", raw, got, want)
		}

		tree, err := document.Read(strings.NewReader(compareTOML(values)))
		if err != nil {
			t.Fatalf("%q: Read: %v", raw, err)
		}
		var fromFile query.Compare
		if err := document.Decode(tree, &fromFile); err != nil {
			t.Fatalf("%q: Decode file: %v", raw, err)
		}
		if !reflect.DeepEqual(fromFile, want) {
			t.Errorf("%q: file → struct = %+v, want %+v", raw, fromFile, want)
		}
		if got := decodeCompareValues(t, document.Flatten(fromFile)); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: file → struct → dotted → struct = %+v, want %+v", raw, got, want)
		}
	}
}

// The entry URL is the entry query, encoded.
func TestCompareEntryURLRoundTrips(t *testing.T) {
	u, err := url.Parse(query.CompareEntryURL())
	if err != nil {
		t.Fatal(err)
	}
	if got := decodeCompareValues(t, u.Query()); !reflect.DeepEqual(got, query.StartCompare()) {
		t.Errorf("entry URL decodes to %+v, want %+v", got, query.StartCompare())
	}
}
