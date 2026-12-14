# Pass 3: Fitness for Purpose and Simplicity

Review of `docs/QUERY_CLAUSES_DESIGN.md` against its Review Criteria groups **Expressiveness and fitness for purpose** and **Goal fit and simplicity**.

## Summary

- The clause model answers most of the questions the tool has actually been used for, and the answers are short. Eight of the twelve questions below map to one query of three to six clause values.
- It is not at v2 parity. v2's `fork_kind` filter and the per-group `matching_setup_count` have no counterpart and no recorded deferral, and v2's rule that grouping needs order keys is dropped without a note.
- `/bike`'s `vary` key fails the one-role test as written. It selects the row source, which AGENTS.md says no key does, and it makes part filters silently do nothing on slots the list doesn't vary.
- The starting queries reproduce today's rows and their order (checked with the real code), but not the whole pages: the "builds evaluated" figure, the Inspect link on height-out-of-range rows, and several pinned readout keys change without being recorded.
- The generality is uneven. It is spent on four slots that hold one catalog entry each, and on up to 128 figure keys, while the fork filter loses the rigid, suspension and travel vocabulary that `bikegeo coverage` has today and that the frame decision used.

## How I checked

- **Read:** the design in full and `docs/TAKE_FROM_V2.md` from the main checkout, plus `docs/DESIGN.md`, `docs/RIDER_FIT.md`, `docs/FRAME_DECISION.md`, `docs/fit-audit/05-build-fitting-and-ranking.md`, `docs/compare-fork-options.md`, and v2's three saved scenarios.
- **Read code:** `v2/crates/analysis/src/scenario.rs` and `solve.rs` for every v2 clause; `internal/fit/fit.go`, `internal/compare/compare.go`, `internal/query/bike.go`, `compare.go` and `sections.go`, `internal/document/document.go`, and the two page templates for today's behavior.
- **Ran the real code:** `bikegeo compare` on the starting query, and again with `limit.rows_per_frame = 0`, and read the JSON. No scratch test was needed, and no tracked file was changed.
- **Query spellings are mine.** The design leaves every name open, so the queries below use placeholder spellings only to judge length: `filter.<slot>` (include), `exclude.<slot>`, `maker.<slot>`, `status`, `bounds.<figure>.min` and `.max`, `order`, `distinct`, `limit.per_group.slots` with `limit.per_group.rows`, `limit.rows`, and `vary`. Each query shows only its clause part. The target and settings sections are the same as today's starting queries.

## The questions the tool exists to answer

Twelve questions, each with where it comes from, the query this design would take, and a verdict.

1. **"For my measured fit and the Redshift ShockStop PRO without the Drop Best, what is each frame's best build?"** Today's `/compare` page.
   - Query: `filter.seatpost = ["redshift_shockstop_pro"]`, `order =` the seven keys of today's rule, `distinct = ["frame", "size", "fork"]`, `limit.per_group = { slots = ["frame"], rows = 1 }`.
   - Verdict: maps, and reproduces today's 17 rows in today's order (see the next section). It is clear but not short: twelve clause values, seven of them order keys, and four of those are tie-breaks nobody would write by hand. `distinct = ["frame"]` alone gives the same rows.

2. **"For this frame, size and fork, which five cockpits fit best?"** Today's `/bike` list.
   - Query: `vary = ["stem"]`, the same seven order keys, `limit.rows = 5`. With every fork: `vary = ["stem", "fork"]`.
   - Verdict: maps and is short, for a query with both targets. The list with only a HandGrip target is not defined by the design (finding 8).

3. **"With the stock Redshift post and the saddle 1 cm back, which frames are candidates?"** `docs/FRAME_DECISION.md` question 1.
   - Query: `filter.seatpost = ["redshift_shockstop_pro"]`, `status = ["reached"]`, `distinct = ["frame", "size", "fork"]`, `order = ["saddle_room_back_deg:desc", "grip_r"]`.
   - Verdict: maps, short and clear. It returns the reaching builds with the saddle travel behind and ahead of the target that the answer reports. Ordering by coverage stays with `bikegeo coverage`.

4. **"Which SID D1 sag values work on the Surly Krampus XL, and what does the cockpit look like at each?"** `docs/FRAME_DECISION.md` questions 2, 3 and 4.
   - Query, once per sag value: `filter.frame = ["surly-krampus"]`, `filter.size = ["XL"]`, `filter.fork = ["sid_d1_110"]`, `filter.seatpost = [...]`, `status = ["reached"]`, `distinct = ["stem"]`, `order = ["spacers_mm"]`, with `settings.sag_pct.sid_d1_110` set to the value.
   - Verdict: each query is short, and it returns every passing stem with its lowest spacer stack. The sweep is a loop of up to 93 queries (three travels, 5% to 35%), because sag is a setting and not a row dimension. That is acceptable, since one frameset is about 3,300 setups, but the design should say so. "How many stacks pass" (360 in the recorded answer) needs the ungrouped query or a per-group count (finding 3).

