# `bikegeo` Architecture & Design Handoff

## 1. Purpose of This Document
This document was generated in a greenfield conversation without 
access to the current repository. It is an exploration of the
design space, and is intended as a source for inspiration and
ideas, not as a normative plan for the v2 effort.

This document captures the architectural exploration, foundational requirements, design rejections (vetoes), data/API design decisions, and remaining open UI trade-offs for the `bikegeo` scenario solver and visual comparator. Every structural conclusion is traced back to explicit functional goals and personal engineering constraints so future implementation decisions remain anchored to first principles rather than speculative platform building.

---

## 2. Foundational Functional Requirements

1. **Parts Catalog:** Store an immutable/reference catalog of bicycle components (frames, forks, stems, handlebars, seatposts, saddles, headsets, cranks, etc.) and their mechanical/geometric properties.
2. **Partial Multi-Axis Bike Specification ("Scenarios"):** Allow a user to partially constrain a bicycle across *any* axis—e.g., pinning or filtering frame characteristics, a specific seatpost, handlebar/stem traits, setup limits, or resulting geometry—leaving unconstrained axes open for the program to resolve.
3. **Fit-Driven Whole-Bike Assembly:** Accept the user's desired bike fit (target contact coordinates and tolerances) as an input, and solve across the catalog to present **wholly assembled bikes**: every discrete component chosen and every continuous user setting resolved (spacer stack height, stem flip/effective angle, seatpost extension and remaining insertion depth margin, saddle rail clamp offset, sag, etc.).
4. **First-Class Scenario Lifecycle:** Allow creating multiple scenarios, naming them, persisting them cleanly, comparing them side-by-side, and iteratively refining or narrowing them based on observed results (e.g., seeing a high-scoring build that the user would never run in real life and excluding or constraining against it).
5. **Automated Domain Facts & AI Handoff:**
   * Have the core program compute and surface relevant deterministic facts directly (e.g., *"Scenario A produces a more aggressive posture"*, mechanical margin warnings, handling deltas).
   * Produce clean, self-contained artifacts that can be handed to an AI for deeper qualitative analysis without forcing the AI to perform raw trigonometry.
6. **Zero Domain Logic Duplication in UI Layers:** The core API must be simple and complete enough that no user interface layer has to re-implement mechanical compatibility rules, kinematic transforms, fit-residual calculations, or geometric interpretation.

---

## 3. Personal Constraints, Motivations & Explicit Vetoes

These constraints dramatically reshape the architecture away from an "enterprise multi-tenant platform" toward a high-leverage personal tool:

* **Audience of One & Hobby Time Budget:** This is a solo hobby project with limited time. Over-engineering an elaborate generic platform risks failing to finish or utilize the system.
* **Core Language:** The core domain engine is implemented in **Rust**.
* **Visual Motivation:** Primary motivation comes from seeing accurate graphical manifestations on screen (1:1 ghosted bike geometry overlays, reachable grip-envelope clouds, margin gauges) and observing the visual effects of changing criteria.
* **Longevity Over Hype:** Strong preference for durable, long-lived designs with a long maintenance half-life; reluctance to be an early adopter hurt by framework churn when returning to the repo after months away.
* **Wire-Format Fatigue:** Strong desire to avoid unnecessary client–server serialization protocols, duplicated frontend/backend type definitions, and multi-target IPC plumbing where in-process data access suffices.
* **Notebook Escape Hatch (Nice-to-Have, Not Primary):** Being able to pull solved assemblies into a Python notebook (e.g., `marimo`, Polars/Pandas, Altair) for ad-hoc statistical or scatter plotting is a nice-to-have secondary capability, not the primary interactive workbench.
* **Realistic UI Effort Accounting:** A real interactive workbench UI is not a 600-line toy; once layouts, interactive SVGs, state, tables, and editors are accounted for, the UI layer is realistically a **2,700–4,500 LOC** sub-project. The architecture must support incremental vertical staging so visual payoff happens early.

