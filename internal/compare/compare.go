// Package compare compares bikes across frames. It expands frame, size, and
// fork rows (each fork at its requested sag) and either visits every setup of
// every row, leaving ordering and limiting to the caller, or counts each row's
// fit coverage around a set of target scenarios and shortlists the rows no other
// row dominates. It never imports catalog: callers pass frames, parts, and
// targets as arguments.
package compare

import (
	"errors"
	"fmt"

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
	// ID names this one variant.
	ID string
	// EntryID names the fork this is a variant of, so a fork's variants share
	// it. It equals ID when the fork has only one.
	EntryID  string
	Travel   parts.ForkTravel
	LowerCup parts.LowerCupSetup
	// Build constructs the validated physical fork at sagPct (0 for rigid forks).
	Build func(sagPct float64) (parts.PhysicalFork, error)
}

// Request is one comparison. VisitSetups covers every size and fork of every
// frame, each suspension fork at its seated sag (0% for a rigid fork).
type Request struct {
	Frames []Frame
	// ForkSagPct is the seated sag of each suspension fork, by Fork.ID. Every
	// suspension fork in Frames needs an entry; entries for forks not in Frames
	// are unused.
	ForkSagPct map[string]float64
	Wheels     assembly.WheelSetup
	Seatpost   parts.Seatpost
	Saddle     parts.Saddle
	// SaddleTopPitchDeg is the saddle top's heading in DynamicWorld, positive
	// nose-up from horizontal.
	SaddleTopPitchDeg pose.Deg
	UpperStackMm      float64
	MaxSpacersMm      float64
	Stems             []fit.StemOption
	SpacerStepMm      float64
	Handlebar         parts.Handlebar
	GripOval          fit.GripOval       // HandGrip acceptance region around the target
	Target            assembly.FitTarget // requires both BRP and HandGrip, with Hands
}

type expandedRow struct {
	frameID   string
	size      Size
	sizeIndex int // position of size in its frame's Sizes
	fork      Fork
	forkIndex int // position of fork in its frame's Forks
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
	if _, ok := r.Target.BRP(); !ok {
		return fmt.Errorf("compare needs a BRP target")
	}
	if _, ok := r.Target.HandGrip(); !ok {
		return fmt.Errorf("compare needs a HandGrip target")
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
