// Decode fork geometry and resolve the variants that use the settled Fenrir length.

package catalog

import (
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/matta/bikegeo/data"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/parts"
)

const forksFile = "forks.toml"

type forkFile struct {
	Forks []struct {
		ID           string                `toml:"id"`
		Name         string                `toml:"name"`
		Source       string                `toml:"source"`
		Travel       parts.ForkTravel      `toml:"travel_mm"`
		Steerer      parts.PhysicalSteerer `toml:"steerer"`
		RigidClass   RigidClass            `toml:"rigid_class"`
		FrameMaker   string                `toml:"frame_maker"`
		SeatedSagPct float64               `toml:"seated_sag_pct"`
		Variants     []struct {
			StaticA2cMm      *float64 `toml:"static_a2c_mm"`
			FenrirA2cDeltaMm *float64 `toml:"fenrir_a2c_delta_mm"`
			RakeMm           *float64 `toml:"rake_mm"`
		} `toml:"variants"`
	} `toml:"forks"`
}

type forkInventory struct {
	ordered []Fork
	byID    map[string]Fork
}

var loadForks = sync.OnceValues(func() (forkInventory, error) {
	files := data.Files()
	sources, err := datafile.ReadSources(files)
	if err != nil {
		return forkInventory{}, err
	}
	fenrirA2cMm, err := measurements.FenrirRestingForkA2cMm()
	if err != nil {
		return forkInventory{}, err
	}
	return readForks(files, sources, fenrirA2cMm)
})

func readForks(files fs.FS, sources datafile.Sources, fenrirA2cMm float64) (forkInventory, error) {
	var record forkFile
	if err := datafile.Read(files, forksFile, &record); err != nil {
		return forkInventory{}, err
	}
	if len(record.Forks) == 0 {
		return forkInventory{}, forkFileError("forks", "need at least one fork")
	}
	inventory := forkInventory{byID: make(map[string]Fork, len(record.Forks))}
	for index, row := range record.Forks {
		field := fmt.Sprintf("forks[%d]", index)
		if row.ID == "" || row.ID != strings.TrimSpace(row.ID) || inventory.byID[row.ID].ID != "" {
			return forkInventory{}, forkFileError(field+".id", "missing, padded, or duplicate fork ID %q", row.ID)
		}
		if reservedForkID(row.ID) {
			return forkInventory{}, forkFileError(field+".id", "fork ID %q is a reserved query selector", row.ID)
		}
		if strings.TrimSpace(row.Name) == "" {
			return forkInventory{}, forkFileError(field+".name", "missing fork name")
		}
		if sources[row.Source] == "" {
			return forkInventory{}, forkFileError(field+".source", "unknown source %q", row.Source)
		}
		if !row.Travel.Valid() {
			return forkInventory{}, forkFileError(field+".travel_mm", "unsupported fork travel %d", row.Travel)
		}
		if !row.Steerer.Valid() {
			return forkInventory{}, forkFileError(field+".steerer", "unknown fork steerer %q", row.Steerer)
		}
		if row.Travel.IsSuspension() {
			if row.RigidClass != RigidClassNone {
				return forkInventory{}, forkFileError(field+".rigid_class", "a suspension fork has no rigid class")
			}
		} else if !validRigidClass(row.RigidClass) {
			return forkInventory{}, forkFileError(field+".rigid_class", "unknown rigid class %q", row.RigidClass)
		}
		if len(row.Variants) == 0 {
			return forkInventory{}, forkFileError(field+".variants", "need at least one fork variant")
		}
		fork := Fork{
			ID: row.ID, Name: row.Name, Travel: row.Travel, Steerer: row.Steerer,
			RigidClass: row.RigidClass, FrameMaker: row.FrameMaker, SeatedSagPctOverride: row.SeatedSagPct,
		}
		for variantIndex, raw := range row.Variants {
			key := fmt.Sprintf("%s.variants[%d]", field, variantIndex)
			if (raw.StaticA2cMm == nil) == (raw.FenrirA2cDeltaMm == nil) {
				return forkInventory{}, forkFileError(key, "give either static_a2c_mm or fenrir_a2c_delta_mm")
			}
			if raw.RakeMm == nil {
				return forkInventory{}, forkFileError(key+".rake_mm", "missing fork rake")
			}
			var a2c float64
			if raw.StaticA2cMm != nil {
				a2c = *raw.StaticA2cMm
			} else {
				a2c = fenrirA2cMm + *raw.FenrirA2cDeltaMm
			}
			option := ForkOption{Fork: fork, Variant: ForkVariant{StaticA2cMm: a2c, RakeMm: *raw.RakeMm}}
			if _, err := option.PhysicalFork(fork.EffectiveSeatedSagPct()); err != nil {
				return forkInventory{}, &datafile.Error{File: forksFile, Field: key, Err: err}
			}
			if slices.Contains(fork.Variants, option.Variant) {
				return forkInventory{}, forkFileError(key, "duplicate fork variant")
			}
			fork.Variants = append(fork.Variants, option.Variant)
		}
		inventory.ordered = append(inventory.ordered, fork)
		inventory.byID[fork.ID] = fork
	}
	identities := make(map[string]string, len(inventory.byID))
	for id := range inventory.byID {
		identities[id] = id
	}
	for forkIndex, fork := range inventory.ordered {
		for variantIndex, variant := range fork.Variants {
			id := fork.VariantID(variant)
			if previous, ok := identities[id]; ok && previous != fork.ID {
				return forkInventory{}, forkFileError(fmt.Sprintf("forks[%d].variants[%d]", forkIndex, variantIndex),
					"variant ID %q conflicts with fork %q", id, previous)
			}
			identities[id] = fork.ID
		}
	}
	return inventory, nil
}

func reservedForkID(id string) bool {
	switch id {
	case BasisForkID, "all", "rigid", "suspension":
		return true
	default:
		travel, err := strconv.Atoi(id)
		return err == nil && strconv.Itoa(travel) == id && parts.ForkTravel(travel).IsSuspension()
	}
}

func forkFileError(field, format string, args ...any) error {
	return &datafile.Error{File: forksFile, Field: field, Err: fmt.Errorf(format, args...)}
}

func validRigidClass(class RigidClass) bool {
	switch class {
	case RigidClass440, RigidClass470, RigidClass485, RigidClass495:
		return true
	case RigidClassNone:
		return false
	default:
		return false
	}
}

func forks() forkInventory {
	inventory, err := loadForks()
	if err != nil {
		panic(err)
	}
	return inventory
}

func cloneFork(fork Fork) Fork {
	fork.Variants = slices.Clone(fork.Variants)
	return fork
}

// Forks returns the fork models in catalog order.
func Forks() []Fork {
	inventory := forks().ordered
	result := make([]Fork, len(inventory))
	for index, fork := range inventory {
		result[index] = cloneFork(fork)
	}
	return result
}
