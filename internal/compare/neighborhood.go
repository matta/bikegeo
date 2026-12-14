// The fit neighborhood around a rider's target fit, and the target scenarios
// that shift that target within its measurement uncertainty.
//
// A rider's measured fit is a pair of points, BRP and HandGrip, but the fit a
// rider can ride comfortably is a small neighborhood around it. Fit coverage
// counts how much of that neighborhood a bike can reach. The neighborhood is
// polar because the body is: the saddle moves along the leg's line from BB
// (distance) and around BB (angle), and the hands move along the torso and
// arms' line from BRP (distance) and around BRP (angle). The hand offsets are
// taken from each moved BRP, not from the target BRP, because the rider's
// hands are placed relative to where they sit.

package compare

import (
	"fmt"
	"math"

	"github.com/matta/bikegeo/internal/assembly"
	"github.com/matta/bikegeo/internal/bounds"
	"github.com/matta/bikegeo/internal/pose"
)

// gridDivisionTol is how far |min|/step or |max|/step may sit from a whole
// number and still count as dividing evenly.
const gridDivisionTol = 1e-9

// Default fit neighborhood ranges. The hand angle range leans 2:1 toward
// higher hands, and stops at +2° so the neighborhood does not credit stack
// height the rider would not use.
const (
	defaultSaddleAngleMinDeg   pose.Deg = -1
	defaultSaddleAngleMaxDeg   pose.Deg = 1
	defaultSaddleDistanceMinMm          = -10.0
	defaultSaddleDistanceMaxMm          = 10.0
	defaultHandDistanceMinMm            = -10.0
	defaultHandDistanceMaxMm            = 10.0
	defaultHandAngleMinDeg     pose.Deg = -1
	defaultHandAngleMaxDeg     pose.Deg = 2
)

// NeighborhoodSpec gives the four offset ranges of a fit neighborhood and the
// grid step along each. Every range must contain 0 (the target itself), and
// each step must divide both ends of its range evenly, so the grid reaches
// both ends exactly and every sample stands for an equal share of the
// neighborhood. A range of exactly [0, 0] is a single sample and its step is
// unused.
//
// Signs, all turning counter-clockwise with +X forward and +Y up:
//   - SaddleAngle turns the BB → BRP direction about BB. Positive moves the
//     saddle rearward (a slacker effective seat angle).
//   - SaddleDistance lengthens the BB → BRP distance. Positive moves the saddle
//     away from BB.
//   - HandDistance lengthens the BRP → HandGrip distance. Positive moves the
//     hands farther from the saddle.
//   - HandAngle turns the BRP → HandGrip direction about BRP. Positive raises
//     the hands.
type NeighborhoodSpec struct {
	SaddleAngleMinDeg, SaddleAngleMaxDeg, SaddleAngleStepDeg       pose.Deg
	SaddleDistanceMinMm, SaddleDistanceMaxMm, SaddleDistanceStepMm float64
	HandDistanceMinMm, HandDistanceMaxMm, HandDistanceStepMm       float64
	HandAngleMinDeg, HandAngleMaxDeg, HandAngleStepDeg             pose.Deg
}

// DefaultNeighborhoodSpec returns the default ranges sampled every angleStepDeg
// along both angles and every distanceStepMm along both distances.
func DefaultNeighborhoodSpec(angleStepDeg pose.Deg, distanceStepMm float64) NeighborhoodSpec {
	return NeighborhoodSpec{
		SaddleAngleMinDeg:    defaultSaddleAngleMinDeg,
		SaddleAngleMaxDeg:    defaultSaddleAngleMaxDeg,
		SaddleAngleStepDeg:   angleStepDeg,
		SaddleDistanceMinMm:  defaultSaddleDistanceMinMm,
		SaddleDistanceMaxMm:  defaultSaddleDistanceMaxMm,
		SaddleDistanceStepMm: distanceStepMm,
		HandDistanceMinMm:    defaultHandDistanceMinMm,
		HandDistanceMaxMm:    defaultHandDistanceMaxMm,
		HandDistanceStepMm:   distanceStepMm,
		HandAngleMinDeg:      defaultHandAngleMinDeg,
		HandAngleMaxDeg:      defaultHandAngleMaxDeg,
		HandAngleStepDeg:     angleStepDeg,
	}
}

// FitNeighborhood is a validated grid of fit offsets built by
// NewFitNeighborhood. Each axis lists its offsets in ascending order and
// includes exactly 0.
type FitNeighborhood struct {
	saddleAngles    []pose.Deg
	saddleDistances []float64
	handDistances   []float64
	handAngles      []pose.Deg
}

