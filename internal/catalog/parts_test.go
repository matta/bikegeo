package catalog_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/parts"
)

func forkByID(id string) (catalog.Fork, bool) {
	for _, f := range catalog.Forks() {
		if f.ID == id {
			return f, true
		}
	}
	return catalog.Fork{}, false
}

func rigidClassValidFor(c catalog.RigidClass, travel parts.ForkTravel) bool {
	switch travel {
	case parts.TravelRigid:
		switch c {
		case catalog.RigidClass440, catalog.RigidClass470, catalog.RigidClass485, catalog.RigidClass495:
			return true
		case catalog.RigidClassNone:
			return false
		default:
			return false
		}
	case parts.Travel100, parts.Travel110, parts.Travel120, parts.Travel130:
		return c == catalog.RigidClassNone
	default:
		return false
	}
}

// forkProblems reports structural mistakes in a fork's own sag.
func forkProblems(f catalog.Fork) []string {
	var problems []string
	if f.SeatedSagPctOverride < 0 || f.SeatedSagPctOverride >= 100 {
		problems = append(problems, fmt.Sprintf("fork %q has own sag %v%%, want in [0, 100)", f.ID, f.SeatedSagPctOverride))
	}
	if !f.Travel.IsSuspension() && f.SeatedSagPctOverride != 0 {
		problems = append(problems, fmt.Sprintf("rigid fork %q has own sag %v%%", f.ID, f.SeatedSagPctOverride))
	}
	return problems
}

// TestForkProblemsCatchOwnSagMistakes shows a rigid fork with a sag, or an
// out-of-range sag, is caught.
func TestForkProblemsCatchOwnSagMistakes(t *testing.T) {
	rigid, ok := forkByID("surly_krampus_483")
	if !ok {
		t.Fatal("surly_krampus_483 missing from catalog")
	}
	suspension, ok := forkByID("sid_d1_100_sag15")
	if !ok {
		t.Fatal("sid_d1_100_sag15 missing from catalog")
	}
	rigid.SeatedSagPctOverride = 15
	if got := forkProblems(rigid); len(got) != 1 || !strings.Contains(got[0], "rigid fork") {
		t.Errorf("rigid fork with a sag: problems = %q, want one naming a rigid fork", got)
	}
	suspension.SeatedSagPctOverride = 100
	if got := forkProblems(suspension); len(got) != 1 {
		t.Errorf("sag of 100%%: problems = %q, want one", got)
	}
	suspension.SeatedSagPctOverride = 16
	if got := forkProblems(suspension); len(got) != 0 {
		t.Errorf("sag of 16%%: problems = %q, want none", got)
	}
}

// TestEffectiveSeatedSagPct checks a fork's own sag replaces its travel class's.
func TestEffectiveSeatedSagPct(t *testing.T) {
	fork, ok := forkByID("pike_120")
	if !ok {
		t.Fatal("pike_120 missing from catalog")
	}
	if got := fork.EffectiveSeatedSagPct(); got != 20 {
		t.Errorf("120 mm fork with no own sag = %v%%, want its class's 20", got)
	}
	fork.SeatedSagPctOverride = 25
	if got := fork.EffectiveSeatedSagPct(); got != 25 {
		t.Errorf("120 mm fork with own sag 25 = %v%%, want 25", got)
	}
	rigid, _ := forkByID("surly_krampus_483")
	if got := rigid.EffectiveSeatedSagPct(); got != 0 {
		t.Errorf("rigid fork = %v%%, want 0", got)
	}
}

