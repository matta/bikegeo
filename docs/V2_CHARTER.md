# `bikegeo` v2.0 Charter

This charter sets the starting architecture, agent-trust guardrails, and exit criteria for the `bikegeo` v2.0 exploration. It sits under the active Engineering Goal in [DESIGN.md](DESIGN.md) and starts as a **bounded, falsifiable Rust spike** in `v2/` alongside v1, keeping v1 intact as the reference oracle before committing to a full port or standalone repository.

---

## 1. Dual Purpose

Both axes rest on the paradigm principle in the [DESIGN.md](DESIGN.md) Goal: layer 1 builds parts as in parametric CAD, and layer 2 assembles, loads, and fits them as a robotics kinematic tree (section 6). The standard paradigm serves Axis A by giving the model a shape riders, mechanics, and engineers already know, and Axis B by letting outside tools verify it.

- **Axis A — Product & Representation:** Replace v1's Cartesian targets, single-point scoring remnants, URL-query god-object, and static SSR templates with biomechanical fit coordinates, exact 2D reachability geometry, visual-first comparison overlays, and declarative TOML data — while preserving v1's geometric and physical correctness.
- **Axis B — Agent-Driven Development & Trust:** Establish high human trust in agent-written engineering code at low review cost, replacing multi-stage Markdown audit binders and code-level cross-agent review loops with compile-time invariants, visual diffs, and executable physical oracles.

---

## 2. Axis A: Domain & Architecture Decisions

- **Language & Style — Boring, value-oriented Rust:** Implement the spike directly in Rust (`v2/`) and evaluate it against existing v1 Go code and tests. Use lightweight unit newtypes (`Mm`, `BrpAngle`, `SagPct`), simple `enum`s, and flat modules; the type-level rules (point vs. vector, part-local vs. world) are in section 6. Explicitly ban deep trait hierarchies, heavy unit crates (`uom`), unnecessary lifetimes, or type-level gymnastics.
- **Typed Library Errors (`thiserror`):** Library modules use `thiserror` v2 with typed error enums separating pure-core errors (`BikeError`) from I/O and TOML parsing errors (`DataError`), with no `Result<_, String>` or `anyhow` in library code (CLI binaries may use `anyhow` at top-level entrypoints).
- **Biomechanical Fit Coordinates:** Express saddle targets as **BRP height + BRP angle** in frame-chart convention (slacker = rearward, steeper = forward; e.g., `73.33°` at `754.1 mm`). Keep raw workshop measurements and their uncertainties in Cartesian coordinates strictly at the ingestion boundary.
- **Explicit Hand-Target Coupling:** Represent the saddle-to-hand relationship as an explicit `enum` per experiment — `CoupledToBrp` for whole-fit comparisons vs. `FixedHands` for saddle-only fixed-stem ride trials. Accidental uncoupled world-coordinate shifts become unrepresentable, while real fixed-stem trials remain first-class.
- **Core Kinematics & Reachability:** Use concrete bike-domain parts and composable verbs; the target shape (parametric parts, a kinematic tree of links and joints, operations as functions) is section 6. Compute **exact 2D reach geometry** (convex BRP parallelogram, exact arc-polygon intersection for saddle travel, stem-spacer grip segments/capsules) with **on-demand concrete setup reconstruction** (concrete settings for passes, explicit failing constraint for misses), cross-checked against both a brute-force oracle and v1's discrete coverage grid.
- **Declarative Data & Interface:** Store frames, parts, and the rider record (`rider_fit.toml`: confirmed equipment, dated workshop sessions with uncertainty, and dated ride trials with provenance) in schema-validated TOML files. Drive the spike through typed Rust library calls and a thin JSON/SVG CLI; defer Python (`PyO3`) and SQL (`DuckDB`/`Polars`) layers until the core Rust API stabilizes.
- **Visualization First:** Emit deterministic, self-contained SVGs directly from core scene primitives — serving both human intuition and git-diffable visual verification. Defer an interactive WASM browser viewer until the core model proves itself.
- **3D Workshop Metrology (`geosolve`):** Leave v1's Go `geosolve` untouched during the spike and consume its settled Fenrir survey session via `rider_fit.toml`. Decide after the spike whether to generalize `geosolve` in Rust or replace it with a small Python/SciPy script.

---

## 3. Axis B: Agent-Trust & Guardrail Architecture

