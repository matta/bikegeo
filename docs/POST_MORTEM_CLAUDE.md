# bikegeo post mortem

Written by Claude (Opus 5.5) on 2026-12-06, from the repository at `522fd15`. It covers 2026-10-09 to 2026-12-06: 1,048 commits, about 22,500 lines of non-test Go, about 25,000 lines of tests, and about 2,400 lines of docs under `docs/` (not counting the catalog source records).

## Verdict

- **The project reached a real answer, just not the one it set out to find.** The goal was "decide whether a custom Seven frame is warranted or an off-the-shelf frame can work." What came out was "my fit has not settled, so I can't justify a frame built to a moving target" (FRAME_DECISION.md section 7). That is a sound decision, and it saved about $5,500 of risk. But the evidence for it was already in RIDER_FIT.md's riding-history section by 2026-11-28: you had moved the saddle twice and changed the stem from 80 to 110 mm, and your setback estimate was about 10 mm beyond anything you had ridden. The software confirmed that answer precisely. It didn't find it early.
- **The architecture was built to be precise about the bike. The decision depended on being honest about the rider.** Most of the engineering went into geometric correctness: typed coordinate systems, sealed assembly stages, a 3D least-squares survey, proofs of solver optimality, 1 mm spacer steps, and a 0.1° grid. The thing that mattered most was uncertainty and drift in the rider's target. That arrived late, in the coverage work of 2026-12-03 to 12-05, and it was bolted onto a pipeline designed around "one target in, best build out."
- **The code you trust, you can trust.** The fit audit's evidence labels, the Fenrir physical check, and the frame-decision tests are valuable, and a v2 should carry them over as its oracle.
- **Asking a new question cost too much.** Every new question meant new URL keys, a parser, help text, and tests (coverage alone took slices 35a through 35i), or else a Go test that builds a query string so it can parse it again. Your point 3 is right, and it's the most important thing to change.

## Timeline in brief

- **2026-10-09:** TypeScript scaffold, converted to Go + templ + HTMX the same day.
- **2026-10-16:** Web app replaced by a zero-dependency CLI with strict validation.
- **2026-10 to mid-November:** First model, catalog growth, scoring.
- **2026-11-18 to 11-22:** The "reboot." ChatGPT, Gemini and Codex designed it through `docs/reboot` and `docs/chat`, and settled the Go core, the pose/assembly design, and rulings Q65 onward. Cutover on 11-22.
- **2026-11-23 to 12-02:** Typed points, vectors, poses and coordinate systems; sealed `parts`/`assembly`/`scoring` packages; `geosolve` and the Fenrir workshop survey (11-30); Fenrir default targets (12-02).
- **2026-12-03 to 12-05:** Fit audit stages 4–5 written (185 commits on 12-03 alone); `bikegeo coverage` built over nine slices; frame decision questions 1–6; polar BRP; the "use the coordinates the motion follows" rule.
- **2026-12-06:** `cmd/narrowing` replaces a slow test; goal put on hiatus; engineering goal opened.

This is already the third architecture in two months. The v1→reboot transition is evidence for both sides: restarting is cheap with agents, and restarting without changing the problem representation mostly reproduces the old shape with better types.

## How well the architecture served the original goal

### What worked

- **Geometric correctness by construction.** `pose` separates points from vectors and tags every value with its coordinate system. That separation is why sign and datum bugs were rare after the reboot.
- **Sealed assembly stages.** The `Frameset → SeatedFrameset → Build` chain, with static and dynamic load states sharing one chain of transforms, matched the physics. Mixing up static and dynamic, which caused real confusion early on, was settled in code.
- **Catalog provenance.** Each frame `.go` has a source-record `.md` beside it, and `ChartPrecision` records each value's precision. Chart rounding entered the uncertainty analysis honestly.
- **Answers pinned by tests.** `frame_decision_test.go` asserts each answer's conclusions, so a stale answer fails loudly. That is the right relationship between prose and code.
- **Iteration speed.** Zero dependencies, fast builds, and an agent-friendly CLI made a thousand commits in two months possible.

### What didn't

