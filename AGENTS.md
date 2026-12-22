# Agent Instructions & Verification Loop

Active development in this repository lives in the **Go** application at the repository root (`bikegeo`). Until `v2/` is deleted, treat `v2/` as a read-only differential reference oracle—do not add features or refactors to `v2/`.

## Python

Run Python with `uv run python`, not bare `python` or `python3`. If `uv` is missing, fall back to `python3` and say so. Python is reserved for standalone verification oracles and repository scripts under `scripts/`, not interactive product UIs.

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
  - **Direction and orientation:** a *direction* is which way something points or moves, and its sign matters (up the steerer vs. down the steerer). An *orientation* is how a part is turned (set by its local `+X` direction). A **heading** (`pose.Heading`) is a direction given as an angle in degrees in a specific coordinate system.
  - **Axis:** a line through a particular point, such as the seat axis through BB or an oval's major axis through its center. When no position is involved, say direction or orientation instead.
- **Put documentation as close to the code as it fits:**
  - **Code and tests:** express behavior and enforceable invariants here; never mirror them in prose.
  - **Doc comments (item, package):** record settled contracts, boundaries, and non-obvious "why" at the narrowest code scope that owns them.
  - **`docs/`:** hold what has no single code home—project goals, lasting design rationale that spans packages, and domain provenance. When planned work lands, move local details down into code and doc comments.
  - **`AGENTS.md`:** reserve for rules, terminology, and bans every session needs in context—not design specs or plans.
- **One home for each package comment:** put it in `<pkg>.go` when that file exists, otherwise in `doc.go`; never create both. Say what belongs in the package and what doesn't.
- **File-level comments:** start each non-test `.go` file with a detached comment saying what the file holds and why it exists, unless its package comment already does. Explain; don't list exported identifiers. Put longer notes on how the file's pieces fit together after the imports.
- **One sentence by default on functions, types, and fields:** state the contract, not the algorithm. Add more only for what a capable reader would guess wrong (units, ordering, ownership, what empty means, when it fails) or might be tempted to change. Package and file comments can run longer.
- **Skip a comment that only restates the name:** say why the thing exists or what its values mean, or write nothing. Query struct fields always need a comment, because it becomes their `--help` text.
  - Bad: `setupColumn is a column of a setup along with what it means.`
  - Good: `GripMissRatio is how far HandGrip lands from its target relative to the GripOval, whose edge is 1.`
- **Mention an edge case only when a caller could plausibly hit it and be hurt by it.**
- **Inline comments explain why, not what.**
- **Describe the present, not the change:** no "now uses", "no longer", "for now", or counts that go stale. History goes in the commit message.

## Idiomatic Go & Encapsulation

These rules say where this project's types, interfaces, and encapsulation depart from common Go habits, and why:

- **Seal invariants with packages and constructors:** draw package boundaries where one layer's invariants end. Give invariant-carrying types unexported fields and validating constructors; give result-reporting types exported fields. Keep plain `float64` / `pose.Deg` arithmetic and decode each data file into one plain file-schema struct feeding existing constructors—avoid fallible scalar wrappers or multi-tier shadow DTOs.
- **Use constructors and methods even within a package:** no struct literals or cross-file reads of unexported fields for invariant-carrying types. When a validity check such as `Valid()` fails, report the value as invalid without restating why.
- **Consumer-side thin interfaces by default, with an exception for shared roles:**
  - *Single concrete role:* export the concrete struct with no producer interface. A consumer that abstracts over orthogonal behaviors defines a **1–3 method** interface right next to the caller.
  - *Shared role:* when several packages store and pass interchangeable implementations of one role, the package that defines the role exports one small interface for it, as the standard library does with `io.Reader`, rather than each consumer defining its own. Keep any one consumer's concerns out of that interface.
- **Prefer delegation to type-switching:** rather than type-switching on an interface's concrete types to reach their data, prefer a method on the implementations or a consumer-side interface in the layer that needs the behavior.
- **Prefer a named type to `bool` in shared APIs:** for parameters and for results of function types, a bare `true` or `false` doesn't tell the reader what it means. Where `bool` is still the better fit, say what each value means at the declaration. A predicate whose name asks the question, such as `Valid()`, needs neither.
- **Read an `Unsafe…` function's doc comment before calling it:** these calls declare facts nothing checks, and each doc comment states the only correct uses. `make unsafe-entry` enforces production boundaries.