- **Compile-time safety rails over prose rules:** Encode point vs. vector, part-local vs. world frames, physical units, and valid outcome variants in the type system so invalid combinations fail to compile and diffs are reviewable from function signatures. Load state is runtime-tagged data checked when compared (section 6E).
- **Deterministic SVG visual diffs:** Make reference SVGs a standard test/review artifact. A flipped sign, tilted rail, wrong offset direction, or implausible reach patch should be obvious in seconds on an overlaid diagram.
- **Property-based physical laws + tiny brute-force oracles:** Verify kinematics with randomized invariant tests (rigid distances preserved across static/dynamic placement, monotonic fork-A2C -> slacker seat angle, `forward(inverse(target)) == target` when unconstrained) and verify exact 2D reach geometry against an obvious ~20-line brute-force forward-kinematics sampler in the test suite.
- **Independent oracles from standard tools:** where the model follows a standard paradigm, check it with an off-the-shelf tool that shares no code with the core. [urdf_oracle.py](../v2/tools/urdf_oracle.py) expresses the oracle builds as URDF trees; yourdfpy reproduces every v1 oracle landmark, and SciPy's generic least-squares inverse kinematics matches the core's closed-form saddle solve (insertion and rail offset).
- **On-demand cross-agent review:** Build trust in routine diffs primarily through types, property tests, oracles, and visual diffs rather than mandatory cross-agent review loops. Focus multi-model review on **physical premises and architecture forks** before implementation, and run fresh-context or cross-agent code reviews when requested rather than as a required gate.
- **Separate from the v1 workflow:** v1's rolling-wave slice workflow (now retired) and the [DESIGN.md](DESIGN.md) Active Roadmap do not apply to v2. Its work is planned with Matt in conversation and follows the migration steps in section 6J. Reason: that workflow was v1's way of establishing trust in agent-written code, and Axis B tests a different way, so running v2 through it would confound the comparison.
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

## 6. Target Architecture

This is the settled target for the migration in progress. Section 6J records which steps have landed. Each piece moves into crate and module doc comments as it lands, per [AGENTS.md](../AGENTS.md).

### Layers

The target splits into three layers. Each has one job, and the sections below describe their parts.

- **Layer 1, parametric definition:** turns parameters into part features. It holds chart and spec ingestion, features measured in a workshop survey, and the choice of which dimensions drive a part's geometry. It is the CAD-like layer: a frame chart is a small sketch whose driving dimensions are reach, stack, and the tube angles.
- **Layer 2, kinematic tree and bike assembly:** splits cleanly into two sub-layers so generic robotics mechanics never tangle with bike-specific rules:
  - **Generic kinematic tree (`kinematics`):** lives in its own domain-agnostic crate ([`v2/crates/kinematics`](../v2/crates/kinematics/Cargo.toml)), enforced by Cargo dependencies — rigid-body links with named local frames, joints carrying explicit motion, direction, limits, and active/passive roles, tree-structure validation, and pure forward kinematics (`place`) in the base link's frame. Depends only on planar geometry and units — zero knowledge of bike parts, `FeatureKind`, standards, or wheels.
  - **Bike mating and assembly (`bikegeo-core`):** translates bike parts and `FeatureKind` interfaces into validated `kinematics` links and joints (checking compatibility and deriving limits and slide directions from both sides), adds bike-specific operations outside the tree (two-wheel ground leveling, `fit_frame`), and holds the fit step (inverse kinematics), reach (workspace), and later mass properties.
- **Layer 3, analysis and optimization:** works on many layer-2 evaluations. It holds coverage, dominance, ranking, and design optimization.
- **Optimization loops through layer 1:** a design question such as a better seat tube angle changes layer-1 parameters, regenerates the parts, and re-evaluates through layers 2 and 3. Reason: the tree then never has to know which dimensions are being designed.
- **Keep layer 1 parametric:** a part's features are always regenerated from its parameters, never stored in the tree as fixed numbers, so any parameter can be varied.
- **Layer 2 is a standard paradigm, not a bespoke one:** a URDF spike expressed the four oracle builds as kinematic trees, built only from part features, and an off-the-shelf URDF library reproduced every v1 oracle landmark, static and dynamic, to about 1e-13 mm. Static vs. dynamic was two sets of passive joint values for the fork and post sag. Ground leveling (both wheels on the ground) and the dynamic clamp angles were the only steps outside the tree, as sections E and F expect.
- **URDF is an export, never the core:** the core implements the kinematic-tree paradigm in Rust. URDF output serves as an independent forward-kinematics oracle and for outside tools.
- **Layer 1 is still open.** Rust uses part-specific feature builders. The [frame sketch oracle](../v2/tools/layer1_sketch_oracle.py) tests swaps of driving dimensions on the Seven Rev 2. How broadly that approach applies across parts, and how to expose such swaps in Rust or in data, remain open.
- **Which layer owns what:** chart numbers and part dimensions are data. How a kind of part is built from them is layer-1 code. How bike features connect, what limits they yield, and how a bike levels on the ground are bike-assembly rules in layer 2. How a validated tree of links and joints is placed is generic kinematic-tree code in layer 2. The tree itself is a runtime value, built by code from data and never hand-edited.

### A. Why

- **Read like a rider or mechanic:** a seatpost is a shaft with a clamp (possibly offset) and a saddle rotation point; a saddle has rails at an angle to its top; a stem is a steerer bore and a bar bore with an angle and distance between them. Putting a bike together is like CAD mates or Lego, and the code should say so.
- **One representation for every operation:** v1 Go grew separately vetted subsystems that answer overlapping questions about one mechanism: `assembly/` and its fitting solvers (`SolvePlanar2DoF`, `fitBox`, `FitToGrip`, `FitPostSetback`), `scoring/` (`build_fitting`, `FitFrontBuilds`), `compare/` (`brp_reach`, `reach`, `neighborhood`, `coverage`, `dominance`), and `survey/` with its own 3D world. The v2 spike organized each chain around joints and coordinate types. The migration gives placement, fit, reach, and rendering a shared tree built from bike parts and their mating features.
- **Use standard vocabulary:** layer 2 uses robotics' kinematic-tree terms (link, joint, configuration, forward and inverse kinematics, workspace) for concepts this project otherwise rediscovered one review at a time. Reason: a known paradigm brings its checklists with it, such as counting degrees of freedom and giving every joint limits.
- **Adopt a paradigm's structure, but check each convention's reason:** a borrowed convention can serve a purpose this project lacks. Robotics picks one inverse-kinematics solution because a motor controller must execute it; here the rider explores options, so fit returns every setup (section 6F). Apply the same check to CAD conventions in layer 1, such as how over-constrained chart dimensions are resolved.

