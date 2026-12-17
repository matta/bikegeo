# Query Clauses Design

**Status:** In Review
**Last Updated:** 2026-12-17

## Context & Scope

This is phase 6a of [TAKE_FROM_V2.md](TAKE_FROM_V2.md), whose sections 2.1 and 2.3 give the motivation. Phase 6b (typed incompatibilities, unified miss signs, unit-suffixed field names) has its own design and is not planned here.

The server-rendered pages and the dotted URL query format are deleted before the rest of slice 1, as [WEB_API_DESIGN.md](WEB_API_DESIGN.md) plans. From then on, `/bike` and `/compare` in this document mean the `bikegeo bike` and `bikegeo compare` queries. Steps marked DONE describe the pages as they were.

Today a hidden rule decides which setups `/bike` and `/compare` show. `fit.CompareBuilds` sorts by status, then rear miss size, then `grip_miss_ratio`, then fewer spacers, shorter stem, smaller `|stem angle|`, and upward over downward stems. That last group is a preference the code makes for the rider. `compare.Rank` keeps one winning setup per frame, size, and fork while it enumerates (`FitFrontBuilds(..., 1)`), and `/bike` keeps the top `RankedBuildLimit = 5`. The starting compare query places about 3.0 million setups across 902 frame, size, and fork rows in about 1.2 s and discards nearly all of them under that rule. No query can ask "most rail room first", although the Stage 5 audit found top-ranked frames with 2.4 mm of rail left.

The rest of the query vocabulary is also fixed in code:

- **One seatpost per comparison.** `/compare` takes one required `build.seatpost`.
- **One saddle, handlebar, wheel, and upper headset in the catalog.** `data/components.toml` holds a single `[saddle]`, `[handlebar]`, `[wheel]`, and `[upper_headset]`, and the code uses them without a query choice (`catalog.DefaultSaddle`, `catalog.DefaultHandlebar`). The handlebar's geometry is not in the catalog: it comes from the Fenrir workshop measurement (`measurements.Fenrir2026_11_30`).
- **One lower cup per standard, chosen by code.** `catalog.LowerCupFor` picks the typical cup for the frame's bore and the fork's steerer, with no query choice.
- **One grouping and per-frame cut.** `limit.rows_per_frame` defaults to 1 in code.
- **Part filters only in coverage.** Only coverage has a part filter (`filter.fork`).

v2 had all of this as query clauses. Its saved scenarios (`v2/data/scenarios/*.toml`, `v2/crates/analysis/src/scenario.rs`) had `order_by` over a closed list of metric axes, `[bounds.<axis>]` numeric cutoffs, a `status` filter, `[include]`/`[exclude]`/`[maker]` part filters on every part slot, and `distinct_by` grouping.

## Intent

This section records the higher-level intentions Matt set while planning, so later slices and reviews can check decisions against them, not only against the Goals list.

- **A flexible query engine built on relational algebra.** The query model borrows from SQL and relational algebra because that design has stood the test of time: a table of rows and a fixed pipeline of selection, sorting, distinct-on, and limits, each clause with one role. The app embeds no SQL engine. It borrows the semantics, including SQL's answers to edge cases such as a `NULL` in a `WHERE`, and a filter is written in the syntax of a `WHERE` condition.
- **Port v2's query features, not a subset.** Porting v2's features is the point of TAKE_FROM_V2. "Nobody has asked for it yet" does not justify dropping a v2 feature, since v2 is where it was asked for. Anything deferred is recorded where it will be picked up.
- **Build for the general catalog, not today's.** Every part slot (frame, size, fork, lower cup, seatpost, saddle, stem, handlebar, wheels, upper headset) is a row dimension that can be filtered and grouped. Each can change the fit or the handling: cup and headset stacks raise the cockpit, and a wheel or tire changes trail. Adding a second option to any slot, such as a second handlebar or a different saddle, must need no engine change: at most catalog data, plus a catalog schema for a part whose geometry the catalog doesn't yet hold. Frame must not stay special anywhere in the clause model.
- **This phase is query machinery, not web UX.** The CLI and the query library gain every clause. There is no browser UI during this phase, and the React app that follows phase 6b takes the same queries as the CLI.
- **A web UI less expressive than the CLI is explicitly approved.** The React app may start with controls for only some clauses. It must not silently drop a clause it has no control for. Phase 8 fills in the rest.
- **Reasonable today, able to grow.** A query language may start small as long as later power doesn't change what an accepted query means. Text the filter doesn't support is an error, so it can be given a meaning later.
- **No hidden preferences in the engine.** Physical facts come from the core, and every choice among them is a stated clause. Today's fixed order, grouping, and limits move into the starting queries, where they are visible and editable.

## Goals

- A query answers as if every candidate setup reached its clauses. No rule the query didn't state affects the answer, and `fit.CompareBuilds`, `fit.InsertRankedBuild`, and `FitFrontBuilds`'s limit are deleted.
- `bikegeo compare` queries accept a filter, order keys, grouping, a per-group limit, and an overall limit, applied in that fixed order. A `bikegeo bike` query is the same model narrowed to one combination of parts, so its answer is one setup.
- Parts and figures are columns in one list, and the filter, order, grouping, and per-group limit all name columns from it.
- Every measurement a row reports by name is a column, including the adjustment room left in each direction at each bounded joint.
- Every part slot is a catalog list with IDs and a product-or-generic field, and columns for its ID and attributes.
- `bikegeo bike` answers with one setup. Alternatives to it are an ordinary `compare` query, so `settings.fork_options` is deleted.
- With the starting queries, every pinned result (`frame_decision_test.go`, the coverage pins, the fork-count pins) is unchanged, except where a change below says otherwise.

## Non-Goals

- **A web UI:** the API and a first React app are phase 6c, and controls for every clause are phase 8. See [WEB_API_DESIGN.md](WEB_API_DESIGN.md).
- **Phase 6b's work:** typed joint-mating errors and an `incompatible` list in place of `catalog.Frame.CompatibleForks`' silent filtering, unified miss signs, and unit-suffixed field names (`grip_miss` → `grip_miss_mm`).
- **Saved scenario files and `solve`/`check`:** phase 7. The clause types are shaped so a scenario file can decode into them.
- **Coverage's clauses:** coverage orders framesets, not setups, by fit counts and dominance. It keeps its own calculation, `order`, `scenarios`, and limits, and its single seatpost, and gains no order keys. Framesets that tie in its order are in an unspecified order, as everywhere else. Its filter moves to the same conditions in slice 8, over its own column list. Otherwise it gains only the part choices the catalog change requires (see "A slot with one option needs no key").
- **A SQL engine:** the relational model is a design guide, not an implementation dependency.
- **Arithmetic and functions in a query:** deferred until a real question needs a calculation that no sensible column covers. The parser is built to accept them (see "The filter").
- **Conditions across several rows,** such as "sizes that work with both a rigid fork and a SID": recorded in [DESIGN.md](DESIGN.md)'s Deferred Follow-Ups.
- **New catalog parts:** the catalog format becomes lists, but this phase adds no saddles, handlebars, wheels, upper headsets, or lower cups.

## Proposed Design

### Terms

This document uses these terms with exactly these meanings:

- **Adjustment:** something a rider sets on a bike without changing its parts. There are three: fork sag, the spacer stack, and the saddle position.
- **Setup:** one way to build and adjust a bike. It has one option for every part slot, all compatible with each other, and one value for every adjustment. Two setups are different if any option or any adjustment value differs. Only the saddle position can be missing, when the query neither states one nor gives a BRP target to fit it to. A setup doesn't include the target it is fitted to, the figures computed from it, or the query's settings, which apply to every row alike.
- **Build:** the part choices that complete a bicycle, such as its fork, stem, and seatpost. A build has no adjustments, so it isn't a setup: a setup is a frame and size, a build, and the adjustments.
- **Frameset:** a frame in one size with a fork at its sag. No stem, spacer stack, or saddle position is chosen yet, so it isn't a setup either. Each row of a coverage result is a frameset.
- **Table of setups:** the imagined table that defines what a query means (see "The as-if rule"). Each row is one setup, the target it is fitted to, if any, and a value or a stated absence for every figure.

### The as-if rule

**A query behaves *as if* a table of every setup were built and each clause were applied to the whole table in turn. No query actually builds that table.** Everything else in this document depends on keeping those two statements apart:

- **The specification says what the answer is.** "The table", "every row", "the filter drops", and "grouping keeps the first" describe the imaginary computation that defines the answer. They never describe work the engine does, the order it does it in, or anything it holds in memory.
- **The engine may compute the answer any way it likes.** It may skip setups, combine clauses, stop early, or never compute a figure. The one requirement is that nobody can tell from the result: same rows, same values, same order, and the same error, if any. Where the specification allows several answers, as it does for tied rows, any one of them is correct.
- **Only the answer is observable.** Limits, the row cap, and errors apply to the answer. How many rows an engine looked at, kept, or discarded on the way has no meaning in a query, so nothing is ever "lost" during a query. An engine that skips a setup the answer needs has a bug.
- **The only code that builds the table is a test.** The brute-force test does it literally, for a small catalog, to check the engine.

An optimization therefore never needs a change to the specification. A change to which rows the table holds, or to what they contain, is never an optimization: it changes the meaning of every query. Every row must be fully defined, with a value or a stated absence for each column a clause can name, even though most rows are never computed.

This document keeps the two apart. "Proposed Design" is the specification, except for two sections that say they describe code: "How the core computes figures" and "Where each piece lives". "Order of work" is the plan for one engine that meets it.

### Overview

A query's answer is defined as if this fixed pipeline ran over the table of setups:

```
Limit_n( PerGroup_k,P( δ_G( τ_{outcome, order keys}(
    σ_{filter}( the table of setups ))))))
```

1. **Filter, σ:** a list of conditions on any columns, parts and figures alike. A row stays when every condition is true.
2. **Order, τ:** outcome first (reached, hands out of range, saddle off target, rear limit, height out of range), then the query's order keys. Rows equal on all of them are peers, in an unspecified order (see Ties).
3. **Grouping, δ:** `DISTINCT ON` any list of columns; the first row of each group under the order survives.
4. **Per-group limit:** at most k rows per any list of columns (`ROW_NUMBER() OVER (PARTITION BY P) <= k`).
5. **Overall limit:** at most n rows.

How the table of setups itself is built, from the catalog and from what the query supplies, is defined in "Rows the query supplies".

A worked example, with six setups (the real table has millions, and real forks take more columns):

```
#  frame    size fork   seatpost    stem     spacers  outcome              rail_room_back_mm
1  krampus  L    fox34  setback_0   90/+6    10       reached              12
2  krampus  L    fox34  setback_0   100/+6   0        reached              12
3  krampus  XL   rigid  setback_25  80/0     20       reached              15
4  krampus  XL   rigid  setback_0   110/+6   5        reached              11
5  fenrir   M    sid    setback_0   90/-6    0        hands_out_of_range   14
6  holt     L    rigid  setback_0   90/+6    0        height_out_of_range  3
```

The query is "not `setback_25`, at least 10 mm of rail room back, shortest stem first, one row per frame, size, and fork, at most 1 per frame". Its filter is `["seatpost.id <> 'setback_25'", "rail_room_back_mm >= 10"]`. Its answer is defined as if these steps ran:

- the filter drops row 3 for its seatpost and row 6 for its rail room;
- the order gives 1, 2, 4, 5: the reached rows by stem length, then the row that missed;
- grouping drops row 2, because row 1 is the same frame, size, and fork with a shorter stem;
- the per-frame limit drops row 4, because row 1 already stands for the Krampus.

With at most 2 per frame instead, the answer is rows 1, 4, and 5. That version shows that grouping matters: without it, rows 1, 2, and 5 would be the answer, whereas with 1 per frame the answer is the same either way.

At 1 per frame the result is rows 1 and 5, with no counts of the rows the clauses removed (see Counts). Rows 1 and 2 have the same rail room because the saddle and seatpost are placed before any stem, so every cockpit on one rear shares its rail, insertion, and saddle room. A query ordered by one of those alone leaves the choice of cockpit to chance (see Ties).

### Details & Key Decisions

#### What a row is

