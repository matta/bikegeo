// Exact fit coverage of one frameset: which fits in a neighborhood the
// frameset's saddle and cockpit hardware can place.
//
// A fit (BRP, HandGrip) passes on a frameset when two things hold. The saddle
// reaches BRP exactly: BRP lies on the rear cockpit's bounded seatpost
// insertion and rail offset parallelogram, as RearCockpitDoF.FitToBRP finds
// it with no limited input. And some offered stem on some spacer stack places
// the hand grip inside the HandGrip fit oval centered on HandGrip. Because the
// saddle reaches BRP exactly, the coupled HandGrip target is HandGrip itself.
// Extra passing stem and spacer combinations earn no extra credit.
//
// The hand grip of one stem moves along a straight line as spacers are added,
// so FramesetReach places each stem once at zero spacers and finds the best
// spacer stack for a candidate HandGrip in closed form instead of placing
// every combination. Its parity tests check this against SeatedFrameset.AttachFront.

package compare

import (
	"fmt"
	"math"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
	"github.com/matta/bikegeo/internal/scoring"
)

// fitBoundTolMm is how far past a hardware bound or the fit oval's edge a fit
// may sit and still pass, matching assembly's and scoring's fit tolerance so
// coverage agrees with fitting at the boundary.
const fitBoundTolMm = 1e-9

// StemSpec is one stem offered to fit coverage. Coverage asks only whether a
// stem can place the hands, so it carries no preference score.
type StemSpec struct {
	LengthMm float64
	AngleDeg pose.Deg
}

// CockpitSetup is the hardware fit coverage installs on every frameset: the
// saddle on its seatpost, and the offered stems, spacer steps, and handlebar.
type CockpitSetup struct {
	Seatpost          parts.Seatpost
	Saddle            parts.Saddle
	DynamicRailPitch  pose.Deg
	StemClampHeightMm float64
	Stems             []StemSpec
	SpacerStepMm      float64
	Handlebar         parts.Handlebar
}

func (s CockpitSetup) validate() error {
	if s.Seatpost == nil {
		return fmt.Errorf("fit coverage needs a seatpost")
	}
	if !s.Saddle.Valid() {
		return fmt.Errorf("fit coverage needs a saddle")
	}
	if !s.Handlebar.Valid() {
		return fmt.Errorf("fit coverage needs a handlebar")
	}
	if !isFinite(s.StemClampHeightMm) || s.StemClampHeightMm <= 0 {
		return fmt.Errorf("stem clamp height must be positive and finite, got %v mm", s.StemClampHeightMm)
	}
	if !isFinite(s.SpacerStepMm) || s.SpacerStepMm <= 0 {
		return fmt.Errorf("spacer step must be positive and finite, got %v mm", s.SpacerStepMm)
	}
	if len(s.Stems) == 0 {
		return fmt.Errorf("fit coverage needs at least one stem")
	}
	seen := make(map[StemSpec]bool, len(s.Stems))
	for i, stem := range s.Stems {
		if !isFinite(stem.LengthMm) || stem.LengthMm <= 0 || !isFinite(float64(stem.AngleDeg)) {
			return fmt.Errorf("stem %d must have a positive finite length and a finite angle, got %v mm at %v°", i, stem.LengthMm, stem.AngleDeg)
		}
		if seen[stem] {
			return fmt.Errorf("stem %d duplicates %v mm at %v°", i, stem.LengthMm, stem.AngleDeg)
		}
		seen[stem] = true
	}
	return nil
}

// normalPoint is a position in the fit oval's normalized coordinates: its
// components along the oval's minor and major axes, each divided by that
// semi-axis, so a fit oval is a unit circle.
type normalPoint struct{ minor, major float64 }

// ovalFrame maps DynamicWorld displacements into normalized oval coordinates.
type ovalFrame struct {
	minorPerMm, majorPerMm pose.Vector // unit axis directions divided by their semi-axes
}

func newOvalFrame(oval scoring.FitOval) ovalFrame {
	major := bounds.WorldHeading(bounds.DynamicWorld, oval.MajorAxisHeadingDeg)
	return ovalFrame{
		minorPerMm: pose.Along(major.Turn(-90), 1/oval.SemiMinorMm),
		majorPerMm: pose.Along(major, 1/oval.SemiMajorMm),
	}
}

