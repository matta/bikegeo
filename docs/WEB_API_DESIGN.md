# Web API and React Workbench Design

**Status:** Adopted 2026-12-16. Steps 1 and 2 are done. A thin API and React app arrive in step 3.

`bikegeo` moves from server-rendered pages with forms and dotted URL queries to a Go server that answers JSON and SVG requests, with a separate React app as its browser UI. The reasoning and measurements are in the chat thread that ends at commit `fc9f3c4a` (`docs/chat/turn01.md` to `turn06.md`).

Today's pages must encode every query in a flat URL and a form. Phase 6a's filters, grouping, several sags per fork, and query-defined parts don't fit that, and each one would need temporary page work.

## Responsibilities

- **Go owns every fact.** Geometry, validation, filtering, sorting, warnings, and diagrams come from Go. The React app edits a query and shows the answer.
- **One contract for the CLI and the API.** `POST /api/compare`, `/api/bike`, and `/api/coverage` take the CLI's query documents as JSON and return the CLI's readouts. Invalid input returns `400` with `{"errors": [{"path": ..., "message": ...}]}`.
- **`GET /api/catalog`** lists parts, columns (type, unit, allowed values, whether a value can be missing), starting queries, and saved scenarios once `bike-zogcagzoh0` adds them, so the app copies no tables.
- **Diagrams are SVG made in Go.** The API and `bikegeo bike --svg` use the same code, and `data-*` attributes let the app highlight parts.
- **Generated TypeScript types.** `go generate` writes them from the Go query and readout structs, and `make pre-commit` checks that they are current. Each `status` of a readout is its own exported Go struct, so TypeScript can narrow on `status`.
- **The API is also the seam for another server.** Its tests use recorded request and response files, which could check a server in any language. Their queries must not tie, because the engine shuffles tied rows. Nothing else is done for a port.

## Two servers

- **`bikegeo serve` is the Go API.** Vite serves the app and forwards `/api` to it, so the browser sees one origin and Go needs no cross-origin headers.
- **`POST` requests must be `application/json`,** which stops other websites open in the browser from sending them.
- **The app is never embedded in the Go binary.** Go builds, tests, and the CLI need no Node, and no built JavaScript is checked in. One `make` target starts both servers.
- **Small dependencies:** React, TypeScript, Vite, and plain CSS, with a committed lockfile. No state-management, server-rendering, or component libraries.
- **Frontend checks** (types, unit tests) run when frontend files or the generated types change, not in `go test`.

## State in the browser

- A saved scenario's link is `?scenario=<id>`.
- Any other query is stored after the `#` in the page's URL, as the JSON the API takes. Browsers never send that part to the server, so back, reload, and separate tabs work without a second request format.

## Order of work

1. **(DONE) Delete the pages,** before the rest of phase 6a slice 1. Remove `/bike`, `/compare`, `bikegeo serve`, their templates and tests, and `goquery`. There is no browser UI until step 3.
   - Move the diagram into its own package first, and add `bikegeo bike --svg`. The CLI keeps all three views: whole bike, seat, and stem.
   - Last commit with the pages: `df17bee7`.
   - Move the benchmark for phase 6a's 100 ms target into `internal/query`.
   - Update what mentions the pages: `README.md`, `Makefile`, root `AGENTS.md`, `docs/TESTING.md`, the ingest skills, `.claude/launch.json`, and the starting query files.
2. **(DONE) Drop the dotted format and read JSON,** also before the rest of slice 1.
   - `internal/document` reads and writes JSON without `null`, and supports lists and maps of structs in `Decode`, `Write`, and `Fields`. Whole numbers stay distinct from decimals, and a map key may contain a dot.
   - Delete `dotted.go`, blank-input handling, the rule that a single value is a one-item list, and `FieldError`'s `Raw` text.
   - The CLI takes TOML or JSON from a file or stdin, and coverage's `bike_query` becomes a JSON object that `bikegeo bike` accepts.
3. **Build a thin API and React app** right after slice 3 of [QUERY_CLAUSES_DESIGN.md](QUERY_CLAUSES_DESIGN.md), before the readouts are settled. The Pebble task "Build a thin web UI over compare and bike" says what it includes.
4. **Finish the API** (`bike-kqgie74u77`), once `bike-45ia340hxu` has settled the readouts: `POST /api/coverage`, the lists of parts and columns in `GET /api/catalog`, and the facts listed below.
5. **Grow it into the workbench** (`bike-ha00je64d1`).

## Facts only today's pages show

The app needs these from a readout. The last commit whose `internal/web` still holds the code is `df17bee7`.

- The comparison with the published chart: head tube angle, wheelbase, and the change in pitch from the charted bike.
- The note for frames with sliding dropouts.
- Warnings when little seatpost insertion (30 mm) or saddle rail (5 mm) is left. `bike-ha00je64d1` decides whether the thresholds become settings or the app shows only the room left.

Static workshop measurements appear nowhere today, and the workbench needs them too.

## Alternatives considered

- **Keep the forms.** Each new clause costs page work, and the flat format bans lists of structs.
- **Text boxes holding TOML until React arrives.** This rewrites the pages and most of their 109 tests, then throws the result away.
- **[Datastar](https://data-star.dev),** with JSON state in the browser and HTML from Go. It needs no Node, but it is young, and its templates would not survive a change of server language.