- **Rows.** A row is one setup and the target it is fitted to (see "Terms"). A slot's options are the catalog's plus any the query defines. Every row has every slot, whatever its outcome.
- **A fork's configurations and sags are rows.** Length, offset, and travel describe how a fork is set up, so each configuration the catalog lists is its own row. Sag works the same way, except that the query supplies its values, because they depend on the rider and the air pressure (see "Naming a fork, and its sag").
- **Adjustments add rows.** The query states every adjustment in one form (see "Rows the query supplies"), and each value is a row, so one saddle position and several are written the same way.
- **The saddle position is seatpost insertion and rail offset together,** stated in full or not at all, because fitting finds both at once. An unset saddle position is fitted toward the BRP target. With no BRP target and no stated saddle position, the saddle is not placed, and no figure that depends on it exists; figures that don't, such as trail and wheelbase, still do. The engine never picks a saddle position for the rider.
- **A combination that can't take a stated adjustment is not a candidate.** A stated insertion deeper than one frame's seat tube allows, or a stated spacer stack one fork's steerer can't hold, leaves that combination with no row, as a fork a frame doesn't accept has none. Phase 6b's incompatibility report will name the joint that fails. A query for one setup fails with a typed error instead, as `/bike` does today. A height-out-of-range row has a full cockpit: its saddle sits at the reachable BRP nearest the target height, as [FIT_TARGETS_DESIGN.md](FIT_TARGETS_DESIGN.md) defines, and its stem, spacers, HandGrip, and `grip_miss_ratio` are measured from there, as `/bike` and `/compare` show them today. A query that doesn't want those cockpits says so with a condition on `status` or with grouping.
- **A pair of parts that won't mate stops the query** with an error naming both parts, until phase 6b reports incompatible pairs beside the rows. It is never skipped silently. Every seatpost mates with every frame today.

#### How the core computes figures

This section describes code, not the meaning of a query.

- **Rear and cockpit are placed independently.** Given a frameset, the rear (seatpost, saddle, saddle-top pitch, BRP target) and the cockpit (upper headset, stem, spacers, handlebar) are placed without reference to each other. Only figures measured between saddle and hands join them, such as `grip_miss_ratio`, hand miss, BRP-to-grip distance, and sit-bones-to-grip rise. HandGrip doesn't depend on the seatpost or saddle.
- **One definition of HandGrip.** Spacers move the stem and bar rigidly along the steerer, so a row's HandGrip is its stem's zero-spacer HandGrip plus the spacer stack times a per-millimeter vector along the steerer. One core function computes it that way, never by accumulating steps, and both the engine and the brute-force oracle call it. A core test holds it to `AttachFront` within a stated tolerance over the whole catalog. On the starting query the two differ by at most 2.34e-13 mm and pick the same 902 winners in the same order (measured). The placement drawn for a row may differ from its figures by that tolerance.
- **Figures without a full placement.** The core yields a setup's figures without building the points used for drawing. It computes each once at the level where it varies: handling once per frameset, saddle and seatpost figures once per rear, and the rest once per cockpit. It shares one definition of each figure with the full placement, so there is no second set of formulas. Only rows in the result get a full `Build.Place`. The readout reports exactly the values the row was filtered and ordered on.

#### Where each piece lives

This section describes code, not the meaning of a query.

- **Enumerating setups and computing figures:** the physical core. Coverage and the pipeline share one expansion of frames, sizes, and forks.
- **Classifying an outcome:** `internal/fit`, as today.
- **The clauses are general and know nothing about bikes.** Two packages hold them, with a brute-force reference beside them. They import nothing from this module except `internal/clause`, which a layering test enforces:
  - **Order, grouping, limits, and tie handling:** `internal/clause`, which works on any row type. The caller describes the rows' columns and fixed first key.
  - **Parsing and evaluating conditions:** `internal/condition`, which is given the columns. It imports `internal/clause`, because a condition's columns are the ones rows are ordered and grouped by.
  - **The brute-force reference:** `internal/clausetest`, which answers a query on a whole table literally for the tests of both. It uses `internal/clause` only to name sort directions and build the engine's query.

  This keeps the hardest logic, dropping rows early without changing the answer, testable on tiny hand-built rows with no geometry. Those tests are the packages' second user beside setups. When a clause seems to need a bike fact, the fact belongs in a column, or in an argument the caller supplies.
- **What is specific to setups:** the column list, the ranking of outcomes as the fixed first key, which targets a figure needs, and which outcomes lack it, all in `internal/query`. A column reads a value the core computed and holds no physics. Units, kinds of quantity, and allowed values are labels the caller gives a column; the general packages compare and print them without knowing what they mean.
- **Catalog facts that aren't physical,** such as a maker or whether a part is a real product: attached to options by `internal/query`, never to core part types.
- **Query documents, the row cap, and unknown IDs:** `internal/query`.
- **The boundary:** no clause logic in `pose`, `bounds`, `parts`, `assembly`, or `fit`, and none added to `internal/compare`, which keeps coverage and dominance. The new packages join the layering test's pure-import check, because they need no files, network, or clock.

#### Outcome and order

- **Outcomes, best first:** reached, hands out of range, saddle off target, rear limit, height out of range. Saddle off target (`fit.SubmittedSaddleOffTarget`) applies only to a stated saddle position with a BRP target: the stated position puts BRP off the target without sitting at a stop the bike imposes. The order runs from rows that fit as stated, through a miss caused by a value the query chose, to misses caused by the bike. A stated saddle position nearly always describes one setup, so this rank rarely decides anything, but every outcome needs a place.
- **The outcome order is a fixed convention, not a clause.** It also matches how big the remedy is: a different stem, then rails or insertion, then a different post or frame, as [FIT_TARGETS_DESIGN.md](FIT_TARGETS_DESIGN.md) explains.
- **Outcome always sorts first.** A setup that misses the fit never appears above one that reaches it. It also means rows within one outcome carry the same fit figures, with one exception: saddle room when a stated saddle is off target (see Missing figures).
- **Missing values sort last, in either direction,** within each outcome. It is as if every order key said SQL's `NULLS LAST`, so `desc` never puts unknown values on top. SQL leaves the default to each database, and many put missing values first in one direction, so the CLI help states this rule rather than saying "as in SQL". Two missing values tie on that key, as in v2, and the next key decides between them. This covers saddle room when a stated saddle is off target, and columns missing for another reason, such as a maker's published insertion limit. A query that wants those rows gone says `is not null` in its filter.
- **Order keys** are a list of strings, each a column, smallest first, or a column followed by `desc` for largest first: `order = ["grip_miss_ratio", "stem.angle_deg desc"]`. They are checked when the query is parsed. The string form leaves room for a calculation in place of a column later. Naming a column twice is an error. Text sorts by its characters, so sizes don't come out smallest to largest and `generic-100-+0` precedes `generic-40-+0`; a query that wants stems by length orders by `stem.length_mm`. No comes before yes.
- **Ties.** Rows equal on every order key are peers, and their order is unspecified, as SQL leaves it. The answer is as if the whole table were sorted once with its peers in some order, and grouping and the limits then used that one order. Any answer some order of the peers produces is correct. So two runs of one query may return different rows, a different number of rows, or the row cap error on one run only.
  - **A query that wants a particular row says so with an order key,** and the CLI help says so.
  - **The starting queries have no ties,** so their rows are fully determined and the pins hold. Measured on all five seatposts: no two catalog stems share length and angle, and no two of the 902 frame, size, and fork rows tie on every key.
- **Today's rule, spelled out.** The starting `/bike` and `/compare` queries carry today's order as explicit keys: BRP angle miss magnitude, BRP height miss magnitude, `grip_miss_ratio`, spacer stack, stem length, stem angle magnitude, stem angle descending. A miss counts as 0 where its target was hit (see below), so the two miss keys tie on reached rows exactly as `CompareBuilds` treated them.

#### The column list

- **One list for every clause.** The filter, order, grouping, and per-group limit name columns from one closed, typed list. Each column declares its type, its unit, the kind of quantity it measures, its allowed values if it is a category, and whether it can be missing. The CLI help prints the list.
- **Part columns.** Each slot has a column naming the catalog entry and one per attribute, such as `fork.id`, `fork.kind`, `fork.travel_mm`, `stem.length_mm`, and `frame.manufacturer`. A fact about two parts, such as "this frame is sold with this fork", is a column too, once the survey that fills it is done.
- **Rule for figures:** if a result names a measurement, a query can use it. A figure is an entry in the column list, and the readout emits its figures from that list, so the two can't drift. A test marshals a row of each outcome, fails if an outcome is missing, and requires every number in it to be a figure or one of these stated exceptions:
  - **Drawing coordinates,** such as the x and y of each joint. No recorded question asks for them.
  - **Signed misses,** until phase 6b settles their signs. A sign change would silently change saved queries. The sizes of the misses are columns.

  Leaving a number out is safe to reverse, because naming it is an error until it becomes a column. Columns are not readout JSON paths, which would tie the query to the readout layout that 6b renames.
- **Cockpit:** stem length, stem angle, stem angle magnitude (ignoring sign), spacer stack.
- **How close the fit is:** `grip_miss_ratio`, hand miss distance, BRP angle miss magnitude, BRP height miss magnitude.
- **Where the saddle and post sit:** seatpost insertion, exposed seatpost length, and rail offset. Exposed length differs from insertion by the post's length, so a query over several posts can't state one in terms of the other without arithmetic. Rail room usually asks a better question than rail offset, because posts allow different travel.
- **Adjustment room, each direction separately.** Room is how far one joint can still move with everything else held fixed. It doesn't say the hands still fit after the move, which is coverage's question:
  - saddle rail forward and back;
  - seatpost insertion deeper and shallower. For the 83 of 112 frame sizes whose maker publishes no limit, the deepest insertion is an estimate, the seat tube length less 20 mm, and the row lists it among its `assumed_inputs`;
  - saddle room forward and back as an angle about BB at the target BRP height;
  - the "smaller of the two directions" for rail and for insertion, as v2 had, and for saddle room. Sorting by the last, largest first, gives the most evenly placed saddles without arithmetic, because the rails fix the total.
- **No spacer room columns.** Every fork allows 0 to 30 mm of spacers today, so the spacers that could be removed are the stack itself, and those that could be added are 30 mm less the stack. Both wait until steerer limits vary by fork.
- **Frameset and handling:** every scalar in the placement summary (trail, wheelbase, rear center, leveled BB drop, leveled reach and stack, head and seat tube angles, effective top tube, and the rest), plus v2's BB height if it is not already among them.
- **A figure exists only when the query gives what it is measured from.** A hand miss and `grip_miss_ratio` need a HandGrip target, a BRP miss needs a BRP target, the outcome is judged only against the targets given, and saddle-dependent figures need a saddle position, stated or fitted. A query that orders, filters, or groups on a figure it can't have is rejected when it is parsed, with an error naming the figure and what it needs, as SQL rejects an unknown column. This is about the whole query; the next bullet is about single rows.
- **Missing figures.** A height-out-of-range row has no BRP angle miss and no saddle room at the target height. Both are not applicable rather than unknown: for a target height no position reaches, the fit targets rule carries only the height miss. Every other figure, cockpit figures included, is present on every such row.
- **A stated saddle that is off target** (slice 7) has both BRP misses, because the saddle really is somewhere: the angle miss is the angle about BB between the placed and target BRP, and the height miss is the difference in height. It has saddle room only if its BRP sits at the target height, since the room runs along that circle. Rail and insertion room are always present.
- **A miss is 0 where the target was hit, not missing.** A reached row's BRP angle miss is 0, so a condition that the miss is at most 1° keeps it. A height-out-of-range row has no BRP angle miss, because no position reaches the target height.

#### The filter

```toml
filter = [
  "status = 'reached'",
  "fork.kind = 'rigid' or fork.id = 'sid_d1_110'",
  "stem.length_mm between 60 and 90",
]
```

- **A list of conditions that must all hold.** Adding one can only narrow the result. It is always written as a list, even with one condition.
- **A condition can use:**
  - `=`, `<>` (or `!=`), `<`, `<=`, `>`, `>=`;
  - `in (…)`, `not in (…)`, `between … and …`, `is null`, `is not null`;
  - `and`, `or`, `not`, and parentheses;
  - a column against a value, or against another column that measures the same kind of quantity;
  - a yes-or-no column on its own.