### B. Plain data plus functions

- **Composition, not object orientation:** like ECS components and systems, data values carry no behavior beyond construction and validation, and operations are free functions in their own modules. Reason: a new operation then never needs to touch part code.
- **Layer 1 data:**
  - **Spec:** a part's parameters as plain typed numbers, one variant or struct per part kind; provenance lives out-of-band in `bikegeo-data` (section 6C).
  - **Features:** named feature poses, each with a kind and interface data, in the part's local space.
  - **Sketch:** outline primitives in part-local space. Drawing data stays separate from features so geometry never depends on how a part is drawn.
- **Layer 2 data:**
  - **Tree:** one build's links and joints in the generic kinematic tree. A link is a rigid body with named local frames; a joint connects a parent link's frame to a child link's frame with an explicit motion (fixed, prismatic with direction and limits, or revolute) and an active or passive role. `kinematics::build_tree` checks only tree structure and joint-limit validity (`min <= max`). Bike mating rules live in the bike-assembly layer above it, which checks `FeatureKind` compatibility, derives limits from both parts, and produces `kinematics` links and joints. Choosing among catalog options (stems, posts, forks, sizes) means building several trees, not widening one. The code that makes those choices also decides which parts make up a build, such as one seatpost per frame.
  - **Configuration:** one value per active joint; it is the rider's choice within one tree. Today's `BuildSettings`.
  - **Load:** the values of the passive joints (fork sag, post sag, and later shock stroke) for one load case.
  - **Placement:** link name to world transform, the output of forward kinematics, tagged with its load case.
  - **Goal and Measurement:** each tagged with its load case; a Measurement also records the link it was taken on.
  - **FitOutcome:** the result of `fit` (section 6F).
- **Functions:**
  - **Layer 1:** `features(spec)`, `sketch(spec)`.
  - **Layer 2:** `build_tree(parts) -> Tree`, `place(tree, configuration, load) -> Placement`, `transfer(static_placement, dynamic_placement, link, point)`, `fit_frame(dynamic_placement) -> FitFrame`, `fit(tree, goals) -> FitOutcome`, `reach(tree, ...)`.
  - **Layer 3:** `coverage(...)`, `dominance(...)`, ranking, design optimization.
  - **Views:** `render(tree, placement, view) -> Scene`.
- **Compose by name, never embed copies:** today `RearAssembly`, `FrontAssembly`, and `Build` each hold their own `Frameset`. A tree refers to each link once by name, so each part has one owner and sub-trees share it.
- **Prefer data over traits:** parts produce a `Sketch` rather than implementing a `Draw` trait. Add a trait only where several real implementations swap at runtime, such as SVG now and a WASM renderer later.
- **Trade-off, stated plainly:** adding a part kind touches its `features` and `sketch` arms and its joint rules; adding an operation touches no part code. Operations have grown far more often than part kinds in this project, so this side is chosen.

### C. Layer 1: parts

- **Features are canonical:** a chart Spec and a survey Measurement are two ways to build Features, so both feed layer 2 the same way.
- **Spec stays attached:** it is kept for display and records the state it was quoted in (static, dynamic, or at a nominal eccentric-BB position). Building features undoes that state, so features describe the part itself, independent of load and configuration.
- **What undoing means varies:** for a rigid hardtail, undoing a chart quoted at sag is only a rotation, which ground leveling cancels. Undoing a nominal eccentric-BB position, or full-suspension sag, genuinely moves features relative to the frame.
- **Provenance lives out-of-band in `bikegeo-data`, never in `bikegeo-core`:** `Spec`s hold pure typed numbers (`Mm`, `Deg`, `SagPct`) so constructing, comparing, or sweeping parameters needs no dummy wrappers and never combines provenance across arithmetic. In `v2/data/*.toml`, each physical part or chart record declares a default `source` in `sources.toml`, while individual physical fields stay plain numbers unless overriding `source`/`sources` or flagging `assumed = true` with a required explanatory `note`. Policy and scenario settings (spacer step, max spacers, nominal rail pitch, nominal fork sag scenario) are plain numbers, not physical assumptions. Chart-rounding budgets stay in the ingestion consistency oracle, and workshop `1σ` stays on the survey session.
- **Features carry interface data:** rail length and rail clamp length, bore, cup, and steerer standards, insertion limits, and similar, with a feature kind such as `SteererTube`, `SteererBore`, `BarClamp`, or `RailClamp`.
- **Wheels are parts:** a wheel attaches at an axle feature, so wheel radius, including mixed wheel sizes, lives in the tree and ground leveling needs no extra radius parameter.

### D. Layer 2: links and joints

