# Pass 1: Semantics and correctness

Review of `docs/QUERY_CLAUSES_DESIGN.md` (status In Review, 2026-12-14) against the seven Semantic soundness questions, Composition among them, and "Where the hard code lives".

## Summary

- The pipeline's output is not yet a well-defined function of the table and the query, so the central claim (the streaming engine equals brute force for every clause combination) cannot be proved as the design stands. Where the function is defined, a simple retention rule makes the claim true, and finding 3 gives it.
- The setup grain and the fixed clause order are sound. The holes come from four places: height-out-of-range rows that lack the cockpit slots the new clauses read, an identity tie-break that picks which of hundreds of exactly tied setups a group shows, limits of 0, and a pruning rule the design asserts but never states.
- Rounding sort keys to 1e-6 does not do what the design says it does, and a measurement on two processor architectures shows the starting query does not need it.
- All eight questions in my groups are "no" or "unclear". Every fix is a few sentences in the design, not a different architecture, but four of them decide what the table is, so they belong before slice 1.

## How the figures below were measured

Every count in this report comes from one temporary test in `internal/query` (deleted afterwards) that ran the starting compare query (`data/start_compare.toml`) through the real code: `assembly.MateFrameset`, `assembly.OpenRearCockpit`, `fit.FitRear`, `SeatedFrameset.AttachFront`, and `GripOval.NormalizedRadius`, for every frame, size, fork, stem, and spacer stack. It ran on go1.27.2 darwin/arm64. The cross-architecture comparison ran the same test built for amd64 under Rosetta on the same machine. Hand-built rows were used only for the three pruning counterexamples in finding 3.

- **Table size today:** 902 framesets (frame, size, fork) and 2,991,934 setups, matching the design's "about 3.0 million across 902".
- **Rear outcomes on the Redshift ShockStop PRO seatpost (`redshift_shockstop_pro`), the starting seatpost:** 494 framesets are height out of range, 302 are rear limit, and 106 are reached.
- **Frames:** 15 of the 17 frames have both height-out-of-range framesets and other framesets. One frame (`revel-el-jefe`) has only height-out-of-range framesets.

## Answers to the review questions

### Semantic soundness

- **Relational correctness: no.** Each clause has a named construct, but four departures from SQL are unstated.
  - A part filter on a slot the row lacks: the Intent says SQL's `NULL` answer applies, and the streaming paragraph describes the opposite (finding 1).
  - Grouping is not PostgreSQL's `DISTINCT ON`. It is `ROW_NUMBER() OVER (PARTITION BY grouping slots ORDER BY the order) = 1`, the same construct as the per-group limit (finding 9).
  - A limit of 0: SQL returns no rows, today's code returns every row, and v2 rejected it (finding 4).
  - Two missing order values: SQL treats them as equal, and the design is silent (finding 6).
- **Composition: no.** Most combinations are defined by composing the stages, but the design shows a result only for a partition coarser than the grouping (its four examples) and for one finer. Not shown or not defined:
  - grouping unset with a per-group limit set (defined by "every setup is its own group", never shown);
  - a partition that neither contains nor is contained by the grouping (legal by silence, and the case that breaks naive pruning);
  - a count of 0, a count without a slot list, an empty slot list (finding 4);
  - any grouping, partition, or part filter that names a cockpit slot when the table holds height-out-of-range rows (finding 1);
  - grouping unset with no limit, which returns the whole table (see "Outside my groups").
- **Total order: unclear.** Yes for `/compare`, unclear for `/bike`.
  - `/compare`: every slot's IDs are unique, because the loaders reject duplicates (`internal/catalog/frame_file.go:95`, `frame_file.go:161`, `fork_file.go:68`, `fork_file.go:118`, `stems.go:79`, `internal/partdata/seatposts.go:92`). Spacer stacks are strictly increasing (`internal/fit/fit.go:806-812`). A height-out-of-range row is unique per frameset and rear parts. Rows of different outcomes never reach the tie-break. So no two distinct rows compare equal.
  - Rows that differ only in a fitted value cannot exist. A reached rear has exactly one insertion and rail offset (two unknowns, two equations: `internal/assembly/dof.go:81-87`), so the fitted values are a function of the identity.
  - `/bike`: the design does not say which forks the list holds when fork is varied, so completeness cannot be checked (finding 7).