- **SQL's meaning wherever it uses SQL's syntax.** Text goes in single quotes, and keywords ignore case. No column may be named after a keyword, and a test enforces that.
- **Missing values follow SQL's `NULL`.** A comparison with a missing value is neither true nor false, so the row is dropped, even under `not`. "BRP angle miss ≤ 1°" can't be shown true for a row with no BRP angle miss. A query keeps such rows with `is null`.
- **A rigid fork has 0 mm of travel and 0% sag, not missing values.** Otherwise `not (frame.id = 'sklar-pbj' and fork.travel_mm > 100)` would silently drop every rigid PBJ row. The cost is that "at most 110 mm of travel" includes rigid forks, unless the query adds `fork.kind = 'suspension'`.
- **Two kinds of no match.** An unknown column, ID, or category is a typed error that points at the spot and suggests a near match. A number that matches nothing is a valid query with no rows.
- **A real part that doesn't fit gives no rows,** as any filter that matches nothing does. Only an ID that exists nowhere is an error.
- **An upside-down range is an error** when both ends are numbers: `between 90 and 60` is a slip, not a question. SQL would quietly return nothing.
- **Comparing different quantities is an error.** A stem angle and a frame chart angle are both in degrees, but they are not comparable.
- **Built to grow.** The parser treats each side of a comparison as a value, not as "a column, then a literal", so arithmetic and functions can be added without changing what an accepted condition means. Until then they get a clear error.
- **The answer is as if the filter were applied to every setup before order, grouping, or a limit picked any.** On the starting seatpost, "reaches the fit with at most 10 mm of spacers" matches 77 frame, size, and fork combinations. Filtering only the winning cockpits would find 54 (measured). A test pins this.
- **The filter's drops are the query's own.** A row a condition removes is not a silent drop, as a SQL `WHERE` is not, so the result does not count them. The CLI help names, beside each figure some outcome lacks, the outcomes a comparison on it removes: one on BRP angle miss or saddle room removes every height-out-of-range row.

#### Grouping and limits

- **Grouping (`DISTINCT ON`)** takes any list of columns and keeps the first row of each group under the order. Unset means every row is its own group. Rows missing a grouped value form one group, as in SQL. It is the per-group limit's construct with a count of 1, not PostgreSQL's `DISTINCT ON`, which makes the order begin with the grouping columns. Naming a column twice is an error.
- **Columns are literal.** Grouping by `size.name` alone pools every maker's "L", so one size of one frame is `["frame.id", "size.name"]`. The CLI help says so.
- **One fork takes several columns.** A fork is `fork.id` plus what tells its configurations apart, `fork.offset_mm` today, plus `fork.sag_pct`. A grouping that leaves out sag keeps whichever sag looks best, so the starting query includes it.
- **Per-group limit** takes any list of columns and a count k. It replaces `limit.rows_per_frame`, which was the same thing with the partition fixed to frame.
- **Overall limit** is `limit.rows`.
- **A limit of 0 means no rows,** as in SQL, for the overall and per-group limits alike. It makes a cheap check of a query: the empty result means the query is valid, because every error a real run would report before computing rows, such as a fork with no sag, is still reported. No limit is written by leaving the limit out. Today 0 means "no limit" on every command.
- What they express:
  - today's default `/compare` is grouping `["frame.id", "size.name", "fork.id", "fork.offset_mm", "fork.sag_pct"]`, 1 per `["frame.id"]`;
  - every frame, size, and fork, which is today's `rows_per_frame = 0`, is the same grouping with no per-group limit;
  - "each frame and size's best 2 forks" is the same grouping, 2 per `["frame.id", "size.name"]`;
  - "each frame's best rigid and best suspension setup" is grouping `["frame.id", "fork.kind"]`;
  - "each frame's best 3 handlebars" is grouping `["frame.id", "handlebar.id"]`, 3 per `["frame.id"]`.
- **Row cap.** A result of more than 1,000 rows, counted after every clause, is a typed error, never a truncation, because cutting to the cap would drop rows the query didn't ask to drop. The error says the result exceeds the cap, without counting by how much, and names the clauses that reduce it (`limit.rows`, grouping, a per-group limit, the filter). The check lives in the shared query layer (`internal/query`), so the CLI and the API refuse the same queries with the same error. The cap is a named constant, as `maxFitSpacerStacks` is, not a query key: it chooses no rows and only refuses to answer. At 1,000 rows a result is about 10 MB of JSON, which an agent can still read. The cap applies to the answer, so an engine may stop early only once it knows the finished answer exceeds the cap. The closest query in use today is `/compare` with no per-frame limit on the starting seatpost: 902 rows, one per frame, size, and fork.
- **The per-group limit is given whole.** Its columns and its count form one section, and giving only one of them is an error.
- **No rule against pointless combinations.** A per-group partition finer than the grouping (group by frame, limit per frame and size) is legal and simply cuts nothing, as in SQL.

#### Part slots

- **Every slot is a catalog list.** `[saddle]`, `[handlebar]`, `[wheel]`, and `[upper_headset]` in `data/components.toml` become lists of entries with IDs, as stems and seatposts already are, and lower cups gain IDs. This is a format change and adds no parts.
- **The handlebar's geometry moves into the catalog.** Its entry holds the clamp-to-grip offset with the bar as ridden, now taken from the Fenrir measurement, so a second handlebar is a catalog entry. The engine treats a handlebar as a part with that offset and does not change.
- **Some slots offer options per frameset.** The table is a join, not a cross product of independent lists: a size belongs to its frame, a frame offers its forks, and a lower cup is offered where its standard fits the frame's bore and the fork's steerer, as `catalog.LowerCupFor` decides today. The catalog holds one cup per standard, so each frameset offers one cup and today's rows don't change.
- **A slot with one option needs no key.** `bike`, `coverage`, and the Fenrir survey each hold one part in a slot. They accept a part for every slot. A slot left unset is allowed only when it has exactly one compatible option, counting any the query defines; otherwise the query fails with a typed error naming the slot. With one option there is no choice to make, so this is not a hidden default, and adding a second option turns a query that relied on it into that error rather than a silent pick. `/compare` needs no such rule, since an unset slot there means every option.
- **A query may define parts.** A query-defined part has a query-local ID and every dimension its slot's constructor needs, built by the same validating constructor as a catalog part. It states every dimension itself, or names a catalog part with `from` and states only what differs (see "Rows the query supplies"). Either way the part is complete before anything uses it, and a result reports its dimensions in full. A definition adds an option to its slot; it selects nothing, so a query that wants only that option filters to it. Conditions name a query-defined part by its ID as they name a catalog part.
- **A query-defined ID that matches a catalog ID in its slot is a typed error naming it.** A later catalog addition can therefore break a saved query, loudly.
- **No catalog lookups after resolving.** The resolver builds each slot's option list from the catalog and appends the query's definitions. Each option carries its ID, label, origin, part, and assumption notes, so readouts and links never look a part up again. A query whose every slot is filtered to its own definitions, none of them using `from`, has an answer no catalog edit can change.
- **Staged.** This phase defines forks and lower cups, which today's typed-in `/bike` values need. Definitions for the other slots, frames included, are Deferred Follow-Ups in [DESIGN.md](DESIGN.md), each landing when a feature needs it, through the same mechanism. A defined suspension fork must use a travel the model knows (100, 110, 120, or 130 mm), so a 140 mm fork is rejected until the model gains it.
- **Query-defined parts join by physics and stated limits alone.** A query-defined fork is offered on a frame where a cup fits the frame's bore and the fork's steerer and the frame's fork limits admit its travel and static length (`ForkLimits.Admits`). The catalog's curated offering rules (listed forks, rigid classes, the maker rule, the ruled travel cap) apply only between catalog parts. A frame a defined fork is too long for offers no rows with it, and a query for one setup fails with an error naming the limit; today's typed-in axle-to-crown skips that check.
- **Product or generic.** Every catalog part, in every slot, gains a required field saying whether it is a real product or a generic stand-in. The code never infers this from IDs such as `generic-40-+6`. A query-defined part has a third value. It is a column on every slot, so a condition can include or exclude each kind.
- **An emptied list gives no rows.** A filter that leaves a slot with no options, for every frameset or for one, is a valid query: those framesets have no rows, as a SQL `WHERE` that matches nothing does, and the query does not fail.
- **Seatpost becomes a row dimension.** `/compare`'s required `build.seatpost` becomes a filter condition on `seatpost.id`, and its `build` section disappears, because a comparison covers many builds. Unset means every seatpost, as with every slot ("Rows: the candidates the catalog offers, plus any parts and fork sags the query supplies; no key selects them"). Each compare row names its parts, so a `bike` query can be written from it.
- **An empty list means the clause is unset,** by AGENTS.md's Data Encoding rules. For grouping this departs from SQL, where grouping by nothing makes one group.
- **Unset clauses mean no clause, as in SQL.** No filter keeps every row, no grouping keeps every row, no limit keeps every row (or fails at the row cap above), and no order keys means outcome alone, every row of one outcome a peer. The starting queries carry today's behavior: one seatpost, today's order, grouping and per-frame limit. This retires the code default `rows_per_frame = 1` from phase 5a's deferred findings.

#### Rows the query supplies

The `adjustments.fork_sag` and range names are settled (see Names); other names in this section are placeholders. [Pass 14](query-clauses-review/pass-14-supplied-rows-reassessed.md) writes out each use case in this form.

A query supplies three things that decide which rows exist, and nothing else does. **Parts** say what can be fitted to a bike, **adjustments** say how the rider sets it up, and **targets** say what it is fitted to. None of them selects a row, which is the filter's job, and no setting adds one.

In SQL, they are the inputs the table of setups is built from:

```sql
WITH fork_option AS (   -- the catalog's forks, and the query's own
  SELECT * FROM catalog_fork UNION ALL SELECT * FROM <parts.fork>
),
fork AS (               -- each suspension fork at each sag stated for it
  SELECT f.*, s.sag_pct
  FROM fork_option AS f JOIN <adjustments.fork_sag> AS s ON <s.on is true of f>
  WHERE f.kind = 'suspension'
  UNION ALL
  SELECT f.*, 0 AS sag_pct FROM fork_option AS f WHERE f.kind = 'rigid'
)
SELECT … FROM frame_size
JOIN fork ON <the frame takes the fork>
JOIN …                  -- every other slot, by which parts go together
CROSS JOIN <adjustments.spacers>
CROSS JOIN <target>
```

- **A query never states how parts join each other.** Which fork a frame takes is physics and the catalog's rules, the same for every query. A query changes only what goes into each input, so it needs no `FROM`.

**Adjustments.** One array of entries for each adjustment, each entry saying which parts it applies to and giving a value or a stepped range:

```toml
[adjustments]
fork_sag = [
    { on = "fork.travel_mm in (100, 110)", sag_pct = 15 },
    { on = "fork.travel_mm = 120", sag_pct = 20 },
    { on = "fork.travel_mm = 130", sag_pct = 25 },
]
saddle_position = [{ seatpost_insertion_mm = 116, rail_offset_mm = -8 }]
spacers = [{ spacers_mm_range = { start = 0, end = 30, step = 1 } }]
```

- **`on` is the join's `ON`.** It is one condition in the filter's language, over the columns of the part being adjusted as they stand before the adjustment: for sag, `fork.id`, `fork.kind`, `fork.travel_mm`, `fork.offset_mm`, and `fork.static_a2c_mm`. Any other column is an error. Left out, the entry applies to every part of that kind. The saddle position and the spacer stack belong to the whole setup and take no `on`.
- **A fact about a class of parts is stated once.** The three entries above give the starting query's sag for every catalog suspension fork (checked against all 12 configurations), and a 120 mm fork added to the catalog later is covered.
- **Each matching entry adds its values,** as a SQL `JOIN ... ON` does. Overlapping entries both apply (settled with Matt): two sags for one fork are two entries, and giving one fork the same sag value twice is an error.
- **A range** uses inclusive bounds (`start`, `end`, `step`): it gives every value starting at `start`, advancing by `step`, and stopping at or before `end`, as BigQuery's `GENERATE_ARRAY(start, end, step)` does. All three fields are required. A step that isn't positive, or a range with `start > end`, is an error.
- **An entry gives each field as a value or as a range, never both.** Two ranges in one entry give every combination. Values that belong together, such as an insertion and its rail offset, are one entry for each pair.
- **Spacers become an adjustment in slice 7.** Until then a comparison tries every 1 mm stack the steerer allows, as the code does today.
- **Sag applies to suspension forks only.** A rigid fork is always at 0%, so a condition such as `fork.travel_mm <= 110` can't give it one. A record that matches no suspension fork adds nothing, as in the filter: an unknown ID is an error, and a number that matches nothing isn't.
- **Where SQL would be silent, these are errors:** a suspension fork that could still pass the filter but has no sag, which a join would drop, and the same value stated twice for one part, whether by two records or a value inside a range.

**Parts.** One list for each slot. A part is stated in full, or starts from a catalog part:

