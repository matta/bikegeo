package compare_test

import (
	"cmp"
	"reflect"
	"runtime"
	"slices"
	"testing"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/compare"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
)

// twinKrampusRequest is the fixture request with a second, identical copy of
// the Krampus frame under a later frame ID. Every twin row ties its original
// exactly on build rank, so only the frame ID orders the pair, and the pruning
// cutoffs fall between exact ties.
func twinKrampusRequest() compare.Request {
	req := fixtureRequest()
	twin := fixtureFrames()[0]
	twin.ID = krampusFrameID + "-twin"
	req.Frames = append(req.Frames, twin)
	return req
}

// referenceRow is one row built without Rank, with its declared size and fork
// positions for the row order.
type referenceRow struct {
	row              compare.Row
	sizeIdx, forkIdx int
}

// referenceRows builds every row of req independently of Rank and
// FitFrontBuilds: it attaches and evaluates every spacer stack and stem on the
// row's fitted rear setup, and keeps the best by fit.CompareBuilds. The rows
// come back in the documented row order: build rank, then frame ID, declared
// size order, and declared fork order.
func referenceRows(t *testing.T, req compare.Request) []referenceRow {
	t.Helper()
	oval := standardOval()
	var out []referenceRow
	for _, f := range req.Frames {
		for si, sz := range f.Sizes {
			for fi, fk := range f.Forks {
				sag := req.ForkSagPct[fk.ID]
				fork, err := fk.Build(sag)
				if err != nil {
					t.Fatal(err)
				}
				cup := sz.Frame.DefaultLowerCup()
				if fk.LowerCup != (parts.LowerCupSetup{}) {
					cup = fk.LowerCup
				}
				fs, err := assembly.MateFrameset(sz.Frame, cup, req.UpperStackMm, fork, req.Wheels)
				if err != nil {
					t.Fatal(err)
				}
				rearDoF, err := assembly.OpenRearCockpit(fs, req.Seatpost, req.Saddle, req.SaddleTopPitchDeg)
				if err != nil {
					t.Fatal(err)
				}
				targetBRP, _ := req.Target.BRP()
				rear, err := fit.FitRear(rearDoF, targetBRP)
				if err != nil {
					t.Fatal(err)
				}
				maxSpacers := fs.Steerer().AllowedSpacers().Max()
				var builds []fit.Build
				for i := 0; float64(i)*req.SpacerStepMm <= maxSpacers+1e-9; i++ {
					spacers := min(float64(i)*req.SpacerStepMm, maxSpacers)
					for _, opt := range req.Stems {
						evaluated, err := rear.AttachAndEvaluate(spacers, opt.Part, req.Handlebar, req.Target.Hands(), oval)
						if err != nil {
							t.Fatal(err)
						}
						builds = append(builds, evaluated)
					}
				}
				slices.SortFunc(builds, fit.CompareBuilds)
				out = append(out, referenceRow{
					row: compare.Row{
						FrameID: f.ID, Size: sz.Name, ForkID: fk.ID, SagPct: sag,
						Build: builds[0], Evaluated: len(builds),
					},
					sizeIdx: si, forkIdx: fi,
				})
			}
		}
	}
	slices.SortFunc(out, func(a, b referenceRow) int {
		return cmp.Or(
			fit.CompareBuilds(a.row.Build, b.row.Build),
			cmp.Compare(a.row.FrameID, b.row.FrameID),
			cmp.Compare(a.sizeIdx, b.sizeIdx),
			cmp.Compare(a.forkIdx, b.forkIdx),
		)
	})
	return out
}

// pruneReference keeps rows in order, at most topPerFrame per frame and top
// overall; 0 keeps all.
func pruneReference(rows []referenceRow, topPerFrame, top int) []compare.Row {
	var kept []compare.Row
	perFrame := map[string]int{}
	for _, r := range rows {
		if topPerFrame > 0 && perFrame[r.row.FrameID] >= topPerFrame {
			continue
		}
		if top > 0 && len(kept) >= top {
			break
		}
		kept = append(kept, r.row)
		perFrame[r.row.FrameID]++
	}
	return kept
}

func sameRow(a, b compare.Row) bool {
	return a.FrameID == b.FrameID && a.Size == b.Size && a.ForkID == b.ForkID && a.SagPct == b.SagPct &&
		a.Evaluated == b.Evaluated && a.Build.Status() == b.Build.Status() &&
		a.Build.GripR() == b.Build.GripR() && reflect.DeepEqual(a.Build.Placement(), b.Build.Placement())
}

// TestRankMatchesExhaustiveReference checks that Rank returns exactly the
// independently built and sorted rows, pruned at every per-frame and overall
// cutoff, including cutoffs that fall between exact ties.
func TestRankMatchesExhaustiveReference(t *testing.T) {
	req := twinKrampusRequest()
	ref := referenceRows(t, req)

	tiedCutoff := false
	for k := 1; k < len(ref); k++ {
		if fit.CompareBuilds(ref[k-1].row.Build, ref[k].row.Build) == 0 {
			tiedCutoff = true
		}
	}
	if !tiedCutoff {
		t.Fatal("no two adjacent rows tie on build rank; the twin frame should create ties")
	}

	evaluated := 0
	for _, r := range ref {
		evaluated += r.row.Evaluated
	}
	for _, topPerFrame := range []int{0, 1, 2, 3, 7} {
		for top := 0; top <= len(ref)+1; top++ {
			req.TopPerFrame, req.Top = topPerFrame, top
			got, err := compare.Rank(req)
			if err != nil {
				t.Fatal(err)
			}
			want := pruneReference(ref, topPerFrame, top)
			if got.RowCount != len(ref) || got.Evaluated != evaluated {
				t.Fatalf("top_per_frame %d top %d: RowCount %d Evaluated %d, want %d and %d", topPerFrame, top, got.RowCount, got.Evaluated, len(ref), evaluated)
			}
			if !slices.EqualFunc(got.Rows, want, sameRow) {
				t.Fatalf("top_per_frame %d top %d: rows differ from the exhaustive reference", topPerFrame, top)
			}
		}
	}
}

// TestRankIsDeterministicAcrossWorkers compares the serial path with the
// worker pool, repeated, on a request with exact ties between rows.
func TestRankIsDeterministicAcrossWorkers(t *testing.T) {
	prev := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(prev)
	serial, err := compare.Rank(twinKrampusRequest())
	if err != nil {
		t.Fatal(err)
	}
	runtime.GOMAXPROCS(8)
	for i := range 5 {
		pooled, err := compare.Rank(twinKrampusRequest())
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(pooled, serial) {
			t.Fatalf("run %d: the worker pool's ranking differs from the serial ranking", i)
		}
	}
}

// standardOval is the 10 x 20 mm, 60 degree grip oval these tests fit with.
func standardOval() fit.GripOval {
	oval, err := fit.NewGripOval(10, 20, 60)
	if err != nil {
		panic(err)
	}
	return oval
}
