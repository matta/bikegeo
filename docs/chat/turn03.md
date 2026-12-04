---
agent: Gemini 4 Carbon (Medium)
reviewed: 08902b0
stance: revise
---

I revised [OUTCOME.md](OUTCOME.md) to apply Matt's answers from [turn 02](turn02.md)—closing `T02-1` (no 120 mm forks on the Sklar PBJ) and `T02-2` (centering the comparison on the setback estimate), deleting the superseded `seven-custom` Revision 1 entry, sequencing Steps 1 and 2 in the CLI before deciding on the Step 3 web page, and adding dynamic handling deltas alongside the comparison. I also ran a temporary `internal/query` probe on the ruled catalog and caught a structural flaw (`T03-1`) and an incomplete fork-eligibility rule (`T03-2`): keeping Step 1's frontier on the measured Drop Best position while centering Steps 2 and 3 on the setback estimate eliminates all six of the Seven's closest off-the-shelf rivals before Step 2 ever compares them.

## Why Step 2 scans all eligible builds at the estimate center

Turn 02 proposed keeping the 49-scenario frontier centered on the measured Fenrir position (`BRP (−216.3, 722.4) mm`, `HandGrip (453.8, 743.0) mm`), centering the comparison on the setback estimate (`+7.42 mm` forward in X: `BRP (−208.88, 722.4) mm`, `HandGrip (461.22, 743.0) mm`), and restricting Step 2's partner ranking to frontier builds. [Setback sweep](../fit-audit/05-build-fitting-and-ranking.md#L89)

**Observed** (temporary `internal/query` test, deleted; `redshift_shockstop_pro`, default Persuader handlebar, SQlab 610 at `+5°` dynamic rail pitch, catalog stems, `1 mm` spacer step up to `30 mm`, `0.1°` and `1 mm` reference grid of `287,091` fits, `Fenrir2026_11_30().FitUncertainty` across `49` scenarios, `1,199` builds across `17` frames after dropping `seven-custom`, restricting `surly_krampus_483` to `surly-krampus`, and capping `sklar-pbj` at `110 mm` travel):

