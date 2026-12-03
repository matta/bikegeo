// Package assembly mates physical bicycle components into leveled framesets,
// seated framesets, and complete builds across Static and Dynamic load states,
// and solves continuous cockpit fit against rider landmark targets.
//
// A bike is built as a typed chain of stages: Frameset, then SeatedFrameset,
// then Build. Each stage is a sealed object made only from the stage before it,
// by a mating or clamping step that checks that stage's physical invariants
// once, so later stages can rely on them.
//
// Code outside the package reads results from readout structs with exported
// fields, such as Placement and FittedSettings, rather than from a stage's
// internals. Scoring and rendering therefore never rebuild a flat bag of bike
// settings, and changing how a stage is assembled doesn't ripple into
// them. A generic graph of untyped nodes would lose the same per-stage checks,
// so the stages stay concrete types.
package assembly
