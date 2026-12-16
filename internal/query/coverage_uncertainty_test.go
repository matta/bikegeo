package query_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

const (
	uncertaintyFrame     = "otso-fenrir-stainless"
	uncertaintyRigidFork = "lithic_carbon_mountain-495x44"
	uncertaintyLongSID   = "sid_d1_110"
)

// uncertaintyFrames offers two Fenrir sizes with forkIDs, or with enough forks
// that some builds are on the frontier and some are beaten when none are given.
func uncertaintyFrames(t *testing.T, forkIDs ...string) []compare.Frame {
	t.Helper()
	if len(forkIDs) == 0 {
		forkIDs = []string{uncertaintyRigidFork, "sid_d1_100", uncertaintyLongSID, "lithic_carbon_mountain-498x51.5"}
	}
	frame := trimFrames(t, uncertaintyFrame, "", "")[0]
	frame.Sizes = slices.DeleteFunc(frame.Sizes, func(size compare.Size) bool { return size.Name != "M" && size.Name != "L" })
	frame.Forks = slices.DeleteFunc(frame.Forks, func(fork compare.Fork) bool { return !slices.Contains(forkIDs, fork.ID) })
	if len(frame.Sizes) != 2 || len(frame.Forks) != len(forkIDs) {
		t.Fatalf("%s offers %d of 2 sizes and %d of %d forks", uncertaintyFrame, len(frame.Sizes), len(frame.Forks), len(forkIDs))
	}
	return []compare.Frame{frame}
}

// uncertaintyTwoForkFrames keeps two builds on the frontier and two beaten
// ones, the fewest that show both kinds in order.
func uncertaintyTwoForkFrames(t *testing.T) []compare.Frame {
	t.Helper()
	return uncertaintyFrames(t, uncertaintyRigidFork, uncertaintyLongSID)
}

// nominalCoverage returns a query at BRP and HandGrip targets that several
// uncertaintyFrames builds reach.
func nominalCoverage() query.Coverage {
	return coverageWith(func(q *query.Coverage) {
		q.Build.Seatpost = "setback_25"
		q.Target = query.NominalTarget{
			BRP:  query.TargetPoint{XMm: -219.000123, YMm: 713.1},
			Grip: query.TargetPoint{XMm: 481, YMm: 726},
		}
	})
}

// uncertaintyCoverage returns q covered across the measurement uncertainty.
func uncertaintyCoverage(q query.Coverage) query.Coverage {
	q.Scenarios = document.Some("uncertainty")
	return q
}

// anchoredOn returns q anchored on the Fenrir build of the given size and fork.
func anchoredOn(q query.Coverage, size, forkID string) query.Coverage {
	q.Anchor = document.Some(query.CoverageAnchor{Frame: uncertaintyFrame, Size: size, Fork: forkID})
	return q
}

// coverFrames returns the coverage readout of q over frames. It samples fits
// more coarsely than a coverage query does, because 49 targets on the query's
// grid are slow and these tests compare readouts that share one grid.
func coverFrames(t *testing.T, q query.Coverage, frames []compare.Frame) query.CoverageResult {
	t.Helper()
	parsed := querytest.MustResolveCoverage(t, q)
	parsed.Request.Frames = frames
	parsed.Request.Neighborhood = mustNeighborhood(t, 0.2, 2)
	result, err := compare.CompareCoverage(parsed.Request)
	if err != nil {
		t.Fatal(err)
	}
	return parsed.ResolveResult(result)
}

func buildKey(b query.CoverageBuild) query.CoverageBuildKey {
	return query.CoverageBuildKey{FrameID: b.FrameID, Size: b.Size, ForkID: b.ForkID}
}

func buildKeys(builds []query.CoverageBuild) []query.CoverageBuildKey {
	keys := make([]query.CoverageBuildKey, len(builds))
	for i, b := range builds {
		keys[i] = buildKey(b)
	}
	return keys
}

type wireFrontier struct {
	Status   string                   `json:"status"`
	BeatenBy []query.CoverageBuildKey `json:"beaten_by"`
}

// decodeFrontier reads a build's frontier standing from its JSON, the only form
// that shows it outside the query package.
func decodeFrontier(t *testing.T, b query.CoverageBuild) wireFrontier {
	t.Helper()
	raw, err := json.Marshal(b.Frontier)
	if err != nil {
		t.Fatal(err)
	}
	var f wireFrontier
	if err := json.Unmarshal(raw, &f); err != nil || f.Status == "" {
		t.Fatalf("%v: frontier %s: %v", buildKey(b), raw, err)
	}
	return f
}

