# Slice 28: Switch Default Fit Targets & Handlebar to the 2026-12-01 Fenrir Survey

Status: Implemented 2026-12-02; awaiting Matt's acceptance
Implementer: Medium — updates dated measurement session, catalog defaults, removes obsolete mixed-state note, and updates cross-package test pins
Review: optional — data/default-target switch and mechanical test-pin updates; geometry, transfer, and scoring math are unchanged

## Implementation handoff

- **Who & when:** Claude Opus 5.5, 2026-12-02, one atomic commit (both planned steps together, to avoid re-pinning tests twice).
- **Deviations:** catalog may not call `bounds.Unsafe*`, so the 0.1 mm rounding uses a new `pose.Point.RoundedToTenthMm()` that keeps the coordinate system. The session's resting fork A2C is now the survey's 514.50 mm (was 515.0). Tests whose settings only made sense for the idmatch targets (the CLI/query krampus round trip in `query`, `/bike` ranked builds with spacers limited) pass `brp_x=-219…`/`grip_x=481…` explicitly. The stem-view framing test now checks the coupled grip target that the page frames.
- **Verification:** `make pre-commit` passes. Live: `/compare` and `/bike` show BRP (-216.3, 722.4) and HandGrip (453.8, 743.0) in inputs, summary, and Reset Defaults URLs, with no mixed-state note.
- **Follow-up (2026-12-02):** Matt asked that his one workshop session keep its one dated name, so `measurements.Fenrir2026_11_30()` keeps its name, with its readings now reduced by `geosolve`, instead of being replaced by the plan's `Fenrir2026_12_01()`. The model can't place the saddle on the new BRP on the surveyed rear-chip Fenrir. That's expected, because Matt uses a Drop Best setback extender the model doesn't include.

## Goal

Switch `/compare`, `/bike`, and the CLI from the `IdmatchJig()` default fit targets (`BRP (−219.0, 713.1)`, `HandGrip (481.0, 726.0)`) and the 2026-11-30 manual handlebar estimate (`(−57.7, +36.0) mm` static) to Matt's 2026-12-01 `geosolve fenrir` 3D survey (`BRP`, `HandGrip`, and Tumbleweed Persuader 20° clamp-to-grip vector), and remove the now-obsolete Redshift mixed-state caveat note from `/compare` and `/bike`.

## Relevant `DESIGN.md` Sections

