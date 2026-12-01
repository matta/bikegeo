// Package survey provides a 3D weighted nonlinear least-squares network solver
// and metrology diagnostic pipeline for reconciling physical workshop bicycle
// measurements into planar bike coordinates with propagated uncertainties.
package survey

import (
	"fmt"
	"math"
	"strings"

	"github.com/matta/bikegeo/internal/pose"
)

// DefaultConstraintSigmaMm is the default tight residual scale (in mm) used
// when a declarative structural constraint omits an explicit sigma.
const DefaultConstraintSigmaMm = 0.05

// Axis identifies one Cartesian axis of the survey's 3D space.
type Axis uint8

const (
	AxisX Axis = iota + 1
	AxisY
	AxisZ
)

func pointCoord(p Point3, axis Axis) float64 {
	switch axis {
	case AxisX:
		return p.X()
	case AxisY:
		return p.Y()
	case AxisZ:
		return p.Z()
	default:
		panic(fmt.Sprintf("survey: invalid Axis %d", axis))
	}
}

// PointOpts configures axis fixing and physical touchability for a 3D point.
type PointOpts struct {
	FixX      bool
	FixY      bool
	FixZ      bool
	Touchable bool
}

type pointDef struct {
	name      PointRef
	initial   [3]float64
	fixed     [3]bool
	varIdx    [3]int // -1 when fixed
	touchable bool
}

type derivedPointDef struct {
	name      PointRef
	touchable bool
	eval      func(s *Scene) (Point3, error)
}

type paramDef struct {
	name    ParamRef
	initial float64
	fixed   bool
	varIdx  int // -1 when fixed
}

type planeKind uint8

const (
	planePlusX planeKind = iota + 1
	planePlusY
)

type planeDef struct {
	name       PlaneRef
	kind       planeKind
	offsetParm ParamRef
	angleAParm ParamRef // yaw for +X, pitch for +Y
	angleBParm ParamRef // tilt for +X, roll for +Y
}

type constraintDef struct {
	id   Definition
	eval func(s *Scene) ([]residualRow, error)
}

type residualRow struct {
	id    string
	sub   string
	value float64 // normalized residual (pred - target)/sigma
}

// Observation describes one physical workshop measurement (or regularization
// prior when IsPrior is true) with its 1-sigma uncertainty, angular residual
// wrapping behavior, and human provenance note.
type Observation struct {
	Definition
	Measured float64
	Sigma    float64
	IsAngle  bool
	IsPrior  bool
	Disabled bool
	// Assumption marks a manufacturer figure or estimate rather than a
	// workshop reading, so it's never suggested for retaking.
	Assumption bool
	Note       string
	References []Definition
	Eval       func(s *Scene) (float64, error)
	// points lists the landmarks a geometric helper read, so a reading on a
	// ruled-out point isn't offered as a retake.
	points []string
}

// OutputSpec defines a derived scalar quantity (with units such as "mm" or
// "deg") whose posterior value, 1-sigma uncertainty, and error budget are
// computed at the solved state.
type OutputSpec struct {
	Definition
	Unit string
	Eval func(s *Scene) (float64, error)
	// NeedSigma is the 1-sigma precision the output needs for the decision it
	// feeds, or 0 when none is stated. NeedWhy says where that need comes from.
	NeedSigma float64
	NeedWhy   string
	// CheckOnly marks an output whose need only guards a check of the survey
	// against a reference model, such as the frame's catalog chart. No fit
	// target depends on it, so it still counts toward the precision goals but
	// adds nothing to a candidate reading's gain.
	CheckOnly bool
}

// Scene holds the unpacked 3D landmark positions, scalar parameters, and
// oriented reference planes for a candidate state vector x.
type Scene struct {
	definitions map[string]Definition
	points      map[string]Point3
	params      map[string]float64
	planes      map[string]Plane3
}

// Point returns the named 3D point, panicking if unknown so typos in model
// definitions surface immediately.
func (s *Scene) Point(ref PointRef) Point3 {
	p, ok := s.points[ref.ID()]
	if !ok || s.definitions[ref.ID()] != ref.Definition {
		panic(lookupError{fmt.Errorf("survey: unknown point %q", ref.ID())})
	}
	return p
}

// Param returns the named scalar parameter, panicking if unknown.
func (s *Scene) Param(ref ParamRef) float64 {
	v, ok := s.params[ref.ID()]
	if !ok || s.definitions[ref.ID()] != ref.Definition {
		panic(lookupError{fmt.Errorf("survey: unknown parameter %q", ref.ID())})
	}
	return v
}

