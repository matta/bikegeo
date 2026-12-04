// Package parts models individual bicycle components, their physical mating
// ports, their 1-DoF sliding joints, and their part-local millimeter geometry.
//
// Each component owns its invariants behind a validating constructor and works
// in its own local coordinate system rather than world coordinates. Parts
// connect to each other only through typed ports and bounds.SlideJoints. Higher
// layers mate and clamp parts into complete assemblies and project their local
// landmarks and schematic sketches into world or SVG space.
package parts
