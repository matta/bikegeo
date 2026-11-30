// Declarative JSON survey schema loader for standalone ad-hoc 3D models.

package survey

import (
	"encoding/json"
	"fmt"
	"slices"
)

// JSONPoint describes a 3D point in a declarative JSON survey file.
type JSONPoint struct {
	X         float64  `json:"x"`
	Y         float64  `json:"y"`
	Z         float64  `json:"z"`
	Fixed     []string `json:"fixed,omitempty"`
	Touchable *bool    `json:"touchable,omitempty"`
}

// JSONConstraint describes a structural constraint ("collinear", "offset", "mirror_z").
type JSONConstraint struct {
	ID     string   `json:"id"`
	Type   string   `json:"type"`
	Points []string `json:"points,omitempty"`
	From   string   `json:"from,omitempty"`
	To     string   `json:"to,omitempty"`
	A      string   `json:"a,omitempty"`
	B      string   `json:"b,omitempty"`
	DX     *float64 `json:"dx,omitempty"`
	DY     *float64 `json:"dy,omitempty"`
	DZ     *float64 `json:"dz,omitempty"`
	Sigma  float64  `json:"sigma,omitempty"`
}

// JSONMeasurement describes one physical observation in a JSON survey file.
type JSONMeasurement struct {
	ID       string  `json:"id"`
	Type     string  `json:"type"`
	A        string  `json:"a,omitempty"`
	Vertex   string  `json:"vertex,omitempty"`
	B        string  `json:"b,omitempty"`
	Plane    string  `json:"plane,omitempty"`
	Param    string  `json:"param,omitempty"`
	Val      float64 `json:"val"`
	Sigma    float64 `json:"sigma"`
	Offset   float64 `json:"offset,omitempty"`
	Disabled bool    `json:"disabled,omitempty"`
	Note     string  `json:"note,omitempty"`
}

// JSONOutput describes one derived scalar output in a JSON survey file.
type JSONOutput struct {
	Type  string `json:"type"`
	A     string `json:"a,omitempty"`
	B     string `json:"b,omitempty"`
	Param string `json:"param,omitempty"`
	Unit  string `json:"unit,omitempty"`
}

// JSONSchema is the top-level declarative JSON format accepted by ParseJSONModel.
type JSONSchema struct {
	Name         string                `json:"name,omitempty"`
	Points       map[string]JSONPoint  `json:"points"`
	PointOrder   []string              `json:"point_order,omitempty"`
	Params       map[string]float64    `json:"params,omitempty"`
	FixedParams  []string              `json:"fixed_params,omitempty"`
	Constraints  []JSONConstraint      `json:"constraints,omitempty"`
	Measurements []JSONMeasurement     `json:"measurements,omitempty"`
	Outputs      map[string]JSONOutput `json:"outputs,omitempty"`
	OutputOrder  []string              `json:"output_order,omitempty"`
}