// Plane returns the named 3D reference plane, panicking if unknown.
func (s *Scene) Plane(ref PlaneRef) Plane3 {
	pl, ok := s.planes[ref.ID()]
	if !ok || s.definitions[ref.ID()] != ref.Definition {
		panic(lookupError{fmt.Errorf("survey: unknown plane %q", ref.ID())})
	}
	return pl
}

// Model is a declarative 3D survey network of points, scalar parameters,
// kinematic derived points, reference planes, structural constraints, noisy
// physical observations, and derived outputs.
type Model struct {
	coordinates    map[string]Definition
	err            error
	definitions    map[string]Definition
	name           string
	points         []pointDef
	pointNames     map[string]PointRef
	derivedPoints  []derivedPointDef
	params         []paramDef
	paramNames     map[string]ParamRef
	planes         []planeDef
	planeNames     map[string]PlaneRef
	constraints    []constraintDef
	observations   []Observation
	outputs        []OutputSpec
	varNames       []string
	x0             []float64
	touchablePts   []PointRef
	directDistSet  map[[2]string]bool
	directPlaneSet map[[2]string]bool
	indirect       []PointRef
	indirectHow    map[string]string
	proxies        map[string][]string
	ruledPairs     map[[2]string]string
	ruledPoints    map[string]string
	ruledOut       []RuledOut
}

// IndirectPoint describes a landmark nobody can touch directly, such as the
// bottom bracket center, and the touchable landmarks around it.
type IndirectPoint struct {
	How     string   `json:"how"`
	Proxies []string `json:"proxies,omitempty"`
}

// RuledOut records a landmark or pair of landmarks judged impractical to
// measure, and why. Candidates that use it aren't suggested.
type RuledOut struct {
	IDs []string `json:"ids"`
	Why string   `json:"why"`
}

// NewModel creates an empty 3D survey Model.
func NewModel(name string) *Model {
	if name == "" {
		name = "survey"
	}
	return &Model{
		coordinates: make(map[string]Definition), definitions: make(map[string]Definition),
		name:           name,
		pointNames:     make(map[string]PointRef),
		paramNames:     make(map[string]ParamRef),
		planeNames:     make(map[string]PlaneRef),
		directDistSet:  make(map[[2]string]bool),
		directPlaneSet: make(map[[2]string]bool),
		indirectHow:    make(map[string]string),
		proxies:        make(map[string][]string),
		ruledPairs:     make(map[[2]string]string),
		ruledPoints:    make(map[string]string),
	}
}

// AddPoint registers a 3D state point with per-axis fixed flags and initial guess (x, y, z) mm.
func (m *Model) AddPoint(name PointRef, x, y, z float64, opts PointOpts) {
	if !m.register(name.Definition) {
		return
	}
	m.pointNames[name.ID()] = name
	if opts.Touchable {
		m.touchablePts = append(m.touchablePts, name)
	}
	fixed := [3]bool{opts.FixX, opts.FixY, opts.FixZ}
	init := [3]float64{x, y, z}
	axes := [3]string{"x", "y", "z"}
	varIdx := [3]int{-1, -1, -1}
	for i := range 3 {
		if !fixed[i] {
			varIdx[i] = len(m.x0)
			d := coordinate(name.Definition, axes[i])
			m.varNames = append(m.varNames, d.ID())
			m.coordinates[d.ID()] = d
			m.x0 = append(m.x0, init[i])
		}
	}
	m.points = append(m.points, pointDef{
		name:      name,
		initial:   init,
		fixed:     fixed,
		varIdx:    varIdx,
		touchable: opts.Touchable,
	})
}

// AddCenterPoint registers a point on the Z = 0 symmetry plane with free (X, Y) and fixed Z = 0.
func (m *Model) AddCenterPoint(name PointRef, x, y float64, touchable bool) {
	m.AddPoint(name, x, y, 0, PointOpts{FixZ: true, Touchable: touchable})
}

// AddFixedPoint registers an immobile 3D datum point (such as BB at (0, 0, 0)).
func (m *Model) AddFixedPoint(name PointRef, x, y, z float64, touchable bool) {
	m.AddPoint(name, x, y, z, PointOpts{FixX: true, FixY: true, FixZ: true, Touchable: touchable})
}

