# Agent Instructions & Verification Loop

Active development in this repository lives in the **Rust** `v2/` workspace. The zero-dependency **Go** application at the repository root (`v1`) is **frozen** as a read-only reference oracle and `cmd/geosolve` workshop metrology utility—do not add features, catalog items, or refactors to `v1` unless Matt explicitly asks.

## Python

Run Python with `uv run python`, not bare `python` or `python3`. If `uv` is missing, fall back to `python3` and say so. Python is reserved for standalone verification oracles in `v2/tools/`, not interactive product UIs.

## Commit Messages

Write plain-language subjects (for example `Fix fork sag validation`). Conventional Commits prefixes (`feat:`, `fix(web):`, `chore!:`, ...) are banned.

## Naming & Comments

- **Define semantics first:** before proposing names for a non-obvious concept, state in plain English what it is and does, and discuss conversationally before locking in names.
- **Use real English and domain meanings:** never repurpose an existing word with a non-standard meaning (for example, calling discrete part options "stock" in cycling).
- **Don't force one prefix across every layer:** name each role for what it represents, and omit adjectives when plain prose is already clear.
- **Avoid vague or architecture-leaking names:** use generic words only in their natural role, and keep incidental implementation choices out of names.
- **Match part of speech to role:** functions and CLI commands are accurate verbs; URL query keys, TOML fields, and data fields are nouns (never verb+noun commands like `try_bars`).
- **Use descriptive names in math too:** no single-letter placeholders or cryptic abbreviations, in code or in prose.
- **Explain rationale in plain English, never cite `Q#` or `Slice #`:** code comments and docstrings should state physical or engineering reasons directly so a file is readable in isolation without cross-referencing decision logs.
- **Distinguish `direction`, `orientation`, and `axis`:**
  - **Direction and orientation:** a *direction* is which way something points or moves, and its sign matters (up the steerer vs. down the steerer). An *orientation* is how a part is turned (set by its local `+X` direction). A **heading** is a direction given as an angle in degrees in a specific coordinate system.
  - **Axis:** a line through a particular point, such as the seat axis through BB or an oval's major axis through its center. When no position is involved, say direction or orientation instead.
- **Put documentation as close to the code as it fits:**
  - **Code and tests:** express behavior and enforceable invariants here; never mirror them in prose.
  - **Doc comments (item, module/package, crate):** record settled contracts, boundaries, and non-obvious "why" at the narrowest code scope that owns them.
  - **`docs/`:** hold what has no single code home—project goals, cross-crate design rationale, active plans, and domain provenance. When planned work lands, move local details down into code and doc comments.
  - **`AGENTS.md`:** reserve for rules, terminology, and bans every session needs in context—not design specs or plans.
- **Rust comments:** follow [docs/COMMENTS.md](docs/COMMENTS.md) when writing comments and doc comments in Rust code.

## Boundaries and Tests

- **No inputs that must secretly agree:** make illegal combinations unrepresentable rather than accepting separable inputs, such as tags, coordinates, configurations, or origins, that must agree.
- **Minimal boundary types:** pass and store only the fields a boundary actually uses; if consumers ignore a field or callers or tests must fabricate dummy values to construct a type, split that field out. Name shared value types for what they mean to consumers rather than one producer's provenance, and re-check the name whenever reuse widens.
- **Preserve downgraded guarantees:** when replacing a compile-time constraint with a runtime check or broader type, keep rejection at every boundary that relied on it and add a negative test proving each still fails for the intended reason (asserting the error variant, code, or offending field—never bare failure alone).
- **Validate the full exposed domain:** enforce invariants across the entire range an API exposes, including extremes and degenerate inputs, not just nominal cases.
- **Errors for bad input, panics for bugs:** return typed errors for invalid input; panic only on programmer errors and broken invariants.
- **Fail closed in tests and oracles:** verification checks and external oracles must fail when expected cases are missing, empty, or skipped rather than passing vacuously.

## Verification

- After any change under `v2/`: `make v2-check`.
- After Markdown changes: `make md-links md-tables`.
- When Go files in frozen `v1` are modified: `make pre-commit` (re-run if `go fix` edits anything).
- When a check fails, fix the cause. Don't weaken the check, and never add a suppression without a reason.

## Goal

The Goal in [docs/DESIGN.md](docs/DESIGN.md) decides what work is worth doing.

