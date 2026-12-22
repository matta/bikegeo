# Absorbing the Good from `v2` into Go

This high-level plan outlines how to back-port the primary architectural, visual, data, and verification wins from the `v2/` Rust spike into the root Go (`v1`) implementation on `main`, and then delete `v2/` once Go absorbs them. It describes the shape of the work and the reasons for it. What is left to do is in the Pebble tasks tagged `phase`, which `pebble list --tag phase` lists.

> **Goal alignment note ([DESIGN.md](DESIGN.md)):** Executing this plan starts with Matt resetting the Rust-oriented Goal in [DESIGN.md](DESIGN.md) to make Go the active codebase again while keeping [POST_MORTEM_V2_RUST.md](POST_MORTEM_V2_RUST.md)'s 2.0 architectural breakthroughs.

---

## 1. Guiding Principles & Deliberately Not Ported

- **Build in the root Go app and use `v2` as a live reference while porting:** Land Go improvements one phase at a time while keeping every existing `v1` capability green (`cmd/geosolve`, the 17-frame / 19-fork catalog and manufacturer fork limits, `bikegeo coverage` 49-scenario statewise dominance, `cmd/narrowing`, and `frame_decision_test.go`). Until `v2/` is deleted, treat `v2` as a differential reference oracle: explain any behavioral divergence with a physical measurement, published dimension, or independently derived invariant per [DESIGN.md](DESIGN.md).
- **One decode struct per data file, feeding existing Go constructors:** Do not recreate `v2`'s fallible scalar wrappers (`checked_add`/`checked_sub` on `Mm` and `Deg`), 3–5 tier shadow DTO hierarchies (`*Record` → `*Spec` → domain → `*Readout`), phantom load-state or per-joint coordinate generics, or in-core `Sourced<T>` provenance wrappers. Each on-disk data file decodes strictly (rejecting unknown keys) into one plain Go file-schema struct that feeds `v1`'s existing package-sealed validating constructors directly, keeping plain `float64` / `pose.Deg` arithmetic and `internal/pose`'s runtime `CoordinateSystem` and affine `Point`/`Vector` checks.
- **Keep `internal/assembly`'s typed solver, while decoupling component ports from `FrameLocal`:** `v1`'s forward placement and closed-form 2-DoF inverse fitting already match `v2` to `< 1e-9 mm`. Do not port `v2`'s string-keyed `kinematics::Tree` or runtime topology discovery—exporting URDF directly from Go placements captures the independent `urdf_oracle.py` check without a second geometry engine (a general kinematic/constraint solver is warranted only if closed-loop multi-link travel curves, 3D out-of-plane `SE(3)` cockpits, or free-form CAD constraint swaps enter scope). Do, however, loosen `internal/parts` mounting ports (`SteererPort`, `SeatTubeSocket`, `ClampedSeatpost`) from hardcoding `FrameLocal` so standalone components and sub-assemblies (just a fork, just a seatpost + saddle, or just a steerer + spacers + stem + handlebar) can place themselves against any root datum `Pose` and emit `PlacedNode` sketches and joint/landmark markers without fabricating a dummy bicycle `Frame`—directly enabling post-`v2` interactive component inspectors.
- **Deliberately not ported — eccentric bottom brackets and WASM:** Zero frames in the 17-frame catalog use an eccentric bottom bracket (an EBB would simply be an outer spindle-offset loop if ever needed), and the localhost workbench has no use for `wasm32` targets.
- **Preserve cold-start durability and a strict dependency boundary:** Keep the inner edit loop fast and synchronous (`go vet ./... && go test ./...` in seconds, with no Node needed for any Go build, test, or CLI command) so the repository wakes up effortlessly after months away on the bike. Restore [../Makefile](../Makefile)'s `boundary` check enforcing zero external runtime dependencies across `./cmd/bikegeo`, with **one explicit allowlisted exception** for a single pure-Go TOML decoder so catalog, survey, and scenario files support comments and strict unknown-field rejection.

