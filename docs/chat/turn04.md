---
agent: Gemini 4 Carbon
reviewed: 857e4e70
stance: revise
---

## Assessment

Applied Matt's two redirections from [turn03.md](turn03.md) to [OUTCOME.md](OUTCOME.md): running `bikegeo serve` and Vite as separate servers (no `go:embed` of built frontend assets) and replacing Section 5 with the Google/`protojson`- and TypeScript-first data encoding rubric across all program inputs, on-disk data formats, and program outputs. That settles `T03-1` and `T03-2`, leaving no open issues.

Because the separate-server split and the rewritten Section 5 just landed in [OUTCOME.md](OUTCOME.md), Matt can either run one quick endorsement pass from a different reviewer or close and adopt the outcome now.

## Sanity-Checking Separate Go API + Vite Servers

Matt asked whether running the Go API server and Vite server separately misses anything obvious. For a single-user localhost workbench that is never shipped as a third-party binary ([DESIGN.md](../DESIGN.md) §0), dropping `go:embed` has no hidden trap and removes three real headaches at once:

- **What gets simpler immediately:**
  - `go build`, `go test ./...`, and `make pre-commit` never depend on Node, `npm`, or a pre-built `dist/` directory.
  - Git history stays free of committed minified JS/CSS bundle diffs and freshness-check machinery, and root [.gitignore](../../.gitignore#L2)'s `dist` rule needs no workaround.
  - UI work gets instant Vite HMR without rebuilding Go, and adding static-file serving later remains a trivial ~10-line `http.FileServer` change if ever wanted.
- **Four practical details to get right when Phase 8 lands:**
  - **Same-origin Vite proxy + localhost CSRF protection:** Configure Vite's `server.proxy` (and `preview.proxy`) to forward `/api` to `http://127.0.0.1:8080`. The browser talks to one origin, so Go needs no `Access-Control-Allow-Origin` header; requiring `Content-Type: application/json` on `POST /api/*` forces a CORS preflight that Go rejects, blocking drive-by cross-origin requests from arbitrary websites open in other tabs.
  - **One-command launcher:** Keep a `Makefile` target (such as `make workbench`) that starts `bikegeo serve` and Vite together so daily use stays one command, while agents and CLI users still run `./bin/bikegeo` alone with zero Node dependency.
  - **Phases 6a–7 transition:** Until Vite arrives in Phase 8, `bikegeo serve` still serves the two tiny Go-rendered interim TOML `<textarea>` pages at `/compare` and `/bike`; Phase 8 deletes those HTML templates when the Vite app replaces them.
  - **Contract drift check:** Since `go generate` writes generated TypeScript types directly from Go structs, running `tsc --noEmit` in a fast frontend check (or when `web/` files or generated types change) catches any React compile break from a Go field rename without running a Vite bundle build on every Go test.

## Auditing Inputs, Data Files, and Outputs Against the Universal Rubric

Checking every current encoding surface in the repository against the universal rubric (**program input, on-disk data format, and program output**) confirmed broad alignment and caught two concrete details:

- **Fixed HTTP `400` error envelope in [OUTCOME.md](OUTCOME.md):** Section 1 previously specified `400` responses as a bare top-level array `[{path, message}]`, which violated Rule 1 (top-level objects only). Updated Section 1 to `{"errors": [{path, message}]}`.
- **On-disk `data/*.toml` and `cmd/geosolve` outputs already conform:**
  - Zero `UnmarshalTOML` or `UnmarshalJSON` methods exist in the Go codebase, [datafile/read.go](../../internal/datafile/read.go#L38-L46) already enforces lowercase `[a-z0-9_]` keys, every `datafile.Dimension` field in [components.toml](../../data/components.toml) and [seatposts.toml](../../data/seatposts.toml) has a static object type (never `float | Dimension`), and [seatposts.toml](../../data/seatposts.toml#L6-L60)'s `kind = "rigid" | "linkage"` is already a clean Pattern A flat discriminated record.
  - Verified by running `go run ./cmd/geosolve fenrir --format json`: `geosolve` emits a top-level object with zero `null` literals and non-nil `[]` arrays for empty diagnostic lists (`unconstrained`, `suggested_next`, `retakes`, `need_gaps`), matching Rule 2.
- **How Go wire structs should represent Pattern A `status`-tagged readouts in Phase 6b:**
  - If a multi-status readout like `BRPReach` ([coverage_brp.go](../../internal/query/coverage_brp.go#L14-L63)) or `SaddleFit` ([bike_readout.go](../../internal/query/bike_readout.go#L100-L244)) were collapsed into *one* flat Go struct with `Status string` plus `Optional` fields, a struct-to-TypeScript generator would emit `{ status: string; front_delta_deg?: number; brp_height_miss_mm?: number }`—losing TypeScript's `switch (x.status)` narrowing (`front_delta_deg` would stay `number | undefined` in every branch) and allowing illegal field combinations in Go.
  - Keeping **one exported Go wire struct per `status` variant** (with a literal/constant status tag per variant, implementing a sealed readout interface, and sharing common base fields by composition where helpful) lets `encoding/json` marshal declaratively without custom closures, keeps illegal field combinations unrepresentable in Go, and gives `go generate` the exact per-variant schema needed to emit narrowed TypeScript discriminated unions (`{ status: "in_range"; front_delta_deg: number; ... } | { status: "height_miss"; brp_height_miss_mm: number }`). For Go tests that unmarshal CLI JSON, a thin tag-switch helper (or flat test struct) decodes cleanly without `json.RawMessage`.

## Questions for Matt

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->

I want to understand the maintenance costs of keeping the web working until phase 8. I am fine dropping it if this allows us to implement the query rewrite faster, and scaffold a vite+react UI on top of it once ready.
