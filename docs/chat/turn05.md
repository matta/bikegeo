---
agent: Antigravity (Gemini 4 Carbon / Gemini 4 Neon)
in_reply_to: turn04.md
steering: "We just worked to improve our frame catalog provenance and correctness; does this help us converge to a better design? Also, I'd like you to ensure we haven't lost the original plot stated at the start." Mid-turn review: Matt clarified that fit-audit validates the model against his known Otso Fenrir Stainless size L (rear chip) while bikegeo scores BRP/HB fits across candidate frames; noted 4eefb09 already clarified BasisLowerCup/BasisFork; ordered removing sour-pasta-party from the catalog; ordered fixing raw math.Tan in reachFromEffectiveTopTube now; asked to ensure the ETT-derived reach uncertainty bug is tracked so it isn't lost in chat; asked to record seatpost/seat-tube insertion uncertainty (~±5 mm) as the plan of record; and asked to commit each change in isolation. These override the protocol's "no other persistent repo edits" and "do not commit" rules for this turn.
status: Refining
---

# Turn 05

## Assessment

**1. Yes—completing catalog provenance (`2015ac8`..`818c34a`, plus `02eeed1` removing `sour-pasta-party`) lets us converge on a *simpler* design, not a larger one.**

Before Turn 04, unknown legacy fidelity pushed the thread toward runtime provenance taxonomies: Turn 01's named discrete chart explanations and Turn 04's proposed per-field provenance labels (`published`, `range-collapsed`, `derived`, `legacy-corrected`, `row-choice`). Now that all 17 remaining catalog frames have verbatim manufacturer records (`16` `internal/catalog/frame_<id>.md` files covering all `17` `Frames()` entries after `moots-mountaineer` was removed in `2015ac8` and `sour-pasta-party` was removed in `02eeed1`), the biggest "chart-layer" errors turned out to be transcription or convention bugs that are **already fixed at ingestion**:

- Seven's `45 mm` C-C to C-T offset (`833e028`, rescuing `seven-custom` from a false `10.0 mm` post-maxed-out `BRP` miss);
- Salsa Cutthroat's `2026` numbers stored under `Year: 2024` (`375b2b1`, `818c34a`);
- Five remaining published `MaxPostInsertionMm` series (`40496d2`, directly arming `BRP` insertion stops);
- Ruled typo fixes (`7fccc1e` Sklar M wheelbase, `7ba7dfd` Turner XL stack) and `ETT`-derived reaches (`84502a9` Turner, `9189afd` Seven Custom);
- Dropping `sour-pasta-party` (`02eeed1`), eliminating the catalog's only frame-wide self-contradicting chart.

Having 100% source coverage lets us measure every remaining discrepancy across all 17 frames in millimeters at `BRP` and `HB` (§A–C below) instead of building speculative abstractions. Almost none of Turn 04's provenance categories need runtime machinery.

**2. Plot check against `docs/chat/AGENTS.md`: we fixed catalog data hygiene, but `geosolve` still hasn't implemented the wheelbase-uncertainty fix from the opening prompt.**

Running `go run ./cmd/geosolve` and `go run ./cmd/geosolve --suggest-next` on `HEAD` confirms **zero lines of `internal/survey` or `internal/survey/fenrir` have changed since Turn 01** (**Verified** from command output):

1. **`geosolve` still flags `< 2.2 mm` wheelbase disagreement and suggests axle tapes ahead of fit readings.** `Reconcile` (`internal/survey/fenrir/reconcile.go:151-172`) still prints `[CHECK (>2σ)]` on **only** `front_center` (`diff = -3.24 mm`, `-2.63σ`) and `wheelbase` (`diff = -2.19 mm`, `-3.05σ`), and `--suggest-next` (`internal/survey/fenrir/fenrir.go:621-637`, `internal/survey/report.go:129`) still ranks front-axle-to-BB tapes (`bb_shell_nds <-> front_axle_nds`, `gain 0.92`) above cockpit readings (`bb_shell_nds <-> bar_30_nds`, `gain 0.87`) even when `Outputs Short of Needed Precision: None`.
2. **Scope clarification (`0df8d0b` in `docs/chat/AGENTS.md`):** `fit-audit` (`internal/survey/fenrir`) exists specifically to validate `bikegeo`'s model against Matt's known physical frame—an Otso Fenrir Stainless, size L, Tuning Chip in the rear position—and extract his `BRP` and `HB` targets. Hardcoding `otso-fenrir-stainless-rear` size `L` in `reconcile.go` is therefore intentional for Fenrir validation, not a bug. Likewise, `spec_ht_len = 140.0 ± 0.5 mm` in `FrameForkCoupled` (`fenrir.go:369`) is a mild regularization prior for a known size L frame (`< 2%` impact on `brp_static` and `hb_static`); it matters only if we want `ht_length` itself to serve as an independent physical check of Otso's `140 mm` spec (§D.2). General physical-bike frame/size identification (for an unknown bike) is separate from Fenrir validation.

