# Fit Audit Agent Instructions

This directory holds the `bikegeo` fit audit, physical Fenrir verification, and supporting bench/workshop records.

## Directory

- **[`README.md`](README.md):** Audit method, evidence labels (`Proved`, `Tested`, `Observed`, `Measured`, `Assumed`), audit questions `T1`–`T7`, execution sequence (Phases 1–3, Stages 1–6), and stage-note structure. Status / role: Overview & stage tracker.
- **[`01-definitions-and-states.md`](01-definitions-and-states.md):** Stage 1 note: code-vs-physical definitions, coordinate axes, working glossary, build inputs, static vs. dynamic load states, and `Q159`–`Q172` rulings. Status / role: Stage 1 (ruled).
- **[`02-forward-placement.md`](02-forward-placement.md):** Stage 2 note: forward placement proofs, static/dynamic conversion (`T2`), Fenrir agreement (`T4`) and its limits. Status / role: Stage 2 (written).
- **[`brp-transfer.md`](brp-transfer.md):** Stage 3 specification: static/dynamic placement, target conversion, and saddle-to-cockpit coupling (`coupledHbTarget`), with the ShockStop sag step and `assembly.StaticTransfer`. Status / role: Stage 3 (ruled).
- **[`fenrir-measurements.md`](fenrir-measurements.md):** Stage 2 / Fenrir physical check plan: purpose, live measurement workflow, settled bike facts, known pitfalls, Phases 0–6, and post-measurement analysis. Status / role: Workshop record; physical check closed.
- **[`fenrir-measurements-manual.md`](fenrir-measurements-manual.md):** Raw bench and workshop measurement log: 2026-11-24 Drop Best bench readings, 2026-11-28 SQlab 610 saddle bench measurements, and `HM#` Fenrir check entries. Status / role: Raw measurement log.
- **[`solver/README.md`](solver/README.md):** Usage and mathematical spec for `cmd/geosolve` (`internal/survey` & `internal/survey/fenrir`), the 3D least-squares workshop metrology solver. Status / role: Diagnostic solver guide.

## Directory-Specific Rules

- Keep rules for agents in this file.
- Unless overridden by a more specific rule, use the git log for long term memory of how decisions were made and what has been tried before.  Use the docs for the current state of play.
- When reporting solver results in chat or audit notes, introduce each landmark, dimension, workshop reading, or assumption you cite in plain English. Put its exact ID in parentheses on first mention so Matt can find it in the report. Use the text report’s final `Legend` or the JSON `legend` object. When relaying a suggested measurement, describe both endpoints and the quantity it would clarify the same way. Include the side, contact surface, reference point, load state, or sign convention when it affects how to take a reading or interpret a result.
- **Raw log vs. 3D survey vs. plan:** Record raw readings and physical measurement methods in [`fenrir-measurements-manual.md`](fenrir-measurements-manual.md) under the next free `HM#` ID; IDs are never reused. Each entry gives the ID, the fact it serves, a one-line method, and the raw values as read, before any subtraction or projection, with repeats as R1, R2. A discarded reading keeps its entry with a note saying why. Encode each reading as a declarative 3D observation in [`internal/survey/fenrir/fenrir.go`](../../internal/survey/fenrir/fenrir.go) and run `go run ./cmd/geosolve fenrir --suggest-next` (and `fenrir-catalog` for `T4` checks) instead of maintaining manual multi-route trigonometry in prose. Retake a reading only when the solver flags a blunder or a pair disagrees beyond its tolerance. Record each confirmed result in [`fenrir-measurements.md`](fenrir-measurements.md) beside its fact, with its solved value, uncertainty, and `HM#` IDs. Then rewrite its top status paragraph; never append to it. It holds only the current state and the next step, in about five sentences and without `HM#` IDs. Anything it drops already lives in the phase results, the analysis, or the log.
- **Ruled-out readings:** When Matt judges a suggested reading impractical, or a part comes off the bike, record it in [`fenrir.go`](../../internal/survey/fenrir/fenrir.go) with `RuleOutPair` or `RuleOutPoint` and the reason, so the solver stops suggesting it.
- **No running `HM#` ranges:** Don't summarize the readings so far as an open-ended range such as "HM6–HM76" in code comments, headings, or doc links; it goes stale with every new reading and says nothing the log doesn't. Cite `HM#` IDs only where a statement depends on those specific readings, such as a fixed group ("saddle landmarks, HM31–HM38") or an observation's provenance.
- **Unit discipline:** If a reported unit looks wrong or ambiguous (e.g., mm vs. cm), stop and ask Matt to confirm before recording anything—never log a unit assumption, preserve the slip verbatim, or note that a unit slip was corrected.
- **Formatting in `fenrir-measurements.md`:** Use plain language that a bike-literate reader who isn't a software engineer can follow. State where a convention comes from once, not repeatedly.
- **Calculations:** Use `cmd/geosolve` (`internal/survey/fenrir`) for 3D workshop metrology, blunder detection, uncertainty propagation, and catalog reconciliation. For standalone frame-chart or fitting probes outside the survey, use temporary `scratch_*_test.go` tests in `internal/catalog`, recording exact inputs and outputs before deleting the scratch file.
- **Source of truth:** [`DESIGN.md`](../DESIGN.md) owns settled model contracts; [`README.md`](README.md) owns audit stage status and gating.

## Choosing readings and deciding when to stop

The solver measures, the agent recommends, and the human in the loop decides. `geosolve --suggest-next` reports what each reading would do to each output's uncertainty. It doesn't know what matters.

- **While the purchase work is parked:** the custom frame spec is not a live decision. A reading is worth proposing only if its result could distinguish a model defect from an uncertain input.
- **Needs come from decisions.** Each `NeedPrecision` in [`fenrir.go`](../../internal/survey/fenrir/fenrir.go) names the decision the output feeds, such as the custom frame spec, the Phase 4 saddle prediction, the Phase 5 cockpit check, or a frame-model check, and the precision that decision requires. Precisions written in the plan before measuring are starting guesses; Matt confirms each need.
- **A disagreement needs a reason to matter.** A catalog CHECK matters only if a difference that size could change a decision. The solver flags a disagreement only when it's beyond 2σ and beyond twice the output's need. If a flagged one couldn't change a decision, recommend accepting it. Once Matt agrees, record it in [`fenrir-measurements.md`](fenrir-measurements.md) as accepted, with the reason, and widen the output's need to match what the decision tolerates, so the solver stops suggesting readings for it.
- **Ask whether any result would change a decision.** Before proposing a reading, say which decision its result could change. If none, don't propose it.
- **Propose a few readings, not the solver's lists.** Offer two or three at most, each naming the short output and the decision it serves.
- **Say when a phase is done.** It's done when every output that feeds a decision meets its need and every disagreement is explained or accepted. Say so and propose moving to the next phase, rather than offering more readings.