- **Handlebar & dated sessions:** [DESIGN.md](DESIGN.md#4-component-specifications--mating-contracts) (Handlebar contract and `internal/measurements`)
- **Web defaults & caveats:** [DESIGN.md](DESIGN.md#5-web-surfaces-internalweb-internalquery) (Defaults)
- **Active Roadmap:** [DESIGN.md](DESIGN.md#7-active-roadmap) (Milestone 6 — Next)
- **Provenance:** [RIDER_FIT.md](RIDER_FIT.md) and [fenrir-measurements.md](fit-audit/fenrir-measurements.md)

## Key Design & API Decisions

1. **Dated Fenrir session (`internal/measurements`):**
   - Replace `Fenrir2026_11_30()` (the interim manual Phase 3 reduction) with `Fenrir2026_12_01()` using the converged `go run ./cmd/geosolve fenrir` (`fenrir_fork_coupled`) solved static landmarks:
     - `BRP_static = (−221.39, 725.33) mm`
     - `HB_static = (444.30, 748.65) mm`
     - `Clamp → HB (static) = (−58.68, +35.99) mm`
     - Installed bike state: resting fork A2C `514.50 mm` (16.0 mm seated sag on SID 110 → `−0.726°` pitch delta), EC44 lower cup `12.0 mm` (matching `reconcile.go` / catalog `otso-fenrir-stainless-rear`), 20% ShockStop PRO sag step `(−4.3, +5.5) mm`.
   - Keep `IdmatchJig()` intact in `internal/measurements/idmatch.go` as a historical dated session.
   - Transferred `DynamicWorld` values via `assembly.NewStaticTransfer`:
     - `BRP_dynamic ≈ (−216.29, 722.44) mm`
     - `HB_dynamic ≈ (453.75, 742.96) mm`
     - `Clamp → HB (dynamic) ≈ (−58.22, +36.73) mm`
2. **Default target display rounding *(planner default)*:**
   - Because `formatFormFloat` in `internal/web` formats with full `float64` precision (`strconv.FormatFloat(..., 'f', -1, 64)`), returning raw unrounded transferred coordinates from `DefaultBrpTarget()` / `DefaultGripTarget()` would populate form inputs, summary text, and `DefaultsURL` with 14+ decimal places.
   - **Default:** Round `DefaultBrpTarget()` and `DefaultGripTarget()` to **0.1 mm** (`BRP (−216.3, 722.4) mm`, `HandGrip (453.8, 743.0) mm`), matching `bikegeo`'s `0.1 mm` UI display precision and well inside the survey's `±0.72–1.68 mm` 1σ uncertainty. Keep `DefaultHandlebar().Part` at full transferred precision (`(−58.22, +36.73) mm`) so static round-trip length stays exact. *(Vetoable on plan review if Matt prefers `0.01 mm` or formatting-only rounding.)*
3. **Catalog defaults (`internal/catalog`):**
   - `DefaultBrpTarget()` and `DefaultGripTarget()` return `measurements.Fenrir2026_12_01().Fit.BRP` and `.HandGrip` (with the 0.1 mm rounding above).
   - `DefaultHandlebar()` returns `measurements.Fenrir2026_12_01().Handlebar`.
4. **Remove obsolete Redshift mixed-state caveat (`internal/web`):**
   - Delete `redshiftMixedStateNote`, `RedshiftMixedStateNote` view fields, the `[data-note="redshift-mixed-state"]` list items and CSS rules in `compare.html` and `bike.html`, and the mixed-state note assertions in `web_test.go` and `compare_test.go`. The default target is now in `DynamicWorld` with both fork sag and 20% ShockStop sag applied.

## Rough Commit Split

Each commit must pass `make pre-commit`.

1. **Add `measurements.Fenrir2026_12_01()` (replacing `Fenrir2026_11_30()`):** update `internal/measurements/fenrir.go`, `internal/measurements/measurements_test.go`, and `internal/catalog/handlebars.go` (plus `internal/catalog/parts_test.go` handlebar pins) so `DefaultHandlebar()` uses the 2026-12-01 `geosolve` clamp-to-grip estimate.
2. **Switch default fit targets to Fenrir and remove `redshiftMixedStateNote`:** update `internal/catalog/catalog.go`, remove the obsolete mixed-state note in `internal/web`, and update default-target and ranking pins in `internal/catalog`, `internal/query`, `internal/compare`, `internal/web`, and `cmd/bikegeo`.

*(If both steps are cleaner together without intermediate test churn, they may land as a single atomic commit.)*

## High-Level Test Cases

- **`internal/measurements`:**
  - `TestFenrir2026_12_01` verifies `DynamicWorld` tags on `Fit.BRP` and `Fit.HandGrip`, `HandlebarLocal` tag on `Handlebar.GripInBar()`, transferred values matching `geosolve fenrir` reconciliation (`(−216.29, 722.44)`, `(453.75, 742.96)`, `(−58.22, +36.73)` within tolerance), and exact clamp-to-grip length preservation (`hypot(58.68, 35.99)`).
  - `TestIdmatchJig` continues to pass unchanged.
- **`internal/catalog`:**
  - `DefaultBrpTarget()` and `DefaultGripTarget()` return the rounded dynamic Fenrir targets (`(−216.3, 722.4)` and `(453.8, 743.0)`).
  - `DefaultHandlebar()` mounts cleanly and round-trips to the measured static `(−58.68, +35.99) mm` vector on the surveyed Fenrir.
- **`internal/query`, `internal/web`, `cmd/bikegeo`:**
  - Default `/compare`, `/bike`, and CLI `compare`/`bike` resolve to the Fenrir targets without long floating-point tails in form inputs, summary banners, or `#preset-defaults` URLs.
  - Neither `/compare` nor `/bike` renders `[data-note="redshift-mixed-state"]`.
  - Explicit `brp_x`/`brp_y`/`grip_x`/`grip_y` query overrides (including legacy idmatch coordinates used in targeted tests) continue to work identically.
- **Live sanity check:** start `bikegeo` locally (or inspect `httptest` rendered output) to confirm `/compare` and `/bike` show clean `(-216.3, 722.4)` and `(453.8, 743.0)` defaults and no mixed-state warning.

## Out of Scope

- Seatpost option fitting.
- Static-to-dynamic target entry on `/bike` → `/compare` and static workshop readouts alongside dynamic fit results.
- Changing `measurements.IdmatchJig()` values.
- Completing Phase 4 (stock Redshift head) or Phase 5 (stem off) workshop measurements in `docs/fit-audit/fenrir-measurements.md`.
- Updating `docs/DESIGN.md` spec prose, `docs/DESIGN.md` Active Roadmap, or `docs/RIDER_FIT.md` (deferred to the post-acceptance cleanup commit per `docs/WORKFLOW.md`).