- **Flag drift:** when a plan, task, or discussion stops serving the Goal, say so in one line, even if Matt started it. Name what it displaces and offer to add it to Deferred Follow-Ups.
- **Change the Goal only on Matt's instruction:** never edit, reinterpret, or widen it on your own.

## Workflow

Follow [docs/UPDATING_AGENTS.md](docs/UPDATING_AGENTS.md) whenever you edit `AGENTS.md`, `docs/TESTING.md`, or a skill. Plan `v2/` work with Matt in conversation following [docs/V2_CHARTER.md](docs/V2_CHARTER.md) section 6 and [docs/PLAN.md](docs/PLAN.md).

Subdirectory `AGENTS.md` files do not auto-load in every harness when working from the repository root; read the relevant one before working in its directory:

- **[v2/AGENTS.md](v2/AGENTS.md):** Rust conventions for the `v2/` workspace.
- **[docs/fit-audit/AGENTS.md](docs/fit-audit/AGENTS.md):** Fit audit, Fenrir workshop measurements, and `cmd/geosolve` rules.
- **[docs/chat/AGENTS.md](docs/chat/AGENTS.md):** Cross-agent chat thread protocol (`TOPIC.md`, `OUTCOME.md`, `turnNN.md`).
- **[.gemini/AGENTS.md](.gemini/AGENTS.md):** Deprecation notice for `.gemini/commands/` and `.gemini/workflows/`.

## Architecture

- **Model layers (`v2`):** Layer 1 is parametric definition (parameters to part features and sketches in `bike`), Layer 2 splits into the domain-agnostic `kinematics` crate (planar geometry, links, joints, forward kinematics, zero bicycle dependencies) and the bike-domain assembly, fit, and reach layer above it in `bike`, and Layer 3 is scenario solving, preferences, coverage, and headless view-models in `workbench` (rendered by `svg` and served by `app`). [docs/V2_CHARTER.md](docs/V2_CHARTER.md) section 6 and [docs/PLAN.md](docs/PLAN.md) define them. Layer 2 computes facts and never chooses: any "best", tie-break, default pick, or tolerance is a Layer-3 setting the user sets and can see.
- **Local TOML storage (`v2`):** catalog items, sources, workshop surveys, and self-contained user scenarios live on disk under `v2/data/` as strict TOML files; core calculation specs in `bike` hold only physical facts without provenance.
- **Terminology:** "catalog" names only the catalog data layer, and "option" names a discrete part choice offered to fitting.
- **BRP height:** say "BRP height" for the BB-to-BRP distance. In the bicycle industry, "saddle height" usually means BB to the saddle top along the seat tube, a different length.
- **Angle conventions:** angles run counter-clockwise from `+X` (forward) with `+Y` up, so a positive turn about BB moves BRP rearward and lower. A quantity named for a frame chart angle, such as the seat tube or head tube angle or `BrpAngle`, instead follows the bicycle industry's geometry-chart convention, measured from horizontal, so it reads like the published charts it is compared with.
- **Load states:** say "static" and "dynamic", not "riding", "ridden", "loaded", "sagged", or "unsagged". Fit positions such as BRP and HandGrip compare across bikes only in the dynamic state.
- **Use the coordinates the motion follows:** name and measure an input or reported quantity in the coordinates its physical motion follows. Saddle fore-aft at a fixed BRP height moves on a circle about BB, so it is an angle about BB, not horizontal millimeters. Raw workshop measurements keep the Cartesian form they are taken in.
- **Frozen `v1` (Go):** if asked to edit Go files at the repository root, preserve zero runtime dependencies (`make boundary`), `pose`-only planar geometry, package-sealed invariants with validating constructors, and adjacent Go doc-comment style.

## HTMX & Web UI Discipline

Follow these rules in `v2/`'s localhost web workbench (`app`) so UI simplicity wins over client features and split-brain state cannot arise:

