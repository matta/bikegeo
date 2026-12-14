package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"math"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/query"
	"github.com/matta/bikegeo/internal/querytest"
)

const (
	coverageFit         = "post=setback_25&brp_x=-219.000123&brp_y=713.1&grip_x=481&grip_y=726"
	coverageRigidFork   = "lithic_carbon_mountain-495x44"
	coverageSuspension  = "sid_d1_100"
	coverageAnchorFit   = "post=setback_25&brp_x=-218&brp_y=730&grip_x=435&grip_y=750"
	coverageAnchorFrame = "anchor_frame=otso-fenrir-stainless"
	coverageAnchorSize  = "anchor_size=L"
	coverageAnchorFork  = "anchor_fork=" + coverageSuspension
	coverageAnchor      = coverageAnchorFrame + "&" + coverageAnchorSize + "&" + coverageAnchorFork
	coverageFenrirSID   = "sid_d1_110"
	coverageLithicFront = "lithic_carbon_mountain-498x51.5"
)

// coverageFrames keeps two Fenrir sizes with a rigid fork and a suspension
// fork.
func coverageFrames() []compare.Frame {
	return coverageFenrirFrames(coverageRigidFork, coverageSuspension)
}

func coverageFenrirFrames(forkIDs ...string) []compare.Frame {
	for _, frame := range query.CatalogFrames() {
		if frame.ID == "otso-fenrir-stainless" {
			frame.Sizes = slices.DeleteFunc(frame.Sizes, func(size compare.Size) bool {
				return size.Name != "M" && size.Name != "L"
			})
			frame.Forks = slices.DeleteFunc(frame.Forks, func(fork compare.Fork) bool {
				return !slices.Contains(forkIDs, fork.ID)
			})
			return []compare.Frame{frame}
		}
	}
	panic("catalog has no otso-fenrir-stainless")
}

func coverageJSON(t *testing.T, raw string, frames func() []compare.Frame) []byte {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if code := runWith(frames, withOvalArgs([]string{"coverage", "?" + raw}), nil, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("coverage %q: exit %d, stderr %q", raw, code, stderr.String())
	}
	if !strings.HasPrefix(stdout.String(), "{\n  \"") {
		t.Error("coverage JSON is not indented")
	}
	return stdout.Bytes()
}

type coverageWireBuild struct {
	query.CoverageBuild
	BRPReach  json.RawMessage   `json:"brp_reach"`
	Landmarks []json.RawMessage `json:"landmarks"`
	Frontier  json.RawMessage   `json:"frontier"`
}

type coverageWireResult struct {
	FitTotal int                 `json:"fit_total"`
	RowCount int                 `json:"row_count"`
	Anchor   *coverageWireBuild  `json:"anchor"`
	Builds   []coverageWireBuild `json:"builds"`
	Target   struct {
		BRPHeightMm float64 `json:"brp_height_mm"`
		BRPAngleDeg float64 `json:"brp_angle_deg"`
	} `json:"target"`
}

func runCoverageJSON(t *testing.T, raw string) coverageWireResult {
	t.Helper()
	return runCoverageWithFrames(t, raw, coverageFrames)
}

func runCoverageWithFrames(t *testing.T, raw string, frames func() []compare.Frame) coverageWireResult {
	t.Helper()
	var result coverageWireResult
	if err := json.Unmarshal(coverageJSON(t, raw, frames), &result); err != nil {
		t.Fatalf("decode coverage JSON: %v", err)
	}
	return result
}

func TestRunCoverageJSONFields(t *testing.T) {
	for _, test := range []struct {
		name, raw string
		anchored  bool
	}{
		{name: "unanchored", raw: coverageFit},
		{name: "anchored", raw: coverageAnchorFit + "&" + coverageAnchor, anchored: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var wire struct {
				Anchor        json.RawMessage              `json:"anchor"`
				Builds        []map[string]json.RawMessage `json:"builds"`
				AssumedInputs []struct {
					Field string `json:"field"`
				} `json:"assumed_inputs"`
			}
			if err := json.Unmarshal(coverageJSON(t, test.raw, coverageFrames), &wire); err != nil {
				t.Fatal(err)
			}
			if len(wire.AssumedInputs) == 0 || wire.AssumedInputs[0].Field != "clamp_height_mm" {
				t.Errorf("coverage did not report an assumed stem clamp height: %+v", wire.AssumedInputs)
			}
			if (wire.Anchor != nil) != test.anchored {
				t.Fatalf("anchor JSON = %s, want present = %t", wire.Anchor, test.anchored)
			}
			if test.anchored {
				var fields map[string]json.RawMessage
				if err := json.Unmarshal(wire.Anchor, &fields); err != nil {
					t.Fatal(err)
				}
				assertCoverageBuildFields(t, fields, false)
			}
			if len(wire.Builds) == 0 {
				t.Fatal("coverage returned no builds")
			}
			for _, build := range wire.Builds {
				assertCoverageBuildFields(t, build, test.anchored)
			}
		})
	}
}

