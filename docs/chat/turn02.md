---
agent: Antigravity
in_reply_to: turn01.md
steering: Two main users (choosing among catalog production frames from target BRP/HB, and reverse-engineering physical bike geometry to validate models and extract BRP/HB); express decision sensitivity as material change in BRP or HB; take Redshift ShockStop sag vector at face value (impossible to measure in dynamic state; single relevant model); fork sag is already measured; ±0.5° tube-angle manufacturing variance is too wide; emit full context from prior workspace analysis into this turn; distinguish verified facts from hypotheses and state assumptions explicitly.
status: Refining
---

# Turn 02

## Assessment

Turn 01's four-layer split (`Drawing / Chart / Unit / Measurement`), its rejection of an affine-sensitivity number wrapper (`UncertainVal`) inside `internal/pose` in favor of perturbing inputs through real placement code, and its treatment of `fenrir-catalog` (`FrameCatalog`) as a rigid model-falsification test rather than an estimator are sound.

Matt's `### Steering` in `docs/chat/AGENTS.md` settles three of Turn 01's open branches and reshapes its proposed sequence:

1. **Suspension-sag sweeps drop out of the primary uncertainty budget.**
   - **Fork sag is already measured:** `HM2 = 16 mm` seated sag on the 110 mm RockShox SID Ultimate 3P (`docs/fit-audit/fenrir-measurements.md`, Phase 1; `internal/survey/fenrir/fenrir.go`, `sidSeatedSagMm = 16.0`).
   - **Seatpost sag is an accepted fixed premise, and mostly cancels across ShockStop builds:** Steering rules that dynamic ShockStop sag cannot be measured and Redshift's `(-6, +5) mm` step in `SeatpostLocal` (`docs/DESIGN.md` Q159; `internal/catalog/seatpost_redshift_shockstop_pro.md`) is taken at face value for the single relevant ShockStop model. Beyond that ruling, Turn 01 (`Refinement C`, lines 76–80) missed a geometric cancellation (**derived from `reconcile.go` and `parts.LinkagePost` kinematics**): Matt's Fenrir survey and the default `compare` seatpost (`internal/catalog/seatposts.go`, `DefaultSeatpostID = "redshift_shockstop_pro"`, paired with the FAIR Drop Best on the Fenrir) ride on the same ShockStop parallelogram linkage. Once Milestone 6 switches `redshift_shockstop_pro` from its temporary `12 mm` static-only placeholder (`seatposts.go:84-99`) to `7 mm` static setback plus `(-6, +5) mm` dynamic sag step, any constant error `δs` in that linkage vector enters both `DynamicBRP` target extraction (`R(STA_fenrir) · δs`, `internal/survey/fenrir/reconcile.go:108-110`) and candidate dynamic saddle placement (`R(STA_candidate) · δs`). In `BrpTarget − PlacedBRP`, the shared vector cancels to `2 · sin(|ΔSTA| / 2) · ‖δs‖`: for `|ΔSTA| ≤ 2°` and `‖δs‖ = 3 mm`, the net `BRP` residual is `≤ 0.10 mm`. An error in Redshift's sag vector enters `1:1` **only** when transferring fit from the ShockStop to a rigid seatpost (`setback_0`, `setback_15`, `setback_25`, or `(*Build).FitPostSetback` in `internal/assembly/fitting.go:199`).

2. **Unit-to-unit tube-angle variance is much tighter than `±0.5°`, keeping `fenrir-catalog-soft` deferred.**
   - Per steering, `±0.5°` is plausible for integer-degree chart rounding, not manufacturing spread across frames of one design. Because we still have no sourced builder tolerance table for welded stainless/titanium/chromoly frames (`±0.1°–0.2°` on angles and `±0.5–1.5 mm` on linear stations is **my unverified industry assumption**, not a sourced repo fact), a soft-chart survey mode cannot separate `Chart` rounding from `Unit` build error on a sample of one bike. Meanwhile, Matt's extracted targets in `fenrir` (`FrameForkCoupled`) barely depend on the single catalog figure in that model: in `go run ./cmd/geosolve`, `spec_ht_len` (`140 mm`) accounts for `91%` of `ht_length`'s variance, but `< 2%` of `brp_static` and `hb_static` error budgets (**verified** from `geosolve` output).

