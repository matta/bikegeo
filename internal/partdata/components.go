// Shared equipment records used by the catalog and measurement transfer.
package partdata

import (
	"fmt"
	"io/fs"
	"math"
	"strings"
	"sync"

	"github.com/matta/bikegeo/data"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

const componentsFile = "components.toml"

type identity struct {
	ID     string `toml:"id"`
	Name   string `toml:"name"`
	Source string `toml:"source"`
}

type componentFile struct {
	Wheel struct {
		Source   string             `toml:"source"`
		Label    string             `toml:"label"`
		RadiusMm datafile.Dimension `toml:"radius_mm"`
	} `toml:"wheel"`
	UpperHeadset struct {
		Source  string             `toml:"source"`
		StackMm datafile.Dimension `toml:"stack_mm"`
	} `toml:"upper_headset"`
	Handlebar identity `toml:"handlebar"`
	Saddle    struct {
		ID                     string             `toml:"id"`
		Name                   string             `toml:"name"`
		Source                 string             `toml:"source"`
		RailCenterToBrpMm      float64            `toml:"rail_center_to_brp_mm"`
		RailCenterToSitBonesMm float64            `toml:"rail_center_to_sit_bones_mm"`
		RailToBrpHeightMm      float64            `toml:"rail_to_brp_height_mm"`
		SitBonesElevationMm    float64            `toml:"sit_bones_elevation_mm"`
		RailLengthMm           float64            `toml:"rail_length_mm"`
		NoseXMm                float64            `toml:"nose_x_mm"`
		TailXMm                float64            `toml:"tail_x_mm"`
		LevelRailPitchDeg      datafile.Dimension `toml:"level_rail_pitch_deg"`
	} `toml:"saddle"`
	LowerCups []struct {
		Standard parts.LowerCupStandard `toml:"standard"`
		Source   string                 `toml:"source"`
		StackMm  datafile.Dimension     `toml:"stack_mm"`
	} `toml:"lower_cups"`
}

// Equipment holds the resolved common equipment. The handlebar's geometry
// comes from the workshop session and is paired with its identity by catalog.
type Equipment struct {
	WheelLabel           string
	WheelRadiusMm        float64
	UpperStackMm         float64
	SaddleID, SaddleName string
	Saddle               parts.Saddle
	BarID, BarName       string
	lowerCups            map[parts.LowerCupStandard]parts.LowerCupSetup
	assumptions          map[string]datafile.Assumption
}

// LowerCup returns the typical catalog cup for a physical standard.
func (e Equipment) LowerCup(standard parts.LowerCupStandard) (parts.LowerCupSetup, bool) {
	cup, ok := e.lowerCups[standard]
	return cup, ok
}

// Assumption returns the assumption recorded for a component's dimension.
func (e Equipment) Assumption(component string) (datafile.Assumption, bool) {
	assumption, ok := e.assumptions[component]
	return assumption, ok
}

// Components loads and validates the embedded common equipment.
func Components() (Equipment, error) {
	return loadComponents()
}

var loadComponents = sync.OnceValues(func() (Equipment, error) {
	files := data.Files()
	sources, err := datafile.ReadSources(files)
	if err != nil {
		return Equipment{}, err
	}
	return readComponents(files, sources)
})

func readComponents(files fs.FS, sources datafile.Sources) (Equipment, error) {
	var schema componentFile
	if err := datafile.Read(files, componentsFile, &schema,
		"saddle.rail_center_to_brp_mm", "saddle.rail_center_to_sit_bones_mm", "saddle.rail_to_brp_height_mm",
		"saddle.sit_bones_elevation_mm", "saddle.rail_length_mm", "saddle.nose_x_mm", "saddle.tail_x_mm",
	); err != nil {
		return Equipment{}, err
	}
	equipment := Equipment{
		WheelLabel: schema.Wheel.Label,
		BarID:      schema.Handlebar.ID, BarName: schema.Handlebar.Name,
		SaddleID: schema.Saddle.ID, SaddleName: schema.Saddle.Name,
		assumptions: make(map[string]datafile.Assumption),
		lowerCups:   make(map[parts.LowerCupStandard]parts.LowerCupSetup),
	}
	addDimension := func(partID, field, source string, dim datafile.Dimension) (float64, error) {
		value, assumption, err := dim.Resolve(sources, source, componentsFile, partID+"."+field)
		if err != nil {
			return 0, err
		}
		if assumption.Note != "" {
			assumption.PartID, assumption.Field = partID, field
			equipment.assumptions[partID] = assumption
		}
		return value, nil
	}
	radius, err := addDimension("wheel", "radius_mm", schema.Wheel.Source, schema.Wheel.RadiusMm)
	if err != nil {
		return Equipment{}, err
	}
	if !(radius > 0) || math.IsInf(radius, 1) || strings.TrimSpace(schema.Wheel.Label) == "" {
		return Equipment{}, componentError("wheel", "wheel needs a positive finite radius and label")
	}
	equipment.WheelRadiusMm = radius
	stack, err := addDimension("upper_headset", "stack_mm", schema.UpperHeadset.Source, schema.UpperHeadset.StackMm)
	if err != nil {
		return Equipment{}, err
	}
	if !(stack >= 0) || math.IsInf(stack, 1) {
		return Equipment{}, componentError("upper_headset.stack_mm", "stack must be finite and non-negative")
	}
	equipment.UpperStackMm = stack
	for _, part := range []struct {
		field    string
		identity identity
	}{{"handlebar", schema.Handlebar}, {"saddle", identity{ID: schema.Saddle.ID, Name: schema.Saddle.Name, Source: schema.Saddle.Source}}} {
		if part.identity.ID == "" || strings.TrimSpace(part.identity.Name) == "" || sources[part.identity.Source] == "" {
			return Equipment{}, componentError(part.field, "component needs an ID, name, and known source")
		}
	}
	row := schema.Saddle
	pitch, err := addDimension("saddle", "level_rail_pitch_deg", row.Source, row.LevelRailPitchDeg)
	if err != nil {
		return Equipment{}, err
	}
	equipment.Saddle, err = parts.NewSaddle(parts.SaddleDimensions{
		RailCenterToBrpMm: row.RailCenterToBrpMm, RailCenterToSitBonesMm: row.RailCenterToSitBonesMm,
		RailToBrpHeightMm: row.RailToBrpHeightMm, SitBonesElevationMm: row.SitBonesElevationMm,
		RailLengthMm: row.RailLengthMm, NoseXMm: row.NoseXMm, TailXMm: row.TailXMm, LevelRailPitchDeg: pose.Deg(pitch),
	})
	if err != nil {
		return Equipment{}, &datafile.Error{File: componentsFile, Field: "saddle", Err: err}
	}
	for _, row := range schema.LowerCups {
		if _, exists := equipment.lowerCups[row.Standard]; exists || row.Standard == parts.LowerCupBareHeadTube {
			return Equipment{}, componentError("lower_cups.standard", "duplicate or non-physical lower cup")
		}
		stack, err := addDimension(string(row.Standard), "stack_mm", row.Source, row.StackMm)
		if err != nil {
			return Equipment{}, err
		}
		cup := parts.LowerCupSetup{Standard: row.Standard, StackMm: stack}
		if err := cup.Validate(); err != nil {
			return Equipment{}, &datafile.Error{File: componentsFile, Field: "lower_cups", Err: err}
		}
		equipment.lowerCups[row.Standard] = cup
	}
	for _, standard := range []parts.LowerCupStandard{
		parts.LowerCupEC34, parts.LowerCupEC44, parts.LowerCupZS44, parts.LowerCupZS56, parts.LowerCupIS42, parts.LowerCupIS52,
	} {
		if _, ok := equipment.lowerCups[standard]; !ok {
			return Equipment{}, componentError("lower_cups", fmt.Sprintf("missing %s lower cup", standard))
		}
	}
	return equipment, nil
}

func componentError(field, message string) error {
	return &datafile.Error{File: componentsFile, Field: field, Err: fmt.Errorf("%s", message)}
}