// TestForks checks the catalog's fork models, their variants, IDs, and physical steerers.
func TestForks(t *testing.T) {
	forks := catalog.Forks()
	if len(forks) != 19 {
		t.Fatalf("got %d forks, want 19", len(forks))
	}
	for _, id := range []string{"rigid_483", "rigid_485", "rigid_490", "rigid_500", "rigid_510"} {
		if _, ok := forkByID(id); ok {
			t.Errorf("forkByID(%q) ok = true, want false", id)
		}
	}
	seen := map[string]bool{}
	seenVariantIDs := map[string]bool{}
	var straight []string
	for _, f := range forks {
		if f.ID == "" {
			t.Errorf("fork %q has an empty ID", f.Name)
		}
		if seen[f.ID] {
			t.Errorf("duplicate fork ID %q", f.ID)
		}
		seen[f.ID] = true
		if f.Name == "" {
			t.Errorf("fork %q has an empty name", f.ID)
		}
		if !rigidClassValidFor(f.RigidClass, f.Travel) {
			t.Errorf("fork %q has rigid class %q for travel %v", f.ID, f.RigidClass, f.Travel)
		}
		if !f.Travel.Valid() {
			t.Errorf("fork %q has unsupported travel %v", f.ID, f.Travel)
		}
		for _, problem := range forkProblems(f) {
			t.Error(problem)
		}
		if len(f.Variants) == 0 {
			t.Errorf("fork %q has no variants", f.ID)
		}
		for i, v := range f.Variants {
			if v.StaticA2cMm <= 0 || v.RakeMm <= 0 {
				t.Errorf("fork %q variant %d has non-positive dims %+v", f.ID, i, v)
			}
			if i > 0 {
				prev := f.Variants[i-1]
				if v.StaticA2cMm < prev.StaticA2cMm || (v.StaticA2cMm == prev.StaticA2cMm && v.RakeMm <= prev.RakeMm) {
					t.Errorf("fork %q variants not strictly ascending: %+v then %+v", f.ID, prev, v)
				}
			}
			vid := f.VariantID(v)
			if seenVariantIDs[vid] {
				t.Errorf("duplicate variant ID %q", vid)
			}
			seenVariantIDs[vid] = true
		}
		if got, ok := forkByID(f.ID); !ok || got.ID != f.ID {
			t.Errorf("forkByID(%q) = %q, %v", f.ID, got.ID, ok)
		}
		switch f.Steerer {
		case parts.PhysicalSteererStraight118:
			straight = append(straight, f.ID)
		case parts.PhysicalSteererTapered:
		default:
			t.Errorf("fork %q has unknown steerer %q", f.ID, f.Steerer)
		}
	}
	want := []string{"sunliner_440", "surly_ecr_468", "surly_krampus_483", "sklar_steel_485"}
	if !slices.Equal(straight, want) {
		t.Errorf("straight-steerer forks = %v, want %v", straight, want)
	}
	if _, ok := forkByID("missing"); ok {
		t.Errorf("forkByID(missing) ok = true, want false")
	}
}

// TestDefaultHandlebar checks that the default handlebar is the one measured
// in the Fenrir workshop session and that it mounts on the default stem. The
// session's own tests check the bar's geometry and its static/dynamic round
// trip.
func TestDefaultHandlebar(t *testing.T) {
	bar := catalog.DefaultHandlebar()
	if bar.ID != "persuader" || bar.Name != "Tumbleweed Persuader 20°" {
		t.Errorf("DefaultHandlebar() = (%q, %q)", bar.ID, bar.Name)
	}
	if got, want := bar.Part.ClampToGrip(), measurements.Fenrir2026_11_30().Handlebar.ClampToGrip(); got != want {
		t.Errorf("DefaultHandlebar clamp->HB = %v, want the Fenrir session's %v", got, want)
	}

	frame, ok := catalog.FrameByID("otso-fenrir-stainless-rear")
	if !ok {
		t.Fatal("missing otso-fenrir-stainless-rear")
	}
	sz, ok := frame.Size("L")
	if !ok {
		t.Fatal("missing size L")
	}
	fr, err := frame.InstalledFrame(sz)
	if err != nil {
		t.Fatalf("InstalledFrame: %v", err)
	}
	steererPort, err := parts.NewSteererPort(fr.HeadTube().SteererInFrame(), catalog.UpperHeadsetStackMm(), parts.DefaultMaxSpacersMm)
	if err != nil {
		t.Fatalf("NewSteererPort: %v", err)
	}
	defaultStem, err := parts.NewStem(catalog.DefaultStemClampHeightMm(), catalog.DefaultStemLengthMm, catalog.DefaultStemAngleDeg)
	if err != nil {
		t.Fatalf("NewStem(defaults): %v", err)
	}
	mountedStem, err := parts.MountStem(steererPort, catalog.DefaultSpacersMm, defaultStem)
	if err != nil {
		t.Fatalf("MountStem(default stem): %v", err)
	}
	stemInDynamic := mountedStem.Place(fr.PlaceAtBB(bounds.DynamicWorld, 0))
	if _, err := parts.MountHandlebar(parts.BarClampPort{ClampInParent: stemInDynamic.BarClampInWorld}, bar.Part, 0); err != nil {
		t.Errorf("DefaultHandlebar does not mount: %v", err)
	}
}

