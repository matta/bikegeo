package query_test

import (
	"errors"
	"math"
	"net/url"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

// mustParseBike resolves the starting bike query with raw's dotted keys
// replacing its values.
func mustParseBike(t *testing.T, raw string) query.ResolvedBike {
	t.Helper()
	b, err := querytest.ResolveBike(mustParseQuery(t, raw))
	if err != nil {
		t.Fatalf("ResolveBike(%q): %v", raw, err)
	}
	return b
}

// bikeErrors resolves the starting bike query with raw's dotted keys
// replacing its values, and returns its rejections.
func bikeErrors(t *testing.T, raw string) document.Errors {
	t.Helper()
	_, err := querytest.ResolveBike(mustParseQuery(t, raw))
	errs, ok := errors.AsType[document.Errors](err)
	if !ok {
		t.Fatalf("ResolveBike(%q) error = %v, want document.Errors", raw, err)
	}
	return errs
}

func cupString(c parts.LowerCupSetup) string {
	return string(c.Standard) + " " + query.FormatFloat(c.StackMm)
}

func frameChainstay(t *testing.T, b query.ResolvedBike) float64 {
	t.Helper()
	fr, err := b.FramePart()
	if err != nil {
		t.Fatalf("FramePart: %v", err)
	}
	return fr.Dimensions().ChainstayMm
}

// stockRedshiftLimits returns the stock Redshift post's own insertion limits.
// They lie inside the frames' limits used here, so their midpoint is the
// insertion an unset field resolves to.
func stockRedshiftLimits(t *testing.T) bounds.BoundedRange {
	t.Helper()
	post, ok := catalog.SeatpostByID("redshift_shockstop_pro")
	if !ok {
		t.Fatal("catalog has no redshift_shockstop_pro")
	}
	return post.Part.InsertionLimits()
}

func TestStartBikeResolves(t *testing.T) {
	b, err := query.StartBike().Resolve()
	if err != nil {
		t.Fatal(err)
	}
	p := b.Params
	if b.Frame.ID != "otso-fenrir-stainless" || b.Size.Name != "L" || b.ForkID != "lithic_carbon_mountain-495x44" ||
		b.Bar.ID != "persuader" || b.Post.ID != "redshift_shockstop_pro" || b.StemID() != "generic-60--6" {
		t.Errorf("unexpected IDs %q %q %q %q %q %q", b.Frame.ID, b.Size.Name, b.ForkID, b.Bar.ID, b.Post.ID, b.StemID())
	}
	if b.LowerCup().Standard != parts.LowerCupEC44 || p.LowerCupMm != 12 || p.ForkA2cMm != 495 || b.SagPct() != 0 {
		t.Errorf("cup/fork = %+v / a2c %v sag %v", b.LowerCup(), p.ForkA2cMm, b.SagPct())
	}
	if p.PostInsertMm != stockRedshiftLimits(t).Midpoint() || p.SpacersMm != 20 || p.StemLengthMm != 60 || p.StemAngleDeg != -6 {
		t.Errorf("post/stem = %v / spacers %v len %v ang %v", p.PostInsertMm, p.SpacersMm, p.StemLengthMm, p.StemAngleDeg)
	}
	if b.BrpTarget == nil || *b.BrpTarget != dynPt(-216.3, 722.4) ||
		b.GripTarget == nil || *b.GripTarget != dynPt(453.8, 743.0) {
		t.Errorf("targets = %v / %v", b.BrpTarget, b.GripTarget)
	}
	if b.AllForkOptions {
		t.Error("starting query ranks every fork, want the selected one")
	}
	// The starting query enters no adjustment, so each one resolves from the
	// part choices.
	if _, set := b.Query.Build.PostInsertMm.Get(); set {
		t.Error("starting query enters a post insertion")
	}
	if got, _ := b.Completed.Build.PostInsertMm.Get(); got != p.PostInsertMm {
		t.Errorf("completed post insertion = %v, want %v", got, p.PostInsertMm)
	}
}

func TestResolveBikeAllFramesAndSlidingDropouts(t *testing.T) {
	b := mustParseBike(t, "frame=surly-krampus&size=XL&build.fork=fox34_120-534x44&settings.sag_pct.fox34_120-534x44=20")
	if b.Frame.ID != "surly-krampus" || b.Size.Name != "XL" || b.ForkID != "fox34_120-534x44" ||
		b.SagPct() != 20 || cupString(b.LowerCup()) != "EC44 12" || b.Params.PostInsertMm != stockRedshiftLimits(t).Midpoint() {
		t.Errorf("krampus = %s %s %s sag %v cup %s ins %v", b.Frame.ID, b.Size.Name, b.ForkID, b.SagPct(), cupString(b.LowerCup()), b.Params.PostInsertMm)
	}

	b = mustParseBike(t, "frame=binary-havok&size=L&build.fork=sid_d1_100")
	if b.ForkID != "sid_d1_100" || b.SagPct() != 15 || frameChainstay(t, b) != 460 || cupString(b.LowerCup()) != "EC44 12" || b.Params.PostInsertMm != stockRedshiftLimits(t).Midpoint() {
		t.Errorf("havok = %s chainstay %v cup %s ins %v", b.ForkID, frameChainstay(t, b), cupString(b.LowerCup()), b.Params.PostInsertMm)
	}

	b = mustParseBike(t, "frame=binary-havok&size=L&build.fork=basis")
	if frameChainstay(t, b) != 445 || cupString(b.LowerCup()) != "EC44 10" || b.Params.ForkA2cMm != 485 ||
		b.SagPct() != 0 || !b.IsBasisFork() {
		t.Errorf("havok basis = chainstay %v cup %s a2c %v sag %v basis %v", frameChainstay(t, b), cupString(b.LowerCup()), b.Params.ForkA2cMm, b.SagPct(), b.IsBasisFork())
	}

	b = mustParseBike(t, "frame=salsa-fargo&size=XS&build.fork=basis&build.seatpost=setback_0")
	insBounds, _, err := b.RearBounds()
	if err != nil {
		t.Fatal(err)
	}
	assertNear(t, "fargo min", insBounds.Min(), 100, 1e-9)
	assertNear(t, "fargo max", insBounds.Max(), 335.6, 1e-9)
	assertNear(t, "fargo insertion", b.Params.PostInsertMm, 217.8, 1e-9)

	for _, f := range catalog.Frames() {
		for _, sz := range f.Sizes {
			for _, fork := range append([]string{query.BasisForkID}, f.ForkOptions()[0].ID()) {
				q := url.Values{"frame": {f.ID}, "size": {sz.Name}, "build.fork": {fork}}
				if _, err := querytest.ResolveBike(q); err != nil {
					t.Errorf("frame %s size %s fork %s: %v", f.ID, sz.Name, fork, err)
				}
			}
		}
	}
}

// TestUnsetFieldsFollowThePartChoices switches frame, size, fork, and post
// with every adjustment unset: each one resolves from the new choices, and
// none is written into the query.
func TestUnsetFieldsFollowThePartChoices(t *testing.T) {
	start := mustParseBike(t, "")
	for _, tc := range []struct {
		name, raw    string
		a2c, cup     float64
		insertionMid bool
	}{
		{"frame", "frame=surly-krampus&size=L&build.fork=fox34_120-534x44", 534, 12, true},
		{"size", "size=XL", 495, 12, true},
		{"fork", "build.fork=sid_d1_110", 514.5, 12, true},
		{"post", "build.seatpost=setback_0", 495, 12, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := mustParseBike(t, tc.raw)
			if b.Params.ForkA2cMm != tc.a2c || b.Params.LowerCupMm != tc.cup {
				t.Errorf("a2c %v cup %v, want %v %v", b.Params.ForkA2cMm, b.Params.LowerCupMm, tc.a2c, tc.cup)
			}
			allowed, _, err := b.RearBounds()
			if err != nil {
				t.Fatal(err)
			}
			if want := (allowed.Min() + allowed.Max()) / 2; b.Params.PostInsertMm != want {
				t.Errorf("insertion %v, want the midpoint %v", b.Params.PostInsertMm, want)
			}
			if tc.name == "post" && b.Params.PostInsertMm == start.Params.PostInsertMm {
				t.Errorf("post switch kept insertion %v", b.Params.PostInsertMm)
			}
			flat := document.Flatten(b.Query)
			for _, path := range []string{"build.fork_a2c_mm", "build.lower_cup_mm", "build.post_insert_mm", "build.rail_offset_mm", "build.rail_pitch_deg"} {
				if flat.Has(path) {
					t.Errorf("query carries %s=%s, want it unset", path, flat.Get(path))
				}
			}
		})
	}
}