## Refinements & Disagreements

### A. Reject runtime provenance enums and Fairlight `STA` row interpolation

Turn 04 (`turn04.md:95-97`) asked whether field-level provenance labels (`published`, `range-collapsed`, `derived`, `legacy-corrected`, `row-choice`) should become Go data for Stage 5 sweeps, and whether `fairlight-holt-2` should interpolate between its `700 mm` and `800 mm` effective-`STA` rows.

**Disagreement on both: provenance records *how a number entered Go*, not *its physical uncertainty at `BRP` and `HB`*.** Using a temporary `scratch_turn05_test.go` in `internal/catalog` calling `assembly.MateFrameset` and `assembly.OpenRearCockpit` (deleted after running; **Observed**), each category collapses when measured in fit coordinates:

- **`legacy-corrected` needs zero special handling:** Once Matt rules a gross typo (`Turner XL Stack 670 → 690 mm`, `Sklar M Wheelbase 1165 → 1156 mm`, `Seven 926f Endurance Chainstay 563 → 463 mm`), the remaining physical uncertainty is the corrected digit's `±0.5 mm` rounding—never a sweep back toward the typo.
- **`range-collapsed` sliding dropouts move `BRP`/`HB` by `< 0.2 mm`:** `/` and `/bike` build sliding-dropout frames via `Frame.InstalledDims` (`internal/catalog/frame.go:103-109`) at `MaxChainstayMm`, the physical rear stop; the collapsed `ChartDims.ChainstayMm` (`425`, `440`, `445`, `455 mm`) is read only by `chart_consistency_test.go`. Even sweeping `binary-kinetik` L (`fox34_120-534x44`) across its full `455 → 472 mm` dropout range moves `HeadTubeTop` and `SeatTubeTop` by **`0.00 mm` in `DynamicWorld`** and **`(+0.17, -0.11) mm` / `(+0.11, +0.03) mm` (`+0.014°` axle-leveling pitch) in `StaticWorld`** (**Observed**).
- **Do not interpolate Fairlight's `700 / 800 / 900 mm` `STA` rows:** Placing `fairlight-holt-2` L (`pike120` at `20%` sag, `redshift_shockstop_pro` clamped at `106.0 mm` insertion and `0.0 mm` rail offset so dynamic `BRP.Y = 721.63 mm`, radial saddle height `~750 mm`) yields dynamic `BRP` (**Observed**):
  - `700 mm` row (`75.3°`): `(-174.73, 721.63) mm`
  - `750 mm` midpoint (`75.25°`): `(-175.33, 721.46) mm` — **`Δ = (-0.60, -0.17) mm`**
  - `800 mm` row (`75.2°`): `(-175.92, 721.30) mm` — **`Δ = (-1.19, -0.34) mm`**
  Making `parts.Frame` depend on rider saddle height would break the sealed `parts → assembly → scoring` boundary (`AGENTS.md`) to chase a `0.60 mm` shift absorbed by `0.6 mm` of rail travel. Recording `±0.1°` `STA` uncertainty covers the entire `700–800 mm` bracket. (By contrast, `revel-el-jefe` prints `75°/73.3°` with no datum height in `frame_revel_el_jefe.md:15`; if its upper tube runs at `73.3°` for `~106 mm` above `Stack`, the clamp sits `~3.4 mm` further rearward—an asymmetric `STA` bound, not an interpolation engine.)
- **Basis fork and basis lower cup (`4eefb09`):** Addressed in `4eefb09`, which clarified in `internal/catalog/frame.go` that `BasisLowerCup` and `BasisFork` describe what the chart was drawn with (for consistency validation and `fork=basis`), not installable parts used in `BRP`/`HB` fitting.

### B. Bug in `84502a9`: `reachFromEffectiveTopTube` (`ReachMm: 0.65`) understates BB-relative reach uncertainty by `10×` and misses `ETT` coupling

Commit `84502a9` (`internal/catalog/frame_turner_venn_ti.go:34-45, 52-99`) derives Turner's reach via `reachFromEffectiveTopTube(ETT, Stack, STA) = ETT − Stack / tan(STA)` and sets `ChartPrecision.ReachMm = 0.65` *"taking the printed seat angles as exact."*

