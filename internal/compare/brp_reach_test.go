package compare_test

import (
	"math"
	"net/url"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

func brpCoverageRequest(t *testing.T, raw string) compare.CoverageRequest {
	t.Helper()
	values, err := url.ParseQuery(raw + "&grip_oval_minor=10&grip_oval_major=20&grip_oval_heading=60")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := query.ParseCoverage(querytest.WithEntrySettings(values, querytest.Coverage))
	if err != nil {
		t.Fatal(err)
	}
	req := parsed.Request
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
	reach, err := compare.NewFramesetReach(fs, req.Cockpit)
	if err != nil {
		t.Fatal(err)
	}
	return reach
}

func brpOnCircle(target pose.Point, delta pose.Deg) pose.Point {
	bb := bounds.WorldOriginPose(bounds.DynamicWorld, 0).Origin()
	return pose.NewPose(bb, bb.AngleTo(target).Deg()).Turn(delta).Advance(bb.DistanceTo(target)).Origin()
}

const brpCoverageFit = "brp_x=-219&brp_y=713.1&grip_x=481&grip_y=726"

func TestCoverageBRPRangeAgainstSaddleReach(t *testing.T) {
	withTarget, withoutTarget := false, false
	for _, fixture := range []struct{ post, fit string }{
		{catalog.DefaultSeatpostID, "brp_x=-180&brp_y=699&grip_x=481&grip_y=726"},
		{"setback_25", brpCoverageFit},
	} {
		req := brpCoverageRequest(t, fixture.fit+"&post="+fixture.post)
		target := *req.Scenarios[0].BRP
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

func TestCoverageBRPHeightMissAgainstSaddleReach(t *testing.T) {
	req := brpCoverageRequest(t, "brp_x=-219&brp_y=1000&grip_x=481&grip_y=1013")
	target := *req.Scenarios[0].BRP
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
	req := brpCoverageRequest(t, brpCoverageFit+"&post=setback_25")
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
	req := brpCoverageRequest(t, brpCoverageFit)
	target := req.Scenarios[0]
	seenEndShortfall := false
	for _, row := range brpCoverageRows(t, req) {
		interval := row.BRPReach
		if !interval.InRange {
			continue
		}
		oracle := brpCoverageOracle(t, req, row)
		check := func(delta pose.Deg) bool {
			t.Helper()
			grip, ok := target.CoupledHandGrip(brpOnCircle(*target.BRP, delta))
			if !ok {
				t.Fatal("fixture has no coupled hand target")
			}
			short := slices.ContainsFunc(interval.HandsShort, func(stretch compare.BRPAngleRange) bool {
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
