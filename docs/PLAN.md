# v2 Workbench, Scenario, CLI, and HTMX Plan

This plan defines the post-charter interactive workbench, scenario solver, and CLI architecture for `v2/` (superseding [V2_CHARTER.md](V2_CHARTER.md) section 7 and the earlier multi-kind JSON Schema and dotted-path query AST design). It incorporates the scope reductions and typed-constraint model from [PLAN_PIVOT.md](PLAN_PIVOT.md) and addresses the evaluation criteria in [PLAN_RUBRIC.md](PLAN_RUBRIC.md).

## 1. Premises and Strategic Cuts

- **In-process Rust over cross-language wire protocols:** Both the interactive web workbench and the CLI live in the `v2/` Rust workspace and call the engine directly in memory. There is no external JSON query protocol, no wire-only `schema` crate, no `schemars` post-processing, and no lockstep `schema_version` migration machinery.
- **Undo and remove the `marimo` notebook layer:** Maintaining a reactive Python `marimo` frontend forced an IPC boundary that duplicated domain math, filtering, and tie-breaking across Rust and Python. Interactive visual exploration moves entirely to a localhost `axum` + `maud` + HTMX workbench rendering deterministic `<svg>` diagrams in-process, and the `marimo` notebook, launcher targets, ignore rules, and ad-hoc notebook CLI endpoints are removed (while preserving core multi-bike overlay scenes and generic setback seatpost catalog items). Ad-hoc Python, Polars, or DuckDB analysis loads the CLI's JSON reports directly; Python in this repository stays strictly for standalone external verification oracles in `v2/tools/`.
- **Freeze `v1` Go as the reference oracle:** Active feature and catalog work lives in `v2/`. The `v1` Go implementation at the repository root stays frozen as a read-only reference oracle and `cmd/geosolve` workshop metrology tool.
- **Local filesystem TOML storage + URL-encoded live state:** Catalog items, source records, workshop surveys, and named scenario presets live on disk as strict TOML files under `v2/data/`. In the web workbench, the entire active scenario and view state live in flat `GET` URL query parameters so browser tabs hold independent what-ifs, `Back`/`Forward` gives free undo, and exploratory tweaks never silently overwrite `.toml` files on disk.
- **Keyed closed Rust enums over dynamic filter ASTs:** Candidate slot filters, numeric `[min, max]` bounds, sort criteria, and grouping policies are maps and values over closed Rust `enum`s checked exhaustively by `rustc`—mapping 1-to-1 onto both keyed TOML tables and flat URL query keys, with no untyped dotted field paths, no runtime JSON Schema walker, and no `serde_json::Value` predicate interpreter.
- **Simplicity over flashy client UX:** The web UI follows the repo-wide HTMX Discipline in [AGENTS.md](../AGENTS.md)—a `GET`-only read-only server initially, one coarse `#workbench` swap target, zero in-memory server session state, and zero custom application JavaScript—trading stateful client widgets (such as JS wheel-zoom canvases or hover-brushing scripts) for reliability and a ten-year maintenance half-life.
- **JSON and SVG are the CLI's only outputs:** a JSON report is the one machine-readable form, for agents and notebooks alike, and the web UI is the one human-readable form. No Markdown digest, CSV, or JSONL: each would be another renderer to keep in step, Markdown summaries would put ranking judgment in a formatter, and CSV would need a flattening contract for status-tagged rows. Agents write their own plain-English summaries from the JSON.
- **Side view only, catalog parts only:** Every calculation and diagram is two-dimensional in the bicycle's plane of symmetry, and every part in a build or result row is a catalog item (real product or generated generic stand-in).

---

## 2. Workspace Topology

No crate in `v2/crates/` carries a `bikegeo-` prefix:

