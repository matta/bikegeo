# `bikegeo` Post-Mortem and Architecture Review for v2.0

## Executive Summary

**The project succeeded at its human goal, and in doing so exposed the structural limits of its own architecture.** Across 1,048 commits and roughly 47,500 lines of Go plus 2,600 lines of HTML templates written over two months (October–December 2026), `bikegeo` gave an honest, physically verified answer to the original $5,500 purchase question: Matt's fit has not settled yet, and the custom Seven Rev 2 as drawn adds zero unique reachable fits over a Surly Krampus XL at the 460 mm balanced fit (`docs/FRAME_DECISION.md`). Preventing a premature $5,500 custom frame order is a real engineering win.

**Why the software felt harder to work with than it should have:** `bikegeo` went through three distinct problem phases without retiring the earlier architecture:

- **Phase 1 (Single-point workbench):** Weighted 0–100 single-target ranking (`internal/scoring`), a zero-JavaScript server-rendered HTML/SVG web app (`internal/web`), and flat URL query strings as the universal state format (`internal/query`).
- **Phase 2 (Physical audit and 3D workshop metrology):** A rigorous six-stage audit (`docs/fit-audit/`) that fixed genuine physical bugs (static vs. dynamic states, rigid clamping, saddle-to-cockpit coupling, fork sag) and spawned a bespoke 3D least-squares survey solver (`cmd/geosolve` + `internal/survey`).
- **Phase 3 (Decision-making under uncertainty):** Once Stage 5 proved single-point weighted ranking was fragile within 1σ and blind to adjustment margin, the real work shifted to set-valued fit coverage, ridden landmarks, statewise dominance, and elimination funnels (`internal/compare` coverage, `bikegeo coverage`, `internal/query/frame_decision_test.go`, and `cmd/narrowing`).

Because Phase 1's interfaces (URL query god-objects, weighted scoring, and the static HTML web UI) stayed in place while Phase 2 and Phase 3 piled on top of them, the repository ended up carrying **two competing mental models**, **three loosely coupled binaries**, and **10,765 lines of web UI code (~22% of the repo) that still renders the superseded ranking model instead of fit coverage**.

---

## 1. How Well the Architecture Supported the Original Goals

The recent git history (`522fd15` back through `bba3adc`) tells a very clear story: the **physical core** supported the goal admirably, while the **query, analysis, and presentation layers** constantly forced workarounds.

### What worked genuinely well

- **Strict package layering and a pure calculation core:** Enforcing an explicit 0–8 layer DAG and a zero-I/O pure core (`pose`, `bounds`, `parts`, `assembly`, `scoring`, `compare`) via [`internal/layering/layering_test.go`](internal/layering/layering_test.go) was the strongest architectural choice in the project. The calculation engine has no hidden global state, no I/O, and clean unit boundaries — which is exactly why a v2.0 refactor or port to another language can treat the existing tests as an oracle.
- **Physically faithful kinematics earned through testing:** Separating `StaticWorld` from `DynamicWorld`, enforcing affine `Point` vs. `Vector` separation (`internal/pose`), locking saddle rail pitch and handlebar orientation rigidly across load states (`assembly.Build.Place`), and coupling the HandGrip target to the placed BRP (`assembly.FitTarget.CoupledHandGrip`) eliminated real modeling errors that standard bicycle geometry calculators silently ignore.
- **Executable evidence tied to decisions:** Backing [`docs/FRAME_DECISION.md`](docs/FRAME_DECISION.md) with committed assertions in [`internal/query/frame_decision_test.go`](internal/query/frame_decision_test.go) meant that when physical measurements were corrected late in the project (such as correcting the Drop Best rail clamp to 43 mm in `4b634d0` or fixing the Fenrir fork audit in `c439468`), stale conclusions broke tests immediately instead of silently rotting in prose.

### Where the architecture fought the goal

