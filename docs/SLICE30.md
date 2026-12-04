# Slice 30: Fit Audit Stage 5 — Build Fitting, Scoring, and Sensitivity

Status: Implemented 2026-12-03; awaiting review
Implementer: High — discrete ranking/tie-break verification, multi-perturbation fit sensitivity across the catalog, and any localized scoring, compare, or provenance fixes
Review: required — scoring and ranking invariants, sensitivity methodology and verdicts, and any code or catalog-record fixes

## Implementation handoff

- **Implementer.** Claude Opus 5.5, 2026-12-03.
- **Commits.** `1608ab1` holds the scoring fix and the ranking regression tests. This commit holds the [stage note](fit-audit/05-build-fitting-and-ranking.md), the tracker update, and the shared-input explanations in the Cutthroat and Esker source records. The clamp-length fix the note records was already committed in `a827ceb`.
- **Deviations.**
  - The catalog has 18 frame entries, not 16. The Fenrir appears once per Tuning Chip position, and the sensitivity runs rank all 18.
  - `spacerSteps` offers whole steps up to the largest multiple at or below the maximum. A 27 mm maximum in 5 mm steps stops at 25. I read “without skipping bounds” as “never above the maximum, and 0 always offered”, because spacers come in whole steps.
  - The scoring test helper `testPartOptions.Validate` no longer repeats `FitFrontBuilds`’s stem and spacer checks. The new `TestFitFrontBuildsRejectsInvalidOptions` tests them through `FitFrontBuilds`.
  - The plan put source-record fixes in the first commit. The shared-input explanations went in the docs commit instead, because they record audit results and change no catalog value.
- **Verification.** `go vet ./...`, `go test ./...` and `make pre-commit` passed before each commit. The scratch probes (`scratch_stage5_*_test.go` in `internal/catalog` and `internal/query`) were deleted. Their inputs and outputs are in the stage note.
- **Failure evidence.**
  - Before the fix, `TestPruneScoreMatchesStoredScore` failed. With no BRP target, grip radius `1 + 5e−10`, stem score 0 and 25 mm of spacers, the prune total was `60.93890536146714` and the stored total `60.938905361467135`.
  - Mutations to production code, each reverted after its run:
    - Dropping `compareRows`’ frame-ID key failed `TestCompareRowsIsStrictWeakOrder` and `TestRankMatchesExhaustiveReference`.
    - Pruning with `len(kept) > Top` failed the reference test at `Top` 1.
    - Making `mergeBestBuild` insert ahead of equals failed `TestFitAcrossForksMatchesExhaustiveScoring` at limit 2.
    - Removing the BRP Y gate tolerance failed `TestScoreBuildGateBoundaries`: a `+5e−10` miss became `fits_grip`.
    - Renormalizing over all nine weights failed `TestScoreBuildRenormalizesWithoutBRP`: a total of 30.71 against 52.39.
    - Dropping the `fits_all` grip tie-break left a valid order. The new tests don’t catch it, and the existing `TestFitTierRankAndCompareFitRank` does.
- **Open issues.**
  - Review is required.
  - Two chart-basis questions are for Matt, and neither changes a fit:
    - Should the Cutthroat’s basis fork be the 481.2 mm the chart implies?
    - Should the Esker S4 wheelbase allowance widen to 2.69 mm?
  - Three scoring behaviors are recorded as evidence for the deferred near-tie and utility-score follow-ups: near-tie order changes, the height-first rear fallback, and saturating BRP curves within one tier.
- **Review fixes (2026-12-03).** I fixed the three findings in the stage note:
  - The height-first fallback example is a saddle stopped too low at minimum insertion, not too high.
  - The 40 mm clamp is the longer one.
  - The drift figures are per-coordinate maxima, not displacement vectors. The scratch aggregator kept each coordinate’s largest change independently. The note now says so, and gives one real sag displacement from `bikegeo bike`.

### Review findings (2026-12-03)

