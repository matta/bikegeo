// Catalog frame model definitions, chart-consistency metadata, compatible-fork
// resolution, and the registry of all frames.

package catalog

import (
	"fmt"
	"slices"

	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// ChartPrecision holds the rounding half-width of each published chart
// column: a length printed as 642 could be anything in 642 ± 0.5 before the
// manufacturer rounded it. Zero means the column is exact and gets no term.
// The chart-consistency test reads every column except the seat tube length,
// which no consistency check involves; the Fenrir workshop reconciliation
// reads the frame columns to bound how far rounding can move each catalog
// landmark. The basis fork and basis lower cup are hypotheses, not rounded
// chart numbers, so they have no half-width.
//
// A chart either publishes reach or derives it from the effective top tube
// (FrameSize.ReachFromEffectiveTopTubeMm). A derived reach is not a rounded
// column of its own: its uncertainty is the effective top tube's, stack's and
// seat tube angle's rounding carried through the derivation. So a frame with
// derived reach gives ReachMm 0 and EffectiveTopTubeMm its top tube's
// half-width, and a frame with published reach gives EffectiveTopTubeMm 0.
type ChartPrecision struct {
	ReachMm            float64  `toml:"reach_mm"`
	EffectiveTopTubeMm float64  `toml:"effective_top_tube_mm"`
	StackMm            float64  `toml:"stack_mm"`
	HeadTubeAngleDeg   pose.Deg `toml:"head_tube_angle_deg"`
	HeadTubeLengthMm   float64  `toml:"head_tube_length_mm"`
	BbDropMm           float64  `toml:"bb_drop_mm"`
	ChainstayMm        float64  `toml:"chainstay_mm"`
	WheelbaseMm        float64  `toml:"wheelbase_mm"`
	SeatTubeAngleDeg   pose.Deg `toml:"seat_tube_angle_deg"`
	SeatTubeLengthMm   float64  `toml:"seat_tube_length_mm"`
}

// ChartAllowance widens one size's consistency checks beyond what rounding of
// its published columns explains. The chart-consistency test reads these and
// rejects an allowance on a check that passes on rounding alone, or one more
// than 0.5 mm beyond that check's excess. Reason documents why the chart is
// inconsistent and is required whenever a field is non-zero.
type ChartAllowance struct {
	AxleHeightMm float64 `toml:"axle_height_mm"`
	WheelbaseMm  float64 `toml:"wheelbase_mm"`
	Reason       string  `toml:"reason"`
}

// Frame is one frame model with its sizes and the forks it supports.
type Frame struct {
	ID           string
	Manufacturer string
	Model        string
	Year         int
	DefaultSize  string
	Sizes        []FrameSize // declared order
	Forks        []Fork      // declared order
	// RigidClasses are rigid fork classes the frame accepts that no listed fork
	// unlocks.
	RigidClasses []RigidClass
	// ForkLimits bounds the travel and axle-to-crown length of every fork the
	// frame accepts.
	ForkLimits ForkLimits
	// RuledMaxTravelMm is the longest suspension travel Matt will consider on
	// the frame, applied on top of ForkLimits: lower than what the frame
	// accepts, and leaving ForkLimits unchanged. 0 means no ruling.
	RuledMaxTravelMm float64
	// MaxChainstayMm is the rearmost sliding-dropout position, where /compare and
	// /bike evaluate the frame; 0 means fixed dropouts.
	MaxChainstayMm float64
	// BasisLowerCup and BasisFork are what the published chart was drawn with
	// (whether stated by the manufacturer or inferred from the chart) and are
	// used to validate chart consistency. Their values may correspond to
	// purchasable, installable parts (such as a rigid fork and EC44 cup) or may
	// not (such as a sagged suspension A2C or a bare head tube with 0 mm cup);
	// BasisFork itself is not a PhysicalFork. They are not used when fitting
	// frames to BRP/HB targets in multi-frame comparison or all-fork build
	// ranking (which only use physical ForkOptions), and appear on /bike only
	// when fork=basis is explicitly selected for chart-basis inspection.
	BasisLowerCup parts.LowerCupSetup
	BasisFork     parts.BasisFork
	// ChartPrecision is the rounding half-width of each published column.
	ChartPrecision   ChartPrecision
	basisAssumptions []datafile.Assumption
}

// FrameSize is one size's published chart.
type FrameSize struct {
	Name string
	// ChartDims holds the bare frame's published chart dimensions (published
	// chainstay); Frame.InstalledDims / Frame.InstalledFrame gives the frame /
	// and /bike build.
	ChartDims            parts.FrameDimensions
	PublishedWheelbaseMm float64        // 0 = unpublished; skips the wheelbase check
	Allowance            ChartAllowance // documented widening beyond rounding
	// ReachFromEffectiveTopTubeMm is the published effective top tube length
	// that ChartDims.ReachMm is derived from, for a chart that prints no reach.
	// 0 means the chart publishes reach.
	ReachFromEffectiveTopTubeMm float64
}

// reachFromEffectiveTopTube derives reach for a chart that prints an effective
// top tube but no reach: reach = top tube − stack · tan(90° − seat tube angle).
// The effective top tube runs level from the top of the head tube back to the
// seat tube axis, which at stack height sits that far behind the BB.
func reachFromEffectiveTopTube(effectiveTopTubeMm, stackMm float64, seatTubeAngleDeg pose.Deg) float64 {
	return effectiveTopTubeMm - pose.DeflectionOverSpan(stackMm, 90-seatTubeAngleDeg)
}

// BasisAssumptions describes the assumptions used to place the published chart basis.
func (f Frame) BasisAssumptions() []datafile.Assumption {
	return slices.Clone(f.basisAssumptions)
}

// Size returns the named size.
func (f Frame) Size(name string) (FrameSize, bool) {
	for _, s := range f.Sizes {
		if s.Name == name {
			return s, true
		}
	}
	return FrameSize{}, false
}

// ChartFrame validates and returns the bare frame at its published chart dimensions.
func (f Frame) ChartFrame(size FrameSize) (parts.Frame, error) {
	return parts.NewFrame(size.ChartDims)
}

// InstalledDims returns the size's dimensions as /compare and /bike build it: sliding
// dropouts at MaxChainstayMm, otherwise the published chart dimensions.
func (f Frame) InstalledDims(size FrameSize) parts.FrameDimensions {
	dims := size.ChartDims
	if f.MaxChainstayMm != 0 {
		dims.ChainstayMm = f.MaxChainstayMm
	}
	return dims
}

// InstalledFrame validates and returns the bare frame as /compare and /bike build it.
func (f Frame) InstalledFrame(size FrameSize) (parts.Frame, error) {
	return parts.NewFrame(f.InstalledDims(size))
}

// headset returns the lower bore and default cup standard every size shares
// (frameProblems checks they agree); a frame with no sizes has neither.
func (f Frame) headset() (parts.LowerBore, parts.LowerCupStandard) {
	if len(f.Sizes) == 0 {
		return "", ""
	}
	fr := f.Sizes[0].ChartDims
	return fr.LowerBore, fr.DefaultLowerCup.Standard
}

// beyondRuledTravel reports whether fk is a suspension fork with more travel
// than the frame's ruled cap.
func (f Frame) beyondRuledTravel(fk Fork) bool {
	return f.RuledMaxTravelMm != 0 && fk.Travel.IsSuspension() && fk.Travel.Mm() > f.RuledMaxTravelMm
}

// IsListedFork reports whether modelID is one of f's listed forks.
func (f Frame) IsListedFork(modelID string) bool {
	for _, fk := range f.Forks {
		if fk.ID == modelID {
			return true
		}
	}
	return false
}

// CompatibleForks returns the forks the frame accepts: its listed forks first
// in declared order, then every other catalog fork, in catalog order, whose
// steerer fits the head tube, whose class is unlocked and which has a variant
// within ForkLimits; a fork with a FrameMaker is offered only on that maker's
// frames. A catalog fork with more travel than RuledMaxTravelMm is left out
// (a frame may not list one). A listed rigid fork unlocks only its own rigid class; a
// listed suspension fork unlocks its own travel and the rigid classes that
// stand in for it; RigidClasses unlocks the rest. A returned Fork keeps all its
// variants, including any the limits reject; ForkOptions leaves those out.
func (f Frame) CompatibleForks() []Fork {
	bore, std := f.headset()
	seen := make(map[string]bool, len(f.Forks))
	allowedRigid := make(map[RigidClass]bool)
	allowedTravel := make(map[parts.ForkTravel]bool)
	for _, rc := range f.RigidClasses {
		allowedRigid[rc] = true
	}
	out := make([]Fork, 0, len(f.Forks))
	for _, fk := range f.Forks {
		out = append(out, fk)
		seen[fk.ID] = true
		if fk.Travel == parts.TravelRigid {
			allowedRigid[fk.RigidClass] = true
			continue
		}
		allowedTravel[fk.Travel] = true
		for _, rc := range standInRigidClasses(fk.Travel) {
			allowedRigid[rc] = true
		}
	}
	for _, fk := range Forks() {
		if seen[fk.ID] {
			continue
		}
		if fk.FrameMaker != "" && fk.FrameMaker != f.Manufacturer {
			continue
		}
		if f.beyondRuledTravel(fk) {
			continue
		}
		if _, ok := LowerCupFor(bore, std, fk.Steerer); !ok {
			continue
		}
		if fk.Travel == parts.TravelRigid {
			if !allowedRigid[fk.RigidClass] {
				continue
			}
		} else if !allowedTravel[fk.Travel] {
			continue
		}
		if !slices.ContainsFunc(fk.Variants, func(v ForkVariant) bool { return f.ForkLimits.Admits(fk, v) }) {
			continue
		}
		out = append(out, fk)
		seen[fk.ID] = true
	}
	return out
}

// ForkOptions expands CompatibleForks into concrete ForkOptions in fork and
// variant order, leaving out variants beyond ForkLimits, each with the typical
// lower cup it installs with. A variant keeps its multi-variant ID even when
// the limits admit only one, so a query ID doesn't depend on the frame.
func (f Frame) ForkOptions() []ForkOption {
	bore, std := f.headset()
	var out []ForkOption
	for _, fk := range f.CompatibleForks() {
		cup, ok := LowerCupFor(bore, std, fk.Steerer)
		if !ok {
			continue // frameProblems forbids this for listed forks
		}
		for _, v := range fk.Variants {
			if !f.ForkLimits.Admits(fk, v) {
				continue
			}
			out = append(out, ForkOption{Fork: fk, Variant: v, LowerCup: cup})
		}
	}
	return out
}

// LookupFork resolves id against f's compatible forks:
//   - a concrete variant ID (bare ID on a single-variant fork, or
//     "<model>-<a2c>x<rake>" on a multi-variant fork) returns that single ForkOption;
//   - a bare multi-variant fork model ID returns all variants of that model.
func (f Frame) LookupFork(id string) ([]ForkOption, bool) {
	options := f.ForkOptions()
	for _, opt := range options {
		if opt.ID() == id {
			return []ForkOption{opt}, true
		}
	}
	var out []ForkOption
	for _, opt := range options {
		if opt.Fork.IsMultiVariant() && opt.Fork.ID == id {
			out = append(out, opt)
		}
	}
	return out, len(out) > 0
}

// DefaultFrameID is the default frame for /bike.
const DefaultFrameID = "otso-fenrir-stainless"

// FrameByID returns the frame with the exact ID.
func FrameByID(id string) (Frame, bool) {
	for _, f := range Frames() {
		if f.ID == id {
			return f, true
		}
	}
	return Frame{}, false
}

// frameFamily holds headset values every size shares.
type frameFamily struct {
	LowerBore       parts.LowerBore
	DefaultLowerCup parts.LowerCupSetup
}

// publishedSize is one size's published chart columns.
type publishedSize struct {
	Name               string         `toml:"name"`
	ReachMm            float64        `toml:"reach_mm"`
	StackMm            float64        `toml:"stack_mm"`
	HeadTubeAngleDeg   pose.Deg       `toml:"head_tube_angle_deg"`
	SeatTubeAngleDeg   pose.Deg       `toml:"seat_tube_angle_deg"`
	HeadTubeLengthMm   float64        `toml:"head_tube_length_mm"`
	BbDropMm           *float64       `toml:"bb_drop_mm"`
	ChainstayMm        float64        `toml:"chainstay_mm"`
	SeatTubeLengthMm   float64        `toml:"seat_tube_length_mm"`
	WheelbaseMm        float64        `toml:"wheelbase_mm"`
	MaxPostInsertionMm float64        `toml:"max_post_insertion_mm"`
	Allowance          ChartAllowance `toml:"allowance"`
	// A chart that prints effective top tube instead of reach uses this field
	// for the printed length. The size builder derives its reach from it.
	ReachFromEffectiveTopTubeMm float64 `toml:"effective_top_tube_mm"`
}

// sizes builds each published size's chart on the family's shared values.
func (f frameFamily) sizes(published ...publishedSize) []FrameSize {
	out := make([]FrameSize, len(published))
	for i, p := range published {
		reachMm := p.ReachMm
		if p.ReachFromEffectiveTopTubeMm != 0 {
			if p.ReachMm != 0 {
				panic(fmt.Sprintf("catalog: size %s gives both a reach and an effective top tube to derive reach from", p.Name))
			}
			reachMm = reachFromEffectiveTopTube(p.ReachFromEffectiveTopTubeMm, p.StackMm, p.SeatTubeAngleDeg)
		}
		out[i] = FrameSize{
			Name: p.Name,
			ChartDims: parts.FrameDimensions{
				ReachMm:             reachMm,
				StackMm:             p.StackMm,
				HeadTubeAngleDeg:    p.HeadTubeAngleDeg,
				HeadTubeLengthMm:    p.HeadTubeLengthMm,
				SeatTubeAngleDeg:    p.SeatTubeAngleDeg,
				SeatTubeLengthMm:    p.SeatTubeLengthMm,
				BbDropMm:            *p.BbDropMm,
				ChainstayMm:         p.ChainstayMm,
				LowerBore:           f.LowerBore,
				DefaultLowerCup:     f.DefaultLowerCup,
				MaxPostInsertionMm:  p.MaxPostInsertionMm,
				MinFrameInsertionMm: 0,
			},
			PublishedWheelbaseMm:        p.WheelbaseMm,
			Allowance:                   p.Allowance,
			ReachFromEffectiveTopTubeMm: p.ReachFromEffectiveTopTubeMm,
		}
	}
	return out
}
