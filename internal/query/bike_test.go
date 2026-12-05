package query_test

import (
	"errors"
	"math"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/scoring"
)

func mustParseBike(t *testing.T, raw string) query.Bike {
	t.Helper()
	b, err := query.ParseBike(mustParseQuery(t, raw))
	if err != nil {
		t.Fatalf("ParseBike(%q): %v", raw, err)
	}
	return b
}

func cupString(c parts.LowerCupSetup) string {
	return string(c.Standard) + " " + query.FormatFloat(c.StackMm)
}

func frameChainstay(t *testing.T, b query.Bike) float64 {
	t.Helper()
	fr, err := b.FramePart()
	if err != nil {
		t.Fatalf("FramePart: %v", err)
	}
	return fr.Dimensions().ChainstayMm
}

// stockRedshiftLimits returns the stock Redshift post's own insertion limits.
// They lie inside the frames' limits used here, so their midpoint is the
// default insertion.
func stockRedshiftLimits(t *testing.T) bounds.BoundedRange {
	t.Helper()
	post, ok := catalog.SeatpostByID("redshift_shockstop_pro")
	if !ok {
		t.Fatal("catalog has no redshift_shockstop_pro")
	}
	return post.Part.InsertionLimits()
}

func TestParseBikeDefaults(t *testing.T) {
	for name, q := range map[string]url.Values{"nil": nil, "empty": {}} {
		b, err := query.ParseBike(q)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		p := b.Params
		if b.Frame.ID != "otso-fenrir-stainless" || b.Size.Name != "L" || b.ForkID != "lithic_carbon_mountain-495x44" ||
			b.Bar.ID != "persuader" || b.Post.ID != "redshift_shockstop_pro" || b.View != query.ViewBike {
			t.Errorf("%s: unexpected IDs %q %q %q %q %q view %q", name, b.Frame.ID, b.Size.Name, b.ForkID, b.Bar.ID, b.Post.ID, b.View)
		}
		if b.LowerCup().Standard != parts.LowerCupEC44 || p.LowerCupMm != 12 ||
			p.ForkA2cMm != 495 || p.SagPct != 0 {
			t.Errorf("%s: cup/fork = %+v / a2c %v sag %v", name, b.LowerCup(), p.ForkA2cMm, p.SagPct)
		}
		if p.PostInsertMm != stockRedshiftLimits(t).Midpoint() || p.SpacersMm != 20 || p.StemLengthMm != 60 || p.StemAngleDeg != -6 {
			t.Errorf("%s: post/stem = %v / spacers %v len %v ang %v", name, p.PostInsertMm, p.SpacersMm, p.StemLengthMm, p.StemAngleDeg)
		}
		if b.BrpTarget == nil || *b.BrpTarget != dynPt(-216.3, 722.4) ||
			b.GripTarget == nil || *b.GripTarget != dynPt(453.8, 743.0) {
			t.Errorf("%s: targets = %v / %v", name, b.BrpTarget, b.GripTarget)
		}
		if b.AllForkOptions {
			t.Errorf("%s: options should default to selected", name)
		}
	}
	if !reflect.DeepEqual(query.DefaultBike(), mustParseBike(t, "")) {
		t.Error("DefaultBike differs from ParseBike(nil)")
	}
}