// ParseJSONModel compiles raw JSON bytes into a runnable 3D survey Model.
func ParseJSONModel(defaultName string, raw []byte) (*Model, error) {
	var cfg JSONSchema
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("invalid JSON survey: %w", err)
	}
	if len(cfg.Points) == 0 {
		return nil, fmt.Errorf("schema error: 'points' section is required and non-empty")
	}
	name := cfg.Name
	if name == "" {
		name = defaultName
	}
	m := NewModel(name)

	ptNames := cfg.PointOrder
	if len(ptNames) == 0 {
		ptNames = make([]string, 0, len(cfg.Points))
		for k := range cfg.Points {
			ptNames = append(ptNames, k)
		}
		slices.Sort(ptNames)
	}
	for _, pname := range ptNames {
		p, ok := cfg.Points[pname]
		if !ok {
			return nil, fmt.Errorf("unknown point %q in point_order", pname)
		}
		touch := true
		if p.Touchable != nil {
			touch = *p.Touchable
		}
		opts := PointOpts{
			FixX:      slices.Contains(p.Fixed, "x"),
			FixY:      slices.Contains(p.Fixed, "y"),
			FixZ:      slices.Contains(p.Fixed, "z"),
			Touchable: touch,
		}
		m.AddPoint(pname, p.X, p.Y, p.Z, opts)
	}

	paramNames := make([]string, 0, len(cfg.Params))
	for k := range cfg.Params {
		paramNames = append(paramNames, k)
	}
	slices.Sort(paramNames)
	for _, pm := range paramNames {
		m.AddParam(pm, cfg.Params[pm], slices.Contains(cfg.FixedParams, pm))
	}

	for idx, c := range cfg.Constraints {
		cid := c.ID
		if cid == "" {
			cid = fmt.Sprintf("c%d", idx+1)
		}
		switch c.Type {
		case "collinear":
			if len(c.Points) < 3 {
				return nil, fmt.Errorf("constraint %q: collinear requires >= 3 points", cid)
			}
			m.AddCollinearConstraint(cid, c.Sigma, c.Points...)
		case "offset":
			m.AddOffsetConstraint(cid, c.From, c.To, c.DX, c.DY, c.DZ, c.Sigma)
		case "mirror_z":
			m.AddMirrorZConstraint(cid, c.A, c.B, c.Sigma)
		default:
			return nil, fmt.Errorf("constraint %q: unsupported type %q", cid, c.Type)
		}
	}

	for idx, ms := range cfg.Measurements {
		mid := ms.ID
		if mid == "" {
			mid = fmt.Sprintf("m%d", idx+1)
		}
		if ms.Sigma <= 0 {
			return nil, fmt.Errorf("measurement %q: sigma must be > 0", mid)
		}
		before := len(m.observations)
		switch ms.Type {
		case "dist":
			m.ObserveDist(mid, ms.A, ms.B, ms.Val, ms.Sigma, ms.Offset, ms.Note)
		case "dx":
			m.ObserveDelta(mid, AxisX, ms.A, ms.B, ms.Val, ms.Sigma, ms.Offset, ms.Note)
		case "dy":
			m.ObserveDelta(mid, AxisY, ms.A, ms.B, ms.Val, ms.Sigma, ms.Offset, ms.Note)
		case "dz":
			m.ObserveDelta(mid, AxisZ, ms.A, ms.B, ms.Val, ms.Sigma, ms.Offset, ms.Note)
		case "angle_horiz":
			m.ObserveAftTubeAngle(mid, ms.A, ms.B, ms.Val, ms.Sigma, ms.Note)
		case "heading_xy":
			m.ObserveHeadingXY(mid, ms.A, ms.B, ms.Val, ms.Sigma, ms.Note)
		case "elevation_3d":
			m.ObserveElevation3D(mid, ms.A, ms.B, ms.Val, ms.Sigma, ms.Note)
		case "angle_3d":
			m.ObserveAngle3D(mid, ms.A, ms.Vertex, ms.B, ms.Val, ms.Sigma, ms.Note)
		case "param":
			m.ObserveParam(mid, ms.Param, ms.Val, ms.Sigma, false, ms.Note)
		default:
			return nil, fmt.Errorf("measurement %q: unsupported type %q", mid, ms.Type)
		}
		if ms.Disabled && len(m.observations) > before {
			m.observations[len(m.observations)-1].Disabled = true
		}
	}

	outNames := cfg.OutputOrder
	if len(outNames) == 0 {
		outNames = make([]string, 0, len(cfg.Outputs))
		for k := range cfg.Outputs {
			outNames = append(outNames, k)
		}
		slices.Sort(outNames)
	}
	for _, oname := range outNames {
		o, ok := cfg.Outputs[oname]
		if !ok {
			return nil, fmt.Errorf("unknown output %q in output_order", oname)
		}
		switch o.Type {
		case "dist":
			m.OutputDist(oname, o.A, o.B)
		case "dx":
			m.OutputDelta(oname, AxisX, o.A, o.B)
		case "dy":
			m.OutputDelta(oname, AxisY, o.A, o.B)
		case "dz":
			m.OutputDelta(oname, AxisZ, o.A, o.B)
		case "angle_horiz":
			m.OutputAftTubeAngle(oname, o.A, o.B)
		case "param":
			m.OutputParam(oname, o.Unit, o.Param)
		default:
			return nil, fmt.Errorf("output %q: unsupported type %q", oname, o.Type)
		}
	}
	return m, nil
}
