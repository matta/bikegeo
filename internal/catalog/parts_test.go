package catalog_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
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

// TestForks checks the 17 fork models, their variants, IDs, and physical steerers.
func TestForks(t *testing.T) {
	forks := catalog.Forks()
	if len(forks) != 17 {
		t.Fatalf("got %d forks, want 17", len(forks))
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

	// Verify ForkOption.Name() includes "(<A2C>/<Rake>)" for every fork variant,
	// including single-variant models.
	wantNames := map[string]string{
		"sunliner_440":                    "Tumbleweed Chromoly Steel Unicrown 440mm (440/55)",
		"enve_mountain_boost-490x44":      "ENVE Mountain Carbon Boost (490/44)",
		"lithic_carbon_mountain-498x51.5": "Lithic Carbon Mountain (498/51.5)",
		"fox34_sl_120":                    "Fox 34 SL 120mm (530.5/44)",
		"fox36_sl_120":                    "Fox 36 SL 120mm (536/44)",
	}
	for _, f := range forks {
		for _, v := range f.Variants {
			opt := catalog.ForkOption{Fork: f, Variant: v}
			got := opt.Name()
			if want, ok := wantNames[opt.ID()]; ok && got != want {
				t.Errorf("ForkOption(%q).Name() = %q, want %q", opt.ID(), got, want)
			}
			if !strings.HasPrefix(got, f.Name+" (") || !strings.HasSuffix(got, ")") {
				t.Errorf("ForkOption(%q).Name() = %q, want %q (<A2C>/<Rake>)", opt.ID(), got, f.Name)
			}
		}
	}
}

// TestDefaultHandlebar checks the measured Tumbleweed Persuader 20° handlebar,
// including that unloading Matt's Fenrir from Dynamic to Static rotates the
// rigidly clamped bar back to the measured static clamp-to-HB vector.
func TestDefaultHandlebar(t *testing.T) {
	bar := catalog.DefaultHandlebar()
	if bar.ID != "persuader" || bar.Name != "Tumbleweed Persuader 20°" {
		t.Errorf("DefaultHandlebar() = (%q, %q)", bar.ID, bar.Name)
	}
	if bar.Part.GripInBar().CoordinateSystem() != parts.HandlebarLocal {
		t.Errorf("GripInBar system = %s", bar.Part.GripInBar().CoordinateSystem())
	}

	// Place Matt's Fenrir (size L rear chip, 110 mm SID at 16 mm = 14.545% sag)
	// and verify that Dynamic installs the riding orientation and Static
	// rotates rigidly back to the measured (−57.7, +36.0) mm vector.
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
	steererPort, err := parts.NewSteererPort(fr.HeadTube().SteererInFrame(), parts.DefaultUpperStackMm, parts.DefaultMaxSpacersMm)
	if err != nil {
		t.Fatalf("NewSteererPort: %v", err)
	}
	defaultStem, err := parts.NewStem(catalog.DefaultStemClampHeightMm, catalog.DefaultStemLengthMm, catalog.DefaultStemAngleDeg)
	if err != nil {
		t.Fatalf("NewStem(defaults): %v", err)
	}
	mountedStem, err := parts.MountStem(steererPort, catalog.DefaultSpacersMm, defaultStem)
	if err != nil {
		t.Fatalf("MountStem(default stem): %v", err)
	}
	stemInDynamic := mountedStem.Place(fr.PlaceAtBB(bounds.WorldOriginPose(bounds.DynamicWorld, 0)))
	if _, err := parts.MountHandlebar(parts.BarClampPort{ClampInParent: stemInDynamic.BarClampInWorld}, bar.Part, 0); err != nil {
		t.Errorf("DefaultHandlebar does not mount: %v", err)
	}
	fkOpts, ok := frame.LookupFork("sid_d1_110")
	if !ok || len(fkOpts) != 1 {
		t.Fatalf("LookupFork(sid_d1_110) = %d, %v", len(fkOpts), ok)
	}
	fk, err := fkOpts[0].PhysicalFork(16.0 / 110.0 * 100.0)
	if err != nil {
		t.Fatalf("PhysicalFork: %v", err)
	}
	fs, err := assembly.MateFrameset(fr, fr.DefaultLowerCup(), parts.DefaultUpperStackMm, fk, assembly.WheelSetup{RadiusMm: catalog.WheelRadiusMm})
	if err != nil {
		t.Fatalf("MateFrameset: %v", err)
	}
	post, _ := catalog.SeatpostByID(catalog.DefaultSeatpostID)
	saddle := catalog.DefaultSaddle().Part
	rear, err := assembly.OpenRearCockpit(fs, post.Part, saddle, saddle.LevelRailPitchDeg())
	if err != nil {
		t.Fatalf("OpenRearCockpit: %v", err)
	}
	seated, err := rear.Clamp(126, 0)
	if err != nil {
		t.Fatalf("Clamp rear: %v", err)
	}
	stem, err := parts.NewStem(catalog.DefaultStemClampHeightMm, 90, 6)
	if err != nil {
		t.Fatalf("NewStem: %v", err)
	}
	build, err := seated.AttachFront(20, stem, bar.Part)
	if err != nil {
		t.Fatalf("AttachFront: %v", err)
	}
	stat := build.Place(bounds.Static)
	statVec := stat.Handlebar.HandGrip.Origin().Sub(stat.Handlebar.BarClamp.Origin())
	if !near(statVec.X(), -57.7, 0.05) || !near(statVec.Y(), 36.0, 0.05) {
		t.Errorf("Fenrir static clamp->HB = (%.3f, %.3f) mm, want (-57.7, 36.0) ± 0.05 mm", statVec.X(), statVec.Y())
	}
}

// TestSeatposts checks the four seatposts (three RigidPost and one LinkagePost).
func TestSeatposts(t *testing.T) {
	posts := catalog.Seatposts()
	var ids []string
	for _, p := range posts {
		ids = append(ids, p.ID)
	}
	if want := []string{"setback_0", "setback_15", "setback_25", "redshift_shockstop_pro"}; !slices.Equal(ids, want) {
		t.Fatalf("seatpost IDs = %v, want %v", ids, want)
	}
	for i, setback := range []float64{0, 15, 25, 12.5} {
		p := posts[i]
		if p.SetbackMm() != setback {
			t.Errorf("seatpost %q setback = %v mm, want %v", p.ID, p.SetbackMm(), setback)
		}
		want := [3]float64{400, 365, 100}
		if p.ID == "redshift_shockstop_pro" {
			want = [3]float64{350, 250, 100}
			if _, ok := p.Part.(parts.LinkagePost); !ok {
				t.Errorf("redshift_shockstop_pro type = %T, want parts.LinkagePost", p.Part)
			}
		} else if _, ok := p.Part.(parts.RigidPost); !ok {
			t.Errorf("%s type = %T, want parts.RigidPost", p.ID, p.Part)
		}
		limits := p.Part.InsertionLimits()
		if got := [3]float64{p.TotalLengthMm(), limits.Max(), limits.Min()}; got != want {
			t.Errorf("seatpost %q length/max/min = %v, want %v", p.ID, got, want)
		}
	}
}

// TestRedshiftStaticSetbackAndSagStep pins the Redshift's static rail-clamp
// setback and the sag step that carries it to the dynamic state, both in
// SeatpostLocal (+X up the shaft, +Y rearward).
func TestRedshiftStaticSetbackAndSagStep(t *testing.T) {
	post, ok := catalog.SeatpostByID("redshift_shockstop_pro")
	if !ok {
		t.Fatal("redshift_shockstop_pro missing from catalog")
	}
	static := post.Part.RailClamp(bounds.Static).CradleInParent.OriginInDst()
	dynamic := post.Part.RailClamp(bounds.Dynamic).CradleInParent.OriginInDst()
	if got := static.Y(); got != 7 {
		t.Errorf("static setback = %v mm, want 7", got)
	}
	step := dynamic.Sub(static)
	if step.CoordinateSystem() != parts.SeatpostLocal || math.Abs(step.X()+4.3) > 1e-9 || math.Abs(step.Y()-5.5) > 1e-9 {
		t.Errorf("sag step = (%v, %v) in %s, want (-4.3, 5.5) in %s", step.X(), step.Y(), step.CoordinateSystem(), parts.SeatpostLocal)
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
	if got := catalog.DefaultBrpTarget(); got != dynPt(-219, 713.1) {
		t.Errorf("DefaultBrpTarget() = %v", got)
	}
	if got := catalog.DefaultGripTarget(); got != dynPt(481, 726) {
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

	if catalog.SpacerStepMm != 5.0 {
		t.Errorf("SpacerStepMm = %v, want 5", catalog.SpacerStepMm)
	}

	stem, err := parts.NewStem(catalog.DefaultStemClampHeightMm, catalog.DefaultStemLengthMm, catalog.DefaultStemAngleDeg)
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
		parts.DefaultUpperStackMm,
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