// AddParam registers a scalar parameter (length in mm or angle in deg).
func (m *Model) AddParam(name ParamRef, initial float64, fixed bool) {
	if !m.register(name.Definition) {
		return
	}
	m.paramNames[name.ID()] = name
	idx := -1
	if !fixed {
		idx = len(m.x0)
		m.varNames = append(m.varNames, name.ID())
		m.x0 = append(m.x0, initial)
	}
	m.params = append(m.params, paramDef{
		name:    name,
		initial: initial,
		fixed:   fixed,
		varIdx:  idx,
	})
}

// AddDerivedPoint registers a 3D point computed kinematically from earlier
// points and parameters during scene evaluation.
func (m *Model) AddDerivedPoint(name PointRef, touchable bool, fn func(s *Scene) (Point3, error)) {
	if !m.register(name.Definition) {
		return
	}
	m.pointNames[name.ID()] = name
	if touchable {
		m.touchablePts = append(m.touchablePts, name)
	}
	m.derivedPoints = append(m.derivedPoints, derivedPointDef{
		name:      name,
		touchable: touchable,
		eval:      fn,
	})
}

// AddSymmetricPair creates left/non-drive (−halfSpanMm in Z) and right/drive
// (+halfSpanMm in Z) points mirrored across Z = 0 from centerName.
func (m *Model) AddSymmetricPair(centerName, ndsName, dsName PointRef, halfSpanMm float64, touchable bool) {
	m.AddDerivedPoint(ndsName, touchable, func(s *Scene) (Point3, error) {
		c := s.Point(centerName)
		return NewPoint3(c.X(), c.Y(), c.Z()-halfSpanMm), nil
	})
	m.AddDerivedPoint(dsName, touchable, func(s *Scene) (Point3, error) {
		c := s.Point(centerName)
		return NewPoint3(c.X(), c.Y(), c.Z()+halfSpanMm), nil
	})
}

// AddMidpoint creates a derived 3D point halfway between aName and bName.
func (m *Model) AddMidpoint(name, aName, bName PointRef, touchable bool) {
	m.AddDerivedPoint(name, touchable, func(s *Scene) (Point3, error) {
		return Midpoint3(s.Point(aName), s.Point(bName)), nil
	})
}

// AddPointAlongRay creates a point displaced by signedDistMm from originName
// along the unit vector pointing from originName toward throughName.
func (m *Model) AddPointAlongRay(name, originName, throughName PointRef, signedDistMm float64, touchable bool) {
	m.AddDerivedPoint(name, touchable, func(s *Scene) (Point3, error) {
		orig := s.Point(originName)
		u, ok := s.Point(throughName).Sub(orig).Unit()
		if !ok {
			return Point3{}, fmt.Errorf("point %q: degenerate ray %s -> %s", name, originName, throughName)
		}
		return orig.Add(u.Scale(signedDistMm)), nil
	})
}

// AddRimPoint creates a point on the fore/upper (+signedRadiusMm) or aft/lower
// (−signedRadiusMm) edge of a circular tube rim centered at centerName and
// perpendicular to axisBottomName → axisTopName in the Z = 0 symmetry plane.
func (m *Model) AddRimPoint(name, centerName, axisBottomName, axisTopName PointRef, signedRadiusMm float64, touchable bool) {
	m.AddDerivedPoint(name, touchable, func(s *Scene) (Point3, error) {
		pt, ok := RimPointInSymmetryPlane(s.Point(centerName), s.Point(axisBottomName), s.Point(axisTopName), signedRadiusMm)
		if !ok {
			return Point3{}, fmt.Errorf("rim point %q: degenerate tube axis %s -> %s", name, axisBottomName, axisTopName)
		}
		return pt, nil
	})
}

// AddSteeredPoint rotates unsteeredName rigidly around the downward steerer
// axis (axisTopName → axisBottomName) by steerRightParam degrees (positive
// turns the handlebar to the rider's right).
func (m *Model) AddSteeredPoint(name, unsteeredName, axisTopName, axisBottomName PointRef, steerRightParam ParamRef, touchable bool) {
	m.AddDerivedPoint(name, touchable, func(s *Scene) (Point3, error) {
		top := s.Point(axisTopName)
		steererDown := s.Point(axisBottomName).Sub(top)
		angle := pose.Deg(s.Param(steerRightParam))
		pt, ok := RotateAroundAxis3(s.Point(unsteeredName), top, steererDown, angle)
		if !ok {
			return Point3{}, fmt.Errorf("steered point %q: degenerate steerer axis %s -> %s", name, axisTopName, axisBottomName)
		}
		return pt, nil
	})
}