func (f ovalFrame) normalize(v pose.Vector) normalPoint {
	return normalPoint{minor: v.Dot(f.minorPerMm), major: v.Dot(f.majorPerMm)}
}

// FramesetReach is one frameset with its cockpit hardware, prepared to decide
// quickly and exactly which fits it can place. Build it with NewFramesetReach.
type FramesetReach struct {
	bb pose.Point

	// Rear: the BRP parallelogram, as an origin, two unit travel directions,
	// and each direction's travel interval.
	sheetOrigin              pose.Point
	headingA, headingB       pose.Heading
	travelA, travelB         [2]float64
	sheetCorners             [4]pose.Point
	oval                     ovalFrame
	stemBases                []normalPoint // each stem's hand grip at zero spacers, from BB
	stemBaseGrips            []pose.Point
	spacerHeading            pose.Heading
	spacerPerMm              normalPoint // normalized hand grip travel per mm of spacers
	spacerPerMmSquared       float64
	spacers                  spacerLadder
	envelopeMin, envelopeMax normalPoint // every passing HandGrip lies inside this box
}

// NewFramesetReach installs setup on fs and prepares its reach. Each stem is
// placed once at zero spacers; spacer stacks run from 0 by SpacerStepMm up to
// the steerer's spacer limit.
func NewFramesetReach(fs *assembly.Frameset, setup CockpitSetup) (FramesetReach, error) {
	if err := setup.validate(); err != nil {
		return FramesetReach{}, err
	}
	rear, err := assembly.OpenRearCockpit(fs, setup.Seatpost, setup.Saddle, setup.DynamicRailPitch)
	if err != nil {
		return FramesetReach{}, err
	}
	sheet := rear.Planar2DoF()
	// The front cockpit does not depend on where the saddle sits, so any legal
	// saddle setting serves to mount the stems.
	seated, err := rear.Clamp(sheet.AxisA.Probe, sheet.AxisB.Probe)
	if err != nil {
		return FramesetReach{}, err
	}
	steerer := fs.Steerer()
	bases := make([]pose.Point, len(setup.Stems))
	var spacerHeading pose.Heading
	for i, spec := range setup.Stems {
		stem, err := parts.NewStem(setup.StemClampHeightMm, spec.LengthMm, spec.AngleDeg)
		if err != nil {
			return FramesetReach{}, fmt.Errorf("stem %d: %w", i, err)
		}
		build, err := seated.AttachFront(0, stem, setup.Handlebar)
		if err != nil {
			return FramesetReach{}, fmt.Errorf("stem %d: %w", i, err)
		}
		bases[i] = build.DynamicHandlebar().HandGrip.Origin()
		if i == 0 {
			spacerHeading = assembly.ProjectSlideJoint(steerer.SpacersJoint(), 0, build.DynamicStem().SteererInWorld).Heading
		}
	}
	spacers, err := newSpacerLadder(steerer.AllowedSpacers().Max(), setup.SpacerStepMm)
	if err != nil {
		return FramesetReach{}, err
	}
	return newFramesetReach(sheet, bases, spacerHeading, spacers)
}

// maxSpacerStacks bounds how many spacer stacks a ladder may count, so stack
// indices stay well inside an int.
const maxSpacerStacks = math.MaxInt32

// spacerLadder is the spacer stacks build fitting offers on one steerer: 0,
// one step, two steps, and so on while within fitBoundTolMm of the steerer's
// limit, each trimmed to the limit. It keeps only the step, the limit, and the
// last index, so a fine step costs no memory per stack.
type spacerLadder struct {
	stepMm, maxMm float64
	last          int
}