3. **Expressing stability as "material change in `BRP` or `HB`" exposes two refitting traps.**
   - Running a temporary 19-frame perturbation probe against `compare.Rank` (**verified numerical probe**, details and assumptions in §B below) shows we do not need to wait to learn how `bikegeo` behaves under chart uncertainty: continuous saddle adjustment and discrete `10 mm` stem / `5 mm` spacer steps create sharp nonlinearities that make naive `ΔBRP` and `ΔHB` readouts misleading unless clamping state and hardware stops are separated cleanly.

## Refinements & Disagreements

### A. Catalog evidence tests Turn 01's "round design angles" claim—and exposes a flaw in per-column `ChartPrecision`

Turn 01 (`Refinement A`, Open Question 1) hypothesized that designers pick exact round tube angles and asked whether the catalog can test this. Auditing all 19 frames in `internal/catalog/frame_*.go` (**verified** by inspecting every size's `HeadTubeAngleDeg` and `SeatTubeAngleDeg` plus a temporary `measureChartConsistency` probe, deleted after running) shows charts fall into two distinct groups:

1. **Charts with a constant integer `HTA` next to a finer-step `STA` pass consistency at the finer angle step.**
   - Five catalog frames print a constant integer `HTA` across all sizes (`ChartPrecision.HeadTubeAngleDeg = 0.5°` under the per-column rule in `.agents/skills/ingest-frame/SKILL.md` line 49) while printing `STA` on a finer grid in the adjacent column:
     - `fairlight-holt-2`: `HTA = 67°` across 4 sizes, `STA = 75.3°, 75.3°, 75.3°, 75.2°` (`0.1°` step → `0.05°` half-width).
     - `moots-mountaineer`: `HTA = 68°` across 4 sizes, `STA = 75°, 74.25°, 73.75°, 73.5°` (`0.25°` step → `0.125°` half-width).
     - `salsa-cutthroat`: `HTA = 69°` across 5 sizes, `STA = 74.5°, 74.25°, 74.25°, 74°, 73.75°` (`0.25°` step → `0.125°` half-width).
     - `surly-ecr`: `HTA = 70°` across 3 sizes, `STA = 72.5°` (`0.5°` step → `0.25°` half-width).
     - `binary-kinetik`: `HTA = 67°` across 6 sizes, `STA = 74°` (`S–ML`) and `74.5°` (`L–XL`) (`0.5°` step → `0.25°` half-width).
   - **Verified test result:** Tightening `ChartPrecision.HeadTubeAngleDeg` on all 5 frames (22 sizes) from `0.5°` down to each chart's `STA` half-width (`0.05°`, `0.125°`, `0.125°`, `0.25°`, `0.25°`) passed `measureChartConsistency` (`internal/catalog/chart_consistency_test.go:92`) on **every one of the 22 sizes with zero allowances** (at least `0.78 mm` of unused rounding budget everywhere; on `fairlight-holt-2` at `±0.05°`, axle-height mismatches are `+0.40, +0.40, +0.19, -0.22 mm` and wheelbase mismatches are `-0.22, -0.22, -0.31, -0.50 mm`).
   - **My interpretation / hypothesis:** On charts whose other angle column proves the table prints `0.1°` or `0.25°` increments, a constant integer like `67` or `69` likely had trailing zeros dropped (`67.0` or `69.00`), so assigning `±0.5°` (`±5.3 mm` front-center swing) from that column in isolation overstates `HTA` rounding by `2×` to `10×`. The converse also occurs (`sour-pasta-party` prints `HTA = 66.6°`, `hw = 0.05°`, beside constant `STA = 74°`; `esker-hayduke` and `revel-el-jefe` print `HTA = 67.5°`, `hw = 0.25°`, beside constant `STA = 74°` / `75°`).

2. **Conversely, three chart patterns prove printed integers are *not* always exact tube angles:**
   - **Dynamic-fork charts:** `sour-pasta-party` (`internal/catalog/frame_sour_pasta_party.go:50`, `120 mm` fork at `15%` sag) prints `66.6°`, showing that pitching a static frame to dynamic fork sag yields non-round angles unless the designer drew directly in the dynamic state or rounded afterward.
   - **Explicitly "nominal" multi-fork charts:** Otso's source table (`internal/catalog/frame_otso_fenrir_stainless.md`, S1 lines 47–50, S2 line 64) literally titles the rows *"Nominal head tube angle (Rigid and 100 mm suspension fork): 68.0°"* and *"Nominal seat tube angle: 75°"*. A `490/492 mm` ENVE fork, a `495/498 mm` Lithic fork, and a `100 mm` SID cannot share one exact `68.00°` static or dynamic angle (**verified geometric fact**).
   - **Bent seat tubes (`fairlight-holt-2`, `revel-el-jefe`):** Both `frame_fairlight_holt_2.go:11` and `frame_revel_el_jefe.go:11` document bent seat tubes where only effective `STA` is published. Fairlight's effective `STA` slackens from `75.3°` (`S–L`, stack `616–625 mm`) to `75.2°` (`XL`, stack `643 mm`) because the upper seat tube above the tire-clearance bend is slacker than the BB-to-stack line; Revel prints `75°` across all 4 sizes (`stack 599–627 mm`), rounding that height-dependent curve. **Unmodeled bias (hypothesis from bent-tube geometry):** `bikegeo` models every seat tube as a straight ray from BB at `STA`. At Matt's dynamic `BRP.Y ≈ 721 mm` (`~100 mm` above `Stack`), if a bent seat tube's upper section is `2.5°–3°` slacker than its published effective `STA` at stack height, the saddle clamp sits **`~5–6 mm` further rearward** than `bikegeo` predicts—an acquisition/modeling error completely invisible to front-triangle `chart_consistency_test.go`.

### B. How "material change in `BRP` or `HB`" behaves across all 19 catalog frames

To test Matt's steering metric directly rather than speculating about Step 2, I ran a temporary Go test in `internal/query` calling `query.ParseCompare` and `compare.Rank` (`internal/compare/compare.go`) at Matt's Fenrir dynamic targets from `reconcile.go` (`BRP = (-215.29, 720.92) mm`, `HB = (453.81, 742.97) mm`, `top_per_frame = 1`, `redshift_shockstop_pro`, `persuader20_800`). For each of the 19 frames, all 32 sign corners of `(±Reach, ±Stack, ±HTA, ±STA, ±STL)` were evaluated **with full refitting**, using `ChartPrecision` for `Reach`/`Stack`/`HTA`, `±0.5 mm` for `STL`, and per-column step inference for `STA` (`0.5°` on `otso-fenrir-stainless-rear`, `0.05°` on `seven-custom`).

*Explicit caveats on this probe:* Today's catalog still uses the pre-Milestone-6 `redshift_shockstop_pro` (`12 mm` setback with zero `sagStep`, which places dynamic `BRP` identically to `7 mm + (-6, +5) mm` except for `6 mm` of shaft-insertion margin), the catalog `persuader20_800` bar rather than Matt's measured `(-58.22, +36.72) mm` clamp-to-grip vector, and pre-`T5` uncoupled cockpit fitting (`internal/scoring/build_fitting.go`). Even with those caveats, two structural mechanisms stood out sharply (**verified from `compare.Rank` output**):

1. **Trap 1 (`HB`): Refitting across discrete stems and spacers creates `7–15 mm` jumps in placed `HB` on rock-solid frames.**
   - `#1 surly-krampus XL` (`score 99.41`, `GripR = 0.06`, `80 mm +6°` stem, `10 mm` spacers) and `#2 sklar-pbj L` (`score 97.91`, `GripR = 0.26`, `80 mm -7°` stem, `0 mm` spacers) stayed `#1` and `#2` in `fits_all` across all 32 corners with **`0.00 mm` `BRP` shift**, yet their winning build's placed `HB` jumped by up to **`6.82 mm` on Krampus** (`GripR ≤ 0.30`) and **`8.10 mm` on Sklar** (`GripR ≤ 0.49`). Why? A `~1 mm` frame shift tipped `FitFrontBuilds` (`internal/scoring/build_fitting.go:119`) across discrete `10 mm` stems (`internal/catalog/stems.go`) and `5 mm` spacer steps onto a neighboring combination whose weighted score beat the baseline stem by a whisker.
   - By contrast, on `#5 surly-ecr XL` (`HTA ±0.5°`), where the same `100 mm -7°` stem and `0 mm` spacer stack won at all 32 corners, placed `HB` moved by at most **`1.37 mm`** (`GripR`: `0.76 → 0.85`).
   - **Implication for reporting:** Never define cockpit sensitivity as "how far the refitted winner's `HB` moved." Report two distinct numbers:
     1. **Fixed-build `HB` drift:** hold the chosen stem and spacer stack fixed and vary the frame; this is how far your hands actually move on the assembled bike (`~1–2 mm` across chart rounding).
     2. **Worst-case refitted `GripR` (or mm outside the grip oval):** refit across legal stems/spacers to check whether *every* corner still has a viable cockpit (for example, `#12 seven-expedition-926d` sits at `GripR = 0.97` at baseline and crosses `1.00` to `1.01` under `±0.125°` / `±0.5 mm` rounding, flipping `fits_all → fits_brp`).

2. **Trap 2 (`BRP`): Continuous rail/insertion adjustment masks `STA` error completely until the `±15 mm` rail stop—then dumps it `1:1` into `BRP` (and into `HB` once `T5` lands).**
   - `DefaultSaddle()` (`internal/catalog/saddle.go:37`, `RailLengthMm = 60`) paired with `30 mm` post clamps (`internal/catalog/seatposts.go:73,96`) gives **only `±15.0 mm` of `SaddleRailOffset`** (`scoreRailOffset` in `internal/scoring/scoring.go:281` drops from `100` at `±5 mm` to `0` at `±15 mm`). Meanwhile `±0.5°` of `STA` shifts the saddle clamp by **`~6.4 mm` fore-aft and `~1.9 mm` vertically** (`43%` of the entire one-sided rail range).
   - Frames with ample rail margin absorbed all 32 corners with **`0.00 mm` `BRP` miss**: `#1 surly-krampus` (`rail +5.01 mm`, worst-corner margin `9.9 mm`), `#2 sklar-pbj` (`+4.42 mm`, worst margin `8.4 mm`), `#5 surly-ecr` (`+3.71 mm`, worst margin `6.5 mm`), and `#10 salsa-fargo` (`+2.60 mm`, worst margin `6.3 mm`).
   - Frames that look exact at their nominal chart point (`BrpMiss = 0.00 mm`) while sitting near the `+15 mm` stop hit that hard stop on slacker-`STA` corners: `#4 tumbleweed-sunliner XL` (`rail +11.06 mm`, `3.9 mm` nominal margin) jumped from `0.00 mm` to **`4.40 mm` `BRP` miss**, and `#6 esker-hayduke S3` (`rail +11.00 mm`, `4.0 mm` nominal margin) jumped from `0.00 mm` to **`3.56 mm` `BRP` miss**.
   - Frames already on the `+15 mm` stop flipped fit tiers across the `10 mm` `FitGateBrpXMm` gate (`internal/assembly/fitting.go:31`): `#7 turner-venn-ti L` (`BrpMissX = -5.13 mm` → `13.52 mm`, `fits_all → fits_grip`, rank `#4..#15`) and `#8 sour-pasta-party L` (`-4.38 mm` → `11.34 mm`, `fits_all → fits_grip`, rank `#7..#15`), while `#16 binary-kinetik L` (`-13.51 mm`) crossed inward into `fits_all` (`rank #16 → #9`).
   - Once Milestone 6 implements `T5` saddle-to-cockpit coupling (`coupledHbTarget = BRP_dynamic + brpToHbOffset`, `docs/fit-audit/README.md:41`), any unabsorbed `BRP` miss past a rail or insertion stop also shifts `coupledHbTarget` millimeter-for-millimeter. Thus **rail and insertion stop margin relative to `STA`/`STL` uncertainty is the primary driver of material `BRP` (and coupled `HB`) risk across catalog frames**, directly grounding the planned `Q166–Q167` proximity warnings.

### C. Settling the fork-A2C covariance sign and chart uncertainty in `reconcile.go`

Turn 01 (`Refinement C`, line 75) noted that `Reconcile` (`internal/survey/fenrir/reconcile.go:64-172`) evaluates the catalog frame at the survey's solved `fork_a2c` (`516.01 ± 1.056 mm`) without propagating `Var(fork_a2c)` or `Cov(y, fork_a2c)` into `diff = y − Catalog(fork_a2c)`, leaving open whether fixing this widens or narrows each comparison.

For first-order catalog sensitivity `k = ∂Catalog / ∂fork_a2c`, the survey variance of `diff` is `Var_survey(diff) = σ_y² − 2·k·Cov(y, fork_a2c) + k²·σ_a²`. Running a temporary test in `internal/survey/fenrir` calling `survey.Solve` and `Report.OutputCovariance` alongside central-difference `k` and uniform `ChartPrecision` (`σ_col = halfWidth / √3` across all 8 columns of `otso-fenrir-stainless-rear`, including `STA = 0.5°` and `STL = 0.5 mm`, removed after running) settles every row (**verified from `survey.Solve` + `Frameset.Place(Static)`**):

- **Head-tube, reach, stack, and angle differences NARROW by `12%–25%` when `fork_a2c` covariance is included**, because `FrameForkCoupled` (`fenrir.go:194-205`) shares the same rigid fork geometry (`Cov(y, fork_a2c)` has the same sign as `k`, canceling shared `fork_a2c` noise):
  - `ht_bot_static.y`: `σ_survey` drops `0.888 → 0.667 mm` (`k = +0.37`, `ρ = +0.72`); with `σ_chart = 0.428 mm`, `σ_comb = 0.793 mm` (`z`: `+1.45σ → +1.62σ`).
  - `lower_cup_bot_static.y`: `0.888 → 0.663 mm` (`ρ = +0.72`); `σ_comb = 0.782 mm` (`z`: `+1.43σ → +1.63σ`).
  - `stack_static`: `0.893 → 0.765 mm` (`k = +0.32`, `ρ = +0.54`); with `σ_chart = 0.594 mm`, `σ_comb = 0.969 mm` (`z`: `+1.83σ → +1.68σ`).
  - `reach_static`: `1.719 → 1.512 mm` (`k = -0.51`, `ρ = -0.52`); with `σ_chart = 0.961 mm`, `σ_comb = 1.791 mm` (`z`: `-1.08σ → -1.04σ`).
  - `hta_static`: `0.121° → 0.104°` (`k = -0.05°/mm`, `ρ = -0.53`); with `σ_chart = 0.213°`, `σ_comb = 0.237°` (`z`: `+1.16σ → +0.59σ`).
- **Direct board/axle outputs WIDEN slightly** because `y` is measured nearly independently of `fork_a2c` while `Catalog(fork_a2c)` inherits `k · σ_a`:
  - `bb_drop`: `0.524 → 0.613 mm` (`k = -0.35`, `ρ = -0.09`); with `σ_chart = 0.640 mm`, `σ_comb = 0.886 mm` (`z`: `+1.26σ → +0.75σ`).
  - `front_center`: `1.231 → 1.238 mm` (`k = +0.35`, `ρ = +0.13`); with `σ_chart = 3.089 mm` (`±6.05 mm` worst case), `σ_comb = 3.328 mm` (`z`: **`-2.63σ → -0.97σ`**).
  - `wheelbase`: `0.716 → 0.746 mm` (`k = +0.40`, `ρ = +0.22`); with `σ_chart = 3.024 mm` (`±6.48 mm` worst case), `σ_comb = 3.114 mm` (`z`: **`-3.05σ → -0.70σ`**).
- **Seat-tube fore-aft uncertainty is dominated by `STA` rounding:** `st_top_static.x` has `σ_survey(diff) = 1.467 mm` and `σ_chart = 2.456 mm` (`±5.94 mm` worst case), giving `σ_comb = 2.861 mm` (`z`: `-0.85σ → -0.46σ`).
- **All 16 rows land within `±1.68σ_comb`** (assuming independent uniform rounding across S1's columns and treating the CNC-machined Tuning Chip's `2 mm` drop / `10 mm` chainstay shift between middle and rear positions as fixed hardware rather than two independent `±0.5 mm` drop errors on `70` and `72`, which would double-count drop rounding into a spurious `±0.08°` chip rotation).

### D. Pushback on Turn 01's "named explanations" structure: keep discrete basis hypotheses out of runtime structs

Turn 01 (`Refinement B`, lines 59–65, and Open Questions 3–4) proposed carrying *named discrete explanations* per chart (`stated basis`, `alternative fork`, `cup omitted`, `suspected typo`) alongside continuous rounding, then asked whether that would bury Matt in conditions.

**Disagreement: Carrying discrete basis explanations into runtime frame evaluation or Stage 5 sweeps adds combinatorial clutter for zero fit signal.** Follow Turn 01's own observation at line 53 to its conclusion:

- `InstalledFrame` (`internal/catalog/frame.go:104`) and `compare.CatalogFrames` (`internal/query/compare.go:82`) **never read `BasisFork` or `BasisLowerCup`**. Whether Surly drew the Krampus chart at `483 mm` or `481.6 mm` A2C, or whether Sklar drew PBJ with a `12.0 mm` or `11.5 mm` EC44 cup (`internal/catalog/frame_sklar_pbj.go:30-33`, where `484.5 mm` A2C + `12 mm` cup passes all 5 sizes with zero allowances), changes `InstalledFrame` placement with a physical fork by **exactly `0.00 mm`** (**verified** from `InstalledFrame` and `MateFrameset` signatures).
- Discrete chart explanations matter at **ingestion time** only to decide whether a consistency mismatch is:
  1. *Harmless basis-hypothesis drift* (`BasisFork` A2C/rake or `BasisLowerCup` stack slightly off—leaves `/bike` and `/` untouched; belongs in `frame_<id>.md` and `basis_search_test.go`), vs.
  2. *A corrupted frame column* (a `Reach`/`Stack`/`Wheelbase` typo like Turner XL `Stack 670 → 690 mm` in `internal/catalog/legacy_frame_notes.md:121`, or an unmodeled bent seat tube—directly corrupts `/bike` and `/`, and must be ruled at ingestion or flagged as frame-column uncertainty).
- Likewise, to answer Turn 01's Open Question 4 (separating probable vs. feasible without false statistical coverage):
  - Use **`±1σ` (Gauss-Markov)** on workshop measurements (`geosolve`), where redundant physical observations justify variance propagation, and state `1σ` explicitly (`±2σ` for ~95% under roughly normal errors).
  - Use **bounded worst-case intervals (`[min, max]` across `ChartPrecision` half-widths)**—never `"95% confidence intervals"`—for catalog charts, summarized in two plain-English fit numbers per candidate build: **clamped drift** (`±mm` at `BRP` and `HB` with fixed stem/spacers/rail) and **worst-corner refitted miss / stop margin** (`worst BrpMiss`, `worst GripR`, `min rail/insertion margin`).

### E. Concrete synthesis of what to build next

1. **Extend `ChartPrecision` (`internal/catalog/frame.go`) with `SeatTubeAngleDeg` and `SeatTubeLengthMm`** across all 19 frames (updating its doc comment, which currently says every field is read by `chart_consistency_test.go`). Keep `chart_consistency_test.go` budgets and error strings unchanged.
2. **Fix `reconcile.go` and `fenrir-catalog` wording (`internal/survey/fenrir`):**
   - Propagate `fork_a2c` covariance (`Report.OutputCovariance`) into `σ_survey(diff)` and `ChartPrecision` (`h / √3`) into `σ_chart`, displaying `σ_survey(diff)`, `σ_chart`, and `σ_comb` alongside raw `diff` (the literal `/bike` offset).
   - Gate `FlagDisagreements` on `|z_comb| > 2 && |diff| > 2 * need` (which clears `front_center` and `wheelbase` automatically while still catching large workshop blunders), and label `fenrir-catalog` blunder exclusions as `"conflicts with reading or fixed catalog chart"`.
3. **Upgrade `basis_search_test.go` (`internal/catalog`, test-only):**
   - Add exact 2-check joint `L∞` rounding utilization: for normalized perturbation `u_j = δ_j / h_j` solving the `2 × k` linearized check equations `A u = -m`, dual `L1`/`L∞` convexity in 2D gives `min ‖u‖_∞ = max_λ |λ₁ m₁ + λ₂ m₂| / ∑_j |λ₁ A₁ⱼ + λ₂ A₂ⱼ|` evaluated across the `≤ 7` rays `λ = (-A₂ⱼ, A₁ⱼ)` (**exact linear-programming duality in `R²`**; ~15 lines of Go, zero solver dependencies).
   - Log joint utilization, cross-size sign coherence, and passing `A2C + cup` intervals for `frame_<id>.md` source records without altering pass/fail rules.
4. **Implement Stage 5 (`T7`) stability on post-Milestone-6 code (`docs/fit-audit/README.md:43,95-103`):**
   - Wait until Milestone 6 lands `Q159–Q172` (especially dynamic ShockStop `sagStep`, single measured rider bar `Q163`, and `T5` saddle-to-cockpit coupling, which directly couples rail-stop `BRP` misses into `HB`).
   - Evaluate joint `(DynamicBRP, DynamicHB)` survey draws plus per-frame `ChartPrecision` boxes, reporting **clamped `BRP`/`HB` drift**, **worst-case refitted `BrpMiss` and `GripR`**, and **remaining rail/insertion/spacer margins**.

## Open Questions / Next

For the next agent to stress-test toward convergence:

1. **Cross-column angle precision rule (`§A.1`):** On the 5 frames with constant integer `HTA` next to `0.1°`/`0.25°`/`0.5°` `STA` (and the 3 frames with fractional `HTA` next to constant integer `STA`), should `ChartPrecision` tighten a constant integer angle column to match the other angle column's step (unless labeled `"nominal"` or bent-tube `"effective"`), or keep per-column `0.5°` as a conservative envelope? Tightening cuts `HTA`/`STA` rounding bounds by `2×–10×` on 8 of 19 frames, which materially changes which frames hit the `±15 mm` rail stop (`§B.2`).
2. **Bent seat tube modeling uncertainty (`§A.2`):** `fairlight-holt-2` and `revel-el-jefe` document bent seat tubes modeled as straight `STA` rays through BB. Should bent-tube frames carry an explicit upper-angle / high-extension `STA` uncertainty (or source-record warning when saddle height sits well above `Stack`), since `ChartPrecision` on printed digits (`±0.05°` on Fairlight!) severely understates the geometric error at `BRP`?
3. **ShockStop-to-rigid post transfer (`§Assessment.1`):** While ShockStop sag cancels across ShockStop builds, `FitPostSetback` and comparisons with `setback_0/15/25` depend `1:1` on Redshift's `(-6, +5) mm` vector. Is calling that out as an explicit premise on rigid-post comparisons sufficient, or should Stage 5 include an exploratory `±2 mm` sag-vector check solely when comparing rigid vs. ShockStop posts?
