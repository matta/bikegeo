// Package survey provides a 3D weighted nonlinear least-squares network solver
// and metrology diagnostic pipeline for reconciling physical workshop bicycle
// measurements into planar bike coordinates with propagated uncertainties.
package survey

import (
	"fmt"
	"math"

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
	name      string
	initial   [3]float64
	fixed     [3]bool
	varIdx    [3]int // -1 when fixed
	touchable bool
}

type derivedPointDef struct {
	name      string
	touchable bool
	eval      func(s *Scene) (Point3, error)
}

type paramDef struct {
	name    string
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
	name       string
	kind       planeKind
	offsetParm string
	angleAParm string // yaw for +X, pitch for +Y
	angleBParm string // tilt for +X, roll for +Y
}

type constraintDef struct {
	id   string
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
	ID       string
	Measured float64
	Sigma    float64
	IsAngle  bool
	IsPrior  bool
	Disabled bool
	Note     string
	Eval     func(s *Scene) (float64, error)
}

// OutputSpec defines a derived scalar quantity (with units such as "mm" or
// "deg") whose posterior value, 1-sigma uncertainty, and error budget are
// computed at the solved state.
type OutputSpec struct {
	Name string
	Unit string
	Eval func(s *Scene) (float64, error)
}

// Scene holds the unpacked 3D landmark positions, scalar parameters, and
// oriented reference planes for a candidate state vector x.
type Scene struct {
	points map[string]Point3
	params map[string]float64
	planes map[string]Plane3
}

// Point returns the named 3D point, panicking if unknown so typos in model
// definitions surface immediately.
func (s *Scene) Point(name string) Point3 {
	p, ok := s.points[name]
	if !ok {
		panic(fmt.Sprintf("survey: unknown point %q", name))
	}
	return p
}

// Param returns the named scalar parameter, panicking if unknown.
func (s *Scene) Param(name string) float64 {
	v, ok := s.params[name]
	if !ok {
		panic(fmt.Sprintf("survey: unknown parameter %q", name))
	}
	return v
}

// Plane returns the named 3D reference plane, panicking if unknown.
func (s *Scene) Plane(name string) Plane3 {
	pl, ok := s.planes[name]
	if !ok {
		panic(fmt.Sprintf("survey: unknown plane %q", name))
	}
	return pl
}

// Model is a declarative 3D survey network of points, scalar parameters,
// kinematic derived points, reference planes, structural constraints, noisy
// physical observations, and derived outputs.
type Model struct {
	name          string
	points        []pointDef
	pointNames    map[string]bool
	derivedPoints []derivedPointDef
	params        []paramDef
	paramNames    map[string]bool
	planes        []planeDef
	planeNames    map[string]bool
	constraints   []constraintDef
	observations  []Observation
	outputs       []OutputSpec
	varNames      []string
	x0            []float64
	touchablePts  []string
	directDistSet map[[2]string]bool
}

// NewModel creates an empty 3D survey Model.
func NewModel(name string) *Model {
	if name == "" {
		name = "survey"
	}
	return &Model{
		name:          name,
		pointNames:    make(map[string]bool),
		paramNames:    make(map[string]bool),
		planeNames:    make(map[string]bool),
		directDistSet: make(map[[2]string]bool),
	}
}

func (m *Model) registerPointName(name string, touchable bool) {
	if name == "" {
		panic("survey: point name must be non-empty")
	}
	if m.pointNames[name] {
		panic(fmt.Sprintf("survey: duplicate point %q", name))
	}
	m.pointNames[name] = true
	if touchable {
		m.touchablePts = append(m.touchablePts, name)
	}
}