- **`kinematics` (`v2/crates/kinematics`):** Untouched. Domain-agnostic 2D planar units, geometry, rigid-body links, active and passive joints, tree forward kinematics (`place`), and URDF export for external robotics verification.
- **`bike` (`v2/crates/bike`, renamed from `bikegeo-core`; not `core`, which collides with Rust's built-in crate):** Layer 1 parametric part specs, `features()`, and `sketch()`, plus Layer 2 bicycle mating and compatibility rules, two-wheel ground leveling, tree-based inverse-kinematics `fit()`, exact 2D `reach` (`BrpParallelogram`, `CockpitReach`), and generic 2D `Scene` and XY `Plot` primitives. Zero file I/O, zero provenance, and zero rider preferences.
- **`svg` (`v2/crates/svg`, renamed from `bikegeo-svg`):** Deterministic `Scene` and `Plot` to SVG string renderer with box layout, collision-free label placement, and golden snapshot tests.
- **`workbench` (`v2/crates/workbench`, replacing `bikegeo-data` and `analysis`):** Strict TOML loading with out-of-band provenance, `Catalog` (with expanded stem families), survey reconciliation, `Scenario` (with lossless TOML and flat URL query encoding), `SavedScenario` presets, and concrete workshop `Build` types, closed-enum constraint filtering and total deterministic ordering, `ScenarioReport`, Layer-3 neighborhood coverage, single-scenario `Scene` diagrams and 1:1 region crops, and Scenario TOML snippet formatting.
- **`app` (`v2/crates/app`, `[[bin]] name = "bikegeo"`, replacing `bikegeo-cli`):** Thin `enum Command` CLI (`serve`, `solve`, `check`) and stateless `axum` + `maud` + HTMX routes. Enforces standard Rust and Clippy lints while relaxing library-grade `missing_docs` / `missing_errors_doc` boilerplate on internal route handlers and `maud` markup functions.
- **Dependency graph:** `kinematics` ← `bike`; `bike` ← `svg`; `bike` + `svg` ← `workbench`; `workbench` ← `app`. Once `app` adds `tokio` and `axum`, scope `Makefile`'s `wasm32-unknown-unknown` Clippy target to `-p kinematics -p bike -p svg` (or drop it, since browser WASM is an explicit non-goal).

---

## 3. Layer 1 and Layer 2 Cleanups in `bike`

These domain cleanups fix modeling leaks between catalog data, Layer 2 kinematics, and Layer 3 preferences while keeping `bike` small and preference-free:

- **Physical, unloaded `ForkSpec`:** Remove `SagPct` from `ForkSpec` and rename `rake` to `offset`. A physical fork's catalog spec holds unloaded `axle_to_crown_mm`, `offset_mm`, `steerer`, and optional suspension `travel_mm`. Fork sag is a scenario setting applied when constructing `BikeLoad`, so two physical RockShox SID forks are two catalog items rather than three sag-baked records.
- **Required seatpost insertion limits:** Remove `FRAME_INSERTION_CUSHION` (20 mm) and implicit zero minimum fallbacks from `bike`. `FrameSpec` requires both `min_post_insertion_mm` and `max_post_insertion_mm`; unpublished limits are recorded explicitly as `assumed` values in `frames.toml` so they surface in `assumed_inputs`.
- **Positive-forward rail offset:** Slide saddle rail offset along `+X` in `bike` so zero is centered on the rail markings and positive moves the saddle forward everywhere, without sign flips in loaders or readouts.
- **Structured joint incompatibility errors:** Replace `BikeError::IncompatibleHeadset(String)` with typed mismatch data naming the joint (`LowerCupInBore` or `SteererInLowerCup`), the host standard, the inserted standard, and the standards the host accepts, so `workbench` reports deduplicated incompatibilities directly without string parsing.
- **Move `grip_oval` out of Layer 2 (`fit` and `reach`):**
  - `fit()` classifies rear reachability only (`Reachable`, `RearLimit` with `angle_miss_deg`, or `BrpHeightOutOfRange` with `miss_mm`) and returns every stem and spacer setup with its exact `grip_miss_mm` (`{x_mm, y_mm}`, placed grip minus target grip). `HandsOutOfRange` and `FitGoals.grip_oval` leave `bike`.
  - `CockpitReach` reports grip positions across all spacer steps without cutting steps outside an oval.
  - `grip_oval` moves to `workbench` as an optional `ScenarioSettings` value that computes `grip_oval_r` on each solved setup for Layer-3 filtering and ordering. The `v1` oracle pass counts (`651` and `0`) are verified through this `workbench` filter.
- **Part helpers and multi-bike comparison scenes:**
  - Keep derived physical queries (`FrameSpec::effective_top_tube`, `SeatpostSpec::dynamic_setback`) on part specs rather than recomputing them in callers.
  - Provide a generic `neutral_configuration` walking any tree's active joints (safe for eccentric bottom brackets).
  - Refine multi-bike comparison `Scene` construction (`compare_bikes_view`) with explicit alignment anchors (`BottomBracketSpindle`, `BrpTarget`, `GroundRearAxle`), type-safe load-state separation (`Dynamic` with optional fit targets and reach envelopes vs. `Static` workshop view), and 1:1 region crops (`FullBike`, `SaddleEnvelope`, `CockpitEnvelope`) via `WorldBounds`.

---

## 4. Filesystem Storage Model (`v2/data/`)

All persisted data lives in human-readable, diff-friendly TOML decoded with `#[serde(deny_unknown_fields)]`:

- **Provenance (`Sourced<T>`):** Retain `bikegeo-data`'s inline TOML provenance representation. Every catalog item and survey session names a default `source` ID from `sources.toml`. Individual scalar leaves stay bare values unless overriding citation (`{ value = ..., source = "..." }` or `sources = [...]`, optional `note`) or flagging an assumption (`{ value = ..., assumed = true, note = "..." }`). Cited-without-source and assumed-with-source are rejected at load time, missing source citations fail closed, and any fact that matters to a reader lives in a `note` field rather than a `#` comment.
- **Catalog and survey files (`v2/data/`):**
  - **`sources.toml`:** Source citations (`id`, `title`, optional `url` or archived path, `note`).
  - **`frames.toml`:** Frame models (`id`, `maker` tagged as `product` with `brand`/`model`/`year` or `generic`, `lower_bore`, `source`, required `chart_basis` `{ fork_axle_to_crown_mm, fork_offset_mm, lower_headset_stack_mm }`, optional `note`, and `[[frames.sizes]]` holding `label`, `chart` with reach-or-ETT and length-or-C2C variants, and required `min_post_insertion_mm` / `max_post_insertion_mm`). Flip-chip positions stay separate frame entries (`otso-fenrir-stainless-rear`) until a second adjustable frame justifies modeling chip axes.
  - **`forks.toml`:** Physical forks (`id`, `maker`, `source`, unloaded `axle_to_crown_mm`, `offset_mm`, `steerer`, optional `travel_mm` for suspension forks, optional `note`).
  - **`seatposts.toml`:** Seatposts (`id`, `maker`, `source`, `total_length_mm`, `min_insertion_mm`, `max_insertion_mm`, unloaded `setback_mm`, `rail_clamp_length_mm`, optional fixed-step `suspension` `{ cradle_displacement_along_shaft_mm, cradle_displacement_rearward_mm }`, and `note` carrying facts like Redshift's 100 mm shim limit and the 20% sag measurement basis).
  - **`components.toml` (replaces `cockpit.toml` and retires `[defaults]`):**
    - `[[saddles]]`: the eight `SaddleMeasurements` fields.
    - `[[stems]]` and `[[stem_families]]`: discrete stems (`length_mm`, signed `angle_deg` where positive rises, `clamp_height_mm`) plus families (such as `stem-market`) that expand at catalog load into concrete `Stem` items with deterministic derived IDs (`stem-market/90x-6`, `stem-market/90x+6`). Every generated stem exists as a first-class item in the loaded `Catalog`, so stem flips need no separate joint boolean and every emitted ID round-trips uniformly.
    - `[[handlebars]]`: `clamp_to_grip_mm` (`{ x_mm, y_mm }` in bar-local coordinates), including the Persuader citing the survey session.
    - `[[lower_headset_cups]]`: `standard` (`ec34`, `ec44`, `zs44`, `zs56`, `is42`, `is52`) and `stack_mm` (explicit generic 12 mm EC44 and Wolf Tooth 12.25 mm items, replacing hidden per-frame default cups).
    - `[[upper_headsets]]`: `stack_mm` (generic 6 mm item).
    - `[[wheels]]`: loaded outside `radius_mm` (generic 29 in item at assumed 372 mm).
    - `[[bottom_brackets]]`: concentric or eccentric (`spindle_offset_mm`, `min_rotation_deg`, `max_rotation_deg`).
  - **`surveys.toml` (replaces `rider_fit.toml`):** Workshop survey sessions (`id`, `date`, `source`, `parts` referencing catalog IDs for `frame_id`, `size`, `fork_id`, `lower_headset_cup_id`, `wheel_id`, `seatpost_id`, and `handlebar_id` rather than copying part numbers, raw Cartesian `measurements` `{ static_brp_mm, static_grip_mm, static_clamp_to_grip_mm, fork_seated_sag_mm, sigma_mm }`, and ridden `[[surveys.trials]]` `{ label, brp_angle_delta_deg, verdict = "balanced" | "tested", note }`).
- **Scenario presets (`v2/data/scenarios/<id>.toml`):** Self-contained named presets wrapping a `Scenario` with `{ id, name, notes }` (`<id>` must match the file stem). There is no multi-kind `ref`/`inline` registry graph. Initially, `scenarios/*.toml` files are authored in an editor or by agents (or pasted from the UI's generated TOML block) and treated as read-only presets by the web UI; in-app persistence is deferred until the read-only workbench is settled.

---

## 5. Scenarios, Keyed Bounds, Builds, and Reports (`workbench`)

### `Scenario` and `SavedScenario`

To keep boundary types minimal and Layer 3 free of hardcoded preferences, `Scenario` holds pure query/evaluation parameters (convertible losslessly to and from both TOML and flat URL query parameters) with **zero physical or preference defaults in Rust code**. Standard starting values (`spacer_step_mm = 1.0`, `max_spacers_mm = 30.0`, `fork_sag_pct = 15.0`, `saddle_rail_pitch_deg = 5.0`, `grip_oval` `10 × 20 mm @ 60°`, `status = ["reached", "rear_limit"]`, explicit `order_by`, and `distinct_by`) live as plain data in `v2/data/scenarios/*.toml` presets, while `SavedScenario` wraps `Scenario` with preset metadata (`id`, `name`, optional `notes`):

- **`fit` (`FitSpec`, always dynamic from the BB spindle):**
  - **Target source:** either survey-anchored (`{ survey, trial, optional brp_angle_delta_deg, optional brp_height_delta_mm, hands }`, where omitted `*_delta_*` means zero shift from the referenced trial) so "460 mm trial + 0.5° steeper" is expressed directly without a separate `resolve-fit` round-trip, or explicit (`{ brp_height_mm, brp_angle_deg, hands }`). `hands` is either `coupled_to_brp` (with optional `grip_delta_mm` relative to the survey trial's coupled offset, or explicit `grip_offset_mm`) or `fixed_hands` (explicit `grip_mm` or survey trial's fixed world grip).
  - **Orientation goals:** required `saddle_rail_pitch_deg` and `bar_heading_deg`.
- **`settings` (`ScenarioSettings`, no numeric defaults in code):**
  - Required `spacer_step_mm` (validated `>= 1.0` to bound search fan-out) and `max_spacers_mm` (validated `>= 0.0` and `<= 100.0`).
  - `fork_sag_pct` (`Option<f64>`): required whenever the filtered candidate pool contains any suspension fork, and harmlessly unused (never an error) when only rigid forks match.
  - `eccentric_bb_step_deg` (`Option<f64>`, validated `>= 0.5`): required whenever the filtered candidate pool contains any eccentric bottom bracket, and harmlessly unused when only concentric bottom brackets match.
  - `grip_oval` (`Option<GripOval>`): omitted means `None` (no `grip_oval_r` computed on rows); when present, all three dimensions (`semi_minor_mm`, `semi_major_mm`, `major_axis_heading_deg`) are required.
- **Keyed filters and numeric bounds (combined with AND; omitting any filter removes nothing):**
  - **`slot_filters` (`BTreeMap<PartSlot, SlotFilter>`):** each constrained `PartSlot` holds either `IncludeOnly(BTreeSet<String>)` or `Exclude(BTreeSet<String>)` (a slot cannot hold both simultaneously). Encoded in TOML under `[include]` and `[exclude]` tables, and in URLs as repeated `include_<slot>=<id>` or `exclude_<slot>=<id>` parameters. Unknown catalog IDs fail validation naming valid IDs for that slot.
  - **`frame_sizes` (`Option<SlotFilter>`):** `include_size=<label>` or `exclude_size=<label>`.
  - **`fork_kind` (`Option<ForkKind>`):** `rigid` or `suspension` (`fork_kind=rigid|suspension`).
  - **`maker_kinds` (`BTreeMap<PartSlot, MakerKind>`):** `product` or `generic` per slot (`maker_<slot>=product|generic`, for example excluding generic stand-ins).
  - **`statuses` (`Option<BTreeSet<RowStatus>>`):** ordinary multi-value filter over `reached`, `rear_limit`, and `height_out_of_range` (TOML: `status = [...]`, URL: repeated `status=...`). Omitting `status` keeps all three outcomes; presets that hide height misses specify `status = ["reached", "rear_limit"]` explicitly.
  - **`bounds` (`BTreeMap<MetricAxis, NumericBounds>`):** `{ min: Option<f64>, max: Option<f64> }` (validated `min <= max` with at least one bound present), keyed by a focused closed `MetricAxis` enum of core decision quantities (each carrying its unitless quantity slug for URL keys and its unit suffix for TOML/JSON fields, per [AGENTS.md](../AGENTS.md)):
    - **Part and cockpit setup:** `StemLength` (`mm`), `StemAngle` (`deg`), `Spacers` (`mm`).
    - **Fit and mechanical room:** `SeatInsertionMargin` (`mm`), `RailMargin` (`mm`), `GripOvalR` (ratio), `GripMissDistance` (`mm`), `BrpForwardRoom` (`deg`).
    - **Dynamic handling:** `DynamicTrail` (`mm`), `DynamicBbHeight` (`mm`), `DynamicHeadTubeAngle` (`deg`), `DynamicEffectiveTopTube` (`mm`).
    Encoded in TOML with unit suffixes (`[bounds.stem_length_mm]`, `[bounds.rail_margin_mm]`) and in flat URLs as unitless `<role>_<quantity>` parameters (`max_stem_length=100`, `min_rail_margin=5`, with empty HTML form inputs treated as omitted/unconstrained so URLs stay compact). Setup-only axes evaluate to non-matching on `HeightOutOfRange` rows that have no setup; `GripOvalR` requires `settings.grip_oval` to be present.
- **`order_by` (`Vec<OrderKey>`):** List of `{ axis: MetricAxis, direction: Asc | Desc }` (URL: repeated unitless `order=<quantity>:asc|desc`). When omitted (`[]`), no preference ranking is applied in code—rows sort strictly by the complete deterministic identity key across all 11 part slot IDs, frame size, and active joint values (rounded to `1e-6` before comparison so solver floating-point noise never scrambles near-ties).
- **`distinct_by` (`DistinctPolicy`) and `limit`:** `AllSetups` (when omitted), `PerFrameSize`, `PerFrameSizeAndFork`, or `PerFrameSizeAndSeatpost`, plus optional `limit: Option<usize>`. Partitioned `PerFrameSize*` policies require a non-empty `order_by` (failing validation if `order_by` is empty, so picking one representative per partition never falls back to arbitrary alphabetical IDs). Grouping applies *after* all filters, bounds, and sorting, and every returned row records `matching_setup_count: usize` so passing-setup breadth per frame is preserved.
- **Execution factoring:** Evaluate rear frameset assembly and rear BRP fit (`frame × size × bb × fork × cup × wheels × post × saddle`) *before* expanding front cockpit permutations (`upper_headset × stem × handlebar × spacer_steps`), so `HeightOutOfRange` framesets emit one miss row without wastefully multiplying across hundreds of stem and spacer combinations. Enforce a hard candidate safety cap so pathological scenarios fail cleanly instead of exhausting memory.

### Concrete Workshop `Build`

Every `Reached` and `RearLimit` row embeds a self-contained `Build` struct holding all 11 catalog item IDs, frame `size`, static workshop settings (`seatpost_insertion_mm`, `saddle_rail_offset_mm`, `saddle_rail_pitch_deg` static on level ground, `stem_spacers_mm`, `handlebar_heading_deg` static on level ground, optional `fork_sag_pct`, optional `bb_rotation_deg`), and a stable deterministic `build_key` slug for URL `?selected=<build_key>` selection. Passing any row's `Build` to `evaluate_build(&catalog, &build)` reproduces its static and dynamic handling and contact coordinates to `< 1e-9 mm`.

### `ScenarioReport` and Scenario TOML Output

- **`ScenarioReport`:**
  - Echoed `Scenario`, resolved `FitTarget`, and active `ScenarioSettings`.
  - **`FunnelCounts`:** `candidate_framesets`, `compatible_assemblies`, `reached_setups`, `rear_limit_setups`, `height_out_of_range_framesets`, `after_constraints`, and `returned_rows`—making zero-row outcomes immediately self-explanatory.
  - **`rows`:** Tagged by `status` (`Reached`, `RearLimit`, `HeightOutOfRange`) with static and dynamic `HandlingMetrics`, `BrpReach` (`min_angle_deg`, `max_angle_deg`, `forward_room_deg`, `rearward_room_deg`), `matching_setup_count`, and (when present) `Build` and `SetupReadout` (`dynamic_brp`, `dynamic_bb_height_mm`, `grip_miss_mm`, optional `grip_oval_r`, and `to_min_mm` / `to_max_mm` / `min_mm` joint margins)—carrying everything needed by both the summary table and the read-only Selected Build detail panel.
  - **`incompatible`:** Deduplicated joint mismatches across candidate parts (`joint`, `host_slot`, `host_item`, `accepts`, `inserted_slot`, `inserted_item`, `inserted_standard`).
  - **`assumed_inputs`:** Deduplicated `assumed` provenance facts behind the active survey and returned rows.
- **`format_scenario_toml`:** Renders the current URL's `Scenario` as clean TOML ready to copy into `v2/data/scenarios/`.

---

## 6. CLI and Localhost HTMX Workbench (`app`)

### CLI Commands (`bikegeo`)

One global flag, `--data <dir>`, defaults to the repository's `v2/data/` directory:

- **`bikegeo serve [--port 3000] [--open]`:** Starts the localhost `axum` + `maud` + HTMX workbench.
- **`bikegeo solve (<scenario.toml> | --query <url_query>) [--svg <out.svg>]`:** Solves a saved `.toml` scenario preset or a browser URL query string, prints the JSON `ScenarioReport` to stdout, and optionally writes the 1:1 SVG diagram. A scenario with `distinct_by = AllSetups` returns every ungrouped setup, which is what ad-hoc notebook analysis loads.
- **`bikegeo check`:** Loads and validates `sources.toml`, all catalog files, `surveys.toml`, and every `scenarios/*.toml` file (including TOML-to-URL query round-trip parity), failing closed on unknown fields, broken ID references, invalid provenance, or out-of-domain bounds. Wired into `make v2-check`.

### HTMX Workbench Architecture (Read-Only `GET` First)

The web UI in `app` follows the HTMX Discipline rules in [AGENTS.md](../AGENTS.md) and starts as a strictly read-only (`GET`-only) server:

- **100% URL-encoded live state + read-only disk presets:**
  - `GET /` redirects (`303 See Other`) to `GET /workbench?<hydrated query of first saved preset>` (`bikegeo check` verifies at least one valid preset exists in `v2/data/scenarios/`).
  - `GET /workbench` decodes the entire active `Scenario` plus transient view parameters (`selected`, `anchor` = `bb` | `saddle` | `ground`, `load` = `dynamic` | `static`, `crop` = `full` | `saddle` | `cockpit`) directly from the flat URL query string, runs `workbench`, and always renders the complete HTML document (with no `HX-Request` branching—HTMX extracts and swaps `#workbench` client-side via `hx-select="#workbench" hx-target="#workbench" hx-swap="outerHTML"`, avoiding fragment-cache bugs on browser Back/reload).
  - Clicking a saved preset from `v2/data/scenarios/*.toml` navigates via `GET` to `/workbench?<that preset's canonical URL query>`. Comparing two distinct scenarios or selected builds visually uses separate browser tabs (`Cmd+1`/`Cmd+2`), per [DESIGN.md](DESIGN.md) section 1.
  - A collapsible `<details>` block renders the live URL's **Scenario TOML** so interesting discoveries can be copied to disk or handed to an agent.
- **Works without JavaScript (the no-JS test):**
  - Every action link (saved presets, row selection `?selected=<build_key>`, and `Anchor` / `Load` / `Region` toggles) is a standard `<a href="/workbench?...">` link.
  - All what-if and filter inputs sit inside a plain `<form method="GET" action="/workbench">` (target/settings/sort/group controls plus a collapsible `<details><summary>Filters</summary>` section holding slot selectors and min/max bound inputs where empty inputs mean unconstrained) with an explicit `<button type="submit">` and hidden `<input>` fields preserving orthogonal view state. HTMX (`hx-boost="true"` and form-level `hx-get` + `hx-trigger="change"`) only upgrades native full-page navigations into smooth `#workbench` swaps—deleting `htmx.min.js` leaves every workflow 100% functional.
  - When `POST` persistence routes are added later, they must respond with `303 See Other` redirects to `GET /workbench?...` (Post/Redirect/Get), never `200` HTML responses relying on `HX-Push-Url`.
- **Zero custom JavaScript:** Vendor `htmx.min.js` alone as a static embedded asset in `app` and write zero custom `.js` files.
- **Left query rail + main canvas layout:** A persistent `19rem` sticky left rail holds saved presets, the live `<form method="GET">` scenario and collapsible `<details>` filters, incompatibility/assumption disclosures, and copyable Scenario TOML. The right main canvas pairs the 1:1 `<svg>` stage (pinned at a constant vertical offset beneath a single-line `Anchor` / `Load` / `Region` control bar so `Cmd+1`/`Cmd+2` tab blinking never shifts vertically) beside the read-only Selected Build detail panel (`?selected=<build_key>`), with the `FunnelCounts` strip (and active filter chips) and a full-width click-to-select results table below; narrow viewports (`<= 60em`) stack to a single column. Static HTML/CSS reference mockups for these states live in [v2/mockups/index.html](../v2/mockups/index.html) and [v2/mockups/workbench.css](../v2/mockups/workbench.css).
- **Status-tagged detail and empty states (no nulls):** The Selected Build detail panel renders only the fields belonging to the selected row's status—`Reached` (static workshop setup, dynamic margins, static vs. dynamic handling with the active load column highlighted, and all 11 catalog part IDs), `RearLimit` (rail-stop callout with `angle_miss_deg` alongside the clamped setup and 11 parts), `HeightOutOfRange` (height-miss callout, frameset handling, and the 8 frameset parts with no fabricated cockpit), and an explicit zero-row empty state pointing to the constraint drop in `FunnelCounts`.
- **Respect browser default font size:** Never set `font-size` on `html`/`:root` or shrink body, table, form, or inspector values below `1rem`; express all typography, spacing, layout tracks, and responsive breakpoints in `rem`/`em` rather than `px`.
- **Browserless no-JS tests:** Test routes in `cargo test` by calling `tower::ServiceExt::oneshot` on the `axum::Router` (with no JavaScript runtime), asserting that every rendered `<a href>` and serialized `<form method="GET">` submission round-trips cleanly and renders expected HTML/SVG content as if `htmx.min.js` were absent.

---

## 7. Implementation Sequence

1. **Stage 1 — Undo `marimo` artifacts (isolated cleanup commit):**
   - Remove `v2/notebooks/` (`fit_lab.py`, `test_fit_lab.py`), `docs/blockers.md`, the `v2-lab` `marimo` target in `Makefile`, `__marimo__/` in `.gitignore`, and the ad-hoc notebook CLI orchestration (`lab.rs` and the `catalog`, `batch`, and `compare-svg` subcommands), while preserving `compare_bikes_view`, multi-bike SVG snapshot coverage, and the generic setback seatpost catalog items. Verify `make v2-check` passes with zero other changes.
2. **Stage 2 — Mechanical crate renames and consolidation (isolated no-behavior-change commits):**
   - Rename `bikegeo-core` → `bike`, `bikegeo-svg` → `svg`, and `bikegeo-cli` → `app` (`[[bin]] name = "bikegeo"`) in a dedicated pure-rename commit, then consolidate `bikegeo-data` and `analysis` into `workbench` in a separate mechanical move commit—with **zero** behavioral, domain, or test-expectation changes—so `git` history tracks renames cleanly and import churn never mixes with logic diffs.
3. **Stage 3 — `bike` Layer 1 and Layer 2 domain cleanups (small, focused commits):**
   - Apply the `bike` modeling cleanups in focused commits: unload `SagPct` from `ForkSpec` (`rake` → `offset`), require explicit seatpost insertion bounds on `FrameSpec`, orient rail offset positive-forward along `+X`, structure headset incompatibility errors, move `grip_oval` out of `fit.rs` / `reach.rs` into `workbench`, and refine `compare_bikes_view` (`Static` vs. `Dynamic` type split and 1:1 region-crop `Scene` helpers).
   - Keep physical-law proptests, brute-force reach sampler, Python URDF and sketch oracles, SVG snapshots, and `v1` oracle parity (`oracle.json`) passing at each commit.
4. **Stage 4 — Upgraded TOML data, `Scenario` TOML/URL codec, solver, and non-server CLI:**
   - Upgrade `v2/data/` to the clean TOML layout (`sources.toml`, multi-size `frames.toml` with `chart_basis` and explicit insertion bounds, unloaded `forks.toml`, `seatposts.toml`, `components.toml` with `stem-market` family, part-referencing `surveys.toml`, and starter `scenarios/*.toml` presets).
   - Implement `Scenario` and `SavedScenario`, keyed `SlotFilter` / `MetricAxis` / `NumericBounds` / `DistinctPolicy`, lossless TOML ↔ flat-URL-query encoding tests, rear-before-front factored `solve`, `evaluate_build` round-trip tests, and `format_scenario_toml`.
   - Ship `bikegeo check` and `solve` in `app`, and add `bikegeo check` to `make v2-check`.
5. **Stage 5 — Read-only HTMX Workbench and Selected Build Detail Panel (`bikegeo serve`, ~500–650 LOC):**
   - Embed `htmx.min.js` and promote the `rem`-based stylesheet from [v2/mockups/workbench.css](../v2/mockups/workbench.css) into `v2/crates/app`, wire `axum` + `maud` full-page `GET /workbench` (`hx-select="#workbench"`), and render the persistent left rail (presets, incompatibility/assumption disclosures, Scenario TOML) and right main canvas (pinned 1:1 `<svg>` stage with `Anchor` / `Load` / `Region` `<a href>` toggles, status-tagged Selected Build detail panel for `?selected=<build_key>`, `FunnelCounts` strip, full-width click-to-select results table, and zero-row diagnostic state) matching [v2/mockups/index.html](../v2/mockups/index.html), plus browserless no-JS tests.
   - Checkpoint laptop ergonomics and multi-tab visual blinking of distinct URL queries.
6. **Stage 6 — Plain `<form method="GET">` What-If and Filter Controls (~200–250 LOC):**
   - Add standard `<form method="GET" action="/workbench">` controls in the left query rail (with submit button passing the no-JS test, progressively enhanced via HTMX) for `FitSpec`, `ScenarioSettings`, `order_by` / `distinct_by`, and a collapsible `<details>` section of part-slot selectors, status checkboxes, and paired numeric min/max bound inputs (empty input = unconstrained) with active filter chips in the funnel strip, verified by browserless no-JS form-submission tests. Remove the temporary `v2/mockups/` reference files once Stages 5–6 replace them.

---

## 8. Explicitly Deferred

- **In-app scenario persistence (saving/editing `scenarios/*.toml` from the web UI):** Start with the `GET`-only URL-driven workbench and copyable Scenario TOML output; design explicit user-triggered Save / Save-As persistence later if needed (using `303 See Other` Post/Redirect/Get so it passes the no-JS test), without ever auto-writing disk files on exploratory tweaks.
- **Multi-scenario side-by-side or cross-scenario diff reports:** Compare distinct scenarios visually across separate browser tabs ([DESIGN.md](DESIGN.md) section 1) or by comparing two `bikegeo solve` JSON outputs.
- **Frame flip chips and fork travel spacers:** Keep distinct chip positions as separate frame entries (such as `otso-fenrir-stainless-rear`) until a second multi-chip frame enters the catalog.
- **Eccentric-BB chart normalization:** Defer EBB-quoted chart basis undoing until an eccentric-BB frame enters `frames.toml`.
- **49-scenario uncertainty coverage and statewise dominance:** Port `v1`'s uncertainty-box statewise dominance into `workbench` as an analysis mode after single-target scenario solving settles in the workbench.
- **Parametric frame optimization:** Looping Layer 3 over Layer 1 parameters (such as sweeping seat tube angle on a custom frame sketch) waits until `Scenario` comparison is in daily use.
- **Expanded mechanical standards:** Bottom-bracket shell standards, axle spacing, brake mounts, tire clearance, steerer cut limits, and seatpost shims remain out of scope until catalog breadth requires them.