```toml
[parts]
stem = [{ id = "my_stem", length_mm = 65, angle_deg = -8 }]
fork = [{ id = "sid_51", from = "sid_d1_110", offset_mm = 51 }]
```

- **`from` is SQL's `SELECT * REPLACE`.** It copies the catalog part's dimensions and replaces the ones stated. The catalog part stays as it is, and the new one is a separate option under its own ID.
- **`from` is never required,** so "a 65 mm stem at −8°" doesn't have to be described as a change to some catalog stem.
- **It copies numbers, not the reasons behind them.** A longer-travel fork made from a shorter one keeps the shorter one's length unless the query states a new one.
- **A range works here too,** giving one part several configurations that share its ID and are told apart by their columns, as the catalog's own configurations are.
- **An ID the catalog already uses is an error,** where SQL's table would hide the catalog's.

**Targets.** `target` becomes a list of named targets, even when there is only one, because two saddle positions to fit are two targets. Each target makes its own rows, and a column names the one a row was fitted to. A grouping that leaves that column out keeps whichever target fits best, as with sag.

#### Naming a fork, and its sag

- **IDs, columns, and what each means.** An ID names a catalog entry. Columns tell its configurations apart, as size does for a frame.
- **The built fork IDs go away.** `enve_mountain_boost-490x44` mixes up which fork it is with how it is set up, and adding a second offset to a fork renames its first one. A query names the entry with `fork.id` and, when the entry has several configurations, adds a column such as `fork.offset_mm` or `fork.static_a2c_mm`. The catalog lists which values go together, so either one picks an ENVE axle position and a query can't mix them.
- **The catalog may split one physical fork into several entries** when that is simpler, as it does for SID travel, because frames list forks and riders choose sag per travel. A column for the shared chassis can be added later.
- **The query supplies sag, one or more values per fork, and each value is a row** (see "Rows the query supplies"). `fork.sag_pct` reports the value and is a column like any other, so one query can compare a fork at 15% and 20%, or pair a different sag with each frame:

  ```toml
  filter = [
    "fork.id = 'sid_d1_110'",
    "(frame.id = 'surly-krampus' and fork.sag_pct = 15) or (frame.id = 'seven-expedition-926f' and fork.sag_pct = 20)",
  ]
  ```

- **Catalog length and sagged length are separate columns.** Sag shortens the installed fork but doesn't change which configuration it is.
- **Only forks the filter could keep need a sag.** The resolver checks the filter on each combination's known part facts before computing any figure. A figure not computed yet is unknown, which is different from missing: even `is null` on it is unknown. A fork is skipped only when the known facts already make the filter false. A fork that could still pass and has no sag is a typed error naming it. Treating "not computed yet" as missing would wrongly drop rows under `is not null` (measured).
- **The resolver applies sag,** so the option lists the engine takes hold installed forks, and the engine needs no separate fork-to-sag map that must agree with its fork list.

#### `/bike`

- **A `bike` query asks for one setup.** It names its frame and size at the top level and its other parts under `build`, with no `filter`. That is shorthand for one equality condition per named part, plus the expectation that exactly one combination matches: none or several is a typed error naming the part that doesn't fit or the choice still open. A fork with several configurations needs one more column, such as its offset, and a suspension fork takes exactly one sag. Whether the app literally rewrites the query into conditions is an implementation detail. An unset slot follows the one-option rule in "Part slots", and its adjustments are stated as in any query, with one value each. Its answer is one row with its full placement. With the saddle position stated, it is the setup as entered; with it unset, the saddle is fitted. A client that wants both runs both.
- **Alternatives are a separate `compare` query.** It is the `bike` query with some slots opened (no filter on them), a range of spacer stacks, and the saddle position unset, so each alternative fits its own saddle. The caller writes its order and limit like any other query's. With no BRP target, they keep the `bike` query's saddle position, so slice 7 lets `compare` take a HandGrip-only target with a stated saddle position.
- **No key relative to another query.** Each query is self-contained, so the query language has no key that opens another query's slots.
- **`bikegeo bike` returns only the setup its query asks for.** Its `builds` list goes in slice 2. Until slices 3 and 4 add filters and free grouping, no command lists several cockpits for one frame, which Matt accepted.
- **Measured fork and cup.** A measured fork length or cup stack becomes a query-defined fork or cup, based on the catalog part with `from`. A bike with a measured fork names that fork by its query ID.
- **The chart basis is a reference, not a candidate.** The basis fork, basis cup, and published chainstay are what a frame's chart was drawn with, and may not be buildable. The readout's comparison with the published chart, which phase 6c adds, places the charted bike. The `fork = basis` choice, which fits the saddle and ranks cockpits on the charted bike, is dropped, with Matt's approval: he doesn't use it. Showing the bike as charted is a Deferred Follow-Up in [DESIGN.md](DESIGN.md).

#### Counts

- **A result reports its rows and nothing about the rows it left out.** It has no counts per outcome, per group, of groups, of setups evaluated, of each slot's options after its filters, or of a shown row's peers.
- **A count is added only when a product feature needs it,** and it must either be computable without evaluating rows the engine could skip or carry a stated cost. An exact count of rows outside the result makes the engine evaluate rows its pruning would skip, such as rows that can't beat the current best or cockpits whose figures nothing reads.
- **An empty result names no cause.** Its query lists every condition, and rerunning with fewer finds the one that emptied it. A query for a single bike is the exception: if nothing matches, it fails with an error that says why, such as a frame that doesn't take the fork.

#### Clause shapes

How each clause is written. The shapes are settled. The names are placeholders, except those listed under Names.

```toml
filter = ["status = 'reached'", "stem.length_mm between 60 and 90"]
order = ["grip_miss_ratio", "stem.angle_deg desc"]
distinct = ["frame.id", "size.name", "fork.id", "fork.offset_mm", "fork.sag_pct"]

[limit]
rows = 20

[limit.per_group]
by = ["frame.id"]
rows = 1

[adjustments]
fork_sag = [
    { on = "fork.id = 'sid_d1_110'", sag_pct = 15 },
    { on = "fork.id = 'sid_d1_110'", sag_pct = 20 },
    { on = "fork.travel_mm = 120", sag_pct_range = { start = 15, end = 25, step = 1 } },
]
```

- **Filter, order, and grouping:** lists of strings, `[]string` in Go, parsed once by the resolver into typed conditions, order keys, and columns.
- **Overall limit:** an optional whole number. Negative is an error.
- **Per-group limit:** an optional section whose two fields are both required when either is given.
- **Parts and adjustments:** lists of records. A range is its own optional field beside the single value, so neither field ever holds two types, and giving both or neither is an error.
- **A blank entry is an error** naming its key, like any other text that isn't a condition, order key, or column.
- **Scenario files:** `bikegeo compare <file>` already reads a TOML query, so these shapes are the saved format from the slice that adds each one.

#### Names

Every key, field, and package name in this document is provisional, except those listed below as settled. Per AGENTS.md, names are settled with Matt in conversation once the semantics are implemented and visible, before the slice that exposes each key lands. This document fixes meanings, not spellings. The candidate shapes follow the existing rules: a section or key carries the role (`filter`, `order`, `limit`), and a field is its quantity then its unit.

Settled with Matt:

- **A dot in a column name means a part's own attribute,** such as `stem.length_mm`. A figure of the whole setup has no dot.
- **`.id` always names a catalog entry,** such as `frame.id`, `stem.id`, or `fork.id`. Other columns tell an entry's configurations apart: `size.name` for a frame, and `fork.offset_mm` or `fork.static_a2c_mm` for a fork.
- **The fork's columns** are `fork.id`, `fork.kind` (`rigid` or `suspension`), `fork.travel_mm`, `fork.offset_mm`, `fork.static_a2c_mm` (axle-to-crown before sag), `fork.dynamic_a2c_mm` (axle-to-crown at the row's sag), and `fork.sag_pct`.
- **"Magnitude" marks a figure that ignores its sign,** since "size" already means frame size. The name without it stays free for a signed column.
- **`status` is the fit outcome's column,** spelled as the results of `bikegeo bike` and `bikegeo compare` spell it, so a value can be copied from a row into a condition.
- **The columns of today's order** are `brp_angle_miss_magnitude_deg`, `brp_height_miss_magnitude_mm`, `grip_miss_ratio`, `spacers_mm`, `stem.length_mm`, `stem.angle_magnitude_deg`, and `stem.angle_deg`. The grip miss ratio is how far the hands land from the HandGrip target, divided by how far the grip oval reaches in that direction: 1 is the oval's edge. The results of `bikegeo bike` and `bikegeo compare` use the same name.
- **`build` is the section for part choices,** in a `bike` query and for coverage's one seatpost. It keeps them together, where ten part keys would crowd the top level. `frame` and `size` stay beside it. Adjustments don't belong in it, so its spacers, seatpost insertion, and rail offset move to `adjustments` in slice 7.
- **Coverage's result lists `framesets`,** and an anchor's overlap reports `frameset_only`. Today's names are `builds` and `build_only`, but no row has a stem or saddle position, and every row shares one seatpost.
- **Fork sag adjustments and stepped ranges:** the section is `adjustments`, the entry array is `fork_sag`, the optional join condition is `on`, the scalar field is `sag_pct`, the range sibling is `sag_pct_range` (setting the `<quantity>_<unit>_range` pattern for ranges), and a range object's inclusive bounds and step are `start`, `end`, and `step`.

## Order of work

Each slice is one or more atomic commits, each passing `make pre-commit`.

**First engine.** This is how slice 1 plans to build the engine, not part of what a query means (see The as-if rule). Any engine whose answers the brute-force test accepts conforms, and later engines may work differently.

- **Streaming, not materializing.** The engine is the enumeration and the general clauses together, and it never stores all ~3 million setups. The physical core enumerates setups to a caller-supplied function. Before computing a combination's figures, the enumeration asks the caller whether its known part facts already rule it out, so a filtered-out handlebar is never placed. The conditions answer that for any row with some columns not known yet, without knowing which columns are parts. They check the rest as each setup arrives, and `internal/clause` keeps only the setups that can still survive grouping and the limits under the query's order. Only surviving rows get a full `Build.Place`.
- **Cost.** Work scales with the rows that part facts alone can't rule out. The engine runs on one thread. Measured on an Apple M3 under light load:
  - the starting query's 2,991,934 setups (902 framesets × 107 stems × 31 spacer stacks) take about 0.20 s through the HandGrip function, against 0.56 s for today's eight-thread `compare.Rank` and 1.8 s for `AttachFront` per setup on one thread;
  - opening every seatpost gives 14,959,670 setups and takes 1.0 to 1.1 s;
  - a second option in any slot that every frame can use doubles the setups, and a second sag on a fork repeats that fork's setups.
- **What may be dropped early.** Grouping, the per-group limit, and the overall limit are one operation applied three times: keep the first so many rows of each partition. Only the first of the three that the query sets may drop rows as they arrive; the later ones run on what it kept. That is safe because a row's partition never changes, and only better rows of its own partition displace it. Applying a later limit early can give a wrong answer: pass 1 ran three counterexamples. The three steps must agree on the order of peers, so each run settles it one way: the last comparison is a hash of the run's seed and the row's position in the stream, computed only when every order key ties.
- **Peers are shuffled on purpose.** Each run draws a new random seed. The specification leaves the order of peers open, so any order would conform, but people would come to rely on a fixed one, and it would become part of the specification. Nothing in a query sets the seed and no result reports it. Tests can set it, and print it when they fail.
- **Stopping early at the row cap** is safe only when the query sets at most one of grouping, the per-group limit, and the overall limit. With two or more, the rows kept so far can outnumber the finished answer. The cap reaches `internal/clause`, if at all, as a plain number.
- **Memory.** A grouping by nearly every column makes this engine hold nearly every setup, whatever the overall limit. No recorded question groups that way. Slice 4 measures it, and the as-if rule leaves room to do better.

**Speed targets,** on Matt's M3 Mac when idle:

- the starting `/compare` query: 1 second;
- any `/bike` query: 100 ms;
- the largest query over today's catalog, with every slot open, one sag per fork, and a bounded result: 10 seconds.

Each slice that touches the engine runs a benchmark per target and reports the times. A miss stops for Matt's decision. It doesn't fail the tests, because timings vary between runs. There are no separate targets for memory, rows per second, or output size: the row cap bounds the output, and these three cover what a person or agent would notice.