// AddSteeredSymmetricPair creates unsteered left/right points at Z = ∓halfSpanMm
// from unsteeredCenter and rotates both around axisTopName → axisBottomName by
// steerRightParam degrees into ndsSteered and dsSteered.
func (m *Model) AddSteeredSymmetricPair(unsteeredCenter, ndsSteered, dsSteered, axisTopName, axisBottomName PointRef, steerRightParam ParamRef, halfSpanMm float64, touchable bool) {
	ndsRaw := NewPointRef(ndsSteered.ID()+"_unsteered", ndsSteered.Description()+" with steering straight")
	dsRaw := NewPointRef(dsSteered.ID()+"_unsteered", dsSteered.Description()+" with steering straight")
	m.AddSymmetricPair(unsteeredCenter, ndsRaw, dsRaw, halfSpanMm, false)
	m.AddSteeredPoint(ndsSteered, ndsRaw, axisTopName, axisBottomName, steerRightParam, touchable)
	m.AddSteeredPoint(dsSteered, dsRaw, axisTopName, axisBottomName, steerRightParam, touchable)
}

// AddPlanePlusX registers a near-vertical reference plane facing +X (such as a
// plumb wall or window behind the rear tire) parameterized by offset, yaw, and
// tilt parameter names.
func (m *Model) AddPlanePlusX(name PlaneRef, offsetParam, yawDegParam, tiltDegParam ParamRef) {
	if !m.register(name.Definition) {
		return
	}
	m.planeNames[name.ID()] = name
	m.planes = append(m.planes, planeDef{
		name:       name,
		kind:       planePlusX,
		offsetParm: offsetParam,
		angleAParm: yawDegParam,
		angleBParm: tiltDegParam,
	})
}

// AddPlanePlusY registers a near-horizontal reference plane facing +Y (such as
// a workshop board under the wheels) parameterized by offset, pitch, and roll
// parameter names.
func (m *Model) AddPlanePlusY(name PlaneRef, offsetParam, pitchDegParam, rollDegParam ParamRef) {
	if !m.register(name.Definition) {
		return
	}
	m.planeNames[name.ID()] = name
	m.planes = append(m.planes, planeDef{
		name:       name,
		kind:       planePlusY,
		offsetParm: offsetParam,
		angleAParm: pitchDegParam,
		angleBParm: rollDegParam,
	})
}

func (m *Model) isPointZFixedEqual(names []PointRef) bool {
	if len(names) == 0 {
		return false
	}
	fixedZByPt := make(map[PointRef]float64, len(m.points))
	for _, p := range m.points {
		if p.fixed[2] {
			fixedZByPt[p.name] = p.initial[2]
		}
	}
	z0, ok := fixedZByPt[names[0]]
	if !ok {
		return false
	}
	for _, name := range names[1:] {
		zi, ok := fixedZByPt[name]
		if !ok || zi != z0 {
			return false
		}
	}
	return true
}

// AddCollinearConstraint constrains three or more points to lie on one line
// with residual scale sigmaMm (emitting 1 perpendicular residual per point when
// all points are fixed to the same Z plane, or 2 orthonormal perpendicular
// residuals in full 3D so no rank-deficient zero rows are introduced).
func (m *Model) AddCollinearConstraint(id Definition, sigmaMm float64, pointNames ...PointRef) {
	if len(pointNames) < 3 {
		panic(fmt.Sprintf("survey: collinear constraint %q requires >= 3 points", id))
	}
	if sigmaMm <= 0 {
		sigmaMm = DefaultConstraintSigmaMm
	}
	planarXY := m.isPointZFixedEqual(pointNames)
	ptsCopy := append([]PointRef(nil), pointNames...)
	if !m.register(id) {
		return
	}
	m.constraints = append(m.constraints, constraintDef{
		id: id,
		eval: func(s *Scene) ([]residualRow, error) {
			p0 := s.Point(ptsCopy[0])
			p1 := s.Point(ptsCopy[1])
			axis := p1.Sub(p0)
			if planarXY {
				norm := math.Hypot(axis.X(), axis.Y())
				if norm < 1e-12 {
					return nil, fmt.Errorf("constraint %q: degenerate baseline %s -> %s", id, ptsCopy[0], ptsCopy[1])
				}
				nx, ny := -axis.Y()/norm, axis.X()/norm
				rows := make([]residualRow, 0, len(ptsCopy)-2)
				for _, pn := range ptsCopy[2:] {
					d := s.Point(pn).Sub(p0)
					perp := d.X()*nx + d.Y()*ny
					rows = append(rows, residualRow{id: id.ID(), sub: pn.ID() + ".perp_xy", value: perp / sigmaMm})
				}
				return rows, nil
			}
			e1, e2, ok := OrthonormalBasisPerp(axis)
			if !ok {
				return nil, fmt.Errorf("constraint %q: degenerate baseline %s -> %s", id, ptsCopy[0], ptsCopy[1])
			}
			rows := make([]residualRow, 0, 2*(len(ptsCopy)-2))
			for _, pn := range ptsCopy[2:] {
				d := s.Point(pn).Sub(p0)
				rows = append(rows,
					residualRow{id: id.ID(), sub: pn.ID() + ".perp1", value: d.Dot(e1) / sigmaMm},
					residualRow{id: id.ID(), sub: pn.ID() + ".perp2", value: d.Dot(e2) / sigmaMm},
				)
			}
			return rows, nil
		},
	})
}