- **Quantization: no.** The claim is false as stated, and the measurement shows no need for it (finding 5).
- **Missing values everywhere: no.** Defined under cutoffs only. Undefined as a part filter target, as a grouping or partition value, and between two missing order values. The funnel counts mix two units (findings 1 and 6).
- **No hidden preferences left: no.** The identity tie-break chooses the shown setup whenever the order keys tie, which they do by construction for every frameset-level and rear-level key (finding 2). The order among the three failing outcomes has no stated reason (finding 8). The section "Fixed rules" below classifies each rule.
- **Row grain: unclear.** One row per setup plus spacer stack is the right grain for a fit: it is the finest discrete choice, insertion and rail offset are determined, and a coarser view (best spacer stack per stem) is grouping by every slot. But the table as specified holds two grains, and `/bike`'s list is not covered by the row definition (findings 1 and 7).

### Implementation complexity and maintenance

- **Where the hard code lives: no.** The design says the engine "keeps only the setups that can still survive grouping and the limits" and that "this gives exactly the result of sorting the whole table". It gives no rule and no argument, only a test. Three natural pruning rules are wrong (finding 3).

## Findings

### 1. Height-out-of-range rows lack the cockpit slots, and three clauses have no defined result on them

- **Severity:** high. The row grain is one of the design's own one-way doors.
- **Confidence:** Confirmed.
- **Claim:** the table holds two row shapes, and part filters, grouping, and the per-group limit are undefined on the shape without a cockpit. For part filters the design gives two contradictory answers.
- **Evidence:**
  - **How common:** more than half the starting table. 494 of 902 framesets are height out of range on the starting seatpost, and 211 of 902 on each generic rigid post (`setback_0`, `setback_15`, `setback_25`).
  - **Part filters, the contradiction:** the Intent borrows "SQL's answers to edge cases such as a `NULL` in a `WHERE`", and the pipeline is written as a selection over `Setups`. Under that reading "exclude stem `generic-40-+6`" asks `stem NOT IN (…)` of a row with no stem, which is unknown, so the row is dropped. Excluding one stem then removes all 494 height-out-of-range rows, and because the funnel counts start after the part filters, no count reports it. "Streaming, not materializing" says the opposite: part filters are applied to parts before anything is computed, and a height-out-of-range row is produced before its cockpit is expanded, so it survives every stem and handlebar filter, including one that leaves no stem at all.
  - **Why the test will not catch it:** a brute-force oracle written from the formula and an engine written from the streaming paragraph disagree on that query. If one author writes both from the same reading, they agree and the equivalence test passes for either reading.
  - **Grouping:** the design's own example, "each frame's best 3 handlebars", is grouping `[frame, handlebar]` with 3 per `[frame]`. A height-out-of-range row has no handlebar. If "no handlebar" is one group, as SQL's `DISTINCT` treats `NULL`s, then 15 of 17 frames gain an extra row with no handlebar. If such rows join no group, they vanish and no count says so. The design picks neither.
  - **v2 never met this:** v2 partitioned only by frame size, fork, and seatpost (`v2/crates/analysis/src/solve.rs:859-870`), which every row has. Grouping by any slot is new here.
  - **Funnel counts mix units:** the counts would read reached 8,129, hands out of range 343,473, rear limit 1,001,734, and height out of range 494. The first three count setups and the last counts framesets. Those 494 framesets are 1,638,598 of today's setups, 55% of the table, and would read as 0.04% of it.
  - **The stated reason covers rear limit too:** "No stem or spacer stack can change a height miss" is true because the rear is fitted before the front (`internal/compare/compare.go:170-174`). No stem or spacer stack can change a rear-limit angle miss either, and those rows stay expanded. The real distinction is a judgment that `docs/FIT_TARGETS_DESIGN.md:128` already records: "A missed height also needs a different post or frame, while an angle miss only needs more rail or insertion."
- **Smallest change:** keep the short-circuit and add a paragraph "Rows without a cockpit" that states four things.
  - Part filters choose the catalog entries each slot offers, and the table is built from the chosen entries. A height-out-of-range row exists whenever its frameset and rear parts are chosen, whatever the cockpit filters say, because its miss holds for any cockpit. This departs from SQL's `NULL` rule, so say so.
  - In grouping and in a per-group partition, a missing slot value is one value of its own.
  - The funnel counts name their unit, or give framesets as well as setups for every outcome.
  - Why a height miss is collapsed and a rear-limit miss is not, citing the FIT_TARGETS_DESIGN reason.
  - The brute-force oracle must build its table by the same rule. If Matt would rather not decide these now, it becomes an Open Question that blocks slice 1, since slice 1 introduces the row shape.

