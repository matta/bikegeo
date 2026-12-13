// Package catalog holds the frames, forks, handlebars, stems, seatposts,
// saddle, and default fit targets as Go values. Every value is labelled
// published, catalog, measured, owner-reported, or illustrative.
package catalog

import (
	"github.com/matta/bikegeo/internal/measurements"
	"github.com/matta/bikegeo/internal/pose"
)

// Check validates the embedded input before a caller uses the catalog.
func Check() error {
	if _, err := loadStems(); err != nil {
		return err
	}
	_, err := loadFrames()
	return err
}

// WheelRadiusMm is the shared 29" × 2.4" wheel radius (legacy DefaultWheelRadius29Mm).
const WheelRadiusMm = 372.0 // illustrative: standard loaded 29" × 2.4" radius

// WheelLabel names the shared wheel.
const WheelLabel = `29" × 2.4"`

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