// TestSeatposts checks the five seatposts (three RigidPost and two LinkagePost).
func TestSeatposts(t *testing.T) {
	// Dynamic setback is the static setback plus the 5.5 mm rearward sag step
	// for the two linkage posts.
	want := []struct {
		id                        string
		linkage                   bool
		setback, length, max, min float64
		clampLength               float64
	}{
		{"setback_0", false, 0, 400, 365, 100, 40},
		{"setback_15", false, 15, 400, 365, 100, 40},
		{"setback_25", false, 25, 400, 365, 100, 40},
		{"redshift_shockstop_pro", true, 7 + 5.5, 350, 260, 100, 44},
		{"redshift_shockstop_pro_drop_best", true, 37.1 + 5.5, 357, 260, 100, 43},
	}
	posts := catalog.Seatposts()
	if len(posts) != len(want) {
		t.Fatalf("seatpost count = %d, want %d", len(posts), len(want))
	}
	for i, w := range want {
		p := posts[i]
		if p.ID != w.id {
			t.Errorf("seatpost %d ID = %q, want %q", i, p.ID, w.id)
			continue
		}
		if _, isLinkage := p.Part.(parts.LinkagePost); isLinkage != w.linkage {
			t.Errorf("%s type = %T, want LinkagePost = %v", p.ID, p.Part, w.linkage)
		}
		if !near(p.SetbackMm(), w.setback, 1e-9) {
			t.Errorf("%s dynamic setback = %v mm, want %v", p.ID, p.SetbackMm(), w.setback)
		}
		limits := p.Part.InsertionLimits()
		if got := [4]float64{p.TotalLengthMm(), limits.Max(), limits.Min(), p.RailClampLengthMm()}; got != [4]float64{w.length, w.max, w.min, w.clampLength} {
			t.Errorf("%s length/max/min/clamp = %v, want %v", p.ID, got, [4]float64{w.length, w.max, w.min, w.clampLength})
		}
	}
}

// TestRedshiftStaticSetbackAndSagStep pins each Redshift post's static
// rail-clamp setback and the sag step that carries it to the dynamic state,
// both in SeatpostLocal (+X up the shaft, +Y rearward). The Drop Best is rigid
// on the same linkage head, so it shares the stock post's step.
func TestRedshiftStaticSetbackAndSagStep(t *testing.T) {
	for _, tc := range []struct {
		id            string
		staticSetback float64
	}{
		{"redshift_shockstop_pro", 7},
		{"redshift_shockstop_pro_drop_best", 37.1},
	} {
		post, ok := catalog.SeatpostByID(tc.id)
		if !ok {
			t.Fatalf("%s missing from catalog", tc.id)
		}
		static := post.Part.RailClamp(bounds.Static).CradleInParent.OriginInDst()
		dynamic := post.Part.RailClamp(bounds.Dynamic).CradleInParent.OriginInDst()
		if got := static.Y(); got != tc.staticSetback {
			t.Errorf("%s static setback = %v mm, want %v", tc.id, got, tc.staticSetback)
		}
		step := dynamic.Sub(static)
		if step.CoordinateSystem() != parts.SeatpostLocal || !near(step.X(), -4.3, 1e-9) || !near(step.Y(), 5.5, 1e-9) {
			t.Errorf("%s sag step = (%v, %v) in %s, want (-4.3, 5.5) in %s", tc.id, step.X(), step.Y(), step.CoordinateSystem(), parts.SeatpostLocal)
		}
	}
}

