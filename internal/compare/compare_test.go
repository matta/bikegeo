package compare_test

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

func mustFrame(dims parts.FrameDimensions) parts.Frame {
	f, err := parts.NewFrame(dims)
	if err != nil {
		panic(err)
	}
	return f
}

func rigidForkBuilder(staticA2cMm, rakeMm float64, steerer parts.PhysicalSteerer) func(float64) (parts.PhysicalFork, error) {
	return func(float64) (parts.PhysicalFork, error) {
		return parts.NewRigidFork(staticA2cMm, rakeMm, steerer)
	}
}

func suspensionForkBuilder(staticA2cMm, rakeMm float64, travel parts.ForkTravel, steerer parts.PhysicalSteerer) func(float64) (parts.PhysicalFork, error) {
	return func(sagPct float64) (parts.PhysicalFork, error) {
		return parts.NewSuspensionFork(staticA2cMm, rakeMm, travel, steerer, sagPct)
	}
}

// All fixture values below are copied from the catalog definitions for test isolation.
func fixtureFrames() []compare.Frame {
	ec44 := parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12}
	return []compare.Frame{
		{
			ID: "surly-krampus",
			Sizes: []compare.Size{
				{
					Name: "L",
					Frame: mustFrame(parts.FrameDimensions{
						ReachMm: 448, StackMm: 612, HeadTubeAngleDeg: 69, SeatTubeAngleDeg: 73,
						HeadTubeLengthMm: 110, BbDropMm: 65, ChainstayMm: 435, SeatTubeLengthMm: 470,
						LowerBore: parts.Bore44Pressed, DefaultLowerCup: ec44,
					}),
				},
				{
					Name: "XL",
					Frame: mustFrame(parts.FrameDimensions{
						ReachMm: 470, StackMm: 621, HeadTubeAngleDeg: 69, SeatTubeAngleDeg: 73,
						HeadTubeLengthMm: 120, BbDropMm: 65, ChainstayMm: 435, SeatTubeLengthMm: 521,
						LowerBore: parts.Bore44Pressed, DefaultLowerCup: ec44,
					}),
				},
			},
			Forks: []compare.Fork{
				{ID: "surly_krampus_483", Travel: parts.TravelRigid, Build: rigidForkBuilder(483, 47, parts.PhysicalSteererStraight118)},
				{ID: "fox34_120-534x44", Travel: parts.Travel120, Build: suspensionForkBuilder(534, 44, parts.Travel120, parts.PhysicalSteererTapered)},
				{ID: "fox34_120-534x51", Travel: parts.Travel120, Build: suspensionForkBuilder(534, 51, parts.Travel120, parts.PhysicalSteererTapered)},
			},
		},
		{
			ID: "otso-fenrir-stainless",
			Sizes: []compare.Size{
				{
					Name: "L",
					Frame: mustFrame(parts.FrameDimensions{
						ReachMm: 428, StackMm: 642, HeadTubeAngleDeg: 68.25, SeatTubeAngleDeg: 75.25,
						HeadTubeLengthMm: 140, BbDropMm: 72, ChainstayMm: 450, SeatTubeLengthMm: 490,
						MaxPostInsertionMm: 290, LowerBore: parts.Bore44Pressed, DefaultLowerCup: ec44,
					}),
				},
				{
					Name: "XL",
					Frame: mustFrame(parts.FrameDimensions{
						ReachMm: 441, StackMm: 660, HeadTubeAngleDeg: 68.25, SeatTubeAngleDeg: 75.25,
						HeadTubeLengthMm: 160, BbDropMm: 72, ChainstayMm: 450, SeatTubeLengthMm: 530,
						LowerBore: parts.Bore44Pressed, DefaultLowerCup: ec44,
					}),
				},
			},
			Forks: []compare.Fork{
				{ID: "lithic_carbon_mountain-495x44", Travel: parts.TravelRigid, Build: rigidForkBuilder(495, 44, parts.PhysicalSteererTapered)},
				{ID: "lithic_carbon_mountain-498x51.5", Travel: parts.TravelRigid, Build: rigidForkBuilder(498, 51.5, parts.PhysicalSteererTapered)},
				{ID: "sid_100-506x44", Travel: parts.Travel100, Build: suspensionForkBuilder(506, 44, parts.Travel100, parts.PhysicalSteererTapered)},
				{ID: "sid_100-506x51", Travel: parts.Travel100, Build: suspensionForkBuilder(506, 51, parts.Travel100, parts.PhysicalSteererTapered)},
			},
		},
	}
}

