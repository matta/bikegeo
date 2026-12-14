package compare_test

import (
	"math"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

// brpCoverageRequest returns the starting coverage query's request for fit,
// with seatpost in place of the starting seatpost when it is not blank.
func brpCoverageRequest(t *testing.T, seatpost string, fit query.NominalTarget) compare.CoverageRequest {
	t.Helper()
	q := query.StartCoverage()
	q.Target = fit
	if seatpost != "" {
		q.Build.Seatpost = seatpost
	}
	req := querytest.MustResolveCoverage(t, q).Request
	for _, frame := range req.Frames {
		if frame.ID != "otso-fenrir-stainless" {
			continue
		}
		frame.Sizes = slices.DeleteFunc(frame.Sizes, func(size compare.Size) bool { return size.Name != "M" && size.Name != "L" })
		frame.Forks = slices.DeleteFunc(frame.Forks, func(fork compare.Fork) bool {
			return fork.ID != "sid_d1_110" && fork.ID != "lithic_carbon_mountain-495x44"
		})
		req.Frames = []compare.Frame{frame}
		return req
	}
	t.Fatal("fixture requires the Fenrir")
	return compare.CoverageRequest{}
}

func brpCoverageRows(t *testing.T, req compare.CoverageRequest) []compare.CoverageRow {
	t.Helper()
	result, err := compare.CompareCoverage(req)
	if err != nil {
		t.Fatal(err)
	}
	rows := slices.Concat(result.Shortlist, result.Dominated)
	if len(rows) == 0 {
		t.Fatal("fixture returned no coverage rows")
	}
	return rows
}

func brpCoverageOracle(t *testing.T, req compare.CoverageRequest, row compare.CoverageRow) compare.FramesetReach {
	t.Helper()
	reach, err := compare.NewFramesetReach(brpCoverageFrameset(t, req, row), req.Cockpit)
	if err != nil {
		t.Fatal(err)
	}
	return reach
}

// brpCoverageFrameset mates row's frameset as coverage does.
func brpCoverageFrameset(t *testing.T, req compare.CoverageRequest, row compare.CoverageRow) *assembly.Frameset {
	t.Helper()
	frame := req.Frames[0]
	size := frame.Sizes[slices.IndexFunc(frame.Sizes, func(size compare.Size) bool { return size.Name == row.Size })]
	fork := frame.Forks[slices.IndexFunc(frame.Forks, func(fork compare.Fork) bool { return fork.ID == row.ForkID })]
	physical, err := fork.Build(req.ForkSagPct[fork.ID])
	if err != nil {
		t.Fatal(err)
	}
	cup := fork.LowerCup
	if cup == (parts.LowerCupSetup{}) {
		cup = size.Frame.DefaultLowerCup()
	}
	fs, err := assembly.MateFrameset(size.Frame, cup, req.UpperStackMm, physical, req.Wheels)
	if err != nil {
		t.Fatal(err)
	}
	fs, err = fs.WithMaxSpacers(req.MaxSpacersMm)
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

func brpOnCircle(target pose.Point, delta pose.Deg) pose.Point {
	bb := bounds.WorldOriginPose(bounds.DynamicWorld, 0).Origin()
	return pose.NewPose(bb, bb.AngleTo(target).Deg()).Turn(delta).Advance(bb.DistanceTo(target)).Origin()
}

var brpCoverageFit = fitTarget(-219, 713.1, 481, 726)

// fitTarget returns the BRP and HandGrip targets at the given positions.
func fitTarget(brpX, brpY, gripX, gripY float64) query.NominalTarget {
	return query.NominalTarget{BRP: query.TargetPoint{XMm: brpX, YMm: brpY}, Grip: query.TargetPoint{XMm: gripX, YMm: gripY}}
}

func TestCoverageBRPRangeAgainstSaddleReach(t *testing.T) {
	withTarget, withoutTarget := false, false
	for _, fixture := range []struct {
		post string
		fit  query.NominalTarget
	}{
		{"redshift_shockstop_pro", fitTarget(-180, 699, 481, 726)},
		{"setback_25", brpCoverageFit},
	} {
		req := brpCoverageRequest(t, fixture.post, fixture.fit)
		target, _ := req.Scenarios[0].BRP()
		for _, row := range brpCoverageRows(t, req) {
			t.Run(fixture.post+"/"+row.Size+"/"+row.ForkID, func(t *testing.T) {
				interval := row.BRPReach
				if !interval.InRange {
					t.Fatalf("height miss = %v mm, fixture needs a range at this height", interval.HeightMissMm)
				}
				oracle := brpCoverageOracle(t, req, row)
				want := oracle.SaddleReachable(target)
				if includes := interval.FrontDelta <= 0 && interval.RearDelta >= 0; includes != want {
					t.Errorf("range %v includes target = %t, SaddleReachable = %t", interval.BRPAngleRange, includes, want)
				}
				if want {
					withTarget = true
				} else {
					withoutTarget = true
				}
				for _, delta := range []pose.Deg{interval.FrontDelta, (interval.FrontDelta + interval.RearDelta) / 2, interval.RearDelta} {
					if !oracle.SaddleReachable(brpOnCircle(target, delta)) {
						t.Errorf("SaddleReachable is false at %v° inside %v", delta, interval.BRPAngleRange)
					}
				}
				for _, delta := range []pose.Deg{interval.FrontDelta - 1e-6, interval.RearDelta + 1e-6} {
					if oracle.SaddleReachable(brpOnCircle(target, delta)) {
						t.Errorf("SaddleReachable is true at %v° outside %v", delta, interval.BRPAngleRange)
					}
				}
			})
		}
	}
	if !withTarget || !withoutTarget {
		t.Fatal("fixtures must include ranges that contain and exclude the target")
	}
}

// TestCoverageBRPRangeMatchesRearFit checks that coverage's reachable angle
// range is the rear fit's boundary between exact fits and rear limits, and
// that a rear limit places BRP at the range's nearer end.
func TestCoverageBRPRangeMatchesRearFit(t *testing.T) {
	req := brpCoverageRequest(t, "setback_25", brpCoverageFit)
	target, _ := req.Scenarios[0].BRP()
	for _, row := range brpCoverageRows(t, req) {
		t.Run(row.Size+"/"+row.ForkID, func(t *testing.T) {
			span := row.BRPReach
			if !span.InRange {
				t.Fatalf("height miss = %v mm, fixture needs a range at this height", span.HeightMissMm)
			}
			rear, err := assembly.OpenRearCockpit(brpCoverageFrameset(t, req, row), req.Cockpit.Seatpost, req.Cockpit.Saddle, req.Cockpit.SaddleTopPitchDeg)
			if err != nil {
				t.Fatal(err)
			}
			const margin = 1e-6 // degrees, well above the fit's round-off
			for _, tc := range []struct {
				delta, want pose.Deg
				outcome     assembly.RearOutcome
			}{
				{span.FrontDelta - 2, span.FrontDelta, assembly.RearLimit},
				{span.FrontDelta - margin, span.FrontDelta, assembly.RearLimit},
				{span.FrontDelta + margin, span.FrontDelta + margin, assembly.RearExact},
				{(span.FrontDelta + span.RearDelta) / 2, (span.FrontDelta + span.RearDelta) / 2, assembly.RearExact},
				{span.RearDelta - margin, span.RearDelta - margin, assembly.RearExact},
				{span.RearDelta + margin, span.RearDelta, assembly.RearLimit},
				{span.RearDelta + 2, span.RearDelta, assembly.RearLimit},
			} {
				brp := brpOnCircle(target, tc.delta)
				fitted, err := rear.FitToBRP(brp)
				if err != nil {
					t.Fatal(err)
				}
				if fitted.Outcome != tc.outcome {
					t.Errorf("at %v° in %v: outcome %v, want %v", tc.delta, span.BRPAngleRange, fitted.Outcome, tc.outcome)
					continue
				}
				placed := fitted.Seated.DynamicSaddle().BRP.Origin()
				if got := brpOnCircle(target, tc.want); got.DistanceTo(placed) > 1e-6 {
					t.Errorf("at %v°: placed BRP (%v, %v), want the range point at %v°, (%v, %v)", tc.delta, placed.X(), placed.Y(), tc.want, got.X(), got.Y())
				}
			}
		})
	}
}

func TestCoverageBRPHeightMissAgainstSaddleReach(t *testing.T) {
	req := brpCoverageRequest(t, "", fitTarget(-219, 1000, 481, 1013))
	target, _ := req.Scenarios[0].BRP()
	bb := bounds.WorldOriginPose(bounds.DynamicWorld, 0).Origin()
	for _, row := range brpCoverageRows(t, req) {
		if row.BRPReach.InRange || !(row.BRPReach.HeightMissMm > 0) {
			t.Fatalf("%v: reach = %+v, want a positive height miss", row.Key(), row.BRPReach)
		}
		oracle := brpCoverageOracle(t, req, row)
		corners := row.SaddleMap.ReachableRegion
		// The closest reachable height below the high target is the radius
		// at the farthest vertex: a convex norm attains its maximum there.
		closest := corners[0]
		for _, corner := range corners[1:] {
			if bb.DistanceTo(corner) > bb.DistanceTo(closest) {
				closest = corner
			}
		}
		if !oracle.SaddleReachable(closest) || math.Abs(bb.DistanceTo(target)-row.BRPReach.HeightMissMm-bb.DistanceTo(closest)) > 0.05 {
			t.Errorf("%v: miss = %v mm, want %v mm to reachable vertex", row.Key(), row.BRPReach.HeightMissMm, bb.DistanceTo(target)-bb.DistanceTo(closest))
		}
		for tenth := -1800; tenth < 1800; tenth++ {
			if delta := pose.Deg(tenth) / 10; oracle.SaddleReachable(brpOnCircle(target, delta)) {
				t.Fatalf("%v: SaddleReachable is true at %v° on the missed circle", row.Key(), delta)
			}
		}
	}
}

func TestCoverageBRPLandmarkCountsAndMisses(t *testing.T) {
	req := brpCoverageRequest(t, "setback_25", brpCoverageFit)
	req.BRPAngleDeltas = []pose.Deg{1, -1, 0.1, -0.1, 0, -90, 90}
	seenPassing := false
	for _, row := range brpCoverageRows(t, req) {
		if !row.BRPReach.InRange || len(row.Landmarks) != len(req.BRPAngleDeltas) {
			t.Fatalf("%v: reach = %+v, landmarks = %v", row.Key(), row.BRPReach, row.Landmarks)
		}
		for index, got := range row.Landmarks {
			if want := req.BRPAngleDeltas[index]; got.Delta != want {
				t.Errorf("landmark %d = %v°, want %v°", index, got.Delta, want)
			}
			limit := min(max(got.Delta, row.BRPReach.FrontDelta), row.BRPReach.RearDelta)
			if want := got.Delta - limit; math.Abs(float64(got.Miss-want)) > 1e-9 {
				t.Errorf("%v at %v°: miss = %v°, want %v°", row.Key(), got.Delta, got.Miss, want)
			}
			if got.Delta != limit {
				continue
			}
			angle := slices.Index(row.SaddleMap.AngleOffsetsDeg, got.Delta)
			distance := slices.Index(row.SaddleMap.DistanceOffsetsMm, 0)
			cell := row.SaddleMap.Cells[angle][distance]
			if !cell.SaddleReachable || got.HandsPassing != cell.PassingHands {
				t.Errorf("%v at %v°: landmark has %d passing hands, SaddleMap cell has %+v", row.Key(), got.Delta, got.HandsPassing, cell)
			}
			seenPassing = seenPassing || cell.PassingHands > 0
		}
	}
	if !seenPassing {
		t.Fatal("fixture needs a reachable landmark with passing hands")
	}
}

func TestCoverageBRPHandsShortAgainstHandReach(t *testing.T) {
	req := brpCoverageRequest(t, "", brpCoverageFit)
	target := req.Scenarios[0]
	targetBRP, _ := target.BRP()
	seenEndShortfall := false
	for _, row := range brpCoverageRows(t, req) {
		interval := row.BRPReach
		if !interval.InRange {
			continue
		}
		oracle := brpCoverageOracle(t, req, row)
		check := func(delta pose.Deg) bool {
			t.Helper()
			grip := target.Hands().GripTarget(brpOnCircle(targetBRP, delta))
			short := slices.ContainsFunc(interval.HandsShort, func(stretch assembly.BRPAngleRange) bool {
				return stretch.FrontDelta <= delta && delta <= stretch.RearDelta
			})
			if reaches := oracle.HandReachable(grip); short == reaches {
				t.Errorf("%v at %v°: hands_short = %t, HandReachable = %t", row.Key(), delta, short, reaches)
			}
			return short
		}
		frontShort, rearShort := check(interval.FrontDelta), check(interval.RearDelta)
		seenEndShortfall = seenEndShortfall || frontShort || rearShort
		for tenth := -1800; tenth <= 1800; tenth++ {
			if delta := pose.Deg(tenth) / 10; interval.FrontDelta <= delta && delta <= interval.RearDelta {
				check(delta)
			}
		}
	}
	if !seenEndShortfall {
		t.Fatal("fixture needs a hand shortfall at an exact range end")
	}
}