### 2. Under grouping or a limit, the identity tie-break chooses which setup is shown

- **Severity:** high. It defeats Goal 1 in the query the Context uses to motivate the phase, and saved scenarios in phase 7 would inherit it.
- **Confidence:** Confirmed.
- **Claim:** for "most rail room first", and for every order key coarser than a setup, the cockpit shown for each frameset is picked by stem ID string order, a rule the query did not state.
- **Evidence:**
  - **The ties are structural:** rail room, insertion room, saddle room, and every frameset and handling figure are identical for all cockpits on one frameset and rear, because the rear is fitted once and the cockpits attach to it. Up to 3,317 rows (31 spacer stacks by 107 stems) tie exactly. Grouping keeps "the first row of each group under the order", so the identity key decides: stem ID, then spacer stack.
  - **Stem IDs sort as strings:** `generic-100-+0` is first, so 100 mm stems come before 40 mm stems, and `+` sorts before `-`.
  - **Measured effect:** 77 framesets have a reached row, with a median of 175 reached rows each and at most 453. The first reached row by identity is the closest-grip row in only 18 of the 77. Its `grip_r` has a median of 0.785 and a 90th percentile of 0.977, where 1.0 is the edge of the oval, so the shown cockpit usually sits near the edge.
  - **Example:** `surly-krampus` XL with fork `fox34_sl_120`, today's top row, has 398 reached rows. By identity the row shown is stem `generic-100-+17` (100 mm, +17°) with 0 mm of spacers at `grip_r` 0.968. The closest grip is stem `generic-80-+6` (80 mm, +6°) with 15 mm of spacers at `grip_r` 0.008.
  - **The design's own worked example has the same hole:** "shortest stem first, one row per frame, size and fork" ties across the spacer stacks and across the three 40 mm stems.
  - **Goal and Intent:** Goal 1 says "No setup is discarded by a rule the query didn't state." The Intent says "No hidden preferences in the engine."
  - **v2 guarded part of this and the design drops the guard without recording it:** v2 rejected grouping with no order keys "so picking one representative never falls back to arbitrary alphabetical IDs" (`v2/crates/analysis/src/scenario.rs:416-417` and `1176-1181`). The design says "no order keys means outcome then identity". v2's guard would not catch keys that tie, so restoring it is not enough by itself.
- **Smallest change:**
  - Report with every output row how many rows of its group tie with it on the outcome and every order key. v2 reported a per-partition count of the setups sharing the winning row's outcome (`v2/crates/analysis/src/solve.rs:331`), and the streaming engine can hold a tie count as one integer per group.
  - Say in the design and the CLI help that the identity key is not a preference, and that a tie count above 1 means the query did not distinguish the shown setup from the others.
  - Open Question for Matt: should a grouped query with no order keys be rejected, as v2 did?

### 3. The pruning rule is asserted, not stated, and three natural versions of it are wrong

- **Severity:** medium.
- **Confidence:** Confirmed. Each counterexample ran as a toy test against a literal sort.
- **Claim:** the design leaves the retention rule to the implementation, and the obvious ways to "keep only what can survive the limits" lose rows.
- **Evidence, with rows listed best first unless arrival order is given:**
  - **A per-group limit pruning under a grouping it does not contain:** group by `[fork]`, 1 per `[frame]`. Rows arrive as (krampus, fox34, ranked 2nd), (krampus, sid, ranked 3rd), (fenrir, fox34, ranked 1st). Brute force keeps (fenrir, fox34) and (krampus, sid). An engine that drops (krampus, sid) on arrival, because krampus already holds one better group, returns only (fenrir, fox34): the fox34 group later moved to fenrir.
  - **Best rows per partition, then grouping:** group by `[frame, size]`, 2 per `[frame]`. Rows (krampus, L, 1st), (krampus, L, 2nd), (krampus, XL, 3rd). Brute force keeps the 1st and 3rd. An engine that keeps krampus's two best rows and then groups returns only the 1st.
  - **The overall limit ahead of the per-group limit:** no grouping, 1 per `[frame]`, overall limit 2. Rows (krampus, 1st), (krampus, 2nd), (fenrir, 3rd). Brute force keeps the 1st and 3rd. A two-row heap followed by the per-frame cut returns only the 1st.
