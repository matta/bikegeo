// Package catalog holds the frames, forks, handlebars, stems, seatposts,
// saddle, and fit targets. TOML supplies physical dimensions and cites their source records.
package catalog

import (
	"fmt"

	"github.com/matta/bikegeo/internal/datafile"
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/partdata"
	"github.com/matta/bikegeo/internal/pose"
)

// Check validates the embedded input before a caller uses the catalog.
func Check() error {
	if _, err := partdata.Components(); err != nil {
		return err
	}
	if _, ok, err := partdata.SeatpostByID(DefaultSeatpostID); err != nil {
		return err
	} else if !ok {
		return &datafile.Error{File: "seatposts.toml", Field: "seatposts.id", Err: fmt.Errorf("missing default seatpost %q", DefaultSeatpostID)}
	}
	if err := measurements.CheckFenrir(); err != nil {
		return err
	}
	if _, err := loadStems(); err != nil {
		return err
	}
	_, err := loadFrames()
	return err
}

func components() partdata.Equipment {
	equipment, err := partdata.Components()
	if err != nil {
		panic(err)
	}
	return equipment
}

// WheelRadiusMm returns the representative radius used by the catalog builds.
func WheelRadiusMm() float64 { return components().WheelRadiusMm }

// WheelLabel names the shared wheel.
func WheelLabel() string { return components().WheelLabel }

// UpperHeadsetStackMm returns the representative upper bearing and cover stack.
func UpperHeadsetStackMm() float64 { return components().UpperStackMm }

// DefaultBrpTarget returns Matt's BRP as ridden on his Fenrir, from the
// Fenrir workshop session (measurements.Fenrir2026_11_30), rounded to the
// 0.1 mm that bikegeo displays. That is well inside the session's ±1.7 mm
// (1σ) uncertainty, and keeps form fields and URLs free of long decimal tails.
func DefaultBrpTarget() pose.Point {
	return measurements.Fenrir2026_11_30().Fit.BRP.RoundedToTenthMm()
}

// DefaultGripTarget returns Matt's HandGrip as ridden on his Fenrir, from the
// same session and rounded the same way as DefaultBrpTarget.
func DefaultGripTarget() pose.Point {
	return measurements.Fenrir2026_11_30().Fit.HandGrip.RoundedToTenthMm()
}

// DefaultFitUncertainty returns the 1σ uncertainty of each coordinate of
// DefaultBrpTarget and DefaultGripTarget, as the same session records it.
func DefaultFitUncertainty() measurements.FitUncertainty {
	return measurements.Fenrir2026_11_30().FitUncertainty
}