- **The core question was single-target.** `compare.Rank`, `fits_all`, and the weighted score answer "which build best hits this point." The Stage 5 audit showed that ranking is fragile inside the target's 1σ box: on four of five posts the leader changes within it, and the leaders differ by under half a point. Coverage and statewise dominance were the right reframing, but they arrived as a second ranking engine next to the first, and the weighted score is still in the code waiting to be retired.
- **Precision went where it bought nothing.** The survey's structural constraints default to σ = 0.05 mm, and spacers step by 1 mm. Your measured BRP.x has σ ≈ 3 mm, and your preference was moving by 5–15 mm. Better ranking couldn't fix that. The model's error budget was dominated by the rider, and nothing in the architecture said so.
- **The rider was a pair of points.** A frame is a typed, sourced, precision-annotated value. The rider is `FitTarget{BRP, HandGrip}` plus a hardcoded uncertainty box that "no key changes." The thing the decision turned on had the weakest representation in the system.
- **The interfaces didn't fit the questions.** Each FRAME_DECISION question became a `TestFrameDecision…` function that builds a URL query string, parses it, runs coverage, and post-processes rows in Go. Question 6 got slow enough to become a command. When the natural way to ask a question is to write a test that serializes to a URL and parses it back, the API layer is missing.

## The three commands

The three commands are three different answers to "how do I ask the model a question." None of them generalizes.

### `bikegeo` (serve, compare, coverage, bike)

- **Role:** The main product. The web is for you, JSON is for agents, and both are driven by the same URL query.
- **What worked:** One state representation shared by web and CLI, plus `bike_query` round-tripping, made results reproducible and linkable.
- **What didn't:** The URL query is a god object. The coverage help text runs about 80 lines and defines a role system (filter, setting, reference, order, limit) that AGENTS.md compares to SQL clauses. That is a query language implemented by convention, one hand-parsed key at a time, without a grammar or composition. `compare` and `coverage` are two ranking philosophies sharing a catalog but not a model of what a "result" is. `bike` and `coverage` can disagree, which is why the "coverage target-fit check" sits in Deferred Follow-Ups.

### `geosolve`

- **Role:** A weighted nonlinear least-squares network for workshop measurements, with blunder detection and next-reading suggestions.
- **What worked:** It is the most declarative model in the repository: points, observations with σ, and constraints, solved generically. It delivered the Fenrir check (T4 holds) and measured fit targets with real uncertainties. It's the strongest piece of engineering in the project.
- **What didn't:** The survey itself is 730 lines of hardcoded Go (`internal/survey/fenrir/fenrir.go`, about 150 `HM` references), selected by a `switch` on target names, with hand-rolled argument splitting. Its 3D world is separate from the 2D `pose` world and joined by a bespoke `reconcile.go`. The model ends up feeding numbers into prose (RIDER_FIT.md) and into a dated session in `internal/measurements`, rather than feeding an uncertainty distribution into fitting.

### `narrowing`

- **Role:** Question 6's analysis, frozen as a binary.
- **What worked:** It took a slow test out of `go test ./...`, and its output is readable.
- **What didn't:** It concatenates URL strings, runs coverage several times, and filters rows with Go closures. The landmarks sit in a comment ("450 (−0.75°), 455 (−0.38°)…") and the anchors are hardcoded. It is a notebook cell written as a Go `main`. That it needed to exist shows the gap: nothing sits between "type URL keys" and "write a Go program."

## The fit audit

- **Biggest success: the evidence vocabulary.** Proved, Tested, Observed, Measured, Assumed is the most reusable idea in the repository. So is the discipline of splitting every claim into physical premise, mathematical consequence, and implementation.
- **It found the important thing.** Stage 5 showed that the weighted ranking isn't decision-grade, with leaders flipping inside 1σ. That finding redirected the project toward coverage. It's the audit's most valuable output, and it came at the end of the sequence.
- **It audited the code before the question.** Its order (settle the physics, implement, then audit solver and ranking) was sound engineering. But it spent its rigor on whether the solver was optimal, and only then asked whether "optimal against one point" was the right objective. In a v2, ask what objective the decision needs before proving anything about it.
- **It drove the naming load.** Rulings Q159–Q172, `BRP.x`, `SitBones`, `HandGrip`, setback, static/dynamic, `delta` naming, and key word order are each reasonable. Together they show how much the project had to say in words because it couldn't show it in pictures (your point 2).
- **Stage 6, the end-to-end surface check, never ran.** That's fine given the hiatus, but it means the presentation layer (labels, diagrams, JSON) is the least audited part of the system.

## RIDER_FIT.md

- **What worked:**
  - It stopped agents from re-asking settled questions. "Don't ask it again" exists because agents kept asking.
  - Dated confirmations and strict provenance worked, especially the insistence that the idmatch transfer measured an unsagged post.
  - The measured-positions section, with σ and an explicit account of how the dynamic positions are derived, is a model of honest reporting.
