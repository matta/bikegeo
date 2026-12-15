# Pass 11 — How a query chooses parts

Use **one typed yes-or-no question about each setup**. Let it combine facts about a part, facts about a combination of parts, and figures calculated for the setup. Write that question once as a small Boolean expression in the query's `filter` field. Keep the bicycle calculations, the rules for what can be assembled, and the choice of which facts to publish in Go.

The deciding example is “show rigid builds with at least 85 mm of dynamic trail, or builds using my SID 110 with at least 90 mm.” The rider wants one ordered result. Two independent lists of acceptable forks and acceptable trail values lose which limit goes with which fork. A single condition also works for “only my SID” and for the same question about stems, posts or wheels.

This is a proposal for the Go workbench at `4dccb7d`. The spellings are provisional. Today's CLI does not accept these queries.

For a quick read, start with [the proposed syntax](#4-one-boolean-condition), [the worked examples](#more-queries-in-the-recommended-design), [the prototype results](#what-i-tested) or [the decisions](#decisions-for-matt-in-order).

## What people want to choose

### Forks first

- **Reproduce a bike.** Matt needs one specific configuration on the rear-chip Fenrir L. The measured SID at 110 mm, the same fork configured for 100 or 120 mm, and any fork with 110 mm travel are three different requests. A setup also needs its seated sag. Repeating the query at a different sag changes the setup's figures while the fork keeps its identity. The [measurement record](../RIDER_FIT.md) distinguishes the 16 mm measurement from a scenario expressed in percent.
- **Shop or transfer equipment.** Keep a particular fork across frames, try either position of the Lithic, or keep just its 495/44 position. Restrict suspension alternatives by travel, steerer, rake and static axle-to-crown. For rigid alternatives ask for an assigned length class or an actual length interval. The [fork data](../../data/forks.toml) put both 490/44 and 492/52 ENVE positions in class 495. Filtering for exactly 495 mm would miss both.
- **Understand the difference a swap makes.** On the Hayduke S4, compare the SID 120 with specific Fox options and a potential 495/44 rigid fork. On the Krampus XL, try the three SID travels and look for passing cockpits as sag changes. On the PBJ, keep L and XL and see the near misses. The [frame investigation, sections 2–4](../FRAME_DECISION.md) needs both static specifications and dynamic axle-to-crown, plus the freedom to retain a failed fit. Selecting only successful fits would erase the evidence on the PBJ.
- **Shop for a complete bike.** The [fork scenarios](../compare-fork-options.md) ask for all allowed combinations, the exact configurations sold with each frame (with an identified substitute for a bare frame), the classes represented by those configurations, and the combinations the maker supports. A second condition such as “suspension only” applies inside each scope. A fork can be sold on one frame and merely usable on another.
- **Likely as the catalog grows.** A rider will want to compare an owned fork against a shortlist of purchasable alternatives, exclude one position of an adjustable model, or admit a different trail interval for a rigid swap. A shop might want a particular axle standard or a weight ceiling. Those last two need new sourced data. The example thresholds in this report illustrate queries, with no claim that Matt prefers them.

### Other choices

- **Frame and size.** A rider might ask for all Seven frames, just the rear-chip Fenrir, a set of model years, sizes in a band of chart reach and stack, or exactly Krampus XL and PBJ L. Those two models both carry L and XL. Two independent multi-selects yield four frame sizes. Size labels like `S4` and `S 63cm` have no useful shared numeric order. Compare chart dimensions separately from leveled dimensions on the assembled bike. See [frames](../../data/frames.toml) and [the chart and installed frame methods](../../internal/catalog/frame.go).
- **Lower cup and upper headset.** A mechanic may want EC44 with a particular stack, the actual measured cup, or any compatible cup with a low enough stack. A thinner upper cover can change the same cockpit. Retain the separate identities even if two parts give identical stack. The current [cup chooser](../../internal/catalog/lower_cups.go) picks a typical standard, while [CheckSHIS](../../internal/parts/fork.go) checks a physical joint. There is a real difference on a 44 mm bore with a straight steerer.
- **Seatpost and saddle.** Matt wants the ShockStop PRO alone, the Drop Best configuration, or both, holding the same SQlab 610 fixed. Other plausible selections include only commercial posts, any linkage post, a static setback band, enough shaft insertion, or a saddle with longer usable rails than the clamp footprint. A mechanic might ask for sizes with a published insertion limit, then inspect the calculated room. A published limit and a usable estimate answer different questions. See [posts](../../data/seatposts.toml), [components](../../data/components.toml) and the [frame insertion estimate](../../internal/parts/frame.go).
- **Stem, spacers and handlebar.** A rider can name an exact oriented stem, compare the old 80 mm length with 110 mm, try 60–90 mm stems over a signed angle interval, or allow a tall spacer stack only with a particular stem. A future second bar could be compared by clamp-to-grip offset with the same grip convention. The [Persuader measurement](../../internal/catalog/handlebars.go) fixes the orientation for that dimension. The fitted hand miss also depends on the frame, fork and other parts. See the [stem options](../../data/stems.toml) and [rider history](../RIDER_FIT.md).
- **Wheels.** Today the shared wheel specifies a representative radius. A rider might choose a wheel and tire combination by ID, try a range of radii, then filter on dynamic trail or BB height. If front and rear choices separate, “same item at both ends” and “equal outside radii” will sometimes select different pairs. The [v2 scenario](../../v2/crates/analysis/src/scenario.rs) already has two roles pointing into one inventory.

### What a single setup can tell us

- **One row suffices** for “the fork and frame are sold together”, “at least 5 mm to each rail stop and a reached fit”, or “at most 20 mm of spacers unless this is my existing stem”. One row can also compare two columns, such as the frame's published insertion capacity against the post's own maximum.
- **Two rows may be necessary** for “which frame sizes work with both a rigid fork and a SID?” This is a real gate in [section 6](../FRAME_DECISION.md#6-suggest-next-avenues-of-investigations). A row has one fork. AND finds none, OR finds either, and keeping the best row per size may discard the only witness for one side. For now, run the same fit gates twice, once per fork requirement, keep one witness per frame and size on each side, and intersect those keys. Include seatpost or other identities in the keys if they must stay fixed. Use complete results before limits, split by frame if the cap intervenes, and retain both witnesses. For the historical question apply the landmark gates in coverage, as [narrowing](../../cmd/narrowing/main.go) does. A single reached setup does not prove coverage of a band.
- **If that becomes routine**, add a separate operation that requires a matching row for each condition within a group of filtered rows, before picking representatives. It could reuse the same conditions, just as two SQL `EXISTS` tests can use the same column vocabulary. This also covers “works with both bars” and “works with and without the adapter”.
- **Possible, lower priority.** Shared lists of owned equipment, price and weight budgets, or maker-specific kit bundles need ownership, currency, mass or bundle facts. Pairwise sale records alone cannot establish that a frame, fork and bar occurred in the *same* complete bike. That takes a common offering record.
- **Outside this selection problem.** Generating parts from a continuous range, inferring interchangeability from a display name, arbitrary formulas over raw catalog files, calling external inventory services and optimizing a score across rides all need another source of rows, new domain rules or another analysis. SQL can express many useful comparisons once the facts exist. It cannot supply missing measurements. Keep those tasks out of the filter.

## What the table means

A part option is one mountable configuration, with a key and typed facts. A slot is the role that option fills. A row binds one option for each role, including a size belonging to its frame, plus the adjustments and computed results for that setup. Joining the allowed choices can rule out combinations. Selecting rows can only remove more. The engine can calculate the same answer without constructing this table.

There are four useful kinds of fact.

- **Identity.** An exact ID denotes one concrete option in the slot's inventory. A model ID denotes a family of configurations from a declared relation. A label is display text unless the schema explicitly gives it a selection meaning, as for size. Repeating the same part in two conditions never creates two copies of its row.
- **Attributes.** A field may be an ID, an enumerated category, a Boolean, a number with its unit and meaning, or a label from an identified vocabulary. Its type controls the comparisons it accepts. Facts about the chosen stem include its length and signed angle. Its angle magnitude can be a separately published figure.
- **Relationships.** Some facts need several keys. A sale belongs to a frame version, a size if it matters, and an exact fork configuration. Publish a Boolean telling whether such evidence exists. Three matching sale records still produce one answer for the setup. A label such as “sold” on the fork would answer the wrong question.
- **Calculated figures.** Dynamic trail, saddle room at target BRP height, rail margin, grip miss and outcome depend on a built or fitted row. Some vary with very few parts. The number of dependencies affects when an engine can test a condition. It does not give the rider a second way to ask for a maximum.

One field should have one meaning everywhere it appears. In particular there should be just one stem length, accessible for filtering, ordering and display. “Stem length up to 100 mm” should have the same answer however early the engine happens to check it.

## Four ways to write the same searches

The tests for each design are the same.

- **A.** On the Binary Havok L, give one example per allowed position of the Lithic Carbon Mountain model. The 495/44 position should survive. The 498/51.5 position exceeds the frame's rigid length allowance.
- **B.** Give one example per fork and commercial seatpost, excluding travel over 110 mm by negating that comparison. Only forks with known travel up to 110 qualify. This deliberately tests what a negative condition does to rigid forks.
- **C.** Give one example per frame, size and fork with the separate dynamic trail floors for rigid forks and the SID 110. This tests whether a choice of hardware can change a requirement on a calculated figure.

These are complete proposed table queries. Each TOML block is followed by its URL query string, including the initial `?`. They use the [design's](../QUERY_CLAUSES_DESIGN.md) allowance for no fit targets, leave the saddle unplaced, and keep the current pitch and oval inputs explicit even where unused. `distinct` asks for one representative per listed combination. With no secondary order, the choice among peers is immaterial here. A returned stem in these examples is not a recommendation. The sag entries cover the eligible suspension forks in this checkout. Later additions may require further entries.

### 1. Typed fields for each attribute

Give each published field the relevant subset of inclusion, exclusion, lower bound, upper bound and presence. Lists of accepted values mean any member. All conditions must pass, including exclusions. Each bound requires a present value. B can therefore use an inclusive maximum. The fields for a relationship would look just like other fields.

**A works directly.**

```toml
filter.frame.id = ["binary-havok"]
filter.size.label = ["L"]
filter.fork.model_id = ["lithic_carbon_mountain"]
distinct = ["fork"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
```

```text
?distinct=fork&filter.fork.model_id=lithic_carbon_mountain&filter.frame.id=binary-havok&filter.size.label=L&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0
```

**B works directly.**

```toml
filter.seatpost.origin = ["product"]
filter.fork.travel_mm.max = 110
distinct = ["fork", "seatpost"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
settings.sag_pct.sid_d1_100 = 15
settings.sag_pct.sid_d1_110 = 15
```

```text
?distinct=fork&distinct=seatpost&filter.fork.travel_mm.max=110&filter.seatpost.origin=product&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0&settings.sag_pct.sid_d1_100=15&settings.sag_pct.sid_d1_110=15
```

**C needs two requests.** Here and in the next design, combine the two disjoint results by their keys. This works because the group includes the fork and the question asks for no overall cut. For a single best setup per frame across both alternatives, a client would also have to compare winners under the same order. Applying a global cap independently and concatenating would change the answer.

```toml
filter.fork.kind = ["rigid"]
filter.dynamic_trail_mm.min = 85
distinct = ["frame", "size", "fork"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
```

```text
?distinct=frame&distinct=size&distinct=fork&filter.dynamic_trail_mm.min=85&filter.fork.kind=rigid&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0
```

```toml
filter.fork.id = ["sid_d1_110"]
filter.dynamic_trail_mm.min = 90
distinct = ["frame", "size", "fork"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
settings.sag_pct.sid_d1_110 = 15
```

```text
?distinct=frame&distinct=size&distinct=fork&filter.dynamic_trail_mm.min=90&filter.fork.id=sid_d1_110&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0&settings.sag_pct.sid_d1_110=15
```

This is the easiest choice for a person using checkboxes and number inputs, and for an agent discovering fields through `document.Fields`. Unknown paths and wrong literal types can fail in the codec. The resolver checks IDs, categories and nonempty intervals. A valid empty intersection stays empty. Each new attribute needs its field shape, documentation and matching rule. There is no place to keep a pair of alternatives together, even for Krampus XL or PBJ L. Separate part and figure sections would have the same limitation.

### 2. Named sets of parts

Define a set within one inventory by a list of IDs or conditions on that inventory. Name sets in a slot's selection, taking the union of the named sets and subtracting any excluded sets. Resolve their contents against the catalog plus local definitions before assembly. Names are local here. Persisted libraries could come later. Size is a label filter within the selected frames. Whole-setup bounds still apply to every selected combination.

**A names two sets.**

```toml
sets.frame.havok.id = ["binary-havok"]
sets.fork.lithic.model_id = ["lithic_carbon_mountain"]
filter.frame = ["havok"]
filter.size = ["L"]
filter.fork = ["lithic"]
distinct = ["fork"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
```

```text
?distinct=fork&filter.fork=lithic&filter.frame=havok&filter.size=L&sets.fork.lithic.model_id=lithic_carbon_mountain&sets.frame.havok.id=binary-havok&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0
```

**B names the commercially available posts and short-travel forks.**

```toml
sets.seatpost.retail.origin = ["product"]
sets.fork.short.travel_mm.max = 110
filter.seatpost = ["retail"]
filter.fork = ["short"]
distinct = ["fork", "seatpost"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
settings.sag_pct.sid_d1_100 = 15
settings.sag_pct.sid_d1_110 = 15
```

```text
?distinct=fork&distinct=seatpost&filter.fork=short&filter.seatpost=retail&sets.fork.short.travel_mm.max=110&sets.seatpost.retail.origin=product&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0&settings.sag_pct.sid_d1_100=15&settings.sag_pct.sid_d1_110=15
```

**C still needs two requests.** A set containing the two kinds of forks would lose their respective trail floors.

```toml
sets.fork.fixed.kind = ["rigid"]
filter.fork = ["fixed"]
filter.dynamic_trail_mm.min = 85
distinct = ["frame", "size", "fork"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
```

```text
?distinct=frame&distinct=size&distinct=fork&filter.dynamic_trail_mm.min=85&filter.fork=fixed&sets.fork.fixed.kind=rigid&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0
```

```toml
sets.fork.mine.id = ["sid_d1_110"]
filter.fork = ["mine"]
filter.dynamic_trail_mm.min = 90
distinct = ["frame", "size", "fork"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
settings.sag_pct.sid_d1_110 = 15
```

```text
?distinct=frame&distinct=size&distinct=fork&filter.dynamic_trail_mm.min=90&filter.fork=mine&sets.fork.mine.id=sid_d1_110&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0&settings.sag_pct.sid_d1_110=15
```

This wins for repeated questions about “my kit”, “the shop shortlist” and “anything except the one I returned”. Explicit membership freezes IDs. A set defined by attributes tracks new options. Require a known name in the right inventory, validate unused definitions too, and distinguish a misspelled member from a live set that happens to match nothing. Keep definitions independent to avoid cycles.

There is a subtle cost to turning conditions into finished sets. Subtracting the set of forks over 110 mm from *all forks* includes rigid forks. Negating the comparison in B does not. A user must know whether a missing fact was discarded while forming a set. A web picker for existing sets is simple, but editing, saving and explaining membership is extra work. A set of **pairs** could preserve “sold with this frame”. Once we also need sets of completed setups with trail limits, we are defining queries again. I'd keep names as a possible convenience for repeated lists of IDs.

### 3. Common conditions plus alternative records

Keep design 1 and add a map of named alternatives. All common conditions must pass and at least one alternative must pass when the map is supplied. Each alternative is another conjunction. Its name is just a document key. Reject an empty map or arm. Two passing arms retain one row. The keys make the dotted URL unambiguous without indexing a list of tables.

**A uses only common conditions.**

```toml
filter.frame.id = ["binary-havok"]
filter.size.label = ["L"]
filter.fork.model_id = ["lithic_carbon_mountain"]
distinct = ["fork"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
```

```text
?distinct=fork&filter.fork.model_id=lithic_carbon_mountain&filter.frame.id=binary-havok&filter.size.label=L&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0
```

**B also uses only common conditions.**

```toml
filter.seatpost.origin = ["product"]
filter.fork.travel_mm.max = 110
distinct = ["fork", "seatpost"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
settings.sag_pct.sid_d1_100 = 15
settings.sag_pct.sid_d1_110 = 15
```

```text
?distinct=fork&distinct=seatpost&filter.fork.travel_mm.max=110&filter.seatpost.origin=product&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0&settings.sag_pct.sid_d1_100=15&settings.sag_pct.sid_d1_110=15
```

**C fits one request.**

```toml
any.fixed.fork.kind = ["rigid"]
any.fixed.dynamic_trail_mm.min = 85
any.mine.fork.id = ["sid_d1_110"]
any.mine.dynamic_trail_mm.min = 90
distinct = ["frame", "size", "fork"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
settings.sag_pct.sid_d1_110 = 15
```

```text
?any.fixed.dynamic_trail_mm.min=85&any.fixed.fork.kind=rigid&any.mine.dynamic_trail_mm.min=90&any.mine.fork.id=sid_d1_110&distinct=frame&distinct=size&distinct=fork&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0&settings.sag_pct.sid_d1_110=15
```

This is the **strongest alternative**. It catches typos at paths like `any.mine.dynamic_trail_mm.min`, keeps the same presence and interval rules as design 1, and can use an “add alternative” button on a GET form. The resolver needs to check all records, including ones the common conditions rule out. It can compile them to the same tests as design 4. The codec work for maps of records also benefits part definitions.

The difficulty is independent choices. Suppose either Krampus XL or PBJ L is acceptable, either of the two trail rules applies, and the cockpit must be either short with little rise or longer with fewer spacers. With one level of alternatives that takes **eight records**. The three decisions each have two branches, and no branch is common to all eight. Editing one trail floor means finding four copies. Negating an entire combination requires rewriting it into alternatives, taking care with absent values. Comparing two fields takes another operand form. Allowing nested groups fixes the duplication but introduces a recursive document format with a dotted path for every node.

### 4. One Boolean condition

Give the reader parentheses, `and`, `or` and `not` over typed comparisons. A field can belong to a part, a relationship or the computed setup. This lets an author keep the three decisions above as three parenthesized pairs joined by `and`. There is no need to expand them for evaluation.

**A distinguishes a family from a specific position.**

```toml
filter = 'frame.id = "binary-havok" and size.label = "L" and fork.model_id = "lithic_carbon_mountain"'
distinct = ["fork"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
```

```text
?distinct=fork&filter=frame.id+%3D+%22binary-havok%22+and+size.label+%3D+%22L%22+and+fork.model_id+%3D+%22lithic_carbon_mountain%22&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0
```

**B expresses the negative condition directly.** In everyday use I would write `fork.travel_mm <= 110` here.

```toml
filter = 'seatpost.origin = "product" and not (fork.travel_mm > 110)'
distinct = ["fork", "seatpost"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
settings.sag_pct.sid_d1_100 = 15
settings.sag_pct.sid_d1_110 = 15
```

```text
?distinct=fork&distinct=seatpost&filter=seatpost.origin+%3D+%22product%22+and+not+%28fork.travel_mm+%3E+110%29&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0&settings.sag_pct.sid_d1_100=15&settings.sag_pct.sid_d1_110=15
```

**C keeps each limit beside the fork it applies to.**

```toml
filter = '(fork.kind = "rigid" and dynamic_trail_mm >= 85) or (fork.id = "sid_d1_110" and dynamic_trail_mm >= 90)'
distinct = ["frame", "size", "fork"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
settings.sag_pct.sid_d1_110 = 15
```

```text
?distinct=frame&distinct=size&distinct=fork&filter=%28fork.kind+%3D+%22rigid%22+and+dynamic_trail_mm+%3E%3D+85%29+or+%28fork.id+%3D+%22sid_d1_110%22+and+dynamic_trail_mm+%3E%3D+90%29&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0&settings.sag_pct.sid_d1_110=15
```

This costs a parser, type checking inside a string, a field reference and a way to edit groups on the web. An agent has to quote the expression correctly as well as serialize TOML. I find the dotted fields easier to read in an encoded URL. In exchange, common requirements appear once, related conditions stay together, and negative and cross-field comparisons have a single meaning. The same test can be used before ordering and grouping in all four designs. The difference is which tests an author can actually state.

**Why stop here?** Full SQL over published tables could naturally answer the two-witness question, support reusable relations and aggregate across rows. But the caller would still need typed bike settings, validated IDs, domain errors, argument binding, controlled access to the solver and a null-free readout. A SQL dependency also changes the [runtime dependency boundary](../../Makefile). There is no measurement here of the cost of embedding a database. My reason to decline it is scope. Today's choice requires only a condition over a fixed row. Reconsider if joins across results, aggregation and reusable subqueries become routine workbench tasks.

## Recommended contract

### Identify the part before comparing it

- **Concrete choice.** `fork.id`, `stem.id` and other part IDs use exact, case-sensitive equality within their inventory. Filters, settings, grouping, anchors and inspection links use the same concrete identity. A known ID is valid even where no frame offers it. An ID of another type is an error. Product names and numbers embedded in IDs carry no semantics.
- **Model.** `fork.model_id` matches configurations assigned to that catalog model, intersected with the choices actually offered. `fork.id = "lithic_carbon_mountain"` is a field error naming the concrete IDs and suggesting `fork.model_id`. The single-position `sid_d1_110` can be both a model ID and an exact ID. Its field selects which meaning. Today's three SID travel entries are three models in [forks.toml](../../data/forks.toml). Use `fork.id in ("sid_d1_100", "sid_d1_110", "sid_d1_120")` for those exact options. A future family spanning those models needs an explicit membership fact. Prefix matching would silently admit a new generation.
- **Stable keys.** [VariantID](../../internal/catalog/forks.go) currently derives an ID from the number of variants and sometimes the dimensions. A second variant can rename the first, and correcting a measurement can rename it again. Persist the current concrete IDs on the variant records before saved scenarios rely on them. Keep the first ID when adding a sibling. Use a new ID when replacing the actual configuration. Reject duplicate concrete IDs within an inventory and collisions between a local ID and a catalog ID there. Reserve catalog model IDs from local use too, to prevent an exact choice from being mistaken for a family. Existing singleton overlaps within the same catalog model are intentional.
- **Dotted keys.** Literal values may contain a dot. The existing rigid ID `lithic_carbon_mountain-498x51.5` already does. [Unflatten and Flatten](../../internal/document/dotted.go) treat dots as path separators. Require nonempty, unpadded, dot-free identifiers wherever the ID will become a map key, including local definitions and catalog suspension configurations used for sag. Validate at ingestion. Give a new fractional-length suspension option a stable dot-free key. A blanket ban on dots in all existing IDs would break a real rigid option.
- **Frame and size.** `frame.id` selects a frame record including the chip position as represented today. `size.label = "L"` compares the printed label across frames. Check that the label exists somewhere in the inventory. A known label combined with a frame that lacks it gives no row. The identity used by grouping on `size` alone is the pair of frame ID and size label, so two manufacturers' L frames stay distinct. Size takes its product classification from its frame. There is no independent size maker.
- **Source and brand.** Let `origin` be one of `"product"`, `"generic"` or `"query"`, respectively a catalog product, a catalog stand-in and an option supplied here. A measured copy of a commercial item is still a query option. A sourced manufacturer field identifies a brand. The current fork's `FrameMaker` restricts which frames offer it and cannot reliably identify the fork manufacturer.
- **Definitions.** Validate all complete local parts with the same constructors as catalog options, before resolving conditions. Union their options into the appropriate inventories by ID. Defining two identical geometries under different IDs creates two choices. Matching by origin, physical kind, dimensions or ID can include either. A local part inherits no model, commercial class or sales history from matching dimensions. A local frame in future would bring its own sizes. Keep identity, facts and assumption notes with the resolved choice so a result can reproduce the actual configuration.

### What the fields mean

Publish a closed list of fields. Each entry tells the reader its type, unit, reference or load state, when it exists, the commands on which it is meaningful and the operations it accepts. Keep this list separate from the shape of JSON and from the TOML used to ingest data.

- Publish IDs and origin on all part inventories, size labels, supported categories and the sourced facts used above. Useful first fields include frame manufacturer and year, chart reach and stack by size, fork model, kind, travel, rigid class, steerer, static length and rake, both headset stacks, lower cup standard, post kind, static setback, insertion bounds and clamp length, saddle rail length, stem length, signed angle and clamp height, bar grip offsets and wheel radius. Where data is absent, decide whether that absence itself is a meaningful fact before publishing the field.
- Use names that distinguish the measurement. In [seatposts.go](../../internal/catalog/seatposts.go), `SetbackMm()` returns a dynamic offset. A static setback selector must read the static fact. `size.published_max_insertion_mm` is absent where the chart supplies none, even when the solver computes a limit. Keep an estimated limit visible as an assumption wherever it affects a result. A filter on chart reach cannot silently switch to installed reach.
- Publish status, spacer stack, dynamic axle-to-crown, trail, grip miss, BRP miss, adjustment room and the other agreed setup figures through the same vocabulary. Use one definition of each scalar shared with order. A new scalar has to carry its unit and absence rules. A new part attribute need not automatically gain an ordering or grouping operation. Grouping on a slot continues to use identity.
- **Slot comparisons** require the same ID domain, enum domain, or compatible numeric quantities. Ordinary lengths in millimeters can be compared. Percentages, normalized grip error and lengths cannot be mixed. Distinguish chart angles, signed stem angles and headings even though all use degrees. Reject a comparison between `fork.id` and `stem.id`. When wheel roles split, `front_wheel.id = rear_wheel.id` is well typed if both use the same inventory. The current shared wheel provides only `wheel`.

### Combinations and evidence

First form the candidates. Keep [catalog offerings](../../internal/catalog/frame.go), [static fork limits](../../internal/catalog/fork_limits.go), physical mating and stated adjustment limits separate from optional requests about those candidates.

- For catalog frame and fork pairs retain the curated offering rules, including directional rigid substitutions, frame-maker restrictions and the PBJ's separate 110 mm ruling. A query-defined fork joins by physical compatibility and the frame's stated limits as settled in the [handoff](HANDOFF.md). Adding a local cup does not turn two catalog parts into a local frame and fork pair. A selected alternative cannot waive a joint failure or a maximum travel.
- Preserve today's typical cup offering for ordinary catalog rows. Offer additional catalog cups in that standard when present. Test a complete local cup against the actual bore and steerer. This leaves a separate policy choice about widening *catalog* offerings to every physical standard that mates. Keep the present offering until that change is explicitly requested and its new rows are reviewed.
- **All compatible** needs no scope condition. This means all ordinary candidates, including eligible local options. For the historical catalog-only question also require catalog origin on the relevant parts.
- **Sold** means affirmative evidence of that supplied variant for that frame version and applicable size. **Fallback** identifies the deliberately chosen representative for a confirmed bare frame. The older page proposal's “sold with frame” control means sold OR fallback. Display which one matched. A gap in the sales survey never authorizes a fallback.
- **Same class** means there exists a sold or fallback configuration for that frame and size with the same positive suspension travel, or with the same assigned rigid class for a rigid fork. Determine the reference set before applying any query filters. A sold fork can witness class membership even if the user excludes that exact fork. The directional substitution that admits a rigid fork on the strength of suspension travel does not establish a shared class.
- **Supported** means sold or affirmatively covered by the documented maker specifications, including relevant minima and maxima. The El Jefe's short-travel possibilities and the tool's 10 mm rigid allowance show why merely surviving the broad limits is insufficient. Neither a fallback nor same class alone proves support.
- Use separate optional Booleans for these overlapping facts. True requires evidence. False requires a documented negative or a complete relevant survey with no match. Otherwise the value is missing. For an existential test one witness suffices even with a partial survey. For a local option leave supplied identity and fallback missing. A local suspension fork can match a known travel class. A local rigid fork without a class cannot. A documented dimensional support rule can apply to a local option if *all* the rule's facts are known. Never infer sale or support from copied dimensions alone.
- Until the [sales audit](../compare-fork-options.md#catalog-work) supplies those facts, reject the unavailable field. Once published, report incomplete evidence explicitly beside a scope-dependent result, including an empty one, so “no confirmed matches” cannot be read as “none were sold”. Show evidence status or the source of a fallback without counting excluded setups. This is additional metadata beyond the design's rows-only wording. Do not infer the survey from `listed_forks`, chart basis or brand. If a documented sale conflicts with a hard limit, flag the data conflict at ingestion. Filtering cannot repair it.

The same rule would let us expose a post-and-saddle clamp certification or the cups included with a headset. The engine sees an ordinary field. The code that owns the evidence decides how many parts it depends on.

### Expression and result rules

Keep the expression text at the document boundary. Decode once into a Go query struct, then parse and bind the expression in the shared resolver. Resolve every path to a closed field identifier and a typed accessor, and each literal to a value in that field's domain. Pass only the checked condition into analysis. Neither the physical core nor the per-row evaluator has to interpret text. The web form and the CLI must use the same resolver.

A table query has at most one `filter`. Omission keeps every candidate. Use a TOML string or one URL value. Follow the [document boundary](../../internal/document/document.go) for blank form controls, where an all-blank known URL key is absent and blanks alongside values are discarded. Reject an explicit empty TOML expression and repeated nonblank URL values. In the following grammar quoted words are literal tokens.

```text
condition  = conjunction { "or" conjunction }
conjunction = factor { "and" factor }
factor     = "not" factor | "(" condition ")" | test
test       = field comparison (literal | field)
           | field "in" "(" literal { "," literal } ")"
           | field "is" ("missing" | "present")
comparison = "=" | "!=" | "<" | "<=" | ">" | ">="
```

- Use lowercase keywords and exact dotted field names. Separate words with whitespace. Strings use double quotes and JSON escapes inside the expression. Numbers are finite signed decimals with optional fractional and exponent parts. Booleans are `true` and `false`. Parse to the end. No calls, arithmetic, comments, user-defined operators, bare ID words or implicit type conversions. Quote the expression as a TOML literal string where convenient. Percent-encode the URL once, including a literal plus in a stem ID as `%2B`.
- Offer equality, inequality and nonempty literal membership for all matching types. Use ordering comparisons only on numeric quantities. A range is two comparisons joined by `and`. Use exact unrounded values and no implicit tolerance. For measured values a rider can give a band. A repeated value inside a list has no extra effect. Express exclusions with `not (field in (...))`.
- **Three truth values, one retention rule.** A comparison with either operand missing gives unknown, including `!=`. Membership is the OR of equalities. Negation exchanges true and false and leaves unknown alone. False decides AND, true decides OR. In the other cases any remaining unknown gives unknown. Keep only true. Presence tests always return true or false. Hence a rigid fork fails both `fork.travel_mm <= 110` and `not (fork.travel_mm > 110)`. Use `fork.kind = "rigid" or fork.travel_mm <= 110` to include it. To include unclassified options while excluding a model, say `fork.model_id is missing or fork.model_id != "fox34_120"`.
- **Absence is local to the row.** The catalog's zero travel sentinel means rigid. The row has no travel value. A height-out-of-range setup retains its cockpit but has no BRP angle miss at the target height. A reached target has a miss of zero. Keep the existing status-tagged readout convention. Unknown here is internal to the condition and adds no JSON nulls. Where missing can mean several things, publish a reason field if the distinction matters.
- **Unavailable for the entire query** is a field error, including inside an impossible branch or a presence test. A hand miss needs a hand target, `grip_r` needs the oval too, and a saddle-dependent figure needs a stated or fitted saddle. An ordinary optional field remains legal even if every current row lacks it. A newly loaded catalog may change that. With no targets, reject a status condition and treat rows as peers on outcome.
- **Errors precede evaluation.** Decode the document, validate all parts, then resolve every field, operator, literal, closed category, model, ID and prerequisite, even under `not` or next to a condition that always wins. Report a typed field error with path `filter`, position within the decoded expression, offending text and expected domain. For example, `fork.travle_mm` is unknown, `fork.kind = "air"` is outside the category, and `stem.length_mm = "70"` needs a number. Validate named-set members just as strictly if names are added. Limit parser nesting and work with explicit, documented errors. Never truncate a condition.
- **No matches is a valid result.** A known option on the wrong frame, rigid AND positive travel, a known ID both included and excluded, or `stem.length_mm >= 90 and stem.length_mm <= 60` yields zero rows. Each comparison is valid. There is no inverted range *input* in this grammar. An explicit range control should reject inverted endpoints. A numerical comparison constant is a threshold, so `fork.travel_mm = 140` is legal even if no such fork exists. Defining that fork still fails the current [closed physical travel check](../../internal/parts/fork.go). This differs from validating a travel token against today's coverage menu. Avoid a satisfiability checker whose errors would change as the catalog grows.

### Settings, execution and incompatibilities

Settings determine the values a row would have. Filtering then decides whether to keep it. An engine can often rule out a part before doing any geometry. This distinction matters for sag. Requiring sag only for rows that pass a dynamic trail test would be circular.

1. Bind the entire condition first. For a tuple of part choices, evaluate the tests whose operands are intrinsic part or relationship facts, including genuinely absent ones. For each remaining test allow all its possible truth values independently, conservatively using true, false and unknown. Propagate sets of truth values through the Boolean operators by taking all combinations. An absent fact has the single value unknown. A value awaiting computation can still turn out true or false.
2. If true is impossible, this combination is outside the request. Otherwise check the joints and frame limits. For phase 6b, report distinct failed joint and participating part keys among these potential candidates, before fitting, ordering and cuts. Keep curated non-offerings separate from physical failures. A maker limit must still be checked and reportable, even if today's `ForkOptions` has already removed the variant. A failed assembly has no trail to test. The report means “these parts could not be assembled”, with no claim that an imaginary build passed the trail gate. Checking an explicit adjustment that fails at a joint belongs here as soon as its inputs are known.
3. Require sag for each suspension ID occurring in at least one surviving combination that could be installed before sag-dependent computation, plus any separately evaluated anchor. Require no sag for a rigid-only request. With `fork.id = "sid_d1_110" and dynamic_trail_mm >= 90` only that SID needs sag if offered. With `or` in place of `and` every offered suspension fork could qualify. A valid unused setting for a known suspension option stays unused. Reject an unknown ID or sag on a rigid fork. Keep the current range check on used sag values. Apply sag by exact ID in the resolver, including local IDs.
4. Compute the remaining figures and retain exactly the true rows. Order by outcome and the requested keys, keep the first per requested group, apply the per-group limit and then the overall limit. Preserve the shared 1,000-row error after the cuts and the agreed absence of funnel counts. Filters never create rows, promote a match, override a preference or run after picking winners.

This is a conservative rule for validation and diagnostics, independent of the chosen optimization. For example, contradictory *computed* tests can still require sag because their possible results are considered independently. The query then returns no rows. An engine can use a tighter proof to skip work but must preserve the same errors and diagnostics. The simple implementation can bind only the fields the condition mentions and cache outcomes by their input choices. There is no need to enumerate every spacer to decide a fork-only condition. Do not distribute AND over all ORs, or drop a row on the strength of one failed disjunct.

**One build** should keep exact part arguments as a convenient restricted selection. Resolve them to equality tests, allow omission only where one compatible choice remains, and give a typed error naming any missing, ambiguous or incompatible choice. Never use the first result of a broad expression as the requested bike. The alternatives page can issue its own table query by constructing a condition from the parts that stay fixed. This preserves the decision to remove `vary`. Generate inspect links from exact option IDs, needed local definitions, adjustments and settings, including the precise variant when a filter named a family.

**Coverage** counts fits across cockpits for a build. Filtering those cockpits would change the measure. Keep the current `coverage` interface and anchor behavior in phase 6a. In a separate migration let it accept the same condition over facts available on a coverage build, starting with the frame, size, fork and their relationships. Reject setup-only fields such as `stem.id` and `grip_r` there. Keep the fixed hardware arguments, uncertainty evaluation, frontier, order and limits specific to coverage. An anchor can be outside the selection. Its existence alone changes no membership. Computing a difference against it is distinct from asking to use that difference in a condition.

The existing [coverage decoder](../../internal/query/coverage_forks.go) can translate the legacy words into a single OR of validated comparisons. `all` means no restriction after validating its siblings. Translate a legacy travel only after its current catalog check. A legacy model means all its configurations and a variant means its one ID. Retain the reserved words in [fork ingestion](../../internal/catalog/fork_file.go) while legacy callers exist. Do a versioned switch or retire `filter.fork` with a named migration error when ready. A scalar `filter` and a nested `filter.fork` cannot coexist in one document. Never give that old key a second grammar.

## More queries in the recommended design

**Pair the right sizes with the right frames and keep whole fits.** This uses the measured dynamic targets, the post without the adapter, two exact SID choices, 5 mm of rail room each way and one best spacer choice by grip error per frame, size, fork and stem. It asks a new question. It does not reproduce the historical setback trial. Rail room does not establish that the hands can follow an adjusted saddle.

```toml
filter = '((frame.id = "surly-krampus" and size.label = "XL") or (frame.id = "sklar-pbj" and size.label = "L")) and fork.id in ("sid_d1_100", "sid_d1_110") and seatpost.id = "redshift_shockstop_pro" and status = "reached" and rail_margin_mm >= 5'
distinct = ["frame", "size", "fork", "stem"]
order = ["grip_r:asc"]
target.hands = "coupled"
target.brp.x_mm = -216.3
target.brp.y_mm = 722.4
target.grip.x_mm = 453.8
target.grip.y_mm = 743
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
settings.sag_pct.sid_d1_100 = 15
settings.sag_pct.sid_d1_110 = 15
```

```text
?distinct=frame&distinct=size&distinct=fork&distinct=stem&filter=%28%28frame.id+%3D+%22surly-krampus%22+and+size.label+%3D+%22XL%22%29+or+%28frame.id+%3D+%22sklar-pbj%22+and+size.label+%3D+%22L%22%29%29+and+fork.id+in+%28%22sid_d1_100%22%2C+%22sid_d1_110%22%29+and+seatpost.id+%3D+%22redshift_shockstop_pro%22+and+status+%3D+%22reached%22+and+rail_margin_mm+%3E%3D+5&order=grip_r%3Aasc&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0&settings.sag_pct.sid_d1_100=15&settings.sag_pct.sid_d1_110=15&target.brp.x_mm=-216.3&target.brp.y_mm=722.4&target.grip.x_mm=453.8&target.grip.y_mm=743&target.hands=coupled
```

**Try the hypothetical rigid fork beside the SID 120 on a Hayduke S4.** This illustrates a complete local 495/44 fork and a cup with an explicit stack. The steerer and stack are example inputs, with no claim about the actual Fork Yeah or a workshop measurement. The fork definition uses zero travel to identify a rigid fork, as the catalog does. Its selectable travel is still absent. Only the comparisons request those choices.

```toml
filter = 'frame.id = "esker-hayduke" and size.label = "S4" and (fork.id = "trial" or fork.id = "sid_d1_120") and lower_cup.id = "bench"'
distinct = ["fork"]
parts.fork.trial.steerer = "tapered"
parts.fork.trial.static_a2c_mm = 495
parts.fork.trial.rake_mm = 44
parts.fork.trial.travel_mm = 0
parts.lower_cup.bench.standard = "EC44"
parts.lower_cup.bench.stack_mm = 12
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
settings.sag_pct.sid_d1_120 = 20
```

```text
?distinct=fork&filter=frame.id+%3D+%22esker-hayduke%22+and+size.label+%3D+%22S4%22+and+%28fork.id+%3D+%22trial%22+or+fork.id+%3D+%22sid_d1_120%22%29+and+lower_cup.id+%3D+%22bench%22&parts.fork.trial.rake_mm=44&parts.fork.trial.static_a2c_mm=495&parts.fork.trial.steerer=tapered&parts.fork.trial.travel_mm=0&parts.lower_cup.bench.stack_mm=12&parts.lower_cup.bench.standard=EC44&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0&settings.sag_pct.sid_d1_120=20
```

**Shop a sold or fallback configuration with 100 mm travel.** This and the following query require the sales survey. Removing the parentheses would let any sold fork through under the precedence rules.

```toml
filter = '(frame_fork.sold = true or frame_fork.fallback = true) and fork.travel_mm = 100'
distinct = ["frame", "size", "fork"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
settings.sag_pct.sid_d1_100 = 15
```

```text
?distinct=frame&distinct=size&distinct=fork&filter=%28frame_fork.sold+%3D+true+or+frame_fork.fallback+%3D+true%29+and+fork.travel_mm+%3D+100&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0&settings.sag_pct.sid_d1_100=15
```

**Require both the sold or fallback class and maker evidence.** Keep rigid forks, excluding one exact Lithic position. A rigid substitution justified solely by the broad offering rules cannot pass.

```toml
filter = 'fork.kind = "rigid" and frame_fork.same_class = true and frame_fork.supported = true and not (fork.id = "lithic_carbon_mountain-498x51.5")'
distinct = ["frame", "size", "fork"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
```

```text
?distinct=frame&distinct=size&distinct=fork&filter=fork.kind+%3D+%22rigid%22+and+frame_fork.same_class+%3D+true+and+frame_fork.supported+%3D+true+and+not+%28fork.id+%3D+%22lithic_carbon_mountain-498x51.5%22%29&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0
```

**Check two part comparisons and keep a known data gap visible.** Among rigid builds, accept a published frame insertion limit that accommodates the post's maximum, or a missing published limit. Require a clamp shorter than the marked rail span. The setup must still pass its joint checks. This is a screen for available hardware, with no promise that a target is reachable.

```toml
filter = 'fork.kind = "rigid" and (size.published_max_insertion_mm is missing or size.published_max_insertion_mm >= seatpost.max_insertion_mm) and seatpost.rail_clamp_length_mm < saddle.rail_length_mm'
distinct = ["frame", "size", "seatpost"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
```

```text
?distinct=frame&distinct=size&distinct=seatpost&filter=fork.kind+%3D+%22rigid%22+and+%28size.published_max_insertion_mm+is+missing+or+size.published_max_insertion_mm+%3E%3D+seatpost.max_insertion_mm%29+and+seatpost.rail_clamp_length_mm+%3C+saddle.rail_length_mm&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0
```

**Combine two kinds of cockpit choice.** On a Lithic allow stems up to 80 mm, or on suspension forks with travel up to 110 mm allow up to 10 mm of spacers. A non-Lithic rigid fork must stay out even if it has no spacers. This is the condition I prototyped.

```toml
filter = '(fork.model_id = "lithic_carbon_mountain" and stem.length_mm <= 80) or (not (fork.travel_mm > 110) and spacers_mm <= 10)'
distinct = ["fork", "stem"]
settings.saddle_top_pitch_deg = 0
settings.grip_oval = { semi_minor_mm = 10, semi_major_mm = 20, major_axis_heading_deg = 60 }
settings.sag_pct.sid_d1_100 = 15
settings.sag_pct.sid_d1_110 = 15
```

```text
?distinct=fork&distinct=stem&filter=%28fork.model_id+%3D+%22lithic_carbon_mountain%22+and+stem.length_mm+%3C%3D+80%29+or+%28not+%28fork.travel_mm+%3E+110%29+and+spacers_mm+%3C%3D+10%29&settings.grip_oval.major_axis_heading_deg=60&settings.grip_oval.semi_major_mm=20&settings.grip_oval.semi_minor_mm=10&settings.saddle_top_pitch_deg=0&settings.sag_pct.sid_d1_100=15&settings.sag_pct.sid_d1_110=15
```

## What I tested

**The Boolean condition worked, with a measurable cost if run afresh on every setup.** I used a temporary `internal/query/scratch_selection_test.go` and removed it. The inputs were actual [frame offers](../../internal/catalog/frame.go), [stems](../../internal/catalog/stems.go) and the current 0–30 mm grid in 1 mm steps. No physical formula was reimplemented.

- The paired-size check found exactly the two intended frame sizes. Testing membership in the two independent lists found four. Havok L offered only `lithic_carbon_mountain-495x44` from that family. The hypothetical rigid fork passed the constructor and length check. Both it and the offered SID 120 passed the lower headset check with the example cup.
- A small Go parser for the last expression handled precedence, parentheses, negation, model equality and the numeric comparisons used there. It bound fields to typed functions once. It rejected an unknown model even in a trailing OR, an unknown field, a string in a numeric comparison and a missing closing parenthesis. The parser and evaluator occupied about 125 formatted lines of the probe, excluding the catalog walk and test harness. It did not implement the whole grammar, diagnostics, field registry or sale evidence.
- For every frame, size, offered fork, stem and stack in the walk, I checked the parsed result against a separately written direct condition naming the two allowed suspension travel classes. All **2,991,934** decisions agreed. **402,026** passed. The walk also exercised unknown results. For each of **96,514** combinations before spacers, the expression has only one remaining comparison, which has just two possible results. I evaluated it at 0 and 30 mm and verified against every intervening stack. The shortcut counted 11 stacks for a passing low interval and 20 for a passing high interval. This works because of that one threshold. It gives no general license to interpolate fit results between two endpoints.
- In five rotating passes with `go test ./internal/query -run '^TestScratch' -count=1 -v -cpu=1`, median times to **count matches only** were about **10.6 ms** for the direct Go check, **111 ms** for the compiled functions called on every row, and **9.5 ms** for the two-interval count. The full compiled pass ranged from about 97 to 200 ms. The direct check short-circuited, the compiled version evaluated both children, and the interval count avoided visiting individual stacks. The test measures the cost of these evaluation strategies. It supports checking what can be decided early. It cannot rank the four syntaxes by speed. No geometry, materialization, ranking or rendering was timed.
- I compared the TOML leaves and parsed URL values for all **20** example pairs above. For the **nine** expression examples I also decoded both forms into the same typed Go document shape and checked the exact flattened URL. This checks the transport. Only the last condition ran through the prototype evaluator.
- I separately round-tripped a filter with the fractional Lithic ID and `generic-70-+6` through TOML and URL output and input, and checked rejection of a repeated scalar. A named map of alternative records decoded and flattened, but [the TOML writer](../../internal/document/write.go) rejected the record as an unsupported scalar. [Field discovery](../../internal/document/fields.go) also calls `describeScalar` for map elements. [The codec](../../internal/document/document.go) rejects slices of records. A map of records for local part definitions therefore needs writer and help support even with the scalar expression. An expression avoids adding that dependency to the filter itself.

**My cost judgment.** The short parser is evidence for feasibility only. The remaining work includes literal decoding and limits, type checking across fields, field and ID discovery, prerequisite checks, error positions, three-valued evaluation, the static test for sag and diagnostics, generated help, and equivalents in the tests. Every design needs the domain checks and accessors. Flat fields avoid expression parsing. Named sets add membership resolution and references. Alternative records add repeated validation and the map work. Expressions put more of the complexity in parsing and less in the document structure. I would budget a separate implementation and review step for the condition before applying it to every slot. I have no credible end-to-end timing for a much larger catalog.

### What would change my mind

If the realistic workload remains one conjunction plus occasional lists of independent alternatives, and users mainly edit the TOML through narrow forms, I would take **common conditions plus alternative records**. The weakest part of the recommendation is asking an author to learn another syntax inside TOML. A form that faithfully displays and edits arbitrary nested logic is also substantially more demanding than a collection of checkboxes. If repeated personal inventories dominate instead, add saved ID sets to membership tests. They need no new row semantics.

For the current pages, accept only conditions the form can represent in full, including the ordinary single seatpost choice. Send a named error pointing to the CLI for the rest. Later, a simple GET form can submit its fields to a Go query builder that constructs and quotes the condition and returns a canonical GET link. An advanced form can offer a visible expression field with field help, validation and a no-JavaScript submit. Use one representation on any submission, round-trip through the server and show the entire active condition. Never hide an uneditable restriction in a control that appears to replace it. Agent help must list legal fields, types, ID domains, prerequisites, absent cases and examples. Reflection alone would describe only a string.

## Which earlier decisions change

- **[Synthesis M20 and Open Question 10](synthesis.md).** The gap is real. Restore rigid, suspension, travel, model and exact configuration in the first part selection work. Reject both offered remedies of overloading the include list or deferring fork kind. A category, a numeric threshold and an identity are different comparisons. This also prevents `filter.fork` from acquiring two meanings across commands.
- **[Pass 3, finding 4 and the proposed maker merge](pass-3-fitness.md).** Its short positive list is appealing. But `product OR suspension` is a different request from `product AND suspension`. “Just shorten the ID list” works for a snapshot someone has already classified. It fails to carry the criterion forward to new options. Agree with finding 14 that “maker” ordinarily suggests a manufacturer. Use a separate origin fact. Keep its distinction between adjustment room and a whole fit, and the [handoff's](HANDOFF.md) removal of `vary`.
- **[Pass 6, findings 6–8](pass-6-open.md).** Adopt the idea of testing a part's actual attributes. The inference that a cutoff must enumerate all stems no longer follows from a conceptual table with full cockpits. An engine may test stem length early whichever spelling the author used. Keep dependent choices, including the cup, as selectable dimensions. The caution about estimated insertion limits matters for any condition that might use them.
- **[Synthesis, Goal drift](synthesis.md#goal-drift).** Exposing every catalog property automatically would displace fit and verification work. I would put general metadata search, saved inventories and unrestricted SQL in Deferred Follow-Ups if they attract demand. A closed vocabulary for conditions on parts and measured outcomes directly serves the [Goal](../DESIGN.md#0-goal). It replaces several competing filter vocabularies. It also expressly reopens the [query design's](../QUERY_CLAUSES_DESIGN.md) ban on a query language to permit this small predicate. Keep the ban on embedding a SQL engine and leave the Goal unchanged.
- **[v2](../../v2/crates/analysis/src/scenario.rs) and its [saved scenarios](../../v2/data/scenarios).** Inclusion becomes membership, exclusion becomes negated membership, maker becomes origin, fork kind becomes kind, status becomes membership and inclusive bounds become comparisons. Allow inclusion and exclusion together as ordinary AND, unlike v2's same-slot rejection. The three saved scenarios all request product posts. Two additionally constrain status. Keep separate wheel roles deferred until Go models them, and retain the full cockpit even when height is out of range. Counts, alternative policies for ordering and the spacer maximum are separate decisions.
- **[AGENTS.md](../../AGENTS.md), Queries and Readouts.** Replace the rule about AND across keys and OR across repetitions for this interface with one optional typed condition, explicit connectives, and one true-only retention rule. Keep the existing rule for legacy filters until retired. Keep strict decoding, units, one role per key, settings and references independent, invalid input distinct from incompatibility and an unreachable target, and no nulls. Preserve the design's provisional treatment of peers without settling the separate deterministic-order rule here. Any rule edit goes through [the update process](../UPDATING_AGENTS.md).
- **[Query design](../QUERY_CLAUSES_DESIGN.md) and [phase plan](../TAKE_FROM_V2.md).** Merge part filters and cutoffs into one selection before order. Explicitly distinguish the facts determined by settings from the tests that can run early. Keep per-stem HandGrip, the streaming strategy subject to the oracle, outcome priority, grouping, limits, all current row dimensions, complete local definitions, one-option resolution, page rejection and the chart as a reference. Propose stable variant keys and the conditional evidence note. Update [the fork scenario proposal](../compare-fork-options.md) to separate exact sale from fallback, distinguish missing evidence and retire the overloaded vocabulary when coverage migrates. Keep the survey and buying work parked. Nothing here restarts the purchase decision.

## How I would change the slices

1. **Before changing behavior, then slices 0–2.** Pin the current ordered starting results, resolve field meanings with Matt, and keep the HandGrip step and the shared setup pipeline. Make a full row available to a filtering operation before any cut. Keep the architecture review after the first shared pipeline. No need to build the parser into the physical core.
2. **Split slice 3.** First define typed facts, units, availability and status on hand-built rows, shared with order where applicable. Then add the scalar document field, parser, binding, missing-value rules, evaluation and help. Start with the existing varying hardware and figures. Include the tests for which forks need sag before exposing mixed conditions. Review the boundary here before repeating it in every slot. Avoid introducing a temporary public `bounds` vocabulary. Include page rejection with each exposed key.
3. **Slices 4–6.** Group by actual option identities, including frame-qualified size. Persist fork configuration IDs in the catalog work and validate paths before adding local definitions. Convert the singleton inventories and add origin facts as planned. Extend the same field list to every role. Move the starting seatpost choice to an equality condition. A new option with existing facts needs data and validation only. A new attribute needs a typed accessor, availability and tests. A new physical slot still needs its assembly, identity, enumeration and readout work. None should require another grammar.
4. **Slice 7 and phase 6b.** Extend TOML writing and field help for maps of complete local parts. Resolve those parts before binding, generate exact bike links and alternatives, then retain the phase-end architecture review. Expose joint failures from the candidate checks in 6b. Do not rely on the current already-pruned fork list for that report. Keep the explicit one-bike error throughout.
5. **Afterward.** Let saved scenarios in phase 7 decode the same document. Schedule the coverage migration independently with its own pins and anchor tests. Add the sale, fallback, class and support facts only after the sourcing work. They need new accessors and evidence, with no change to Boolean logic. Phase 8 can add the form builder and plain text editor. If two-witness requests recur, plan that group operation independently before adding query syntax for it.

**Verification before shipping.** Compare a small fully materialized catalog with the streaming path using a separately written interpreter over the same physical facts. Exercise two distinct options per slot, duplicate geometry under different IDs, tied representatives, empty results, unknown under NOT, crossed frame sizes, a local rigid fork, conflicting scope evidence, and OR across a part and a calculated figure. Check the exact row identities before cuts and allowed peers afterward. Assert the required sags and joint reports independently of the optimized path. Require nonempty witnesses for each intended case, explicit empty expectations for negative selections, and typed errors at the offending field for bad input. Keep the page, command, saved-document and link round trips separate from solver tests.

## Decisions for Matt, in order

1. **What can one condition ask?** I recommend one condition over the entire compatible setup. Reserve “both forks work on this size” for two witnesses across rows.
2. **What identifies a choice?** Use stable concrete option IDs, explicit model membership, frame-qualified sizes and separate origin and manufacturer facts. Freeze current fork keys before saved scenarios.
3. **What counts as a match?** Keep only true. Preserve unknown through negation, expose presence explicitly, reject unknown names and accept valid empty intersections. Require sag wherever the hardware conditions still allow a suspension candidate before computing the fit.
4. **How should people write it?** Choose a small typed Boolean expression in one scalar `filter`. Use common fields plus named alternative records only if ease of form editing outweighs the need to combine independent choices.
5. **What evidence may a scope claim?** Separate sold from fallback, allow overlapping class and support evidence, and make gaps visible. Wait for the audit before publishing the fields.
6. **What belongs in the first release?** Put the condition, part attributes, computed figures and the sag rule into phase 6a. Keep coverage's existing input until a separate migration. Leave saved sets and tests across groups of rows for a demonstrated repeated need.