- **Two unresolved decision paradigms coexist in production:** `internal/scoring` (3,012 lines) implements a 9-attribute weighted 0–100 score whose weights nothing ever validated. Stage 5 of the audit proved that leaders on four of five seatposts flipped inside the 1σ measurement box and that frames could rank well while sitting on a rail stop. `internal/compare` coverage (4,874 lines) replaced that conceptually with set-valued reachability and Pareto dominance — yet `/compare`, `bikegeo compare`, and `bikegeo bike` remained wired to weighted scoring, while coverage existed only as CLI JSON.
- **Every real decision question outgrew the CLI:** Look at Questions 1 through 6 in [`docs/FRAME_DECISION.md`](docs/FRAME_DECISION.md). Not a single one was answerable directly with `bikegeo`:
  - **Question 1** (stock post 1 cm back from Fenrir rearmost) required custom Go code in `frame_decision_test.go` to manually bisect seatpost insertion (`lo, hi := 100.0, 260.0`), subtract the Fenrir's `chartError` vector so chart error cancels, and invert static-to-dynamic rail pitch (`newFenrirRear`) because `/bike` only accepts dynamic rail pitch.
  - **Questions 2–4** (sweeping SID D1 sag from 5% to 35% on Hayduke S4, Krampus XL, and Sklar PBJ and inspecting cockpits) required bespoke Go loops combining `compare` coverage for saddle ranges with `bikegeo bike` ranked builds for cockpits.
  - **Question 5** (converting Matt's 445–470 mm tape-measure ride tests into BRP coordinates) again lived in custom Go test code.
  - **Question 6** (constraint funnel, Pareto frontier, multi-fork versatility, handling archetypes, anchor overlap) had to be promoted into a third binary (`cmd/narrowing`) because running 49 uncertainty scenarios across 1,008 builds took ~33 seconds as a test and required post-processing logic `bikegeo coverage` could not express.
- **Codebase size vs. decision leverage:** The repo reached 22,546 lines of production Go, 24,989 lines of Go tests, and 2,569 lines of HTML/CSS templates. A disproportionate share of that mass lives in presentation and plumbing (`internal/web`: 8,196 Go + 2,569 HTML; `internal/query`: 4,544 Go; `internal/survey`: 5,617 Go) rather than the core bike kinematics (`internal/pose` + `bounds` + `parts` + `assembly`: 11,870 Go total, over half tests).

---

## 2. How the Three Separate Go Commands Support the Effort

The three executables in `cmd/` are not a clean Unix pipeline where one tool feeds structured data into the next. They are **three architectural artifacts from three different phases of the project**, connected mainly by copy-pasted floating-point constants, URL strings, and Markdown documents.

- **`cmd/bikegeo` (`serve`, `compare`, `coverage`, `bike`; 404 prod / 1,559 test LOC):**
  - Serves as both the human web server (`serve`) and the agent JSON interface (`compare`, `coverage`, `bike`).
  - Its subcommands reflect two incompatible eras. `compare` and `bike` map cleanly to `/compare` and `/bike` in the web UI. `coverage` has no web page at all, yet it inherited the exact same flat URL-query interface (`bikegeo coverage 'post=...&anchor_frame=...&mark_brp_angle_delta=...'`) purely out of historical consistency.
  - Because `bikegeo` operates on one query string at a time and emits one monolithic JSON payload, it works well for single lookups ("evaluate this exact build") and poorly for comparative analysis ("sweep sag across three forks, group survivors by frame+size, compare against two anchors").
- **`cmd/geosolve` (`internal/survey` + `internal/survey/fenrir`; 4,849 prod / 1,057 test LOC):**
  - Technically impressive: a zero-dependency 3D nonlinear weighted least-squares network solver with `soft_l1` robust seeding, cyclic Jacobi observability checks, Baarda iterative data snooping, and Sherman-Morrison optimal experimental design (`--suggest-next`).
  - Architecturally isolated: it implements its own 3D geometry stack (`internal/survey/space3d.go`) parallel to `internal/pose`, is hardcoded to one bicycle (`fenrir`, `fenrir-catalog`, `fenrir-free`), and feeds downstream `bikegeo` only via **manual transcription of float constants** into [`internal/measurements/fenrir.go`](internal/measurements/fenrir.go) (`fenrirStaticBrpXMm = -221.39`, etc.) and [`docs/RIDER_FIT.md`](docs/RIDER_FIT.md). There is no machine-readable artifact connecting a solved survey to the fit targets.
- **`cmd/narrowing` (373 prod / 0 test LOC):**
  - The clearest symptom of an under-expressive modeling API. Created in commit `1c82f62` to replace a 33-second test for `FRAME_DECISION.md` Section 6, `cmd/narrowing` is a standalone Go binary that **literally concatenates URL query strings with `url.QueryEscape` to call `query.ParseCoverage(url.ParseQuery(...))` inside the same Go module** ([`cmd/narrowing/main.go`](cmd/narrowing/main.go#L55-L63)).
  - Having to serialize structured Go values into URL strings and parse them back inside Go — just to run a five-step constraint funnel, sort the Pareto frontier, group by `(frame, size)`, and print two anchor overlaps — is a textbook sign that the analysis layer is missing a real query/composition API.

---

## 3. Assessment of `fit-audit`

The fit audit ([`docs/fit-audit/`](docs/fit-audit/README.md)) was simultaneously the **most valuable trust-building exercise** in the project and the **biggest source of scope expansion**.

### What it got right

- **It physically validated the chart-to-bike model — isolating rider-fit uncertainty as the dominant factor:** The Fenrir 3D survey (`T4`) was not just about measuring a fit target; it tested whether `bikegeo`'s entire forward pipeline (published geometry chart + fork + lower cup + bench-measured seatpost/adapter + saddle + cockpit) reproduces a real physical bicycle, serving as an empirical proxy for trusting published geometry charts of frames Matt does not own. It succeeded: the catalog frame matched the surveyed bike, the bench-measured Drop Best predicted static BRP within ~2.3 mm, the cockpit model predicted HandGrip within ~1.2 mm, and the survey even caught a real physical discrepancy no chart check could see — the installed 110 mm SID rests at 514.5 mm, 6.5 mm shorter than RockShox's published 521 mm. Crucially, ruling out systematic modeling error is what lets you trust the final conclusion: the bottleneck in the purchase decision really is Matt's unsettled fit, not a bug in how `bikegeo` interprets geometry charts.
- **It caught real physical and implementation bugs:** Before the audit, the codebase conflated static workshop measurements with dynamic states, swept fork sag arbitrarily instead of modeling seated sag per travel class, used fabricated placeholder clamp widths (including an unsourced 30 mm clamp labeled "measured"), lacked T5 saddle-to-cockpit coupling, and had a subtle floating-point FMA mismatch between pruning score and stored score in `FitFrontBuilds` (Stage 5).
- **Epistemic discipline worked:** Requiring every claim to be labeled **Proved**, **Tested**, **Observed**, **Measured**, or **Assumed** prevented agents from presenting unverified heuristics as physical facts.
- **It invalidated the wrong product model early enough to matter:** Stage 5's sensitivity analysis proved that the single-target weighted score was noise at the decision boundary and directly motivated the shift to fit coverage and statewise dominance. Without Stage 5, `bikegeo` might have confidently recommended a frame sitting 2 mm from a rail stop.

### Where it over-invested and stalled

- **Hand-rolling a 5,600-line numerical solver instead of using off-the-shelf tools:** The *goal* of the 3D survey (validating the chart model and bounding measurement uncertainty) was high-leverage and worth doing. The over-investment was the *implementation vehicle*: enforcing the repo's zero-dependency Go rule inside `internal/survey` meant writing ~5,600 lines of bespoke numerical linear algebra (cyclic Jacobi eigensolver, `soft_l1` IRLS, Baarda iterative data snooping, Sherman-Morrison variance updates) from scratch, and still manually copying the solved floats back into `internal/measurements/fenrir.go`. An off-the-shelf Python/SciPy `least_squares` script (~150–250 lines) could have delivered the same chart validation and error propagation at a fraction of the maintenance footprint — and once the chart model was validated, further sub-millimeter tightening on fit targets naturally ran into the physical floor of ±2.5 mm soft-saddle locating repeatability (`fenrirBrpSigmaXMm = 2.96`) and the unmeasured ShockStop PRO seated sag step (4.3 mm down / 5.5 mm back).
- **Prose governance standing in for missing software safety rails:** Six audit stages, over 170 numbered design rulings (`Q159`–`Q172`), multiple measurement manuals, and dedicated audit `AGENTS.md` files created a dense corpus that slowed iteration and required heavy context management. Crucially, this overhead was not arbitrary bureaucracy — it was a rational human response to low trust in agent-driven geometric code when the software lacked compile-time invariants and clear visualizations (see Section 7).
- **Stage 6 never landed:** The final stage — auditing the actual user-facing surfaces (`/compare`, `/bike`, CLI JSON, SVG labels) — was deferred, leaving the web workbench out of sync with the audited core.

---

## 4. How `docs/RIDER_FIT.md` Went

[`docs/RIDER_FIT.md`](docs/RIDER_FIT.md) evolved across 19 commits into a **useful agent-memory guard rail, but a weak representation of a rider's fit**.

- **Where it succeeded — stopping agent amnesia:** In multi-session agentic workflows, agents kept re-asking settled questions (saddle model name, whether the Redshift post was in its static or dynamic state during the idmatch transfer, what HandGrip means on a swept bar, why the current Fenrir doesn't match the idmatch report). Recording confirmed history in one authoritative file stopped that friction cold.
- **Where it fell short — prose-vs-code split-brain:** Rider fit facts ended up scattered across three separate homes that could drift:
  - Historical equipment and transfer prose in [`docs/RIDER_FIT.md`](docs/RIDER_FIT.md).
  - Hardcoded numeric targets and uncertainties in [`internal/measurements/fenrir.go`](internal/measurements/fenrir.go) and [`internal/measurements/idmatch.go`](internal/measurements/idmatch.go).
  - The actual on-bike ride experiments that drove the final decision (the 445, 449, 450, 455, 460, and 470 mm saddle-tip-to-steerer trials and Matt's hand-weight/balance impressions) ended up pasted as a raw text block inside Section 5 of [`docs/FRAME_DECISION.md`](docs/FRAME_DECISION.md#L171-L195) rather than in `RIDER_FIT.md` or structured data!
- **Wrong mental model (static snapshot vs. experiment log):** `RIDER_FIT.md` treated rider fit as a single target coordinate with historical footnotes (roughly half the document is still dedicated to the superseded idmatch session). In reality, fitting is an **iterative empirical log**: `(date, bike + hardware setup, physical reading, derived biomechanical posture, ride feedback, status: too far forward / balanced / rear limit)`. Because `bikegeo` had no first-class data model for ride experiments and fit bands, agents had to manually translate prose notes into `mark_brp_angle_delta=-0.75&mark_brp_angle_delta=-0.38...` every time.
- **Reinforced Cartesian framing:** Recording the headline targets primarily as Cartesian `(-216.29, 722.44)` and `(453.75, 742.96)` anchored both human readers and agents to world `(X, Y)` coordinates rather than biomechanical posture.

---

## 5. Deep Dive on Matt's Four Observations (and What v2.0 Should Change)

### Observation 1: Biomechanical fit target representation and perturbation

**Diagnosis of v1:** You nailed the root cause. In v1, the core target type [`assembly.FitTarget`](internal/assembly/fitting.go#L17-L20) is literally two Cartesian `DynamicWorld` points (`BRP *pose.Point`, `HandGrip *pose.Point`). Because that was the canonical representation from day one:

- Agents naturally perturbed `BRP.x` while holding `BRP.y` constant (changing leg extension as a side effect) or shifted `HandGrip` in world coordinates without coupling it to the saddle.
- Even after `compare/neighborhood.go` introduced polar perturbations for coverage, the 49 uncertainty scenarios in `query/coverage_frontier.go` still shifted targets in raw Cartesian `(±X, ±Y)`, and every CLI command (`compare`, `bike`, `coverage`) still accepted `brp_x`, `brp_y`, `grip_x`, `grip_y` as primary inputs.
- [`bounds.BRPPolar`](internal/bounds/brp_polar.go) arrived very late (`5ba5098`), and because it inherited `internal/pose`'s math heading (`106.67°` counter-clockwise from `+X`), every document had to translate it in parentheses (`"106.67° (16.67° behind vertical)"`) so a human could read it.

**v2.0 proposal — make biomechanical posture the only fit-target representation:**

- **Rear position as `(brp_height, effective_brp_angle)` in geometry-chart seat-angle convention:** Instead of `106.67°` CCW from forward (or `(-216.3, 722.4)`), express BRP as **BRP height (754.1 mm)** and **effective BRP seat angle (73.33°)** — measured aft from horizontal, the exact same convention as every bicycle geometry chart's seat tube angle (`180° − heading`). A cyclist immediately knows what `73.3° at 754 mm` means against a frame with a `74°` or `72.5°` seat tube angle: slacker means further back, steeper means further forward, zero mental subtraction from 90° or 180°.
- **Front position structurally relative to BRP, never BB:** Represent hands natively as `(brp_to_grip_distance, grip_elevation_angle)` (or `(brp_to_grip_distance, grip_rise_above_brp)`), anchored at BRP rather than BB. When HandGrip is defined *relative to BRP* in the type itself, uncoupled world-coordinate hand shifts become unrepresentable — T5 saddle-to-cockpit coupling holds by construction instead of via a helper method (`CoupledHandGrip`) that callers have to remember to invoke.
- **Cartesian coordinates live only at the workshop boundary:** Tape readings and 2D `(X, Y)` coordinates from BB belong strictly to `Measurement` types (`StaticMeasurement -> DynamicPosture`). Once converted into a `FitPosture`, the only perturbation operators exposed are biomechanical: `shift_effective_seat_angle(delta_deg)` / `shift_along_arc(delta_mm)`, `shift_brp_height(delta_mm)`, `shift_cockpit_distance(delta_mm)`, and `shift_cockpit_angle(delta_deg)`.
- **First-class fit bands and landmarks:** A rider's fit is rarely one point; it is a **fit band** (e.g., effective BRP angle `73.0°–73.7°`, BRP height `754 ± 5 mm`) plus named ridden trials (`450 mm: heavy hands`, `460 mm: balanced`, `470 mm: rear limit`). Making `FitBand` and `Trial` core domain objects eliminates ad-hoc delta flags.

---

### Observation 2: Visualization as a first-class tool, not an afterthought

**Diagnosis of v1:** The irony of v1 is that `internal/web` is the single largest part of the codebase (**8,196 lines of Go + 2,569 lines of HTML templates = 10,765 lines**) and still failed to give Matt visual intuition. Two choices caused this:

- **Visualizing the wrong thing:** Almost all visual effort went into drawing a single bike's side-view silhouette (`/bike`, 1,105 lines in `internal/web/diagram.go`) and a giant tabular scoreboard (`/compare`). Meanwhile, `docs/DESIGN.md` explicitly scoped out side-by-side comparison (*"No side-by-side build view: open builds in separate browser tabs"*). That forced Matt to compare multi-dimensional fit envelopes by reading dense text dumps (`min=156891`, `behind460=7.5mm`, `anchor_only=12100`, `lms=.565.`), which in turn put enormous pressure on nomenclature and taxonomy just to describe geometric shapes in words.
- **Self-imposed zero-JavaScript SSR friction:** Because every control was a plain `GET` form and every view required bespoke Go HTML templates, evolving the UI was painfully slow. Notice that `internal/compare/coverage.go` *already computes* `SaddleMap` (a 2D grid plus the exact 4-corner `ReachableRegion` parallelogram!), yet Slice 31b to display it on `/compare` was abandoned because wiring it into the SSR templates cost more effort than emitting CLI JSON.

**v2.0 proposal — visualize the decision space from day one:**

- **Plot geometric envelopes first, single-bike stick figures second:** Three compact 2D graphics answer 90% of the questions in `FRAME_DECISION.md` at a glance:
  - **BB-anchored Fit-Envelope Overlay:** Draw 2–4 candidate frames' exact **BRP reachable parallelograms** (seatpost insertion × rail travel) and **cockpit reach patches** (stems × spacer stacks) superimposed on one BB-centered canvas, right on top of the rider's **fit band**, **ridden landmarks** (`450 / 455 / 460 / 465 / 470 mm`), and **measurement uncertainty ellipse**. One glance shows why the Fenrir falls short, why the Rev 2 sits at its rear stop, and why the Krampus XL straddles the band — without reading a single `fit_count` integer.
  - **Fork-A2C / Sag Sensitivity Chart:** Dynamic fork axle-to-crown on the X-axis (annotated with 15%–25% sag bars for 100/110/120 mm forks and rigid forks) vs. achievable effective BRP angle on the Y-axis, with the rider's target band shaded horizontally. That single plot completely replaces Questions 2, 3, and 4 in `FRAME_DECISION.md`.
  - **Handling Delta Scatter (anchored to current bike):** Trail vs. BB drop (and rear center vs. wheelbase) plotted as deltas from Matt's Fenrir at `(0, 0)`, making Archetypes A, B, and C visually unmistakable.
- **Decouple visualization from the calculation server:** Never write 10,000 lines of Go HTML templates again. Have the headless core emit **exact geometric primitives** (polygons, arcs, segments, landmarks, metadata) as JSON, and render them via either:
  - Standalone self-contained SVG / HTML report files generated directly by the CLI or a thin Python plotting script (so both humans and agents can drop a plot straight into any investigation), and/or
  - A tiny interactive browser view powered by the **same core compiled to WebAssembly** (allowing real-time fork-sag sliders, toggling frame overlays on/off, and hovering any point in the BRP parallelogram to see its feasible stems instantly, with zero server round-trips).

---

### Observation 3: Modeling architecture, API expressiveness, god-objects, and DSLs / "lingua franca"

**Diagnosis of v1:** The core kinematics (`internal/parts` + `internal/assembly`) are actually fairly clean, but everything above them suffered from **missing intermediate abstractions** and **overloading the URL query string as a god-object**:

- `internal/query` grew to 4,544 lines parsing flat string maps (`25` keys on `/bike`, `16` keys with six SQL-like clause roles on `coverage`). Flat key-value dictionaries cannot compose, cannot express parameter sweeps (`sag = 15%..25%`), cannot express relative anchoring (`delta between two posts on the same frame`), and cannot express multi-step pipelines (filter → group → Pareto → anchor overlap).
- Because the core returned large monolithic structs (`BikeResult`, `CoverageResult`) tuned to one web page or CLI subcommand, every novel question forced either a new query key (bloating the god-object) or a new Go program (`frame_decision_test.go`, `cmd/narrowing`).
- **A missed mathematical simplification in the core:** Right now `internal/compare/coverage.go` brute-forces a 4D grid of **287,091 discrete fits × 49 scenarios (~14 million evaluations)** per run, taking 33 seconds in `cmd/narrowing`. Yet mathematically, the rear cockpit's reachable BRP set is an **exact 2D convex parallelogram**, and each stem's reachable HandGrip over continuous/1 mm spacers is a **1D line segment** (thickened by the fit oval into an exact capsule). Computing **exact 2D set geometry** (polygon clipping, arc-polygon intersection for exact BRP travel, segment-oval checks) turns brute-force sampling into exact analytical primitives that are orders of magnitude faster *and* directly plottable as SVGs.

**v2.0 proposal — two clean "lingua francas" instead of a custom programming language:**

Be cautious about inventing a full custom DSL (custom lexer/parser/evaluator): bespoke languages create maintenance debt, lack editor/debugger support, and force both humans and agents to learn idiosyncratic syntax. The far stronger pattern is **two clean, standard lingua francas** backed by a tiny, composable core algebra:

- **Lingua Franca 1 — Declarative data specs (TOML or YAML) for parts, builds, and rider fit logs:**
  - Every frame chart, fork, seatpost, saddle, stem, handlebar, workshop survey, and rider fit trial lives in a concise, human-readable, schema-validated data file — not Go source code.
  - Testing a hypothetical custom frame ("Seven Rev 3 with 72.5° STA and 5 mm longer head tube") becomes editing a 10-line TOML file instead of adding a Go file, updating catalog-count pins, and recompiling.
  - The rider fit log (`rider_fit.toml`) becomes a single source of truth that holds confirmed equipment, dated workshop surveys (with uncertainty), and dated on-bike trials (`450 / 455 / 460 / 470 mm`) with ride notes — unifying `RIDER_FIT.md`, `internal/measurements`, and `FRAME_DECISION.md` Section 5.
- **Lingua Franca 2 — A small, composable kinematic + reachability algebra hosted in a real scripting/query environment (Python bindings or DuckDB/SQL):**
  - Reduce the core API to **five crisp, composable verbs** over immutable domain values:
    - `assemble(frame, fork, cup, post, saddle, cockpit) -> Bike` (with parameter ranges like `sag: 15%..25%` or `fork: [sid_110, enve_490]` handled naturally by composition, not special flags).
    - `place(bike, settings, load_state) -> Placement` (exact forward kinematics in `Static` or `Dynamic` state).
    - `reachable_brp(frameset, post, saddle) -> Polygon` (exact 2D BRP parallelogram, plus exact arc intersection at any `brp_height` to give `effective_seat_angle` range directly).
    - `feasible_cockpits(frameset, posture, stems, spacers, bar) -> Vec<CockpitSolution>` (and the exact 2D grip reach patches).
    - `evaluate(builds, fit_band, landmarks) -> Table` (clean flat rows of exact margins, reachability, coverage, handling).
  - Expose those five primitives directly to **Python (via PyO3)** — or emit structured tables to **DuckDB/SQL** — as the interactive analysis and plotting shell. Suddenly:
    - Sweeping SID sag from 5% to 35% on Krampus XL is a 5-line Python loop + a 3-line plot.
    - `cmd/narrowing`'s 373 lines of URL-concatenating Go collapse into ~30 lines of declarative relational filtering, Pareto dominance, grouping, and plotting.
    - Both Matt and agents already speak Python/SQL fluently, with zero custom parser to maintain and instant Matplotlib/SVG/HTML visualization.

---

### Observation 4: Choice of language — Go vs. Rust (and what actually makes code reviewable)

**Diagnosis of why Go felt hard to review here:** Your observation — *"in a language where everything is code, I can infer less about the behavior of the program by reading individual functions"* — is backed up directly by reading `internal/pose`, `internal/bounds`, `internal/assembly`, and `internal/query`:

- **Invariants are invisible in Go function signatures:** Take `func (d *RearCockpitDoF) FitToBRP(target pose.Point) (*SeatedFrameset, []bounds.InputField, error)` in [`internal/assembly/bike.go`](internal/assembly/bike.go#L126). Reading that signature tells a reviewer *nothing* about:
  - Which coordinate system `target` must be in (`DynamicWorld`? `StaticWorld`? `SaddleLocal`?) — `pose.CoordinateSystem` is a runtime `uint16` ID enforced only by panics.
  - Whether `d`, `target`, or the returned `*SeatedFrameset` can be nil or uninitialized zero values — so every method starts with `d.requireValid()` and `if !saddle.Valid() { panic(...) }`.
  - Whether the method mutates `d` — Go has no `const` or `&self` vs. `&mut self`, so you must read the body to verify purity.
  - What valid combinations of result fields exist — Go lacks algebraic sum types (`enum`), so [`query.BikeResult`](internal/query/bike.go#L116-L128) carries five nullable pointer fields governed by doc-comment rules, and `AGENTS.md` had to mandate a manual JSON `"status"` convention to simulate tagged unions.
- **High ceremony-to-domain ratio:** Defensive validity checks, `SystemMint` capability tokens, `if err != nil` ladders, manual `slices.SortStableFunc` comparators, and hand-written JSON/URL mappers obscure the underlying 2D geometry during code review.

**How Rust specifically addresses these pain points in `bikegeo` v2.0:**

- **Compile-time coordinate systems via phantom types:** `Point<DynamicWorld>`, `Point<StaticWorld>`, `Vector<SaddleLocal>`, `Transform<FrameLocal, DynamicWorld>`. Mixing a static measurement with a dynamic target becomes a **compile error**, completely eliminating `CoordinateSystem` runtime registries, `sync.RWMutex`, `SystemMint`, and hundreds of lines of runtime panic tests.
- **Physical units in the type system:** Distinct lightweight newtypes (`Mm`, `Deg`, `EffectiveSeatAngle`, `SagPct`) make function signatures self-documenting. Seeing `fn dynamic_a2c(static_a2c: Mm, travel: Mm, sag: SagPct) -> Mm` lets a human reviewer verify intent from the signature alone.
- **Algebraic data types (`enum`) make invalid states unrepresentable:**
  - `enum Fork { Rigid { a2c: Mm, offset: Mm }, Suspension { static_a2c: Mm, travel: Mm, offset: Mm, sag: Sag } }` — a rigid fork literally cannot have sag.
  - `enum BrpReach { InRange { min_sta: EffectiveSeatAngle, max_sta: EffectiveSeatAngle, ... }, HeightOutOfRange { miss: Mm } }` — no nullable fields, no forgotten `status` tags, and exhaustive `match` guarantees every caller handles every case.
- **Typestate and explicit mutability for review confidence:** Reading `&self` guarantees no mutation; non-nullable values eliminate `requireValid()` and nil-pointer guards; typestate (`Frameset` → `SeatedFrameset` → `Build`) guarantees valid construction at compile time; `Result<T, E>` with `?` removes error-plumbing clutter.
- **The compiler as an automated pre-reviewer for agentic work:** In an agent-driven workflow, Rust's strong type checker catches coordinate-frame mix-ups, missing enum branches, and invalid state transitions *before* Matt ever opens a diff.
- **Ecosystem multiplier (PyO3 + WASM + Serde):** A single pure-Rust `bikegeo-core` crate compiles natively for fast CLI runs, exposes Python bindings via `PyO3` for notebooks/plotting/decision pipelines, compiles to `wasm32` for an instant interactive browser fit-envelope viewer, and deserializes TOML/YAML data specs cleanly via `serde`.

**Honest caveats about Rust (how to avoid trading one pain for another):**

- **Slower compile loop than Go:** Incremental builds on a clean pure-computation crate with minimal dependencies stay fast (a few seconds), but adding heavy proc-macro or web-framework crates hurts iteration speed. Keep `bikegeo-core` lean (`serde` + minimal math).
- **Avoid type-level gymnastics:** Rust can become *less* reviewable than Go if agents over-abstract with deep trait hierarchies, complex lifetimes, or generic unit libraries (`uom` error messages can be brutal). Set an explicit v2.0 rule: **boring, value-oriented, algebraic Rust** — `Copy` structs for geometry, concrete newtypes, simple `enum`s, flat modules, no unnecessary traits or lifetimes.
- **Keep `internal/layering`'s foresight:** As [`internal/layering/layering_test.go`](internal/layering/layering_test.go#L8-L10) already noted, the existing Go CLI JSON and invariant tests serve as a ready-made cross-language oracle if you port the core to Rust.

---

## 6. Proposed Blueprint for `bikegeo` v2.0

If rebooting `bikegeo` from scratch around these lessons, the entire system could likely be **under one-third the size of v1** while being far more visual, more expressive, and easier to review:

- **1. `bikegeo-core` (pure Rust library, zero I/O):**
  - Phantom-typed 2D geometry (`Point<Space>`, `Vector<Space>`, `Pose<Space>`, `Transform<From, To>`), lightweight unit newtypes (`Mm`, `EffectiveSeatAngle`, `SagPct`), and explicit `Static` / `Dynamic` states.
  - Biomechanical `FitPosture` (`brp_height`, `effective_seat_angle`, `cockpit_reach`, `cockpit_angle`) and `FitBand` as the sole fit-target model.
  - Exact 2D reachability geometry (BRP parallelogram polygon, exact arc-polygon intersection for saddle travel, exact stem-spacer grip segments/capsules) instead of brute-force 287k-point grids as the primitive.
  - Verified against v1's golden test cases and Stage 2/4/5 audit invariants.
- **2. Declarative data directory (`data/` in TOML):**
  - `frames/*.toml`, `forks.toml`, `seatposts.toml`, `saddles.toml`, `stems.toml`, `handlebars.toml` — validated by schema and chart-consistency tests, editable in seconds without touching code.
  - `rider_fit.toml` — structured rider record uniting confirmed equipment, dated workshop measurement sessions (with 1σ uncertainty), and dated ride trials (`445–470 mm` with impressions and computed biomechanical posture), replacing the prose-vs-code split between `RIDER_FIT.md`, `internal/measurements`, and `FRAME_DECISION.md`.
- **3. Lightweight exploration, visualization, and agent interface (Python via PyO3 +/or WASM UI):**
  - **No URL query god-objects and no bespoke SSR HTML templates.**
  - A thin CLI (`bikegeo`) emits clean JSON and standalone SVG/HTML visual reports (Fit-Envelope Overlay, Fork-A2C Sensitivity Ribbon, Handling Delta Scatter).
  - A thin Python package (`bikegeo` via PyO3) lets both Matt and agents run sweeps, elimination funnels, Pareto frontiers, and custom plots in 20-line scripts or notebooks — completely eliminating the need for `cmd/narrowing` and 700-line decision tests.
  - Optional: compile `bikegeo-core` to WebAssembly for a single static HTML page where Matt can overlay 3–4 candidate frames' fit envelopes and drag fork sag or effective seat angle in real time.
- **4. Right-sized metrology (separate, standard-library/SciPy tool):**
  - Keep 3D workshop survey validation as a first-class workflow for verifying the chart-to-bike model on a real reference bike, but build it on standard numerical tools (e.g., a ~150–250 line Python/SciPy `least_squares` script instead of ~5,600 lines of hand-rolled Go linear algebra) that emits a validated `session.toml` consumed directly by `bikegeo` with zero manual float transcription.

---

## 7. Improving the Agent-Driven Development Process

A central lesson of v1 is that **heavy Markdown process was a symptom of missing structural safety rails, not a permanent requirement of working with AI agents.**

### Why the trust-deficit loop happened in v1

Being skeptical of agent-written geometry code when making a $5,500 physical decision is completely sound engineering judgment. The trouble in v1 was *how* that skepticism had to be satisfied:

- **No pictures forced verbal rigor:** Because the software could not visually show a bike's reachable BRP parallelogram, fork pitch, or cockpit reach patches overlaid on your fit band, the only way to verify geometric reasoning was through English prose, JSON dumps, and tables of numbers. Prose is inherently ambiguous about 2D spatial relationships — so verifying geometry in prose inevitably forced an airtight verbal taxonomy and constant prompting for clarity.
- **Soft runtime invariants forced manual/multi-model audits:** Because Go could not encode coordinate spaces, units, immutability, or saddle-to-cockpit coupling in function signatures, trusting a change meant either reading hundreds of lines of Go implementation or asking a second AI model to cross-check the first.
- **Prose rules drift across sessions:** Whenever an invariant lived only in Markdown (`AGENTS.md`, `RIDER_FIT.md`, numbered `Q#` rulings), fresh agent sessions could miss or subtly violate it — reinforcing low trust and triggering even more rules and cross-checks.

### How to build high trust with far less process in v2.0

The right goal for an agent-driven workflow is **high trust at low human cognitive cost**: shift verification out of prose and cross-examinations and into deterministic checks that the software enforces automatically.

- **1. Promote prose rules into compile-time safety rails:**
  - Treat every "never do X" rule in `AGENTS.md` or a ruling ledger as a smell: before writing a Markdown rule, ask whether a type, enum, or schema check can make X unrepresentable.
  - When `Point<StaticWorld>` cannot be passed where `Point<DynamicWorld>` is expected, when `HandGrip` is structurally relative to `BRP`, and when `Fork` is a sum type separating `Rigid` and `Suspension`, agents literally cannot commit the entire class of bugs you spent weeks auditing against — and you can trust a diff by reading the type signatures instead of policing prose.
- **2. Make visual diffs a standard review artifact:**
  - Configure the test or build loop to emit a small fixed set of **deterministic reference SVG plots** (for example: Fenrir static vs. dynamic overlay, Krampus vs. Rev 2 fit-envelope overlay, and a fork-A2C sensitivity ribbon).
  - Human vision is an extraordinarily fast geometric verifier. You can spot a flipped sign, a tilted rail angle, a wrong offset direction, or an implausible reach patch in half a second on an overlaid diagram — the same defect that takes 20 minutes of careful reading to catch in Go code or JSON. Good visualizations eliminate half the need for an elaborate verbal taxonomy.
- **3. Replace multi-model prose cross-checking with property tests and simple oracles:**
  - Asking Model B to audit Model A's implementation catches some issues, but it is slow, verbose, and often devolves into stylistic debate while still missing edge-case math bugs.
  - **Executable physical laws (property-based tests / fuzzing)** give stronger guarantees automatically on every commit: assert over thousands of randomized builds that static-to-dynamic transforms preserve rigid distances between frame landmarks and clamp-locked saddle landmarks, that increasing fork A2C monotonically slackens effective seat angle and moves BRP rearward, that `forward(inverse(target)) == target` whenever unconstrained, and that set-overlap counts conserve totals.
  - **Independent brute-force oracle tests:** Whenever you write a clever or fast algorithm (such as exact 2D reachability polygons or pruned rankings), test it against a tiny, dead-simple brute-force forward-kinematics reference in the test suite. You only need to inspect 20 lines of obvious oracle code to trust 500 lines of fast production code.
- **4. Use multi-model review selectively — at the premise layer, not the code layer:**
  - Multi-model cross-checking still has a high-value role: **challenging physical assumptions and domain abstractions *before* code is written** (for example, "is our model of how a linkage seatpost moves under sag missing a rotation?", or "what is the cleanest biomechanical coordinate system for fit targets?").
  - Once the physical premises and abstractions are settled, let the compiler, property tests, simple oracles, physical Fenrir ground-truth test, and visual diffs carry day-to-day verification.
- **5. Collapse Markdown governance to three lean artifacts:**
  - **Code + tests + visual snapshots:** The sole authority for correctness (no multi-stage audit binders or `Q#` ledgers).
  - **Schema-validated data files (`data/*.toml`, `rider_fit.toml`):** The sole authority for catalog specs, measurements, and ride trials (with short inline provenance comments).
  - **One short `DESIGN.md` + `AGENTS.md` (1–2 pages total):** Only the project goal, module boundaries, and human preferences that cannot be expressed in code.

---

## Summary of Key Takeaways

- **What v1 proved:** Physical rigor (static vs. dynamic, rigid clamping, T5 coupling, physical Fenrir validation) and decision-under-uncertainty (fit coverage + statewise dominance over weighted single-point scores) are the right domain ideas; keep them intact in v2.0.
- **What v1 taught us to discard:** Cartesian world `(X, Y)` as the fit-target model, single-point weighted scoring, flat URL query strings as an analysis API, bespoke zero-JS SSR web templates, manual Go linear algebra where standard tools exist, prose-only fit logs disconnected from structured ride-trial data, and heavy Markdown governance standing in for compiler checks and visual verification.
- **What v2.0 buys:** Compile-time physical invariants in boring algebraic Rust (for effortless human review), biomechanical posture coordinates (effective BRP seat angle + BRP-relative hands), exact 2D geometric reachability that renders directly to SVG/interactive visual diffs, property-and-oracle testing that replaces multi-model prose audits, and a clean Python/TOML exploration layer that makes every future decision question a 20-line script and a picture instead of a 400-line binary.