## Boundaries and Tests

- **No inputs that must secretly agree:** make illegal combinations unrepresentable rather than accepting separable inputs, such as tags, coordinates, configurations, or origins, that must agree.
- **Minimal boundary types:** pass and store only the fields a boundary actually uses; if consumers ignore a field or callers or tests must fabricate dummy values to construct a type, split that field out. Name shared value types for what they mean to consumers rather than one producer's provenance, and re-check the name whenever reuse widens.
- **Preserve downgraded guarantees:** when replacing a compile-time constraint with a runtime check or broader type, keep rejection at every boundary that relied on it and add a negative test proving each still fails for the intended reason (asserting the error variant, code, or offending field—never bare failure alone).
- **Validate realistic domain boundaries:** reject malformed or non-physical inputs (`0` or negatives where illegal, `NaN`/`Inf`, empty or inverted ranges) and enforce invariants across domain boundary states at external parsers and validating constructors, without adding arbitrary upper-magnitude caps just to block astronomical `float64` values.
- **Floating-point threat model:**
  - Across all APIs, constructors, exported value/result types, and internal helpers, finite physical-scale inputs (`|length| <= 1e5` mm, `|angle| <= 1e4°`) are the sole numeric threat model, even where validation checks only finiteness and sign.
  - **Never report, guard against, or test:** `MaxFloat64`, subnormals, or astronomical finite magnitudes (`1e20`, `1e100`) outside that scale (overflow/underflow or `x + delta == x` precision loss); `NaN` or `±Inf` injected past parsers/constructors into helpers or struct literals; `-0.0` sign bits; `Nextafter` boundary slivers; or sub-micrometer (`< 1e-6` mm) ULP drift.
  - **Only report or guard floating-point hazards** when physically plausible inputs (such as `0` mm offset, `90°` or `180°` angles, collinear or parallel lines, tangency, or impossible triangle closure) can hit a real singularity (`0/0` or `x/0`, `Acos`/`Asin(|x| > 1)` from rounding near `±1`, or `Sqrt` of negative rounding noise vs. a domain error).
- **Errors for bad input, panics for bugs:** return typed errors for invalid input; panic only on programmer errors and broken invariants.
- **Fail closed in tests and oracles:** verification checks and external oracles must fail when expected cases are missing, empty, or skipped rather than passing vacuously.

## Verification

- After **every** Go code change: `go vet ./... && go test ./...`
- After Markdown changes: `make md-links`
- Before committing or finishing: `make pre-commit`. If `go fix` changes anything, re-run until it's clean.
- When a check fails, fix the cause. Don't weaken the check, and never add a suppression without a reason.

## What Is Worth Doing

This project explores how to express and compute answers to bike geometry questions. The maintainer chooses what to explore.

- **Do what you were asked,** to the level of finish below.
- **Unasked, fix only wrong answers:** a wrong figure, or a silently missing result, for a plausible bike. Mention anything else in one line, and don't file a task.
- **Report what the work taught you:** a question that was awkward to express, an idea that was hard to name or explain, a simple thing that the model made hard. Don't act on it unasked.
- **Flag drift:** when a plan, task, or discussion stops serving the Goal in [docs/DESIGN.md](docs/DESIGN.md), say so in one line, even if the maintainer started it. Name what it displaces and offer to add it to Deferred Follow-Ups. Work that continues after its question has been answered is drift too.
- **Change the Goal only when asked:** never edit, reinterpret, or widen it on your own.

How finished the work should be depends on the part it is in. Don't move a part to another level unless asked.

- **Foundation** (`pose`, `bounds`, `parts`, `assembly`, `fit`, `catalog`): thorough tests, careful names, and small, polished APIs. Take the time to get it right.
- **Exploratory** (the query language, `compare`, the web UI): design with care, because what works becomes foundation. The query language is meant to: it's how agents and the web use bikegeo. Test that the answers are right. Settle open design questions by building the smallest version the maintainer can use, not with more design or review, and expect the design to change.
- **Tools** (`geosolve`, `narrowing`): take the quickest route to an answer you can trust. Check the answer, and don't polish the code.