- **Verdict:** Needs minor doc fixes in [docs/fit-audit/05-build-fitting-and-ranking.md](fit-audit/05-build-fitting-and-ranking.md) before acceptance. The code changes (`a827ceb`, `1608ab1`), new ranking/reference tests, tracker update, and Cutthroat/Esker source-record additions are clean, with no code or test defects found.
- **Inverted insertion-stop direction (`05-build-fitting-and-ranking.md`, line 150):** Line 150 says *"When insertion stops the saddle too high"* for the Seven Custom stock-post example (`X −10.00, Y +1.88`, jumping to the forward rail stop at `X −27.21, Y +0.63`). By line 11's sign convention and verified via `bikegeo bike`, `Y +1.88` is **below** target — the 350 mm post hits its 100 mm minimum insertion on the 470 mm seat tube, stopping the saddle **too low**, and sliding to the forward rail stop raises BRP on the `+5°` rails. Change *"too high"* to *"too low"*.
- **Inverted clamp-length phrasing (`05-build-fitting-and-ranking.md`, line 9):** Line 9 says *"The shorter clamp cut the generic posts' rail slide from ±15 to ±10 mm"* for the 30 mm → 40 mm change in `a827ceb`. A **longer** clamp reduces rail slide; change *"The shorter clamp"* to *"The longer clamp"*.
- **Mixed-sign fixed-build drift pairs (`05-build-fitting-and-ranking.md`, lines 99 and 120):** Line 120 reports fork-sag drift as `BRP (+3.5, −1.1)` alongside `HandGrip (+3.6, −2.7)` mm, and line 99 reports chart-rounding drift as `BRP (+8.44, −2.68)` / `(±1.6, −0.5)` mm. Under rigid rotation about BB from fork sag (fixed dynamic rail pitch), BRP (`X < 0, Y > 0`) moves `(+X, +Y)` at `+5%` sag and `(−X, −Y)` at `−5%` sag (verified on Fenrir L at 15% → 20% sag: `ΔBRP = (+2.78, +0.83) mm`, `ΔHandGrip = (+3.13, −2.04) mm`). Formatting independent per-coordinate max-magnitude extrema from opposite perturbation signs as a single signed `(ΔX, ΔY)` vector makes the displacement look physically impossible. Report either paired vectors from one perturbation direction or explicit per-coordinate magnitudes (`±X`, `±Y`) on both lines 99 and 120.

## Goal

Audit `bikegeo`'s discrete build fitting, scoring, and multi-frame ranking on the current code and write [docs/fit-audit/05-build-fitting-and-ranking.md](fit-audit/05-build-fitting-and-ranking.md) with explicit verdicts on **T6 (discrete ranking half)** and **T7 (fit sensitivity)** across all catalog seatposts, fixing any localized defects or misleading provenance comments with committed regression tests.

## Laws Relied On

- **Scoring gates, attribute curves, fit oval, and rank ordering:** `ScoreBuild`, `CompareFitRank`, `FitOval`, `scoreThreePoint`, `scoreRange`, `scoreSeatedFrameset`, `rankScore`, `buildScore`, and `fitBoundTolMm` in [internal/scoring/scoring.go](../internal/scoring/scoring.go), plus default weights in [internal/catalog/scoring.go](../internal/catalog/scoring.go).
- **Discrete front-cockpit search and top-k pruning:** `FitFrontBuilds`, `evalFrontOnSeated`, `keepBest`, `CompareScoredBuilds`, and `spacerSteps` in [internal/scoring/build_fitting.go](../internal/scoring/build_fitting.go).
- **Multi-fork ranking on `/bike`:** `(*Bike).fitAcrossForks` and `mergeBestBuild` in [internal/query/bike.go](../internal/query/bike.go).
- **Multi-frame expansion, ranking, and pruning:** `Rank`, `rankExpandedRow`, and `compareRows` in [internal/compare/compare.go](../internal/compare/compare.go), plus catalog adaptation in [internal/query/compare.go](../internal/query/compare.go).
- **Catalog frames, chart precision, allowances, derived reach, and seatposts:** `ChartPrecision`, `ChartAllowance`, `ReachFromEffectiveTopTubeMm`, and frame definitions in [internal/catalog/frame.go](../internal/catalog/frame.go) and `internal/catalog/frame_*.go`; seatposts in [internal/catalog/seatposts.go](../internal/catalog/seatposts.go) and [internal/measurements/fenrir.go](../internal/measurements/fenrir.go).
- **Audit method, evidence labels, and Stage 5 sensitivity rules:** [docs/fit-audit/README.md](fit-audit/README.md), [docs/RIDER_FIT.md](RIDER_FIT.md), and the Fenrir survey summary in [docs/fit-audit/02-forward-placement.md](fit-audit/02-forward-placement.md).

