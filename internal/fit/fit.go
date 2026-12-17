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

	spacerToleranceMm    = 1e-9 // millimeter round-off slack on steerer spacer steps
	minOvalSemiAxisMm    = 1e-6
	maxSpacerLadderIndex = math.MaxInt32 // keeps ladder indices well inside int
	maxFitSpacerStacks   = 10_000        // exhaustive-enumeration cap in VisitCockpits and FitFrontBuilds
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
// Construct instances with NewGripOval.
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
// and majorAxisHeadingDeg must be finite. A rejection is a *bounds.InputError
// naming the offending value; an inverted pair names the semi-minor axis.
func NewGripOval(semiMinorMm, semiMajorMm float64, majorAxisHeadingDeg pose.Deg) (GripOval, error) {
	if !isFinite(semiMinorMm) || semiMinorMm < minOvalSemiAxisMm || !isFinite(1.0/semiMinorMm) {
		return GripOval{}, bounds.NewInputError(bounds.InputGripOvalMinor, "grip oval semi-minor axis must be finite and >= %v mm, got %v mm", minOvalSemiAxisMm, semiMinorMm)
	}
	if !isFinite(semiMajorMm) || semiMajorMm < minOvalSemiAxisMm || !isFinite(1.0/semiMajorMm) {
		return GripOval{}, bounds.NewInputError(bounds.InputGripOvalMajor, "grip oval semi-major axis must be finite and >= %v mm, got %v mm", minOvalSemiAxisMm, semiMajorMm)
	}
	if semiMinorMm > semiMajorMm {
		return GripOval{}, bounds.NewInputError(bounds.InputGripOvalMinor, "grip oval semi-minor axis (%v mm) must not exceed semi-major axis (%v mm)", semiMinorMm, semiMajorMm)
	}
	if !isFinite(float64(majorAxisHeadingDeg)) {
		return GripOval{}, bounds.NewInputError(bounds.InputGripOvalHeading, "grip oval major-axis heading must be finite, got %v°", majorAxisHeadingDeg)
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

// Valid reports whether o was built by NewGripOval.
func (o GripOval) Valid() bool { return o.valid }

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
	return insideOval(o.NormalizedRadius(center, point))
}

// insideOval reports whether a HandGrip with this miss ratio lies inside or on
// the oval around its target, within round-off tolerance. Every grip status and
// "reached" flag is decided from gripMissRatio through this one rule, so a
// build's figures can't disagree with its status.
func insideOval(gripMissRatio float64) bool {
	return gripMissRatio <= MaxNormalizedRadius+OvalRadiusTolerance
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
	// StatusRearLimit means the saddle reaches the BRP target's height, but a
	// seatpost insertion or saddle rail offset limit holds it off the target's
	// angle about BB.
	StatusRearLimit Status = "rear_limit"
	// StatusHeightOutOfRange means no seatpost position reaches the BRP
	// target's height.
	StatusHeightOutOfRange Status = "height_out_of_range"
)

// AllStatuses returns every valid fit Status in rank order (best first).
func AllStatuses() []Status {
	return []Status{StatusReached, StatusHandsOutOfRange, StatusRearLimit, StatusHeightOutOfRange}
}

// Rank returns s's sort priority (1 = best, 4 = worst). Panics on an unknown Status.
func (s Status) Rank() int {
	switch s {
	case StatusReached:
		return 1
	case StatusHandsOutOfRange:
		return 2
	case StatusRearLimit:
		return 3
	case StatusHeightOutOfRange:
		return 4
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
	rearMiss
	limitedBy []bounds.InputField
}

// rearMiss is how a rear fit missed its BRP target: a status, with the angle
// miss on StatusRearLimit or the height miss on StatusHeightOutOfRange. A
// rear that reached its target, or had none, has StatusReached.
type rearMiss struct {
	rearStatus   Status
	angleMissDeg pose.Deg
	heightMissMm float64
}

// size returns the magnitude CompareBuilds orders misses of one status by.
func (m rearMiss) size() float64 {
	switch m.rearStatus {
	case StatusRearLimit:
		return math.Abs(float64(m.angleMissDeg))
	case StatusHeightOutOfRange:
		return math.Abs(m.heightMissMm)
	case StatusReached, StatusHandsOutOfRange:
		return 0
	}
	panic(fmt.Sprintf("fit: unknown rear status %q", m.rearStatus))
}

// FitRear fits rear to brpTarget in DynamicWorld and records the resulting
// SeatedFrameset, BRP miss, and any limiting rear inputs.
func FitRear(rear *assembly.RearCockpitDoF, brpTarget pose.Point) (RearSetup, error) {
	fitted, err := rear.FitToBRP(brpTarget)
	if err != nil {
		return RearSetup{}, err
	}
	miss := rearMiss{rearStatus: StatusReached}
	switch fitted.Outcome {
	case assembly.RearExact:
	case assembly.RearLimit:
		miss = rearMiss{rearStatus: StatusRearLimit, angleMissDeg: fitted.AngleMissDeg}
	case assembly.RearHeightOutOfRange:
		miss = rearMiss{rearStatus: StatusHeightOutOfRange, heightMissMm: fitted.HeightMissMm}
	default:
		panic(fmt.Sprintf("fit: invalid rear outcome %d", fitted.Outcome))
	}
	if !isFinite(float64(miss.angleMissDeg)) || !isFinite(miss.heightMissMm) {
		return RearSetup{}, fmt.Errorf("rear BRP miss is not finite")
	}
	if (miss.rearStatus == StatusReached) != (len(fitted.LimitedBy) == 0) {
		panic("fit: rear fit limits disagree with its outcome")
	}
	return RearSetup{
		seated:    fitted.Seated,
		hasBRP:    true,
		brpTarget: brpTarget,
		rearMiss:  miss,
		limitedBy: slices.Clone(fitted.LimitedBy),
	}, nil
}

// FixedRear wraps an already-clamped SeatedFrameset for cockpit fitting without
// a BRP target. Panics if seated is nil or uninitialized.
func FixedRear(seated *assembly.SeatedFrameset) RearSetup {
	_ = seated.DynamicSaddle()
	return RearSetup{seated: seated, rearStatus: StatusReached}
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

// SaddleStatus returns StatusReached when the saddle reached its BRP target or
// had none, and otherwise StatusRearLimit or StatusHeightOutOfRange.
func (r RearSetup) SaddleStatus() Status {
	r.requireValid()
	return r.rearStatus
}

// BRPAngleMiss returns the BRP target's chart angle minus the placed BRP's and
// true when SaddleStatus is StatusRearLimit. The placed BRP is then at the
// target's BRP height, and a positive miss means the target sits steeper,
// further forward, than the saddle reaches.
func (r RearSetup) BRPAngleMiss() (pose.Deg, bool) {
	r.requireValid()
	return r.angleMiss()
}

// BRPHeightMiss returns the BRP target's height minus the placed BRP's and
// true when SaddleStatus is StatusHeightOutOfRange.
func (r RearSetup) BRPHeightMiss() (float64, bool) {
	r.requireValid()
	return r.heightMiss()
}

func (m rearMiss) angleMiss() (pose.Deg, bool) {
	if m.rearStatus != StatusRearLimit {
		return 0, false
	}
	return m.angleMissDeg, true
}

func (m rearMiss) heightMiss() (float64, bool) {
	if m.rearStatus != StatusHeightOutOfRange {
		return 0, false
	}
	return m.heightMissMm, true
}

// LimitedBy returns a copy of the rear inputs that hit a bound during FitRear,
// or nil when the BRP target was reached or unset.
func (r RearSetup) LimitedBy() []bounds.InputField {
	r.requireValid()
	return slices.Clone(r.limitedBy)
}

// GripTarget returns the HandGrip target hands gives for r's placed saddle,
// in DynamicWorld, or an input error when it is not finite. Panics if hands is
// nil or its target is not in DynamicWorld.
func (r RearSetup) GripTarget(hands assembly.HandRelation) (pose.Point, error) {
	r.requireValid()
	if hands == nil {
		panic("fit: a HandGrip target needs a hand relation")
	}
	placedBRP := r.seated.DynamicSaddle().BRP.Origin()
	grip := hands.GripTarget(placedBRP)
	_ = grip.Sub(placedBRP) // enforce DynamicWorld
	if !isFinitePoint(grip) {
		return pose.Point{}, bounds.NewInputError(bounds.InputFitTargetGrip, "HandGrip fit target must be finite, got (%v, %v) mm", grip.X(), grip.Y())
	}
	return grip, nil
}

// StemOption is one offered physical stem, keyed by the identity carried into
// the fitted build so setups with the same extension can be distinguished.
type StemOption struct {
	ID   string
	Part parts.Stem
}

// ValidateStemOptions rejects missing hardware and duplicate identities.
func ValidateStemOptions(options []StemOption) error {
	if len(options) == 0 {
		return fmt.Errorf("need at least one stem option")
	}
	seen := make(map[string]bool, len(options))
	for index, option := range options {
		if !option.Part.Valid() {
			return fmt.Errorf("stem %d is invalid", index)
		}
		if option.ID == "" {
			return fmt.Errorf("stem %d is missing an ID", index)
		}
		if seen[option.ID] {
			return fmt.Errorf("stem %d duplicates ID %q", index, option.ID)
		}
		seen[option.ID] = true
	}
	return nil
}

// FrontOptions lists the discrete front-cockpit hardware evaluated on a
// RearSetup by FitFrontBuilds.
type FrontOptions struct {
	Stems        []StemOption
	SpacerStepMm float64
	Handlebar    parts.Handlebar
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
	gripMissRatio float64             // gripMiss relative to the GripOval's reach that way; 1 is its edge
	rearLimitedBy []bounds.InputField // non-empty iff the rear missed its BRP target

	stem          StemOption
	hasForkOption bool
	forkIndex     int
	hasBRP        bool
	brpTarget     pose.Point
	rearMiss
}

func newBuild(
	rear RearSetup,
	status Status,
	placement assembly.Placement,
	gripTarget pose.Point,
	gripMiss pose.Vector,
	gripMissRatio float64,
) Build {
	rear.requireValid()
	if !isFinite(gripMissRatio) || gripMissRatio < 0 {
		panic(fmt.Sprintf("fit: invalid GripMissRatio %v", gripMissRatio))
	}
	if !isFinitePoint(gripTarget) || !isFinite(gripMiss.X()) || !isFinite(gripMiss.Y()) {
		panic("fit: non-finite grip metrics in Build")
	}
	var rearLimitedBy []bounds.InputField
	switch status {
	case StatusReached:
		if rear.rearStatus != StatusReached {
			panic("fit: StatusReached build cannot carry a rear miss")
		}
		if gripMissRatio > MaxNormalizedRadius+OvalRadiusTolerance {
			panic(fmt.Sprintf("fit: StatusReached build has GripMissRatio %v > %v", gripMissRatio, MaxNormalizedRadius))
		}
	case StatusHandsOutOfRange:
		if rear.rearStatus != StatusReached {
			panic("fit: StatusHandsOutOfRange build cannot carry a rear miss")
		}
		if gripMissRatio <= MaxNormalizedRadius+OvalRadiusTolerance {
			panic(fmt.Sprintf("fit: StatusHandsOutOfRange build has GripMissRatio %v <= %v", gripMissRatio, MaxNormalizedRadius))
		}
	case StatusRearLimit, StatusHeightOutOfRange:
		if !rear.hasBRP || rear.rearStatus != status || len(rear.limitedBy) == 0 {
			panic(fmt.Sprintf("fit: %s build requires an active BRP target missed the same way, with rear limits", status))
		}
		rearLimitedBy = slices.Clone(rear.limitedBy)
	default:
		panic(fmt.Sprintf("fit: invalid Status %q", status))
	}
	return Build{
		valid:         true,
		status:        status,
		placement:     placement,
		gripTarget:    gripTarget,
		gripMiss:      gripMiss,
		gripMissRatio: gripMissRatio,
		rearLimitedBy: rearLimitedBy,
		hasBRP:        rear.hasBRP,
		brpTarget:     rear.brpTarget,
		rearMiss:      rear.rearMiss,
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

// GripMissRatio returns how far b's HandGrip lies from its target, divided by
// how far the active GripOval reaches in that direction: 0 at the target, 1 on
// the oval's edge, and more than 1 outside it. It ranks builds better than the
// distance alone, because the oval allows a longer miss in one direction than
// in another.
func (b Build) GripMissRatio() float64 {
	b.requireValid()
	return b.gripMissRatio
}

// RearLimitedBy returns a defensive copy of the rear inputs that hit a bound
// when Status() is StatusRearLimit or StatusHeightOutOfRange, or nil
// otherwise.
func (b Build) RearLimitedBy() []bounds.InputField {
	b.requireValid()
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

// BRPAngleMiss returns the BRP target's chart angle minus the placed BRP's and
// true when Status() is StatusRearLimit, as RearSetup.BRPAngleMiss describes.
func (b Build) BRPAngleMiss() (pose.Deg, bool) {
	b.requireValid()
	return b.angleMiss()
}

// BRPHeightMiss returns the BRP target's height minus the placed BRP's and
// true when Status() is StatusHeightOutOfRange.
func (b Build) BRPHeightMiss() (float64, bool) {
	b.requireValid()
	return b.heightMiss()
}

// StemID reports the offered stem identity, if the build was enumerated.
func (b Build) StemID() string {
	b.requireValid()
	return b.stem.ID
}

// Stem reports the physical option installed by the fitter. The zero option
// denotes a placement evaluated directly without an offered stem identity.
func (b Build) Stem() StemOption {
	b.requireValid()
	return b.stem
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
// classifies the resulting build against the HandGrip target hands gives for
// r's placed saddle and oval. Constructing the build from r guarantees the
// placed saddle and rear status cannot diverge. HandGrip's figures come from
// the frameset's assembly.HandGripLine, as in FitFrontBuilds, so the two agree
// exactly on the same build.
func (r RearSetup) AttachAndEvaluate(
	spacersMm float64,
	stem parts.Stem,
	bar parts.Handlebar,
	hands assembly.HandRelation,
	oval GripOval,
) (Build, error) {
	r.requireValid()
	oval.requireValid()
	effectiveGrip, err := r.GripTarget(hands)
	if err != nil {
		return Build{}, err
	}
	buildObj, err := r.seated.AttachFront(spacersMm, stem, bar)
	if err != nil {
		return Build{}, err
	}
	line, err := r.seated.Frameset().HandGripLine(stem, bar)
	if err != nil {
		return Build{}, err
	}
	placedGrip, err := line.HandGrip(spacersMm)
	if err != nil {
		return Build{}, err
	}
	gripMiss := effectiveGrip.Sub(placedGrip)
	gripMissRatio := oval.NormalizedRadius(effectiveGrip, placedGrip)
	if !isFinite(gripMissRatio) || !isFinite(gripMiss.X()) || !isFinite(gripMiss.Y()) {
		return Build{}, fmt.Errorf("build fit metric is not finite")
	}
	status := classifyStatus(r.rearStatus, gripMissRatio)
	return newBuild(r, status, buildObj.Place(bounds.Dynamic), effectiveGrip, gripMiss, gripMissRatio), nil
}

// classifyStatus ranks a build by its rear first: a missed BRP target is the
// build's status, and a reached one leaves the hands to decide it.
func classifyStatus(rearStatus Status, gripMissRatio float64) Status {
	if rearStatus != StatusReached {
		return rearStatus
	}
	if insideOval(gripMissRatio) {
		return StatusReached
	}
	return StatusHandsOutOfRange
}

// CompareBuilds orders candidate builds best first:
//  1. Status tier (reached -> hands_out_of_range -> rear_limit ->
//     height_out_of_range)
//  2. On rear_limit: |BRP angle miss| ascending; on height_out_of_range:
//     |BRP height miss| ascending
//  3. GripMissRatio ascending
//  4. Hardware tie-breaks: fewer spacers, shorter stem, smaller |stem angle|,
//     positive over negative stem angle, offered-fork order, then stem ID.
func CompareBuilds(a, b Build) int {
	a.requireValid()
	b.requireValid()
	sa := a.placement.Settings
	return compareRank(
		a.status, a.size(), a.gripMissRatio,
		sa.SpacersMm, sa.StemLengthMm, sa.StemAngleDeg, a.hasForkOption, a.forkIndex, a.stem.ID,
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
	aRearMiss float64,
	aGripMissRatio float64,
	aSpacersMm, aLengthMm float64,
	aAngleDeg pose.Deg,
	aHasFork bool,
	aForkIndex int,
	aStemID string,
	b *Build,
) int {
	if order := cmp.Compare(aStatus.Rank(), b.status.Rank()); order != 0 {
		return order
	}
	if order := cmp.Compare(aRearMiss, b.size()); order != 0 {
		return order
	}
	if order := cmp.Compare(aGripMissRatio, b.gripMissRatio); order != 0 {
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
		cmp.Compare(aStemID, b.stem.ID),
	)
}

// Ranking is the result of FitFrontBuilds.
type Ranking struct {
	Builds    []Build // best first; at most the requested limit
	Evaluated int     // (spacers, stem) combinations placed and evaluated
}

// FitFrontBuilds evaluates every discrete (spacers, stem) combination on rear
// against the HandGrip target hands gives for rear's placed saddle and oval,
// returning the top limit builds ordered by CompareBuilds. It takes each
// combination's HandGrip from its stem's assembly.HandGripLine and mounts the
// full cockpit only for a build it keeps.
func FitFrontBuilds(
	rear RearSetup,
	hands assembly.HandRelation,
	oval GripOval,
	front FrontOptions,
	limit int,
) (Ranking, error) {
	rear.requireValid()
	oval.requireValid()
	if !front.Handlebar.Valid() {
		panic("fit: invalid Handlebar")
	}
	effectiveGrip, err := rear.GripTarget(hands)
	if err != nil {
		return Ranking{}, err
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
	if err := ValidateStemOptions(front.Stems); err != nil {
		return Ranking{}, err
	}

	frameset := rear.seated.Frameset()
	lines := make([]assembly.HandGripLine, len(front.Stems))
	for i, stem := range front.Stems {
		if lines[i], err = frameset.HandGripLine(stem.Part, front.Handlebar); err != nil {
			return Ranking{}, err
		}
	}

	best := make([]Build, 0, min(limit, maxPreallocatedRows))
	evaluated := 0

	for stackIdx := range ladder.Count() {
		spacers := ladder.At(stackIdx)
		for i, stem := range front.Stems {
			placedGrip, err := lines[i].HandGrip(spacers)
			if err != nil {
				return Ranking{}, err
			}
			gripMissRatio := oval.NormalizedRadius(effectiveGrip, placedGrip)
			if !isFinite(gripMissRatio) {
				return Ranking{}, fmt.Errorf("build fit metric is not finite")
			}
			evaluated++
			status := classifyStatus(rear.rearStatus, gripMissRatio)
			if len(best) == limit && compareRank(status, rear.size(), gripMissRatio, spacers, stem.Part.LengthMm(), stem.Part.AngleDeg(), false, 0, stem.ID, &best[len(best)-1]) >= 0 {
				continue
			}
			gripMiss := effectiveGrip.Sub(placedGrip)
			if !isFinite(gripMiss.X()) || !isFinite(gripMiss.Y()) {
				return Ranking{}, fmt.Errorf("build fit metric is not finite")
			}
			buildObj, err := rear.seated.AttachFront(spacers, stem.Part, front.Handlebar)
			if err != nil {
				return Ranking{}, err
			}
			candidate := newBuild(rear, status, buildObj.Place(bounds.Dynamic), effectiveGrip, gripMiss, gripMissRatio)
			candidate.stem = stem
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
	slack := min(spacerToleranceMm, stepMm*0.25)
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
//
// At is performance sensitive: it runs in fit coverage's innermost loop, so keep
// it small enough for the compiler to inline.
func (l SpacerLadder) At(index int) float64 {
	l.requireValid()
	if index < 0 || index > l.last {
		// The message leaves out the index and the limit because formatting them
		// makes At too big to inline, even through a call to a separate function.
		panic("fit: spacer ladder index out of range")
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