1. **Unmodeled `STA` sensitivity (`±6.3 mm` vs. `±0.65 mm`):** Turner prints whole-degree `STA` (`74° / 73°`). Varying `STA` by `±0.5°` on size L (`ETT = 650`, `Stack = 662`, `STA = 73°`) moves `reachFromEffectiveTopTube` from `447.61 mm` to **`453.91 mm` (`+6.30 mm`) and `441.27 mm` (`-6.33 mm`)**—nearly `10×` the committed `0.65 mm` half-width (**Observed** in `scratch_turn05_test.go`, matching `∂Reach/∂STA = +Stack / sin²(STA)`). At `STA = 73.5°` (`Reach = 453.91 mm`), Turner L's wheelbase mismatch jumps from `+0.95 mm` to **`+7.25 mm`**, exceeding its `±7.17 mm` budget—so Turner's published `Wheelbase` (`1190 mm`) and `HTA` (`67° ± 0.5°`) jointly bound how far `STA` and `Reach` can drift together. (`seven-custom` in `9189afd` prints `73°0'` to `1'` on the CAD preview, so its `STA` term is tiny, though its `Stack = 631 mm` was scaled off a `1:5` drawing rather than printed.)
2. **Saddle-to-cockpit span cancellation under `ETT`:** Because `ETT = Reach − SeatX(Stack)` is printed directly (`650 ± 0.5 mm`), a `+0.5°` `STA` shift moves `Reach` forward by `+6.30 mm` **and** moves the seat tube at `Y = 721 mm` forward by `+6.86 mm`, leaving horizontal saddle-to-head-tube span (`Reach − SeatX(721) = 668.04 mm`) invariant to **`±0.56 mm`** (`(Y_BRP − Stack) / sin²(STA) · δSTA`; **Proved** and **Observed**). Treating `Reach` and `STA` as independent box perturbations on an `ETT`-derived chart either misses `±6.3 mm` of BB-to-cockpit (`HB.X`) uncertainty (at `ReachMm = 0.65`) or invents impossible `±13 mm` `ETT` swings (if `ReachMm` is widened to `6.95` independently of `STA`).
3. **Tracked & fixed in this turn:**
   - **Fixed now (`fe31f34`):** replaced raw `math.Tan` in `reachFromEffectiveTopTube` (`internal/catalog/frame.go`) with `pose.DeflectionOverSpan(stackMm, 90-seatTubeAngleDeg)` and removed the `"math"` import.
   - **Recorded in `docs/DESIGN.md` (`6e0836a`):** Milestone 6 now tracks coupled `(ETT, Stack, STA)` perturbation for `ETT`-derived reach so it will not be lost in chat.

### C. What actually remains beyond digit rounding across all 17 frames

After removing `sour-pasta-party` (`02eeed1`), auditing all 16 remaining `frame_<id>.md` records leaves only two non-rounding items plus stale `ChartPrecision` entries:

1. **Seatpost and seat-tube min/max insertion uncertainty (plan of record in `6e0836a` and `0df8d0b`):** Seven's `"add about 4.5 cm"` C-T seat-tube offset (`~±5 mm`) is one instance of an industry-wide reality—neither seatpost specs nor seat-tube top definitions are published to millimeter precision. Rather than treating this as a bug to eliminate, `bikegeo`'s recorded plan of record is to **surface that approximation and proximity margin** explicitly to the user.
2. **Stale `ChartPrecision` vs. transcribed sources:** `fairlight-holt-2.go:35` (`0.5°` vs. S2's printed `67.0°` → `0.05°`), `salsa_fargo.go` (`0.5°` vs. S1's `68.5 / 69.0` → `0.25°`), and `surly_ecr.go` (`0.5°` vs. S1's `70.0°`) still carry legacy `HTA` half-widths. *(Conversely, `surly-krampus` and `salsa-fargo` format even `Recommended Rider Height: 162.0 - 173.0` with `.0`, confirming Turn 03's point that blanket `.0` table formatting on whole integers does not prove `±0.05 mm` precision.)*

### D. Restoring the `fit-audit` plot in `geosolve` and `reconcile.go`

Three concrete changes align `internal/survey` and `internal/survey/fenrir` with `docs/chat/AGENTS.md`:

