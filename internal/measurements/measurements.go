// Package measurements holds dated workshop and fit-jig sessions as
// reproducible Go values. Each session builds the bike it was taken on from its
// own recorded dimensions, so it imports no catalog data and later catalog
// edits never rewrite what was measured.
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
	BrpXMm, BrpYMm   float64
	GripXMm, GripYMm float64
}
