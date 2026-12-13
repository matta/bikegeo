// Decode the published frame charts and resolve frame references into the
// fork inventory before they reach fitting or comparison.

package catalog

import (
	"cmp"
	"fmt"
	"io/fs"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/matta/bikegeo/data"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/parts"
	"github.com/matta/bikegeo/internal/pose"
)

const framesFile = "frames.toml"

type frameFile struct {
	Frames []struct {
		ID              string                 `toml:"id"`
		Manufacturer    string                 `toml:"manufacturer"`
		Model           string                 `toml:"model"`
		Year            int                    `toml:"year"`
		Source          string                 `toml:"source"`
		DefaultSize     string                 `toml:"default_size"`
		LowerBore       parts.LowerBore        `toml:"lower_bore"`
		DefaultLowerCup parts.LowerCupStandard `toml:"default_lower_cup"`
		BasisLowerCup   struct {
			Standard parts.LowerCupStandard `toml:"standard"`
			StackMm  datafile.Dimension     `toml:"stack_mm"`
		} `toml:"basis_lower_cup"`
		MaxChainstayMm   float64        `toml:"max_chainstay_mm"`
		RuledMaxTravelMm float64        `toml:"ruled_max_travel_mm"`
		ListedForks      []string       `toml:"listed_forks"`
		RigidClasses     []RigidClass   `toml:"rigid_classes"`
		ForkLimits       ForkLimits     `toml:"fork_limits"`
		ChartPrecision   ChartPrecision `toml:"chart_precision"`
		BasisFork        struct {
			A2cMm  datafile.Dimension `toml:"a2c_mm"`
			RakeMm datafile.Dimension `toml:"rake_mm"`
		} `toml:"basis_fork"`
		Sizes []publishedSize `toml:"sizes"`
	} `toml:"frames"`
}

// publishedSize is one size's published chart columns.
type publishedSize struct {
	Name               string         `toml:"name"`
	ReachMm            float64        `toml:"reach_mm"`
	StackMm            float64        `toml:"stack_mm"`
	HeadTubeAngleDeg   pose.Deg       `toml:"head_tube_angle_deg"`
	SeatTubeAngleDeg   pose.Deg       `toml:"seat_tube_angle_deg"`
	HeadTubeLengthMm   float64        `toml:"head_tube_length_mm"`
	BbDropMm           *float64       `toml:"bb_drop_mm"`
	ChainstayMm        float64        `toml:"chainstay_mm"`
	SeatTubeLengthMm   float64        `toml:"seat_tube_length_mm"`
	WheelbaseMm        float64        `toml:"wheelbase_mm"`
	MaxPostInsertionMm float64        `toml:"max_post_insertion_mm"`
	Allowance          ChartAllowance `toml:"allowance"`
	// A chart that prints effective top tube instead of reach uses this field
	// for the printed length. The size builder derives its reach from it.
	ReachFromEffectiveTopTubeMm float64 `toml:"effective_top_tube_mm"`
}

var loadFrames = sync.OnceValues(func() ([]Frame, error) {
	files := data.Files()
	sources, err := datafile.ReadSources(files)
	if err != nil {
		return nil, err
	}
	forks, err := loadForks()
	if err != nil {
		return nil, err
	}
	return readFrames(files, sources, forks)
})

