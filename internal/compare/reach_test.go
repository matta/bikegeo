package compare_test

import (
	"math"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// parityCase is one frameset and cockpit for checking FramesetReach against
// fitting and placement.
type parityCase struct {
	name     string
	frameset *assembly.Frameset
	setup    compare.CockpitSetup
}

func mustFrameset(t *testing.T, frame parts.Frame, build func(float64) (parts.PhysicalFork, error), travel parts.ForkTravel, maxSpacersMm float64) *assembly.Frameset {
	t.Helper()
	fork, err := build(travel.SeatedSagPct())
	if err != nil {
		t.Fatal(err)
	}
	fs, err := assembly.MateFrameset(frame, frame.DefaultLowerCup(), 11, fork, assembly.WheelSetup{RadiusMm: 372})
	if err != nil {
		t.Fatal(err)
	}
	if maxSpacersMm != parts.DefaultMaxSpacersMm {
		if fs, err = fs.WithMaxSpacers(maxSpacersMm); err != nil {
			t.Fatal(err)
		}
	}
	return fs
}

// parityCases cover a rigid fork and two sagged suspension forks, a rigid and
// a linkage seatpost, level and +5° rails, and spacer limits that the 1 mm
// step divides, does not divide, and that allow no spacers.
func parityCases(t *testing.T) []parityCase {
	frames := fixtureFrames()
	krampus, fenrir := frames[0], frames[1]
	setup := func(post parts.Seatpost, pitch pose.Deg) compare.CockpitSetup {
		return compare.CockpitSetup{
			Seatpost: post, Saddle: fixtureSaddle(), DynamicRailPitch: pitch,
			StemClampHeightMm: 40, Stems: fixtureStems(), SpacerStepMm: 1, Handlebar: persuaderBar(),
		}
	}
	linkage := measurements.FenrirSeatpost()
	return []parityCase{
		{"Krampus L rigid fork, rigid post, level rails", mustFrameset(t, krampus.Sizes[0].Frame, krampus.Forks[0].Build, parts.TravelRigid, 30), setup(fixtureSeatpost(), 0)},
		{"Fenrir L sagged SID, linkage post, +5° rails, 27.5 mm spacers", mustFrameset(t, fenrir.Sizes[0].Frame, fenrir.Forks[2].Build, parts.Travel100, 27.5), setup(linkage, 5)},
		{"Krampus XL sagged Fox, linkage post, +5° rails, no spacers", mustFrameset(t, krampus.Sizes[1].Frame, krampus.Forks[1].Build, parts.Travel120, 0), setup(linkage, 5)},
	}
}

// oracle decides fits the slow way: the saddle with RearCockpitDoF.FitToBRP,
// and the hands by placing every stem on every spacer stack evaluated by
// fit.FitFrontBuilds and measuring with fit.DefaultGripOval.Contains.
type oracle struct {
	rear  *assembly.RearCockpitDoF
	sheet assembly.Planar2DoF
	grips []pose.Point // every stem on every stack
}

func newOracle(t *testing.T, c parityCase, reach compare.FramesetReach) oracle {
	t.Helper()
	rear, err := assembly.OpenRearCockpit(c.frameset, c.setup.Seatpost, c.setup.Saddle, c.setup.DynamicRailPitch)
	if err != nil {
		t.Fatal(err)
	}
	sheet := rear.Planar2DoF()
	seated, err := rear.Clamp(sheet.AxisA.Probe, sheet.AxisB.Probe)
	if err != nil {
		t.Fatal(err)
	}
	// Derive the expected spacer stacks directly from fit.FitFrontBuilds rather
	// than restating the ladder rule in the test.
	ladder, err := fit.NewSpacerLadder(c.frameset.Steerer().AllowedSpacers().Max(), c.setup.SpacerStepMm)
	if err != nil {
		t.Fatal(err)
	}
	ranking, err := fit.FitFrontBuilds(
		fit.FixedRear(seated),
		bounds.UnsafeDynamicPoint(500, 750),
		fit.DefaultGripOval(),
		fit.FrontOptions{
			StemClampHeightMm: c.setup.StemClampHeightMm,
			Stems:             c.setup.Stems[:1],
			SpacerStepMm:      c.setup.SpacerStepMm,
			Handlebar:         c.setup.Handlebar,
		},
		ladder.Count(),
	)
	if err != nil {
		t.Fatal(err)
	}
	stacks := make([]float64, len(ranking.Builds))
	for i, b := range ranking.Builds {
		stacks[i] = b.Placement().Settings.SpacersMm
	}
	slices.Sort(stacks)
	if got := reach.SpacerStacks(); !slices.Equal(got, stacks) {
		t.Fatalf("SpacerStacks = %v, want fit.FitFrontBuilds stacks %v", got, stacks)
	}
	o := oracle{rear: rear, sheet: sheet}
	for i, spec := range c.setup.Stems {
		stem, err := parts.NewStem(c.setup.StemClampHeightMm, spec.LengthMm, spec.AngleDeg)
		if err != nil {
			t.Fatal(err)
		}
		for _, spacers := range stacks {
			build, err := seated.AttachFront(spacers, stem, c.setup.Handlebar)
			if err != nil {
				t.Fatal(err)
			}
			grip := build.DynamicHandlebar().HandGrip.Origin()
			if model := reach.GripAt(i, spacers); model.DistanceTo(grip) > 1e-9 {
				t.Fatalf("stem %d on %v mm: linear model grip (%v, %v), AttachFront (%v, %v)", i, spacers, model.X(), model.Y(), grip.X(), grip.Y())
			}
			o.grips = append(o.grips, grip)
		}
	}
	return o
}

func (o oracle) saddleReachable(t *testing.T, brp pose.Point) bool {
	t.Helper()
	_, limited, err := o.rear.FitToBRP(brp)
	if err != nil {
		t.Fatalf("FitToBRP(%v, %v): %v", brp.X(), brp.Y(), err)
	}
	return limited == nil
}

func (o oracle) handReachable(grip pose.Point) bool {
	oval := fit.DefaultGripOval()
	for _, placed := range o.grips {
		if oval.Contains(grip, placed) {
			return true
		}
	}
	return false
}

func dynamicAxes() (forward, up pose.Heading) {
	return bounds.WorldHeading(bounds.DynamicWorld, 0), bounds.WorldHeading(bounds.DynamicWorld, 90)
}

// TestFramesetReachSaddleParity checks SaddleReachable against FitToBRP on a
// 1 mm grid over and around the reachable parallelogram, and at points 1e-6 mm
// inside and outside each corner along both travel directions.
func TestFramesetReachSaddleParity(t *testing.T) {
	for _, c := range parityCases(t) {
		t.Run(c.name, func(t *testing.T) {
			reach, err := compare.NewFramesetReach(c.frameset, c.setup)
			if err != nil {
				t.Fatal(err)
			}
			o := newOracle(t, c, reach)
			a, b := o.sheet.AxisA, o.sheet.AxisB
			travelA := [2]float64{a.Range.Min() - a.Probe, a.Range.Max() - a.Probe}
			travelB := [2]float64{b.Range.Min() - b.Probe, b.Range.Max() - b.Probe}
			var probes []pose.Point
			minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
			for _, ta := range travelA {
				for _, tb := range travelB {
					corner := o.sheet.Origin.Add(pose.Along(a.Heading, ta)).Add(pose.Along(b.Heading, tb))
					minX, maxX = min(minX, corner.X()), max(maxX, corner.X())
					minY, maxY = min(minY, corner.Y()), max(maxY, corner.Y())
					for _, nudgeA := range []float64{-1e-6, 0, 1e-6} {
						for _, nudgeB := range []float64{-1e-6, 0, 1e-6} {
							probes = append(probes, corner.Add(pose.Along(a.Heading, nudgeA)).Add(pose.Along(b.Heading, nudgeB)))
						}
					}
				}
			}
			forward, up := dynamicAxes()
			origin := o.sheet.Origin
			for x := math.Floor(minX) - 5; x <= maxX+5; x++ {
				for y := math.Floor(minY) - 5; y <= maxY+5; y++ {
					probes = append(probes, origin.Add(pose.Along(forward, x-origin.X())).Add(pose.Along(up, y-origin.Y())))
				}
			}
			reachable := 0
			for _, p := range probes {
				want := o.saddleReachable(t, p)
				if got := reach.SaddleReachable(p); got != want {
					t.Fatalf("SaddleReachable(%v, %v) = %v, FitToBRP says %v", p.X(), p.Y(), got, want)
				}
				if want {
					reachable++
				}
			}
			if reachable == 0 || reachable == len(probes) {
				t.Fatalf("%d of %d probes reachable; want a mix", reachable, len(probes))
			}
		})
	}
}

// TestFramesetReachHandParity checks HandReachable against every placed stem
// and spacer stack on a 2 mm grid around the placed grips, and at 16 points
// around each placed grip's fit oval, 1e-6 of the oval's size inside and
// outside its edge.
func TestFramesetReachHandParity(t *testing.T) {
	ovalMajor := bounds.WorldHeading(bounds.DynamicWorld, fit.DefaultGripOval().MajorAxisHeadingDeg())
	for _, c := range parityCases(t) {
		t.Run(c.name, func(t *testing.T) {
			reach, err := compare.NewFramesetReach(c.frameset, c.setup)
			if err != nil {
				t.Fatal(err)
			}
			o := newOracle(t, c, reach)
			var probes []pose.Point
			minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
			for _, grip := range o.grips {
				minX, maxX = min(minX, grip.X()), max(maxX, grip.X())
				minY, maxY = min(minY, grip.Y()), max(maxY, grip.Y())
				for _, scale := range []float64{1 - 1e-6, 1 + 1e-6} {
					for step := range 16 {
						angle := float64(step) * math.Pi / 8
						onEdge := pose.Along(ovalMajor, 20*scale*math.Cos(angle)).Add(pose.Along(ovalMajor.Turn(90), 10*scale*math.Sin(angle)))
						probes = append(probes, grip.Add(onEdge))
					}
				}
			}
			forward, up := dynamicAxes()
			origin := o.grips[0]
			for x := math.Floor(minX) - 25; x <= maxX+25; x += 2 {
				for y := math.Floor(minY) - 25; y <= maxY+25; y += 2 {
					probes = append(probes, origin.Add(pose.Along(forward, x-origin.X())).Add(pose.Along(up, y-origin.Y())))
				}
			}
			passing := 0
			for _, p := range probes {
				want := o.handReachable(p)
				if got := reach.HandReachable(p); got != want {
					t.Fatalf("HandReachable(%v, %v) = %v, placement says %v", p.X(), p.Y(), got, want)
				}
				if want {
					passing++
				}
			}
			if passing == 0 || passing == len(probes) {
				t.Fatalf("%d of %d probes pass; want a mix", passing, len(probes))
			}
		})
	}
}

// TestFramesetReachCoverParity counts each scenario's passing fits the slow
// way, placing every neighborhood fit from its polar definition and asking
// the oracle, and checks Cover's counts and nominal saddle map against it.
// The scenarios center on a reachable saddle setting and a placed grip, and
// spread over a 3 mm box, so passing and failing fits both occur.
func TestFramesetReachCoverParity(t *testing.T) {
	n := mustNeighborhood(t, compare.DefaultNeighborhoodSpec(0.5, 5))
	bb := bounds.WorldOriginPose(bounds.DynamicWorld, 0).Origin()
	for _, c := range parityCases(t) {
		t.Run(c.name, func(t *testing.T) {
			reach, err := compare.NewFramesetReach(c.frameset, c.setup)
			if err != nil {
				t.Fatal(err)
			}
			o := newOracle(t, c, reach)
			a, b := o.sheet.AxisA, o.sheet.AxisB
			brp := o.sheet.Origin.Add(pose.Along(a.Heading, (a.Range.Min()+a.Range.Max())/2-a.Probe)).Add(pose.Along(b.Heading, -b.Probe))
			grip := o.grips[len(o.grips)/2]
			scenarios, err := compare.TargetBoxScenarios(assembly.FitTarget{BRP: &brp, HandGrip: &grip},
				compare.TargetUncertainty{BrpXMm: 3, BrpYMm: 3, GripXMm: 3, GripYMm: 3})
			if err != nil {
				t.Fatal(err)
			}
			scenarios = scenarios[:9] // nominal and the 1σ single-coordinate shifts
			coverage, err := reach.Cover(n, scenarios)
			if err != nil {
				t.Fatal(err)
			}
			for s, scenario := range scenarios {
				saddleHeading, saddleDistance := bb.AngleTo(*scenario.BRP), bb.DistanceTo(*scenario.BRP)
				handHeading, handDistance := scenario.BRP.AngleTo(*scenario.HandGrip), scenario.BRP.DistanceTo(*scenario.HandGrip)
				passed := 0
				for i, sa := range n.SaddleAngles() {
					for j, sd := range n.SaddleDistances() {
						fitBrp := bb.Add(pose.Along(saddleHeading.Turn(sa), saddleDistance+sd))
						saddleOK := o.saddleReachable(t, fitBrp)
						cellPassed := 0
						for _, hd := range n.HandDistances() {
							for _, ha := range n.HandAngles() {
								fitGrip := fitBrp.Add(pose.Along(handHeading.Turn(ha), handDistance+hd))
								if saddleOK && o.handReachable(fitGrip) {
									cellPassed++
								}
							}
						}
						passed += cellPassed
						if s == 0 {
							cell := coverage.SaddleMap.Cells[i][j]
							if cell.PassingHands != cellPassed || cell.SaddleReachable != saddleOK || cell.BRP.DistanceTo(fitBrp) > 1e-9 {
								t.Fatalf("nominal cell (%v°, %v mm) = %+v, want %d passing, reachable %v", sa, sd, cell, cellPassed, saddleOK)
							}
						}
					}
				}
				if got := coverage.ScenarioPassed[s]; got != passed {
					t.Fatalf("scenario %d: Cover passed %d fits, oracle %d", s, got, passed)
				}
				if s == 0 && (passed == 0 || passed == n.FitCount()) {
					t.Fatalf("nominal scenario passes %d of %d fits; want a mix", passed, n.FitCount())
				}
			}
		})
	}
}

func TestNewFramesetReachRejects(t *testing.T) {
	c := parityCases(t)[0]
	for _, tc := range []struct {
		name   string
		change func(*compare.CockpitSetup)
		want   string
	}{
		{"no seatpost", func(s *compare.CockpitSetup) { s.Seatpost = nil }, "needs a seatpost"},
		{"no saddle", func(s *compare.CockpitSetup) { s.Saddle = parts.Saddle{} }, "needs a saddle"},
		{"no handlebar", func(s *compare.CockpitSetup) { s.Handlebar = parts.Handlebar{} }, "needs a handlebar"},
		{"zero clamp height", func(s *compare.CockpitSetup) { s.StemClampHeightMm = 0 }, "clamp height"},
		{"NaN clamp height", func(s *compare.CockpitSetup) { s.StemClampHeightMm = math.NaN() }, "clamp height"},
		{"zero spacer step", func(s *compare.CockpitSetup) { s.SpacerStepMm = 0 }, "spacer step"},
		{"infinite spacer step", func(s *compare.CockpitSetup) { s.SpacerStepMm = math.Inf(1) }, "spacer step"},
		{"no stems", func(s *compare.CockpitSetup) { s.Stems = nil }, "at least one stem"},
		{"zero stem length", func(s *compare.CockpitSetup) { s.Stems = []fit.StemOption{{LengthMm: 0}} }, "stem 0"},
		{"NaN stem angle", func(s *compare.CockpitSetup) {
			s.Stems = []fit.StemOption{{LengthMm: 90, AngleDeg: pose.Deg(math.NaN())}}
		}, "stem 0"},
		{"spacer step too fine to count", func(s *compare.CockpitSetup) { s.SpacerStepMm = 1e-300 }, "spacer step"},
		{"duplicate stem", func(s *compare.CockpitSetup) {
			s.Stems = []fit.StemOption{{LengthMm: 90, AngleDeg: -6}, {LengthMm: 90, AngleDeg: -6}}
		}, "stem 1 duplicates"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setup := c.setup
			tc.change(&setup)
			_, err := compare.NewFramesetReach(c.frameset, setup)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("NewFramesetReach error = %v, want one containing %q", err, tc.want)
			}
		})
	}
}

