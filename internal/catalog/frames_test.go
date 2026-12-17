package catalog_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/querytest"
)

var wheels = assembly.WheelSetup{RadiusMm: catalog.WheelRadiusMm()}

func mustFrame(t *testing.T, id string) catalog.Frame {
	t.Helper()
	f, ok := catalog.FrameByID(id)
	if !ok {
		t.Fatalf("FrameByID(%q) not found", id)
	}
	return f
}

func mustSize(t *testing.T, f catalog.Frame, name string) catalog.FrameSize {
	t.Helper()
	s, ok := f.Size(name)
	if !ok {
		t.Fatalf("%s has no size %q", f.ID, name)
	}
	return s
}

// TestFramesRegistry checks the 17 frames, their order, and their size counts.
func TestFramesRegistry(t *testing.T) {
	want := map[string]int{
		"binary-havok": 5, "binary-kinetik": 6, "esker-hayduke": 4, "fairlight-holt-2": 4,
		"otso-fenrir-stainless": 5, "otso-fenrir-stainless-rear": 5, "revel-el-jefe": 4,
		"salsa-cutthroat": 5, "salsa-fargo": 5, "seven-custom-rev2": 1,
		"seven-expedition-926d": 24, "seven-expedition-926f": 24, "sklar-pbj": 5, "surly-ecr": 3,
		"surly-krampus": 4, "tumbleweed-sunliner": 4, "turner-venn-ti": 4,
	}
	frames := catalog.Frames()
	if len(frames) != 17 {
		t.Fatalf("got %d frames, want 17", len(frames))
	}
	total := 0
	for i, f := range frames {
		if i > 0 && frames[i-1].ID >= f.ID {
			t.Errorf("frame IDs not strictly ascending: %q then %q", frames[i-1].ID, f.ID)
		}
		if n, ok := want[f.ID]; !ok {
			t.Errorf("unexpected frame %q", f.ID)
		} else if len(f.Sizes) != n {
			t.Errorf("%s has %d sizes, want %d", f.ID, len(f.Sizes), n)
		}
		total += len(f.Sizes)
	}
	if total != 112 {
		t.Errorf("got %d sizes, want 112", total)
	}
	if _, ok := catalog.FrameByID("otso-fenrir-stainless"); !ok {
		t.Error(`FrameByID("otso-fenrir-stainless") not found`)
	}
	if _, ok := catalog.FrameByID("Otso-Fenrir-Stainless"); ok {
		t.Error(`FrameByID("Otso-Fenrir-Stainless") found; want an exact match only`)
	}
}

// frameProblems reports structural mistakes in a frame's declaration.
func frameProblems(f catalog.Frame) []string {
	var problems []string
	if f.ID == "" {
		problems = append(problems, "empty ID")
	}
	if len(f.Sizes) == 0 {
		problems = append(problems, "no sizes")
	}
	sizes := map[string]bool{}
	for _, s := range f.Sizes {
		if sizes[s.Name] {
			problems = append(problems, fmt.Sprintf("duplicate size %q", s.Name))
		}
		sizes[s.Name] = true
	}
	if len(f.Forks) == 0 {
		problems = append(problems, "no forks")
	}
	limits := f.ForkLimits
	limitsUsable := min(limits.MaxTravelMm, limits.MaxSuspensionA2cMm, limits.MaxRigidA2cMm, limits.RigidReferenceA2cMm) >= 0
	if !limitsUsable {
		problems = append(problems, "negative fork limit")
	}
	rigidClasses := map[catalog.RigidClass]bool{}
	for _, rc := range f.RigidClasses {
		if rc == catalog.RigidClassNone || !rigidClassValidFor(rc, parts.TravelRigid) {
			problems = append(problems, fmt.Sprintf("unknown rigid class %q", rc))
		}
		if rigidClasses[rc] {
			problems = append(problems, fmt.Sprintf("duplicate rigid class %q", rc))
		}
		rigidClasses[rc] = true
	}
	if f.RuledMaxTravelMm < 0 || (f.RuledMaxTravelMm != 0 && f.RuledMaxTravelMm >= limits.MaxTravelMm) {
		problems = append(problems, "ruled travel cap is not below the fork limits' travel")
	}
	if (f.ForkLimits.MaxRigidA2cMm == 0) == (f.ForkLimits.RigidReferenceA2cMm == 0) {
		problems = append(problems, "fork limits need exactly one of a published rigid maximum and a rigid reference length")
	}
	forks := map[string]bool{}
	for _, fk := range f.Forks {
		if f.RuledMaxTravelMm != 0 && fk.Travel.IsSuspension() && fk.Travel.Mm() > f.RuledMaxTravelMm {
			problems = append(problems, fmt.Sprintf("listed fork %q is beyond the ruled travel cap", fk.ID))
		}
		for _, v := range fk.Variants {
			if limitsUsable && !limits.Admits(fk, v) {
				problems = append(problems, fmt.Sprintf("listed fork %q is beyond the fork limits", fk.VariantID(v)))
			}
		}
		if forks[fk.ID] {
			problems = append(problems, fmt.Sprintf("duplicate fork %q", fk.ID))
		}
		forks[fk.ID] = true
		if len(fk.Variants) == 0 {
			problems = append(problems, fmt.Sprintf("fork %q has no variants", fk.ID))
		}
		if !rigidClassValidFor(fk.RigidClass, fk.Travel) {
			problems = append(problems, fmt.Sprintf("fork %q has rigid class %q for travel %v", fk.ID, fk.RigidClass, fk.Travel))
		}
	}
	if len(f.Sizes) > 0 {
		first := f.Sizes[0].ChartDims
		for _, sz := range f.Sizes {
			if sz.ChartDims.LowerBore != first.LowerBore || sz.ChartDims.DefaultLowerCup != first.DefaultLowerCup {
				problems = append(problems, fmt.Sprintf("size %q headset differs from size %q", sz.Name, f.Sizes[0].Name))
			}
		}
		if typical, ok := catalog.TypicalLowerCup(first.DefaultLowerCup.Standard); !ok || typical != first.DefaultLowerCup {
			problems = append(problems, fmt.Sprintf("default lower cup %+v is not the typical cup", first.DefaultLowerCup))
		}
		compatible := map[string]bool{}
		for _, fk := range f.CompatibleForks() {
			compatible[fk.ID] = true
		}
		for _, fk := range f.Forks {
			if _, ok := catalog.LowerCupFor(first.LowerBore, first.DefaultLowerCup.Standard, fk.Steerer); !ok {
				problems = append(problems, fmt.Sprintf("listed fork %q has no lower cup on %s", fk.ID, first.LowerBore))
			} else if limitsUsable && !compatible[fk.ID] {
				problems = append(problems, fmt.Sprintf("listed fork %q is missing from the compatible forks", fk.ID))
			}
		}
	}
	if f.MaxChainstayMm != 0 {
		longest := 0.0
		for _, s := range f.Sizes {
			longest = math.Max(longest, s.ChartDims.ChainstayMm)
		}
		if f.MaxChainstayMm < longest {
			problems = append(problems, fmt.Sprintf("max chainstay %v mm is below a published %v mm chainstay", f.MaxChainstayMm, longest))
		}
	}
	return problems
}

