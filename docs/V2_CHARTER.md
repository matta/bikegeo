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
  - **Spec:** catalog dimensions as numbers, each with a provenance enum (section 6C), one enum variant per part kind.
  - **Features:** named feature poses, each with a kind and interface data, in the part's local space.
  - **Sketch:** outline primitives in part-local space. Drawing data stays separate from features so geometry never depends on how a part is drawn.
  - **Connection:** two feature references and a joint.
  - **Assembly:** one build: its parts, their connections, and each adjustment's range. Choosing among catalog options (stems, posts, forks, sizes) means enumerating assemblies, not widening one.
  - **Settings:** one value per joint; it is the choice within one assembly.
  - **Placement:** body id (parts and their sub-bodies) to world transform, tagged with its load case.
  - **Goal and Measurement:** each tagged with its load case; a Measurement also records the body it was taken on.
  - **FitFrame:** the BB spindle position and load case that fit quantities are measured from (section 6G).
  - **FitOutcome:** the result of `fit` (section 6F).
- **Functions:** `features(spec)`, `sketch(spec)`, `place(assembly, settings, load) -> Placement`, `transfer(static_placement, dynamic_placement, body, point) -> point`, `fit_frame(dynamic_placement) -> FitFrame`, `fit(assembly, goals) -> FitOutcome`, `reach(...)`, `coverage(...)`, `render(assembly, placement, view) -> Scene`.
- **Compose by id, never embed copies:** today `RearAssembly`, `FrontAssembly`, and `Build` each hold their own `Frameset`. Referring by id keeps one owner for each part and lets sub-assemblies share it.
- **Prefer data over traits:** parts produce a `Sketch` rather than implementing a `Draw` trait. Add a trait only where several real implementations swap at runtime, such as SVG now and a WASM renderer later.
- **Trade-off, stated plainly:** adding a part kind touches its `features` and `sketch` arms; adding an operation touches no part code. Operations have grown far more often than part kinds in this project, so this side is chosen.

### C. Parts

- **Features are canonical:** a chart Spec and a survey Measurement are two ways to build Features, so both feed everything downstream the same way.
- **Spec stays attached:** it is kept for display and provenance and records the state it was quoted in (static, dynamic, or at a nominal eccentric-BB position). Building features undoes that state, so features describe the part itself, independent of load and settings.
- **What undoing means varies:** for a rigid hardtail, undoing a chart quoted at sag is only a rotation, which ground leveling cancels. Undoing a nominal eccentric-BB position, or full-suspension sag, genuinely moves features relative to the frame.
- **Provenance is per value:** each Spec value carries a small `Copy` enum (`Published`, `Measured`, `Derived`, `Assumed`, `Hypothesis`) and optionally a small `Copy` source id. Details such as a chart URL or workshop session live in `bikegeo-data`, keyed by that id, so the core Spec stays numeric and `Copy`. Reason for per value, not per part: one frame mixes published and derived numbers. It lets results that depend on a hypothesis be excluded, separates chart rounding from measurement uncertainty, and lets SVGs mark assumed values.
- **Deflecting parts are two rigid bodies:** a part that deflects under load is a pair of sub-bodies joined by a `LoadDeflection` joint: a suspension fork's crown and steerer vs. its lowers, and a linkage seatpost's shaft vs. its cradle. Each Measurement records which body it was taken on, because a point on the lowers moves under load and a point on the crown does not.
- **Wheels are parts:** a wheel attaches at an axle feature, so wheel radius, including mixed wheel sizes, lives in the assembly and ground leveling needs no extra radius parameter.

### D. Connections

- **Lego-style feature kinds with interface data:** `SteererTube`, `SteererBore`, `BarClamp`, `RailClamp`, and so on, as a plain runtime enum checked once when an Assembly is built, with clear errors. Reason: type-level ports would make assemblies static types, which blocks ad hoc sub-assemblies (a saddle and post alone) and uniform rendering.
- **Features carry the data that decides a fit:** rail length and rail clamp length, bore, cup, and steerer standards, insertion limits, and similar.
- **Compatibility and ranges come from both sides:** making a connection computes them. The insertion range comes from the frame and the post, the rail slide range from rail length and clamp length, and the headset check from bore, cup, and steerer.
- **Joint kinds:** `Fixed`, `Slide { range }`, `LoadDeflection`, and rotating joints (an eccentric BB, saddle tilt, the stem-to-bar interface; pivots for full suspension later). Each joint is one simple kind.
- **The saddle clamp is a clamp-head sub-body:** a rotating joint (tilt) and then a slide (rail offset), so neither joint needs to be compound.
- **An assembly is a tree:** a closed linkage, such as a full-suspension rear, is encapsulated as one sub-assembly. Its loop is solved inside one function that exposes one input (shock stroke) and one output (rear axle on the front triangle), so the outer tree stays a tree.

### E. Load as an argument to `place`

- **Only placements change with load:** part-local geometry and settings never do. A clamped saddle keeps its bolt angle when you sit, and insertion, rail offset, and spacers don't change either.
- **One walk:** `place(assembly, settings, load)` returns a Placement for the static or dynamic load case. Deflection joints read the load; the full-suspension linkage loop solve and ground leveling happen inside the same walk.
- **Two calls, one build:** static and dynamic placements come from the same assembly and settings, so a bike cannot be sagged twice or sagged with different settings.
- **`transfer`:** `transfer(static_placement, dynamic_placement, body, point)` moves a workshop measurement from static to dynamic using that body's two transforms. It replaces `StaticTransfer`.
- **Why not a separate sag step:** fork sag changes frame pitch, which moves every part, so sag is always a full re-placement anyway.
- **Tag and check:** load case is a field on Placement, Goal, Measurement, and FitFrame; comparing one against another checks that the cases match. Variable names carry the state (`static_placement`, `dynamic_placement`).
- **The tag lives at the boundary:** comparisons happen on tagged values. A raw world point pulled out of one loses its tag, so extract late.
- **Mismatches from input are errors:** a load-case mismatch that comes from input returns a typed `BikeError`, not a panic; a panic is for a bug (per [AGENTS.md](../AGENTS.md)).
- **Why not types:** the static/dynamic phantom types were added because agents misapplied the distinction. A tagged field with a runtime check, visible in TOML (for example `load = "static"` on a measurement), is easier to audit than a type parameter through every signature, and it generalizes beyond two fixed states.
- **Limit:** this works because deflection does not depend on settings. If it ever did, fit would have to iterate.