func fixtureStems() []fit.StemOption {
	return []fit.StemOption{
		fixtureStem(60, 0),
		fixtureStem(70, -6),
		fixtureStem(70, 0),
		fixtureStem(70, 6),
		fixtureStem(90, -17),
		fixtureStem(110, -17),
		fixtureStem(120, -30),
		fixtureStem(120, -20),
		fixtureStem(120, -17),
		fixtureStem(120, -10),
	}
}

func persuaderBar() parts.Handlebar {
	bar, err := parts.NewHandlebar(bounds.UnsafeDynamicVector(-195.0*math.Tan(20.0*math.Pi/180.0), 50.0-70.0*math.Tan(4.0*math.Pi/180.0)))
	if err != nil {
		panic(err)
	}
	return bar
}

func fixtureSeatpost() parts.RigidPost {
	post, err := parts.NewRigidPost(350, 100, 250, 12, 30)
	if err != nil {
		panic(err)
	}
	return post
}

func fixtureSaddle() parts.Saddle {
	saddle, err := parts.NewSaddle(parts.SaddleDimensions{
		RailCenterToBrpMm: 32, RailCenterToSitBonesMm: -48, RailToBrpHeightMm: 45,
		SitBonesElevationMm: 10, RailLengthMm: 60,
		NoseXMm: 150, TailXMm: -130,
	})
	if err != nil {
		panic(err)
	}
	return saddle
}

// seatedSag is the sag the fixtures give a fork of each travel.
func seatedSag(travel parts.ForkTravel) float64 {
	switch travel {
	case parts.Travel100, parts.Travel110:
		return 15
	case parts.Travel120:
		return 20
	case parts.Travel130:
		return 25
	case parts.TravelRigid:
	}
	return 0
}

// fixtureSags is the sag setting of the fixture frames' suspension forks.
func fixtureSags() map[string]float64 {
	sags := map[string]float64{}
	for _, frame := range fixtureFrames() {
		for _, fork := range frame.Forks {
			if fork.Travel.IsSuspension() {
				sags[fork.ID] = seatedSag(fork.Travel)
			}
		}
	}
	return sags
}

func fixtureRequest() compare.Request {
	brp := dynPt(-219, 713.1)
	grip := dynPt(481, 726)
	return compare.Request{
		Frames:            fixtureFrames(),
		ForkSagPct:        fixtureSags(),
		Wheels:            assembly.WheelSetup{RadiusMm: 372},
		Seatpost:          fixtureSeatpost(),
		Saddle:            fixtureSaddle(),
		SaddleTopPitchDeg: 0,
		UpperStackMm:      11,
		MaxSpacersMm:      30,

		Stems:        fixtureStems(),
		SpacerStepMm: 5,
		Handlebar:    persuaderBar(),
		GripOval:     standardOval(),
		Target:       mustFitTarget(&brp, &grip, assembly.HandsCoupled),
		TopPerFrame:  0,
		Top:          0,
	}
}

const (
	krampusFrameID = "surly-krampus"
	fenrirFrameID  = "otso-fenrir-stainless"
	krampusForkID  = "surly_krampus_483"
	foxForkID      = "fox34_120-534x44"
	foxFork51ID    = "fox34_120-534x51"
	lithicForkID   = "lithic_carbon_mountain-495x44"
	lithicFork51ID = "lithic_carbon_mountain-498x51.5"
	sidForkID      = "sid_100-506x44"
	sidFork51ID    = "sid_100-506x51"
)

// near reports whether got is within tolerance of want. It is false when either
// value is NaN, so a NaN result fails the check instead of slipping through.
func near(got, want, tolerance float64) bool {
	return math.Abs(got-want) <= tolerance
}

func assertNear(t *testing.T, label string, got, want, tolerance float64) {
	t.Helper()
	if !near(got, want, tolerance) {
		t.Fatalf("%s = %.9f, want %.9f ± %g", label, got, want, tolerance)
	}
}