func TestFrameStructure(t *testing.T) {
	for _, f := range catalog.Frames() {
		if problems := frameProblems(f); len(problems) > 0 {
			t.Errorf("%s: %s", f.ID, strings.Join(problems, "; "))
		}
	}
}

func TestFrameSizeEstimatedInsertionAssumptions(t *testing.T) {
	var undeclared, published int
	for _, f := range catalog.Frames() {
		for _, sz := range f.Sizes {
			assumptions := sz.Assumptions()
			byLookup := catalog.FrameSizeAssumptions(f.ID, sz.Name)
			if len(assumptions) != len(byLookup) {
				t.Fatalf("%s %s: FrameSizeAssumptions returned %d, size.Assumptions() returned %d", f.ID, sz.Name, len(byLookup), len(assumptions))
			}
			if sz.ChartDims.MaxPostInsertionMm == 0 {
				undeclared++
				if len(assumptions) != 1 || assumptions[0].PartID != f.ID || assumptions[0].Field != "max_post_insertion_mm" || assumptions[0].Source == "" || assumptions[0].Note == "" {
					t.Errorf("%s %s (undeclared max_post_insertion_mm): assumptions = %+v, want one max_post_insertion_mm assumption", f.ID, sz.Name, assumptions)
				}
			} else {
				published++
				if len(assumptions) != 0 {
					t.Errorf("%s %s (published max_post_insertion_mm): assumptions = %+v, want none", f.ID, sz.Name, assumptions)
				}
			}
		}
	}
	if undeclared == 0 || published == 0 {
		t.Fatalf("expected both undeclared and published sizes, got undeclared=%d published=%d", undeclared, published)
	}
	if got := catalog.FrameSizeAssumptions("no-such-frame", "L"); len(got) != 0 {
		t.Errorf("unknown frame assumptions = %+v, want empty", got)
	}
}

