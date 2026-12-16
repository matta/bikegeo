# Web Architecture: Go JSON/SVG API + Embedded React SPA

Move `bikegeo`'s browser workbench from stateless HTML `GET` forms over flat dotted URLs to a **Go JSON/SVG API backed by an embedded React + TypeScript SPA**, staged to land in Phase 8 after Phase 6a and 6b stabilize the query and readout schemas (see [turn01.md](turn01.md)). Matt agrees with the direction. Drop the flat URL format first, before the rest of Phase 6a builds more on it (see [turn02.md](turn02.md)).

The flat-URL + no-JS HTML form contract worked when queries were ~15 scalar inputs. With Phase 6a's relational clauses, multi-sag-per-fork maps, and query-defined parts, maintaining HTML 1.0 form round-tripping has become the primary driver of accidental complexity in `internal/document` and `internal/web`, and will hit a scaling wall in Phase 8.

## 1. Architecture & Responsibility Split

Keep one physical, analytical, and visual source of truth in Go, and treat the React app strictly as a query editor and JSON/SVG viewer.

- **Unified CLI and HTTP JSON contract:** `POST /api/compare`, `POST /api/bike`, and `POST /api/coverage` accept the same query documents, as JSON, and return the same JSON readouts as `bikegeo compare`, `bikegeo bike`, and `bikegeo coverage`, returning `400` with structured `document.Errors` (`[{path, message}]`) on invalid input.
  - Requests go through `document.ReadJSON` + `document.Decode` (using `json.Number` so integers stay distinct from floats and `null` is rejected), while `Optional[T]` implements `IsZero` and `MarshalJSON` under Go's `omitzero` tags so set and unset fields round-trip as null-free JSON (see [turn03.md](turn03.md)).
  - Whatever a page shows must be in the readout: `bikegeo bike` still needs `/bike`'s published-chart comparison and Phase 8's static workshop figures, and `compare` rows need a `bike_query` object (like `coverage`) so row inspection keeps `BikeForRow` logic out of TypeScript (see [turn03.md](turn03.md)).
