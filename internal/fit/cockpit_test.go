package fit_test

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/pose"
)

// cockpitCase is one rear and HandGrip target, chosen to produce one outcome.
type cockpitCase struct {
	name  string
	rear  fit.RearSetup
	hands assembly.HandRelation
	want  fit.Status
}

// cockpitCases builds a rear for each outcome on fx's frameset: a BRP target
// the saddle reaches, one held off by a seatpost limit, one above any seatpost
// position, and a rear with no BRP target.
func cockpitCases(t *testing.T, fx fixture) []cockpitCase {
	t.Helper()
	seated, err := fx.rear.Clamp(180, 0)
	if err != nil {
		t.Fatalf("Clamp: %v", err)
	}
	reachable := seated.DynamicSaddle().BRP.Origin()
	// A grip target exactly where one stem on 10 mm of spacers puts HandGrip is
	// inside the oval for that pair and outside it for the pairs far from it.
	probeBuild, err := seated.AttachFront(10, fx.stems[2].Part, fx.handlebar)
	if err != nil {
		t.Fatalf("AttachFront: %v", err)
	}
	nearGrip := probeBuild.DynamicHandlebar().HandGrip.Origin()
	farGrip := dynPt(nearGrip.X()+400, nearGrip.Y()+400)

	var cases []cockpitCase
	add := func(name string, brp *pose.Point, grip pose.Point, want fit.Status) {
		t.Helper()
		if brp == nil {
			cases = append(cases, cockpitCase{name, fit.FixedRear(seated), assembly.FixedHands(grip), want})
			return
		}
		rear, err := fit.FitRear(fx.rear, *brp)
		if err != nil {
			t.Fatalf("%s: FitRear: %v", name, err)
		}
		cases = append(cases, cockpitCase{name, rear, assembly.CoupledToBRP(*brp, grip), want})
	}
	farBack := dynPt(reachable.X()-60, reachable.Y())
	tooHigh := dynPt(reachable.X(), reachable.Y()+300)
	add("reached rear, hands in range", &reachable, nearGrip, fit.StatusReached)
	add("reached rear, hands out of range", &reachable, farGrip, fit.StatusHandsOutOfRange)
	add("rear limit", &farBack, nearGrip, fit.StatusRearLimit)
	add("height out of range", &tooHigh, nearGrip, fit.StatusHeightOutOfRange)
	add("no BRP target", nil, nearGrip, fit.StatusReached)
	return cases
}

func visitAll(t *testing.T, rear fit.RearSetup, hands assembly.HandRelation, front fit.FrontOptions) []fit.Cockpit {
	t.Helper()
	var visited []fit.Cockpit
	if err := rear.VisitCockpits(hands, standardOval(), front, func(c fit.Cockpit) { visited = append(visited, c) }); err != nil {
		t.Fatalf("VisitCockpits: %v", err)
	}
	return visited
}

func TestVisitCockpitsVisitsEveryCombinationOnce(t *testing.T) {
	fx := newFixture(t, 20)
	front := fit.FrontOptions{Stems: fx.stems, SpacerStepMm: 5, Handlebar: fx.handlebar}
	type combination struct {
		spacersMm float64
		stemID    string
	}
	want := map[combination]bool{}
	for _, spacers := range []float64{0, 5, 10, 15, 20} {
		for _, stem := range fx.stems {
			want[combination{spacers, stem.ID}] = true
		}
	}
	cases := cockpitCases(t, fx)
	if len(cases) == 0 {
		t.Fatal("no cases")
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := map[combination]bool{}
			for _, c := range visitAll(t, tc.rear, tc.hands, front) {
				key := combination{c.SpacersMm, c.Stem.ID}
				if got[key] {
					t.Fatalf("combination %+v visited twice", key)
				}
				got[key] = true
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("visited %d combinations, want exactly the %d stacks times stems", len(got), len(want))
			}
		})
	}
}

func TestVisitCockpitsReportsEachOutcome(t *testing.T) {
	fx := newFixture(t, 20)
	front := fit.FrontOptions{Stems: fx.stems, SpacerStepMm: 5, Handlebar: fx.handlebar}
	seen := map[fit.Status]bool{}
	for _, tc := range cockpitCases(t, fx) {
		visited := visitAll(t, tc.rear, tc.hands, front)
		if len(visited) == 0 {
			t.Fatalf("%s: nothing visited", tc.name)
		}
		for _, c := range visited {
			seen[c.Status] = true
			// The hands decide a reached rear's status pair by pair.
			handsDecide := tc.want == fit.StatusReached && c.Status == fit.StatusHandsOutOfRange
			if c.Status != tc.want && !handsDecide {
				t.Errorf("%s: %v mm %s status = %s, want %s", tc.name, c.SpacersMm, c.Stem.ID, c.Status, tc.want)
			}
		}
	}
	for _, status := range fit.AllStatuses() {
		if !seen[status] {
			t.Errorf("no visited cockpit had status %s", status)
		}
	}
}

