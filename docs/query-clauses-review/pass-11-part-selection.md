# Pass 11: How a Query Says Which Parts It Wants

Written 2026-12-15 under [PRINCIPLES.md](PRINCIPLES.md). It answers synthesis Open Question 10 ("the fork filter"), which Matt widened to: what is the general story for selecting parts, so that forks are just one example? Every name below is provisional.

## Recommendation

- **One filter clause, over one list of columns.** Every fact about a row is a named, typed column: each part's attributes (`fork.travel_mm`, `stem.length_mm`, `frame.manufacturer`), facts about two parts together (whether the maker sells this fork with this frame), and the computed figures (outcome, trail, rail room). A filter is a set of conditions on columns. "Part filters" and "cutoffs" stop being two mechanisms; they are the same clause applied to different columns, and the engine decides where each condition can be applied early.
- **Conditions are written as typed fields, not as an expression string.** A condition names a column and gives either a list of accepted values or a minimum and maximum. All conditions in one group must hold. A query may add alternative groups (a row passes if it matches any of them) and exclusion groups (a row is dropped if it matches one). This is Query-by-Example, the form-based relational language designed alongside SQL: each group is an example row.
- **Forks stop being special for three reasons, each a general rule.** A part's identity is one column and its model is another, in every slot, so no value means "a model or a variant". Rigid, suspension, product, and generic are category columns, not reserved words mixed in with IDs. And "sold with the frame", "same class", and "maker-supported" are columns about the frame and fork pair, filtered like any other column, not a second `fork_scope` key.
- **It needs no codec change.** A prototype decoded nine columns, alternatives, and exclusions through today's `internal/document` from both TOML and a URL, with exact error paths for a misspelled column.
- **A boolean expression string is the strongest alternative, and it lost** because a page form can't produce or edit one without JavaScript, the query layer can't take one apart by slot (which `/bike`'s derived queries and row links need), and it is a second parser beside the strict typed decoder. Nothing in the recommendation blocks adding it later as a second spelling of the same predicate.

One line on the Goal, as AGENTS.md asks: this design is more general than the Goal's "simplicity over generality" would choose on its own, and it follows PRINCIPLES.md, which Matt set afterwards. It displaces nothing on the roadmap, but Matt should confirm the two agree (decision 10).

## How this pass was done

- I drafted the use cases and my own model from the data (`data/*.toml`, `internal/parts`, `internal/catalog`), [FRAME_DECISION.md](../FRAME_DECISION.md), [compare-fork-options.md](../compare-fork-options.md), [DESIGN.md](../DESIGN.md), [RIDER_FIT.md](../RIDER_FIT.md), and v2's `scenario.rs` and saved scenarios, before reading [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md), [HANDOFF.md](HANDOFF.md), and the earlier reviews.
- **Confirmed** means I ran it or read the code. **Judgment** means an argument or an estimate, with its basis given.
- The prototype was a temporary `scratch_part_selection_test.go` in `internal/query`, deleted afterwards. It built the 225 frame and fork-variant pairs from the real catalog, decoded five representative filters from TOML and from a URL through `internal/document`, checked that both decode to the same struct and survive `Flatten`, evaluated them, and checked each against a small expression parser written for comparison. All five agreed row for row.

## 1. Use cases

Each case is marked **likely** (asked already, or the obvious next question), **possible** (reasonable with a bigger catalog), or **out of bounds**.

### Forks

- **Likely: this exact fork.** "My SID D1 at 110 mm." `compare-fork-options.md` use cases 1 and 2; the frame decision's anchors. One variant by identity.
- **Likely: every position of one model.** "The Lithic, either axle-to-crown position." `compare-fork-options.md` asks for model and variant selection separately.
- **Likely: a product line across configurations.** "Any SID D1" and "SID D1 at 110 or 120 mm" are both gates in the frame decision's question 6. Today the three SID travels are three unrelated catalog models, so this is a list of three IDs.
- **Likely: rigid or suspension.** v2's `fork_kind`; coverage's `rigid` and `suspension`; "Suspension only" in `compare-fork-options.md`.
- **Likely: a travel or a travel range.** Coverage's travel values; "a fork or travel class" in `compare-fork-options.md`; the Sklar PBJ ruling that 110 mm is the longest travel Matt will consider.
- **Likely: a union across attributes.** "Any rigid fork, or my SID." The frame decision gates on rigid and SID together, and pass 3's question 7 asks it directly.
- **Likely: everything except some forks.** "Not the Fox 36 SL." v2's `[exclude]`.
- **Likely: by length or offset.** The frame decision found the Krampus XL reaches the fit only between about 478 and 505 mm of dynamic axle-to-crown, and Surly lists a 51 mm offset where the SID has 44 mm. Static length and offset are the part's; dynamic length depends on sag, so it is a computed figure. A user should not need to know that difference to filter on either.
- **Likely: by steerer.** Tapered or straight decides which frames take a fork.
- **Likely: by relation to the frame.** The four scopes in `compare-fork-options.md`: all compatible, sold with the frame, same class as sold, maker-supported. These are not facts about a fork. The same fork is sold with one frame and merely compatible with another.
- **Likely: a fork the catalog lacks.** A query-defined fork, alone or beside catalog forks (settled in HANDOFF).
- **Possible: brand, material, weight, price, axle standard, tire clearance, cargo mounts.** None is recorded today. Each is a category or a number.
- **Possible: parts I own.** Matt owns a fork, post, saddle, and bar. At today's scale this is an ID list.

### Other slots

- **Frame (likely):** one frame; a shortlist of frames; a maker ("only Seven"); everything but the customs. **Possible:** year, material, chip position (today a second catalog entry, `otso-fenrir-stainless-rear`), "frames that take 120 mm travel" (the maker's limit, already recorded), "frames that publish a maximum seatpost insertion" (only 29 of 112 sizes do).
- **Size (likely):** one size of one frame; a shortlist of frame and size pairs, which is how the frame decision's finalists are stated ("Krampus XL", "926f S 63cm"). **Possible:** charted reach, stack, or seat tube angle in a range ("sizes with stack over 640 mm"). A size name alone ("every L") is weak, since names don't compare across makers, but it is harmless.
- **Seatpost (likely):** one post (today's required `build.seatpost`); several posts; real products only (the one part filter v2's saved scenarios use); rigid or linkage; setback in a range. **Possible:** diameter, length, dropper.
- **Stem (likely):** length in a range and angle within a limit ("60 to 90 mm", "a 70 mm 0° stem", "no ±30° stems"); one stem; all but one. **Possible:** real products once the catalog has them; clamp height.
- **Spacer stack (likely):** at most 20 mm. It is an adjustment, not a part, but it is filtered the same way.
- **Saddle, handlebar, wheels, lower cup, upper headset (possible):** each holds one option today. By identity when a second arrives; by rail length, clamp-to-grip offset, tire width, cup standard, or stack height later.

### Conditions that span slots, compare parts, or read computed figures

- **Likely: figures.** Outcome is reached; at least 5 mm of rail room each way; trail between two values; grip miss under a limit. v2's `status` and `[bounds]`; the Stage 5 audit's rail finding.
- **Likely: part attributes and figures together.** "Reached, stem 60 to 90 mm, at most 20 mm of spacers, 5 mm of rail room."
- **Likely: a finalist list across slots.** "The Krampus XL with any SID, or a Seven with a rigid fork." An agent comparing a shortlist wants one ordered table, not three queries to merge.
- **Likely: a personal rule about a pair.** "On the Sklar PBJ, nothing over 110 mm." Today this is a catalog field, `ruled_max_travel_mm`, although it is Matt's preference and not a fact about the frame.
- **Possible: near misses.** "Reached, or hands out of range within 1.2 of the oval."
- **Possible: one part compared with another.** A rigid fork no more than 10 mm longer than the frame's reference length (today a constant in `internal/catalog/fork_limits.go`); a fork made by the frame's maker; a stem within 20 mm of the length the frame was drawn around.
- **Possible, and a different clause: a condition on a group.** "Frames where both a rigid fork and a SID reach the fit" (frame decision, question 6). This tests a set of rows, as SQL's `HAVING` or `EXISTS` does. It is within SQL's bounds, but no row filter can say it, in any design.

### Out of bounds, and why

- **Free-text search of names, wildcards, regular expressions.** Names are labels; every query so far names parts by ID or attribute. A page's search box, if one comes, is page behavior.
- **Arithmetic written in the query** (`fork.static_a2c_mm - frame.rigid_reference_a2c_mm <= 10`). Every case I found is a physical quantity worth a name, and a named column can also be reported and sorted on. AGENTS.md's rule against restating formulas in ad-hoc places applies to queries too.
- **Subqueries, joins to user tables, user-defined functions, price optimization.** Nothing in the docs asks for them, and the first two need a real SQL engine.
- **Sweeping a setting** (sag from 5% to 35%). Sag is a setting, not a part, and pass 3 already recorded that sweeps are loops of queries.

## 2. What the cases have in common

**A slot is a relation, and the table is their join.** Each slot is a list of parts with typed attributes: the catalog's entries plus any the query defines. The table of setups is the join of those lists under the compatibility rules, times the adjustments, with figures computed per row. So every attribute of every part is already a column of every row, and so is every figure.

**A part is the thing installed.** A row of a slot's list is one installable configuration: a fork at one axle-to-crown and offset, a stem at one length and angle, a frame in one size. Its `id` names exactly that. Coarser groupings are ordinary attributes that several parts share:

- a fork's `model` (`fox34_120` covers both offsets), and later a `series` or `brand` if the catalog records one ("SID D1", "RockShox");
- a stem's family;
- a frame's model and maker.

The rule "identity is one column, each wider grouping is another" removes today's overloaded fork value, which may be a model ID or a variant ID depending on what matches.

**Size is the frame's variant, exactly as axle-to-crown position is the fork's.** A size can't be chosen apart from its frame, has no list of its own, and has no ID of its own. Today the frame's variants are a second slot (`size`) while the fork's variants are folded into its ID, which is two answers to one question. Under the general rule, the frame slot's part is a frame in a size, with columns for its model, its size name, and its charted dimensions. A finalist list then becomes a plain list of frame identities, like a list of fork variants. Whether the query keeps a separate `size` section is a naming question (decision 4); the columns are the same either way.

**Four column types cover everything found.**

- **Identifier:** `id`, `model`. Open text, checked against the candidates.
- **Category:** a closed list of values, such as `fork.kind` (rigid, suspension), `fork.steerer`, `seatpost.kind`, `lower_cup.standard`, the outcome, and each part's `origin` (catalog product, catalog generic stand-in, defined by the query).
- **Number with a unit:** `fork.travel_mm`, `stem.angle_deg`, `rail_room_back_mm`.
- **Yes or no:** `fork_on_frame.sold_with_frame`.

**A fact about two parts is a column neither part owns.** "Sold with this frame" depends on the frame and the fork. Relationally it is an attribute of the pair, so it gets a column named for the pair (`fork_on_frame.…`), and filters, order keys, and readouts treat it like any other column. Nothing about this is particular to forks: "the frame's default lower cup" is the same kind of fact about a frame and a cup.

**Three things are folded into "which forks a frame offers" today, and only one is compatibility.** `catalog.Frame.CompatibleForks` (`internal/catalog/frame.go:183`) applies all three at once:

- **Physical fit and the maker's stated limits:** the steerer fits a cup the head tube takes, and travel and length are within `ForkLimits`. This is what makes a combination a row.
- **Evidence about the pair:** the frame lists the fork; the fork's rigid class stands in for a listed travel; a fork with a `frame_maker` goes only on that maker's frames. These are facts, each with a source, and they are the four scopes' raw material.
- **Matt's rulings:** the ruled travel cap on the PBJ and the 10 mm rigid length tolerance. AGENTS.md says a preference or tolerance is a user-visible setting in the analysis layer, and these are neither visible nor settable.

Confirmed by the prototype: the catalog has 139 frame and fork-variant pairs under today's rules, and 225 under physical fit and stated limits alone. Counting sizes, that is 902 frame, size, and fork rows against 1,515, or 68% more. The design already uses the narrower rule for query-defined forks ("by physics and stated limits alone"), which has an odd consequence today: copying a catalog fork into the query unchanged makes more frames accept it. Treating the second and third groups as pair columns and filter values, not as join rules, is what makes forks unexceptional (decision 7).

**Absent values have a reason, and the reason is a column.** A rigid fork has no rigid-class question to answer about suspension, a height-out-of-range row has no BRP angle miss, and 83 of 112 frame sizes publish no insertion limit. In each case a category column says which case the row is in (`fork.kind`, the outcome, a "published" column). That matches AGENTS.md's readout rule that a figure whose presence varies sits in a `status`-tagged object. So the filter needs no general "is missing" test: a condition on the governing category says it.

**Rigid fork travel is 0 mm, not absent.** The code already models it so (`parts.TravelRigid`, and `max_travel_mm = 0` means no suspension fork). "At most 100 mm of travel" then keeps rigid forks, as a frame's travel limit does, and "suspension forks up to 100 mm" adds `kind = suspension`. Synthesis M20 argued that travel can't select rigid forks because the figure is missing; with travel present as 0 and kind as its own column, the problem doesn't arise (decision 5).

**Query-defined parts need nothing special.** They are built by the same constructors, so they have the same columns. Their `origin` is "defined by the query", and their pair columns are "no" where the catalog has no evidence, which is a value, not an absence.

**Boolean structure, by how often the cases need it.**

- **OR within one column:** constantly (several IDs, several outcomes).
- **AND across columns:** constantly.
- **NOT:** often, nearly always "not these parts".
- **OR across columns or slots:** sometimes ("rigid, or my SID"; a finalist list; near misses).
- **Nested combinations beyond those:** I found none in the docs.

## 3. Four designs

The same nine queries are written in each. The target and settings sections are omitted.

1. My seatpost and my SID at 110 mm: which setups reach the fit?
2. Any rigid fork.
3. Tapered suspension forks of 100 to 120 mm travel, but not the Fox 36 SL.
4. Any rigid fork, or my SID at 110 mm.
5. Reached, stem 60 to 90 mm and no steeper than ±17°, at most 20 mm of spacers, at least 5 mm of rail room in the tighter direction.
6. Finalists: the Krampus with any SID D1, or any Seven with a rigid fork.
7. Only forks sold with each frame.
8. Near misses: reached, or hands out of range with `grip_r` at most 1.2.
9. Matt's ruling: on the Sklar PBJ, nothing over 110 mm of travel.

### Design 1: conditions per column, combined one fixed way

This is v2's model and the current design's, widened from IDs to attributes as pass 6 suggested. Different columns combine with AND, repeated values of one column with OR, and an `exclude` section mirrors `filter`.

```toml
# 1
[filter]
status = "reached"
seatpost.id = "redshift_shockstop_pro"
fork.id = "sid_d1_110"

# 3
[filter.fork]
kind = "suspension"
steerer = "tapered"
travel_mm = { min = 100, max = 120 }
[exclude.fork]
model = ["fox36_sl_120", "fox36_sl_130"]

# 5
[filter]
status = "reached"
stem.length_mm = { min = 60, max = 90 }
stem.angle_deg = { min = -17, max = 17 }
spacers_mm = { max = 20 }
rail_room_min_mm = { min = 5 }
```

```
1  filter.status=reached&filter.seatpost.id=redshift_shockstop_pro&filter.fork.id=sid_d1_110
3  filter.fork.kind=suspension&filter.fork.steerer=tapered&filter.fork.travel_mm.min=100&filter.fork.travel_mm.max=120&exclude.fork.model=fox36_sl_120&exclude.fork.model=fox36_sl_130
```

- Queries 2 and 7 are one line each (`filter.fork.kind=rigid`, `filter.fork_on_frame.sold_with_frame=true`).
- **Queries 4, 6, and 8 can't be written.** Each is an OR across columns. The agent runs two queries and merges them, losing the single order and the limits.
- **Query 9 can't be written.** An `exclude` section with two columns has no settled meaning: drop rows matching both, or either?

### Design 2: named sets

This is pass 3's proposal and synthesis Open Question 10, generalized: a slot's filter is a list of words, each naming a set of parts, and the row's part must be in at least one. A word is an ID, a model ID, or a class word the catalog defines (`rigid`, `suspension`, a travel, `product`, `generic`, `sold`). A query can define its own named set.

```toml
# 2
[filter]
fork = ["rigid"]

# 4
[filter]
fork = ["rigid", "sid_d1_110"]

# 3 needs a set defined by conditions, because listed words only add up
[sets.fork.short_tapered]
kind = "suspension"
steerer = "tapered"
travel_mm = { min = 100, max = 120 }
[filter]
fork = ["short_tapered"]
[exclude]
fork = ["fox36_sl_120", "fox36_sl_130"]
```

```
2  filter.fork=rigid
4  filter.fork=rigid&filter.fork=sid_d1_110
3  sets.fork.short_tapered.kind=suspension&sets.fork.short_tapered.steerer=tapered&sets.fork.short_tapered.travel_mm.min=100&sets.fork.short_tapered.travel_mm.max=120&filter.fork=short_tapered&exclude.fork=fox36_sl_120&exclude.fork=fox36_sl_130
```

- Query 4 is the shortest of any design, and query 7 is `filter.fork=sold`.
- **Query 3 shows the gap:** words only union, so any AND ("suspension and tapered") or range needs a defined set, and defining one needs Design 1's conditions underneath.
- **Queries 5 and 8 need a second mechanism** for figures, since a setup's rail room is not a set of parts.
- **Queries 6 and 9 can't be written:** a set belongs to one slot.

### Design 3: a boolean expression

One string in SQL's `WHERE` syntax over the same columns.

```toml
# 1
where = "status = 'reached' and seatpost.id = 'redshift_shockstop_pro' and fork.id = 'sid_d1_110'"
# 3
where = "fork.kind = 'suspension' and fork.steerer = 'tapered' and fork.travel_mm >= 100 and fork.travel_mm <= 120 and fork.model not in ('fox36_sl_120', 'fox36_sl_130')"
# 4
where = "fork.kind = 'rigid' or fork.id = 'sid_d1_110'"
# 5
where = "status = 'reached' and stem.length_mm >= 60 and stem.length_mm <= 90 and stem.angle_deg >= -17 and stem.angle_deg <= 17 and spacers_mm <= 20 and rail_room_min_mm >= 5"
# 6
where = "(frame.model = 'surly-krampus' and fork.model in ('sid_d1_100', 'sid_d1_110', 'sid_d1_120')) or (frame.manufacturer = 'Seven' and fork.kind = 'rigid')"
# 8
where = "status = 'reached' or (status = 'hands_out_of_range' and grip_r <= 1.2)"
# 9
where = "not (frame.model = 'sklar-pbj' and fork.travel_mm > 110)"
```

```
4  where=fork.kind+%3D+%27rigid%27+or+fork.id+%3D+%27sid_d1_110%27
9  where=not+%28frame.model+%3D+%27sklar-pbj%27+and+fork.travel_mm+%3E+110%29
```

- Every query fits on one line, and anyone who knows SQL can read it.
- It also covers what the others can't: nesting to any depth, and comparing two columns.

### Design 4: condition groups with alternatives (recommended)

Design 1's conditions, plus two kinds of labeled group. A row is kept when it meets every base condition, matches at least one `any_of` group if any are given, and matches no `none_of` group. Inside a group, all conditions must hold.

```toml
# 1
[filter]
status = "reached"
seatpost.id = "redshift_shockstop_pro"
fork.id = "sid_d1_110"

# 2
[filter]
fork.kind = "rigid"

# 3
[filter.fork]
kind = "suspension"
steerer = "tapered"
travel_mm = { min = 100, max = 120 }
[filter.none_of.fox36]
fork.model = ["fox36_sl_120", "fox36_sl_130"]

# 4
[filter.any_of.rigid]
fork.kind = "rigid"
[filter.any_of.my_sid]
fork.id = "sid_d1_110"

# 5
[filter]
status = "reached"
stem.length_mm = { min = 60, max = 90 }
stem.angle_deg = { min = -17, max = 17 }
spacers_mm = { max = 20 }
rail_room_min_mm = { min = 5 }

# 6
[filter.any_of.krampus]
frame.model = "surly-krampus"
fork.model = ["sid_d1_100", "sid_d1_110", "sid_d1_120"]
[filter.any_of.seven]
frame.manufacturer = "Seven"
fork.kind = "rigid"

# 7
[filter]
fork_on_frame.sold_with_frame = true

# 8
[filter.any_of.reached]
status = "reached"
[filter.any_of.near]
status = "hands_out_of_range"
grip_r = { max = 1.2 }

# 9
[filter.none_of.pbj_long_travel]
frame.model = "sklar-pbj"
fork.travel_mm = { min = 111 }
```

```
1  filter.status=reached&filter.seatpost.id=redshift_shockstop_pro&filter.fork.id=sid_d1_110
2  filter.fork.kind=rigid
3  filter.fork.kind=suspension&filter.fork.steerer=tapered&filter.fork.travel_mm.min=100&filter.fork.travel_mm.max=120&filter.none_of.fox36.fork.model=fox36_sl_120&filter.none_of.fox36.fork.model=fox36_sl_130
4  filter.any_of.rigid.fork.kind=rigid&filter.any_of.my_sid.fork.id=sid_d1_110
5  filter.status=reached&filter.stem.length_mm.min=60&filter.stem.length_mm.max=90&filter.stem.angle_deg.min=-17&filter.stem.angle_deg.max=17&filter.spacers_mm.max=20&filter.rail_room_min_mm.min=5
6  filter.any_of.krampus.frame.model=surly-krampus&filter.any_of.krampus.fork.model=sid_d1_100&filter.any_of.krampus.fork.model=sid_d1_110&filter.any_of.krampus.fork.model=sid_d1_120&filter.any_of.seven.frame.manufacturer=Seven&filter.any_of.seven.fork.kind=rigid
7  filter.fork_on_frame.sold_with_frame=true
8  filter.any_of.reached.status=reached&filter.any_of.near.status=hands_out_of_range&filter.any_of.near.grip_r.max=1.2
9  filter.none_of.pbj_long_travel.frame.model=sklar-pbj&filter.none_of.pbj_long_travel.fork.travel_mm.min=111
```

- All nine can be written. Queries 1, 2, 5, and 7 are identical to Design 1.
- Query 9 shows a wart: bounds are inclusive, so "over 110" is written `min = 111`, which is only right because travel comes in whole steps (see Weaknesses).
- Queries 3, 4, 6, 7, and 9 are **confirmed**: the prototype decoded each from TOML and from the URL to the same struct and got the same rows as Design 3's expression. Queries 5 and 8 use the same shapes on figure columns the prototype didn't have.

### A fifth option, not developed: embed a SQL engine

The row table is computed by a fitting solver, about 3 to 15 million rows per query, so an embedded engine would need the table materialized or exposed through a virtual-table interface with its own filter pushdown. Pure-Go SQL engines are large dependencies, and `make boundary` allows the CLI one TOML parser and nothing else. The gain over Design 3 would be subqueries and `HAVING`, which only the group-condition case wants. The earlier decision stands (judgment).

## 4. Comparison

**What each can express.**

- Design 1: AND of per-column conditions, with whole-part exclusion. It misses four of the nine queries.
- Design 2: unions of sets within a slot. It misses four of nine and needs Design 1 inside it for the fifth.
- Design 3: everything, including nesting and column-to-column comparison.
- Design 4: every query in the survey. It can't nest further, can't compare two columns, and has one known gap, described under Weaknesses.

**Reading and writing, for a person.** Designs 1 and 4 read as a list of facts about the wanted rows, and a simple query has no syntax to learn beyond TOML. Design 3 reads best once a query has OR in it. Design 2 is shortest for forks and worst for anything numeric.

**Reading and writing, for an agent.** Agents write SQL fluently, which favors Design 3, but they would be writing a subset: the prototype parser rejected `==` and `between`, both natural guesses, and each such guess costs a round trip. Designs 1 and 4 are checked against a generated field reference (`internal/query/fielddocs_gen.go` already produces one from the structs), so an agent can read every legal key and type before writing.

**Catching errors.** Confirmed in the prototype, on the unchanged codec:

- Design 4, misspelled column: `filter.fork.travle_mm: unknown key`. Wrong type: `filter.fork.travel_mm.min: want a finite number, got "long"`. The path is the key the user typed.
- Design 3, misspelled column: `position 0: unknown column "fork.travle_mm"`. Errors point into a string by character position, which a URL-encoded query makes hard to follow, and a page can't attach to a form field.
- Unknown IDs and unknown category values need a check after decoding in every design.
- Conditions that can never match: an inverted range or a group with no conditions is detectable in Designs 1, 2, and 4 field by field. In Design 3 a contradiction can hide anywhere in the tree.
- Design 2 has a problem of its own: one list mixes IDs, class words, and numbers, so a typo can't be reported as "unknown ID" or "unknown class", and a future part ID can collide with a class word.

**Growing.** A new attribute is a struct field and a column entry in Designs 1 and 4, a column entry in Design 3, and possibly new class words in Design 2 (a number such as stem length would need a word per value). A new slot is a new struct of conditions. A new pair fact is a new column in every design except Design 2, where it is a new word in a slot it only half belongs to.

**Missing values.** The same rule works in Designs 1, 3, and 4 (section 5). Design 3 inherits a choice SQL makes badly: under SQL's three-valued logic, `not (x > 5)` drops a row where `x` is missing, which surprises nearly everyone. Design 4's exclusion groups read naturally: a row that doesn't have the figure doesn't match the group, so it stays.

**A web form, later.** AGENTS.md requires pages to work without JavaScript, from real `GET` forms.

- Designs 1 and 4 map one control to one key: checkboxes with a shared name submit a repeated key, which is exactly "OR within a column"; a pair of number inputs is a minimum and maximum; and the codec already treats a blank input as absent. Alternatives are a fixed number of repeated fieldsets.
- Design 3 can't be produced by a form without JavaScript, except as a text box. A page that wanted controls would need structured keys of its own, which is a second vocabulary, the situation this pass was asked to end.

**Beside ordering, grouping, and settings.** All four can share one column list with order keys and grouping. Two decided features take a filter apart by slot, which only the structured designs support directly:

- `/bike` derives its alternatives query by removing the conditions on some slots, and a row's `/bike` link is the query with every slot fixed to the row's part. On typed fields that is deleting or setting a section. On an expression it is surgery on a tree, and it has no clear meaning under an OR.
- The one-option rule on `bike` and `coverage` asks "how many options does this slot have after filtering", which is well defined per group in Design 4 and not in Design 3.

**Implementation cost.**

- Designs 1 and 4: no codec change (confirmed). The prototype's condition types and matching for nine columns, with alternatives and exclusions, came to about 90 lines. Scaled to roughly 50 columns across ten slots plus the figures, with the checks for unknown IDs, closed categories, inverted ranges, and empty groups, my estimate is 350 to 450 lines of code and as much again in tests (judgment). It replaces the planned include, exclude, and maker filters, the cutoff clause, the outcome filter, and coverage's 70-line fork vocabulary, so the net addition is smaller.
- Design 3: the prototype's lexer, parser, and evaluator took 198 lines with no syntax tree (it compiled straight to closures), no printer, and bare error messages. A real one needs the tree (to print a canonical form for `Flatten` and links, and to find conditions that can be applied early), friendlier errors, and tests of the grammar. My estimate is 500 to 700 lines of code and as much in tests (judgment), plus whatever the pages then need.
- Design 2: cheapest for forks alone, but it still needs a cutoff mechanism beside it.

## 5. The recommended design, exactly

### Meaning

- **Columns.** The row table has a closed list of named, typed columns, in four groups:
  - **Part columns,** `<slot>.<attribute>`: facts about the part in that slot, the same whatever else is on the bike.
  - **Pair columns,** named for the pair: facts about two slots' parts together.
  - **Adjustment columns:** the spacer stack, and the saddle position where it is fitted.
  - **Figure columns:** the outcome and every computed number.
- **Types.** Identifier, category, number, yes-or-no.
- **Condition.** A column and a test of its value:
  - identifier or category: the value is one of a list;
  - number: the value is at least a minimum, at most a maximum, or both, inclusive;
  - yes-or-no: the value equals the one given.
- **Group.** A set of conditions on different columns. A row matches the group when every condition holds. A group with no conditions is an error.
- **Filter.** A base group, any number of labeled alternative groups, and any number of labeled exclusion groups. A row is kept when it matches the base group, matches at least one alternative if there are any, and matches no exclusion. In SQL: `WHERE base AND (alt_1 OR alt_2 …) AND NOT excl_1 AND NOT excl_2 …`. Labels only tell groups apart and name them in errors.
- **Absent values.** A condition on a column the row has no value for does not hold. So the base and alternatives don't match that row on it, and an exclusion group doesn't remove it. This is SQL's result for the positive case and deliberately not SQL's three-valued result under `NOT`.
- **Where a condition runs is not part of the meaning.** Every row is fully defined (HANDOFF's decision to expand height-out-of-range rows), so filtering a slot's list before joining and filtering finished rows give the same answer. The engine applies each condition as early as its columns allow. This is the direct answer to the question in the brief: conditions on a part's attributes and conditions on a setup's figures are **one mechanism**, because relationally both are a selection on row columns and selections commute. They were two only because one is cheap to apply early, which is the engine's concern.

### Why one mechanism and not two

- **Some columns sit on the line.** The current design lists stem length, stem angle, and spacer stack as figures with cutoffs, while a stem's ID is a part filter. Static fork length is a part attribute and dynamic fork length is a figure. A user shouldn't have to know which side a column falls on.
- **Two mechanisms have already disagreed.** Pass 6 found "stems up to 100 mm" gave different rows as a cutoff and as a filter under the old short-circuit.
- **Alternatives need to mix them,** as the near-miss query does.
- **The split by type is the real one.** Pass 3 wrote that slots are "filtered by membership and grouped" and figures "cut by range and ordered". But fork travel is a part attribute cut by range, and the outcome is a figure filtered by membership. Categories take lists and numbers take ranges, wherever they come from.

### Checks, and the three outcomes

- **Unknown column, wrong type, several values where one is allowed:** the codec's existing errors, at the key's path.
- **Unknown category value:** a typed error listing the legal values.
- **An identifier that names nothing** among the slot's catalog parts and the query's definitions: a typed error naming the value and the slot. It is almost certainly a typo, and a saved query should break loudly when a part is removed.
- **A number that matches nothing** (`travel_mm` from 135 to 145 when no fork has it): a valid query with no rows. A number is a question about the catalog, not a name in it. This reverses `compare-fork-options.md`, which makes an unknown travel a field error.
- **A real part that no frame accepts, or conditions that leave a slot empty:** no rows, as already decided.
- **A condition on a figure the query can't have** (grip miss with no hand target): the parse-time error already decided.
- **An inverted range or an empty group:** a typed error.

### What the columns are, to start

Only columns the data already holds; each slice adds the columns for the slots it touches.

- **Every slot:** `id`, `origin` (catalog product, catalog generic, query-defined). `origin` replaces the "maker" filter, whose name pass 3 rightly said means something else in English.
- **Frame:** `model` (today's frame ID), `manufacturer`, `year`, `size`, the charted dimensions per size, `lower_bore`, the fork limits.
- **Fork:** `model`, `kind`, `travel_mm`, `steerer`, `static_a2c_mm`, `rake_mm`.
- **Seatpost:** `kind`, `setback_mm`, `total_length_mm`.
- **Stem:** `length_mm`, `angle_deg`, `angle_size_deg` (ignoring sign), `clamp_height_mm`.
- **Lower cup:** `standard`, `stack_mm`. **Upper headset:** `stack_mm`. **Saddle, handlebar, wheels:** their dimensions as cataloged.
- **Figures:** the design's figure list, less the cockpit entries that are part columns.

### What is built later, and why waiting is safe

- **Pair columns and the fork scopes.** The four scopes need the sold-fork audit that [DESIGN.md](../DESIGN.md) already defers. When it lands, each scope is a pair column and an ordinary condition, with no new key. Until then the join stays as it is. Safe to wait: a pair column is one more entry in the column list.
- **Moving the catalog's curated offering rules out of the join.** One yes-or-no pair column meaning "the catalog's equivalence rules offer this fork on this frame" would let the starting queries reproduce today's 902 rows exactly while other queries see all 1,515. The ruled travel cap becomes query 9 in a saved scenario, and the 10 mm tolerance becomes a number column ("length over the frame's rigid reference") with a visible maximum. This changes what the table holds, so it needs its own decision and pins.
- **Settings addressed to a set of parts.** `data/start_compare.toml` lists sag for twelve fork IDs to say "15% at 100 and 110 mm, 20% at 120, 25% at 130". A group of fork conditions is a reusable way to name a set of parts, so sag could later be written per group. Not needed now, and it reuses the group type.
- **Conditions on groups** ("frames where both a rigid fork and a SID reach"). A separate clause after grouping, as `HAVING` is in SQL. It doesn't touch the filter.
- **An expression spelling.** If nested queries turn up, a `where` string can be added that parses to the same internal predicate. The condition for that being cheap: the engine should evaluate a small predicate tree built from the decoded structs, not walk the structs directly. That costs a few lines now.

### Why it beats the others

- **Against Design 1:** it is Design 1 plus the two group kinds, and those are what make "rigid, or my SID", finalist lists, near misses, and Matt's PBJ ruling expressible. Each is a question already in the docs.
- **Against Design 2:** it keeps what named sets get right (a category word like `rigid` selects a class of parts, and `product` is just another attribute) without one list of strings standing for IDs, classes, and numbers, and without a second mechanism for figures.
- **Against Design 3:** it covers every surveyed query while staying inside the typed decoder, the generated field reference, form controls without JavaScript, and the by-slot manipulation that `/bike` and row links rely on.

### Weaknesses

- **One level of OR.** Two independent choices ("rigid or SID" and also "Krampus or Seven") must be multiplied out into four alternatives.
- **A real gap in exclusions.** Exclusions apply to the whole filter, not inside one alternative. "Rigid forks except the ENVE, or anything on the Krampus" can't be said if an ENVE on the Krampus should stay. Naming the frame in the exclusion group covers the cases I could construct from the docs, but the form is not complete in the logician's sense.
- **No column-to-column comparison.** Each one that matters needs a derived column written in Go. I think that is right for this tool, but it is slower than typing an expression.
- **Inclusive bounds only.** "Over 110 mm" is `min = 111`, which leans on travel coming in steps. If a continuous figure ever needs a strict bound, the number condition needs two more fields.
- **Long URLs.** Query 6 is 257 characters against 187 for the expression. Labels are an extra thing to invent, though they make errors readable.
- **A long column list.** Around fifty part columns plus the figures. The generated reference carries it, but it is a lot of help text.
- **The column list is Go, not data.** A new catalog attribute is filterable only after a struct field and a column entry are added. That is true of the part schema too.

### What would change my mind

- Two or more real questions that need nesting or a column-to-column comparison no sensibly named column covers. Then add the expression spelling.
- Matt deciding pages will never expose filters, or relaxing the works-without-JavaScript rule. Most of the expression's cost is the pages.
- Evidence that agents get the structured form wrong more often than a SQL subset. I expect the opposite, but it is checkable once both exist.

## 6. Answers to the earlier reviewers

- **Pass 3, finding 4, and synthesis Open Question 10** proposed adopting coverage's vocabulary (`rigid`, `suspension`, a travel, a model ID, a variant ID) as the include form for every slot, with `product` and `generic` as class words. I disagree. It is Design 2: it can only union, it can't state a range, it puts three kinds of value in one list, and it leaves figures to a second mechanism. Two things in it are right and are kept: product-or-generic is an attribute, not its own filter, and "rigid or this ID" must be easy.
- **Synthesis M20** said travel can't select rigid forks because a rigid fork has no travel figure. With travel as 0 mm and kind as its own column, both selections are direct.
- **Pass 6, finding 8,** proposed letting a part filter test catalog attributes as well as IDs. I agree and go further: the same conditions cover figures, so the cutoff clause merges in. Its finding 1, that a cutoff and a filter on stem length disagreed, is the best evidence for one mechanism.
- **Pass 3's merge analysis** said "part filters and cutoffs are one role" but that "slots and figures should stay separate". I agree with the first and not the second, for the reason given under "Why one mechanism".
- **Synthesis "Goal drift"** called attribute filters on any slot "a new filter language" and offered to keep to the fork vocabulary. Under PRINCIPLES.md that offer is the patch Matt objected to. It is also not a new language: it is the minimum-and-maximum shape cutoffs already had, applied to more columns, plus value lists the filters already had.

## 7. What this overturns and confirms

**Overturns or changes.**

- **[QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md):**
  - pipeline steps 1 and 2 become one filter step;
  - "Filters, for every slot: include, exclude, maker" and the "Cutoffs" section are replaced by the filter above;
  - the outcome filter becomes a condition on the outcome column;
  - stem length, stem angle, and spacer stack leave the figure list for part and adjustment columns;
  - "product or generic" stays as data and becomes the `origin` column;
  - grouping and the per-group limit could take columns, with a slot name standing for its `id` (decision 9).
- **Coverage's `filter.fork` vocabulary** (`internal/query/coverage_forks.go`) is retired for the fork condition group, so all commands share one vocabulary. The design's Non-Goal for coverage already lets it gain part choices.
- **[compare-fork-options.md](../compare-fork-options.md), "Query and results":** `fork_scope=…` and the overloaded `fork=` value are replaced by pair columns and ordinary conditions, and an unknown travel is no longer an error.
- **AGENTS.md, "One role per key", Filter:** "different filter keys combine with AND, and repeats of one key with OR" stays true and gains alternatives and exclusions. A small wording change through `docs/UPDATING_AGENTS.md` when it lands.
- **The catalog's offering rules as join conditions,** if decision 7 is taken.
- **`size` as a slot of its own,** if decision 4 is taken.

**Confirms.**

- No SQL engine and no query language (the design's Non-Goal), with reasons now recorded.
- Strict typed decoding at the boundary; the dotted key order "section carries the role, field is quantity then unit".
- Rows are the candidates plus the query's definitions, and no key selects them; a definition adds an option and a filter selects it.
- An emptied slot gives no rows; an ID that exists nowhere is a typed error (HANDOFF's loose end, generalized).
- Missing figures drop a row under a positive condition, as decided for cutoffs.
- All ten slots are filterable, and a second option in any slot needs no engine change.
- v2 parity: `[include]`, `[exclude]`, `[maker]`, `fork_kind`, `status`, and `[bounds]` each map to conditions here.

**How the slices change.**

- **Slice 3** becomes "columns and the filter clause": the typed column list, the base group over figures and over the part columns of the slots that exist then, the outcome as a category column, and order keys drawn from the number columns.
- **Slice 4** takes its grouping keys from the column list.
- **Slice 5** is unchanged, except that the product-or-generic field is named for the `origin` column.
- **Slice 6** adds each new slot's columns in place of include, exclude, and maker filters; moves `build.seatpost` to `filter.seatpost.id`; adds alternative and exclusion groups; and switches coverage to the shared fork conditions.
- **Slices 0, 1, 2, and 7** are unaffected. The brute-force oracle applies the filter to each materialized row literally, which is a few lines.
- **Deferred Follow-Ups** gain: pair columns with the fork scopes; moving the offering rules out of the join; settings addressed to a group; conditions on groups; the expression spelling.

## 8. Decisions for Matt, in order

1. **One filter clause over one column list, merging part filters and cutoffs?** Recommend yes. Everything else depends on it.
2. **Typed condition groups, or an expression string?** Recommend typed groups, with the engine evaluating a small internal predicate tree so an expression spelling can be added later without a redesign.
3. **Alternatives and exclusions: in this phase, and as labeled sections?** Recommend yes to both, in slice 6. Labeled sections work on today's codec. The other shape, TOML arrays of tables, needs indexed URL keys, which the codec refuses today.
4. **Identity: `id` names exactly one installable part, and `model` is a separate column, in every slot?** Recommend yes. With it: **is a size the frame's variant?** Recommend yes in meaning (a frame in a size is the frame slot's part). Whether queries keep a `size` section, and how a frame-and-size identity is spelled, are naming questions for later.
5. **Missing values: a condition on an absent value is false, exclusions keep such rows, and rigid travel is 0 mm, not absent?** Recommend yes to all three. The second is a stated departure from SQL's `NOT`.
6. **Errors: an identifier that names nothing is an error, and a number that matches nothing is an empty result?** Recommend yes. It reverses the unknown-travel error in `compare-fork-options.md`.
7. **Pair facts as columns, and the catalog's curated offering rules moved out of the join?** Recommend accepting the model now and building it with the deferred fork-scope work. Moving the rules grows the table from 902 to 1,515 frame, size, and fork rows; the starting queries would carry a condition that keeps today's rows. Matt's travel ruling and the 10 mm tolerance would become visible filter values.
8. **Coverage adopts the shared fork conditions and its `filter.fork` words are retired?** Recommend yes, in slice 6.
9. **Grouping and the per-group limit take columns, not only slots?** Recommend yes. "Best build per frame for each fork kind" is `[frame.model, fork.kind]`, which is most of the frame decision's rigid-and-SID gate.
10. **Does the Goal's "simplicity over generality" need rewording** now that PRINCIPLES.md asks for a general mechanism? Only Matt changes the Goal. I recommend leaving it and treating PRINCIPLES.md as the reading for query work, unless the two keep colliding.
11. **Record the later items** (settings addressed to a group, conditions on groups, the expression spelling) under Deferred Follow-Ups? Recommend yes, once decisions 1 to 3 are made.

## What I could not settle

- **How much the expression form would really cost the pages.** I argued it from the no-JavaScript rule and did not build a page.
- **Whether moving the offering rules out of the join changes any pinned answer** beyond the row counts. I measured the pair counts, not the fits.
- **The frame-and-size identity's spelling.** Size names contain spaces ("S 63cm"), and the codec forbids "." in map keys, which already affects fork IDs used as sag keys.
- **Whether exclusive bounds are needed.** No surveyed query needs one on a continuous figure.
- **The estimates of 350 to 450 and 500 to 700 lines** are scaled from a prototype of nine columns and are judgment.
