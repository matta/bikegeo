package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/query"
)

const (
	coverageFit         = "post=setback_25&brp_x=-219.000123&brp_y=713.1&grip_x=481&grip_y=726"
	coverageRigidFork   = "lithic_carbon_mountain-495x44"
	coverageSuspension  = "sid_d1_100_sag20"
	coverageAnchorFit   = "post=setback_25&brp_x=-218&brp_y=730&grip_x=435&grip_y=750"
	coverageAnchorFrame = "anchor_frame=otso-fenrir-stainless"
	coverageAnchorSize  = "anchor_size=L"
	coverageAnchorFork  = "anchor_fork=" + coverageSuspension
	coverageAnchor      = coverageAnchorFrame + "&" + coverageAnchorSize + "&" + coverageAnchorFork
)

// coverageFrames keeps two Fenrir sizes with a rigid fork and a suspension
// fork that overrides its travel class's sag.
func coverageFrames() []compare.Frame {
	for _, frame := range query.CatalogFrames() {
		if frame.ID == "otso-fenrir-stainless" {
			frame.Sizes = slices.DeleteFunc(frame.Sizes, func(size compare.Size) bool {
				return size.Name != "M" && size.Name != "L"
			})
			frame.Forks = slices.DeleteFunc(frame.Forks, func(fork compare.Fork) bool {
				return fork.ID != coverageRigidFork && fork.ID != coverageSuspension
			})
			return []compare.Frame{frame}
		}
	}
	panic("catalog has no otso-fenrir-stainless")
}

func coverageJSON(t *testing.T, raw string) []byte {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if code := runWith(coverageFrames, []string{"coverage", "?" + raw}, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("coverage %q: exit %d, stderr %q", raw, code, stderr.String())
	}
	if !strings.HasPrefix(stdout.String(), "{\n  \"") {
		t.Error("coverage JSON is not indented")
	}
	return stdout.Bytes()
}

func runCoverageJSON(t *testing.T, raw string) query.CoverageResult {
	t.Helper()
	var result query.CoverageResult
	if err := json.Unmarshal(coverageJSON(t, raw), &result); err != nil {
		t.Fatalf("decode coverage JSON: %v", err)
	}
	return result
}

func TestRunCoverageOverlapJSON(t *testing.T) {
	for _, test := range []struct {
		name, raw string
		anchored  bool
	}{
		{name: "unanchored", raw: coverageFit},
		{name: "anchored", raw: coverageAnchorFit + "&" + coverageAnchor, anchored: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var wire struct {
				Anchor json.RawMessage              `json:"anchor"`
				Builds []map[string]json.RawMessage `json:"builds"`
			}
			if err := json.Unmarshal(coverageJSON(t, test.raw), &wire); err != nil {
				t.Fatal(err)
			}
			if (wire.Anchor != nil) != test.anchored {
				t.Fatalf("anchor JSON = %s, want present = %t", wire.Anchor, test.anchored)
			}
			if test.anchored {
				var fields map[string]json.RawMessage
				if err := json.Unmarshal(wire.Anchor, &fields); err != nil {
					t.Fatal(err)
				}
				if keys := slices.Sorted(maps.Keys(fields)); !slices.Equal(keys, []string{"fit_count", "fork_id", "frame_id", "size"}) {
					t.Errorf("anchor keys = %v, want fit_count, fork_id, frame_id, size", keys)
				}
			}
			if len(wire.Builds) == 0 {
				t.Fatal("coverage returned no builds")
			}
			for _, build := range wire.Builds {
				overlap, present := build["overlap"]
				if present != test.anchored {
					t.Fatalf("build overlap JSON = %s, want present = %t", overlap, test.anchored)
				}
				if present {
					var counts map[string]int
					if err := json.Unmarshal(overlap, &counts); err != nil {
						t.Fatal(err)
					}
					if keys := slices.Sorted(maps.Keys(counts)); !slices.Equal(keys, []string{"anchor_only", "build_only", "shared"}) {
						t.Errorf("overlap keys = %v, want anchor_only, build_only, shared", keys)
					}
				}
			}
		})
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
		if bike.Frame.ID != anchor.FrameID || bike.Size.Name != anchor.Size || bike.ForkID != anchor.ForkID || bike.Params.SagPct != build.SagPct {
			t.Errorf("bike_query %q did not rebuild the anchor at %v%% sag", build.BikeQuery, build.SagPct)
		}
	}
	if anchorRows != 1 {
		t.Errorf("anchor appears %d times in builds, want once", anchorRows)
	}
}