// TestDefaultSaddleAndTargets checks the SQlab 610 and the default idmatch targets.
func TestDefaultSaddleAndTargets(t *testing.T) {
	saddle := catalog.DefaultSaddle()
	if saddle.ID != "sqlab_610" || saddle.Name != "SQlab 610 Ergolux Active 2.1" {
		t.Errorf("saddle = %q %q", saddle.ID, saddle.Name)
	}
	want := parts.SaddleDimensions{
		RailCenterToBrpMm:      20,
		RailCenterToSitBonesMm: -47,
		RailToBrpHeightMm:      37.25,
		SitBonesElevationMm:    12.75,
		RailLengthMm:           60,
		NoseXMm:                148,
		TailXMm:                -127,
		LevelRailPitchDeg:      5,
	}
	if saddle.Part.Dimensions() != want {
		t.Errorf("saddle dims = %+v, want %+v", saddle.Part.Dimensions(), want)
	}
	if brp := saddle.Part.BRP(); brp.CoordinateSystem() != parts.SaddleLocal || brp.X() != 20 || brp.Y() != 37.25 {
		t.Errorf("BRP = %v, want (+20, +37.25) in SaddleLocal", brp)
	}
	if sitBones := saddle.Part.SitBones(); sitBones.CoordinateSystem() != parts.SaddleLocal || sitBones.X() != -47 || sitBones.Y() != 50 {
		t.Errorf("SitBones = %v, want (−47, +50) in SaddleLocal", sitBones)
	}
	if offset := saddle.Part.SitBones().Sub(saddle.Part.BRP()); offset.X() != -67 || offset.Y() != 12.75 {
		t.Errorf("BRP to SitBones = %v, want (−67, +12.75) in SaddleLocal", offset)
	}
	if length := saddle.Part.OverallLengthMm(); length != 275 {
		t.Errorf("overall saddle length = %v mm, want 275 mm", length)
	}
	if got := catalog.DefaultBrpTarget(); got != dynPt(-216.3, 722.4) {
		t.Errorf("DefaultBrpTarget() = %v", got)
	}
	if got := catalog.DefaultGripTarget(); got != dynPt(453.8, 743.0) {
		t.Errorf("DefaultGripTarget() = %v", got)
	}
}

// TestCatalogDefaultsAndLookups checks the default part IDs, ID lookups, and
// default stem dimensions.
func TestCatalogDefaultsAndLookups(t *testing.T) {
	post, ok := catalog.SeatpostByID(catalog.DefaultSeatpostID)
	if !ok || post.ID != "redshift_shockstop_pro" {
		t.Errorf("SeatpostByID(%q) = %q, %v; want redshift_shockstop_pro, true", catalog.DefaultSeatpostID, post.ID, ok)
	}
	if _, ok := catalog.SeatpostByID("missing"); ok {
		t.Errorf("SeatpostByID(missing) ok = true, want false")
	}

	// Real steerer spacers come in 1 mm steps; see the roadmap's "One fit" rule.
	if catalog.SpacerStepMm != 1.0 {
		t.Errorf("SpacerStepMm = %v, want 1 mm to match real spacers", catalog.SpacerStepMm)
	}

	stem, err := parts.NewStem(catalog.DefaultStemClampHeightMm(), catalog.DefaultStemLengthMm, catalog.DefaultStemAngleDeg)
	if err != nil {
		t.Fatalf("NewStem(defaults): %v", err)
	}
	fenrir, ok := catalog.FrameByID("otso-fenrir-stainless-rear")
	if !ok {
		t.Fatal("missing otso-fenrir-stainless-rear")
	}
	size, ok := fenrir.Size("L")
	if !ok {
		t.Fatal("missing size L")
	}
	installed, err := fenrir.InstalledFrame(size)
	if err != nil {
		t.Fatalf("InstalledFrame: %v", err)
	}
	steerer, err := parts.NewSteererPort(
		installed.HeadTube().SteererInFrame(),
		catalog.UpperHeadsetStackMm(),
		parts.DefaultMaxSpacersMm,
	)
	if err != nil {
		t.Fatalf("NewSteererPort: %v", err)
	}
	if _, err := parts.MountStem(steerer, catalog.DefaultSpacersMm, stem); err != nil {
		t.Errorf("MountStem(default stem): %v", err)
	}
	if stem.ClampHeightMm() != 40 || stem.LengthMm() != 60 || stem.AngleDeg() != -6 {
		t.Errorf("default stem = (%v, %v, %v), want (40, 60, -6)", stem.ClampHeightMm(), stem.LengthMm(), stem.AngleDeg())
	}
}

// TestTypicalLowerCup checks the Cane Creek 40-Series stacks.
func TestTypicalLowerCup(t *testing.T) {
	want := map[parts.LowerCupStandard]float64{
		parts.LowerCupEC34: 12, parts.LowerCupEC44: 12,
		parts.LowerCupZS44: 4, parts.LowerCupZS56: 4,
		parts.LowerCupIS42: 1, parts.LowerCupIS52: 1,
	}
	for std, stack := range want {
		got, ok := catalog.TypicalLowerCup(std)
		if !ok || got.Standard != std || got.StackMm != stack {
			t.Errorf("TypicalLowerCup(%s) = %+v, %v; want stack %v", std, got, ok, stack)
		}
	}
	for _, std := range []parts.LowerCupStandard{parts.LowerCupBareHeadTube, "invalid"} {
		if got, ok := catalog.TypicalLowerCup(std); ok || got != (parts.LowerCupSetup{}) {
			t.Errorf("TypicalLowerCup(%q) = %+v, %v; want zero, false", std, got, ok)
		}
	}
}

