# Pass 11 Synthesis: How a Query Says Which Rows It Wants

Written 2026-12-15 under [PRINCIPLES.md](PRINCIPLES.md), from two independent answers to [the same prompt](pass-11-prompt.md): [Fable's report](pass-11-part-selection.md) and [Codex's report](pass-11-part-selection-codex.md). It answers synthesis Open Question 10 in [HANDOFF.md](HANDOFF.md). Every name below is provisional.

**Confirmed** means I ran it or read the code. **Judgment** means an argument. The prototype was temporary test code in `internal/query`, now deleted; "What I tested" says what it covered.

## Recommendation

**Use boolean expressions, written as a list of conditions that must all hold.**

```toml
filter = [
  "status = 'reached' or (status = 'hands_out_of_range' and grip_r <= 1.2)",
  "fork.kind = 'rigid' or fork.model in ('sid_d1_100', 'sid_d1_110', 'sid_d1_120')",
  "spacers_mm <= 10 or stem.angle_deg > 0",
]
```

- **Each condition is a SQL `WHERE` expression** over one shared list of typed columns: part attributes and computed figures alike.
- **The list is the AND.** Simple queries are a plain list of facts, and each OR sits in its own line.
- **This is Codex's expression with one piece of Fable's structure.** Codex put everything in one string. One string is still legal, because the codec already reads a single value as a one-item list (confirmed).
- **The web doesn't decide this.** An expression filter works from an ordinary HTML form with no JavaScript, so you don't need to drop that rule to get it.
- **Don't build the structured form first.** Fable is right that expressions could be added on top of it later. The layering works better the other way round: form controls on top of expressions, inside the web package, where they never become a second query language.

## What both reports agree on

They got here independently, so I treat these as settled unless you object.

- **One filter, over one list of columns.** Part filters and cutoffs merge. "Stem length up to 100 mm" has one meaning, however early the engine applies it.
- **Forks are not special.** An exact fork, its model, its kind, and its travel are four different columns, so no value can mean two things.
- **Facts about a pair of parts are columns too.** "Sold with this frame" belongs to the frame and fork together. These columns wait for the sales audit.
- **Product, generic, or query-defined is one column,** replacing the "maker" filter.
- **An ID or category that doesn't exist is an error. A number that matches nothing is an empty result.** `fork.travel_mm = 140` is a fair question about today's catalog.
- **"Both a rigid fork and a SID work on this size" is not a row filter.** It compares rows with each other, so it needs its own clause later, like SQL's `HAVING`.
- **No SQL engine.**

## Groups or expressions

### What the extra power buys

You noted that Codex claimed more power without showing much for it. I wrote eleven questions, worked out the right rows for each in plain Go, and wrote each query in both forms. They ran against the real starting table: 902 rows, one per frame, size, and fork.

**Six of the eleven are easy in both forms.** They are plain lists of requirements, or leave out one combination. "Reached, 60 to 90 mm stem, at most 20 mm of spacers, 5 mm of rail room each way" is typical. Most everyday queries will look like this, and expressions buy nothing there.

**The other five are where the forms differ:**

- **Your shortlist, with two fork choices.** "Krampus XL or 926f S 63cm, with a rigid fork or my SID at 110." This is the end of [FRAME_DECISION.md](../FRAME_DECISION.md) section 6.
  - Expressions take 2 lines.
  - Groups allow one set of alternatives, so two independent choices multiply into four groups and 16 lines. Each frame and size is written twice.
- **More rail room behind than ahead.** FRAME_DECISION section 3 makes this comparison at every sag, using saddle travel behind and ahead.
  - The expression is `rail_room_back_mm > rail_room_forward_mm`.
  - Groups can't say it. Someone would have to add a Go column for the difference first.
- **Three independent choices.** This is the example at the top: near misses allowed, rigid or any SID, and few spacers unless the stem points up.
  - Expressions take 3 lines.
  - Groups take 10 lines at best, by turning two of the choices inside out as exclusions. One exclusion has to list every other suspension fork, so a newly cataloged fork would slip through it.
