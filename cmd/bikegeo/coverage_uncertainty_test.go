package main

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

// uncertaintyFrames offers enough builds that some are on the frontier and
// some are beaten.
func uncertaintyFrames() []compare.Frame {
	return coverageFenrirFrames(coverageRigidFork, coverageSuspension, coverageFenrirSID, coverageLithicFront)
}

// uncertaintyTwoForkFrames keeps two builds on the frontier and two beaten
// ones, the fewest that show both kinds in order. Tests that check how builds
// are sorted or written rather than their fit counts use it, because covering a
// build at all 49 targets is slow.
func uncertaintyTwoForkFrames() []compare.Frame {
	return coverageFenrirFrames(coverageRigidFork, coverageFenrirSID)
}

// uncertaintyQuery returns coverageFit covered across the measurement
// uncertainty.
func uncertaintyQuery() query.Coverage {
	q := coverageFit()
	q.Scenarios = document.Some("uncertainty")
	return q
}

// uncertaintyAnchor names a rigid build, which fork=suspension excludes.
func uncertaintyAnchor() document.Optional[query.CoverageAnchor] {
	return coverageAnchorOf("M", coverageRigidFork)
}

func buildKey(b coverageWireBuild) query.CoverageBuildKey {
	return query.CoverageBuildKey{FrameID: b.FrameID, Size: b.Size, ForkID: b.ForkID}
}

type wireFrontier struct {
	Status   string                   `json:"status"`
	BeatenBy []query.CoverageBuildKey `json:"beaten_by"`
}

func decodeFrontier(t *testing.T, b coverageWireBuild) wireFrontier {
	t.Helper()
	var f wireFrontier
	if err := json.Unmarshal(b.Frontier, &f); err != nil {
		t.Fatalf("%v: frontier %s: %v", buildKey(b), b.Frontier, err)
	}
	return f
}

// scenarioFitCounts holds what nominalFitCounts returns, since covering 49
// targets is slow and the tests that need the counts ask for the same ones.
var scenarioFitCounts map[query.CoverageBuildKey][]int

