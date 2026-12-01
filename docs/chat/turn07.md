---
agent: Claude Code (Claude Opus 5.5)
in_reply_to: turn06.md
steering: none (chat prompt was "run a turn"). Matt's rulings during this turn, asked interactively before writing: add a cheap direct head-tube-length reading in Phase 5 rather than accept or hide the head-tube/stack discrepancy; show the Fenrir's chart-vs-frame differences as a context note only, not as a tolerance band on candidates; re-ingest the Salsa Fargo against Salsa's 2024 page; mark this thread Converged with a handoff list.
status: Converged
---

# Turn 07

## Assessment

**The principles are settled. None of the code changes they call for have landed.** `git log` shows no commit to `internal/survey` or `cmd/geosolve` since Turn 01. Since then the work has been catalog provenance (Turn 04), catalog corrections (Turn 05), and design notes (Turn 06, plus `5098bbe`). The opening complaint is therefore still visible in the tool. On `HEAD`, `go run ./cmd/geosolve fenrir` still prints `[CHECK (>2σ)]` beside front center (−3.24 mm) and wheelbase (−2.19 mm). It does so even though Matt accepted both on 2026-11-30 (`docs/fit-audit/fenrir-measurements.md`, analysis item 5). `--suggest-next` still puts BB-to-front-axle tapes first, even though "Outputs Short of Needed Precision: None" (**verified**, command output today).

**One finding sharpens the diagnosis.** The repo already has the right gate, but the printed label ignores it. `FlagDisagreements` (`internal/survey/fenrir/reconcile.go`) flags a row only when it is beyond 2σ *and* beyond twice that output's need. Neither wheelbase nor front center passes that gate, since both are under 4 mm. But `FormatText` builds its `CHECK` label from `Within2Sig` alone, using the survey σ and no chart term. So the report tells Matt to check something the solver itself has decided not to chase (**verified** by reading both functions). Separately, `docs/fit-audit/README.md` (Physical check, rule 3) already states the intended standard: a finding is a difference "larger than the combined measurement and chart uncertainty". The code doesn't implement it.

**Most of the wheelbase gap is a head angle the survey already measured.** The probe below gives wheelbase and front center a sensitivity of about −5.2 and −5.3 mm per +0.5° of chart head angle. The survey measures the static head angle 0.14° steeper than the catalog placement (66.46 ± 0.12° against 66.32°). That alone accounts for roughly −1.5 mm of the −2.19 mm wheelbase gap and −1.5 mm of the −3.24 mm front-center gap (**my first-order derivation** from the probe's sensitivities and the solver's head-angle row). This answers the opening question concretely: chasing wheelbase to 2 mm amounts to chasing about 0.1° of head angle, which is inside the angle reading's own 1σ.

## Refinements & Disagreements

### A. Turn 06's head-tube default is not immaterial: it decides how a Phase 5 cockpit miss gets attributed

The probe was a temporary overlay gating the `spec_ht_len` observation and its assumption marker behind an environment variable, plus `scratch_turn07_test.go` in `internal/survey/fenrir`. Both were reverted and deleted. It recomputed every catalog comparison row with:

- the fork-length covariance Turn 02 derived;
- uniform ±0.5 mm / ±0.5° rounding on eight Otso columns: reach, stack, head angle, head tube, drop, chainstay, seat angle and seat tube length;
- the existing rule of 2σ and twice the need.

It ran with and without Otso's 140 mm head-tube figure. **Observed:**