func TestRunCoverageTargetBRPHeightAndAngle(t *testing.T) {
	result := runCoverageJSON(t, "")
	brp := catalog.DefaultBrpTarget()
	assertNear(t, "BRP height", result.Target.BRPHeightMm, math.Hypot(brp.X(), brp.Y()), 0.05)
	assertNear(t, "BRP angle", result.Target.BRPAngleDeg, math.Atan2(brp.Y(), brp.X())*180/math.Pi, 0.05)
}

func TestRunCoverageBRPLandmarksAreReferences(t *testing.T) {
	for _, order := range []string{"coverage", "anchor_overlap"} {
		t.Run(order, func(t *testing.T) {
			raw := coverageAnchorFit + "&" + coverageAnchor + "&order=" + order
			plain := runCoverageJSON(t, raw)
			marked := runCoverageJSON(t, raw+"&mark_brp_angle_delta=0.7&mark_brp_angle_delta=-2&mark_brp_angle_delta=0")
			if plain.Anchor == nil || marked.Anchor == nil {
				t.Fatal("fixture needs an anchor")
			}
			for _, build := range append(marked.Builds, *marked.Anchor) {
				var deltas []float64
				for _, data := range build.Landmarks {
					var landmark struct {
						Delta *float64 `json:"brp_angle_delta_deg"`
					}
					if err := json.Unmarshal(data, &landmark); err != nil || landmark.Delta == nil {
						t.Fatalf("landmark did not report a degree delta: %s (%v)", data, err)
					}
					deltas = append(deltas, *landmark.Delta)
				}
				if want := []float64{0.7, -2, 0}; !slices.Equal(deltas, want) {
					t.Errorf("%s %s %s deltas = %v, want %v", build.FrameID, build.Size, build.ForkID, deltas, want)
				}
			}
			for index := range marked.Builds {
				marked.Builds[index].Landmarks = []json.RawMessage{}
			}
			marked.Anchor.Landmarks = []json.RawMessage{}
			if !reflect.DeepEqual(marked, plain) {
				t.Error("adding landmarks changed other coverage fields or build order")
			}
		})
	}
}

func assertCoverageBuildFields(t *testing.T, fields map[string]json.RawMessage, withAnchor bool) {
	t.Helper()
	want := []string{"assumed_inputs", "bike_query", "brp_reach", "fit_count", "fork", "fork_id", "frame_id", "handling", "landmarks", "size"}
	if withAnchor {
		want = []string{"assumed_inputs", "bike_query", "brp_reach", "fit_count", "fork", "fork_id", "frame_id", "handling", "handling_vs_anchor", "landmarks", "overlap", "size"}
	}
	if got := slices.Sorted(maps.Keys(fields)); !slices.Equal(got, want) {
		t.Fatalf("build keys = %v, want %v", got, want)
	}
	checkKeys := func(field string, want []string) {
		var nested map[string]json.RawMessage
		if err := json.Unmarshal(fields[field], &nested); err != nil {
			t.Fatalf("%s: %v", field, err)
		}
		if got := slices.Sorted(maps.Keys(nested)); !slices.Equal(got, want) {
			t.Errorf("%s keys = %v, want %v", field, got, want)
		}
	}
	handlingKeys := []string{"bb_drop_mm", "rear_center_mm", "trail_mm", "wheelbase_mm"}
	checkKeys("fork", []string{"a2c_mm", "offset_mm", "rigid", "sag_pct", "travel_mm"})
	checkKeys("handling", handlingKeys)
	if withAnchor {
		checkKeys("handling_vs_anchor", handlingKeys)
		checkKeys("overlap", []string{"anchor_only", "build_only", "shared"})
	}
}

func TestRunCoverageAnchorReportsReferenceBuild(t *testing.T) {
	result := runCoverageJSON(t, coverageAnchorFit+"&"+coverageAnchor)
	anchor := result.Anchor
	if anchor == nil || anchor.FrameID != "otso-fenrir-stainless" || anchor.Size != "L" || anchor.ForkID != coverageSuspension {
		t.Fatalf("anchor = %+v, want the requested Fenrir L with SID", anchor)
	}
	anchorRows := 0
	for _, build := range result.Builds {
		if build.FrameID != anchor.FrameID || build.Size != anchor.Size || build.ForkID != anchor.ForkID {
			continue
		}
		anchorRows++
		if build.FitCount != anchor.FitCount || build.Overlap == nil || *build.Overlap != (query.CoverageOverlap{Shared: anchor.FitCount}) {
			t.Errorf("anchor build has %d fits and overlap %+v, want %d shared and zero exclusive", build.FitCount, build.Overlap, anchor.FitCount)
		}
		values, err := url.ParseQuery(build.BikeQuery)
		if err != nil {
			t.Fatal(err)
		}
		bike, err := query.ParseBike(values)
		if err != nil {
			t.Fatal(err)
		}
		if bike.Frame.ID != anchor.FrameID || bike.Size.Name != anchor.Size || bike.ForkID != anchor.ForkID || bike.SagPct() != build.Fork.SagPct {
			t.Errorf("bike_query %q did not rebuild the anchor at %v%% sag", build.BikeQuery, build.Fork.SagPct)
		}
	}
	if anchorRows != 1 {
		t.Errorf("anchor appears %d times in builds, want once", anchorRows)
	}
}

