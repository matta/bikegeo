// The single-bike (/bike) query, its resolution against the catalog into one
// build, and the build's evaluation: placement, saddle fitting, and ranked
// cockpit builds.

package query

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/catalog"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/document"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// BasisForkID is the reserved fork value selecting the frame's chart basis
// fork and basis lower cup.
const BasisForkID = catalog.BasisForkID

// Fork options setting values.
const (
	ForkOptionsSelected = "selected"
	ForkOptionsAll      = "all"
)

// RankedBuildLimit is the default number of ranked builds on /bike and CLI.
const RankedBuildLimit = 5

// Bike is a /bike query: one build of one frame size, placed and, when it
// has a target, fitted. It records only what was entered; Resolve fills each
// unset build field from the part choices.
type Bike struct {
	// Frame is the catalog frame ID.
	Frame string `json:"frame"`
	// Size is a size name on the frame's chart.
	Size string `json:"size"`
	// Build holds the part choices and their adjustments.
	Build BikeSetup `json:"build"`
	// Target holds the fit targets.
	Target BikeTarget `json:"target"`
	// Settings change how the build is evaluated.
	Settings BikeSettings `json:"settings"`
}

// BikeSetup holds the parts of the build and how they are adjusted. The part
// choices are required; each adjustment may be unset, taking the value the
// part choices give it.
type BikeSetup struct {
	// Fork is a fork variant ID the frame offers, or "basis" for the frame
	// chart's basis fork and lower cup.
	Fork string `json:"fork"`
	// ForkA2cMm is the fork's static axle-to-crown length. Unset, it is the
	// fork variant's. The basis fork takes the chart's, so it must be unset.
	ForkA2cMm document.Optional[float64] `json:"fork_a2c_mm"`
	// LowerCupMm is the lower headset cup's stack. Unset, it is the cup the
	// fork installs with on the frame. The basis fork takes the chart's, so it
	// must be unset.
	LowerCupMm document.Optional[float64] `json:"lower_cup_mm"`
	// SpacersMm is the spacer stack under the stem.
	SpacersMm float64 `json:"spacers_mm"`
	// Stem is the catalog stem ID.
	Stem string `json:"stem"`
	// Seatpost is the catalog seatpost ID.
	Seatpost string `json:"seatpost"`
	// PostInsertMm is the seatpost insertion. Unset, it is the midpoint of the
	// insertion the frame and seatpost allow.
	PostInsertMm document.Optional[float64] `json:"post_insert_mm"`
	// RailOffsetMm is the saddle's rail offset in the clamp, positive forward.
	// Unset, it is 0.
	RailOffsetMm document.Optional[float64] `json:"rail_offset_mm"`
}

// BikeTarget holds the fit targets. An unset target is not fitted.
type BikeTarget struct {
	// BRP is the saddle's BRP target. Unset, the saddle is not fitted.
	BRP document.Optional[TargetPoint] `json:"brp"`
	// Grip is the HandGrip target. Unset, no cockpit builds are ranked.
	Grip document.Optional[TargetPoint] `json:"grip"`
	// Hands is "coupled" to move the HandGrip target with the placed saddle
	// by the same displacement, or "fixed" to keep it where entered. It is
	// required with a grip target, which coupled hands also need a BRP target
	// for, and must be unset without one.
	Hands document.Optional[string] `json:"hands"`
}

// BikeSettings change how the build is evaluated. Every one is required.
type BikeSettings struct {
	// SaddleTopPitchDeg is the saddle's top surface pitch in degrees from
	// horizontal, positive nose-up.
	SaddleTopPitchDeg pose.Deg `json:"saddle_top_pitch_deg"`
	// HandlebarHeadingDeg is the handlebar's HandGrip orientation in
	// DynamicWorld, in degrees counter-clockwise from forward; 0 is level.
	HandlebarHeadingDeg pose.Deg `json:"handlebar_heading_deg"`
	// GripOval is the HandGrip oval the build is fitted with.
	GripOval GripOvalSetting `json:"grip_oval"`
	// SagPct is the seated sag percentage of each suspension fork, keyed by
	// fork ID. The forks the query evaluates need one; a sag for another
	// suspension fork is unused.
	SagPct map[string]float64 `json:"sag_pct"`
	// ForkOptions is "selected" to rank cockpit builds on the selected fork
	// only, or "all" to rank them on every fork the frame offers.
	ForkOptions string `json:"fork_options"`
}