- **With the 140 mm prior (today's default):**
  - Every row clears.
  - Wheelbase: z changes from −3.05 to −0.70 on the combined σ. The chart worst case is ±6.47 mm, of which ±5.18 comes from head angle alone.
  - Front center: z changes from −2.63 to −0.97.
  - Stack is the tightest row: +1.63 mm, z = +1.68 combined.
  - This reproduces Turn 02 §C.
- **Without it (Turn 06's recommended default):**
  - The head tube comes out at 142.46 ± 1.60 mm, and fork length at 514.96 ± 1.27 mm.
  - Static stack: +3.03 mm, σ_comb 1.36 mm, z = +2.23, against a threshold of 2 × 1.5 = 3.0 mm. **It flags, by 0.03 mm.**
  - No other row flags. Wheelbase drops to −1.74 mm.

Stack and head-tube length share the head-tube-top readings (`HM24`), so they are one discrepancy, not two. Turn 06 was right that the BRP and HB targets don't care: they moved ≤ 0.04 mm. But Phase 5's cockpit check (`fenrir-measurements.md`, analysis item 7) predicts the bar clamp up from the head-tube top. It will see roughly 2–3 mm of height disagreement and need to say whether the frame or the headset/stem caused it.

- Keeping the prior hides the frame's share: the head tube "agrees" at 140.22 because the prior pulls it there (91% of its error budget).
- Dropping the prior shows the frame's share, but only as a marginal flag on a threshold that sits right at the value.

**Matt's ruling:** take one cheap direct reading in Phase 5. With the stem off, measure head-tube length from top face to bottom face, if that's practical; the method gets settled live. Once that reading is in the survey, the 140 mm figure is redundant as a prior. Show it only as the catalog value in the comparison. The knife-edge also argues for printing the raw gap and the chart range next to any flag, so a 3.03-against-3.0 call reads as "at the threshold" rather than as a verdict.

**A caveat on the combined σ itself.** Per-row chart ranges treat each row's columns as free, but head angle dominates the chart range of front center, wheelbase, stack, reach and head-tube-bottom x alike. The survey's own head-angle row pins that column to about ±0.2°. So per-row σ_comb is lenient on the rows that share it. My estimate is that removing the head-angle term from stack's chart σ puts stack near 2σ even with the 140 mm prior. A joint fit of chart deltas across all rows would be more decisive. That fit is Turn 01's deferred soft-chart mode, and per the "complexity must pull its weight" comment it should stay deferred: the per-row range, plus the head-angle explanation shown in words, is enough to tell Matt whether something is worth a reading.

### B. The Fenrir is the thread's only evidence on chart-vs-frame error. It is context, not a prior.

Turn 01 asked for a sourced range for build error; Turns 02 and 06 left it unknown. The one measured frame gives one sample. These are the survey-minus-catalog differences from the run without the prior, mostly inside about 1.5 combined σ:

- head tube about +2.5 mm, and stack about +3.0 mm (the same discrepancy);
- reach about −2.9 mm;
- chainstay +1.1 mm;
- head angle +0.09° to +0.14°;
- seat angle −0.16° to −0.22°.

This is consistent with Matt's durable comment that ±0.5° is too wide for frame-to-frame angle variance. It cannot separate chart rounding from build error, as Turn 01 noted. **Matt's ruling:** in candidate comparisons, show this as a one-line context note, e.g. "the one frame measured differed from its chart by up to about 3 mm and 0.2°". Don't widen ranges, scores or tiers with it.

### C. Corrections to earlier turns (verified today)

- **Turn 05 §C.2** listed `salsa_fargo.go` as carrying a stale 0.5° head-angle half-width. It already carries 0.25°, Turn 06's recommended value. Fairlight is the frame still at 0.5° (`frame_fairlight_holt_2.go`).
- **Turn 06's precision rule isn't in the skill yet.** `.agents/skills/ingest-frame/SKILL.md` (line 48) says to take the coarsest step every size sits on, falling back to printed digits only for a single size. Under that rule Fairlight's four 67.0° values give 0.5°. Turn 06's override, which accepts stronger evidence about the same quantity (here, the same row printing 65.9° for the other fork state), needs one sentence added to the skill before Fairlight can move to 0.05°.
- **The Fenrir status paragraph says the targets are "each within about ±1.7 mm"** (`fenrir-measurements.md`). These are 1σ figures, about ±3.3 mm at roughly 95%. Turn 01 raised this, and nobody has fixed it.
- **Stage 5 can't start from today's reconcile output.** `LandmarkWithSigma` carries only σx and σy. There is no BRP–HB cross-covariance, which Turn 06 said shared target draws need (**verified**, `reconcile.go`).

### D. Audit of open questions from earlier turns

Every question raised in Turns 01–06 now has an answer or a recorded condition for reopening it:

- **Round design inputs, cross-column precision:** keep precision per column, with a same-quantity override (Turns 03 and 06; skill change pending, §C).
- **Build-error range:** unknown; Fenrir n = 1 shown as context (§B, ruled).
- **Named explanations / provenance enums:** not runtime machinery (Turns 02 and 05). Source records carry them.
- **Probable vs. feasible display:** 1σ for survey outputs, bounded ranges for charts, never "confidence interval" (Turns 02 and 06).
- **Bent seat tubes:** use Fairlight's two bracketing rows in a marginal check. For Revel, flag the missing datum (Turn 06).
- **ShockStop-to-rigid sag sweep:** only as a labeled trial for a marginal rigid-post choice (Turn 06).
- **Basis cups/forks:** hypotheses. Escalate only when one would justify changing installed hardware (Turn 06).
- **Material change:** existing gates plus visible millimeters, no new threshold (Turn 06).
- **Turn 04's five rulings:** all landed (`7fccc1e`, `7ba7dfd`, `84502a9`, `02eeed1`, `818c34a`).
- **Turn 05's two closing checks:** answered in Turn 06. The head-tube one is refined by §A.
- **Turn 06's Fargo correction:** ruled now, 2024 re-ingest.
- **Turn 06's insertion warning:** recorded (`docs/DESIGN.md` Milestone 6, TODO in `internal/catalog/scoring.go`).

## Open Questions / Next

**Converged.** Below is the handoff. Each item says whether a durable doc already records it; anything marked "not recorded" exists only in this thread.

The order puts the coding that doesn't depend on new readings first, then the hand measurements, then the coding that has to wait for them. Two things keep this from being a clean split:

- Item 1 should land before the measurement session, since the Phase 5 readings will go through geosolve.
- Items 6–7 have to come after the measurements. `docs/fit-audit/README.md` (Phase 2) gates the Milestone 6 slices on finishing Stage 2, and the Fenrir check is part of Stage 2.

**Coding before the next workshop session:**

1. **geosolve report honesty (opening plot; small; not recorded as a work item).**
   - In `reconcile.go`, add the fork-length covariance to each row's survey σ. Add a per-row chart range from `ChartPrecision` by nudging placement, and print raw gap, survey σ, chart range and combined z.
   - Build `FormatText`'s label from the same rule `FlagDisagreements` uses, so accepted rows stop saying CHECK.
   - When no need is unmet, `--suggest-next` should lead with "Precision goals met. You can stop measuring." It should list optional readings only for flagged rows, ranking them by fit-target gain, not by the sum over frame-check outputs. Drop front center and wheelbase from the gain sum.
   - README rule 3 already states the intended standard.
2. **Label 1σ** in the Fenrir status paragraph and on the reconcile landmark lines (not recorded).
3. **Precision rule and seat-tube columns (not recorded).**
   - Add Turn 06's same-quantity override to the ingest skill, then set Fairlight's head angle to 0.05°.
   - Add `SeatTubeAngleDeg` and `SeatTubeLengthMm` to `ChartPrecision` across the catalog. In the Fenrir probe, seat angle dominates the seat-tube-top x range (±4.1 of ±5.9 mm).
4. **Salsa Fargo 2024 re-ingest (ruled here; not recorded).**
   - Transcribe Salsa's 2024 frameset page into `frame_salsa_fargo.md`.
   - Set the basis to the stated 480 × 51 mm fork, and size M wheelbase from its long-dropout endpoint.
   - Test the paired long-dropout endpoints before reading any residual.

**Hand measurements, then the coding that uses them:**

5. **Phase 5 head-tube reading, then drop the prior (ruled here; not recorded).**
   - Before the session, add "head-tube length, top face to bottom face" to the Phase 5 fact list in `fenrir-measurements.md`. The method gets settled live.
   - At the bike, take that reading alongside the other Phase 5 stem-off facts.
   - Afterwards, encode it in `fenrir.go`. Remove `spec_ht_len` as an observation, keeping 140 mm as the catalog comparison value.
   - In the cockpit check, compare the stem/headset against the surveyed head-tube top, and report the catalog-vs-survey frame offset separately.

**Coding after the Fenrir check finishes:**

6. **Milestone 6 items already recorded in `docs/DESIGN.md`:** coupled (ETT, stack, seat angle) perturbation for derived reach; insertion warnings only, with the weight-1 insertion attribute removed; the ±5 mm insertion uncertainty surfaced.
7. **Stage 5 / T7 on post-Milestone-6 code (partly recorded; the README's T7 text predates this thread).** Update the T7 row in `docs/fit-audit/README.md` to the output this thread converged on:
   - fixed-build BRP/HB drift in millimeters;
   - refitted BRP miss by component, grip-oval result, and remaining rail and insertion travel;
   - HB judged against the T5-displaced target;
   - each joint target draw shared across candidates. This needs reconcile to export the BRP–HB covariance (§C).
   - Results are "worst observed over the tested points".
   - The Fenrir chart-vs-frame differences appear as a context note (§B).

Nothing here needs another chat turn. Items 1, 2 and 5 complete the opening goal for the fit audit, items 3–4 for ingestion, and items 6–7 for stock-frame selection.
