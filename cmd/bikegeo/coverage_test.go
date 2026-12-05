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

func TestRunCoverageAnchorOrder(t *testing.T) {
	for _, test := range []struct {
		name, fit, anchor string
		wantReordered     bool
	}{
		{"overlap before fit count", coverageAnchorFit, coverageAnchor, true},
		{"ties preserve unanchored order", coverageFit, coverageAnchorFrame + "&anchor_size=M&" + coverageAnchorFork, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			unanchored := runCoverageJSON(t, test.fit)
			anchored := runCoverageJSON(t, test.fit+"&"+test.anchor)
			if len(anchored.Builds) != len(unanchored.Builds) || len(anchored.Builds) < 2 {
				t.Fatalf("anchored and unanchored runs should keep all fixture builds, got %d and %d", len(anchored.Builds), len(unanchored.Builds))
			}
			positions := make(map[string]int)
			for index, build := range unanchored.Builds {
				positions[build.BikeQuery] = index
			}
			var reordered, tied bool
			for index := 1; index < len(anchored.Builds); index++ {
				previous, current := anchored.Builds[index-1], anchored.Builds[index]
				if previous.Overlap == nil || current.Overlap == nil {
					t.Fatal("anchored builds must report overlap")
				}
				sameLoss := previous.Overlap.AnchorOnly == current.Overlap.AnchorOnly
				aheadWithoutAnchor := positions[current.BikeQuery] < positions[previous.BikeQuery]
				if previous.Overlap.AnchorOnly > current.Overlap.AnchorOnly || (sameLoss && aheadWithoutAnchor) {
					t.Errorf("build %d has overlap %+v and unanchored position %d before build %d with overlap %+v and unanchored position %d",
						index-1, previous.Overlap, positions[previous.BikeQuery], index, current.Overlap, positions[current.BikeQuery])
				}
				reordered = reordered || aheadWithoutAnchor
				tied = tied || (sameLoss && previous.FitCount == current.FitCount)
			}
			if test.wantReordered && !reordered {
				t.Error("fixture should place a lower-coverage build ahead because it preserves more of the anchor's fits")
			}
			if !test.wantReordered && (!tied || reordered) {
				t.Error("fixture should exercise tied builds in unanchored order")
			}
		})
	}
}

func TestRunCoverageAnchorSurvivesCaps(t *testing.T) {
	raw := coverageAnchorFit + "&" + coverageAnchor
	full := runCoverageJSON(t, raw)
	if len(full.Builds) < 3 || full.Builds[0].Size != "L" || full.Builds[0].ForkID != coverageRigidFork || full.Builds[1].ForkID != coverageSuspension {
		t.Fatal("fixture needs a non-anchor first, then the anchor, with more builds following")
	}
	for _, capQuery := range []string{"top=1", "top_per_frame=1"} {
		t.Run(capQuery, func(t *testing.T) {
			result := runCoverageJSON(t, raw+"&"+capQuery)
			if result.RowCount != full.RowCount || len(result.Builds) != 2 ||
				result.Builds[0].BikeQuery != full.Builds[0].BikeQuery || result.Builds[1].BikeQuery != full.Builds[1].BikeQuery {
				t.Errorf("got %d total rows and builds %+v, want %d rows with the anchored leader and the anchor kept", result.RowCount, result.Builds, full.RowCount)
			}
		})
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
		{[]string{coverageAnchorFrame}, "anchor_size"},
		{[]string{coverageAnchorSize}, "anchor_frame"},
		{[]string{coverageAnchorFork}, "anchor_frame"},
		{[]string{coverageAnchorSize + "&" + coverageAnchorFork}, "anchor_frame"},
		{[]string{coverageAnchorFrame + "&" + coverageAnchorFork}, "anchor_size"},
		{[]string{coverageAnchorFrame + "&" + coverageAnchorSize}, "anchor_fork"},
		{[]string{"anchor_frame=unknown&" + coverageAnchorSize + "&" + coverageAnchorFork}, "anchor_frame"},
		{[]string{coverageAnchorFrame + "&anchor_size=unknown&" + coverageAnchorFork}, "anchor_size"},
		{[]string{coverageAnchorFrame + "&" + coverageAnchorSize + "&anchor_fork=surly_krampus_483"}, "anchor_fork"},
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