func TestRunCoverageKeepsCoreRowsInOrder(t *testing.T) {
	const raw = coverageFit + "&top=2&top_per_frame=2&" + ovalQuery
	values, err := url.ParseQuery(raw)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := query.ParseCoverage(querytest.WithEntrySettings(values, querytest.Coverage))
	if err != nil {
		t.Fatal(err)
	}
	parsed.Request.Frames = coverageFrames()
	want, err := compare.CompareCoverage(parsed.Request)
	if err != nil {
		t.Fatal(err)
	}
	rows := slices.Concat(want.Shortlist, want.Dominated)
	if len(want.Dominated) == 0 || len(rows) >= want.RowCount {
		t.Fatal("fixture needs both kept and pruned dominated rows")
	}
	got := runCoverageJSON(t, raw)
	if got.FitTotal != parsed.Request.Neighborhood.FitCount() || got.RowCount != want.RowCount || len(got.Builds) != len(rows) {
		t.Fatalf("got %d sampled fits, %d rows, %d kept builds; want %d, %d, %d",
			got.FitTotal, got.RowCount, len(got.Builds), parsed.Request.Neighborhood.FitCount(), want.RowCount, len(rows))
	}
	for i, build := range got.Builds {
		if i > 0 && build.FitCount > got.Builds[i-1].FitCount {
			t.Errorf("build %d covers %d fits after build %d covered %d", i, build.FitCount, i-1, got.Builds[i-1].FitCount)
		}
		row := rows[i]
		if build.FrameID != row.FrameID || build.Size != row.Size || build.ForkID != row.ForkID || build.FitCount != row.ScenarioPassed[0] {
			t.Errorf("build %d = %+v, want %v with %d fits", i, build, row.Key(), row.ScenarioPassed[0])
		}
	}
}

func TestRunCoverageBikeQueryRoundTrip(t *testing.T) {
	result := runCoverageJSON(t, coverageFit)
	if len(result.Builds) == 0 {
		t.Fatal("coverage returned no builds")
	}
	keys := []string{"brp_x", "brp_y", "fork", "fork_options", "frame", "grip_oval_heading", "grip_oval_major", "grip_oval_minor", "grip_x", "grip_y", "post", "size"}
	for _, build := range result.Builds {
		values, err := url.ParseQuery(build.BikeQuery)
		if err != nil {
			t.Fatal(err)
		}
		want := slices.Clone(keys)
		if !build.Fork.Rigid {
			want = slices.Sorted(slices.Values(append(want, query.SagKey)))
		}
		if got := slices.Sorted(maps.Keys(values)); !slices.Equal(got, want) {
			t.Errorf("bike_query keys = %v, want %v", got, want)
		}
		bike, err := query.ParseBike(values)
		if err != nil {
			t.Fatalf("bike_query %q: %v", build.BikeQuery, err)
		}
		if bike.Frame.ID != build.FrameID || bike.Size.Name != build.Size || bike.ForkID != build.ForkID || bike.SagPct() != build.Fork.SagPct {
			t.Errorf("bike_query %q resolved to %s %s %s at %v%% sag, want %s %s %s at %v%% sag",
				build.BikeQuery, bike.Frame.ID, bike.Size.Name, bike.ForkID, bike.SagPct(), build.FrameID, build.Size, build.ForkID, build.Fork.SagPct)
		}
		if bike.Post.ID != "setback_25" || bike.AllForkOptions {
			t.Errorf("bike_query %q should select setback_25 and only the reported fork", build.BikeQuery)
		}
		if bike.BrpTarget == nil || bike.GripTarget == nil || bike.BrpTarget.X() != -219.000123 || bike.BrpTarget.Y() != 713.1 ||
			bike.GripTarget.X() != 481 || bike.GripTarget.Y() != 726 {
			t.Errorf("bike_query %q did not preserve the requested target coordinates", build.BikeQuery)
		}
	}
}

func TestRunCoverageGeometryMatchesBike(t *testing.T) {
	forkIDs := []string{"fox34_120-534x44", coverageFenrirSID, coverageSuspension, coverageRigidFork, coverageLithicFront}
	frames := func() []compare.Frame { return coverageFenrirFrames(forkIDs...) }
	result := runCoverageWithFrames(t, coverageFit+"&"+coverageAnchorFrame+"&"+coverageAnchorSize+"&anchor_fork="+coverageFenrirSID, frames)
	if result.Anchor == nil {
		t.Fatal("coverage returned no anchor")
	}
	seen := make(map[string]bool)
	for _, build := range append(result.Builds, *result.Anchor) {
		t.Run(build.Size+"/"+build.ForkID, func(t *testing.T) {
			seen[build.ForkID] = true
			values, err := url.ParseQuery(build.BikeQuery)
			if err != nil {
				t.Fatal(err)
			}
			bike, err := query.ParseBike(values)
			if err != nil {
				t.Fatal(err)
			}
			evaluated, err := bike.Evaluate(1)
			if err != nil {
				t.Fatal(err)
			}
			if evaluated.Builds == nil || len(evaluated.Builds.Builds) == 0 {
				t.Fatal("bike returned no ranked builds")
			}
			placed := evaluated.Builds.Builds[0].Placement()
			travel := bike.ForkOption.Fork.Travel
			if build.Fork.TravelMm != travel.Mm() || build.Fork.SagPct != placed.Settings.SagPct || build.Fork.Rigid != !travel.IsSuspension() {
				t.Errorf("coverage fork = %+v, bike uses %g mm travel at %g%% sag", build.Fork, travel.Mm(), placed.Settings.SagPct)
			}
			const toleranceMm = 0.05
			assertNear(t, "A2C", build.Fork.A2cMm, placed.Frameset.EffectiveA2cMm, toleranceMm)
			assertNear(t, "offset", build.Fork.OffsetMm, placed.Frameset.ForkRakeMm, toleranceMm)
			assertNear(t, "trail", build.Handling.TrailMm, placed.Summary.TrailMm, toleranceMm)
			assertNear(t, "BB drop", build.Handling.BbDropMm, placed.Summary.LeveledBbDropMm, toleranceMm)
			assertNear(t, "rear center", build.Handling.RearCenterMm, placed.Summary.RearCenterMm, toleranceMm)
			assertNear(t, "wheelbase", build.Handling.WheelbaseMm, placed.Summary.WheelbaseMm, toleranceMm)
		})
	}
	for _, id := range forkIDs {
		if !seen[id] {
			t.Errorf("no coverage row for %s", id)
		}
	}
}

