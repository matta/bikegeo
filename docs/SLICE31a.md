# Slice 31a: Fit Coverage and Statewise Dominance Core

Status: Implemented 2026-12-03; awaiting review
Implementer: High — polar fit-neighborhood geometry, exact precomputed rear/front reachability parity against `FitToBRP`/`AttachFront`, statewise dominance and Pareto shortlist invariants, and catalog resolution convergence check
Review: required — geometry math, reachability parity proofs, dominance partial-order invariants, and convergence evidence

## Implementation handoff

- **Model and date:** Claude Opus 5.5, 2026-12-03.
- **Commits:**
  - `0afb437` Record the Fenrir fit targets' 1σ uncertainty
  - `73abb92` Add the fit neighborhood and target uncertainty scenarios
  - `76ca8f5` Add exact fit coverage for one frameset
  - The last commit: cross-frame coverage, statewise dominance, shortlist, frame rank ranges, pruning, and this handoff.
- **Deviations:**
  - **Hand-worked coverage case built from geometry, not a frameset.** Leveling pitches a 90° frame, so its saddle region is not an axis-aligned rectangle in DynamicWorld. The test builds `FramesetReach` from a hand-specified BRP sheet, stem base, spacer direction and stacks through the internal constructor `NewFramesetReach` calls; the parity tests cover extracting that geometry from real framesets.
  - **Cockpit hardware grouped.** `CoverageRequest` takes `Cockpit CockpitSetup` (seatpost, saddle, rail pitch, stem clamp height, stems, spacer step, handlebar), the same value `NewFramesetReach` takes, instead of flat fields. `CoverageRequest.Workers` (0 = GOMAXPROCS) was added so the determinism test can compare one worker against many.
  - **Default ranges come through `DefaultNeighborhoodSpec(angleStepDeg, distanceStepMm)`.** It fills the settled ranges with one angle step and one distance step, matching the probe's resolution pairs; the range constants are unexported.
  - **Uncertainty types.** `measurements.FitUncertainty` and `compare.TargetUncertainty` have identical fields, so a caller converts with `compare.TargetUncertainty(session.FitUncertainty)`; `measurements` (layer 4) cannot import `compare` (layer 5).
  - **Shared helpers in `compare.go`.** Row expansion, frameset mating, the row error prefix, and frame and pruning validation moved into helpers that `Rank` and `CompareCoverage` share. `Rank`'s behavior and tests are unchanged.
  - **`compare` keeps its own `fitBoundTolMm` (1e-9 mm)**, as `scoring` does; the parity tests guard agreement with `assembly`.
- **Defaults chosen where the plan was silent:**
  - Hand offsets are taken from each moved BRP, not from the target BRP, because the hands are placed relative to where the rider sits (as `FitTarget.CoupledHandGrip` does).
  - `Top` caps the combined kept list with the shortlist counted first, and never drops a shortlist row; `TopPerFrame` counts a frame's shortlist rows first and also never drops them.
  - A single-sample axis (`[0, 0]`) accepts any finite non-negative step, since it is unused.
  - "Saddle higher/lower" counts the saddle distance offset (BB to BRP, the same radial distance `Placement.SaddleHeightMm` reports).
- **Verification:**
  - `make pre-commit` passes on every commit.
  - What each new check caught when the code was broken on purpose:
    - Fenrir uncertainty: `GripYMm` set to 1.72 failed with `FitUncertainty = {... GripYMm:1.72}, want {... GripYMm:1.27}`.
    - Neighborhood: a flipped saddle angle sign failed `BRP at +1° = (12.22, 699.89), want (-12.22, 699.89)`; reversed corner sign bits failed `scenario 10 shift = [-3 1 2 0.5], want [3 1 2 -0.5]`.
    - Reach parity: a 1e-5 mm bound tolerance failed `SaddleReachable = true, FitToBRP says false`; an undilated hand envelope failed `HandReachable = false, placement says true`; a spacer direction turned 0.01° failed the linear-model check against `AttachFront`; keeping only the lower or only the upper stack around the continuous minimum failed `HandReachable = false, placement says true` and `Cover passed 862 fits, oracle 863`.
    - Hand-worked coverage: crediting hand-farther fits to hand-closer failed the `Directions` comparison (`HandFarther:{0 0} HandCloser:{6 18}`).
    - Dominance: `Dominates` without the strict-improvement requirement failed `Shortlist = [{b S F}], want [{b S F} {a S F} {a S G}]`; counting a row's own frame in its rank failed `{b T F} frame ranks = [2 4], want [2 3]`; listing dominated rows in `DominatedBy` failed `Dominated[2] = {d S F} by [... {c S G} {b T F}]`; skipping the per-frame cap, or not counting shortlist rows toward it, failed the pruning cases; ascending nominal order failed the shortlist order.
