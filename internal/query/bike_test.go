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
	"github.com/matta/bikegeo/internal/pose"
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

func near(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %.9f, want %.9f (tol %g)", name, got, want, tol)
	}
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

func TestParseBikeDefaults(t *testing.T) {
	for name, q := range map[string]url.Values{"nil": nil, "empty": {}} {
		b, err := query.ParseBike(q)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		p := b.Params
		if b.Frame.ID != "otso-fenrir-stainless" || b.Size.Name != "L" || b.ForkID != "lithic_carbon_mountain-495x44" ||
			b.Bar.ID != "persuader20_800" || b.Post.ID != "redshift_shockstop_pro" || b.View != query.ViewBike {
			t.Errorf("%s: unexpected IDs %q %q %q %q %q view %q", name, b.Frame.ID, b.Size.Name, b.ForkID, b.Bar.ID, b.Post.ID, b.View)
		}
		if b.LowerCup().Standard != parts.LowerCupEC44 || p.LowerCupMm != 12 ||
			p.ForkA2cMm != 495 || p.SagPct != 0 {
			t.Errorf("%s: cup/fork = %+v / a2c %v sag %v", name, b.LowerCup(), p.ForkA2cMm, p.SagPct)
		}
		if p.PostInsertMm != 175.0 || p.SpacersMm != 20 || p.StemLengthMm != 60 || p.StemAngleDeg != -6 {
			t.Errorf("%s: post/stem = %v / spacers %v len %v ang %v", name, p.PostInsertMm, p.SpacersMm, p.StemLengthMm, p.StemAngleDeg)
		}
		if b.BrpTarget == nil || *b.BrpTarget != pose.NewPoint(bounds.DynamicWorld, -219, 713.1) ||
			b.GripTarget == nil || *b.GripTarget != pose.NewPoint(bounds.DynamicWorld, 481, 726) {
			t.Errorf("%s: targets = %v / %v", name, b.BrpTarget, b.GripTarget)
		}
		if b.AllBarOptions || b.AllForkOptions {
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
		b.Params.SagPct != 20 || cupString(b.LowerCup()) != "EC44 12" || b.Params.PostInsertMm != 175.0 {
		t.Errorf("krampus = %s %s %s sag %v cup %s ins %v", b.Frame.ID, b.Size.Name, b.ForkID, b.Params.SagPct, cupString(b.LowerCup()), b.Params.PostInsertMm)
	}

	b = mustParseBike(t, "frame=binary-havok&size=L")
	if b.ForkID != "sid_100-506x44" || b.Params.SagPct != 15 || frameChainstay(t, b) != 460 || cupString(b.LowerCup()) != "EC44 12" || b.Params.PostInsertMm != 175.0 {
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
	near(t, "fargo min", insBounds.Min(), 100, 1e-9)
	near(t, "fargo max", insBounds.Max(), 335.6, 1e-9)
	near(t, "fargo insertion", b.Params.PostInsertMm, 217.8, 1e-9)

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
	// sid_100-506x44 falls back to pike_120.
	b := mustParseBike(t, "prev_frame=otso-fenrir-stainless&frame=esker-hayduke&size=L&fork=lithic_carbon_mountain-495x44&fork_a2c=495&cup=12&sag=0&stem_length=80&bar=sqlab3ox_16_30")
	if b.Size.Name != "S3" || b.ForkID != "lithic_carbon_mountain-495x44" || b.Params.ForkA2cMm != 495 ||
		cupString(b.LowerCup()) != "EC44 12" || b.Params.SagPct != 0 || b.Params.StemLengthMm != 80 || b.Bar.ID != "sqlab3ox_16_30" {
		t.Errorf("esker switch (lithic) = %s %s a2c %v cup %s sag %v stem %v bar %s", b.Size.Name, b.ForkID, b.Params.ForkA2cMm, cupString(b.LowerCup()), b.Params.SagPct, b.Params.StemLengthMm, b.Bar.ID)
	}
	b = mustParseBike(t, "prev_frame=otso-fenrir-stainless&frame=esker-hayduke&size=L&fork=sid_100-506x44&fork_a2c=506&cup=12&sag=20&stem_length=80&bar=sqlab3ox_16_30")
	if b.Size.Name != "S3" || b.ForkID != "pike_120" || b.Params.ForkA2cMm != 531 ||
		cupString(b.LowerCup()) != "EC44 12" || b.Params.SagPct != 20 || b.Params.StemLengthMm != 80 || b.Bar.ID != "sqlab3ox_16_30" {
		t.Errorf("esker switch (sid->pike) = %s %s a2c %v cup %s sag %v stem %v bar %s", b.Size.Name, b.ForkID, b.Params.ForkA2cMm, cupString(b.LowerCup()), b.Params.SagPct, b.Params.StemLengthMm, b.Bar.ID)
	}

	// Krampus lists fox34_120, which unlocks the 495 rigid class, so Fenrir's
	// lithic fork stays.
	b = mustParseBike(t, "prev_frame=otso-fenrir-stainless&frame=surly-krampus&size=L&fork=lithic_carbon_mountain-495x44&fork_a2c=495&cup=12&sag=0")
	if b.Size.Name != "L" || b.ForkID != "lithic_carbon_mountain-495x44" || b.Params.ForkA2cMm != 495 ||
		cupString(b.LowerCup()) != "EC44 12" || b.Params.SagPct != 0 {
		t.Errorf("krampus switch = %s %s a2c %v cup %s sag %v", b.Size.Name, b.ForkID, b.Params.ForkA2cMm, cupString(b.LowerCup()), b.Params.SagPct)
	}

	// The tapered lithic fork does not fit the Surly ECR's 34 mm bore, so a
	// frame switch falls back to the ECR's default fork.
	b = mustParseBike(t, "prev_frame=otso-fenrir-stainless&frame=surly-ecr&size=L&fork=lithic_carbon_mountain-495x44&fork_a2c=495&cup=12&sag=0")
	if b.ForkID != "surly_ecr_468" || cupString(b.LowerCup()) != "EC34 12" {
		t.Errorf("ecr switch = %s cup %s, want surly_ecr_468 EC34 12", b.ForkID, cupString(b.LowerCup()))
	}

	b = mustParseBike(t, "prev_frame=otso-fenrir-stainless&frame=salsa-cutthroat&size=L&fork=sid_100-506x44&fork_a2c=506&cup=12&sag=25")
	if b.Size.Name != "56cm" || b.ForkID != "sid_100-506x44" || cupString(b.LowerCup()) != "IS52 1" ||
		b.Params.ForkA2cMm != 506 || b.ForkOption.Variant.RakeMm != 44 || b.Params.SagPct != 15 {
		t.Errorf("cutthroat switch = %s %s cup %s a2c %v rake %v sag %v", b.Size.Name, b.ForkID, cupString(b.LowerCup()), b.Params.ForkA2cMm, b.ForkOption.Variant.RakeMm, b.Params.SagPct)
	}

	b = mustParseBike(t, "prev_frame=otso-fenrir-stainless&frame=binary-havok&fork=basis&fork_a2c=495&cup=0&sag=0")
	if b.ForkID != query.BasisForkID || b.Params.ForkA2cMm != 485 || cupString(b.LowerCup()) != "EC44 10" || frameChainstay(t, b) != 445 {
		t.Errorf("havok basis switch = %s a2c %v cup %s chainstay %v", b.ForkID, b.Params.ForkA2cMm, cupString(b.LowerCup()), frameChainstay(t, b))
	}

	b = mustParseBike(t, "prev_post=setback_0&post=redshift_shockstop_pro&post_insert=275")
	if b.Params.PostInsertMm != 250 {
		t.Errorf("post switch insertion = %v, want 250", b.Params.PostInsertMm)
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
	b = mustParseBike(t, "frame=binary-havok&size=L&prev_fork=basis&fork=sklar_steel_485&fork_a2c=485&cup=10&sag=0")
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
		"bar_options=all",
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
		"frame=nope": "frame", "frame=esker-hayduke&size=L": "size", "frame=surly-ecr&fork=sid_100": "fork",
		"bar=nope": "bar", "post=nope": "post",
		"fork_a2c=abc": "fork_a2c", "fork_a2c=NaN": "fork_a2c", "cup=inf": "cup", "sag=nope": "sag",
		"spacers=x": "spacers", "stem_length=x": "stem_length", "stem_angle=x": "stem_angle", "bar_roll=x": "bar_roll",
		"post_insert=x": "post_insert", "rail_offset=x": "rail_offset", "rail_pitch=x": "rail_pitch",
		"brp_x=-219": "brp_y", "brp_y=713.1": "brp_x", "brp_x=-219&brp_y=": "brp_y", "brp=on": "brp",
		"grip_x=481": "grip_y", "grip=yes": "grip", "brp_x=NaN&brp_y=713.1": "brp_x",
		"bar_options=some": "bar_options", "fork_options=some": "fork_options", "view=top": "view",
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

	r := eval("")
	fs := r.Placement.Frameset
	near(t, "reach", fs.LeveledReachMm(), 421.587331, 1e-5)
	near(t, "stack", fs.LeveledStackMm(), 646.229156, 1e-5)
	near(t, "ett", fs.EttMm(), 601.658169, 1e-5)
	near(t, "wheelbase", fs.WheelbaseMm(), 1145.619462, 1e-5)
	brp := r.Placement.Saddle.BRP.Origin()
	near(t, "brp x", brp.X(), -172.710692058, 1e-5)
	near(t, "brp y", brp.Y(), 671.949236846, 1e-5)
	if r.Score == nil {
		t.Fatal("default Score nil")
	}
	if r.Score.Tier != scoring.FitsNeither {
		t.Errorf("tier = %v", r.Score.Tier)
	}
	near(t, "score", r.Score.Total, 47.738465133, 1e-5)
	// The submitted saddle sits (+46.3, -41.2) mm from its BRP target, so the
	// HandGrip target moves with it by that displacement.
	near(t, "gripR", r.Score.GripR, 15.203783634, 1e-5)
	near(t, "brp miss x", r.Score.BrpMissXMm, -46.289307942, 1e-5)
	near(t, "brp miss y", r.Score.BrpMissYMm, 41.150763154, 1e-5)
	if r.Fitting == nil {
		t.Fatal("Fitting nil")
	}
	fset := r.Fitting.Placement.Settings
	near(t, "fit insertion", fset.PostInsertMm, 130.924381626, 1e-5)
	if fset.RailOffsetMm != 15 || fset.SpacersMm != 0 || fset.StemLengthMm != 130 {
		t.Errorf("fit settings = rail %v spacers %v stem %v", fset.RailOffsetMm, fset.SpacersMm, fset.StemLengthMm)
	}
	if r.SetbackCentered == nil || r.SetbackReach == nil {
		t.Fatal("setback fittings nil")
	}
	near(t, "centered setback", r.SetbackCentered.SetbackMm, 46.044757123, 1e-5)
	near(t, "centered insertion", r.SetbackCentered.Placement.Settings.PostInsertMm, 127.234324095, 1e-5)
	near(t, "reach setback", r.SetbackReach.SetbackMm, 31.299304327, 1e-5)
	near(t, "reach insertion", r.SetbackReach.Placement.Settings.PostInsertMm, 129.985982114, 1e-5)
	if r.Builds == nil || r.Builds.Evaluated != 749 || len(r.Builds.Builds) != 5 {
		t.Fatalf("builds = %+v", r.Builds)
	}
	top := r.Builds.Builds[0]
	st := top.Placement.Settings
	if top.Score.Tier != scoring.FitsNeither || top.HandlebarID != "persuader20_800" || top.ForkID != "lithic_carbon_mountain-495x44" ||
		st.StemLengthMm != 120 || st.StemAngleDeg != -30 || st.SpacersMm != 0 {
		t.Errorf("top build = %v %s %s stem %+v", top.Score.Tier, top.HandlebarID, top.ForkID, st)
	}
	// The top build's saddle is also off its BRP target, so its grip R is
	// measured against the moved target; its grip score was already 0 before.
	near(t, "top total", top.Score.Total, 47.025653716, 1e-5)
	near(t, "top gripR", top.Score.GripR, 2.995014772, 1e-5)

	r = eval("stem_length=65&stem_angle=-6")
	if r.Score != nil || r.Fitting == nil || r.Builds == nil {
		t.Errorf("off-catalog stem: score %v fitting %v builds %v", r.Score, r.Fitting, r.Builds)
	}

	r = eval("brp=off")
	if r.Score == nil || r.Score.Tier != scoring.FitsNeither || r.Score.HasBrp || r.SetbackCentered != nil || r.SetbackReach != nil {
		t.Fatalf("brp off = %+v", r)
	}
	near(t, "brp off total", r.Score.Total, 66.381544, 1e-5)
	near(t, "brp off top total", r.Builds.Builds[0].Score.Total, 56.371644, 1e-5)

	r = eval("grip=off")
	if r.Score != nil || r.Builds != nil || r.Fitting == nil || r.SetbackCentered == nil {
		t.Errorf("grip off = %+v", r)
	}

	r = eval("brp=off&grip=off")
	if r.Score != nil || r.Fitting != nil || r.SetbackCentered != nil || r.SetbackReach != nil || r.Builds != nil {
		t.Errorf("both off = %+v", r)
	}

	r = eval("frame=surly-krampus&size=XL&fork=fox34_120-534x44&sag=20&post=redshift_shockstop_pro&post_insert=152.2869755730821&rail_offset=-1.096460277336832&rail_pitch=5&bar=persuader20_800&bar_roll=0&stem_length=100&stem_angle=-10&spacers=0")
	if r.Score == nil || r.Score.Tier != scoring.FitsAll {
		t.Fatalf("krampus score = %+v", r.Score)
	}
	near(t, "krampus total", r.Score.Total, 90.966197970, 1e-6)
	near(t, "krampus gripR", r.Score.GripR, 0.661466370, 1e-6)
	near(t, "krampus miss x", r.Score.BrpMissXMm, 0, 1e-6)
	near(t, "krampus miss y", r.Score.BrpMissYMm, 0, 1e-6)
	near(t, "krampus top", r.Builds.Builds[0].Score.Total, r.Score.Total, 1e-9)
	if r.Builds.Builds[0].Score.Tier != scoring.FitsAll {
		t.Errorf("krampus top tier = %v", r.Builds.Builds[0].Score.Tier)
	}

	r = eval("fork_options=all")
	if r.Builds.Evaluated != 12733 {
		t.Errorf("all forks evaluated = %d, want 12733", r.Builds.Evaluated)
	}
	top = r.Builds.Builds[0]
	if top.ForkID != "fox36_sl_120" || top.Placement.Settings.SagPct != 20 {
		t.Errorf("all forks top = %s sag %v", top.ForkID, top.Placement.Settings.SagPct)
	}
	// The level saddle brings the BRP within the setback gate, so a BRP fit
	// outranks the grip-only fits despite its lower total.
	if top.Score.Tier != scoring.FitsBRP {
		t.Errorf("all forks top tier = %v, want %v", top.Score.Tier, scoring.FitsBRP)
	}
	near(t, "all forks total", top.Score.Total, 51.601486900, 1e-6)
	// The saddle is rail-limited short of its BRP target, which moves the grip
	// target with it; grip R was already past the zero-score radius of 2.
	near(t, "all forks gripR", top.Score.GripR, 3.016908235, 1e-6)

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
	near(t, "default basis pitch", float64(fs.PitchDeg()), -0.116991618, 1e-9)
}

// TestParseBikeOpenForkChoice opens an unlisted compatible fork directly and
// rejects incompatible or deleted ones.
func TestParseBikeOpenForkChoice(t *testing.T) {
	b := mustParseBike(t, "frame=surly-krampus&size=L&fork=pike_120")
	if b.ForkID != "pike_120" || b.Params.SagPct != 20 || cupString(b.LowerCup()) != "EC44 12" {
		t.Errorf("krampus pike_120 = %s sag %v cup %s, want pike_120 20%% EC44 12", b.ForkID, b.Params.SagPct, cupString(b.LowerCup()))
	}
	b = mustParseBike(t, "frame=binary-havok&size=L&fork=sklar_steel_485")
	if b.ForkID != "sklar_steel_485" || b.Params.SagPct != 0 || cupString(b.LowerCup()) != "EC44 12" {
		t.Errorf("havok sklar = %s sag %v cup %s, want sklar_steel_485 0%% EC44 12", b.ForkID, b.Params.SagPct, cupString(b.LowerCup()))
	}
	for _, raw := range []string{
		"frame=surly-ecr&size=L&fork=firestarter_deluxe_483", // tapered steerer on a 34 mm bore
		"frame=binary-havok&size=L&fork=rigid_485-485x45",    // deleted placeholder
		"frame=surly-krampus&size=L&fork=fox34_130",          // 130 mm travel is not unlocked
	} {
		if _, err := query.ParseBike(mustParseQuery(t, raw)); err == nil {
			t.Errorf("ParseBike(%q) succeeded, want an error", raw)
		}
	}
}
