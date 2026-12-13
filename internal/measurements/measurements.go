// Package measurements holds dated workshop and fit-jig sessions as
// reproducible placements from settled TOML records. A session stores
// its measured landmarks and the dimensions that describe the measured bike.
package measurements

import "github.com/matta/bikegeo/internal/pose"

// FitLandmarks are the two places that locate a rider's fit on a bike, both in
// DynamicWorld (millimeters from BB, +X forward and +Y up, as ridden).
type FitLandmarks struct {
	// BRP is the saddle reference point.
	BRP pose.Point
	// HandGrip is the point where the hand holds the bar.
	HandGrip pose.Point
}

// FitUncertainty is the 1σ uncertainty, in millimeters, of each coordinate of
// a FitLandmarks pair: X forward and Y up, as DynamicWorld measures them.
type FitUncertainty struct {
	BrpXMm  float64 `toml:"brp_x_mm"`
	BrpYMm  float64 `toml:"brp_y_mm"`
	GripXMm float64 `toml:"grip_x_mm"`
	GripYMm float64 `toml:"grip_y_mm"`
}
