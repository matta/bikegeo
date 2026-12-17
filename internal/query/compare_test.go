package query_test

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/clause"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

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

// selectRow runs the compare query q over row's frame trimmed to its size and
// fork, and returns the resolved query, the result, and its row at row's sag.
func selectRow(t *testing.T, q query.Compare, row bikeRow) (query.ResolvedCompare, query.CompareResult, query.PlacedSetup) {
	t.Helper()
	c := querytest.MustResolveCompare(t, q)
	c.Request.Frames = trimFrames(t, row.frame, row.size, row.fork)
	c.Clauses.PerGroup = nil
	result := mustSelectAndResolve(t, c)
	for _, r := range result.Rows {
		if r.Setup.SagPercent == row.sagPct {
			return c, result, r.PlacedSetup
		}
	}
	t.Fatalf("%s: no %v%% sag row for %+v", formatQueryJSON(q), row.sagPct, row)
	return c, result, query.PlacedSetup{}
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
	c := querytest.MustResolveCompare(t, query.StartCompare())
	raw := "starting query"
	{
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
		assertCompareClauses(t, raw, c.Clauses, 1, 0)
		_, rowsPerFrameSet := c.Query.Limit.RowsPerFrame.Get()
		_, rowsSet := c.Query.Limit.Rows.Get()
		if rowsPerFrameSet || rowsSet {
			t.Errorf("%q: limit.rows_per_frame set %v, limit.rows set %v; want both unset", raw, rowsPerFrameSet, rowsSet)
		}
		if c.Request.SaddleTopPitchDeg != 0 {
			t.Errorf("%q: SaddleTopPitchDeg = %v; want 0", raw, c.Request.SaddleTopPitchDeg)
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

// wantCompareGrouping is what makes two setups the same row: they differ only in
// stem and spacers.
var wantCompareGrouping = []string{"frame.id", "size.name", "fork.id", "fork.offset_mm", "fork.sag_pct"}

func assertCompareClauses(t *testing.T, label string, got clause.Query[compare.Setup], wantPerFrame, wantTotal int) {
	t.Helper()
	gotGrouping := make([]string, len(got.Grouping))
	for i, col := range got.Grouping {
		gotGrouping[i] = col.Name()
	}
	if !slices.Equal(gotGrouping, wantCompareGrouping) {
		t.Errorf("%s: Clauses.Grouping = %v, want %v", label, gotGrouping, wantCompareGrouping)
	}
	switch {
	case wantPerFrame == 0 && got.PerGroup != nil:
		t.Errorf("%s: Clauses.PerGroup = %+v, want nil", label, got.PerGroup)
	case wantPerFrame != 0 && got.PerGroup == nil:
		t.Errorf("%s: Clauses.PerGroup = nil, want 1 column (%q) with %d rows", label, "frame.id", wantPerFrame)
	case wantPerFrame != 0:
		cols := make([]string, len(got.PerGroup.Columns))
		for i, col := range got.PerGroup.Columns {
			cols[i] = col.Name()
		}
		if !slices.Equal(cols, []string{"frame.id"}) || got.PerGroup.Rows != wantPerFrame {
			t.Errorf("%s: Clauses.PerGroup = {Columns:%v Rows:%d}, want {Columns:[frame.id] Rows:%d}",
				label, cols, got.PerGroup.Rows, wantPerFrame)
		}
	}
	switch {
	case wantTotal == 0 && got.Limit != nil:
		t.Errorf("%s: Clauses.Limit = %d, want nil", label, *got.Limit)
	case wantTotal != 0 && got.Limit == nil:
		t.Errorf("%s: Clauses.Limit = nil, want %d", label, wantTotal)
	case wantTotal != 0 && *got.Limit != wantTotal:
		t.Errorf("%s: Clauses.Limit = %d, want %d", label, *got.Limit, wantTotal)
	}
}

// TestResolveCompareOrder checks that a query's order keeps its entries'
// sequence, sorts each column the way the entry says, and, when unset, adds no
// keys of its own.
func TestResolveCompareOrder(t *testing.T) {
	cases := []struct {
		order []string
		want  []string
	}{
		{nil, nil},
		{[]string{"stem.length_mm"}, []string{"stem.length_mm ascending"}},
		{
			[]string{"stem.angle_deg desc", "grip_miss_ratio", "frame.id desc"},
			[]string{"stem.angle_deg descending", "grip_miss_ratio ascending", "frame.id descending"},
		},
		{[]string{" spacers_mm   desc "}, []string{"spacers_mm descending"}},
	}
	directions := map[clause.Direction]string{clause.Ascending: "ascending", clause.Descending: "descending"}
	for _, tc := range cases {
		c := querytest.MustResolveCompare(t, compareWith(func(q *query.Compare) { q.Order = tc.order }))
		var got []string
		for _, key := range c.Clauses.Order {
			got = append(got, key.Column.Name()+" "+directions[key.Direction])
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("order %q resolves to %q, want %q", tc.order, got, tc.want)
		}
	}
}

// TestCompareOrderChoosesTheShownCockpit checks that the order decides which
// stem stands for a fork, not only how the rows are sorted. It runs one fork
// that reaches the targets with stems of several lengths, and expects the
// closest fit to use neither the shortest nor the longest of them.
func TestCompareOrderChoosesTheShownCockpit(t *testing.T) {
	krampus := bikeRow{"surly-krampus", "XL", "fox34_120-534x44", 20}
	stemLength := func(order ...string) float64 {
		_, _, row := selectRow(t, compareWith(func(q *query.Compare) { q.Order = order }), krampus)
		if row.Setup.Status != fit.StatusReached {
			t.Fatalf("order %q: outcome %s, want reached", order, row.Setup.Status)
		}
		return row.Setup.Stem.Part.LengthMm()
	}
	shortest, longest := stemLength("stem.length_mm"), stemLength("stem.length_mm desc")
	closest := stemLength("grip_miss_ratio")
	if shortest >= closest || closest >= longest {
		t.Errorf("stem lengths: shortest first %v, closest fit first %v, longest first %v; want them increasing", shortest, closest, longest)
	}
}

func TestResolveCompareLimits(t *testing.T) {
	limits := compareWith(func(q *query.Compare) {
		q.Limit.RowsPerFrame = document.Some(2)
		q.Limit.Rows = document.Some(5)
	})
	c := querytest.MustResolveCompare(t, limits)
	assertCompareClauses(t, "rows_per_frame=2 rows=5", c.Clauses, 2, 5)
	noRowsPerFrame := compareWith(func(q *query.Compare) { q.Limit.RowsPerFrame = document.Some(0) })
	c = querytest.MustResolveCompare(t, noRowsPerFrame)
	assertCompareClauses(t, "rows_per_frame=0", c.Clauses, 0, 0)
	rowsPerFrame, rowsPerFrameSet := c.Query.Limit.RowsPerFrame.Get()
	_, rowsSet := c.Query.Limit.Rows.Get()
	if rowsPerFrame != 0 || !rowsPerFrameSet || rowsSet {
		t.Errorf("limit.rows_per_frame=0: Query.Limit.RowsPerFrame = (%d, %v), Query.Limit.Rows set = %v; want (0, true), false",
			rowsPerFrame, rowsPerFrameSet, rowsSet)
	}
}

func TestResolveCompareRejectsInvalidQueries(t *testing.T) {
	const rigid = "lithic_carbon_mountain-495x44"
	// Inputs no query struct encodes: unknown and retired keys, lists for
	// single-valued fields, wrong types, and missing required fields.
	decodeCases := []struct {
		name    string
		edit    func(map[string]any)
		path    string
		wantErr string
	}{
		// Unknown keys, including every key of the old compare query
		{"bar_option", func(m map[string]any) { setPath(m, "bar_option", "all") }, "bar_option", "unknown key"},
		{"build.stem", func(m map[string]any) { setPath(m, "build.stem", "x") }, "build.stem", "unknown key"},
		{"target.hands section", func(m map[string]any) { setPath(m, "target.hands", map[string]any{"x_mm": 1.0}) }, "target.hands", "takes one value"},
		{"top_per_frame", func(m map[string]any) { setPath(m, "top_per_frame", int64(0)) }, "top_per_frame", "unknown key"},
		{"top", func(m map[string]any) { setPath(m, "top", int64(0)) }, "top", "unknown key"},
		{"post", func(m map[string]any) { setPath(m, "post", "setback_0") }, "post", "unknown key"},
		{"brp_x", func(m map[string]any) { setPath(m, "brp_x", -219.0) }, "brp_x", "unknown key"},
		{"grip", func(m map[string]any) { setPath(m, "grip", "off") }, "grip", "unknown key"},
		{"grip_oval_minor", func(m map[string]any) { setPath(m, "grip_oval_minor", 10.0) }, "grip_oval_minor", "unknown key"},
		{"sag", func(m map[string]any) { setPath(m, "sag", "sid_d1_100:20") }, "sag", "unknown key"},
		{"frame", func(m map[string]any) { setPath(m, "frame", "surly-krampus") }, "frame", "unknown key"},
		{"rail_pitch", func(m map[string]any) { setPath(m, "rail_pitch", -2.0) }, "rail_pitch", "unknown key"},

		// List for single-valued keys
		{"limit.rows list", func(m map[string]any) { setPath(m, "limit.rows", []any{int64(1), int64(2)}) }, "limit.rows", "takes one value"},
		{"build.seatpost list", func(m map[string]any) { setPath(m, "build.seatpost", []any{"setback_0", "setback_15"}) }, "build.seatpost", "takes one value"},
		{"sag list", func(m map[string]any) { setPath(m, "settings.sag_pct.sid_d1_100", []any{15.0, 20.0}) }, "settings.sag_pct.sid_d1_100", "takes one value"},

		// Type mismatches
		{"order text", func(m map[string]any) { setPath(m, "order", "stem.length_mm") }, "order", "want a list"},
		{"order number", func(m map[string]any) { setPath(m, "order", []any{int64(1)}) }, "order[0]", "want text"},
		{"limit.rows_per_frame float", func(m map[string]any) { setPath(m, "limit.rows_per_frame", 1.5) }, "limit.rows_per_frame", "want an integer"},
		{"limit.rows text", func(m map[string]any) { setPath(m, "limit.rows", "abc") }, "limit.rows", "want an integer"},
		{"target.brp.x_mm text", func(m map[string]any) { setPath(m, "target.brp.x_mm", "abc") }, "target.brp.x_mm", "want a number"},
		{"target.brp.y_mm NaN", func(m map[string]any) { setPath(m, "target.brp.y_mm", math.NaN()) }, "target.brp.y_mm", "finite number"},
		{"target.grip.x_mm Inf", func(m map[string]any) { setPath(m, "target.grip.x_mm", math.Inf(1)) }, "target.grip.x_mm", "finite number"},
		{"target.brp scalar", func(m map[string]any) { setPath(m, "target.brp", int64(5)) }, "target.brp", "want a section"},
		{"sag text", func(m map[string]any) { setPath(m, "settings.sag_pct.sid_d1_100", "abc") }, "settings.sag_pct.sid_d1_100", "want a number"},

		// Missing required fields
		{"missing build.seatpost", func(m map[string]any) { deletePath(m, "build.seatpost") }, "build.seatpost", "required"},
		{"missing target.brp.x_mm", func(m map[string]any) { deletePath(m, "target.brp.x_mm") }, "target.brp.x_mm", "required"},
		{"missing target.grip.y_mm", func(m map[string]any) { deletePath(m, "target.grip.y_mm") }, "target.grip.y_mm", "required"},
		{"missing target.hands", func(m map[string]any) { deletePath(m, "target.hands") }, "target.hands", "required"},
		{"missing semi_minor_mm", func(m map[string]any) { deletePath(m, "settings.grip_oval.semi_minor_mm") }, "settings.grip_oval.semi_minor_mm", "required"},
		{"missing major_axis_heading_deg", func(m map[string]any) { deletePath(m, "settings.grip_oval.major_axis_heading_deg") }, "settings.grip_oval.major_axis_heading_deg", "required"},
		{"missing sid_d1_100 sag", func(m map[string]any) { deletePath(m, "settings.sag_pct.sid_d1_100") }, "settings.sag_pct.sid_d1_100", `required: suspension fork "sid_d1_100" needs a seated sag`},

		{"major_axis_heading_deg text", func(m map[string]any) { setPath(m, "settings.grip_oval.major_axis_heading_deg", "up") }, "settings.grip_oval.major_axis_heading_deg", "want a number"},
	}
	for _, tc := range decodeCases {
		tree := queryTree(t, query.StartCompare())
		tc.edit(tree)
		_, err := query.ResolveCompare(tree)
		if err == nil {
			t.Errorf("%q: ResolveCompare succeeded, want error", tc.name)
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
		{func(q *query.Compare) { q.Order = []string{"stem.length_mm", "grip"} }, "order[1]", `unknown column "grip"`},
		{func(q *query.Compare) { q.Order = []string{"desc"} }, "order[0]", `unknown column "desc"`},
		{func(q *query.Compare) { q.Order = []string{"spacers_mm", "stem.length_mm", "spacers_mm desc"} }, "order[2]", `names column "spacers_mm" twice`},
		{func(q *query.Compare) { q.Order = []string{"stem.length_mm", ""} }, "order[1]", "must name a column"},
		{func(q *query.Compare) { q.Order = []string{"  "} }, "order[0]", "must name a column"},
		{func(q *query.Compare) { q.Order = []string{"stem.length_mm asc"} }, "order[0]", "want a column, or"},
		{func(q *query.Compare) { q.Order = []string{"stem.length_mm DESC"} }, "order[0]", "want a column, or"},
		{func(q *query.Compare) { q.Order = []string{"stem.length_mm desc desc"} }, "order[0]", "want a column, or"},
		{func(q *query.Compare) { q.Limit.RowsPerFrame = document.Some(-1) }, "limit.rows_per_frame", "non-negative integer"},
		{func(q *query.Compare) { q.Limit.Rows = document.Some(-1) }, "limit.rows", "non-negative integer"},
		{func(q *query.Compare) { q.Settings.GripOval.SemiMinorMm = 30 }, "settings.grip_oval.semi_minor_mm", "must not exceed"},
		{func(q *query.Compare) { q.Settings.GripOval.SemiMajorMm = 0 }, "settings.grip_oval.semi_major_mm", "semi-major"},
		{func(q *query.Compare) { q.Settings.GripOval.SemiMinorMm = -10 }, "settings.grip_oval.semi_minor_mm", "semi-minor"},
		{func(q *query.Compare) { q.Settings.SagPct[rigid] = 20 }, "settings.sag_pct." + rigid, "names rigid fork"},
		{func(q *query.Compare) { q.Settings.SagPct["nope"] = 20 }, "settings.sag_pct.nope", "names no catalog suspension fork"},
		{func(q *query.Compare) { q.Settings.SagPct["sid_d1_100"] = -1 }, "settings.sag_pct.sid_d1_100", "[0, 100]"},
		{func(q *query.Compare) { q.Settings.SagPct["sid_d1_100"] = 101 }, "settings.sag_pct.sid_d1_100", "[0, 100]"},
	}
	for _, tc := range domainCases {
		q := compareWith(tc.edit)
		_, err := q.Resolve()
		if err == nil {
			t.Errorf("%s: Resolve succeeded, want error", formatQueryJSON(q))
			continue
		}
		assertFieldError(t, err, tc.path, tc.wantErr)
	}
}

// One pass reports every field Decode rejects.
func TestResolveCompareReportsEveryDecodeError(t *testing.T) {
	tree := queryTree(t, query.StartCompare())
	setPath(tree, "z_bad", int64(1))
	setPath(tree, "a_bad", int64(2))
	deletePath(tree, "build.seatpost")
	setPath(tree, "limit.rows", "abc")
	_, err := query.ResolveCompare(tree)
	assertFieldError(t, err, "a_bad", "unknown key")
	assertFieldError(t, err, "z_bad", "unknown key")
	assertFieldError(t, err, "build.seatpost", "required")
	assertFieldError(t, err, "limit.rows", "want an integer")
}

func mustSelectAndResolve(t *testing.T, c query.ResolvedCompare) query.CompareResult {
	t.Helper()
	placed, err := query.SelectCompareSetups(c.Request, c.Clauses)
	if err != nil {
		t.Fatalf("SelectCompareSetups: %v", err)
	}
	result, err := c.ResolveResult(placed)
	if err != nil {
		t.Fatalf("ResolveResult: %v", err)
	}
	return result
}

func TestParseCompareSelectAndResolve(t *testing.T) {
	cases := []struct {
		name   string
		query  query.Compare
		row    bikeRow
		postID string
		extra  func(t *testing.T, row query.PlacedSetup)
	}{
		{name: "default bar", query: query.StartCompare(), row: bikeRow{"surly-krampus", "XL", "fox34_120-534x44", 20}, postID: "redshift_shockstop_pro"},
		{
			name: "sliding dropout", query: query.StartCompare(), row: bikeRow{"binary-havok", "L", "enve_mountain_boost-490x44", 0},
			postID: "redshift_shockstop_pro",
			extra: func(t *testing.T, row query.PlacedSetup) {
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
			c, result, row := selectRow(t, tc.query, tc.row)
			if len(result.Rows) != 1 {
				t.Fatalf("%d rows, want 1", len(result.Rows))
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
			assertNear(t, "GripMissRatio", row.Build.GripMissRatio(), math.Hypot((dx*cos+dy*sin)/20, (dy*cos-dx*sin)/10), 1e-9)
			if row.Build.Status() == fit.StatusReached && row.Build.GripMissRatio() > fit.MaxNormalizedRadius+1e-9 {
				t.Errorf("GripMissRatio = %v, want <= 1 for StatusReached", row.Build.GripMissRatio())
			}
			if row.Build.Status() == fit.StatusHandsOutOfRange && row.Build.GripMissRatio() <= fit.MaxNormalizedRadius+1e-9 {
				t.Errorf("GripMissRatio = %v, want > 1 for StatusHandsOutOfRange", row.Build.GripMissRatio())
			}

			if tc.extra != nil {
				tc.extra(t, row)
			}
		})
	}
}

// TestParseCompareDefaultAllFrames ranks every catalog frame and checks that
// each one ranks. Only it and the temporary TestStartCompareOrderIsUnchanged
// rank the full catalog; every other compare test ranks trimmed frames.
func TestParseCompareDefaultAllFrames(t *testing.T) {
	result := mustSelectAndResolve(t, querytest.MustResolveCompare(t, query.StartCompare()))
	if result.PostID != "redshift_shockstop_pro" {
		t.Errorf("PostID %q, want redshift_shockstop_pro", result.PostID)
	}

	frames := catalog.Frames()
	if len(result.Rows) != len(frames) {
		t.Fatalf("got %d rows, want %d (one per catalog frame)", len(result.Rows), len(frames))
	}
	seen := make(map[string]bool, len(frames))
	for i, row := range result.Rows {
		if seen[row.Setup.FrameID] {
			t.Errorf("duplicate frame %q at row %d", row.Setup.FrameID, i)
		}
		seen[row.Setup.FrameID] = true
		if i > 0 && compareStartOrder(result.Rows[i-1].Setup, row.Setup) > 0 {
			t.Errorf("rows %d and %d out of starting order: %+v before %+v", i-1, i, result.Rows[i-1].Setup, row.Setup)
		}
		if row.Build.Status() == fit.StatusReached && row.Build.GripMissRatio() > fit.MaxNormalizedRadius+1e-9 {
			t.Errorf("row %d (%s): StatusReached with GripMissRatio = %v", i, row.Setup.FrameID, row.Build.GripMissRatio())
		}
	}
	for _, f := range frames {
		if !seen[f.ID] {
			t.Errorf("catalog frame %q missing from default ranking", f.ID)
		}
	}
}

// compareStartOrder compares two setups in data/start_compare.toml's order:
// outcome first, then BRP angle and height miss magnitudes, grip miss ratio,
// spacers, stem length, stem angle magnitude, and stem angle descending.
func compareStartOrder(a, b compare.Setup) int {
	statusRank := func(s fit.Status) int {
		switch s {
		case fit.StatusReached:
			return 0
		case fit.StatusHandsOutOfRange:
			return 1
		case fit.StatusRearLimit:
			return 2
		case fit.StatusHeightOutOfRange:
			return 3
		default:
			panic(fmt.Sprintf("unexpected fit status %q", s))
		}
	}
	return cmp.Or(
		cmp.Compare(statusRank(a.Status), statusRank(b.Status)),
		cmp.Compare(math.Abs(float64(a.BRPAngleMissDeg)), math.Abs(float64(b.BRPAngleMissDeg))),
		cmp.Compare(math.Abs(a.BRPHeightMissMm), math.Abs(b.BRPHeightMissMm)),
		cmp.Compare(a.GripMissRatio, b.GripMissRatio),
		cmp.Compare(a.SpacersMm, b.SpacersMm),
		cmp.Compare(a.Stem.Part.LengthMm(), b.Stem.Part.LengthMm()),
		cmp.Compare(math.Abs(float64(a.Stem.Part.AngleDeg())), math.Abs(float64(b.Stem.Part.AngleDeg()))),
		cmp.Compare(float64(b.Stem.Part.AngleDeg()), float64(a.Stem.Part.AngleDeg())),
	)
}

func TestCompareBikeForRowJSONRoundTrip(t *testing.T) {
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
			c, _, row := selectRow(t, tc.query, tc.row)
			rowBike, err := c.BikeForRow(row)
			if err != nil {
				t.Fatalf("BikeForRow: %v", err)
			}
			_, hasSag := rowBike.Settings.SagPct[tc.row.fork]
			if rigid := tc.row.sagPct == 0; hasSag == rigid {
				t.Errorf("BikeForRow sag for %s present=%v for a row at %v%% sag", tc.row.fork, hasSag, tc.row.sagPct)
			}
			if rowBike.Build.Stem != row.Build.StemID() {
				t.Errorf("row query stem = %q, want the stem ID %q", rowBike.Build.Stem, row.Build.StemID())
			}
			if _, set := rowBike.Build.LowerCupMm.Get(); set {
				t.Errorf("BikeForRow converted modeled lower cup into a numeric override")
			}
			b, err := query.ResolveBike(queryTree(t, rowBike))
			if err != nil {
				t.Fatalf("ResolveBike(%s): %v", formatQueryJSON(rowBike), err)
			}
			if b.BrpTarget == nil || *b.BrpTarget != c.BrpTarget {
				t.Errorf("BikeForRow did not reproduce the BRP target")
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
			res, err := b.Evaluate()
			if err != nil {
				t.Fatalf("Evaluate: %v", err)
			}
			rowPlacement := row.Build.Placement()
			if res.Placement.Settings != rowPlacement.Settings {
				t.Errorf("submitted Placement.Settings = %+v, want %+v", res.Placement.Settings, rowPlacement.Settings)
			}
			assertNear(t, "submitted BRP distance", res.Placement.Saddle.BRP.Origin().DistanceTo(rowPlacement.Saddle.BRP.Origin()), 0, 1e-9)
			assertNear(t, "submitted HandGrip distance", res.Placement.Handlebar.HandGrip.Origin().DistanceTo(rowPlacement.Handlebar.HandGrip.Origin()), 0, 1e-9)
			if got := string(res.Fit.Status()); got != string(row.Build.Status()) {
				t.Errorf("submitted fit status = %q, want %q", got, row.Build.Status())
			}
			gripMissRatio, _ := res.Fit.GripMissRatio()
			assertNear(t, "submitted GripMissRatio", gripMissRatio, row.Build.GripMissRatio(), 1e-9)
		})
	}

	t.Run("negative cases", func(t *testing.T) {
		c := querytest.MustResolveCompare(t, query.StartCompare())
		badRows := []struct {
			row     query.PlacedSetup
			wantErr string
		}{
			{query.PlacedSetup{Setup: compare.Setup{FrameID: "nope"}}, "unknown frame"},
			{query.PlacedSetup{Setup: compare.Setup{FrameID: "surly-krampus", SizeName: "XXL"}}, "has no size"},
			{query.PlacedSetup{Setup: compare.Setup{FrameID: "surly-krampus", SizeName: "XL", ForkID: "nope"}}, "has no fork"},
		}
		for _, tc := range badRows {
			if _, err := c.BikeForRow(tc.row); err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("BikeForRow(%+v) err = %v, want containing %q", tc.row, err, tc.wantErr)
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
	result := mustSelectAndResolve(t, c)
	if len(result.Rows) != 4 {
		t.Errorf("krampus pike_120 has %d rows, want 4 (4 sizes at the entry sag)", len(result.Rows))
	}
	for _, row := range result.Rows {
		if row.Setup.ForkID != "pike_120" {
			t.Errorf("row fork = %q, want pike_120", row.Setup.ForkID)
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

func TestEstimatedInsertionAssumptionReportedPerFrameSize(t *testing.T) {
	hasInsertionAssumption := func(inputs []datafile.Assumption, frameID string) bool {
		for _, a := range inputs {
			if a.PartID == frameID && a.Field == "max_post_insertion_mm" {
				return true
			}
		}
		return false
	}
	cases := []struct {
		name     string
		row      bikeRow
		wantNote bool
	}{
		{"undeclared insertion (Surly Krampus XL)", bikeRow{"surly-krampus", "XL", "fox34_120-534x44", 20}, true},
		{"published insertion (Otso Fenrir L)", bikeRow{"otso-fenrir-stainless", "L", "sid_d1_110", 15}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, _, row := selectRow(t, query.StartCompare(), tc.row)
			gotCompare := hasInsertionAssumption(c.RowAssumptions(row), tc.row.frame)
			if gotCompare != tc.wantNote {
				t.Errorf("RowAssumptions has max_post_insertion_mm = %v, want %v", gotCompare, tc.wantNote)
			}
			bikeQ, err := c.BikeForRow(row)
			if err != nil {
				t.Fatalf("BikeForRow: %v", err)
			}
			bikeRes, err := querytest.MustResolveBike(t, bikeQ).Evaluate()
			if err != nil {
				t.Fatalf("Evaluate: %v", err)
			}
			gotBike := hasInsertionAssumption(bikeRes.AssumedInputs, tc.row.frame)
			if gotBike != tc.wantNote {
				t.Errorf("BikeResult.AssumedInputs has max_post_insertion_mm = %v, want %v", gotBike, tc.wantNote)
			}
		})
	}
}

func TestCompareOrdersByNewFigureColumns(t *testing.T) {
	for _, tc := range []struct {
		name  string
		order []string
		desc  bool
		read  func(compare.Setup) float64
	}{
		{"bb_height_mm asc", []string{"bb_height_mm"}, false, func(s compare.Setup) float64 { return s.Summary.BBHeightMm }},
		{"rail_room_min_mm desc", []string{"rail_room_min_mm desc"}, true, func(s compare.Setup) float64 { return s.RailRoom.MinMm() }},
		{"saddle_room_min_deg desc", []string{"saddle_room_min_deg desc"}, true, func(s compare.Setup) float64 { return float64(s.SaddleRoom.MinDeg()) }},
		{"grip_miss_distance_mm asc", []string{"grip_miss_distance_mm"}, false, func(s compare.Setup) float64 { return s.GripMissDistanceMm }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := compareWith(func(q *query.Compare) {
				q.Order = tc.order
				q.Limit.RowsPerFrame = document.Some(1)
			})
			res := mustSelectAndResolve(t, querytest.MustResolveCompare(t, q))
			if len(res.Rows) < 2 {
				t.Fatalf("got %d rows, want at least 2", len(res.Rows))
			}
			for i := 1; i < len(res.Rows); i++ {
				prev, cur := res.Rows[i-1].Setup, res.Rows[i].Setup
				if prev.Status != cur.Status {
					continue
				}
				a, b := tc.read(prev), tc.read(cur)
				if tc.desc && a < b {
					t.Errorf("row %d (%v) came before row %d (%v) under %v", i-1, a, i, b, tc.order)
				}
				if !tc.desc && a > b {
					t.Errorf("row %d (%v) came before row %d (%v) under %v", i-1, a, i, b, tc.order)
				}
			}
		})
	}
}