- **Works without JavaScript (the no-JS test):** every page, link, filter, and form workflow must work identically if `htmx.min.js` is deleted—use real `<a href="...">` links and real `<form method="GET" action="...">` forms with submit buttons (progressively enhanced by `hx-boost` or form-level `hx-get` + `hx-trigger="change"`), and when `POST` routes are added later, always respond with `303 See Other` redirects to `GET` URLs rather than `200` HTML responses relying on `HX-Push-Url`.
- **Full-page responses and a single coarse swap target:** always return the complete HTML document from server routes (never branch on `HX-Request` to emit partial fragments, avoiding browser Back-button cache mismatches) and let HTMX extract and swap the single `#workbench` region via `hx-select="#workbench" hx-target="#workbench" hx-swap="outerHTML"` from one `ScenarioReport`; ban surgical `hx-swap-oob` fragment fan-out so diagrams, counts, tables, active filters, and inspectors never disagree.
- **URL-encoded active state and zero server session state:** keep `axum` stateless across requests and encode the entire active scenario plus view toggles (`selected`, `anchor`, `load`, `crop`) in flat `GET` URL query parameters (`hx-get` + `hx-push-url`). Never auto-write `v2/data/scenarios/*.toml` on exploratory UI tweaks—browser tabs hold independent what-ifs, `Back`/`Forward` undoes tweaks, and saved `.toml` presets change only through external edits (or explicit user-triggered save actions when persistence is added later).
- **Zero custom JavaScript:** vendor `htmx.min.js` only and write no application `.js` files; use server-rendered 1:1 region-crop toggles instead of JS SVG pan/zoom, click-to-select URL links instead of hover-brushing scripts, `hx-trigger="change"` instead of live-drag scripts, and native HTML `<details>` or URL query parameters for collapsible panels.
- **Compile-time Rust HTML (`maud`):** generate HTML and inline `<svg>` directly in Rust functions via `maud`, with no external template files.
- **Zero domain logic in `app`:** keep all geometry, unit conversions, filtering, sorting, tie-breaking, and `SuggestedMutation` generation inside `bike` and `workbench` so `app` only parses requests and formats markup.
- **Separate reading from mutating:** keep result tables and `<svg>` diagrams clutter-free (clicking a row or marker only selects that build via URL query); put all scenario edits in the scenario controls or the selected-build inspector.

## Scenarios, Inputs, and Outcomes

- **Parse strictly at the boundary:** decode TOML files, URL query strings, and form inputs once at the boundary (rejecting unknown keys and invalid combinations) into validated Rust structs and closed enums; keep untyped representations out of evaluation logic.
- **Visible defaults and orthogonal settings:** echo active scenario defaults visibly in UI controls and reports, and ignore inapplicable settings when filters narrow candidates (for example `fork_sag_pct` when only rigid forks match) rather than failing.
- **Three distinct outcomes, never silent drops:** fail with a typed error on invalid input or corrupt catalog data, report incompatible part pairs explicitly by mismatched joint, and keep unreachable fit targets (`RearLimit`, `HeightOutOfRange`, grip misses) as normal inspectable rows.
- **Total deterministic ordering:** bound search step sizes and candidate fan-out, and terminate every sort in a complete deterministic identity key across all part slots, frame size, and active joint values.
- **No nulls and `delta` discipline:** represent variant-dependent fields with `status`-tagged Rust enums rather than `null`, and reserve `delta` strictly for positions relative to a reference (`brp_angle_delta_deg`, `grip_delta_mm`), never for misses or differences (`grip_miss_mm`).

## One-off Investigations

When no existing test or CLI command answers a question about geometry, a frame chart, or fitting, compute the answer with the real code through a temporary unit test in the crate (or `v1` Go package, for `v1` chart-basis questions via [internal/catalog/basis_search_test.go](internal/catalog/basis_search_test.go)) that owns the data, and delete the temporary test when done. Never restate physical formulas in ad-hoc scripts.

## Rider Fit

Matt's confirmed fit facts and settled measurement rulings are in [docs/RIDER_FIT.md](docs/RIDER_FIT.md). Read it before asking him about his fit, and treat what it records as established.

## Testing

Follow [docs/TESTING.md](docs/TESTING.md) when writing, changing, or fixing a test.

## Output Formatting

Lead any readout of figures with its conclusion in plain English, and say what each figure means: Matt can't act on a bare list of numbers.

## Documentation

Put Markdown files in `docs/` (or a Rust crate's `docs/`), except files like `AGENTS.md` and `README.md`.

Use bullet lists (`- **Label:** ...`), never Markdown tables, in checked-in Markdown files: Matt reads repository docs and diffs as raw text. Markdown tables are fine in chat replies and rendered artifacts.
