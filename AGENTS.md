# Agent Instructions & Verification Loop

This repository holds `bikegeo`: the zero-dependency **Go** reference application (`v1`, at the repository root) and the **Rust** `v2/` workspace.

## Python

Run Python with `uv run python`, not bare `python` or `python3`. If `uv` is missing, fall back to `python3` and say so.

## Commit Messages

Write plain-language subjects (for example `Fix fork sag validation`). Conventional Commits prefixes (`feat:`, `fix(web):`, `chore!:`, ...) are banned.

## Naming & Comments

- **Define semantics first:** before proposing names for a non-obvious concept, state in plain English what it is and does, and discuss conversationally before locking in names.
- **Use real English and domain meanings:** never repurpose an existing word with a non-standard meaning (for example, calling discrete part options "stock" in cycling).
- **Don't force one prefix across every layer:** name each role for what it represents, and omit adjectives when plain prose is already clear.
- **Avoid vague or architecture-leaking names:** use generic words only in their natural role, and keep incidental implementation choices out of names.
- **Match part of speech to role:** functions are accurate verbs; URL query keys, state keys, and data fields are nouns (never verb+noun commands like `try_bars`).
- **Use descriptive names in math too:** no single-letter placeholders or cryptic abbreviations, in code or in prose.
- **Explain rationale in plain English, never cite `Q#` or `Slice #`:** code comments and docstrings should state physical or engineering reasons directly so a file is readable in isolation without cross-referencing decision logs.
- **Distinguish `direction`, `orientation`, and `axis`:**
  - **Direction and orientation:** a *direction* is which way something points or moves, and its sign matters (up the steerer vs. down the steerer). An *orientation* is how a part is turned (set by its local `+X` direction). A **heading** (`pose.Heading`) is a direction given as an angle in degrees in a specific coordinate system.
  - **Axis:** a line through a particular point, such as the seat axis through BB or an oval's major axis through its center. When no position is involved, say direction or orientation instead.
- **Put documentation as close to the code as it fits:**
  - **Code and tests:** express behavior and enforceable invariants here; never mirror them in prose.
  - **Doc comments (item, module/package, crate):** record settled contracts, boundaries, and non-obvious "why" at the narrowest code scope that owns them.
  - **`docs/`:** hold what has no single code home—project goals, cross-package or cross-crate design rationale, pre-code specs and active plans, and domain provenance. When planned work lands, move local details down into code and doc comments.
  - **`AGENTS.md`:** reserve for rules, terminology, and bans every session needs in context—not design specs or plans.
- **One home for each package comment:** put it in `<pkg>.go` when that file exists, otherwise in `doc.go`; never create both.
- **File-level comments:** start each non-test `.go` file with a detached comment saying what the file holds and why it exists, unless its package comment already does. Explain; don't list exported identifiers. Put longer notes on how the file's pieces fit together after the imports.
- **Rust comments:** follow [docs/COMMENTS.md](docs/COMMENTS.md) when writing comments and doc comments in Rust code.

## Idiomatic Go & Encapsulation

These rules say where this project's types, interfaces, and encapsulation depart from common Go habits, and why:

- **Seal invariants with packages and constructors:** draw package boundaries where one layer's invariants end. Give invariant-carrying types unexported fields and validating constructors; give result-reporting types exported fields.
- **Use constructors and methods even within a package:** no struct literals or cross-file reads of unexported fields. When a validity check such as `Valid()` fails, report the value as invalid without restating why.
- **Consumer-side thin interfaces by default, with an exception for shared roles:**
  - *Single concrete role:* export the concrete struct with no producer interface. A consumer that abstracts over orthogonal behaviors defines a **1–3 method** interface right next to the caller.
  - *Shared role:* when several packages store and pass interchangeable implementations of one role, the package that defines the role exports one small interface for it, as the standard library does with `io.Reader`, rather than each consumer defining its own. Keep any one consumer's concerns out of that interface.
- **Prefer delegation to type-switching:** rather than type-switching on an interface's concrete types to reach their data, prefer a method on the implementations or a consumer-side interface in the layer that needs the behavior.
- **Errors for bad input, panics for bugs:** return typed errors for invalid input; panic only on programmer errors and broken invariants.
- **Read an `Unsafe…` function's doc comment before calling it:** these calls declare facts nothing checks, and each doc comment states the only correct uses.

## Boundaries and Tests

- **No inputs that must secretly agree:** make illegal combinations unrepresentable rather than accepting separable inputs, such as tags, coordinates, configurations, or origins, that must agree.
- **Minimal boundary types:** pass and store only the fields a boundary actually uses; if consumers ignore a field or callers or tests must fabricate dummy values to construct a type, split that field out. Name shared value types for what they mean to consumers rather than one producer's provenance, and re-check the name whenever reuse widens.
- **Preserve downgraded guarantees:** when replacing a compile-time constraint with a runtime check or broader type, keep rejection at every boundary that relied on it and add a negative test proving each still fails for the intended reason (asserting the error variant, code, or offending field—never bare failure alone).
- **Validate the full exposed domain:** enforce invariants across the entire range an API exposes, including extremes and degenerate inputs, not just nominal cases.
- **Fail closed in tests and oracles:** verification checks and external oracles must fail when expected cases are missing, empty, or skipped rather than passing vacuously.