- **What didn't:**
  - **It mixes five kinds of content:** equipment facts, procedural history, report values, derived figures (the SitBones transform to −286.9 mm), and plans (the setback test). The derived figures go stale, and some duplicate `internal/measurements/fenrir.go` and `idmatch.go`, which breaks WORKFLOW.md's own rule that code and tests are the specification.
  - **The most decision-relevant section was last and least structured.** "Owner-Reported Riding History" holds the trend that ended the project, written as narrative. The structured sections above it are about where points are, not where your preference is going or how sure anyone is about it.
  - **Its coordinates are the measurement's, not the fit's.** It records fit targets as Cartesian X/Y with σ, which is right for a measurement and wrong for a preference. "Move the saddle back 1 cm" had to be translated by hand in FRAME_DECISION question 1 into an angle about BB at constant BRP height.
  - **Lesson:** the rider deserves a first-class, typed, sourced model as much as a frame does, and the prose should explain it, not hold it.

## Your observations

### 1. Fit methodology came too late, and the polar form was still awkward

I agree, and the dates show it. Coverage's neighborhood was polar from 12-03. `BRPPolar` landed on 12-05 (`5ba5098`), and the "coordinates the motion follows" rule the same day (`74f1812`). Before that, every query key was `brp_x`/`brp_y`, and they still are. Even now the uncertainty scenarios are "exact X/Y shifts of the target's uncertainty box." The agents perturbed in world X/Y because world X/Y was the only coordinate system the interfaces offered.

Your seat tube angle framing is better than the heading convention, for three reasons:

- **It's the industry's word.** "Effective seat tube angle" is what fitters and frame charts use. The current target heading of 106.37° counter-clockwise from +X is an effective seat angle of 180° − 106.37° = 73.63°. Nobody needs to know that 106.37° means anything.
- **Its sign reads naturally.** Steeper means forward and slacker means rearward. Heading has "positive moves BRP rearward and lower," which needed an AGENTS.md rule to explain.
- **It scales well.** At your 754 mm BRP height, 1° of effective seat angle is about 13 mm of saddle travel, which is easy to remember.

A v2 should define a fit coordinate system as a type and make it the only way to state a target or a perturbation:

- **Saddle:** BRP height (BB to BRP) and effective seat angle.
- **Hands:** distance and angle from BRP, as coverage already does, or reach and drop from BRP if that reads better to you. Decide this with pictures (see 2).
- **Measurement uncertainty:** stays Cartesian where it's measured, and is carried into fit coordinates by the Jacobian of the conversion. Then "±3 mm fore-aft" becomes "±0.2° of seat angle and ±0.8 mm of height, correlated," and no one has to choose by hand.

The rule that perturbations happen in fit coordinates is then enforced by types, not by a sentence in AGENTS.md that an agent may not read.

### 2. Visualization was inadequate

I agree, and the repository did this to itself. It made visualization a non-goal:

- The web was locked to server-rendered SVG with no JavaScript.
- "No side-by-side build view" is in Scope as something bikegeo deliberately doesn't do.
- Coverage on `/compare` and "a web view of two builds' fit maps, if the CLI readout leaves a question only a picture answers" are parked.

Meanwhile the CLI-for-agents became the main interface. You and the agents then talked about geometry in words, and the words needed rulings. The reboot's own design notes said a browser view of existing geometry didn't require putting the model in the browser, but the no-JS rule kept the pictures static and unable to overlay.

In a v2, pictures would be the first deliverable, not the last:

- **Scene output from the core:** a list of primitives (points, segments, regions, ellipses) in named coordinate systems. Renderers consume it. A static SVG goes into a doc, a commit, or a chat. An interactive view gives you overlay, zoom, and hover.
- **Agents produce pictures, not only JSON:** `… --svg out.svg` or `--png` on any question. Agents can read images, so a picture can serve as both the evidence and the review artifact.
- **A small set of standard views would have replaced much of the taxonomy debate:**
  - Two or more builds overlaid at BB, or at BRP.
  - A build's reachable saddle region (the parallelogram) and hand patches, drawn over the fit neighborhood in fit coordinates.
  - Coverage as a heat map over effective seat angle and BRP height, one panel per build.
  - The target's uncertainty ellipse and your history of positions (idmatch report, Drop Best, the estimate) as labeled points in the same axes.

That last picture would likely have shown "fit not settled" in week one.

### 3. Brittle, inexpressive modeling APIs, and the case for a lingua franca