// TestFrameProblemsCatchMistakes shows frameProblems catches each mistake.
func TestFrameProblemsCatchMistakes(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*catalog.Frame)
		want   string
	}{
		{"duplicate size", func(f *catalog.Frame) { f.Sizes = append(f.Sizes, f.Sizes[3]) }, "duplicate size"},
		{"no forks", func(f *catalog.Frame) { f.Forks = nil }, "no forks"},
		{"duplicate fork", func(f *catalog.Frame) { f.Forks[1] = f.Forks[0] }, "duplicate fork"},
		{"max chainstay below a size", func(f *catalog.Frame) { f.MaxChainstayMm = 430 }, "max chainstay"},
		{"size headset bore differs", func(f *catalog.Frame) { f.Sizes[1].ChartDims.LowerBore = parts.Bore56Pressed }, "headset differs"},
		{"size default cup differs", func(f *catalog.Frame) { f.Sizes[1].ChartDims.DefaultLowerCup.StackMm = 5 }, "headset differs"},
		{"non-typical default cup", func(f *catalog.Frame) {
			for i := range f.Sizes {
				f.Sizes[i].ChartDims.DefaultLowerCup.StackMm = 0
			}
		}, "not the typical cup"},
		{"rigid fork without class", func(f *catalog.Frame) {
			fk := f.Forks[0]
			fk.RigidClass = catalog.RigidClassNone
			f.Forks = append([]catalog.Fork{fk}, f.Forks[1:]...)
		}, "rigid class"},
		{"tapered fork on a 34 mm bore", func(f *catalog.Frame) {
			f.Forks = f.Forks[:1]
			for i := range f.Sizes {
				f.Sizes[i].ChartDims.LowerBore = parts.Bore34Pressed
				f.Sizes[i].ChartDims.DefaultLowerCup = parts.LowerCupSetup{Standard: parts.LowerCupEC34, StackMm: 12}
			}
		}, "has no lower cup"},
		{"negative fork limit", func(f *catalog.Frame) { f.ForkLimits.MaxSuspensionA2cMm = -1 }, "negative fork limit"},
		{"ruled cap not below the limit", func(f *catalog.Frame) { f.RuledMaxTravelMm = f.ForkLimits.MaxTravelMm }, "ruled travel cap"},
		{"listed fork beyond the ruled cap", func(f *catalog.Frame) {
			fk, ok := forkByID("sid_d1_110")
			if !ok {
				t.Fatal("sid_d1_110 missing from catalog")
			}
			f.Forks = []catalog.Fork{fk}
			f.RuledMaxTravelMm = 100
		}, "ruled travel cap"},
		{"two rigid figures", func(f *catalog.Frame) { f.ForkLimits.MaxRigidA2cMm = 500 }, "exactly one"},
		{"unknown rigid class", func(f *catalog.Frame) { f.RigidClasses = []catalog.RigidClass{"500"} }, "unknown rigid class"},
		{"duplicate rigid class", func(f *catalog.Frame) {
			f.RigidClasses = []catalog.RigidClass{catalog.RigidClass495, catalog.RigidClass495}
		}, "duplicate rigid class"},
		{"listed fork beyond the limits", func(f *catalog.Frame) {
			f.Forks = f.Forks[:1]
			f.ForkLimits.RigidReferenceA2cMm = 487
		}, "beyond the fork limits"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := mustFrame(t, "otso-fenrir-stainless")
			if f.Sizes[3].Name != "L" {
				t.Fatalf("Fenrir size 3 = %q, want L", f.Sizes[3].Name)
			}
			tc.mutate(&f)
			problems := frameProblems(f)
			if len(problems) != 1 || !strings.Contains(problems[0], tc.want) {
				t.Errorf("frameProblems = %q, want exactly one containing %q", problems, tc.want)
			}
		})
	}
}

// TestEveryChartIsConsistent runs the chart-consistency check on every size.
func TestEveryChartIsConsistent(t *testing.T) {
	for _, f := range catalog.Frames() {
		for _, s := range f.Sizes {
			t.Run(f.ID+"/"+s.Name, func(t *testing.T) {
				if err := checkChartConsistency(f, s); err != nil {
					t.Error(err)
				}
			})
		}
	}
}

// TestChartAllowances checks exactly the listed allowances exist and are needed.
func TestChartAllowances(t *testing.T) {
	want := map[string]struct {
		allowance catalog.ChartAllowance
		errPrefix string
	}{
		"sklar-pbj/L": {
			catalog.ChartAllowance{AxleHeightMm: 0.4},
			"chart consistency: axle height mismatch -3.06 mm exceeds its ±2.68 mm rounding budget",
		},
		"esker-hayduke/S4": {
			catalog.ChartAllowance{WheelbaseMm: 1.2},
			"chart consistency: wheelbase mismatch +5.42 mm exceeds its ±4.31 mm rounding budget",
		},
	}
	found := 0
	for _, f := range catalog.Frames() {
		for _, s := range f.Sizes {
			key := f.ID + "/" + s.Name
			a := s.Allowance
			w, ok := want[key]
			if !ok {
				if a != (catalog.ChartAllowance{}) {
					t.Errorf("%s has unexpected allowance %+v", key, a)
				}
				continue
			}
			found++
			if a.AxleHeightMm != w.allowance.AxleHeightMm || a.WheelbaseMm != w.allowance.WheelbaseMm {
				t.Errorf("%s allowance = %+v, want %+v", key, a, w.allowance)
			}
			if strings.TrimSpace(a.Reason) == "" {
				t.Errorf("%s allowance has a blank reason", key)
			}
			noAllowance := s
			noAllowance.Allowance = catalog.ChartAllowance{}
			err := checkChartConsistency(f, noAllowance)
			if err == nil || !strings.HasPrefix(err.Error(), w.errPrefix) {
				t.Errorf("%s without its allowance: err = %v, want prefix %q", key, err, w.errPrefix)
			}
		}
	}
	if found != len(want) {
		t.Errorf("found %d allowance sizes, want %d", found, len(want))
	}
}

