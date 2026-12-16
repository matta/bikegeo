# Web Architecture: Go JSON/SVG API + Separate Vite/React SPA

Move `bikegeo`'s browser workbench from stateless HTML `GET` forms over flat dotted URLs to a **Go JSON/SVG API paired with a separate Vite + React + TypeScript SPA**, staged to start right after Phase 6b settles the query and readout schemas (see [turn01.md](turn01.md) and [turn04.md](turn04.md)). Matt agrees with the direction. Delete today's pages and the flat URL format first, before the rest of Phase 6a builds more on them; there is no browser UI until the React app starts (see [turn05.md](turn05.md)).

The flat-URL + no-JS HTML form contract worked when queries were ~15 scalar inputs. With Phase 6a's relational clauses, multi-sag-per-fork maps, and query-defined parts, maintaining HTML 1.0 form round-tripping has become the primary driver of accidental complexity in `internal/document` and `internal/web`, and will hit a scaling wall in Phase 8.

## 1. Architecture & Responsibility Split

Keep one physical, analytical, and visual source of truth in Go, and treat the React app strictly as a query editor and JSON/SVG viewer.

- **Unified CLI and HTTP JSON contract:** `POST /api/compare`, `POST /api/bike`, and `POST /api/coverage` accept the same query documents, as JSON, and return the same JSON readouts as `bikegeo compare`, `bikegeo bike`, and `bikegeo coverage`, returning `400` with a structured error object (`{"errors": [{path, message}]}`) on invalid input.
  - Requests go through `document.ReadJSON` + `document.Decode` (using `json.Number` so integers stay distinct from floats and `null` is rejected), while `Optional[T]` implements `IsZero` and `MarshalJSON` under Go's `omitzero` tags so set and unset fields round-trip as null-free JSON (see [turn03.md](turn03.md)).
  - Whatever a page shows must be in the readout: `bikegeo bike` still needs `/bike`'s published-chart comparison and Phase 8's static workshop figures, and `compare` rows need a `bike_query` object (like `coverage`) so row inspection keeps `BikeForRow` logic out of TypeScript (see [turn03.md](turn03.md)).
- **Metadata & catalog endpoint:** `GET /api/catalog` serves catalog parts, column definitions (types, units, allowed values, nullability), starting queries, and saved scenarios from disk so the UI renders controls dynamically without duplicating domain tables.
- **Go-owned SVG rendering:** Keep diagram generation in Go (today's `internal/web/diagram.go`, moved to its own package, then Phase 9's `Scene`/`Plot` and 4-tier label solver), served via `/api/diagram` (or embedded in build responses) with `data-*` attributes for client hover and selection highlights. CLI `--svg` and the browser render bit-for-bit identical geometry.
- **Separate Go API and Vite UI servers (no `go:embed`):** Keep `bikegeo serve` as a fast-building pure-Go localhost API server and run the Vite + React server separately, proxying `/api/*` to Go (same-origin, instant Vite HMR, `Content-Type: application/json` enforcement with no permissive CORS, and zero generated JS bundles in git; see [turn04.md](turn04.md)).
- **Generated TypeScript contract:** Generate TypeScript types under `go generate` (checked by `make pre-commit`) from Go query structs and exported per-variant readout wire structs, producing native TypeScript `status`-discriminated unions (see [turn03.md](turn03.md) and [turn04.md](turn04.md)).
- **The HTTP contract is the seam for a Rust port:** the browser sees only JSON and SVG, so a Rust server that answers the same requests can replace the Go one without touching the React app.
  - Test the API with recorded request and response files rather than Go-only assertions, so the same files can check either server. Their queries must not produce tied rows, which the engine shuffles.
  - Do nothing else for Rust now. [DESIGN.md](../DESIGN.md)'s Goal rules out exploring other languages, and only Matt changes that.

## 2. What Retires & What Stays