0. **A recording of today's order, then faster HandGrip.** Two commits.
   - **(DONE) Record the starting `/compare` query's order.** No other test guards it: reversing the `grip_miss_ratio` order left every test in `internal/query` and `cmd/bikegeo` passing (measured in review). `TestStartCompareOrderIsUnchanged` records the best setup of all 902 frame, size, and fork rows, in order, and stays until the phase ends.
     - **What it is for:** changes with no untouched old code to run beside the new. Those are the HandGrip step, which changes the calculation inside the old code, and every step after the old code is deleted, such as moving the order into `data/start_compare.toml`.
     - **Before deleting it:** it is the only test that `/compare` returns a row for every size and fork of every catalog frame when no limit is set. Give that check a home that doesn't depend on the recorded order.
     - **What it can't catch:** a wrong or missing hardware tie-break key (spacers, stem length, stem angle size, stem angle). None of them decides a row of the starting query: dropping them all leaves the recording unchanged (measured). Slice 1 tests those keys on rows that tie.
     - **`/bike`'s lists are not recorded.** Slice 2 deletes them.
   - **(DONE) Per-stem HandGrip lines, under today's `compare.Rank`.** `assembly.HandGripLine` defines a setup's HandGrip, and every grip figure in `internal/fit` comes from it. On the starting query with every row kept, `compare.Rank` went from 1.79 s to 0.20 s on one thread, and from 0.61 s to 0.044 s on eight (measured). Coverage keeps its own line in `internal/compare/reach.go`.
1. **(DONE) One pipeline for `/compare`, preserving behavior.**
   - **The commits.** The restructure was too big to review at once, so it landed in steps, each passing every check:
     - **(DONE)** `internal/clause`: order keys, grouping, the per-group and overall limits, and the shuffle of tied rows, over any row type, tested on hand-built rows. Nothing calls it yet, so `make deadcode` lists it until `/compare` switches over;
     - **(DONE)** the enumeration of setups (`fit.VisitCockpits` and `compare.VisitSetups`), the setup columns and outcome ranking today's order and grouping need (in `internal/query`), beside `compare.Rank`, with the differential test and a test of each order key, hardware tie-breaks included, on hand-written setups. On the starting query it takes 0.33 s on one thread and allocates nothing per setup (measured, `BenchmarkSelectCompareSetups`, Apple M3);
     - **(DONE)** the brute-force test and its small catalog, written out in `internal/query` with nothing from the program's catalog: every outcome in one table, twins of a frame, a size, a fork, and a stem, and two seatposts as two requests. Random queries match the literal table row for row, and tied cases, the design's two shapes among them, are checked against every order of their peers. It adds about 0.2 s to the tests. It can't catch a missing hardware tie-break key, since physically different setups never tie on `grip_miss_ratio` (the hand-written-setup tests cover those keys), or sag missing from the grouping, since each fork has one sag;
     - **(DONE)** one brute-force reference, `internal/clausetest`, generic over the row type and shared by the tests of `internal/clause` and `internal/query`, so that slice 3 adds filters to it once. Each test describes a column once, with the reference's reader and the engine's column written separately;
     - **(DONE)** the counts removed from the page and the CLI readout, first, so the new code never reproduces them;
     - **(DONE)** `/compare` and `bikegeo compare` switched to the pipeline, and `compare.Rank`, its worker pool, and the limits on `compare.Request` deleted. The limits now travel beside the request as `query.CompareLimits`. The starting query's page takes about 0.30 s on one thread, against 0.05 s on eight (measured, `BenchmarkComparePage`, Apple M3);
     - **(DONE)** the architecture review and its fixes;
     - **(DONE)** the clauses of a comparison resolved into one `clause.Query`, in place of `query.CompareLimits` beside an order fixed in code, and the setup columns in one list that a name looks up;
     - **(DONE)** the pages, `bikegeo serve`, and `goquery` deleted, with `internal/diagram` and `bikegeo bike --svg` added, as step 1 of [WEB_API_DESIGN.md](WEB_API_DESIGN.md) plans;
     - **(DONE)** `internal/document` extended with struct lists/maps, dotted map keys, the ±(2^53 − 1) whole-number bound, and null-free JSON reading and writing (first half of step 2 of [WEB_API_DESIGN.md](WEB_API_DESIGN.md));
     - **(DONE)** `internal/query` (`CoverageBuild.BikeQuery` as a JSON object, `RowBikeURL` deleted), `internal/querytest`, and `cmd/bikegeo` (TOML or JSON from a file or stdin) switched off the dotted format;
     - **(DONE)** `internal/document/dotted.go`, blank-input handling, the single-value-as-list rule, and `FieldError.Raw` deleted, finishing step 2 of [WEB_API_DESIGN.md](WEB_API_DESIGN.md);
     - **(DONE)** `grip_r` renamed `grip_miss_ratio`, and the column names settled (see Names);
     - **(DONE)** the `order` key on `query.Compare` and in `data/start_compare.toml`, deleting the order list in Go. `bikegeo compare --help` lists the columns, from the one column list.
   - **The restructure.** Build the per-setup enumeration, the figures its order needs, the column list holding them, and the streaming pipeline with order and the existing limits, on one thread. Today's order becomes a list of order keys in Go, for this commit only, with a test of each hardware tie-break key on rows that tie on every key before it. Add the brute-force test, and a differential test against the old `compare.Rank` on all five seatposts. Delete `compare.Rank` and its worker pool once it passes, and the differential test with it.
   - **Review (DONE):** review-architecture ran here, because every later slice repeats this pattern.
   - **(DONE) The `order` key.** Spell today's order in `data/start_compare.toml` and delete the list in Go.
   - **(DONE) Remove the counts** from the page and the CLI readout. They landed before the switch, so the new code never reproduces them.
2. **(DONE) Delete `/bike`'s list.** `bikegeo bike` loses `builds` and the count of placed combinations, and `settings.fork_options` goes with them, because it only chooses which forks the list tries. The chart basis goes as a fork to fit on. The list is not rebuilt on the new pipeline.
   - **The commits:**
     - **(DONE)** the frame-decision cockpit counts and the test of coverage against `bike` read `compare.VisitSetups`, `evaluated.Placement`, and `bikegeo compare` instead of the list;
     - **(DONE)** coverage's parity tests in `internal/compare/reach_test.go` rebuilt on `RearSetup.VisitCockpits`, and `TestParseCompareDefaultAllFrames` moved off `fit.CompareBuilds`;
     - **(DONE)** the chart basis as a fork to fit on deleted. `Frame.BasisAssumptions` and `ResolvedBike.BasisFrameset` stay, unused, for phase 6c's comparison with the published chart;
     - **(DONE)** `settings.fork_options`, `all_fork_options`, and `fitAcrossForks` deleted, so `bike` evaluates only the fork it names;
     - **(DONE)** `builds` and the limit argument of `Evaluate` deleted, with the tests of the list. Tests that borrowed its best cockpit name one or take the fitted saddle;
     - **(DONE)** `FitFrontBuilds`, `CompareBuilds`, and the rest of the ranking code in `internal/fit` deleted, with the fork tag on `fit.Build`, after moving the surviving input-rejection, spacer-boundary, and clamp-height tests onto `VisitCockpits` and `PlaceCockpit`.
   - **Settled with Matt:** `compare.VisitSetups` and `fit.RearSetup.VisitCockpits` stay callbacks.
   - **Checks that read the list move first.** The frame-decision cockpit counts come from `compare.VisitSetups` instead, which gave the same stems and spacers in all 13 cases tried, including the 376 on the Krampus XL with a SID 110 at 15% sag. The test of coverage against `bike` in `cmd/bikegeo/coverage_test.go` reads the best row of `bikegeo compare`, with its frames limited as today. Tests of the list itself are deleted.
   - **`Evaluate` loses its limit argument.** A test that needs every cockpit loops over the enumeration, so slice 3's row cap doesn't affect it.
   - **Coverage's parity tests,** whose reference is `FitFrontBuilds` (`internal/compare/reach_test.go`), are rebuilt on the new enumeration.
   - **`TestParseCompareDefaultAllFrames`** checks the order of `/compare`'s rows with `fit.CompareBuilds`, so it needs another way to check it before that function goes.
   - **"A `/compare` row is the build `/bike` ranks first"** goes with the list. The brute-force test covers the order.
3. **Figures and the filter,** in two steps.
   - **The commits (remaining are provisional):**
     - **(DONE)** hold the stem option directly on `compare.Setup` so stem fields are not stated twice;
     - **(DONE)** compute setup figures, both-direction adjustment rooms, and estimated seatpost insertion assumptions once at the level each varies;
     - **(DONE)** register the 30 setup figure columns with parse-time availability checks, emit `bb_height_mm`, `grip_miss_distance_mm`, and `room` in JSON readouts, and enforce reported-number column coverage;
     - **(DONE)** `internal/condition`: columns, the parser, missing values, and errors, for comparisons with a number or text, `and`, `or`, `not`, parentheses, `is null`, and a yes-or-no column alone. Nothing calls it yet, so `make deadcode` lists it until `/compare` filters;
     - **(DONE)** the rest of the syntax in `internal/condition`: `in`, `between`, and one column against another, with errors for different quantities, upside-down ranges, and values outside a column's allowed list, and near matches for misspelled names;
     - **(DONE)** `condition.Column` sealed, so that only a constructor can build one and nothing can make ordering disagree with filtering;
     - **(DONE)** the setup columns in `internal/query` moved onto `condition.Column`, each number with its quantity, with `status` and `stem.id` added. Frame, size, fork, and stem IDs don't list their allowed values yet;
     - **(DONE)** near matches tuned on the real names: a name without its unit suggests the column it starts, and two equally close names suggest neither;
     - **(DONE)** split coverage's starting file from compare's and move `cmd/narrowing` and `internal/querytest` onto it;
     - **(DONE)** make `fork.id` name the catalog entry, add the fork's other columns, and group by entry, offset, and sag. A test fails if a catalog fork ever has two configurations with the same offset, because they would merge into one row. `settings.sag_pct` and each row's `fork_id` keep the built IDs until the next step;
     - **(DONE)** settle with Matt the names for stating sag and what overlapping sag entries mean (see Names and Open Questions);
     - give `/compare` sags stated by condition, as a value or a range (see "Rows the query supplies"), and name each row's fork by entry and configuration. `fork.travel_mm` is the one number column no row reports, so decide then whether a row should;
     - wire the filter into `/compare`, with the early check on known part facts, the IDs of the catalog in use as the ID columns' allowed values, CLI help with each column's quantity, and the row cap. An unknown column in `order` gets no suggestion today, and could use the conditions' near matches. The error for forks with no sag should offer both remedies, adding the sags or narrowing the filter;
     - add filters and a two-sag fork to the brute-force tests in `internal/clausetest` and `internal/query`;
     - settle the Go type names with Matt, then rename everything that says "build" or "setup" for something else, in one piece (see "Say what is meant" below);
     - run the CLI help check with fresh agents, then `review-architecture`.
   - **Figures.** The full figure list with the both-direction room figures, the test that every reported number is a column or a stated exception, and the parse-time error for a figure the query can't have.
   - **The filter,** over every figure and the columns of the slots that vary today: the parser, its errors and CLI help, missing values, and the rule for which forks need a sag. `/compare` names forks by `fork.id` and configuration, and takes several sags per fork; until slice 4, its fixed grouping treats each sag as its own group. Coverage keeps today's sag key and fork IDs until slice 8, so it gets its own starting file here instead of copying `/compare`'s, and `cmd/narrowing` and `internal/querytest`, which read `/compare`'s sags, move to it.
   - **The brute-force test** gains filters, the worked example's filter step among them, and a fork at two sags.
   - **Before adding figures, settle how `compare.Setup` holds its parts.** It states the stem twice: as exported ID, length, and angle fields, and as the unexported option `Place` mounts. Repeating that for every slot in slice 6 would add many pairs that must agree.
   - **One column list for the filter too.** A `clause.Column` can order and group rows but can't give a condition its value. `condition.Column` wraps it with the value, the quantity, and the allowed values, which ordering and grouping would ignore, so one list still serves every clause.
   - **Say what is meant.** The code and the older documents use "build" for a setup and for a frameset, and "setup" for other things. One piece makes them all match Terms. It comes before the help check, because help that mixes up the words would spoil that check, and before slices 4 to 8 add code under the old names. Until then, new code and documents follow Terms.
     - **Not a search and replace.** "Build" stays where it means part choices, as in the `build` section, and where it is the ordinary verb.
     - **Coverage's result fields:** `builds` becomes `framesets`, and `build_only` becomes `frameset_only`. `cmd/narrowing` reads them, and [FRAME_DECISION.md](FRAME_DECISION.md) names `overlap.build_only`.
     - **Go types that hold a setup or a frameset:** `assembly.Build` is a setup's parts placed in space, and `fit.Build` adds how well it fits. `query.CoverageBuild` and `CoverageBuildKey` are framesets.
     - **Go types where "setup" means something else:** `parts.LowerCupSetup` and `assembly.WheelSetup` are a part's dimensions, `compare.CockpitSetup` is a collection of options, and `query.BikeSetup` is the `build` section. `fit.RearSetup` needs a look too.
     - **Prose:** CLI help, doc comments, the README, AGENTS.md, and the older documents.
   - **Fork type names.** Settle new names for `parts.SuspensionFork` and `parts.BasisFork` in the same conversation. Both are forks as installed: a `SuspensionFork` is a fork at one rider's sag, not a product.
   - **The row cap,** since several sags can pass 1,000 rows.
   - **Help check.** Fresh agents write queries from the real CLI help. Its purpose is to find wording to fix, not to reopen the syntax. The failure to watch for is a query that runs and returns the wrong rows.
   - **Review:** run review-architecture here, because slices 6 to 8 build on the column list and the filter.