- **Smallest change:** state the rule and its argument in "Streaming, not materializing".
  - The order is total, so the result does not depend on arrival order.
  - Grouping, the per-group limit, and the overall limit are one operation, "keep the first so many rows of each partition", applied three times: over the grouping slots with a count of 1, over the partition slots with the per-group count, and over no slots with the overall count.
  - Only the first of the three that the query sets may discard rows during enumeration. It keeps that many best rows per partition value. This is exact because a row's partition value never changes and a row is displaced only by that many better rows of its own partition, which are still there at the end.
  - Every later stage runs literally on what the first kept. With grouping set, the engine holds one row per group and the limits discard nothing during enumeration.
  - Require the brute-force test to include the three shapes above and a partition that neither contains nor is contained by the grouping.

### 4. A limit of 0 has three possible meanings and the design picks none

- **Severity:** medium.
- **Confidence:** Confirmed.
- **Claim:** `limit.rows` keeps its name in the new design, and nothing says whether 0 keeps every row, returns none, or is rejected.
- **Evidence:**
  - **Today 0 keeps every row:** `internal/query/sections.go:92-99`, `internal/compare/compare.go:70-71`, and the generated field reference agents read (`internal/query/fielddocs_gen.go:39` and `121`).
  - **SQL returns no rows**, and the Intent says the engine borrows SQL's answers to edge cases.
  - **v2 rejected it:** "limit must be >= 1" (`v2/crates/analysis/src/scenario.rs:1183-1187`). `/bike`'s fitting also rejects a limit below 1 today (`internal/fit/fit.go:682-684`).
  - **The risk:** if the engine follows SQL, a saved URL with `limit.rows=0` keeps decoding and returns nothing. The retired keys fail by name; this one would change meaning silently. The engine and its oracle, written together, would agree on whichever meaning the author assumed.
  - **Also unstated:** a per-group count with no slot list, a slot list with no count, an empty slot list (which would duplicate the overall limit), and a slot named twice.
- **Smallest change:** one sentence in "Grouping and limits": every count is a positive integer, unset means no limit, and 0 is rejected with an error that says to leave the key unset. Add that a per-group limit needs both a non-empty slot list and a count. Add `limit.rows=0` to the Migration list. Coverage keeps its own 0-keeps-all meaning, so the split of compare's limit section from coverage's must land no later than the change of meaning.

### 5. Rounding sort keys to 1e-6: the claim is false, the measurement shows no need, and the scope is undefined

- **Severity:** medium.
- **Confidence:** Confirmed.
- **Claim:** rounding does not stop round-off from flipping near-ties. It moves the weak spot from pairs of close values to single values near a bucket edge, and it is a fixed tolerance in the analysis layer.
- **Evidence:**
  - **False as stated:** a value within round-off of a bucket edge moves a whole 1e-6 when its last bit changes. In the starting table 5 rows have a `grip_r` within 1e-12 of an edge, and 5,969 within 1e-9.
  - **Round-off between architectures is real:** 2,331,474 of the 2,991,934 `grip_r` values differ in their last bits between arm64 and amd64. The largest difference is 1.07e-13.
  - **Exact comparison already gives the same order on both:** the complete order of the 3,317 cockpits in each of the 902 framesets is identical on arm64 and amd64 under plain exact comparison. No two setups in a frameset have `grip_r` closer than 1e-12, and one pair is closer than 1e-9. No value changed bucket between the two architectures either, so rounding gained and lost nothing here.
  - **Pins are safe either way for the starting compare query:** rounding changes no frameset's winning setup and no position in the 902-row order. The two leading setups of a frameset are never closer than 4.0e-5 in `grip_r`, and neighbouring rows are never closer than 2.7e-5 on the key that separates them.
  - **What rounding does change:** 702 neighbouring pairs inside framesets share a bucket. Under the design they are ordered by the later keys instead of by `grip_r`. That is a tolerance: a difference under 1e-6 is treated as none.
  - **Where round-off has actually bitten:** one unit test that built exact ties by hand, fixed by building the fixture differently (commit `4322d598`, "Give hardware tie-break tests an exact grip target").
  - **v2's reason is gone:** v2 rounded only the continuous joint values inside its identity key and compared order keys exactly (`v2/crates/analysis/src/solve.rs:1470-1476` and `1486-1499`). This design's identity key holds no continuous value.
  - **Scope:** "rounded before comparing" does not say whether cutoffs compare rounded values or whether the readout reports them. If only the order rounds, the output can list rows whose reported `grip_r` is not in order, and "`grip_r` at most 1" drops a row at 1 + 5e-10 that the outcome rule calls reached (`internal/fit/fit.go:25` and `589`).
  - **Project rule:** AGENTS.md's "Physical core vs. analysis" says any tolerance in the analysis layer is an explicit user-visible setting. A fixed 1e-6 rounding in the clause engine is a tolerance that is not a setting. Keeping it relaxes that rule, which the design's Review rule says must be called out. AGENTS.md's floating-point threat model also lists drift below 1e-6 mm among the hazards never to guard against.