func TestRankFullFixture(t *testing.T) {
	ranking, err := compare.Rank(fixtureRequest())
	if err != nil {
		t.Fatalf("Rank: %v", err)
	}
	if ranking.RowCount != 14 {
		t.Fatalf("RowCount = %d, want 14", ranking.RowCount)
	}
	if ranking.Evaluated != 980 {
		t.Fatalf("Evaluated = %d, want 980", ranking.Evaluated)
	}
	if len(ranking.Rows) != 14 {
		t.Fatalf("len(Rows) = %d, want 14", len(ranking.Rows))
	}
	for i, row := range ranking.Rows {
		if row.Evaluated != 70 {
			t.Fatalf("row %d Evaluated = %d, want 70", i, row.Evaluated)
		}
		// At BRP (-219, 713.1) with the 12 mm setback post, every row in this
		// fixture hits a rear saddle bound, so every row is StatusRearLimit and
		// rows are ordered monotonically by fit.CompareBuilds.
		if row.Build.Status() != fit.StatusRearLimit {
			t.Fatalf("row %d (%s %s %s) Status = %v, want %v", i, row.FrameID, row.Size, row.ForkID, row.Build.Status(), fit.StatusRearLimit)
		}
		if len(row.Build.RearLimitedBy()) == 0 {
			t.Fatalf("row %d RearLimitedBy empty on StatusRearLimit", i)
		}
		if i > 0 && fit.CompareBuilds(ranking.Rows[i-1].Build, row.Build) > 0 {
			t.Fatalf("rows %d and %d out of build order", i-1, i)
		}
	}
	assertNear(t, "row 0 RailOffsetMm", ranking.Rows[0].Build.Placement().Settings.RailOffsetMm, -15, 1e-9)
	// Smaller fork rake (44 mm vs 51 mm) and Krampus L's shorter head tube / lower
	// stack pitch the frame furthest rearward under the 534 mm Fox 34, minimizing
	// rearward BRP X miss while keeping BRP Y exact.
	if ranking.Rows[0].FrameID != krampusFrameID || ranking.Rows[0].Size != "L" || ranking.Rows[0].ForkID != foxForkID {
		t.Fatalf("row 0 = %s %s %s, want %s L %s", ranking.Rows[0].FrameID, ranking.Rows[0].Size, ranking.Rows[0].ForkID, krampusFrameID, foxForkID)
	}
}

func TestRankAllThreeStatusesOrderCorrectly(t *testing.T) {
	// Choose a BRP target (-205, 713.1) reachable on Krampus L and XL (73° STA)
	// while still rearward of Fenrir's steeper 75.25° seat tube rail stop, and
	// a forward HandGrip target (505, 726) reachable on Krampus XL's 470 mm
	// reach but beyond Krampus L's 448 mm reach with the offered stems.
	req := fixtureRequest()
	brp := dynPt(-205, 713.1)
	grip := dynPt(505, 726)
	req.Target = mustFitTarget(&brp, &grip, assembly.HandsCoupled)

	ranking, err := compare.Rank(req)
	if err != nil {
		t.Fatalf("Rank: %v", err)
	}

	seen := make(map[fit.Status]bool)
	for i, row := range ranking.Rows {
		seen[row.Build.Status()] = true
		if i > 0 && fit.CompareBuilds(ranking.Rows[i-1].Build, row.Build) > 0 {
			t.Fatalf("row %d (%v) ranked behind row %d (%v)", i, row.Build.Status(), i-1, ranking.Rows[i-1].Build.Status())
		}
		switch row.Build.Status() {
		case fit.StatusReached:
			if row.Build.GripR() > fit.MaxNormalizedRadius+1e-9 || len(row.Build.RearLimitedBy()) != 0 {
				t.Errorf("row %d StatusReached has GripR=%v RearLimitedBy=%v", i, row.Build.GripR(), row.Build.RearLimitedBy())
			}
		case fit.StatusHandsOutOfRange:
			if row.Build.GripR() <= fit.MaxNormalizedRadius+1e-9 || len(row.Build.RearLimitedBy()) != 0 {
				t.Errorf("row %d StatusHandsOutOfRange has GripR=%v RearLimitedBy=%v", i, row.Build.GripR(), row.Build.RearLimitedBy())
			}
		case fit.StatusRearLimit, fit.StatusHeightOutOfRange:
			if len(row.Build.RearLimitedBy()) == 0 {
				t.Errorf("row %d %s has empty RearLimitedBy", i, row.Build.Status())
			}
		}
	}
	for _, wantStatus := range []fit.Status{fit.StatusReached, fit.StatusHandsOutOfRange, fit.StatusRearLimit} {
		if !seen[wantStatus] {
			t.Errorf("fixture did not exercise status %q (seen: %v)", wantStatus, seen)
		}
	}
}