// AddOffsetConstraint constrains toPt − fromPt along any non-nil (dx, dy, dz) axes.
func (m *Model) AddOffsetConstraint(id Definition, fromPt, toPt PointRef, dx, dy, dz *float64, sigmaMm float64) {
	if sigmaMm <= 0 {
		sigmaMm = DefaultConstraintSigmaMm
	}
	if !m.register(id) {
		return
	}
	m.constraints = append(m.constraints, constraintDef{
		id: id,
		eval: func(s *Scene) ([]residualRow, error) {
			diff := s.Point(toPt).Sub(s.Point(fromPt))
			var rows []residualRow
			if dx != nil {
				rows = append(rows, residualRow{id: id.ID(), sub: "dx", value: (diff.X() - *dx) / sigmaMm})
			}
			if dy != nil {
				rows = append(rows, residualRow{id: id.ID(), sub: "dy", value: (diff.Y() - *dy) / sigmaMm})
			}
			if dz != nil {
				rows = append(rows, residualRow{id: id.ID(), sub: "dz", value: (diff.Z() - *dz) / sigmaMm})
			}
			return rows, nil
		},
	})
}

// AddMirrorZConstraint constrains points a and b to mirror across the Z = 0 symmetry plane.
func (m *Model) AddMirrorZConstraint(id Definition, aPt, bPt PointRef, sigmaMm float64) {
	if sigmaMm <= 0 {
		sigmaMm = DefaultConstraintSigmaMm
	}
	if !m.register(id) {
		return
	}
	m.constraints = append(m.constraints, constraintDef{
		id: id,
		eval: func(s *Scene) ([]residualRow, error) {
			pa, pb := s.Point(aPt), s.Point(bPt)
			return []residualRow{
				{id: id.ID(), sub: "x", value: (pa.X() - pb.X()) / sigmaMm},
				{id: id.ID(), sub: "y", value: (pa.Y() - pb.Y()) / sigmaMm},
				{id: id.ID(), sub: "z", value: (pa.Z() + pb.Z()) / sigmaMm},
			}, nil
		},
	})
}

// AddObservation appends a physical measurement observation.
func (m *Model) AddObservation(obs Observation) {
	if !m.register(obs.Definition) {
		return
	}
	if !(obs.Sigma > 0) || math.IsNaN(obs.Sigma) || math.IsInf(obs.Sigma, 0) {
		panic(fmt.Sprintf("survey: observation %q requires finite positive Sigma, got %v", obs.ID(), obs.Sigma))
	}
	m.observations = append(m.observations, obs)
}

func pointIDs(pts ...PointRef) []string {
	ids := make([]string, len(pts))
	for i, p := range pts {
		ids[i] = p.ID()
	}
	return ids
}

func sortedPair(a, b string) [2]string {
	if a <= b {
		return [2]string{a, b}
	}
	return [2]string{b, a}
}

func canonicalPair(a, b PointRef) [2]string {
	if a.ID() <= b.ID() {
		return [2]string{a.ID(), b.ID()}
	}
	return [2]string{b.ID(), a.ID()}
}

// ObserveDist records a 3D point-to-point distance measurement:
//
//	predicted = ‖ptB − ptA‖ + surfaceOffsetMm
func (m *Model) ObserveDist(id Definition, ptA, ptB PointRef, measuredMm, sigmaMm, surfaceOffsetMm float64, note string, references ...Definition) {
	m.directDistSet[canonicalPair(ptA, ptB)] = true
	m.AddObservation(Observation{points: pointIDs(ptA, ptB), References: references,
		Definition: id,
		Measured:   measuredMm,
		Sigma:      sigmaMm,
		Note:       note,
		Eval: func(s *Scene) (float64, error) {
			return s.Point(ptA).DistanceTo(s.Point(ptB)) + surfaceOffsetMm, nil
		},
	})
}

