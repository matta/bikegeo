// Read the settled Fenrir survey and write current solver landmarks in the
// same format so they can be checked before updating the saved session.

package measurements

import (
	"fmt"
	"io"
	"io/fs"
	"math"
	"sync"

	"github.com/BurntSushi/toml"
	"github.com/matta/bikegeo/data"
	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/pose"
)

const fenrirFile = "fenrir.toml"

// Coordinates is a side-view pair in millimeters as recorded by geosolve.
type Coordinates struct {
	XMm float64 `toml:"x_mm"`
	YMm float64 `toml:"y_mm"`
}

// SolvedLandmarks are the static outputs of the coupled Fenrir survey.
// FitUncertainty contains the solver's 1σ position uncertainties before
// adding the saddle jig's repeatability.
type SolvedLandmarks struct {
	RestingForkA2cMm float64
	StaticBRP        Coordinates
	StaticGrip       Coordinates
	ClampToGrip      Coordinates
	FitUncertainty   FitUncertainty
}

type fenrirFileRecord struct {
	Source           string         `toml:"source"`
	RestingForkA2cMm float64        `toml:"resting_fork_a2c_mm"`
	ForkRakeMm       *float64       `toml:"fork_rake_mm"`
	SeatedForkSagMm  float64        `toml:"seated_fork_sag_mm"`
	LowerCupStackMm  float64        `toml:"lower_cup_stack_mm"`
	StaticBRP        Coordinates    `toml:"static_brp_mm"`
	StaticGrip       Coordinates    `toml:"static_grip_mm"`
	ClampToGrip      Coordinates    `toml:"static_clamp_to_grip_mm"`
	FitUncertainty   FitUncertainty `toml:"fit_uncertainty_mm"`
	BRPRepeatability Coordinates    `toml:"brp_repeatability_mm"`
	Frame            struct {
		ReachMm            float64  `toml:"reach_mm"`
		StackMm            float64  `toml:"stack_mm"`
		HeadTubeAngleDeg   pose.Deg `toml:"head_tube_angle_deg"`
		HeadTubeLengthMm   float64  `toml:"head_tube_length_mm"`
		SeatTubeAngleDeg   pose.Deg `toml:"seat_tube_angle_deg"`
		SeatTubeLengthMm   float64  `toml:"seat_tube_length_mm"`
		BbDropMm           float64  `toml:"bb_drop_mm"`
		ChainstayMm        float64  `toml:"chainstay_mm"`
		MaxPostInsertionMm float64  `toml:"max_post_insertion_mm"`
	} `toml:"frame"`
}

var loadFenrir = sync.OnceValues(func() (fenrirFileRecord, error) {
	return readFenrir(data.Files())
})

func readFenrir(files fs.FS) (fenrirFileRecord, error) {
	var record fenrirFileRecord
	if err := datafile.Read(files, fenrirFile, &record,
		"seated_fork_sag_mm", "static_brp_mm.x_mm", "static_brp_mm.y_mm",
		"static_grip_mm.x_mm", "static_grip_mm.y_mm", "static_clamp_to_grip_mm.x_mm", "static_clamp_to_grip_mm.y_mm",
		"fit_uncertainty_mm.brp_x_mm", "fit_uncertainty_mm.brp_y_mm", "fit_uncertainty_mm.grip_x_mm", "fit_uncertainty_mm.grip_y_mm",
		"brp_repeatability_mm.x_mm", "brp_repeatability_mm.y_mm", "frame.bb_drop_mm",
	); err != nil {
		return fenrirFileRecord{}, err
	}
	sources, err := datafile.ReadSources(files)
	if err != nil {
		return fenrirFileRecord{}, err
	}
	if sources[record.Source] == "" {
		return fenrirFileRecord{}, fenrirFieldError("source", "unknown workshop source")
	}
	if record.ForkRakeMm == nil || !finiteNumber(*record.ForkRakeMm) || *record.ForkRakeMm < 0 {
		return fenrirFileRecord{}, fenrirFieldError("fork_rake_mm", "fork rake must be present, finite and non-negative")
	}
	if !finiteNumber(record.SeatedForkSagMm) || record.SeatedForkSagMm < 0 {
		return fenrirFileRecord{}, fenrirFieldError("seated_fork_sag_mm", "seated fork sag must be finite and non-negative")
	}
	if !finiteNumber(record.LowerCupStackMm) || record.LowerCupStackMm <= 0 {
		return fenrirFileRecord{}, fenrirFieldError("lower_cup_stack_mm", "the EC44 cup needs a finite positive stack")
	}
	if !finiteNumber(record.BRPRepeatability.XMm) || !finiteNumber(record.BRPRepeatability.YMm) ||
		record.BRPRepeatability.XMm <= 0 || record.BRPRepeatability.YMm <= 0 {
		return fenrirFileRecord{}, fenrirFieldError("brp_repeatability_mm", "repeatability needs finite positive components")
	}
	if err := validateSolvedLandmarks(record.RestingForkA2cMm, record.StaticBRP, record.StaticGrip, record.ClampToGrip, record.FitUncertainty); err != nil {
		return fenrirFileRecord{}, err
	}
	return record, nil
}

