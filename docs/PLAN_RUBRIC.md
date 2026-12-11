# Architectural Evaluation Rubric for `v2` Schema, Query, and API Design (`docs/PLAN.md`)

This document is a self-contained architectural rubric for evaluating [PLAN.md](PLAN.md) against `bikegeo`'s established engineering charter and general industry best practices for declarative query and resource APIs.

An evaluator (human or fresh-context AI agent) should be able to read this document alongside [PLAN.md](PLAN.md) and the read-only repository to assess the design at full architectural depth without needing prior conversation history.

---

## 1. Evaluation Context & Mandate

- **Target under review:** [PLAN.md](PLAN.md), which replaces `P3` of the `v2-fit-lab-prep` sequence in [V2_CHARTER.md](V2_CHARTER.md) section 7 (and reshapes parts of Layer 1, Layer 2, and `P2`). It proposes a JSON-only document architecture (`schema`, `data`, `api`, and thin `cli` crates) covering catalog items, provenance, surveys, a saved-section registry, builds, an operator-keyed dotted-path query language, ungrouped per-setup result rows, and lockstep single-version JSON Schemas.
- **Primary architectural focal points:**
  - **Query language & schema architecture:** The trade-offs of untyped dotted field paths (`"size.chart.stack_mm"`), operator-keyed filter expressions, and runtime JSON Schema path walking / `serde_json::Value` predicate evaluation versus compile-time domain types.
  - **Future HTTP / Web App UX implications:** Although `bikegeo-cli` and a marimo notebook are the immediate consumers, this engine (`api` + `schema`) may later back an interactive web application over HTTP. The design must be judged on stateless HTTP ergonomics, interactive "what-if" slider/filter workflows, payload proportionality, pagination/faceting, client-side TypeScript typing, and decoupled client/server evolution.
  - **Rust codebase clarity & boundary hygiene:** How cleanly the proposed `schema` → `data` → `bike` → `analysis` → `api` → `cli` split reads, compiles, validates invariants, and maintains [V2_CHARTER.md](V2_CHARTER.md)'s compile-time trust guardrails without embedding a brittle dynamic interpreter inside Rust.
- **Repository posture:** Treat the repository as **strictly read-only** during architectural evaluation (do not mutate files or run test/experiment builds unless explicitly instructed).
- **Primary reference files to inspect alongside this rubric:**
  - **Strategy & architecture:** [PLAN.md](PLAN.md), [V2_CHARTER.md](V2_CHARTER.md), [DESIGN.md](DESIGN.md), [RIDER_FIT.md](RIDER_FIT.md)
  - **Project rules & quality bars:** [AGENTS.md](../AGENTS.md), [v2/AGENTS.md](../v2/AGENTS.md), [TESTING.md](TESTING.md), [COMMENTS.md](COMMENTS.md), [UPDATING_AGENTS.md](UPDATING_AGENTS.md), [bikegeo-review](../.agents/skills/bikegeo-review/SKILL.md), [project-manager](../.agents/skills/project-manager/SKILL.md)
  - **Current `v2` seams in code:** [v2/Cargo.toml](../v2/Cargo.toml), [fit.rs](../v2/crates/bikegeo-core/src/fit.rs), [analysis/src/lib.rs](../v2/crates/analysis/src/lib.rs), [bikegeo-data/src/lib.rs](../v2/crates/bikegeo-data/src/lib.rs), [bikegeo-cli/src/main.rs](../v2/crates/bikegeo-cli/src/main.rs)

---

## 2. The 6 Pillars & 18 Evaluation Axes

The rubric synthesizes `bikegeo`'s internal project laws with universal API and query-engine standards (Google AIPs, relational query algebra, RFC 9110 HTTP semantics, Postel's Law, and Joshua Bloch's API design principles).

---

### Pillar I: Strategic Alignment & Paradigm Fidelity

Governing guidance: [DESIGN.md](DESIGN.md) sections 0–1, [V2_CHARTER.md](V2_CHARTER.md) sections 1 and 6A, [project-manager](../.agents/skills/project-manager/SKILL.md).