func TestParseBikeAllFramesAndSlidingDropouts(t *testing.T) {
	b := mustParseBike(t, "frame=surly-krampus&size=XL&fork=fox34_120-534x44&sag=20")
	if b.Frame.ID != "surly-krampus" || b.Size.Name != "XL" || b.ForkID != "fox34_120-534x44" ||
		b.Params.SagPct != 20 || cupString(b.LowerCup()) != "EC44 12" || b.Params.PostInsertMm != stockRedshiftLimits(t).Midpoint() {
		t.Errorf("krampus = %s %s %s sag %v cup %s ins %v", b.Frame.ID, b.Size.Name, b.ForkID, b.Params.SagPct, cupString(b.LowerCup()), b.Params.PostInsertMm)
	}

	b = mustParseBike(t, "frame=binary-havok&size=L")
	if b.ForkID != "sid_d1_100_sag15" || b.Params.SagPct != 15 || frameChainstay(t, b) != 460 || cupString(b.LowerCup()) != "EC44 12" || b.Params.PostInsertMm != stockRedshiftLimits(t).Midpoint() {
		t.Errorf("havok default = %s chainstay %v cup %s ins %v", b.ForkID, frameChainstay(t, b), cupString(b.LowerCup()), b.Params.PostInsertMm)
	}

	b = mustParseBike(t, "frame=binary-havok&size=L&fork=basis&cup=99&fork_a2c=999&sag=50")
	if frameChainstay(t, b) != 445 || cupString(b.LowerCup()) != "EC44 10" || b.Params.ForkA2cMm != 485 ||
		b.Params.SagPct != 0 || !b.IsBasisFork() {
		t.Errorf("havok basis = chainstay %v cup %s a2c %v sag %v basis %v", frameChainstay(t, b), cupString(b.LowerCup()), b.Params.ForkA2cMm, b.Params.SagPct, b.IsBasisFork())
	}

	b = mustParseBike(t, "frame=salsa-fargo&size=XS&post=setback_0")
	insBounds, _, err := b.RearBounds()
	if err != nil {
		t.Fatal(err)
	}
	assertNear(t, "fargo min", insBounds.Min(), 100, 1e-9)
	assertNear(t, "fargo max", insBounds.Max(), 335.6, 1e-9)
	assertNear(t, "fargo insertion", b.Params.PostInsertMm, 217.8, 1e-9)

	for _, f := range catalog.Frames() {
		for _, sz := range f.Sizes {
			if _, err := query.ParseBike(url.Values{"frame": {f.ID}, "size": {sz.Name}}); err != nil {
				t.Errorf("frame %s size %s: %v", f.ID, sz.Name, err)
			}
		}
	}
}

