# `bikegeo` v2.0 Charter

This charter sets the starting architecture, agent-trust guardrails, and exit criteria for the `bikegeo` v2.0 exploration. It sits under the active Engineering Goal in [DESIGN.md](DESIGN.md) and starts as a **bounded, falsifiable Rust spike** in `v2/` alongside v1, keeping v1 intact as the reference oracle before committing to a full port or standalone repository.

---

## 1. Dual Purpose

- **Axis A — Product & Representation:** Replace v1's Cartesian targets, single-point scoring remnants, URL-query god-object, and static SSR templates with biomechanical fit coordinates, exact 2D reachability geometry, visual-first comparison overlays, and declarative TOML data — while preserving v1's geometric and physical correctness.
- **Axis B — Agent-Driven Development & Trust:** Establish high human trust in agent-written engineering code at low review cost, replacing multi-stage Markdown audit binders and code-level cross-agent review loops with compile-time invariants, visual diffs, and executable physical oracles.

---

## 2. Axis A: Domain & Architecture Decisions

- **Language & Style — Boring, value-oriented Rust:** Implement the spike directly in Rust (`v2/`) and evaluate it against existing v1 Go code and tests. Use lightweight unit newtypes (`Mm`, `BrpAngle`, `SagPct`), simple `enum`s, and flat modules; the type-level rules (point vs. vector, part-local vs. world) are in section 6. Explicitly ban deep trait hierarchies, heavy unit crates (`uom`), unnecessary lifetimes, or type-level gymnastics.
- **Typed Library Errors (`thiserror`):** Library modules use `thiserror` v2 with typed error enums separating pure-core errors (`BikeError`) from I/O and TOML parsing errors (`DataError`), with no `Result<_, String>` or `anyhow` in library code (CLI binaries may use `anyhow` at top-level entrypoints).
- **Biomechanical Fit Coordinates:** Express saddle targets as **BRP height + BRP angle** in frame-chart convention (slacker = rearward, steeper = forward; e.g., `73.33°` at `754.1 mm`). Keep raw workshop measurements and their uncertainties in Cartesian coordinates strictly at the ingestion boundary.
- **Explicit Hand-Target Coupling:** Represent the saddle-to-hand relationship as an explicit `enum` per experiment — `CoupledToBrp` for whole-fit comparisons vs. `FixedHands` for saddle-only fixed-stem ride trials. Accidental uncoupled world-coordinate shifts become unrepresentable, while real fixed-stem trials remain first-class.
- **Core Kinematics & Reachability:** Use concrete bike-domain parts and composable verbs; the target shape (parts with features, assemblies of connections, operations as functions) is section 6. Compute **exact 2D reach geometry** (convex BRP parallelogram, exact arc-polygon intersection for saddle travel, stem-spacer grip segments/capsules) with **on-demand concrete setup reconstruction** (concrete settings for passes, explicit failing constraint for misses), cross-checked against both a brute-force oracle and v1's discrete coverage grid.
- **Declarative Data & Interface:** Store frames, parts, and the rider record (`rider_fit.toml`: confirmed equipment, dated workshop sessions with uncertainty, and dated ride trials with provenance) in schema-validated TOML files. Drive the spike through typed Rust library calls and a thin JSON/SVG CLI; defer Python (`PyO3`) and SQL (`DuckDB`/`Polars`) layers until the core Rust API stabilizes.
- **Visualization First:** Emit deterministic, self-contained SVGs directly from core scene primitives — serving both human intuition and git-diffable visual verification. Defer an interactive WASM browser viewer until the core model proves itself.
- **3D Workshop Metrology (`geosolve`):** Leave v1's Go `geosolve` untouched during the spike and consume its settled Fenrir survey session via `rider_fit.toml`. Decide after the spike whether to generalize `geosolve` in Rust or replace it with a small Python/SciPy script.

---

## 3. Axis B: Agent-Trust & Guardrail Architecture

- **Compile-time safety rails over prose rules:** Encode point vs. vector, part-local vs. world frames, physical units, and valid outcome variants in the type system so invalid combinations fail to compile and diffs are reviewable from function signatures. Load state is runtime-tagged data checked when compared (section 6E).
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

---

## 6. Target Architecture (Planned)

This is the settled target for the next phase; each piece moves into crate and module doc comments as it lands, per [AGENTS.md](../AGENTS.md).

### A. Why

- **Read like a rider or mechanic:** a seatpost is a shaft with a clamp (possibly offset) and a saddle rotation point; a saddle has rails at an angle to its top; a stem is a steerer bore and a bar bore with an angle and distance between them. Putting a bike together is like CAD mates or Lego, and the code should say so.
- **One representation for every operation:** v1 Go grew separately vetted subsystems that answer overlapping questions about one mechanism: `assembly/` and its fitting solvers (`SolvePlanar2DoF`, `fitBox`, `FitToGrip`, `FitPostSetback`), `scoring/` (`build_fitting`, `FitFrontBuilds`), `compare/` (`brp_reach`, `reach`, `neighborhood`, `coverage`, `dominance`), and `survey/` with its own 3D world. Current v2 has one path per chain, but it is organized around joints and coordinate types rather than parts and features, so it reads unlike how anyone thinks about the bike.

### B. Plain data plus functions

- **Composition, not object orientation:** like ECS components and systems, data values carry no behavior beyond construction and validation, and operations are free functions in their own modules. Reason: a new operation then never needs to touch part code.
- **Data values:**
  - **Spec:** catalog dimensions plus provenance, one enum variant per part kind.
  - **Features:** named feature poses, each with a kind, in the part's local space.
  - **Sketch:** outline primitives in part-local space. Drawing data stays separate from features so geometry never depends on how a part is drawn.
  - **Connection:** two feature references and a joint.
  - **Assembly:** part ids plus connections; it describes the options.
  - **Settings:** one value per joint; it is the choice.
  - **Placement:** part id to world transform, tagged with its load case.
  - **Goal and Measurement:** each tagged with its load case.