// TestForkListsPlace places every size with every listed fork at its entry
// seated sag, plus its basis fork.
func TestForkListsPlace(t *testing.T) {
	placements, bases := 0, 0
	for _, f := range catalog.Frames() {
		for _, s := range f.Sizes {
			installed, err := f.InstalledFrame(s)
			if err != nil {
				t.Fatalf("%s/%s InstalledFrame: %v", f.ID, s.Name, err)
			}
			for _, opt := range f.ForkOptions() {
				for _, sag := range []float64{querytest.EntrySags()[opt.ID()]} {
					fork, err := opt.PhysicalFork(sag)
					if err != nil {
						t.Errorf("%s/%s with %s at %v%% sag: %v", f.ID, s.Name, opt.ID(), sag, err)
						continue
					}
					fs, err := assembly.MateFrameset(installed, opt.LowerCup, catalog.UpperHeadsetStackMm(), fork, wheels)
					if err != nil {
						t.Errorf("%s/%s with %s at %v%% sag: %v", f.ID, s.Name, opt.ID(), sag, err)
					} else {
						_ = fs.Place(bounds.Dynamic)
					}
					placements++
				}
			}
			chartFrame, err := f.ChartFrame(s)
			if err != nil {
				t.Fatalf("%s/%s ChartFrame: %v", f.ID, s.Name, err)
			}
			fs, err := assembly.MateFrameset(chartFrame, f.BasisLowerCup, catalog.UpperHeadsetStackMm(), f.BasisFork, wheels)
			if err != nil {
				t.Errorf("%s/%s basis fork: %v", f.ID, s.Name, err)
			} else {
				_ = fs.Place(bounds.Dynamic)
			}
			bases++
		}
	}
	t.Logf("%d fork-list placements, %d basis placements", placements, bases)
	if placements != 902 || bases != 112 {
		t.Errorf("got %d fork-list and %d basis placements, want 902 and 112", placements, bases)
	}
}

// TestForkListsPlaceChecksSteerers shows the placements in TestForkListsPlace
// enforce SHIS: a tapered fork does not fit the EC34 Surly ECR.
func TestForkListsPlaceChecksSteerers(t *testing.T) {
	f := mustFrame(t, "surly-ecr")
	s := mustSize(t, f, "L")
	sid, ok := forkByID("sid_d1_100")
	if !ok {
		t.Fatal("sid_d1_100 missing from catalog")
	}
	opt := catalog.ForkOption{Fork: sid, Variant: sid.Variants[0]}
	installed, err := f.InstalledFrame(s)
	if err != nil {
		t.Fatalf("InstalledFrame: %v", err)
	}
	fork, err := opt.PhysicalFork(20)
	if err != nil {
		t.Fatalf("PhysicalFork: %v", err)
	}
	_, err = assembly.MateFrameset(installed, s.ChartDims.DefaultLowerCup, catalog.UpperHeadsetStackMm(), fork, wheels)
	if err == nil || !strings.Contains(err.Error(), "does not fit a tapered steerer") {
		t.Errorf("err = %v, want one containing %q", err, "does not fit a tapered steerer")
	}
}

// TestSeatpostBoundsEverySize checks every size takes every seatpost.
func TestSeatpostBoundsEverySize(t *testing.T) {
	for _, f := range catalog.Frames() {
		for _, s := range f.Sizes {
			fr, err := f.ChartFrame(s)
			if err != nil {
				t.Fatalf("%s/%s ChartFrame: %v", f.ID, s.Name, err)
			}
			for _, p := range catalog.Seatposts() {
				if _, err := parts.MateSeatpost(fr.SeatTube(), p.Part); err != nil {
					t.Errorf("%s/%s with %s: %v", f.ID, s.Name, p.ID, err)
				}
			}
		}
	}
	posts := map[string]catalog.Seatpost{}
	for _, p := range catalog.Seatposts() {
		posts[p.ID] = p
	}
	for _, tc := range []struct {
		frame, size, post string
		lo, hi            float64
	}{
		{"otso-fenrir-stainless", "XS", "setback_0", 100, 170},
		{"otso-fenrir-stainless", "XS", "redshift_shockstop_pro", 100, 170},
		{"otso-fenrir-stainless", "S", "setback_0", 100, 210},
		{"otso-fenrir-stainless", "S", "redshift_shockstop_pro", 100, 210},
		{"otso-fenrir-stainless", "M", "setback_0", 100, 260},
		{"otso-fenrir-stainless", "M", "redshift_shockstop_pro", 100, 260},
		{"otso-fenrir-stainless", "L", "setback_0", 100, 290},
		{"otso-fenrir-stainless", "L", "redshift_shockstop_pro", 100, 260},
		{"otso-fenrir-stainless", "XL", "setback_0", 100, 330},
		{"otso-fenrir-stainless", "XL", "redshift_shockstop_pro", 100, 260},
		{"salsa-fargo", "XS", "setback_0", 100, 335.6},
		// post-limited: the frame cap is C-C 355 + 35 − 20 = 370
		{"seven-expedition-926d", "S 52cm", "setback_0", 100, 365},
	} {
		f := mustFrame(t, tc.frame)
		s := mustSize(t, f, tc.size)
		fr, err := f.ChartFrame(s)
		if err != nil {
			t.Fatalf("%s/%s ChartFrame: %v", tc.frame, tc.size, err)
		}
		dof, err := parts.MateSeatpost(fr.SeatTube(), posts[tc.post].Part)
		if err != nil {
			t.Errorf("%s/%s with %s: %v", tc.frame, tc.size, tc.post, err)
			continue
		}
		b := dof.AllowedInsertion()
		if !near(b.Min(), tc.lo, 1e-9) || !near(b.Max(), tc.hi, 1e-9) {
			t.Errorf("%s/%s with %s: bounds [%v, %v], want [%v, %v]", tc.frame, tc.size, tc.post, b.Min(), b.Max(), tc.lo, tc.hi)
		}
	}
}