// TestEnteredAdjustmentsSurviveSwitches keeps a value entered for an
// adjustment across a part switch, without clamping it, and reports one the
// new parts cannot reach by its path.
func TestEnteredAdjustmentsSurviveSwitches(t *testing.T) {
	for _, tc := range []struct {
		name, raw, path string
		value           float64
	}{
		{"insertion after a post switch", "build.seatpost=setback_0&build.post_insert_mm=400", "build.post_insert_mm", 400},
		{"insertion after a size switch", "size=XL&build.post_insert_mm=400", "build.post_insert_mm", 400},
		{"insertion after a frame switch", "frame=surly-krampus&build.fork=fox34_120-534x44&build.post_insert_mm=400", "build.post_insert_mm", 400},
		{"rail offset after a fork switch", "build.fork=sid_d1_110&build.rail_offset_mm=60", "build.rail_offset_mm", 60},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := mustParseBike(t, tc.raw)
			if got := document.Flatten(b.Query).Get(tc.path); got != query.FormatFloat(tc.value) {
				t.Errorf("%s = %q, want %v as entered", tc.path, got, tc.value)
			}
			_, err := b.Evaluate(1)
			errs, ok := errors.AsType[document.Errors](err)
			if !ok || len(errs) != 1 || errs[0].Path != tc.path || errs[0].Raw != query.FormatFloat(tc.value) {
				t.Fatalf("Evaluate error = %v, want one rejection of %s", err, tc.path)
			}
			if _, ok := errors.AsType[*bounds.InputError](err); !ok {
				t.Errorf("error %v does not wrap the bounds rejection", err)
			}
		})
	}
}

