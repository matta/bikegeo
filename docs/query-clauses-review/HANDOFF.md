# Query Clauses Review: Handoff

**Read the last two sections first.** They hold the current state. The rest is a dated record of how the design got there, and later sections change some earlier decisions.

This note carries one session's context into the next. It covers what the seven-pass review of `docs/QUERY_CLAUSES_DESIGN.md` produced, the correction Matt made to how the reviewers read the design, and what is left to do. It points at the reports rather than restating them.

## Where things stand

- **Reports:** `pass-1-semantics.md` through `pass-6-open.md`, and `synthesis.md` (pass 7), all in this folder. Prompts are in `PROMPTS.md`.
- **Synthesis verdict:** "ready after named changes", not a rethink. All six reviewers would keep the fixed clause pipeline. Its ranked actions are section A (14 design changes), section B (14 Open Questions), and section C (nits).
- **Design edit, uncommitted:** one paragraph added to the Overview of `docs/QUERY_CLAUSES_DESIGN.md`, right after the numbered pipeline list, headed "The table defines the answer, not the storage." It was added after all seven passes ran, so no report saw it.
- **Cleanup done:** the six review worktrees under `.claude/worktrees/` and their branches are removed.

## How the review ran, and its known flaws

- Passes 1 to 6 ran in parallel on Fable 5.2 (pass 1 at `xhigh`, the rest at `high`), each in its own git worktree; pass 7 ran in the main checkout.
- The worktrees were made from commit `ea1f2393`, two commits behind `main` (`c1cab6c8`). Those two commits touch only `docs/QUERY_CLAUSES_DESIGN.md` and `docs/TAKE_FROM_V2.md`, so code findings hold for `main`. Every pass was told to read both docs from the main checkout, and each reported doing so.
- Pass 5's timings were taken while the other five passes ran on the same machine. Its ratios are more trustworthy than its absolute times.
- `PROMPTS.md` and the design both assumed `/bike`'s basis fork accepts a typed-in axle-to-crown. It doesn't (`internal/query/bike.go:353-366`); pass 1 found this and pass 7 confirmed it.

## The correction: the table is a definition, not data

All seven passes read `Setups` and its rows as something the engine holds. Matt's intent is the SQL one: the table and the pipeline define what a query's answer is, and the engine may compute that answer however it likes, provided the output equals the brute-force oracle's. The design already called `Setups` a "conceptual table"; the new paragraph states the rule that ties the two together.

Consequences that still need reconsidering, because no review saw them:

- **A finding about stored rows is an engine concern, not a design defect in the meaning.** Example: pass 5's "a retained `fit.Build` is 4 KB, so memory runs out near 860,000 rows" and "contradicts never stores all setups".
- **A gap in the conceptual table is still a real gap.** The oracle builds the table literally, so every row must be fully defined. Most top findings are of this kind and stand.
- **Output volume is real either way.** A query with no limit means 1.35 million rows for the starting seatpost and 9.65 million with all five. That is what the query asks for, not a storage artifact, so the question of what bounds the output (synthesis Open Question 3) stays.
- **The height-out-of-range short-circuit is where implementation leaked into meaning.** The design's "Rows" bullet makes those framesets rows with no stem, handlebar, or spacers: 494 of the starting query's 902 framesets, and one of today's 17 `/compare` rows (`revel-el-jefe` XL). Nearly every top finding traces to that second row shape:
  - part filters, which have two contradictory answers in the design;
  - grouping and the tie-break;
  - the row's `/bike` link;
  - the "pages render the same" claim and the "builds evaluated" count, which drops from 2,991,934 to 1,353,830.
- **Under the new paragraph there are three options for that short-circuit, and no pass evaluated the last two:**
  - **Keep it as meaning (the design today):** a second row shape, and synthesis A1 and Open Questions 1 and 2 must all be answered.
  - **Remove it (expand as today):** one row shape, the unchanged page, and AGENTS.md's inspectable-rows rule all hold. The cost is about 55% more enumeration on the starting query (pass 5's measurement), plus a change to TAKE_FROM_V2's phase 6a line.
  - **Make it an invisible optimization:** in the meaning, those rows keep their full cockpit, and the engine skips the work only where output can't change. The catch is that the cockpit such a row shows is then chosen by the tie-break, which is synthesis Open Question 4 (tied picks).