// WithBasisFork returns a copy of b on the frame chart's basis fork, which
// takes the chart's A2C and lower cup.
func (b Bike) WithBasisFork() Bike {
	b.Build.Fork = BasisForkID
	b.Build.ForkA2cMm = document.Optional[float64]{}
	b.Build.LowerCupMm = document.Optional[float64]{}
	return b
}

// WithoutTargets returns a copy of b with both fit targets unset.
func (b Bike) WithoutTargets() Bike {
	b.Target = BikeTarget{}
	return b
}

// BikeForkOption is one physical fork configuration a frame offers to build
// fitting when every fork option is fitted.
type BikeForkOption struct {
	ForkOption catalog.ForkOption
	SagPct     float64
	LowerCup   parts.LowerCupSetup
}

// BikeParams holds the build's numeric inputs, each as entered or resolved.
type BikeParams struct {
	ForkA2cMm    float64
	LowerCupMm   float64
	SpacersMm    float64
	StemLengthMm float64
	StemAngleDeg pose.Deg
	PostInsertMm float64
	RailOffsetMm float64
	// RailPitchDeg is the saddle rails' heading in DynamicWorld, for the
	// submitted build and every fitted one: the saddle-top pitch setting plus
	// the saddle's level rail pitch.
	RailPitchDeg pose.Deg
	// HandlebarHeadingDeg is the handlebar heading setting: the DynamicWorld
	// heading of the submitted build's bar and of every fitted build's.
	HandlebarHeadingDeg pose.Deg
	WheelRadiusMm       float64
}

// ResolvedBike is a Bike resolved against the catalog: its parts, its numeric
// inputs with every unset one filled, and its settings.
type ResolvedBike struct {
	Query Bike
	// Completed is Query with each unset build field that resolved set to the
	// value it resolves to. A form shows these values as placeholders; they are
	// never written into a query.
	Completed  Bike
	Frame      catalog.Frame
	Size       catalog.FrameSize
	ForkID     string             // concrete fork variant ID or BasisForkID
	ForkOption catalog.ForkOption // zero when ForkID == BasisForkID
	Bar        catalog.Handlebar
	Post       catalog.Seatpost
	Stem       fit.StemOption
	BrpTarget  *pose.Point
	GripTarget *pose.Point
	fitTarget  assembly.FitTarget
	GripOval   fit.GripOval
	// ForkSagPct is the seated sag of each fork SagForks names, by fork ID.
	ForkSagPct     map[string]float64
	AllForkOptions bool
	Params         BikeParams
	// typicalCup reports that the lower cup stack is unset, so it is the one
	// the fork installs with.
	typicalCup bool
}

// BikeBuild pairs a ranked fit.Build with the build's catalog fork ID.
// Embedding fit.Build flattens its fields.
type BikeBuild struct {
	fit.Build
	ForkID        string
	AssumedInputs []datafile.Assumption
}

// BikeBuildRanking is the catalog-resolved candidate builds list for /bike and
// bikegeo bike JSON output.
type BikeBuildRanking struct {
	Evaluated int         `json:"evaluated"`
	Builds    []BikeBuild `json:"builds"`
}

// BikeResult is a catalog-resolved single-bike evaluation for /bike and
// bikegeo bike JSON output.
type BikeResult struct {
	FrameID        string
	Size           string
	ForkID         string
	PostID         string
	StemID         string
	AssumedInputs  []datafile.Assumption
	AllForkOptions bool
	Placement      assembly.Placement
	Fit            *BikeFit          // non-nil when any target is set
	SaddleFit      *SaddleFit        // non-nil when BRP target is set
	Builds         *BikeBuildRanking // non-nil when HandGrip target is set
}

// The dotted paths of the /bike query fields that resolving checks.
const (
	framePath        = "frame"
	sizePath         = "size"
	forkPath         = "build.fork"
	forkA2cPath      = "build.fork_a2c_mm"
	lowerCupPath     = "build.lower_cup_mm"
	spacersPath      = "build.spacers_mm"
	stemPath         = "build.stem"
	postInsertPath   = "build.post_insert_mm"
	railOffsetPath   = "build.rail_offset_mm"
	brpTargetPath    = "target.brp.x_mm"
	gripTargetPath   = "target.grip.x_mm"
	forkOptionsPath  = "settings.fork_options"
	bikeSeatpostPath = seatpostPath
)

