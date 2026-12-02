---
agent: Matt (human advisor)
in_reply_to: turn03.md
steering: none
status: Refining
---

# Turn 04

## Assessment

### 1. Source-bike specification for static measurements (modeled parts vs. raw pitch angle)

> Should every static workshop measurement (`DefaultHandlebar()`, `reconcile.go`, and upcoming `/bike` → `/compare` static target entry) derive its transfer from a **modeled `Frameset` (+ `Seatpost` for `BRP`)**, or do you also want an `Unsafe` raw-angle fallback for measurements taken on an unmodeled bicycle where only a top-tube pitch delta (and seat-tube angle) was measured? *(Recommendation: modeled `Frameset` + `Seatpost` only for now, plus a zero-sag rigid identity orientation for bench/rigid-jig measurements — add a raw-angle constructor only if an unmodeled source bike actually arises.)*

I agree with the recommendation.

Your point that the dynamic pitch change is valid only for the same bike with the same components with the same setup (e.g. dynamic for sag). I would like this to be expressed in code with abundant clarity, such that any reader would immediately understand this. Perhaps this can be expressed by initializing dated constant variables with dates in their names (for example `personalOtsoFenrir_2026_12_02`), or with functions with dates in their names returning appropriate values. This provides a place where comments can be added to explain the assumptions (e.g. `fork sag`, `seatpost sag`).

### 2. Handlebar constructor shape (`StaticWorld` + frame sag orientation vs. two-step)

> Do you prefer `parts.NewHandlebar` taking `(staticClampToGrip in StaticWorld, sourceFrameSag StaticWorld → DynamicWorld orientation)` as the single canonical way to construct a `Handlebar` (using a `0°` rigid-frame orientation when a bar was measured on a rigid bike or bench, so every caller states the measurement's sag context and `handlebar.go` owns the full physical explanation), rather than `NewHandlebar` taking an already-dynamic vector? *(Recommendation: single `StaticWorld` + `StaticWorld → DynamicWorld` orientation constructor, matching how bars are physically measured.)*

I think I agree with this, but it am not sure what a `StaticWorld → DynamicWorld` orientation constructor is. If the constructor itself is type safe, and must come from a value clearly tied to a measurement session of a physical frame and/or a hypothetical test jig that has no sag (no suspension fork), then it seems likely to be as safe as possible from misuse; so I like it. Please identify any type safety issues that this introduces (either compile or runtime).

### 3. Strictness on raw `StaticWorld` / `DynamicWorld` `(x, y)` entry

> Should we also capability-seal `StaticWorld` and `DynamicWorld` inside `bounds` so raw `(x, y)` world points/vectors can *only* be created via loud `bounds.Unsafe...` boundary constructors (preventing silent `NewPoint(DynamicWorld, staticPt.X(), staticPt.Y())` laundering everywhere, at the cost of updating ~40 test lines to use a test helper or `bounds.Unsafe...`), or reserve `Unsafe` strictly for cross-system map minting and keep `NewPoint(world, x, y)` ordinary? *(Recommendation: seal world `(x, y)` entry behind explicit `bounds.Unsafe...` constructors too — the ~40 test updates are mechanical and close the `.X()/.Y()` unpack-and-repack loophole completely.)*

I agree with the recommendation. 

## Refinements & Disagreements

You mention "~40 test updates". I would like to evaluate structural changes to the tests that reduce the number of updates needed, and which might involve introducing test helpers or idioms that require less boilerplate in each test.

## Open Questions / Next

Agent should identify open issues and proceed according to the protocol.