### Explicit Vetoes & Hard Guardrails
1. **VETO — Fighting Canvas / Custom Text Layout:** Immediate-mode and GPU-canvas native GUIs (`egui`, `iced`) are **eliminated**. Dense comparison tables, crisp typography, selectable/copyable text, scroll containers, and layout ergonomics must be handled by a real HTML/CSS + inline `<svg>` layout engine.
2. **VETO — Browser-Sandboxed Localhost WASM:** Running the primary app as `wasm32-unknown-unknown` in a browser loses direct `std::fs` access to local catalog and scenario files, reintroduces a localhost file-server boundary, and runs counter to local desktop ergonomics. Direct native filesystem access (`std::fs`) is required.
3. **VETO — Inline Action-Button Clutter in Data Tables:** Scattering mutation buttons (`[Pin]`, `[Exclude]`, `[<=25mm]`) inside tabular result cells is **rejected**. It scales poorly as axes grow and corrupts the primary purpose of a table: unobstructed, high-density data reading.
4. **VETO — Bespoke Text Query DSL:** Replacing structured UI filters with a custom text query syntax (e.g., `backsweep:16..22 spacers:<=25 -stem:thomson`) is **rejected**. Memorizing field names and syntax destroys discoverability when returning to the tool later.
5. **Laptop Screen Ergonomics:** Rigid three-column side-by-side layouts get too crowded on laptop displays; the UI must support modern space-saving patterns such as collapsible side panels, drawers, or slide-over inspectors.

---

## 4. How Data Shapes & API Boundaries Influence the Design

### 4.1 Splitting Intent (`Scenario`) From Materialized Output (`ScenarioReport`)
Early multi-target API friction comes from treating a `Scenario` as a mutable stateful object graph containing both user constraints and solved bikes. Splitting intent from derived output eliminates stale state and simplifies persistence:

* **`Catalog` (Immutable Input):** Plain data loaded from disk (`JSON`/`YAML`).
* **`Scenario` (Persisted Intent):** The *only* user-authored state saved to disk (`scenarios/*.yaml`). Contains metadata (`id`, `name`, `notes`), `FitTarget`, active `Vec<Constraint>`, and result diversity/ranking rules (`DistinctPolicy`).
* **`ScenarioReport` / `ComparisonReport` (Ephemeral Derived Output):** Pure deterministic functions of `(Catalog, &[Scenario])`. Every returned `AssembledBike` is 100% resolved—all discrete parts chosen, all continuous installation settings solved, 2D coordinates computed, mechanical margins quantified, and domain `Fact` items attached.

Becausepersonal-scale catalogs contain dozens (not millions) of parts per slot, compatible combinations typically number in the low tens of thousands. In compiled Rust, brute-force compatibility pruning plus continuous per-build fit solving completes in **~2–15 ms**, removing any need for complex query planners or caching databases.

### 4.2 Closed-Enum Constraints Instead of an AST or 40-Field Option Struct
To preserve **discoverability** (no query syntax to memorize) without creating a **wall of 35 empty form controls** or a **complex expression AST**, scenarios represent partial specifications as an ordered list of typed `Constraint` items paired with a static axis metadata registry:

```rust
pub struct Scenario {
    pub id: String,
    pub name: String,
    pub notes: Option<String>,
    pub fit: FitTarget,
    pub constraints: Vec<Constraint>,
    pub distinct_by: DistinctPolicy, // e.g., BestPerFrame, BestPerFrameAndBar, All
}

pub enum Constraint {
    /// Discrete catalog inclusion or exclusion per component slot
    PartFilter {
        slot: PartSlot,              // Frame, Fork, Stem, Handlebar, Seatpost, Saddle...
        mode: FilterMode,            // IncludeOnly | Exclude
        part_ids: BTreeSet<String>,
    },
    /// Continuous bounds across part specs, installation settings, or solved bike geometry
    NumericRange {
        axis: NumericAxis,           // BacksweepDeg, StemLengthMm, SpacersMm, PostMarginMm, DynamicTrailMm...
        min: Option<f64>,
        max: Option<f64>,
    },
    /// Boolean assembly rules
    Flag {
        axis: BoolAxis,              // AllowPositiveStemFlip, ...
        value: bool,
    },
}
```