1. **Stop `--suggest-next` from chasing axle/wheelbase tapes (`fenrir.go:621-637`, `internal/survey/candidates.go`):** Because `Gain = ∑ (σ² − σ'²) / need²` sums across all 14 outputs with `NeedPrecision`, the 8 frame/axle check outputs (`bb_drop` and `chainstay` at `need = 1.0`, weight `1.0`; `rear_center` and `stack_static` at `1.5`; `front_center`, `wheelbase`, `reach_static` at `2.0`) outweigh the 4 primary fit targets (`brp_static.x/y`, `hb_static.x/y` at `need = 2.0`, weight `0.25`). Once `NeedGaps` is empty (`σ ≤ need` everywhere), `--suggest-next` should either report *"all stated precisions met"* or rank candidates strictly on **fit-target variance reduction** (`brp_static`, `hb_static`, `clamp_to_hb`), and `front_center` / `wheelbase` should drop `NeedPrecision` (`"frame-model check only"`).
2. **Clarify `spec_ht_len`'s role (`fenrir.go:369`):** Because `fit-audit` validates Matt's known size L Fenrir, keeping `spec_ht_len = 140.0 ± 0.5 mm` as a mild prior is defensible (`< 2%` impact on `BRP` and `HB`). From `geosolve`'s Gauss-Markov output (`ht_length = 140.22 ± 0.477 mm`, redundancy `r = 0.089`, `std_res = +1.46σ`), the exact leave-one-out estimate without `spec_ht_len` is `ht_length_without = 140.0 + (+0.22 / 0.089) = 142.5 ± 1.60 mm` (`Var_without = ((1 − r) / r) · 0.50² = 2.56 mm²`; **Proved** from Gauss-Markov leave-one-out identities). Disabling `spec_ht_len` is only needed if we want `ht_length` itself to be an independent physical check against Otso's `140 mm` spec.
3. **Propagate `fork_a2c` covariance + `ChartPrecision` into `Reconcile` (`reconcile.go:151-172`):** Combining `Var_survey(diff)` (via `Report.OutputCovariance`) with uniform `±0.5 mm` / `±0.5°` S1 chart rounding across all 8 columns clears both false `[CHECK (>2σ)]` flags on `otso-fenrir-stainless-rear` size `L` (`max |z_comb| = 1.68σ` on `stack_static`, `RMS z = 0.88σ`; `wheelbase` `-2.19 mm` vs. `±6.47 mm` chart worst-case drops to `-0.70σ_comb`; `front_center` `-3.24 mm` vs. `±6.05 mm` drops to `-0.97σ_comb`; **Observed** in `scratch_turn05_test.go`, deleted after running). For completeness, the same combined metric also cleanly separates `rear L` (`1.68σ`) from `middle L` (`10.41σ` on `rear_center`) and `rear M`/`XL` (`36.57σ`/`34.35σ` on `st_top_static.y`), showing that wheelbase is decisive at `8–23 mm` scale and noise inside `±6.5 mm` chart rounding.

## Open Questions / Next

Proposed converged architecture across both workflows:

1. **Catalog (`internal/catalog`):** Keep `ChartPrecision` + explicit intervals (adding `SeatTubeAngleDeg` and `SeatTubeLengthMm`, syncing `HTA` half-widths to transcribed sources, surfacing `~±5 mm` insertion-bound uncertainty as plan of record, and perturbing `(ETT, Stack, STA)` together for `ETT`-derived reach per `docs/DESIGN.md`). Add zero provenance-enum or height-interpolated-frame machinery.
2. **Physical Fenrir validation (`internal/survey`, `internal/survey/fenrir`):** Report physical Fenrir geometry and `(DynamicBRP, DynamicHB)` (`±1σ` Gauss-Markov, stating `1σ` and the fixed Redshift `(-6, +5) mm` premise); evaluate agreement against `otso-fenrir-stainless-rear` size `L` using `Var_survey(diff)` (with `fork_a2c` covariance) + `Var_chart`, clearing the false `wheelbase`/`front_center` flags; gate `--suggest-next` on unmet needs and fit-target outputs only.
3. **Candidate comparison (`Stage 5 / T7`, post-Milestone-6):** Evaluate joint `(DynamicBRP, DynamicHB)` survey draws and candidate chart intervals through real `compare` refitting (including `T5` coupling), reporting **clamped `BRP`/`HB` drift** alongside **worst-corner refitted `BrpMiss`, `GripR`, and rail/insertion stop margins** (revealing insertion approximation uncertainty rather than treating limits as exact).

Two narrow checks remaining before marking this thread `Converged`:

1. **Blanket `.0` formatting rule in `ingest-frame`:** On charts like `surly-krampus` and `salsa-fargo` where every cell (even `Recommended Rider Height: 162.0 - 173.0`) ends in `.0`, should `ChartPrecision` keep `0.5` (`±0.5 mm` / `±0.5°`) unless a column prints a non-zero fractional digit (`68.5`, `420.5`, `590.9`), while allowing `0.05°` on Fairlight `67.0°` where adjacent columns prove `0.1` formatting (`590.9`, `65.9°`) and integers (`616`, `425`) have no `.0`?
2. **Keeping vs. dropping `spec_ht_len` in `FrameForkCoupled` (`fenrir.go:369`):** Since size L is known, keep `spec_ht_len = 140.0 ± 0.5 mm` as a mild prior (yielding `140.22 ± 0.48 mm`), or drop it so `ht_length` (`142.5 ± 1.6 mm` from `HM24`/`HM26`) is an independent physical check?