I agree with the diagnosis. Today there are two ways to ask anything: a big options object (the URL query, `CoverageRequest`, `NeighborhoodSpec`) or bespoke Go. The bespoke solvers (`fitBox`, `SolvePlanar2DoF`, `FitBuilds`, `intersectBRPCircle`, `FramesetReach`) are each correct for one shape of question. None of them is a value you can combine with another.

The problem has a small, regular structure that the code never names, and it supports two lingua francas, one for semantics and one for analysis.

**A. Mechanism plus reachable sets (the semantics).**

- **A bike is a planar mechanism:** rigid parts joined by a few joint types, each with a range. Slide joints cover insertion, rail position, and spacers. Revolute joints cover rail pitch, bar roll, and stem angle. Discrete choices cover frame size, fork, sag class, post, stem, and bar. A CAD sketch solver does the same job.
- **The reboot looked at a generic graph and rejected it:** "A generic graph of untyped nodes would lose the same per-stage checks." That was a fair objection to an untyped graph. A typed graph (typed joints, typed parts, checked when assembled) keeps the checks and gains generality.
- **Every interesting question becomes set algebra:**
  - **Reach:** the image of the joint ranges is a region in fit coordinates (the saddle parallelogram, the hands' union of patches).
  - **Fit:** the target lies in the reach region.
  - **Coverage:** the measure of reach ∩ neighborhood, divided by the measure of the neighborhood.
  - **Dominance:** inclusion or comparison of those measures across scenarios.
  - **Margin:** the distance from the target to the edge of the region. This is the rail-stop margin Stage 5 found the score ignored.
  - **Landmarks:** points tested for membership.
  - **Inverse fit:** a point in the region and the joint values that reach it.
- **Uncertainty propagates through the same structure:** a distribution over joint values or over targets.
- **What this replaces:** `brp_reach.go`, `neighborhood.go`, `coverage.go`, `dominance.go`, and much of `scoring` are hand-written special cases of these operations.

**B. Tables (the analysis).**

- **The query-key roles are SQL clauses.** Rows are candidates, then come filter, setting, reference, order, and limit. So use a relational or dataframe layer for real.
- **The core expands candidates into a table.** Each build is a row, and computed columns come from A: reaches_target, coverage, rear_travel_deg, handling figures.
- **Questions become short queries** in SQL (DuckDB or SQLite) or a dataframe library (Polars). Both are languages agents write fluently and you can review in one screen. `cmd/narrowing` becomes about 30 lines of SQL. A FRAME_DECISION answer becomes a query plus its result, re-run and checked by a test.
- **A frame decision question might read like this (illustrative):**

```text
target = fit(brp_height=754.1mm, seat_angle=73.6deg, hands=measured)
near   = target.neighborhood(seat_angle=±1deg, brp_height=±10mm, hand_distance=±10mm, hand_angle=-1..+2deg)
builds = catalog.builds(post="redshift_shockstop_pro")

SELECT frame, size, fork, coverage(build, near) AS coverage, rear_travel(build, target) AS behind
FROM builds WHERE reaches(build, target)
ORDER BY coverage DESC
```

**C. Declarative data with provenance as fields (supports both).**

- **Today provenance is a comment:** catalog values sit in Go literals with notes like `// hypothesis: legacy surly_krampus_483`.
- **In a v2,** each value carries its source and evidence kind (published, measured, inferred, hypothesis), using the audit's own vocabulary, along with its precision. Then rounding, measurement σ, and hypotheses can feed uncertainty propagation automatically, and a query can say "exclude results that depend on a hypothesis."
- **Format:** a schema-checked format (TOML or YAML with a schema, or CUE if you want constraints and data in one language) keeps data reviewable apart from code. That would mean reversing "Data is Go values."
- **The Fenrir survey's points and observations would be data in the same form.** geosolve would then be a generic tool, and its output (a posterior over the build's parameters and your positions) would feed fitting as a distribution instead of as rounded prose.

**Recommended layering for v2:**

1. **Geometry kernel:** points, vectors, transforms, and coordinate systems. Keep v1's design, enforced at compile time (see 4).
2. **Mechanism model:** typed parts, joints, and options, loaded from declarative data with provenance.
3. **Evaluators:** forward placement, reach regions, inverse fit, and uncertainty propagation. These are the only places with solver math, each proved once.
4. **Fit space:** the rider model in fit coordinates, with neighborhood and uncertainty as regions or distributions.
5. **Analysis:** tabular expansion plus SQL or dataframes. Questions live as scripts or notebooks with assertions.
6. **Visualization:** scene output, with static and interactive renderers.