func validateSolvedLandmarks(restingA2cMm float64, brp, grip, clampToGrip Coordinates, uncertainty FitUncertainty) error {
	if !finiteNumber(restingA2cMm) || restingA2cMm <= 0 {
		return fenrirFieldError("resting_fork_a2c_mm", "resting fork length must be finite and positive")
	}
	for _, landmark := range []struct {
		key         string
		coordinates Coordinates
	}{{"static_brp_mm", brp}, {"static_grip_mm", grip}, {"static_clamp_to_grip_mm", clampToGrip}} {
		if !finiteNumber(landmark.coordinates.XMm) || !finiteNumber(landmark.coordinates.YMm) {
			return fenrirFieldError(landmark.key, "the coordinates must be finite")
		}
	}
	for _, sigma := range []float64{uncertainty.BrpXMm, uncertainty.BrpYMm, uncertainty.GripXMm, uncertainty.GripYMm} {
		if !finiteNumber(sigma) || sigma <= 0 {
			return fenrirFieldError("fit_uncertainty_mm", "each uncertainty must be finite and positive")
		}
	}
	return nil
}

func finiteNumber(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }

func fenrirFieldError(field, message string) error {
	return &datafile.Error{File: fenrirFile, Field: field, Err: fmt.Errorf("%s", message)}
}

// FenrirRestingForkA2cMm returns the settled static length used by the SID D1
// variants, independently of the transfer into dynamic fit coordinates.
func FenrirRestingForkA2cMm() (float64, error) {
	record, err := loadFenrir()
	return record.RestingForkA2cMm, err
}

// WriteSolvedFenrir writes fresh landmarks and uncertainties while preserving
// the session's physical calibration and source.
func WriteSolvedFenrir(out io.Writer, solved SolvedLandmarks) error {
	record, err := loadFenrir()
	if err != nil {
		return err
	}
	if err := validateSolvedLandmarks(solved.RestingForkA2cMm, solved.StaticBRP, solved.StaticGrip, solved.ClampToGrip, solved.FitUncertainty); err != nil {
		return err
	}
	record.RestingForkA2cMm = solved.RestingForkA2cMm
	record.StaticBRP, record.StaticGrip, record.ClampToGrip = solved.StaticBRP, solved.StaticGrip, solved.ClampToGrip
	record.FitUncertainty = solved.FitUncertainty
	record.FitUncertainty.BrpXMm = math.Hypot(solved.FitUncertainty.BrpXMm, record.BRPRepeatability.XMm)
	record.FitUncertainty.BrpYMm = math.Hypot(solved.FitUncertainty.BrpYMm, record.BRPRepeatability.YMm)
	if _, err := fenrirFrameset(record); err != nil {
		return err
	}
	return toml.NewEncoder(out).Encode(record)
}