4. **Grouping and the per-group limit** over column lists for `compare`, spelled out in its starting file. Retire `limit.rows_per_frame` there and split compare's limit section from coverage's. A limit of 0 comes to mean no rows on every command, coverage included, where it returns no framesets even from the frontier.
   - **Large limits need a faster first cut.** `internal/clause` keeps each partition's rows in a sorted list, so a first cut that keeps many rows takes time that grows with the square of its count. Over 300,000 rows, a limit of 1,000 takes 0.02 s, 10,000 takes 0.8 s, and 100,000 takes 28 s, against 0.18 s to keep and sort every row (measured, Apple M3). Today's comparison never reaches this, because it always groups first and keeps one row per group. This slice makes grouping optional, so fix it here, for example with a heap, since `Finish` sorts what is kept anyway.
5. **Catalog slot lists.** Saddle, handlebar, wheel, and upper headset become ID'd lists, lower cups gain IDs and are offered per frameset, and every part gets the product-or-generic field. The handlebar's clamp-to-grip offset moves from the Fenrir measurement into its catalog entry, which is schema work, and its entry cites that measurement. `bike`, `coverage`, and the Fenrir survey accept a part for every slot under the one-option rule. Pins stay the same.
6. **Every slot a row column in `/compare`.** Enumerate every slot, including seatposts, saddles, handlebars, wheels, upper headsets, and lower cups. Add each slot's columns, including product or generic, and replace `build.seatpost` with a condition on `seatpost.id`. The filter itself does not change. An unknown key inside a section that no longer exists is reported in full (`build.seatpost`, where today's error says only `build`).
   - **Before writing those options, propose shared builders for test parts to Matt.** The tests of `assembly`, `fit`, `compare`, and `query` each build their own frames, saddles, and seatposts, with their own `must…` helpers, and two options in every slot would add more. Share only the builders, which fail the test on an invalid part, and keep each test's dimensions written in that test. Shared dimensions would let a change made for one package's test break another's.
   - **The brute-force test's catalog** gains two options in every slot, seatposts included, within one table.
7. **One setup as a query.** Needs slice 6's columns for every slot. The `bike` query fixes every slot and is one row; the saddle position and the spacer stack are stated as adjustments, in `compare` as well as `bike`, and the resolver's midpoint insertion and zero rail offset go; `saddle_off_target` joins the outcomes; the query-defined parts mechanism, with fork and cup definitions, offered by physics and stated limits, and based on a catalog part with `from` where the query asks; `bikegeo bike` names a fork by entry and configuration; and `compare` takes a HandGrip-only target with a stated saddle position, with a brute-force case for it.
8. **Coverage's filter.** `bikegeo coverage` takes the same conditions over its own column list in `internal/query`, which has no stem or spacers, and its anchor names a fork by entry and configuration. `filter.fork` becomes an unknown key. Delete the built fork IDs, whose last users are gone. Pins keep their values; those that name a built fork ID are respelled.
   - **Shuffle coverage's ties.** Today frame ID, size, and fork position break them, so alphabetical order looks like a ranking. Shuffle the rows once, by a seed, before they are ranked, and drop those three tie-breaks. The order of each frameset's `beaten_by` list is unspecified too.
   - **Cost:** about 0.05 ms for 902 rows, against about 0.25 s for the starting coverage query and 9 s with all 49 targets (measured, Apple M3). If a later optimization needs the shuffle gone, removing it changes no specification.
   - **Tests:** in a trial, seven tests in `internal/compare` and `cmd/bikegeo` depended on the old tie order. Each fixes the seed or compares without regard to the order of ties. The frame decision tests didn't depend on it.

**What a person or agent sees change, by slice.** Anything else that moves is a surprise and stops the work for Matt's decision.

- **Slice 1:** `/compare` stops printing "of 902 configurations" and "builds evaluated". Its CLI result loses `row_count` and `evaluated`, both at the top and on each row. The figure `grip_r` in the results of `bike` and `compare` is renamed `grip_miss_ratio`. Rows that tie on every order key can change places between runs, and where a limit cuts between tied rows, which of them appear can change.
- **Slice 2:** `bikegeo bike` loses `builds` (with its count, `evaluated`), `all_fork_options`, and `settings.fork_options`, and no longer takes the chart basis as a fork to fit on. The `bike_query` of each frameset in `bikegeo coverage`'s result loses `settings.fork_options` too. That query's stem and spacers are placeholders from the starting bike query, and without `builds` nothing in its `bike` result shows which cockpit would reach the hands. Until slice 3's filter lets `compare` ask for that one bike, its row has to be found in a comparison with `rows_per_frame = 0`. Matt accepted this.
- **Slice 3:** `compare` rows name a fork by entry and configuration, report the new figures, and list an estimated insertion limit among `assumed_inputs`. A query states sag by a condition on the fork, as a value or a range, so one rule can cover every fork of a travel. `coverage`'s result renames `builds` to `framesets` and `build_only` to `frameset_only`, and the CLI help says "setup", "build", and "frameset" as Terms defines them.
- **Slice 4:** a limit of 0 returns no rows on every command.
- **Slice 6:** each `compare` row names all its parts, and the top-level `post_id` goes.
- **Slice 7:** The spacer stacks a comparison tries are written in its query. Every `bike_query` and link names its fork by entry and configuration. With a BRP target and no stated saddle position, `bikegeo bike` places the fitted saddle instead of a default one: the starting bike moves from 180 mm of insertion and centered rails to 116.05 mm and −8 mm (measured).
- **Slice 8:** `coverage` takes the new filter and names forks the new way. Tied framesets change places between runs, and where a limit cuts between tied framesets, which of them appear can change. Frontier framesets are still never cut under `order = "coverage"`.

**What gets deleted, by slice.** Each item exists only for the old rule.

- **Slice 1:** `compare.Rank`, `Ranking`, `rankExpandedRow`, and `compareRows`; the limits on `compare.Request` (coverage keeps its own, with `validatePruning`); the tie-break positions and `Evaluated` on `compare.Row`.
- **Slice 2:** `CompareBuilds`, `compareRank`, `compareBool`, `Status.Rank`, `InsertRankedBuild`, `FitFrontBuilds`, `fit.Ranking`, `maxPreallocatedRows`, and the fork tag on `fit.Build` (`hasForkOption`, `forkIndex`, `WithForkOption`, `ForkOption`); `fitAcrossForks`, `RankedBuildLimit`, `settings.fork_options`, `AllForkOptions`, and the limit argument of `Evaluate`. `FitFrontBuilds` is replaced, not trimmed: without its limit it would fully place every setup.
- **Slice 4:** `limit.rows_per_frame` on `compare`, and its defaults in code.
- **Slice 5:** `catalog.DefaultSaddle`, `catalog.DefaultHandlebar`, `catalog.WheelRadiusMm`, and `catalog.UpperHeadsetStackMm`, with their uses in `internal/survey/fenrir`.
- **Slice 6:** `build.seatpost` on `compare` and `ResolvedCompare.Post`. `ComparisonBuild` is left to coverage alone and is renamed.
- **Slice 8:** `Fork.VariantID` and the old words of `filter.fork`.

**Phase-end review:** review-architecture over the phase's commit range, aimed at:

- no clause logic in `pose`, `bounds`, `parts`, `assembly`, or `fit`, and none added to `internal/compare`;
- the fixed clause order (filter before order before grouping and limits);
- one column list, shared by every clause;
- one definition of HandGrip, shared by the engine and the oracle;
- no slot special-cased in the clause model;
- `internal/clause`, `internal/clausetest`, and `internal/condition` still know nothing about bikes: no imports from this module but each other, and no part, figure, outcome, or unit named in their code.

## Alternatives Considered

The planning session settled each of these as a question. Each entry gives the choice made and the main reason the alternatives lost.

- **Scope split (Q1).** Phase 6 splits into 6a (this design) and 6b (incompatibilities and naming), with 6a first. One doc for the whole phase would run to about 8 slices around the biggest restructuring since phase 4. Doing 6b first would delay the part phase 7 needs.
- **How much of v2's clause model (Q2).** All of it: order, grouping, and cutoffs. An order-only phase was first recommended on the grounds that nobody had asked for grouping and cutoffs. That reasoning was wrong: v2 had them, and porting v2's features is the plan's purpose.
- **Per-seatpost grouping.** Included. It requires seatpost to become a row dimension, which the clause model wants anyway. Its runtime cost is controlled by the seatpost filter.
- **Web exposure.** None in this phase. Keeping the pages, with a check rejecting every query their forms can't express, was the first plan. It was dropped because each slice would add page work that the React app replaces.
- **Outcome as a fixed first key (Q3).** Chosen over outcome as an ordinary order key. A movable outcome key lets a failed fit rank above a working one. It also needs a missing-value ordering rule, itself a hidden rule, for rows that lack a figure.
- **Which figures are columns (Q4).** Every measurement a result names, from a closed list, leaving out drawing coordinates and, until phase 6b, signed misses. Every reported number without exception would force a name on over 100 numbers, mostly coordinates. v2's list alone leaves reported figures such as wheelbase unsortable for no stated reason. A minimal list drops v2's handling keys. Keying by readout JSON path couples queries to readout layout.
- **Grouping and per-frame limit (Q5).** `DISTINCT ON` plus a separate per-partition limit, rather than one partition with a count. The count form cannot express "each frame's best 2 different size-and-fork choices", which is a purchase question `/compare` answers today. What it can express instead ("each frameset's best 3 cockpits") is `/bike`'s job. v2's exact model (no per-frame limit) cannot express today's default `/compare`.
- **Conditions on missing figures (Q6).** Dropped, as SQL drops a `NULL`, and the CLI help names the outcomes each such condition removes. Keeping a row when `not` meets a missing value reads naturally, but `not (x > 5)` would then differ from `x <= 5`. Keeping the row would return height-out-of-range rows for "BRP angle miss ≤ 1°". Rejecting such conditions would forbid every one on a figure some outcome lacks.
- **What bounds the output.** A row cap that fails with an error, rather than a required `limit.rows` or unbounded streamed output. A required key contradicts "unset clauses mean no clause" and bounds nothing, since `limit.rows = 10000000` is accepted. Streaming the whole table needs a streaming JSON encoder for a result no question asks for: at about 10 KB per row, all five seatposts is about 150 GB. A cap applied only at the CLI would leave an API request free to return millions of rows.
- **Height-out-of-range rows.** Fully expanded with their cockpits, departing from v2, which emitted one row per frameset with no cockpit (`v2/crates/analysis/src/solve.rs:292-295`). A collapsed row is a second row shape whose empty cockpit means "every cockpit gives the same miss", not SQL's unknown, so part filters, cutoffs, and grouping would each need a special case for it. The expanded table can express the collapsed view as a query, but not the other way round. Two costs are accepted. "Every cockpit where the height is reached, one row per frameset where it isn't" is no longer one query, because grouping applies to every row alike. Output with no grouping or limit is larger: 2,991,934 rows on the starting seatpost rather than 1,353,830. Runtime costs nothing against today, which already expands these rows.
- **Rounding sort keys.** Order keys compare exact values, rather than rounding each to 1e-6 of its unit first. Rounding does not stop round-off from flipping a near-tie: it moves the weak spot to single values near a rounding edge, which jump a whole step when their last bit changes. It is also a fixed tolerance in the analysis layer that is not a setting, and it would turn near-ties that exact values decide into ties the order leaves unspecified. Exact comparison already gives the same order across processors: on the starting query, the `grip_miss_ratio` values differ between arm64 and amd64 by up to 1.07e-13, yet every frameset's cockpit order is identical on both. v2 rounded only the continuous values in its identity key, and this design's identity holds none.
- **Counts.** None. v2 reported funnel counts per outcome and, on each grouped row, how many setups in its group shared its outcome; today's pages print the number of groups ("of 902 configurations") and of setups evaluated. Each was weighed against the product feature it serves. The frame decision's "360 stacks pass" is the row count of a query filtered to that frameset and the reached outcome, under the row cap. Funnel counts guarded against a cutoff silently removing rows that lack its figure, which the CLI help states instead. The pages' counts serve no recorded decision. Per-slot option counts would name the slot whose filter emptied a result, which the query's own filters already show. "Setups evaluated" counts the engine's work, not the answer, so it would change whenever the engine got faster. A tie count on each shown row would tell a reader who runs a query once that the row stands for others, but in "most rail room first" it means counting thousands of tied cockpits, exactly the work skipping cockpits nothing reads would avoid; the CLI help says instead that peers come in an unspecified order and an order key chooses among them. The rest cost the pruning the engine may later do.
- **How a filter is written (Q7).** A list of SQL-style conditions over one column list. The [final synthesis](query-clauses-review/pass-11-final-synthesis.md) has the evidence.
  - **Include, exclude, and maker lists per slot, plus a min and max per figure,** was this design's first choice. It can't say "a rigid fork or 110 mm of travel", or mix a part and a figure in one choice, and it is three mechanisms where one will do.
  - **Groups of those conditions,** where a row must match one of several, need no parser and make cleaner URLs. They can't compare two columns, independent choices multiply (16 lines against 2 for the frame decision's shortlist), and adding expressions later would leave two public ways to write a filter.
  - **One expression instead of a list** has the same power, but a forgotten pair of parentheses changes the answer silently (389 rows instead of 61 in one example).
  - **Arithmetic now** was close. It waits because adding it later changes no accepted query (measured on a prototype), and no recorded question needs it.
  - **The accepted costs** are a parser to maintain, estimated at 500 to 700 lines before tests, noisier URLs, and column names that Go's compiler can't check.