func TestVisitedCockpitsEqualTheirPlacedBuildsAndFitFrontBuilds(t *testing.T) {
	fx := newFixture(t, 20)
	front := fit.FrontOptions{Stems: fx.stems, SpacerStepMm: 5, Handlebar: fx.handlebar}
	oval := standardOval()
	for _, tc := range cockpitCases(t, fx) {
		t.Run(tc.name, func(t *testing.T) {
			visited := visitAll(t, tc.rear, tc.hands, front)
			all, err := fit.FitFrontBuilds(tc.rear, tc.hands, oval, front, len(visited))
			if err != nil {
				t.Fatalf("FitFrontBuilds: %v", err)
			}
			if len(all.Builds) != len(visited) {
				t.Fatalf("FitFrontBuilds kept %d builds, want %d", len(all.Builds), len(visited))
			}
			for _, c := range visited {
				placed, err := tc.rear.PlaceCockpit(tc.hands, oval, front.Handlebar, c.SpacersMm, c.Stem)
				if err != nil {
					t.Fatalf("PlaceCockpit: %v", err)
				}
				if placed.Status() != c.Status || placed.GripMissRatio() != c.GripMissRatio ||
					placed.Placement().Settings.SpacersMm != c.SpacersMm || placed.StemID() != c.Stem.ID {
					t.Errorf("%v mm %s: cockpit (%s, R=%v) differs from its placed build (%s, R=%v, stem %q)",
						c.SpacersMm, c.Stem.ID, c.Status, c.GripMissRatio, placed.Status(), placed.GripMissRatio(), placed.StemID())
				}
				index := slices.IndexFunc(all.Builds, func(b fit.Build) bool {
					return b.StemID() == c.Stem.ID && b.Placement().Settings.SpacersMm == c.SpacersMm
				})
				if index < 0 {
					t.Fatalf("FitFrontBuilds has no build for %v mm %s", c.SpacersMm, c.Stem.ID)
				}
				if !reflect.DeepEqual(placed, all.Builds[index]) {
					t.Errorf("%v mm %s: PlaceCockpit differs from FitFrontBuilds' build", c.SpacersMm, c.Stem.ID)
				}
			}
		})
	}
}

func TestVisitCockpitsRejectsWhatFitFrontBuildsRejects(t *testing.T) {
	fx := newFixture(t, 30)
	seated, err := fx.rear.Clamp(180, 0)
	if err != nil {
		t.Fatalf("Clamp: %v", err)
	}
	rear := fit.FixedRear(seated)
	valid := func() fit.FrontOptions {
		return fit.FrontOptions{Stems: fx.stems, SpacerStepMm: 5, Handlebar: fx.handlebar}
	}
	visit := func(hands assembly.HandRelation, front fit.FrontOptions) error {
		return rear.VisitCockpits(hands, standardOval(), front, func(fit.Cockpit) {})
	}
	if err := visit(assembly.FixedHands(dynPt(460, 740)), valid()); err != nil {
		t.Fatalf("valid input: %v", err)
	}

	var inputErr *bounds.InputError
	if err := visit(assembly.FixedHands(dynPt(math.NaN(), 740)), valid()); !errors.As(err, &inputErr) || inputErr.Field != bounds.InputFitTargetGrip {
		t.Errorf("NaN grip target error = %v, want InputFitTargetGrip", err)
	}
	for _, tc := range []struct {
		name   string
		mutate func(*fit.FrontOptions)
	}{
		{"empty stems", func(o *fit.FrontOptions) { o.Stems = nil }},
		{"invalid stem", func(o *fit.FrontOptions) { o.Stems = []fit.StemOption{{ID: "invalid"}} }},
		{"missing stem ID", func(o *fit.FrontOptions) { o.Stems = []fit.StemOption{{Part: fx.stems[0].Part}} }},
		{"duplicate stems", func(o *fit.FrontOptions) { o.Stems = []fit.StemOption{fx.stems[0], fx.stems[0]} }},
		{"zero spacer step", func(o *fit.FrontOptions) { o.SpacerStepMm = 0 }},
		{"negative spacer step", func(o *fit.FrontOptions) { o.SpacerStepMm = -1 }},
		{"Inf spacer step", func(o *fit.FrontOptions) { o.SpacerStepMm = math.Inf(1) }},
		{"more stacks than the cap", func(o *fit.FrontOptions) { o.SpacerStepMm = 1e-6 }},
	} {
		front := valid()
		tc.mutate(&front)
		if err := visit(assembly.FixedHands(dynPt(460, 740)), front); err == nil {
			t.Errorf("%s: want an error", tc.name)
		}
	}
}
