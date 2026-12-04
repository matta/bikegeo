# bikegeo: Design Specification

This document is the present-tense normative specification for `bikegeo` (`cmd/bikegeo` and `internal/...`). Each component section mirrors its Go file so a part can be design-reviewed and code-reviewed in isolation. Historical decisions live in `git log`; workflow rules live in [WORKFLOW.md](WORKFLOW.md).

---

## 1. Requirements & Package Boundaries

### Core Requirements

- **Isolated, correct-by-construction components:** Each bicycle part (`Frame`, `Fork`, `Seatpost`, `Saddle`, `Stem`, `Handlebar`) defines its own local coordinate system, validates its intrinsic invariants at construction, and composes with adjacent parts through explicit mating ports and bounds.
- **Focused Web 1.0 interface:** Go-rendered HTML and schematic SVG driven by plain `GET` forms and URL query state with zero JavaScript, no cookies, and no build step. `/compare` is the multi-frame comparison matrix, and `/bike` is the single-bike inspector with three fixed diagram views (`view=bike|seat|stem`). Requests to `/` permanently redirect to `/compare` with the query intact. Open separate browser tabs to compare builds visually.
- **Validated Go catalogs & thin JSON CLI:** Compiled Go structs in `internal/catalog` validated by `go test` (chart consistency, fork compatibility, seatpost bounds), plus thin JSON CLI output (`bikegeo compare [query]`, `bikegeo bike [query]`) via `encoding/json` over internal result structs. No file-based catalog persistence, no MCP server, and no chart-solver UI.
- **Fitting, `0–100` weighted scoring, and multi-frame comparison:** Bounded 2-DoF continuous fitting and discrete build fitting over the stem catalog (`docs/stems.yaml`) and part options, ranked by a shared 4-tier fit gate and weighted `0–100` attribute scores.

### Layout & Dependency Rules

```text
cmd/bikegeo/          entrypoint: `serve` on :8080, plus URL-query JSON CLI (`compare`, `bike`)
internal/pose/        concrete 2D affine primitives, fluent turtle poses, rigid transforms and rotations, runtime CoordinateSystems and mints
internal/bounds/      LoadState and world CoordinateSystems, InputField/InputError, BoundedRange, BoundStatus, 1-DoF SlideJoint
internal/parts/       sealed Frame, Fork, Seatpost, Saddle, Stem, Handlebar, typed ports, part-local Sketches
internal/assembly/    Frameset → SeatedFrameset → Build, joint-projected Planar2DoF solver, PlacedNode & Placement
internal/scoring/     0–100 weighted BuildScore, FitOval, 4-tier comparator, discrete FitFrontBuilds
internal/measurements/ dated workshop and fit-jig sessions: static readings and their DynamicWorld transfer
internal/catalog/     19 frame charts, 16 forks, 1 measured handlebar, 4 seatposts, 107 stems, SQlab 610, default targets & weights
internal/compare/     multi-frame expansion, fitting, ranking, and pruning
internal/query/       shared url.Values parsing and catalog resolution for CLI and web (no net/http or templates)
internal/web/         pure Web 1.0 handlers, HTML/SVG views, PlacedNode SVG projection, embedded templates (no JS)
```

- Dependencies form a strict DAG:
  - `cmd → {web, query, compare}`
  - `web → {query, compare, catalog, scoring, assembly, parts, bounds, pose}`
  - `query → {compare, catalog, scoring, assembly, parts, bounds, pose}`
  - `compare → {scoring, assembly, parts, bounds, pose}`
  - `catalog → {measurements, scoring, assembly, parts, bounds, pose}`
  - `measurements → {assembly, parts, bounds, pose}`
  - `scoring → {assembly, parts, bounds, pose}`
  - `assembly → {parts, bounds, pose}`
  - `parts → {bounds, pose}`
  - `bounds → {pose}`
- Neither `parts`, `assembly`, `scoring`, nor `compare` imports `catalog`; callers pass catalog data explicitly so domain packages unit-test with small fixtures.
- `cmd/bikegeo` depends only on `bikegeo` packages and the Go standard library (`make boundary`).

---

## 2. Active Roadmap

The [fit audit](fit-audit/README.md) owns the audit sequence, progress, and dependencies on implementation work.

### Milestone 6: Static/Dynamic Model & Rider Fit Updates

- **Next:** Seatpost option fitting.
- Static-to-dynamic target entry on `/bike` → `/compare` and static workshop readouts alongside dynamic fit results. Matt's dated static workshop readings already live as Go code in `internal/measurements`.
- Fork scenarios on `/compare`: a fork-scope selector (all compatible, sold with frame, same class as sold, manufacturer-supported) and a fork filter, preceded by a catalog audit of sold forks and fork limits. Design: [compare-fork-options.md](compare-fork-options.md).

### Deferred Follow-Ups

- Radial BB-to-saddle distance (`|BRP − BB|`) fitting when rails clamp.
- Bent seat tube offsets (`revel-el-jefe`, `fairlight-holt-2`).
- Published seatpost insertion depths for frames beyond the Otso Fenrir Stainless.
- Physical upper headset standards and fork-specific steerer spacer limits.
- Additional saddle models (Berthoud Aspin Open, Selle Italia SLR Boost) with sit-bone transfer.
- Vendored single-file HTMX if plain `GET` forms feel clunky in daily use.
- Further compare performance optimizations if benchmarks show a need.
- Compare one frame: rank all its sizes and eligible forks together on `/compare`, linked from `/bike`.
- Show each row's score distance from the leader on `/compare`, so near-ties don't read as decisive ranks. If rows are grouped into a near-tie band, derive its width from score sensitivity to the fit targets' measured uncertainty, not from an arbitrary constant.