func TestParseBikeManualSwitches(t *testing.T) {
	// Esker Hayduke carries lithic_carbon_mountain, so switching from Fenrir's
	// default preserves lithic_carbon_mountain-495x44, while switching from
	// sid_d1_100_sag15 falls back to pike_120.
	b := mustParseBike(t, "prev_frame=otso-fenrir-stainless&frame=esker-hayduke&size=L&fork=lithic_carbon_mountain-495x44&fork_a2c=495&cup=12&sag=0&stem_length=80")
	if b.Size.Name != "S3" || b.ForkID != "lithic_carbon_mountain-495x44" || b.Params.ForkA2cMm != 495 ||
		cupString(b.LowerCup()) != "EC44 12" || b.Params.SagPct != 0 || b.Params.StemLengthMm != 80 {
		t.Errorf("esker switch (lithic) = %s %s a2c %v cup %s sag %v stem %v", b.Size.Name, b.ForkID, b.Params.ForkA2cMm, cupString(b.LowerCup()), b.Params.SagPct, b.Params.StemLengthMm)
	}
	b = mustParseBike(t, "prev_frame=otso-fenrir-stainless&frame=esker-hayduke&size=L&fork=sid_d1_100_sag15&fork_a2c=506&cup=12&sag=20&stem_length=80")
	if b.Size.Name != "S3" || b.ForkID != "pike_120" || b.Params.ForkA2cMm != 531 ||
		cupString(b.LowerCup()) != "EC44 12" || b.Params.SagPct != 20 || b.Params.StemLengthMm != 80 {
		t.Errorf("esker switch (sid->pike) = %s %s a2c %v cup %s sag %v stem %v", b.Size.Name, b.ForkID, b.Params.ForkA2cMm, cupString(b.LowerCup()), b.Params.SagPct, b.Params.StemLengthMm)
	}

	// Krampus lists fox34_120, which unlocks the 495 rigid class up to 493 mm,
	// so the 490 mm ENVE position stays.
	b = mustParseBike(t, "prev_frame=otso-fenrir-stainless&frame=surly-krampus&size=L&fork=enve_mountain_boost-490x44&fork_a2c=490&cup=12&sag=0")
	if b.Size.Name != "L" || b.ForkID != "enve_mountain_boost-490x44" || b.Params.ForkA2cMm != 490 ||
		cupString(b.LowerCup()) != "EC44 12" || b.Params.SagPct != 0 {
		t.Errorf("krampus switch = %s %s a2c %v cup %s sag %v", b.Size.Name, b.ForkID, b.Params.ForkA2cMm, cupString(b.LowerCup()), b.Params.SagPct)
	}

	// The Lithic's 495 mm position shares that class and steerer but is longer
	// than 493 mm, so the switch falls back to the Krampus's own fork.
	b = mustParseBike(t, "prev_frame=otso-fenrir-stainless&frame=surly-krampus&size=L&fork=lithic_carbon_mountain-495x44&fork_a2c=495&cup=12&sag=0")
	if b.ForkID != "surly_krampus_483" || b.Params.ForkA2cMm != 483 {
		t.Errorf("krampus switch (lithic) = %s a2c %v, want surly_krampus_483 at 483", b.ForkID, b.Params.ForkA2cMm)
	}

	// The tapered lithic fork does not fit the Surly ECR's 34 mm bore, so a
	// frame switch falls back to the ECR's default fork.
	b = mustParseBike(t, "prev_frame=otso-fenrir-stainless&frame=surly-ecr&size=L&fork=lithic_carbon_mountain-495x44&fork_a2c=495&cup=12&sag=0")
	if b.ForkID != "surly_ecr_468" || cupString(b.LowerCup()) != "EC34 12" {
		t.Errorf("ecr switch = %s cup %s, want surly_ecr_468 EC34 12", b.ForkID, cupString(b.LowerCup()))
	}

	b = mustParseBike(t, "prev_frame=otso-fenrir-stainless&frame=salsa-cutthroat&size=L&fork=sid_d1_100_sag15&fork_a2c=504.5&cup=12&sag=25")
	if b.Size.Name != "56cm" || b.ForkID != "sid_d1_100_sag15" || cupString(b.LowerCup()) != "IS52 1" ||
		b.Params.ForkA2cMm != 504.5 || b.ForkOption.Variant.RakeMm != 44 || b.Params.SagPct != 15 {
		t.Errorf("cutthroat switch = %s %s cup %s a2c %v rake %v sag %v", b.Size.Name, b.ForkID, cupString(b.LowerCup()), b.Params.ForkA2cMm, b.ForkOption.Variant.RakeMm, b.Params.SagPct)
	}

	b = mustParseBike(t, "prev_frame=otso-fenrir-stainless&frame=binary-havok&fork=basis&fork_a2c=495&cup=0&sag=0")
	if b.ForkID != query.BasisForkID || b.Params.ForkA2cMm != 485 || cupString(b.LowerCup()) != "EC44 10" || frameChainstay(t, b) != 445 {
		t.Errorf("havok basis switch = %s a2c %v cup %s chainstay %v", b.ForkID, b.Params.ForkA2cMm, cupString(b.LowerCup()), frameChainstay(t, b))
	}

	b = mustParseBike(t, "prev_post=setback_0&post=redshift_shockstop_pro&post_insert=275")
	if want := stockRedshiftLimits(t).Max(); b.Params.PostInsertMm != want {
		t.Errorf("post switch insertion = %v, want %v", b.Params.PostInsertMm, want)
	}
	b = mustParseBike(t, "post=redshift_shockstop_pro&post_insert=275")
	if b.Params.PostInsertMm != 275 {
		t.Errorf("direct insertion = %v, want 275", b.Params.PostInsertMm)
	}
	b = mustParseBike(t, "frame=otso-fenrir-stainless&prev_size=XL&size=L&post=setback_0&post_insert=350")
	if b.Params.PostInsertMm != 290 {
		t.Errorf("size switch insertion = %v, want 290", b.Params.PostInsertMm)
	}

	b = mustParseBike(t, "prev_fork=basis&fork=fox34_120-534x44&fork_a2c=495&cup=0&sag=0")
	if b.Params.ForkA2cMm != 534 || cupString(b.LowerCup()) != "EC44 12" || b.Params.SagPct != 20 {
		t.Errorf("basis->fox = a2c %v cup %s sag %v", b.Params.ForkA2cMm, cupString(b.LowerCup()), b.Params.SagPct)
	}
	// Leaving the basis restores the physical cup even when the cup standard is
	// shared (binary-havok: basis EC44 10 mm, physical EC44 12 mm).
	b = mustParseBike(t, "frame=binary-havok&size=L&prev_fork=basis&fork=enve_mountain_boost-490x44&fork_a2c=490&cup=10&sag=0")
	if cupString(b.LowerCup()) != "EC44 12" {
		t.Errorf("basis->physical cup = %s, want EC44 12", cupString(b.LowerCup()))
	}
	b = mustParseBike(t, "prev_fork=lithic_carbon_mountain-495x44&fork=fox34_120-534x44&fork_a2c=495&cup=14&sag=0")
	if b.Params.ForkA2cMm != 534 || cupString(b.LowerCup()) != "EC44 14" || b.Params.SagPct != 20 {
		t.Errorf("fork switch = a2c %v cup %s sag %v", b.Params.ForkA2cMm, cupString(b.LowerCup()), b.Params.SagPct)
	}
}