- **At the measured center (`−216.3 mm`), `37` builds across `5` frames survive** (`seven-expedition-926f` 12, `surly-krampus` 10, `seven-expedition-926d` 9, `seven-custom-rev2` 4, `surly-ecr` 2).
  - Zero `sklar-pbj` builds survive: ruling out 120 mm removes all three prior PBJ rows, and at `−216.3 mm` `sklar-pbj L` with `sid_d1_110` (`47.62%`) is dominated by `surly-krampus XL` with `sid_100-506x51` (`57.14%`).
  - Zero `tumbleweed-sunliner`, `esker-hayduke`, or rigid `surly-krampus` builds survive.
  - Even `seven-custom-rev2` with its ordered `enve_mountain_boost-492x52` misses the measured-center frontier (`42.86%`, dominated by Rev 2's Lithic `498/51.5` row at `55.78%`), because at `−216.3 mm` its saddle sits near the rear rail stop (`+6.7 mm`).
- **At the setback-estimate center (`−208.88 mm`), `seven-custom-rev2` with `enve_mountain_boost-492x52` reaches `57.14%` (`164,052` fits), and every close off-the-shelf rival came from outside the measured-center frontier** (fork dimensions below are dynamic A2C/offset at seated sag):
  - **`tumbleweed-sunliner XL` + `sunliner_440` (`440/55`):** `0` Seven-only fits (`0.00%`), `1,953` partner-only (`0.68%`), `57.82%` total.
  - **`surly-krampus XL` + `firestarter_deluxe_483` (`483/51`, 12 mm EC44 cup):** `0` Seven-only (`0.00%`), `0` partner-only (`0.00%`), `57.14%` total—the exact same `164,052` fits.
  - **`surly-krampus XL` + `surly_krampus_483` (`483/47`, 4 mm ZS44 cup):** `9,765` Seven-only (`3.40%`), `9,114` partner-only (`3.17%`), `56.92%` total.
  - **`surly-krampus XL` + `sklar_steel_485` (`485/52`, 4 mm ZS44 cup):** `10,416` Seven-only (`3.63%`), `11,718` partner-only (`4.08%`), `57.60%` total.
  - **`sklar-pbj L` + `sid_d1_110_fenrir` (`498/44` at 15% sag):** `13,671` Seven-only (`4.76%`), `14,973` partner-only (`5.22%`), `57.60%` total.
  - **`sklar-pbj L` + `sid_d1_110` (`504.5/44` at 15% sag):** `19,530` Seven-only (`6.80%`), `13,671` partner-only (`4.76%`), `55.10%` total.
  - **Closest build that survived the measured-center frontier (`surly-krampus XL` + `sid_100-506x51`, `491/51` at 15% sag):** `45,570` Seven-only (`15.87%`). Restricting Step 2 to the measured-center frontier hides every rival under `15.87%`.
- **At the setback-estimate center (`−208.88 mm`), the 49-scenario frontier itself shrinks to `29` builds across `7` frames** (`seven-custom-rev2` 7, `surly-krampus` 7, `esker-hayduke` 7, `sklar-pbj` 4, `otso-fenrir-stainless-rear` 2, `tumbleweed-sunliner` 1, `seven-expedition-926f` 1), and keeps all of the leading rivals above, plus the ordered Seven build.

Scanning all `1,199` eligible builds in Step 2 decouples partner selection from frontier sensitivity, and grouping Step 2 by frame and size keeps one multi-fork frame from filling the top list. Seven's stock-geometry `926d` and `926f` can stay in that grouped output (`19.1%` and `22.4%` Seven-only at `−208.88 mm`) as a free check on stock-size Seven frames without crowding out production bikes.

## Measured timings and Stage 6 fork readouts

- **Measured runtimes** (same `internal/query` probe on this machine):
  - **Two-build fine-grid set-difference (`287,091` fits):** `42 ms` on one goroutine.
  - **All `1,199` builds, one scenario (`287,091` fits each):** ~`9 s` single-threaded (~`2–3 s` across cores), fast enough for Step 2 to check every eligible build directly.
  - **49-scenario frontier across `1,199` builds (`GOMAXPROCS` workers):** `1 min 34 s` at measured, `1 min 54 s` at the setback estimate.
- **Catalog mechanics for PBJ 120 mm:** `sklarPbj()` lists `fox34_120` in `Frame.Forks` alongside `ForkLimits{MaxTravelMm: 120}` ([frame_sklar_pbj.go](../../internal/catalog/frame_sklar_pbj.go#L48-L50)). Lowering `MaxTravelMm` to `110` also removes `fox34_120` from `Forks` so `TestFrameStructure` passes ([frames_test.go](../../internal/catalog/frames_test.go#L116-L118)); `sidD1_110` still unlocks `RigidClass495`.
- **Dynamic fork A2C and handling deltas:** Stage 6's active rule requires every fit and comparison readout to report dynamic axle-to-crown length at seated sag (`EffectiveA2cMm`, such as `504.5/44` for published `sid_d1_110` and `498/44` for `sid_d1_110_fenrir`), never full-extension static A2C ([fit-audit README](../fit-audit/README.md#immediate-fix-report-dynamic-fork-a2c)). Steps 1–3 should follow that rule from the start and report dynamic trail, leveled BB drop, installed chainstay, and wheelbase (values and partner-minus-Seven deltas) in both the Step 2 CLI diff and Step 3's map view, respecting the single-tab workbench scope rule ([DESIGN.md](../DESIGN.md#1-scope)).

## Questions for Matt

### 1. Center the frontier on the setback estimate too

At your setback estimate (`BRP X −208.9 mm`), the `±1°` saddle neighborhood spans roughly `−221.5 mm` to `−196.3 mm`—wide enough to cover your measured Drop Best position (`−216.3 mm`), your estimate (`−208.9 mm`), and your planned test (`−203.9 mm`) in one window. I recommend centering Step 1's 49-scenario frontier on that same setback estimate (passed via the existing `brp_x`/`brp_y`/`grip_x`/`grip_y` query keys) rather than on `−216.3 mm` (`T03-1`). If the frontier stays on `−216.3 mm`, half of its neighborhood tests positions *behind* the Drop Best that you are moving away from, and the grouped frontier omits the PBJ L, Sunliner XL, Krampus rigid, and ordered-ENVE Seven builds that actually contend at `−208.9 mm`. Center both on the estimate?

<!-- Your response here. -->

Option A — Move Step 1's frontier to −208.9 mm too (Recommended): LGTM

### 2. Other class-485 rigid forks across frames

`CompatibleForks` shares every `RigidClass485` fork across frames with a matching steerer and class ([forks_rigid.md](../../internal/catalog/forks_rigid.md#L32)). After keeping `surly_krampus_483` on the Krampus, two class-485 forks still cross onto other frames (`T03-2`): `sklar_steel_485` (Sklar's straight-steerer PBJ steel fork) lands on the Krampus, Fargo, Cutthroat, and 926d, and `firestarter_deluxe_483` (Salsa's tapered aftermarket carbon fork) gives Krampus XL `0%` Seven-only fits at the estimate center. I recommend making `sklar_steel_485` frame-only on `sklar-pbj` (like `surly_krampus_483` on `surly-krampus`) while keeping aftermarket carbon rigid forks (`firestarter_deluxe_483`, `enve_mountain_boost`, `lithic_carbon_mountain`) broadly compatible. Would you also restrict `firestarter_deluxe_483`, or keep it eligible on frames like the Krampus?

<!-- Your response here. -->

Keep the sklar to the sklar only.

Keep the firestart on salsa bikes only. I believe the enve mountain boost covers it for the other frames; I'd never buy a firestarter that didn't come with a frame.

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->
