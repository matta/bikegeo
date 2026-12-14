// Package compare compares bikes across frames. It expands frame, size, and
// fork rows (each fork at its requested sag) and either orders each row's winning
// build, fitted with fit.FitFrontBuilds, or counts each row's fit coverage
// around a set of target scenarios and shortlists the rows no other row
// dominates. It never imports catalog: callers pass frames, parts, and targets
// as arguments.
package compare

import (
	"cmp"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// Frame is one frame model offered for comparison.
type Frame struct {
	ID    string
	Sizes []Size // declared order
	Forks []Fork // declared order
}

// Size is one frame size as compare installs it. Callers set sliding
// dropouts to max chainstay before constructing Frame.
type Size struct {
	Name  string
	Frame parts.Frame
}

// Fork is one physical fork variant the frame supports. LowerCup is the lower
// headset cup the fork installs with; the zero value installs
// Size.Frame.DefaultLowerCup().
type Fork struct {
	ID       string
	Travel   parts.ForkTravel
	LowerCup parts.LowerCupSetup
	// Build constructs the validated physical fork at sagPct (0 for rigid forks).
	Build func(sagPct float64) (parts.PhysicalFork, error)
}

// Request is one comparison. Rank evaluates every size and fork of every frame,
// each suspension fork at its seated sag (0% for a rigid fork).
type Request struct {
	Frames []Frame
	// ForkSagPct is the seated sag of each suspension fork, by Fork.ID. Every
	// suspension fork in Frames needs an entry; entries for forks not in Frames
	// are unused.
	ForkSagPct       map[string]float64
	Wheels           assembly.WheelSetup
	Seatpost         parts.Seatpost
	Saddle           parts.Saddle
	DynamicRailPitch pose.Deg
	UpperStackMm     float64
	MaxSpacersMm     float64
	Stems            []fit.StemOption
	SpacerStepMm     float64
	Handlebar        parts.Handlebar
	// HandlebarHeadingDeg is the handlebar's DynamicWorld heading in degrees
	// CCW from forward (0 is level).
	HandlebarHeadingDeg pose.Deg
	GripOval            fit.GripOval       // HandGrip acceptance region around the target
	Target              assembly.FitTarget // requires both BRP and HandGrip, with Hands
	TopPerFrame         int                // most rows kept per frame; 0 keeps all
	Top                 int                // most rows kept overall; 0 keeps all
}

// Row is one distinct (frame, size, fork) at the fork's requested sag, and its
// winning build.
type Row struct {
	LowerCup  parts.LowerCupSetup
	FrameID   string
	Size      string
	ForkID    string
	SagPct    float64
	Build     fit.Build
	Evaluated int // combinations FitFrontBuilds placed for this row

	sizeIndex int // position of Size in Frame.Sizes for deterministic tie-breaking
	forkIndex int // position of ForkID in Frame.Forks for deterministic tie-breaking
}

// Ranking is the result of Rank.
type Ranking struct {
	Rows      []Row // best first, after pruning
	RowCount  int   // distinct rows ranked before pruning
	Evaluated int   // combinations placed across every row
}

type expandedRow struct {
	frameID   string
	size      Size
	sizeIndex int
	fork      Fork
	forkIndex int
	sagPct    float64
	hasSag    bool // whether the request gave this fork a sag
}

// mate builds item's frameset: its fork at item's sag on its lower cup, with
// the steerer's spacer limit set to maxSpacersMm.
func (item expandedRow) mate(wheels assembly.WheelSetup, upperStackMm, maxSpacersMm float64) (*assembly.Frameset, error) {
	if item.fork.Travel.IsSuspension() && !item.hasSag {
		return nil, item.wrap(errors.New("suspension fork has no seated sag"))
	}
	fk, err := item.fork.Build(item.sagPct)
	if err != nil {
		return nil, item.wrap(err)
	}
	lowerCup := item.size.Frame.DefaultLowerCup()
	if item.fork.LowerCup != (parts.LowerCupSetup{}) {
		lowerCup = item.fork.LowerCup
	}
	fs, err := assembly.MateFrameset(item.size.Frame, lowerCup, upperStackMm, fk, wheels)
	if err != nil {
		return nil, item.wrap(err)
	}
	if maxSpacersMm != parts.DefaultMaxSpacersMm {
		fs, err = fs.WithMaxSpacers(maxSpacersMm)
		if err != nil {
			return nil, item.wrap(err)
		}
	}
	return fs, nil
}

func (item expandedRow) wrap(err error) error {
	return fmt.Errorf("frame %q size %q fork %q at %v%% sag: %w", item.frameID, item.size.Name, item.fork.ID, item.sagPct, err)
}

// expandRows lists every size and fork of every frame, each fork at its seated
// sag from sagPct, in declared order.
func expandRows(frames []Frame, sagPct map[string]float64) []expandedRow {
	var expanded []expandedRow
	for _, f := range frames {
		for si, sz := range f.Sizes {
			for fi, fk := range f.Forks {
				sag, hasSag := sagPct[fk.ID]
				expanded = append(expanded, expandedRow{
					frameID:   f.ID,
					size:      sz,
					sizeIndex: si,
					fork:      fk,
					forkIndex: fi,
					sagPct:    sag,
					hasSag:    hasSag,
				})
			}
		}
	}
	return expanded
}

func rankExpandedRow(req Request, frontOpts fit.FrontOptions, item expandedRow) (Row, error) {
	fs, err := item.mate(req.Wheels, req.UpperStackMm, req.MaxSpacersMm)
	if err != nil {
		return Row{}, err
	}
	rearDoF, err := assembly.OpenRearCockpit(fs, req.Seatpost, req.Saddle, req.DynamicRailPitch)
	if err != nil {
		return Row{}, item.wrap(err)
	}
	rear, err := fit.FitRear(rearDoF, *req.Target.BRP)
	if err != nil {
		return Row{}, item.wrap(err)
	}
	ranking, err := fit.FitFrontBuilds(rear, req.Target.Hands, req.GripOval, frontOpts, 1)
	if err != nil {
		return Row{}, item.wrap(err)
	}
	return Row{
		LowerCup:  fs.LowerCup(),
		FrameID:   item.frameID,
		Size:      item.size.Name,
		ForkID:    item.fork.ID,
		SagPct:    item.sagPct,
		Build:     ranking.Builds[0],
		Evaluated: ranking.Evaluated,
		sizeIndex: item.sizeIndex,
		forkIndex: item.forkIndex,
	}, nil
}

// Rank expands the requested rows, fits each row's winning build with
// fit.FitFrontBuilds, orders the rows best first, and prunes them.
func Rank(req Request) (Ranking, error) {
	if err := req.validate(); err != nil {
		return Ranking{}, err
	}

	frontOpts := fit.FrontOptions{
		Stems:               req.Stems,
		SpacerStepMm:        req.SpacerStepMm,
		Handlebar:           req.Handlebar,
		HandlebarHeadingDeg: req.HandlebarHeadingDeg,
	}

	expanded := expandRows(req.Frames, req.ForkSagPct)

	rows := make([]Row, len(expanded))
	workers := min(runtime.GOMAXPROCS(0), len(expanded))
	if workers <= 1 {
		for i, item := range expanded {
			row, err := rankExpandedRow(req, frontOpts, item)
			if err != nil {
				return Ranking{}, err
			}
			rows[i] = row
		}
	} else {
		errs := make([]error, len(expanded))
		var next atomic.Int64
		var failed atomic.Bool
		var wg sync.WaitGroup
		wg.Add(workers)
		for range workers {
			go func() {
				defer wg.Done()
				for !failed.Load() {
					i := int(next.Add(1) - 1)
					if i >= len(expanded) {
						return
					}
					row, err := rankExpandedRow(req, frontOpts, expanded[i])
					if err != nil {
						errs[i] = err
						failed.Store(true)
						return
					}
					rows[i] = row
				}
			}()
		}
		wg.Wait()
		for _, err := range errs {
			if err != nil {
				return Ranking{}, err
			}
		}
	}

	totalEvaluated := 0
	for _, row := range rows {
		totalEvaluated += row.Evaluated
	}

	slices.SortFunc(rows, compareRows)

	kept := make([]Row, 0, len(rows))
	perFrame := make(map[string]int, len(req.Frames))
	for _, row := range rows {
		if req.TopPerFrame > 0 && perFrame[row.FrameID] >= req.TopPerFrame {
			continue
		}
		kept = append(kept, row)
		perFrame[row.FrameID]++
		if req.Top > 0 && len(kept) >= req.Top {
			break
		}
	}

	return Ranking{
		Rows:      kept,
		RowCount:  len(rows),
		Evaluated: totalEvaluated,
	}, nil
}

func (r Request) validate() error {
	if err := validateFrames(r.Frames); err != nil {
		return err
	}
	if r.Seatpost == nil {
		return fmt.Errorf("compare needs a seatpost")
	}
	if !r.Handlebar.Valid() {
		return fmt.Errorf("compare needs a handlebar")
	}
	if !r.GripOval.Valid() {
		return fmt.Errorf("compare needs a grip oval")
	}
	if r.Target.BRP == nil {
		return fmt.Errorf("compare needs a BRP target")
	}
	if r.Target.HandGrip == nil {
		return fmt.Errorf("compare needs a HandGrip target")
	}
	if r.Target.Hands == nil {
		return fmt.Errorf("compare needs a hand relation for the HandGrip target")
	}
	return validatePruning(r.TopPerFrame, r.Top)
}

func validatePruning(topPerFrame, top int) error {
	if topPerFrame < 0 {
		return fmt.Errorf("top per frame must be 0 or more, got %d", topPerFrame)
	}
	if top < 0 {
		return fmt.Errorf("top must be 0 or more, got %d", top)
	}
	return nil
}

func validateFrames(frames []Frame) error {
	if len(frames) == 0 {
		return fmt.Errorf("compare needs at least one frame")
	}

	framesByID := make(map[string]Frame, len(frames))
	for i, f := range frames {
		if f.ID == "" {
			return fmt.Errorf("frame %d has an empty ID", i)
		}
		if _, exists := framesByID[f.ID]; exists {
			return fmt.Errorf("duplicate frame %q", f.ID)
		}
		framesByID[f.ID] = f

		if len(f.Sizes) == 0 {
			return fmt.Errorf("frame %q has no sizes", f.ID)
		}
		if len(f.Forks) == 0 {
			return fmt.Errorf("frame %q has no forks", f.ID)
		}

		seenSizes := make(map[string]bool, len(f.Sizes))
		for j, sz := range f.Sizes {
			if sz.Name == "" {
				return fmt.Errorf("frame %q size %d has an empty name", f.ID, j)
			}
			if seenSizes[sz.Name] {
				return fmt.Errorf("frame %q has duplicate size %q", f.ID, sz.Name)
			}
			seenSizes[sz.Name] = true
		}

		seenForks := make(map[string]bool, len(f.Forks))
		for j, fk := range f.Forks {
			if fk.ID == "" {
				return fmt.Errorf("frame %q fork %d has an empty ID", f.ID, j)
			}
			if seenForks[fk.ID] {
				return fmt.Errorf("frame %q has duplicate fork %q", f.ID, fk.ID)
			}
			seenForks[fk.ID] = true
			if fk.Build == nil {
				return fmt.Errorf("frame %q fork %q has no fork builder", f.ID, fk.ID)
			}
			if !fk.Travel.Valid() {
				return fmt.Errorf("frame %q fork %q has unsupported travel %d mm", f.ID, fk.ID, fk.Travel)
			}
		}
	}

	return nil
}

// compareRows orders rows best first: by fit.CompareBuilds on the winning
// builds, then cross-row tie-breaks (frame ID, declared size order, then
// declared fork order). Each fork has one row at its requested sag, so sag
// needs no tie-break.
func compareRows(a, b Row) int {
	return cmp.Or(
		fit.CompareBuilds(a.Build, b.Build),
		cmp.Compare(a.FrameID, b.FrameID),
		cmp.Compare(a.sizeIndex, b.sizeIndex),
		cmp.Compare(a.forkIndex, b.forkIndex),
	)
}