## Verification

- After **every** code change: `go vet ./... && go test ./...`
- After any change under `v2/`: `make v2-check`.
- Before committing or finishing: `make pre-commit`. If `go fix` changes anything, re-run until it's clean.
- When a check fails, fix the cause. Don't weaken the check, and never add a suppression without a reason.
- Markdown-only changes don't need `make pre-commit`.

## Goal

The Goal in [docs/DESIGN.md](docs/DESIGN.md) decides what work is worth doing.

- **Flag drift:** when a plan, task, or discussion stops serving the Goal, say so in one line, even if Matt started it. Name what it displaces and offer to add it to the roadmap's Deferred Follow-Ups.
- **Change the Goal only on Matt's instruction:** never edit, reinterpret, or widen it on your own.

## Workflow

Follow [docs/UPDATING_AGENTS.md](docs/UPDATING_AGENTS.md) whenever you edit `AGENTS.md`, `docs/TESTING.md`, or a skill. Plan v2 (`v2/`) work with Matt in conversation following [docs/V2_CHARTER.md](docs/V2_CHARTER.md) section 6.

Subdirectory `AGENTS.md` files do not auto-load in every harness when working from the repository root; read the relevant one before working in its directory:

- **[v2/AGENTS.md](v2/AGENTS.md):** Rust conventions for the `v2/` workspace.
- **[docs/fit-audit/AGENTS.md](docs/fit-audit/AGENTS.md):** Fit audit, Fenrir workshop measurements, and `cmd/geosolve` rules.
- **[docs/chat/AGENTS.md](docs/chat/AGENTS.md):** Cross-agent chat thread protocol (`TOPIC.md`, `OUTCOME.md`, `turnNN.md`).
- **[.gemini/AGENTS.md](.gemini/AGENTS.md):** Deprecation notice for `.gemini/commands/` and `.gemini/workflows/`.

## Architecture

- **Zero runtime dependencies (v1):** the Go binary uses only the standard library; `goquery` is for tests only. `make boundary` enforces it.
- **Web (v1):** server-rendered HTML and SVG with no JavaScript, framework, build step, or cookies. All state lives in the URL query: plain `GET` forms, with controls filled from the parsed query.
- **CLI:** the web is for people and the CLI is for agents. `bikegeo compare` and `bikegeo bike` take the same URL query as the web pages, parsed by `internal/query`, and print JSON. The CLI's query and result paths never go through `internal/web`.
- **No mutable global state in the calculation core:** `pose`, `bounds`, `parts`, `assembly`, `scoring`, and `compare` hold no package state that changes after initialization. Register coordinate systems only in package-level `var` declarations.
- **Planar geometry goes through `pose`:** use its operations instead of angle arithmetic or raw trig. Its package doc explains how.
- **Data is Go values (v1):** v1 catalog and measurement data live in Go and are checked by their packages' tests, with no data or persistence files.
- **Terminology:** "catalog" names only the catalog data layer, and "option" names a discrete part choice offered to fitting.
- **BRP height:** new code and designs say "BRP height" for the BB-to-BRP distance. In the bicycle industry, "saddle height" usually means BB to the saddle top along the seat tube, a different length.
- **Angle conventions:** angles run counter-clockwise from +X (forward) with +Y up, so a positive turn about BB moves BRP rearward and lower. A quantity named for a frame chart angle, such as the seat tube or head tube angle, instead follows the bicycle industry's geometry-chart convention, measured from horizontal, so it reads like the published charts it is compared with.
- **Load states:** say "static" and "dynamic", as `bounds.LoadState` defines them, not "riding", "ridden", "loaded", "sagged", or "unsagged". Fit positions such as BRP and HandGrip compare across bikes only in the dynamic state.
- **Model layers (v2):** "layer 1" is parametric definition (parameters to part features), "layer 2" splits into the domain-agnostic `kinematics` crate (planar geometry, links, joints, forward kinematics, with zero bicycle dependencies) and the bike-domain assembly, fit, and reach layer above it in `bikegeo-core` alongside layer 1, and "layer 3" is analysis and optimization. [docs/V2_CHARTER.md](docs/V2_CHARTER.md) section 6 defines them. Layer 2 computes facts and never chooses: any "best", tie-break, default pick, or score is a layer-3 preference the user sets and can see.

## Queries and Readouts

