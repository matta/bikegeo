# Query Clauses Design Review: Synthesis

Pass 7 of the review of [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md). It merges the six reports in this directory. It decides nothing: every recommendation below is for Matt to accept, change, or reject.

## Summary

- **Verdict: ready after named changes. Not ready for slice 1 as written, and not in need of a rethink.**
  - All six reviewers would keep the design's spine: one fixed clause pipeline over a stream of setups. Pass 1 says every fix it found "is a few sentences in the design, not a different architecture". Pass 6 weighed a two-stage alternative and rejected it.
  - No Review Criteria checkbox got an unqualified "yes". Of the 35, 31 are a plain "no" or "unclear", and the other four are mixed or a "yes" with a stated gap.
- **Three findings drive the verdict:**
  - **The table is not one flat table (M1).** A frameset that can't reach the target BRP height becomes a row with no stem, handlebar, or spacer stack. That is 494 of the starting query's 902 frame, size, and fork combinations, and one of the 17 rows on today's starting `/compare` page. The design never says what a part filter, a grouping, the tie-break, or the row's `/bike` link does with such a row, and it gives two contradictory answers for part filters. Five passes raised it.
  - **The tie-break chooses the cockpit the user sees (M2).** Rail room, insertion room, and every handling figure are the same for every cockpit on one frameset. Under the design's own motivating query, "most rail room first, one row per frame, size and fork", the stem shown is the first stem ID in text order. In 59 of the 77 framesets that reach the fit, that is not the cockpit today's rule picks, and it usually sits near the edge of the grip oval. This is a hidden preference, which the phase exists to remove.
  - **Nothing pins today's order (M3).** Pass 4 reversed the grip order, dropped it, and swapped two outcome ranks, and every test in `internal/query` and `cmd/bikegeo` still passed. Slice 2 deletes the only code that defines today's order, so "pins stay the same" proves almost nothing about slices 1 and 2.
- **Two more block slice 1 because slice 1 commits them:** the written shape of the order clause, which the query codec cannot hold today (M4), and what a retained row is, since a query with no grouping and no limit returns the whole table and cannot run with today's row types (M5).
- **What it takes:** 14 additions to the design that the reviewers agree on, and 14 choices only Matt can make. Both lists are under "Ranked actions".

## Inputs and how they were merged

- **All six reports are present and non-empty.** Pass 6 reviewed without the checklist, as planned.
- **Finding IDs.** Merged findings are numbered M1 to M29 (high and medium) and L1 to L18 (low or Plausible). Each names the passes that raised it and carries the highest severity and confidence any of them established.
- **Disputes settled by reading.** Three, each noted where it is used:
  - `internal/query/bike.go` rejects a typed-in axle-to-crown or lower cup on the basis fork (the doc comments on `BikeSetup.ForkA2cMm` and `LowerCupMm`, and `resolveForkFit`). Pass 1 is right. The design's `/bike` premise, and pass 4's oracle fixture item that repeats it, are wrong.
  - `docs/compare-fork-options.md` already rules that "a valid combination with zero matches gives an empty result". This supports pass 3 over pass 6's finding 1 on what an emptied option list does.
  - `docs/TAKE_FROM_V2.md`'s phase 5a deferred finding "Unchosen defaults in code" does leave open whether `limit.rows` becomes required, as pass 6 says.
- **Figures left unreconciled, none of which changes a finding:**
  - Reached cockpits per reaching frameset: pass 1 reports a median of 175 and at most 453; pass 6 reports a median of 40 and at most 400. Both agree on 77 reaching framesets and on 59 of them showing a different cockpit under the tie-break. Settling the medians needs a run, not a read.
  - One compare row as indented JSON: 9,874 bytes (pass 5) against about 8.5 KB (pass 6). Pass 5's is the stated measurement over 902 rows and is used below.
  - Absolute times: passes 5 and 6 both ran on a loaded machine and differ. Their ratios agree, and only ratios are relied on below.

## Merged findings

### High

- **M1. Rows without a cockpit are a second row shape, and four clauses have no defined result on them.**
  - **Raised by:** pass 1 (finding 1, high, Confirmed), pass 6 (finding 1, high, Confirmed), pass 4 (finding 2, high, Confirmed), pass 2 (finding 2), pass 3 (finding 11), pass 5 (outside its group).
  - **Strongest evidence:**
    - With the Redshift ShockStop PRO seatpost, 494 of 902 framesets are height out of range. With each generic rigid seatpost it is 211. Fifteen of the 17 frames have both kinds of frameset.
    - Part filters get two answers. The Intent borrows SQL's `NULL` rule, under which "exclude one stem" drops all 494 rows, and no count reports it, because the outcome counts start after the part filters. The streaming paragraph applies part filters before anything is computed, so the same rows survive every stem filter. An engine and an oracle written from the same reading agree with each other either way, so the equivalence test cannot catch it.
    - "Stems up to 100 mm" written as a cutoff drops the 494 rows; written as a stem include filter it keeps them (pass 6).
    - The design's own example "each frame's best 3 handlebars" groups by a slot these rows lack. Neither "no handlebar is one group" nor "such rows join no group" is chosen.
    - The table is three nested levels in the code already: of the 15 placement summary figures, 11 come from the frameset, 2 from the rear, and 2 from the cockpit. v2 modeled the cockpit-less row as its own variant and marked which keys it lacks. The port drops both.
    - A row with no cockpit cannot be a `fit.Build`, and its `/bike` link has no stem or spacer stack to carry, though `/bike` requires both.
  - **Fix the reviewers agree on:** add a section that declares the levels (frameset, rear, cockpit), gives each slot and figure one level, and states:
    - a part filter restricts a slot's option list; it is not a test applied to rows, so it never touches a row that lacks the slot. This departs from SQL's `NULL` rule and the design must say so;
    - in grouping and in a per-group partition, a missing slot value is one value of its own;
    - the outcome counts name their unit (see M21);
    - why a height miss is collapsed and a rear-limit miss is not. The stated reason, "no stem or spacer stack can change a height miss", is equally true of a rear-limit angle miss, and those rows stay expanded: 74% of all enumerated setups. `docs/FIT_TARGETS_DESIGN.md` records the real distinction;
    - the brute-force oracle builds its table by the same stated rule.
  - **Still needs Matt:** what the row's `/bike` link carries, whether `/bike`'s own list short-circuits, and what an emptied option list does. See Open Questions 1 and 2.

- **M2. Under grouping, the identity tie-break chooses which setup is shown.**
  - **Raised by:** pass 1 (finding 2, high, Confirmed), pass 6 (finding 2, high, Confirmed), pass 3 (finding 5, medium, Confirmed).
  - **Strongest evidence:**
    - Up to 3,317 cockpits (107 stems by 31 spacer stacks) tie exactly on every frameset-level and rear-level key, because the rear is fitted once and the cockpits attach to it.
    - Stem IDs sort as text, so `generic-100-+0` comes before every 40 mm stem.
    - Surly Krampus XL with the Fox 34 SL 120 fork: today's rule shows the generic 80 mm +6° stem on 15 mm of spacers at `grip_r` 0.008, almost dead center in the grip oval. The tie-break shows the generic 100 mm +17° stem on 0 mm at `grip_r` 0.968, almost on the oval's edge. Across the 77 reaching framesets the tie-break's pick has a median `grip_r` of 0.785.
    - The design's worked example hides this: its rows 1 and 2 share a frameset and seatpost and show different rail room, which cannot happen (pass 3).
    - v2 rejected grouping with no order keys for this reason, and the design drops that guard without a note. The guard would not catch keys that tie, so restoring it is not enough.
  - **Fix:** contested between reporting ties and rejecting the query. See Conflict C3. All three passes agree the worked example must be corrected and the help must say that room and handling keys order framesets, not cockpits.