func TestRankRowsMatchFitFrontBuilds(t *testing.T) {
	req := fixtureRequest()
	ranking, err := compare.Rank(req)
	if err != nil {
		t.Fatalf("Rank: %v", err)
	}

	frameByID := make(map[string]compare.Frame)
	for _, f := range req.Frames {
		frameByID[f.ID] = f
	}
	frontOpts := fit.FrontOptions{
		Stems:        req.Stems,
		SpacerStepMm: req.SpacerStepMm,
		Handlebar:    req.Handlebar,
	}
	oval := standardOval()

	for i, row := range ranking.Rows {
		f := frameByID[row.FrameID]
		var framePart parts.Frame
		for _, sz := range f.Sizes {
			if sz.Name == row.Size {
				framePart = sz.Frame
				break
			}
		}
		var forkItem compare.Fork
		for _, fk := range f.Forks {
			if fk.ID == row.ForkID {
				forkItem = fk
				break
			}
		}

		fk, err := forkItem.Build(row.SagPct)
		if err != nil {
			t.Fatalf("row %d Build: %v", i, err)
		}
		fs, err := assembly.MateFrameset(framePart, framePart.DefaultLowerCup(), req.UpperStackMm, fk, req.Wheels)
		if err != nil {
			t.Fatalf("row %d MateFrameset: %v", i, err)
		}
		rearDoF, err := assembly.OpenRearCockpit(fs, req.Seatpost, req.Saddle, req.SaddleTopPitchDeg)
		if err != nil {
			t.Fatalf("row %d OpenRearCockpit: %v", i, err)
		}
		targetBRP, _ := req.Target.BRP()
		rear, err := fit.FitRear(rearDoF, targetBRP)
		if err != nil {
			t.Fatalf("row %d FitRear: %v", i, err)
		}
		want, err := fit.FitFrontBuilds(rear, req.Target.Hands(), oval, frontOpts, 1)
		if err != nil {
			t.Fatalf("row %d FitFrontBuilds: %v", i, err)
		}
		if !reflect.DeepEqual(row.Build, want.Builds[0]) {
			t.Fatalf("row %d Build != FitFrontBuilds[0]", i)
		}
		if row.Evaluated != want.Evaluated {
			t.Fatalf("row %d Evaluated = %d, want %d", i, row.Evaluated, want.Evaluated)
		}
	}
}

func TestRankPrunes(t *testing.T) {
	fullReq := fixtureRequest()
	fullRanking, err := compare.Rank(fullReq)
	if err != nil {
		t.Fatalf("full Rank: %v", err)
	}
	all := fullRanking.Rows
	firstFenrir := slices.IndexFunc(all, func(r compare.Row) bool { return r.FrameID == fenrirFrameID })

	cases := []struct {
		name        string
		topPerFrame int
		top         int
		want        []compare.Row
	}{
		{"top_per_frame=1, top=0", 1, 0, []compare.Row{all[0], all[firstFenrir]}},
		{"top_per_frame=0, top=3", 0, 3, all[:3]},
		{"top_per_frame=2, top=3", 2, 3, []compare.Row{all[0], all[1], all[firstFenrir]}},
		{"top_per_frame=1, top=1", 1, 1, all[:1]},
		{"top_per_frame=0, top=100", 0, 100, all},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := fixtureRequest()
			req.TopPerFrame = tc.topPerFrame
			req.Top = tc.top
			ranking, err := compare.Rank(req)
			if err != nil {
				t.Fatalf("Rank: %v", err)
			}
			if ranking.RowCount != 14 {
				t.Fatalf("RowCount = %d, want 14", ranking.RowCount)
			}
			if ranking.Evaluated != 980 {
				t.Fatalf("Evaluated = %d, want 980", ranking.Evaluated)
			}
			if !reflect.DeepEqual(ranking.Rows, tc.want) {
				t.Fatalf("pruned rows mismatch")
			}
		})
	}
}