5. **"Which frames reach my fit with at least 5 mm of rail travel left each way?"** The design's own Context, `docs/DESIGN.md`'s case for coverage, and the Stage 5 audit.
   - Query: `filter.seatpost = [...]`, `status = ["reached"]`, `bounds.rail_room_min_mm.min = 5`, `distinct = ["frame", "size", "fork"]`, `order = ["grip_r"]`.
   - Verdict: maps, short and clear, and it answers a real gap. From today's readout, 77 of the 902 frame, size and fork groups reach the fit, from 6 frames. 31 of those 77 sit within 2.5 mm of a rail stop. 22 groups from 3 frames (Surly Krampus, Seven Expedition 926d, Seven Expedition 926f) keep 5 mm each way. On today's starting page, the second row (Seven Expedition 926f S 62cm with the Lithic Carbon Mountain 495×44 fork) has 0.9 mm of rail travel and 1.9 mm of insertion left. The room figure does not say whether a stem follows the saddle (finding 7).

6. **"For each frame and size, which seatpost reaches the fit?"** All three v2 saved scenarios, `docs/DESIGN.md`'s deferred "Seatpost option fitting", and the Stage 5 audit, which ran all five posts.
   - Query: `maker.seatpost = "product"`, `status = ["reached", "hands_out_of_range", "rear_limit"]`, `distinct = ["frame", "size", "seatpost"]`, `order = ["grip_r"]`.
   - Verdict: maps one for one onto v2's `balanced-460.toml`. Short and clear. v2 also sorted rear-limit rows by angle miss size without being asked; here that takes one more order key.

7. **"Holding my seatpost and my SID D1 at 110 mm fixed, which frames fit? And with any rigid fork?"** `docs/compare-fork-options.md` use case 2, `docs/FRAME_DECISION.md` question 6's fork gate, and `docs/DESIGN.md`'s deferred fork filter on `/compare`.
   - Query: `filter.fork = ["sid_d1_110"]`, `filter.seatpost = [...]`, `status = ["reached"]`, `distinct = ["frame", "size"]`, `order = ["grip_r"]`.
   - Verdict: the single-fork form is short and clear. "Any rigid fork" is not: the design has no rigid, suspension or travel filter, so the query lists nine rigid variant IDs (finding 4).