// bikeRejections resolves the starting bike query with raw's dotted keys
// replacing its values and, when it resolves, evaluates it, returning the
// rejections of whichever step fails.
func bikeRejections(t *testing.T, raw string) document.Errors {
	t.Helper()
	b, err := querytest.ResolveBike(mustParseQuery(t, raw))
	if err == nil {
		_, err = b.Evaluate(1)
	}
	errs, ok := errors.AsType[document.Errors](err)
	if !ok {
		t.Fatalf("bike query %q error = %v, want document.Errors", raw, err)
	}
	return errs
}

// TestBikeRejectionsNameTheirPath checks that each rejected field is named
// by its dotted path, whether resolving the query rejects it or building the
// bike does.
func TestBikeRejectionsNameTheirPath(t *testing.T) {
	for _, tc := range []struct {
		name, raw, path, want string
	}{
		{"missing frame", "frame=", "frame", "required"},
		{"missing size", "size=", "size", "required"},
		{"missing fork", "build.fork=", "build.fork", "required"},
		{"missing seatpost", "build.seatpost=", "build.seatpost", "required"},
		{"missing stem", "build.stem=", "build.stem", "required"},
		{"missing spacers", "build.spacers_mm=", "build.spacers_mm", "required"},
		{"missing grip oval setting", "settings.grip_oval.semi_minor_mm=", "settings.grip_oval.semi_minor_mm", "required"},
		{"missing fork options setting", "settings.fork_options=", "settings.fork_options", "required"},
		{"unknown key", "build.bar=persuader", "build.bar", "unknown key"},
		{"removed key", "fork_a2c=495", "fork_a2c", "unknown key"},
		{"type mismatch", "build.spacers_mm=x", "build.spacers_mm", "want a finite number"},
		{"optional type mismatch", "build.post_insert_mm=abc", "build.post_insert_mm", "want a finite number"},
		{"repeated key", "build.spacers_mm=10&build.spacers_mm=20", "build.spacers_mm", "takes one value"},
		{"unknown frame", "frame=nope", "frame", "unknown frame"},
		{"size the new frame lacks", "frame=esker-hayduke&size=L&build.fork=pike_120", "size", `has no size "L"`},
		{"fork the new frame lacks", "frame=surly-ecr&build.fork=lithic_carbon_mountain-495x44", "build.fork", "has no fork"},
		{"fork model with variants", "build.fork=fox34_120", "build.fork", "multiple variants"},
		{"unknown seatpost", "build.seatpost=nope", "build.seatpost", "unknown seatpost"},
		{"unknown stem", "build.stem=not-in-catalog", "build.stem", "unknown stem"},
		{"basis fork with a cup", "build.fork=basis&build.lower_cup_mm=10", "build.lower_cup_mm", "chart basis fork"},
		{"basis fork with an A2C", "build.fork=basis&build.fork_a2c_mm=495", "build.fork_a2c_mm", "chart basis fork"},
		{"half a target", "target.brp.y_mm=", "target.brp.y_mm", "required"},
		{"BRP target at BB height", "target.brp.y_mm=0", "target.brp.y_mm", "must be above BB"},
		{"BRP target below BB", "target.brp.y_mm=-5", "target.brp.y_mm", "must be above BB"},
		{"grip target without hands", "target.hands=", "target.hands", "a grip target needs target.hands"},
		{"hands without a grip target", "target.grip.x_mm=&target.grip.y_mm=", "target.hands", "needs a grip target"},
		{"coupled hands without a BRP target", "target.brp.x_mm=&target.brp.y_mm=", "target.brp", "coupled hands need a BRP target"},
		{"unknown hands", "target.hands=sticky", "target.hands", `want "coupled" or "fixed"`},
		{"unknown fork options", "settings.fork_options=some", "settings.fork_options", "want"},
		{"sag for a rigid fork", "settings.sag_pct.lithic_carbon_mountain-495x44=20", "settings.sag_pct.lithic_carbon_mountain-495x44", "rigid"},
		{"sag for an unknown fork", "settings.sag_pct.nope=20", "settings.sag_pct.nope", "no catalog suspension fork"},
		{"sag out of range", "settings.sag_pct.sid_d1_110=120", "settings.sag_pct.sid_d1_110", "[0, 100]"},
		{"missing sag", "build.fork=sid_d1_110&settings.sag_pct.sid_d1_110=", "settings.sag_pct.sid_d1_110", "needs a seated sag"},
		{"map key with a dot", "settings.sag_pct.sid.d1=20", "settings.sag_pct.sid", "takes one value"},

		// Rejected by the parts when the bike is built
		{"lower cup with no stack", "build.lower_cup_mm=0", "build.lower_cup_mm", "must have positive stack"},
		{"fork with no A2C", "build.fork_a2c_mm=0", "build.fork_a2c_mm", "must be finite and positive"},
		{"fork A2C shorter than its travel", "build.fork=fox34_120-534x44&build.fork_a2c_mm=50&settings.sag_pct.fox34_120-534x44=50", "build.fork_a2c_mm", "full-compression A2C"},
		{"negative spacers", "build.spacers_mm=-1", "build.spacers_mm", "stem spacers must be within"},
		{"insertion below the post's range", "build.post_insert_mm=99.5", "build.post_insert_mm", "seatpost insertion must be within"},
		{"insertion above the post's range", "build.post_insert_mm=290.5", "build.post_insert_mm", "seatpost insertion must be within"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			errs := bikeRejections(t, tc.raw)
			for _, fieldErr := range errs {
				if fieldErr.Path == tc.path {
					if !strings.Contains(fieldErr.Error(), tc.want) {
						t.Errorf("%s error = %q, want it to contain %q", tc.path, fieldErr, tc.want)
					}
					return
				}
			}
			t.Errorf("errors = %v, want one for %s", errs, tc.path)
		})
	}
}

