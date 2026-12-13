// Package fit evaluates bicycle HandGrip acceptance ovals and fits discrete
// stem and spacer options onto a seated frameset, classifying and ordering
// candidate setups by physical reach without heuristic weights.
package fit

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"sort"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

const (
	// MaxNormalizedRadius is the normalized radius on the boundary of a GripOval.
	MaxNormalizedRadius = 1.0

	// OvalRadiusTolerance is the dimensionless boundary round-off tolerance on a
	// GripOval's normalized radius.
	OvalRadiusTolerance = 1e-9

	spacerTolMm          = 1e-9 // millimeter round-off slack on steerer spacer steps
	minOvalSemiAxisMm    = 1e-6
	maxSpacerLadderIndex = math.MaxInt32 // keeps ladder indices well inside int
	maxFitSpacerStacks   = 10_000        // exhaustive-enumeration cap in FitFrontBuilds
	maxPreallocatedRows  = 16
)

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func isFinitePoint(p pose.Point) bool {
	return isFinite(p.X()) && isFinite(p.Y())
}

// GripOval defines an elliptical HandGrip acceptance region in DynamicWorld.
// Its minor and major axes pass through the effective HandGrip target center,
// with the major axis oriented at MajorAxisHeadingDeg in DynamicWorld.
// Construct instances with NewGripOval or DefaultGripOval.
type GripOval struct {
	semiMinorMm         float64
	semiMajorMm         float64
	majorAxisHeadingDeg pose.Deg
	minorPerMm          pose.Vector
	majorPerMm          pose.Vector
	valid               bool
}

// NewGripOval validates and constructs a GripOval in DynamicWorld. Both
// semi-axes must be finite and at least 1e-6 mm with semiMinorMm <= semiMajorMm,
// and majorAxisHeadingDeg must be finite.
func NewGripOval(semiMinorMm, semiMajorMm float64, majorAxisHeadingDeg pose.Deg) (GripOval, error) {
	if !isFinite(semiMinorMm) || semiMinorMm < minOvalSemiAxisMm || !isFinite(1.0/semiMinorMm) {
		return GripOval{}, fmt.Errorf("grip oval semi-minor axis must be finite and >= %v mm, got %v mm", minOvalSemiAxisMm, semiMinorMm)
	}
	if !isFinite(semiMajorMm) || semiMajorMm < minOvalSemiAxisMm || !isFinite(1.0/semiMajorMm) {
		return GripOval{}, fmt.Errorf("grip oval semi-major axis must be finite and >= %v mm, got %v mm", minOvalSemiAxisMm, semiMajorMm)
	}
	if semiMinorMm > semiMajorMm {
		return GripOval{}, fmt.Errorf("grip oval semi-minor axis (%v mm) must not exceed semi-major axis (%v mm)", semiMinorMm, semiMajorMm)
	}
	if !isFinite(float64(majorAxisHeadingDeg)) {
		return GripOval{}, fmt.Errorf("grip oval major-axis heading must be finite, got %v°", majorAxisHeadingDeg)
	}
	wrappedHeading := majorAxisHeadingDeg.Wrapped()
	majorHeading := bounds.WorldHeading(bounds.DynamicWorld, wrappedHeading)
	return GripOval{
		semiMinorMm:         semiMinorMm,
		semiMajorMm:         semiMajorMm,
		majorAxisHeadingDeg: wrappedHeading,
		minorPerMm:          pose.Along(majorHeading.Turn(-90), 1.0/semiMinorMm),
		majorPerMm:          pose.Along(majorHeading, 1.0/semiMajorMm),
		valid:               true,
	}, nil
}

// DefaultGripOval returns the standard HandGrip acceptance oval (10 mm
// semi-minor, 20 mm semi-major, tilted 30° clockwise from vertical = 60°
// heading in DynamicWorld).
func DefaultGripOval() GripOval {
	oval, err := NewGripOval(10, 20, 60)
	if err != nil {
		panic(fmt.Sprintf("fit: invalid default GripOval: %v", err))
	}
	return oval
}

func (o GripOval) requireValid() {
	if !o.valid {
		panic("fit: uninitialized zero-value GripOval")
	}
}