// nominalFitCounts covers each target of the uncertainty query as the nominal
// target of its own query, and returns the fit counts of every
// uncertaintyFrames build in scenario order.
func nominalFitCounts(t *testing.T) map[query.CoverageBuildKey][]int {
	t.Helper()
	parsed := querytest.MustResolveCoverage(t, uncertaintyCoverage(nominalCoverage()))
	frames := uncertaintyFrames(t)
	counts := make(map[query.CoverageBuildKey][]int)
	for _, target := range parsed.Request.Scenarios {
		targetBRP, _ := target.BRP()
		targetGrip, _ := target.HandGrip()
		shifted := nominalCoverage()
		shifted.Target = query.NominalTarget{
			BRP:  query.TargetPoint{XMm: targetBRP.X(), YMm: targetBRP.Y()},
			Grip: query.TargetPoint{XMm: targetGrip.X(), YMm: targetGrip.Y()},
		}
		for _, b := range coverFrames(t, shifted, frames).Builds {
			counts[buildKey(b)] = append(counts[buildKey(b)], b.FitCount)
		}
	}
	return counts
}

// beats restates dominance so the readout is checked without the core's own
// shortlist.
func beats(a, b []int) bool {
	more := false
	for i := range a {
		if a[i] < b[i] {
			return false
		}
		more = more || a[i] > b[i]
	}
	return more
}

func TestCoverageUncertaintyMatchesNominalQueries(t *testing.T) {
	counts := nominalFitCounts(t)
	result := coverFrames(t, uncertaintyCoverage(nominalCoverage()), uncertaintyFrames(t))
	if len(result.Builds) != len(counts) {
		t.Fatalf("got %d builds, want %d", len(result.Builds), len(counts))
	}
	onFrontier := make(map[query.CoverageBuildKey]bool)
	for key, own := range counts {
		onFrontier[key] = true
		for _, other := range counts {
			if beats(other, own) {
				onFrontier[key] = false
			}
		}
	}
	// beaten_by lists frontier builds in the order they head the readout.
	var frontier []query.CoverageBuildKey
	for _, b := range result.Builds {
		if onFrontier[buildKey(b)] {
			frontier = append(frontier, buildKey(b))
		}
	}
	if len(frontier) == 0 || len(frontier) == len(result.Builds) {
		t.Fatalf("fixture has %d frontier builds of %d; need both kinds", len(frontier), len(result.Builds))
	}
	spread := false
	for _, b := range result.Builds {
		key := buildKey(b)
		own := counts[key]
		if b.CoverageFitRange == nil {
			t.Fatalf("%v has no fit range", key)
		}
		want := query.CoverageFitRange{MinFitCount: slices.Min(own), MaxFitCount: slices.Max(own)}
		if *b.CoverageFitRange != want || b.FitCount != own[0] {
			t.Errorf("%v: fit count %d, range %+v; want %d and %+v", key, b.FitCount, *b.CoverageFitRange, own[0], want)
		}
		spread = spread || want.MinFitCount != want.MaxFitCount

		var beatenBy []query.CoverageBuildKey
		for _, leader := range frontier {
			if beats(counts[leader], own) {
				beatenBy = append(beatenBy, leader)
			}
		}
		wantFrontier := wireFrontier{Status: "beaten", BeatenBy: beatenBy}
		if onFrontier[key] {
			wantFrontier = wireFrontier{Status: "on_frontier"}
		}
		if got := decodeFrontier(t, b); !reflect.DeepEqual(got, wantFrontier) {
			t.Errorf("%v: frontier = %+v, want %+v", key, got, wantFrontier)
		}
	}
	if !spread {
		t.Error("fixture needs a build whose fit count changes across the targets")
	}
}

func TestCoverageUncertaintyLeavesNominalFigures(t *testing.T) {
	nominalQuery := anchoredOn(nominalCoverage(), "L", "sid_d1_100")
	nominalQuery.Target = query.NominalTarget{ // which that anchor reaches
		BRP:  query.TargetPoint{XMm: -218, YMm: 730},
		Grip: query.TargetPoint{XMm: 435, YMm: 750},
	}
	nominalQuery.Landmarks.BRPAngleDeltaDeg = []pose.Deg{1}
	nominal := coverFrames(t, nominalQuery, uncertaintyFrames(t))
	uncertain := coverFrames(t, uncertaintyCoverage(nominalQuery), uncertaintyFrames(t))
	strip := func(b query.CoverageBuild) query.CoverageBuild {
		b.CoverageFitRange, b.Frontier = nil, nil
		return b
	}
	byKey := func(builds []query.CoverageBuild) map[query.CoverageBuildKey]query.CoverageBuild {
		m := make(map[query.CoverageBuildKey]query.CoverageBuild)
		for _, b := range builds {
			m[buildKey(b)] = strip(b)
		}
		return m
	}
	want, got := byKey(nominal.Builds), byKey(uncertain.Builds)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("uncertainty changed a build's figures at the given target:\n%+v\nwant\n%+v", got, want)
	}
	if nominal.Anchor == nil || uncertain.Anchor == nil || !reflect.DeepEqual(strip(*uncertain.Anchor), strip(*nominal.Anchor)) {
		t.Errorf("anchor = %+v, want %+v at the given target", uncertain.Anchor, nominal.Anchor)
	}
	if nominal.RowCount != uncertain.RowCount || nominal.FitTotal != uncertain.FitTotal || nominal.Target != uncertain.Target {
		t.Error("uncertainty changed the row count, fit total or target")
	}
}