func TestFenrirChipChartsDescribeTheSameMainFrame(t *testing.T) {
	middle := mustFrame(t, "otso-fenrir-stainless")
	rear := mustFrame(t, "otso-fenrir-stainless-rear")
	for _, size := range middle.Sizes {
		dims := mustSize(t, rear, size.Name).ChartDims
		if dims.ChainstayMm != 450 || dims.BbDropMm != 72 {
			t.Fatalf("%s rear chainstay/drop = %.1f/%.1f mm", size.Name, dims.ChainstayMm, dims.BbDropMm)
		}
		before, err := unpitchedBasisFrameset(size.ChartDims, middle.BasisLowerCup, middle.BasisFork)
		if err != nil {
			t.Fatal(err)
		}
		after, err := unpitchedBasisFrameset(dims, rear.BasisLowerCup, rear.BasisFork)
		if err != nil {
			t.Fatal(err)
		}
		// The unchanged fork rises by the 2 mm difference in axle height.
		rise := before.FrontAxle.Origin().VerticalOffsetTo(after.FrontAxle.Origin())
		if !near(rise, 2, 0.01) {
			t.Errorf("%s front axle rose %.3f mm, want 2 mm", size.Name, rise)
		}
		// Looking from the top of the head tube along the steerer, the BB
		// and the seat tube top must occupy the same positions on both charts.
		fromMiddle := before.SteererInWorld.Inverse()
		fromRear := after.SteererInWorld.Inverse()
		for _, pair := range [][2]pose.Pose{{before.BB, after.BB}, {before.SeatTubeTop, after.SeatTubeTop}} {
			if gap := fromMiddle.ApplyPoint(pair[0].Origin()).DistanceTo(fromRear.ApplyPoint(pair[1].Origin())); gap > 0.01 {
				t.Errorf("%s landmark moved %.3f mm within the main frame", size.Name, gap)
			}
		}
	}
}

// TestInstalledFrameUsesMaxChainstay checks sliding dropouts evaluate at max chainstay.
func TestInstalledFrameUsesMaxChainstay(t *testing.T) {
	for _, tc := range []struct {
		frame, size        string
		chart, installedCs float64
	}{
		{"esker-hayduke", "S4", 440, 454},
		{"salsa-fargo", "L", 462, 462},
		{"otso-fenrir-stainless", "L", 0, 0}, // Tuning Chip frame stays at chart chainstay
	} {
		f := mustFrame(t, tc.frame)
		s := mustSize(t, f, tc.size)
		got := f.InstalledDims(s)
		if tc.chart != 0 {
			if s.ChartDims.ChainstayMm != tc.chart || got.ChainstayMm != tc.installedCs {
				t.Errorf("%s/%s chainstay chart %v installed %v, want %v and %v", tc.frame, tc.size, s.ChartDims.ChainstayMm, got.ChainstayMm, tc.chart, tc.installedCs)
			}
		}
		want := s.ChartDims
		if tc.chart == 0 {
			if got != want {
				t.Errorf("%s/%s installed dims %+v, want the chart dims %+v", tc.frame, tc.size, got, want)
			}
			continue
		}
		want.ChainstayMm = got.ChainstayMm
		if got != want {
			t.Errorf("%s/%s installed dims differ from the chart beyond ChainstayMm: %+v vs %+v", tc.frame, tc.size, got, want)
		}
	}
}