- **Joint kinds:** fixed, prismatic (insertion, rail offset, spacers), and revolute (saddle tilt, the stem-to-bar interface, an eccentric BB; pivots for full suspension later), each with limits. Each joint is one simple kind.
- **Active and passive joints:** an active joint is set by the configuration; a passive joint is set by the load. Fork and post sag are passive prismatic joints.
- **A deflecting part is two links:** a suspension fork's crown and steerer vs. its lowers, and a linkage seatpost's shaft vs. its cradle, joined by a passive joint. Each Measurement records which link it was taken on, because a point on the lowers moves under load and a point on the crown does not.
- **Links own named feature frames; joints carry the offsets:** a link is a physical body, and its features (axle, collar, BRP, sit bones, grip) are named frames on it, like Pinocchio's frames or MuJoCo's sites. A joint attaches at a parent feature and a child feature, so an offset or a landmark never needs a link of its own. A hardtail with a suspension fork and a linkage post has about a dozen links: frame, BB spindle, fork crown and lowers, post shaft and cradle, clamp head, saddle, stem, bar, and two wheels. URDF needs a link plus a fixed joint for every offset and landmark (22 links in the spike's tree), so URDF export adds those and the core never holds them.
- **The saddle clamp is a clamp-head link:** a revolute joint (tilt) and then a prismatic joint (rail offset), so neither joint is compound.
- **Joint rules check bike features in the bike-assembly layer, not inside `kinematics`:** bike mating functions check `FeatureKind` compatibility once, as a plain runtime enum, with clear errors, and compute each joint's motion, slide direction, and limits from both sides — insertion limits from the frame and post, rail limits from rail length and clamp length, and headset fit from bore, cup, and steerer — before handing plain links and joints to `kinematics::build_tree`. Reason for keeping `kinematics` domain-agnostic: `kinematics` stays a small, standard forward-kinematics engine that maps 1-to-1 to the URDF oracle, while bike rules evolve in `bikegeo-core`. Reason for runtime kinds over type-level ports: typed ports would make trees static types, which blocks ad hoc sub-trees (a saddle and post alone) and uniform rendering.
- **A build is a tree:** a closed linkage, such as a full-suspension rear, is encapsulated as one sub-tree. Its loop is solved inside one function that exposes one input (shock stroke) and one output (rear axle on the front triangle), so the outer structure stays a tree.
- **The frame is the base link:** every other link hangs from it.

### E. Layer 2: load and forward kinematics

- **Only passive joint values change with load:** link-local geometry and the configuration never do. A clamped saddle keeps its bolt angle when you sit, and insertion, rail offset, and spacers don't change either.
- **One walk:** `kinematics::place(tree, configuration, load)` sets passive joints from the load and runs pure forward kinematics in the base link's frame. The bike-assembly layer wraps it to solve any encapsulated linkage loop and level the base link so both wheels touch the ground. Ground leveling is the one closed loop outside the tree, as in robotics' floating base.
- **Two calls, one build:** static and dynamic placements come from the same tree and configuration, so a bike cannot be sagged twice or sagged with a different configuration.
- **Why not a separate sag step:** fork sag changes frame pitch, which moves every link, so sag is always a full re-placement anyway.
- **`transfer`:** `transfer(static_placement, dynamic_placement, link, point)` moves a workshop measurement from static to dynamic using that link's two transforms. It replaces `StaticTransfer`.
- **Tag and check:** load case is a field on Placement, Goal, Measurement, and FitFrame; comparing one against another checks that the cases match. Variable names carry the state (`static_placement`, `dynamic_placement`).
- **The tag lives at the boundary:** comparisons happen on tagged values. A raw world point pulled out of one loses its tag, so extract late.
- **Mismatches from input are errors:** a load-case mismatch that comes from input returns a typed `BikeError`, not a panic; a panic is for a bug (per [AGENTS.md](../AGENTS.md)).
- **Why not types:** the static/dynamic phantom types were added because agents misapplied the distinction. A tagged field with a runtime check, visible in TOML (for example `load = "static"` on a measurement), is easier to audit than a type parameter through every signature, and it generalizes beyond two fixed states.
- **Limit:** this works because passive joint values do not depend on the configuration. If they ever did, fit would have to iterate.

### F. Layer 2: fit (inverse kinematics) and reach (workspace)

- **Signature:** `fit(tree, goals) -> FitOutcome`; the tree never sees goals.
- **Outcome:** on a pass, every setup that meets the goals; on a miss, the clamped setups plus the miss reason. Misses are normal outcomes that callers and SVGs need, not errors.
- **Fit returns every setup, never one chosen setup:** where active joints outnumber goals (an EBB angle beside insertion and rail offset) or come in discrete options (stems, spacer steps), the setups that meet the goals form a family: a curve over EBB angle, a list over stems and spacer steps. Each setup carries its measurements, such as the room left on each joint in both directions, BB height, stem length, and distance from the grip target. Reason: robotics picks one solution because a controller must execute it, but here the rider explores trade-offs, and a choice made inside fit would hide a preference in the solver.
- **Method:** walk the tree from the base link outward and solve each active joint in the goal's load case. Prismatic joints and clamp angles are closed form (saddle bolt angle = target dynamic rail angle - dynamic cradle heading). A revolute fit variable such as an eccentric BB is a one-variable sweep, with the prismatic joints solved in closed form at each angle.
- **Rider-chosen joints are fit variables, whatever their kind:** solving dynamic clamp angles here replaces `DynamicAngleClamp`.
- **Bar orientation is a goal:** fit includes a dynamic bar-orientation goal (today's convention: level), solved the same way as saddle tilt.
- **Hand fitting is a projection:** spacers are discrete steps, so each stem and spacer step lands the grip at some distance from the target, measured against the grip oval; that distance is a measurement on the setup, not a choice.
- **Eccentric BB couples the ends:** one EBB angle shifts the seat tube and head tube together relative to the spindle, so under `CoupledToBrp` it must satisfy the rear and front goals together.
- **Preferences choose, in layer 3:** a preference such as a low BB, room to move the saddle forward or back, or a short stem ranks a fit family. The user sets it and can swap it to see what each preference costs elsewhere. Layer 2 ranks nothing.
- **Reach is exact workspace geometry:** the BRP parallelogram comes from two prismatic joints, swept along the EBB arc when present. BRP-only reach is exact (convex only for a full 360-degree EBB). Combined BRP-and-hand reach comes from fit and coverage over the EBB sweep. Robotics usually samples a workspace; for prismatic and revolute pairs this project computes it exactly.
- **Closed form where the parts allow it, not as a rule:** every fit variable today has a closed-form or one-variable solution, so the core has no general numeric solver, and a generic solver checks it as a test oracle. A general solver belongs in the core when a part or goal needs one, such as a linkage loop or coupled goals with no closed form. Reason: closed form was used because it was available, not to rule designs out.

### G. Datum and frame lookup

- **World origin is the BB shell center:** a fixed point on the base link, so world (0,0) does not move with load or configuration; the frame rotates about it during leveling. Reasons: frame charts quote stack, reach, and BB drop from the BB center, and CAD practice puts the origin on a fixed feature of the base part.
- **Fit quantities are measured from the BB spindle:** BRP, HandGrip, goals, and reach regions are measured in the dynamic placement, matching bike-fitting convention.
- **FitFrame is a frame lookup:** `fit_frame(&dynamic_placement) -> FitFrame` checks the load case and records the spindle link's position with world-level axes. Every fit-to-world conversion takes a FitFrame, and none has a default origin.
- **Translation-invariance test:** shift the whole world by a random vector and give test frames a random EBB offset; every fit output must be unchanged. It catches any origin dependence anywhere.
- **Rendering picks its own reference origin** (BB-aligned, ground-aligned, and so on) at view time, so it does not constrain the model.
- **One mounting interface for both BB kinds:** a concentric insert mounts fixed with its spindle at the shell center. An eccentric insert mounts on a revolute joint with a spindle offset and an adjustment range. The geared Jones LWB uses an eccentric BB, so the rider chooses where in its range it sits.

### H. Types

- **Keep:** point vs. vector, one split between part-local and world, and the unit newtypes.
- **Drop:** per-joint coordinate types and static/dynamic types. Links and frames are looked up by name at runtime.
- **No separate fit-space type:** FitFrame plus the translation-invariance test cover the "measured from the spindle" bug class more widely at far lower cost. Every type must carry its weight.

### I. Visualization

- **First milestones, all from the same Tree + Placement:**
  - An assembled side view with each link drawn from its part's sketch and joints marked.
  - Sub-tree views, such as saddle + post.
  - An exploded view pushing links apart along their joint axes.
  - Overlays of static vs. dynamic, and of an EBB at its range limits.
- **Reason:** seeing the assembly steps is the main human review artifact for a new part.

### J. Migration

Each reviewed step must keep the v1 oracle parity test, brute-force reach sampler, proptest physical laws, `constraint_oracle_test.rs`, and SVG snapshots passing unchanged. Status below reflects the repository on 2026-12-09.

- **1. Design recorded (done).** The three layers and their boundaries are documented above.
- **2. Shared part-local space (done).** Per-joint local coordinate types collapsed into `PartLocal` in `198525e`. `StaticWorld` and `DynamicWorld` were replaced in step 5.
- **3. Parametric parts (done for v2 charter exit scope; survey/EBB normalization deferred).** Typed specs, `features()` builders, and feature kinds with interface data are committed. The provenance redesign landed in `423a32c`, with source citations and physical assumptions in `bikegeo-data`. Part-outline `sketch()` builders and [`LinkSketches`](../v2/crates/bikegeo-core/src/sketch.rs) maps (`bike_sketches`, `rear_frameset_sketches`) are complete across every part kind and split suspension/linkage link. Section 6C's shared path for survey-derived features and normalization of specs quoted at a particular load remain deferred until a new survey or chart requires them. Further eccentric bottom bracket (EBB) support—including EBB-quoted chart normalization beyond the existing tree, fit, reach, and range-overlay support—is explicitly deferred for the purposes of v2 charter exit.
- **4. Tree, assembly, and fit datum (done).** The generic tree and planar geometry live in [kinematics](../v2/crates/kinematics/src/lib.rs), enforced as a separate domain-agnostic crate from the bike mating rules in [assembly.rs](../v2/crates/bikegeo-core/src/assembly.rs), and run alongside `bike.rs`. [Placement tests](../v2/crates/bikegeo-core/tests/tree_placement_test.rs) cover the fork and lower headset, wheels and mixed-radius ground leveling, the post and saddle, and the upper headset, stem, and bar. [Sub-tree SVG snapshots](../v2/crates/bikegeo-svg/tests/svg_snapshots_test.rs) support visual review. Ground leveling already rotates about the frame origin at the BB shell.
  - The tree fixes concentric inserts at the frame shell and enforces the rotation limits of eccentric inserts. `FitFrame` looks up the spindle in the dynamic ground placement, with level axes. The conversion tests cover world translation with eccentric spindle offsets. Translation invariance for fit and reach outputs follows when those operations move to the tree in step 6.
  - [kinematics::export_urdf](../v2/crates/kinematics/src/urdf.rs) exports validated Rust `Tree`s directly to URDF, and [urdf_oracle.py](../v2/tools/urdf_oracle.py) checks both static and dynamic exported trees through `yourdfpy` (FK, ground leveling, joint limits, and `oracle.json`) and `scipy.optimize.least_squares` (IK).
- **5. Load and measurement transfer (done).** `kinematics` distinguishes `JointRole::Active` vs. `JointRole::Passive` and takes `&Load` in `place`. Suspension forks and linkage seatposts split into two-link assemblies joined by passive prismatic joints (`fork_sag`, `post_sag`). `StaticWorld` and `DynamicWorld` collapsed into `World` with runtime `LoadState` boundary checks (`BikeError::LoadStateMismatch`) across `GroundPlacement`, `FitFrame`, `PlacedPoint`, and `PlacedVector`. Link-based `transfer()` and `transfer_vector()` replace `StaticTransfer`, `rider_fit.rs` transfers survey measurements through the tree, and [urdf_oracle.py](../v2/tools/urdf_oracle.py) verifies both static and dynamic exported trees against `yourdfpy` and `oracle.json`.
- **6. Tree-based fit and reach (done).** Whole-bike and rear-frameset builders ([`assemble_bike`](../v2/crates/bikegeo-core/src/assembly.rs), [`assemble_rear_frameset`](../v2/crates/bikegeo-core/src/assembly.rs)) and [`handling_metrics`](../v2/crates/bikegeo-core/src/assembly.rs) replace `bike.rs` and `mates.rs`. [`fit`](../v2/crates/bikegeo-core/src/fit.rs) solves clamp angles dynamically (retiring `DynamicAngleClamp`), sweeps eccentric bottom brackets when present, and returns every passing setup with its measurements (or clamped rear setups with the miss reason), while [`BrpParallelogram::from_tree`](../v2/crates/bikegeo-core/src/reach.rs) and [`CockpitReach::from_trees`](../v2/crates/bikegeo-core/src/reach.rs) compute spindle-relative exact reachability. Rider preference ranking (`ClosestGrip`, `ShortestStem`, `MostRailMargin`, `LowestBottomBracket`) and v1 neighborhood coverage now live in the Layer-3 [`analysis`](../v2/crates/analysis/Cargo.toml) crate. All callers (`bikegeo-cli`, `scene.rs`, `v1_oracle_test.rs`, `reach_oracle_test.rs`, `physical_laws_test.rs`, `constraint_oracle_test.rs`, `tree_placement_test.rs`, `svg_snapshots_test.rs`) and both Python oracles (`urdf_oracle.py` and `layer1_sketch_oracle.py`) run on exported trees, and `bike.rs`, `mates.rs`, and `urdf_features.rs` are retired.
- **7. Part-sketch and comparison chart rendering (done — v2 charter exit complete).** Generic 2D [`Scene`](../v2/crates/bikegeo-core/src/view.rs) primitives (extended with `Shape::Ellipse`, `StyleRole::{Region, Uncertainty}`, `WorldBounds` for `view_bounds`, `SceneInset`, and shape-matched `SceneLayer.legend_label` swatches) and [`render_scene`](../v2/crates/bikegeo-svg/src/scene.rs) are committed alongside [`assembled_view`](../v2/crates/bikegeo-core/src/view.rs), [`subtree_view`](../v2/crates/bikegeo-core/src/view.rs), [`exploded_view`](../v2/crates/bikegeo-core/src/view.rs), [`static_dynamic_overlay`](../v2/crates/bikegeo-core/src/view.rs), and [`eccentric_bb_range_overlay`](../v2/crates/bikegeo-core/src/view.rs). Independent-axis XY charts live cleanly beside `Scene` as [`Plot`](../v2/crates/bikegeo-core/src/plot.rs) (with [`PlotAxisSpec`](../v2/crates/bikegeo-core/src/plot.rs)) rendered by [`render_plot`](../v2/crates/bikegeo-svg/src/plot.rs). In [comparison.rs](../v2/crates/bikegeo-core/src/comparison.rs), [`fit_envelope_overlay_view`](../v2/crates/bikegeo-core/src/comparison.rs) (`FitEnvelopeOverlay` → `Scene` + `render_scene`) and [`sag_sensitivity_plot`](../v2/crates/bikegeo-core/src/comparison.rs) (`SagSensitivity` → `Plot` + `render_plot`) replace the retired spike structs (`scene.rs`) and bespoke renderers (`overlay.rs`), with fail-closed `LayoutReport` and golden SVG snapshot checks in [svg_snapshots_test.rs](../v2/crates/bikegeo-svg/tests/svg_snapshots_test.rs).
- **Layer 3 analysis (planned).** Coverage on the migrated fit path, dominance, ranking, and design optimization follow layer 2. Quantitative sensitivity to uncertain inputs remains deferred to layer 3. Right after step 7, checkpoint before building out a large Rust Layer-3 analysis and CLI reporting layer: decide whether Layer 2 should first export a canonical, schema-validated fit and reach evaluation JSON format so ad hoc tools (Python, DuckDB, web apps) can consume Layer-2 facts directly, reserving Rust in Layer 3 for hot inner loops.
- **What survives:** `BoundedSlide` becomes a prismatic joint with limits, `LoadDeflection` a passive joint, and `RigidMate` a fixed joint's origin; per-joint coordinate types and `DynamicAngleClamp` do not.

---

## 7. Post-Charter Phase: Interchange Data Formats

- **Intention:** Make `bikegeo`'s core Layer-1 and Layer-2 operations directly accessible to ad hoc analysis workflows and external consumers—such as Python notebooks (Polars/SciPy), DuckDB/SQL, `jq`, CAD or constraint-sketch scripts, and embedding in a web app—by promoting the layer-boundary values into a small vocabulary of language-neutral, schema-validated data formats (JSON/TOML).
- **Compiled core inside, schemas at the seams:** Preserve strongly typed Rust internals (`Point<PartLocal>`, `Point<World>`, unit newtypes, validated constructors, exhaustive enums) inside the kinematics and geometry core so Axis B's compile-time guardrails are never weakened. Parse and emit canonical schema-validated formats at layer boundaries so Rust boundary structs and JSON Schemas stay a single source of truth.
- **Sequencing (why post-charter):** Finish steps 3 and 7 of the charter migration first so `Sketch`, assembled/exploded rendering scenes, survey-derived features, and tree-based fit outputs settle in practice before locking down schemas. Formalize each boundary format only when a real cross-subsystem producer or consumer justifies it.
- **Candidate interchange seams:**
  - **Layer 2 -> Layer 3 (`FitEvaluation` / build facts, JSON/JSONL — first decision point before expanding Layer 3):** Handling metrics, exact reachability geometry, and full setup families with per-joint margins, replacing ad hoc CLI report structs and unlocking Python, DuckDB, and web-app exploration while keeping Rust in Layer 3 for hot loops (coverage grids, optimization).
  - **Layer 1 -> Layer 2 (`PartFeatures` and `PartSketch`, JSON):** Canonical local-space feature poses, interface metadata, and 2D outlines so Rust chart builders, Python constraint solvers ([layer1_sketch_oracle.py](../v2/tools/layer1_sketch_oracle.py)), CAD tools, and 3D workshop surveys (`geosolve`) can feed Layer 2 interchangeably.
  - **Layer 2/3 -> Renderer (generic 2D `Scene` and XY `Plot`, JSON):** Physical 1:1 `mm × mm` geometry primitives ([`Scene`](../v2/crates/bikegeo-core/src/view.rs) with optional [`SceneInset`](../v2/crates/bikegeo-core/src/view.rs)) and independent-axis XY chart primitives ([`Plot`](../v2/crates/bikegeo-core/src/plot.rs) with [`PlotAxisSpec`](../v2/crates/bikegeo-core/src/plot.rs)), decoupled from any single chart struct and sharing semantic [`StyleRole`](../v2/crates/bikegeo-core/src/sketch.rs) tags so static Rust SVG, an interactive browser WASM canvas/chart widget, or Python scripts share clean visual contracts.
  - **Mechanism interchange (`Tree` / URDF):** Keep URDF export for external robotics oracles ([urdf_oracle.py](../v2/tools/urdf_oracle.py)); add a lossless native JSON tree format only if external tools need to author mechanisms (such as full-suspension linkages from CAD) and import them into `kinematics`.

### Pre-Merge Prep for Interactive Consumers (`v2-fit-lab-prep`)

Before merging the exploratory `v2-fit-lab` spike (reactive [marimo](https://marimo.io) notebook, multi-bike comparison overlay, and generic setback seatposts), the architectural foundation lands incrementally on `v2-fit-lab-prep` from `main`:

- **JSON Build Query (parse, don't validate — no CLI filter flags):**
  - Replace ad hoc CLI filter/target flags and separate double-fit calls with a declarative **JSON Build Query** parsed directly at the boundary (`#[serde(deny_unknown_fields)]`, `thiserror` errors) into validated, non-empty Rust structs and tagged enums so illegal states cannot be represented.
  - Follow `AGENTS.md`'s one-role-per-key SQL-clause separation in JSON:
    - **Pool & Filters:** select catalog or explicit builds and filter by `frame`, `size`, `fork`, `fork_kind` (`rigid` vs. `suspension`), `seatpost`, and structured compatibility exclusions (replaces stringly wildcard CLI/Python logic).
    - **Settings / Overrides:** optional per-build overrides such as suspension `fork_sag_pct` (only representable on suspension builds or rejected at assembly boundary) and rail/bar settings.
    - **Fit Target:** `brp` posture (`height`, `brp_angle`) plus explicit `CoupledToBrp` or `FixedHands` hand target and optional `grip_oval`, validated at deserialization/construction time.
    - **Setup Filters & Order (Layer 3):** setup-level constraints (`max_stem`, `min_rail_margin`) evaluated over all passing setups in Rust—never against a single pre-picked setup—paired with an exhaustive `RankCriterion` enum (`closest_grip`, `shortest_stem`, `most_rail_margin`, `lowest_bb`, `most_setups`, `slacker_hta`, `shorter_trail`, `shorter_wheelbase`) so external consumers never duplicate tie-breakers, sort on rounded display fields, or use sentinel values.
    - **Readouts & Views:** null-free tagged JSON readouts (`Rigid` vs. `Suspension` forks, `Evaluated` vs. `AssemblyError` builds with shared `BuildIdentity`, unified `GripOval` and `BrpArc` schemas, full `to_min` / `to_max` / `min` margins) plus optional inline SVG comparison overlay from a single evaluation pass.
- **Clean Separation of Concerns Across Crates:**
  - **`bikegeo-core` (Layers 1 & 2):** Own part-derived queries (`FrameSpec::effective_top_tube`, `SeatpostSpec::dynamic_setback`, `ForkSpec::with_sag`), generic `neutral_configuration` walking any tree's active joints (eccentric-BB safe), and type-safe multi-bike comparison overlays (`FitTargetOverlay` sealed over `FitTarget` + `GripOval` + BRP-arc mode enum; `ComparisonOverlay::{Static, Dynamic}` preventing static + reach/target combinations at compile time while keeping runtime `LoadState` verification).
  - **`bikegeo-data`:** Preserve the coupled-anchor invariant on `ResolvedSurveySession` so downstream callers never unwrap or `unreachable!` on `HandRelation`.
  - **`analysis` (Layer 3):** Use non-empty collections on reachable/clamped fit families where appropriate, own canonical `pick_clamped_representative` with full tie-break parity alongside `pick_preferred`, and own Layer-3 setup filtering and build ranking.
  - **Interchange library & thin `bikegeo-cli`:** House the JSON Build Query, evaluation/comparison DTOs, and single-pass catalog/build orchestration in a library crate (using `thiserror` and pinned `serde_json` round-trip contract tests) so `bikegeo-cli` stays a thin `enum Command` stdin/stdout wrapper with zero filter CLI flags and no duplicated TOML reload or double-fit overhead.
- **Incremental Landing Sequence (`P1`–`P4`):**
  - **P1 — Core geometry & data cleanup (`bikegeo-core` + `bikegeo-data`):** Move ad hoc geometry helpers and multi-bike overlay logic into type-safe core functions before downstream layers build on them:
    - **Part spec helpers:** Put derived part facts (`FrameSpec::effective_top_tube`, `SeatpostSpec::dynamic_setback`, `ForkSpec::with_sag`) on the part specs instead of recomputing them in callers.
    - **Generic `neutral_configuration`:** Build a default/mid-range joint configuration by walking whatever active joints a tree actually has (so it works for eccentric BBs too, not just hardcoded hardtail joints).
    - **Typed coupled anchor:** Make `ResolvedSurveySession` guarantee a coupled anchor in its type so callers never have to `unwrap()` or write `unreachable!()` branches on `HandRelation`.
    - **Type-safe `compare_bikes_view`:** Split `Static` vs. `Dynamic` comparison overlays at the type level so callers cannot accidentally pass reach patches or fit targets to a static overlay.
  - **P2 — Ranking, tie-breaking, and setup filtering in Layer 3 (`analysis`):** Move all "which setup / which build wins" logic out of the CLI and Python notebook into `analysis`:
    - **Non-empty fit families:** Use non-empty collection types for reachable and clamped setup lists so callers never have to handle impossible "passing fit with zero setups" cases.
    - **Canonical clamped-setup tie-breaking:** Add a single `pick_clamped_representative` function (mirroring `pick_preferred`) so misses always pick the same representative setup with the same tie-breakers everywhere.
    - **Setup filtering & build ranking:** Evaluate constraints like `max_stem` and `min_rail_margin` across all passing setups (not just one pre-picked setup) and rank builds by an explicit `RankCriterion` enum (for example `closest_grip`, `shortest_stem`, `slacker_hta`).
  - **P3 — JSON query/response library & thin CLI (interchange library + `bikegeo-cli`):** Build the declarative, parse-don't-validate JSON Build Query, null-free tagged JSON readouts, single-pass metrics + SVG evaluation, and `serde_json` contract tests in a library crate, leaving `bikegeo-cli` as a thin `enum Command` stdin/stdout wrapper with no filter CLI flags.
  - **P4 — Switch the marimo notebook (`v2-fit-lab`) onto P3 and merge:** Rebase the exploratory `v2-fit-lab` branch onto P1–P3, rewrite `v2/notebooks/fit_lab.py` to call the new JSON query API (deleting the duplicated Python math, ranking, tie-breakers, and sentinel values), wire `test_fit_lab.py` into `make v2-check`, and merge cleanly.