- **Resolution convergence probe:** Run on 2026-12-03 at code identical to the last commit, with a temporary `internal/query` test (deleted). Inputs: all 18 catalog frames (1312 rows), each catalog seatpost, the catalog stems, saddle (at its level rail pitch), handlebar and wheels, 1 mm spacer steps, the default fit targets, and the 49 scenarios of the Fenrir 1σ box. The reference grid is 0.1° and 1 mm (287,091 fits per scenario). Each coarser grid is compared with it: how many of its shortlist rows are on the reference shortlist, how many of the reference shortlist's frames it keeps, the largest coverage-fraction difference over every row and scenario, and wall-clock time on all cores (the setback_15 reference ran beside another test, so its time is inflated).
  - **setback_0:** reference 42 rows over 2 frames, 2 min 5 s. 0.2°/2.5 mm: 32 rows (27 on the reference shortlist), 2/2 frames, drift 0.081, 7.0 s. 0.25°/3.33 mm: 23 (23), 2/2, 0.114, 2.7 s. 0.5°/5 mm: 20 (20), 2/2, 0.224, 0.5 s.
  - **setback_15:** reference 43 rows over 7 frames, 3 min 50 s. 0.2°/2.5 mm: 33 (20), 7/7 plus Salsa Fargo, 0.091, 11.8 s. 0.25°/3.33 mm: 21 (14), 5/7 plus Tumbleweed Sunliner, 0.149, 4.8 s. 0.5°/5 mm: 7 (4), 4/7 plus Sunliner, 0.254, 0.8 s.
  - **setback_25:** reference 42 rows over 8 frames, 4 min 27 s. 0.2°/2.5 mm: 19 (12), 8/8, 0.080, 14.2 s. 0.25°/3.33 mm: 8 (6), 3/8, 0.145, 5.9 s. 0.5°/5 mm: 6 (6), 4/8, 0.241, 0.9 s.
  - **redshift_shockstop_pro:** reference 40 rows over 6 frames, 1 min 47 s. 0.2°/2.5 mm: 22 (18), 4/6 plus Fargo, 0.066, 5.3 s. 0.25°/3.33 mm: 31 (24), 5/6, 0.139, 2.2 s. 0.5°/5 mm: 33 (25), 6/6 plus Sunliner, 0.200, 0.4 s.
  - **redshift_shockstop_pro_drop_best:** reference 83 rows over 7 frames, 1 min 7 s. 0.2°/2.5 mm: 20 (19), 3/7, 0.075, 3.8 s. 0.25°/3.33 mm: 45 (40), 6/7, 0.127, 1.6 s. 0.5°/5 mm: 30 (26), 6/7, 0.187, 0.3 s.
  - **Observed:** no coarser grid reproduces the reference shortlist. Even 0.2°/2.5 mm drops up to 4 of 7 reference frames (Drop Best) and moves some row's coverage by up to 0.09, and shortlist size does not shrink steadily with coarser grids. Dominance is all-or-nothing, so the many near-ties among leading rows break differently on each grid. The reference grid takes 1 to 4.5 minutes per seatpost.
  - **Not settled:** the resolution default for Slice 31b. Options are the reference grid (too slow for a page request), something between it and 0.2°/2.5 mm (not measured), or a change to how near-ties are treated; this is Matt's call when planning Slice 31b.
- **Matt's feedback (2026-12-03) on the coverage ceiling:** The probe showed many frames tied at exactly 0.714 nominal coverage (15 of 21 saddle angle steps). On the Sklar PBJ M row checked, every hand offset passes at every reachable saddle position, and only the saddle angles +0.5° to +1° (rearward) fail at every distance: at BRP height the rails reach a region about 20 mm wide, while ±1° spans about 25 mm. Matt confirmed this is the code working as planned. The wide range is there to characterize exactly where the valid fits are, so a rider can see "I'll be able to move the saddle forward a lot", the opposite, or both, and that is valuable. If it fouls up ranking, that is a separate problem.
- **Open issues:**
  - Ties at the rail-travel ceiling (0.714 on the generic posts, 0.571 on the ShockStop) may weaken shortlist discrimination; per Matt's feedback, deal with that as a ranking question, not by narrowing the neighborhood.
  - The resolution default for Slice 31b is open (see the probe readout).

### Diff-only review, 2026-12-03

- **Acceptance.** Changes requested after reviewing `ad17e9e..f602bd4`. The reported verification was taken as given.
- **Grid can lose the nominal fit.** In `neighborhood.go`, `wholeSteps` accepts a positive span that rounds to zero steps within the division tolerance. With bounds [−1e−10, 1] and step 1, `gridAxis` returns [−1e−10, 1]. The constructor succeeds, then `Cover` panics looking for zero. Reject a nonzero span that rounds to zero and cover this case in the constructor test.
- **The fit count can overflow.** Four valid axes with 65,536 samples each fit comfortably in memory as separate axes. Their product is 2⁶⁴, so `FitCount` returns zero on a 64-bit build. Check the products during construction and return an error if an exact count cannot fit in an `int`.
- **Spacer resolution can exhaust memory.** In `reach.go`, a 30 mm maximum and a positive step of 0.000001 mm allocate about 240 MB of stack values per frameset before the constructor copies them. Several workers can make these allocations together. The reach calculation only looks up the two stacks around the minimum. Store the step, last index and clipped endpoint, and validate the index before converting it to an integer.
- **Hand-height breakdown lacks an independent check.** The hand-worked case in `reach_internal_test.go` samples only a zero hand angle. Swapping the higher and lower tallies would pass that test, the coverage-count parity test, and the comparison against `Cover` itself. Exercise both signs with different expected counts so the test catches a reversed rider-facing result.
- **Missing failure evidence.** The handoff and commit messages give observed failures for placement and ranking mutations, but omit what broke and how the tests failed for the worker-count agreement check and input-rejection checks, among others. Supply the missing evidence required by the review workflow.