// TestUnusedSagIsNotAnError leaves the sag of forks the query does not
// evaluate, as a fork switch on the form does: querytest.BikeValues carries
// every suspension fork's sag.
func TestUnusedSagIsNotAnError(t *testing.T) {
	for _, raw := range []string{"build.fork=sid_d1_110", "build.fork=lithic_carbon_mountain-495x44"} {
		b := mustParseBike(t, raw)
		if len(querytest.BikeValues(nil)) == len(document.Flatten(query.StartBike())) {
			t.Fatal("BikeValues carries no unused sag")
		}
		for id := range b.ForkSagPct {
			if id != b.ForkID {
				t.Errorf("%q: evaluates the sag of %s, want only the selected fork's", raw, id)
			}
		}
	}
}

func mustUnflatten(t *testing.T, values url.Values) map[string]any {
	t.Helper()
	tree, err := document.Unflatten(values)
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func TestBikeEvaluate(t *testing.T) {
	eval := func(raw string) query.BikeResult {
		t.Helper()
		r, err := mustParseBike(t, raw).Evaluate(query.RankedBuildLimit)
		if err != nil {
			t.Fatalf("Evaluate(%q): %v", raw, err)
		}
		return r
	}

	// Golden scenario: the Fenrir L on its rigid Lithic fork with the stock
	// Redshift post at 175 mm insertion, centered 5° rail, and explicit
	// targets. Only a physics or catalog data change moves these.
	golden := eval("frame=otso-fenrir-stainless&size=L&build.fork=lithic_carbon_mountain-495x44&build.fork_a2c_mm=495" +
		"&build.seatpost=redshift_shockstop_pro&build.post_insert_mm=175&build.rail_offset_mm=0&settings.saddle_top_pitch_deg=0" +
		"&target.brp.x_mm=-216.3&target.brp.y_mm=722.4&target.grip.x_mm=453.8&target.grip.y_mm=743")
	fs := golden.Placement.Frameset
	assertNear(t, "reach", fs.LeveledReachMm(), 421.587331, 1e-5)
	assertNear(t, "stack", fs.LeveledStackMm(), 646.229156, 1e-5)
	assertNear(t, "ett", fs.EttMm(), 601.658169, 1e-5)
	assertNear(t, "wheelbase", fs.WheelbaseMm(), 1145.619462, 1e-5)
	brp := golden.Placement.Saddle.BRP.Origin()
	assertNear(t, "brp x", brp.X(), -172.710692058, 1e-5)
	assertNear(t, "brp y", brp.Y(), 671.949236846, 1e-5)

	r := eval("")
	if r.SaddleFit == nil {
		t.Fatal("SaddleFit nil")
	}
	if r.SaddleFit.Status() != fit.StatusRearLimit {
		t.Errorf("starting SaddleFit status = %v, want %v", r.SaddleFit.Status(), fit.StatusRearLimit)
	}
	fitPlacement := r.SaddleFit.Placement()
	fset := fitPlacement.Settings
	railBound := fitPlacement.Bounds.SaddleRailOffset
	insBound := fitPlacement.Bounds.SeatpostInsertion
	if fset.PostInsertMm < insBound.Min || fset.PostInsertMm > insBound.Max {
		t.Errorf("fit insertion = %v, outside [%v, %v]", fset.PostInsertMm, insBound.Min, insBound.Max)
	}
	if fset.RailOffsetMm != railBound.Min || fset.SpacersMm != r.Placement.Settings.SpacersMm || fset.StemLengthMm != r.Placement.Settings.StemLengthMm {
		t.Errorf("fit settings = rail %v spacers %v stem %v", fset.RailOffsetMm, fset.SpacersMm, fset.StemLengthMm)
	}
	if r.Builds == nil || r.Builds.Evaluated == 0 || len(r.Builds.Builds) != 5 {
		t.Fatalf("builds = %+v", r.Builds)
	}
	top := r.Builds.Builds[0]
	if top.Status() != fit.StatusRearLimit {
		t.Errorf("starting Fenrir L top build status = %v, want %v", top.Status(), fit.StatusRearLimit)
	}
	// The saddle keeps the target's BRP height, the angle miss is the chart
	// angle difference, the HandGrip target moves with the fitted saddle's BRP
	// miss, and the oval is 20 mm along a 60° heading and 10 mm across it.
	saddle, hands := top.Placement().Saddle.BRP.Origin(), top.Placement().Handlebar.HandGrip.Origin()
	target := mustParseBike(t, "").FitTarget()
	targetPolar, saddlePolar := bounds.NewBRPPolar(*target.BRP), bounds.NewBRPPolar(saddle)
	assertNear(t, "brp height", saddlePolar.HeightMm, targetPolar.HeightMm, 1e-6)
	angleMiss, hasAngleMiss := top.BRPAngleMiss()
	if !hasAngleMiss {
		t.Fatal("expected a BRP angle miss on the starting build")
	}
	assertNear(t, "brp angle miss", float64(angleMiss), float64(targetPolar.ChartAngle()-saddlePolar.ChartAngle()), 1e-9)
	dx := hands.X() - (target.HandGrip.X() + saddle.X() - target.BRP.X())
	dy := hands.Y() - (target.HandGrip.Y() + saddle.Y() - target.BRP.Y())
	sin, cos := math.Sincos(60 * math.Pi / 180)
	assertNear(t, "gripR", top.GripR(), math.Hypot((dx*cos+dy*sin)/20, (dy*cos-dx*sin)/10), 1e-9)
	if fit.CompareBuilds(top.Build, r.Builds.Builds[1].Build) > 0 {
		t.Errorf("builds out of rank order: %+v before %+v", top.Build, r.Builds.Builds[1].Build)
	}
	selectedTop := top

	r = eval("build.spacers_mm=13&build.stem=generic-70--10")
	if r.SaddleFit == nil || r.Builds == nil {
		t.Fatalf("other cockpit: saddle_fit %v builds %v", r.SaddleFit, r.Builds)
	}
	if got := r.SaddleFit.Placement().Settings; got.SpacersMm != 13 || got.StemLengthMm != 70 || got.StemAngleDeg != -10 {
		t.Errorf("saddle fit altered submitted front cockpit: spacers=%v stem=%v angle=%v", got.SpacersMm, got.StemLengthMm, got.StemAngleDeg)
	}

	r = eval("target.brp.x_mm=&target.brp.y_mm=&target.hands=fixed")
	if r.SaddleFit != nil || r.Builds == nil || len(r.Builds.Builds) == 0 {
		t.Fatalf("no BRP target = %+v", r)
	}
	if _, hasBrp := r.Builds.Builds[0].BRPTarget(); hasBrp {
		t.Errorf("build with no BRP target unexpectedly carries one")
	}

	r = eval("target.grip.x_mm=&target.grip.y_mm=&target.hands=")
	if r.Builds != nil || r.SaddleFit == nil {
		t.Errorf("no grip target = %+v", r)
	}

	r = eval("target.brp.x_mm=&target.brp.y_mm=&target.grip.x_mm=&target.grip.y_mm=&target.hands=")
	if r.SaddleFit != nil || r.Builds != nil {
		t.Errorf("no targets = %+v", r)
	}

	// Krampus XL with Fox 34 120 reaches the idmatch jig targets exactly.
	r = eval("frame=surly-krampus&size=XL&build.fork=fox34_120-534x44&settings.sag_pct.fox34_120-534x44=20&build.seatpost=redshift_shockstop_pro&" + idmatchTargets)
	if r.Builds == nil || len(r.Builds.Builds) == 0 {
		t.Fatal("krampus builds empty")
	}
	if r.Builds.Builds[0].Status() != fit.StatusReached {
		t.Errorf("krampus top status = %v, want %v", r.Builds.Builds[0].Status(), fit.StatusReached)
	}
	if r.Builds.Builds[0].GripR() > fit.MaxNormalizedRadius {
		t.Errorf("krampus top gripR = %v, want <= %v", r.Builds.Builds[0].GripR(), fit.MaxNormalizedRadius)
	}
	if _, hasMiss := r.Builds.Builds[0].BRPAngleMiss(); hasMiss {
		t.Errorf("krampus reached build BRPAngleMiss() ok = true, want false")
	}

	singleFork := eval("").Builds.Evaluated
	r = eval("settings.fork_options=all")
	if allForks := r.Builds.Evaluated; allForks <= singleFork {
		t.Errorf("all forks evaluated = %d, want more than the single fork's %d", allForks, singleFork)
	}
	top = r.Builds.Builds[0]
	if fit.CompareBuilds(top.Build, selectedTop.Build) > 0 {
		t.Errorf("all forks top %+v ranks behind selected fork top %+v", top.Build, selectedTop.Build)
	}
}

func TestBasisFrameset(t *testing.T) {
	fs, err := mustParseBike(t, "").BasisFrameset()
	if err != nil {
		t.Fatalf("BasisFrameset: %v", err)
	}
	assertNear(t, "starting basis pitch", float64(fs.PitchDeg()), -0.116991618, 1e-9)
}

// TestResolveBikeOpenForkChoice opens an unlisted compatible fork directly and
// rejects incompatible or deleted ones.
func TestResolveBikeOpenForkChoice(t *testing.T) {
	b := mustParseBike(t, "frame=surly-krampus&size=L&build.fork=pike_120")
	if b.ForkID != "pike_120" || b.SagPct() != 20 || cupString(b.LowerCup()) != "EC44 12" {
		t.Errorf("krampus pike_120 = %s sag %v cup %s, want pike_120 20%% EC44 12", b.ForkID, b.SagPct(), cupString(b.LowerCup()))
	}
	b = mustParseBike(t, "frame=binary-havok&size=L&build.fork=enve_mountain_boost-490x44")
	if b.ForkID != "enve_mountain_boost-490x44" || b.SagPct() != 0 || cupString(b.LowerCup()) != "EC44 12" {
		t.Errorf("havok enve = %s sag %v cup %s, want enve_mountain_boost-490x44 0%% EC44 12", b.ForkID, b.SagPct(), cupString(b.LowerCup()))
	}
	for _, raw := range []string{
		"frame=surly-ecr&size=L&build.fork=firestarter_deluxe_483", // tapered steerer on a 34 mm bore
		"frame=binary-havok&size=L&build.fork=rigid_485-485x45",    // deleted placeholder
		"frame=surly-krampus&size=L&build.fork=fox34_130",          // 130 mm travel is not unlocked
		"frame=sklar-pbj&size=L&build.fork=fox34_120",              // beyond the PBJ's 110 mm ruled cap
		"build.fork=sid_d1_110_fenrir",                             // D1 IDs name their sag
		"build.fork=sid_120",                                       // the only 120 mm SID is sid_d1_120
		"build.fork=sid_100-506x44",                                // the only 100 mm SIDs are the D1 entries
	} {
		if errs := bikeErrors(t, raw); !errs.Paths()["build.fork"] {
			t.Errorf("%q: errors = %v, want one for build.fork", raw, errs)
		}
	}
}

func TestBikeReportsOnlySelectedGeometryAssumptions(t *testing.T) {
	for _, test := range []struct {
		name, raw             string
		typical, level, basis bool
	}{
		{name: "unset adjustments", typical: true, level: true},
		{name: "entered same numbers", raw: "&build.lower_cup_mm=12", level: true},
		{name: "chart basis", raw: "&build.fork=basis", level: true, basis: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			bike := mustParseBike(t, "target.brp.x_mm=&target.brp.y_mm=&target.grip.x_mm=&target.grip.y_mm=&target.hands="+test.raw)
			roundTrip, err := query.ResolveBike(mustUnflatten(t, document.Flatten(bike.Query)))
			if err != nil {
				t.Fatal(err)
			}
			readout, err := roundTrip.Evaluate(1)
			if err != nil {
				t.Fatal(err)
			}
			var typical, level, basis bool
			for _, input := range readout.AssumedInputs {
				typical = typical || input.PartID == "EC44" && input.Field == "stack_mm"
				level = level || input.PartID == "sqlab_610" && input.Field == "level_rail_pitch_deg"
				basis = basis || input.Field == "basis_lower_cup.stack_mm"
			}
			if typical != test.typical || level != test.level || basis != test.basis {
				t.Errorf("typical lower cup, level saddle, chart basis = %t, %t, %t, want %t, %t, %t",
					typical, level, basis, test.typical, test.level, test.basis)
			}
		})
	}
}