- **M3. No pin guards setup order on `/compare` or the CLI.**
  - **Raised by:** pass 4 (finding 1, high, Confirmed).
  - **Evidence:** the mutation runs in the Summary above. `frame_decision_test.go` is order-blind by construction, the coverage pins go through a separate path, and the fork-count pins see no setup. Every order assertion on `/compare` compares against `fit.CompareBuilds`, which slice 2 deletes. The one cross-check that caught a wrong winner, "a compare row is the build `/bike` ranks first", stops being independent once both commands run one pipeline.
  - **Fix:** add a slice 0 that records characterization snapshots before the ranking path changes, and name them as the acceptance test for slices 1 and 2:
    - all 902 starting `/compare` rows in order (frame, size, fork, outcome, stem ID, spacer stack), for the starting seatpost and one rigid seatpost, plus the 17-row default and one `limit.rows` cut;
    - the full `/bike` list for a handful of builds: a reached rear, a rear-limit rear, a height-out-of-range rear, a HandGrip-only target, the basis fork, and all fork options on a frame with many forks.

- **M4. The order clause has no shape the query codec can hold, and the design files clause shapes under "spelling".**
  - **Raised by:** pass 2 (finding 1, high, Confirmed), pass 3 (finding 6), pass 4 (rejection tests), pass 6 (finding 12).
  - **Evidence:**
    - "A list of (key, direction) pairs" is a slice of structs. `internal/document` panics on one, and `docs/QUERY_DOCUMENTS_DESIGN.md` made that a contract on purpose, because a slice of structs has no flat dotted form.
    - Filters and cutoffs written as maps decode, but `document.Write` panics on them, and `bikegeo compare --example` calls `Write` on the starting query.
    - `bikegeo compare <file>` already reads a TOML file, so `data/start_compare.toml` is the first saved scenario. The file format is committed in slice 1, not phase 7, and every `/compare` URL carries the order from then on.
  - **Fix:** add a "Clause shapes" subsection giving the Go type, the TOML, and the dotted form of every clause. Which shape the order pair takes is Conflict C6.

- **M5. The query that keeps every row is allowed, unpriced, and cannot run.**
  - **Raised by:** pass 5 (finding 1, high, Confirmed), pass 6 (finding 4), pass 2 (finding 4), pass 1 (outside its groups).
  - **Evidence:**
    - "No limit keeps every row" and "unset means every setup is its own group" make it the result of a CLI query that sets no clauses, which is the query an agent writes first.
    - That is 1,353,830 rows for the starting seatpost and 9,654,070 with all five. Kept as today's `fit.Build` (4,147 bytes each) the larger table is 40 GB, and as JSON (9,874 bytes each) it is 95 GB. Memory runs out near 860,000 rows on a 16 GB machine, below the single-seatpost table.
    - Limits don't have to be absent: "every reached setup, every seatpost" is 78,220 rows and 772 MB of JSON.
    - The cost is in the output, not the engine: about 0.6 µs to enumerate a row against about 54 µs to place and write it.
    - "The engine never stores all ~3 million setups" is false for this query.
  - **Fix the reviewers agree on:** state that a retained row is its slot choices, spacer stack, and figure values (48 bytes held 9.65 million rows in 463 MB), placed only when written, and state how many rows each clause combination retains. What bounds the output is Conflict C1.

- **M6. `/bike`'s `vary` key has a role the rules don't allow, and it makes part filters silently do nothing.**
  - **Raised by:** pass 3 (findings 1 and 2, high and medium, Confirmed), pass 6 (finding 9), pass 2 (finding 10).
  - **Evidence:**
    - AGENTS.md says of rows that "no key selects them". The design quotes that line to justify `/compare`'s unset seatpost filter, then adds a key whose whole job is to select `/bike`'s rows. `vary` fits none of the six roles, and it gives every `build.*` part key a second role.
    - Counterexample: `build.stem = "generic-60--6"`, `vary = ["fork"]`, and a stem exclude filter naming that stem. The design calls the filter "unused, not an error", so every returned row uses the excluded stem. The AGENTS.md rule the design cites covers a setting that a filter made inapplicable, not a filter.
    - Four cases are undefined: `vary` unset, `vary` empty, `vary` naming frame or size, and `vary` with no HandGrip target.
  - **Fix (passes 3 and 6 agree):** define `/bike`'s rows as the submitted build with each varied slot replaced by every compatible catalog option. Treat each slot the list does not vary as a one-option list holding the build's part, and apply part filters to every slot alike, so a filter that excludes the build's part returns no rows and the counts show why. State the closed list of slots `vary` accepts, and call out the change to AGENTS.md's Rows bullet as a rule change. See Open Question 7.

### Medium

- **M7. `/bike`'s fitted list is not covered by the row definition.** Pass 1 (finding 7, Confirmed), pass 3 (finding 8), passes 2 and 4 (outside their groups).
  - The design's premise is wrong: the basis fork takes the chart's values and rejects typed-in ones (settled by reading; see above). The real non-catalog cases are the basis fork itself and a catalog fork with a typed-in axle-to-crown or cup.
  - With fork varied, today's list holds the frame's catalog forks only, each at its catalog axle-to-crown and cup on the installed frame; the typed-in values are dropped and the basis fork is not in the list. "Every other slot keeps the build's part" does not describe the lower cup or the frame.
  - If the list also held the build's own fork, a typed-in fork would sit beside the same fork at its catalog length, sharing a fork ID, and two distinct rows would compare equal.
  - With a HandGrip target and no BRP target the rear is not fitted at all, but a row is defined as having "the rear fitted to the target". See M11.
  - `cmd/bikegeo/main_test.go` pins that every build in a height-out-of-range `/bike` list carries a stem and `grip_r`. Under the short-circuit that list is one row with no cockpit, and slice 2 says "Pins stay the same".
  - **Fix:** state each of these in the `/bike` section, and add the `/bike` pin to slice 2's recorded changes or exempt `/bike` from the short-circuit (Open Question 1).

- **M8. The pruning rule is asserted, not stated, and three natural versions of it lose rows.** Pass 1 (finding 3, Confirmed, each counterexample run against a literal sort); pass 3 asks why pruning for every combination is worth its complexity.
  - A per-group limit pruning under a grouping it does not contain, best-rows-per-partition before grouping, and the overall limit ahead of the per-group limit each return fewer rows than brute force.
  - **Fix:** state the rule pass 1 gives. Grouping, the per-group limit, and the overall limit are one operation, "keep the first so many rows of each partition", applied three times. Only the first of the three that the query sets may discard rows during enumeration; every later stage runs literally on what it kept. This is exact because a row's partition never changes and a row is displaced only by better rows of its own partition. It is also as simple as v2's two-mode collector, which answers pass 3. The brute-force test must include the three shapes and a partition that neither contains nor is contained by the grouping.

- **M9. A limit of 0, and a per-group limit given in halves, have no stated meaning.** Pass 1 (finding 4, Confirmed), pass 2 (finding 12), pass 3 (finding 12), pass 4 (finding 9), pass 6 (finding 3).
  - Today 0 keeps every row, SQL returns none, and v2 rejected it. `limit.rows` keeps its name, so a saved query with 0 would change meaning without failing.
  - Also unstated: a per-group count with no slot list, a slot list with no count, an empty slot list, and a slot named twice.
  - **Fix:** state it. Which meaning is Conflict C2.