func TestRunCoveragePlacedForkDimensions(t *testing.T) {
	for _, test := range []struct {
		forkID          string
		a2cMm, offsetMm float64
	}{
		// The SID source record gives 514.5 mm static and 44 mm offset for
		// Matt's measured fork. At 15% sag it shortens by 16.5 mm.
		{coverageFenrirSID, 498, 44},
		// The Fenrir source record gives the Lithic's published axle settings.
		{coverageRigidFork, 495, 44},
		{coverageLithicFront, 498, 51.5},
	} {
		t.Run(test.forkID, func(t *testing.T) {
			frames := func() []compare.Frame { return coverageFenrirFrames(test.forkID) }
			result := runCoverageWithFrames(t, coverageFit, frames)
			if len(result.Builds) == 0 {
				t.Fatal("coverage returned no builds")
			}
			for _, build := range result.Builds {
				assertNear(t, "A2C", build.Fork.A2cMm, test.a2cMm, 0.05)
				assertNear(t, "offset", build.Fork.OffsetMm, test.offsetMm, 0.05)
			}
		})
	}
}

func TestRunCoverageHandlingDifferencesFromAnchor(t *testing.T) {
	result := runCoverageJSON(t, coverageAnchorFit+"&"+coverageAnchor)
	if result.Anchor == nil {
		t.Fatal("coverage returned no anchor")
	}
	anchor := result.Anchor
	seenAnchor := false
	for _, build := range result.Builds {
		delta := build.HandlingVsAnchor
		if delta == nil {
			t.Fatalf("%s/%s: handling_vs_anchor is absent", build.Size, build.ForkID)
		}
		// Each delta is a subtraction of the exact values in the JSON.
		assertNear(t, "trail delta", delta.TrailMm, build.Handling.TrailMm-anchor.Handling.TrailMm, 0)
		assertNear(t, "BB drop delta", delta.BbDropMm, build.Handling.BbDropMm-anchor.Handling.BbDropMm, 0)
		assertNear(t, "rear center delta", delta.RearCenterMm, build.Handling.RearCenterMm-anchor.Handling.RearCenterMm, 0)
		assertNear(t, "wheelbase delta", delta.WheelbaseMm, build.Handling.WheelbaseMm-anchor.Handling.WheelbaseMm, 0)
		if build.FrameID == anchor.FrameID && build.Size == anchor.Size && build.ForkID == anchor.ForkID {
			seenAnchor = true
			if *delta != (query.CoverageHandling{}) {
				t.Errorf("selected anchor's handling delta = %+v, want all zeros", *delta)
			}
		}
	}
	if !seenAnchor {
		t.Error("selected anchor is missing from builds")
	}
}

func TestRunCoverageMarksRigidForks(t *testing.T) {
	result := runCoverageJSON(t, coverageFit)
	rigid, suspension := false, false
	for _, build := range result.Builds {
		switch build.ForkID {
		case coverageRigidFork:
			rigid = true
			if !build.Fork.Rigid {
				t.Errorf("%s: rigid = false, want true", build.ForkID)
			}
		case coverageSuspension:
			suspension = true
			if build.Fork.Rigid {
				t.Errorf("%s: rigid = true, want false", build.ForkID)
			}
		}
	}
	if !rigid || !suspension {
		t.Fatal("fixture needs a rigid and a suspension fork on the same frame")
	}
}