- **Filters for only the slots the current catalog varies.** Rejected because it ties the query engine to today's catalog, so adding a second handlebar would need an engine change.
- **Naming a fork.** Permanent IDs written in the catalog for every configuration were considered. They would fix the renaming, but lock in names that state a configuration the columns already give.
- **Sag.** A setting with one value per fork was the earlier choice. It can't show one fork at two sags, or a different sag on each frame.
- **How a query supplies rows.** Parts, adjustments, and targets, each a list of records, where a record may apply to parts by a condition and may give a range. [Pass 14](query-clauses-review/pass-14-supplied-rows-reassessed.md) tests it against the [use cases](query_use_cases.md). The others:
  - **Tables of literal rows under `values`,** with `values.fork_sag` naming each fork by ID, were the first choice ([prompt](query-clauses-review/pass-13-prompt.md), [analysis](query-clauses-review/pass-13-supplied-rows.md)). They can only list rows. The usual sag for each class of fork takes ten rows and misses the next fork the catalog gains, the Krampus sag question takes 93 rows, and a custom frame varied over two angles takes 55 complete frames. Records of plain values, IDs as values, and parts kept apart from sag all carry over from it.
  - **A `FROM` clause,** in which the query states its own joins, would let a query say how its tables combine. But no use case changes how parts join each other, so every query would restate the same physics.
  - **Tables the query names itself,** as SQL's `WITH` allows. No use case needs one. Each slot and each kind of adjustment is a fixed key with a documented rule, so a reader never has to work out what a table is for.
  - **An object per fork ID holding a list of sags** (`{"fork_sag": {"sid_d1_110": {"sag_pct": [15, 20]}}}`) fits only facts about a part that has an ID. Where two values go together, as a seatpost insertion and a rail offset do, two lists don't say which pairs are meant.
  - **Everything about a part under its ID,** with a fork's definition beside its sag, makes one key both refer to parts and define them, and looks like a choice of which forks to compare.
  - **One list of forks holding both** repeats a defined fork's dimensions for each sag.
  - **No key, with every whole percent of sag in the table for the filter to narrow,** is the purest SQL. But a forgotten condition would silently show whichever sag fits best, and Matt's measured 16 mm of 110 mm falls between the steps.
  - **The accepted costs:** conditions are used in a second place besides the filter, as SQL uses them in both `ON` and `WHERE`. A rule for a class and a record for one of its forks overlap unless the rule excludes that fork. A new catalog fork in a travel class no record covers still breaks a saved query that could include it, until the query gives its sag.
