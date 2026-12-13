// Catalog stem geometry and the default front-cockpit settings.

package catalog

import (
	"cmp"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"sync"

	"github.com/matta/bikegeo/data"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/fit"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

const stemsFile = "stems.toml"

type stemFile struct {
	ManualClampHeight datafile.Dimension `toml:"manual_clamp_height_mm"`
	Families          []struct {
		Source      string             `toml:"source"`
		ClampHeight datafile.Dimension `toml:"clamp_height_mm"`
		Stems       []struct {
			ID       string    `toml:"id"`
			LengthMm float64   `toml:"length_mm"`
			AngleDeg *pose.Deg `toml:"angle_deg"`
		} `toml:"stems"`
	} `toml:"families"`
}

type stemInventory struct {
	options               []fit.StemOption
	byID                  map[string]fit.StemOption
	assumptions           map[string]datafile.Assumption
	manualClampHeightMm   float64
	manualClampAssumption datafile.Assumption
}

var loadStems = sync.OnceValues(func() (stemInventory, error) {
	files := data.Files()
	sources, err := datafile.ReadSources(files)
	if err != nil {
		return stemInventory{}, err
	}
	return readStems(files, sources)
})

func readStems(files fs.FS, sources datafile.Sources) (stemInventory, error) {
	var schema stemFile
	if err := datafile.Read(files, stemsFile, &schema); err != nil {
		return stemInventory{}, err
	}
	if len(schema.Families) == 0 {
		return stemInventory{}, stemFieldError("families", "need at least one stem family")
	}
	height, assumption, err := schema.ManualClampHeight.Resolve(sources, "", stemsFile, "manual_clamp_height_mm")
	if err != nil {
		return stemInventory{}, err
	}
	if _, err := parts.NewStem(height, DefaultStemLengthMm, DefaultStemAngleDeg); err != nil {
		return stemInventory{}, &datafile.Error{File: stemsFile, Field: "manual_clamp_height_mm", Err: err}
	}
	assumption.PartID = "manual-stem"
	assumption.Field = "clamp_height_mm"
	inventory := stemInventory{
		byID:                  make(map[string]fit.StemOption),
		assumptions:           make(map[string]datafile.Assumption),
		manualClampHeightMm:   height,
		manualClampAssumption: assumption,
	}
	for familyIndex, family := range schema.Families {
		field := fmt.Sprintf("families[%d]", familyIndex)
		if sources[family.Source] == "" {
			return stemInventory{}, stemFieldError(field+".source", fmt.Sprintf("unknown source %q", family.Source))
		}
		height, assumption, err := family.ClampHeight.Resolve(sources, family.Source, stemsFile, field+".clamp_height_mm")
		if err != nil {
			return stemInventory{}, err
		}
		if len(family.Stems) == 0 {
			return stemInventory{}, stemFieldError(field+".stems", "need at least one stem")
		}
		for index, stem := range family.Stems {
			field := fmt.Sprintf("%s.stems[%d]", field, index)
			if stem.ID == "" || stem.ID != strings.TrimSpace(stem.ID) {
				return stemInventory{}, stemFieldError(field+".id", "stem ID must be non-empty and have no surrounding whitespace")
			}
			if _, exists := inventory.byID[stem.ID]; exists {
				return stemInventory{}, stemFieldError(field+".id", fmt.Sprintf("duplicate stem ID %q", stem.ID))
			}
			if stem.AngleDeg == nil {
				return stemInventory{}, stemFieldError(field+".angle_deg", "missing stem angle")
			}
			part, err := parts.NewStem(height, stem.LengthMm, *stem.AngleDeg)
			if err != nil {
				return stemInventory{}, &datafile.Error{File: stemsFile, Field: field, Err: err}
			}
			option := fit.StemOption{ID: stem.ID, Part: part}
			inventory.options = append(inventory.options, option)
			inventory.byID[stem.ID] = option
			if assumption.Note != "" {
				input := assumption
				input.PartID = stem.ID
				input.Field = "clamp_height_mm"
				inventory.assumptions[stem.ID] = input
			}
		}
	}
	slices.SortFunc(inventory.options, func(left, right fit.StemOption) int {
		return cmp.Or(
			cmp.Compare(left.Part.LengthMm(), right.Part.LengthMm()),
			cmp.Compare(left.Part.AngleDeg(), right.Part.AngleDeg()),
			cmp.Compare(left.ID, right.ID),
		)
	})
	return inventory, nil
}

func stemFieldError(field, message string) error {
	return &datafile.Error{File: stemsFile, Field: field, Err: fmt.Errorf("%s", message)}
}

func stems() stemInventory {
	inventory, err := loadStems()
	if err != nil {
		panic(err)
	}
	return inventory
}

// StemOptions returns the concrete catalog stems, sorted by length, signed
// angle, and ID. Editing the returned slice cannot change the inventory.
func StemOptions() []fit.StemOption {
	return slices.Clone(stems().options)
}

// StemByID returns the catalog stem with the exact ID.
func StemByID(id string) (fit.StemOption, bool) {
	stem, ok := stems().byID[id]
	return stem, ok
}

// StemAssumptions reports the assumptions in the dimensions used to place
// id. An empty ID uses the representative clamp for the legacy manual stem.
func StemAssumptions(id string) []datafile.Assumption {
	if id == "" {
		if input := stems().manualClampAssumption; input.Note != "" {
			return []datafile.Assumption{input}
		}
		return nil
	}
	if input, ok := stems().assumptions[id]; ok {
		return []datafile.Assumption{input}
	}
	return nil
}

// DefaultStemClampHeightMm returns the representative clamp height for
// manual stem dimensions.
func DefaultStemClampHeightMm() float64 {
	return stems().manualClampHeightMm
}

// SpacerStepMm enumerates the 1 mm increments available on real steerer
// spacers. The manual stem and spacer defaults are illustrative.
const (
	SpacerStepMm        = 1.0
	DefaultSpacersMm    = 20.0
	DefaultStemLengthMm = 60.0
	DefaultStemAngleDeg = pose.Deg(-6.0)
)