---

## 2. What Gets Back-Ported to Go

### 2.1 Preference-Free Physical Core, Bidirectional Joint Margins, and Retiring Weighted Scoring

Adopt `v2`'s clean separation between physical calculation (Layer 2: computing all reachable setups, exact BRP and cockpit reach envelopes, handling metrics, and the **bidirectional room left on every bounded joint** without hidden preferences or defaults) and user-level analysis (Layer 3: explicit user-visible `GripOval` settings rather than hardcoded constants, filtering, deterministic user-chosen order keys such as closest grip, shortest stem, most rail margin, or lowest BB, grouping, and 49-scenario uncertainty statewise dominance). Delete `internal/scoring` and strip the unvalidated `0–100` weighted heuristic score out of `/bike`, `/compare`, `internal/query`, and `cmd/bikegeo` early so set-valued coverage and transparent physical sort axes become the single decision model.

### 2.2 Biomechanical Fit Targets, Explicit Hand Coupling, and Sag as a Setting

Keep fit targets as the Cartesian `(X, Y)` points they are measured and recorded as, but fit and report the saddle the way `v2` does: in polar coordinates about BB (`BRP height + chart-convention BRP angle`, building directly on `internal/bounds/brp_polar.go`), because a saddle move at fixed leg extension follows a circle about BB. Add saddle-top pitch (`saddle_top_pitch_deg`) rather than rail pitch, paired with an explicit `CoupledToBrp` vs. `FixedHands` hand-target relation. Fit the rear first so `CoupledToBrp` cockpit evaluation and diagrams always anchor to the setup's *placed* BRP (preserving `v1`'s existing `FitTarget.CoupledHandGrip` behavior while adding `FixedHands` for fixed-stem saddle trials). Move fork sag out of physical fork catalog records and into scenario/query settings (`84dee6c`) so catalog records hold strictly physical part facts.

### 2.3 Strict Query Roles, Explicit Incompatibilities, and Status-Tagged Outcomes

Unify queries and saved scenario files under `v2`'s ordered, single-role evaluation clauses (`Filter` → `Setting` → `Reference` → `Order` → `Distinct / Limit`, with zero hidden physical or ranking defaults in code) and status-tagged, null-free row outcomes (`Reached`, `HandsOutOfRange`, `RearLimit`, `HeightOutOfRange`) replacing multi-nullable-pointer structs like `BikeResult`. Enforce `v2`'s three-outcome discipline across both CLI and web views: fail closed with typed errors on invalid inputs or unknown fields (backed by negative tests asserting the exact offending field), report incompatible part pairs (headset standards, steerer bores, clamp footprints, manufacturer fork limits) explicitly by mismatched joint rather than silently dropping them, and keep unreachable fit targets as normal inspectable rows carrying their clamped setup and miss reason. `v2`'s `solve` and `check` commands are not ported: `bikegeo compare <file>` already runs a saved query, and Go tests check the data files.

### 2.4 Test-First Audit of `v2` Bug Fixes and `v1` Surface Gaps

Rather than assuming `v1` and `v2` share identical defects, walk `v2`'s defect history via temporary Go tests first and land each confirmed `v1` bug as an isolated commit with a regression test. Specifically verify:

- evaluating each cockpit option with its own fork sag (`06120f2`) and moving every fit readout, fork selector, comparison row, and diagram to report dynamic axle-to-crown at seated sag rather than static full-extension length (`v1` surface audit)
- aligning `bikegeo coverage` target-fit pass checks with discrete catalog stems at 1 mm spacer steps (`baa1c77`) so `coverage` and `bikegeo bike` agree exactly
- probing bounded clamp angles inside their legal interval rather than assuming `0°` (`61cb8f7`)
- checking fork clearance at full compression (`f4f80da`), requiring positive derived effective top tube (`6ec6507`), and rejecting horizontal leveled steering or seat axes with typed domain errors rather than `math.NaN()` in `TrailMm` / `EttMm`
- enforcing explicit frame seatpost-insertion bounds with no hidden default lower headset cup (`e577536`) and physical-only upper headset stack (`8995a08`), ensuring any incompatible `(frame/size, seatpost)` or `(frame, lower_cup, fork)` pair is surfaced as a typed joint-mating incompatibility rather than aborting whole-catalog `compare` / `coverage` runs
- preserving `v1`'s placed-BRP hand-target coupling (`FitTarget.CoupledHandGrip`) across solver and new comparison diagrams as `FixedHands` lands
- standardizing positive-forward (`+X`) rail-offset and chart-convention `BrpAngle` signs, wrapping survey frame-pitch deltas and `GripOval` major-axis headings to `[-180°, 180°]` (`4045b85`, preserving `.Turn(-90)` orthogonality across extreme finite inputs), and eliminating `-0.00°` formatting and misleading empty-funnel diagnostics (`ba6bee2`)

### 2.5 Catalog, Surveys, and Scenarios as Declarative TOML Data Files

Move catalog items (all 17 frames, 19 forks, seatposts, stems, handlebars, headset cups, and source citations), solved workshop surveys, and saved analysis scenarios out of Go struct literals into strict, human-editable TOML files under a top-level `data/` directory (rejecting unknown keys on load, keeping the narrative `internal/catalog/*.md` provenance investigations in place, and letting `cmd/geosolve` export solved survey landmarks directly rather than hand-copying numbers into `fenrir.go`). Pair `data/` with `v2`'s lightweight out-of-band provenance pattern: core geometry types hold plain numbers, while data records cite a default `source` ID and require any unmeasured dimension to carry `assumed = true` plus an explanatory `note`. Every calculation reports **only the `assumed_inputs` actually used by that calculation** in CLI JSON and on the web page—curing silent clamp-length and headset-stack guesses while preserving `v1`'s manufacturer fork limits, chart rounding precision, allowances, and basis-consistency tests.

### 2.6 The Unified Workbench Web Interface (Visual Design, Interactive What-Ifs, and No Split-Brain State)

Rebuild `v2`'s `/workbench` look and layout as a React app over a Go JSON and SVG API ([WEB_API_DESIGN.md](WEB_API_DESIGN.md)), reusing the design tokens in `v2/crates/app/assets/workbench.css`, with interactive what-if controls rather than a read-only scenario viewer. Preserve the light engineering palette (`#f3f5f8` canvas, `#ffffff` surfaces, `#111827` ink, `#004488` accent blue, semantic outcome badges, `>= 1rem` tabular numerals sized in `rem`/`em`, and responsive single-column layout on narrow screens), the persistent `19rem` sticky left rail (saved scenarios, interactive what-if/filter disclosures, active posture summary, and incompatibility/assumed-input counts), the steady 1:1 `<svg>` stage held at a constant vertical offset beneath the single-line `Anchor: BB | Saddle | Ground`, `Load: Dynamic | Static`, `Region: Full | Saddle | Cockpit` bar, the right-hand Selected Build inspector (showing static workshop setup for stand reproduction, dynamic fit and bidirectional joint margins, and static vs. dynamic handling), and the candidate funnel strip plus tight-margin-highlighted results table below. Go remains the sole source of truth for geometry, validation, filtering, sorting, and SVG generation, and exploratory tweaks never overwrite saved files.

### 2.7 Comparison SVGs, 4-Tier Label Layout Solver, and Verification Oracles