- **Any fork on the Krampus, rigid but not ENVE elsewhere.** Expressions take 1 line. Groups must list every rigid model except the ENVE, and that list also goes stale.
- **A trail floor per fork.** This is Codex's main example. Both forms handle it, in 1 line against two small groups.

**How real are these?** The first two come from your own notes. The rest are plausible inventions by the two reports or by me. Deep nesting never came up. What did come up is several independent ORs in one query, which is what groups handle worst and a list of conditions handles best.

**In fairness to groups:** with the exclusion trick they expressed ten of the eleven, so Codex's "eight records" overstates the blow-up. The cost is clarity more than reach.

### How agents did

Both reports guessed here, so I ran a small test. Four agents on a small model (Haiku) each answered all eleven questions, two per form, from a manual of similar length, with no feedback.

- **Conditions: 22 of 22 right.**
- **Groups: 17 of 22 right.** The five misses were all "this form can't say it": two on comparing rail room, and three because group limits are inclusive, so "less than half a degree" has no exact spelling.
- **Neither form produced a wrong answer that looked right.**

This is a small test, and I chose the questions and their wording. Adding strict limits to groups would probably have raised them to 20. It does remove Fable's main worry, that agents would stumble over a SQL subset. Accepting SQL's own `between`, `in`, and `<>` handles the wrong guesses Fable saw.

### Why a list and not one string

- **Forgotten parentheses.** `and` binds tighter than `or`. "Rigid or my SID, and it must reach the fit" keeps 61 rows as a two-line list. In one string without parentheses it keeps 389, with no error. In a list, each line stands alone.
- **Better errors.** An error can name the condition: `filter[2] at character 1: unknown column "fork.travle_mm"; did you mean fork.travel_mm?`
- **Comments.** TOML allows one per line, so your PBJ ruling can carry its reason.
- **Editing by program.** A page or agent can add or remove one condition without understanding the others.

### Where groups are better

- **URLs are easier to read.** `filter.fork.kind=rigid` beats `filter=fork.kind+%3D+%27rigid%27`. Length is about the same for simple queries (47 bytes against 67, 169 against 170), and conditions are much shorter for queries with ORs (218 against 549). On the command line you can type a condition without encoding it, except that a `+` in a stem ID must be `%2B`, as today.
- **Typed all the way down.** The codec checks groups itself, and Go tests can build them as structs. A condition is text until the query layer parses it.
- **No parser to own.** Mine was about 410 lines for reading, printing, evaluating, and reporting errors. Groups took 114 lines, without a printer. Both exclude tests and the column list, which either form needs. Fable's estimate of 500 to 700 lines for a finished version looks right to me.

Groups also cost more than Fable reported. Fable said they need no codec change, and Codex disagreed. **Codex is right (confirmed):** named groups decode, but `--help` and `--example` both panic on them. A list of strings already works everywhere.

## The web page

Fable's strongest argument against expressions was that a form can't produce or edit one without JavaScript. That turns out not to hold, for two reasons.

**Menus and text boxes work directly.** A control can carry a whole condition as its value, and the browser submits it as is. The codec already ignores blank ones (confirmed).

```html
<select name="filter">
  <option value="">Any fork</option>
  <option value="fork.kind = 'rigid'">Rigid only</option>
</select>
<input name="filter" value="rail_room_back_mm > rail_room_forward_mm">
```

**Checkbox groups and min/max boxes need a short translation on the server.** The form submits private field names. The server turns them into conditions and redirects to the clean URL. The private names never appear in a saved link or the CLI.

**Going the other way is just as simple.** When you open an agent's link, the page reads each condition. One that matches a control fills that control. Any other appears as an editable line of text:

```text
Fork      [x] rigid  [ ] suspension
Stem      60 to 90 mm
Spacers   at most 20 mm

Other conditions
  rail_room_back_mm > rail_room_forward_mm          [remove]
  [ add a condition                              ]
```