- **One role per key:** every query key plays exactly one role, stated in one sentence; a key that needs two roles is a design flaw, so split it. Like SQL's clauses, the roles apply in a fixed order, so their interactions follow without special cases:
  - **Rows:** the candidates the catalog offers; no key selects them.
  - **Filter:** removes rows. Different filter keys combine with AND, and repeats of one key with OR.
  - **Setting:** changes how every row is computed.
  - **Reference:** adds figures measured against it, and never adds, removes, or reorders a row.
  - **Order:** sorts the rows.
  - **Limit:** cuts the sorted rows.
  Clauses stay independent: narrowing a filter makes an inapplicable setting unused rather than an error, and `Filter` always runs across all candidate setups before `Order` or `Limit` cuts any.
- **Key and field word order:** a flat URL query key is its role prefix (such as `anchor_` or `mark_`), then the quantity, with no unit; structured JSON fields (both inputs and readouts) and readout fields are the quantity, then its unit.
- **Relative positions say `delta`:** a key or field that locates a position relative to a reference in the query contains `delta`; an absolute one never does. A difference between two figures, such as a miss, is not a position and doesn't.
- **Report what the query specifies:** every reported figure holds for the build as the query specifies it. A figure that assumes a different part or setting belongs to a second query, not a field.
- **No nulls in readouts:** when a figure's presence depends on the computed result, model the alternatives as an object whose `status` names its case and that carries only that case's fields. Fields present only because of a query key need no `status`.
- **Use the coordinates the motion follows:** name and measure an input or reported quantity in the coordinates its physical motion follows. Saddle fore-aft at a fixed BRP height moves on a circle about BB, so it is an angle about BB, not horizontal millimeters. Measurements keep the Cartesian form they are taken in.

## One-off investigations

When no existing test or program feature answers a question about geometry, a frame chart, or fitting, compute the answer with the real code, usually through a temporary test in the package or crate that owns the data. Never restate its formulas, in any language.

- In Go, name the file `scratch_<topic>_test.go` and its tests `TestScratch…`; the file pattern is gitignored.
- Delete the file when you're done.
- If you write the same scratch helper twice, propose promoting it into a shared test helper.
- For a frame chart question, start from [internal/catalog/basis_search_test.go](internal/catalog/basis_search_test.go).

## Rider fit

Matt's confirmed fit facts and settled measurement rulings are in [docs/RIDER_FIT.md](docs/RIDER_FIT.md). Read it before asking him about his fit, and treat what it records as established.

## Testing

Follow [docs/TESTING.md](docs/TESTING.md) when writing, changing, or fixing a test.

## Output Formatting

Lead any readout of figures with its conclusion in plain English, and say what each figure means: Matt can't act on a bare list of numbers.

## Documentation

Put Markdown files in `docs/` (or a Rust crate's `docs/`), except files like `AGENTS.md` and `README.md`.

Use bullet lists (`- **Label:** ...`), never Markdown tables, in checked-in Markdown files: Matt reads repository docs and diffs as raw text. Markdown tables are fine in chat replies and rendered artifacts.

## Provisionally Approved Rules

- **Parse at the boundary; strict inputs, tolerant readers:** decode external inputs once at the boundary into validated domain types, rejecting unknown input fields so caller typos never silently drop; keep untyped wire representations out of evaluation logic, and keep consumers tolerant of additive output fields.
- **Keep domain math and selection rules out of clients and views:** clients, notebooks, CLI wrappers, and UI views compose requests and render results without re-implementing geometry, conversions, filtering, or tie-breaking; when a consumer needs a derived figure or visual scene, compute and export it from the engine as data.
- **Distinguish bad inputs, incompatible options, and domain misses:** separate invalid inputs (fail with a structured error), incompatible combinations (exclude from valid builds, but report the mismatch explicitly), and domain misses such as an unreachable target (return as normal, inspectable result variants, never errors or silent drops).
- **Separate physical facts, assumptions, and user settings:** part specs hold only physical facts; keep provenance out of core calculation types, never hide domain assumptions in code fallbacks or file comments where outputs cannot surface them, and pass scenario or policy choices explicitly as query settings.
- **Round-trip every emitted ID and build:** every entity ID or build emitted in a result must be accepted by the corresponding lookup and single-item evaluation endpoints—regardless of whether it was stored or generated—and reproduce the exact figures the row reported.
- **Bound search work and use total sort keys:** bound step sizes and candidate fan-out on search queries so requests cannot trigger unbounded combinatorial work, and terminate every sort in a total deterministic identity key across all varying inputs.
- **Prefer established paradigms, and check each convention's premise:** prefer established engineering paradigms (parametric CAD, kinematic trees, relational query clauses, standard schemas) over bespoke designs so their vocabulary, checklists, and external tools apply—and check the premise of each borrowed convention before importing habits (such as single-solution inverse kinematics or two-valued `NOT` over missing fields) that don't fit the problem.
- **Guard negation over absent or variant-specific fields:** in predicates over optional or variant-specific fields, negating a value comparison must not match records where the field is absent; test presence or variant status explicitly.