- **M10. Rounding sort keys to 1e-6 does not do what the design says, and the measurement shows no need for it.** Pass 1 (finding 5, Confirmed), pass 4 and pass 6 (in passing).
  - Rounding moves the weak spot from pairs of close values to single values near a bucket edge. Five starting rows have a `grip_r` within 1e-12 of an edge.
  - Between arm64 and amd64, 2,331,474 of the 2,991,934 `grip_r` values differ in their last bits, by at most 1.07e-13. Exact comparison still gives the identical order of all 3,317 cockpits in all 902 framesets on both.
  - Rounding does change something: 702 neighbouring pairs share a bucket and would be ordered by later keys. That is a tolerance fixed in code.
  - The design does not say whether cutoffs compare rounded values or whether the readout reports them.
  - **Fix:** contested. See Conflict C7.

- **M11. Missing order values rest on a property nothing enforces, and figures with no target are undefined.** Pass 1 (finding 6), pass 3 (finding 8), passes 2 and 4 (outside their groups).
  - The starting order's first key, the BRP angle miss size, is "truly undefined" on every height-out-of-range row, so those rows compare missing against missing on every starting query. The design never says they tie.
  - "An order key never compares a value with a missing one" holds for today's figure list only. Linkage-only seatpost sag, rigid forks with no sag, and ranges unbounded on one side are all close at hand.
  - `/bike` allows a HandGrip target with no BRP target. The design does not say what a BRP miss or "saddle room at the target BRP height" is then. Today's code treats the miss as 0.
  - A reached row's readout carries no BRP angle miss while its key is 0, so an agent reading the readout would expect a cutoff on it to drop the row.
  - **Fix:** adopt v2's rule (a missing value sorts after every value in either direction, and two missing values tie), add a fail-closed test that every figure's presence depends only on the outcome and the query, and state the no-target case. How to state it is Conflict C9.

- **M12. Slice 1 is five changes, three of which can move pins.** Pass 2 (finding 3, Confirmed).
  - It bundles the core enumeration, the pipeline, the tie-break, quantization, the short-circuit, the outcome counts, and the first new query keys, across eight packages. If a pin moves, the cause could be any of four.
  - **Fix:** pass 2's split: 1a the restructure only, with today's rule as a comparator in the analysis layer and a differential test against the old `Rank` while it still exists; 1b the tie-break, then quantization if kept; 1c the short-circuit alone; 1d the outcome counts; 1e the order keys exposed, or moved into slice 3. See Conflict C10 for how this meets M3 and M22.

- **M13. "Same pages" and "pins stay the same" are false in places the design doesn't list.** Pass 2 (finding 2), pass 3 (finding 11), pass 4 (finding 2), pass 6 (finding 3), passes 1 and 5 (outside their groups). All Confirmed.
  - Row 17 of the starting `/compare` page, the Revel El Jefe XL with the ENVE Mountain Boost 492×52 fork, is height out of range by 13.5 mm. Today it shows a stem, 26 mm of spacers, `grip_r` 0.12, and an Inspect link. Under the design those cells go blank and the link has nothing to carry.
  - The page's "builds evaluated" figure falls from 2,991,934 to about 1,353,830, and it is asserted in a test. The "of 902" figure is a count of groups, which the design's result does not report.
  - Pinned readout keys change: compare's top-level `post_id`, `evaluated`, and `row_count`, and `/bike`'s `all_fork_options`.
  - The rows-per-frame box has placeholder "1" and blank means 1 today, from the code default the design retires.
  - The `/bike` height-out-of-range list (M7).
  - **Fix:** list each change in the design with the slice it lands in, as intended changes. Otherwise the design's own stop rule fires as a surprise in slice 1.

- **M14. The page-rejection plan needs the hidden inputs the design rejected, and relies on memory.** Pass 4 (finding 7, Confirmed), pass 6 (finding 5), pass 3 (finding 11), pass 2 (phase 8 fit).
  - Because unset means no clause, a form submit must itself send back the seven order keys, the grouping, the partition, and `/bike`'s limit of 5, or the page rejects its own form. The design's "Unavoidable plumbing" lists only `vary`, saddle, and handlebar. The seatpost select and the rows-per-frame box must also write new keys.
  - The design rejected hidden inputs for a multi-seatpost URL because "they show the user something the form can't edit". The same objection applies to these.
  - "Each slice that adds a key adds its page rejection" depends on someone remembering. A miss produces the silent acceptance the Intent forbids.
  - Two rejections have no recorded phase 8 to-do: a `/bike` `limit.rows` other than 5, and a per-group partition other than `[frame]`.
  - **Fix:** contested between a generic rejection rule and accepting more. See Conflict C5.

- **M15. The design does not say what the oracle may share with the engine, or what its catalog holds.** Pass 4 (finding 3, Confirmed for the precedent).
  - All three brute-force tests that exist today sort their reference with the engine's own comparator. An oracle that shares the comparator checks pruning only, and would pass every mutation in M3.
  - **Fix:** state the rule. The oracle may use the slow-path constructors and nothing else from the engine; it has its own loops, comparator, missing-value handling, group keys, and counts, and it reads every figure from a full `Build.Place`. Turn the design's worked example into a test with its expected rows written out. List what the small catalog must contain: every outcome, a twin in every slot, declared order that disagrees with ID order, shuffled input, limits that cut between twins, and missing figures in every position. Add randomized queries with fixed seeds, failing closed when a clause never removes or never keeps a row.
  - **Correction to pass 4's fixture list:** "a basis fork with a typed-in axle-to-crown" cannot exist (see M7). Use a catalog fork with a typed-in axle-to-crown.

- **M16. "Outside `corePackages`" is the wrong layering test, and several pieces have no stated home.** Pass 4 (finding 4, Confirmed).
  - `corePackages` is an import-purity list and already contains `internal/compare`, which is analysis. Coverage keeps its own order and limits there by the design's Non-Goal, so the phase-end check "no clause logic in `corePackages`" cannot pass as written.
  - `compare` is layer 5 and `query` layer 6, so a clause package between them has no layer to take.
  - No home is stated for the figure list, the outcome order (today `fit.Status.Rank`), the identity positions, the part filters, or the product-or-generic field, which is provenance and must stay off the core's slot types.
  - The tie-break as written ("frame ID, declared size order, declared fork order, stem ID, catalog ID otherwise") is a per-slot special-case list, which the phase-end review forbids.
  - **Fix:** replace the Layering bullet with a list of homes. State the boundary as "no clause logic in `pose`, `bounds`, `parts`, `assembly`, or `fit`, and none added to `compare`". Put the clause package under the pure-import check. Give every option a position in its slot, assigned by whoever builds the option lists, so the identity key compares positions with no slot knowledge. Narrow option lists before the enumerator is called, so the core never sees a filter.

- **M17. Slots are not ten independent catalog lists, and "a second handlebar needs only catalog data" cannot be kept or tested as written.** Pass 4 (finding 5), pass 3 (finding 9), pass 6 (finding 6), pass 2 (one-way doors). Confirmed for the code facts.
  - A size belongs to its frame. Forks are offered per frame by code. The lower cup is computed from the frame and fork and is never a choice.
  - The handlebar's geometry is not in the catalog: `data/components.toml` holds its ID, name, and source, and its clamp-to-grip offset comes from the Fenrir workshop survey. A second handlebar needs a schema and a decision about bar roll. Slice 5 calls this "data and plumbing only".
  - Wheel and upper headset become lists but get no key on `bike` or `coverage`. Add a second wheel as data only, and `compare` doubles its rows while `bike`, `coverage`, and the Fenrir survey take "the first entry", a hidden default.
  - The catalog is a process-wide singleton over embedded data and the phase adds no parts, so no test above the engine can run with two entries in a slot.
  - **Fix the reviewers agree on:** the engine takes its slot lists as an argument, and a fixture with two physically different entries in every slot drives one table-driven test over the slot list. Which slots are live row dimensions is Conflict C4.

