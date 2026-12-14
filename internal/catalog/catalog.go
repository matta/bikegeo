// Package catalog holds the frames, forks, handlebars, stems, seatposts,
// saddle, and fit targets. TOML supplies physical dimensions and cites their source records.
package catalog

import (
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/partdata"
)

// Check validates the embedded input before a caller uses the catalog.
func Check() error {
	if _, err := partdata.Components(); err != nil {
		return err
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

// DefaultFitUncertainty returns the 1σ uncertainty of each coordinate of
// Matt's BRP and HandGrip as ridden on his Fenrir, as the workshop session
// (measurements.Fenrir2026_11_30) records it.
func DefaultFitUncertainty() measurements.FitUncertainty {
	return measurements.Fenrir2026_11_30().FitUncertainty
}