// NewFitNeighborhood validates spec and samples its four axes.
func NewFitNeighborhood(spec NeighborhoodSpec) (FitNeighborhood, error) {
	saddleAngles, err := gridAxis("saddle angle", float64(spec.SaddleAngleMinDeg), float64(spec.SaddleAngleMaxDeg), float64(spec.SaddleAngleStepDeg))
	if err != nil {
		return FitNeighborhood{}, err
	}
	saddleDistances, err := gridAxis("saddle distance", spec.SaddleDistanceMinMm, spec.SaddleDistanceMaxMm, spec.SaddleDistanceStepMm)
	if err != nil {
		return FitNeighborhood{}, err
	}
	handDistances, err := gridAxis("hand distance", spec.HandDistanceMinMm, spec.HandDistanceMaxMm, spec.HandDistanceStepMm)
	if err != nil {
		return FitNeighborhood{}, err
	}
	handAngles, err := gridAxis("hand angle", float64(spec.HandAngleMinDeg), float64(spec.HandAngleMaxDeg), float64(spec.HandAngleStepDeg))
	if err != nil {
		return FitNeighborhood{}, err
	}
	if _, ok := countProduct(len(saddleAngles), len(saddleDistances), len(handDistances), len(handAngles)); !ok {
		return FitNeighborhood{}, fmt.Errorf("fit neighborhood samples too many fits to count: %d × %d × %d × %d",
			len(saddleAngles), len(saddleDistances), len(handDistances), len(handAngles))
	}
	return FitNeighborhood{
		saddleAngles:    degrees(saddleAngles),
		saddleDistances: saddleDistances,
		handDistances:   handDistances,
		handAngles:      degrees(handAngles),
	}, nil
}

func degrees(values []float64) []pose.Deg {
	out := make([]pose.Deg, len(values))
	for i, v := range values {
		out[i] = pose.Deg(v)
	}
	return out
}

// gridAxis samples [lo, hi] every step, returning lo and hi exactly and 0
// exactly.
func gridAxis(name string, lo, hi, step float64) ([]float64, error) {
	if !isFinite(lo) || !isFinite(hi) {
		return nil, fmt.Errorf("%s range must be finite, got [%v, %v]", name, lo, hi)
	}
	if lo > 0 || hi < 0 {
		return nil, fmt.Errorf("%s range [%v, %v] must contain 0", name, lo, hi)
	}
	if lo == 0 && hi == 0 {
		if !isFinite(step) || step < 0 {
			return nil, fmt.Errorf("%s step must be finite and not negative, got %v", name, step)
		}
		return []float64{0}, nil
	}
	if !isFinite(step) || step <= 0 {
		return nil, fmt.Errorf("%s step must be positive and finite, got %v", name, step)
	}
	below, ok := wholeSteps(-lo, step)
	if !ok {
		return nil, fmt.Errorf("%s step %v does not divide the range minimum %v evenly", name, step, lo)
	}
	above, ok := wholeSteps(hi, step)
	if !ok {
		return nil, fmt.Errorf("%s step %v does not divide the range maximum %v evenly", name, step, hi)
	}
	values := make([]float64, 0, below+above+1)
	for i := -below; i <= above; i++ {
		switch i {
		case -below:
			values = append(values, lo)
		case above:
			values = append(values, hi)
		default:
			values = append(values, float64(i)*step)
		}
	}
	return values, nil
}

// wholeSteps returns span/step as a whole number, and false when it is not one
// within gridDivisionTol. A nonzero span must be at least one step, or its end
// would replace the 0 sample.
func wholeSteps(span, step float64) (int, bool) {
	count := span / step
	rounded := math.Round(count)
	if math.Abs(count-rounded) > gridDivisionTol || rounded > math.MaxInt32 || (span != 0 && rounded == 0) {
		return 0, false
	}
	return int(rounded), true
}

// countProduct returns the product of counts, and false when it does not fit
// in an int.
func countProduct(counts ...int) (int, bool) {
	product := 1
	for _, c := range counts {
		if c != 0 && product > math.MaxInt/c {
			return 0, false
		}
		product *= c
	}
	return product, true
}

// SaddleAngles returns the saddle angle offsets in ascending order.
func (n FitNeighborhood) SaddleAngles() []pose.Deg { return append([]pose.Deg(nil), n.saddleAngles...) }

// SaddleDistances returns the saddle distance offsets in ascending order.
func (n FitNeighborhood) SaddleDistances() []float64 {
	return append([]float64(nil), n.saddleDistances...)
}