func TestRunCoverageFiltersHookForksBeforeFitting(t *testing.T) {
	const syntheticRigid = "trial-rigid"
	frames := func() []compare.Frame {
		frames := coverageFrames()
		for i, fork := range frames[0].Forks {
			if fork.ID == coverageRigidFork {
				frames[0].Forks[i].ID = syntheticRigid
			} else {
				frames[0].Forks[i].Build = func(float64) (parts.PhysicalFork, error) {
					return nil, errors.New("excluded suspension fork was built")
				}
			}
		}
		return frames
	}
	var stdout, stderr bytes.Buffer
	if code := runWith(frames, withOvalArgs([]string{"coverage", coverageFit + "&fork=rigid"}), nil, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	var result coverageWireResult
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	// The hook offers one rigid fork on its M and L sizes.
	if result.RowCount != 2 || len(result.Builds) != 2 {
		t.Fatalf("row count = %d, kept builds = %d, want two of each", result.RowCount, len(result.Builds))
	}
	for _, build := range result.Builds {
		if build.ForkID != syntheticRigid {
			t.Errorf("fork = %q, want %q", build.ForkID, syntheticRigid)
		}
	}
}

// buildKeys lists the builds' keys in readout order.
func buildKeys(builds []coverageWireBuild) []string {
	keys := make([]string, len(builds))
	for i, b := range builds {
		keys[i] = b.FrameID + "/" + b.Size + "/" + b.ForkID
	}
	return keys
}

// TestRunCoverageAnchorNeverChangesSelectedBuilds checks that under the
// default coverage order an anchor neither selects, caps nor reorders builds.
func TestRunCoverageAnchorNeverChangesSelectedBuilds(t *testing.T) {
	for _, extra := range []string{"", "&fork=rigid", "&top=1", "&top_per_frame=1"} {
		t.Run("query="+extra, func(t *testing.T) {
			unanchored := runCoverageJSON(t, coverageAnchorFit+extra)
			anchored := runCoverageJSON(t, coverageAnchorFit+"&"+coverageAnchor+extra)
			if anchored.RowCount != unanchored.RowCount {
				t.Errorf("anchored RowCount = %d, unanchored = %d", anchored.RowCount, unanchored.RowCount)
			}
			if got, want := buildKeys(anchored.Builds), buildKeys(unanchored.Builds); !slices.Equal(got, want) {
				t.Errorf("anchored builds = %v, unanchored = %v", got, want)
			}
		})
	}
}

func TestRunCoverageForkFilterExcludesAnchorFromBuilds(t *testing.T) {
	unfiltered := runCoverageJSON(t, coverageAnchorFit+"&"+coverageAnchor)
	if unfiltered.Anchor == nil {
		t.Fatal("unfiltered anchored coverage omitted anchor")
	}
	unfilteredOverlap := make(map[string]query.CoverageOverlap)
	for _, build := range unfiltered.Builds {
		if build.Overlap != nil {
			unfilteredOverlap[build.FrameID+"/"+build.Size+"/"+build.ForkID] = *build.Overlap
		}
	}

	result := runCoverageJSON(t, coverageAnchorFit+"&"+coverageAnchor+"&fork=rigid")
	if !reflect.DeepEqual(result.Anchor, unfiltered.Anchor) {
		t.Fatalf("anchor = %+v, want unfiltered anchor %+v", result.Anchor, unfiltered.Anchor)
	}
	// M and L each offer the rigid fork; the excluded SID anchor stays out of builds.
	if result.RowCount != 2 || len(result.Builds) != 2 {
		t.Fatalf("row count = %d, kept builds = %d, want two rigid builds", result.RowCount, len(result.Builds))
	}
	for _, build := range result.Builds {
		if !build.Fork.Rigid || build.ForkID == coverageSuspension {
			t.Errorf("unexpected build in rigid-only result: %+v", build)
		}
		key := build.FrameID + "/" + build.Size + "/" + build.ForkID
		want := unfilteredOverlap[key]
		if build.Overlap == nil || *build.Overlap != want {
			t.Errorf("%s overlap = %+v, want unfiltered %+v", key, build.Overlap, want)
		}
	}
}

func TestRunCoverageForkFilterSelectsAnchor(t *testing.T) {
	result := runCoverageJSON(t, coverageAnchorFit+"&"+coverageAnchor+"&fork=100")
	if result.Anchor == nil || result.Anchor.FrameID != "otso-fenrir-stainless" || result.Anchor.Size != "L" || result.Anchor.ForkID != coverageSuspension {
		t.Fatalf("anchor = %+v, want full SID reference build", result.Anchor)
	}
	anchorRows := 0
	for _, build := range result.Builds {
		if build.FrameID == result.Anchor.FrameID && build.Size == result.Anchor.Size && build.ForkID == result.Anchor.ForkID {
			anchorRows++
			if build.Overlap == nil || *build.Overlap != (query.CoverageOverlap{Shared: result.Anchor.FitCount}) {
				t.Errorf("selected anchor overlap = %+v, want %d shared and zero exclusive", build.Overlap, result.Anchor.FitCount)
			}
		}
	}
	if anchorRows != 1 {
		t.Errorf("selected anchor appeared %d times in builds, want 1", anchorRows)
	}
}

func TestRunCoverageAnchorCapsAreUniform(t *testing.T) {
	// Anchor on size M with the rigid fork, which does not place first under
	// coverageFit, so top=1 drops it from builds while keeping it in anchor.
	const anchor = coverageAnchorFrame + "&anchor_size=M&anchor_fork=" + coverageRigidFork
	unbounded := runCoverageJSON(t, coverageFit+"&"+anchor)
	if unbounded.Anchor == nil || unbounded.Anchor.Size != "M" || unbounded.Anchor.ForkID != coverageRigidFork {
		t.Fatalf("unbounded anchor = %+v, want Fenrir M rigid", unbounded.Anchor)
	}
	if len(unbounded.Builds) < 2 {
		t.Fatalf("fixture returned %d builds, want at least 2", len(unbounded.Builds))
	}
	first := unbounded.Builds[0]
	if first.FrameID == unbounded.Anchor.FrameID && first.Size == unbounded.Anchor.Size && first.ForkID == unbounded.Anchor.ForkID {
		t.Fatalf("fixture puts anchor first (%+v); need an anchor outside top=1", first)
	}

	capped := runCoverageJSON(t, coverageFit+"&"+anchor+"&top=1")
	if len(capped.Builds) != 1 {
		t.Fatalf("anchored top=1 returned %d builds, want 1", len(capped.Builds))
	}
	if capped.Builds[0].FrameID == capped.Anchor.FrameID && capped.Builds[0].Size == capped.Anchor.Size && capped.Builds[0].ForkID == capped.Anchor.ForkID {
		t.Errorf("anchored top=1 kept the out-of-cap anchor in builds: %+v", capped.Builds[0])
	}
	if !reflect.DeepEqual(capped.Anchor, unbounded.Anchor) {
		t.Errorf("capped anchor = %+v, want %+v", capped.Anchor, unbounded.Anchor)
	}
}

func TestRunCoverageForkFilterCanMatchNoBuilds(t *testing.T) {
	// The fixture offers the Lithic rigid fork and a SID, no Fox 34 variants.
	const filter = "&fork=fox34_120-534x51"
	result := runCoverageJSON(t, coverageFit+filter)
	if result.RowCount != 0 || result.Builds == nil || len(result.Builds) != 0 || result.Anchor != nil {
		t.Fatalf("result = %+v, want zero rows, an empty builds array and no anchor", result)
	}

	result = runCoverageJSON(t, coverageAnchorFit+"&"+coverageAnchor+filter)
	if result.RowCount != 0 || result.Builds == nil || len(result.Builds) != 0 {
		t.Errorf("result = %+v, want zero rows and an empty builds array", result)
	}
	if result.Anchor == nil || result.Anchor.FrameID != "otso-fenrir-stainless" || result.Anchor.Size != "L" || result.Anchor.ForkID != coverageSuspension {
		t.Errorf("anchor = %+v, want the full SID reference build", result.Anchor)
	}
}

func TestRunCoverageHelp(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"coverage", "--help"}} {
		code, stdout, stderr := runCLI(args...)
		if code != 0 || stderr != "" || !strings.Contains(stdout, "bikegeo coverage [query]") {
			t.Errorf("%v: exit %d, stdout %q, stderr %q; want success with coverage syntax", args, code, stdout, stderr)
		}
	}
	_, stdout, _ := runCLI("coverage", "--help")
	if !strings.Contains(stdout, "top=1 can return multiple builds") {
		t.Error("coverage help omits the exception to the top cap for tied leaders")
	}
	for _, text := range []string{
		"each key has one role",
		"Different filter keys combine with AND; repeats of one key with OR",
		"all (default), rigid, suspension, suspension travel in mm",
		"catalog model ID, or variant ID",
		"Repeat to keep any match",
		"anchor                   full build readout",
		"mark_brp_angle_delta",
		"target                   brp_height_mm and brp_angle_deg",
		"builds[].brp_reach",
		"builds[].landmarks",
		"builds[].fork            travel_mm, sag_pct, rigid, a2c_mm and offset_mm",
		"builds[].handling        dynamic trail_mm, leveled bb_drop_mm",
		"horizontal rear_center_mm and wheelbase_mm",
		"builds[].handling_vs_anchor",
		"each handling value as build minus anchor",
		"The anchor is a reference reported in anchor",
		"It appears in builds only when the filter selects it",
		"coverage (default): most fits (fit_count) first",
		"nominal (default) or uncertainty",
		"how far off the measured position may be",
		"No key changes the",
		"builds[].min_fit_count, max_fit_count",
		"builds[].frontier",
		"on_frontier",
		"beaten_by",
		"the caps never cut the frontier",
		"(overlap.shared) first; needs an anchor",
	} {
		if !strings.Contains(stdout, text) {
			t.Errorf("coverage help omits %q", text)
		}
	}
	for _, stale := range []string{
		"even when its fork falls outside the filter",
		"takes a cap slot only when",
		"With an anchor, fewest anchor-only fits sort first",
	} {
		if strings.Contains(stdout, stale) {
			t.Errorf("coverage help still contains old anchor wording %q", stale)
		}
	}
}