func readFrames(files fs.FS, sources datafile.Sources, forks forkInventory) ([]Frame, error) {
	var records frameFile
	if err := datafile.Read(files, framesFile, &records); err != nil {
		return nil, err
	}
	if len(records.Frames) == 0 {
		return nil, frameFileError("frames", "need at least one frame")
	}
	frames := make([]Frame, 0, len(records.Frames))
	frameIDs := make(map[string]bool, len(records.Frames))
	for index, row := range records.Frames {
		field := fmt.Sprintf("frames[%d]", index)
		if row.ID == "" || row.ID != strings.TrimSpace(row.ID) || frameIDs[row.ID] {
			return nil, frameFileError(field+".id", "missing, padded, or duplicate frame ID %q", row.ID)
		}
		frameIDs[row.ID] = true
		if sources[row.Source] == "" {
			return nil, frameFileError(field+".source", "unknown source %q", row.Source)
		}
		if strings.TrimSpace(row.Manufacturer) == "" || strings.TrimSpace(row.Model) == "" || row.Year <= 0 {
			return nil, frameFileError(field, "frame needs a manufacturer, model, and year")
		}
		if err := validateChartPrecision(field, row.ChartPrecision); err != nil {
			return nil, err
		}
		defaultCup, ok := TypicalLowerCup(row.DefaultLowerCup)
		if !ok {
			return nil, frameFileError(field+".default_lower_cup", "unknown physical lower cup %q", row.DefaultLowerCup)
		}
		var assumedInputs []datafile.Assumption
		dimension := func(key string, dim datafile.Dimension) (float64, error) {
			value, assumption, err := dim.Resolve(sources, row.Source, framesFile, field+"."+key)
			if assumption.Note != "" {
				assumption.PartID, assumption.Field = row.ID, key
				assumedInputs = append(assumedInputs, assumption)
			}
			return value, err
		}
		a2c, err := dimension("basis_fork.a2c_mm", row.BasisFork.A2cMm)
		if err != nil {
			return nil, err
		}
		rake, err := dimension("basis_fork.rake_mm", row.BasisFork.RakeMm)
		if err != nil {
			return nil, err
		}
		stack, err := dimension("basis_lower_cup.stack_mm", row.BasisLowerCup.StackMm)
		if err != nil {
			return nil, err
		}
		basisFork, err := parts.NewBasisFork(a2c, rake)
		if err != nil {
			return nil, &datafile.Error{File: framesFile, Field: field + ".basis_fork", Err: err}
		}
		basisCup := parts.LowerCupSetup{Standard: row.BasisLowerCup.Standard, StackMm: stack}
		if err := basisFork.CheckHeadset(row.LowerBore, basisCup); err != nil {
			return nil, &datafile.Error{File: framesFile, Field: field + ".basis_lower_cup", Err: err}
		}
		if err := validateFrameForkLimits(row.ForkLimits, row.RuledMaxTravelMm); err != nil {
			return nil, &datafile.Error{File: framesFile, Field: field + ".fork_limits", Err: err}
		}
		frame := Frame{
			ID: row.ID, Manufacturer: row.Manufacturer, Model: row.Model, Year: row.Year,
			DefaultSize: row.DefaultSize, ForkLimits: row.ForkLimits, RuledMaxTravelMm: row.RuledMaxTravelMm,
			RigidClasses: row.RigidClasses, MaxChainstayMm: row.MaxChainstayMm,
			BasisFork: basisFork, BasisLowerCup: basisCup, ChartPrecision: row.ChartPrecision, basisAssumptions: assumedInputs,
		}
		if !finiteNonnegative(row.MaxChainstayMm) {
			return nil, frameFileError(field+".max_chainstay_mm", "maximum chainstay must be finite and non-negative")
		}
		for classIndex, class := range row.RigidClasses {
			if !validRigidClass(class) || slices.Contains(row.RigidClasses[:classIndex], class) {
				return nil, frameFileError(field+".rigid_classes", "unknown or repeated rigid class %q", class)
			}
		}
		sizeNames := make(map[string]bool, len(row.Sizes))
		for sizeIndex, size := range row.Sizes {
			key := fmt.Sprintf("%s.sizes[%d]", field, sizeIndex)
			if size.Name == "" || size.Name != strings.TrimSpace(size.Name) || sizeNames[size.Name] {
				return nil, frameFileError(key+".name", "missing, padded, or duplicate size name %q", size.Name)
			}
			sizeNames[size.Name] = true
			if (size.ReachMm == 0) == (size.ReachFromEffectiveTopTubeMm == 0) {
				return nil, frameFileError(key, "give either reach_mm or effective_top_tube_mm")
			}
			if size.BbDropMm == nil {
				return nil, frameFileError(key+".bb_drop_mm", "missing bottom-bracket drop")
			}
			if err := validatePublishedSize(size); err != nil {
				return nil, &datafile.Error{File: framesFile, Field: key, Err: err}
			}
			chart := size.frameSize(row.LowerBore, defaultCup)
			if _, err := frame.ChartFrame(chart); err != nil {
				return nil, &datafile.Error{File: framesFile, Field: key, Err: err}
			}
			if row.MaxChainstayMm > 0 && row.MaxChainstayMm < chart.ChartDims.ChainstayMm {
				return nil, frameFileError(field+".max_chainstay_mm", "maximum chainstay is below size %q chart chainstay", chart.Name)
			}
			frame.Sizes = append(frame.Sizes, chart)
		}
		if !sizeNames[row.DefaultSize] {
			return nil, frameFileError(field+".default_size", "unknown default size %q", row.DefaultSize)
		}
		if len(row.ListedForks) == 0 {
			return nil, frameFileError(field+".listed_forks", "need at least one listed fork")
		}
		for forkIndex, id := range row.ListedForks {
			fork, ok := forks.byID[id]
			if !ok || slices.Contains(row.ListedForks[:forkIndex], id) {
				return nil, frameFileError(field+".listed_forks", "unknown or repeated listed fork %q", id)
			}
			if _, ok := LowerCupFor(row.LowerBore, row.DefaultLowerCup, fork.Steerer); !ok {
				return nil, frameFileError(field+".listed_forks", "fork %q does not fit the lower bore", id)
			}
			for _, variant := range fork.Variants {
				if frame.beyondRuledTravel(fork) || !row.ForkLimits.Admits(fork, variant) {
					return nil, frameFileError(field+".listed_forks", "fork %q exceeds the frame's fork limits", fork.VariantID(variant))
				}
			}
			frame.Forks = append(frame.Forks, fork)
		}
		frames = append(frames, frame)
	}
	if !frameIDs[DefaultFrameID] {
		return nil, frameFileError("frames.id", "missing default frame %q", DefaultFrameID)
	}
	slices.SortFunc(frames, func(left, right Frame) int { return cmp.Compare(left.ID, right.ID) })
	return frames, nil
}