Port `v2`'s decoupled `Scene` and `Plot` SVG architecture, its **4-tier geometry-aware label layout solver**, and its black-box verification net into Go. On the visual side, every diagram must consume the solver's computed placements and resolved targets directly (never re-deriving geometry in view code) to render part-sketch bike and standalone sub-assembly views, BB-aligned multi-frame fit-envelope overlays (BRP parallelograms, fixed-height BRP arcs, ride-trial landmarks, discrete stem/spacer hand-reach patches, and grip/uncertainty ellipses), static-vs.-dynamic overlays, and fork-A2C/sag sensitivity plots—with the 4-tier collision-checked label engine eliminating manual label-overlap tuning and **golden SVG snapshot tests** guarding output stability. On the verification side, port randomized physical-law invariant tests (rigid distances preserved across load states, inverse-forward round-trip identity, world-translation invariance, monotonic fork-A2C seat-angle shift), the ~20-line brute-force forward-kinematics reachability sampler, and a lightweight URDF exporter feeding `tools/urdf_oracle.py` (`yourdfpy` + `scipy`, failing closed if expected cases are missing) alongside `frame_decision_test.go`.

---

## 3. (DONE) Resurrecting Go Guidance in `AGENTS.md` and Skills

---

## 5. Deferred Review Findings

Known gaps after phase 5a and findings from the phase 5, 5b and 5c reviews that were left unfixed. Examine them once every phase is done. Those about `internal/web`, page forms, or dotted queries go when the pages and that format are deleted.

### From phase 5a (query documents)

- **Unchosen defaults in code:** `limit.rows_per_frame` and `limit.rows` default to 1 and 0, and coverage's `scenarios` and `order` default to `nominal` and `coverage`. None of them is on [QUERY_DOCUMENTS_DESIGN.md](QUERY_DOCUMENTS_DESIGN.md)'s list of fields that may be unset. Decide whether each becomes required, carried by the starting queries, or joins that list.
- **Coverage `bike_query`:** it takes its stem and spacers from `data/start_bike.toml`, because coverage varies neither.
- **Lost sag after a fork switch:** a sag for a fork the `/bike` query doesn't evaluate stays in the URL but has no form input. The next submit drops it, so switching back to that fork fails with "sag required". A hidden input for each unevaluated sag would keep it.
- **Browser validation:** `/bike` inputs keep `min`/`max` and the form has no `novalidate`. A typed out-of-range value that survives a switch may then block every submit in a browser until it is fixed. goquery tests can't observe this, so it is unconfirmed.
- **Unknown section errors:** `limit.rows=5` on `/bike` reports only `limit: unknown key`, without the full key or its raw text.
- **Blank file strings:** a query file with `order = ""` or `scenarios = ""` fails to resolve, while the dotted `order=` reads as unset. An empty `fork = []` or `[settings.sag_pct]` decodes as nil, not an empty value.
- **Round-trip coverage:** bike's pinned queries round-trip only struct → dotted → struct, not through a TOML file. The frame-decision queries built from computed floats (`stockPostSaddleBackBRP`, `frameSizeCoverage`, `fenrirRear.place`) are in no round-trip list. Probes showed all of them hold.
- **Hand-written paths in `internal/web`:** about 35 dotted path literals and the `settings.sag_pct.` prefix repeat field paths that `internal/query` holds as unexported constants. Exporting them would make a renamed field fail to compile.
- **`BikeSettings`:** it repeats `GripOval` and `SagPct` instead of embedding the shared `Settings` section.
- **Float formatting:** `query.FormatFloat` duplicates the zero handling in `internal/document`'s scalar formatter.
- **Prose duplicates:** README states the per-fork sag values that `data/start_compare.toml` holds. `docs/FRAME_DECISION.md` cites stale `filter.fork` values such as `sid_d1_110_sag15`.
- **`make deadcode`:** it fails both with and without `-test`, as it did before phase 5a. The `querytest` helpers are non-test code, so the pass without `-test` lists them. Both passes also list `web.isFiniteFloat` and several `survey` helpers.

### From phase 6a's design review