// nominalFitCounts covers each target of uncertaintyQuery as the nominal target
// of its own query, and returns the fit counts of every uncertaintyFrames build
// in scenario order. Callers share the map and must not change it.
func nominalFitCounts(t *testing.T) map[query.CoverageBuildKey][]int {
	t.Helper()
	if scenarioFitCounts != nil {
		return scenarioFitCounts
	}
	parsed := querytest.MustResolveCoverage(t, uncertaintyQuery())
	counts := make(map[query.CoverageBuildKey][]int)
	for _, target := range parsed.Request.Scenarios {
		targetBRP, _ := target.BRP()
		targetGrip, _ := target.HandGrip()
		shifted := coverageFit()
		shifted.Target = query.NominalTarget{
			BRP:  query.TargetPoint{XMm: targetBRP.X(), YMm: targetBRP.Y()},
			Grip: query.TargetPoint{XMm: targetGrip.X(), YMm: targetGrip.Y()},
		}
		for _, b := range runCoverageWithFrames(t, shifted, uncertaintyFrames).Builds {
			counts[buildKey(b)] = append(counts[buildKey(b)], b.FitCount)
		}
	}
	scenarioFitCounts = counts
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

func TestRunCoverageUncertaintyMatchesNominalQueries(t *testing.T) {
	counts := nominalFitCounts(t)
	result := runCoverageWithFrames(t, uncertaintyQuery(), uncertaintyFrames)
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

func TestRunCoverageUncertaintyLeavesNominalFigures(t *testing.T) {
	nominalQuery := withAnchor(coverageAnchorFit(), coverageSIDAnchor())
	nominalQuery.Landmarks.BRPAngleDeltaDeg = []pose.Deg{1}
	uncertainQuery := nominalQuery
	uncertainQuery.Scenarios = document.Some("uncertainty")
	nominal := runCoverageWithFrames(t, nominalQuery, uncertaintyFrames)
	uncertain := runCoverageWithFrames(t, uncertainQuery, uncertaintyFrames)
	strip := func(b coverageWireBuild) coverageWireBuild {
		b.CoverageFitRange, b.Frontier = nil, nil
		return b
	}
	byKey := func(builds []coverageWireBuild) map[query.CoverageBuildKey]coverageWireBuild {
		m := make(map[query.CoverageBuildKey]coverageWireBuild)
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

func TestRunCoverageUncertaintyOrderAndCaps(t *testing.T) {
	all := runCoverageWithFrames(t, uncertaintyQuery(), uncertaintyTwoForkFrames)
	var frontier []string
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
	cappedQuery := uncertaintyQuery()
	cappedQuery.Limit.Rows = document.Some(1)
	capped := runCoverageWithFrames(t, cappedQuery, uncertaintyTwoForkFrames)
	if got := buildKeys(capped.Builds); !slices.Equal(got, frontier) {
		t.Errorf("limit.rows=1 builds = %v, want the frontier %v", got, frontier)
	}
	// Builds sharing equally many fits with the anchor list in this order, so an
	// anchor_overlap readout that matches it may be checking only ties.
	coverageOrder := buildKeys(runCoverageWithFrames(t, coverageFit(), uncertaintyTwoForkFrames).Builds)

	// The L covers fits at the given target, so builds share different numbers of
	// fits with it and anchor_overlap has an order to check.
	anchored := withAnchor(coverageFit(), coverageAnchorOf("L", coverageRigidFork))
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
		uncertainQuery := nominalQuery
		uncertainQuery.Scenarios = document.Some("uncertainty")
		nominal := runCoverageWithFrames(t, nominalQuery, uncertaintyTwoForkFrames)
		uncertain := runCoverageWithFrames(t, uncertainQuery, uncertaintyTwoForkFrames)
		if slices.Equal(buildKeys(nominal.Builds), coverageOrder[:len(nominal.Builds)]) {
			t.Fatalf("anchor_overlap%s lists builds in coverage order; need an anchor that reorders them", caps.label)
		}
		if got, want := buildKeys(uncertain.Builds), buildKeys(nominal.Builds); !slices.Equal(got, want) {
			t.Errorf("anchor_overlap%s builds = %v, want the nominal order %v", caps.label, got, want)
		}
	}
}

func TestRunCoverageUncertaintyAnchor(t *testing.T) {
	counts := nominalFitCounts(t)
	own := counts[query.CoverageBuildKey{FrameID: "otso-fenrir-stainless", Size: "M", ForkID: coverageRigidFork}]
	if len(own) == 0 {
		t.Fatal("fixture has no anchor build")
	}
	want := query.CoverageFitRange{MinFitCount: slices.Min(own), MaxFitCount: slices.Max(own)}
	for _, test := range []struct {
		filter string
		rows   int // builds in the readout that are the anchor
	}{{"", 1}, {"&filter.fork=suspension", 0}} {
		q := withAnchor(uncertaintyQuery(), uncertaintyAnchor())
		if test.filter != "" {
			q.Filter.Fork = []string{"suspension"}
		}
		result := runCoverageWithFrames(t, q, uncertaintyFrames)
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

func TestRunCoverageUncertaintyJSONShape(t *testing.T) {
	type wire struct {
		Anchor map[string]json.RawMessage   `json:"anchor"`
		Builds []map[string]json.RawMessage `json:"builds"`
	}
	decode := func(raw string) wire {
		var w wire
		if err := json.Unmarshal(coverageJSON(t, raw, uncertaintyTwoForkFrames), &w); err != nil {
			t.Fatal(err)
		}
		return w
	}
	fields := []string{"frontier", "max_fit_count", "min_fit_count"}
	anchoredNominal := withAnchor(coverageFit(), uncertaintyAnchor())
	explicitNominal := anchoredNominal
	explicitNominal.Scenarios = document.Some("nominal")
	// A blank scenarios value reads as unset, which only the text form can say.
	blankScenarios := coverageRaw(anchoredNominal) + "&scenarios="
	for _, raw := range []string{coverageRaw(anchoredNominal), coverageRaw(explicitNominal), blankScenarios} {
		w := decode(raw)
		if len(w.Builds) == 0 || len(w.Anchor) == 0 {
			t.Fatalf("%q: got %d builds and anchor %v, want both", raw, len(w.Builds), w.Anchor)
		}
		for _, build := range append(w.Builds, w.Anchor) {
			for _, field := range fields {
				if _, ok := build[field]; ok {
					t.Errorf("%q: nominal build has %s", raw, field)
				}
			}
		}
	}
	seen := make(map[string]bool)
	for _, build := range decode(coverageRaw(withAnchor(uncertaintyQuery(), uncertaintyAnchor()))).Builds {
		for _, field := range fields {
			if _, ok := build[field]; !ok {
				t.Fatalf("uncertainty build has no %s", field)
			}
		}
		var frontier map[string]json.RawMessage
		if err := json.Unmarshal(build["frontier"], &frontier); err != nil {
			t.Fatal(err)
		}
		status := string(frontier["status"])
		seen[status] = true
		keys := slices.Sorted(maps.Keys(frontier))
		switch status {
		case `"on_frontier"`:
			if !slices.Equal(keys, []string{"status"}) {
				t.Errorf("on_frontier keys = %v", keys)
			}
		case `"beaten"`:
			var beatenBy []map[string]string
			if err := json.Unmarshal(frontier["beaten_by"], &beatenBy); err != nil || len(beatenBy) == 0 || len(keys) != 2 {
				t.Fatalf("beaten frontier = %s (%v)", build["frontier"], err)
			}
			if got := slices.Sorted(maps.Keys(beatenBy[0])); !slices.Equal(got, []string{"fork_id", "frame_id", "size"}) {
				t.Errorf("beaten_by keys = %v", got)
			}
		default:
			t.Errorf("frontier status = %s", status)
		}
	}
	if !seen[`"on_frontier"`] || !seen[`"beaten"`] {
		t.Errorf("fixture produced statuses %v; need both", seen)
	}
}