- **The page can show and edit every filter.** It never has to reject one or hide part of it. With groups, the page would need nested "add alternative" boxes or would have to refuse such queries.
- **It costs about 65 lines,** both directions, in my prototype. All eleven filters went through the form and back with the same rows. I tested the translation, not a finished page.
- **People pay little.** They use ordinary controls and see a text condition only when they want something the controls can't say.

**On dropping the zero-JavaScript rule:** this decision gives you no reason to. Today's pages have no scripts at all, and composing conditions in the browser would mean a second copy of the quoting rules. JavaScript would buy polish, such as completing column names as you type. AGENTS.md already allows small scripts like that.

## Why not structure first, expressions later

Fable's point is sound, and it would be the right hedge if expressions were risky or expensive. I don't think they are, and the order has consequences:

- **Groups first** leaves two public ways to write a filter once expressions arrive. Saved scenarios would use both. They also can't share the name `filter`: the codec rejects a key that is both a value and a section (confirmed).
- **Expressions first** leaves one public way. The structured part is the web form, which you can change freely because nothing saved depends on it.

## The filter, exactly

**Meaning.** A row is kept when every condition in the list is true. An empty or missing list keeps every row.

**What a condition can contain:**

- comparisons: `=`, `<>` (or `!=`), `<`, `<=`, `>`, `>=`
- `in (…)`, `not in (…)`, `between … and …`, `is null`, `is not null`
- `and`, `or`, `not`, parentheses
- a column compared with a value, or with another column in the same unit
- a yes-or-no column on its own: `frame.listed_fork`

Text goes in single quotes, as in SQL. Codex used double quotes, but the codec writes those into TOML as `\"`. Keywords ignore case. There is no arithmetic, no functions, and no pattern matching.

**Errors.** Every condition is fully checked before anything runs. Common slips get a direct answer: `==` says "write = for equality", and `"rigid"` says "write text in single quotes".

**Finding the columns.** `--help` must list every column with its type, unit, allowed values, and whether it can be absent. Without that list, an agent sees only "a list of strings".

## Where the reports disagree

**1. Does a rigid fork have 0 mm of travel, or no travel value?** Use 0, as Fable says and the code already does (`parts.TravelRigid`).

- Take a tighter version of your PBJ ruling: `not (frame.id = 'sklar-pbj' and fork.travel_mm > 100)`. With Codex's "no value", it silently drops all 20 of the PBJ's rigid rows. With 0 it keeps them (confirmed).
- To exclude rigid forks, say `fork.kind = 'suspension'`.

**2. What does `not` do when a figure is missing?** Follow SQL, as Codex says: the row is dropped unless the condition is definitely true.

- Fable would keep such a row under an exclusion, which reads naturally. But then `not (x > 5)` and `x <= 5` mean different things, and the design has already promised SQL's answer.
- With rigid travel at 0, few columns are affected. Of the 22 I built, two had gaps: the published insertion limit, and the BRP angle miss on height-out-of-range rows. `--help` marks them.

**3. How does one build name its parts?** Give `bikegeo bike` plain part keys, such as `build.fork = "sid_d1_110"`, and no `filter`.

- This is Codex's suggestion. Naming one part per slot is the one job where conditions are clumsy: 222 bytes against 150 for five parts.
- A part key means the same as an equality condition, so the decision that a build is a query for one combination still holds.
- Fable worried that links to `/bike` and its alternatives list would mean editing expressions. They don't. Both start from a build's known parts, so they only write new conditions.

**4. Which forks need a sag value?** Only those the filter could still let through.

- Codex is right to raise this, but its method is more elaborate than needed. Evaluate the filter with every computed figure treated as unknown. If the answer is already "no", that fork can't appear and needs no sag.
- The same check tells the engine what to skip. Across the eleven filters it never ruled out a row that belonged in the answer (confirmed).
- For the shortlist question, this asks for one sag value where `/compare` asks for twelve today.

