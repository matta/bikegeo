# Web Architecture: Go JSON/SVG API + Embedded React SPA

Move `bikegeo`'s browser workbench from stateless HTML `GET` forms over flat dotted URLs to a **Go JSON/SVG API backed by an embedded React + TypeScript SPA**, staged to land in Phase 8 after Phase 6a and 6b stabilize the query and readout schemas (see [turn01.md](turn01.md)).

The flat-URL + no-JS HTML form contract worked when queries were ~15 scalar inputs. With Phase 6a's relational clauses, multi-sag-per-fork maps, and query-defined parts, maintaining HTML 1.0 form round-tripping has become the primary driver of accidental complexity in `internal/document` and `internal/web`, and will hit a scaling wall in Phase 8.

## 1. Architecture & Responsibility Split

Keep one physical, analytical, and visual source of truth in Go, and treat the React app strictly as a query editor and JSON/SVG viewer.

- **Unified CLI and HTTP JSON contract:** `POST /api/compare`, `POST /api/bike`, and `POST /api/coverage` accept the same `query.*` Go structs and return the same JSON readouts as `bikegeo compare`, `bikegeo bike`, and `bikegeo coverage`, returning `400` with structured `document.Errors` (`[{path, message}]`) on invalid input.
- **Metadata & catalog endpoint:** `GET /api/catalog` serves catalog parts, column definitions (types, units, allowed values, nullability), starting queries, and saved scenarios from disk so the UI renders controls dynamically without duplicating domain tables.
- **Go-owned SVG rendering:** Keep diagram generation in Go (`internal/web/diagram.go`, then Phase 9's `Scene`/`Plot` and 4-tier label solver), served via `/api/diagram` (or embedded in build responses) with `data-*` attributes for client hover and selection highlights. CLI `--svg` and the browser render bit-for-bit identical geometry.
- **Single-binary delivery:** Build the Vite + React + TypeScript frontend into static assets embedded via `go:embed` so `bikegeo serve` still runs as one self-contained local binary.
- **Generated TypeScript contract:** Extend the existing `cmd/fielddocs` / `internal/document/fields.go` introspection under `go generate` (checked by `make pre-commit`) to emit TypeScript types directly from Go query and readout structs.

## 2. What Retires & What Stays

- **Retires server-side form-state choreography:** Delete `form_fields.go`, `sag_inputs.go`, partial-decode error salvaging (`decodeBikePage`), synthetic `Invalid:` `<option>` hacks, `ResetURL`/`ClearTargetsURL`/`ApplyURL` string cloning, hidden-input preservation workarounds, parallel `*View` structs in `internal/web`, `html/template` files, and `goquery` DOM-scraping tests.
- **Relaxes flat-URL schema constraints:** Without HTML `<form method="GET">` serialization, the query schema no longer has to fight blank form inputs, scalar-vs-single-item list ambiguity, dot-free map keys, or the ban on slices of structs (pending `T01-2` on CLI dotted strings).
- **Keeps TOML on disk:** Catalog files, surveys, starting queries, and Phase 7 saved scenarios stay strict human-editable TOML files under `data/`.
- **Keeps bookmarkable browser state:** Saved scenarios link as `?scenario=<id>`; ad-hoc browser states can still share or reload via `?q=<base64url JSON>` (or hash state) without forcing the backend schema to be flat.

## 3. Staging on the Roadmap

Decide the direction now—right before Phase 6a slice 1 adds `/compare`'s form-rejection fence and hidden inputs—without interrupting Phase 6a's query-engine work.

- **During Phase 6a–6b:** Stop building throwaway HTML-form rejection fences, hidden-input workarounds, and half-section blanking rules for new query clauses (pending `T01-3` on how to treat the existing `/bike` and `/compare` pages in the interim).
- **End of Phase 6b / Phase 7:** Expose the thin Go HTTP JSON router over the settled query, incompatibility, and readout schemas, and add TypeScript type generation.
- **Phase 8:** Build the unified `/workbench` UI in React + TypeScript instead of porting `html/template` + HTMX forms, reusing `v2`'s `workbench.css` design tokens.
- **Governance update:** Once Matt confirms, update [DESIGN.md](../DESIGN.md) section 1 (Scope) and root [AGENTS.md](../../AGENTS.md) ("HTMX & Web UI Discipline" → API + SPA discipline).

## 4. Guardrails Against Split-Brain & Toolchain Bloat

Moving to React trades pure-Go zero-build simplicity for UI scalability; three rules keep the new costs bounded (see [turn01.md](turn01.md)):

- **Zero domain logic in TypeScript:** Never compute geometry, fit tolerances, joint-margin warnings, compatibility checks, or client-side filtering/sorting over partial rows in the browser; every derived figure comes from the Go API.
- **Minimal frontend dependencies:** Stick to React + TypeScript + Vite + plain CSS with a committed lockfile—no state-management frameworks, no SSR framework, no heavy component libraries.
- **Fast Go inner loop:** `go test ./...` tests the JSON API directly in ~3 seconds without invoking Node; frontend typecheck, Vitest, and Vite build run only when frontend files change or on release/UI verification.

## Open issues

- `T01-1` (`awaiting Matt`): Confirm that the planned web UI growth justifies adding a React/Node toolchain rather than keeping pure-Go SSR with a narrower web scope—see [turn01.md](turn01.md#1-should-bikegeo-pivot-to-a-go-jsonsvg-api--react-spa-or-narrow-the-ssr-web-ui).
- `T01-2` (`awaiting Matt`): Decide whether the CLI should also drop dotted query strings (TOML/JSON files and stdin only, allowing `dotted.go` to be deleted) or keep dotted strings as a CLI-only shorthand—see [turn01.md](turn01.md#2-should-the-cli-drop-dotted-query-strings-along-with-the-web-forms).
- `T01-3` (`awaiting Matt`): Decide what to do with the existing SSR `/bike` and `/compare` pages during Phase 6a–7 (park/freeze, delete early, or keep maintaining form-rejection fences)—see [turn01.md](turn01.md#3-what-happens-to-the-current-ssr-bike-and-compare-pages-during-phase-6a7).