func TestParseBikeTargetsAndURLRoundTrip(t *testing.T) {
	for _, raw := range []string{
		"",
		"brp=off",
		"grip=off",
		"brp=off&grip=off",
		"brp_x=&brp_y=",
		"brp=off&brp_x=-200&brp_y=710",
		"fork_options=all",
		"fork=basis",
		"post_insert=144.10725197204226&cup=12.5000000001",
		"view=seat&stem_angle=-0&rail_pitch=-0",
	} {
		b := mustParseBike(t, raw)
		u := b.URL()
		if strings.Contains(u, "prev_") {
			t.Errorf("%q: URL %q contains prev_*", raw, u)
		}
		if b.BrpTarget == nil && !strings.Contains(u, "brp=off") {
			t.Errorf("%q: cleared BRP missing brp=off in %q", raw, u)
		}
		if b.GripTarget == nil && !strings.Contains(u, "grip=off") {
			t.Errorf("%q: cleared grip missing grip=off in %q", raw, u)
		}
		if strings.Contains(u, "-0&") || strings.HasSuffix(u, "=-0") {
			t.Errorf("%q: URL %q has negative zero", raw, u)
		}
		parsed, err := url.Parse(u)
		if err != nil {
			t.Fatal(err)
		}
		round, err := query.ParseBike(parsed.Query())
		if err != nil {
			t.Fatalf("%q: round trip %q: %v", raw, u, err)
		}
		if !reflect.DeepEqual(b, round) {
			t.Errorf("%q: round trip mismatch\n got %+v\nwant %+v", raw, round, b)
		}
	}
	if query.FormatFloat(math.Copysign(0, -1)) != "0" {
		t.Error("FormatFloat(-0) != \"0\"")
	}
}