- **Smallest change:** Open Question, "Drop the rounding?" I recommend dropping it: the order is exact comparison, then identity. That changes the phase 6a line in `docs/TAKE_FROM_V2.md` ("quantize sort keys to `1e-6`"), which is a plan change to record. If Matt keeps it, replace "never flips a near-tie" with what it does, round each figure once where it is computed so cutoffs, order, and readout share one value, and record the AGENTS.md exception.

### 6. Missing order values rest on a property no test holds, and two missing values are never defined

- **Severity:** medium.
- **Confidence:** Confirmed for the unstated cases, Plausible for the future break.
- **Claim:** "an order key never compares a value with a missing one" is true of today's figure list, not of the design, and the comparison of two missing values happens on every starting query.
- **Evidence:**
  - **Two missing values:** the starting order's first key is the BRP angle miss size, which the design calls "truly undefined" on a height-out-of-range row. All 494 such rows compare missing against missing on that key. The design needs to say they tie.
  - **The property holds today:** I checked each listed figure. Cockpit and saddle-room figures are absent exactly on height-out-of-range rows, frameset figures are always present, and the miss figures follow the stated rule.
  - **Nothing enforces it:** figures that would break it are close at hand. Only linkage seatposts have sag fields (`data/seatposts.toml`). Rigid forks take no sag (`internal/query/sections.go:76`). A range may be unbounded on one side, and the readout then omits that limit (`internal/bounds/range.go:17-20`, `internal/query/placement_readout.go:86-94`), so "room to the limit" would have no value. The figure rule requires a key for each new figure but not a rule for ordering it against a missing value.
  - **v2 had the rule:** a missing value sorts after every value in either direction, and two missing values tie (`v2/crates/analysis/src/solve.rs:1470-1473`).
  - **No BRP target:** `/bike` allows a grip target with fixed hands and no BRP target (`internal/query/bike.go:81-91` and `777-788`). The design says a miss is 0 where the target was hit and undefined on a height miss. It does not say what a miss or "saddle room at the target BRP height" is when there is no target. Today's code treats the miss as 0 (`internal/fit/fit.go:196-206`).
  - **Key against readout:** a reached row's readout carries no BRP angle miss (`internal/query/bike_readout.go:263`, written only for a rear-limit row at `314-316`), while its key is 0. An agent reading the readout would apply the `NULL` rule and expect "BRP angle miss at most 1°" to drop the row.
- **Smallest change:** adopt v2's rule in one sentence. Add a test, failing closed, that every figure's presence depends only on the outcome and the query. State the no-target case. Record for phase 6b that the readout should show a miss of 0 wherever the key is 0.

### 7. `/bike`'s fitted list is not covered by the row definition

- **Severity:** medium.
- **Confidence:** Confirmed.
- **Claim:** the design's premise about non-catalog forks is wrong, the list's rows are unspecified when fork is varied, and two row cases are missing.
- **Evidence:**
  - **The premise:** the design says "the build may use the basis fork with a typed-in axle-to-crown and lower cup". The code rejects typed-in values on the basis fork (`internal/query/bike.go:60-66` and `353-366`). The real non-catalog cases are the basis fork, which uses the chart frame with its published chainstay and the chart's axle-to-crown and cup (`bike.go:527-532` and `575-576`), and a catalog fork with a typed-in axle-to-crown or cup stack.
  - **Fork varied, today:** the list holds the frame's catalog forks only, each at its catalog axle-to-crown with the cup it installs with, on the installed frame at maximum chainstay (`bike.go:609-615`, `744-752`, `804-813`). The typed-in values are dropped, the basis fork is not in the list, and the lower cup and the frame's chainstay both change. So "Every other slot keeps the build's part" does not describe the lower cup or the frame.
  - **Fork varied, under the design:** unspecified. If the list also includes the build's own fork, a catalog fork with a typed-in axle-to-crown sits beside the same fork at its catalog length. The two rows share a fork ID, the identity key cannot separate them, and with no order keys two distinct rows compare equal. The basis fork has no "declared fork order" at all.
  - **No BRP target:** the rear is not fitted. The list uses the entered insertion and rail offset (`bike.go:777-788`). The design defines a row as having "the rear fitted to the target".
  - **Height out of range:** today the list on such a build still ranks cockpits, and a test pins it: every build in the list must carry `stem_id`, `grip_r`, `grip_miss`, `grip_target`, and `placement` (`cmd/bikegeo/main_test.go:911-921`). Under the design the list is one row with no cockpit. Slice 2 says "Pins stay the same".
