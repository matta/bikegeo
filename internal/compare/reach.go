// Exact fit coverage of one frameset: which fits in a neighborhood the
// frameset's saddle and cockpit hardware can place.
//
// A fit (BRP, HandGrip) passes on a frameset when two things hold. The saddle
// reaches BRP exactly: BRP lies on the rear cockpit's bounded seatpost
// insertion and rail offset parallelogram, as RearCockpitDoF.FitToBRP finds
// it with outcome RearExact. And some offered stem on some spacer stack places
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
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

// fitBoundToleranceMm is how far past a millimeter saddle travel bound a BRP target
// may sit and still pass, matching assembly's boundary tolerance so coverage
// agrees with fitting at the boundary.
const fitBoundToleranceMm = 1e-9

// CockpitSetup is the hardware fit coverage installs on every frameset: the
// saddle on its seatpost, the offered stems, spacer steps, and handlebar, and
// the oval a placed HandGrip must land in.
type CockpitSetup struct {
	Seatpost parts.Seatpost
	Saddle   parts.Saddle
	// SaddleTopPitchDeg is the saddle top's heading in DynamicWorld, positive
	// nose-up from horizontal.
	SaddleTopPitchDeg pose.Deg

	Stems        []fit.StemOption
	SpacerStepMm float64
	Handlebar    parts.Handlebar
	GripOval     fit.GripOval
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
	if !s.GripOval.Valid() {
		return fmt.Errorf("fit coverage needs a grip oval")
	}
	if _, err := fit.NewSpacerLadder(0, s.SpacerStepMm); err != nil {
		return err
	}
	return fit.ValidateStemOptions(s.Stems)
}

// normalPoint is a position in the fit oval's normalized coordinates: its
// components along the oval's minor and major axes, each divided by that
// semi-axis, so a fit oval is a unit circle.
type normalPoint struct{ minor, major float64 }

// stemLine is the line one stem's hand grip follows as spacers are added.
type stemLine struct {
	base normalPoint // the hand grip at zero spacers, from BB
	// acrossTravel is base's signed distance from BB perpendicular to the
	// spacers' direction. Spacers move every stem's grip in the same direction,
	// so the lines are parallel and adding spacers never changes it.
	acrossTravel float64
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
	oval                     fit.GripOval
	stemBaseGrips            []pose.Point // each stem's hand grip at zero spacers
	stemLines                []stemLine   // ordered by acrossTravel
	spacerHeading            pose.Heading
	spacerPerMm              normalPoint // normalized hand grip travel per mm of spacers
	spacerPerMmSquared       float64
	acrossTravelPerUnit      normalPoint // unit vector perpendicular to spacerPerMm
	spacers                  fit.SpacerLadder
	envelopeMin, envelopeMax normalPoint // every passing HandGrip lies inside this box
}

// NewFramesetReach installs setup on fs and prepares its reach. Each stem is
// placed once at zero spacers; spacer stacks run from 0 by SpacerStepMm up to
// the steerer's spacer limit.
func NewFramesetReach(fs *assembly.Frameset, setup CockpitSetup) (FramesetReach, error) {
	if err := setup.validate(); err != nil {
		return FramesetReach{}, err
	}
	rear, err := assembly.OpenRearCockpit(fs, setup.Seatpost, setup.Saddle, setup.SaddleTopPitchDeg)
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
		build, err := seated.AttachFront(0, spec.Part, setup.Handlebar)
		if err != nil {
			return FramesetReach{}, fmt.Errorf("stem %d: %w", i, err)
		}
		bases[i] = build.DynamicHandlebar().HandGrip.Origin()
		if i == 0 {
			spacerHeading = assembly.ProjectSlideJoint(steerer.SpacersJoint(), 0, build.DynamicStem().SteererInWorld).Heading
		}
	}
	spacers, err := fit.NewSpacerLadder(steerer.AllowedSpacers().Max(), setup.SpacerStepMm)
	if err != nil {
		return FramesetReach{}, err
	}
	return newFramesetReach(sheet, bases, spacerHeading, spacers, setup.GripOval)
}

// newFramesetReach prepares a reach from its geometry: the BRP parallelogram
// sheet, each stem's hand grip at zero spacers, the direction spacers move the
// grip, the spacer stacks, and the fit oval.
func newFramesetReach(sheet assembly.Planar2DoF, bases []pose.Point, spacerHeading pose.Heading, spacers fit.SpacerLadder, oval fit.GripOval) (FramesetReach, error) {
	bb := bounds.WorldOriginPose(bounds.DynamicWorld, 0).Origin()
	headingA, headingB := sheet.AxisA.Heading, sheet.AxisB.Heading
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
	r := FramesetReach{
		bb:            bb,
		sheetOrigin:   sheet.Origin,
		headingA:      headingA,
		headingB:      headingB,
		travelA:       travelA,
		travelB:       travelB,
		sheetCorners:  sheet.Corners(),
		oval:          oval,
		stemBaseGrips: append([]pose.Point(nil), bases...),
		spacerHeading: spacerHeading,
		spacers:       spacers,
	}
	r.spacerPerMm = r.normalize(pose.Along(spacerHeading, 1))
	r.spacerPerMmSquared = r.spacerPerMm.minor*r.spacerPerMm.minor + r.spacerPerMm.major*r.spacerPerMm.major
	spacerLength := math.Sqrt(r.spacerPerMmSquared)
	r.acrossTravelPerUnit = normalPoint{minor: -r.spacerPerMm.major / spacerLength, major: r.spacerPerMm.minor / spacerLength}
	top := spacers.At(spacers.Count() - 1)
	limit := fit.MaxNormalizedRadius + fit.OvalRadiusTolerance
	r.envelopeMin = normalPoint{math.Inf(1), math.Inf(1)}
	r.envelopeMax = normalPoint{math.Inf(-1), math.Inf(-1)}
	for _, base := range bases {
		low := r.normalize(base.Sub(bb))
		high := normalPoint{low.minor + top*r.spacerPerMm.minor, low.major + top*r.spacerPerMm.major}
		r.stemLines = append(r.stemLines, stemLine{base: low, acrossTravel: r.acrossTravel(low)})
		r.envelopeMin = normalPoint{min(r.envelopeMin.minor, low.minor-limit, high.minor-limit), min(r.envelopeMin.major, low.major-limit, high.major-limit)}
		r.envelopeMax = normalPoint{max(r.envelopeMax.minor, low.minor+limit, high.minor+limit), max(r.envelopeMax.major, low.major+limit, high.major+limit)}
	}
	slices.SortFunc(r.stemLines, func(a, b stemLine) int { return cmp.Compare(a.acrossTravel, b.acrossTravel) })
	return r, nil
}