// TestSubmittedPlacementOmitsUnusedSeatpost checks that a build's readouts
// cite only the seatpost it places, not the one the workshop survey used.
func TestSubmittedPlacementOmitsUnusedSeatpost(t *testing.T) {
	const surveyedPost = "redshift_shockstop_pro_drop_best"
	for _, raw := range []string{"", "&target.brp.x_mm=&target.brp.y_mm="} {
		result, err := mustParseBike(t, "build.seatpost=setback_0&target.grip.x_mm=&target.grip.y_mm=&target.hands="+raw).Evaluate(1)
		if err != nil {
			t.Fatal(err)
		}
		inputs := result.AssumedInputs
		if result.SaddleFit != nil {
			inputs = append(inputs, result.SaddleFit.AssumedInputs()...)
		}
		for _, input := range inputs {
			if input.PartID == surveyedPost {
				t.Errorf("%q: readout cites the survey's unused seatpost: %+v", raw, input)
			}
		}
	}
}

// A sag the bike and compare queries both reject is rejected at the same path
// with the same error. An unknown fork ID is the exception in wording only:
// compare says the query does not evaluate it, bike says the catalog has no
// such suspension fork.
func TestBikeAndCompareRejectSagsAlike(t *testing.T) {
	const (
		suspension = "fox34_120-534x44"
		rigid      = "lithic_carbon_mountain-495x44"
	)
	cases := []struct {
		name        string
		forkID      string
		pct         string
		wantBike    string
		wantCompare string
	}{
		{"below range", suspension, "-1", "[0, 100]", "[0, 100]"},
		{"above range", suspension, "101", "[0, 100]", "[0, 100]"},
		{"rigid fork", rigid, "20", "names rigid fork", "names rigid fork"},
		{"unknown fork", "nope", "20", "names no catalog suspension fork", "does not evaluate"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := "settings.sag_pct." + tc.forkID
			_, bikeErr := querytest.ResolveBike(url.Values{"build.fork": {suspension}, path: {tc.pct}})
			assertFieldError(t, bikeErr, path, tc.wantBike)
			_, compareErr := resolveCompareQuery(t, path+"="+tc.pct)
			assertFieldError(t, compareErr, path, tc.wantCompare)
		})
	}
}

// A sag for a suspension fork the bike query does not evaluate is unused,
// while compare rejects a sag for a fork outside its evaluated set.
func TestBikeUsesAndCompareRejectsAnUnevaluatedForkSag(t *testing.T) {
	const evaluated, other = "fox34_120-534x44", "sid_d1_100"
	path := "settings.sag_pct." + other
	b, err := querytest.ResolveBike(url.Values{"build.fork": {evaluated}, path: {"20"}})
	if err != nil {
		t.Fatalf("bike with a sag for unevaluated fork %s: %v, want it unused", other, err)
	}
	if _, used := b.ForkSagPct[other]; used {
		t.Errorf("bike used the sag for unevaluated fork %s", other)
	}
	if _, used := b.ForkSagPct[evaluated]; !used {
		t.Errorf("bike has no sag for evaluated fork %s", evaluated)
	}
	// Compare evaluates every suspension fork, so a fork outside its evaluated
	// set is one the catalog lacks.
	_, err = resolveCompareQuery(t, "settings.sag_pct.nope=20")
	assertFieldError(t, err, "settings.sag_pct.nope", "does not evaluate")
}