- **Smallest change:** in the `/bike` section, state that a varied fork takes the frame's catalog forks, each with its catalog axle-to-crown and cup on the installed frame, that the typed-in values are then unused, and that the build's own non-catalog fork is never a row. State the no-BRP-target case. Add the `/bike` height-out-of-range pin to slice 2's recorded pin changes, or exempt `/bike` from the short-circuit, which is Matt's call.

### 8. The order among the three failing outcomes has no stated reason

- **Severity:** low.
- **Confidence:** Confirmed.
- **Claim:** the design argues for reached first and for separating outcomes, but not for hands out of range before rear limit before height out of range.
- **Evidence:** the two reasons under "Outcome always sorts first" need only that reached leads and that outcomes do not interleave. Under the fixed order a rear-limit row 0.05° off its angle with the hands dead center ranks below a row whose hands are 300 mm out. A reason exists in `docs/FIT_TARGETS_DESIGN.md:128`: the remedy grows from a stem, to rail or insertion, to a different post or frame.
- **Smallest change:** one sentence giving that reason, and a statement that this is a fixed, stated convention and not a clause: the outcome filter can isolate an outcome but nothing reorders them.

### 9. Grouping, the per-group limit, and the overall limit are one operation, and `DISTINCT ON` is the wrong name

- **Severity:** low.
- **Confidence:** Confirmed.
- **Claim:** "the first row of each group under an order that does not lead with the grouping columns" is `ROW_NUMBER() OVER (PARTITION BY … ORDER BY …) = 1`, re-sorted by the same order. PostgreSQL's `DISTINCT ON` requires the grouping columns to lead the order, so it is not the same construct.
- **Evidence:** the design's pipeline, steps 4 to 6. Grouping is the per-group limit with a count of 1, and the overall limit is the per-group limit over no slots.
- **Smallest change:** name the construct in "Overview" and note the departure from `DISTINCT ON`. Writing the three as one operation lets the missing-value, zero-count, empty-list, and pruning rules be stated once (findings 1, 3, and 4). This does not ask for different keys.

### 10. No single slot order reproduces both of today's tie-breaks

- **Severity:** low.
- **Confidence:** Confirmed.
- **Claim:** "This keeps today's pinned order" cannot hold for both commands in general.
- **Evidence:** `/compare` today breaks ties by stem ID, then frame ID, size, and fork (`internal/fit/fit.go:646-654`, then `internal/compare/compare.go:365-371`). `/bike` breaks them by fork, then stem ID (`fit.go:651-653`). One fixed slot order cannot put the stem both before and after the fork. It is unobservable today: the stem ID is reached only when two stems share a length and angle, and none of the 107 catalog stems do. It becomes observable when a stem with the same length and angle and a different clamp height is added, which phase 4 made possible.
- **Smallest change:** say the slot order is new, list it, and say it matches today's order on today's catalog.

### 11. One figure may be computed two ways

- **Severity:** low.
- **Confidence:** Plausible.
- **Claim:** "Only surviving rows get a full `Build.Place`" implies the figures a row is ordered on come from a cheaper path than the readout's, and the two can differ in the last bits.
- **Evidence:** the measurement in finding 5 shows that fused multiply-add alone changes 78% of `grip_r` values in their last bits. A second code path would do the same on one machine. With rounding, a reported figure could land in a different bucket from the one it was sorted in. The brute-force test would not see it if the oracle reads the engine's figures.
- **Smallest change:** one sentence: the readout reports exactly the figure values the row was ordered and cut on, with a test that compares them bit for bit.