func TestCoverageUncertaintyOrderAndCaps(t *testing.T) {
	all := coverFrames(t, uncertaintyCoverage(nominalCoverage()), uncertaintyTwoForkFrames(t))
	var frontier []query.CoverageBuildKey
	for i, b := range all.Builds {
		status := decodeFrontier(t, b).Status
		if status == "on_frontier" {
			if len(frontier) != i {
				t.Errorf("frontier build %v follows a beaten build", buildKey(b))
			}
			frontier = append(frontier, buildKeys(all.Builds[i:i+1])...)
		}
		if i > 0 && decodeFrontier(t, all.Builds[i-1]).Status == status && b.FitCount > all.Builds[i-1].FitCount {
			t.Errorf("build %d covers %d fits after a %s build covered %d", i, b.FitCount, status, all.Builds[i-1].FitCount)
		}
	}
	if len(frontier) < 2 || len(frontier) == len(all.Builds) {
		t.Fatalf("fixture has %d frontier builds of %d; need several and some beaten", len(frontier), len(all.Builds))
	}
	cappedQuery := uncertaintyCoverage(nominalCoverage())
	cappedQuery.Limit.Rows = document.Some(1)
	capped := coverFrames(t, cappedQuery, uncertaintyTwoForkFrames(t))
	if got := buildKeys(capped.Builds); !slices.Equal(got, frontier) {
		t.Errorf("limit.rows=1 builds = %v, want the frontier %v", got, frontier)
	}
	// Builds sharing equally many fits with the anchor list in this order, so an
	// anchor_overlap readout that matches it may be checking only ties.
	coverageOrder := buildKeys(coverFrames(t, nominalCoverage(), uncertaintyTwoForkFrames(t)).Builds)

	// The L covers fits at the given target, so builds share different numbers of
	// fits with it and anchor_overlap has an order to check.
	anchored := anchoredOn(nominalCoverage(), "L", uncertaintyRigidFork)
	anchored.Order = document.Some("anchor_overlap")
	for _, caps := range []struct {
		label string
		edit  func(q *query.Coverage)
	}{
		{"", func(*query.Coverage) {}},
		{"&limit.rows=3", func(q *query.Coverage) { q.Limit.Rows = document.Some(3) }},
		{"&limit.rows_per_frame=2", func(q *query.Coverage) { q.Limit.RowsPerFrame = document.Some(2) }},
	} {
		nominalQuery := anchored
		caps.edit(&nominalQuery)
		nominal := coverFrames(t, nominalQuery, uncertaintyTwoForkFrames(t))
		uncertain := coverFrames(t, uncertaintyCoverage(nominalQuery), uncertaintyTwoForkFrames(t))
		if slices.Equal(buildKeys(nominal.Builds), coverageOrder[:len(nominal.Builds)]) {
			t.Fatalf("anchor_overlap%s lists builds in coverage order; need an anchor that reorders them", caps.label)
		}
		if got, want := buildKeys(uncertain.Builds), buildKeys(nominal.Builds); !slices.Equal(got, want) {
			t.Errorf("anchor_overlap%s builds = %v, want the nominal order %v", caps.label, got, want)
		}
	}
}

func TestCoverageUncertaintyAnchor(t *testing.T) {
	counts := nominalFitCounts(t)
	own := counts[query.CoverageBuildKey{FrameID: uncertaintyFrame, Size: "M", ForkID: uncertaintyRigidFork}]
	if len(own) == 0 {
		t.Fatal("fixture has no anchor build")
	}
	want := query.CoverageFitRange{MinFitCount: slices.Min(own), MaxFitCount: slices.Max(own)}
	for _, test := range []struct {
		filter string
		rows   int // builds in the readout that are the anchor
	}{{"", 1}, {"&filter.fork=suspension", 0}} {
		q := anchoredOn(uncertaintyCoverage(nominalCoverage()), "M", uncertaintyRigidFork)
		if test.filter != "" {
			q.Filter.Fork = []string{"suspension"}
		}
		result := coverFrames(t, q, uncertaintyFrames(t))
		anchor := result.Anchor
		if anchor == nil || anchor.CoverageFitRange == nil || *anchor.CoverageFitRange != want || anchor.Frontier != nil {
			t.Fatalf("filter %q: anchor = %+v, want range %+v and no frontier", test.filter, anchor, want)
		}
		rows := 0
		for _, b := range result.Builds {
			if buildKey(b) == buildKey(*anchor) {
				rows++
				decodeFrontier(t, b)
			}
		}
		if rows != test.rows {
			t.Errorf("filter %q: anchor appears %d times in builds, want %d", test.filter, rows, test.rows)
		}
	}
}