func TestRankRejectsInvalidRequests(t *testing.T) {
	deepPost, err := parts.NewRigidPost(350, 300, 320, 12, 30)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		mutate func(*compare.Request)
		want   []string
	}{
		{"no frames", func(r *compare.Request) { r.Frames = nil }, []string{"compare needs at least one frame"}},
		{"empty frame ID", func(r *compare.Request) { r.Frames[0].ID = "" }, []string{"frame 0 has an empty ID"}},
		{"duplicate frame", func(r *compare.Request) { r.Frames[1].ID = krampusFrameID }, []string{`duplicate frame "surly-krampus"`}},
		{"no sizes", func(r *compare.Request) { r.Frames[0].Sizes = nil }, []string{`frame "surly-krampus" has no sizes`}},
		{"no forks", func(r *compare.Request) { r.Frames[0].Forks = nil }, []string{`frame "surly-krampus" has no forks`}},
		{"empty size name", func(r *compare.Request) { r.Frames[0].Sizes[1].Name = "" }, []string{`frame "surly-krampus" size 1 has an empty name`}},
		{"duplicate size", func(r *compare.Request) { r.Frames[0].Sizes[1].Name = "L" }, []string{`frame "surly-krampus" has duplicate size "L"`}},
		{"empty fork ID", func(r *compare.Request) { r.Frames[0].Forks[1].ID = "" }, []string{`frame "surly-krampus" fork 1 has an empty ID`}},
		{"duplicate fork", func(r *compare.Request) { r.Frames[0].Forks[1].ID = krampusForkID }, []string{`frame "surly-krampus" has duplicate fork "surly_krampus_483"`}},
		{"missing fork builder", func(r *compare.Request) { r.Frames[0].Forks[0].Build = nil }, []string{"has no fork builder"}},
		{"unsupported travel", func(r *compare.Request) { r.Frames[0].Forks[1].Travel = parts.ForkTravel(115) }, []string{"has unsupported travel 115 mm"}},
		{"no seatpost", func(r *compare.Request) { r.Seatpost = nil }, []string{"compare needs a seatpost"}},
		{"no handlebar", func(r *compare.Request) { r.Handlebar = parts.Handlebar{} }, []string{"compare needs a handlebar"}},
		{"no grip oval", func(r *compare.Request) { r.GripOval = fit.GripOval{} }, []string{"compare needs a grip oval"}},
		{"no BRP", func(r *compare.Request) {
			grip := dynPt(505, 726)
			r.Target = mustFitTarget(nil, &grip, assembly.HandsFixed)
		}, []string{"compare needs a BRP target"}},
		{"no HandGrip", func(r *compare.Request) {
			brp := dynPt(-205, 713.1)
			r.Target = mustFitTarget(&brp, nil, assembly.HandsNone)
		}, []string{"compare needs a HandGrip target"}},
		{"negative top per frame", func(r *compare.Request) { r.TopPerFrame = -1 }, []string{"top per frame must be 0 or more, got -1"}},
		{"negative top", func(r *compare.Request) { r.Top = -1 }, []string{"top must be 0 or more, got -1"}},
		{"seatpost too deep for a size", func(r *compare.Request) {
			r.Seatpost = deepPost
		}, []string{`frame "otso-fenrir-stainless" size "L" fork "lithic_carbon_mountain-495x44" at 0% sag:`}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := fixtureRequest()
			tc.mutate(&req)
			_, err := compare.Rank(req)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			msg := err.Error()
			for _, sub := range tc.want {
				if !strings.Contains(msg, sub) {
					t.Fatalf("error %q does not contain %q", msg, sub)
				}
			}
		})
	}
}

