# `bikegeo` v2.0 Charter

This charter sets the starting architecture, agent-trust guardrails, and exit criteria for the `bikegeo` v2.0 exploration. It sits under the active Engineering Goal in [DESIGN.md](DESIGN.md) and starts as a **bounded, falsifiable Rust spike** in `v2/` alongside v1, keeping v1 intact as the reference oracle before committing to a full port or standalone repository.

---

## 1. Dual Purpose

- **Axis A — Product & Representation:** Replace v1's Cartesian targets, single-point scoring remnants, URL-query god-object, and static SSR templates with biomechanical fit coordinates, exact 2D reachability geometry, visual-first comparison overlays, and declarative TOML data — while preserving v1's geometric and physical correctness.
- **Axis B — Agent-Driven Development & Trust:** Establish high human trust in agent-written engineering code at low review cost, replacing multi-stage Markdown audit binders and code-level cross-agent review loops with compile-time invariants, visual diffs, and executable physical oracles.

---

## 2. Axis A: Domain & Architecture Decisions

- **Language & Style — Boring, value-oriented Rust:** Implement the spike directly in Rust (`v2/`) and evaluate it against existing v1 Go code and tests. Use phantom coordinate spaces (`Point<StaticWorld>`, `Point<DynamicWorld>`, etc.), lightweight unit newtypes (`Mm`, `BrpAngle`, `SagPct`), simple `enum`s, and flat modules. Explicitly ban deep trait hierarchies, heavy unit crates (`uom`), unnecessary lifetimes, or type-level gymnastics.
- **Typed Library Errors (`thiserror`):** Library modules use `thiserror` v2 with typed error enums separating pure-core errors (`BikeError`) from I/O and TOML parsing errors (`DataError`), with no `Result<_, String>` or `anyhow` in library code (CLI binaries may use `anyhow` at top-level entrypoints).
- **Biomechanical Fit Coordinates:** Express saddle targets as **BRP height + BRP angle** in frame-chart convention (slacker = rearward, steeper = forward; e.g., `73.33°` at `754.1 mm`). Keep raw workshop measurements and their uncertainties in Cartesian coordinates strictly at the ingestion boundary.
- **Explicit Hand-Target Coupling:** Represent the saddle-to-hand relationship as an explicit `enum` per experiment — `CoupledToBrp` for whole-fit comparisons vs. `FixedHands` for saddle-only fixed-stem ride trials. Accidental uncoupled world-coordinate shifts become unrepresentable, while real fixed-stem trials remain first-class.
- **Core Kinematics & Reachability:** Use concrete bike-domain types (`Frameset`, `Seatpost`, `Saddle`, `Cockpit`, `Build`) and composable verbs rather than a generic mechanism graph. Compute **exact 2D reach geometry** (convex BRP parallelogram, exact arc-polygon intersection for saddle travel, stem-spacer grip segments/capsules) with **on-demand concrete setup reconstruction** (concrete settings for passes, explicit failing constraint for misses), cross-checked against both a brute-force oracle and v1's discrete coverage grid.
- **Declarative Data & Interface:** Store frames, parts, and the rider record (`rider_fit.toml`: confirmed equipment, dated workshop sessions with uncertainty, and dated ride trials with provenance) in schema-validated TOML files. Drive the spike through typed Rust library calls and a thin JSON/SVG CLI; defer Python (`PyO3`) and SQL (`DuckDB`/`Polars`) layers until the core Rust API stabilizes.
- **Visualization First:** Emit deterministic, self-contained SVGs directly from core scene primitives — serving both human intuition and git-diffable visual verification. Defer an interactive WASM browser viewer until the core model proves itself.
- **3D Workshop Metrology (`geosolve`):** Leave v1's Go `geosolve` untouched during the spike and consume its settled Fenrir survey session via `rider_fit.toml`. Decide after the spike whether to generalize `geosolve` in Rust or replace it with a small Python/SciPy script.

---

## 3. Axis B: Agent-Trust & Guardrail Architecture

- **Compile-time safety rails over prose rules:** Encode coordinate frames, physical units, static/dynamic load states, and valid outcome variants in the type system so invalid combinations fail to compile and diffs are reviewable from function signatures.
- **Deterministic SVG visual diffs:** Make reference SVGs a standard test/review artifact. A flipped sign, tilted rail, wrong offset direction, or implausible reach patch should be obvious in seconds on an overlaid diagram.
- **Property-based physical laws + tiny brute-force oracles:** Verify kinematics with randomized invariant tests (rigid distances preserved across static/dynamic placement, monotonic fork-A2C -> slacker seat angle, `forward(inverse(target)) == target` when unconstrained) and verify exact 2D reach geometry against an obvious ~20-line brute-force forward-kinematics sampler in the test suite.
- **Scoped cross-agent review:** Restrict multi-model review strictly to **physical premises and architecture forks** before implementation. Do not run code-level cross-agent audits to establish trust in routine diffs.
- **Lean governance:** Retire multi-stage audit binders, numbered `Q#` ruling ledgers, and heavy rolling-wave slice review loops. Keep the evidence vocabulary (`Proved`, `Tested`, `Observed`, `Measured`, `Assumed`) lightly for physical claims; let code, tests, visual diffs, and schema-validated TOML serve as the single authority.

