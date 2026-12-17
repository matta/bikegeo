package compare_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
)

// setupKey names one combination: the row, spacer stack, and stem.
type setupKey struct {
	frame, size, fork string
	spacersMm         float64
	stemID            string
}

// visitedSetups collects a copy of every setup VisitSetups gives for req.
func visitedSetups(t *testing.T, req compare.Request) []compare.Setup {
	t.Helper()
	var setups []compare.Setup
	if err := compare.VisitSetups(req, func(s *compare.Setup) { setups = append(setups, *s) }); err != nil {
		t.Fatalf("VisitSetups: %v", err)
	}
	if len(setups) == 0 {
		t.Fatal("VisitSetups visited no setups")
	}
	return setups
}

// setupRequests gives one request per way the fixture's rows can fit: every
// outcome appears in at least one of them.
func setupRequests() map[string]compare.Request {
	withTarget := func(brpX, brpY, gripX, gripY float64) compare.Request {
		req := fixtureRequest()
		brp, grip := dynPt(brpX, brpY), dynPt(gripX, gripY)
		req.Target = mustFitTarget(&brp, &grip, assembly.HandsCoupled)
		return req
	}
	return map[string]compare.Request{
		"every row at a rear limit": fixtureRequest(),
		"reached and hands out":     withTarget(-205, 713.1, 505, 726),
		"height out of range":       withTarget(-205, 1400, 505, 726),
	}
}

func TestVisitSetupsVisitsEveryCombinationOnce(t *testing.T) {
	req := fixtureRequest()
	want := map[setupKey]bool{}
	for _, frame := range req.Frames {
		for _, size := range frame.Sizes {
			for _, fork := range frame.Forks {
				for spacers := 0.0; spacers <= 30; spacers += 5 {
					for _, stem := range req.Stems {
						want[setupKey{frame.ID, size.Name, fork.ID, spacers, stem.ID}] = true
					}
				}
			}
		}
	}
	if len(want) == 0 {
		t.Fatal("the fixture has no combinations")
	}

	for name, req := range setupRequests() {
		t.Run(name, func(t *testing.T) {
			got := map[setupKey]bool{}
			for _, s := range visitedSetups(t, req) {
				key := setupKey{s.FrameID, s.SizeName, s.ForkID, s.SpacersMm, s.Stem.ID}
				if got[key] {
					t.Fatalf("setup %+v visited twice", key)
				}
				got[key] = true
				if !want[key] {
					t.Fatalf("setup %+v is not a combination of the request", key)
				}
			}
			if len(got) != len(want) {
				t.Fatalf("visited %d combinations, want %d", len(got), len(want))
			}
		})
	}
}

// TestVisitSetupsFiguresEqualTheirPlacedBuilds also requires that the requests
// between them produce every outcome.
func TestVisitSetupsFiguresEqualTheirPlacedBuilds(t *testing.T) {
	seen := map[fit.Status]bool{}
	defer func() {
		for _, status := range fit.AllStatuses() {
			if !seen[status] {
				t.Errorf("no setup had status %s", status)
			}
		}
	}()
	for name, req := range setupRequests() {
		t.Run(name, func(t *testing.T) {
			sagByFork := req.ForkSagPct
			for _, setup := range visitedSetups(t, req) {
				seen[setup.Status] = true
				build, err := setup.Place()
				if err != nil {
					t.Fatalf("Place: %v", err)
				}
				placement := build.Placement()
				settings := placement.Settings
				if build.Status() != setup.Status || build.GripMissRatio() != setup.GripMissRatio ||
					build.GripMissDistanceMm() != setup.GripMissDistanceMm ||
					settings.SpacersMm != setup.SpacersMm || build.StemID() != setup.Stem.ID ||
					settings.StemLengthMm != setup.Stem.Part.LengthMm() || settings.StemAngleDeg != setup.Stem.Part.AngleDeg() {
					t.Fatalf("setup %s %s %s %v mm %s: cockpit figures differ from its placed build (%s, R=%v, dist=%v, %v mm, %q, %v mm, %v deg)",
						setup.FrameID, setup.SizeName, setup.ForkID, setup.SpacersMm, setup.Stem.ID,
						build.Status(), build.GripMissRatio(), build.GripMissDistanceMm(), settings.SpacersMm, build.StemID(), settings.StemLengthMm, settings.StemAngleDeg)
				}
				if settings.PostInsertMm != setup.PostInsertMm || placement.Seatpost.ExposedMm != setup.PostExposedMm ||
					settings.RailOffsetMm != setup.RailOffsetMm || settings.RailPitchDeg != setup.RailPitchDeg {
					t.Fatalf("setup %s %s %s: rear position (%v, %v, %v, %v) differs from build's (%v, %v, %v, %v)",
						setup.FrameID, setup.SizeName, setup.ForkID,
						setup.PostInsertMm, setup.PostExposedMm, setup.RailOffsetMm, setup.RailPitchDeg,
						settings.PostInsertMm, placement.Seatpost.ExposedMm, settings.RailOffsetMm, settings.RailPitchDeg)
				}
				if build.RailRoom() != setup.RailRoom || build.InsertionRoom() != setup.InsertionRoom {
					t.Fatalf("setup %s %s %s: joint rooms (%+v, %+v) differ from build's (%+v, %+v)",
						setup.FrameID, setup.SizeName, setup.ForkID,
						setup.RailRoom, setup.InsertionRoom, build.RailRoom(), build.InsertionRoom())
				}
				saddleRoom, hasSaddleRoom := build.SaddleRoom()
				if wantHas := setup.Status != fit.StatusHeightOutOfRange; hasSaddleRoom != wantHas {
					t.Fatalf("setup %s %s %s (%s): build HasSaddleRoom = %v, want %v",
						setup.FrameID, setup.SizeName, setup.ForkID, setup.Status, hasSaddleRoom, wantHas)
				}
				if (hasSaddleRoom && saddleRoom != setup.SaddleRoom) || (!hasSaddleRoom && setup.SaddleRoom != (assembly.SaddleRoom{})) {
					t.Fatalf("setup %s %s %s: saddle room %+v differs from build's (%+v, %v)",
						setup.FrameID, setup.SizeName, setup.ForkID, setup.SaddleRoom, saddleRoom, hasSaddleRoom)
				}
				if placement.Summary != setup.Summary {
					t.Fatalf("setup %s %s %s %v mm %s: summary %+v differs from build's %+v",
						setup.FrameID, setup.SizeName, setup.ForkID, setup.SpacersMm, setup.Stem.ID, setup.Summary, placement.Summary)
				}
				angleMiss, hasAngle := build.BRPAngleMiss()
				heightMiss, hasHeight := build.BRPHeightMiss()
				if (hasAngle && angleMiss != setup.BRPAngleMissDeg) || (!hasAngle && setup.BRPAngleMissDeg != 0) ||
					(hasHeight && heightMiss != setup.BRPHeightMissMm) || (!hasHeight && setup.BRPHeightMissMm != 0) {
					t.Fatalf("setup %s %s %s: misses (%v deg, %v mm) differ from build's (%v, %v; %v, %v)",
						setup.FrameID, setup.SizeName, setup.ForkID, setup.BRPAngleMissDeg, setup.BRPHeightMissMm,
						angleMiss, hasAngle, heightMiss, hasHeight)
				}
				if want := sagByFork[setup.ForkID]; setup.SagPercent != want || settings.SagPct != want {
					t.Fatalf("setup %s sag = %v (build %v), want %v", setup.ForkID, setup.SagPercent, settings.SagPct, want)
				}
			}
		})
	}
}