- **Functions:** `features(spec)`, `sketch(spec)`, `place(assembly, settings) -> Placement`, `sag(placement, load) -> Placement`, `fit(assembly, goals) -> Settings`, `reach(...)`, `coverage(...)`, `render(assembly, placement, view) -> Scene`.
- **Compose by id, never embed copies:** today `RearAssembly`, `FrontAssembly`, and `Build` each hold their own `Frameset`. Referring by id keeps one owner for each part and lets sub-assemblies share it.
- **Prefer data over traits:** parts produce a `Sketch` rather than implementing a `Draw` trait. Add a trait only where several real implementations swap at runtime, such as SVG now and a WASM renderer later.
- **Trade-off, stated plainly:** adding a part kind touches its `features` and `sketch` arms; adding an operation touches no part code. Operations have grown far more often than part kinds in this project, so this side is chosen.

### C. Parts

- **Features are canonical:** a chart Spec and a survey Measurement are two ways to build Features, so both feed everything downstream the same way.
- **Spec stays attached:** it is kept for display and provenance and records the state it was quoted in (unloaded, at sag, or at a nominal eccentric-BB position). Building features undoes that state, so features describe the part itself, independent of load and settings.

### D. Connections

- **Lego-style feature kinds:** `SteererTube`, `SteererBore`, `BarClamp`, `RailClamp`, and so on, as a plain runtime enum checked once when an Assembly is built, with clear errors. Reason: type-level ports would make assemblies static types, which blocks ad hoc sub-assemblies (a saddle and post alone) and uniform rendering.
- **Joint kinds:** `Fixed`, `Slide { range }`, and rotating joints (an eccentric BB now; pivots for full suspension later).
- **An assembly is a tree:** a closed linkage, such as a full-suspension rear, is encapsulated as one sub-assembly. Its loop is solved inside one function that exposes one input (shock stroke) and one output (rear axle on the front triangle), so the outer tree stays a tree.

### E. Load as a pipeline

- **Only placements change with load:** part-local geometry and settings never do. A clamped saddle keeps its bolt angle when you sit, and insertion, rail offset, and spacers don't change either.
- **Pipeline:** `place` gives an unloaded Placement; `sag(.., seated)` gives a seated Placement. Sag steps: rear linkage (when present), fork sag, ground mate leveling, post deflection.
- **Tag and check:** load case is a field on Placement, Goal, and Measurement; comparing one against another asserts the cases match. Variable names carry the state (`unloaded`, `seated`).
- **Why not types:** the static/dynamic phantom types were added because agents misapplied the distinction. A tagged field with a runtime check, visible in TOML (for example `load = "unloaded"` on a measurement), is easier to audit than a type parameter through every signature, and it generalizes beyond two fixed states.
- **Limit:** this works because sag does not depend on settings. If sag ever depended on fit, fit would have to iterate.

### F. Fit

- **Signature:** `fit(assembly, goals) -> Settings`; the assembly never sees goals.
- **Method:** walk the tree from the frame outward and solve each joint in the goal's load state. Slides and clamp angles are closed form (saddle bolt angle = target seated rail angle - seated cradle heading). A rotating fit variable such as an eccentric BB is a one-variable sweep, with the slides solved in closed form at each angle.
- **Rider-chosen joints are fit variables, whatever their kind:** solving seated clamp angles here replaces `DynamicAngleClamp`.
- **Reach regions derive from the joints:** the BRP parallelogram from two slides, swept along the EBB arc when present, so reach stays exact.
- **No general numeric solver in the core:** a small generic solver is acceptable only as a test oracle or inside an encapsulated linkage loop.

### G. Datum

- **Measure from a named feature:** fit coordinates are measured from the BB spindle, not the world origin, and the ground mate does not assume BB at (0,0).
- **One model for both BB kinds:** a concentric BB is an eccentric BB with zero offset. The Jones LWB frame, a candidate, uses an EBB and is geared; the rider chooses where in its range it sits.

### H. Types

- **Keep:** point vs. vector, one split between part-local and world, and the unit newtypes.
- **Drop:** per-joint coordinate types and static/dynamic types.

### I. Visualization

- **First milestones, all from the same Assembly + Placement:**
  - An assembled side view with parts drawn from their own sketches and connections marked.
  - Sub-assembly views, such as saddle + post.
  - An exploded view pushing parts apart along their connection axes.
  - Overlays of unloaded vs. seated, and of an EBB at its range limits.
- **Reason:** seeing the assembly steps is the main human review artifact for a new part.

### J. Migration

Small reviewed steps, each keeping the v1 oracle parity test, brute-force reach sampler, proptest physical laws, and SVG snapshots passing unchanged:

- **1:** record this design.
- **2:** geometry types to point/vector plus local/world, with load case as a runtime tag.
- **3:** parts as Spec + `features()` + `sketch()` with a feature-kind enum.
- **4:** Assembly, Connection, Settings, and `place()`, with the datum at the BB spindle.
- **5:** the `sag()` pipeline, replacing static/dynamic types and `StaticTransfer`.
- **6:** `fit(assembly, goals)` with reach derived from joints, replacing `DynamicAngleClamp`.
- **7:** renderers.
- **Survivors:** the current mates (`BoundedSlide`, `LoadDeflection`, `RigidMate`) survive as joint kinds; per-joint coordinate types and `DynamicAngleClamp` do not.
