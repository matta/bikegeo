# Slice 29: Fit Audit Stage 4 — Inverse Fitting

Status: Implemented 2026-12-03; awaiting review
Implementer: High — inverse-fitting geometry proofs, boundary/clipping invariants, and counterexample grid verification
Review: required — geometry math, boundary optimization logic, and any solver regression fixes

## Implementation handoff

- **Implementer.** Codex (GPT-6), 2026-12-03. Solver and regressions in `3a7fc2b`. This commit records the audit and updates the tracker.
- **Deviations.** The production full-bike composition named `ApplyFitting` in the plan now lives in `query.Bike.Evaluate`. The audit traces that path. No change to the physical model.
- **Verification.** `go vet ./...`, `go test ./...` and `make pre-commit` passed. The [stage note](fit-audit/04-inverse-fitting.md) records all scratch grid cases and outcomes. The scratch file was removed.
- **Failure evidence.** Before the fixes, both priorities accepted NaN and infinite targets. Nearest reported only stem spacers at the near corner. A near-horizontal edge returned 0 mm instead of the height match at 50000 mm. On a grazing diagonal the solver returned a horizontal miss of 12.0000000012 mm despite a legal gate passage. As a negative control for the forward-build round trip, displacing the front sheet’s length probe by 1 mm produced a 1 mm forward-check error on the slack frame. The original probe was restored.
- **Open issues.** Geometry review is required. Stage 5 owns the ranking half of T6.

## Goal

Audit `bikegeo`'s inverse-fitting layer on the post-Phase 2 code and write [docs/fit-audit/04-inverse-fitting.md](fit-audit/04-inverse-fitting.md) with explicit verdicts on **T5** (saddle-to-cockpit coupling) and the **solver half of T6** (`fitBox` / `SolvePlanar2DoF` optimality over the continuous feasible region), fixing any localized solver defects or unguarded edge cases with committed regression tests.

## Laws Relied On

- **2-DoF affine solver and boundary objectives:** `SolvePlanar2DoF`, `fitBox`, `PriorityNearest`, `PriorityBRPGate`, `fitBoundTolMm`, and `fitDirectionTol` in [internal/assembly/dof.go](../internal/assembly/dof.go).
- **Saddle-to-cockpit coupling, gates, and continuous front/setback fitting:** `FitTarget.CoupledHandGrip`, `FitGateBrpYMm`, `FitGateBrpXMm`, `FrontCockpitDoF.FitToGrip`, `(*Build).FitPostSetback`, `Fitting.BrpMiss`, and `Fitting.GripMiss` in [internal/assembly/fitting.go](../internal/assembly/fitting.go).
- **Bounded rear fitting and full-bike composition:** `RearCockpitDoF.FitToBRP` and `ApplyFitting` in [internal/assembly/bike.go](../internal/assembly/bike.go).
- **Audit method, evidence labels, and stage note structure:** [docs/fit-audit/README.md](fit-audit/README.md).

## Key Decisions

- **Exact affine correspondence:** Prove that holding rail pitch (rear) or stem angle (front) fixed on a leveled dynamic frameset makes BRP and HandGrip exact affine functions of their two slide joints, so `Planar2DoF` matches forward `Build.Place(bounds.Dynamic)` identically rather than approximately.
- **Full-domain optimality proofs:** Derive and verify both `fitBox` objectives over the entire feasible parallelogram (interior, edges, corners, and half-infinite rays for `FitPostSetback`'s `[0, +∞)` setback), including parallel-axis rejection (`ok = false`) and `LimitedBy` reporting at bounds within `fitBoundTolMm`.
- **Independent counterexample probe:** Use a temporary `internal/assembly/scratch_stage4_test.go` to sample dense legal `(valA, valB)` grids across normal and boundary/degenerate cases and verify no grid point beats `SolvePlanar2DoF` under its caller's objective. Record exact inputs and outcomes as `Observed` in the stage note, then delete the scratch file.
- **Defects vs. redesigns:** Fix localized solver bugs or missing guards directly with committed regression tests (passing `make pre-commit`). Record any larger physical or model redesign as a finding in the stage note rather than widening scope mid-audit.

## Rough Commit Split

Each commit must pass `make pre-commit` (code commits) or keep links and formatting clean (doc-only commits).

1. **Solver fixes and regression tests (if any defects or unguarded edge cases are found):** Fix localized bugs in `internal/assembly` and add committed regression tests in `internal/assembly/*_test.go`.
2. **Stage 4 audit note and tracker update:** Add `docs/fit-audit/04-inverse-fitting.md` (with `Proved`, `Tested`, `Observed`, and `Assumed` labels and T5/T6 verdicts) and update the Stage 4 status in `docs/fit-audit/README.md`.

## High-Level Test Cases

- **Affine sheet exactness:** `Planar2DoF` predictions match forward `Build.Place(bounds.Dynamic)` across interior and clamped points on steep, nominal, and slack frame geometries.
- **`PriorityNearest` optimality:** Solved `(valA, valB)` minimizes Euclidean miss across interior, single-bound, corner, and half-bounded setback (`[0, +∞)`) targets, with no denser grid sample beating it.
- **`PriorityBRPGate` optimality:** Finds a gate-passing point (`|ΔY| ≤ 2 mm`, `|ΔX| ≤ 10 mm`) whenever the gate rectangle intersects the feasible parallelogram's interior, edge, or corner; when disjoint, minimizes `(|ΔY|, |ΔX|)` lexicographically, including near-horizontal and near-vertical edges near `fitDirectionTol`.
- **T5 saddle-to-cockpit coupling:** Clamped saddle shifts the cockpit target to `placedBRP + (HB_target − BRP_target)`; `BRP == nil` leaves `HandGrip` uncoupled; `BrpMiss()` and `GripMiss()` match forward placement with the documented sign convention (`target − placed`).
- **Negative cases:** Parallel axes return `ok = false` / an error; non-finite targets are rejected; solved parameters stay inside `BoundedRange`; `LimitedBy` is `nil` whenever the target is reached (including on a bound within `fitBoundTolMm`).

## Out of Scope

- `scoring.FitBuilds`, discrete stem/spacer search, scoring weights/tiers, and target or chart sensitivity sweeps (Stage 5).
- Removing displaced-saddle / T5 coupling behavior or replacing `internal/scoring` with utility scoring.
- Updating `docs/DESIGN.md` Active Roadmap (handled in the post-acceptance cleanup commit per `docs/WORKFLOW.md`).