func TestFramesetReachCoverRejects(t *testing.T) {
	c := parityCases(t)[0]
	reach, err := compare.NewFramesetReach(c.frameset, c.setup)
	if err != nil {
		t.Fatal(err)
	}
	n := mustNeighborhood(t, compare.DefaultNeighborhoodSpec(0.5, 5))
	if _, err := reach.Cover(n, nil); err == nil || !strings.Contains(err.Error(), "at least one target scenario") {
		t.Errorf("Cover with no scenarios: error = %v", err)
	}
	if _, err := reach.Cover(compare.FitNeighborhood{}, []assembly.FitTarget{dynTarget(-200, 700, 450, 750)}); err == nil || !strings.Contains(err.Error(), "needs a fit neighborhood") {
		t.Errorf("Cover with no neighborhood: error = %v", err)
	}
	collapsed := dynTarget(-200, 700, -197, 700) // HandGrip 3 mm from BRP, under the −10 mm hand offset
	if _, err := reach.Cover(n, []assembly.FitTarget{dynTarget(-200, 700, 450, 750), collapsed}); err == nil || !strings.Contains(err.Error(), "target scenario 1: BRP to HandGrip distance") {
		t.Errorf("Cover with a collapsing scenario: error = %v", err)
	}
}

// TestFramesetReachFineSpacerStep checks that a micrometer spacer step, 30
// million stacks on the 30 mm steerer, costs no memory per stack: the reach
// finds stacks from their index. Holding the stacks as float64 values would
// allocate 240 MB.
func TestFramesetReachFineSpacerStep(t *testing.T) {
	c := parityCases(t)[0]
	c.setup.SpacerStepMm = 1e-6
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	reach, err := compare.NewFramesetReach(c.frameset, c.setup)
	runtime.ReadMemStats(&after)
	if err != nil {
		t.Fatal(err)
	}
	if allocated := after.TotalAlloc - before.TotalAlloc; allocated > 16<<20 {
		t.Fatalf("NewFramesetReach allocated %d bytes for a 1e-6 mm spacer step, want under 16 MiB", allocated)
	}
	// The reach still finds the stack: a grip the first stem places on a
	// 12.3456 mm stack passes.
	if grip := reach.GripAt(0, 12.3456); !reach.HandReachable(grip) {
		t.Fatalf("HandReachable(GripAt(0, 12.3456 mm)) = false, want true")
	}
}

