# How a Query Filters Setups: Final Synthesis and Decisions

Written 2026-12-15 under [PRINCIPLES.md](PRINCIPLES.md). This document stands alone. It covers the question, every design considered, the evidence, a recommendation, how that recommendation grows, and what Matt decided. The four reports it draws on are listed under [References](#references).

All names are provisional. **Measured** means I ran it on the real catalog with temporary Go tests, since deleted. Anything unmarked is judgment.

## The short version

- **Build now:** a filter written as a list of conditions. Each condition uses the syntax of a SQL `WHERE` clause, and all of them must hold.
- **Leave out for now:** arithmetic, functions, and questions that compare one setup with another.
- **Why that is safe:** adding power later does not disturb queries written today. I grew a prototype from comparisons to arithmetic to functions. All 20 test conditions were read exactly the same at each step, and arithmetic added 43 lines (measured).
- **Where the real corners are:** not in how much the language can do, but in what today's queries mean. Missing values, column names, part IDs, and what a list means are hard to change once queries are saved. Those deserve your attention more than arithmetic does.

```toml
filter = [
  "status = 'reached'",
  "fork.kind = 'rigid' or fork.model = 'sid_d1_110'",
  "stem.length_mm between 60 and 90",
]
order = ["grip_r", "spacers_mm"]
```

## The question

A query runs against an imaginary table with one row per possible bike setup: one compatible part for every slot (frame, size, fork, seatpost, stem, and so on), plus a spacer stack. Each row also has computed figures, such as whether it reaches the fit, its trail, and how much saddle room is left. A query filters that table, orders it, keeps the best rows per group, and limits the result. The engine may compute the answer any way it likes, as long as it matches.

**This document settles the filter.** The question began as "what may a fork filter name?" and widened to how a query says which setups it wants, for any part or figure.

**The design under review had three separate answers:** include and exclude lists of part IDs, minimum and maximum cutoffs on figures, and a filter on the outcome. None could say "a rigid fork" or "110 mm of travel", and none could mix a part and a figure in one choice.

**Who writes these queries.** You use web pages. Agents use the command line, with TOML files or URL queries. Saved scenario files come in phase 7.

## What people want to ask

These come from your own notes where marked, and otherwise from the reports' surveys.

**About one setup at a time. This is the filter's job.**

- **A plain list of requirements.** "Reaches the fit, 60 to 90 mm stem, at most 20 mm of spacers, 5 mm of rail room each way." Most queries look like this.
- **Several independent choices.** "Krampus XL or 926f S 63cm, with a rigid fork or my SID at 110." This is where your [frame decision](../FRAME_DECISION.md) left off.
- **Everything except a combination.** "On the Sklar PBJ, nothing over 110 mm of travel." This is [your ruling](../compare-fork-options.md).
- **A limit that depends on the part.** "At least 85 mm of trail with a rigid fork, or 90 mm with my SID."
- **One figure against another.** "More saddle room behind than ahead." You made this comparison at every sag for the Krampus.

**About something else. No filter can answer these, in any design.**

- **Closest to a value.** "The setup nearest 100 mm of trail on each frame." That is ordering.
- **Several setups together.** "Sizes that work with both a rigid fork and a SID." That was a gate in your frame decision. A row has one fork, so this compares rows.
- **Every one of several conditions.** "Works at every sag from 15% to 25%." A query can list those sags and get a row for each, but checking that all of them work compares rows.

## What is already settled

All four reports reached these, or none disputes them:

- **One filter over one list of columns.** Part attributes and computed figures are filtered the same way.
- **Forks get no special rules.** `fork.model` names a catalog entry, and `fork.kind`, `fork.travel_mm`, and `fork.offset_mm` are separate columns. Every slot works the same way.
- **Facts about two parts are columns too,** such as "this frame is sold with this fork". They wait for the sales survey.
- **Where a part comes from is a column:** a real product, a generic stand-in, or defined by the query.
- **A misspelled ID, category, or column is an error.** A number that matches nothing gives an empty result.
- **The app does not embed a SQL engine.** It would add a large dependency, and the app would still have to generate the setups, check the inputs, and format the output.

## The designs considered

### 1. A fixed set of conditions per column

Each column takes accepted values or a minimum and maximum, and everything must hold. This is roughly what v2 had.

- **For:** the simplest to build and to put in a form.
- **Against:** it can't say "or" across columns, so most of the interesting questions above need several queries merged by hand.
- **Verdict:** too weak.

### 2. Named sets of parts

A query defines sets such as "short-travel forks" and selects from them.

- **For:** good for a list you reuse, such as "parts I own".
- **Against:** it covers parts but not figures, and each set still needs conditions to define it.
- **Verdict:** a possible convenience later, not the foundation.

### 3. Condition groups

This was Fable's original proposal. It is design 1 plus labeled groups: a row must match at least one `any_of` group and no `none_of` group.

```toml
[filter.any_of.krampus_rigid]
frame.id = "surly-krampus"
size.name = "XL"
fork.kind = "rigid"
[filter.any_of.krampus_sid]
frame.id = "surly-krampus"
size.name = "XL"
fork.model = "sid_d1_110"
# ...and two more groups for the 926f
```

- **For:** readable URLs, errors at an exact key, no parser to own, and easy to build from form controls.
- **Against:**
  - Independent choices multiply. The shortlist question takes four groups and 16 lines, against 2 lines as conditions (measured).
  - There is a shorter way using exclusions, but it must list every unwanted part, so a newly cataloged fork slips through.
  - It can't compare two columns.
  - `--help` and `--example` crash on this shape today, so it also needs codec work (measured).
- **Verdict:** workable, but the weakest base to grow from. Adding expressions later would leave two public ways to write a filter.

### 4. One expression

This was Codex's original proposal: a single string with `and`, `or`, `not`, and parentheses.

- **For:** says everything in the list above, and reads like SQL.
- **Against:** "Rigid or my SID, and it must reach the fit" needs parentheses. Without them the query still runs, and returns 389 rows instead of 61 (measured).
- **Verdict:** the right power, with one avoidable trap.

### 5. A list of conditions (recommended)

The same expressions, one per line, all of which must hold.

```toml
filter = [
  # The two finalists from the frame decision
  "(frame.id = 'surly-krampus' and size.name = 'XL') or (frame.id = 'seven-expedition-926f' and size.name = 'S 63cm')",
  "fork.kind = 'rigid' or fork.model = 'sid_d1_110'",
]
```

- **For:**
  - It can say exactly what one expression can. A single string also works, because the codec already reads one value as a one-item list (measured).
  - Simple queries stay a plain list of facts.
  - Adding a line can only narrow the result. It can't change what another line means.
  - Each line can carry a comment, and an error can name the line.
- **Against:**
  - The app owns a small parser.
  - Encoded URLs are harder to read.
  - Repeating `filter` in a URL means "and", where repeated keys mean "or" today.
- **Verdict:** recommended.

### 6. A list of conditions with arithmetic

This was the second opinion's proposal: design 5 plus adding, subtracting, and multiplying by a number.

- **For:** "within 0.2° of equal saddle room" and "rear center at least 38% of wheelbase" need no new Go code.
- **Against:** more to specify, explain, and support before any recorded question needs it.
- **Verdict:** a sound next step, and design 5 can become it at any time. See the next section.

## Arithmetic now, or later?

This is the one real difference between the last two designs. Both are defensible.

**The case for now.** Once you can ask "which is bigger?", the next question is often "by how much?" The second opinion's example was nearly equal saddle room, where fixed limits fail: requiring at least 0.5° each way matched on one seatpost but let in 20 extra setups on another. I confirmed both results.

**The case for later is stronger, for three reasons:**

- **Waiting costs almost nothing.** The second opinion says this too, provided the parser treats both sides of a comparison as values from the start. I built it that way. Arithmetic took 43 more lines on a base of 315, functions took another 15, and no existing condition changed meaning (measured). Those counts leave out help text and tests.
- **Ordering already answers its main example.** The design plans a "smaller of the two directions" column for rail room. Give saddle room the same column and sort by it. On all five seatposts, the setups at the top were exactly the nearly equal ones (measured). The reason is physical: the rails fix the total room, so the most room on the tighter side is also the most even split.
- **You can add features but not take them back.** Once a saved query uses something, it has to keep working.

**Build it when** a real question needs a calculation that no sensible column covers. A fact worth reporting or sorting by should still be a named column. Arithmetic is for one-off comparisons.

## What could paint us into a corner

Adding new kinds of query is safe as long as today's filter rejects whatever it doesn't understand. Text that is an error now can be given a meaning later without changing any working query.

Changing what a working query means is the danger. **There is a natural deadline: phase 7, when scenario files start being saved.** Until then, the starting queries and your bookmarks are about all that would need updating.

**Hard to change after phase 7:**

- **Whether a filter is a list of conditions or groups.**
- **What happens when a value is missing.**
- **Column names, units, and which direction is positive.** These are settled slice by slice, as planned.
- **How a part is named.** Fork IDs are not stable today, so they go away; see decision 6.
- **The form of `order` and grouping.** They should use the same columns as the filter.

**Easy to add at any time:**

- **Arithmetic and functions.** Tested above.
- **Ordering by a calculation,** such as `"abs(trail_mm - 100)"`. The same parser handled it and found the closest setup on each frame (measured).
- **Questions about several setups together.** This would be a new key beside `filter` that reuses the same conditions. A prototype correctly found that the Krampus XL is the only size that reaches the fit with both a rigid fork and your SID at 110 (measured). One possible shape:

```toml
keep_groups.by = ["frame.id", "size.name"]
keep_groups.with = ["fork.kind = 'rigid'", "fork.model = 'sid_d1_110'"]
```

- **Named lists of parts,** such as `fork.model in my_forks`. That is an error today, so the spelling is free.
- **A real SQL engine.** The conditions are already close to valid SQL, so even that exit stays open.

**Four rules keep it that way:**

1. Reject anything not yet supported, with a clear error.
2. Where the filter accepts SQL syntax, give it SQL's meaning.
3. Only compare columns that measure the same kind of thing. A stem angle and a chart angle are both in degrees, but comparing them is an error.
4. Build the parser around values, so that a calculation can later go wherever a column goes now.

## The recommended filter

**Meaning.** A setup is kept when every condition is true. With no filter, every setup is kept.

**A condition can use:**

- `=`, `<>` (or `!=`), `<`, `<=`, `>`, `>=`
- `in (…)`, `not in (…)`, `between … and …`, `is null`, `is not null`
- `and`, `or`, `not`, and parentheses
- a column against a value, or against another column of the same kind
- a yes-or-no column on its own, such as `frame.listed_fork`

Text goes in single quotes, as in SQL. This also keeps TOML clean, since double quotes would be written as `\"`. Keywords ignore case.

**Missing values follow SQL.** A comparison with a missing value is neither true nor false, so the setup is dropped, even under `not`. To keep such setups, say so with `is null`. This should rarely come up: of 22 columns I built, two had gaps. They are the maker's published insertion limit, and the saddle angle miss when the target height can't be reached.

**A rigid fork has 0 mm of travel, not a missing value.** The code already treats it that way, and it matters. Take the PBJ rule with a 100 mm cap, `not (frame.id = 'sklar-pbj' and fork.travel_mm > 100)`. If rigid travel were missing, it would silently drop all 20 of the PBJ's rigid rows. At 0 mm it keeps them (measured).

**A figure the query can't have is an error.** Asking for hand miss without giving a hand target is rejected before anything runs.

**Filtering happens before choosing winners.** "Reaches the fit with at most 10 mm of spacers" matches 77 frame, size, and fork combinations. Filtering only today's winning cockpits would find 54 (measured). The build needs a test for this.

**Which forks need a sag value.** Only those the filter could still let through. The resolver checks the filter before any figures are computed, treating them as "not known yet", which is different from "missing". If the answer is already no, that fork needs no sag. The shortlist query would ask for one fork's sag, where `/compare` asks for twelve today.

**A fork can have several sags.** Each one gets its own row, so one query can compare a fork at 15% and 20%, or use a different sag on each frame:

```toml
settings.sag_pct.sid_d1_110 = [15, 20]   # this key may move; see decision 6
filter = [
  "fork.model = 'sid_d1_110'",
  "(frame.id = 'surly-krampus' and fork.sag_pct = 15) or (frame.id = 'seven-expedition-926f' and fork.sag_pct = 20)",
]
```

Grouping needs care. Keeping the best row per frame, size, and fork would quietly pick whichever sag looks best, so the starting query groups by `fork.sag_pct` too.

**Order and grouping use the same columns.** An order entry is a column, with `desc` for largest first. That leaves room for calculations later.

**A build names its parts directly.** `bikegeo bike` describes one build, so it takes one part per slot, such as `build.fork = "sid_d1_110"`, and no `filter`. This is shorthand for a query with the condition `fork.model = 'sid_d1_110'`, and likewise for each named part. A fork with several configurations needs one more column, such as its offset, to get down to one. The only addition is that exactly one combination must match, so none or several is an error.

## How each user experiences it

### Agents

Four small-model agents each answered the same eleven questions from a short manual, with no feedback. Two used condition groups and two used the list of conditions.

- **List of conditions:** 22 of 22 right.
- **Condition groups:** 17 of 22 right. In all five misses the agent said the question couldn't be written.
  - Two really couldn't be: they compared two columns.
  - Three could have been, using an exclusion to make a strict limit, but the agents didn't find it.
- **Neither form produced a wrong answer that looked right.**

This is a small test: two agents per form, on questions I wrote. It had one job, which was to check the worry that agents would fumble a SQL-like syntax, and it showed no sign of that. **The choice of conditions over groups doesn't rest on it.** That choice rests on what groups can't say, how independent choices multiply, and which form is easier to grow.

**Slice 3 ends with a different check: does our `--help` work?** Fresh agents write queries from the real help text and error messages, which don't exist yet. Its purpose is to find wording to fix, not to reopen the choice of syntax. The failure to watch for is a query that runs and quietly returns the wrong shortlist, for example because an agent took repeated `filter` values to mean "or".

**What agents need from `--help`:**

- every column, with its type, unit, allowed values, and whether it can be missing
- one complete TOML example with two independent choices
- a plain statement that repeated `filter` values must all hold

Errors should point to the spot and suggest a fix: `filter[2] at character 1: unknown column "fork.travle_mm"; did you mean fork.travel_mm?`

**On the command line,** TOML is the better default. A URL query works too, and conditions can be typed without encoding, except that a `+` in a stem ID must be written `%2B`, as today.

### Web pages

**Pages can offer ordinary controls and still show every filter.** A menu option or text box can carry a whole condition. Checkbox groups and minimum and maximum boxes need a small translation on the server, which then redirects to a clean URL.

```text
Fork      [x] rigid  [ ] suspension
Stem      60 to 90 mm
Spacers   at most 20 mm

Other conditions
  saddle_room_back_deg > saddle_room_forward_deg    [remove]
  [ add a condition                              ]
```

- **Opening an agent's link works.** Conditions that match a control fill it in. The rest appear as editable text, so nothing is hidden or refused.
- **It took about 65 lines** in both directions, and eleven filters made the round trip with the same results (measured). I tested the translation, not a finished page.
- **No JavaScript is needed.** Today's pages have none. Dropping the rule would buy polish, such as completing column names as you type, but it would not change this choice.
- **This waits for phase 8.** Until then, pages reject filters their forms can't produce.

### Costs to accept

- **A parser to maintain.** I expect 500 to 700 finished lines before tests.
- **Noisier URLs.** `filter=fork.kind+%3D+%27rigid%27` is harder to read than `filter.fork.kind=rigid`.
- **Later error checking.** A condition is plain text until the app parses it, so Go tests can't rely on the compiler to catch a misspelled column.
- **More language than the Goal's "simplicity over generality" would choose alone.** In return, it replaces three separate filter mechanisms. It displaces nothing on the roadmap.

## Decisions for Matt

All nine are settled. Each entry gives the decision first, then the original recommendation and reasons.

1. **Should a filter be a list of SQL-style conditions?**
   - **Decided 2026-12-15: yes.**
   - Recommend yes.
   - The alternative is condition groups: cleaner URLs and no parser, but weaker at independent choices and harder to grow.
   - Hard to change after phase 7.
2. **Should arithmetic wait?**
   - **Decided 2026-12-15: yes, it waits, and the first version must be built so it slots in easily.** The parser treats each side of a comparison as a value, not as "a column, then a literal". Arithmetic gets a clear error until it is supported.
   - Recommend yes, with the parser built to accept it.
   - Adding it now is also safe. It costs more to specify and support before a question needs it.
   - Easy to change at any time.
3. **Should missing values follow SQL, with rigid travel as 0 mm?**
   - **Decided 2026-12-15: SQL's rule.** Rigid travel stays 0 mm, as the code has it.
   - Recommend yes to both.
   - The alternative keeps a setup when an exclusion meets a missing value. That reads naturally, but `not (x > 5)` would then differ from `x <= 5`.
   - Hard to change after phase 7.
4. **Should `order` and grouping use the same columns, written like `"trail_mm desc"`?**
   - **Decided 2026-12-15: yes.** The per-group limit names its groups the same way.
   - Recommend yes. Grouping by `["frame.id", "fork.kind"]` then gives the best rigid and best suspension build per frame.
   - One caution: grouping by `size.name` alone would pool every maker's "L". One size of one frame is `["frame.id", "size.name"]`.
   - **This one comes first in the build,** because slice 1 writes today's order into the starting query.
5. **Should `bikegeo bike` name its parts directly, with no filter?**
   - **Decided 2026-12-15: yes, as shorthand.** Naming parts directly means a query with one equality condition per named part, plus the expectation that exactly one combination matches. How the app computes it is an implementation detail.
   - Recommend yes. It is shorter and clearer for a single build.
   - Easy to extend later.
6. **How should a query name a fork, and where does sag belong?** (This began as "should fork IDs be made permanent?")
   - **Decided 2026-12-15: drop the built fork IDs.** `fork.model` names a catalog entry. Its configurations are separate rows, told apart by columns such as `fork.offset_mm` and `fork.static_a2c_mm`. The catalog lists which values go together, so naming either one picks an ENVE axle position.
   - **The catalog may split one physical fork into several entries** when that is simpler, as it does for SID travel. A column for the shared chassis can be added later.
   - **Sag is part of the row.** The query supplies one or more sags per fork entry, and the app makes a row for each. `fork.sag_pct` reports it, and can be filtered, sorted, and grouped like any column. Several sags per fork work from the first version.
   - **Why not permanent IDs:** they would have locked in names that mix up which fork it is with how it is set up. Today, adding a second offset to a fork renames the first one.
   - Still open: the key that supplies sag. It adds rows, so it probably doesn't belong under `settings`.
7. **Should saddle room get a "smaller of the two directions" column?**
   - **Decided 2026-12-15: yes.** The column's name is still open.
   - Recommend yes. It answers "most evenly placed saddle" without arithmetic.
8. **Should the pages keep working without JavaScript?**
   - **Decided 2026-12-15: yes.**
   - Recommend yes. Nothing here needs it.
9. **Should "sizes that work with both forks" be recorded as the next query feature?**
   - **Adopted 2026-12-15 as recommended, without a separate discussion.** It only records future work.
   - Recommend yes, under Deferred Follow-Ups in [DESIGN.md](../DESIGN.md). Your frame decision already needed it, so I would build it before arithmetic.

## What gets built, in order

This follows the decisions above. Slices refer to [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md).

- **First, update the design.** It currently says "no query language" and describes the three separate filters. The AGENTS.md rule that repeated keys mean "or" also changes for `filter`, through [UPDATING_AGENTS.md](../UPDATING_AGENTS.md).
- **Slice 0: faster hand-position calculation.** Unchanged, and none of these decisions blocks it.
- **Slice 1: one pipeline for `/compare`.** Also starts the shared column list, with just the columns today's order needs.
- **Slice 2: `/bike`'s list on the same pipeline.** Unchanged.
- **Slice 3: figures and the filter,** in two steps.
  - First, the full set of figure columns.
  - Then the filter: parser, errors, `--help`, the rule for which forks need a sag, and several sags per fork. The codec already reads such lists from TOML and URLs, but crashes when writing them for `--example`, so that needs fixing (measured). It ends with the filter-before-winners test, a check that agents can write correct queries from `--help`, and an architecture review.
- **Slice 4: grouping and limits,** by column.
- **Slice 5: catalog lists.** Also records where each part comes from.
- **Slice 6: every slot.** Each slot adds its columns. The filter itself doesn't change.
- **New slice after 6: coverage.** `bikegeo coverage` switches to the same conditions, with its own shorter column list, since it has no stem or spacers. Its old fork words fail with an error naming the replacement.
- **Slice 7: single builds and query-defined parts.** `bikegeo bike` takes part names.
- **Phase 8: the page controls** shown above.

**Left alone for now:** the catalog's curated rules about which forks a frame offers, and the "sold with" and "supported by the maker" columns. The filter works the same whatever you decide about them.

## Corrections to the earlier reports

- **Sag.** The first synthesis treated a figure not yet computed as if it were missing. That could skip a fork that belongs in the answer: with `brp_angle_miss_size_deg is not null`, it wrongly lost 10 rows. The second opinion caught this, and the rule above fixes it (measured).
- **Saddle room.** The first synthesis compared room along the rails. Your notes compare movement about the bottom bracket at a fixed saddle height. The second opinion found that the two agree on which side has more room for all 77 combinations that reach the fit, but they are different figures. This document uses the second.
- **Agents' misses.** The first synthesis said all five misses were impossible with groups. Three were possible.
- **Codec.** The original Fable report said condition groups need no codec change. They do.

## What is still unproven

- **How often you will want independent choices.** If almost never, condition groups would serve nearly as well.
- **The page in a browser,** and how it feels to edit a condition as text.
- **Agents on harder or vaguer questions.** I don't expect this to change the choice of syntax. If you think it could, test it before slice 3 builds the parser, not after.
- **The filter running over every stem and spacer combination.** My tests used the best cockpit for each frame, size, and fork. Checking conditions is cheap (3 million took 72 ms in an earlier prototype), but the full engine hasn't been built.

## References

You don't need these to make the decisions. They hold the detail.

- [The prompt](pass-11-prompt.md) given to both original reviewers.
- [Fable's report](pass-11-part-selection.md): use cases by slot, and condition groups.
- [Codex's report](pass-11-part-selection-codex.md): the single expression, sag, and fork-scope evidence.
- [First synthesis](pass-11-synthesis.md): the list of conditions, the agent trial, and the web form.
- [Second opinion](pass-11-second-opinion.md): the case for arithmetic, and several corrections.
- [HANDOFF.md](HANDOFF.md): decisions already made about the wider query design. This document answers its open question 10.