// SemiMinorMm returns the oval's minor semi-axis length in millimeters.
func (o GripOval) SemiMinorMm() float64 {
	o.requireValid()
	return o.semiMinorMm
}

// SemiMajorMm returns the oval's major semi-axis length in millimeters.
func (o GripOval) SemiMajorMm() float64 {
	o.requireValid()
	return o.semiMajorMm
}

// MajorAxisHeadingDeg returns the oval's major-axis heading in DynamicWorld.
func (o GripOval) MajorAxisHeadingDeg() pose.Deg {
	o.requireValid()
	return o.majorAxisHeadingDeg
}

// Normalize projects a DynamicWorld displacement vector into o's normalized
// oval coordinates (minor, major), each divided by its semi-axis so that o's
// boundary is the unit circle minor² + major² = 1. Panics if o is
// uninitialized or displacement is not in DynamicWorld.
func (o GripOval) Normalize(displacement pose.Vector) (minor, major float64) {
	o.requireValid()
	return displacement.Dot(o.minorPerMm), displacement.Dot(o.majorPerMm)
}

// NormalizedRadius returns the elliptical distance of point from center in
// DynamicWorld (1.0 on the oval's boundary). Panics if o is uninitialized or
// if center or point is not in DynamicWorld.
func (o GripOval) NormalizedRadius(center, point pose.Point) float64 {
	minor, major := o.Normalize(point.Sub(center))
	return math.Hypot(minor, major)
}

// Contains reports whether point lies inside or on o's boundary around center
// within round-off tolerance.
func (o GripOval) Contains(center, point pose.Point) bool {
	return o.NormalizedRadius(center, point) <= MaxNormalizedRadius+OvalRadiusTolerance
}

// Status classifies a placed build against the active fit goals.
type Status string

const (
	// StatusReached means the rear saddle reached its BRP target (or had none)
	// and HandGrip landed inside the active GripOval.
	StatusReached Status = "reached"
	// StatusHandsOutOfRange means the rear saddle reached its BRP target (or
	// had none), but HandGrip landed outside the active GripOval.
	StatusHandsOutOfRange Status = "hands_out_of_range"
	// StatusRearLimit means a seatpost insertion or saddle rail offset limit
	// held the saddle off its BRP target.
	StatusRearLimit Status = "rear_limit"
)

// AllStatuses returns every valid fit Status in rank order (best first).
func AllStatuses() []Status {
	return []Status{StatusReached, StatusHandsOutOfRange, StatusRearLimit}
}

// Rank returns s's sort priority (1 = best, 3 = worst). Panics on an unknown Status.
func (s Status) Rank() int {
	switch s {
	case StatusReached:
		return 1
	case StatusHandsOutOfRange:
		return 2
	case StatusRearLimit:
		return 3
	default:
		panic(fmt.Sprintf("fit: invalid Status %q", s))
	}
}

// RearSetup holds an evaluated rear cockpit ready for front-cockpit search,
// sealing the relationship between the seated frameset, any active BRP target,
// and the hardware limits encountered while fitting to it. Construct instances
// with FitRear or FixedRear.
type RearSetup struct {
	seated    *assembly.SeatedFrameset
	hasBRP    bool
	brpTarget pose.Point
	brpMiss   pose.Vector
	limitedBy []bounds.InputField
}

// FitRear fits rear to brpTarget in DynamicWorld and records the resulting
// SeatedFrameset, BRP miss, and any limiting rear inputs.
func FitRear(rear *assembly.RearCockpitDoF, brpTarget pose.Point) (RearSetup, error) {
	seated, limited, err := rear.FitToBRP(brpTarget)
	if err != nil {
		return RearSetup{}, err
	}
	miss := brpTarget.Sub(seated.DynamicSaddle().BRP.Origin())
	if !isFinite(miss.X()) || !isFinite(miss.Y()) {
		return RearSetup{}, fmt.Errorf("rear BRP miss is not finite")
	}
	return RearSetup{
		seated:    seated,
		hasBRP:    true,
		brpTarget: brpTarget,
		brpMiss:   miss,
		limitedBy: slices.Clone(limited),
	}, nil
}

// FixedRear wraps an already-clamped SeatedFrameset for cockpit fitting without
// a BRP target. Panics if seated is nil or uninitialized.
func FixedRear(seated *assembly.SeatedFrameset) RearSetup {
	_ = seated.DynamicSaddle()
	return RearSetup{seated: seated}
}