// ObserveDelta records a signed coordinate difference along axis:
//
//	predicted = (ptB_axis − ptA_axis) + offsetMm
func (m *Model) ObserveDelta(id Definition, axis Axis, ptA, ptB PointRef, measuredMm, sigmaMm, offsetMm float64, note string) {
	m.AddObservation(Observation{points: pointIDs(ptA, ptB),
		Definition: id,
		Measured:   measuredMm,
		Sigma:      sigmaMm,
		Note:       note,
		Eval: func(s *Scene) (float64, error) {
			return pointCoord(s.Point(ptB), axis) - pointCoord(s.Point(ptA), axis) + offsetMm, nil
		},
	})
}

// ObservePlaneDist records a perpendicular distance from a 3D reference plane
// (such as a plumb glass window or workshop board) to ptName:
//
//	predicted = plane.SignedDistance(pt) + surfaceAndWarpOffsetMm
func (m *Model) ObservePlaneDist(id Definition, planeName PlaneRef, ptName PointRef, measuredMm, sigmaMm, surfaceAndWarpOffsetMm float64, note string) {
	m.directPlaneSet[[2]string{planeName.ID(), ptName.ID()}] = true
	m.AddObservation(Observation{points: pointIDs(ptName),
		Definition: id,
		Measured:   measuredMm,
		Sigma:      sigmaMm,
		Note:       note,
		Eval: func(s *Scene) (float64, error) {
			return s.Plane(planeName).SignedDistance(s.Point(ptName)) + surfaceAndWarpOffsetMm, nil
		},
	})
}

// ObserveAftTubeAngle records an XY-plane tube angle (in degrees, clockwise
// from −X toward +Y, matching HTA and STA conventions) from bottomPt to topPt.
func (m *Model) ObserveAftTubeAngle(id Definition, bottomPt, topPt PointRef, measuredDeg, sigmaDeg float64, note string) {
	m.AddObservation(Observation{points: pointIDs(bottomPt, topPt),
		Definition: id,
		Measured:   measuredDeg,
		Sigma:      sigmaDeg,
		IsAngle:    true,
		Note:       note,
		Eval: func(s *Scene) (float64, error) {
			v := s.Point(topPt).Sub(s.Point(bottomPt))
			return float64(AftTubeAngleXY3(v)), nil
		},
	})
}

// ObserveHeadingXY records a 2D XY-plane heading angle (0° along +X, +90° along
// +Y, CCW positive, such as saddle rail pitch rising forward) from fromPt to toPt.
func (m *Model) ObserveHeadingXY(id Definition, fromPt, toPt PointRef, measuredDeg, sigmaDeg float64, note string) {
	m.AddObservation(Observation{points: pointIDs(fromPt, toPt),
		Definition: id,
		Measured:   measuredDeg,
		Sigma:      sigmaDeg,
		IsAngle:    true,
		Note:       note,
		Eval: func(s *Scene) (float64, error) {
			v := s.Point(toPt).Sub(s.Point(fromPt))
			return float64(HeadingXY3(v)), nil
		},
	})
}

// ObserveElevation3D records a 3D inclination angle relative to horizontal XZ
// along the straight line from fromPt to toPt.
func (m *Model) ObserveElevation3D(id Definition, fromPt, toPt PointRef, measuredDeg, sigmaDeg float64, note string) {
	m.AddObservation(Observation{points: pointIDs(fromPt, toPt),
		Definition: id,
		Measured:   measuredDeg,
		Sigma:      sigmaDeg,
		IsAngle:    true,
		Note:       note,
		Eval: func(s *Scene) (float64, error) {
			v := s.Point(toPt).Sub(s.Point(fromPt))
			return float64(ElevationDeg3(v)), nil
		},
	})
}

// ObserveAngle3D records the interior 3D angle at vertexPt between ptA and ptB.
func (m *Model) ObserveAngle3D(id Definition, ptA, vertexPt, ptB PointRef, measuredDeg, sigmaDeg float64, note string) {
	m.AddObservation(Observation{points: pointIDs(ptA, vertexPt, ptB),
		Definition: id,
		Measured:   measuredDeg,
		Sigma:      sigmaDeg,
		IsAngle:    true,
		Note:       note,
		Eval: func(s *Scene) (float64, error) {
			vtx := s.Point(vertexPt)
			ang, ok := AngleBetween3(s.Point(ptA).Sub(vtx), s.Point(ptB).Sub(vtx))
			if !ok {
				return 0, fmt.Errorf("observation %q: degenerate 3D angle at %s", id, vertexPt)
			}
			return float64(ang), nil
		},
	})
}