- **Retires server-side form-state choreography:** Delete `form_fields.go`, `sag_inputs.go`, partial-decode error salvaging (`decodeBikePage`), synthetic `Invalid:` `<option>` hacks, `ResetURL`/`ClearTargetsURL`/`ApplyURL` string cloning, hidden-input preservation workarounds, parallel `*View` structs in `internal/web`, `html/template` files, and `goquery` DOM-scraping tests.
- **Retires dotted query strings everywhere, the CLI included:** delete `dotted.go` and the blank-input handling in `document.go`. The CLI takes TOML or JSON, from a file or stdin, and `coverage` reports `bike_query` as a JSON object that `bikegeo bike` accepts. Most of `internal/document` stays, because strict decoding, `Optional`, `--help`, and `--example` don't depend on URLs.
- **Relaxes flat-URL schema constraints in `internal/document`:** Generalize `document.{Decode,Write,Fields}` to support slices and maps of structs and quoted map keys containing `.`, and drop URL-era scalar-to-list coercion; empty list clauses continue to mean unset under the serialization rubric below (see [turn03.md](turn03.md)).
- **Keeps TOML on disk:** Catalog files, surveys, starting queries, and Phase 7 saved scenarios stay strict human-editable TOML files under `data/`.
- **Keeps bookmarkable browser state:** Saved scenarios link as `?scenario=<id>`; an ad-hoc query lives after the `#` in the page's URL as the same JSON document the API takes. Browsers never send that part to the server, so back, reload, and separate tabs work without making the URL a second request format.

## 3. Staging on the Roadmap

Decide the direction now—right before Phase 6a slice 1 adds `/compare`'s form-rejection fence and hidden inputs—without interrupting Phase 6a's query-engine work.

- **First — Governance & plan update:** Update [DESIGN.md](../DESIGN.md) (§0–1), [TAKE_FROM_V2.md](../TAKE_FROM_V2.md) (§1, §2.6, Phase 8), [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md) (removing page rejection fences and URL-only schema rules), and root [AGENTS.md](../../AGENTS.md) (replacing "HTMX & Web UI Discipline" and recording the serialization rubric via [UPDATING_AGENTS.md](../UPDATING_AGENTS.md)) before deleting the pages those documents still require.
- **Next, delete the pages:** remove `/bike`, `/compare`, `bikegeo serve`, their templates and tests, and `goquery`. `serve` returns with the API. No interim text-box pages (see [turn05.md](turn05.md)).
  - Keep the diagram: move it to its own package and add `bikegeo bike --svg`, so there is still a picture to look at.
  - Name the last commit that has the pages in the Phase 8 plan, with the list of facts only the pages show, so the React app can recover them.
  - Replace the `/bike` page benchmark with one in `internal/query`, because Phase 6a's 100 ms target is measured there today.
- **Then, before the rest of Phase 6a slice 1:**
  - Upgrade `internal/document` for null-free JSON read/write (`Optional[T]` `omitzero`, `ReadJSON` with `json.Number`, struct-slice/map support in `Decode`/`Write`/`Fields`, and removal of scalar-to-list coercion and dot-key bans) so `coverage` can emit `bike_query` as a `query.Bike` JSON object and the CLI accepts TOML or JSON files/stdin.
  - Delete `dotted.go`, blank-input handling, and `document.FieldError`'s `Raw` text, which only the pages show, and migrate the dotted-string tests that remain outside `internal/web` (see [turn03.md](turn03.md)).
- **Page work that leaves Phase 6a:** slice 1's rejection check and hidden sort order, slice 4's blank-box rule, and slice 7's function deriving `/bike`'s alternatives from its form. Slice 2 deletes `bikegeo bike`'s `builds` list instead of rebuilding it (see [turn06.md](turn06.md)).
  - Delete `settings.fork_options` in the same slice, since it only chooses which forks that list tries.
  - Move the frame-decision and coverage checks that read the list to `compare`'s setups before deleting it.