// newSpacerLadder returns the ladder from 0 by stepMm up to maxMm, and an error
// when the step is so fine the stacks cannot be counted.
func newSpacerLadder(maxMm, stepMm float64) (spacerLadder, error) {
	if !isFinite(maxMm) || maxMm < 0 {
		return spacerLadder{}, fmt.Errorf("spacer limit must be finite and not negative, got %v mm", maxMm)
	}
	if !isFinite(stepMm) || stepMm <= 0 {
		return spacerLadder{}, fmt.Errorf("spacer step must be positive and finite, got %v mm", stepMm)
	}
	if maxMm == 0 {
		return spacerLadder{stepMm: stepMm, maxMm: 0, last: 0}, nil
	}
	count := math.Floor((maxMm + fitBoundTolMm) / stepMm)
	if !(count <= maxSpacerStacks) {
		return spacerLadder{}, fmt.Errorf("spacer step %v mm is too fine: more than %d stacks up to %v mm", stepMm, maxSpacerStacks, maxMm)
	}
	last := int(count)
	// Division rounds; settle the last index on the same comparison build
	// fitting makes for each stack.
	for last > 0 && float64(last)*stepMm > maxMm+fitBoundTolMm {
		last--
	}
	for last < maxSpacerStacks && float64(last+1)*stepMm <= maxMm+fitBoundTolMm {
		last++
	}
	return spacerLadder{stepMm: stepMm, maxMm: maxMm, last: last}, nil
}

// stack returns the k-th stack in millimeters, for 0 <= k <= l.last.
func (l spacerLadder) stack(k int) float64 {
	return min(float64(k)*l.stepMm, l.maxMm)
}

// around returns the indices of the stacks on either side of valueMm, both
// clamped to the ladder; a NaN value counts as 0.
func (l spacerLadder) around(valueMm float64) (below, above int) {
	index := math.Floor(valueMm / l.stepMm)
	if !(index >= 0) {
		index = 0
	}
	below = int(min(index, float64(l.last)))
	return below, min(below+1, l.last)
}

// newFramesetReach prepares a reach from its geometry: the BRP parallelogram
// sheet, each stem's hand grip at zero spacers, the direction spacers move the
// grip, and the spacer stacks.
func newFramesetReach(sheet assembly.Planar2DoF, bases []pose.Point, spacerHeading pose.Heading, spacers spacerLadder) (FramesetReach, error) {
	bb := bounds.WorldOriginPose(bounds.DynamicWorld, 0).Origin()
	headingA, headingB := sheet.AxisA.Heading, sheet.AxisB.Heading
	if _, _, ok := pose.DecomposeAlong(bb.Sub(bb), headingA, headingB); !ok {
		return FramesetReach{}, fmt.Errorf("saddle rail pitch is parallel to the seat axis; cannot fit the saddle")
	}
	travel := func(axis assembly.LinearDoF) ([2]float64, error) {
		lo, hi := axis.Range.Min()-axis.Probe, axis.Range.Max()-axis.Probe
		if !isFinite(lo) || !isFinite(hi) {
			return [2]float64{}, fmt.Errorf("%s range must be finite, got [%v, %v] mm", axis.Field, axis.Range.Min(), axis.Range.Max())
		}
		return [2]float64{lo, hi}, nil
	}
	travelA, err := travel(sheet.AxisA)
	if err != nil {
		return FramesetReach{}, err
	}
	travelB, err := travel(sheet.AxisB)
	if err != nil {
		return FramesetReach{}, err
	}
	corner := func(a, b float64) pose.Point {
		return sheet.Origin.Add(pose.Along(headingA, a)).Add(pose.Along(headingB, b))
	}

	oval := newOvalFrame(scoring.DefaultGripOval())
	r := FramesetReach{
		bb:            bb,
		sheetOrigin:   sheet.Origin,
		headingA:      headingA,
		headingB:      headingB,
		travelA:       travelA,
		travelB:       travelB,
		sheetCorners:  [4]pose.Point{corner(travelA[0], travelB[0]), corner(travelA[1], travelB[0]), corner(travelA[1], travelB[1]), corner(travelA[0], travelB[1])},
		oval:          oval,
		stemBaseGrips: append([]pose.Point(nil), bases...),
		spacerHeading: spacerHeading,
		spacerPerMm:   oval.normalize(pose.Along(spacerHeading, 1)),
		spacers:       spacers,
	}
	r.spacerPerMmSquared = r.spacerPerMm.minor*r.spacerPerMm.minor + r.spacerPerMm.major*r.spacerPerMm.major
	top := spacers.stack(spacers.last)
	limit := assembly.FitGateGripNormalizedRadius + fitBoundTolMm
	r.envelopeMin = normalPoint{math.Inf(1), math.Inf(1)}
	r.envelopeMax = normalPoint{math.Inf(-1), math.Inf(-1)}
	for _, base := range bases {
		low := oval.normalize(base.Sub(bb))
		high := normalPoint{low.minor + top*r.spacerPerMm.minor, low.major + top*r.spacerPerMm.major}
		r.stemBases = append(r.stemBases, low)
		r.envelopeMin = normalPoint{min(r.envelopeMin.minor, low.minor-limit, high.minor-limit), min(r.envelopeMin.major, low.major-limit, high.major-limit)}
		r.envelopeMax = normalPoint{max(r.envelopeMax.minor, low.minor+limit, high.minor+limit), max(r.envelopeMax.major, low.major+limit, high.major+limit)}
	}
	return r, nil
}

