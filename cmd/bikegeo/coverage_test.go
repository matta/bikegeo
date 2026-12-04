package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/query"
)

const (
	coverageFit        = "post=setback_25&brp_x=-219.000123&brp_y=713.1&grip_x=481&grip_y=726"
	coverageRigidFork  = "lithic_carbon_mountain-495x44"
	coverageSuspension = "sid_d1_100_sag20"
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

func runCoverageJSON(t *testing.T, raw string) query.CoverageResult {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if code := runWith(coverageFrames, []string{"coverage", "?" + raw}, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("coverage %q: exit %d, stderr %q", raw, code, stderr.String())
	}
	if !strings.HasPrefix(stdout.String(), "{\n  \"") {
		t.Error("coverage JSON is not indented")
	}
	var result query.CoverageResult
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("decode coverage JSON: %v", err)
	}
	return result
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
}

func TestRunCoverageRejectsInvalidInput(t *testing.T) {
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"fork=basis"}, "fork"},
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
	} {
		code, stdout, stderr := runCLI(append([]string{"coverage"}, test.args...)...)
		if code != 2 || stdout != "" || !strings.Contains(stderr, test.want) {
			t.Errorf("%v: exit %d, stdout %q, stderr %q; want exit 2 with %q", test.args, code, stdout, stderr, test.want)
		}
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