func TestRunCoverageRejectsInvalidInput(t *testing.T) {
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"fork=basis"}, "fork"},
		{[]string{"fork="}, "fork"},
		{[]string{"fork=unknown"}, "fork"},
		{[]string{"fork=90"}, "fork"},
		{[]string{"fork=sid_d1_999_sag15"}, "fork"},
		{[]string{"top=1&top=2"}, "top"},
		{[]string{"mark_brp_angle_delta=rearward"}, "mark_brp_angle_delta"},
		{[]string{"mark_brp_angle_delta=NaN"}, "mark_brp_angle_delta"},
		{[]string{"mark_brp_angle_delta=2&mark_brp_angle_delta=2.0"}, "mark_brp_angle_delta"},
		{[]string{"post=nope"}, "nope"},
		{[]string{"top=-1"}, "top"},
		{[]string{"scenarios=foo"}, "scenarios"},
		{[]string{"scenarios=nominal&scenarios=uncertainty"}, "scenarios"},
		{[]string{"brp_x=bad&brp_y=700"}, "brp_x"},
		{[]string{"post=%zz"}, "invalid query"},
		{[]string{"brp_x=0&brp_y=0"}, "BB to BRP distance"},
		{[]string{"brp_x=-200&brp_y=700&grip_x=-200&grip_y=700"}, "BRP to HandGrip distance"},
		{[]string{"brp_x=1.7e308&brp_y=1.7e308"}, "BB to BRP distance must be finite"},
		{[]string{"brp_x=-1.7e308&brp_y=700&grip_x=1.7e308&grip_y=700"}, "BRP to HandGrip distance must be finite"},
		{[]string{"top=1", "top=2"}, "Usage: bikegeo coverage [query]"},
		{[]string{coverageAnchorFrame}, "anchor_size"},
		{[]string{"anchor_frame=missing&" + coverageAnchorSize + "&" + coverageAnchorFork}, "anchor_frame"},
		{[]string{coverageAnchorFrame + "&" + coverageAnchorSize + "&anchor_fork=missing"}, "anchor_fork"},
	} {
		code, stdout, stderr := runCLI(append([]string{"coverage"}, test.args...)...)
		if code != 2 || stdout != "" || !strings.Contains(stderr, test.want) {
			t.Errorf("%v: exit %d, stdout %q, stderr %q; want exit 2 with %q", test.args, code, stdout, stderr, test.want)
		}
	}
}