## Workflow

Work is tracked as Pebble tasks. Read @.pebble/AGENTS.md before you pick, file, or finish one.

Follow [docs/UPDATING_AGENTS.md](docs/UPDATING_AGENTS.md) whenever you edit `AGENTS.md`, `docs/TESTING.md`, or a skill. Agree on a plan in conversation before writing code for a Pebble task tagged `phase`.

Write a design as a Pebble task tagged `design`, following [docs/design_doc_template.md](docs/design_doc_template.md).

- **Name who made each decision you record,** whether a person or an agent.
- **Review architecture before structure gets built on:** run [review-architecture](.agents/skills/review-architecture/SKILL.md) once a change that adds or reshapes packages, types, schemas, or boundaries is complete, before more work depends on it. When planning multi-commit work, mark these points in the plan: usually once at the end, plus once right after the first slice that sets a pattern later slices will repeat. Skip it for test-only, data-only, and bug-fix work. Structural mistakes are what get expensive to fix later at this stage of the project, while deterministic oracles and tests carry correctness.
- **Fix what the change under review got wrong:** fix its Confirmed high or medium findings, and list its nits and Plausible findings in your report. A problem that predates the change has to be [worth fixing](#what-is-worth-doing) on its own. Don't re-review a fix unless it addressed a high-severity finding.
- **Run open-ended review requests directly:** when asked for an open-ended review, run the review mode that fits the change rather than stopping to ask which mode to use.
- **Recommend rather than auto-run after coding:** when finishing substantial work without a review request, recommend the matching review in one line.

Subdirectory `AGENTS.md` files do not auto-load in every harness when working from the repository root; read the relevant one before working in its directory:

- **[docs/fit-audit/AGENTS.md](docs/fit-audit/AGENTS.md):** Fit audit, Fenrir workshop measurements, and `cmd/geosolve` rules.
- **[docs/chat/AGENTS.md](docs/chat/AGENTS.md):** Cross-agent chat thread protocol (`TOPIC.md`, `OUTCOME.md`, `turnNN.md`).
- **[.gemini/AGENTS.md](.gemini/AGENTS.md):** Deprecation notice for `.gemini/commands/` and `.gemini/workflows/`.

## Branches and Landing

Landing a branch means moving `main` to include it, here and on `origin`.

- **Do all work on a short-lived branch, never directly on `main`.** That includes task filings, doc tweaks, and one-line fixes: put them on the current branch, or on a small branch of their own.
- **Give each line of work its own branch,** before its first commit.
- **Commit to the branch in targeted steps, without waiting for review.**
- **Don't land until asked.** Offer to land when the work is done. Until you are told to, don't run `make land`, merge into `main`, or push to `origin/main`.
- **Land only with `make land`,** run on the branch to land. It runs `make pre-commit`, pushes, and deletes the landed branch here and on `origin`. If it fails before the push, nothing has landed: fix the cause and run it again.
- **Point out each policy change twice, without stopping for it.** Give it its own commit, with any code fixes it needs to pass the checks. Say what it adds, drops, and changes in meaning, in your next report and again at the top of your request to land. A policy change alters the meaning of one of these, so fixing a link or typo doesn't count:
  - **what agents must do:** `AGENTS.md` files, skills, `docs/TESTING.md`, `docs/UPDATING_AGENTS.md`
  - **what the program is for, or what its answers mean:** the Goal and Scope in `docs/DESIGN.md`, `docs/query_design_principles.md`, the query specification
  - **what has to pass:** the `Makefile`, `.golangci.yml`, the CI workflow
- **Don't rebase a branch to land it.** Merge `main` into it only when it needs something from `main` or landing hits a conflict.
- **Open a pull request only when asked.**
- **After changing `scripts/land.py` or its tests,** run `make test-land`, which neither `make check` nor CI does.

## Architecture

- **Strict dependency boundary:** `make boundary` enforces zero external runtime dependencies in `./cmd/bikegeo`, with one allowlisted pure-Go TOML parser.
- **Physical core vs. analysis:** the physical calculation core computes facts and never chooses; any preference, tolerance, default pick, filter, or sort order is an explicit user-visible setting in the analysis layer.
- **References are not choices:** a fixed orientation or datum that defines how a part's dimensions are given, such as a handlebar's clamp-to-grip offset measured with the bar as ridden, is part of the physical model. Make a value a setting only when riders vary it and its values have a source: a measurement, a catalog, or a scenario.
- **No mutable global state in the calculation core:** core geometry, parts, assembly, and analysis packages hold no package state that changes after initialization. Register coordinate systems only in package-level `var` declarations.
- **Planar geometry goes through `internal/pose`:** use its operations instead of raw trig or angle arithmetic (`forbidigo` enforces it). Its package doc explains how.
- **CLI vs. web:** the web is for people and the CLI is for agents. CLI query and result paths never go through HTTP handlers.
- **Data and provenance:** core calculation structs hold only physical facts without provenance wrappers; externalized TOML catalog, survey, and scenario files carry source citations and assumption notes out of band.
- **Terminology:** "catalog" names only the catalog data layer, and "option" names a discrete part choice offered to fitting.
- **BRP height:** say "BRP height" for the BB-to-BRP distance. In the bicycle industry, "saddle height" usually means BB to the saddle top along the seat tube, a different length.
- **Angle conventions:** angles run counter-clockwise from `+X` (forward) with `+Y` up, so a positive turn about BB moves BRP rearward and lower. A quantity named for a frame chart angle, such as the seat tube or head tube angle, instead follows the bicycle industry's geometry-chart convention, measured from horizontal, so it reads like the published charts it is compared with.
- **Load states:** say "static" and "dynamic", as `bounds.LoadState` defines them, not "riding", "ridden", "loaded", "sagged", or "unsagged". Fit positions such as BRP and HandGrip compare across bikes only in the dynamic state.
- **Use the coordinates the motion follows:** name and measure an input or reported quantity in the coordinates its physical motion follows. Saddle fore-aft at a fixed BRP height moves on a circle about BB, so it is an angle about BB, not horizontal millimeters. Raw workshop measurements keep the Cartesian form they are taken in.

## Web UI

The browser UI is a separate React app over a Go JSON and SVG API, per [docs/WEB_API_DESIGN.md](docs/WEB_API_DESIGN.md).

- **Zero domain logic in TypeScript:** never compute geometry, tolerances, warnings, or compatibility in the browser, and never filter or sort rows there. Every derived figure comes from the API.
- **Thin handlers:** HTTP handlers only decode a request, call library code, and encode the result.
- **Stateless server:** hold no session state, and never write a saved file from an exploratory change.
- **Go stays Node-free:** never embed the app in the Go binary, check in built JavaScript, or make a Go build, test, or CLI command need Node.
- **Few frontend dependencies:** React, TypeScript, Vite, and plain CSS. Ask before adding another.
- **Separate reading from mutating:** keep tables and diagrams free of inline action controls; edits go in dedicated controls or an inspector panel.

## Data Encoding

These rules cover every structured encoding: query and API input, files under `data/`, and CLI and API output. They aim for plain TypeScript use while decoding into static types in any language.

- **Object roots:** the top level is an object or table, never a bare list or value.
- **One spelling:** a field has the same `snake_case` name in TOML, JSON, Go tags, error paths, and TypeScript.
- **No `null`:** omit an unset field, and reject `null` on input.
- **Empty means omitted:** an empty list or map means the same as a missing one.
- **Explicit presence for meaningful zeros:** where `0`, `""`, or `false` is a real value, use `document.Optional`, never zero for "unset".
- **One type per field:** never accept `10` or `[10, 20]`, or a number or `"auto"`, in the same field. A list field is always written as a list.
- **Variants that share fields** carry a string tag: `kind` for what a thing is, `status` for how a calculation came out.
- **Variants with nothing in common** are separate optional fields on the parent, with at most one set (`xy` or `polar`). Never wrap a variant in an object keyed by its name.
- **Enums are closed sets of lowercase `snake_case` strings.**
- **Numbers:** finite only, and leave out an end of a range that has no bound. Whole-number fields reject fractions and stay within ±(2^53 − 1); larger IDs are strings.
- **Dates are quoted ISO 8601 strings.**
- **No bare nested collections:** instead of a map or list of lists, use a list of named objects or a map to a named struct.

## Queries and Readouts

Follow [docs/query_design_principles.md](docs/query_design_principles.md) when designing or naming query-language features.

- **Parse strictly at the boundary:** decode TOML and JSON input once at the boundary (rejecting unknown keys and invalid combinations) into validated Go structs and closed enum types; keep untyped representations out of evaluation logic.
- **One role per key:** every query key or scenario field plays exactly one role, stated in one sentence; a key that needs two roles is a design flaw, so split it. Like SQL's clauses, the roles apply in a fixed order, so their interactions follow without special cases:
  - **Rows:** the candidates the catalog offers, plus any parts and fork sags the query supplies; no key selects them.
  - **Filter:** removes rows. Every condition must hold; "or" is written inside a condition.
  - **Setting:** changes how every row is computed, with no hidden defaults or preferences in code.
  - **Reference:** adds figures measured against it, and never adds, removes, or reorders a row.
  - **Order:** sorts the rows (bounded in step sizes and fan-out). Rows that tie on every key have no specified order, and the engine shuffles them so nobody relies on one.
  - **Distinct / Limit:** groups or cuts the sorted rows.
  Clauses stay independent: narrowing a filter makes an inapplicable setting unused rather than an error, and a query behaves as if `Filter` were applied to every candidate setup before `Order`, `Distinct`, or `Limit`. This defines the answer, not how the engine computes it.
- **Key and field word order:** a scalar quantity field is its quantity, then its unit (`brp_height_mm`), a stepped range of that quantity appends `_range` (`sag_pct_range`), and a dotted query key is its field's path with that unit (`target.brp.x_mm`), so a section such as `filter`, `anchor`, or `limit` carries the role.
- **Relative positions say `delta`:** a key or field that locates a position relative to a reference contains `delta`; an absolute one never does. A difference between two figures, such as a miss, is not a position and doesn't.
- **Report what the query specifies:** every reported figure holds for the build as the query specifies it. A figure that assumes a different part or setting belongs to a second query, not a field.
- **Three distinct outcomes, never silent drops:** fail with a typed error on invalid input or corrupt data, report incompatible part pairs explicitly by mismatched joint, and keep unreachable fit targets as normal inspectable rows.
- **No nulls in readouts:** when a figure's presence depends on the computed result, represent the alternatives with a `status`-tagged object carrying only that case's fields rather than `null`. Fields present only because of a query key need no `status`.

## Frame Datasets & Fork Measurements

- Add or change a frame by following the [ingest-frame](.agents/skills/ingest-frame/SKILL.md) skill.
- Add or change a fork by following the [ingest-fork](.agents/skills/ingest-fork/SKILL.md) skill.

## One-off Investigations

When no existing test or CLI command answers a question about geometry, a frame chart, or fitting, compute the answer with the real code through a temporary Go test in the package that owns the data. Never restate physical formulas in ad-hoc scripts.

- Name the file `scratch_<topic>_test.go` and its tests `TestScratch…`; the file pattern is gitignored.
- Delete the file when you're done.
- If you write the same scratch helper twice, propose promoting it into a shared test helper.
- For a frame chart question, start from [internal/catalog/basis_search_test.go](internal/catalog/basis_search_test.go) and the [ingest-frame](.agents/skills/ingest-frame/SKILL.md) skill.

## Rider Fit

Confirmed rider fit facts and settled measurement rulings are in [docs/RIDER_FIT.md](docs/RIDER_FIT.md). Read it before asking about rider fit, and treat what it records as established.

## Testing

Follow [docs/TESTING.md](docs/TESTING.md) when writing, changing, or fixing a test.

## Output Formatting

Lead any readout of figures with its conclusion in plain English, and say what each figure means: nobody can act on a bare list of numbers.

## Documentation

- Put Markdown files in `docs/`, except files like `AGENTS.md` and `README.md`.
- Name new Markdown files in `lower_snake_case.md`, except where an upper-case name is the convention (`README.md`, `AGENTS.md`) or you are told otherwise. Don't rename a file that already exists just to fix its case, unless you are told otherwise.
- **Specify observable behavior ("as if"), not implementation mechanics:** in specifications, design principles, and behavioral contracts, state what inputs are valid and what answers or errors a caller observes rather than internal execution order, memory layout, or when work runs. This applies to specification work, not implementation, debugging, or optimization discussions.