- **During Phase 6a–6b:** Shape new query clauses (such as Slice 3's multi-sag per fork, modeled as records or sub-tables rather than bare `map[string][]float64`) under the data rubric below; in Phase 6b, express `status`-tagged readouts as exported per-variant Go wire structs alongside `IncompatiblePair` and unified miss/unit naming.
- **Right after Phase 6b, before Phase 7:** Expose the thin Go HTTP JSON/SVG router over the settled query, incompatibility, and readout schemas, add recorded request/response tests, and add TypeScript type generation. Start the Vite + React app here with a comparison table, one bike's readout, and its diagram.
- **Phase 8:** Grow that app into the unified `/workbench` UI, proxying `/api` to `bikegeo serve` (with a one-command `Makefile` launcher), reusing `v2`'s `workbench.css` design tokens.

## 4. Guardrails Against Split-Brain & Toolchain Bloat

Moving to React trades pure-Go zero-build simplicity for UI scalability; four rules keep the new costs bounded (see [turn01.md](turn01.md)):

- **Zero domain logic in TypeScript:** Never compute geometry, fit tolerances, joint-margin warnings, compatibility checks, or client-side filtering/sorting over partial rows in the browser; every derived figure comes from the Go API.
- **Minimal frontend dependencies:** Stick to React + TypeScript + Vite + plain CSS with a committed lockfile—no state-management frameworks, no SSR framework, no heavy component libraries.
- **Fast Go inner loop:** `go test ./...` tests the JSON API directly in ~3 seconds without invoking Node; frontend typecheck, Vitest, and Vite build run only when frontend files change or on release/UI verification.
- **Go build and CLI stay Node-free:** Never embed the Vite app into the Go binary; `go build`, `go test ./...`, and every CLI command need only Go, and git stays free of built JS bundles (see [turn04.md](turn04.md)).

The closest alternative keeps the UI in Go, with [Datastar](https://data-star.dev) sending the page's state as JSON and Go returning HTML. Choose it instead if avoiding Node and TypeScript matters more than a proven UI library and a UI that survives a Rust port. [turn02.md](turn02.md) compares them.

## 5. Cross-Language Data & API Design Rubric

Every structured encoding in `bikegeo`—**program inputs (queries and API requests), on-disk data formats (`data/*.toml`), and program outputs (CLI and API JSON readouts and error responses)**—follows one TypeScript- and JSON/TOML-first rubric backed by `proto3`-style static-schema discipline (see [turn03.md](turn03.md) and [turn04.md](turn04.md)):

- **Objects & `snake_case` naming:** Every file, request, response, and error payload root is a key-value object/table (e.g., `{"rows": [...]}`, `{"errors": [...]}`—never a bare array or primitive). Use identical `snake_case` field names across TOML files, JSON payloads, Go tags, error paths, and TypeScript types without `camelCase` translation layers.
- **Presence, omission, and zero-null discipline:** Never emit `null` on the wire and reject `null` literals on input; omit unset optional fields (`field?: T` in TypeScript). Treat empty collections (`[]`, `{}`) and omitted keys as semantically identical (readouts may emit `[]` for convenient UI iteration, never `null`; decoders accept either). Where `0`, `""`, or `false` is a meaningful domain value, use explicit optional presence (`document.Optional[T]` with `omitzero` / `proto3` `optional`) rather than overloading zero to mean unset.
- **Variants & polymorphism (two JS-ergonomic patterns, zero untagged unions):** Ban untagged structural unions (`10` vs. `[10, 20]`, `"auto"` vs. `42`) everywhere, and choose by whether variants share fields:
  - *Flat discriminated objects (shared-field records, catalog items, and readouts):* Use an explicit closed string discriminator (`kind` for structural/catalog types like `"rigid" | "linkage"`, `status` for evaluation outcomes like `"reached" | "rear_limit"`), enabling native TypeScript `switch (row.status)` narrowing and flat TOML tables. Express multi-status readouts in Go as exported per-variant wire structs so illegal field combinations stay unrepresentable and TypeScript codegen emits narrowed discriminated unions.
  - *Mutually exclusive named fields ("pick one criterion" inputs with no shared fields):* Use flat optional sub-objects on the parent (`{"xy": {...}}` vs. `{"polar": {...}}`, matching `protojson` `oneof`) and validate that at most one is set; represent payload-less modes as closed string enums rather than empty `{}` wrappers.
- **Safe scalars & closed string enums:** Keep numeric integers within IEEE 754 safe bounds (`±(2^53 − 1)`, preferring 32-bit bounds; 64-bit IDs/hashes as strings) and reject fractional numbers on integer fields. Allow only finite floats (omit `min` or `max` on bounds objects for unbounded ends; normalize `-0.0` to `0`). Encode enums as lowercase `snake_case` strings validated against a closed set, and quote dates/timestamps (RFC 3339 / ISO-8601) and ambiguous YAML/TOML tokens as strings.
- **Homogeneous arrays & simple string-keyed maps:** Encode every list field as an array (`filter = ["..."]`, never scalar-to-list shorthand) whose elements share one static type (which may be a `kind`/`status`-discriminated object). Use UTF-8 string map keys (preferring ASCII `[a-z0-9_-]`), and prefer an array of named objects (`[{"fork": "sid_d1_110", "sag_pct": 15}]`) or a map to a named struct (`{"sid_d1_110": {"sag_pct": [15, 20]}}`) over bare nested collections (`map<string, number[]>`, `number[][]`).