func TestSetupPlaceNeedsAGeometricSetup(t *testing.T) {
	defer func() {
		got, _ := recover().(string)
		if !strings.Contains(got, "hand-written") {
			t.Fatalf("Place on a hand-written setup panicked with %v, want a message saying so", got)
		}
	}()
	handWritten := compare.Setup{FrameID: "f", Stem: fit.StemOption{ID: "s"}}
	_, _ = handWritten.Place()
}

func TestVisitSetupsErrorsNameTheFailingRow(t *testing.T) {
	// The first row to fail is Fenrir L on the SID 100 at 506x51, after every
	// Krampus row and Fenrir L's first three forks.
	missingSag := fixtureRequest()
	delete(missingSag.ForkSagPct, sidFork51ID)

	brokenFork := fixtureRequest()
	brokenFork.Frames[1].Forks[3].Build = func(float64) (parts.PhysicalFork, error) {
		return nil, errors.New("fork cannot be built")
	}

	tooManyStacks := fixtureRequest()
	tooManyStacks.SpacerStepMm = 1e-6

	fenrirRow := []string{`frame "` + fenrirFrameID + `" size "L" fork "` + sidFork51ID + `"`}
	cases := []struct {
		name       string
		req        compare.Request
		want       []string
		wantVisits bool // whether rows before the failing one were visited
	}{
		{"suspension fork without a sag", missingSag, append(fenrirRow, "no seated sag"), true},
		{"fork that cannot be built", brokenFork, append(fenrirRow, "fork cannot be built"), true},
		{"more spacer stacks than fitting allows", tooManyStacks, []string{`frame "` + krampusFrameID + `" size "L" fork "` + krampusForkID + `"`, "stacks"}, false},
		{"request without a seatpost", func() compare.Request { r := fixtureRequest(); r.Seatpost = nil; return r }(), []string{"compare needs a seatpost"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			visits := 0
			err := compare.VisitSetups(tc.req, func(*compare.Setup) { visits++ })
			if err == nil {
				t.Fatal("want an error")
			}
			for _, want := range tc.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not contain %q", err, want)
				}
			}
			if (visits > 0) != tc.wantVisits {
				t.Errorf("visited %d setups before the error, want some: %v", visits, tc.wantVisits)
			}
		})
	}
}

// A setup reports the lower cup its frameset was mated with: the fork's own
// when it names one, otherwise the frame's default.
func TestVisitSetupsReportsTheMatedLowerCup(t *testing.T) {
	req := fixtureRequest()
	req.Frames = req.Frames[:1]
	zs44 := parts.LowerCupSetup{Standard: parts.LowerCupZS44, StackMm: 4}
	ec44 := parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12}
	req.Frames[0].Forks[0].LowerCup = zs44
	req.Frames[0].Forks[1].LowerCup = ec44
	// Both sizes share one default cup.
	want := map[string]parts.LowerCupSetup{krampusForkID: zs44, foxForkID: ec44, foxFork51ID: req.Frames[0].Sizes[0].Frame.DefaultLowerCup()}

	seen := map[string]bool{}
	for _, setup := range visitedSetups(t, req) {
		seen[setup.ForkID] = true
		if setup.LowerCup != want[setup.ForkID] {
			t.Fatalf("setup %s lower cup = %+v, want %+v", setup.ForkID, setup.LowerCup, want[setup.ForkID])
		}
		build, err := setup.Place()
		if err != nil {
			t.Fatalf("Place: %v", err)
		}
		if got := build.Placement().Settings.LowerCupMm; got != setup.LowerCup.StackMm {
			t.Fatalf("setup %s placed on a %v mm cup, want its %v mm", setup.ForkID, got, setup.LowerCup.StackMm)
		}
	}
	if len(seen) != len(want) {
		t.Fatalf("visited forks %v, want %d forks", seen, len(want))
	}
}
