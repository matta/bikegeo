# Web Architecture: Go JSON/SVG API + Embedded React SPA

Move `bikegeo`'s browser workbench from stateless HTML `GET` forms over flat dotted URLs to a **Go JSON/SVG API backed by an embedded React + TypeScript SPA**, staged to land in Phase 8 after Phase 6a and 6b stabilize the query and readout schemas (see [turn01.md](turn01.md)). Matt agrees with the direction. Drop the flat URL format first, before the rest of Phase 6a builds more on it (see [turn02.md](turn02.md)).

The flat-URL + no-JS HTML form contract worked when queries were ~15 scalar inputs. With Phase 6a's relational clauses, multi-sag-per-fork maps, and query-defined parts, maintaining HTML 1.0 form round-tripping has become the primary driver of accidental complexity in `internal/document` and `internal/web`, and will hit a scaling wall in Phase 8.

## 1. Architecture & Responsibility Split

Keep one physical, analytical, and visual source of truth in Go, and treat the React app strictly as a query editor and JSON/SVG viewer.

- **Unified CLI and HTTP JSON contract:** `POST /api/compare`, `POST /api/bike`, and `POST /api/coverage` accept the same query documents, as JSON, and return the same JSON readouts as `bikegeo compare`, `bikegeo bike`, and `bikegeo coverage`, returning `400` with structured `document.Errors` (`[{path, message}]`) on invalid input.
  - Requests go through `document.Decode`, as TOML files do, so unknown keys are still rejected. Plain `encoding/json` on the query structs does not work today: an unset `Optional` is written as `{}`, and the result fails to decode.
  - Whatever a page shows must be in the readout. `bikegeo bike` doesn't yet report the published-chart comparison that `/bike` computes in `internal/web`.
- **Metadata & catalog endpoint:** `GET /api/catalog` serves catalog parts, column definitions (types, units, allowed values, nullability), starting queries, and saved scenarios from disk so the UI renders controls dynamically without duplicating domain tables.
- **Go-owned SVG rendering:** Keep diagram generation in Go (`internal/web/diagram.go`, then Phase 9's `Scene`/`Plot` and 4-tier label solver), served via `/api/diagram` (or embedded in build responses) with `data-*` attributes for client hover and selection highlights. CLI `--svg` and the browser render bit-for-bit identical geometry.
- **Single-binary delivery:** Build the Vite + React + TypeScript frontend into static assets embedded via `go:embed` so `bikegeo serve` still runs as one self-contained local binary.
- **Generated TypeScript contract:** Extend the existing `cmd/fielddocs` / `internal/document/fields.go` introspection under `go generate` (checked by `make pre-commit`) to emit TypeScript types directly from Go query and readout structs.
- **The HTTP contract is the seam for a Rust port:** the browser sees only JSON and SVG, so a Rust server that answers the same requests can replace the Go one without touching the React app.
  - Test the API with recorded request and response files rather than Go-only assertions, so the same files can check either server. Their queries must not produce tied rows, which the engine shuffles.
  - Do nothing else for Rust now. [DESIGN.md](../DESIGN.md)'s Goal rules out exploring other languages, and only Matt changes that.

## 2. What Retires & What Stays

- **Retires server-side form-state choreography:** Delete `form_fields.go`, `sag_inputs.go`, partial-decode error salvaging (`decodeBikePage`), synthetic `Invalid:` `<option>` hacks, `ResetURL`/`ClearTargetsURL`/`ApplyURL` string cloning, hidden-input preservation workarounds, parallel `*View` structs in `internal/web`, `html/template` files, and `goquery` DOM-scraping tests.
- **Retires dotted query strings everywhere, the CLI included:** delete `dotted.go` and the blank-input handling in `document.go`. The CLI takes TOML or JSON, from a file or stdin, and `coverage` reports `bike_query` as a JSON object that `bikegeo bike` accepts. Most of `internal/document` stays, because strict decoding, `Optional`, `--help`, and `--example` don't depend on URLs.
- **Relaxes flat-URL schema constraints:** Without HTML `<form method="GET">` serialization, the query schema no longer has to fight blank form inputs, scalar-vs-single-item list ambiguity, dot-free map keys, or the ban on slices of structs.
- **Keeps TOML on disk:** Catalog files, surveys, starting queries, and Phase 7 saved scenarios stay strict human-editable TOML files under `data/`.
- **Keeps bookmarkable browser state:** Saved scenarios link as `?scenario=<id>`; an ad-hoc query lives after the `#` in the page's URL as the same JSON document the API takes. Browsers never send that part to the server, so back, reload, and separate tabs work without making the URL a second request format.

## 3. Staging on the Roadmap

Decide the direction now—right before Phase 6a slice 1 adds `/compare`'s form-rejection fence and hidden inputs—without interrupting Phase 6a's query-engine work.

- **Next, before the rest of Phase 6a slice 1:** Replace the forms on `/bike` and `/compare` with one text box holding the query as TOML, keep the results below it, and delete the dotted format (pending `T02-1`). The pages then accept every query the CLI does, so later slices need no page work to stay in step.
- **During Phase 6a–6b:** Stop building throwaway HTML-form rejection fences, hidden-input workarounds, and half-section blanking rules for new query clauses. Remove them from [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md), along with the rules that exist only because of URLs.
- **End of Phase 6b / Phase 7:** Expose the thin Go HTTP JSON router over the settled query, incompatibility, and readout schemas, and add TypeScript type generation.
- **Phase 8:** Build the unified `/workbench` UI in React + TypeScript instead of porting `html/template` + HTMX forms, reusing `v2`'s `workbench.css` design tokens.
- **Governance update:** Once Matt confirms, update [DESIGN.md](../DESIGN.md) section 1 (Scope), its Goal's exclusion of general-purpose APIs (this one serves only bikegeo's own UI), and root [AGENTS.md](../../AGENTS.md) ("HTMX & Web UI Discipline" → API + SPA discipline).

## 4. Guardrails Against Split-Brain & Toolchain Bloat

Moving to React trades pure-Go zero-build simplicity for UI scalability; four rules keep the new costs bounded (see [turn01.md](turn01.md)):

- **Zero domain logic in TypeScript:** Never compute geometry, fit tolerances, joint-margin warnings, compatibility checks, or client-side filtering/sorting over partial rows in the browser; every derived figure comes from the Go API.
- **Minimal frontend dependencies:** Stick to React + TypeScript + Vite + plain CSS with a committed lockfile—no state-management frameworks, no SSR framework, no heavy component libraries.
- **Fast Go inner loop:** `go test ./...` tests the JSON API directly in ~3 seconds without invoking Node; frontend typecheck, Vitest, and Vite build run only when frontend files change or on release/UI verification.
- **Building needs only Go:** commit the built frontend bundle, as `fielddocs_gen.go` is committed, so `go build` and `go test` work on a machine without Node. A check rebuilds it and fails if the committed copy is stale.

The closest alternative keeps the UI in Go, with [Datastar](https://data-star.dev) sending the page's state as JSON and Go returning HTML. Choose it instead if avoiding Node and TypeScript matters more than a proven UI library and a UI that survives a Rust port. [turn02.md](turn02.md) compares them.

## Open issues

- `T02-1` (`awaiting Matt`): Decide what the browser shows until Phase 8: a TOML text box above today's results, or no pages at all. See [turn02.md](turn02.md#1-what-should-the-browser-show-until-phase-8).