// HandDistances returns the hand distance offsets in ascending order.
func (n FitNeighborhood) HandDistances() []float64 {
	return append([]float64(nil), n.handDistances...)
}

// HandAngles returns the hand angle offsets in ascending order.
func (n FitNeighborhood) HandAngles() []pose.Deg { return append([]pose.Deg(nil), n.handAngles...) }

// Valid reports whether n was built by NewFitNeighborhood.
func (n FitNeighborhood) Valid() bool {
	return len(n.saddleAngles) > 0 && len(n.saddleDistances) > 0 && len(n.handDistances) > 0 && len(n.handAngles) > 0
}

func (n FitNeighborhood) requireValid() {
	if !n.Valid() {
		panic("compare: uninitialized FitNeighborhood")
	}
}

// SaddleCount returns how many saddle positions the neighborhood samples.
func (n FitNeighborhood) SaddleCount() int {
	n.requireValid()
	return len(n.saddleAngles) * len(n.saddleDistances)
}

// HandCount returns how many hand offsets the neighborhood samples for each
// saddle position.
func (n FitNeighborhood) HandCount() int {
	n.requireValid()
	return len(n.handDistances) * len(n.handAngles)
}

// FitCount returns how many fits the neighborhood samples.
func (n FitNeighborhood) FitCount() int {
	return n.SaddleCount() * n.HandCount()
}

// polarCenter is a scenario's target fit as polar coordinates: the BB → BRP
// and BRP → HandGrip directions and distances, in DynamicWorld, together with
// the exact nominal target landmarks so zero offsets avoid trig round-trip drift.
type polarCenter struct {
	bb                pose.Point
	nominalBrp        pose.Point
	nominalHandOffset pose.Vector
	saddleHeading     pose.Heading
	saddleDistanceMm  float64
	handHeading       pose.Heading
	handDistanceMm    float64
}

// newPolarCenter returns target's polar coordinates, and an error when target
// lacks a landmark, is not finite, is not in DynamicWorld, or when n's smallest
// distance offset would collapse either distance to zero or less.
func newPolarCenter(target assembly.FitTarget, n FitNeighborhood) (polarCenter, error) {
	n.requireValid()
	brp, grip, err := validateDynamicTarget(target)
	if err != nil {
		return polarCenter{}, err
	}
	bb := bounds.WorldOriginPose(bounds.DynamicWorld, 0).Origin()
	saddleDistance := bb.DistanceTo(brp)
	handDistance := brp.DistanceTo(grip)
	if !isFinite(saddleDistance) {
		return polarCenter{}, bounds.NewInputError(bounds.InputFitTargetBRP, "BB to BRP distance must be finite, got %v mm", saddleDistance)
	}
	if !isFinite(handDistance) {
		return polarCenter{}, bounds.NewInputError(bounds.InputFitTargetGrip, "BRP to HandGrip distance must be finite, got %v mm", handDistance)
	}
	if saddleDistance+n.saddleDistances[0] <= 0 {
		return polarCenter{}, bounds.NewInputError(bounds.InputFitTargetBRP, "BB to BRP distance %v mm collapses at the %v mm saddle distance offset", saddleDistance, n.saddleDistances[0])
	}
	if handDistance+n.handDistances[0] <= 0 {
		return polarCenter{}, bounds.NewInputError(bounds.InputFitTargetGrip, "BRP to HandGrip distance %v mm collapses at the %v mm hand distance offset", handDistance, n.handDistances[0])
	}
	return polarCenter{
		bb:                bb,
		nominalBrp:        brp,
		nominalHandOffset: grip.Sub(brp),
		saddleHeading:     bb.AngleTo(brp),
		saddleDistanceMm:  saddleDistance,
		handHeading:       brp.AngleTo(grip),
		handDistanceMm:    handDistance,
	}, nil
}

// brp returns the BRP moved by a saddle angle and distance offset.
func (c polarCenter) brp(angleOffset pose.Deg, distanceOffsetMm float64) pose.Point {
	if angleOffset == 0 && distanceOffsetMm == 0 {
		return c.nominalBrp
	}
	return c.bb.Add(pose.Along(c.saddleHeading.Turn(angleOffset), c.saddleDistanceMm+distanceOffsetMm))
}

func (c polarCenter) intersectBRPRegion(corners [4]pose.Point) (assembly.BRPCircleReach, error) {
	return assembly.IntersectBRPCircle(c.bb, c.saddleDistanceMm, c.saddleHeading, corners)
}