#### Axis 1. Goal Alignment, Scope & Drift Resistance
- **Standard:** Every design element must serve the active [DESIGN.md](DESIGN.md) Goal (*polish implementation, problem representation, and software architecture while preserving geometric and physical correctness*), respect explicit non-goals (no MCP server, no chart-solver UI), and avoid speculative infrastructure or premature generalizations that displace direct engineering progress.
- **What to probe in `PLAN.md`:**
  - Does the scope of the document store, registry, version migration machinery, and generic query engine stay proportional to `bikegeo`'s actual domain problem, or does any part drift into building a miniature general-purpose database/ORM?
  - Conversely, does deferring operations (sweeps, neighborhoods, dominance, multi-bike visual overlays) clarify the core boundary, or push essential domain work out of Rust into ad hoc client scripts?

#### Axis 2. Borrowed Paradigm Fidelity (Adopt Structure, Audit Conventions)
- **Standard:** Prefer established paradigms (parametric CAD for Layer 1, robotics kinematic trees for Layer 2, SQL relational clauses for queries, Kubernetes-style `kind` + `schema_version` + `spec` envelopes, HL7 FHIR-style sibling metadata, JSON Schema) because their vocabulary, mental checklists, and external verification tools come with them. However, per [V2_CHARTER.md](V2_CHARTER.md) section 6A, *check every borrowed convention's premise* so foreign assumptions are not cargo-culted.
- **What to probe in `PLAN.md`:**
  - Where `PLAN.md` borrows from Kubernetes (`spec` envelope), HL7 FHIR (`_provenance` siblings), MongoDB/Elasticsearch (operator-keyed JSON filter ASTs), and SQL (`WHERE`, `ORDER BY`, `ROW_NUMBER() OVER (PARTITION BY ...)`), do those paradigms compose harmoniously, or do impedance mismatches appear at their seams (for example, document-tree nesting vs. flat relational SQL clauses)?

---

### Pillar II: Domain & Physical Modeling Integrity

Governing guidance: [V2_CHARTER.md](V2_CHARTER.md) section 2 (Axis A) and section 6, [AGENTS.md](../AGENTS.md), [RIDER_FIT.md](RIDER_FIT.md).

#### Axis 3. Physical, Coordinate & Load-State Fidelity
- **Standard:** Express quantities in the coordinates their physical motion follows: polar BRP (`height` + frame-chart `angle` about the dynamic BB spindle) for saddle fore-aft; Cartesian coordinates strictly at raw measurement ingestion and fixed-point offsets; explicit `CoupledToBrp` vs. `FixedHands` hand coupling. Keep `static` (workshop setup and tape-measure survey) and `dynamic` (cross-bike fit comparison) explicitly separated. Every reported figure must hold strictly for the build and settings the query specifies.
- **What to probe in `PLAN.md`:**
  - Do workshop quantities in `Build` (`saddle.rail_pitch_deg` static on level ground, `handlebar.heading_deg` static, `fork.sag_pct`) and dynamic fit goals in `Query` (`FitTarget`, dynamic `saddle_rail_pitch_deg`, dynamic `bar_heading_deg`) map cleanly onto Layer 2's `Tree`, `Configuration`, and `Load` without ambiguity or hidden coordinate assumptions?
  - Are eccentric-BB spindle shifts, mixed wheel sizes, suspension fork sag, and fixed-step linkage seatpost displacements modeled honestly without leaking choices or conflating measured session sag with candidate scenario sag?

#### Axis 4. Strict Layer Separation & Preference Neutrality
- **Standard:** Layer 1 turns part parameters into local features/sketches; Layer 2 (`kinematics` + `bike`) computes pure physical assembly, forward kinematics, inverse-kinematics fit families, and exact workspace reach *without ever choosing, filtering by preference, or tie-breaking*; Layer 3 (`analysis`) applies explicit, user-visible tolerances, rankings, coverage, and statewise dominance.
- **What to probe in `PLAN.md`:**
  - Moving `grip_oval` out of Layer 2 (`FitGoals` / `HandsOutOfRange` / `CockpitReach`) into a Layer-3 query setting + `where` filter eliminates a genuine preference leak in `fit.rs`. Does removing `analysis`'s domain ranking types (`Preference` / `RankCriterion`, `pick_preferred`, `pick_clamped_representative` from Charter section 7 `P2`) in favor of raw path sorting in `api` keep Layer 3 expressive enough, or does it strip `analysis` of meaningful domain abstractions?
  - How does `CockpitReach` (exact 2D reachability without `grip_oval`) behave once decoupled from an oval cut?