func (r FramesetReach) requireValid() {
	if len(r.stemBases) == 0 || r.spacers.stepMm == 0 {
		panic("compare: uninitialized FramesetReach")
	}
}

func (r FramesetReach) brpRegion() [4]pose.Point { return r.sheetCorners }

// SaddleReachable reports whether the saddle can place BRP at brp exactly,
// within fitBoundTolMm of the seatpost insertion and rail offset bounds.
func (r FramesetReach) SaddleReachable(brp pose.Point) bool {
	r.requireValid()
	a, b, ok := pose.DecomposeAlong(brp.Sub(r.sheetOrigin), r.headingA, r.headingB)
	return ok &&
		a >= r.travelA[0]-fitBoundTolMm && a <= r.travelA[1]+fitBoundTolMm &&
		b >= r.travelB[0]-fitBoundTolMm && b <= r.travelB[1]+fitBoundTolMm
}

// HandReachable reports whether some stem on some spacer stack places the hand
// grip inside the fit oval centered on handGrip.
func (r FramesetReach) HandReachable(handGrip pose.Point) bool {
	r.requireValid()
	return r.handReachable(r.oval.normalize(handGrip.Sub(r.bb)))
}

// Passes reports whether the fit (brp, handGrip) passes: the saddle reaches
// brp exactly and some stem and spacer stack places the hands.
func (r FramesetReach) Passes(brp, handGrip pose.Point) bool {
	return r.SaddleReachable(brp) && r.HandReachable(handGrip)
}

// handReachable is HandReachable for a target in normalized oval coordinates.
func (r FramesetReach) handReachable(target normalPoint) bool {
	return r.reachingStem(target, 0) >= 0
}

// reachingStem returns the index of a stem that places the hand grip inside
// the fit oval centered on target, or -1 when none does. It tries the stems in
// order starting from first and wrapping around, because neighboring targets
// are usually reached by the same stem; the starting stem never changes
// whether one is found.
//
// Along each stem's line of spacer stacks the normalized distance to the
// target is a convex quadratic in the stack, so the nearest stack is one of
// the two around the continuous minimum.
func (r FramesetReach) reachingStem(target normalPoint, first int) int {
	// Written as "not inside" so a NaN target fails.
	if !(target.minor >= r.envelopeMin.minor && target.minor <= r.envelopeMax.minor &&
		target.major >= r.envelopeMin.major && target.major <= r.envelopeMax.major) {
		return -1
	}
	limit := assembly.FitGateGripNormalizedRadius + fitBoundTolMm
	limitSquared := limit * limit
	count := len(r.stemBases)
	for tried := range count {
		i := first + tried
		if i >= count {
			i -= count
		}
		base := r.stemBases[i]
		dMinor, dMajor := base.minor-target.minor, base.major-target.major
		best := -(dMinor*r.spacerPerMm.minor + dMajor*r.spacerPerMm.major) / r.spacerPerMmSquared
		below, above := r.spacers.around(best)
		for _, k := range [2]int{below, above} {
			stack := r.spacers.stack(k)
			minor := dMinor + stack*r.spacerPerMm.minor
			major := dMajor + stack*r.spacerPerMm.major
			if minor*minor+major*major <= limitSquared {
				return i
			}
		}
	}
	return -1
}