- **M18. "Every single-number figure a row reports is a key" is undefined between about 40 keys and 128.** Pass 3 (finding 10), pass 4 (finding 6), pass 2 (finding 8), pass 6 (finding 12). All Confirmed.
  - A compare row reports 128 numbers, most of them landmark coordinates. The design's list names about 40.
  - The planned test "fails if a reported scalar has no key", so it forces all 128 or needs an exemption list, which is the parallel list the design set out to avoid. Row JSON comes from hand-written marshalers whose fields depend on the outcome, so the test cannot read "reported scalars" from types.
  - Read literally, the rule makes signed misses keys before phase 6b fixes their sign, and 6b's sign change would then silently flip saved cutoffs.
  - **Fix:** define a figure as an entry in one list (key, unit, value, and whether a row has it), and have the readout emit its figure values from that list so the two cannot drift. The test marshals one row of each outcome, fails if an outcome is missing, and requires every numeric leaf to be a figure or a member of a short named exemption set. Exclude signed misses and landmark coordinates, and say that 6b's readout renames follow the 6a key names. Open Question 11 covers the figures in between.

- **M19. The room figures need two caveats before they are order keys.** Pass 3 (findings 7 and 12), pass 6 (finding 7). Confirmed.
  - **Hands may not follow.** `docs/DESIGN.md` says "spare rail travel is useless if no stem follows", and that coverage tests whole fits. The design motivates the phase with "most rail room first" and never relates the figure to coverage. Fix: one paragraph saying a room figure is how far the joint can still move with this cockpit held fixed, and that whether a cockpit still fits after the move is a coverage question.
  - **Two figures rest on code defaults.** 83 of the 112 frame sizes publish no maximum seatpost insertion, so the limit is the seat tube length minus a 20 mm cushion, and a row's `assumed_inputs` does not list that. "Spacers that could be added" is 30 mm minus the stack on every frame, and v2 held that maximum as a scenario setting. Fix: report the estimated insertion cap as an assumed input in the slice that adds the insertion keys. The spacer maximum is Open Question 12.
  - **Two list gaps.** "Spacers that could be removed" equals the spacer stack on all 902 framesets. Saddle room about BB has no "smaller of the two directions" key, although rail and insertion do, and it is the figure the frame decision reports.

- **M20. The fork filter loses rigid, suspension, and travel, and `filter.fork` gets a second vocabulary.** Pass 3 (finding 4), pass 6 (finding 8), passes 2 and 4 (outside their groups). Confirmed.
  - v2 had `fork_kind`. The design's list of v2 clauses omits it, and it is neither ported nor recorded as deferred, against the Intent.
  - `bikegeo coverage` already takes `filter.fork` values of `rigid`, `suspension`, a travel, a model ID, or a variant ID. Compare and bike would get a key of the same name that takes IDs only.
  - `docs/FRAME_DECISION.md` gates on "any SID D1" and "both rigid and SID D1". Fork travel as a cutoff cannot stand in, because a rigid fork has no travel and a cutoff drops a row that lacks the figure.
  - **Fix:** Open Question 10. Simplicity and expressiveness agree here.

- **M21. The result's counts mix units and drop two counts v2 and today's page have.** Pass 1 (finding 1), pass 6 (finding 10), pass 3 (finding 3), pass 4 (outside its groups). Confirmed.
  - The starting query's counts would read reached 8,129, hands out of range 343,473, rear limit 1,001,734, and height out of range 494. The first three count setups and the last counts framesets. By frameset they are 77, 29, 302, and 494.
  - v2 reported on every grouped row how many setups in its group shared its outcome. The frame decision's "360 stacks pass" needs that figure.
  - Today's page prints "of 902 configurations", a count of groups before the per-group limit.
  - **Fix:** name the unit of every count. Whether to add counts by frameset, the per-group count, and the group count is weighed in Conflict C11.

- **M22. The 1.2 s baseline is an eight-thread wall time, and the design doesn't say whether the worker pool survives.** Pass 5 (finding 2, Confirmed), pass 4 (finding 10), pass 6 (finding 11), passes 2 and 3 (outside their groups).
  - `compare.Rank` fits rows on one goroutine per core. The same work takes about 3.2 times as long on one thread.
  - "Enumerates setups to a caller-supplied function" reads as sequential. Sequential with the short-circuit, the starting query takes about 1.5 times today's idle wall time. Without the short-circuit it is about 3.2 times.
  - So "today's runtime holds" is true only because the short-circuit removes 55% of the starting query's setups, and not quite even then.
  - **Fix:** one sentence choosing. Open Question 8.

- **M23. "Cutoffs before a full placement" depends on a core function that doesn't exist and isn't planned.** Pass 5 (finding 3, Confirmed).
  - Figures come only from `Build.Place` today, which also builds the sketch nodes: about 1.08 µs and 1,616 bytes per row, 2.7 times the cost of the row without it. Recomputing frameset figures per row costs 35%. Computing each figure once at the level where it varies costs nothing measurable.
  - Pass 5 also notes that a cutoff never saves enumeration, because the "before the cutoffs" counts need each row's outcome.
  - **Fix:** say the core yields a setup's figures without sketch nodes, computed once per frameset, once per rear, and once per cockpit, and name the slice that adds it. Slice 1 needs the order keys and slice 3 the rest.

- **M24. No budgets, and the design's cost figures contradict its own row definition.** Pass 5 (findings 4 and 5, Confirmed), passes 1, 2, 3, and 4 (outside their groups).
  - "About 3.0 million" and "about 15 million" count setups without the short-circuit. As the design defines rows, the table is 1,353,830 rows for the starting seatpost and 9,654,070 with all five.
  - Opening every seatpost costs about 7.2 times the short-circuited starting query, not "about 5×", because the starting seatpost has the most framesets that can't reach the target BRP height.
  - Each second entry in a one-entry slot doubles the table. A second saddle, handlebar, and wheel together make 77.2 million rows and about 49 s on one thread.
  - **Fix:** replace the figures with the measured ones, and add the budgets Matt accepts (Open Question 9), stated as rows per second as well as seconds.

- **M25. Retired keys fail without naming their replacement, and one names only its section.** Pass 2 (finding 5, Confirmed).
  - Earlier phases produce only `<key>: unknown key`. Once compare's `build` section is gone, the error for `build.seatpost` names `build`, not the key. Two of the three keys stay valid on other commands, so any message must be per command.
  - **Fix:** Open Question 13.

- **M26. Coverage's starting query is derived from compare's, which loses the fields coverage keeps.** Pass 2 (finding 7, Confirmed).
  - `StartCoverage()` copies `Build`, `Settings`, and `Limit` from `StartCompare()`. Slice 6 removes compare's `build` section and slice 4 its `rows_per_frame`, while coverage keeps both.
  - Coverage's readout changes too: each build's `bike_query` gains the saddle and handlebar in slice 5 and swaps `settings.fork_options` in slice 7. Slice 5 says "pins stay the same".
  - **Fix:** give coverage its own starting file in the slice that splits the sections, and list these readout changes beside slice 1's.

- **M27. The deletion list stops at the named functions.** Pass 4 (finding 8, Confirmed).
  - Survivors that only the old rule needed include `fit.Status.Rank`, the fork tag on `fit.Build`, `fit.Ranking`, `fitAcrossForks`, all of `compare.Rank` with its request and row fields, four prose statements of the old order in the pages and README, and coverage's parity tests, whose reference is `FitFrontBuilds(..., 1)`.
  - `FitFrontBuilds` cannot survive with only its limit removed: it would return every build fully placed.
  - **Fix:** extend the Goals bullet and slices 1, 2, and 6 with these names, and say for each readout field whether it goes, stays, or changes meaning.

