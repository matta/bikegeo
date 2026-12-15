# Second opinion on Pass 11

**Keep the list of conditions in the [synthesis](pass-11-synthesis.md). Give each condition the full Boolean grammar from day one.** Anything [Codex's single expression](pass-11-part-selection-codex.md#expression-and-result-rules) can say fits in one list item. To narrow the results, an agent can append a condition and leave every existing choice alone.

**I'd allow a little more arithmetic from the start.** Let people add and subtract like quantities and multiply them by a constant. “More room behind than ahead” and “within 0.2° of equal room” ought to be equally ordinary requests. I'd leave general functions, arbitrary SQL and comparisons across rows out of the first filter.

**For agents, expressions won on completed work.** The trial leaves open which form agents write more reliably when both offer a direct spelling. The strongest case for expressions is how often the natural wording of a question translates directly.

This is a design judgment under [PRINCIPLES.md](PRINCIPLES.md). The measurements below use the Go app at `4dccb7d1`. The examples use proposed names.

## What a rider might want to know

Start with the rows the rider wants back. Each row represents one compatible setup, with its parts, adjustments and calculated figures. Several quite different requests sound like “find me the right parts.”

- **Choose alternatives independently.** Keep either of two frame and size pairs, accept a rigid fork or the 110 mm SID, and allow either the existing bar or a replacement with at most 10 mm of spacers. A new rigid fork should qualify without editing the scenario. A new size on the same frame shouldn't.
- **Compare measurements within one setup.** Find a fit with room to move the saddle both ways, then tighten the request to nearly equal room. With a larger catalog, ask whether the stem is within 10 mm of the designer's suggested length for that size, or whether the headset cover, spacers and stem clamp together fit a stated stack budget.
- **Decide what missing evidence means.** Exclude a known fork model but keep local forks with no model, or require a documented insertion limit. One question deliberately accepts missing evidence. The other rejects it.
- **Choose among survivors.** For each frame, show the setup closest to 100 mm of trail. A band around 100 mm can reject distant results. It cannot choose the nearest one.
- **Find interchangeable setups.** Can I switch between rigid and suspension forks on the same frame size? Can I do it while keeping the same stem and bar? The second question changes which parts must be shared across two rows.
- **Change the experiment.** Which builds still work at every sag from 15% to 25%? A filter can inspect only the sag values the experiment actually tried.

The first three ask a question of one row. The others need ordering, a test over several rows, or more rows to begin with. A richer expression inside `filter` buys only the first kind of power.

## What Fable's agent evidence establishes

[The original Fable report](pass-11-part-selection.md#4-comparison) favored structured groups. The field names and types come from the document schema, and Fable expected agents familiar with SQL to guess unsupported spellings. Its prototype rejected `==` and `between`. That was a plausible concern about the parser. The report gave no comparative agent error rate.

[The synthesis ran a useful trial](pass-11-synthesis.md#how-agents-did). Four Haiku agents got similarly sized manuals and no feedback. Two agents per form each answered the same eleven questions.

- **The agents answered 22 of 22 correctly with expressions and 17 of 22 with groups.** The synthesis reports no plausible-looking wrong answer with either form. All five group misses were explicit statements that the form couldn't express the request.
- **Two misses concerned comparing columns.** Groups have no such operation. Recognizing that limitation is good agent behavior. The user still lacks an answer.
- **The other three were attributed to strict bounds.** Fable's group fields have inclusive endpoints. But a global strict bound can sometimes be written exactly with an exclusion. The distinction matters for assessing how hard the form is to use.

### A strict bound an agent might miss

Suppose the rider wants a BRP angle miss **smaller than half a degree**, dropping rows where the target BRP height is unreachable. The miss size is nonnegative, zero on a hit and absent when the height is unreachable, as the [figure rules](../QUERY_CLAUSES_DESIGN.md#the-figure-list-order-and-cutoff-keys) specify.

The expression is `brp_angle_miss_size_deg < 0.5`. Here are the equivalent filter fields under [Fable's rules](pass-11-part-selection.md#meaning).

```toml
filter.brp_angle_miss_size_deg.min = 0
filter.none_of.too_far.brp_angle_miss_size_deg.min = 0.5
```

```text
filter.brp_angle_miss_size_deg.min=0&filter.none_of.too_far.brp_angle_miss_size_deg.min=0.5
```

The first line requires a present value. The second removes everything at or above the boundary. **I checked both tests against the same 902 frame, size and fork combinations.** Both kept the same 189. The exclusion alone would also have kept all 494 missing values. I checked exactly 0.5° separately. This works for a global bound. An exclusion that should apply inside only one alternative can wrongly remove rows admitted by another.

The report doesn't include the exact prompts, manuals, responses or per-answer grading. Three misses across two agents must span at least two questions if each answer was scored once. We can't tell which exclusions were available to them. I'd leave the score alone and treat both “these were impossible” and “adding strict limits would raise it to 20/22” as unverified. A query can also match the right rows in today's catalog while getting the exact boundary wrong.

### How much weight to give the result

**The trial eases Fable's concern about SQL guesses. It doesn't settle it.** The 22 attempts per form came from just two writers tackling eleven questions apiece. The report gives no time or repair costs. It didn't compare one string against a list, or the synthesis against a grammar with arithmetic. Accepting `between` addresses one of Fable's examples. The other, `==`, still earns an error.

For agents I'd make three things part of the design.

- Give `--help` a compact, command-specific vocabulary with units, ID domains, missing cases and prerequisites. Show one complete TOML example with two independent alternatives. Say explicitly that repeated `filter` values **all** have to hold. Show the accepted spelling and location in each error.
- Default agent examples to TOML. Show how to append a restriction and how to widen one existing alternative. Appending another fork equality to an existing fork equality asks for both on the same bike. It can succeed with an empty result. URL examples should come from the encoder, especially for `+` in stem IDs or arithmetic.
- Compare fresh agents on the same unfamiliar questions with actual CLI help. Score correct row identities on the first attempt, separating shared tasks from tasks only one grammar can express. Count refusals, rejections and accepted wrong answers separately, then allow one diagnostic and score recovery. Include edits and both transports. Replay answers on a catalog with a new rigid fork, a repeated size label, an absent value and an exact boundary. **An accepted query that silently changes the shortlist is the failure I'd weigh most.**

## What simpler syntax buys and loses

**One string and a list select exactly the same rows.** Wrap each list item in parentheses and join them with `and`. This preserves the treatment of missing values too. The first complete query below took 548 bytes as an encoded list and 545 as a single condition, excluding the question mark. A single string avoids teaching what repetition means. The list protects an appended restriction from accidentally applying only to the last branch of an `or`. Precedence mistakes inside one item remain possible.

**Groups simplify forms and complicate independent choices.** A menu can submit a plain ID, and a misspelled field has a natural error location. But the frame, fork and bar example above has eight positive combinations. Exclusions can shorten some cases. The agent has to discover the rewrite, handle missing values and preserve the meaning when the catalog changes. Three independent conditions express the choices directly. I'd decline Fable's groups even with strict limits added.

**A comparison-only grammar simplifies the implementation.** Every comparison starts with a known column. That tells the parser what a literal means, which other columns can be compared, and when to ask for a target. The cost to a user appears the moment the question changes from “which is bigger?” to “by how much?”

### A case where the difference changes the shortlist

Using the [starting dynamic targets and seatpost](../../data/start_compare.toml), keep setups that reach with a rigid fork or the 110 mm SID at 15% sag. Keep one representative per frame, size and fork. Any reaching cockpit will do. They all share the same saddle range for that combination.

The [Krampus investigation](../FRAME_DECISION.md#3-consider-surly-krampus) measures how far BRP can move **at fixed BRP height**. Its [test](../../internal/query/frame_decision_test.go) uses the ends of the [reachable arc](../../internal/assembly/brp_circle.go). The synthesis substitutes travel at the rail clamp. Those answer different physical questions, even though the two tests for which direction has more room agreed on all 77 reaching combinations with the starting post. Below, each saddle room is a positive magnitude or zero, measured in degrees about BB. Neither says the hands can follow the saddle throughout the range.

**The synthesis can ask which setups leave more room behind than ahead.** Of the 61 reaching combinations in this fork selection, 40 qualify.

```toml
filter = [
  "seatpost.id = 'redshift_shockstop_pro'",
  "fork.kind = 'rigid' or fork.id = 'sid_d1_110'",
  "status = 'reached'",
  "saddle_room_back_deg > saddle_room_forward_deg",
]
distinct = ["frame.id", "size.name", "fork.id"]
target.hands = "coupled"
target.brp = { x_mm = -216.3, y_mm = 722.4 }
target.grip = { x_mm = 453.8, y_mm = 743 }
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
settings.sag_pct.sid_d1_110 = 15
```

```text
?distinct=frame.id&distinct=size.name&distinct=fork.id&filter=seatpost.id+%3D+%27redshift_shockstop_pro%27&filter=fork.kind+%3D+%27rigid%27+or+fork.id+%3D+%27sid_d1_110%27&filter=status+%3D+%27reached%27&filter=saddle_room_back_deg+%3E+saddle_room_forward_deg&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0&settings.sag_pct.sid_d1_110=15&target.brp.x_mm=-216.3&target.brp.y_mm=722.4&target.grip.x_mm=453.8&target.grip.y_mm=743&target.hands=coupled
```

**Now ask for nearly equal room in either direction.** I chose 0.2° as an illustrative maximum difference. Eleven combinations qualify, including the Krampus XL with the SID. It has 0.57° behind and 0.62° ahead, so the first query misses it.

```toml
filter = [
  "seatpost.id = 'redshift_shockstop_pro'",
  "fork.kind = 'rigid' or fork.id = 'sid_d1_110'",
  "status = 'reached'",
  "saddle_room_back_deg - saddle_room_forward_deg between -0.2 and 0.2",
]
distinct = ["frame.id", "size.name", "fork.id"]
target.hands = "coupled"
target.brp = { x_mm = -216.3, y_mm = 722.4 }
target.grip = { x_mm = 453.8, y_mm = 743 }
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
settings.sag_pct.sid_d1_110 = 15
```

```text
?distinct=frame.id&distinct=size.name&distinct=fork.id&filter=seatpost.id+%3D+%27redshift_shockstop_pro%27&filter=fork.kind+%3D+%27rigid%27+or+fork.id+%3D+%27sid_d1_110%27&filter=status+%3D+%27reached%27&filter=saddle_room_back_deg+-+saddle_room_forward_deg+between+-0.2+and+0.2&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0&settings.sag_pct.sid_d1_110=15&target.brp.x_mm=-216.3&target.brp.y_mm=722.4&target.grip.x_mm=453.8&target.grip.y_mm=743&target.hands=coupled
```

Without subtraction, the agent has three options.

- **Approximate with fixed thresholds.** Requiring at least 0.5° each way gave exactly the same eleven on the starting post. Switch only the post to [`setback_15`](../../data/seatposts.toml) and the shortcut admits **20 extra combinations**. Thirteen are balanced and 33 clear both minimums. The Krampus XL with the SID clears both with 0.91° and 0.57°, a difference of 0.34°. Increasing room on one side can break balance while still clearing both minimums.
- **Add a column in Go.** [Fable favors named quantities](pass-11-part-selection.md#out-of-bounds-and-why) that can also be reported and sorted. I agree for a physical fact such as the reachable arc, which depends on insertion as well as rail limits. A rider's temporary comparison of two published measurements should be possible without a Go change.
- **Filter the output elsewhere.** This works here if all 61 combinations come back. It fails once a discarded row might matter. I tried keeping one representative per frame in [today's order](../../internal/fit/fit.go). Testing balance first leaves the Krampus and both Seven Expedition models, 926d and 926f. Testing the winners afterward leaves only the Krampus. For larger searches the [1,000-row cap](../QUERY_CLAUSES_DESIGN.md#grouping-and-limits) can also rule out exporting everything.

The order of operations matters even for simple conditions. Across all forks on the starting post, **77 combinations reach with at most 10 mm of spacers. Only 54 of today's unrestricted winners do.** The Krampus XL with the ENVE 492/52 wins with 25 mm of spacers and a 70 mm +6° stem. An 80 mm +17° stem reaches with 10 mm. The synthesis's test on winners is useful for comparing spellings. It cannot verify filtering before cockpit selection.

## How general to go from the start

**Build one way to compute a typed value on a row.** Initially a value can be a column, a literal, a sum or difference of compatible quantities, or a quantity scaled by a numeric constant. Allow parentheses and give multiplication its usual precedence. A comparison consumes two such values. A numeric threshold takes its unit from the quantity being tested. A missing operand makes the calculation missing. Reject incompatible types even inside an alternative that could never win. Matching unit suffixes alone are insufficient grounds to subtract a stem angle from a chart angle.

- **Why include scaling?** A rider comparing handling proportions can ask for rear center at least 38% of wheelbase with `rear_center_mm >= 0.38 * wheelbase_mm`. On the starting post that illustrative threshold keeps 67 of the 77 reaching combinations across all forks. It works for any wheelbase and avoids division. Sums cover the stack budget. Differences cover any two comparable clearances. None needs a fork-specific rule.
- **What stays easier if you wait?** At the start of a condition, parentheses can only enclose conditions. A leading minus can only introduce a number. Arithmetic adds parenthesized quantities, subtraction, unit checking on intermediate values, precedence in printed output and errors inside calculations. The [synthesis's prototype counts](pass-11-synthesis.md#where-groups-are-better) compare different scopes, including a printer on only one side. They don't measure this increment.
- **What does greater generality buy?** A function like `abs` lets an agent write `abs(trail_mm - 100) <= 5` directly. Today’s proposed `trail_mm between 95 and 105` answers it exactly. Functions buy more when sorting. Ordering by `abs(trail_mm - 100)` finds the closest build without guessing a band. I'd consider that next. General division needs a policy for a real zero denominator, such as zero remaining room. Pattern matching can search labels but can't establish model membership.
- **What would waiting cost later?** If comparisons already accept typed values on both sides, arithmetic can extend the same strings without migrating saved scenarios. Preserve precedence and reject unsupported syntax in full from day one. Hardwiring “column, operator, literal or column” into the parser, evaluator and form would make all three change together. Starting with public group sections commits more. [The codec](../../internal/document/dotted.go) rejects a key used as both a section and a value. Saved queries would need migration or two vocabularies.

**The most valuable next operation tests several rows before choosing representatives.** Among the 61 reaching combinations, only the Krampus XL has both a rigid option and the SID 110. Group by frame and size, require a match for each fork condition, and keep the qualifying groups' rows. Add stem and bar identity to require a swap that preserves both. Picking one winner per group first destroys the evidence. [The narrowing analysis](../../cmd/narrowing/main.go) already collects builds per size for a similar question.

SQL can also express joins, aggregation and nested searches. I'd reconsider an embedded SQL engine if comparing whole result sets became routine. Adding one would change the [dependency boundary](../../Makefile) and still leave the project responsible for candidate generation, domain checks and readouts.

## Decisions I'd carry forward

- **Keep the synthesis's SQL missing-value rules and zero travel for rigid forks.** To retain local forks without a model while excluding ENVE, say `fork.model is null or fork.model <> 'enve_mountain_boost'`. A figure unavailable to the entire query, such as a miss without its target, remains an error.
- **Distinguish a pending calculation from an absent value when deciding which forks need sag.** Consider `fork.id = 'sid_d1_110' and brp_angle_miss_size_deg is not null`. Treating the pending miss as SQL null would discard the SID before fitting it. Use [Codex's conservative rule](pass-11-part-selection-codex.md#settings-execution-and-incompatibilities). Skip sag only if known facts rule out a true result for every compatible candidate using that fork. Otherwise require it, even if later computation finds no matches. [Coverage's anchor](../../internal/query/coverage.go) still needs its own sag when excluded.
- **Keep exact part keys on `bike`, stable [fork IDs](../../internal/catalog/forks.go) before saving scenarios, and the no-JavaScript form.** Translate only whole conditions that a control can reproduce exactly. Leave the others visible as text. Keep curated offerings intact pending a separate decision and migrate coverage separately.
- **Allow grouping on published columns with defined equality.** Make clear that a size label alone pools every “L”. Use frame identity plus the label for one size of one frame. Group missing values together. Exact grouping on a measured number can produce almost one group per row.
- **Record the deliberate changes if adopted.** The [query design](../QUERY_CLAUSES_DESIGN.md) would allow a small expression language and merge part filters with cutoffs. [The repeated-key rule](../../AGENTS.md) would change for `filter`. The [Goal](../DESIGN.md#0-goal) stays intact. I'd prioritize the agent comparison and correctness of filtering before cuts over adding more operators.

## What I verified

I used a temporary Go test, since removed, to match [ranking](../../internal/compare/compare.go) with [nominal coverage](../../internal/compare/dominance.go) by frame, size and fork for each [catalog post](../../data/seatposts.toml). I checked that every combination appeared once on both sides and agreed on reaching the target. I used coverage's rear and forward angular extents on reached rows, and reran ranking with the spacer grid ending at 10 mm for the cockpit check. The strict-bound test used the proposed miss semantics and Fable's published group rules.

I checked TOML and URL transport with [the Go codec](../../internal/document/document.go) using temporary query structs. The figures come from direct checks on solver results. The proposed language isn't in the CLI. I didn't implement a new parser or repeat the agent trial.