8. **"Which fitting frames keep a 90 to 120 mm stem with at most 20 mm of spacers?"** `docs/RIDER_FIT.md` (Matt's 110 mm stem) and the Krampus answer ("every stem that passes is shorter than Matt's").
   - Query: `status = ["reached"]`, `bounds.stem_length_mm = { min = 90, max = 120 }`, `bounds.spacers_mm.max = 20`, `distinct = ["frame", "size", "fork"]`, `order = ["grip_r"]`.
   - Verdict: maps, short and clear.

9. **"Among frames that fit, which handle most like my Fenrir?"** `docs/FRAME_DECISION.md` question 6's handling archetypes.
   - Query: bands such as `bounds.trail_mm = { min = 100, max = 118 }` and `bounds.leveled_bb_drop_mm = { min = 60, max = 72 }`.
   - Verdict: maps as cutoff bands. "Closest to the Fenrir first" does not map, because no key is a distance from a reference value. Coverage's anchor already reports those differences, so this stays a coverage question.

10. **"With my saddle where it is, which stem and spacers put my hands on target?"** `docs/RIDER_FIT.md`'s fit tests, and TAKE_FROM_V2 section 2.2's fixed-stem saddle trials.
    - Query: a `bike` query with only `target.grip`, `vary = ["stem"]`.
    - Verdict: today's `/bike` answers it (`internal/query/bike.go:779`). The design's row definition ("with the rear fitted to the target") does not cover it (finding 8).

11. **"How many cockpits reach on each build, so I can tell a robust winner from a lucky one?"** The Stage 5 audit ("near-ties change order") and question 3's "360 stacks pass".
    - Query: none that is short. Grouping keeps one row per group and reports no count, so the only route is the ungrouped query and counting rows by hand.
    - Verdict: does not map. v2 reported this as `matching_setup_count` (finding 3).

12. **"Which frames cover both the 455 mm and the 460 mm saddle positions?"** `docs/FRAME_DECISION.md` question 6's funnel.
    - Query: two `compare` queries, one per target, intersected by the agent; or one `bikegeo coverage` query with landmarks, as today.
    - Verdict: out of this design's scope, correctly. Coverage owns it.

Two smaller limits showed up while writing these:

- **Frame and size filter independently.** "Krampus XL and ECR L" as `filter.frame = [krampus, ecr]`, `filter.size = ["XL", "L"]` also returns the Krampus L. A second query or reading the rows fixes it. The design does not say that a size filter matches labels across frames, as v2's did.
- **Most real queries filter to `status = ["reached"]`.** That keeps the two miss keys out of the order list, so making the miss ordering explicit costs little in practice.

## Starting queries against today's pages

The rows and their order hold. The pages do not come out identical.

- **Rows and order: reproduced.** `fit.CompareBuilds` (`internal/fit/fit.go:603`) orders by status, miss size, `grip_r`, spacers, stem length, stem angle size, stem angle descending, offered-fork order, then stem ID. `compareRows` (`internal/compare/compare.go:364`) adds frame ID, size order and fork order. The design's seven keys plus its identity tie-break give the same order, except that today's stem ID comes before frame ID. That difference shows only on an exact tie through all seven keys across two frames. In the uncapped starting query no two of the 494 height-out-of-range groups share a height miss to 1e-6 mm, and no two of the 302 rear-limit groups share an angle miss to 1e-6°.
- **Grouping and per-frame limit: reproduced.** I checked that today's 17 default rows are exactly the first row per frame of the uncapped 902-row list, in the same order.
- **`/bike`: reproduced** for a query with both targets. `FitFrontBuilds` enumerates every stem and spacer stack on one fitted rear, so `vary = ["stem"]` with `limit.rows = 5` is the same list. With every fork, today's fork order comes before stem ID, as the identity tie-break has it.
- **Not reproduced: "builds evaluated".** The `/compare` page prints "Showing 17 of 902 configurations · 2,991,934 builds evaluated" (`internal/web/templates/compare.html:849`). 494 of the 902 groups are height out of range, and they account for 1,638,598 of those placements. With the short-circuit the figure drops to about 1.35 million. The design records only that these rows lose their cockpit fields.
- **Not reproduced: the "of 902" count.** It is a count of groups after grouping and before the per-group limit. The design's result reports only setup counts per outcome before and after cutoffs.
- **Not reproduced: the Inspect link on a height-out-of-range row.** `BikeForRow` (`internal/query/compare.go:157`) builds the `/bike` link from the row's stem and spacers, and a `bike` query requires both. A row with no cockpit has neither. One of today's 17 starting rows is such a row: the Revel El Jefe XL with the ENVE Mountain Boost 492×52 fork. Its Oval R, Grip fit, Stem and Spacers cells also go blank.
- **Not reproduced: pinned readout keys.** `cmd/bikegeo/main_test.go:1019` pins compare's top-level keys as `evaluated`, `post_id`, `row_count`, `rows`, and line 811 onward pins `all_fork_options` on bike. A top-level `post_id` cannot survive seatpost becoming a row column, each row's own `evaluated` has no meaning once a row is one setup, and `all_fork_options` cannot describe a `vary` list.
- **Form plumbing is larger than the design lists.** The `/compare` form has a rows-per-frame input (`compare.html:832`) and a seatpost select named `build.seatpost` (`compare.html:819`). Both must write new keys. The form can already produce a per-frame count of 0, 2 or more, so the per-group limit must accept those, and 0 must keep meaning "no limit". The form is a `GET` form, so every submit must also carry the seven order keys, the grouping list and the partition list as hidden inputs, or the page rejects its own form's output as "a non-starting order". The design rejected hidden inputs for a multi-seatpost URL because "they show the user something the form can't edit". The same objection applies here.

## v2 parity, clause by clause

Checked against `v2/crates/analysis/src/scenario.rs` and `solve.rs`, not against the design's list.

- **`order_by`: has a counterpart, with one unrecorded difference.** v2 takes a list of axis and direction pairs over 13 axes (`scenario.rs:329`), and every axis is on the design's figure list. v2 also sorts rear-limit rows by angle miss size and height-out-of-range rows by height miss size before any `order_by` key (`solve.rs:11`). The design makes those explicit keys. That is a reasonable choice, but it departs from v2 and the design doesn't say so.
- **`[bounds.<axis>]`: has a counterpart.** Inclusive min and max, at least one of them, and a row lacking the figure is dropped (`solve.rs:1393`), which is the design's `NULL` rule.
- **`status`: has a counterpart.**
- **`[include]` and `[exclude]`: have counterparts, with differences.**
  - v2 rejects a slot named in both (`scenario.rs:858`); the design combines them with AND. Harmless, but unrecorded.
  - v2 has 11 slots. `bottom_bracket` is covered by TAKE_FROM_V2's eccentric-BB exclusion. v2's separate `rear_wheel` and `front_wheel` become one "wheels" slot with no note.
  - v2 rejects an unknown ID and lists the valid ones (`scenario.rs:1267`). The design doesn't state this for filters.
- **`[maker]`: has a counterpart.** It is the only part filter v2's saved scenarios use, and only as `seatpost = "product"`.
- **`distinct_by`: has a counterpart for the grouping, and two gaps.**
  - v2's four policies are all slot lists, so "any list of slots" covers them.
  - v2 requires order keys whenever a policy groups (`scenario.rs:1178`), "so picking one representative never falls back to arbitrary alphabetical IDs". The design allows grouping with no order keys and falls back to exactly that.
  - Every v2 grouped row reports `matching_setup_count`, the number of setups in its group that share its outcome (`solve.rs:242`). The design has nothing like it.
- **`fork_kind`: no counterpart and no recorded deferral.** v2 filters forks to `rigid` or `suspension` (`scenario.rs:304`, `scenario.rs:554`). The design's list of v2 clauses leaves it out.
- **`limit`: has a counterpart** in `limit.rows`. v2 rejects 0 (`scenario.rs:1186`); today's Go reads 0 as "keep every row". The design doesn't say which holds.
- **Funnel counts: partly.** v2 reports candidate framesets, compatible framesets, setups per outcome before filters, a total after them, and rows returned (`solve.rs:143`). The design reports per-outcome counts before and after, which is more, and drops the candidate and compatible counts, which belong with phase 6b's incompatibility list. That hand-off isn't recorded.
- **Usage, for scale.** The three saved scenarios use `status`, one `distinct_by` policy, one order key and one `maker` entry. None uses `[bounds]`, `[include]`, `[exclude]`, `fork_kind` or `limit`. v2 parity justifies those clauses existing; it is thin evidence for how general each needs to be.

## Concepts a CLI help reader must learn

The design's checklist names eleven. I count seventeen, of which two exist today.

1. The setup row and its grain, including rows with no cockpit.
2. Slots (ten).
3. Figures: a closed list of somewhere between 40 and 128 keys.
4. Outcome as the fixed first sort key (the four statuses exist today).
5. Include filter.
6. Exclude filter.
7. Maker filter, with its catalog field.
8. Outcome filter.
9. Cutoffs.
10. The missing-figure rule.
11. Order keys with a direction.
12. The identity tie-break.
13. Quantization to 1e-6.
14. Grouping.
15. Per-group limit, with its own slot list.
16. Overall limit (exists today).
17. `vary`, plus the funnel counts and the rule that unset means no clause.

Pairs that might merge:

- **Grouping, per-group limit and overall limit are one concept.** Each keeps the first k rows of every partition under the order. Grouping is k = 1 over its slots, the per-group limit is k over its slots, and the overall limit is k over no slots. Merging them into a list of "at most k rows per these slots" loses nothing and would also give "each frame, size and fork's best three cockpits". It costs a list of structs, which the query codec cannot write as dotted keys (`internal/document/document.go:420`). Recommendation: keep the three keys, and have the help describe them as one idea applied three times.
- **Part filters and cutoffs are one role.** Two selections commute, so the order between them changes no result. Only the funnel's "before" count depends on it. The help can present one Filter role over three kinds of column (part, outcome, figure), as AGENTS.md's role list already does. Nothing is lost.
- **Maker can fold into include.** `bikegeo coverage` already takes `filter.fork` values that are an ID or a class word: `rigid`, `suspension`, a travel in mm, a model ID or a variant ID. Using that one grammar for every slot, with `product` and `generic` as class words, removes the maker concept, restores v2's `fork_kind`, and makes `filter.fork` mean the same thing in all three commands. It loses "product AND in this ID list", which is the same as a shorter ID list.
- **Exclude cannot fold into include** without loss: excluding one of 107 stems would mean listing 106.
- **`vary` cannot fold into part filters.** A filter would then also choose the row source, which is two roles, and "vary every fork" would need a list of every ID.
- **Slots and figures should stay separate.** One is filtered by membership and grouped; the other is cut by range and ordered.
- **"Outcome" and `status`** are one concept under two words. Pick one when names are settled.

## Generality, piece by piece

- **Grouping over any slot list: justified.** v2's four policies, today's frame, size and fork grouping, and question 4's `["stem"]` all need it, and a list is simpler than an enum of six.
- **Several seatposts in one comparison: justified.** Question 6, v2's scenarios and the Stage 5 audit.
- **`vary` over any slot list: justified** as far as stem, fork and seatpost, which today's page and Matt's Drop Best history ask for. The list form removes the `fork_options` special case.
- **Cutoffs and order on the placement summary, fit and room figures: justified.** v2's axes, plus the handling figures question 9 uses.
- **Room in both directions at each joint: justified** by TAKE_FROM_V2 section 2.1, with one exception below.
- **Per-group limit over any partition: no question needs it.** Only the frame partition is used, and only because today's page has a rows-per-frame input. No document asks for a count of 2 or more. It is free once grouping takes slot lists, so it does no harm.
- **Saddle, handlebar, wheel and upper headset as slots: generality for its own sake today.** Each has one catalog entry, and no question in any source compares two. v2 parity and the design's Intent are the only justification.
- **A product-or-generic field on every part in every slot: thin.** One slot uses it. All 107 stems are generic, so a maker filter on stems can only return everything or nothing.
- **"Every single-number figure a row reports is a key": generality for its own sake if read literally.** A compare row reports 128 numbers, most of them landmark coordinates such as `placement.stem.cover_top.origin.x_mm`.
- **"Spacers that could be removed": a duplicate.** The spacer minimum is 0 on all 902 groups, so this figure equals the spacer stack. The maximum is 30 on all of them, so "spacers that could be added" orders rows exactly as the spacer stack does, reversed.
- **Include and exclude on one slot: beyond v2, harmless.**
- **A streaming pipeline that prunes for every clause combination: implementation generality.** See "Outside my groups".

## One role per key

- **Include, exclude, maker, outcome filter, cutoffs: Filter. Pass.** Repeats of include combine with OR and different keys with AND, as the rule requires.
- **Order keys: Order. Pass,** ending in a complete identity key as the rule requires. The spelling is a problem (finding 6).
- **Grouping: Distinct. Pass.**
- **Per-group limit and overall limit: Limit. Pass.** The per-group limit is two fields that mean nothing apart, so it needs coverage's anchor rule: give both or neither.
- **`vary`: fails.** See finding 1.
- **`bike`'s `build.*` part keys: two roles once `vary` exists.** Each is the submitted build's part, and each also pins the list's rows unless `vary` names its slot.
- **`build.seatpost` on coverage against the seatpost filter on compare: the same choice in two roles.** Coverage's help calls it a setting; compare now calls it a filter. This is a deliberate deferral, but the design records no place where the two are brought back together.
- **`filter.fork`: one role, two grammars.** In coverage it takes class words and model IDs; in compare it would take variant IDs only.

## Where the two groups conflict

- **Slots with one catalog entry.** Expressiveness says build all ten now. Simplicity says build what a question needs. I recommend splitting it: make the clause types slot-generic, which is cheap and hard to retrofit, and keep saddle and handlebar as slots because they are real parts with IDs. Leave wheel and upper headset as they are until a second one is ingested, and record that in Deferred Follow-Ups. They are a radius and a stack height today, each an assumed representative number, and making them choices adds two required keys with one legal value to every `bike` and `coverage` query. This relaxes the design's Intent ("every part slot ... is a row dimension"), and the design should say so if Matt agrees.
- **Figure keys.** Expressiveness says every reported number. Simplicity says a list a person can read. I recommend the placement summary, the fit figures, the room figures and the cockpit settings, about 40 keys, and no landmark coordinates.
- **Explaining a missing row.** Expressiveness says report what every clause removed. Simplicity says counts. I recommend simplicity: an agent can narrow the part filter to the missing row and read the counts. Add only the group count the page already prints and the per-group count from finding 3.
- **Miss ordering.** v2's fixed miss-first order inside the failed outcomes makes queries shorter. The design's explicit keys leave no hidden rule. I recommend the design's side, since most real queries keep only reached rows.
- **The fork filter.** Here the two groups agree: coverage's existing grammar is both simpler and more expressive than include, exclude and maker.

## Checkbox answers

### Expressiveness and fitness for purpose

- **Questions it must answer: no.**
  - Eight of twelve questions map to one short query (1, 2, 3, 5, 6, 8, and the first halves of 4 and 7).
  - Four do not: a rigid-only fork filter (7), a per-build cockpit count (11), the `/bike` list with only a HandGrip target (10), and ordering by closeness to a reference (9). Question 12 is correctly coverage's.
  - The starting queries reproduce today's rows and order, but not the whole pages (see "Starting queries against today's pages").
- **v2 parity: no.** `fork_kind` and `matching_setup_count` have no counterpart or recorded home. The order-keys requirement on grouping, the fixed miss-first order, the both-lists rejection, the split wheel slots and `limit >= 1` differ without a note. The rest have counterparts.
- **Lexicographic order's limits: yes, with two gaps.**
  - `docs/FRAME_DECISION.md` question 6 records the decision method: hard gates in sequence, dominance through coverage, and no weighted scores. Cutoffs are the gates, and coverage keeps dominance. A setup query needs neither a skyline nor a weighted key.
  - A key derived from two figures is a new entry in the closed list, not a redesign. The design already carries two (the smaller of the two directions for rail and for insertion).
  - Gap: the saddle room about BB, which is the figure the frame decision reports everywhere, has no "smaller of the two directions" key, so "most balanced saddle travel first" (question 3 of the frame decision) cannot be ordered.
  - Gap: frameset-level keys tie across a whole group, so the second key matters more than the design's example suggests (finding 5).
- **Explaining a result: unclear.**
  - The per-outcome counts are for the whole query. They show that a cutoff removed 400,000 setups, not that it removed every setup of one frame.
  - A second query with the part filter narrowed to the missing frame does answer it, and that fits "a figure that assumes a different part belongs to a second query".
  - Two cases stay silent: a part filter on a slot `/bike` doesn't vary (finding 2), and a grouped row whose cockpit the tie-break picked (finding 5).

### Goal fit and simplicity

- **Simplicity against generality: no.** Most pieces are justified by v2 parity, a question, or a removed special case. Four are not: the single-entry slots, the every-number figure rule, the duplicate spacer room, and the per-group limit's free partition. See "Generality, piece by piece".
- **Concept count: seventeen, and yes, some merge without loss.** The three limiting clauses are one concept, part filters and cutoffs are one role, and maker folds into include. See "Concepts a CLI help reader must learn".
- **One role per key: no.** `vary` selects the row source, which the rule says no key does. It changes what the `build.*` keys do and turns part filters off. Every other new key passes.

## Findings

### 1. `vary` breaks the one-role rule and the Rows rule, and the design doesn't name the change

- **Severity:** high. **Confidence:** Confirmed.
- **Evidence:**
  - AGENTS.md, Queries and Readouts: "Rows: the candidates the catalog offers; no key selects them." The design quotes this rule to justify the unset seatpost filter on `/compare`, then adds a `/bike` key whose whole job is to select which slots take catalog candidates.
  - `vary` fits none of the six roles. It is not a filter (it adds rows), not a setting (it doesn't change how a row is computed), and not order, distinct or limit.
  - It gives each `build.*` part key a second role: the submitted build's part, and the pin on the list unless `vary` names the slot.
  - Four cases are undefined: `vary` unset, `vary` empty (a spacer-only list on the submitted stem?), `vary` naming frame or size (which would make `bike` a second spelling of `compare`), and `vary` with no HandGrip target, when there is no list.
  - The spacer stack is always varied and is not a slot. Insertion and rail offset are fitted when there is a BRP target and pinned when there isn't. A reader must learn three kinds of "varies" to predict the list.
- **Rule change involved:** AGENTS.md's Rows bullet, and "One role per key".
- **Smallest fix:** state in the design that `bike`'s rows are "the submitted build, with each slot in `vary` replaced by every compatible catalog option", and call out the amendment to the Rows bullet as a rule change. Define the four cases. I recommend that `vary` may not name frame or size, and saying that this keeps frame special on `bike` on purpose.

### 2. On `/bike`, a part filter on a slot the list doesn't vary is silently ignored

- **Severity:** medium. **Confidence:** Confirmed by counterexample.
- **Evidence:**
  - Query: `build.stem = "generic-60--6"`, `vary = ["fork"]`, `exclude.stem = ["generic-60--6"]`. The design says the filter is "unused, not an error", so every returned row uses the excluded stem. An include filter naming a different stem likewise returns rows that fail it.
  - The design says "Part filters ... work as in `/compare`". They don't: on `/compare` a filter is a selection on the row table.
  - The AGENTS.md rule it cites covers a setting that a filter made inapplicable. It doesn't cover a filter.
  - To compare two forks on one bike, a user must set both `vary` and the filter. Forgetting `vary` gives a wrong-looking result with no error.
- **Smallest fix:** make part filters a plain selection on `bike`'s rows too. A filter that excludes a pinned part then returns no rows, and the zero counts show why, as `docs/compare-fork-options.md` already rules for a valid filter with no matches.

### 3. Grouped rows report no count, which v2 did and two recorded questions need

- **Severity:** medium. **Confidence:** Confirmed.
- **Evidence:**
  - v2 reports `matching_setup_count` on every grouped row (`v2/crates/analysis/src/solve.rs:242`, counted at `solve.rs:913`).
  - `docs/FRAME_DECISION.md` question 3 reports "360 stacks pass" per sag value, and the Stage 5 audit's concern is leaders that win by a near-tie.
  - Today's compare row reports `evaluated` per row and the page prints "of 902 configurations". Neither survives the design.
- **Smallest fix:** each grouped row reports how many setups in its group survived the filters with its outcome, and the result reports the number of groups before the limits. Record the readout change with the other pin changes.

### 4. The fork filter loses rigid, suspension and travel, and `filter.fork` gets a second grammar

- **Severity:** medium. **Confidence:** Confirmed.
- **Evidence:**
  - v2 has `fork_kind` (`v2/crates/analysis/src/scenario.rs:304`). The design's list of v2 clauses omits it.
  - `bikegeo coverage --help` documents `filter.fork` as `rigid`, `suspension`, a travel in mm, a model ID or a variant ID. Coverage keeps that; `compare` and `bike` would get a different key of the same name that takes IDs only.
  - `docs/FRAME_DECISION.md` question 6 gates on "SID D1 110 or 120 mm", "any SID D1" and "both rigid and SID D1".
  - Fork travel as a cutoff cannot stand in for it. A rigid fork has no travel figure, and a cutoff drops a row that lacks the figure.
  - The design doesn't say whether a fork include matches model IDs, variant IDs or both.
- **Smallest fix:** adopt coverage's existing grammar as the include form for every slot, with `product` and `generic` as class words. That also removes the separate maker filter. Otherwise, record `fork_kind` as deferred, with its home.

### 5. A query ordered only by a frameset-level figure returns an arbitrary cockpit, and the worked example hides this

- **Severity:** medium. **Confidence:** Confirmed.
- **Evidence:**
  - The rear is fitted once per frame, size, fork and seatpost, and every cockpit attaches to that one fitted rear (`internal/compare/compare.go:170` and `:174`). Rail room, insertion room, saddle room and every handling figure are therefore the same on every cockpit in the group.
  - The design's worked example gives rows 1 and 2, which share a frame, size, fork and seatpost, rail room of 12 and 4 mm, and rows 4 and 5 rail room of 9 and 14 mm. That cannot happen.
  - Under "most rail room first, one row per frame, size and fork", every reaching cockpit in a group ties, so the identity tie-break picks the first stem ID in string order, such as `generic-100-+0` at 0 mm of spacers. The row presents that as the group's build.
  - v2 guarded part of this by requiring order keys with grouping (`scenario.rs:1178`).
- **Smallest fix:** correct the example so room is constant within a group. Have each grouped row report how many rows tied with it on the query's order keys, which the count in finding 3 can carry. State in the help that room and handling keys order groups, not cockpits.

### 6. Order keys as key and direction pairs don't fit the query codec

- **Severity:** medium. **Confidence:** Confirmed.
- **Evidence:** `internal/document/document.go:9` to `:13` says a slice of structs "has no flat dotted form" and panics, enforced at `:420`. v2 wrote `order_by = [{ axis, direction }]`, which is exactly that shape. A map from figure to direction loses the order, because the codec sorts map keys. Two parallel lists are inputs that must agree.
- **Why it is more than a name:** it decides whether the clause types need a codec change, and it sets how long every order list is in a URL. The seven-key starting order rides on every page link.
- **Smallest fix:** decide the shape in the design. The simplest is a list of strings parsed at the boundary into a typed key and direction, such as `grip_r` and `-rail_room_back_mm`. Otherwise plan the codec extension as its own slice.

### 7. The room figures don't say whether the hands follow, and the design's leading example suggests they do

- **Severity:** medium. **Confidence:** Confirmed against `docs/DESIGN.md`.
- **Evidence:**
  - `docs/DESIGN.md`, under the case for coverage: "Saddle and hand room can't be judged separately. Moving the saddle moves the hand target with it, so spare rail travel is useless if no stem follows. Coverage tests whole fits."
  - The design's Context motivates the phase with "most rail room first" and never says how the new figures relate to coverage's `brp_reach`, which reports the same saddle range with the stretches where the hands fall short.
  - The check in question 5 found the same three frames as the frame decision's coverage funnel. That shows the figures are useful, not that they are sufficient.
- **Smallest fix:** one paragraph in the design and one sentence in the help: a room figure is how far that joint or the saddle can still move on this setup, with this cockpit held fixed; whether a cockpit still fits after the move is a coverage question.

### 8. The `/bike` list with only a HandGrip target is not covered by the row definition

- **Severity:** medium. **Confidence:** Confirmed.
- **Evidence:**
  - `internal/query/bike.go:779`: with no BRP target, the list keeps the submitted insertion and rail offset and fits only the cockpit. With no HandGrip target there is no list at all.
  - The design defines a row as having "the rear fitted to the target", and defines the saddle room figure "at the target BRP height".
  - With no BRP target, the BRP miss keys and the saddle room keys have no value on any row. The starting `/bike` order uses both miss keys, and a cutoff on either would drop every row.
- **Smallest fix:** state that a figure's presence can depend on which targets the query gives, and reject at parse time an order key or cutoff the query's targets cannot produce. Whether a figure exists is then known before any row is computed, so it should not fall to the missing-figure rule.

### 9. The slot generality is uneven: wheel and upper headset become slots but get no key on `bike` or `coverage`

- **Severity:** medium. **Confidence:** Confirmed by reading the design against the code.
- **Evidence:**
  - The design makes four single-entry tables into lists, then says only that "the build and the coverage query gain required saddle and handlebar choices".
  - `internal/query/compare.go:142` and `:145`, and `internal/query/bike.go:262`, take the wheel radius and upper headset stack from the catalog with no query choice, the same pattern as `catalog.DefaultSaddle`.
  - Counterexample: add a second wheel to the catalog as data only. `compare` doubles its rows, and `bike` and `coverage` have no key to say which wheel. "Must need only catalog data, never an engine change" fails for the two commands.
  - Making it even the other way costs four required keys, each with one legal value today, on every `bike` and `coverage` query.
- **Goal drift:** the single-entry slots serve the design's Intent but not the Goal's "simplicity over generality". They displace an earlier start on phase 7.
- **Smallest fix:** decide per slot. I recommend keeping saddle and handlebar, and moving wheel and upper headset to Deferred Follow-Ups, with the Intent's wording changed to match.

### 10. "Every single-number figure a row reports is a key" is undefined between about 40 keys and 128

- **Severity:** medium. **Confidence:** Confirmed.
- **Evidence:** a starting compare row reports 128 numbers. About 15 are in `placement.summary`, 10 in `placement.settings`, 9 in `placement.bounds`, and the rest are landmark coordinates and headings. It also reports `evaluated`, `sag_pct` and `wheel_radius_mm`. The design's figure list names about 40. The planned test "fails if a reported scalar has no key", so it either forces all 128 or needs a list of exemptions, which is the parallel list the design set out to avoid.
- **Smallest fix:** define "figure" by readout section (summary, fit, room, cockpit settings) and say that landmark poses are not figures. The test then walks those sections only.

### 11. The pages change in ways the design doesn't record

- **Severity:** medium. **Confidence:** Confirmed.
- **Evidence:** see "Starting queries against today's pages": the "builds evaluated" figure, the group count, the Inspect link and blank cells on height-out-of-range rows, the pinned `post_id`, `evaluated` and `all_fork_options` keys, and hidden form inputs for order, grouping and partition.
- **Why it matters:** the design says any pin change beyond slice 1's readout "stops the work for Matt's decision". These would each stop a slice.
- **Smallest fix:** list each change in the design now, with the slice it lands in. Say what a height-out-of-range row's Inspect link carries. Say that the forms carry the non-editable clauses as hidden inputs, and reconcile that with the reason given for rejecting hidden inputs under Web exposure.

### 12. Smaller gaps in the figure list and v2 notes

- **Severity:** low. **Confidence:** Confirmed.
- **Evidence and fixes:**
  - The saddle room about BB has no "smaller of the two directions" key, although rail and insertion do. Add it, or state the rule for which figures get one.
  - "Spacers that could be removed" equals the spacer stack on all 902 groups. Drop it until steerer limits vary by fork.
  - The design drops v2's order-keys requirement for grouping, its both-lists rejection, its split wheel slots and its `limit >= 1` without a note. Add one line each.
  - The design doesn't say whether a limit of 0 means "no limit", as today's form input needs.
  - A size filter's meaning (labels across frames) is not stated.

### 13. Coverage and compare now give the seatpost two different roles, with no recorded place to reconcile them

- **Severity:** low. **Confidence:** Confirmed.
- **Evidence:** the Non-Goals keep coverage's `build.seatpost`, which coverage's help classes as a setting, while compare's becomes a filter. The Intent says "anything deferred is recorded where it will be picked up", and no phase picks this up.
- **Smallest fix:** add it to TAKE_FROM_V2's phase 7 notes or to Deferred Follow-Ups.

### 14. "Maker" names a filter that isn't about the maker

- **Severity:** low. **Confidence:** Plausible; names are Matt's to settle.
- **Evidence:** the filter's values are product and generic. In plain English a maker filter would select a brand, such as "only Seven frames", which is a question this filter doesn't answer. AGENTS.md's naming rules ask for real English meanings.
- **Smallest fix:** raise it when the names are settled. Folding the two values into the include grammar (finding 4) removes the word.

## Outside my groups

- **The cost figures predate the short-circuit.** 494 of the starting query's 902 groups are height out of range, so the pipeline sees about 1.35 million setups, not 3.0 million. The share will differ by seatpost, so "about 5×" and "about 15 million" for every seatpost are not derivable from today's figure.
- **Today's 1.2 s uses every core.** `compare.Rank` fans rows out across `GOMAXPROCS` workers (`internal/compare/compare.go:207`). The design's streaming pipeline doesn't say whether enumeration stays parallel or how pruning state is shared, so "today's runtime holds" is not yet supported.
- **v2 solved the same problem with simpler code.** Its collector has two modes: keep the best row per group in a map, or collect every surviving compact row and sort (`v2/crates/analysis/src/solve.rs:886`). It bounded memory with a hard cap of 1.5 million setups (`solve.rs:55`). Only the ungrouped, limited case needs anything cleverer, and the design should say why pruning for every clause combination is worth its complexity.
- **Missing values in grouping.** A height-out-of-range row has no stem or handlebar, so the design's own "each frame's best 3 handlebars" example groups rows that lack the grouping column. Pass 1 owns this.