// FormatFloat formats v losslessly for URLs, normalizing -0 to "0".
func FormatFloat(v float64) string {
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// findForkOption returns the frame's single concrete ForkOption with the given ID.
func findForkOption(frame catalog.Frame, id string) (catalog.ForkOption, bool) {
	matches, ok := frame.LookupFork(id)
	if !ok || len(matches) != 1 {
		return catalog.ForkOption{}, false
	}
	return matches[0], true
}

// ResolveBike decodes a /bike query document and resolves it. Every rejected
// field is reported, by its dotted path, in one document.Errors.
func ResolveBike(tree map[string]any) (ResolvedBike, error) {
	var b Bike
	if err := document.Decode(tree, &b); err != nil {
		return ResolvedBike{}, err
	}
	return b.Resolve()
}

// Resolve resolves b against the catalog, filling each unset build field
// from the part choices. Every rejected field is reported, by its dotted
// path, in one document.Errors. Even then the result holds Query, the parts
// that resolved, and the Completed fields that depend only on them, for an
// error page to show; it must not be evaluated.
func (b Bike) Resolve() (ResolvedBike, error) {
	if err := catalog.Check(); err != nil {
		return ResolvedBike{}, err
	}
	var errs document.Errors
	r := ResolvedBike{Query: b, Completed: b, Bar: catalog.DefaultHandlebar()}
	r.Params.WheelRadiusMm = catalog.WheelRadiusMm()
	r.Params.SpacersMm = b.Build.SpacersMm

	frame, frameOK := catalog.FrameByID(b.Frame)
	if !frameOK {
		errs = append(errs, fieldError(framePath, b.Frame, "unknown frame %q", b.Frame))
	}
	r.Frame = frame
	var sizeOK, forkOK bool
	if frameOK {
		if r.Size, sizeOK = frame.Size(b.Size); !sizeOK {
			errs = append(errs, fieldError(sizePath, b.Size, "frame %q has no size %q", frame.ID, b.Size))
		}
		forkOK = r.resolveFork(&errs)
	}
	post, postOK := catalog.SeatpostByID(b.Build.Seatpost)
	if !postOK {
		errs = append(errs, fieldError(bikeSeatpostPath, b.Build.Seatpost, "unknown seatpost %q", b.Build.Seatpost))
	}
	r.Post = post
	if stem, ok := catalog.StemByID(b.Build.Stem); ok {
		r.Stem = stem
		r.Params.StemLengthMm, r.Params.StemAngleDeg = stem.Part.LengthMm(), stem.Part.AngleDeg()
	} else {
		errs = append(errs, fieldError(stemPath, b.Build.Stem, "unknown stem %q", b.Build.Stem))
	}
	switch b.Settings.ForkOptions {
	case ForkOptionsSelected:
	case ForkOptionsAll:
		r.AllForkOptions = true
	default:
		errs = append(errs, fieldError(forkOptionsPath, b.Settings.ForkOptions, "want %q or %q, got %q", ForkOptionsSelected, ForkOptionsAll, b.Settings.ForkOptions))
	}
	oval, err := b.Settings.GripOval.resolve(&errs)
	if err != nil {
		return ResolvedBike{}, err
	}
	r.GripOval = oval
	if brp, set := b.Target.BRP.Get(); set {
		pt := bounds.UnsafeDynamicPoint(brp.XMm, brp.YMm)
		r.BrpTarget = &pt
	}
	if grip, set := b.Target.Grip.Get(); set {
		pt := bounds.UnsafeDynamicPoint(grip.XMm, grip.YMm)
		r.GripTarget = &pt
	}
	var hands *string
	if h, set := b.Target.Hands.Get(); set {
		hands = &h
	}
	r.fitTarget = resolveFitTarget(r.BrpTarget, r.GripTarget, hands, &errs)

	if frameOK && forkOK {
		r.resolveForkFit(&errs)
		r.ForkSagPct = resolveBikeSagPct(b.Settings.SagPct, r.SagForks(), &errs)
	}
	if frameOK && sizeOK && forkOK && postOK {
		r.resolvePostInsertion(&errs)
	}
	railOffset, set := b.Build.RailOffsetMm.Get()
	if !set {
		r.Completed.Build.RailOffsetMm = document.Some(railOffset)
	}
	r.Params.RailOffsetMm = railOffset
	if resolveSaddleTopPitch(b.Settings.SaddleTopPitchDeg, &errs) {
		r.Params.RailPitchDeg = railPitchFor(catalog.DefaultSaddle().Part, b.Settings.SaddleTopPitchDeg)
	}
	if resolveHandlebarHeading(b.Settings.HandlebarHeadingDeg, &errs) {
		r.Params.HandlebarHeadingDeg = b.Settings.HandlebarHeadingDeg
	}
	return r, errs.Err()
}

// resolveFork looks up the fork the frame offers.
func (r *ResolvedBike) resolveFork(errs *document.Errors) bool {
	id := r.Query.Build.Fork
	if id == BasisForkID {
		r.ForkID = BasisForkID
		return true
	}
	matches, ok := r.Frame.LookupFork(id)
	switch {
	case ok && len(matches) == 1:
		r.ForkID, r.ForkOption = id, matches[0]
		return true
	case ok:
		*errs = append(*errs, fieldError(forkPath, id, "fork %q has multiple variants; select a specific variant such as %q", id, matches[0].ID()))
	default:
		*errs = append(*errs, fieldError(forkPath, id, "frame %q has no fork %q", r.Frame.ID, id))
	}
	return false
}

// resolveForkFit fills the fork's A2C and lower cup stack. The basis fork
// takes the chart's, so a value entered for it is rejected.
func (r *ResolvedBike) resolveForkFit(errs *document.Errors) {
	build := r.Query.Build
	if r.IsBasisFork() {
		for _, field := range []struct {
			path  string
			value document.Optional[float64]
		}{{forkA2cPath, build.ForkA2cMm}, {lowerCupPath, build.LowerCupMm}} {
			if value, set := field.value.Get(); set {
				*errs = append(*errs, fieldError(field.path, FormatFloat(value), "the chart basis fork takes the chart's value; leave it unset"))
			}
		}
		r.Params.ForkA2cMm = r.Frame.BasisFork.BasisA2cMm()
		r.Params.LowerCupMm = r.Frame.BasisLowerCup.StackMm
		return
	}
	var set bool
	if r.Params.ForkA2cMm, set = build.ForkA2cMm.Get(); !set {
		r.Params.ForkA2cMm = r.ForkOption.Variant.StaticA2cMm
		r.Completed.Build.ForkA2cMm = document.Some(r.Params.ForkA2cMm)
	}
	if r.Params.LowerCupMm, set = build.LowerCupMm.Get(); !set {
		r.typicalCup = true
		r.Params.LowerCupMm = r.ForkOption.LowerCup.StackMm
		r.Completed.Build.LowerCupMm = document.Some(r.Params.LowerCupMm)
	}
}

// resolvePostInsertion fills the seatpost insertion, defaulting to the
// midpoint of the insertion the frame and seatpost allow.
func (r *ResolvedBike) resolvePostInsertion(errs *document.Errors) {
	frame, err := r.FramePart()
	if err != nil {
		*errs = append(*errs, &document.FieldError{Path: framePath, Raw: r.Query.Frame, Err: err})
		return
	}
	postDoF, err := parts.MateSeatpost(frame.SeatTube(), r.Post.Part)
	if err != nil {
		*errs = append(*errs, &document.FieldError{Path: bikeSeatpostPath, Raw: r.Query.Build.Seatpost, Err: err})
		return
	}
	var set bool
	if r.Params.PostInsertMm, set = r.Query.Build.PostInsertMm.Get(); !set {
		allowed := postDoF.AllowedInsertion()
		r.Params.PostInsertMm = (allowed.Min() + allowed.Max()) / 2
		r.Completed.Build.PostInsertMm = document.Some(r.Params.PostInsertMm)
	}
}

// resolveBikeSagPct checks that sags holds a seated sag in [0, 100] for each
// fork in evaluated, and returns those. A sag for another suspension fork is
// unused, but must still be a percentage; a sag for a rigid or unknown fork is
// rejected.
func resolveBikeSagPct(sags map[string]float64, evaluated []catalog.ForkOption, errs *document.Errors) map[string]float64 {
	suspension := SuspensionForks()
	out := make(map[string]float64, len(evaluated))
	for _, id := range slices.Sorted(maps.Keys(sags)) {
		pct := sags[id]
		switch {
		case !isRigidForkID(id) && !containsForkID(suspension, id):
			*errs = append(*errs, fieldError(sagPctPath+"."+id, FormatFloat(pct), "names no catalog suspension fork %q", id))
		case !rejectRigidOrOutOfRangeSag(id, pct, errs) && containsForkID(evaluated, id):
			out[id] = pct
		}
	}
	for _, fork := range evaluated {
		if _, ok := sags[fork.ID()]; !ok {
			*errs = append(*errs, fieldError(sagPctPath+"."+fork.ID(), "", "required: suspension fork %q needs a seated sag", fork.ID()))
		}
	}
	return out
}

// WithPlacement returns r's query with its adjustments moved to p's settings,
// as a saddle fit applies them.
func (r ResolvedBike) WithPlacement(p assembly.Placement) (Bike, error) {
	return withSettings(r.Query, p.Settings)
}

// WithRankedPlacement returns r's query moved to a ranked build: its stem,
// its fork when every fork option was ranked, and its settings.
func (r ResolvedBike) WithRankedPlacement(build fit.Build) (Bike, error) {
	stem, err := resolveFittedStem(build)
	if err != nil {
		return Bike{}, err
	}
	q := r.Query
	q.Build.Stem = stem.ID
	if forkIndex, hasFork := build.ForkOption(); hasFork {
		options := r.ForkOptions()
		if forkIndex < 0 || forkIndex >= len(options) {
			return Bike{}, fmt.Errorf("unknown fitted fork index %d", forkIndex)
		}
		q.Build.Fork = options[forkIndex].ForkOption.ID()
	}
	return withSettings(q, build.Placement().Settings)
}

// withSettings returns q with its spacers and adjustments set to s. An
// adjustment whose value in s is the one it resolves to unset is left unset,
// so the query records only values that differ from the part choices'.
func withSettings(q Bike, s assembly.FittedSettings) (Bike, error) {
	q.Build.SpacersMm = s.SpacersMm
	q.Build.ForkA2cMm = document.Optional[float64]{}
	q.Build.LowerCupMm = document.Optional[float64]{}
	q.Build.PostInsertMm = document.Optional[float64]{}
	q.Build.RailOffsetMm = document.Optional[float64]{}
	unset, err := q.Resolve()
	if err != nil {
		return Bike{}, err
	}
	p := unset.Params
	q.Build.ForkA2cMm = unlessEqual(s.ForkA2cMm, p.ForkA2cMm)
	q.Build.LowerCupMm = unlessEqual(s.LowerCupMm, p.LowerCupMm)
	q.Build.PostInsertMm = unlessEqual(s.PostInsertMm, p.PostInsertMm)
	q.Build.RailOffsetMm = unlessEqual(s.RailOffsetMm, p.RailOffsetMm)
	return q, nil
}

// unlessEqual returns value set, or unset when it equals unsetValue.
func unlessEqual[T comparable](value, unsetValue T) document.Optional[T] {
	if value == unsetValue {
		return document.Optional[T]{}
	}
	return document.Some(value)
}

func resolveFittedStem(build fit.Build) (fit.StemOption, error) {
	stem := build.Stem()
	catalogStem, ok := catalog.StemByID(stem.ID)
	if !ok {
		return fit.StemOption{}, fmt.Errorf("unknown fitted stem %q", stem.ID)
	}
	if catalogStem.Part != stem.Part {
		return fit.StemOption{}, fmt.Errorf("fitted stem %q has different dimensions from its catalog entry", stem.ID)
	}
	return stem, nil
}

// SagForks lists the suspension forks b's query evaluates, in the frame's fork
// order: the selected fork, or every one the frame offers when build fitting
// tries them all.
func (b ResolvedBike) SagForks() []catalog.ForkOption {
	offered := []catalog.ForkOption{b.ForkOption}
	if b.AllForkOptions && b.GripTarget != nil {
		offered = b.Frame.ForkOptions()
	}
	return slices.DeleteFunc(offered, func(opt catalog.ForkOption) bool { return !opt.Fork.Travel.IsSuspension() })
}

// SagPct returns the selected fork's seated sag, 0 for a rigid or basis fork.
func (b ResolvedBike) SagPct() float64 {
	return b.ForkSagPct[b.ForkID]
}

// sagFor returns the sag opt is placed at, failing for a suspension fork that
// has none.
func (b ResolvedBike) sagFor(opt catalog.ForkOption) (float64, error) {
	if !opt.Fork.Travel.IsSuspension() {
		return 0, nil
	}
	pct, ok := b.ForkSagPct[opt.ID()]
	if !ok {
		return 0, fmt.Errorf("suspension fork %q needs a seated sag", opt.ID())
	}
	return pct, nil
}

// IsBasisFork reports whether b selects the chart basis fork.
func (b ResolvedBike) IsBasisFork() bool {
	return b.ForkID == BasisForkID
}

// FramePart constructs b's validated bare parts.Frame (published chart
// chainstay for the basis fork, max chainstay for physical forks).
func (b ResolvedBike) FramePart() (parts.Frame, error) {
	if b.IsBasisFork() {
		return b.Frame.ChartFrame(b.Size)
	}
	return b.Frame.InstalledFrame(b.Size)
}

// LowerCup returns b's lower headset cup specification.
func (b ResolvedBike) LowerCup() parts.LowerCupSetup {
	if b.IsBasisFork() {
		return b.Frame.BasisLowerCup
	}
	return parts.LowerCupSetup{
		Standard: b.ForkOption.LowerCup.Standard,
		StackMm:  b.Params.LowerCupMm,
	}
}

// Wheels returns b's wheel setup.
func (b ResolvedBike) Wheels() assembly.WheelSetup {
	return assembly.WheelSetup{RadiusMm: b.Params.WheelRadiusMm}
}

// RearBounds returns the legal seatpost insertion and saddle rail offset ranges
// for b's selected frame, seatpost, and saddle without requiring a valid fork.
func (b ResolvedBike) RearBounds() (insertion, railOffset bounds.BoundedRange, err error) {
	frame, err := b.FramePart()
	if err != nil {
		return bounds.BoundedRange{}, bounds.BoundedRange{}, err
	}
	postDoF, err := parts.MateSeatpost(frame.SeatTube(), b.Post.Part)
	if err != nil {
		return bounds.BoundedRange{}, bounds.BoundedRange{}, err
	}
	clampDoF, err := parts.OpenRailClamp(b.Post.Part.RailClamp(bounds.Dynamic), catalog.DefaultSaddle().Part)
	if err != nil {
		return bounds.BoundedRange{}, bounds.BoundedRange{}, err
	}
	return postDoF.AllowedInsertion(), clampDoF.AllowedRailOffset(), nil
}

// Assemble constructs and validates b's complete clamped *assembly.Build.
func (b ResolvedBike) Assemble() (*assembly.Build, error) {
	frame, err := b.FramePart()
	if err != nil {
		return nil, err
	}
	var fs *assembly.Frameset
	if b.IsBasisFork() {
		fs, err = assembly.MateFrameset(frame, b.Frame.BasisLowerCup, catalog.UpperHeadsetStackMm(), b.Frame.BasisFork, b.Wheels())
	} else {
		sagPct, sagErr := b.sagFor(b.ForkOption)
		if sagErr != nil {
			return nil, sagErr
		}
		fk, fkErr := b.ForkOption.PhysicalForkWithA2c(b.Params.ForkA2cMm, sagPct)
		if fkErr != nil {
			return nil, fkErr
		}
		fs, err = assembly.MateFrameset(frame, b.LowerCup(), catalog.UpperHeadsetStackMm(), fk, b.Wheels())
	}
	if err != nil {
		return nil, err
	}
	rear, err := assembly.OpenRearCockpit(fs, b.Post.Part, catalog.DefaultSaddle().Part, b.Params.RailPitchDeg)
	if err != nil {
		return nil, err
	}
	seated, err := rear.Clamp(b.Params.PostInsertMm, b.Params.RailOffsetMm)
	if err != nil {
		return nil, err
	}
	return seated.AttachFront(b.Params.SpacersMm, b.Stem.Part, b.Bar.Part, b.Params.HandlebarHeadingDeg)
}

// FitTarget returns the bike's BRP and HandGrip targets with their hand
// relation.
func (b ResolvedBike) FitTarget() assembly.FitTarget { return b.fitTarget }

// ForkOptions enumerates the frame's physical fork configurations offered to
// build fitting, listed forks first, each once at its seated sag with its own
// cup. The sag is 0 for a rigid fork and for one the query does not evaluate.
func (b ResolvedBike) ForkOptions() []BikeForkOption {
	var out []BikeForkOption
	for _, opt := range b.Frame.ForkOptions() {
		out = append(out, BikeForkOption{ForkOption: opt, SagPct: b.ForkSagPct[opt.ID()], LowerCup: opt.LowerCup})
	}
	return out
}

// BasisFrameset places b's size on its published chart frame with the chart's
// basis fork and lower cup, for the basis readouts and ΔPitch.
func (b ResolvedBike) BasisFrameset() (assembly.FramesetPlacement, error) {
	chartFrame, err := b.Frame.ChartFrame(b.Size)
	if err != nil {
		return assembly.FramesetPlacement{}, err
	}
	fs, err := assembly.MateFrameset(chartFrame, b.Frame.BasisLowerCup, catalog.UpperHeadsetStackMm(), b.Frame.BasisFork, b.Wheels())
	if err != nil {
		return assembly.FramesetPlacement{}, err
	}
	return fs.Place(bounds.Dynamic), nil
}

// Evaluate assembles and places the bike and, when targets are set, fits its
// saddle and evaluates candidate cockpit builds. An input the build rejects
// is reported, by the dotted path of the query field it comes from, in a
// document.Errors.
func (b ResolvedBike) Evaluate(limit int) (BikeResult, error) {
	res, err := b.evaluate(limit)
	if err != nil {
		return BikeResult{}, b.attribute(err)
	}
	return res, nil
}

// attribute reports err as a document.Errors naming the query field of the
// input it rejects, or returns it unchanged when it rejects no query field.
func (b ResolvedBike) attribute(err error) error {
	inputErr, ok := errors.AsType[*bounds.InputError](err)
	if !ok {
		return err
	}
	paths := map[bounds.InputField]string{
		bounds.InputForkA2c:           forkA2cPath,
		bounds.InputForkSag:           sagPctPath + "." + b.ForkID,
		bounds.InputLowerCup:          lowerCupPath,
		bounds.InputFitTargetBRP:      brpTargetPath,
		bounds.InputFitTargetGrip:     gripTargetPath,
		bounds.InputStemSpacers:       spacersPath,
		bounds.InputStemLength:        stemPath,
		bounds.InputStemAngle:         stemPath,
		bounds.InputSeatpostInsertion: postInsertPath,
		bounds.InputSeatpostSetback:   bikeSeatpostPath,
		bounds.InputSaddleRailOffset:  railOffsetPath,
		bounds.InputSaddleRailPitch:   saddleTopPitchPath,
	}
	path, ok := paths[inputErr.Field]
	if !ok {
		return err
	}
	return document.Errors{{Path: path, Raw: document.Flatten(b.Query).Get(path), Err: err}}
}

func (b ResolvedBike) evaluate(limit int) (BikeResult, error) {
	build, err := b.Assemble()
	if err != nil {
		return BikeResult{}, err
	}
	placement := build.Place(bounds.Dynamic)
	res := BikeResult{
		FrameID:        b.Frame.ID,
		Size:           b.Size.Name,
		ForkID:         b.ForkID,
		PostID:         b.Post.ID,
		StemID:         b.Stem.ID,
		AssumedInputs:  b.placementAssumptions(),
		AllForkOptions: b.AllForkOptions,
		Placement:      placement,
	}
	if b.BrpTarget == nil && b.GripTarget == nil {
		return res, nil
	}
	target := b.FitTarget()
	saddle := build.Saddle()
	oval := b.GripOval
	rearDoF, err := assembly.OpenRearCockpit(build.SeatedFrameset().Frameset(), b.Post.Part, saddle, b.Params.RailPitchDeg)
	if err != nil {
		return BikeResult{}, err
	}

	var fittedRear *fit.RearSetup
	if target.BRP != nil {
		solved, err := fit.FitRear(rearDoF, *target.BRP)
		if err != nil {
			return BikeResult{}, err
		}
		fittedRear = &solved
		fittedBuild, err := solved.Seated().AttachFront(placement.Settings.SpacersMm, build.Stem(), build.Handlebar(), build.HandlebarHeadingDeg())
		if err != nil {
			return BikeResult{}, err
		}
		res.SaddleFit = newSaddleFit(solved, fittedBuild.Place(bounds.Dynamic))
		res.SaddleFit.assumptions = b.placementAssumptions()
	}

	submittedFit, err := fit.EvaluateSubmitted(build, target, oval, fittedRear)
	if err != nil {
		return BikeResult{}, err
	}
	res.Fit = &BikeFit{SubmittedFit: submittedFit}

	if target.HandGrip != nil {
		frontOpts := fit.FrontOptions{
			Stems:               catalog.StemOptions(),
			SpacerStepMm:        catalog.SpacerStepMm,
			Handlebar:           b.Bar.Part,
			HandlebarHeadingDeg: b.Params.HandlebarHeadingDeg,
		}

		var (
			offeredForks []BikeForkOption
			ranking      fit.Ranking
		)
		if !b.AllForkOptions {
			var rear fit.RearSetup
			if fittedRear != nil {
				rear = *fittedRear
			} else {
				rear, err = b.openRearSetup(rearDoF, nil)
				if err != nil {
					return BikeResult{}, err
				}
			}
			ranking, err = fit.FitFrontBuilds(rear, target.Hands, oval, frontOpts, limit)
			if err != nil {
				return BikeResult{}, err
			}
		} else {
			offeredForks = b.ForkOptions()
			// Installed physical forks use the sliding-dropout max chainstay
			// even when the submitted bike is on the basis fork.
			installedFrame, err := b.Frame.InstalledFrame(b.Size)
			if err != nil {
				return BikeResult{}, err
			}
			ranking, err = b.fitAcrossForks(installedFrame, offeredForks, saddle, target, oval, frontOpts, limit)
			if err != nil {
				return BikeResult{}, err
			}
		}

		rows := make([]BikeBuild, len(ranking.Builds))
		for i, c := range ranking.Builds {
			row := BikeBuild{Build: c, ForkID: b.ForkID}
			var offeredCup *parts.LowerCupSetup
			if forkIndex, hasFork := c.ForkOption(); hasFork {
				if forkIndex < 0 || forkIndex >= len(offeredForks) {
					return BikeResult{}, fmt.Errorf("fork option index %d out of range [0, %d)", forkIndex, len(offeredForks))
				}
				row.ForkID = offeredForks[forkIndex].ForkOption.ID()
				offeredCup = &offeredForks[forkIndex].LowerCup
			}
			row.AssumedInputs = append(b.fittedAssumptions(offeredCup), catalog.StemAssumptions(c.StemID())...)
			rows[i] = row
		}
		res.Builds = &BikeBuildRanking{Evaluated: ranking.Evaluated, Builds: rows}
	}
	return res, nil
}

// openRearSetup levels the saddle for an automatic fit on rearDoF. A grip-only
// fit retains the submitted insertion and rail offset.
func (b ResolvedBike) openRearSetup(rearDoF *assembly.RearCockpitDoF, brpTarget *pose.Point) (fit.RearSetup, error) {
	if brpTarget != nil {
		return fit.FitRear(rearDoF, *brpTarget)
	}
	seated, err := rearDoF.Clamp(b.Params.PostInsertMm, b.Params.RailOffsetMm)
	if err != nil {
		return fit.RearSetup{}, err
	}
	return fit.FixedRear(seated), nil
}

func (b ResolvedBike) fitAcrossForks(
	installedFrame parts.Frame,
	offeredForks []BikeForkOption,
	saddle parts.Saddle,
	target assembly.FitTarget,
	oval fit.GripOval,
	frontOpts fit.FrontOptions,
	limit int,
) (fit.Ranking, error) {
	if limit < 1 {
		return fit.Ranking{}, fmt.Errorf("build fitting needs a positive build limit, got %d", limit)
	}
	best := make([]fit.Build, 0, min(limit, 16))
	evaluated := 0
	for fi, o := range offeredForks {
		sagPct, err := b.sagFor(o.ForkOption)
		if err != nil {
			return fit.Ranking{}, err
		}
		fk, err := o.ForkOption.PhysicalFork(sagPct)
		if err != nil {
			return fit.Ranking{}, err
		}
		fs, err := assembly.MateFrameset(installedFrame, o.LowerCup, catalog.UpperHeadsetStackMm(), fk, b.Wheels())
		if err != nil {
			return fit.Ranking{}, err
		}
		rearDoF, err := assembly.OpenRearCockpit(fs, b.Post.Part, saddle, b.Params.RailPitchDeg)
		if err != nil {
			return fit.Ranking{}, err
		}
		rear, err := b.openRearSetup(rearDoF, target.BRP)
		if err != nil {
			return fit.Ranking{}, err
		}
		sub, err := fit.FitFrontBuilds(rear, target.Hands, oval, frontOpts, limit)
		if err != nil {
			return fit.Ranking{}, err
		}
		evaluated += sub.Evaluated
		for _, cand := range sub.Builds {
			best = fit.InsertRankedBuild(best, cand.WithForkOption(fi), limit)
		}
	}
	return fit.Ranking{Builds: best, Evaluated: evaluated}, nil
}

// StemID reports the stem's catalog ID.
func (b ResolvedBike) StemID() string {
	return b.Stem.ID
}