**How this data model drives API & UI simplicity:**
* **Persistence:** Serializes directly via `serde` to clean, diffable YAML files with zero custom parser code.
* **Extensibility:** Adding a 40th geometric metric later requires adding one variant to `NumericAxis`, one arm in `axis.metadata()` (category, human label, unit), and one arm in `assembled_bike.metric(axis) -> f64`.
* **Progressive UI Discoverability:** The UI only renders widgets for the 3–6 `Constraint` items currently in `scenario.constraints`, plus a categorized `+ Add Constraint...` menu populated dynamically from `NumericAxis::all_metadata()` and catalog counts.
* **Diversity / Anti-Flooding (`DistinctPolicy`):** Prevents top-K results from showing the exact same frame and bar 20 times with trivial 2 mm spacer/headset permutations.

### 4.3 Separation of Reading vs. Mutating (Table → Selection → Inspector)
To let users click an undesirable high-scoring build and narrow/exclude criteria *without* polluting table cells with buttons:
1. **Pure Data Table & SVG Cloud:** Table rows and scatter-plot points have only **one** interaction: **selecting** a build (`selected_build_id`).
2. **Contextual Build Inspector (Collapsible Drawer / Panel):** Inspects the single selected `AssembledBike`. For each slot and metric on that build, `bikegeo-core` pre-computes plain-English candidate refinements anchored to that build's actual values:
   ```rust
   pub struct InspectedField {
       pub label: String,
       pub formatted_value: String,
       pub margin_ratio: Option<f32>, // 0.0..=1.0 gauge of mechanical limit usage
       pub candidate_mutations: Vec<SuggestedMutation>,
   }

   pub struct SuggestedMutation {
       pub description: String,       // e.g., "Exclude Thomson X4 110mm", "Require Stem Angle <= 0°", "Cap Spacers <= 25 mm"
       pub constraint: Constraint,    // Ready-to-apply domain rule
   }
   ```
   Choosing an option from an Inspector dropdown simply appends or tightens that `Constraint` in `scenario.constraints`. The UI never invents domain rules on its own.

### 4.4 Headless View-Models & Core API Surface (`bikegeo-core`)
Because `bikegeo-core` sits inside the same Rust workspace (and same OS process) as the UI, there is **no JSON/REST API between core and UI**. Instead, `bikegeo-core` exposes coarse-grained pure Rust functions returning domain reports and headless **view-models** (shaving ~800–1,000 lines of presentation math out of the UI crate and making view logic unit-testable via `cargo test`):

1. `solve(catalog: &Catalog, scenario: &Scenario) -> ScenarioReport`
2. `compare(catalog: &Catalog, scenarios: &[Scenario]) -> ComparisonReport`
   * Emits typed `Fact` structs containing both machine-readable delta metrics (for sorting/badges) and deterministic English summaries (e.g., grip drop/reach deltas, front-center shifts, spacer reductions, limit-margin warnings).
3. `project_diagram(builds: &[(&ScenarioId, &AssembledBike)], anchor: DiagramAnchor) -> DiagramScene`
   * Computes exact millimeter 2D primitives (tubes, wheels, steerer/spacers, stem, bar sweep, seatpost/insertion limit, saddle rails, fit target crosshairs, bounding `Rect`, grid ticks) already transformed relative to `DiagramAnchor::BottomBracket` or `DiagramAnchor::Saddle`. UI layers render `<svg>` elements directly from `DiagramScene` without doing trigonometry.