func (r RearSetup) requireValid() {
	if r.seated == nil {
		panic("fit: uninitialized zero-value RearSetup")
	}
}

// Seated returns r's clamped SeatedFrameset.
func (r RearSetup) Seated() *assembly.SeatedFrameset {
	r.requireValid()
	return r.seated
}

// BRPTarget returns r's requested BRP target and true when r was fitted
// against a BRP target.
func (r RearSetup) BRPTarget() (pose.Point, bool) {
	r.requireValid()
	if !r.hasBRP {
		return pose.Point{}, false
	}
	return r.brpTarget, true
}

// BRPMiss returns BRPTarget − placed BRP and true when r was fitted against a
// BRP target.
func (r RearSetup) BRPMiss() (pose.Vector, bool) {
	r.requireValid()
	if !r.hasBRP {
		return pose.Vector{}, false
	}
	return r.brpMiss, true
}

// LimitedBy returns a copy of the rear inputs that hit a bound during FitRear,
// or nil when the BRP target was reached or unset.
func (r RearSetup) LimitedBy() []bounds.InputField {
	r.requireValid()
	return slices.Clone(r.limitedBy)
}

// CoupledGripTarget returns the effective HandGrip target in DynamicWorld for
// r's placed saddle: shifted by the saddle's displacement from BRPTarget when
// r was fitted against a BRP target, or enteredGrip unchanged otherwise.
// Panics if enteredGrip is not in DynamicWorld.
func (r RearSetup) CoupledGripTarget(enteredGrip pose.Point) pose.Point {
	r.requireValid()
	placedBRP := r.seated.DynamicSaddle().BRP.Origin()
	if !r.hasBRP {
		_ = enteredGrip.Sub(placedBRP) // enforce DynamicWorld
		return enteredGrip
	}
	return placedBRP.Add(enteredGrip.Sub(r.brpTarget))
}

// StemOption is one discrete physical stem choice offered to cockpit fitting.
type StemOption struct {
	LengthMm float64
	AngleDeg pose.Deg
}

// Validate checks that s has a positive finite length and a finite angle.
func (s StemOption) Validate() error {
	if !isFinite(s.LengthMm) || s.LengthMm <= 0 {
		return fmt.Errorf("stem option length must be positive and finite, got %v mm", s.LengthMm)
	}
	if !isFinite(float64(s.AngleDeg)) {
		return fmt.Errorf("stem option angle must be finite, got %v°", s.AngleDeg)
	}
	return nil
}

// FrontOptions lists the discrete front-cockpit hardware evaluated on a
// RearSetup by FitFrontBuilds.
type FrontOptions struct {
	StemClampHeightMm float64
	Stems             []StemOption
	SpacerStepMm      float64
	Handlebar         parts.Handlebar
}

// Build is one evaluated discrete cockpit setup placed in DynamicWorld and
// classified against its RearSetup, HandGrip target, and GripOval. Construct
// instances through RearSetup.AttachAndEvaluate or FitFrontBuilds.
type Build struct {
	valid         bool
	status        Status
	placement     assembly.Placement
	gripTarget    pose.Point          // effective (coupled) HandGrip target in DynamicWorld
	gripMiss      pose.Vector         // gripTarget − placed HandGrip in DynamicWorld
	gripR         float64             // normalized radius on the GripOval
	rearLimitedBy []bounds.InputField // non-empty iff status == StatusRearLimit

	hasForkOption bool
	forkIndex     int
	hasBRP        bool
	brpTarget     pose.Point
	brpMiss       pose.Vector
}