// TestRankRejectsInvalidForkLowerCups checks that MateFrameset's canonical SHIS
// validation rejects every illegal per-fork lower headset cup.
func TestRankRejectsInvalidForkLowerCups(t *testing.T) {
	cup := func(std parts.LowerCupStandard, stack float64) parts.LowerCupSetup {
		return parts.LowerCupSetup{Standard: std, StackMm: stack}
	}
	cases := []struct {
		name     string
		forkIdx  int
		lowerCup parts.LowerCupSetup
		want     string
	}{
		{"bare head tube", 0, cup(parts.LowerCupBareHeadTube, 0), "needs a physical lower cup"},
		{"unknown standard", 0, cup("nope", 4), "unknown or missing lower headset cup standard"},
		{"negative stack", 0, cup(parts.LowerCupZS44, -1), "non-negative"},
		{"NaN stack", 0, cup(parts.LowerCupZS44, math.NaN()), "finite"},
		{"Inf stack", 0, cup(parts.LowerCupZS44, math.Inf(1)), "finite"},
		{"wrong standard for bore", 0, cup(parts.LowerCupEC34, 12), "needs a 34_pressed head tube bore"},
		{"ZS44 with tapered steerer", 1, cup(parts.LowerCupZS44, 4), "does not fit a tapered steerer"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := fixtureRequest()
			req.Frames[0].Forks[tc.forkIdx].LowerCup = tc.lowerCup
			_, err := compare.Rank(req)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestRankUsesForkSag(t *testing.T) {
	req := fixtureRequest()
	req.Frames = req.Frames[:1]
	req.ForkSagPct[foxForkID] = 25
	ranking, err := compare.Rank(req)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]float64{}
	for _, row := range ranking.Rows {
		seen[row.ForkID] = row.SagPct
	}
	if got := seen[foxForkID]; got != 25 {
		t.Errorf("fork set to 25%% sag ranked at %v%%, want 25", got)
	}
	if got := seen[foxFork51ID]; got != 20 {
		t.Errorf("fork set to 20%% sag ranked at %v%%, want 20", got)
	}
}

// A suspension fork without a sag is rejected by name, never placed unsagged.
func TestMissingForkSagIsRejected(t *testing.T) {
	req := fixtureRequest()
	delete(req.ForkSagPct, foxForkID)
	_, err := compare.Rank(req)
	if err == nil || !strings.Contains(err.Error(), foxForkID) || !strings.Contains(err.Error(), "no seated sag") {
		t.Errorf("Rank error = %v, want it to name %s as having no seated sag", err, foxForkID)
	}
	coverage := fixtureCoverageRequest(t)
	delete(coverage.ForkSagPct, foxForkID)
	_, err = compare.CompareCoverage(coverage)
	if err == nil || !strings.Contains(err.Error(), foxForkID) || !strings.Contains(err.Error(), "no seated sag") {
		t.Errorf("CompareCoverage error = %v, want it to name %s as having no seated sag", err, foxForkID)
	}
}

func TestRankUsesForkLowerCup(t *testing.T) {
	req := fixtureRequest()
	req.Frames = req.Frames[:1]
	req.Frames[0].Forks[0].LowerCup = parts.LowerCupSetup{Standard: parts.LowerCupZS44, StackMm: 4}
	req.Frames[0].Forks[1].LowerCup = parts.LowerCupSetup{Standard: parts.LowerCupEC44, StackMm: 12}
	ranking, err := compare.Rank(req)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]float64{}
	for _, row := range ranking.Rows {
		seen[row.ForkID] = row.Build.Placement().Settings.LowerCupMm
	}
	if got := seen[krampusForkID]; got != 4 {
		t.Errorf("straight fork cup stack = %v, want 4", got)
	}
	if got := seen[foxForkID]; got != 12 {
		t.Errorf("tapered fork cup stack = %v, want 12", got)
	}
}

func fixtureStem(lengthMm float64, angleDeg pose.Deg) fit.StemOption {
	part, err := parts.NewStem(40, lengthMm, angleDeg)
	if err != nil {
		panic(err)
	}
	return fit.StemOption{ID: fmt.Sprintf("fixture-%g-%+g", lengthMm, angleDeg), Part: part}
}