#### Axis 5. Provenance Honesty & Domain Naming Discipline
- **Standard:** Core calculation specs never hold provenance; data loaders attach `cited` / `assumed` provenance out-of-band, and silent code fallbacks (like seatpost insertion cushions) become explicit `assumed` data surfaced to callers. All identifiers must follow [AGENTS.md](../AGENTS.md): semantics defined in plain English first; real English and cycling meanings (`catalog` = data layer only, `option` = discrete part choice, `BRP height` never `saddle height`, `static`/`dynamic` never `sagged`/`ridden`); `direction` vs. `orientation` vs. `heading` vs. `axis`; verbs for commands/functions and nouns for keys/fields; `delta` reserved strictly for positions relative to a query reference (never misses/differences); `<role>_<quantity>` (unitless query keys) vs. `<quantity>_<unit>` (readout fields).
- **What to probe in `PLAN.md`:**
  - Audit every proposed document kind, field name, enum variant, and CLI command in `PLAN.md` against `AGENTS.md`'s naming rules (for example `grip_delta_mm` vs. `grip_miss_mm`, `heading_deg` vs. `angle_deg`, `status` vs. `type` vs. `verdict`, unit suffixes in inputs vs. readouts).
  - Evaluate sibling `_provenance` fields (`stack_mm` + `stack_mm_provenance`) on Rust struct ergonomics, schema bloat (doubling every leaf property in JSON Schema), and assumption rollup (`assumed_inputs`).

---

### Pillar III: Rust Architecture, Boundary Hygiene & Agent Trust

Governing guidance: [V2_CHARTER.md](V2_CHARTER.md) section 3 (Axis B) and section 7, [AGENTS.md](../AGENTS.md), [v2/AGENTS.md](../v2/AGENTS.md), [TESTING.md](TESTING.md), [COMMENTS.md](COMMENTS.md), [UPDATING_AGENTS.md](UPDATING_AGENTS.md).