func newBuild(
	rear RearSetup,
	status Status,
	placement assembly.Placement,
	gripTarget pose.Point,
	gripMiss pose.Vector,
	gripR float64,
) Build {
	rear.requireValid()
	if !isFinite(gripR) || gripR < 0 {
		panic(fmt.Sprintf("fit: invalid GripR %v", gripR))
	}
	if !isFinitePoint(gripTarget) || !isFinite(gripMiss.X()) || !isFinite(gripMiss.Y()) {
		panic("fit: non-finite grip metrics in Build")
	}
	var rearLimitedBy []bounds.InputField
	var brpMiss pose.Vector
	switch status {
	case StatusReached:
		if len(rear.limitedBy) != 0 {
			panic("fit: StatusReached build cannot carry rear limits")
		}
		if gripR > MaxNormalizedRadius+OvalRadiusTolerance {
			panic(fmt.Sprintf("fit: StatusReached build has GripR %v > %v", gripR, MaxNormalizedRadius))
		}
	case StatusHandsOutOfRange:
		if len(rear.limitedBy) != 0 {
			panic("fit: StatusHandsOutOfRange build cannot carry rear limits")
		}
		if gripR <= MaxNormalizedRadius+OvalRadiusTolerance {
			panic(fmt.Sprintf("fit: StatusHandsOutOfRange build has GripR %v <= %v", gripR, MaxNormalizedRadius))
		}
	case StatusRearLimit:
		if !rear.hasBRP || len(rear.limitedBy) == 0 {
			panic("fit: StatusRearLimit build requires active BRP target and non-empty rear limits")
		}
		rearLimitedBy = slices.Clone(rear.limitedBy)
		brpMiss = rear.brpMiss
	default:
		panic(fmt.Sprintf("fit: invalid Status %q", status))
	}
	return Build{
		valid:         true,
		status:        status,
		placement:     placement,
		gripTarget:    gripTarget,
		gripMiss:      gripMiss,
		gripR:         gripR,
		rearLimitedBy: rearLimitedBy,
		hasBRP:        rear.hasBRP,
		brpTarget:     rear.brpTarget,
		brpMiss:       brpMiss,
	}
}

func (b Build) requireValid() {
	if !b.valid {
		panic("fit: uninitialized zero-value Build")
	}
}

// Valid reports whether b was constructed via AttachAndEvaluate or FitFrontBuilds.
func (b Build) Valid() bool {
	return b.valid
}

// Status returns b's physical fit classification.
func (b Build) Status() Status {
	b.requireValid()
	return b.status
}

// Placement returns b's dynamic bike placement.
func (b Build) Placement() assembly.Placement {
	b.requireValid()
	return b.placement
}

// GripTarget returns b's effective (coupled) HandGrip target in DynamicWorld.
func (b Build) GripTarget() pose.Point {
	b.requireValid()
	return b.gripTarget
}

// GripMiss returns GripTarget − placed HandGrip in DynamicWorld.
func (b Build) GripMiss() pose.Vector {
	b.requireValid()
	return b.gripMiss
}

// GripR returns b's normalized elliptical distance on the active GripOval.
func (b Build) GripR() float64 {
	b.requireValid()
	return b.gripR
}

// RearLimitedBy returns a defensive copy of the rear inputs that hit a bound
// when Status() == StatusRearLimit, or nil otherwise.
func (b Build) RearLimitedBy() []bounds.InputField {
	b.requireValid()
	if b.status != StatusRearLimit {
		return nil
	}
	return slices.Clone(b.rearLimitedBy)
}

// HasBRPTarget reports whether b was evaluated with an active BRP target.
func (b Build) HasBRPTarget() bool {
	b.requireValid()
	return b.hasBRP
}

// BRPTarget returns b's requested BRP target and true when HasBRPTarget is true.
func (b Build) BRPTarget() (pose.Point, bool) {
	b.requireValid()
	if !b.hasBRP {
		return pose.Point{}, false
	}
	return b.brpTarget, true
}

// BRPMiss returns BRPTarget − placed BRP and true when Status() == StatusRearLimit,
// and false otherwise.
func (b Build) BRPMiss() (pose.Vector, bool) {
	b.requireValid()
	if b.status != StatusRearLimit {
		return pose.Vector{}, false
	}
	return b.brpMiss, true
}

// ForkOption returns b's index in an offered fork list and true when b was
// tagged via WithForkOption.
func (b Build) ForkOption() (int, bool) {
	b.requireValid()
	if !b.hasForkOption {
		return 0, false
	}
	return b.forkIndex, true
}

// WithForkOption returns a copy of b tagged with non-negative index in an
// offered fork list. Panics if b is uninitialized or index < 0.
func (b Build) WithForkOption(index int) Build {
	b.requireValid()
	if index < 0 {
		panic(fmt.Sprintf("fit: WithForkOption requires non-negative index, got %d", index))
	}
	b.hasForkOption = true
	b.forkIndex = index
	return b
}