---

## 4. First Falsifiable Spike: Scope & Exit Criteria

- **Scenario:** Model three frames — **Otso Fenrir Stainless**, **Surly Krampus XL**, and **Seven Rev 2** — across the **455 mm and 460 mm** ride-trial landmarks (with representative forks, seatposts, and cockpit options) so the spike exercises all three fit outcomes: a reachable setup with concrete stem/spacer settings, a rail-stop miss, and a reachable saddle with a hand miss.
- **Exit Criteria (must pass on both axes before porting further):**
  - **v1 Oracle Parity:** Reproduces v1 Go outputs for the three frames within stated tolerances; any physical divergence must cite a measurement, published dimension, or independent invariant.
  - **Automated Trust Verification:** Property-based physical-law tests and the ~20-line brute-force sampler oracle pass cleanly against the exact 2D reachability implementation.
  - **Visual Clarity:** Generates deterministic **BB-anchored multi-frame overlay** (BRP parallelograms, fixed-height BRP arc, 455/460 landmarks, hand reach patches, and measurement uncertainty ellipse) and **fork-A2C / sag sensitivity** SVGs that make the Fenrir / Krampus XL / Rev 2 comparison readable at a glance.
  - **Human Diff-Review Test:** On two realistic follow-up diffs — (1) switching `CoupledToBrp` to `FixedHands` on a trial, and (2) editing a frame or target in TOML — Matt can predict which physical points move and trust the change from Rust signatures, test output, and SVG visual diffs **without** running a second AI model to audit the code.

---

## 5. Spike Status (Passed — 2026-12-06)

- **Overall verdict:** **Passed (Go)** — approved by Matt on `2026-12-06` across commits `de86113`, `b57adb3`, `841323f`, and `a67059c` (`v2/`).
- **v1 Oracle Parity (Passed):** [v1_oracle_test.rs](../v2/crates/bikegeo-data/tests/v1_oracle_test.rs) reproduces [oracle.json](../v2/tests/oracle.json) for the 2026-11-30 Fenrir survey session, all 4 static+dynamic forward builds, all 7 coverage snapshots (`< 1e-5` angle parity, exact `651`/`0` passing hand counts), and all three fit outcomes (`Reachable`, `RailLimit`, `HandsOutOfRange`).
- **Automated Trust Verification (Passed):** [physical_laws_test.rs](../v2/crates/bikegeo-core/tests/physical_laws_test.rs) and [reach_oracle_test.rs](../v2/crates/bikegeo-core/tests/reach_oracle_test.rs) pass randomized physical-law invariants, inverse-forward roundtrips (`< 1e-9 mm`), and the brute-force forward-kinematics sampler oracle.
- **Visual Clarity (Passed):** Deterministic zero-dependency SVGs in [bb_fit_envelope_overlay.svg](../v2/tests/snapshots/bb_fit_envelope_overlay.svg) and [fork_a2c_sag_sensitivity.svg](../v2/tests/snapshots/fork_a2c_sag_sensitivity.svg) are snapshot-tested in [svg_snapshots_test.rs](../v2/crates/bikegeo-svg/tests/svg_snapshots_test.rs).
- **Human Diff-Review Test (Passed):** Exercised via [bikegeo-cli](../v2/crates/bikegeo-cli/src/main.rs) on both required diffs without a second-model code audit:
  - **Diff 1 (`CoupledToBrp` -> `FixedHands` on `455mm` trial):** Verified identical `brp_mm`, `target_grip_mm` pinned at `(453.8, 743.0) mm` instead of shifting to `(458.5, 744.4) mm`, and predictable stem/spacer updates on Krampus XL and Seven Rev 2, confirmed in both JSON and before/after overlay SVGs.
  - **Diff 2 (1-line TOML edit — hypothetical Seven Rev 3 with `seat_tube_angle_deg = 73.0 -> 72.5` at fixed `ETT = 639.0 mm`):** Verified Fenrir and Krampus stayed untouched while Seven's reachable `BrpAngle` band shifted slacker by `~0.48°`, moving `460mm` from `RailLimit` (`-0.150°`) to `Reachable`.
  - **Visual-review feedback loop validated:** Matt's direct SVG inspection caught three real defects (missing written `HandGrip` coordinate readout on the overlay, overlapping fork marker labels under `ENVE 492`, and `"BRP Seat Angle"` terminology), all fixed and renamed to `BrpAngle` / `brp_angle` in `a67059c`.