4. `inspect_build(catalog: &Catalog, scenario: &Scenario, build: &AssembledBike) -> InspectorView`
   * Produces the formatted breakdown, mechanical margin ratios, and `SuggestedMutation` options for the selected build.
5. `constraint_catalog(catalog: &Catalog, report: &ScenarioReport) -> ConstraintCatalogView`
   * Groups all filterable slots and `NumericAxis` items by category with units, compatible part counts, and observed `[min, max]` ranges for discoverable menus.
6. `format_ai_digest(catalog: &Catalog, comparison: &ComparisonReport) -> String`
   * Emits a self-contained, token-efficient Markdown bundle (input `Scenario` definitions, top representative builds, mechanical margins, and pre-computed `ComparisonReport` facts) ready for clipboard copy or CLI piping to an LLM.

---

## 5. Workspace Crate Structure & Secondary Escape Hatches

Regardless of which HTML/SVG UI host wins, the Cargo workspace topology is identical:

```text
bikegeo/
├── crates/
│   ├── bikegeo-core/    # Pure Rust (Zero UI, HTTP, or WebView deps):
│   │                    # Catalog, Scenario, Solver, Facts, DiagramScene, InspectorView, AI Digest, CSV rows
│   ├── bikegeo-cli/     # Tiny (~100-150 LOC) CLI wrapper over bikegeo-core:
│   │                    # - `bikegeo digest a.yaml b.yaml --md` -> AI analysis handoff
│   │                    # - `bikegeo export a.yaml --csv`       -> Notebook escape hatch
│   └── bikegeo-ui/      # Interactive HTML/CSS/SVG desktop/local workbench (~2,700-4,500 LOC mature)
```

* **AI Handoff:** Handled identically via `bikegeo_core::format_ai_digest()`—exposed as a one-click `"Copy AI Digest"` clipboard button in the UI *and* via `bikegeo-cli`.
* **Notebook Escape Hatch (Nice-to-Have):** Satisfied initially at near-zero cost by `bikegeo export <scenario.yaml> --csv` (or JSONL), letting `marimo` / Polars / Pandas load pre-solved assemblies and coordinates in one line whenever ad-hoc statistical scatter plots are desired. (If tight reactive Python integration is ever wanted later, `bikegeo-core` can be wrapped in ~50 lines of `PyO3`/`maturin` without touching core types.)

---

## 6. Open Architectural Decision: Localhost `axum` + HTMX vs. `Dioxus Desktop`

Both surviving UI contenders satisfy the hard constraints:
* Both render via a real HTML/CSS + inline `<svg>` engine (no canvas/text layout fights).
* Both run natively on the local machine with direct `std::fs` access to `catalog` and `scenarios/*.yaml`.
* Both link `bikegeo-core` directly in-process in Rust (zero JSON API between solver and UI renderer).

However, they sit on opposite sides of a genuine **Longevity vs. Stateful UX Ceiling** trade-off that remains **intentionally unresolved**:

| Evaluation Axis | Option A: Localhost `axum` + HTMX + `maud`/`askama` | Option B: `Dioxus Desktop` (`dioxus-desktop` via OS WebView) |
|---|---|---|
| **Core Mechanism** | Local HTTP server emits UTF-8 HTML + inline `<svg>` to standard browser; vendored 14 KB `htmx.min.js` swaps DOM regions. | Single native binary runs Rust `Signal<T>` reactivity in-process and patches a native OS WebView (`wry`/`tao`). |
| **5–10 Year Bit-Rot Resistance** | **Highest.** Built on frozen W3C HTTP/HTML/SVG standards and plain string templating; zero GUI/WebView C/OS bindings. | **Moderate/Lower.** Subject to pre-1.0 Rust GUI API evolution and OS WebView (`wry`/`tao`/WebKitGTK) platform churn unless Cargo.lock + toolchain are frozen. *(Future `dioxus-native` Blitz renderer removes WebView, but interactive SVG/forms are still maturing.)* |
| **Multi-Tab & Browser Ergonomics** | **Native.** Every comparison state can be a URL; middle-click opens 3 variants across browser tabs for instant `Cmd+1/2/3` visual blinking; full browser DevTools & print. | Single desktop window model by default (WebKit inspector still available); no URL bar or browser tab workflow. |
| **Ephemeral Client UI State ("DOM Swap Amnesia")** | **Primary Friction Point.** Whole-stage HTMX swaps overwrite transient client state (collapsed drawers, table scroll position, active SVG zoom/pan viewport) unless state is encoded into URLs/forms, split into surgical `hx-swap-oob` endpoints, or managed by custom JS islands. | **Clean & Unified.** Ephemeral UI state (`drawer_open`, `svg_viewbox_zoom`, `selected_row`) and domain state live side-by-side as typed Rust `Signal`s; data updates never wipe unrelated UI state. |
| **Fine-Grained Spatial & Keyboard Reactivity** | **Requires JS Escape Hatches.** Persistent wheel-zoom/drag-pan on SVGs, 60 fps cross-SVG hover brushing across 300 grip-cloud dots, and holding `Up`/`Down` arrow keys to scrub rows smoothly require writing vanilla JS controllers outside Rust. | **100% Pure Rust.** Pointer wheel/drag events, `onmouseenter` dot previews, and keyboard row scrubbing mutate Rust signals at 60 fps with zero JS glue. |
| **Mental Model & Failure Mode** | Stateless `Request -> HTML` pipeline. **Failure mode:** hitting an interactivity wall mid-feature and either accepting stiffer UX or accidentally growing an untyped JS mini-framework. | Stateful reactive desktop GUI. **Failure mode:** returning after a 14-month break and facing framework/WebView dependency friction if upgrading crates. |

---

## 7. Recommended Low-Risk Staged Implementation Path

Because `bikegeo-core` owns `DiagramScene`, `ComparisonReport`, `InspectorView`, and `ConstraintCatalogView` as pure UI-agnostic Rust structs, **you do not have to build a 3,500-line UI upfront—and early work is 100% reusable regardless of how the HTMX vs. Dioxus decision settles:**

1. **Phase 0 — `bikegeo-core` + Static SVG/Markdown Emitter (Zero UI Framework Risk):**
   * Implement `Catalog`, `Scenario` (`FitTarget` + `Vec<Constraint>`), the discrete+continuous solver, `ComparisonReport` (`Fact` engine), `DiagramScene` (1:1 BB-anchored and Saddle-anchored 2D projections), and `format_ai_digest`.
   * Emit standalone `.svg` and `.md` files from `bikegeo-cli` to verify kinematic accuracy and visual clarity immediately.
2. **Phase 1 — Read-Only Visual Comparator (~600–800 LOC UI Spike):**
   * Edit `scenarios/*.yaml` in a text editor with file-watching/reload.
   * Build *only* the visual stage in the chosen UI candidate (`Dioxus Desktop` or `axum`+HTMX): multi-scenario checkboxes, BB/Saddle anchor toggle, 1:1 Ghosted Bike `<svg>`, Grip-Envelope Cloud `<svg>`, pure-data results table, `Fact` callouts, and `"Copy AI Digest"`.
   * *Decision Checkpoint:* Test the two sharpest UX pressure points—**collapsible laptop drawers + SVG pan/zoom + keyboard/hover build inspection**—inside this 700-line spike before committing to 2,500+ lines of editor chrome.
3. **Phase 2 — Selection, Collapsible Build Inspector & One-Click Narrowing (+900 LOC):**
   * Wire row/dot selection to the collapsible Build Inspector drawer so selecting `SuggestedMutation` options mutates and persists `scenarios/*.yaml`.
4. **Phase 3 — In-App Progressive Constraint Editor (+1,200 LOC):**
   * Add `+ Add Constraint...` (`ConstraintCatalogView`), `FitTarget` inputs, and scenario clone/fork/rename controls.