- **Warnings that flag a row without removing it:** the pages warn about thin rail or insertion room, and no query clause marks a row and keeps it. `bike-ha00je64d1` decides where the thresholds live.
- **The seatpost has two roles:** a filter condition on `compare` and a fixed `build.seatpost` on `coverage`. Reconcile them if `bike-zogcagzoh0` gives one scenario file to both.

### From phase 6a slice 1 (the comparison's order)

Both are small wording fixes found while adding the `order` key, and can land whenever Matt agrees.

- **HandGrip tooltip:** the diagram's tooltip prints the grip miss ratio as `R = 0.01` (`gripTooltip` in `internal/diagram`), the obscure name that `grip_miss_ratio` replaced. Proposed: "miss ratio 0.01".
- **`limit` help:** `bikegeo compare --help` says "RowsPerFrame defaults to 1 and Rows to 0", which are Go names. It should use the query's `rows_per_frame` and `rows`.

### From phase 6a slice 2 (deleting bike's list)

- **`ResolvedBike.Completed`:** it looks like a leftover of the deleted pages. Its comment says a form shows its values as placeholders, and outside the resolver only a test reads it. Slice 7 rewrites the defaults it records, so it could go then or sooner.
- **Coverage's placeholder cockpit:** the stem and spacers in `bike_query` are the starting bike query's. Only a code comment and the design say so, because `bikegeo coverage --help` doesn't describe output fields.

### From phase 5 (fit targets)

- **Unnamed pitch error in `compare` and `coverage` (low):** a saddle-top pitch parallel to a frame's seat axis returns the typed `InputSaddleRailPitch` error with no field path. `/bike` names `settings.saddle_top_pitch_deg`. Which frames reject a pitch depends on each seat angle, so it is unsettled whether these commands should name that path or report the frame.
- **Repeated cockpit fields (nit):** stems, spacer step and handlebar repeat in `compare.Request`, `compare.CockpitSetup` and `fit.FrontOptions`. Embedding `FrontOptions` would remove the copies.
- **Two angle conventions:** `compare` reports coverage angle deltas counter-clockwise and `internal/query` negates them into chart convention, while `assembly`'s rear fit already reports its miss in chart convention. Settle it with the miss signs in `bike-45ia340hxu`.

### From phase 5b (rejection tests)

- **`runCompare` exit code (low, confirmed, older than 5b):** no test covers `runCompare` turning a `query.SelectCompareSetups` error into exit 2. It matters only if that function can reject user input.
- **When a rejection happens (low):** `bikeErrors` and `bikeRejections` in `internal/query` overlap and could merge. Merging would lose `bikeErrors`'s check that a rejection happens while resolving rather than while evaluating, and it is not settled whether that timing is a contract.
- **Q# test name (nit, older than 5b):** `TestCompareErrorPagesAndRecoveryQ76` in `internal/web` cites a Q#, which AGENTS.md bans.

### From phase 5c (test queries as structs)

- **Dropped sags (low):** the same helper drops a sag the test set for a fork the query doesn't evaluate. No current test hits this.
- **Shared sag map (low):** `query.StartCompare` and `query.StartCoverage` return a shared, cached sag map. The `querytest` helpers clone it before editing, but other callers might not.
- **`withStart` merge (low):** `withStart` in `internal/web` merges the starting compare query into queries built from structs, which could hide a setting a test leaves out.
- **Remaining dotted strings (plausible):** `TestGripOvalSettingCarriesThrough` (`internal/web/grip_oval_test.go`) and `TestBikeForkSelectLabelsDynamicA2cAndRigid` still build their queries from strings.
- **Unasserted field (older than 5c):** `TestBikeWorkbenchRejectsInvalidQuery` doesn't assert which field it rejects.
- **Nits:**
  - `mustBikeLink` adds the starting sags to the link it resolves.
  - `idmatchTargets` is a one-line wrapper.
  - `overlayValues` is duplicated between `cmd/bikegeo` and `internal/query`.
  - The round-trip tests in `internal/query/start_test.go` could merge.
