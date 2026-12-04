# Slice 31a: Fit Coverage and Statewise Dominance Core

Status: Planned 2026-12-03
Implementer: High — polar fit-neighborhood geometry, exact precomputed rear/front reachability parity against `FitToBRP`/`AttachFront`, statewise dominance and Pareto shortlist invariants, and catalog resolution convergence check
Review: required — geometry math, reachability parity proofs, dominance partial-order invariants, and convergence evidence

## Goal

Build and verify the pure calculation core for per-frameset **fit coverage** and cross-frame **statewise dominance** in `internal/compare` (plus the Fenrir target uncertainty record in `internal/measurements`), proved equivalent to the existing `assembly` and `scoring` placement laws at 1 mm spacer steps, and run a catalog convergence check on the 18 frames across all 5 seatposts to determine the resolution default for Slice 31b.

## Laws Relied On

- **Dynamic placement, rear 2-DoF affine BRP surface, and exact BRP reachability:** `MateFrameset`, `OpenRearCockpit`, `RearCockpitDoF.Planar2DoF`, `RearCockpitDoF.FitToBRP`, `SolvePlanar2DoF`, `fitBox`, and `fitBoundTolMm` (`1e-9` mm) in [internal/assembly/frameset.go](../internal/assembly/frameset.go), [internal/assembly/bike.go](../internal/assembly/bike.go), and [internal/assembly/dof.go](../internal/assembly/dof.go).
- **Front cockpit mounting, linear spacer travel, and T5 coupling:** `SeatedFrameset.AttachFront`, `FrontCockpitDoF.Planar2DoF`, `FitTarget.CoupledHandGrip`, and `FitGateGripNormalizedRadius` (`1.0`) in [internal/assembly/bike.go](../internal/assembly/bike.go) and [internal/assembly/fitting.go](../internal/assembly/fitting.go).
- **HandGrip acceptance oval and spacer-stack discretization:** `FitOval`, `DefaultGripOval`, `FitOval.NormalizedRadius`, and `spacerSteps` in [internal/scoring/scoring.go](../internal/scoring/scoring.go) and [internal/scoring/build_fitting.go](../internal/scoring/build_fitting.go).
- **Planar geometry through `pose`:** `Along`, `DecomposeAlong`, `ProjectOnto`, `Heading.Turn`, and `Point.OffsetTo` in [internal/pose/pose.go](../internal/pose/pose.go) and [internal/pose/primitives.go](../internal/pose/primitives.go).
- **Pure core layering and multi-frame expansion:** `Frame`, `Size`, `Fork`, and worker-pool expansion in [internal/compare/compare.go](../internal/compare/compare.go), enforced by [internal/layering/layering_test.go](../internal/layering/layering_test.go) (`internal/compare` is Layer 5 pure core and never imports `internal/catalog`).
- **Fenrir dynamic target uncertainty (1σ):** BRP `(±2.96, ±0.76)` mm and HandGrip `(±1.68, ±1.27)` mm recorded in [docs/RIDER_FIT.md](RIDER_FIT.md#measured-positions-on-the-fenrir) and [docs/fit-audit/05-build-fitting-and-ranking.md](fit-audit/05-build-fitting-and-ranking.md#scope-and-premises).

## Key Decisions

- **Package home:** Implement the coverage and dominance core directly inside `internal/compare` (in new files alongside `compare.go`), leaving existing `compare.Rank`, `/compare`, `bikegeo compare`, and `/bike` untouched until Slice 31b switches `/compare` and `bikegeo compare` over and retires cross-frame weighted ranking. No new layer is needed.
- **Polar fit neighborhood (parameterized by resolution):**
  - Default starting ranges (settled with Matt): saddle angle about BB `±1°`, BB-to-BRP radial distance `±10 mm`, BRP-to-HandGrip radial distance `±10 mm`, and BRP-to-HandGrip angle above horizontal `−1°` to `+2°` (narrowed from `+3°` to limit unused high-stack credit while preserving equal weights and leaning 2:1 toward stack).
  - Step sizes are caller-supplied inputs (`SaddleAngleStepDeg`, `SaddleDistanceStepMm`, `HandDistanceStepMm`, `HandAngleStepDeg`), not hardcoded sample counts.
  - Validation requires finite ranges with `min <= 0 <= max` and positive finite steps that evenly divide both `|min|` and `|max|` within `1e-9` (or `min == max == 0` for a degenerate single-point axis). That guarantees exact endpoints, strictly uniform spacing (equal volume per sample), and exact inclusion of the nominal center `(0, 0, 0, 0)`.
  - Sign convention via `pose`: saddle angle offset turns the `BB → BRP` heading CCW (positive = rearward / slacker effective seat angle, negative = forward / steeper); hand angle offset turns the `BRP → HandGrip` heading CCW (positive = higher hands, matching [docs/DESIGN.md](DESIGN.md)). Reject any scenario center whose BB-to-BRP or BRP-to-HandGrip distance is non-positive after applying the minimum radial offset.
  - Seal invariants with an unexported-field `FitNeighborhood` built by `NewFitNeighborhood(NeighborhoodSpec) (FitNeighborhood, error)`.
- **Exact Stage 5 X/Y scenario box (no polar-grid reuse approximation):**
  - Export Matt's measured 1σ `FitUncertainty` (`BrpXMm: 2.96`, `BrpYMm: 0.76`, `GripXMm: 1.68`, `GripYMm: 1.27`) on `FenrirSession` in `internal/measurements/fenrir.go`.
  - Provide `compare.TargetBoxScenarios(nominal assembly.FitTarget, sigma TargetUncertainty) ([]assembly.FitTarget, error)` generating the 49 Stage 5 trials in deterministic order: index `0` is nominal, followed for `1σ` and `2σ` by the 8 single-coordinate shifts and 16 corners of the 4-coordinate box.
  - `CoverageRequest` accepts `Scenarios []assembly.FitTarget` directly (with `Scenarios[0]` treated as the nominal scenario), keeping unit tests concise with small synthetic scenario lists while production callers pass `TargetBoxScenarios`.
- **Single-fit pass criterion and exact precomputed evaluator (`FramesetReach`):**
  - A fit `(brp, handGrip)` passes on a `(frame, size, fork)` at its travel class's seated sag iff (1) `brp` is reached exactly within `fitBoundTolMm` (`1e-9` mm) of the rear cockpit's bounded `Planar2DoF` parallelogram (matching `limited == nil` in `RearCockpitDoF.FitToBRP`), and (2) at least one discrete `(stem, spacer stack)` places `HandGrip` at `FitOval.NormalizedRadius(handGrip, placedGrip) <= FitGateGripNormalizedRadius + fitBoundTolMm` (`1.0 + 1e-9`). Because BRP is reached exactly, the coupled HandGrip target equals `handGrip`. Extra passing combinations earn no extra credit.
  - Precompute per `(frame, size, fork)` in a sealed `FramesetReach` constructor:
    - Rear: `RearCockpitDoF.Planar2DoF()` (checked via `pose.DecomposeAlong` against the insertion and rail bounds) plus its 4 cyclic corner points in `DynamicWorld` for the saddle map.
    - Front: call `SeatedFrameset.AttachFront(0, stem, bar)` once per stem option (validating stems and rejecting duplicate `(LengthMm, AngleDeg)` pairs, using a `StemSpec{LengthMm, AngleDeg}` with no weighted stem score), project each base `HandGrip` and the steerer spacer step (`spacerStepMm = 1.0` mm by default, caller-supplied) into `scoring.DefaultGripOval()` normalized coordinates, and precompute the dilated front envelope bounding box.
    - For a candidate `handGrip`, reject immediately if outside the front envelope; otherwise, for each stem, minimize the 1D quadratic normalized distance along `k ∈ {0, …, n}` in closed form (`floor` and `ceil` of the continuous minimizer clamped to `[0, n]`, handling any clipped top stack at `MaxSpacersMm`) and short-circuit on the first passing stem.
- **Statewise dominance, Pareto shortlist, rank range, and pruning:**
  - Dominance runs over all expanded concrete `(frame, size, fork)` rows (the bikes a rider can actually order) using exact integer counts `ScenarioPassed[s]` (zero floating-point comparison ambiguity).
  - Row `A` dominates row `B` iff `A.ScenarioPassed[s] >= B.ScenarioPassed[s]` for every scenario `s` and `>` for at least one `s`.
  - `Shortlist` is the non-dominated (Pareto) set — every row dominated by no other row. Exact ties across all scenarios remain mutually non-dominated and stay on `Shortlist`.
  - Default for veto: each dominated row records `DominatedBy []RowKey` listing only the **non-dominated (shortlist)** rows that dominate it (ordered in shortlist order). Because dominance is a finite strict partial order, this slice is always non-empty for every dominated row and avoids hundreds of redundant intermediate dominators.
  - Deterministic ordering: both `Shortlist` and `Dominated` sort by descending nominal coverage (`ScenarioPassed[0]`), then ascending `FrameID`, declared `sizeIndex`, and declared `forkIndex`.
  - Default for veto: `MinFrameRank` and `MaxFrameRank` record each row's 1-based competition rank against every other frame's best build in each scenario (`1 + count of other frames whose best build has strictly higher coverage in scenario s`), so a frame with many compatible forks does not inflate another frame's rank numbers.
  - Default for veto: `TopPerFrame` never drops any `Shortlist` row (so every row named in `DominatedBy` remains visible); for dominated rows, `TopPerFrame > 0` caps total kept rows per frame (counting shortlist rows first), and `TopPerFrame == 0` keeps all rows. `Top > 0` caps dominated rows after keeping `Shortlist` (or caps total kept rows only if `Top == 0` means unlimited — keep `Shortlist` intact and apply `Top` as an overall cap only when explicitly smaller? Clean default: `Top` caps the combined kept list after keeping `Shortlist` ahead of `Dominated`, with `0` keeping all).
- **Nominal saddle map and directional breakdown:**
  - For every kept row, attach its nominal-scenario (`Scenarios[0]`) `SaddleMap` (ordered angle/distance offsets, `HandTotal`, per-cell `BRP` point, `SaddleReachable`, `PassingHands`, and the 4-corner `ReachableRegion` parallelogram) and a `DirectionalCoverage` struct holding `NominalCenterPasses` plus pass/total counts for saddle rearward/forward (`angleOffset > 0` / `< 0`), saddle higher/lower (`distanceOffset > 0` / `< 0`), hand farther/closer (`distanceOffset > 0` / `< 0`), and hand higher/lower (`angleOffset > 0` / `< 0`). Slice 31b maps those counts to coarse words once real 18-frame results are observed.
- **Resolution convergence probe (verification, not committed production code):**
  - Run a temporary `internal/query/scratch_coverage_convergence_test.go` on all 18 catalog frames across all 5 catalog seatposts comparing fine reference `~1.2 mm` (`0.1°` angles, `1.0 mm` distances) against `~2.5 mm` (`0.2° / 2.5 mm`), `~3.3 mm` (`0.25° / 3.33 mm`), and `~5–6 mm` (`0.5° / 5.0 mm`), recording shortlist agreement, max coverage-fraction drift, and wall-clock time in the Slice 31a handoff, then delete the scratch file before finishing.

## Rough Commit Split

Each commit must be single-purpose and pass `make pre-commit`.

1. **Fenrir target uncertainty in `internal/measurements`:** Add `FitUncertainty` to `measurements.FenrirSession` with Matt's measured 1σ BRP and HandGrip values from [docs/RIDER_FIT.md](RIDER_FIT.md) and a unit test verifying the recorded values.
2. **Polar fit neighborhood and scenario box in `internal/compare`:** Add `NeighborhoodSpec`, `FitNeighborhood`, `NewFitNeighborhood`, `TargetUncertainty`, and `TargetBoxScenarios` with unit and negative validation tests.
3. **Exact precomputed single-frameset coverage in `internal/compare`:** Add `StemSpec`, `FramesetReach`, `NewFramesetReach`, single-frameset coverage evaluation, `SaddleMap`, and `DirectionalCoverage`, with hand-worked analytical tests and exhaustive parity tests against `RearCockpitDoF.FitToBRP` + `SeatedFrameset.AttachFront` + `scoring.DefaultGripOval`.
4. **Cross-frame coverage, statewise dominance, and convergence verification:** Add `CoverageRequest`, `CompareCoverage`, `Dominates`, `Shortlist`/`Dominated`, `DominatedBy`, frame rank ranges, worker-pool concurrency, and dominance/determinism/negative tests. Run the temporary convergence probe in `internal/query`, record observed convergence and runtime results in the handoff, delete the scratch file, and update `Status:` to `Implemented <date>; awaiting review`.

## High-Level Test Cases

- **Neighborhood and scenario box mechanics:**
  - `NewFitNeighborhood` generates exact endpoints, exact `0`, uniform steps, and expected total fit count for symmetric and asymmetric (`[−1°, +2°]`) ranges, plus degenerate `0..0` single-point axes.
  - Polar point placement moves BRP rearward for positive saddle angle offset, radially outward for positive distance offset, and HandGrip upward for positive hand angle offset (checked against independent `sin`/`cos` hand arithmetic on a known center).
  - `TargetBoxScenarios` produces 49 distinct scenarios with nominal at index `0`, 16 single-coordinate shifts, and 32 corners matching `±1σ` and `±2σ`.
- **Hand-worked analytical coverage case:**
  - A simple synthetic frameset (90° seat tube, vertical steerer, 0° rail pitch, one horizontal stem, known rail/insertion/spacer limits) where the saddle reachable region is an exact axis-aligned rectangle and the stem's spacer stack is a vertical segment: compute the exact passing count, `SaddleMap` cell counts, `ReachableRegion` corners, and `DirectionalCoverage` counts by hand and assert exact equality.
- **Exhaustive parity against `FitToBRP` + `AttachFront`:**
  - Across realistic pitched framesets (rigid and sagged suspension forks, linkage and rigid seatposts, pitched +5° rails, tilted head tube, multiple catalog stems, `1 mm` spacer steps, non-dividing `MaxSpacersMm`, and `MaxSpacersMm = 0`), verify that `baseGrip + spacers * steererDir` matches `AttachFront(spacers, stem, bar).DynamicHandlebar().HandGrip.Origin()` within `1e-9` mm for every `(stem, spacer)` pair, and that `FramesetReach` agrees 100% with brute-force `FitToBRP` (`limited == nil`) + exhaustive `AttachFront` + `DefaultGripOval().NormalizedRadius` over a full 4D grid (including oval boundary grazing at `1.0 ± 1e-6` and saddle-bound grazing).
- **Statewise dominance and Pareto shortlist invariants:**
  - `Dominates` is irreflexive, asymmetric, and transitive over arbitrary synthetic coverage matrices.
  - Every row in `Shortlist` is dominated by no other row; every row in `Dominated` has non-empty `DominatedBy`, every entry of `DominatedBy` is in `Shortlist` and genuinely dominates that row, and no shortlist row that dominates it is omitted.
  - Edge cases: identical coverage vectors (exact tie stays mutually non-dominated on `Shortlist`), all-zero rows dominated whenever any row passes `>= 1` fit, all rows all-zero, single-scenario comparison, `TopPerFrame` preserving all `Shortlist` rows while pruning dominated rows per frame, and `MinFrameRank`/`MaxFrameRank` with multi-fork frames and ties.
  - Concurrency determinism: `CompareCoverage` produces identical `Shortlist`, `Dominated`, `SaddleMap`, and rank ranges across 1 worker and `GOMAXPROCS` workers.
- **Negative cases:**
  - `NewFitNeighborhood` rejects NaN/Inf bounds or steps, `min > max`, `0` outside `[min, max]`, non-positive steps, and steps that do not evenly divide `min` or `max`.
  - `TargetBoxScenarios` rejects missing/non-finite nominal targets or negative/non-finite `TargetUncertainty` fields.
  - `NewFramesetReach` and `CompareCoverage` reject empty frames/sizes/forks/stems/scenarios, duplicate frame/size/fork/stem IDs or dimensions, nil seatpost or fork builder, unsupported fork travel, invalid handlebar, non-positive/non-finite `SpacerStepMm` or `StemClampHeightMm`, scenario centers where `BB→BRP` or `BRP→HandGrip` collapses to `<= 0` at minimum radial offset, and negative `Top`/`TopPerFrame`.

## Out of Scope

- Wiring fit coverage into `internal/query`, `cmd/bikegeo compare`, or `/compare` HTML and SVG saddle maps, and retiring cross-frame `compare.Rank` (Slice 31b).
- Coarse-word English summary thresholds for `/compare` (Slice 31b, calibrated using the 31a convergence readout).
- Any changes to `/bike`, `bikegeo bike`, or `internal/scoring` (retiring the weighted score on `/bike` is to be recorded in [docs/DESIGN.md](DESIGN.md#deferred-follow-ups) at Slice 31a acceptance).
- Updating [docs/DESIGN.md](DESIGN.md) Active Roadmap (handled in the post-acceptance cleanup commit per [docs/WORKFLOW.md](WORKFLOW.md)).
