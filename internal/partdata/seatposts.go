// Decode rigid and linkage seatposts from one catalog file.

package partdata

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"sync"

	"github.com/matta/bikegeo/data"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/parts"
)

const seatpostsFile = "seatposts.toml"

type seatpostFile struct {
	Seatposts []struct {
		ID                string              `toml:"id"`
		Name              string              `toml:"name"`
		Source            string              `toml:"source"`
		Kind              string              `toml:"kind"`
		TotalLengthMm     float64             `toml:"total_length_mm"`
		MinInsertionMm    float64             `toml:"min_insertion_mm"`
		MaxInsertionMm    datafile.Dimension  `toml:"max_insertion_mm"`
		SetbackMm         *float64            `toml:"setback_mm"`
		RailClampLengthMm datafile.Dimension  `toml:"rail_clamp_length_mm"`
		SagAlongShaftMm   *datafile.Dimension `toml:"sag_along_shaft_mm"`
		SagRearwardMm     *datafile.Dimension `toml:"sag_rearward_mm"`
	} `toml:"seatposts"`
}

// Seatpost associates a catalog identity and source assumptions with a
// validated physical seatpost.
type Seatpost struct {
	ID, Name    string
	Part        parts.Seatpost
	Assumptions []datafile.Assumption
}

var loadSeatposts = sync.OnceValues(func() ([]Seatpost, error) {
	files := data.Files()
	sources, err := datafile.ReadSources(files)
	if err != nil {
		return nil, err
	}
	return readSeatposts(files, sources)
})

// Seatposts returns the embedded models with independently owned slices.
func Seatposts() ([]Seatpost, error) {
	posts, err := loadSeatposts()
	if err != nil {
		return nil, err
	}
	result := slices.Clone(posts)
	for i := range result {
		result[i].Assumptions = slices.Clone(result[i].Assumptions)
	}
	return result, nil
}

// SeatpostByID finds an embedded model by its ID.
func SeatpostByID(id string) (Seatpost, bool, error) {
	posts, err := loadSeatposts()
	if err != nil {
		return Seatpost{}, false, err
	}
	for _, post := range posts {
		if post.ID == id {
			post.Assumptions = slices.Clone(post.Assumptions)
			return post, true, nil
		}
	}
	return Seatpost{}, false, nil
}

func readSeatposts(files fs.FS, sources datafile.Sources) ([]Seatpost, error) {
	var schema seatpostFile
	if err := datafile.Read(files, seatpostsFile, &schema); err != nil {
		return nil, err
	}
	if len(schema.Seatposts) == 0 {
		return nil, seatpostError("seatposts", "need at least one seatpost")
	}
	postIDs := make(map[string]bool, len(schema.Seatposts))
	posts := make([]Seatpost, 0, len(schema.Seatposts))
	for index, row := range schema.Seatposts {
		field := fmt.Sprintf("seatposts[%d]", index)
		if row.ID == "" || row.ID != strings.TrimSpace(row.ID) || postIDs[row.ID] {
			return nil, seatpostError(field+".id", "missing, padded, or duplicate seatpost ID")
		}
		postIDs[row.ID] = true
		if strings.TrimSpace(row.Name) == "" || sources[row.Source] == "" {
			return nil, seatpostError(field, "seatpost needs a name and known source")
		}
		if row.SetbackMm == nil {
			return nil, seatpostError(field+".setback_mm", "missing setback")
		}
		post := Seatpost{ID: row.ID, Name: row.Name}
		dimension := func(key string, dim datafile.Dimension) (float64, error) {
			value, assumption, err := dim.Resolve(sources, row.Source, seatpostsFile, field+"."+key)
			if err != nil {
				return 0, err
			}
			if assumption.Note != "" {
				assumption.PartID, assumption.Field = row.ID, key
				post.Assumptions = append(post.Assumptions, assumption)
			}
			return value, nil
		}
		maxInsertion, err := dimension("max_insertion_mm", row.MaxInsertionMm)
		if err != nil {
			return nil, err
		}
		clampLength, err := dimension("rail_clamp_length_mm", row.RailClampLengthMm)
		if err != nil {
			return nil, err
		}
		switch row.Kind {
		case "rigid":
			if row.SagAlongShaftMm != nil || row.SagRearwardMm != nil {
				return nil, seatpostError(field, "a rigid post has no linkage displacement")
			}
			post.Part, err = parts.NewRigidPost(row.TotalLengthMm, row.MinInsertionMm, maxInsertion, *row.SetbackMm, clampLength)
		case "linkage":
			if row.SagAlongShaftMm == nil || row.SagRearwardMm == nil {
				return nil, seatpostError(field, "a linkage post needs both displacement components")
			}
			alongShaft, err := dimension("sag_along_shaft_mm", *row.SagAlongShaftMm)
			if err != nil {
				return nil, err
			}
			rearward, err := dimension("sag_rearward_mm", *row.SagRearwardMm)
			if err != nil {
				return nil, err
			}
			linkage, err := parts.NewLinkagePost(row.TotalLengthMm, row.MinInsertionMm, maxInsertion, *row.SetbackMm, clampLength, alongShaft, rearward)
			if err != nil {
				return nil, &datafile.Error{File: seatpostsFile, Field: field, Err: err}
			}
			post.Part = linkage
		default:
			return nil, seatpostError(field+".kind", "seatpost kind must be rigid or linkage")
		}
		if err != nil {
			return nil, &datafile.Error{File: seatpostsFile, Field: field, Err: err}
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func seatpostError(field, message string) error {
	return &datafile.Error{File: seatpostsFile, Field: field, Err: fmt.Errorf("%s", message)}
}