- **The tied-pick problem is separate and stands.** Pass 3 showed that the rear is fitted once per frame, size, fork, and seatpost (`internal/compare/compare.go:170`), so every rear-level figure, such as rail room, ties across all cockpits of a frameset. The design's motivating query "most rail room first, one row per frame, size and fork" therefore shows whichever stem ID sorts first as text. That differs from today's pick in 59 of 77 reaching framesets.

## The synthesis's actions, re-sorted under the correction

This re-sort uses the synthesis's own labels (A1 to A14, Open Questions 1 to 14). It was done by reading `synthesis.md` against the correction, not by a fresh review.

- **The meaning has a gap (stands regardless of storage; needs Matt's decisions):** A1, A3, A8, A9, A10, the room-figure and estimated-insertion-cap part of A12, the count-units part of A14, and Open Questions 1 to 7, 10, 11, 12, and 14.
- **Assumed stored rows, or is the engine's job (the paragraph moves these out of the meaning; they need only match the oracle):** A4 (the retained row), A5 (the pruning argument, which becomes engine documentation since the oracle test is the arbiter), A11 (a core figure function without a full placement), the cost-figure part of A12, and Open Questions 8 (worker pool) and 9 (budgets).
- **Plan and tests (needed either way):** A2 (slice 0 snapshots; pass 4 showed nothing pins today's order), A6 (split slice 1), A7 (the oracle's independence rule and catalog), A13 (deletion list), the rule-change, docs, and migration parts of A14, and Open Question 13 (retired keys).

## Recommended next steps

1. **Decide the short-circuit first.** Done: removed (see Decisions).
2. **Re-check the findings against the corrected view.** Each finding in `synthesis.md` (M1 to M29, L1 to L18) and each Conflict (C1 to C12) should be confirmed as a meaning gap, an engine concern, or a plan item. The re-sort above covers only the ranked actions. A single focused pass could do it. It should read the design with the new paragraph, `synthesis.md`, and this note, and flag every finding or recommended fix whose evidence or remedy assumes the engine stores rows. Examples are the "retained row" definition (A4), the memory figures, and any fix that adds a storage type to the design.
3. **Then work through the Open Questions** in the synthesis's order, which is by how hard each answer is to reverse.

## Decisions Matt has made in this session

- Rows are conceptual: the table and pipeline define the answer, and the engine is free provided it matches the oracle. The paragraph in the design records this.
- The short-circuit is removed (the second option above): every row has a full cockpit, and the design records the departure from v2. Pass 8 (`pass-8-expand-proposal.md`) reviewed this and measured it. This answers synthesis A1 and Open Question 1, and removes the odd case from Open Question 2.
- HandGrip has one defining core function built on per-stem lines, shared by the engine and the oracle. It lands as slice 0, under today's `compare.Rank`, so slice 1's pipeline runs on one thread and deletes the worker pool. This answers Open Question 8.
- Dependency-based skipping is a Deferred Follow-Up in DESIGN.md, not part of the design.
- An emptied option list gives no rows, not an error. This answers Open Question 2. A part filter that leaves a slot with no options, for every frameset or for one, is a valid query, as `docs/compare-fork-options.md` already rules for zero matches. The design's "Part slots and part filters" section records it. The extra rule the synthesis suggested in C8, about what a cockpit-less row stands for, is not needed now that those rows are expanded.
- The output is bounded by a row cap of 1,000 rows that fails with a typed error, never truncates, and lives in the shared query layer so the CLI and the pages refuse alike. This answers Open Question 3. It adjusts the synthesis's recommendation (pass 5's 10,000-row cap at the CLI only): 10,000 rows is 99 MB of JSON, which no agent can read, and a hand-typed page URL could otherwise render millions of rows. The design's "Grouping and limits" section and its Alternatives Considered record it. The closest query in use today, `/compare`'s per-frame limit of 0 on the starting seatpost, gives 902 rows.
- Tied picks follow SQL: peers are in an unspecified order, any answer the order allows is correct, and runs may differ. This answers Open Question 4, replacing both the synthesis's tie count on a deterministic tie-break and the rejection options.
  - **The specification leaves the order open.** Our engine shuffles peers so that nothing comes to depend on their order (Hyrum's Law). That is the engine's choice, not part of a query's meaning. The brute-force test accepts any answer the order allows.
  - **Measured:** the starting queries have no exact ties at any cut or in display order, so their pages and pins are unchanged.
  - **Coverage too:** its ties are unspecified, and slice 8 shuffles them (see below).
  - **Rule changed:** AGENTS.md's Order rule now says so, with wording Matt approved.
- Order keys compare exact values, with no rounding to 1e-6, as pass 1 (finding 5) and synthesis C7 recommend. Rounding would also turn near-ties into ties the order leaves unspecified. The design's Alternatives Considered records it, and TAKE_FROM_V2's phase 6a line no longer mentions it. This settles synthesis M10.
- A result reports no counts: no outcome (funnel) counts, per-group count, group count, setups evaluated, per-slot option counts, or tie count. A count ships only when a product feature needs it, and only if it is computable without evaluating rows the engine could skip or carries a stated cost, so counts never constrain later pruning. This answers Open Question 5 and settles the design's "Explaining an empty result" question. It also reverses the funnel counts in the design's earlier cutoff decision, drops the pages' "of 902 configurations", "builds evaluated", and placed-combination counts, and makes the row-cap error say only that the cap was exceeded.
- All ten slots stay row dimensions, rejecting synthesis C4's narrowing. This answers Open Question 6. Matt's test: adding an option to any slot, or a slot such as separate front and rear wheels, must not mean significant engine changes. Cup and headset stacks change the fit and wheel or tire choice changes trail, and saddle and handlebar additions are planned.
  - **Lower cup** is a slot whose options are offered per frameset by standard (a join condition, like forks per frame), not a derived value. One cup per standard today, so the rows don't change.
  - **Handlebar:** its clamp-to-grip offset moves from the Fenrir measurement into the catalog in slice 5. That is schema work, and slice 5 no longer says "data only".
  - **One-option rule:** on `bike`, `coverage`, and the Fenrir survey, a slot left unset is allowed only when exactly one option is compatible; otherwise a typed error names the slot. This replaces the required saddle and handlebar keys.
  - **Testing:** the engine and oracle take option lists as an argument, and the equivalence test runs on a two-options-per-slot fixture. No injectable catalog; the gap above the engine is accepted in writing.
- Open Question 7 (`vary`), answered and written into the design. `proposal-defined-parts.md` proposed removing `vary`; pass 9 (`pass-9-defined-parts.md`, Fable) reviewed it: sound after named changes, and it beats `vary`. Settled so far:
  - **No `vary`.** Every selection is a filter, a single build is a query selecting one combination, and alternatives are the same query with filters removed. The `/bike` page derives its queries through a query-layer function.
  - **Query-defined parts** (pass 10, `pass-10-defined-parts-cost.md`, Fable). This reverses an earlier same-day decision for settings keyed by part ID (pass 9 finding 1), after Matt objected that pass 9 gave little evidence and that keyed settings tie features that state a part ("a 65 mm stem at −8°") to some catalog part they must alter. Pass 10 measured: all nine part slots' definitions took 128 lines through the existing constructors and decoder; a bike carrying all its parts matched the catalog bike on all 15 summary figures; `compare.Rank` ran unchanged. Estimated cost: about 300 lines of code and 300 of tests for the mechanism plus fork and cup, against 150 to 200 and 200 for keyed settings, which cost more from the third adjustable attribute on. Matt approved all of:
    - **Complete definitions only,** built by the slot's constructor, with a query-local ID; no overrides, no base part. A definition adds an option and selects nothing. A query-defined ID matching a catalog ID in its slot is a typed error.
    - **Staged:** slice 7 builds the mechanism plus fork and cup definitions; other slots, frames, and the chart lookup are Deferred Follow-Ups in DESIGN.md.
    - **Compatibility by physics and stated limits alone:** the catalog's curated offering rules (listed forks, rigid classes, maker rule, ruled travel cap) apply only between catalog parts. The fork-limit check below applies to a query-defined fork.
    - **Rule changes made:** AGENTS.md's Rows bullet is now "the candidates the catalog offers, plus any parts the query defines; no key selects them", and `docs/DESIGN.md`'s Scope line allows "one the query defines in full".
    - **Sag** stays a setting keyed by fork ID, described as an adjustment of the installed fork; the resolver applies it, so the engine takes installed forks.
    - **Pin change approved:** CLI pins using `build.fork_a2c_mm` change, because the fork is named by its query ID.
    - **Product or generic** gains a third value for a query-defined part.
    - The earlier escape hatch (a hidden catalog entry for an invented part) is superseded.
  - **Stated adjustments are settings** (pass 9 finding 2). An adjustment the query states applies as stated to every row; one left unset is fitted (the saddle position, toward the BRP target) or enumerated (the spacer stack, over its grid). `/bike`'s as-entered build, saddle-fitted build, and list become three plain queries, and an off-grid spacer stack is just a stated setting. Seatpost insertion and rail offset form one adjustment, the saddle position, stated in full or not at all, since the solver fits both or neither. A row with a stated saddle reports today's `fit.SubmittedStatus` outcomes, which add `saddle_off_target`; its rank among outcomes is settled with the outcome order.
  - **What a query that supplies less reports** (pass 9 finding 3):
    - A number is reported only when the query gave what it is measured from: no hand miss or `grip_r` without a HandGrip target, no BRP miss without a BRP target, and the outcome judged only against the targets given. A query that sorts or filters on a number it can't have is rejected before it runs, with an error naming the number and the target it needs. This is separate from a single row lacking a number its neighbors have, which stays as decided.
    - A combination that can't be assembled with a stated adjustment (a stated insertion deeper than a seat tube allows, say) gets no row, like a fork a frame doesn't accept, and phase 6b's incompatibility report names the failing joint. A one-bike query keeps today's error.
    - With no BRP target and no stated saddle position, the saddle isn't placed and no number that depends on it is reported; saddle-independent numbers such as trail and wheelbase still are. The resolver's silent midpoint insertion and zero rail offset go; the `/bike` form fills them in as visible, editable values and states them in its query.
  - **The chart basis is not part of the query language** (pass 9 finding 5, option C). The basis stays a reference: `/bike` still places the charted bike and shows its chart readouts and the tilt comparison. **Feature dropped, with Matt's approval:** choosing `fork = basis` to fit the saddle and rank stems on the charted bike goes away when slice 2 lands; Matt doesn't use it. "Show the bike as charted" is deferred indefinitely as a two-step operation: a catalog lookup returns a frame's charted specification, then an ordinary query uses it. It would need the sliding-dropout position as a stated adjustment (today pinned at rearmost) and catalog entries for each basis fork and cup, which have no steerer standard today. Matt's note: query-supplied catalog entries would have made this easy, since the app could run a query with the lookup's basis parts. Why the two steps having to agree is acceptable (Claude's account of Matt's intuition, not confirmed by him): each input of the second query has its own physical meaning and the answer stays true if they don't match the chart; the agreement is with the user's intent, made by one named producer, not among a query's inputs.
  - **A defined fork's length is checked against each frame's fork limits** (pass 9 finding 6, carried into pass 10's offering rule). A frame the measured fork is too long for offers no rows with it; a one-bike query fails with an error naming the limit. Behavior change: today `/bike` accepts a typed-in axle-to-crown over the limit, because `PhysicalForkWithA2c` never checks `ForkLimits`. Tested at the resolver, since the engine's equivalence test doesn't cover which options a frame offers.
  - **`bikegeo bike` returns only the build** (pass 9 open point 4). Alternatives are a separate table query (today `bikegeo compare`) with filters fixing the build's parts plus its part definitions. The `builds` field and the CLI pins that read it go; the `/bike` page derives and runs both queries itself. Naming note for later: `compare` may stop fitting once it is the general table query.
  - **Outcome order:** reached, hands out of range, saddle off target, rear limit, height out of range. A stated saddle position nearly always describes one build, so the rank rarely decides anything.
  - **Coverage gains none of this** (pass 9 finding 10), per the design's Non-Goal.
- Open Question 9 (budgets), answered 2026-12-15: on Matt's M3 when idle, 1 second for the starting `/compare`, 100 ms for any `/bike` query its page accepts, and 10 seconds for the largest query over today's catalog. Benchmarks report against them, and a miss stops for Matt's decision. Pass 5's memory, throughput, and output budgets are not adopted.
- Open Question 14, the parts still open, answered 2026-12-15:
  - **A limit of 0 means no rows,** as in SQL, which makes it a cheap syntax check. This overrides C2's recommendation to reject it. Leaving a limit out means no limit.
  - **What a page accepts:** one generic check, as C5 recommends. Claude adopted it from Matt's recorded preference for rejection.
  - **Figures a query's targets can't produce:** an error, as pass 9 finding 3 settled, so `/bike`'s derived order leaves out BRP misses when there is no BRP target.
- Open Question 13 (retired keys), answered 2026-12-15: a retired key gets the plain "unknown key" error, naming the full key as typed, with no replacement table. This settles M25.
- Open Question 11 (which numbers are columns), answered 2026-12-15: if a result names a measurement, a query can use it. Seatpost insertion, exposed seatpost length, and rail offset are columns. Drawing coordinates are not, and signed misses wait for phase 6b. Both spacer room columns are dropped until steerer limits vary by fork, which also answers Open Question 12: with no such column, no spacer maximum needs a home in the query. This settles M18 and the spacer part of M19.
- Open Question 10 (fork filter vocabulary), answered by pass 11 and widened to how any query filters, orders, and groups. `pass-11-final-synthesis.md` holds the evidence and the nine decisions, dated 2026-12-15, and the design records them:
  - **Filter:** a list of SQL-style conditions that must all hold, over one column list that order and grouping share. This replaces include, exclude, and maker filters per slot and min and max cutoffs.
  - **Arithmetic waits,** but the parser must accept it later without changing existing queries.
  - **Missing values** follow SQL's rule. Rigid travel is 0 mm.
  - **Order** is a list of strings such as `"trail_mm desc"`, which settles the order shape in Open Question 14.
  - **A single build** names its parts directly, as shorthand for one equality condition per named part that must match exactly one combination.
  - **Built fork IDs go away,** and sag becomes part of the row with several values per fork. This reverses the "Sag stays a setting keyed by fork ID" decision above.
  - **AGENTS.md** is updated to match: its Rows role covers fork sags, and its Filter role says every condition must hold.
  - **Saddle room** gets a "smaller of the two directions" column, which settles that part of Open Question 11.
  - **Pages** keep working without JavaScript.
  - **Conditions across several setups** are the next query feature, ahead of arithmetic. Claude adopted this recommendation without a separate discussion.

## Editing pass, done 2026-12-15

One pass over `docs/QUERY_CLAUSES_DESIGN.md` folded in the synthesis's section A actions and the loose ends from passes 9 and 10. Every finding was rechecked against the corrected view (rows are conceptual, not stored) and the decisions above. The design now stands alone: this folder is evidence and history.

**What happened to each finding:**

- **Settled by a decision, nothing left to fold in:** M2 (ties), M6 (no `vary`), M9 (limit of 0), M10 (no rounding), M14 (one page check), M20 (filter), M21 (no counts), M22 (one thread), M25 (retired keys), L4 (no identity tie-break), L10 (no maker filter), L13 (HandGrip lines), L14 (a missing row is explained by a second query).
- **Dropped because the premise is gone:** M1's second row shape and C8's extra rule (every row has a full cockpit), M5's stored-row definition (the engine's job, and the row cap bounds output), and C12's two kinds of filter (there is one).
- **Folded into the design:**
  - M3, slice 0 snapshots. M12 and C10, slice 1 as three commits. M13 and M27, the lists of visible changes and deletions by slice.
  - M4, "Clause shapes". Tested against the codec: all of them round-trip except writing a map of lists.
  - M7, through the `/bike` section and the rule that a figure needs its target. M11's remaining case, a missing value the outcome doesn't explain, sorts last.
  - M8, the rule for dropping rows early, as engine documentation. It gained one condition now that ties are unspecified: peers must be broken one consistent way within a run.
  - M15, the brute-force test's independence, catalog, and fail-closed conditions. Its position-by-position check of tied answers was wrong when a tie changes which per-group partition a row uses, so tied queries are now limited to safe shapes.
  - M16, "Where each piece lives". M17, option lists as an argument and a two-of-everything fixture.
  - M18 and M19, the figure rule and the two caveats on room. M23, figures without a full placement. M24, measured costs and speed targets.
  - M26, coverage's own starting file, in slice 3. M28, M29, and L18, rule changes, docs, and the mid-phase window.
  - L1 (parts that won't mate), L2 (why outcomes rank as they do), L3 (not PostgreSQL's `DISTINCT ON`), L5 (one value per figure), L6 and L12 (unknown IDs and combination rules), L7 (empty list means unset), L11 and L17 (v2 differences), L15 (classification stays in `internal/fit`).
- **Recorded elsewhere:** L8 and L9 in TAKE_FROM_V2's deferred findings. L16's unit suffixes follow from AGENTS.md's field rule; its fork order point is moot with no identity tie-break.

**Small rules Claude filled in, for Matt to check:**

- `between 90 and 60` is an error, where SQL returns nothing.
- Text columns sort by their characters, so sizes don't come out in size order.
- Naming a column twice in an order or grouping, or repeating a sag, is an error.
- Page text describing today's order stays until phase 8, since the pages accept only that order.
- `/compare` gets one sag box per fork entry in slice 3: ten where there were twelve.

## After the fresh review (pass 12), 2026-12-15

- **The as-if rule (Matt, done in the design):** a query behaves *as if* the whole table were built. It doesn't mean "build the whole table". This has been dropped repeatedly, including by the reviews, so the design now opens with it. Keep it in every plan, doc comment, and help text.
- **Ties are unspecified for good, and shuffled on purpose (Matt, done in the design).** Making an unspecified result repeatable specifies it, because people come to rely on it. Each run orders tied rows by a random seed, which tests can set and print and queries can't.
- **Every finding in `pass-12-fresh-review.md` held up,** none changed the model, and the fixes are in the design. Two go beyond the review: `bike` never gains order or limit keys, and a stated saddle that is off target has both BRP misses, with saddle room only at the target height.
- **Missing values sort last in either direction (Matt, done in the design).** Two missing values tie on that key.
- **Coverage's ties are unspecified, and slice 8 shuffles them (Matt, done in the design).** Coverage never goes through the query engine: it shares only the list of framesets and, from slice 8, the filter syntax. The shuffle runs outside its expensive work, about 0.05 ms against 0.25 s or more, and can be removed later without changing the specification. Coverage gains no order keys.
- **Markdown only for now (Matt, 2026-12-15):** no code, including slice 0, until Matt says to start.

## After passes 13 and 14, 2026-12-17

- **Pass 13 chose a `values` section of literal rows for what a query supplies,** with `values.fork_sag` first, and Matt adopted it on 2026-12-16.
- **Pass 14 replaced it the next day, before any code used it.** Matt had since written down the [design principles](../query_design_principles.md) and [use cases](../query_use_cases.md), and five *must* cases failed. A query now supplies parts, adjustments, and targets, where a record can apply by a condition and give a range. [Pass 14](pass-14-supplied-rows-reassessed.md) has each case written out.
- **Decisions above that this changes:**
  - "Stated adjustments are settings": they are rows.
  - "Complete definitions only" and "no overrides, no base part": a part may be based on a catalog part with `from`. It is still complete before anything uses it.
- **Lesson for the next prompt:** quote the use case in Matt's words. Pass 13's prompt turned "one sag for each class of fork" into "one sag for each fork", and the answer followed the prompt.

## Unresolved

Slices 1 and 2 are done, and slice 3 is under way. The design's "Order of work" tracks them.

- **What is open in the design:** its [Open Questions](../QUERY_CLAUSES_DESIGN.md#open-questions), the single list. The names for stating sag and the rule for overlapping sag records block the next step of slice 3.
- **What the principles and other rules must change to match:** [query_open_issues.md](../query_open_issues.md).
- **Loose ends from passes 9 and 10 that the design doesn't settle** (detail: `pass-9-defined-parts.md` finding 9, `pass-10-defined-parts-cost.md` sections 1, 2, 4, and Nits):
  - **Sag is modelled inconsistently.** A linkage seatpost's sag is a catalog property, a fork's is supplied by the query, and Matt's fork sag is measured in millimeters but converted to a percent of a travel class because the constructor wants one (`internal/measurements/fenrir.go:121-122`). Pass 10 recommends not changing the units now.
  - **Naming:** `parts.SuspensionFork` and `parts.BasisFork` are both forks as installed, and their names hide that. The design schedules the naming conversation in slice 3.
  - **The simplest alternative pass 10 rejected,** for the record: drop typed-in fork length and cup stack altogether, since Matt's measured fork length is already in the catalog and his measured cup differs from the typical one by 0.25 mm. Rejected because the bike as measured is the tool's reference build.

