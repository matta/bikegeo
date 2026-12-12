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

	ovalRadiusTol       = 1e-9 // dimensionless boundary tolerance on GripOval radius
	spacerTolMm         = 1e-9 // millimeter round-off slack on steerer spacer steps
	minOvalSemiAxisMm   = 1e-6
	maxSpacerStacks     = 10_000
	maxPreallocatedRows = 16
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
	majorHeading := bounds.WorldHeading(bounds.DynamicWorld, majorAxisHeadingDeg)
	return GripOval{
		semiMinorMm:         semiMinorMm,
		semiMajorMm:         semiMajorMm,
		majorAxisHeadingDeg: majorAxisHeadingDeg,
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

// Valid reports whether o was constructed via NewGripOval or DefaultGripOval.
func (o GripOval) Valid() bool {
	return o.valid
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

// NormalizedRadius returns the elliptical distance of point from center in
// DynamicWorld (1.0 on the oval's boundary). Panics if o is uninitialized or
// if center or point is not in DynamicWorld.
func (o GripOval) NormalizedRadius(center, point pose.Point) float64 {
	o.requireValid()
	d := point.Sub(center)
	return math.Hypot(d.Dot(o.minorPerMm), d.Dot(o.majorPerMm))
}

// Contains reports whether point lies inside or on o's boundary around center
// within round-off tolerance.
func (o GripOval) Contains(center, point pose.Point) bool {
	return o.NormalizedRadius(center, point) <= MaxNormalizedRadius+ovalRadiusTol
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

// Valid reports whether r was constructed via FitRear or FixedRear.
func (r RearSetup) Valid() bool {
	return r.seated != nil
}

// Seated returns r's clamped SeatedFrameset.
func (r RearSetup) Seated() *assembly.SeatedFrameset {
	r.requireValid()
	return r.seated
}

// HasBRPTarget reports whether r was fitted against a BRP target.
func (r RearSetup) HasBRPTarget() bool {
	r.requireValid()
	return r.hasBRP
}

// BRPTarget returns r's requested BRP target and true when HasBRPTarget is true.
func (r RearSetup) BRPTarget() (pose.Point, bool) {
	r.requireValid()
	if !r.hasBRP {
		return pose.Point{}, false
	}
	return r.brpTarget, true
}

// BRPMiss returns BRPTarget − placed BRP and true when HasBRPTarget is true.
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
// HasBRPTarget is true, or enteredGrip unchanged otherwise. Panics if
// enteredGrip is not in DynamicWorld.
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
// classified against its RearSetup, HandGrip target, and GripOval.
type Build struct {
	Status        Status
	Placement     assembly.Placement
	GripTarget    pose.Point          // effective (coupled) HandGrip target in DynamicWorld
	GripMiss      pose.Vector         // GripTarget − placed HandGrip in DynamicWorld
	GripR         float64             // normalized radius on the GripOval
	RearLimitedBy []bounds.InputField // non-empty iff Status == StatusRearLimit

	hasForkOption bool
	forkIndex     int
	hasBRP        bool
	brpTarget     pose.Point
	brpMiss       pose.Vector
}

// HasBRPTarget reports whether b was evaluated with an active BRP target.
func (b Build) HasBRPTarget() bool {
	return b.hasBRP
}

// BRPTarget returns b's requested BRP target and true when HasBRPTarget is true.
func (b Build) BRPTarget() (pose.Point, bool) {
	if !b.hasBRP {
		return pose.Point{}, false
	}
	return b.brpTarget, true
}

// BRPMiss returns BRPTarget − placed BRP and true when HasBRPTarget is true.
func (b Build) BRPMiss() (pose.Vector, bool) {
	if !b.hasBRP {
		return pose.Vector{}, false
	}
	return b.brpMiss, true
}

// ForkOption returns b's index in an offered fork list and true when b was
// tagged via WithForkOption.
func (b Build) ForkOption() (int, bool) {
	if !b.hasForkOption {
		return 0, false
	}
	return b.forkIndex, true
}

// WithForkOption returns a copy of b tagged with non-negative index in an
// offered fork list. Panics if index < 0.
func (b Build) WithForkOption(index int) Build {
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
	return Build{
		Status:        status,
		Placement:     buildObj.Place(bounds.Dynamic),
		GripTarget:    effectiveGrip,
		GripMiss:      gripMiss,
		GripR:         gripR,
		RearLimitedBy: slices.Clone(r.limitedBy),
		hasBRP:        r.hasBRP,
		brpTarget:     r.brpTarget,
		brpMiss:       r.brpMiss,
	}, nil
}

func classifyStatus(rearLimited bool, gripR float64) Status {
	if rearLimited {
		return StatusRearLimit
	}
	if gripR <= MaxNormalizedRadius+ovalRadiusTol {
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
	sa := a.Placement.Settings
	return compareRank(
		a.Status, a.brpMiss, a.GripR,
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
	if order := cmp.Compare(aStatus.Rank(), b.Status.Rank()); order != 0 {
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
	if order := cmp.Compare(aGripR, b.GripR); order != 0 {
		return order
	}
	sb := b.Placement.Settings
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
	stacks, err := spacerSteps(maxSpacers, front.SpacerStepMm)
	if err != nil {
		return Ranking{}, err
	}
	stems, err := prepareStems(front.StemClampHeightMm, front.Stems)
	if err != nil {
		return Ranking{}, err
	}

	effectiveGrip := rear.CoupledGripTarget(enteredGripTarget)
	rearLimited := len(rear.limitedBy) > 0
	best := make([]Build, 0, min(limit, maxPreallocatedRows))
	evaluated := 0

	for _, spacers := range stacks {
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
			candidate := Build{
				Status:        status,
				Placement:     buildObj.Place(bounds.Dynamic),
				GripTarget:    effectiveGrip,
				GripMiss:      gripMiss,
				GripR:         gripR,
				RearLimitedBy: slices.Clone(rear.limitedBy),
				hasBRP:        rear.hasBRP,
				brpTarget:     rear.brpTarget,
				brpMiss:       rear.brpMiss,
			}
			best = InsertRankedBuild(best, candidate, limit)
		}
	}
	return Ranking{Builds: best, Evaluated: evaluated}, nil
}

// InsertRankedBuild inserts candidate into a CompareBuilds-sorted slice,
// keeping only the top limit entries. Panics if limit < 1.
func InsertRankedBuild(best []Build, candidate Build, limit int) []Build {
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

func spacerSteps(maxMm, stepMm float64) ([]float64, error) {
	if !isFinite(maxMm) || maxMm < 0 {
		return nil, fmt.Errorf("spacer limit must be finite and non-negative, got %v mm", maxMm)
	}
	if !isFinite(stepMm) || stepMm <= 0 {
		return nil, fmt.Errorf("spacer step must be positive and finite, got %v mm", stepMm)
	}
	if maxMm == 0 {
		return []float64{0}, nil
	}
	slack := min(spacerTolMm, stepMm*0.25)
	count := math.Floor((maxMm + slack) / stepMm)
	if !(count <= maxSpacerStacks) {
		return nil, fmt.Errorf("spacer step %v mm produces more than %d stacks up to %v mm", stepMm, maxSpacerStacks, maxMm)
	}
	values := make([]float64, 0, int(count)+1)
	for i := 0; ; i++ {
		if i > maxSpacerStacks {
			return nil, fmt.Errorf("spacer step %v mm produces more than %d stacks up to %v mm", stepMm, maxSpacerStacks, maxMm)
		}
		v := float64(i) * stepMm
		if v > maxMm+slack {
			break
		}
		values = append(values, min(v, maxMm))
		if v >= maxMm {
			break
		}
	}
	return values, nil
}