func validateChartPrecision(field string, precision ChartPrecision) error {
	for _, column := range []struct {
		name      string
		halfWidth float64
	}{
		{"reach_mm", precision.ReachMm}, {"effective_top_tube_mm", precision.EffectiveTopTubeMm},
		{"stack_mm", precision.StackMm}, {"head_tube_angle_deg", float64(precision.HeadTubeAngleDeg)},
		{"head_tube_length_mm", precision.HeadTubeLengthMm}, {"bb_drop_mm", precision.BbDropMm},
		{"chainstay_mm", precision.ChainstayMm}, {"wheelbase_mm", precision.WheelbaseMm},
		{"seat_tube_angle_deg", float64(precision.SeatTubeAngleDeg)}, {"seat_tube_length_mm", precision.SeatTubeLengthMm},
	} {
		if !finiteNonnegative(column.halfWidth) {
			return frameFileError(field+".chart_precision."+column.name, "rounding half-width must be finite and non-negative")
		}
	}
	return nil
}

func validateFrameForkLimits(limits ForkLimits, ruledTravelMm float64) error {
	for _, value := range []float64{
		limits.MaxTravelMm, limits.MaxSuspensionA2cMm, limits.MaxRigidA2cMm, limits.RigidReferenceA2cMm, ruledTravelMm,
	} {
		if !finiteNonnegative(value) {
			return fmt.Errorf("fork limits must be finite and non-negative")
		}
	}
	if (limits.MaxRigidA2cMm == 0) == (limits.RigidReferenceA2cMm == 0) {
		return fmt.Errorf("give either max_rigid_a2c_mm or rigid_reference_a2c_mm")
	}
	if ruledTravelMm > 0 && ruledTravelMm >= limits.MaxTravelMm {
		return fmt.Errorf("ruled_max_travel_mm must be below max_travel_mm")
	}
	return nil
}

func (p publishedSize) frameSize(bore parts.LowerBore, cup parts.LowerCupSetup) FrameSize {
	reachMm := p.ReachMm
	if p.ReachFromEffectiveTopTubeMm != 0 {
		reachMm = reachFromEffectiveTopTube(p.ReachFromEffectiveTopTubeMm, p.StackMm, p.SeatTubeAngleDeg)
	}
	return FrameSize{
		Name: p.Name,
		ChartDims: parts.FrameDimensions{
			ReachMm: reachMm, StackMm: p.StackMm, HeadTubeAngleDeg: p.HeadTubeAngleDeg,
			HeadTubeLengthMm: p.HeadTubeLengthMm, SeatTubeAngleDeg: p.SeatTubeAngleDeg, SeatTubeLengthMm: p.SeatTubeLengthMm,
			BbDropMm: *p.BbDropMm, ChainstayMm: p.ChainstayMm, LowerBore: bore,
			DefaultLowerCup: cup, MaxPostInsertionMm: p.MaxPostInsertionMm,
		},
		PublishedWheelbaseMm: p.WheelbaseMm, Allowance: p.Allowance, ReachFromEffectiveTopTubeMm: p.ReachFromEffectiveTopTubeMm,
	}
}

func validatePublishedSize(size publishedSize) error {
	if !finiteNonnegative(size.ReachFromEffectiveTopTubeMm) || !finiteNonnegative(size.WheelbaseMm) ||
		!finiteNonnegative(size.Allowance.AxleHeightMm) || !finiteNonnegative(size.Allowance.WheelbaseMm) {
		return fmt.Errorf("effective top tube, wheelbase, and allowances must be finite and non-negative")
	}
	if (size.Allowance.AxleHeightMm > 0 || size.Allowance.WheelbaseMm > 0) && strings.TrimSpace(size.Allowance.Reason) == "" {
		return fmt.Errorf("a chart allowance needs a reason")
	}
	return nil
}

func finiteNonnegative(value float64) bool {
	return value >= 0 && !math.IsInf(value, 1)
}

func frameFileError(field, format string, args ...any) error {
	return &datafile.Error{File: framesFile, Field: field, Err: fmt.Errorf(format, args...)}
}

// Frames returns every catalog frame in ascending ID order. Its slices can be
// edited without changing the catalog.
func Frames() []Frame {
	frames, err := loadFrames()
	if err != nil {
		panic(err)
	}
	result := make([]Frame, len(frames))
	for index, frame := range frames {
		frame.Sizes = slices.Clone(frame.Sizes)
		frame.RigidClasses = slices.Clone(frame.RigidClasses)
		frame.Forks = slices.Clone(frame.Forks)
		for forkIndex, fork := range frame.Forks {
			frame.Forks[forkIndex] = cloneFork(fork)
		}
		result[index] = frame
	}
	return result
}