### Review fixes, 2026-12-04

- **Model and date:** Claude Opus 5.5, 2026-12-04, in the commit after the review record.
- **Grid can lose the nominal fit:** `wholeSteps` now rejects a nonzero span that rounds to zero steps. The new constructor case (bounds [−1e−10, 1], step 1) failed on the old code with `NewFitNeighborhood error = <nil>, want one containing "does not divide the range minimum"`.
- **The fit count can overflow:** `NewFitNeighborhood` checks that the product of the four axis lengths fits in an `int` and otherwise returns `fit neighborhood samples too many fits to count`. The new case (65,536 samples on each axis) failed on the old code with `NewFitNeighborhood error = <nil>, want one containing "too many fits"`.
- **Spacer resolution can exhaust memory:** `FramesetReach` keeps a `spacerLadder` (step, steerer limit, last index) and computes each stack from its index, as `min(k × step, limit)`, the value build fitting offers. The last index is settled in floating point and rejected above `math.MaxInt32` before conversion to `int`.
  - `TestFramesetReachFineSpacerStep` (1e-6 mm step) failed on the old code with `NewFramesetReach allocated 1442361472 bytes for a 1e-6 mm spacer step, want under 16 MiB`. Appending to the slice cost more than the review's 240 MB estimate.
  - The new rejection case (1e-300 mm step) never finished on the old code: the old stack loop appended without end, and the run was stopped by hand.
  - The existing parity tests still pass, including the stack-list comparison for 30, 27.5 and 0 mm limits.
- **Hand-height breakdown:** `TestFramesetReachHandAngleWorked` samples hand angles −4° to +4° at one saddle position, with expected counts of 1 of 2 above the target and 2 of 2 below, worked by hand in its comment. Swapping the higher and lower tallies failed with `HandHigher:{Passed:2 Total:2} HandLower:{Passed:1 Total:2}`.
- **Missing failure evidence:** each check below was broken on purpose, and this is how it failed.
  - `TestCompareCoverageWorkersAgree`:
    - Parallel workers claiming row indices in strides of the worker count left rows unfilled, and the parallel run panicked: `index out of range [0] with length 0`, from sorting a row with no counts.
    - A row variable shared by every worker (a data race) passed in three plain runs. Under `go test -race` it failed with `race detected during execution of test`. `make pre-commit` does not run the race detector, so this check catches lost or misplaced rows but not races. The package passes `go test -race`.
  - `TestNewFitNeighborhoodRejects`: dropping the `hi < 0` half of the contains-0 check failed `NewFitNeighborhood error = <nil>, want one containing "must contain 0"`. Dropping the whole check made the constructor panic (`makeslice: cap out of range`) before the assertion.
  - `TestTargetBoxScenariosRejects`: accepting negative σ failed `TargetBoxScenarios error = <nil>, want one containing "not negative"`.
  - `TestNewFramesetReachRejects`: accepting duplicate stems failed `NewFramesetReach error = <nil>, want one containing "stem 1 duplicates"`; skipping the uncountable-ladder check failed the 1e-300 mm case with `error = <nil>, want one containing "spacer step"`.
  - `TestFramesetReachCoverRejects`: dropping the scenario index from `Cover`'s error failed `Cover with a collapsing scenario: error = BRP to HandGrip distance 3 mm collapses ...`.
  - `TestCompareCoverageRejects`: accepting a negative `Top` failed `CompareCoverage error = <nil>, want one containing "top must be 0 or more"`.
  - `TestPolarCenterRejectsCollapsedDistance`: skipping the hand distance check failed `newPolarCenter error = <nil>, want a collapsed hand distance`.
  - `TestCompareCoverageRowsMatchFramesetReach`: building every fork unsagged failed `row {surly-krampus L fox34_120-534x44} = [357 308 ...] at 20% sag, FramesetReach says [374 375 ...]`.
  - `TestCompareCoverageInvariants`: leaving dominated rows unsorted failed `rows {surly-krampus L surly_krampus_483} then {surly-krampus L fox34_120-534x44} are out of order`.
  - `TestCompareCoveragePruningKeepsShortlist`: letting `Top` ignore the shortlist failed `Top 1 kept 1 dominated rows beside a 1-row shortlist`.
  - `TestDominatesIsStrictPartialOrder`: `Dominates` without strict improvement failed `[1 0 2] dominates itself`.
  - `TestFitNeighborhoodSamples`: a grid loop that stops one sample early failed `SaddleAngles = [-1 -0.5 0 0.5], want [-1 -0.5 0 0.5 1]`.
  - The spacer ladder returning only the lower stack around the continuous minimum failed `HandReachable(440.38, 733.12) = false, placement says true`.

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