- **M28. The design changes project rules without listing them, and its Docs plan is short.** Pass 2 (finding 10, Confirmed).
  - The design's own review rule requires each rule change to be called out and planned. It has no such list. The "Rule changes" section below is the list the reviewers assembled.
  - The Docs bullets omit the README's `build.seatpost` citation, `docs/DESIGN.md`'s coverage description, the `ingest-frame` and `ingest-fork` skills (which must teach the new product-or-generic field), and where this design's lasting contracts go at phase end.
  - **Fix:** add a "Rule changes" list to the design and extend the Docs bullets.

- **M29. During the phase, an existing query changes meaning without failing.** Pass 2 (finding 4, Confirmed for the mechanics).
  - Today's starting compare query has no `[limit]` and relies on the code default. From slice 1 the same query string ranks by frame ID. From slice 4 it returns every setup. It fails loudly only at slice 6.
  - **Fix:** add the mid-phase window to Migration. The answer to Conflict C1 closes the slice 4 case.

### Low, and Plausible at any severity

- **L1. A part that fails to mate aborts the whole query until phase 6b.** Pass 2 (finding 6, medium, Plausible), pass 6 (finding 12). All five seatposts mate with all 902 framesets today, so nothing forces the decision yet. Suggested: state the interim rule (abort with an error naming the pair, never a skip) and give slice 1's enumeration a per-combination error path.
- **L2. The order among the three failing outcomes has no stated reason.** Pass 1 (finding 8, Confirmed). `docs/FIT_TARGETS_DESIGN.md` has one: the remedy grows from a stem, to rail or insertion, to a different post or frame. One sentence, plus a statement that this is a fixed convention and not a clause.
- **L3. Grouping is not PostgreSQL's `DISTINCT ON`.** Pass 1 (finding 9, Confirmed), pass 3 (concept merges). It is `ROW_NUMBER() OVER (PARTITION BY …) = 1`, the same construct as the per-group limit. Both passes say to keep the three keys and describe them as one idea applied three times.
- **L4. No single slot order reproduces both of today's tie-breaks.** Pass 1 (finding 10), pass 4, pass 6, pass 3. Confirmed. `/compare` breaks ties by stem ID before frame, and `/bike` by fork before stem ID. No pin or catalog data reaches such a tie today. Say the slot order is new and list it.
- **L5. One figure may be computed two ways.** Pass 1 (finding 11, Plausible). A fast path for ordering and `Build.Place` for the readout can differ in the last bits. One sentence: the readout reports exactly the values the row was ordered and cut on.
- **L6. Filter wording gaps.** Pass 1 (finding 12), pass 3, pass 6. A repeated exclude removes a row matching any of its values. A size filter matches labels across frames, so "Krampus XL and ECR L" also returns the Krampus L, and grouping by `[size]` alone merges frames. An unknown part ID should be rejected with the valid ones listed, as v2 did.
- **L7. A file can say "empty list" and a URL can't.** Pass 2 (finding 9, Confirmed). State that an empty list equals unset, and that for grouping this departs from SQL.
- **L8. Phase 8's margin warnings need a threshold that flags without filtering.** Pass 2 (finding 11, Plausible). No clause flags a row and keeps it. An Open Question for phase 8, not for this design.
- **L9. Coverage and compare give the seatpost two roles, with no recorded place to reconcile them.** Pass 3 (finding 13, Confirmed). Record it in TAKE_FROM_V2's phase 7 notes or Deferred Follow-Ups.
- **L10. "Maker" names a filter that isn't about the maker.** Pass 3 (finding 14, Plausible). Its values are product and generic. For the naming conversation.
- **L11. v2 differences dropped without a note.** Pass 3 (finding 12), pass 2. v2's rejection of a slot named in both include and exclude, its separate front and rear wheel slots, `limit >= 1`, the fixed miss-first order inside failed outcomes, `settings.spacer_step_mm`, the scenario's `id`, `name`, and `notes`, a target given as a survey trial, and the candidate and compatible frameset counts. One line each, or a home where each is deferred.
- **L12. The rejection-test plan covers keys but not combinations.** Pass 4 (finding 9, Plausible). An inverted cutoff range, a duplicate order key or slot, and the order-string parser each need a test where the rule is enforced.
- **L13. Nearly all the time is one allocation per setup.** Pass 5 (finding 6, Confirmed). Taking each stem's HandGrip line from two `AttachFront` calls matched every one of the 2,991,934 setups to 2.3e-13 mm and ran 8.5 to 14 times faster. Not required by the design. It bears on Open Question 8.
- **L14. A missing row cannot always be explained.** Pass 3 (answer "unclear"). Counts cover the whole query, not one frame. A second query with the filter narrowed to the missing frame answers it. Pass 3 recommends against reporting what every clause removed.
- **L15. Grip oval classification is a tolerance fixed as the first sort key.** Pass 6 (finding 12, Plausible). `grip_r` 0.999 always outranks 1.001. The design settled outcome-first on purpose; it should also say classification stays in `internal/fit`.
- **L16. Phase 6b hand-offs.** Pass 2. New 6a readout fields should be born unit-suffixed so 6b renames only old ones, and 6b must keep `ForkOptions()`' output order or pinned ties move.
- **L17. Slot vocabulary is a one-way door nobody discussed.** Pass 2 (ranked doors). One `wheels` slot where v2 had two, and the lower cup listed as a slot though it follows from frame and fork.
- **L18. Where the lasting contracts go.** Pass 2 (answer "unclear"). The design doesn't say which doc comments receive the clause order, outcome-first, and the missing-value rule at phase end.

## Conflicts

Each gives both sides, their evidence, and one recommendation.

- **C1. What bounds the output (M5).**
  - **Pass 5:** the CLI boundary rejects a result over a stated number of rows (proposed 10,000, which is 99 MB of JSON and about 0.5 s to write) with a typed error giving the count, the cap, and the clauses that reduce it. It is an error and never a truncation, one named number, and outside the engine. `maxFitSpacerStacks` already has this shape.
  - **Pass 6:** make `limit.rows` a required key on `bike` and `compare`, carried by the starting queries. A required key is not a hidden default.
  - **Pass 2:** adopt v2's guard and decide whether the query is allowed. Passes 1 and 3 note that v2 also capped a query at 1,500,000 setups.
  - **Against each:** pass 5 notes a required key contradicts "unset clauses mean no clause, as in SQL". A required key also bounds nothing by itself: `limit.rows = 10000000` is still 95 GB. Pass 5's cap narrows "No limit keeps every row" and is a new fixed number in code.
  - **Recommendation: pass 5's cap as an error**, together with the lean retained row. It is the only option that actually bounds memory, and it fails loudly on the query an agent writes first. Whether `limit.rows` is also required is the separate decision TAKE_FROM_V2's phase 5a finding already leaves open.

- **C2. What a limit of 0 means (M9).**
  - **Pass 1:** reject 0; a count is a positive integer and unset means no limit. v2 rejected it, `/bike`'s fitting rejects a limit below 1 today, and an error is loud where SQL's meaning would be silent.
  - **Pass 3:** 0 must keep meaning "no limit", because the `/compare` form's rows-per-frame box can produce 0 today and the pages are meant not to change.
  - **Pass 2:** names both and picks neither.
  - **Recommendation: pass 1's rejection**, accepting its costs openly: one visible page change (a typed 0 becomes an error, and a blank box, which means 1 today, must either mean "no limit" or be rejected as half a clause), and `limit.rows = 0` working on coverage while failing on compare until the two limit sections are split. Keeping 0 as a second spelling of "unset" keeps the page but leaves a magic value that contradicts both SQL and v2. Add the change to M13's list either way.