// ObserveParam records a direct measurement or prior on a scalar parameter.
func (m *Model) ObserveParam(id Definition, paramName ParamRef, measured, sigma float64, isAngle bool, note string) {
	m.AddObservation(Observation{
		Definition: id,
		Measured:   measured,
		Sigma:      sigma,
		IsAngle:    isAngle,
		Note:       note,
		Eval: func(s *Scene) (float64, error) {
			return s.Param(paramName), nil
		},
	})
}

// AddOutput registers a named derived quantity for value, uncertainty, and
// error-budget reporting.
func (m *Model) AddOutput(name Definition, unit string, fn func(s *Scene) (float64, error)) {
	if !m.register(name) {
		return
	}
	m.outputs = append(m.outputs, OutputSpec{Definition: name, Unit: unit, Eval: fn})
}

// AddSurfacePoint registers a touchable point on the surface of a round
// feature: center moved signedOffsetMm along axis, such as the top
// (+AxisY) or bottom (−AxisY) edge of a bottom bracket cup. The point is
// recorded as a proxy for center, so readings to opposite edges can stand in
// for a reading to a center nobody can touch.
func (m *Model) AddSurfacePoint(name, center PointRef, axis Axis, signedOffsetMm float64) {
	m.AddDerivedPoint(name, true, func(s *Scene) (Point3, error) {
		c := s.Point(center)
		d := [3]float64{}
		switch axis {
		case AxisX:
			d[0] = signedOffsetMm
		case AxisY:
			d[1] = signedOffsetMm
		case AxisZ:
			d[2] = signedOffsetMm
		default:
			return Point3{}, fmt.Errorf("surface point %q: invalid axis %d", name.ID(), axis)
		}
		return NewPoint3(c.X()+d[0], c.Y()+d[1], c.Z()+d[2]), nil
	})
	m.proxies[center.ID()] = append(m.proxies[center.ID()], name.ID())
}

// MarkIndirect makes pt, which can't be touched, an endpoint for suggested
// readings. how says in plain English how such a reading can be taken, and
// proxies names touchable landmarks around pt.
func (m *Model) MarkIndirect(pt PointRef, how string, proxies ...PointRef) {
	if strings.TrimSpace(how) == "" {
		m.err = fmt.Errorf("survey: indirect point %q needs a description of how to reach it", pt.ID())
		return
	}
	if _, ok := m.indirectHow[pt.ID()]; !ok {
		m.indirect = append(m.indirect, pt)
	}
	m.indirectHow[pt.ID()] = how
	m.proxies[pt.ID()] = append(m.proxies[pt.ID()], pointIDs(proxies...)...)
}

// RuleOutPoint records that pt can no longer be measured, such as a part
// removed from the bike. No suggested reading or retake uses it.
func (m *Model) RuleOutPoint(pt PointRef, why string) {
	m.ruledPoints[pt.ID()] = why
	m.ruledOut = append(m.ruledOut, RuledOut{IDs: []string{pt.ID()}, Why: why})
}

// RuleOutPair records that a reading between a and b is impractical, such as
// a tape the frame blocks. a or b may be a reference plane.
func (m *Model) RuleOutPair(a, b interface{ ID() string }, why string) {
	m.ruledPairs[sortedPair(a.ID(), b.ID())] = why
	m.ruledOut = append(m.ruledOut, RuledOut{IDs: []string{a.ID(), b.ID()}, Why: why})
}

// MarkAssumption flags the named observations as manufacturer figures or
// estimates rather than workshop readings, so they're never suggested for
// retaking.
func (m *Model) MarkAssumption(ids ...string) {
	for _, id := range ids {
		found := false
		for i := range m.observations {
			if m.observations[i].ID() == id {
				m.observations[i].Assumption = true
				found = true
			}
		}
		if !found {
			m.err = fmt.Errorf("survey: assumption mark for unknown observation %q", id)
			return
		}
	}
}

// NeedPrecision declares the 1-sigma precision output outputID needs and why.
// Next-measurement suggestions weigh each output's uncertainty against it.
func (m *Model) NeedPrecision(outputID string, sigma float64, why string) {
	if sigma <= 0 || strings.TrimSpace(why) == "" {
		m.err = fmt.Errorf("survey: invalid needed precision %g for %q", sigma, outputID)
		return
	}
	for i := range m.outputs {
		if m.outputs[i].ID() == outputID {
			m.outputs[i].NeedSigma = sigma
			m.outputs[i].NeedWhy = why
			return
		}
	}
	m.err = fmt.Errorf("survey: needed precision for unknown output %q", outputID)
}