// handOffset returns the BRP → HandGrip displacement moved by a hand distance
// and angle offset.
func (c polarCenter) handOffset(distanceOffsetMm float64, angleOffset pose.Deg) pose.Vector {
	if distanceOffsetMm == 0 && angleOffset == 0 {
		return c.nominalHandOffset
	}
	return pose.Along(c.handHeading.Turn(angleOffset), c.handDistanceMm+distanceOffsetMm)
}

// validateDynamicTarget returns target's BRP and HandGrip points, and an error
// when either is missing, not in DynamicWorld, or not finite.
func validateDynamicTarget(target assembly.FitTarget) (brp, grip pose.Point, err error) {
	brp, hasBRP := target.BRP()
	if !hasBRP {
		return pose.Point{}, pose.Point{}, fmt.Errorf("fit target needs a BRP")
	}
	grip, hasGrip := target.HandGrip()
	if !hasGrip {
		return pose.Point{}, pose.Point{}, fmt.Errorf("fit target needs a HandGrip")
	}
	for _, landmark := range []struct {
		name  string
		point pose.Point
	}{{"BRP", brp}, {"HandGrip", grip}} {
		if landmark.point.CoordinateSystem() != bounds.DynamicWorld {
			return pose.Point{}, pose.Point{}, fmt.Errorf("%s fit target must be in %s, got %s", landmark.name, bounds.DynamicWorld, landmark.point.CoordinateSystem())
		}
		if !isFinite(landmark.point.X()) || !isFinite(landmark.point.Y()) {
			return pose.Point{}, pose.Point{}, fmt.Errorf("%s fit target must be finite, got (%v, %v) mm", landmark.name, landmark.point.X(), landmark.point.Y())
		}
	}
	return brp, grip, nil
}

func isFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// TargetUncertainty is the 1σ uncertainty, in millimeters, of each coordinate
// of a fit target: X forward and Y up in DynamicWorld.
type TargetUncertainty struct {
	BrpXMm, BrpYMm   float64
	GripXMm, GripYMm float64
}

// TargetBoxScenarios returns 49 fit targets, each with coupled hands, that
// shift nominal within the box sigma describes, in a fixed order:
//   - index 0 is nominal;
//   - then, at 1σ and then at 2σ: the 8 shifts of a single coordinate (BRP X,
//     BRP Y, HandGrip X, HandGrip Y, each + then −), followed by the 16 corners
//     of the four-coordinate box.
//
// Corners count in binary over (BRP X, BRP Y, HandGrip X, HandGrip Y), with
// BRP X the most significant digit and a 0 digit meaning +.
func TargetBoxScenarios(nominal assembly.FitTarget, sigma TargetUncertainty) ([]assembly.FitTarget, error) {
	nominalBRP, nominalGrip, err := validateDynamicTarget(nominal)
	if err != nil {
		return nil, err
	}
	sigmas := [4]float64{sigma.BrpXMm, sigma.BrpYMm, sigma.GripXMm, sigma.GripYMm}
	for _, s := range sigmas {
		if !isFinite(s) || s < 0 {
			return nil, fmt.Errorf("target uncertainty must be finite and not negative, got %+v", sigma)
		}
	}
	forward := bounds.WorldHeading(bounds.DynamicWorld, 0)
	up := bounds.WorldHeading(bounds.DynamicWorld, 90)
	shifted := func(shift [4]float64) assembly.FitTarget {
		brp := nominalBRP.Add(pose.Along(forward, shift[0])).Add(pose.Along(up, shift[1]))
		grip := nominalGrip.Add(pose.Along(forward, shift[2])).Add(pose.Along(up, shift[3]))
		target, err := assembly.NewFitTarget(&brp, &grip, assembly.HandsCoupled)
		if err != nil {
			panic(fmt.Sprintf("compare: shifted target rejected: %v", err))
		}
		return target
	}

	scenarios := []assembly.FitTarget{shifted([4]float64{})}
	for _, multiple := range []float64{1, 2} {
		for coordinate := range sigmas {
			for _, sign := range []float64{1, -1} {
				var shift [4]float64
				shift[coordinate] = sign * multiple * sigmas[coordinate]
				scenarios = append(scenarios, shifted(shift))
			}
		}
		for corner := range 16 {
			var shift [4]float64
			for coordinate := range sigmas {
				sign := 1.0
				if corner&(8>>coordinate) != 0 {
					sign = -1
				}
				shift[coordinate] = sign * multiple * sigmas[coordinate]
			}
			scenarios = append(scenarios, shifted(shift))
		}
	}
	return scenarios, nil
}