// TestForkOptionsStayWithinLimits checks each limit against the figures in the
// frames' source records.
func TestForkOptionsStayWithinLimits(t *testing.T) {
	offers := func(f catalog.Frame, id string) bool {
		_, ok := f.LookupFork(id)
		return ok
	}
	// Binary states 100 mm suspension correction and a 485 mm rigid design
	// length, so 495 mm is the longest rigid fork the tool's tolerance admits.
	havok := mustFrame(t, "binary-havok")
	for id, want := range map[string]bool{
		"sid_d1_100":                      true,
		"sid_d1_110":                      false,
		"fox34_120":                       false,
		"enve_mountain_boost-492x52":      true,
		"lithic_carbon_mountain-495x44":   true,
		"lithic_carbon_mountain-498x51.5": false,
	} {
		if got := offers(havok, id); got != want {
			t.Errorf("binary-havok offers %s = %v, want %v", id, got, want)
		}
	}
	if opts, ok := havok.LookupFork("lithic_carbon_mountain"); !ok || len(opts) != 1 || opts[0].ID() != "lithic_carbon_mountain-495x44" {
		t.Errorf("binary-havok LookupFork(lithic_carbon_mountain) = %+v, %v; want only the 495 mm position under its own ID", opts, ok)
	}

	// Salsa publishes a 486 mm rigid maximum on the Fargo, below the longer
	// suspension maximum: a 490 mm rigid fork is out although the class admits it.
	fargo := mustFrame(t, "salsa-fargo")
	fargo.RigidClasses = []catalog.RigidClass{catalog.RigidClass495}
	if offers(fargo, "enve_mountain_boost") {
		t.Error("salsa-fargo offers a rigid ENVE fork longer than its 486 mm rigid maximum")
	}
	if !offers(fargo, "firestarter_deluxe_483") {
		t.Error("salsa-fargo rejects a 483 mm rigid fork within its 486 mm rigid maximum")
	}

	// A frame with no suspension travel takes no suspension fork.
	suspension, ok := forkByID("sid_d1_100")
	if !ok {
		t.Fatal("sid_d1_100 missing from catalog")
	}
	if (catalog.ForkLimits{RigidReferenceA2cMm: 485}).Admits(suspension, suspension.Variants[0]) {
		t.Error("limits with no suspension travel admit a 100 mm fork")
	}

	// A suspension maximum judges a fork's one static length: Matt's SID D1
	// at 514.5 mm fits 515 mm and not 514 mm.
	measured, ok := forkByID("sid_d1_110")
	if !ok {
		t.Fatal("sid_d1_110 missing from catalog")
	}
	for maxMm, want := range map[float64]bool{515: true, 514: false} {
		limits := catalog.ForkLimits{MaxTravelMm: 110, MaxSuspensionA2cMm: maxMm, RigidReferenceA2cMm: 485}
		if got := limits.Admits(measured, measured.Variants[0]); got != want {
			t.Errorf("a %v mm suspension maximum admits the 514.5 mm SID D1 = %v, want %v", maxMm, got, want)
		}
	}

	// A 100 mm maximum, from Seven for the 926d and from Matt for the Custom.
	for _, id := range []string{"seven-expedition-926d", "seven-custom-rev2"} {
		for _, opt := range mustFrame(t, id).ForkOptions() {
			if opt.Fork.Travel.Mm() > 100 {
				t.Errorf("%s offers %s beyond 100 mm travel", id, opt.ID())
			}
		}
	}
}

// compatibleIDs returns the fork model IDs a frame accepts, in order.
func compatibleIDs(f catalog.Frame) []string {
	var ids []string
	for _, fk := range f.CompatibleForks() {
		ids = append(ids, fk.ID)
	}
	return ids
}

// framesOffering returns the IDs of the frames whose compatible forks include
// the fork model.
func framesOffering(modelID string) []string {
	var ids []string
	for _, f := range catalog.Frames() {
		if slices.Contains(compatibleIDs(f), modelID) {
			ids = append(ids, f.ID)
		}
	}
	return ids
}

// TestForkFrameMaker checks that a fork with a frame maker is offered only on
// that maker's frames, while a fork with none still crosses frames by class.
func TestForkFrameMaker(t *testing.T) {
	for modelID, want := range map[string][]string{
		"surly_krampus_483":      {"surly-krampus"},
		"sklar_steel_485":        {"sklar-pbj"},
		"firestarter_deluxe_483": {"salsa-cutthroat", "salsa-fargo"},
	} {
		if got := framesOffering(modelID); !slices.Equal(got, want) {
			t.Errorf("%s is offered on %v, want %v", modelID, got, want)
		}
	}
	if slices.Contains(compatibleIDs(mustFrame(t, "seven-expedition-926d")), "surly_krampus_483") {
		t.Error("926d still offers the Surly Krampus fork")
	}
	// The ENVE Mountain Boost has no frame maker, so the Krampus's listed
	// 120 mm fork, which unlocks the 495 class, still admits it.
	if fk, ok := forkByID("enve_mountain_boost"); !ok || fk.FrameMaker != "" {
		t.Errorf("enve_mountain_boost = %+v, %v; want no frame maker", fk, ok)
	}
	if !slices.Contains(compatibleIDs(mustFrame(t, "surly-krampus")), "enve_mountain_boost") {
		t.Error("surly-krampus does not offer the ENVE Mountain Boost, which has no frame maker")
	}
	// Every listed fork with a frame maker is on that maker's frame.
	for _, f := range catalog.Frames() {
		for _, fk := range f.Forks {
			if fk.FrameMaker != "" && fk.FrameMaker != f.Manufacturer {
				t.Errorf("%s lists %s, which only %s frames offer", f.ID, fk.ID, fk.FrameMaker)
			}
		}
	}
}