func TestRunCoverageKeepsCoreRowsInOrder(t *testing.T) {
	const raw = coverageFit + "&top=2&top_per_frame=2"
	values, err := url.ParseQuery(raw)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := query.ParseCoverage(values)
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
	keys := []string{"brp_x", "brp_y", "fork", "fork_options", "frame", "grip_x", "grip_y", "post", "size"}
	for _, build := range result.Builds {
		values, err := url.ParseQuery(build.BikeQuery)
		if err != nil {
			t.Fatal(err)
		}
		if got := slices.Sorted(maps.Keys(values)); !slices.Equal(got, keys) {
			t.Errorf("bike_query keys = %v, want %v", got, keys)
		}
		bike, err := query.ParseBike(values)
		if err != nil {
			t.Fatalf("bike_query %q: %v", build.BikeQuery, err)
		}
		if bike.Frame.ID != build.FrameID || bike.Size.Name != build.Size || bike.ForkID != build.ForkID || bike.Params.SagPct != build.SagPct {
			t.Errorf("bike_query %q resolved to %s %s %s at %v%% sag, want %s %s %s at %v%% sag",
				build.BikeQuery, bike.Frame.ID, bike.Size.Name, bike.ForkID, bike.Params.SagPct, build.FrameID, build.Size, build.ForkID, build.SagPct)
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

func TestRunCoverageMarksRigidForks(t *testing.T) {
	result := runCoverageJSON(t, coverageFit)
	rigid, suspension := false, false
	for _, build := range result.Builds {
		switch build.ForkID {
		case coverageRigidFork:
			rigid = true
			if !build.Rigid {
				t.Errorf("%s: rigid = false, want true", build.ForkID)
			}
		case coverageSuspension:
			suspension = true
			if build.Rigid {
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
	if code := runWith(frames, []string{"coverage", coverageFit + "&fork=rigid"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	var result query.CoverageResult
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

func TestRunCoverageForkFilterKeepsExactAnchor(t *testing.T) {
	result := runCoverageJSON(t, coverageAnchorFit+"&"+coverageAnchor+"&fork=rigid")
	if result.Anchor == nil {
		t.Fatal("filtered coverage omitted the reference build")
	}
	// M and L each offer the rigid fork. Only the anchor size keeps the SID.
	if result.RowCount != 3 || len(result.Builds) != 3 {
		t.Fatalf("row count = %d, kept builds = %d, want two rigid builds and the anchor", result.RowCount, len(result.Builds))
	}
	anchorRows := 0
	for _, build := range result.Builds {
		if build.Rigid {
			continue
		}
		if build.FrameID != "otso-fenrir-stainless" || build.Size != "L" || build.ForkID != coverageSuspension {
			t.Errorf("unexpected suspension build: %s %s %s", build.FrameID, build.Size, build.ForkID)
			continue
		}
		anchorRows++
		if build.Overlap == nil || *build.Overlap != (query.CoverageOverlap{Shared: result.Anchor.FitCount}) {
			t.Errorf("anchor overlap = %+v, want %d shared and zero exclusive", build.Overlap, result.Anchor.FitCount)
		}
	}
	if anchorRows != 1 {
		t.Errorf("anchor appears %d times, want once", anchorRows)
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
	if result.RowCount != 1 || len(result.Builds) != 1 || result.Builds[0].ForkID != coverageSuspension || result.Builds[0].Size != "L" {
		t.Errorf("result = %+v, want the SID anchor as the sole build", result)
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
		"all (default), rigid, suspension, suspension travel in mm",
		"catalog model ID, or variant ID",
		"Repeat to keep any match",
		"even when its fork falls outside the filter",
	} {
		if !strings.Contains(stdout, text) {
			t.Errorf("coverage help omits %q", text)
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
		{[]string{"post=nope"}, "nope"},
		{[]string{"top=-1"}, "top"},
		{[]string{"brp_x=bad&brp_y=700"}, "brp_x"},
		{[]string{"post=%zz"}, "invalid query"},
		{[]string{"brp_x=0&brp_y=0"}, "BB to BRP distance"},
		{[]string{"brp_x=-200&brp_y=700&grip_x=-200&grip_y=700"}, "BRP to HandGrip distance"},
		{[]string{"brp_x=1.7e308&brp_y=1.7e308"}, "BB to BRP distance must be finite"},
		{[]string{"brp_x=-1.7e308&brp_y=700&grip_x=1.7e308&grip_y=700"}, "BRP to HandGrip distance must be finite"},
		{[]string{"top=1", "top=2"}, "Usage: bikegeo coverage [query]"},
		{[]string{coverageAnchorFrame}, "anchor_size"},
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
	if code := runWith(coverageFrames, []string{"coverage", raw}, &stdout, &stderr); code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "names no row") {
		t.Errorf("missing anchor row: exit %d, stdout %q, stderr %q; want exit 1 with an anchor error", code, stdout.String(), stderr.String())
	}
}

func TestRunCoverageInternalFailure(t *testing.T) {
	var stdout, stderr bytes.Buffer
	noFrames := func() []compare.Frame { return nil }
	if code := runWith(noFrames, []string{"coverage"}, &stdout, &stderr); code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "at least one frame") {
		t.Errorf("no frames: exit %d, stdout %q, stderr %q; want exit 1 with an error", code, stdout.String(), stderr.String())
	}
	stderr.Reset()
	if code := runWith(coverageFrames, []string{"coverage", coverageFit}, failingWriter{}, &stderr); code != 1 || !strings.Contains(stderr.String(), "encode JSON") {
		t.Errorf("failing stdout: exit %d, stderr %q; want exit 1 with an encoder error", code, stderr.String())
	}
}