// TestFramesetReachFitParity checks FramesetReach.Passes directly against
// fit.FitRear + fit.FitFrontBuilds across reachable, oval-boundary-adjacent,
// hands-out-of-range, and rear-limited targets.
func TestFramesetReachFitParity(t *testing.T) {
	oval := fit.DefaultGripOval()
	ovalMajor := bounds.WorldHeading(bounds.DynamicWorld, oval.MajorAxisHeadingDeg())
	for _, c := range parityCases(t) {
		t.Run(c.name, func(t *testing.T) {
			reach, err := compare.NewFramesetReach(c.frameset, c.setup)
			if err != nil {
				t.Fatal(err)
			}
			o := newOracle(t, c, reach)
			a, b := o.sheet.AxisA, o.sheet.AxisB
			goodBRP := o.sheet.Origin.Add(pose.Along(a.Heading, (a.Range.Min()+a.Range.Max())/2-a.Probe)).Add(pose.Along(b.Heading, -b.Probe))
			badBRP := o.sheet.Origin.Add(pose.Along(a.Heading, a.Range.Max()-a.Probe+50))

			front := fit.FrontOptions{
				StemClampHeightMm: c.setup.StemClampHeightMm,
				Stems:             c.setup.Stems,
				SpacerStepMm:      c.setup.SpacerStepMm,
				Handlebar:         c.setup.Handlebar,
			}

			midGrip := o.grips[len(o.grips)/2]
			topGrip := o.grips[len(o.grips)-1]
			probes := []struct {
				label string
				brp   pose.Point
				grip  pose.Point
			}{
				{"exact reached", goodBRP, midGrip},
				{"just inside major oval edge", goodBRP, topGrip.Add(pose.Along(ovalMajor, oval.SemiMajorMm()*(1-1e-6)))},
				{"just outside major oval edge", goodBRP, topGrip.Add(pose.Along(ovalMajor, oval.SemiMajorMm()*(1+1e-6)))},
				{"just inside minor oval edge", goodBRP, topGrip.Add(pose.Along(ovalMajor.Turn(-90), oval.SemiMinorMm()*(1-1e-6)))},
				{"just outside minor oval edge", goodBRP, topGrip.Add(pose.Along(ovalMajor.Turn(-90), oval.SemiMinorMm()*(1+1e-6)))},
				{"hands far out of range", goodBRP, topGrip.Add(pose.Along(ovalMajor, 100))},
				{"rear limited with good hands", badBRP, midGrip},
			}

			passedCount := 0
			for _, p := range probes {
				rearSetup, err := fit.FitRear(o.rear, p.brp)
				if err != nil {
					t.Fatalf("%s: FitRear: %v", p.label, err)
				}
				ranking, err := fit.FitFrontBuilds(rearSetup, p.grip, oval, front, 1)
				if err != nil {
					t.Fatalf("%s: FitFrontBuilds: %v", p.label, err)
				}
				want := len(ranking.Builds) > 0 && ranking.Builds[0].Status() == fit.StatusReached
				got := reach.Passes(p.brp, p.grip)
				if got != want {
					t.Errorf("%s: Passes = %v, fit.FitFrontBuilds top status = %q", p.label, got, ranking.Builds[0].Status())
				}
				if want {
					passedCount++
				}
			}
			if passedCount == 0 || passedCount == len(probes) {
				t.Fatalf("%d of %d probes passed; want a mix", passedCount, len(probes))
			}
		})
	}
}