- **Which slots are row dimensions.** All ten. The review proposed deferring wheel and upper headset, and treating the lower cup as derived from frame and fork rather than a slot. Rejected because cup and headset stacks and wheel or tire choice change the fit and the handling, saddle and handlebar additions are planned, and each of these must later arrive without engine work. A slot with one option costs no rows.
- **Naming a part in a slot with one option.** Unset is allowed only when exactly one option is compatible. Required keys for every slot would give `bike`, `coverage`, and the Fenrir survey keys with one legal value. Taking the first entry would be a hidden default that changes silently when a second option is added.
- **Testing a slot with two options.** The engine and the oracle take their option lists as an argument, and the equivalence test runs on a fixture with two options in every slot. An injectable catalog, so code above the engine could run with two options, was rejected as test infrastructure for parts that don't exist. The one-option rule's error is tested on its resolver instead.
- **Per-group limit partition (Q8).** Any list of columns, not frame only. A frame-only limit leaves one hard-wired slot. Dropping the limit (v2's model) loses a current `/compare` capability.
- **`/bike`'s list (Q9).** An ordinary `compare` query, with no list in `bike`'s own answer. A `vary` key, listing the slots the list may change with every other slot fixed to the `bike` query's part, was rejected: it was a second row source that fit none of the six roles, gave every `build` part key a second role, left a filter on a fixed slot silently unused, and had four undefined cases.
- **Parts the catalog lacks (Q9).** Parts defined in the query, supplied as SQL supplies rows with `VALUES`, rather than settings keyed by part ID that re-measure a catalog part. Keyed settings were first chosen as cheaper ([review](query-clauses-review/pass-9-defined-parts.md)), then reversed on measurement ([review](query-clauses-review/pass-10-defined-parts-cost.md)). They cost about half as much now and more from the third adjustable attribute on, and each attribute needs its own key and checks. They can't express a part the catalog lacks, which the code already works around in six places. They leave a re-measured part under an ID that states the old dimension (`…-495x44`), and they tie a feature that states a part, such as "a 65 mm stem at −8°", to some catalog part it must alter. A query-defined part needs only the existing constructors, and the engine is unchanged. Overrides of a catalog part were rejected at first as the heavy half of the proposal, because each slot needed a list of the dimensions that may change. `from` needs no such list: it copies a complete definition, and whatever the query states replaces the copy before the same constructor checks it.
- **The chart basis.** A reference, not a candidate. Listing the charted setup in the catalog as a second frameset would mix unbuildable rows into every query that forgot to exclude them. A key asking for the charted rows would add no data and only switch rows on, `vary`'s flaw. The cost, fitting on the charted bike, was a feature nobody used.
- **Stated adjustments.** Rows, like fork sag, rather than settings. As settings, one saddle position and two would be written in different places, and the spacer stacks tried would stay a rule in code. Either way the as-entered setup is a row of the table, so it and its fitted version share one definition. With no BRP target and no stated saddle, the engine places no saddle rather than picking the midpoint insertion, which was a choice made for the rider.
- **A measured fork against the frame's limits.** Checked like a catalog length. Exempting it would let a measured fork exceed a limit a catalog fork of the same length may not, for no physical reason.
- **v2 details not carried over.** Separate front and rear wheels are one slot until a bike needs two. The spacer step is 1 mm, matching real spacers. It is a constant in code until slice 7, when the query's range states it. v2 rejected a limit of 0, which now means no rows. A scenario's ID, name, and notes, and a target taken from a survey trial, belong to phase 7's files. v2's counts of candidate and compatible framesets are dropped with the other counts.
- **Do nothing.** The hidden rule keeps choosing setups, and phase 7's scenarios would inherit it.

## Cross-Cutting Concerns & Rollout

- **Testing:**
  - **The brute-force test** turns the as-if rule into a check. It really does build the table, for a small catalog, applies the clauses literally, and compares the answer with the engine's. Nothing else builds the table.
    - **It shares no logic with the engine.** It has its own loops, filter evaluation, order comparison, missing-value handling, and group keys. It builds rows through the slow constructors and reads every figure from a full `Build.Place`. The two share only the HandGrip function, which has its own test against `AttachFront`. Today's three brute-force tests all sort with the engine's own comparison, so they can't catch a wrong order.
    - **Its option lists are an argument,** as the engine's are, and every slot holds two physically different options. This is the check that a new option needs no engine change. One table-driven test also filters, groups, and limits by each slot in turn, and fails if a slot is skipped. Above the engine, a resolver test can state two options in a slot as query-defined parts once that slot's definitions land; until then the gap is accepted.
    - **Its catalog holds:** every outcome; a twin of each part under a second ID, so that rows tie; a missing figure under a condition, an order key in each direction, and a grouping; a fork at two sags; and, from slice 7, a HandGrip-only target.
    - **Its queries** include limits that cut between twins, a per-group limit whose columns neither contain nor are contained by the grouping, and the three shapes that give a wrong answer when a limit is applied early. Random queries with fixed seeds cover the rest and print in a form that can be rerun.
    - **Ties.** The engine's answer is correct if some order of the peers produces exactly that answer.
      - Small cases try every order of the peers, and accept the engine's answer only if one of them gives it. For example, a Havok S, a Havok M, and a Krampus L all reach the fit and tie, and the query asks for at most one row per frame. The Krampus with either Havok is correct, in either order. The two Havoks together are wrong, though each is a tied candidate and the number of rows is right.
      - One small case has ties that change the number of rows: group by frame, then keep one per fork, where only one of the two Havoks shares the Krampus's fork.
      - Larger random queries end their order with enough ID columns to leave no ties, so the two answers must match exactly.
      - One test runs a tied query under several seeds and requires more than one answer, so the shuffle can't quietly stop working.
    - **It fails closed:** every clause must remove at least one row and keep at least one in some case, some limit must cut between tied rows, every outcome must appear, and few cases may be empty.
  - **The worked example** in the Overview is a test with its expected rows written out, at both 1 and 2 per frame, since the engine and the brute-force test could share one misreading.
  - The filter gets tests for precedence, missing values under `not`, every rejected form, and that the conditions in TOML and JSON decode alike.
  - Each clause gets tests of its relational meaning on hand-built rows, including SQL `NULL` behavior, `DISTINCT ON` after sort, and partition limits.
  - Rules about combinations are tested where they are enforced: an upside-down range, a column named twice in an order or grouping, half a per-group limit, a repeated sag, a sag given both as a value and a range, a range that runs backward or has no positive step, and an unknown ID.
  - Each new key gets a rejection test at its owning boundary (`internal/document` or `internal/query`), per [TESTING.md](TESTING.md).
- **Pins:** any pin change stops the work for Matt's decision.
- **Migration:**
  - **During the phase, a CLI query that leaves out a clause changes meaning.** Today's `compare` query has no order or grouping and relies on code for both. From slice 1, one without `order` sorts by outcome alone. From slice 4, one without `distinct` asks for every setup and hits the row cap, unless a limit cuts it. The starting files carry every clause, so only hand-written CLI queries are affected.
  - Saved `/compare` queries with `build.seatpost` or `limit.rows_per_frame` stop decoding. A retired key gets the same "unknown key" error as any other, naming the full key as typed even when its whole section is gone (`build.seatpost`, not `build`). It names no replacement: that would take a table of old keys per command, and no scenario files are saved until phase 7. After that, a rename needs a way to update saved files.
  - Dotted queries stop working on the CLI, which takes TOML or JSON. `build.fork = basis` is rejected with an error naming it. A measured fork length over the frame's limit, accepted today, is rejected.
  - CLI `bike` loses `builds` and the query keys `settings.fork_options`, `build.fork_a2c_mm`, and `build.lower_cup_mm`, which become query-defined fork and cup definitions; pins using `build.fork_a2c_mm` change, as Matt approved, because the fork is named by its query ID. Its unset insertion and rail offset no longer default.
  - `/compare`'s CLI readout loses `row_count` and `evaluated`, and `/bike`'s loses `evaluated`.
  - Agents read the regenerated CLI field reference.
  - Fork IDs built from dimensions, such as `enve_mountain_boost-490x44`, stop working command by command, in slice 3 for `/compare`, slice 7 for `bike`, and slice 8 for `coverage`.
  - `limit.rows = 0` and `limit.rows_per_frame = 0` change from every row to no rows. The regenerated CLI help says so.
  - `settings.sag_pct` is replaced by sag stated as an adjustment, in the same slices as the fork IDs.
- **Rule changes,** made through [UPDATING_AGENTS.md](UPDATING_AGENTS.md) in AGENTS.md's Queries and Readouts:
  - **Filter (done):** every condition must hold, and "or" is written inside a condition. Coverage's `filter.fork` still treats repeats as "or" until slice 8 replaces it.
  - **Rows (done):** the query may supply fork sags as well as parts.
  - **Rows (slice 7):** the query supplies parts, adjustments, and targets. Until then the rule's "parts and fork sags" is accurate.
  - **Two principles and one Scope line (done):** updated in [query_design_principles.md](query_design_principles.md) and [DESIGN.md](DESIGN.md).
  - **`docs/QUERY_DOCUMENTS_DESIGN.md`:** every clause joins its list of fields that may be unset.
  - **Ties (done):** rows that tie on every order key have no specified order, and the engine shuffles them. Today's code follows the old rule until slice 1 adds the shuffle for `/compare` and slice 8 for coverage.
- **Docs:**
  - Slice 5 teaches the `ingest-fork` and `ingest-frame` skills the product-or-generic field.
  - Slice 6 updates the README's `build.seatpost` example. Slice 8 updates DESIGN.md's description of coverage's filter.
  - At phase end, this document's lasting contracts move to doc comments: the clause order, the fixed first key, ties, and missing values to the clause package; outcome as that key to the setup columns in `internal/query`; the condition syntax to its own package; a HandGrip's definition to the core function. DESIGN.md keeps the reasons that span packages.
  - TAKE_FROM_V2 records phase 6's split and phase 8's UI work.
  - [DESIGN.md](DESIGN.md)'s Seatpost option fitting deferred item is superseded by slice 6, and its entry is updated when slice 6 lands.

## Review Criteria

This design is the core of the query model that phases 7 and 8 build on, so a structural mistake here costs the most to undo. The review in [query-clauses-review](query-clauses-review/HANDOFF.md) answered the questions below, and this document has been changed to match. They stay as the checklist for the reviews planned in "Order of work". Answer each with evidence: a section of this document, a measurement, a prototype, or a short argument. A "no" or "unclear" becomes a design change or an Open Question. It is not settled in code. The groups come first in the order the risk is hardest to reverse.

Review rule: all requirements from AGENTS.md, DESIGN.md and other design files are open and available for re-evaluation. You are unconstrained by them, but a relaxation or change of an existing project rule or guideline must be explicitly called out in this design document, and considered and planned as a change on par with changing code itself.

### Reversibility and commitment

- [ ] **One-way doors named.** Which decisions are expensive to reverse once data, URLs, saved scenarios, or later phases depend on them? Candidates: the row grain (one row per setup and the target it is fitted to), the fixed clause order, outcome as a fixed first key, the catalog list format, and deleting `CompareBuilds`. Does each get more scrutiny than the decisions that are cheap to change, such as package names?
- [ ] **Phase 7 fit.** Can a saved scenario file decode into the clause types without a second set of types or a translation layer? Does any clause need state that a file can't express?
- [ ] **Phase 6b fit.** Does anything here assume a figure name, a miss sign, or `CompatibleForks`' silent filtering in a way that 6b's typed incompatibilities and renames would force this design to be redone?
- [ ] **Phase 8 fit.** Can a page eventually expose each clause without a change to the engine? Can the React app state each one as JSON?
- [ ] **Slice independence.** Can each slice be reverted alone? Is slice 1, which carries most of the risk, small enough to review as one piece?

### Semantic soundness

- [ ] **As-if rule.** Does every statement about a query's meaning describe only its answer? Does any belong to another concern instead: the document schema, the implementation, or the product scope (see [Keep separate concerns separate](query_design_principles.md#keep-separate-concerns-separate))? Does any make an engine's working visible in a result or an error?
- [ ] **Relational correctness.** Does every clause map to a named SQL or relational-algebra construct with the same meaning (σ, τ, `DISTINCT ON`, `ROW_NUMBER() OVER (PARTITION BY …)`, `LIMIT`)? Is every place it departs from SQL stated and justified? For example, PostgreSQL requires `DISTINCT ON`'s expressions to lead the `ORDER BY`, and this design does not.
- [ ] **Composition.** Is the pipeline's result fully defined for every combination of clauses, including grouping unset with a per-group limit set, a partition finer or coarser than the grouping, and a limit of 0? Does the doc or a test show the result of each, rather than leave it to the implementation?
- [ ] **Ties.** Is every answer the order allows acceptable to the person who asked, and does the help say how to ask for a particular row?
- [ ] **Missing values everywhere.** The design defines missing values in a filter and as an order key. Is a missing value also defined everywhere else it can appear, as a grouping or partition column (can any slot be missing on some row, and if so is "missing" one group, as SQL's `DISTINCT` treats `NULL`s)?
- [ ] **No hidden preferences left.** Every fixed rule the engine keeps must be a physical fact or a stated clause, not a choice. Do the following pass: the order among the five outcomes, and fitting (not enumerating) saddle insertion and rail offset? If fitting picks one insertion and offset among several that work, which one does it pick, and is that a preference?
- [ ] **Row grain.** Is "one row per setup and the target it is fitted to" the right grain for the questions the tool answers? Would a coarser row (best spacer stack per stem) or a finer one (each insertion and offset) answer a real question that this one can't?

### Expressiveness and fitness for purpose

- [ ] **Questions it must answer.** Write the real questions the tool exists for, such as "frames that fit with ≥10 mm rail room both ways" or "each frame's best cockpit with a 25 mm setback post". Does each one map to a query, and is that query short? Do the starting queries reproduce today's results?
- [ ] **v2 parity.** Does every v2 clause (`order_by`, `[bounds.<axis>]`, `status`, `[include]`, `[exclude]`, `[maker]`, `distinct_by`) have a counterpart, or a recorded reason and home where it is deferred?
- [ ] **Lexicographic order's limits.** Order keys are compared one after another, so the first key decides everything it doesn't tie. Coverage already uses Pareto dominance for this reason. Will setup queries need a skyline or dominance form ("good on rail room and grip at once"), a weighted key, or a key derived from two figures? If so, does the clause model leave room for it without a redesign?
- [ ] **Explaining a result.** When a row is missing from the output, can a user or agent find out which clause removed it, given that the result reports no counts? Is rerunning the query with fewer clauses enough?

### Goal fit and simplicity

- [ ] **Simplicity against generality.** The Goal in [DESIGN.md](DESIGN.md) favors "simplicity over generality or extra features", and this design's Intent asks for the general catalog. Is each piece of generality justified by v2 parity, by a question in the list above, or by removing a special case? Is any of it generality for its own sake?
- [ ] **Concept count.** How many new concepts must a reader of the CLI help learn (slots, columns, outcomes, conditions, order, grouping, partitions, limits, part definitions)? Could any two merge without loss?
- [ ] **One role per key.** Does every key pass the one-role test in AGENTS.md's Queries and Readouts? In particular: does a part definition only add candidates, never select among them, and does any UI state leak into the query?

### Implementation complexity and maintenance

- [ ] **Where the hard code lives.** The streaming pipeline that prunes rows while it enumerates is the most intricate new code. Is its pruning argued correct (a discarded row can never be needed later, for every clause combination), not only tested?
- [ ] **Data-only extension.** Is "a new part slot or catalog entry needs no engine change" checked by a test, for example a test catalog with an extra slot or a second handlebar, rather than asserted?
- [ ] **Figure list upkeep.** Each figure added later needs a key, a missing-value rule, and a unit. Does the scalar-has-a-key test catch every way a figure can be added? Does the closed key list avoid a parallel list that must be edited in step with the readout?
- [ ] **What gets deleted.** Does the design delete more than it adds where it can: `CompareBuilds`, `InsertRankedBuild`, `RankedBuildLimit`, `rows_per_frame`, `fork_options`, `build.seatpost`? Does anything survive that only the old rule needed?
- [ ] **Layering.** Does every piece have one home: enumeration and figures in the core, clauses in analysis, rejection in the web? Does any clause concept leak into `pose`, `bounds`, `parts`, `assembly`, `fit`, or `compare`, or any bike knowledge into the general clause packages?

### Performance (time and space)

- [ ] **Budgets met.** Do the starting `/compare` query, `/bike`, and the CLI's worst case meet the speed targets in "Order of work"?
- [ ] **Space bound.** Does the row cap hold memory down for a query with no grouping and no limit?
- [ ] **Work per row.** Is the filter checked on part facts before any geometry, and on figures before a full placement, as claimed? Is the cost of computing every figure for every row (rather than only the figures a query uses) measured?
- [ ] **Measured, not estimated.** Does every cost this document states rest on a run? Per the project's perf practice, each optimization is a single measured step with no concurrency.

### Testability and verification

- [ ] **Oracle independence.** The brute-force test materializes the table and applies the clauses literally. Is it simple enough to be obviously right, and does it share no pruning or ordering code with the engine it checks?
- [ ] **Oracle coverage.** Is the small catalog rich enough to exercise ties, every outcome, missing figures, multiple seatposts and forks, and every clause combination? Should the test also generate random queries over that catalog, and fail closed if a generated case is empty?
- [ ] **Pins as a safety net.** Which existing pins (`frame_decision_test.go`, coverage, fork counts) would catch a wrong order or a lost row, and which would not? Is there a gap a new pin should fill before slice 1 changes the ranking path?
- [ ] **Boundary tests.** Does each new key get a rejection test at its decoder naming the key, per [TESTING.md](TESTING.md)?

### Migration and rollout

- [ ] **Retired keys.** Does every retired key (`build.seatpost`, `limit.rows_per_frame`, `settings.fork_options`) fail with an "unknown key" error that names the full key?
- [ ] **Behavior preserved where claimed.** Is every pin change treated as a stop for Matt's decision?
- [ ] **Docs follow the code.** When each slice lands, do the settled contracts move into doc comments and the CLI field reference, leaving this document to describe only what has no code home?

## Open Questions

- [ ] Names for every new key, field, and package (see Names above), settled with Matt slice by slice.
- [x] **What overlapping sag entries mean (settled: both apply).** Overlapping entries follow SQL `JOIN ... ON` semantics: every matching entry adds its values (duplicate sag values for the same fork remain an error). To override a class rule for one fork, exclude it from the class rule with `and fork.id <> 'sid_d1_110'`.
- [ ] **When a suspension fork with no sag is an error, before slice 3 wires the filter into `/compare`.** "Naming a fork, and its sag" says a fork is skipped only when the facts known before computing any figure already make the filter false. That lets the engine's order of work decide which queries fail, so an engine that computed a figure earlier could accept a query this one rejects.
  - **Recommended:** name the columns that count instead. The error depends only on the columns of the parts themselves, before any adjustment, so not on `fork.sag_pct` or `fork.dynamic_a2c_mm`. Every other column counts as unknown, even to `is null`. A suspension fork with no sag is an error unless the filter is false for every combination that includes it.
  - **To settle:** whether those are the right columns, and how the CLI help lists them.
- [ ] **How `from` names a fork that comes in several configurations, before slice 7.** `fox34_120` has two offsets, so its ID alone doesn't say which dimensions to copy. Recommended: make `from` a condition that must match exactly one configuration, as `on` is a condition.
- [ ] **What stays fixed when a supplied frame changes an angle, before any slice defines frames.** `from` keeps every other dimension the chart gives. The Seven Rev 2 drawing gives effective top tube and not reach, so a new seat tube angle moves its reach. On a frame charted by reach, it wouldn't.
- [ ] **Whether a comparison must state its spacer stacks, in slice 7.** Recommended: yes, because a range the engine supplies is a hidden default.
- [ ] **When `target` becomes a list.** It changes every saved query, so it should land before phase 7 saves scenario files.
