// Entry points for values in the ambient worlds: checked datum and heading
// helpers for any world, and loud ingestion of raw coordinates into
// StaticWorld or DynamicWorld.

package bounds

import (
	"fmt"

	"github.com/matta/bikegeo/internal/pose"
)

// worldMint returns the mint for world, panicking if world is not one of the
// ambient worlds.
func worldMint(function string, world pose.CoordinateSystem) pose.SystemMint {
	switch world {
	case UnpitchedChart:
		return unpitchedChartMint
	case StaticWorld:
		return staticWorldMint
	case DynamicWorld:
		return dynamicWorldMint
	default:
		panic(fmt.Sprintf("bounds: %s requires an ambient world, got %s", function, world))
	}
}

// WorldOriginPose returns the Pose at the bottom bracket, BB = (0, 0), of world
// with heading headingDeg. It panics unless world is UnpitchedChart,
// StaticWorld, or DynamicWorld.
func WorldOriginPose(world pose.CoordinateSystem, headingDeg pose.Deg) pose.Pose {
	return worldMint("WorldOriginPose", world).OriginPose().Turn(headingDeg)
}

// WorldHeading returns the direction deg (0° horizontally forward, 90° up) in
// world. It panics unless world is UnpitchedChart, StaticWorld, or
// DynamicWorld.
func WorldHeading(world pose.CoordinateSystem, deg pose.Deg) pose.Heading {
	return worldMint("WorldHeading", world).Heading(deg)
}

// UnsafeStaticPoint declares raw (x, y) mm from BB to be a position in
// StaticWorld. Nothing checks that the numbers were measured or computed on the
// static bike, so use it only where coordinates enter the program: survey
// readings, published reports, user input, and test fixtures. Values the
// program computes come from WorldOriginPose, WorldHeading, and arithmetic on
// existing values, never from this function.
func UnsafeStaticPoint(x, y float64) pose.Point {
	return staticWorldMint.Point(x, y)
}

// UnsafeStaticVector declares raw (dx, dy) mm to be a displacement in
// StaticWorld, with the same caveat as UnsafeStaticPoint.
func UnsafeStaticVector(dx, dy float64) pose.Vector {
	return staticWorldMint.Vector(dx, dy)
}

// UnsafeDynamicPoint declares raw (x, y) mm from BB to be a position in
// DynamicWorld. Nothing checks that the numbers describe the dynamic bike, so
// use it only where coordinates enter the program, as UnsafeStaticPoint
// describes.
func UnsafeDynamicPoint(x, y float64) pose.Point {
	return dynamicWorldMint.Point(x, y)
}

// UnsafeDynamicVector declares raw (dx, dy) mm to be a displacement in
// DynamicWorld, with the same caveat as UnsafeDynamicPoint.
func UnsafeDynamicVector(dx, dy float64) pose.Vector {
	return dynamicWorldMint.Vector(dx, dy)
}