**5. Is a frame in a size one thing with its own ID?** Not for now. Fable wants one so that a shortlist is a simple list, but a condition can already pair them: `(frame.id = 'surly-krampus' and size.name = 'XL')`. Grouping by size must still mean frame and size together.

**6. When does coverage switch over?** In its own slice after slice 6. Fable would do it within slice 6 and Codex separately. Coverage rows have no stem or spacers, so it needs its own shorter column list.

**7. Do the catalog's curated fork rules stay in the join?** Keep them for now, as both do in practice. Fable measured that moving them out grows the table from 902 to 1,515 rows. The filter works either way, so this can wait for its own decision.

**8. Are fork IDs stable enough to save?** No. Codex found this and Fable missed it. `VariantID` builds an ID from the fork's dimensions once a model has two positions, so adding a second position renames the first. Store the IDs in the catalog before phase 7 saves any scenarios.

## What this changes

- **[QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md):**
  - "No query language" becomes "no SQL engine; filters use a small expression language".
  - Include, exclude, maker, cutoffs, and the outcome filter all become conditions.
  - For `filter`, phase 8 no longer needs the rule that pages reject what they can't show. Phase 6a pages still reject it.
- **AGENTS.md, "One role per key":** repeats of a key combine with OR today. Repeated `filter` conditions must all hold, and OR goes inside a condition. This reverses a habit, so `--help` should say it plainly. The edit goes through [UPDATING_AGENTS.md](../UPDATING_AGENTS.md).
- **[compare-fork-options.md](../compare-fork-options.md):** the planned `fork` and `fork_scope` keys become columns, and an unknown travel is no longer an error.
- **Goal check:** an expression language is more general than "simplicity over generality" would pick on its own. It follows PRINCIPLES.md, displaces nothing on the roadmap, and replaces several smaller filter vocabularies.

**Slices:**

- **Slices 0 to 2:** unchanged.
- **Slice 3 splits.** First the typed column list, shared with the order keys. Then the conditions: parser, errors, `--help`, and the sag rule. Run review-architecture here, since every later slot repeats the pattern.
- **Slice 4:** grouping takes columns from the same list.
- **Slice 5:** also stores stable fork IDs and adds the product, generic, or query-defined column.
- **Slice 6:** each slot adds its columns. No new filter syntax.
- **New slice after 6:** coverage switches over, and its old `filter.fork` words fail with an error naming the replacement.
- **Slice 7:** `bikegeo bike` takes part keys.
- **Phase 8:** the form described above.

## Decisions for Matt, in order

1. **Expressions or groups?** Recommend expressions. If you prefer groups, add strict limits to them and plan the codec work.
2. **A list of conditions, or one string?** Recommend the list. It accepts one string anyway.
3. **SQL spelling and SQL's treatment of missing figures?** Recommend yes to both, with rigid travel at 0 mm.
4. **Part keys for `bikegeo bike`, with no `filter`?** Recommend yes.
5. **Keep the zero-JavaScript rule?** Recommend yes. Nothing here needs it dropped.
6. **May grouping use any column, not only slots?** Recommend yes, as Fable suggests. "Best build per frame for each fork kind" is then `["frame.id", "fork.kind"]`.
7. **Stable fork IDs before phase 7?** Recommend yes, in slice 5.

Left for later, with no effect on these: the curated fork rules in the join, the sold and supported columns, and conditions across rows.

## What I tested, and what I didn't

- **Tested:** the parser, printer, evaluator, and error messages; a working version of Fable's groups; both forms on all eleven questions against real rows; conditions through TOML and URLs and back; the form translation; and the early check for sag.
- **Speed:** about 3 million evaluations of the three-choice filter took 72 ms on one thread, with the figures already computed.
- **Not tested:** a real page in a browser, larger or wordier sets of agent questions, and filters on every stem and spacer combination. My rows hold only each frameset's best cockpit.
- **Judgment only:** the 500 to 700 line estimate, and how often you will really want several ORs in one query. If the answer is "almost never", groups would serve you nearly as well.