func TestRunCoverageAnchorMissingFromRequestedFrames(t *testing.T) {
	var stdout, stderr bytes.Buffer
	raw := coverageFit + "&" + coverageAnchorFrame + "&anchor_size=XL&" + coverageAnchorFork
	if code := runWith(coverageFrames, withOvalArgs([]string{"coverage", raw}), nil, &stdout, &stderr); code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "names no row") {
		t.Errorf("missing anchor row: exit %d, stdout %q, stderr %q; want exit 1 with an anchor error", code, stdout.String(), stderr.String())
	}
}

func TestRunCoverageInternalFailure(t *testing.T) {
	var stdout, stderr bytes.Buffer
	noFrames := func() []compare.Frame { return nil }
	if code := runWith(noFrames, withOvalArgs([]string{"coverage"}), nil, &stdout, &stderr); code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "at least one frame") {
		t.Errorf("no frames: exit %d, stdout %q, stderr %q; want exit 1 with an error", code, stdout.String(), stderr.String())
	}
	stderr.Reset()
	if code := runWith(coverageFrames, withOvalArgs([]string{"coverage", coverageFit}), nil, failingWriter{}, &stderr); code != 1 || !strings.Contains(stderr.String(), "encode JSON") {
		t.Errorf("failing stdout: exit %d, stderr %q; want exit 1 with an encoder error", code, stderr.String())
	}
}

func TestRunCoverageOrdersByAnchorOverlap(t *testing.T) {
	result := runCoverageJSON(t, coverageAnchorFit+"&"+coverageAnchor+"&order=anchor_overlap")
	if result.Anchor == nil || len(result.Builds) < 2 {
		t.Fatalf("got anchor %+v and %d builds, want an anchor and several builds", result.Anchor, len(result.Builds))
	}
	for i, build := range result.Builds {
		if build.Overlap == nil {
			t.Fatalf("build %d has no overlap", i)
		}
		if build.Overlap.Shared+build.Overlap.AnchorOnly != result.Anchor.FitCount {
			t.Errorf("build %d: shared %d + anchor-only %d, want the anchor's %d fits",
				i, build.Overlap.Shared, build.Overlap.AnchorOnly, result.Anchor.FitCount)
		}
		if i == 0 {
			continue
		}
		previous := result.Builds[i-1]
		if build.Overlap.Shared > previous.Overlap.Shared ||
			build.Overlap.Shared == previous.Overlap.Shared && build.FitCount > previous.FitCount {
			t.Errorf("build %d (%d shared, %d fits) sorts after build %d (%d shared, %d fits)",
				i, build.Overlap.Shared, build.FitCount, i-1, previous.Overlap.Shared, previous.FitCount)
		}
	}
}