func TestParseBikeValidationErrors(t *testing.T) {
	for raw, field := range map[string]string{
		"fram=surly-krampus": "fram", "bar_option=all": "bar_option", "stock_bars=all": "stock_bars",
		"stock_forks=all": "stock_forks", "post_ext=200": "post_ext", "post_setback=15": "post_setback", "z=1&a=2": "a",
		"frame=otso-fenrir-stainless&frame=surly-krampus": "frame", "stem_length=60&stem_length=70": "stem_length",
		"frame=nope": "frame", "frame=esker-hayduke&size=L": "size", "frame=surly-ecr&fork=sid_d1_100_sag15": "fork",
		"bar=persuader": "bar", "post=nope": "post",
		"fork_a2c=abc": "fork_a2c", "fork_a2c=NaN": "fork_a2c", "cup=inf": "cup", "sag=nope": "sag",
		"spacers=x": "spacers", "stem_length=x": "stem_length", "stem_angle=x": "stem_angle", "bar_roll=0": "bar_roll",
		"post_insert=x": "post_insert", "rail_offset=x": "rail_offset", "rail_pitch=x": "rail_pitch",
		"brp_x=-219": "brp_y", "brp_y=713.1": "brp_x", "brp_x=-219&brp_y=": "brp_y", "brp=on": "brp",
		"grip_x=481": "grip_y", "grip=yes": "grip", "brp_x=NaN&brp_y=713.1": "brp_x",
		"bar_options=all": "bar_options", "fork_options=some": "fork_options", "view=top": "view",
	} {
		_, err := query.ParseBike(mustParseQuery(t, raw))
		var ie *query.InputError
		if !errors.As(err, &ie) {
			t.Errorf("%q: err = %v, want *InputError", raw, err)
			continue
		}
		if ie.Field != field {
			t.Errorf("%q: Field = %q, want %q", raw, ie.Field, field)
		}
	}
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
	golden := eval("frame=otso-fenrir-stainless&size=L&fork=lithic_carbon_mountain-495x44&fork_a2c=495&sag=0" +
		"&post=redshift_shockstop_pro&post_insert=175&rail_offset=0&rail_pitch=5&brp_x=-216.3&brp_y=722.4&grip_x=453.8&grip_y=743")
	fs := golden.Placement.Frameset
	assertNear(t, "reach", fs.LeveledReachMm(), 421.587331, 1e-5)
	assertNear(t, "stack", fs.LeveledStackMm(), 646.229156, 1e-5)
	assertNear(t, "ett", fs.EttMm(), 601.658169, 1e-5)
	assertNear(t, "wheelbase", fs.WheelbaseMm(), 1145.619462, 1e-5)
	brp := golden.Placement.Saddle.BRP.Origin()
	assertNear(t, "brp x", brp.X(), -172.710692058, 1e-5)
	assertNear(t, "brp y", brp.Y(), 671.949236846, 1e-5)
	if golden.SetbackCentered == nil {
		t.Fatal("golden SetbackCentered nil")
	}
	assertNear(t, "centered setback", golden.SetbackCentered.SetbackMm, 40.947514112, 1e-5)
	assertNear(t, "centered insertion", golden.SetbackCentered.Placement.Settings.PostInsertMm, 119.000363098, 1e-5)

	r := eval("")
	if r.Score == nil {
		t.Fatal("default Score nil")
	}
	if r.Score.Tier != scoring.FitsNeither {
		t.Errorf("tier = %v", r.Score.Tier)
	}
	var sum, weight float64
	for _, a := range r.Score.Attributes {
		if a.Active {
			sum += a.Weight * a.Score
			weight += a.Weight
		}
	}
	assertNear(t, "score", r.Score.Total, sum/weight, 1e-9)
	// The HandGrip target moves with the saddle's miss. The oval is 20 mm
	// along a 60° heading and 10 mm across it.
	saddle, hands := r.Placement.Saddle.BRP.Origin(), r.Placement.Handlebar.HandGrip.Origin()
	target := query.DefaultBike().FitTarget()
	dx := hands.X() - (target.HandGrip.X() + saddle.X() - target.BRP.X())
	dy := hands.Y() - (target.HandGrip.Y() + saddle.Y() - target.BRP.Y())
	sin, cos := math.Sincos(60 * math.Pi / 180)
	assertNear(t, "gripR", r.Score.GripR, math.Hypot((dx*cos+dy*sin)/20, (dy*cos-dx*sin)/10), 1e-9)
	assertNear(t, "brp miss x", r.Score.BrpMissXMm, target.BRP.X()-saddle.X(), 1e-9)
	assertNear(t, "brp miss y", r.Score.BrpMissYMm, target.BRP.Y()-saddle.Y(), 1e-9)
	if r.Fitting == nil {
		t.Fatal("Fitting nil")
	}
	fset := r.Fitting.Placement.Settings
	railBound := r.Fitting.Placement.Bounds.SaddleRailOffset
	insBound := r.Fitting.Placement.Bounds.SeatpostInsertion
	if fset.PostInsertMm < insBound.Min || fset.PostInsertMm > insBound.Max {
		t.Errorf("fit insertion = %v, outside [%v, %v]", fset.PostInsertMm, insBound.Min, insBound.Max)
	}
	if fset.StemLengthMm <= 0 {
		t.Errorf("fit stem length = %v, want > 0", fset.StemLengthMm)
	}
	if fset.RailOffsetMm != railBound.Max || fset.SpacersMm != 0 {
		t.Errorf("fit settings = rail %v spacers %v stem %v", fset.RailOffsetMm, fset.SpacersMm, fset.StemLengthMm)
	}
	if r.SetbackCentered == nil || r.SetbackReach == nil {
		t.Fatal("setback fittings nil")
	}
	if r.Builds == nil || r.Builds.Evaluated == 0 || len(r.Builds.Builds) != 5 {
		t.Fatalf("builds = %+v", r.Builds)
	}
	top := r.Builds.Builds[0]
	if scoring.CompareFitRank(top.Score, r.Builds.Builds[1].Score) > 0 {
		t.Errorf("builds out of rank order: %+v before %+v", top.Score, r.Builds.Builds[1].Score)
	}
	selectedTop := top

	r = eval("stem_length=65&stem_angle=-6")
	if r.Score != nil || r.Fitting == nil || r.Builds == nil {
		t.Errorf("off-catalog stem: score %v fitting %v builds %v", r.Score, r.Fitting, r.Builds)
	}

	r = eval("brp=off")
	if r.Score == nil || r.Score.Tier != scoring.FitsNeither || r.Score.HasBrp || r.SetbackCentered != nil || r.SetbackReach != nil {
		t.Fatalf("brp off = %+v", r)
	}
	if r.Score.Total <= 0 || r.Builds.Builds[0].Score.Total <= r.Score.Total {
		t.Errorf("brp off scores: submitted %v, top %v; want top > submitted > 0", r.Score.Total, r.Builds.Builds[0].Score.Total)
	}

	r = eval("grip=off")
	if r.Score != nil || r.Builds != nil || r.Fitting == nil || r.SetbackCentered == nil {
		t.Errorf("grip off = %+v", r)
	}

	r = eval("brp=off&grip=off")
	if r.Score != nil || r.Fitting != nil || r.SetbackCentered != nil || r.SetbackReach != nil || r.Builds != nil {
		t.Errorf("both off = %+v", r)
	}

	// These settings are the winning /compare row for the idmatch jig targets,
	// so the targets are passed explicitly.
	r = eval("frame=surly-krampus&size=XL&fork=fox34_120-534x44&sag=20&post=redshift_shockstop_pro&post_insert=152.2869755730821&rail_offset=-1.096460277336832&rail_pitch=5&stem_length=90&stem_angle=-7&spacers=0&" + idmatchTargets)
	if r.Score == nil || r.Score.Tier != scoring.FitsAll {
		t.Fatalf("krampus score = %+v", r.Score)
	}
	if r.Score.Total <= 0 || r.Score.Total > 100 {
		t.Errorf("krampus total = %v, want in (0, 100]", r.Score.Total)
	}
	if r.Score.GripR > 1 {
		t.Errorf("krampus gripR = %v, want <= 1 for FitsAll", r.Score.GripR)
	}
	assertNear(t, "krampus miss x", r.Score.BrpMissXMm, 0, 1e-6)
	assertNear(t, "krampus miss y", r.Score.BrpMissYMm, 0, 1e-6)
	if r.Builds.Builds[0].Score.Total < r.Score.Total {
		t.Errorf("krampus top %v < submitted %v", r.Builds.Builds[0].Score.Total, r.Score.Total)
	}
	if r.Builds.Builds[0].Score.Tier != scoring.FitsAll {
		t.Errorf("krampus top tier = %v", r.Builds.Builds[0].Score.Tier)
	}

	singleFork := eval("").Builds.Evaluated
	r = eval("fork_options=all")
	if allForks := r.Builds.Evaluated; allForks <= singleFork {
		t.Errorf("all forks evaluated = %d, want more than the single fork's %d", allForks, singleFork)
	}
	top = r.Builds.Builds[0]
	if top.ForkID != "fox36_sl_120" || top.Placement.Settings.SagPct != 20 {
		t.Errorf("all forks top = %s sag %v", top.ForkID, top.Placement.Settings.SagPct)
	}
	if scoring.CompareFitRank(top.Score, selectedTop.Score) > 0 {
		t.Errorf("all forks top %+v ranks behind selected fork top %+v", top.Score, selectedTop.Score)
	}
	if top.Score.Total <= 0 || top.Score.Total > 100 {
		t.Errorf("all forks total = %v, want in (0, 100]", top.Score.Total)
	}

	_, err := mustParseBike(t, "post=redshift_shockstop_pro&post_insert=275").Evaluate(query.RankedBuildLimit)
	var ie *bounds.InputError
	if !errors.As(err, &ie) || ie.Field != bounds.InputSeatpostInsertion {
		t.Errorf("out-of-bounds Evaluate err = %v, want InputError seatpost insertion", err)
	}
}