// AttachAndEvaluate mounts (spacersMm, stem, bar) onto r's seated frameset and
// classifies the resulting build against enteredGripTarget and oval. Constructing
// the build from r guarantees the placed saddle and rear status cannot diverge.
func (r RearSetup) AttachAndEvaluate(
	spacersMm float64,
	stem parts.Stem,
	bar parts.Handlebar,
	enteredGripTarget pose.Point,
	oval GripOval,
) (Build, error) {
	r.requireValid()
	oval.requireValid()
	if !isFinitePoint(enteredGripTarget) {
		return Build{}, bounds.NewInputError(bounds.InputFitTargetGrip, "HandGrip fit target must be finite, got (%v, %v) mm", enteredGripTarget.X(), enteredGripTarget.Y())
	}
	buildObj, err := r.seated.AttachFront(spacersMm, stem, bar)
	if err != nil {
		return Build{}, err
	}
	effectiveGrip := r.CoupledGripTarget(enteredGripTarget)
	placedGrip := buildObj.DynamicHandlebar().HandGrip.Origin()
	gripMiss := effectiveGrip.Sub(placedGrip)
	gripR := oval.NormalizedRadius(effectiveGrip, placedGrip)
	if !isFinite(gripR) || !isFinite(gripMiss.X()) || !isFinite(gripMiss.Y()) {
		return Build{}, fmt.Errorf("build fit metric is not finite")
	}
	status := classifyStatus(len(r.limitedBy) > 0, gripR)
	return newBuild(r, status, buildObj.Place(bounds.Dynamic), effectiveGrip, gripMiss, gripR), nil
}

func classifyStatus(rearLimited bool, gripR float64) Status {
	if rearLimited {
		return StatusRearLimit
	}
	if gripR <= MaxNormalizedRadius+OvalRadiusTolerance {
		return StatusReached
	}
	return StatusHandsOutOfRange
}

// CompareBuilds orders candidate builds best first:
//  1. Status tier (reached -> hands_out_of_range -> rear_limit)
//  2. On rear_limit: |BRP Y miss| ascending, then |BRP X miss| ascending
//  3. GripR ascending
//  4. Hardware tie-breaks: fewer spacers, shorter stem, smaller |stem angle|,
//     positive over negative stem angle, then offered-fork order ascending.
func CompareBuilds(a, b Build) int {
	a.requireValid()
	b.requireValid()
	sa := a.placement.Settings
	return compareRank(
		a.status, a.brpMiss, a.gripR,
		sa.SpacersMm, sa.StemLengthMm, sa.StemAngleDeg, a.hasForkOption, a.forkIndex,
		&b,
	)
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case !a && b:
		return -1
	default:
		return 1
	}
}

func compareRank(
	aStatus Status,
	aBrpMiss pose.Vector,
	aGripR float64,
	aSpacersMm, aLengthMm float64,
	aAngleDeg pose.Deg,
	aHasFork bool,
	aForkIndex int,
	b *Build,
) int {
	if order := cmp.Compare(aStatus.Rank(), b.status.Rank()); order != 0 {
		return order
	}
	if aStatus == StatusRearLimit {
		if order := cmp.Or(
			cmp.Compare(math.Abs(aBrpMiss.Y()), math.Abs(b.brpMiss.Y())),
			cmp.Compare(math.Abs(aBrpMiss.X()), math.Abs(b.brpMiss.X())),
		); order != 0 {
			return order
		}
	}
	if order := cmp.Compare(aGripR, b.gripR); order != 0 {
		return order
	}
	sb := b.placement.Settings
	return cmp.Or(
		cmp.Compare(aSpacersMm, sb.SpacersMm),
		cmp.Compare(aLengthMm, sb.StemLengthMm),
		cmp.Compare(math.Abs(float64(aAngleDeg)), math.Abs(float64(sb.StemAngleDeg))),
		cmp.Compare(float64(sb.StemAngleDeg), float64(aAngleDeg)),
		compareBool(aHasFork, b.hasForkOption),
		cmp.Compare(aForkIndex, b.forkIndex),
	)
}