// TestRuledMaxTravel checks the Sklar PBJ's 110 mm ruled cap: no option beyond
// it, the 100 and 110 mm options kept, the frame limit untouched, and a frame
// with no ruling unaffected.
func TestRuledMaxTravel(t *testing.T) {
	pbj := mustFrame(t, "sklar-pbj")
	if pbj.RuledMaxTravelMm != 110 {
		t.Fatalf("PBJ RuledMaxTravelMm = %v, want 110", pbj.RuledMaxTravelMm)
	}
	if pbj.ForkLimits.MaxTravelMm != 120 {
		t.Errorf("PBJ ForkLimits.MaxTravelMm = %v, want 120", pbj.ForkLimits.MaxTravelMm)
	}
	var has100, has110 bool
	for _, opt := range pbj.ForkOptions() {
		if opt.Fork.Travel.Mm() > 110 {
			t.Errorf("PBJ offers %s with %v mm travel", opt.ID(), opt.Fork.Travel.Mm())
		}
		has100 = has100 || opt.Fork.Travel.Mm() == 100
		has110 = has110 || opt.Fork.Travel.Mm() == 110
	}
	if !has100 || !has110 {
		t.Errorf("PBJ keeps 100 mm = %v and 110 mm = %v options, want both", has100, has110)
	}
	if got := compatibleIDs(pbj); slices.Contains(got, "fox34_120") || slices.Contains(got, "fox34_sl_120") {
		t.Errorf("PBJ compatible forks %v include a 120 mm fork", got)
	}
	// A frame with no ruling still offers its 120 mm fork.
	if !slices.Contains(compatibleIDs(mustFrame(t, "surly-krampus")), "fox34_120") {
		t.Error("surly-krampus lost fox34_120")
	}
}

// TestSidD1Set checks the catalog's SIDs are exactly the D1 entries: one per
// travel and sag, each ID naming its travel and sag, every length derived
// from Matt's measured fork.
// The static and dynamic lengths are pinned as literals because the catalog
// computes them indirectly (session length, travel step, sag), so a change to
// any input shows up here as a number, not only as a moved fit.
func TestSidD1Set(t *testing.T) {
	session := measurements.Fenrir2026_11_30()
	want := map[string]struct {
		travel       parts.ForkTravel
		staticA2cMm  float64
		dynamicA2cMm map[float64]float64 // by seated sag percent
	}{
		"sid_d1_100": {parts.Travel100, 504.5, map[float64]float64{15: 489.5, 20: 484.5}}, // less 15 and 20 mm
		"sid_d1_110": {parts.Travel110, 514.5, map[float64]float64{15: 498.0, 20: 492.5}}, // less 16.5 and 22 mm
		"sid_d1_120": {parts.Travel120, 524.5, map[float64]float64{20: 500.5}},            // less 24 mm
	}
	var got []string
	for _, fk := range catalog.Forks() {
		if !strings.HasPrefix(fk.ID, "sid_") {
			continue
		}
		got = append(got, fk.ID)
		w, ok := want[fk.ID]
		if !ok {
			t.Errorf("unexpected SID D1 entry %s", fk.ID)
			continue
		}
		if fk.Travel != w.travel {
			t.Errorf("%s: travel %v, want %v", fk.ID, fk.Travel, w.travel)
		}
		if len(fk.Variants) != 1 || fk.Variants[0].StaticA2cMm != w.staticA2cMm || fk.Variants[0].RakeMm != 44 {
			t.Errorf("%s variants = %+v, want one at %v x 44", fk.ID, fk.Variants, w.staticA2cMm)
			continue
		}
		// Placed the way /bike and /compare place it: at the sag the query sets.
		opt := catalog.ForkOption{Fork: fk, Variant: fk.Variants[0]}
		for sagPct, dynamicA2cMm := range w.dynamicA2cMm {
			placed, err := opt.PhysicalFork(sagPct)
			if err != nil {
				t.Errorf("%s: %v", fk.ID, err)
				continue
			}
			susp, ok := placed.(parts.SuspensionFork)
			if !ok {
				t.Errorf("%s placed as %T, want a suspension fork", fk.ID, placed)
				continue
			}
			if math.Abs(susp.StaticA2cMm()-w.staticA2cMm) > 1e-9 || math.Abs(susp.DynamicA2cMm()-dynamicA2cMm) > 1e-9 {
				t.Errorf("%s at %v%% sag placed static %v, dynamic %v; want %v, %v", fk.ID, sagPct, susp.StaticA2cMm(), susp.DynamicA2cMm(), w.staticA2cMm, dynamicA2cMm)
			}
		}
	}
	if len(got) != len(want) {
		t.Errorf("SID D1 entries = %v, want the %d in %v", got, len(want), want)
	}
	// The 110 mm length is Matt's fork as it rests, read from the session.
	if session.ForkStaticA2cMm != 514.5 || session.ForkRakeMm != 44 {
		t.Errorf("Fenrir session fork = %v x %v, want 514.5 x 44", session.ForkStaticA2cMm, session.ForkRakeMm)
	}
	// These frames list the D1 100 as their 100 mm SID.
	for _, frameID := range []string{
		"binary-havok", "binary-kinetik", "fairlight-holt-2", "otso-fenrir-stainless", "revel-el-jefe",
		"salsa-cutthroat", "salsa-fargo", "seven-custom-rev2", "seven-expedition-926d", "sklar-pbj", "surly-krampus",
	} {
		if !mustFrame(t, frameID).IsListedFork("sid_d1_100") {
			t.Errorf("%s does not list sid_d1_100", frameID)
		}
	}
	// Judged at its one static length, 504.5 mm, the D1 100 fits the
	// Cutthroat's 506 mm and the Fargo's 511 mm maximum.
	for _, id := range []string{"sid_d1_100"} {
		offeredOn := framesOffering(id)
		for _, frameID := range []string{"salsa-cutthroat", "salsa-fargo", "seven-custom-rev2", "surly-krampus"} {
			if !slices.Contains(offeredOn, frameID) {
				t.Errorf("%s is not offered on %s; offered on %v", id, frameID, offeredOn)
			}
		}
	}
}

