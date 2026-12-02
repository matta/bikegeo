# Slice 26: Seated class sag, `Travel110`, and Matt's SID D1 110

Status: Implemented 2026-12-01; awaiting Matt's acceptance
Implementer: High (frontier) — planned and implemented in the same session as the design interview
Review: optional — mostly deletions plus one data row; behavior is pinned by existing compare, scoring, and catalog tests

## Implementation handoff

- **Who and when:** Claude Opus 5.5, 2026-12-01.
- **Commits:** none yet. The work is uncommitted on `main`, waiting for Matt.
- **Deviations:**
  - The `/bike` sag input step changed from 1 to 0.5, so a browser accepts a measured value such as `sag=14.5`.
  - The `/bike` score copy said "4 saddle attributes omitted". It now says 3. The count was already wrong before this slice (BRP Y, BRP X, rail offset).
  - `TestCompareBinaryHavokGateTradeoff` moved its BRP target from x = −229.5 to −233 mm. At the 20% class sag the "raised for setback" trade-off appears 3.5 mm farther back.
  - README now describes class sag and the 10 scored attributes.
- **Verification:** `make pre-commit` passes. Every changed pinned total was checked as `new = (old·35 − 3·sagScore)/32`, or `(old·23 − 3·sagScore)/20` with no BRP target. Each implied old sag score was 100, 95 or 90, so the builds themselves are unchanged. The independent scoring oracle passes with the 20-weight formula. Live `/bike?frame=otso-fenrir-stainless&size=L&fork=sid_d1_110` shows 521 mm A2C, 15% sag, 504.5 mm effective, 10 attributes, and "All 17 fork setups", with no console errors. CLI compare gives one `sid_d1_110` row per Fenrir size, at 15%.
- **Open issues:** rankings shift where a fork's best old row used a sag other than its class sag. For example, the full-catalog winner is now Surly Krampus XL on the Lithic rigid fork, where it was the SID 120 at 25%.

## Goal

Make fork sag a fixed property of the travel class rather than something compare sweeps and scoring ranks. Add the `Travel110` class and Matt's installed fork, so the Otso Fenrir Stainless can be fitted with it.

## Spec

- [DESIGN.md: Fork](DESIGN.md#fork-internalpartsforkgo), closed travel classes and seated class sag.
- [DESIGN.md: Discrete Build Fitting & Scoring](DESIGN.md#discrete-build-fitting--0100-weighted-scoring-internalscoring): 10 attributes with no `Fork sag`, and no sag tie-breaks across rows.
- [DESIGN.md: Web Surfaces](DESIGN.md#web-surfaces-internalweb-internalquery): compare places each suspension fork once.

## Decisions (Matt, 2026-12-01)

- Each travel class has one seated sag: `100 mm` → `15%`, `110 mm` → `15%`, `120 mm` → `20%`, `130 mm` → `25%`. Fixing sag avoids the combinatorial sweep and the nonsensical fits it produced, such as a 130 mm fork at 10% or a 100 mm fork at 30%.
- Remove the `Fork sag` score attribute, the recommended sag ranges, and the compare sag sweep. Nothing is left to rank, so these have no job.
- `/bike` keeps the `sag=` override, which defaults to the class sag. For example, `sag=14.5` models Matt's measured 16 mm.
- `Travel110` also unlocks `RigidClass495`. At 15% sag its sagged A2C is about 504 mm, close to the 120 mm class's about 506 mm.
- The new fork is catalog ID `sid_d1_110`, named "RockShox SID D1 110mm", with one variant at `521/44`. `D1` is the 35 mm chassis generation (`FS-SID-ULT3-D1`), which separates it from the 32 mm SID SL. "Ultimate" and "3P" carry no geometry. It joins the Otso Fenrir Stainless fork list.

## Planner defaults

- Rename `ForkTravel.DefaultSagPct` to `SeatedSagPct`, because it is now the class's one sag, not just a form default. Delete `SagRange` and `SagPcts`.
- Compare expands each suspension fork row once, at `SeatedSagPct`. `query.Bike.ForkOptions` does the same for `/bike` ranked builds.
- The existing sag tests become tests that compare and ranked builds use the class sag.

## Tests

- `ForkTravel` round-trips `Travel110`: it is valid, is suspension, is 110 mm, and has 15% seated sag.
- Compare yields one row per suspension fork variant, at its class sag.
- Fenrir lists `sid_d1_110`. Every frame size mates with it. Fenrir also unlocks 495-class rigid forks, which it already does through its listed rigid forks.
- The scoring breakdown has 10 attributes, and the weights total 32 (20 with `brp=off`).

## Out of scope

- The other Milestone 6 items: the single measured handlebar, seatpost option fitting, and static-to-dynamic target entry.
- Changing the Fenrir check's own analysis, which already uses the installed fork directly.