// Ranking is the result of FitFrontBuilds.
type Ranking struct {
	Builds    []Build // best first; at most the requested limit
	Evaluated int     // (spacers, stem) combinations placed and evaluated
}

type preparedStem struct {
	opt  StemOption
	part parts.Stem
}

func prepareStems(clampHeightMm float64, options []StemOption) ([]preparedStem, error) {
	if !isFinite(clampHeightMm) || clampHeightMm <= 0 {
		return nil, fmt.Errorf("clamp height must be finite and positive, got %v mm", clampHeightMm)
	}
	if len(options) == 0 {
		return nil, fmt.Errorf("build fitting needs at least one stem option")
	}
	seen := make(map[StemOption]bool, len(options))
	out := make([]preparedStem, len(options))
	for i, opt := range options {
		if err := opt.Validate(); err != nil {
			return nil, fmt.Errorf("stem option %d: %w", i, err)
		}
		if seen[opt] {
			return nil, fmt.Errorf("stem option %d duplicates %v mm at %v°", i, opt.LengthMm, opt.AngleDeg)
		}
		seen[opt] = true
		part, err := parts.NewStem(clampHeightMm, opt.LengthMm, opt.AngleDeg)
		if err != nil {
			return nil, err
		}
		out[i] = preparedStem{opt: opt, part: part}
	}
	return out, nil
}

// FitFrontBuilds evaluates every discrete (spacers, stem) combination on rear
// against enteredGripTarget and oval, returning the top limit builds ordered by
// CompareBuilds.
func FitFrontBuilds(
	rear RearSetup,
	enteredGripTarget pose.Point,
	oval GripOval,
	front FrontOptions,
	limit int,
) (Ranking, error) {
	rear.requireValid()
	oval.requireValid()
	if !front.Handlebar.Valid() {
		panic("fit: invalid Handlebar")
	}
	if !isFinitePoint(enteredGripTarget) {
		return Ranking{}, bounds.NewInputError(bounds.InputFitTargetGrip, "HandGrip fit target must be finite, got (%v, %v) mm", enteredGripTarget.X(), enteredGripTarget.Y())
	}
	if limit < 1 {
		return Ranking{}, fmt.Errorf("build fitting needs a positive build limit, got %d", limit)
	}
	maxSpacers := rear.seated.Frameset().Steerer().AllowedSpacers().Max()
	ladder, err := NewSpacerLadder(maxSpacers, front.SpacerStepMm)
	if err != nil {
		return Ranking{}, err
	}
	if ladder.Count() > maxFitSpacerStacks {
		return Ranking{}, fmt.Errorf("spacer step %v mm produces more than %d stacks up to %v mm", front.SpacerStepMm, maxFitSpacerStacks, maxSpacers)
	}
	stems, err := prepareStems(front.StemClampHeightMm, front.Stems)
	if err != nil {
		return Ranking{}, err
	}

	effectiveGrip := rear.CoupledGripTarget(enteredGripTarget)
	rearLimited := len(rear.limitedBy) > 0
	best := make([]Build, 0, min(limit, maxPreallocatedRows))
	evaluated := 0

	for stackIdx := range ladder.Count() {
		spacers := ladder.At(stackIdx)
		for _, st := range stems {
			buildObj, err := rear.seated.AttachFront(spacers, st.part, front.Handlebar)
			if err != nil {
				return Ranking{}, err
			}
			placedGrip := buildObj.DynamicHandlebar().HandGrip.Origin()
			gripR := oval.NormalizedRadius(effectiveGrip, placedGrip)
			if !isFinite(gripR) {
				return Ranking{}, fmt.Errorf("build fit metric is not finite")
			}
			evaluated++
			status := classifyStatus(rearLimited, gripR)
			if len(best) == limit && compareRank(status, rear.brpMiss, gripR, spacers, st.opt.LengthMm, st.opt.AngleDeg, false, 0, &best[len(best)-1]) >= 0 {
				continue
			}
			gripMiss := effectiveGrip.Sub(placedGrip)
			if !isFinite(gripMiss.X()) || !isFinite(gripMiss.Y()) {
				return Ranking{}, fmt.Errorf("build fit metric is not finite")
			}
			candidate := newBuild(rear, status, buildObj.Place(bounds.Dynamic), effectiveGrip, gripMiss, gripR)
			best = InsertRankedBuild(best, candidate, limit)
		}
	}
	return Ranking{Builds: best, Evaluated: evaluated}, nil
}