func TestBasisFrameset(t *testing.T) {
	fs, err := query.DefaultBike().BasisFrameset()
	if err != nil {
		t.Fatalf("BasisFrameset: %v", err)
	}
	assertNear(t, "default basis pitch", float64(fs.PitchDeg()), -0.116991618, 1e-9)
}

// TestParseBikeOpenForkChoice opens an unlisted compatible fork directly and
// rejects incompatible or deleted ones.
func TestParseBikeOpenForkChoice(t *testing.T) {
	b := mustParseBike(t, "frame=surly-krampus&size=L&fork=pike_120")
	if b.ForkID != "pike_120" || b.Params.SagPct != 20 || cupString(b.LowerCup()) != "EC44 12" {
		t.Errorf("krampus pike_120 = %s sag %v cup %s, want pike_120 20%% EC44 12", b.ForkID, b.Params.SagPct, cupString(b.LowerCup()))
	}
	b = mustParseBike(t, "frame=binary-havok&size=L&fork=enve_mountain_boost-490x44")
	if b.ForkID != "enve_mountain_boost-490x44" || b.Params.SagPct != 0 || cupString(b.LowerCup()) != "EC44 12" {
		t.Errorf("havok enve = %s sag %v cup %s, want enve_mountain_boost-490x44 0%% EC44 12", b.ForkID, b.Params.SagPct, cupString(b.LowerCup()))
	}
	for _, raw := range []string{
		"frame=surly-ecr&size=L&fork=firestarter_deluxe_483", // tapered steerer on a 34 mm bore
		"frame=binary-havok&size=L&fork=rigid_485-485x45",    // deleted placeholder
		"frame=surly-krampus&size=L&fork=fox34_130",          // 130 mm travel is not unlocked
		"frame=sklar-pbj&size=L&fork=fox34_120",              // beyond the PBJ's 110 mm ruled cap
		"fork=sid_d1_110",                                    // D1 IDs name their sag
		"fork=sid_d1_110_fenrir",                             // D1 IDs name their sag
		"fork=sid_120",                                       // the only 120 mm SID is sid_d1_120_sag20
		"fork=sid_d1_120_sag15",                              // no 15% sag entry at 120 mm
		"fork=sid_100-506x44",                                // the only 100 mm SIDs are the D1 entries
	} {
		if _, err := query.ParseBike(mustParseQuery(t, raw)); err == nil {
			t.Errorf("ParseBike(%q) succeeded, want an error", raw)
		}
	}
}

