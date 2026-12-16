package compare_test

import (
	"fmt"
	"math"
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

func TestVisitSetupsRejectsInvalidRequests(t *testing.T) {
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
		{"seatpost too deep for a size", func(r *compare.Request) {
			r.Seatpost = deepPost
		}, []string{`frame "otso-fenrir-stainless" size "L" fork "lithic_carbon_mountain-495x44" at 0% sag:`}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := fixtureRequest()
			tc.mutate(&req)
			err := compare.VisitSetups(req, func(*compare.Setup) {})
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

// TestVisitSetupsRejectsInvalidForkLowerCups checks that MateFrameset's canonical SHIS
// validation rejects every illegal per-fork lower headset cup.
func TestVisitSetupsRejectsInvalidForkLowerCups(t *testing.T) {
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
			err := compare.VisitSetups(req, func(*compare.Setup) {})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestVisitSetupsUsesForkSag(t *testing.T) {
	req := fixtureRequest()
	req.Frames = req.Frames[:1]
	req.ForkSagPct[foxForkID] = 25
	seen := map[string]float64{}
	for _, setup := range visitedSetups(t, req) {
		seen[setup.ForkID] = setup.SagPercent
	}
	if got := seen[foxForkID]; got != 25 {
		t.Errorf("fork set to 25%% sag visited at %v%%, want 25", got)
	}
	if got := seen[foxFork51ID]; got != 20 {
		t.Errorf("fork set to 20%% sag visited at %v%%, want 20", got)
	}
}

// A suspension fork without a sag is rejected by name, never placed unsagged.
func TestMissingForkSagIsRejected(t *testing.T) {
	req := fixtureRequest()
	delete(req.ForkSagPct, foxForkID)
	err := compare.VisitSetups(req, func(*compare.Setup) {})
	if err == nil || !strings.Contains(err.Error(), foxForkID) || !strings.Contains(err.Error(), "no seated sag") {
		t.Errorf("VisitSetups error = %v, want it to name %s as having no seated sag", err, foxForkID)
	}
	coverage := fixtureCoverageRequest(t)
	delete(coverage.ForkSagPct, foxForkID)
	_, err = compare.CompareCoverage(coverage)
	if err == nil || !strings.Contains(err.Error(), foxForkID) || !strings.Contains(err.Error(), "no seated sag") {
		t.Errorf("CompareCoverage error = %v, want it to name %s as having no seated sag", err, foxForkID)
	}
}

func fixtureStem(lengthMm float64, angleDeg pose.Deg) fit.StemOption {
	part, err := parts.NewStem(40, lengthMm, angleDeg)
	if err != nil {
		panic(err)
	}
	return fit.StemOption{ID: fmt.Sprintf("fixture-%g-%+g", lengthMm, angleDeg), Part: part}
}
