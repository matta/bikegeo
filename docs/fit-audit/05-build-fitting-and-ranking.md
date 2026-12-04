# Stage 5 — Build fitting, scoring, and sensitivity

- **T6 holds for discrete ranking after one fix.** `FitFrontBuilds`, the `/bike` all-fork ranking and `compare.Rank` each return exactly a prefix of an exhaustive `ScoreBuild` sort of the same candidates, ties at every cutoff included. The fix: pruning and the stored score summed the same products in different ways and could differ in the last bit.
- **T7 is answered for the stock ShockStop comparison.** The leaders hold under every tested perturbation. With the stock post, the Surly Krampus XL is first in 47 of 49 target trials, and the Sklar PBJ L in the other 2. Each of them stays at fit rank 1 to 3 through chart rounding and fork sag. Other posts give near-ties among the leaders, and their order changes within the targets’ 1σ box. These posts also leave several fits marginal on a gate or a stop. No input tested here needs a physical ruling before a frame decision. The [handoff](#handoff) lists the two chart-basis questions this check raised.

## Scope and premises

- **Assumed.** Code at commit `1608ab1`. The comparison uses `/compare`’s defaults: the catalog stems, 5 mm spacer steps, the measured Fenrir handlebar, the catalog wheels and saddle, and +5° dynamic rail pitch. Targets are Matt’s dynamic Fenrir fit: BRP `(−216.3, 722.4)` and HandGrip `(453.8, 743.0)` mm from BB, X forward and Y up. Their 1σ box is BRP `(±2.96, ±0.76)` and HandGrip `(±1.68, ±1.27)` mm. [Rider fit](../RIDER_FIT.md)
- **Assumed.** All five catalog seatposts are in scope. The stock Redshift ShockStop PRO (`redshift_shockstop_pro`) is the primary comparison. The others are the ShockStop with the FAIR Drop Best (`redshift_shockstop_pro_drop_best`) and the generic rigid posts with 0, 15 and 25 mm setback (`setback_0`, `setback_15`, `setback_25`). The generic posts are fabricated placeholders. They take the Ritchey Comp Trail Zero’s length and insertion limits and a 40 mm rail clamp, Assumed from the 41–46 mm of real two-bolt cradles. That clamp was an unsourced 30 mm labeled “measured” until commit `a827ceb`. The longer clamp cut the generic posts’ rail slide from ±15 to ±10 mm. The ShockStop’s 20% sag step, 4.3 mm down the shaft and 5.5 mm rearward, is inferred from Redshift’s dimension photo and is Assumed. [Seatposts](../../internal/catalog/seatposts.go) · [Sag step](../../internal/measurements/fenrir.go)
- **Assumed.** The catalog has 18 frame entries, not 16. The Otso Fenrir Stainless appears twice, once per Tuning Chip position (`otso-fenrir-stainless` middle, `otso-fenrir-stainless-rear`). Each sensitivity run ranks all 18.
- Gates, tiers and tie-breaks are as stated in the [audit README](README.md#questions-the-audit-must-answer). A BRP miss is target minus placed. A positive X miss means the saddle sits behind its target, and a positive Y miss means it sits below.

## Exact ranking (T6)

- **Proved — one score.** `FitFrontBuilds` scores every candidate twice. A score without attributes decides pruning (`rankScore`), and the full score is the one stored (`buildScore`). Both now take their total from one weighted sum (`weightedTotal`), which rounds each product before adding it. Tier, `GripR` and the BRP misses come from the same code as `ScoreBuild`. So a candidate is pruned against exactly the score it would be sorted by. [Scoring](../../internal/scoring/scoring.go)
- **Tested — the defect.** Before the fix, `buildScore` accumulated `Weight × Score` in a loop, which Go may compile as fused multiply-adds. `rankScore` added products it had already rounded. One case is no BRP target, grip radius `1 + 5e−10`, stem score 0 and 25 mm of spacers. Pruning saw a total of `60.93890536146714`, and the stored total was `60.938905361467135`. `TestPruneScoreMatchesStoredScore` now holds the two equal across targets with no BRP, a reached BRP and a far one, three weight sets, grip radii at, just past and well past the gate, and every spacer stack. [Ranking invariants](../../internal/scoring/ranking_invariants_test.go)
- **Proved — a total order within one frameset.** `CompareScoredBuilds` compares fit rank first. Ties go to fewer spacers, a shorter stem, a smaller absolute stem angle, positive before negative, then fork position. `FitFrontBuilds` rejects duplicate stems by length and angle, and its spacer stacks are distinct. So no two candidates on one seated frameset compare equal. Inserting each into a kept list sorted by a strict total order yields exactly the first `limit` elements of the full sort, whatever the order of evaluation. That holds when fit rank ties at the cutoff.
- **Proved — across forks.** The `/bike` all-fork ranking keeps each fork’s top `limit` and merges them under the same order, with fork position as the last key. Any build in the overall top `limit` is in its own fork’s top `limit`, so the merge loses none of them. [Bike ranking](../../internal/query/bike.go)
- **Proved — across frames.** `compare.Rank` keeps each row’s best build. Rows sort by fit rank, then frame ID, declared size order and declared fork order (`compareRows`). Validation rejects duplicate frame IDs, sizes and forks, so the order is total. `TopPerFrame` and `Top` then cut the one sorted list. Workers write each row to its own index, and the final sort uses a total order. So the result does not depend on which worker finishes first. [Compare](../../internal/compare/compare.go)
- **Proved — insertion margin.** Neither the score nor any comparator reads the placement’s bounds. Two legal builds that differ only in remaining seatpost insertion therefore score and rank identically.
- **Tested — exhaustive parity.** Independent references attach, place and score every spacer stack and stem with `ScoreBuild`, sort the results, and compare them with the production paths element for element.
  - `TestFitAcrossForksMatchesExhaustiveScoring` covers the Fenrir with every offered fork listed twice in a row, so twin builds tie exactly. Those are 26,964 builds at limits 1–7, 9 and 25. It also covers three twinned forks and twelve stems, 504 builds at limits 1, 5, 11, 84, 501, 504 and 600. Each case runs with and without a BRP target.
  - `TestRankMatchesExhaustiveReference` adds an exact twin of the Krampus frame and checks every `TopPerFrame` of 0, 1, 2, 3 and 7 against every `Top` from 0 to one past the row count.
  - `TestRankIsDeterministicAcrossWorkers` compares one worker with eight, five times.
  - The comparators’ reflexivity, antisymmetry and transitivity are checked on grids that cover all four tiers and every tie-break field.

  [Bike reference](../../internal/query/bike_internal_test.go) · [Compare reference](../../internal/compare/compare_reference_test.go)
- **Tested — gate edges and weights.** BRP misses of 2 and 10 mm, and grip radius 1 on both oval axes, pass at the gate, at `+5e−10` and at `−1e−6`. They fail at `+1e−6` (`TestScoreBuildGateBoundaries`). Without a BRP target, the total is the weighted mean over the six non-saddle attributes (`TestScoreBuildRenormalizesWithoutBRP`).
- **Tested — spacer stacks.** These are the stacks offered for a maximum spacer height and step. A 0 mm maximum gives only 0 mm. A maximum of 30 mm in 5 mm steps gives every stack from 0 to 30. A maximum of 27 mm stops at 25, because spacers come in whole steps. A 7 mm step under 30 gives 0, 7, 14, 21 and 28. A step longer than the maximum gives only 0 mm. A maximum within `1e−9` mm below a multiple includes that multiple, clipped to the maximum. No stack exceeds the maximum, and 0 mm is always offered (`TestFitFrontBuildsSpacerStacks`).
- **Tested — invalid input.** `FitFrontBuilds` rejects empty, duplicate and invalid stems, a spacer step that is zero, negative or not finite, and a limit below 1 (`TestFitFrontBuildsRejectsInvalidOptions`). Existing tests cover the rest of the plan’s list. `TestRankRejectsInvalidRequests` covers missing targets, seatpost or handlebar, negative `Top` or `TopPerFrame`, missing fork builders, unsupported travel and duplicate IDs. `TestRankRejectsInvalidForkLowerCups` covers lower cups. `TestScoreBuildErrors` covers non-finite targets, invalid stem scores and zero weights.
- **Tested — the new tests catch their defects.** Each mutation below was applied to production code, run, then reverted:
  - Dropping the frame-ID tie-break fails the row-order and exhaustive Rank tests.
  - Keeping one row too many fails the exhaustive Rank test at `Top` 1.
  - Merging a build ahead of its equals fails the all-fork test at limit 2.
  - Removing the BRP height tolerance fails the gate test: `+5e−10` became `fits_grip`.
  - Renormalizing over all nine weights fails the renormalization test: a total of 30.71 against 52.39.
  - Dropping the grip tie-break inside `fits_all` leaves a valid strict weak order. The new tests correctly pass it, and the existing `TestFitTierRankAndCompareFitRank` catches it.

## Sensitivity method

- **Observed — harness.** Temporary tests in `internal/catalog` built each request with `query.ParseCompare`. The request set the post, the BRP and HandGrip coordinates and `top_per_frame=0`, and adapted every catalog frame as `/compare` does. For each frame, the best row is its first row. Frames are ranked by `CompareFitRank`, then frame ID. A perturbation applies to one frame at a time while the other 17 stay nominal, unless it is a target shift, which applies to all. Each nominal build is also reapplied, unchanged, to the perturbed frame. That gives the dynamic BRP and HandGrip drift before refitting. The drift figures below are per-coordinate maxima. For each coordinate, the harness kept the largest-magnitude signed change over all realizations, so the X and Y figures can come from different realizations and are not one displacement. In every run below, the nominal settings stayed legal on the perturbed frame.
- **Reading the results.** Below, “FitsAll 45 / FitsBRP 4” means 45 trials ended in `fits_all` and 4 in `fits_brp`. Rail margin is the distance from the rail offset to its nearer stop. Insertion margin is the distance from the post’s insertion to its nearer limit. Rank is the frame’s position among all 18 by best row.

## Nominal fits

- **Observed.** Leaders and fits on a gate or a stop:
  - **Stock ShockStop.**
    - Leaders: Krampus XL 98.55; Sklar PBJ L 98.12; Surly ECR XL 95.83; Seven Expedition 926f (`seven-expedition-926f`) S 64cm 94.20; Seven Custom Rev2 94.16.
    - The Seven Custom (rev 1) is `fits_all` exactly on the X gate, with miss `(−10.00, +1.88)` and its insertion at the limit. Thirteen frames are `fits_all`.
  - **Drop Best.**
    - Leaders: Turner Venn Ti L 99.66; Binary Kinetik L 99.09; Fenrir rear XL 98.89; Esker Hayduke S3 98.86; Fenrir middle XL 98.75.
    - Eleven frames are `fits_all`.
  - **setback_0.**
    - Leaders: Krampus XL 97.03; 926f S 65cm 95.64.
    - Eight frames are `fits_all`. The Salsa Cutthroat and the Binary Havok are `fits_neither`.
  - **setback_15.**
    - Leaders: Krampus 98.57; Sklar 98.45.
    - Fifteen frames are `fits_all`. The Kinetik ML sits on the X gate at `(−10.00, −0.11)`.
  - **setback_25.**
    - Leaders: Sklar 99.27; Esker 98.89.
    - Seventeen frames are `fits_all`. The Fairlight Holt 2 M is `fits_grip`. The 926f S 59cm is `fits_all` with grip radius 0.997, at the oval’s edge.

## Target shifts

- **Observed — the 1σ and 2σ box.** Each post had 49 trials. These are the nominal targets, then at 1σ and 2σ each of the eight single-coordinate shifts and the 16 corners of the four-coordinate box. Every frame faced the same pair of targets in a trial. Rank-1 counts out of 49:
  - Stock: Krampus 47, Sklar 2.
  - Drop Best: Turner 30, Kinetik 10, Fenrir middle 6, Fenrir rear 3.
  - setback_0: Krampus 31, 926f 18.
  - setback_15: Krampus 35, Sklar 14.
  - setback_25: Sklar 39, Krampus 5, Turner 5.
- **Observed — leaders’ margins.** On the stock post, the Krampus stays `fits_all` in all 49 trials, with rail margin at least 2.38 mm and insertion margin at least 41.7 mm. The Sklar stays `fits_all` with a worst X miss of −2.76 mm. On the Drop Best, the top five stay `fits_all` with totals between 95.8 and 100.0. Their totals are within about 1–2 points of each other in each trial, so their order is a near-tie.
- **Observed — tier movers on the stock post.**
  - Cutthroat: FitsAll 45 / FitsBRP 4.
  - Esker: FitsAll 44 / FitsGrip 5.
  - Fenrir rear: 31 / 18.
  - Havok: FitsAll 31 / FitsGrip 9 / FitsNeither 9.
  - Seven Custom: 25 / 24.
  - Turner: 9 / 40.
  - Fenrir middle: 18 / 31.
- **Observed — tier movers on the Drop Best.**
  - Seven Custom Rev2: 31 / 18.
  - Seven Expedition 926d (`seven-expedition-926d`): FitsAll 44 / FitsBRP 5.
  - Tumbleweed Sunliner: 18 / 31.
  - Krampus: 18 / 31.
  - Salsa Fargo: 13 / 36.
  - Revel El Jefe: 8 / 41.
  - Seven Custom: 14 / 35.
- **Observed — tier movers on the rigid posts.** On setback_0, the Sklar, ECR and Fargo each lose `fits_all` in 9 trials. On setback_15, the Kinetik is FitsAll 31 / FitsGrip 18 and the Fenrir rear is FitsAll 45 / FitsBRP 4. On setback_25, the El Jefe is 31 / 18 and the Fairlight is FitsAll 14 / FitsGrip 35.
- **Observed — BRP.x sweep toward Matt’s setback estimate.** BRP.x moved forward by 0, 2.5, 5, 7.42, 10, 12.42 and 15 mm, and HandGrip moved with it. The 7.42 mm step puts the saddle 10 mm behind the stock ShockStop’s rearmost rail position, which is Matt’s estimate. The 12.42 mm step is the planned 5 mm test. On the stock post, that rearmost position puts BRP.x at −198.88 at the target height. Treating the model’s rail stop as Matt’s rail mark is Assumed. The number of `fits_all` frames over the sweep:
  - Stock: 13, 14, 14, 15, 15, 16, 16. The Krampus leads through 7.42 mm and the Sklar from 10 mm. The Esker rises from 10th to 2nd.
  - Drop Best: 11, 11, 10, 9, 8, 7, 7. The Kinetik takes first from 5 mm.
  - setback_0: 8, 8, 9, 10, 11, 12, 12. The Krampus leads throughout.
  - setback_15: 15, 16, 16, 16, 17, 17, 18. The Sklar leads from 2.5 mm.
  - setback_25: 17, 17, 18, 18, 18, 16, 16. The Turner leads from 10 mm.

## Physical inputs

- **Observed — chart rounding.** Each frame had 142 realizations: each of the seven fit-input columns alone at plus and minus its `ChartPrecision` half-width, and all 128 corners. The columns are reach or effective top tube, stack, head angle, head tube length, BB drop, chainstay and seat angle. Derived reach is recomputed from the same perturbed effective top tube, stack and seat angle (Seven Custom, Seven Custom Rev2, Turner). Wheelbase is a chart check, not a fit input.
  - **Drift.** The Fenrir middle with the stock post drifts the most. BRP moves up to 8.44 mm in X and 2.68 mm in Y. HandGrip moves up to 2.71 mm in X and 1.07 mm in Y. The worst HandGrip X drift is 8.54 mm, on the Turner, whose reach is derived. The two Seven Customs and the Fairlight drift the least, with BRP moving at most about 1.6 mm in X and 0.5 mm in Y.
  - **Leaders.** Refitting absorbs most of the drift. On the stock post, the Krampus (rank 1–2), Sklar (1–3), ECR, Fargo, Cutthroat, Seven Custom Rev2 and both 926s stay `fits_all` in all 142 realizations. On the Drop Best, the five leaders stay `fits_all`, each with rank between 1 and 6.
  - **Tier movers, stock post.**
    - Havok: FitsAll 77 / FitsNeither 65.
    - Esker: 93 / 49 FitsGrip.
    - Fenrir middle: 66 / 76.
    - Fenrir rear: 76 / 66.
    - Seven Custom: 109 / 33, with worst X miss −23.66 at seat angle −0.05°.
    - Sunliner: 114 / 28.
    - Turner: 37 / 105.
  - **Tier movers, Drop Best.** Fargo 65 / 77, Krampus 65 / 77, Sunliner 66 / 76, Seven Custom 4 / 138.
  - **Tier movers, setback_0.**
    - Seven Customs: 122 / 20.
    - Sklar: 109 / 33.
    - ECR: 114 / 28.
    - Fargo: FitsAll 77 / FitsBRP 4 / FitsNeither 61.
    - Esker: 61 / 81.
    - Sunliner: 65 / 77.
  - **Tier movers, setback_15.** Havok 114 / 12 FitsBRP / 16 FitsGrip, Kinetik 76 / 66, Fenrir middle 81 / 12 / 49, Fenrir rear 109 / 1 / 32, El Jefe 4 / 138, Turner 66 / 76.
  - **Tier movers, setback_25.** El Jefe 77 / 65.
- **Observed — fork sag ±5 percentage points.** Every suspension fork’s seated sag moved by −5 and +5 points; rigid forks stayed at 0%.
  - **Drift.** On a suspension fork, 5 points of sag moved the fixed build’s BRP by up to about 3.5 mm in X and 1.1 mm in Y, and HandGrip by up to 3.6 mm in X and 2.7 mm in Y. More sag rotates the frame nose-down about the BB. That moves BRP forward and up, and HandGrip forward and down; less sag reverses both. For example, the Fenrir middle L on its SID D1 110 fork, with the stock post at 200 mm insertion and rail offset 0, moved BRP `(+2.70, +0.81)` and HandGrip `(+3.13, −2.04)` mm from 15% to 20% sag (`bikegeo bike`). Frames whose nominal fork is rigid show no drift.
  - **Stock post.** The Fenrir middle and Fenrir rear are `fits_all` at −5 points and `fits_grip` at +5. The Esker switches to S4 at +5 (`(−8.59, 0)`).
  - **Drop Best.** No tier changes. The leaders keep their ranks within one place.
  - **Rigid posts.** On setback_0, the Sklar is `fits_all` at −5 and `fits_grip` at +5. On setback_15, the Kinetik and the Turner each change tier. On setback_25, the El Jefe and the Fairlight each change tier, and the Turner ranges from rank 3 to 13 (total 97.9 at −5 points, 92.4 at +5).
- **Observed — inputs kept visible (Assumed).**
  - **Seven Custom stack.** The stack is read from a drawing. In the exploratory trial, ±2 mm of stack moves it between tiers on two posts:
    - Stock post: −2 mm gives `fits_grip` at X −23.05; +2 mm keeps `fits_all` at X −10.00.
    - setback_0: +2 mm gives `fits_grip` at X −11.01.
    - On the other posts its tier is unchanged.
  - **Sklar PBJ L axle-height allowance (0.4 mm), read as stack −0.4 mm.** Rank and tier are unchanged on every post; drift is BRP `(−0.23, −0.08)` mm.
  - **Esker Hayduke S4 wheelbase allowance (1.2 mm), read as reach +1.2 mm.** No nominal fit uses S4, so it changes nothing.
  - **ShockStop sag step.** It moves the saddle but not the hands. So an error in it acts like the BRP-only target shifts above, which bracket about ±3 mm in X and ±0.8 mm in Y at 1σ.
  - **Generic rigid posts.** See the post-motion trial below.
- **Observed — bent seat tubes.** The Fairlight’s catalog seat angle is the published effective angle at 700 mm saddle height. Matt’s 746 mm saddle height falls between that row and the 800 mm row, which is 0.1° slacker in every size. Applying the 800 mm row moves the fixed build’s BRP by `(−1.19, −0.3…−0.4)` mm, rearward and down. On the Drop Best, the Fairlight XL is a marginal `fits_all`: rail margin 2.2 mm, and X at −10.00 in the 2σ box. It stays `fits_all` at rank 8 with both rows (totals 91.76 and 91.98). With every other post the Fairlight stays `fits_grip` with both rows, at X misses from −13.7 to −52.0 mm. **Flag:** the El Jefe prints `75°/73.3°` with no saddle height for the effective angle. Every nominal El Jefe fit has its rail at a stop (margin 0), so its rail margin is the one that matters. At this saddle height each 0.1° of effective seat angle moves BRP about 1.2 mm in X. The nominal fit is kept.
- **Observed — rigid-post motion ±2 mm (exploratory).** Some rigid-post fits sit on the X gate: the Kinetik on setback_15 and both Seven Customs on setback_0. So the generic posts’ geometry was varied by ±2 mm in X and Y, nine combinations each. A post that seats the saddle `d` mm away from the model is the same as a BRP target moved `−d` with HandGrip fixed.
  - setback_0: the Seven Custom and Rev2 each go to `fits_grip` in 3 of 9 combinations, worst X −12.4 mm. The Krampus leads 7 of 9, the 926f 2.
  - setback_15: the Kinetik ML is FitsAll 5 / FitsGrip 4, and the Turner FitsAll 3 / FitsGrip 6. The Krampus leads all 9.
  - setback_25: no tier changes. The Sklar leads all 9. The El Jefe M stays `fits_all` with insertion margin down to 1.1 mm.
- **Observed — shared-input chart check.**
  - **Trigger.** The catalog test gives each chart check its own worst-case rounding budget. A separate exact check on the linearized model found two charts that pass both checks, but only with incompatible perturbations. For each size with a published wheelbase, it asked whether one set of column values, each within its half-width, puts both mismatches within their allowances. 48 sizes have one realization that passes both. The Salsa Cutthroat in every size and the Esker Hayduke S4 have none: the nearest misses by 0.65–0.66 mm.
  - **Cutthroat.** The chart’s two-decimal lengths put the front axle where a 481.20 mm fork with 51 mm offset puts it, in every size. With that basis both mismatches are about 0, and the shared margin is +1.14 mm. With the printed 483 mm basis, axle height is −1.68 mm, which only a slacker head angle can absorb. That angle lengthens the wheelbase, and the wheelbase is printed to 0.01 mm. A shared realization would need a 0.73 mm axle-height allowance or a 1.5 mm wheelbase allowance. The legacy 481 mm basis passes the shared check with a margin of +0.95 mm.
  - **Esker S4.** The 1.2 mm wheelbase allowance was sized against the independent budget. A steeper head angle shortens the wheelbase but also lowers the front axle, which is already 0.91 mm low. So a shared realization needs a 2.69 mm wheelbase allowance with no axle-height allowance.
  - **Records.** Both explanations are in the source records. The basis fork and allowances don’t enter fitting, so no fit result changes. [Cutthroat record](../../internal/catalog/frame_salsa_cutthroat.md) · [Esker record](../../internal/catalog/frame_esker_hayduke.md)
- **Context — Fenrir survey.** The final survey of Matt’s Fenrir differs from the chart, as measured minus chart: chainstay +1.13, BB drop +0.22, wheelbase −1.62, stack +0.42, reach −2.20, head tube −0.08, front center −2.73 mm; head angle +0.05°, seat angle −0.24°. One frame says nothing about manufacturing spread, and no allowance for it enters any candidate. [Forward placement](02-forward-placement.md)

## Findings for later scoring work

These are scoring-model behaviors, not defects. Each is evidence for a [deferred follow-up](../DESIGN.md#deferred-follow-ups): the score-distance display and near-tie bands, or the fit-sensitivity score.

- **Observed — near-ties change order.** On the Drop Best, the top five totals sit within about 1–2 points, and the leader changes within the 1σ box. A rank there is not a decisive difference.
- **Observed — height-first fallback.** When minimum insertion stops the saddle too low, the rear fit minimizes the height miss before the fore-aft miss. The Seven Custom on the stock post sits at X −10.00, Y +1.88 at nominal, 1.88 mm below its target with the post at minimum insertion. Moving BRP 2.96 mm rearward (1σ) moves the saddle to the forward rail stop, where the nose-up rails raise it: X −27.21, Y +0.63. That trades 14 mm of fore-aft miss for 1.25 mm of height.
- **Observed — saturating BRP curves within one tier.** The El Jefe on the Drop Best, 1σ corner with BRP `(+2.96, +0.76)` and HandGrip `(−1.68, −1.27)`, is an example. Its best L row is 12.91 mm too low: BRP Y score 0, X miss −7.82, X score 62, total 64.96. That L row ranks above its best XL row, which is 1.88 mm too low: Y score 54, X miss −25.52, X score 0, total 63.12. Both are `fits_grip`, where the total decides.

## Handoff

The scoring fix and the ranking tests settle T6 for discrete ranking. T7’s results are recorded above. With the stock post, the Krampus and Sklar lead every tested perturbation. With the other posts the leaders are close enough that rank order within the shortlist is not meaningful. Two chart-basis questions are open for Matt. Neither changes a fit:

- Should the Cutthroat’s basis fork be 481.2 mm, the length the chart implies?
- Should the Esker S4 allowance be widened to 2.69 mm?

Stage 6 remains deferred.