## Key Decisions

- **T6 exhaustive parity and ranking proofs:** Verify analytically and with tests that `FitFrontBuilds`, `query.Bike.fitAcrossForks`, and `compare.Rank` produce the exact prefix of an exhaustive `ScoreBuild` sort over every legal candidate, including:
  - exact parity between `rankScore` pruning and full `buildScore` (including `FitOval` projection vs. independent arithmetic),
  - ties at the `limit`, `TopPerFrame`, and `Top` cutoffs across every deterministic tie-break key,
  - strict weak ordering (reflexivity, antisymmetry, transitivity) of `CompareFitRank`, `CompareScoredBuilds`, and `compareRows`,
  - worker-pool determinism in `compare.Rank`, and
  - invariance of score and rank when two otherwise equivalent legal builds differ only in remaining seatpost insertion margin.
- **T7 seatpost scope and fabricated rigid-post caveat:** Run the sensitivity study across **all 5 catalog seatposts** (`redshift_shockstop_pro` as the primary stock-ShockStop comparison, `redshift_shockstop_pro_drop_best`, and the generic rigid posts `setback_0`, `setback_15`, `setback_25`). Keep Redshift's published/inferred post motion for the primary ShockStop comparison; if any rigid-post candidate is marginal, run a `±2 mm` post-motion sweep labeled **exploratory**. Explicitly flag in the audit note that `setback_0`, `setback_15`, and `setback_25` are fabricated placeholders whose Ritchey-based shaft/insertion limits are **Assumed** (not a real measured rigid post). Their clamp length is now `40 mm`, **Assumed** just under the documented 41–46 mm two-bolt cradle range (Thomson Elite 41 mm, Roval Alpinist 46 mm, Matt's Redshift 44 mm and FAIR Drop Best 45 mm); it replaced an unsourced `30 mm` labeled `// measured` in [internal/catalog/seatposts.go](../internal/catalog/seatposts.go), and the audit note records that fix.
- **T7 target-shift trials (default for veto):** Evaluate every candidate against the same pair of dynamic targets per trial, stating X and Y shifts from nominal `(−216.3, 722.4)` / `(453.8, 743.0)` mm:
  - nominal Fenrir targets,
  - the surveyed `±1σ` and `±2σ` uncertainty box (`BRP ±2.96, ±0.76` mm; `HandGrip ±1.68, ±1.27` mm from [docs/RIDER_FIT.md](RIDER_FIT.md)), and
  - a parametric `BRP.x` sweep forward from nominal toward Matt's setback estimate (bracketing the planned `~5 mm` on-bike test and `~10 mm` estimate), holding the requested `BRP`-to-`HandGrip` vector fixed.
- **T7 physical-input perturbations (default for veto):** Run programmatic sweeps across all 16 catalog frames using temporary `scratch_stage5_*_test.go` tests (and summarize the shortlist, marginal fits, and tier/rank movers in the audit note):
  - **Chart rounding:** vary published columns within `ChartPrecision`; for derived-reach charts (`seven-custom`, `seven-custom-rev2`, `turner-venn-ti`), propagate the same perturbed ETT, stack, and seat tube angle through both axle-height/wheelbase checks and fitting.
  - **Unquantified inputs kept visible (`Assumed`):** Seven Custom's stack read from a drawing, `ChartAllowance` widenings (`esker-hayduke`, `sklar-pbj`), the inferred ShockStop 20% sag step, and the fabricated generic rigid-post dimensions.
  - **Fork sag:** vary suspension fork sag by `±5` percentage points around each travel class's seated sag (keeping rigid forks at `0%`) as a physical placement input so both BRP and HandGrip move together.
  - **Fixed build, then refit:** report fixed-build dynamic BRP and HandGrip drift (mm), then post-refit signed BRP miss (X, Y), `GripR` against the T5 coupled target, remaining rail and insertion travel at marginal fits, worst observed across tested points (noting non-corner worst cases caused by discrete stem jumps or joint stops), and tier/rank changes that affect the choice.
  - **Bent seat tubes:** for a marginal `fairlight-holt-2` fit, evaluate the two published effective seat tube angles bracketing Matt's saddle height; for `revel-el-jefe`, keep the nominal fit and flag the missing angle reference height where rail margin matters.
  - **Shared-input chart check (if triggered):** if any chart passes axle height and wheelbase only under incompatible perturbations, run a shared-input check and record passing explanations in its `internal/catalog/frame_*.md` source record.
  - **Fenrir context line:** include one line summarizing the final Fenrir survey's chart-to-frame differences in mm and degrees from [docs/fit-audit/02-forward-placement.md](fit-audit/02-forward-placement.md) as context only, adding no manufacturing-spread allowance to candidates.