// TestCompatibleForksRules checks the fork compatibility rules.
func TestCompatibleForksRules(t *testing.T) {
	cutthroat := compatibleIDs(mustFrame(t, "salsa-cutthroat"))
	wantCutthroat := []string{"firestarter_deluxe_483", "sid_d1_100"}
	if !slices.Equal(cutthroat, wantCutthroat) {
		t.Errorf("salsa-cutthroat compatible forks = %v, want %v", cutthroat, wantCutthroat)
	}
	for _, id := range []string{"fox34_120", "fox34_130", "enve_mountain_boost", "lithic_carbon_mountain"} {
		if slices.Contains(cutthroat, id) {
			t.Errorf("salsa-cutthroat accepts %q; a 100 mm and 485 listing must not unlock it", id)
		}
	}

	// The 926d's 100 mm listing unlocks the 485 rigid class and its listed
	// rigid forks unlock 495; no other class and no longer travel.
	for _, fk := range mustFrame(t, "seven-expedition-926d").CompatibleForks() {
		if fk.Travel == parts.TravelRigid && fk.RigidClass != catalog.RigidClass485 && fk.RigidClass != catalog.RigidClass495 {
			t.Errorf("926d accepts rigid fork %q of class %q", fk.ID, fk.RigidClass)
		}
		if fk.Travel.IsSuspension() && fk.Travel != parts.Travel100 {
			t.Errorf("926d accepts %v mm fork %q", fk.Travel.Mm(), fk.ID)
		}
	}

	for id, only := range map[string]string{"surly-ecr": "surly_ecr_468", "tumbleweed-sunliner": "sunliner_440"} {
		if got := compatibleIDs(mustFrame(t, id)); !slices.Equal(got, []string{only}) {
			t.Errorf("%s compatible forks = %v, want only %s (rigid lists never unlock suspension)", id, got, only)
		}
	}

	for _, f := range catalog.Frames() {
		got := compatibleIDs(f)
		for i, fk := range f.Forks {
			if got[i] != fk.ID {
				t.Errorf("%s compatible fork %d = %q, want listed %q first", f.ID, i, got[i], fk.ID)
			}
			if !f.IsListedFork(fk.ID) {
				t.Errorf("%s IsListedFork(%q) = false", f.ID, fk.ID)
			}
		}
		for _, id := range got[len(f.Forks):] {
			if f.IsListedFork(id) {
				t.Errorf("%s lists %q yet it is not first", f.ID, id)
			}
		}
	}
	if mustFrame(t, "surly-krampus").IsListedFork("pike_120") {
		t.Error("surly-krampus lists pike_120, want only compatible")
	}

	fenrir := mustFrame(t, "otso-fenrir-stainless")
	fenrirGot := compatibleIDs(fenrir)
	wantFenrirPrefix := []string{"lithic_carbon_mountain", "enve_mountain_boost", "sid_d1_100", "sid_d1_110", "fox34_120"}
	if len(fenrirGot) < len(wantFenrirPrefix) || !slices.Equal(fenrirGot[:len(wantFenrirPrefix)], wantFenrirPrefix) {
		t.Errorf("otso-fenrir-stainless compatible forks prefix = %v, want %v", fenrirGot, wantFenrirPrefix)
	}
	if !fenrir.IsListedFork("enve_mountain_boost") {
		t.Error("otso-fenrir-stainless IsListedFork(enve_mountain_boost) = false, want true")
	}
}

// TestForkOptionsResolveLowerCups checks per-fork cups on a ZS44 frame.
func TestForkOptionsResolveLowerCups(t *testing.T) {
	f := mustFrame(t, "surly-krampus")
	sid, _ := forkByID("sid_d1_100")
	for i := range f.Sizes {
		f.Sizes[i].ChartDims.DefaultLowerCup = parts.LowerCupSetup{Standard: parts.LowerCupZS44, StackMm: 4}
	}
	f.Forks = []catalog.Fork{sid}
	want := map[string]parts.LowerCupSetup{
		"surly_krampus_483": {Standard: parts.LowerCupZS44, StackMm: 4},
		"sid_d1_100":        {Standard: parts.LowerCupEC44, StackMm: 12},
	}
	for _, opt := range f.ForkOptions() {
		if w, ok := want[opt.Fork.ID]; ok && opt.LowerCup != w {
			t.Errorf("%s cup = %+v, want %+v", opt.Fork.ID, opt.LowerCup, w)
		}
	}
	if opts, ok := f.LookupFork("surly_krampus_483"); !ok || len(opts) != 1 || opts[0].LowerCup != want["surly_krampus_483"] {
		t.Errorf("LookupFork(surly_krampus_483) = %+v, %v", opts, ok)
	}
	if _, ok := f.LookupFork("rigid_485"); ok {
		t.Error("LookupFork(rigid_485) found a deleted fork")
	}
}