// acrossTravel returns p's signed distance from BB perpendicular to the
// direction spacers move the hand grip.
func (r FramesetReach) acrossTravel(p normalPoint) float64 {
	return p.minor*r.acrossTravelPerUnit.minor + p.major*r.acrossTravelPerUnit.major
}

func (r FramesetReach) normalize(displacement pose.Vector) normalPoint {
	minor, major := r.oval.Normalize(displacement)
	return normalPoint{minor: minor, major: major}
}

func (r FramesetReach) requireValid() {
	if len(r.stemLines) == 0 {
		panic("compare: uninitialized FramesetReach")
	}
}

func (r FramesetReach) brpRegion() [4]pose.Point { return r.sheetCorners }

// SaddleReachable reports whether the saddle can place BRP at brp exactly,
// within fitBoundToleranceMm of the seatpost insertion and rail offset bounds.
func (r FramesetReach) SaddleReachable(brp pose.Point) bool {
	r.requireValid()
	a, b, ok := pose.DecomposeAlong(brp.Sub(r.sheetOrigin), r.headingA, r.headingB)
	return ok &&
		a >= r.travelA[0]-fitBoundToleranceMm && a <= r.travelA[1]+fitBoundToleranceMm &&
		b >= r.travelB[0]-fitBoundToleranceMm && b <= r.travelB[1]+fitBoundToleranceMm
}

// HandReachable reports whether some stem on some spacer stack places the hand
// grip inside the fit oval centered on handGrip.
func (r FramesetReach) HandReachable(handGrip pose.Point) bool {
	r.requireValid()
	return r.handReachable(r.normalize(handGrip.Sub(r.bb)))
}

// Passes reports whether the fit (brp, handGrip) passes: the saddle reaches
// brp exactly and some stem and spacer stack places the hands.
func (r FramesetReach) Passes(brp, handGrip pose.Point) bool {
	return r.SaddleReachable(brp) && r.HandReachable(handGrip)
}

// handReachable is HandReachable for a target in normalized oval coordinates.
func (r FramesetReach) handReachable(target normalPoint) bool {
	return r.reachingLine(target, 0) >= 0
}

// lineSearchSlack widens the range of stem lines reachingLine tries, so rounding
// in acrossTravel never skips a line that lineReaches would accept.
const lineSearchSlack = 1e-6

// reachingLine returns the index in stemLines of a stem that places the hand
// grip inside the fit oval centered on target, or -1 when none does. It tries
// the line at index first before the others, because neighboring targets are
// usually reached by the same stem; first never changes whether one is found.
//
// The oval is a unit circle in these coordinates, so a stem whose line passes
// farther than its radius from target can't reach it on any spacer stack. Only
// the lines within that distance are tried.
//
// It and lineReaches take a pointer, unlike the other methods, because they run
// for every fit coverage samples and copying the struct doubled coverage's time.
func (r *FramesetReach) reachingLine(target normalPoint, first int) int {
	// Written as "not inside" so a NaN target fails.
	if !(target.minor >= r.envelopeMin.minor && target.minor <= r.envelopeMax.minor &&
		target.major >= r.envelopeMin.major && target.major <= r.envelopeMax.major) {
		return -1
	}
	if r.lineReaches(first, target) {
		return first
	}
	const reach = fit.MaxNormalizedRadius + fit.OvalRadiusTolerance + lineSearchSlack
	across := r.acrossTravel(target)
	low, _ := slices.BinarySearchFunc(r.stemLines, across-reach, func(line stemLine, lowest float64) int {
		return cmp.Compare(line.acrossTravel, lowest)
	})
	for i := low; i < len(r.stemLines) && r.stemLines[i].acrossTravel <= across+reach; i++ {
		if r.lineReaches(i, target) {
			return i
		}
	}
	return -1
}

// lineReaches reports whether the stem at index in stemLines places the hand
// grip inside the fit oval centered on target on some spacer stack.
//
// Along the line the normalized distance to target is a convex quadratic in the
// stack, so the nearest stack is one of the two around the continuous minimum.
func (r *FramesetReach) lineReaches(index int, target normalPoint) bool {
	const limit = fit.MaxNormalizedRadius + fit.OvalRadiusTolerance
	base := r.stemLines[index].base
	dMinor, dMajor := base.minor-target.minor, base.major-target.major
	best := -(dMinor*r.spacerPerMm.minor + dMajor*r.spacerPerMm.major) / r.spacerPerMmSquared
	below, above := r.spacers.Around(best)
	for _, k := range [2]int{below, above} {
		stack := r.spacers.At(k)
		minor := dMinor + stack*r.spacerPerMm.minor
		major := dMajor + stack*r.spacerPerMm.major
		if minor*minor+major*major <= limit*limit {
			return true
		}
	}
	return false
}