- **Defects vs. redesigns:** Fix localized scoring, compare, or provenance bugs directly with committed regression tests (passing `make pre-commit`). Record any larger scoring or model redesign (such as utility scoring or near-tie bands) as a finding tied to [docs/DESIGN.md](DESIGN.md#deferred-follow-ups) rather than changing scoring design mid-audit.
- **Scratch discipline:** Keep all one-off sensitivity probes in `scratch_stage5_*_test.go`, record exact inputs and outputs as `Observed` in `05-build-fitting-and-ranking.md`, and delete all scratch files before finishing.

## Rough Commit Split

Each code commit must pass `make pre-commit`; doc-only commits must keep links and formatting clean.

1. **Localized scoring, compare, or provenance fixes and regression tests (if any defects or unguarded edge cases are found):** Fix any localized bugs in `internal/scoring`, `internal/compare`, `internal/query`, or catalog provenance comments/source records, with committed regression tests.
2. **Stage 5 audit note and tracker update:** Add [docs/fit-audit/05-build-fitting-and-ranking.md](fit-audit/05-build-fitting-and-ranking.md) (with `Proved`, `Tested`, `Observed`, `Measured`, and `Assumed` labels and T6/T7 verdicts) and update the Stage 5 status in [docs/fit-audit/README.md](fit-audit/README.md).

## High-Level Test Cases

- **Exhaustive `FitFrontBuilds` & `fitAcrossForks` parity:** Across all four fit tiers, with and without a BRP target, single-fork and multi-fork `/bike` paths, and `limit` values from `1` through exhaustive, returned builds match an independent exhaustive `ScoreBuild` sort element-for-element, including exact ties at `limit`.
- **Multi-frame `compare.Rank` parity and determinism:** `compare.Rank` matches an independent per-row exhaustive `FitFrontBuilds` + `compareRows` sort across `TopPerFrame` and `Top` cutoffs, including ties at cutoffs and deterministic results across concurrent worker execution.
- **Comparator strict weak ordering and tie-breaks:** `CompareFitRank`, `CompareScoredBuilds`, and `compareRows` satisfy reflexivity, antisymmetry, and transitivity across all four tiers and every tie-break field, and treat two otherwise equivalent legal builds with different remaining seatpost insertion margins identically.
- **Gate boundaries, weight renormalization, and curves:** `ScoreBuild` classifies builds on and just outside `FitGateBrpYMm`, `FitGateBrpXMm`, and `FitGateGripNormalizedRadius` consistently with `fitBoundTolMm`; `BRP == nil` renormalizes over the 6 non-saddle weights; `spacerSteps` handles `0`, non-dividing `MaxSpacersMm`, and exact multiples without skipping bounds or exceeding `MaxSpacersMm`.
- **Negative cases:** Reject non-finite targets, invalid or zero-active weights, duplicate/invalid stem options, non-positive `SpacerStepMm` or `limit`, negative `Top`/`TopPerFrame`, invalid fork builders/travel/lower cups, and missing required targets in `compare.Rank` and `ScoreBuild`.

## Out of Scope

- Replacing the weighted multi-attribute score with fit-sensitivity utility scoring or adding near-tie display bands on `/compare` (deferred in [docs/DESIGN.md](DESIGN.md#deferred-follow-ups)).
- Stage 6 end-to-end UI/CLI/SVG surface audit (deferred unless Stage 5 uncovers a blocking discrepancy).
- Implementing seatpost option fitting, fork-scope filtering, or static workshop readouts on `/compare` and `/bike`.
- Updating `docs/DESIGN.md` Active Roadmap (handled in the post-acceptance cleanup commit per [docs/WORKFLOW.md](WORKFLOW.md)).