// TestParseBikeDefaultSagIsForkOwnSag checks the default sag of a fork entry
// with its own sag is that sag, not its travel class's, on a first load and
// when switching to the fork.
func TestParseBikeDefaultSagIsForkOwnSag(t *testing.T) {
	for _, tc := range []struct {
		fork string
		sag  float64
	}{
		{"sid_d1_100_sag15", 15},
		{"sid_d1_100_sag20", 20},
		{"sid_d1_110_sag15", 15},
		{"sid_d1_110_sag20", 20},
		{"sid_d1_120_sag20", 20},
		{"pike_120", 20}, // no sag of its own: the 120 mm class's
	} {
		b := mustParseBike(t, "fork="+tc.fork)
		assertNear(t, tc.fork+" default sag", b.Params.SagPct, tc.sag, 1e-9)
		b = mustParseBike(t, "prev_fork=lithic_carbon_mountain-495x44&fork="+tc.fork+"&sag=0")
		assertNear(t, tc.fork+" sag after switching to it", b.Params.SagPct, tc.sag, 1e-9)
		found := false
		for _, opt := range mustParseBike(t, "").ForkOptions() {
			if opt.ForkOption.ID() == tc.fork {
				found = true
				assertNear(t, tc.fork+" ranked option sag", opt.SagPct, tc.sag, 1e-9)
			}
		}
		if !found {
			t.Errorf("%s is not among the default frame's fork options", tc.fork)
		}
	}
}