// AddPoint registers a 3D state point with per-axis fixed flags and initial guess (x, y, z) mm.
func (m *Model) AddPoint(name string, x, y, z float64, opts PointOpts) {
	m.registerPointName(name, opts.Touchable)
	fixed := [3]bool{opts.FixX, opts.FixY, opts.FixZ}
	init := [3]float64{x, y, z}
	axes := [3]string{"x", "y", "z"}
	varIdx := [3]int{-1, -1, -1}
	for i := range 3 {
		if !fixed[i] {
			varIdx[i] = len(m.x0)
			m.varNames = append(m.varNames, fmt.Sprintf("%s.%s", name, axes[i]))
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
func (m *Model) AddCenterPoint(name string, x, y float64, touchable bool) {
	m.AddPoint(name, x, y, 0, PointOpts{FixZ: true, Touchable: touchable})
}

// AddFixedPoint registers an immobile 3D datum point (such as BB at (0, 0, 0)).
func (m *Model) AddFixedPoint(name string, x, y, z float64, touchable bool) {
	m.AddPoint(name, x, y, z, PointOpts{FixX: true, FixY: true, FixZ: true, Touchable: touchable})
}

// AddParam registers a scalar parameter (length in mm or angle in deg).
func (m *Model) AddParam(name string, initial float64, fixed bool) {
	if name == "" {
		panic("survey: parameter name must be non-empty")
	}
	if m.paramNames[name] {
		panic(fmt.Sprintf("survey: duplicate parameter %q", name))
	}
	m.paramNames[name] = true
	idx := -1
	if !fixed {
		idx = len(m.x0)
		m.varNames = append(m.varNames, name)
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
func (m *Model) AddDerivedPoint(name string, touchable bool, fn func(s *Scene) (Point3, error)) {
	m.registerPointName(name, touchable)
	m.derivedPoints = append(m.derivedPoints, derivedPointDef{
		name:      name,
		touchable: touchable,
		eval:      fn,
	})
}

// AddSymmetricPair creates left/non-drive (−halfSpanMm in Z) and right/drive
// (+halfSpanMm in Z) points mirrored across Z = 0 from centerName.
func (m *Model) AddSymmetricPair(centerName, ndsName, dsName string, halfSpanMm float64, touchable bool) {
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
func (m *Model) AddMidpoint(name, aName, bName string, touchable bool) {
	m.AddDerivedPoint(name, touchable, func(s *Scene) (Point3, error) {
		return Midpoint3(s.Point(aName), s.Point(bName)), nil
	})
}

// AddPointAlongRay creates a point displaced by signedDistMm from originName
// along the unit vector pointing from originName toward throughName.
func (m *Model) AddPointAlongRay(name, originName, throughName string, signedDistMm float64, touchable bool) {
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
func (m *Model) AddRimPoint(name, centerName, axisBottomName, axisTopName string, signedRadiusMm float64, touchable bool) {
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
func (m *Model) AddSteeredPoint(name, unsteeredName, axisTopName, axisBottomName, steerRightParam string, touchable bool) {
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
func (m *Model) AddSteeredSymmetricPair(unsteeredCenter, ndsSteered, dsSteered, axisTopName, axisBottomName, steerRightParam string, halfSpanMm float64, touchable bool) {
	ndsRaw := ndsSteered + "_unsteered"
	dsRaw := dsSteered + "_unsteered"
	m.AddSymmetricPair(unsteeredCenter, ndsRaw, dsRaw, halfSpanMm, false)
	m.AddSteeredPoint(ndsSteered, ndsRaw, axisTopName, axisBottomName, steerRightParam, touchable)
	m.AddSteeredPoint(dsSteered, dsRaw, axisTopName, axisBottomName, steerRightParam, touchable)
}

// AddPlanePlusX registers a near-vertical reference plane facing +X (such as a
// plumb wall or window behind the rear tire) parameterized by offset, yaw, and
// tilt parameter names.
func (m *Model) AddPlanePlusX(name, offsetParam, yawDegParam, tiltDegParam string) {
	if m.planeNames[name] {
		panic(fmt.Sprintf("survey: duplicate plane %q", name))
	}
	m.planeNames[name] = true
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
func (m *Model) AddPlanePlusY(name, offsetParam, pitchDegParam, rollDegParam string) {
	if m.planeNames[name] {
		panic(fmt.Sprintf("survey: duplicate plane %q", name))
	}
	m.planeNames[name] = true
	m.planes = append(m.planes, planeDef{
		name:       name,
		kind:       planePlusY,
		offsetParm: offsetParam,
		angleAParm: pitchDegParam,
		angleBParm: rollDegParam,
	})
}

func (m *Model) isPointZFixedEqual(names []string) bool {
	if len(names) == 0 {
		return false
	}
	fixedZByPt := make(map[string]float64, len(m.points))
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
func (m *Model) AddCollinearConstraint(id string, sigmaMm float64, pointNames ...string) {
	if len(pointNames) < 3 {
		panic(fmt.Sprintf("survey: collinear constraint %q requires >= 3 points", id))
	}
	if sigmaMm <= 0 {
		sigmaMm = DefaultConstraintSigmaMm
	}
	planarXY := m.isPointZFixedEqual(pointNames)
	ptsCopy := append([]string(nil), pointNames...)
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
					rows = append(rows, residualRow{id: id, sub: pn + ".perp_xy", value: perp / sigmaMm})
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
					residualRow{id: id, sub: pn + ".perp1", value: d.Dot(e1) / sigmaMm},
					residualRow{id: id, sub: pn + ".perp2", value: d.Dot(e2) / sigmaMm},
				)
			}
			return rows, nil
		},
	})
}

// AddOffsetConstraint constrains toPt − fromPt along any non-nil (dx, dy, dz) axes.
func (m *Model) AddOffsetConstraint(id, fromPt, toPt string, dx, dy, dz *float64, sigmaMm float64) {
	if sigmaMm <= 0 {
		sigmaMm = DefaultConstraintSigmaMm
	}
	m.constraints = append(m.constraints, constraintDef{
		id: id,
		eval: func(s *Scene) ([]residualRow, error) {
			diff := s.Point(toPt).Sub(s.Point(fromPt))
			var rows []residualRow
			if dx != nil {
				rows = append(rows, residualRow{id: id, sub: "dx", value: (diff.X() - *dx) / sigmaMm})
			}
			if dy != nil {
				rows = append(rows, residualRow{id: id, sub: "dy", value: (diff.Y() - *dy) / sigmaMm})
			}
			if dz != nil {
				rows = append(rows, residualRow{id: id, sub: "dz", value: (diff.Z() - *dz) / sigmaMm})
			}
			return rows, nil
		},
	})
}

// AddMirrorZConstraint constrains points a and b to mirror across the Z = 0 symmetry plane.
func (m *Model) AddMirrorZConstraint(id, aPt, bPt string, sigmaMm float64) {
	if sigmaMm <= 0 {
		sigmaMm = DefaultConstraintSigmaMm
	}
	m.constraints = append(m.constraints, constraintDef{
		id: id,
		eval: func(s *Scene) ([]residualRow, error) {
			pa, pb := s.Point(aPt), s.Point(bPt)
			return []residualRow{
				{id: id, sub: "x", value: (pa.X() - pb.X()) / sigmaMm},
				{id: id, sub: "y", value: (pa.Y() - pb.Y()) / sigmaMm},
				{id: id, sub: "z", value: (pa.Z() + pb.Z()) / sigmaMm},
			}, nil
		},
	})
}

// AddObservation appends a physical measurement observation.
func (m *Model) AddObservation(obs Observation) {
	if obs.ID == "" {
		panic("survey: observation ID must be non-empty")
	}
	if !(obs.Sigma > 0) || math.IsNaN(obs.Sigma) || math.IsInf(obs.Sigma, 0) {
		panic(fmt.Sprintf("survey: observation %q requires finite positive Sigma, got %v", obs.ID, obs.Sigma))
	}
	m.observations = append(m.observations, obs)
}

func canonicalPair(a, b string) [2]string {
	if a <= b {
		return [2]string{a, b}
	}
	return [2]string{b, a}
}

// ObserveDist records a 3D point-to-point distance measurement:
//
//	predicted = ‖ptB − ptA‖ + surfaceOffsetMm
func (m *Model) ObserveDist(id, ptA, ptB string, measuredMm, sigmaMm, surfaceOffsetMm float64, note string) {
	m.directDistSet[canonicalPair(ptA, ptB)] = true
	m.AddObservation(Observation{
		ID:       id,
		Measured: measuredMm,
		Sigma:    sigmaMm,
		Note:     note,
		Eval: func(s *Scene) (float64, error) {
			return s.Point(ptA).DistanceTo(s.Point(ptB)) + surfaceOffsetMm, nil
		},
	})
}

// ObserveDelta records a signed coordinate difference along axis:
//
//	predicted = (ptB_axis − ptA_axis) + offsetMm
func (m *Model) ObserveDelta(id string, axis Axis, ptA, ptB string, measuredMm, sigmaMm, offsetMm float64, note string) {
	m.AddObservation(Observation{
		ID:       id,
		Measured: measuredMm,
		Sigma:    sigmaMm,
		Note:     note,
		Eval: func(s *Scene) (float64, error) {
			return pointCoord(s.Point(ptB), axis) - pointCoord(s.Point(ptA), axis) + offsetMm, nil
		},
	})
}

// ObservePlaneDist records a perpendicular distance from a 3D reference plane
// (such as a plumb glass window or workshop board) to ptName:
//
//	predicted = plane.SignedDistance(pt) + surfaceAndWarpOffsetMm
func (m *Model) ObservePlaneDist(id, planeName, ptName string, measuredMm, sigmaMm, surfaceAndWarpOffsetMm float64, note string) {
	m.AddObservation(Observation{
		ID:       id,
		Measured: measuredMm,
		Sigma:    sigmaMm,
		Note:     note,
		Eval: func(s *Scene) (float64, error) {
			return s.Plane(planeName).SignedDistance(s.Point(ptName)) + surfaceAndWarpOffsetMm, nil
		},
	})
}

// ObserveAftTubeAngle records an XY-plane tube angle (in degrees, clockwise
// from −X toward +Y, matching HTA and STA conventions) from bottomPt to topPt.
func (m *Model) ObserveAftTubeAngle(id, bottomPt, topPt string, measuredDeg, sigmaDeg float64, note string) {
	m.AddObservation(Observation{
		ID:       id,
		Measured: measuredDeg,
		Sigma:    sigmaDeg,
		IsAngle:  true,
		Note:     note,
		Eval: func(s *Scene) (float64, error) {
			v := s.Point(topPt).Sub(s.Point(bottomPt))
			return float64(AftTubeAngleXY3(v)), nil
		},
	})
}

// ObserveHeadingXY records a 2D XY-plane heading angle (0° along +X, +90° along
// +Y, CCW positive, such as saddle rail pitch rising forward) from fromPt to toPt.
func (m *Model) ObserveHeadingXY(id, fromPt, toPt string, measuredDeg, sigmaDeg float64, note string) {
	m.AddObservation(Observation{
		ID:       id,
		Measured: measuredDeg,
		Sigma:    sigmaDeg,
		IsAngle:  true,
		Note:     note,
		Eval: func(s *Scene) (float64, error) {
			v := s.Point(toPt).Sub(s.Point(fromPt))
			return float64(HeadingXY3(v)), nil
		},
	})
}

// ObserveElevation3D records a 3D inclination angle relative to horizontal XZ
// along the straight line from fromPt to toPt.
func (m *Model) ObserveElevation3D(id, fromPt, toPt string, measuredDeg, sigmaDeg float64, note string) {
	m.AddObservation(Observation{
		ID:       id,
		Measured: measuredDeg,
		Sigma:    sigmaDeg,
		IsAngle:  true,
		Note:     note,
		Eval: func(s *Scene) (float64, error) {
			v := s.Point(toPt).Sub(s.Point(fromPt))
			return float64(ElevationDeg3(v)), nil
		},
	})
}

// ObserveAngle3D records the interior 3D angle at vertexPt between ptA and ptB.
func (m *Model) ObserveAngle3D(id, ptA, vertexPt, ptB string, measuredDeg, sigmaDeg float64, note string) {
	m.AddObservation(Observation{
		ID:       id,
		Measured: measuredDeg,
		Sigma:    sigmaDeg,
		IsAngle:  true,
		Note:     note,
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
func (m *Model) ObserveParam(id, paramName string, measured, sigma float64, isAngle bool, note string) {
	m.AddObservation(Observation{
		ID:       id,
		Measured: measured,
		Sigma:    sigma,
		IsAngle:  isAngle,
		Note:     note,
		Eval: func(s *Scene) (float64, error) {
			return s.Param(paramName), nil
		},
	})
}

// AddOutput registers a named derived quantity for value, uncertainty, and
// error-budget reporting.
func (m *Model) AddOutput(name, unit string, fn func(s *Scene) (float64, error)) {
	m.outputs = append(m.outputs, OutputSpec{Name: name, Unit: unit, Eval: fn})
}

// OutputPointXY registers "<prefix>.x" and "<prefix>.y" (in mm) for ptName.
func (m *Model) OutputPointXY(prefix, ptName string) {
	m.AddOutput(prefix+".x", "mm", func(s *Scene) (float64, error) {
		return s.Point(ptName).X(), nil
	})
	m.AddOutput(prefix+".y", "mm", func(s *Scene) (float64, error) {
		return s.Point(ptName).Y(), nil
	})
}

// OutputDist registers a 3D Euclidean distance output in mm.
func (m *Model) OutputDist(name, ptA, ptB string) {
	m.AddOutput(name, "mm", func(s *Scene) (float64, error) {
		return s.Point(ptA).DistanceTo(s.Point(ptB)), nil
	})
}

// OutputDelta registers a signed axis delta output (ptB − ptA) in mm.
func (m *Model) OutputDelta(name string, axis Axis, ptA, ptB string) {
	m.AddOutput(name, "mm", func(s *Scene) (float64, error) {
		return pointCoord(s.Point(ptB), axis) - pointCoord(s.Point(ptA), axis), nil
	})
}

// OutputAftTubeAngle registers an aft-leaning XY tube angle output in deg.
func (m *Model) OutputAftTubeAngle(name, bottomPt, topPt string) {
	m.AddOutput(name, "deg", func(s *Scene) (float64, error) {
		return float64(AftTubeAngleXY3(s.Point(topPt).Sub(s.Point(bottomPt)))), nil
	})
}

// OutputParam registers a scalar parameter as a reported output.
func (m *Model) OutputParam(name, unit, paramName string) {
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
	sc := &Scene{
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
		sc.points[p.name] = NewPoint3(coords[0], coords[1], coords[2])
	}
	for _, pm := range m.params {
		val := pm.initial
		if pm.varIdx >= 0 {
			val = x[pm.varIdx]
		}
		sc.params[pm.name] = val
	}
	for _, pl := range m.planes {
		off := sc.Param(pl.offsetParm)
		a := pose.Deg(sc.Param(pl.angleAParm))
		b := pose.Deg(sc.Param(pl.angleBParm))
		switch pl.kind {
		case planePlusX:
			sc.planes[pl.name] = PlaneFacingPlusX(off, a, b)
		case planePlusY:
			sc.planes[pl.name] = PlaneFacingPlusY(off, a, b)
		default:
			return nil, fmt.Errorf("survey: invalid plane kind %d", pl.kind)
		}
	}
	for _, dp := range m.derivedPoints {
		pt, err := dp.eval(sc)
		if err != nil {
			return nil, err
		}
		sc.points[dp.name] = pt
	}
	return sc, nil
}