### F. Fit

- **Signature:** `fit(assembly, goals) -> FitOutcome`; the assembly never sees goals.
- **Outcome:** settings on a pass; on a miss, the clamped settings plus the miss reason. Misses are normal outcomes that callers and SVGs need, not errors.
- **Method:** walk the tree from the frame outward and solve each joint in the goal's load case. Slides and clamp angles are closed form (saddle bolt angle = target dynamic rail angle - dynamic cradle heading). A rotating fit variable such as an eccentric BB is a one-variable sweep, with the slides solved in closed form at each angle.
- **Rider-chosen joints are fit variables, whatever their kind:** solving dynamic clamp angles here replaces `DynamicAngleClamp`.
- **Bar orientation is a goal:** the stem-to-bar interface is a rotating joint, and fit includes a dynamic bar-orientation goal (today's convention: level), solved the same way as saddle tilt.
- **Hand fitting is a projection:** spacers are discrete steps, so the hands are fit by projecting onto the available steps and scoring against the grip oval, not by an exact point solve.
- **Eccentric BB couples the ends:** one EBB angle shifts the seat tube and head tube together relative to the spindle, so under `CoupledToBrp` it must satisfy the rear and front goals together.
- **Rear tie-break:** the rear has three variables (insertion, rail offset, EBB angle) for two BRP coordinates, so fit picks the setting that maximizes the smallest margin to any stop (insertion, rails, spacers, EBB range). Reason: it is the most robust to fit uncertainty.
- **Reach regions derive from the joints:** the BRP parallelogram from two slides, swept along the EBB arc when present. BRP-only reach is exact (convex only for a full 360-degree EBB). Combined BRP-and-hand reach comes from fit and coverage over the EBB sweep.
- **No general numeric solver in the core:** a small generic solver is acceptable only as a test oracle or inside an encapsulated linkage loop.

### G. Datum

- **World origin is the BB shell center:** a fixed point on the frame, so world (0,0) does not move with sag or settings; the frame rotates about it during leveling. Reasons: frame charts quote stack, reach, and BB drop from the BB center, and CAD practice puts the origin on a fixed feature of the base part.
- **Fit quantities are measured from the BB spindle:** BRP, HandGrip, goals, and reach regions are measured in the dynamic placement, matching bike-fitting convention.
- **FitFrame makes that explicit:** `fit_frame(&dynamic_placement) -> FitFrame` checks the load case and records the spindle position. Every fit-to-world conversion takes a FitFrame, and none has a default origin.
- **Translation-invariance test:** shift the whole world by a random vector and give test frames a random EBB offset; every fit output must be unchanged. It catches any origin dependence anywhere.
- **Rendering picks its own reference origin** (BB-aligned, ground-aligned, and so on) at view time, so it does not constrain the model.
- **One model for both BB kinds:** a concentric BB is an eccentric BB with zero offset. The Jones LWB frame, a candidate, uses an EBB and is geared; the rider chooses where in its range it sits.

### H. Types

- **Keep:** point vs. vector, one split between part-local and world, and the unit newtypes.
- **Drop:** per-joint coordinate types and static/dynamic types.
- **No separate fit-space type:** FitFrame plus the translation-invariance test cover the "measured from the spindle" bug class more widely at far lower cost. Every type must carry its weight.

### I. Visualization

- **First milestones, all from the same Assembly + Placement:**
  - An assembled side view with parts drawn from their own sketches and connections marked.
  - Sub-assembly views, such as saddle + post.
  - An exploded view pushing parts apart along their connection axes.
  - Overlays of static vs. dynamic, and of an EBB at its range limits.
- **Reason:** seeing the assembly steps is the main human review artifact for a new part.

### J. Migration

Small reviewed steps, each keeping the v1 oracle parity test, brute-force reach sampler, proptest physical laws, `constraint_oracle_test.rs`, and SVG snapshots passing unchanged:

- **1:** record this design.
- **2:** collapse the per-joint local coordinate types into one part-local space; keep `StaticWorld` and `DynamicWorld` until step 5.
- **3:** parts as Spec + `features()` + `sketch()`, feature kinds with interface data, and the per-value provenance enum.
- **4:** Assembly, Connection, Settings, and `place()` built alongside `bike.rs`, with the world origin at the BB shell, FitFrame, and the translation-invariance test.
- **5:** load as `place(.., load)` with deflection sub-bodies and `transfer()`, replacing static/dynamic types and `StaticTransfer`.
- **6:** `fit(assembly, goals) -> FitOutcome`, extending today's `FitOutcome` so its variants carry `Settings`, with reach derived from joints and the max-margin tie-breaker; switch callers from `bike.rs`, replacing `DynamicAngleClamp`.
- **7:** renderers (assembled, sub-assembly, exploded, static vs. dynamic and EBB-limit overlays).
- **Survivors:** `BoundedSlide`, `LoadDeflection`, and `RigidMate` survive as joint kinds; per-joint coordinate types and `DynamicAngleClamp` do not.