#### Axis 6. Compile-Time Rails vs. Runtime Reflection ("Parse, Don't Validate" & Preserved Guarantees)
- **Standard:** Make illegal states and *inputs that must secretly agree* unrepresentable in types ([AGENTS.md](../AGENTS.md)). When replacing a compile-time constraint with a runtime check or broader type, **preserve downgraded guarantees**: enforce rejection at every boundary that relied on it and prove rejection with negative fixtures checking the *exact rejection reason*.
- **What to probe in `PLAN.md`:**
  - **The central Rust clarity question:** `PLAN.md` trades typed per-slot/per-row filter & sort enums (from Charter section 7 `P3`) for generic string paths (`"size.chart.reach.reach_mm"`) validated at runtime by walking `schemars`-generated JSON Schema JSON and evaluated by serializing/inspecting items as `serde_json::Value`.
  - What is the true implementation and maintenance cost in Rust of writing and maintaining a custom JSON Schema AST walker (`properties`, `$ref`, `oneOf`/`anyOf`) and a `serde_json::Value` predicate/sort engine, compared to strongly typed Rust query enums/structs?
  - Where do inputs still "secretly agree" across boundaries (for example `Build` fields like `sag_pct` or `rotation_deg` whose legality depends on the referenced catalog item's kind/variant, or file path vs. internal `(kind, id)`)?

#### Axis 7. Minimal Boundaries, Acyclic Mechanisms & Boring Rust
- **Standard:** Pass and store only fields a boundary uses; separate general mechanisms from domain rules with strict acyclic one-way dependencies ([v2/AGENTS.md](../v2/AGENTS.md)); use boring value-oriented Rust (newtypes, closed enums, plain data + free functions, `thiserror` v2, zero `unwrap`/`panic` in library code, minimal `pub` surface, thin `lib.rs`, signatures proposed before bodies, contract-focused `///`/`//!` rustdoc per [COMMENTS.md](COMMENTS.md)). Validate the full exposed domain, including `NaN`, `Inf`, zero/negative steps, and degenerate geometry.
- **What to probe in `PLAN.md`:**
  - Does `schema` (wire types only, zero workspace dependencies) force duplicate type hierarchies (`schema::*` wire structs vs. `bike::*` validated domain specs) with tedious manual conversion layers in `data` and `api`, and where do numeric/domain invariants (`Mm > 0`, finite `f64`, `min <= max`) get enforced?
  - Does `api`'s dependency fan-in (`bike`, `analysis`, `data`, `schema`, `svg`) stay clean and modular, or become a new god-crate?

#### Axis 8. Low-Cost Human Reviewability & Independent Fail-Closed Oracles (Charter Axis B)
- **Standard:** Prefer deterministic mechanical checks over prose rules ([UPDATING_AGENTS.md](UPDATING_AGENTS.md)). Changes must pass Charter Axis B's **Human Diff-Review Test** (a human can predict what moves and trust diffs from Rust type signatures, test outputs, and SVG visual diffs without a second-agent code audit), backed by independent external oracles (v1 Go, URDF/`yourdfpy`, brute-force samplers) and mechanics tests decoupled from catalog defaults that **fail closed** ([TESTING.md](TESTING.md)).
- **What to probe in `PLAN.md`:**
  - Does shifting from TOML + typed Rust functions to one-file-per-item verbose JSON + dynamic path queries make diffs *easier* or *harder* for a human to audit at a glance?
  - Are the canonical byte-equality re-encoding test, JSON Schema snapshot check, negative reason-checked interop fixtures, and v1 oracle parity checks sufficient and fail-closed?

---

### Pillar IV: Query Language & Execution Engine Semantics

Governing guidance: [AGENTS.md](../AGENTS.md) ("Query Keys") and general relational / search-engine query design.

#### Axis 9. Single-Role Clause Orthogonality (The SQL Pipeline)
- **Standard:** Every query key plays one role, applied in fixed relational order (`Rows → Filter → Setting → Reference → Order → Limit`) so interactions follow without special cases. References add comparative figures and never add, remove, or reorder rows. Clauses should remain orthogonal so editing a filter does not unexpectedly invalidate unrelated settings.
- **What to probe in `PLAN.md`:**
  - Examine cross-clause coupling: `PLAN.md` states `fork_sag_pct` (and `eccentric_bb_step_deg`) is *required* when the filtered slot includes a suspension fork (or EBB) and *rejected* when it cannot. If a user or UI toggles a `parts.fork` filter from "all forks" to "rigid forks only," a valid `settings` block suddenly becomes a fatal query error. Does rejecting unused scenario settings help catch mistakes or violate clause orthogonality for UIs and saved `settings` registry bundles?
  - Are `parts` (pre-fit candidate filters) and `where` (post-fit row filters) cleanly separated, or can users write predicates in `where` that belong in `parts` (and vice versa) with confusing performance or error differences?

#### Axis 10. Query Algebra Soundness & Numeric Edge-Case Stability
- **Standard:** Filter and sort expressions must form a sound, unsurprising algebra across boolean operators (`all`, `any`, `not`), empty operator lists (`all: []` = `true`, `any: []` = `false`), optional/variant fields, and IEEE-754 floating-point numbers.
- **What to probe in `PLAN.md`:**
  - **The two-valued `not` trap on union/optional fields:** `PLAN.md` specifies that a comparison on an absent field evaluates to `false` (for example `reach_mm` on an ETT-quoted frame, `grip_oval_r` when `grip_oval` is unset, or `setup.*` on a `height_out_of_range` row), and `not` simply flips `false → true` (`COALESCE(..., false)`). Consequently, `not (size.chart.reach.reach_mm >= 410)` evaluates to `true` for every ETT-quoted frame (even one whose effective reach is 450 mm), and `not (setup.grip_oval_r <= 1.0)` matches `height_out_of_range` rows that have no `setup` at all. Evaluate whether two-valued logic without SQL's three-valued `UNKNOWN` creates silent domain bugs.
  - **Floating-point comparisons & tie-breaking:** `PLAN.md` bans `eq`/`in` on decimals in favor of `between`, which is good practice, but how do `gte`/`lte`/`between` and `order` handle solver float noise (for example `1.0000000000000002` against `lte: 1.0`, or near-tied continuous quantities sorting unpredictably before reaching the identity tie-breaker)?

#### Axis 11. Bounded Execution Cost, Predicate Pushdown & DoS Safety
- **Standard:** Any declarative query engine performing Cartesian candidate joins and per-candidate solver sweeps must bound worst-case memory and CPU work, push cheap filters ahead of expensive evaluations, and reject pathological workloads cleanly—especially before exposure over HTTP.
- **What to probe in `PLAN.md`:**
  - With missing slots meaning "every compatible item in the catalog," expanding `Frames × Sizes × Forks × LowerCups × UpperHeadsets × Wheels × Seatposts × Saddles × Stems (expanded family) × Handlebars × SpacerSteps × EbbSteps` into full flat rows *before* applying `where`, `order`, and `limit` risks severe combinatorial blowup as the catalog grows or if a caller passes `spacer_step_mm: 0.01` or `eccentric_bb_step_deg: 0.01`.
  - Are domain bounds (minimum step sizes, maximum candidate/row budgets, rear-before-front factoring where rear misses do not wastefully expand hundreds of front stem×spacer rows) accounted for?

---

### Pillar V: Wire Contract, Resource Model & Distributed Evolution

Governing guidance: [V2_CHARTER.md](V2_CHARTER.md) section 7, [AGENTS.md](../AGENTS.md), Google AIPs (AIP-122, AIP-180), RFC 9110, Postel's Law.

#### Axis 12. Single-Source Schema Fidelity & Null-Free Union Contracts
- **Standard:** Rust wire types should generate standard, self-sufficient JSON Schemas (Draft 2020-12 / OpenAPI 3.1 compatible) with zero `null`s, `status`-tagged result variants, and `type`-tagged data variants that yield ergonomic TypeScript types, clear union validation errors, and clean cross-language interop without fragile post-processing hacks.
- **What to probe in `PLAN.md`:**
  - Evaluate the custom `schemars` post-transform required to strip `null` branches, the lack of `discriminator` annotations (causing Ajv to blame the wrong union arm), and how recursive operator-keyed filter ASTs (`all` / `any` / `not` / `field` with mutually exclusive operator keys `eq` | `in` | `gte` | `lte` | `between` | `exists`) typecheck and autocomplete in TypeScript / Zod / OpenAPI tooling.

#### Axis 13. Resource Identity Closure, Total Ordering & Cacheability
- **Standard:** Every entity identifier returned in any response must be a first-class, dereferenceable key across the entire API (`show`, `list`, filter `eq`, `Build` inputs), hiding internal storage optimizations. Read/query operations must be pure functions of `(request, dataset_snapshot)` with a guaranteed total order and natural HTTP cacheability (`ETag` / content hash).
- **What to probe in `PLAN.md`:**
  - **Identity closure gap:** `stem_family` generates derived IDs like `stem-market/90x-6` in loaded memory, query rows, and embedded `Build` documents, yet `PLAN.md` states only the family file is stored on disk and `bikegeo show <kind> <id>` prints *"one stored document as written."* What happens when a client or UI calls `show stem stem-market/90x-6` on a stem ID taken straight from a result row?
  - **Total order completeness:** `PLAN.md` breaks remaining ties by `(frame, size, fork, stem, spacers)`. What if two rows differ in `seatpost`, `lower_headset_cup`, `saddle`, `handlebar`, `wheels`, or `bottom_bracket` rotation? Is the tie-breaker truly a total key over all free slots and active joints?
  - **Snapshot identity:** When queries use live mutable `{"ref": "id"}` pointers, responses echo the resolved query, which aids auditability—but over HTTP, how does a client cache or detect when catalog/registry state has changed?

#### Axis 14. Domain Growth Cost & Wire Compatibility Asymmetry
- **Standard:** Known near-term domain additions—flip chips and travel spacers (`frame@2`), eccentric-BB miss handling, statewise dominance across uncertainty scenarios, reference/anchor builds (`mark_brp_angle_delta`), and parametric part optimization—must fit cleanly without rewriting every document kind. Across network boundaries, APIs must distinguish **strict request decoding** (reject unknown input fields so client typos fail loud) from **tolerant response reading** (allow additive response fields without breaking deployed clients).
- **What to probe in `PLAN.md`:**
  - `PLAN.md` notes that adding a single enum value (such as a new headset standard) or optional field bumps `schema_version` across *every* kind that embeds it, and old versions are rejected immediately with no backward decoders. While clean for one git repo's stored catalog JSON, how brittle is lockstep `deny_unknown_fields` + single-version rejection once external notebooks, saved browser bookmarks/queries, or a web frontend talk to the engine over HTTP?
  - How invasive will `frame@2` (flip chips) and reference/anchor builds be given the proposed `parts`, `Build`, `incompatible`, and `limit_per` structures?

---

### Pillar VI: Client, Web/HTTP UX & Diagnostic Ergonomics

Governing guidance: [V2_CHARTER.md](V2_CHARTER.md) section 2 (Visualization First) and section 7, [DESIGN.md](DESIGN.md) section 2, [AGENTS.md](../AGENTS.md) ("Output Formatting"), and general HTTP/search UI architecture.

#### Axis 15. Stateless HTTP Ergonomics, Incremental Tweaks & Progressive Disclosure
- **Standard:** An API meant for both agents and a future HTTP web app must support stateless requests, URL/state shareability, low-ceremony "what-if" tweaks (nudging one slider or toggling one filter without multi-round-trip ceremony), and progressive disclosure (*simple queries simple, complex queries possible*).
- **What to probe in `PLAN.md`:**
  - **The "no defaults + no ref overrides" squeeze:** Requiring every setting explicitly *and* forbidding partial overrides on `{"ref": "..."}` forces an HTTP web client tweaking a single slider (for example `fork_sag_pct: 15 → 20` or `brp.angle_deg + 0.5°`) to first fetch/hydrate `show` + `resolve-fit` and transmit fully expanded inline JSON on every keystroke/request. Evaluate whether this trade-off is right, or whether thin composition / stateless inline ergonomics need attention.
  - How verbose is a minimal "Hello World" query document for a human or LLM agent to write from scratch without syntax errors?

#### Axis 16. Result Shaping (Pagination, Projection, Faceting) & Round-Trip Build Identity
- **Standard:** Search responses over HTTP should scale cleanly via deterministic pagination, facet/group summaries, and payload proportionality (not repeating identical parent metadata across hundreds of child rows)—while guaranteeing that every actionable result row provides a self-contained workshop `Build` document that round-trips directly into `evaluate` and `render` with exact physical identity (`forward(inverse(target)) == target`).
- **What to probe in `PLAN.md`:**
  - **Denormalized row bloat vs. flat simplicity:** Every `(frame, size, fork, post, stem, spacer_step, ebb_step)` is a flat row carrying full static+dynamic `handling` (22 floats), `brp_reach`, full `build` (11 part objects), and `setup`. Flat rows are wonderful for local `jq`/DuckDB/Polars, **but** over HTTP for a web UI:
    1. Does `limit_per` (`PARTITION BY parts.frame.item, parts.frame.size`) lose the *count* of passing setups per frame (a figure today's CLI and UI show, and `PLAN.md` pushes to "client aggregates" even though `limit_per` drops the unreturned rows before the client ever sees them)?
    2. Is there any pagination (`offset` / cursor) beyond fixed-count `limit`, or any facet summary for building UI filter sidebars?
  - **Round-trip identity:** Verify whether passing a `reached` (or `rear_limit`) row's embedded `build` into `evaluate` reproduces every static and dynamic figure identically, and check whether `evaluation` and row readouts share a unified shape.

#### Axis 17. Visual-First Parity (Keeping Geometry Out of Clients)
- **Standard:** Per [V2_CHARTER.md](V2_CHARTER.md) sections 2, 3, 6I, and 7 (`Scene` and `Plot` interchange seams), deterministic multi-bike visual overlays (`FitEnvelopeOverlay`, `SagSensitivity`, static/dynamic overlays, exploded/subtree views) are primary verification and UX artifacts, and *the domain keeps geometry out of clients*.
- **What to probe in `PLAN.md`:**
  - **Major regression check:** `PLAN.md` restricts `render` to *"an SVG side view of a build; the one non-JSON output"* and states *"multi-bike overlays like the fit-lab branch's `compare-svg` become client work or a later reference feature,"* while retiring `--trial` / `compare-svg` and omitting `Scene` / `Plot` JSON outputs.
  - If multi-bike fit-envelope overlays (BRP parallelograms, fixed-height BRP arcs, stem-spacer reach segments, measurement uncertainty ellipses) become "client work," then a Python notebook or TypeScript web app must compute planar reach geometry itself—directly contradicting both `PLAN.md`'s own premise (*"The domain keeps geometry out of clients"*) and Charter sections 4, 6I, and 7 (`P1`/`P3`).

#### Axis 18. Four-Way Outcome Taxonomy, Explainability & Actionable Readouts
- **Standard:** Keep a crisp, structured distinction across four outcomes:
  1. **Invalid requests (HTTP 4xx equivalent):** machine-readable `error` documents with stable `code`, exact path `at`, and `expected` tokens, reporting all validation errors at once.
  2. **Part interface mismatches:** deduplicated `incompatible` joint records naming `host`, `inserted`, and `accepts` standards.
  3. **Physical fit misses:** `rear_limit` and `height_out_of_range` preserved as first-class queryable/sortable rows so near-misses (such as `0.15°` short) are never hidden.
  4. **System / catalog corruption (HTTP 5xx equivalent):** fail-closed data/schema load errors.
  Pair this taxonomy with **funnel explainability** (*"why did my query return 0 rows?"*) and enough semantic structure for agents/UIs to lead with plain-English conclusions ([AGENTS.md](../AGENTS.md)).
- **What to probe in `PLAN.md`:**
  - When `rows` comes back empty (`matched_row_count: 0`), can a caller tell whether candidates died in `parts` slot filters, `incompatible` assembly pruning, `fit` (`height_out_of_range` / `rear_limit`), or the post-fit `where` clause (for example `grip_oval_r <= 1.0`)?
  - Are `incompatible` records properly scoped to the filtered candidate pool, and how will future range-based incompatibilities (like frame fork A2C limits) fit its `accepts: [standards]` shape?

---

## 3. Instructions for Performing the Evaluation

When applying this rubric to evaluate [PLAN.md](PLAN.md):

- **Lead with the architectural conclusion:** Start with an executive synthesis in plain English stating what `PLAN.md` gets fundamentally right, where its highest-risk architectural tensions lie (for Rust clarity and for a future HTTP/Web UX), and the key design forks to decide before freezing the `schema` crate.
- **Preserve what works:** Explicitly credit improvements over the spike and Charter `P3` (such as removing `grip_oval` from Layer 2, fixing sag-baked fork IDs, separating workshop `Build` from search `Query`, surfacing `assumed_inputs` uniformly, and deduplicating `incompatible` joints) so refinements do not regress those wins.
- **Ground every critique in concrete traces:** For each finding or tension across the 6 Pillars, cite the exact section/line of [PLAN.md](PLAN.md), the governing rule in [V2_CHARTER.md](V2_CHARTER.md) or [AGENTS.md](../AGENTS.md), and trace a concrete scenario showing either:
  - **The Rust cost:** type duplication, untyped `serde_json::Value` interpretation, lost compile-time exhaustiveness, or cross-crate coupling; or
  - **The Client / HTTP UX cost:** broken filter toggles, silent wrong matches under `not`, lost setup counts under `limit_per`, phantom IDs in `show`, geometry pushed into frontend code, or brittle wire upgrades.
- **Classify findings by horizon & severity:**
  - **Foundational (Must settle before writing `schema` / `api`):** Flaws in query algebra, layer boundaries, Rust typing vs. reflection, visual-first scope regressions, or resource identity that are expensive to unwind once data and tests migrate.
  - **HTTP / Web-App Seam (Safe for local CLI, trap for HTTP UI):** Decisions around statelessness, pagination/faceting, `limit_per` aggregates, conditional settings, and wire compatibility asymmetry that need an explicit seam or escape hatch now so HTTP does not require `schema@2` across the board.
  - **Cleanly Deferrable:** Domain extensions (`frame@2`, dominance, anchors, parametric slots) where `PLAN.md`'s deferral holds up cleanly, noting any minor structural tweak today that lowers tomorrow's migration cost.
- **Respect formatting & naming rules:** Use `- **Label:** ...` bullet lists (never Markdown tables in checked-in Markdown), define semantics in plain English before proposing any renamed key or type, and link every referenced repository file.