- **Metadata & catalog endpoint:** `GET /api/catalog` serves catalog parts, column definitions (types, units, allowed values, nullability), starting queries, and saved scenarios from disk so the UI renders controls dynamically without duplicating domain tables.
- **Go-owned SVG rendering:** Keep diagram generation in Go (`internal/web/diagram.go`, then Phase 9's `Scene`/`Plot` and 4-tier label solver), served via `/api/diagram` (or embedded in build responses) with `data-*` attributes for client hover and selection highlights. CLI `--svg` and the browser render bit-for-bit identical geometry.
- **Single-binary delivery:** Build the Vite + React + TypeScript frontend into static assets embedded via `go:embed` so `bikegeo serve` still runs as one self-contained local binary.
- **Generated TypeScript contract:** Generate TypeScript types under `go generate` (checked by `make pre-commit`) from Go query structs and declarative exported readout wire structs—replacing today's unexported `MarshalJSON` readout adapters in Phase 6b (see `T03-1` and [turn03.md](turn03.md)).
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

- **First — Governance & plan update:** Update [DESIGN.md](../DESIGN.md) (§0–1), [TAKE_FROM_V2.md](../TAKE_FROM_V2.md) (§1, §2.6, Phase 8), [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md) (removing page rejection fences and URL-only schema rules), and root [AGENTS.md](../../AGENTS.md) (replacing "HTMX & Web UI Discipline" and recording the serialization rubric via [UPDATING_AGENTS.md](../UPDATING_AGENTS.md)) before landing `POST` pages that would violate current `AGENTS.md` rules.
- **Next, before the rest of Phase 6a slice 1:**
  - Upgrade `internal/document` for null-free JSON read/write (`Optional[T]` `omitzero`, `ReadJSON` with `json.Number`, struct-slice/map support in `Decode`/`Write`/`Fields`, and removal of scalar-to-list coercion and dot-key bans) so `coverage` can emit `bike_query` as a `query.Bike` JSON object and the CLI accepts TOML or JSON files/stdin.
  - Replace the forms on `/bike` and `/compare` with a `<form method="POST">` TOML `<textarea>` above today's results and diagram (with Inspect, Apply, and `/bike` diagram-zoom controls submitting TOML via `POST`), delete `dotted.go` and blank-input handling, and migrate the ~50 dotted-string test sites (see [turn03.md](turn03.md)).
- **During Phase 6a–6b:** Build no HTML-form rejection fences or hidden-input workarounds; shape new query clauses (such as Slice 3's multi-sag per fork, `T03-2`) and Slice 7's separate alternatives query to follow the serialization rubric; in Phase 6b, move readouts to declarative wire structs alongside `IncompatiblePair` and unified miss/unit naming (`T03-1`).
- **End of Phase 6b / Phase 7:** Expose the thin Go HTTP JSON/SVG router over the settled query, incompatibility, and readout schemas, add recorded request/response tests, and add TypeScript type generation.
- **Phase 8:** Build the unified `/workbench` UI in React + TypeScript instead of porting `html/template` + HTMX forms, reusing `v2`'s `workbench.css` design tokens and committing the built bundle to a non-gitignored embed path (root `.gitignore` ignores `dist`).

## 4. Guardrails Against Split-Brain & Toolchain Bloat

Moving to React trades pure-Go zero-build simplicity for UI scalability; four rules keep the new costs bounded (see [turn01.md](turn01.md)):

- **Zero domain logic in TypeScript:** Never compute geometry, fit tolerances, joint-margin warnings, compatibility checks, or client-side filtering/sorting over partial rows in the browser; every derived figure comes from the Go API.
- **Minimal frontend dependencies:** Stick to React + TypeScript + Vite + plain CSS with a committed lockfile—no state-management frameworks, no SSR framework, no heavy component libraries.
- **Fast Go inner loop:** `go test ./...` tests the JSON API directly in ~3 seconds without invoking Node; frontend typecheck, Vitest, and Vite build run only when frontend files change or on release/UI verification.
- **Building needs only Go:** commit the built frontend bundle, as `fielddocs_gen.go` is committed, so `go build` and `go test` work on a machine without Node. A check rebuilds it and fails if the committed copy is stale.

The closest alternative keeps the UI in Go, with [Datastar](https://data-star.dev) sending the page's state as JSON and Go returning HTML. Choose it instead if avoiding Node and TypeScript matters more than a proven UI library and a UI that survives a Rust port. [turn02.md](turn02.md) compares them.

## 5. Cross-Format & Cross-Language Serialization Rubric

All persisted data files, queries, and API payloads stay within the structural intersection of **JSON, TOML, YAML, and `proto3`** across canonical libraries in **Go, Rust (`serde`), JavaScript, and Python** (see [turn02.md](turn02.md) and [turn03.md](turn03.md)):

- **Unset, `null`, zero values, and empty collections:** Never distinguish `null` from omitted fields, and reject `null` literals at decode boundaries. Design records so natural zero (`0`, `""`, `false`, or `UNSPECIFIED = 0`) means unset; where `0` or `false` is meaningful, wrap it in an optional sub-object or use explicit optional scalar presence (`proto3` `optional` / Go `document.Optional[T]` with `omitzero`). Because `proto3` forbids `optional` on `repeated` and `map` fields, empty `[]` or `{}` and omitted collections are identical unless wrapped in an optional sub-object, and Go slices/maps must omit empty (`omitzero`) so `nil` never emits JSON `null`.
- **No nested bare collections (`[][]T` or `map<K, []V>`):** `proto3` forbids nested `repeated` fields and `repeated` or `map` values inside `map<K, V>`. Wrap inner collections in a named object/message, or model keyed lists as a homogeneous array of records (`T03-2`).
- **53-bit safe integer bounds:** Keep numeric integer fields within IEEE 754 safe integer range (`±(2^53 − 1)`, preferring 32-bit bounds); serialize full 64-bit IDs, bitmasks, and high-precision timestamps as strings.
- **Finite floats only:** Prohibit `NaN` and `±Infinity` in externalized payloads (represent unbounded endpoints by omitting optional bound fields) and normalize `-0.0` to `0`.
- **Externally tagged sum types (`{"variant_a": {...}}`):** Never use untagged structural unions (`10` vs `[10, 20]`) or internally tagged objects (`{"type": "a", ...}`); use single-key wrapper objects (`proto3` `oneof` / Rust `serde` default / Go pointer-field structs), giving payload-less variants an empty object `{}` rather than a bare string so Rust `serde`, TOML tables, and `proto3` agree (`T03-1`).
- **Object-only root payloads:** Every top-level document or message is a key-value object/table; wrap top-level lists in a named root field.
- **Homogeneous, non-null arrays:** Array elements share one non-null static schema; represent varying element shapes as an array of externally tagged union objects.
- **UTF-8 string map keys & `snake_case` wire names:** Map keys are UTF-8 strings (preferring ASCII identifiers where keys may become unquoted TOML headers). Keep field names `snake_case` across all formats (`protojson` configured with `UseProtoNames`).
- **Static-schema YAML & quoted strings/dates:** Decode YAML strictly into static typed schemas (never untyped maps), quote YAML 1.1/1.2 boolean/number lookalikes (`NO`, `off`, `0123`, `1.20`), and represent dates/timestamps as quoted ISO-8601 / RFC 3339 strings rather than native TOML/YAML date literals.

## Open issues

- `T03-1` (`awaiting Matt`): Decide whether Phase 6b migrates existing `status`-tagged JSON readouts (and Slice 5 migrates `seatposts.toml`) to externally tagged wrapper objects, or exempts readouts from that rule. See [turn03.md](turn03.md#1-should-phase-6b-migrate-readouts-to-externally-tagged-unions-or-keep-status-tagged-readouts).
- `T03-2` (`awaiting Matt`): Confirm applying the `proto3` collection rules to Phase 6a's query clauses now (dropping `T | T[]` scalar-to-list shorthand, replacing Slice 3's `map[string][]float64` sag map, and keeping empty list `[]` equal to unset). See [turn03.md](turn03.md#2-should-phase-6a-query-schemas-enforce-the-proto3-collection-rules-now).
