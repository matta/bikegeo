// Survey definitions give workshop objects stable identifiers and physical meanings.

package survey

import (
	"fmt"
	"maps"
	"strings"
)

// Definition is the stable public ID and workshop meaning of a survey quantity.
type Definition struct{ id, description string }

func NewDefinition(id, description string) Definition { return Definition{id, description} }
func (d Definition) String() string                   { return d.ID() }
func (d Definition) ID() string                       { return d.id }
func (d Definition) Description() string              { return d.description }

// PointRef identifies a landmark independently of its current coordinates.
type PointRef struct{ Definition }

// ParamRef identifies a scalar used by the workshop model.
type ParamRef struct{ Definition }

// PlaneRef identifies a reference surface independently of its solved position.
type PlaneRef struct{ Definition }

func NewPointRef(id, description string) PointRef { return PointRef{NewDefinition(id, description)} }
func NewParamRef(id, description string) ParamRef { return ParamRef{NewDefinition(id, description)} }
func NewPlaneRef(id, description string) PlaneRef { return PlaneRef{NewDefinition(id, description)} }

func (m *Model) register(d Definition) bool {
	if m.err != nil {
		return false
	}
	if strings.TrimSpace(d.ID()) == "" || strings.TrimSpace(d.Description()) == "" {
		m.err = fmt.Errorf("invalid survey definition %q: ID and description are required", d.ID())
		return false
	}
	if _, ok := m.definitions[d.ID()]; ok {
		m.err = fmt.Errorf("duplicate survey ID %q", d.ID())
		return false
	}
	m.definitions[d.ID()] = d
	return true
}

// PointByName looks up a registered landmark by its public ID.
func (m *Model) PointByName(id string) (PointRef, bool) {
	point, ok := m.pointNames[id]
	return point, ok
}

type lookupError struct{ error }

func coordinate(d Definition, axis string) Definition {
	var prefix string
	switch axis {
	case "x":
		prefix = "Horizontal offset from the bottom bracket to the "
	case "y":
		prefix = "Vertical offset from the bottom bracket to the "
	case "z":
		prefix = "Sideways offset from the bicycle centerline to the "
	}
	return NewDefinition(d.ID()+"."+axis, prefix+strings.TrimSuffix(d.Description(), ".")+".")
}

func (m *Model) reportDefinitions() (map[string]Definition, error) {
	// Validate shared public IDs, including generated coordinates and cited readings.
	known := maps.Clone(m.definitions)
	checkDefinition := func(d Definition) error {
		if strings.TrimSpace(d.ID()) == "" || strings.TrimSpace(d.Description()) == "" {
			return fmt.Errorf("invalid survey definition %q", d.ID())
		}
		if prior, ok := known[d.ID()]; ok && prior != d {
			return fmt.Errorf("conflicting definitions for %q", d.ID())
		}
		known[d.ID()] = d
		return nil
	}
	for _, d := range m.coordinates {
		if err := checkDefinition(d); err != nil {
			return nil, err
		}
	}
	for _, obs := range m.observations {
		for _, d := range obs.References {
			if err := checkDefinition(d); err != nil {
				return nil, err
			}
		}
	}
	return known, nil
}