- **C3. What to do about tied picks (M2).**
  - **Pass 6 and pass 2:** reject the query. Pass 6 would reject, at parse time, a grouping coarser than the cockpit with no cockpit-level order key. Pass 2 would restore v2's rule that grouping or a limit needs an order key.
  - **Pass 1 and pass 3:** report on each output row how many rows of its group tie with it on the outcome and every order key, and say in the help that a count above 1 means the query did not distinguish the shown setup. The streaming engine holds one integer per group.
  - **Evidence against rejection alone:** pass 1 shows v2's guard misses keys that tie. Pass 6's level test misses them too: "shortest stem first" is a cockpit-level key and still ties across the spacer stacks and the three 40 mm stems. Rejection also forbids a legitimate question, "which frames have the most rail room", from someone who doesn't care which cockpit is shown.
  - **Recommendation: the tie count**, which is complete where both rejection rules are partial. Whether to reject as well is Open Question 4.

- **C4. Which slots are row dimensions (M17). This is the simplicity against expressiveness conflict.**
  - **The design and its Intent:** all ten slots, so a second handlebar needs only data. Matt set this, and the Alternatives section records rejecting a draft limited to the slots the catalog varies.
  - **Pass 4:** make it even by going further: add wheel and upper headset to the explicit choices on `bike`, `coverage`, and the Fenrir survey, and treat the handlebar geometry schema as real slice 5 work.
  - **Pass 3:** keep saddle and handlebar as slots, and leave wheel and upper headset as they are until a second one is ingested, recorded in Deferred Follow-Ups. Otherwise every `bike` and `coverage` query gains two required keys with one legal value.
  - **Pass 6:** narrower still: frame, size, fork, seatpost, and stem now; saddle and handlebar when a second one lands with its schema; wheel, upper headset, and lower cup as named parts with no filter or grouping role.
  - **Evidence:** the Goal says "favoring simplicity over generality or extra features". No question in any source compares two wheels or two upper headsets (pass 3's twelve questions). The Intent itself names only "a second handlebar or trying different saddles". The lower cup cannot be a row dimension on any reading.
  - **Recommendation: pass 3's split, with pass 4's test.** Make the clause types and the engine slot-generic and prove it with the two-of-everything fixture, which is cheap now and hard to retrofit. Keep saddle and handlebar live, since the Intent names them, and plan the handlebar schema as real work. Defer wheel and upper headset in writing. Drop the lower cup from the slot list. This relaxes the Intent bullet "Build for the general catalog", so it is Matt's call and a rule change (Open Question 6).

- **C5. What a page accepts (M14).**
  - **The design and the Intent:** a page rejects any query its form can't produce. Matt prefers rejection because it prompts the page work.
  - **Pass 6:** relax it. A page renders any query whose rows its table can show, carries the keys it has no control for as hidden inputs written by one loop, and prints one line naming them. A different order or a cutoff changes which rows appear, and the table shows them fine. Until phase 8, an agent otherwise cannot hand Matt a `/compare` link for anything it found with the new clauses. Pass 6 marks this recommendation Plausible.
  - **Pass 4:** keep rejection, as one generic rule: a field with no visible control must equal the starting query's value, or the page rejects it by path. Implement it once over `document.Fields`, and change the two "form has every query field" tests to "every field has a control or is rejected by name", failing closed.
  - **Recommendation: pass 4's rule.** It keeps Matt's recorded preference, replaces per-slice memory with one check, and compares against the starting query, which answers pass 6's point that the page would otherwise hold a constant that drifts from `data/start_compare.toml`. Pass 6's cost is real and was accepted in the Intent. Both passes agree on one thing the design must change regardless: the forms will carry hidden inputs, so the Alternatives entry that rejects hidden inputs needs rewording.

- **C6. The shape of the order clause (M4).**
  - **Pass 2:** every option breaks something. A string such as `"stem_angle_deg desc"` is "a small query language inside a scalar", against the Intent. Two parallel lists are inputs that must secretly agree. A map loses the order. A slice of structs changes QUERY_DOCUMENTS_DESIGN's codec contract.
  - **Passes 3, 4, and 6:** a list of strings parsed at the boundary into a typed key and direction, such as `grip_r` and `-rail_room_back_mm`.
  - **Evidence:** pass 2's own phase 8 analysis shows one scalar per pair is the only form a no-JavaScript page can submit, as one select per position. Parallel lists fail there because `Unflatten` drops blank values and shifts the pairing.
  - **Recommendation: the list of strings**, each a value from a closed list of key and direction, checked at parse time. Three passes converge on it, it needs no codec change, and it works in a URL, a TOML file, and a form. Pass 2's objection is fair and should be answered in the design in one sentence: a closed list of values is not a language.

- **C7. Quantization (M10).**
  - **Pass 1:** drop it. The order becomes exact comparison, then identity. The claim is false as stated, the cross-architecture measurement shows no need, and v2's reason is gone because this identity key holds no continuous value.
  - **Passes 4 and 6:** keep it and fix it: state the rounding rule, apply the same rounded value to cutoffs, and either make it a setting or record the AGENTS.md exception.
  - **Evidence:** round-off has bitten once, in a unit test that built exact ties by hand, fixed by changing the fixture (commit `4322d598`). AGENTS.md's floating-point threat model lists drift below 1e-6 mm among the hazards never to guard against.
  - **Recommendation: drop it**, on pass 1's measurement. Dropping changes the phase 6a line in TAKE_FROM_V2 ("quantize sort keys to `1e-6`"), so it is a plan change to record. The margin is not wide: one pair of setups is closer than 1e-9 against round-off of about 1e-13. If Matt keeps the rounding, pass 4's and pass 6's fixes all apply.

- **C8. What an emptied option list does (M1, M6).**
  - **Pass 6, finding 1:** a filter that empties a slot's list is a typed error. Otherwise a stem filter that leaves no stems removes every frameset that reaches the target height and keeps the height-out-of-range ones: the failing frames stay visible and the workable ones vanish.
  - **Pass 3 (finding 2) and pass 6's own finding 9:** it returns no rows, and the counts show why.
  - **Evidence:** `docs/compare-fork-options.md` already rules "a valid combination with zero matches gives an empty result". A valid query reaches this today: every one of the 107 catalog stems is generic, so a product-only stem filter empties the stem list.
  - **Recommendation: no rows, not an error.** To remove pass 6's oddity without an error, the design can add one rule, which is this synthesis's suggestion and not a reviewer's: a cockpit-less row stands for its frameset under every chosen cockpit, so when a cockpit slot's list is empty the row has nothing to stand for and is not produced.

- **C9. Figures the query's targets cannot produce (M11).**
  - **Pass 3:** reject at parse time an order key or cutoff the query's targets cannot produce, since whether the figure exists is known before any row is computed.
  - **Pass 1:** state the case and adopt v2's rule that missing values tie and sort last.
  - **Evidence:** the starting `/bike` order uses both BRP miss keys, and `/bike` serves a HandGrip-only target today. Pass 3's rejection would make the page reject its own starting order for that query.
  - **Recommendation: pass 1's.** Missing order values tie, a cutoff on a missing figure drops the row under the existing `NULL` rule, and the counts show it.

- **C10. How the slice 1 split meets the snapshots and the runtime (M3, M12, M22).**
  - Pass 4's slice 0 and pass 2's split don't conflict, but two details pull against each other.
  - Pass 2's differential test against the old `Rank` dies with the old code in slice 2. Pass 4's snapshots survive. Both are needed, for different slices.
  - Pass 2 lands the short-circuit third (1c). Pass 5 shows that a sequential pipeline without the short-circuit runs about 3.2 times today's wall time. So the worker-pool decision (Open Question 8) must come before slice 1a, or the page is slow between 1a and 1c.
  - Pass 2's option of moving the exposed order keys to slice 3 leaves today's rule as a Go comparator for two slices. That is a hidden rule kept on purpose and briefly, and the design should say so if Matt takes it.
  - **Recommendation:** slice 0, then pass 2's split, with the pool decided first.

- **C11. How many counts the result reports (M21).**
  - **Expressiveness:** passes 1 and 6 want counts by frameset beside the setup counts. Pass 3 wants v2's per-group count and the page's group count. Passes 1, 3, and 6 want the tie count from C3.
  - **Simplicity:** pass 3 also recommends against reporting what every clause removed, and counts 17 concepts a help reader must already learn.
  - **Recommendation:** the tie count (C3), v2's per-group count (v2 parity, which the Intent requires or a recorded deferral), and the group count the page already prints. Name the unit of the outcome counts. Leave frameset-grain outcome counts as Open Question 5, since they are the largest addition and only matter while cockpit-less rows exist.

- **C12. One role or two kinds of filter (M1 against pass 3's concept merge).**
  - **Pass 3:** part filters and cutoffs are one Filter role; two selections commute, so the help can present them as one.
  - **Passes 1 and 6:** a part filter must be a restriction on option lists, not a row test, and a cutoff is a row test with the `NULL` rule. On a row with no cockpit the two give different results by design.
  - **Recommendation:** both hold at different levels. Keep one Filter role in AGENTS.md's sense, and have the help state the one difference. The design's pipeline formula, which writes part filters as a selection over `Setups`, needs correcting.

- **Not conflicts, though they look like it:**
  - Pass 4 would move the outcome order out of `internal/fit`; pass 6 says classification stays there. Classification is which outcome a setup has; the order is how outcomes rank. Both can hold.
  - Pass 3 asks why pruning for every clause combination is worth its complexity; pass 1's rule (M8) is no more complex than v2's collector.

## Checkbox roll-up

Every checkbox, by group, with the pass that answered it. None is an unqualified "yes".

- **Reversibility and commitment (pass 2):**
  - One-way doors named: **no**. The doors appear only as checklist candidates (M4, L17).
  - Phase 7 fit: **no** for the order clause, **unclear** for filters and cutoffs, yes for the rest (M4).
  - Phase 6b fit: **unclear**. No redo forced; three sentences needed (M18, L1, L16).
  - Phase 8 fit: yes for six clauses, **unclear** for order; two rejections have no recorded to-do (M14).
  - Slice independence: **no** (M12).
- **Semantic soundness (pass 1):**
  - Relational correctness: **no** (M1, M9, M11, L3).
  - Composition: **no** (M1, M8, M9).
  - Total order: **unclear**. Yes for `/compare`, unclear for `/bike` (M7).
  - Quantization: **no** (M10).
  - Missing values everywhere: **no** (M1, M11, M21).
  - No hidden preferences left: **no** (M2, L2).
  - Row grain: **unclear** (M1, M7).
- **Expressiveness and fitness for purpose (pass 3):**
  - Questions it must answer: **no**. Eight of twelve map to a short query; four don't (M20, M21, M11, and ordering by closeness to a reference, which stays with coverage).
  - v2 parity: **no** (M20, M21, L11).
  - Lexicographic order's limits: yes, with two gaps (M2, M19).
  - Explaining a result: **unclear** (L14, M6).
- **Goal fit and simplicity (pass 3):**
  - Simplicity against generality: **no** (M17, M18, M19).
  - Concept count: seventeen, and three merges lose nothing (L3, C12, M20).
  - One role per key: **no** (M6).
- **Implementation complexity and maintenance (pass 1 for the first, pass 4 for the rest):**
  - Where the hard code lives: **no** (M8).
  - Data-only extension: **no** (M17).
  - Figure list upkeep: **no** (M18).
  - What gets deleted: **no** (M27).
  - Layering: **unclear**, leaning no (M16).
- **Performance (pass 5):**
  - Budgets stated: **no** (M24).
  - Space bound: **no** (M5).
  - Work per row: **unclear** (M23, M16).
  - Measured, not estimated: **no** (M24).
- **Testability and verification (pass 4):**
  - Oracle independence: **unclear** (M15).
  - Oracle coverage: **no** (M15).
  - Pins as a safety net: **no** (M3).
  - Boundary tests: **unclear** (M14, L12).
- **Migration and rollout (pass 2):**
  - Retired keys: **no** (M25).
  - Behavior preserved where claimed: **no** (M13, M26).
  - Docs follow the code: **unclear** (M28, L18).

## Rule changes

Each of these relaxes or changes an existing rule. The design's review rule requires each to be called out in the design and planned. The design lists none today (M28). Nothing here changes the Goal in `docs/DESIGN.md`, and no reviewer proposes changing it.

- **Changes the design already makes without saying so:**
  - **AGENTS.md, Queries and Readouts, "Rows: … no key selects them".** `vary` selects `/bike`'s rows (M6). Passes 2, 3, and 6.
  - **AGENTS.md, the role list.** It has no cutoff stage after settings, no per-group limit, and no role for `vary`. Passes 2 and 6.
  - **AGENTS.md, "narrowing a filter makes an inapplicable setting unused".** The design stretches it to make a filter unused. M6's fix removes the stretch. Passes 3 and 6.
  - **AGENTS.md, "keep unreachable fit targets as normal inspectable rows", and TESTING.md's invariant that a `/compare` row opened through its `/bike` link reproduces the row.** A cockpit-less row has no such link (M1). Passes 2 and 4.
  - **AGENTS.md, "Physical core vs. analysis": any tolerance is an explicit user-visible setting.** The fixed 1e-6 rounding is a tolerance that is not a setting (M10). Passes 1 and 4.
  - **`docs/REJECTION_TESTS_PLAN.md`: a page owns echoing each rejected field's raw text in its control, "for every field".** Clause keys have no control (M14). Pass 4.
  - **`docs/QUERY_DOCUMENTS_DESIGN.md`'s list of fields that may be unset.** "Unset clauses mean no clause" adds every clause field to it. This is this synthesis's inference from TAKE_FROM_V2's phase 5a finding, not a reviewer's.
- **Changes a recommended fix would make:**
  - **The design's Intent, "SQL's answers to edge cases".** Part filters as list restrictions (M1), a rejected limit of 0 (C2), grouping that is not `DISTINCT ON` (L3), and an empty list meaning unset (L7) each depart from SQL and must be stated.
  - **The design's "No limit keeps every row" and "Unset clauses mean no clause".** The output cap or a required `limit.rows` narrows them (C1). Passes 5 and 6.
  - **The design's Intent, "Build for the general catalog", and TAKE_FROM_V2's phase 6a line "Every part slot becomes a catalog list and a row dimension".** Narrowing the live slots relaxes both (C4). Passes 3 and 6.
  - **The design's Intent, "A web UI less expressive than the CLI is explicitly approved".** Pass 6's alternative in C5 relaxes it. The recommended side does not.
  - **TAKE_FROM_V2's phase 6a line "quantize sort keys to `1e-6`".** Dropping the rounding changes it (C7). Pass 1.
  - **QUERY_DOCUMENTS_DESIGN's codec contract that a slice of structs is rejected.** Only if the order clause extends the codec (C6). The recommended side does not. Pass 2.
  - **The project's performance practice of no concurrency,** which the Review Criteria cite. Keeping the worker pool keeps an existing exception; a sequential pipeline ends it (M22). Pass 5.
  - **AGENTS.md's Rows bullet and role list** need an edit if Matt accepts `vary` as a row source (M6), following `docs/UPDATING_AGENTS.md`.
- **Edits that follow from the design but change no rule:** the `ingest-frame` and `ingest-fork` skills for the product-or-generic field, `README.md`, and `docs/DESIGN.md`'s coverage description and Deferred Follow-Ups (M28).

## Ranked actions

### A. Design changes to make before slice 1

Confirmed high or medium findings where the reviewers agree on the fix. Items 1 to 7 block slice 1 itself. Items 8 to 14 are text to fix now for later slices.

1. **Declare the table's levels and the cockpit-less row** (M1): levels for every slot and figure, part filters as list restrictions, a missing slot as one group, the reason a height miss is collapsed and a rear-limit miss is not, and the core types of both row shapes. Correct the pipeline formula and the worked example (M2).
2. **Add slice 0: characterization snapshots** of today's `/compare` order and `/bike` lists, named as the acceptance test for slices 1 and 2 (M3).
3. **Add a "Clause shapes" subsection** with the Go type, TOML, and dotted form of every clause (M4).
4. **Define the retained row** as slot choices, spacer stack, and figure values, placed only when written, with the retained-row count per clause combination (M5).
5. **State the pruning rule and its argument** (M8).
6. **Split slice 1** (M12, C10), and list every page, readout, and pin change with its slice (M13, M26).
7. **State the oracle's independence rule, its catalog contents, and its fail-closed conditions**, and replace the Layering bullet with a list of homes (M15, M16).
8. **Rewrite the `/bike` section**: correct the basis fork premise, state the fork-varied rows, define `vary`'s rows and its four undefined cases, and make part filters apply to every slot (M6, M7).
9. **Define "figure"** as an entry in one list that the readout emits from, and redefine the scalar-has-a-key test (M18).
10. **State the missing-value rule for order keys** and the test that enforces figure presence (M11).
11. **Plan the core figure function** that yields figures without a full placement, and name its slices (M23).
12. **Replace the cost figures** with the measured ones (M24), and add the two room-figure caveats and the assumed-input entry for the estimated insertion cap (M19).
13. **Extend the deletion list** and say what each readout field becomes (M27).
14. **Add a "Rule changes" list**, extend the Docs bullets, add the mid-phase window to Migration, and name the unit of every count (M28, M29, M21).

### B. New Open Questions for Matt

Each needs a choice before the design text in section A can be finished. Ordered by how hard the answer is to reverse.

1. **The cockpit-less row.** What does its `/bike` link carry: no link, or a link with a cockpit the query names? Does `/bike`'s own list short-circuit, which changes a pinned test? (M1, M7, M13.)
   - A note from this synthesis, which no pass evaluated: every undefined case in M1 comes from the short-circuit. Leaving these framesets expanded, as today, keeps one row shape, the unchanged page, and the inspectable-row rule. It costs the 55% of the starting query's enumeration the short-circuit saves, and it changes TAKE_FROM_V2's phase 6a line. All six passes assumed the short-circuit stays.
2. **An emptied option list:** no rows, or an error? (C8.)
3. **What bounds the output:** a row cap as an error, a required `limit.rows`, or streamed output with no bound? And the cap's number. (C1.)
4. **Tied picks:** is the tie count enough, or should a grouped query with no order keys, or with none at cockpit level, also be rejected? (C3.)
5. **Counts:** v2's per-group count, the group count, and outcome counts by frameset as well as by row? (C11.)
6. **Which slots are live row dimensions,** given that narrowing relaxes the Intent? (C4.) With it: how are the paths above the engine verified with two entries in a slot: an injectable catalog, a generic stand-in entry in each list, or accepting the gap in writing? (Pass 4.)
7. **`vary`:** accept it as a new row-source role in AGENTS.md? May it name frame or size? What do unset and empty mean? (M6.)
8. **The worker pool:** sequential at about 0.9 s for the starting `/compare`, the pool kept with one accumulator per worker, or sequential plus the HandGrip-line step at about 0.1 s? (M22, L13.)
9. **Budgets.** Pass 5 proposes, for Matt's M3 when idle: 1.0 s for the starting `/compare` on one thread; 25 ms for the starting `/bike` and 100 ms for any `/bike` query the page accepts; 10 s for the CLI worst case with bounded output; a floor of 1.5 million rows enumerated per second per thread; 1 GB peak memory. (M24.)
10. **The fork filter:** adopt coverage's existing vocabulary (`rigid`, `suspension`, a travel, a model ID, a variant ID) as the include form, with `product` and `generic` as class words in place of a separate maker filter? Or record `fork_kind` as deferred, with its home? (M20.)
11. **Which scalars are figures:** are seatpost insertion, rail offset, and exposed seatpost length keys? Does saddle room get a "smaller of the two directions" key? Is "spacers that could be removed" dropped? (M18, M19.)
12. **The spacer maximum:** a setting, as v2 had it, or is the "spacers that could be added" key left out? (M19.)
13. **Retired keys:** accept `unknown key` and reword the design, or add a per-command table of retired paths and replacements? (M25.)
14. **The page rule, the limit of 0, the order clause's shape, the rounding, and no-target figures:** recommendations are in C5, C2, C6, C7, and C9, and each is Matt's to confirm.

### C. Nits and Plausible findings, listed and not acted on

- L1 to L18 above.
- Within medium findings, the parts their own reviewers marked Plausible: how often the whole-table query bites in practice (pass 2, finding 4), the future break of the missing-order-value property (pass 1, finding 6), and whether an oracle would in fact end up sharing the comparator (pass 4, finding 3).
- Pass 6's recommendations to narrow two Intent bullets are Plausible by its own marking. They are carried as C4 and C5, not as actions.
- Pass 3's observation that `distinct = ["frame"]` alone reproduces today's 17 rows, and that most real queries filter to reached rows, which keeps the two miss keys out of the order list.

## Goal drift

The Goal favors "simplicity over generality or extra features". These recommended changes stop serving it. Each displaces query-machinery work in this phase.

- **Wheel and upper headset as required choices on `bike`, `coverage`, and the Fenrir survey (pass 4, finding 5):** four required keys with one legal value each, for parts nobody plans to vary. Offer: Deferred Follow-Ups.
- **Part filters that test any catalog attribute on any slot (pass 6, finding 8, read broadly):** beyond the fork vocabulary coverage already has, this is a new filter language. Offer: keep to the fork vocabulary.
- **An injectable catalog so a two-handlebar file can run end to end (pass 4, finding 5, one option):** test infrastructure for a part that doesn't exist. Offer: accept the gap in writing.
- **A streaming JSON encoder so the whole table can be written (pass 5, an alternative in its finding 1):** serves a 95 GB query no question asks for.
- **A per-command table of retired keys and replacements (pass 2, finding 5, one option):** migration polish for one user's saved URLs in one repository.
- **Hidden-input pass-through with a line naming the carried keys (pass 6, finding 5):** page work in a phase whose Intent excludes it.
- **The HandGrip-line step folded into slice 1 (pass 5, finding 6):** a measured optimization, not query machinery. It serves the Goal only if Matt picks it in Open Question 8.
- **Outcome counts at two grains plus three new per-row and per-result counts, taken together (passes 1, 3, and 6):** each is defensible alone; all of them at once is readout surface no question needs. C11 recommends the smaller set.
- **For balance, two reviewers flagged the design itself:** passes 3 and 6 call the single-entry slots and the every-number figure rule "generality for its own sake", against the same sentence of the Goal. C4 and M18 carry that.