// TestLowerCupFor checks per-fork cup resolution and steerer rejection.
func TestLowerCupFor(t *testing.T) {
	cup := func(std parts.LowerCupStandard, stack float64) parts.LowerCupSetup {
		return parts.LowerCupSetup{Standard: std, StackMm: stack}
	}
	straight, tapered := parts.PhysicalSteererStraight118, parts.PhysicalSteererTapered
	cases := []struct {
		name       string
		bore       parts.LowerBore
		defaultStd parts.LowerCupStandard
		steerer    parts.PhysicalSteerer
		want       parts.LowerCupSetup
		ok         bool
	}{
		{"34 straight", parts.Bore34Pressed, parts.LowerCupEC34, straight, cup(parts.LowerCupEC34, 12), true},
		{"34 tapered", parts.Bore34Pressed, parts.LowerCupEC34, tapered, parts.LowerCupSetup{}, false},
		{"42 straight", parts.Bore42Integrated, parts.LowerCupIS42, straight, cup(parts.LowerCupIS42, 1), true},
		{"42 tapered", parts.Bore42Integrated, parts.LowerCupIS42, tapered, parts.LowerCupSetup{}, false},
		{"44 straight keeps ZS44", parts.Bore44Pressed, parts.LowerCupZS44, straight, cup(parts.LowerCupZS44, 4), true},
		{"44 straight EC44 default", parts.Bore44Pressed, parts.LowerCupEC44, straight, cup(parts.LowerCupEC44, 12), true},
		{"44 tapered from ZS44 default", parts.Bore44Pressed, parts.LowerCupZS44, tapered, cup(parts.LowerCupEC44, 12), true},
		{"44 tapered", parts.Bore44Pressed, parts.LowerCupEC44, tapered, cup(parts.LowerCupEC44, 12), true},
		{"56 straight", parts.Bore56Pressed, parts.LowerCupZS56, straight, cup(parts.LowerCupZS56, 4), true},
		{"56 tapered", parts.Bore56Pressed, parts.LowerCupZS56, tapered, cup(parts.LowerCupZS56, 4), true},
		{"52 straight", parts.Bore52Integrated, parts.LowerCupIS52, straight, cup(parts.LowerCupIS52, 1), true},
		{"52 tapered", parts.Bore52Integrated, parts.LowerCupIS52, tapered, cup(parts.LowerCupIS52, 1), true},
		{"unknown bore", "nope", parts.LowerCupEC44, straight, parts.LowerCupSetup{}, false},
		{"unknown steerer", parts.Bore44Pressed, parts.LowerCupEC44, "nope", parts.LowerCupSetup{}, false},
	}
	for _, tc := range cases {
		got, ok := catalog.LowerCupFor(tc.bore, tc.defaultStd, tc.steerer)
		if ok != tc.ok || got != tc.want {
			t.Errorf("%s: LowerCupFor = %+v, %v; want %+v, %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

// TestRigidClassValidFor checks the class and travel pairing.
func TestRigidClassValidFor(t *testing.T) {
	for _, c := range []catalog.RigidClass{catalog.RigidClass440, catalog.RigidClass470, catalog.RigidClass485, catalog.RigidClass495} {
		if !rigidClassValidFor(c, parts.TravelRigid) {
			t.Errorf("rigidClassValidFor(%q, rigid) = false, want true", c)
		}
	}
	for _, tr := range []parts.ForkTravel{parts.Travel100, parts.Travel110, parts.Travel120, parts.Travel130} {
		if !rigidClassValidFor(catalog.RigidClassNone, tr) {
			t.Errorf("rigidClassValidFor(none, %v) = false, want true", tr)
		}
	}
	for _, tc := range []struct {
		c  catalog.RigidClass
		tr parts.ForkTravel
	}{
		{catalog.RigidClassNone, parts.TravelRigid},
		{catalog.RigidClass485, parts.Travel100},
		{catalog.RigidClass("510"), parts.TravelRigid},
		{catalog.RigidClassNone, parts.ForkTravel(-1)},
	} {
		if rigidClassValidFor(tc.c, tc.tr) {
			t.Errorf("rigidClassValidFor(%q, %v) = true, want false", tc.c, tc.tr)
		}
	}
}