// InsertRankedBuild inserts candidate into a CompareBuilds-sorted slice,
// keeping only the top limit entries. Panics if limit < 1.
func InsertRankedBuild(best []Build, candidate Build, limit int) []Build {
	candidate.requireValid()
	if limit < 1 {
		panic(fmt.Sprintf("fit: InsertRankedBuild requires positive limit, got %d", limit))
	}
	if len(best) > limit {
		best = best[:limit]
	}
	if len(best) == limit && CompareBuilds(candidate, best[len(best)-1]) >= 0 {
		return best
	}
	i := sort.Search(len(best), func(i int) bool { return CompareBuilds(candidate, best[i]) < 0 })
	if len(best) < limit {
		best = append(best, Build{})
	}
	copy(best[i+1:], best[i:len(best)-1])
	best[i] = candidate
	return best
}

// SpacerLadder represents the discrete steerer spacer stacks offered on one
// steerer: 0, one step, two steps, and so on while within endpoint round-off
// slack of the steerer's maximum spacer allowance, each trimmed to that limit.
// It stores only the step, limit, and last index so fine steps cost O(1) memory.
// Construct instances with NewSpacerLadder.
type SpacerLadder struct {
	stepMm float64
	maxMm  float64
	last   int
}

// NewSpacerLadder validates and constructs a SpacerLadder from 0 by stepMm up
// to maxMm. Endpoint slack is min(1e-9 mm, stepMm/4) so round-off at exact
// multiples is absorbed without duplicating the top stack on sub-nanometer steps.
func NewSpacerLadder(maxMm, stepMm float64) (SpacerLadder, error) {
	if !isFinite(maxMm) || maxMm < 0 {
		return SpacerLadder{}, fmt.Errorf("spacer limit must be finite and non-negative, got %v mm", maxMm)
	}
	if !isFinite(stepMm) || stepMm <= 0 {
		return SpacerLadder{}, fmt.Errorf("spacer step must be positive and finite, got %v mm", stepMm)
	}
	if maxMm == 0 {
		return SpacerLadder{stepMm: stepMm, maxMm: 0, last: 0}, nil
	}
	slack := min(spacerTolMm, stepMm*0.25)
	count := math.Floor((maxMm + slack) / stepMm)
	if !(count <= maxSpacerLadderIndex) {
		return SpacerLadder{}, fmt.Errorf("spacer step %v mm is too fine: more than %d stacks up to %v mm", stepMm, maxSpacerLadderIndex, maxMm)
	}
	last := int(count)
	for last > 0 && float64(last)*stepMm > maxMm+slack {
		last--
	}
	for float64(last+1)*stepMm <= maxMm+slack {
		if last >= maxSpacerLadderIndex {
			return SpacerLadder{}, fmt.Errorf("spacer step %v mm is too fine: more than %d stacks up to %v mm", stepMm, maxSpacerLadderIndex, maxMm)
		}
		last++
	}
	return SpacerLadder{stepMm: stepMm, maxMm: maxMm, last: last}, nil
}

func (l SpacerLadder) requireValid() {
	if l.stepMm <= 0 {
		panic("fit: uninitialized zero-value SpacerLadder")
	}
}

// Count returns the number of discrete spacer stacks in l (always >= 1).
func (l SpacerLadder) Count() int {
	l.requireValid()
	return l.last + 1
}

// At returns the index-th spacer stack in millimeters for 0 <= index < l.Count().
func (l SpacerLadder) At(index int) float64 {
	l.requireValid()
	if index < 0 || index > l.last {
		panic(fmt.Sprintf("fit: spacer ladder index %d out of [0, %d]", index, l.last))
	}
	return min(float64(index)*l.stepMm, l.maxMm)
}

// Around returns the indices of the stacks on either side of valueMm, both
// clamped to [0, l.Count()-1]; a NaN value counts as 0.
func (l SpacerLadder) Around(valueMm float64) (below, above int) {
	l.requireValid()
	index := math.Floor(valueMm / l.stepMm)
	if !(index >= 0) {
		index = 0
	}
	below = int(min(index, float64(l.last)))
	return below, min(below+1, l.last)
}