### 12. Two small gaps in the filter and slot wording

- **Severity:** low.
- **Confidence:** Confirmed.
- **Repeated exclude:** AGENTS.md says repeats of one filter key combine with OR. A repeated exclude must remove a row that matches any of its values, which is OR over the removal, not over the keep condition. Say so, so the rule is read one way.
- **Size:** a size's filter and grouping value is a name shared across frames ("L"), while its order is its position within one frame. Grouping by `[size]` alone merges frames. Say whether that is intended, or require frame wherever size appears.

## Fixed rules: physical fact, stated clause, or preference

- **Outcome order.** Not a physical fact and not a clause. Reached first follows from what a fit is. The order of the three failures is a judgment about how costly the remedy is. It is stated, so it is not hidden, but the design does not give the reason (finding 8).
- **Slot order and per-slot order in the tie-break.** An arbitrary convention that acts as a hidden preference. It is harmless between rows the query has truly ordered, and it decides the shown setup whenever the keys tie, which is by construction for most keys (finding 2). Its per-slot orders also carry meaning the user never chose: frame-listed forks before other compatible forks (`internal/catalog/frame.go:174-231`), fewer spacers first, and stem IDs as strings.
- **Height-out-of-range short-circuit.** A stated rule that rests on a physical fact (the rear is fitted before the cockpit, so no cockpit changes the miss) plus an unstated judgment (the same fact holds for a rear-limit miss, which is not collapsed). Its effects on filters, grouping, and counts are undefined (finding 1).
- **Fitting insertion and rail offset.**
  - Reached: a physical fact. Exactly one insertion and rail offset place BRP on the target (`internal/assembly/dof.go:81-87`), and a saddle pitch that would leave none or many is rejected (`internal/assembly/bike.go:57-60`).
  - Rear limit: a stated convention settled in phase 5, not a clause. The saddle keeps the target BRP height and goes to the nearer end of the reachable angles, the front end if both are equally near (`bike.go:154-162` and `225-231`). It decides where the coupled hand target lands on those rows, and so their `grip_r`.
  - Height out of range: the reachable point nearest the target height (`internal/assembly/brp_circle.go:157-185`). Under the short-circuit only its height miss is reported.
  - No BRP target on `/bike`: neither fitted nor enumerated. The entered values are used (finding 7).
- **Rounding to 1e-6.** A fixed tolerance in the analysis layer: stated, not a clause, and contrary to AGENTS.md as written (finding 5).

## Outside my groups

- **No grouping and no limit returns the whole table.** Under the design's own row definition that is 1,353,830 rows on the starting seatpost and 9,654,070 with all five seatposts, each needing a full placement in the readout. "The engine never stores all ~3 million setups" is false for that query, and "unset clauses mean no clause" makes it the result of a CLI query that sets no clauses. v2 rejected anything over 1,500,000 setups (`v2/crates/analysis/src/solve.rs:52-55`). The design should say whether the query is allowed.
- **The design's row counts are for today's grain.** 2,991,934 and 14,959,670 match "about 3.0 million" and "about 15 million" only with every cockpit expanded on height-out-of-range framesets. With the short-circuit the counts are 1,353,830 and 9,654,070. Opening every seatpost is then about 7.1 times the starting query's cockpit work (2,910 framesets to expand against 408), not "about 5×", though only about 3.2 times today's work.
- **The default `/compare` page changes.** Row 17 of the 17 default rows, `revel-el-jefe` XL with fork `enve_mountain_boost-492x52`, is height out of range by 13.5 mm. Today it shows stem `generic-70-+6`, 26 mm of spacers, and `grip_r` 0.12. The page reads the stem and spacers of every row and builds its `/bike` link from them (`internal/web/compare_page.go:319` and `364`), and `/bike` requires a stem and a spacer stack. The Goal "render the same pages for the starting queries" is false for that row, and the design does not say what its link carries.
- **No seatpost fails to mate with any frame today.** All five seatposts open on all 902 framesets with no error, so slice 6 does not depend on phase 6b's typed incompatibilities for today's catalog.
- **`evaluated` and `row_count`.** The compare readout's per-row `evaluated` and its `row_count` (`internal/query/compare.go:44-49`, `internal/query/bike_readout.go:357-364`) describe the old "winning build per row" shape. Under the figure rule each would need a key, or they are removed with `CompareBuilds`.