func TestRunCoverageTargetFitParityWithBike(t *testing.T) {
	frames := func() []compare.Frame {
		var out []compare.Frame
		for _, f := range query.CatalogFrames() {
			switch f.ID {
			case "surly-krampus":
				f.Sizes = slices.DeleteFunc(f.Sizes, func(sz compare.Size) bool {
					return sz.Name != "S" && sz.Name != "XL"
				})
				f.Forks = slices.DeleteFunc(f.Forks, func(fk compare.Fork) bool {
					return fk.ID != "fox34_120-534x44"
				})
				out = append(out, f)
			case "otso-fenrir-stainless":
				f.Sizes = slices.DeleteFunc(f.Sizes, func(sz compare.Size) bool {
					return sz.Name != "M" && sz.Name != "L"
				})
				f.Forks = slices.DeleteFunc(f.Forks, func(fk compare.Fork) bool {
					return fk.ID != coverageRigidFork && fk.ID != coverageSuspension
				})
				out = append(out, f)
			}
		}
		return out
	}

	const (
		reachedQuery  = "post=redshift_shockstop_pro&brp_x=-216.2&brp_y=714.0&grip_x=472.7&grip_y=689.1"
		farHandsQuery = "post=redshift_shockstop_pro&brp_x=-216.2&brp_y=714.0&grip_x=650.0&grip_y=689.1"
	)

	type bikeParityOut struct {
		Builds *struct {
			Builds []struct {
				Status    fit.Status `json:"status"`
				Placement struct {
					Settings struct {
						SagPct float64 `json:"sag_pct"`
					} `json:"settings"`
					Frameset struct {
						EffectiveA2cMm float64 `json:"effective_a2c_mm"`
						ForkRakeMm     float64 `json:"fork_rake_mm"`
					} `json:"frameset"`
					Summary struct {
						TrailMm         float64 `json:"trail_mm"`
						LeveledBbDropMm float64 `json:"leveled_bb_drop_mm"`
						RearCenterMm    float64 `json:"rear_center_mm"`
						WheelbaseMm     float64 `json:"wheelbase_mm"`
					} `json:"summary"`
				} `json:"placement"`
			} `json:"builds"`
		} `json:"builds"`
	}

	seenStatus := make(map[fit.Status]bool)
	for _, raw := range []string{reachedQuery, farHandsQuery} {
		values, err := url.ParseQuery(raw + "&" + ovalQuery)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := query.ParseCoverage(querytest.WithEntrySettings(values, querytest.Coverage))
		if err != nil {
			t.Fatal(err)
		}
		parsed.Request.Frames = frames()
		coreResult, err := compare.CompareCoverage(parsed.Request)
		if err != nil {
			t.Fatal(err)
		}
		nominalPassesByKey := make(map[compare.RowKey]bool, len(coreResult.Shortlist)+len(coreResult.Dominated))
		for _, row := range slices.Concat(coreResult.Shortlist, coreResult.Dominated) {
			nominalPassesByKey[row.Key()] = row.Directions.NominalCenterPasses
		}

		covOut := runCoverageWithFrames(t, raw, frames)
		if len(covOut.Builds) == 0 {
			t.Fatalf("%q: coverage returned no builds", raw)
		}

		for _, b := range covOut.Builds {
			key := compare.RowKey{FrameID: b.FrameID, Size: b.Size, ForkID: b.ForkID}
			nominalPasses, ok := nominalPassesByKey[key]
			if !ok {
				t.Fatalf("missing core row for %+v", key)
			}

			var stdout, stderr bytes.Buffer
			if code := runWith(frames, []string{"bike", "?" + b.BikeQuery}, nil, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
				t.Fatalf("bike %q: exit %d, stderr %q", b.BikeQuery, code, stderr.String())
			}
			var bikeOut bikeParityOut
			if err := json.Unmarshal(stdout.Bytes(), &bikeOut); err != nil {
				t.Fatalf("decode bike JSON for %+v: %v", key, err)
			}
			if bikeOut.Builds == nil || len(bikeOut.Builds.Builds) == 0 {
				t.Fatalf("bike %q returned no ranked builds", b.BikeQuery)
			}
			top := bikeOut.Builds.Builds[0]
			seenStatus[top.Status] = true

			assertNear(t, b.Size+"/"+b.ForkID+" sag", b.Fork.SagPct, top.Placement.Settings.SagPct, 1e-9)
			assertNear(t, b.Size+"/"+b.ForkID+" A2C", b.Fork.A2cMm, top.Placement.Frameset.EffectiveA2cMm, 1e-9)
			assertNear(t, b.Size+"/"+b.ForkID+" offset", b.Fork.OffsetMm, top.Placement.Frameset.ForkRakeMm, 1e-9)
			assertNear(t, b.Size+"/"+b.ForkID+" trail", b.Handling.TrailMm, top.Placement.Summary.TrailMm, 1e-9)
			assertNear(t, b.Size+"/"+b.ForkID+" BB drop", b.Handling.BbDropMm, top.Placement.Summary.LeveledBbDropMm, 1e-9)
			assertNear(t, b.Size+"/"+b.ForkID+" rear center", b.Handling.RearCenterMm, top.Placement.Summary.RearCenterMm, 1e-9)
			assertNear(t, b.Size+"/"+b.ForkID+" wheelbase", b.Handling.WheelbaseMm, top.Placement.Summary.WheelbaseMm, 1e-9)

			wantPasses := top.Status == fit.StatusReached
			if nominalPasses != wantPasses {
				t.Errorf("%s/%s/%s (%s): coverage nominal pass = %t, bike top status = %q (want %t)",
					b.FrameID, b.Size, b.ForkID, raw, nominalPasses, top.Status, wantPasses)
			}
		}
	}

	for _, wantStatus := range []fit.Status{fit.StatusReached, fit.StatusHandsOutOfRange, fit.StatusRearLimit} {
		if !seenStatus[wantStatus] {
			t.Errorf("parity fixture did not cover status %q (seen %v)", wantStatus, seenStatus)
		}
	}
}