// MarkCheckOnly marks the named outputs as checks against a reference model
// rather than inputs to a fit target, so narrowing them adds nothing to a
// candidate reading's gain.
func (m *Model) MarkCheckOnly(ids ...string) {
	for _, id := range ids {
		found := false
		for i := range m.outputs {
			if m.outputs[i].ID() == id {
				m.outputs[i].CheckOnly = true
				found = true
			}
		}
		if !found {
			m.err = fmt.Errorf("survey: check-only mark for unknown output %q", id)
			return
		}
	}
}

// OutputPointXY registers "<prefix>.x" and "<prefix>.y" (in mm) for ptName.
func (m *Model) OutputPointXY(prefix Definition, ptName PointRef) {
	if strings.TrimSpace(prefix.ID()) == "" || strings.TrimSpace(prefix.Description()) == "" {
		m.err = fmt.Errorf("invalid coordinate definition %q", prefix.ID())
		return
	}
	m.AddOutput(coordinate(prefix, "x"), "mm", func(s *Scene) (float64, error) {
		return s.Point(ptName).X(), nil
	})
	m.AddOutput(coordinate(prefix, "y"), "mm", func(s *Scene) (float64, error) {
		return s.Point(ptName).Y(), nil
	})
}

// OutputDist registers a 3D Euclidean distance output in mm.
func (m *Model) OutputDist(name Definition, ptA, ptB PointRef) {
	m.AddOutput(name, "mm", func(s *Scene) (float64, error) {
		return s.Point(ptA).DistanceTo(s.Point(ptB)), nil
	})
}

// OutputDelta registers a signed axis delta output (ptB − ptA) in mm.
func (m *Model) OutputDelta(name Definition, axis Axis, ptA, ptB PointRef) {
	m.AddOutput(name, "mm", func(s *Scene) (float64, error) {
		return pointCoord(s.Point(ptB), axis) - pointCoord(s.Point(ptA), axis), nil
	})
}

// OutputAftTubeAngle registers an aft-leaning XY tube angle output in deg.
func (m *Model) OutputAftTubeAngle(name Definition, bottomPt, topPt PointRef) {
	m.AddOutput(name, "deg", func(s *Scene) (float64, error) {
		return float64(AftTubeAngleXY3(s.Point(topPt).Sub(s.Point(bottomPt)))), nil
	})
}

// OutputParam registers a scalar parameter as a reported output.
func (m *Model) OutputParam(name Definition, unit string, paramName ParamRef) {
	m.AddOutput(name, unit, func(s *Scene) (float64, error) {
		return s.Param(paramName), nil
	})
}

// Unpack evaluates all state points, parameters, reference planes, and derived
// kinematic points for state vector x.
func (m *Model) Unpack(x []float64) (*Scene, error) {
	if len(x) != len(m.x0) {
		return nil, fmt.Errorf("survey: state vector length %d != %d", len(x), len(m.x0))
	}
	sc := &Scene{definitions: m.definitions,
		points: make(map[string]Point3, len(m.points)+len(m.derivedPoints)),
		params: make(map[string]float64, len(m.params)),
		planes: make(map[string]Plane3, len(m.planes)),
	}
	for _, p := range m.points {
		coords := p.initial
		for i := range 3 {
			if idx := p.varIdx[i]; idx >= 0 {
				coords[i] = x[idx]
			}
		}
		sc.points[p.name.ID()] = NewPoint3(coords[0], coords[1], coords[2])
	}
	for _, pm := range m.params {
		val := pm.initial
		if pm.varIdx >= 0 {
			val = x[pm.varIdx]
		}
		sc.params[pm.name.ID()] = val
	}
	for _, pl := range m.planes {
		off := sc.Param(pl.offsetParm)
		a := pose.Deg(sc.Param(pl.angleAParm))
		b := pose.Deg(sc.Param(pl.angleBParm))
		switch pl.kind {
		case planePlusX:
			sc.planes[pl.name.ID()] = PlaneFacingPlusX(off, a, b)
		case planePlusY:
			sc.planes[pl.name.ID()] = PlaneFacingPlusY(off, a, b)
		default:
			return nil, fmt.Errorf("survey: invalid plane kind %d", pl.kind)
		}
	}
	for _, dp := range m.derivedPoints {
		pt, err := dp.eval(sc)
		if err != nil {
			return nil, err
		}
		sc.points[dp.name.ID()] = pt
	}
	return sc, nil
}