The URL becomes what it should have stayed: a serialization of web page state, not the system's API.

### 4. Choice of language

Go earned its place for iteration speed and agent fluency. Your review complaint is real, though, and much of it traces to things Go can't say:

- **Coordinate systems are checked at run time.** The pose package had phantom generics and removed them on 2026-11-26 (`1c6f0bb`, "Replace phantom generics in pose with runtime FrameID checks") because Go generics made them noisy. A function's signature therefore can't tell you which coordinate system it works in.
- **Units are naming conventions:** `float64` with `Mm` and `Deg` suffixes. `pose.Deg` is the exception that proves the point.
- **There are no sum types.** AGENTS.md has a rule ("No nulls in readouts… an object whose `status` names its case") that a Rust `enum` with exhaustive `match` would enforce for free. The same goes for `FitOutcome`, joint kinds, and `BRPReach`'s in-range and height-miss cases.
- **Many AGENTS.md rules compensate for the language:** "Use constructors and methods even within a package," "no struct literals," "Read an `Unsafe…` function's doc comment before calling it," "Errors for bad input, panics for bugs." Each one is a review burden that Rust moves into the compiler, through private fields with module privacy, `Result`, immutability by default, and `unsafe`-style naming that the compiler checks.

What Rust would give this project specifically:

- **Compile-time coordinate systems and units** through zero-cost newtypes and phantom type parameters (`Point<DynamicWorld>`, `Mm`, `Deg`). You learn more from a signature than from a Go one. Avoid heavy units libraries; a few newtypes are enough.
- **Enums for joints, options, and result cases,** so the mechanism model in 3A is natural to write.
- **WASM,** so the same core runs in the browser for interactive visualization with no reimplementation. This removes the browser/core trade-off the reboot accepted.
- **Python bindings (PyO3), if you want,** so the analysis layer in 3B can be Polars or DuckDB in a notebook calling the real core. That keeps the "never restate the formulas" rule intact.

Costs to plan for:

- **Slower compile and test cycles.**
- **Graph structures fight the borrow checker.** Use an arena with indices for the mechanism graph.
- **Type-level cleverness can become its own unreadable dialect.** Hold phantom types to coordinate systems and units, nothing more.

Agents write Rust well. The bigger risk is over-engineered types, not wrong code.

- **Other options considered:** F# has units of measure built in and is very good for DSLs, but weaker for agents and your tooling. Julia (Unitful, plotting) is strong for numerics and weak for review and distribution. Staying in Go is defensible only if the representation changes in 3 are made anyway; switching language without them would repeat the reboot.
- **Recommendation:** a Rust core for layers 1–4, WASM for interactive visualization, and either a Rust-native or a Python-bound analysis layer for 5. Port by reproducing the existing test oracle within its tolerances, as the current Goal already requires.

## Other changes I'd propose for v2

- **A cheap spike before rigor.** Spend the first week answering the decision crudely: a spreadsheet of stack, reach, and effective seat angle, your position history as points on one plot, and the target's uncertainty. Build the rigorous machinery for the questions that survive. This project built machinery for two months, and the decisive fact was in its own narrative notes.
- **Ask what the decision needs before auditing the code.** Before proving a solver optimal, state the objective the decision needs and check the solver serves it. Stage 5's finding that the ranking isn't decision-grade should have been the first question asked, not the last answered.
- **Make the rider's error budget visible.** Every result should carry how much of its spread comes from rider uncertainty, chart rounding, and measurement. When the rider dominates, the tool should say so, and further precision work should stop.
- **Process scaled with rigor rather than with risk.** About 80 "plan/review/accept slice" commits, three AGENTS files, three skills, and a rolling-wave workflow kept agents honest, and the agents did need guardrails. But nine slices for one CLI command is a sign that the design was being found through process rather than through a better representation. Keep the workflow, but run exploratory spikes outside it.

## Keep in v2

- The evidence vocabulary (Proved, Tested, Observed, Measured, Assumed) and the three-question split of physical premise, mathematical consequence, and implementation.
- Point/vector separation and coordinate systems on every value, made compile-time.
- Static and dynamic load states running one chain of transforms.
- Catalog source records with chart precision, upgraded to per-value fields.
- The geosolve approach: declarative observations with σ, a generic solver, blunder detection, and suggestions for the next reading.
- Coverage and statewise dominance as the comparison method.
- FRAME_DECISION's format: the question in your words, how it became model inputs, the answer, and a test that fails when the answer goes stale.
- The existing test suite, as the behavioral oracle for the port.
