# Pass 6: open review of the query clauses design

Reviewed: `docs/QUERY_CLAUSES_DESIGN.md` up to its "Review Criteria" heading, against `docs/DESIGN.md`, `docs/TAKE_FROM_V2.md`, the Go code, and v2's `scenario.rs`.

## Summary

The fixed clause pipeline is a sound spine, and I would keep it. The trouble is the table under it. The design calls `Setups` one flat table, but it is three nested levels (frameset, rear, cockpit) with a second row shape for height-out-of-range framesets, and the design never says so. Most of the findings below follow from that gap: filters and cutoffs disagree about rows with no cockpit, grouping shows an arbitrary cockpit when the order keys don't reach cockpit level, and the outcome counts mix units.

The design's own motivating query, "most rail room first, one row per frame, size and fork", returns a cockpit at the edge of the grip oval in 59 of the 77 framesets that reach the target today. The goal that the pages render the same for the starting queries is also false as written, in three places.

Two Intent bullets pull against the Goal's "simplicity over generality": every slot as a row dimension, and page rejection of anything the form can't produce. I recommend narrowing both.

## Where the figures come from

Every figure below comes from the worktree at commit `ea1f2393`, with the starting compare query (`data/start_compare.toml`).

- CLI figures come from `bikegeo compare` runs, including one with `limit.rows_per_frame = 0` and one per catalog seatpost.
- Setup-level figures come from a temporary `scratch_clauses_test.go` in `internal/query`, now deleted. It walked every frame, size, fork, stem and spacer stack with the real `assembly` and `fit` calls, skipping the cockpit for height-out-of-range rears as the design specifies.

## Findings

### 1. The table is three levels and two row shapes, and missing slot values have no rule

- **Severity:** high. **Confidence:** Confirmed by counterexample.
- **Claim:** the design defines what a missing figure does in a cutoff, but not what a missing slot does in a part filter, a grouping, the identity key, or the readout. The same question then gets different answers by spelling.
- **Evidence:**
  - A height-out-of-range row has no stem, handlebar or spacer stack (the design's own example row 6). 494 of the 902 framesets in the starting query are such rows.
  - "Stems up to 100 mm" can be written as a cutoff on stem length or as a stem include filter listing those stems. The cutoff drops all 494 rows, since a missing figure drops the row. The filter keeps them, since the design applies part filters before enumeration and the short-circuit row never looks at stems. One intent, two results.
  - A stem filter that leaves no stems removes every frameset whose rear reaches the target height, because they have no cockpit rows left. The height-out-of-range framesets stay. The failing frames remain visible and the workable ones vanish.
  - SQL's own answer would differ again: `NULL NOT IN (...)` is not true, so a stem exclude filter would drop every height-out-of-range row. The design invokes SQL for cutoffs and silently departs from it for filters.
  - Grouping by `[frame, handlebar]` and the identity tie-break both read a slot these rows lack. Neither case is defined.
  - A compare row's `/bike` link needs a stem and a spacer stack (`BikeForRow` in `internal/query/compare.go` reads `row.Build.StemID()` and the placement's settings, and `/bike` requires both). A row with no cockpit has neither.
  - The figures already have levels in the code. `summarizePlacement` in `internal/assembly/bike.go` takes 11 of its 15 scalars from the frameset, 2 from the rear, and 2 from the cockpit.
  - v2 modeled this explicitly. Its row was a sum type with a `HeightOutOfRange { frameset }` variant, and `MetricAxis::is_setup_only` marked which keys a rear-only row lacks (`v2/crates/analysis/src/scenario.rs`). The port drops both.
- **Smallest fix:** add a short section that declares the levels.
  - Give each slot and each figure one level: frameset, rear, or cockpit.
  - Say a rear-only row carries frameset and rear columns only.
  - Define a part filter as a restriction on a slot's option list, not a row predicate, so it never touches a row that lacks the slot. Make a filter that empties a list a typed error.
  - Say how grouping and the identity key treat an absent slot (one shared "none" value).
  - Say what a rear-only row's readout and `/bike` link carry.

### 2. Grouping shows an arbitrary cockpit whenever the order keys stop above cockpit level

- **Severity:** high. **Confidence:** Confirmed with code.
- **Claim:** rail room, insertion room and every handling figure are constant across a frameset's cockpits. Ordering by them and grouping by frame, size and fork leaves the identity tie-break to choose the cockpit. That is a hidden preference, and a worse one than the rule the design removes.
- **Evidence:**
  - The 77 reached framesets have between 1 and 400 reached cockpits each, median 40. All of a frameset's cockpits tie on any frameset or rear figure.
  - The identity order for stems is the stem ID as text, then the spacer stack. In 59 of the 77 framesets its first reached cockpit differs from the starting order's pick.
  - Surly Krampus XL with the Fox 34 SL 120: the starting order picks the generic 80 mm +6° stem on 15 mm of spacers, at `grip_r` 0.008. The identity order picks the generic 100 mm +17° stem on 0 mm, at `grip_r` 0.968, almost on the oval's edge. Text order puts `generic-100-…` before `generic-40-…`.
  - Seven custom Rev 2: `grip_r` 0.022 under the starting order, 0.979 under the identity order.
  - v2 guarded against this. `validate_rules` rejects a `distinct_by` with an empty `order_by`, and its comment says why: "so picking one representative never falls back to arbitrary alphabetical IDs". The design allows grouping with no order keys.
- **Smallest fix:** with levels declared (finding 1), the case is detectable when the query is parsed: a grouping coarser than the cockpit with no cockpit-level order key. Reject it with an error that names the gap. If rejection is too strict, report on each returned row how many rows of its group tied on the query's stated keys, so an agent can see the pick was not determined.

### 3. "Same pages for the starting queries" is false in three places

- **Severity:** medium. **Confidence:** Confirmed with code.
- **Claim:** the design promises unchanged pages and allows one pin change, but the starting `/compare` page changes visibly in ways it doesn't list.
- **Evidence:**
  - The starting page's 17 rows include one height-out-of-range row: Revel El Jefe XL with the ENVE Mountain Boost fork. Today it shows the generic 70 mm +6° stem, 26 mm of spacers, `grip_r` 0.117, and an inspect link. Under the design it has no cockpit, so those cells and the link's stem and spacers go away (finding 1).
  - The page prints the count of builds evaluated (`internal/web/compare_page.go`, asserted in `compare_test.go`). The short-circuit moves it from 2,991,934 to 1,353,830.
  - The rows-per-frame box is a visible control with placeholder "1". Blank means 1 today, from the code default in `Compare.Resolve`. Under "unset means no clause", blank means every row, and the design doesn't say what a typed 0 means now. The per-group limit also becomes two keys, a slot list and a count, that must agree in presence. The form would send the list from a hidden input and the count from the box, so a blank box sends half a clause.
- **Smallest fix:** list these as accepted page changes in the Goals and Pins sections, or decide each. For the box, say what blank and 0 mean and where that is decided. The design's rule that any other pin change stops the work would otherwise fire in slice 1.

### 4. An unset query returns the whole table

- **Severity:** medium. **Confidence:** Confirmed by measurement.
- **Claim:** "unset means no clause" plus "the engine never stores all setups" cannot both hold for a query with no grouping and no limit, and that is the query an agent writes first.
- **Evidence:**
  - The starting query's table has 1,353,830 rows after the short-circuit. One compare row is about 8.5 KB of indented JSON (6.2 KB compact). With no grouping and no limit that is about 11.5 GB of output, and about five times that with every seatpost.
  - Every surviving row also gets a full `Build.Place`.
  - v2 rejected a limit of 0. TAKE_FROM_V2's deferred findings from phase 5a already ask whether `limit.rows` should be required.
- **Smallest fix:** make `limit.rows` a required key on `bike` and `compare`, carried by the starting queries. A required key is not a hidden default. State that the result is bounded by the limit, not by the engine.

### 5. Page rejection is wider than the Intent states, and needs the hidden inputs it rejected

- **Severity:** medium. **Confidence:** Confirmed for the mechanics, Plausible for the recommendation. This would relax the Intent bullet "A web UI less expressive than the CLI is explicitly approved", which records Matt's stated preference.
- **Claim:** the Intent says a page rejects a query "it cannot fully show". The Web pages section says a page accepts a query "only if its form can produce it". These are different tests, and the second rejects results the table shows perfectly well.
- **Evidence:**
  - A different order or a cutoff changes which rows appear and in what sequence. The table can show them. Only several seatposts, saddles or handlebars need columns the table lacks.
  - The starting queries will carry seven order keys, a grouping, a per-group slot list, and `/bike`'s limit of 5. The forms have one hidden input today (`view.diagram` in `bike.html`). A form submit must send all of these back, or the page rejects its own form. So the forms need hidden inputs for them. The design's "Unavoidable plumbing" bullet lists only `vary`, saddle and handlebar.
  - Hidden inputs are the mechanism the Alternatives section rejects for several seatposts, as "page work".
  - A page that accepts exactly one value of a key holds that value as a constant. If Matt edits the order in `data/start_compare.toml`, which the design calls "visible and editable", the page either follows it or rejects its own entry link.
  - Each slice adds a rejection and a rejection test that phase 8 deletes. Until then an agent can't hand Matt a `/compare` link for anything it found with the new clauses, which is the handoff "the web is for people and the CLI is for agents" depends on.
- **Smallest fix:** use the Intent's test. A page renders any query whose rows its table can show. It carries every key it has no control for through as hidden inputs, written by one loop over the flattened query, and prints one line naming those keys. It rejects only what the table can't show. The to-do list for phase 8 is then the list of keys in that line.

### 6. Slots are not independent catalog lists, and treating them so serves generality over the Goal

- **Severity:** medium. **Confidence:** Confirmed for the code facts, Plausible for the recommendation. This would relax the Intent bullet "Build for the general catalog, not today's".
- **Claim:** "every slot is a catalog list, a row column and a filter target" and "adding a second handlebar must need only catalog data" assume ten independent dimensions. The code has a dependency tree, and the promise can't be kept for the slots it names.
- **Evidence:**
  - Size belongs to a frame: "L" on a Krampus and "L" on a Fenrir are different things. It is not a part and has no product-or-generic value. v2 kept `frame_sizes` as a separate filter, outside its `PartSlot` list.
  - Forks are offered per frame by code (`Frame.CompatibleForks` in `internal/catalog/frame.go`).
  - The lower cup is computed from the frame's bore and the fork's steerer (`LowerCupFor`). It is never an independent choice, so it cannot be a row dimension.
  - The handlebar's geometry is not in the catalog. `data/components.toml` holds its ID, name and source. Its clamp-to-grip vector comes from the Fenrir workshop survey (`catalog.DefaultHandlebar`). `parts.Handlebar`'s doc comment says the vector is measured as ridden because bar roll varies by rider. A second handlebar needs a schema and a decision about roll, not only data.
  - Nothing records which wheel or upper headset fits which frame. A second wheel entry would be crossed with every frame.
  - Three commands would spell one choice three ways: `bike` and `coverage` take a required saddle in the build, and `compare` takes an optional saddle filter.
  - The Goal says "favoring simplicity over generality or extra features". Wheel, upper headset and lower cup have one option each and no planned second. As row dimensions they add columns to every row, the identity key, the filters and the grouping lists, and change no result.
- **Smallest fix:** make a slot a row dimension when the catalog can hold more than one option for it and the code can say which combinations mate: frame, size (under its frame), fork (under its frame), seatpost and stem now, saddle and handlebar when a second one lands with its schema. Keep the wheel, upper headset and lower cup as named parts on the row with no filter or grouping role. Record that adding a slot later is an engine change of known size, which is what slice 6 will have demonstrated.

### 7. The room figures rank by code defaults once they are order keys

- **Severity:** medium. **Confidence:** Confirmed with code.
- **Claim:** as readouts the room figures describe a build. As order and cutoff keys they decide, and two of them rest on values no source supplies.
- **Evidence:**
  - 83 of the 112 frame sizes publish no maximum seatpost insertion. For those, `parts.NewFrame` uses the seat tube length minus a 20 mm cushion (`frameInsertionCushionMm` in `internal/parts/frame.go`). The estimate sets the limit wherever it is shorter than the seatpost's own maximum, so "most insertion room deeper first" can rank published limits against estimates.
  - A row's `assumed_inputs` doesn't list that estimate. The Krampus row lists the wheel, headset, seatpost sag, saddle pitch, cup and stem clamp height, and nothing for insertion.
  - "Spacers that could be added" is 30 mm minus the stack for every frame (`parts.DefaultMaxSpacersMm`). v2 held `max_spacers_mm` and `spacer_step_mm` as scenario settings. The design ports neither and says "no hidden preferences in the engine".
- **Smallest fix:** report the estimated insertion cap as an assumed input on every row that uses it, in the slice that adds the insertion keys. For spacers, either leave out the "could be added" key, since it repeats the spacer stack key, or make the maximum a setting as v2 did.

### 8. Part filters take IDs only, so part attributes become cutoffs or long lists

- **Severity:** medium. **Confidence:** Confirmed against v2 and the coverage code.
- **Claim:** the filter vocabulary is include, exclude, and product-or-generic. A part's own attributes (fork travel, rigid or suspension, stem length) can't be filtered before enumeration.
- **Evidence:**
  - Coverage's `filter.fork` already takes `rigid`, `suspension`, a travel in mm, a model ID or a variant ID (`internal/query/coverage_forks.go`). After this phase, `compare` and `coverage` have fork filters with different vocabularies.
  - v2 had a `fork_kind` filter. The Intent says to port v2's features, "not a subset", and to record anything deferred. This one is neither ported nor recorded.
  - Stem length is offered only as a figure cutoff. A cutoff runs after a setup is computed, so "stems up to 100 mm" still enumerates all 107 stems, and it behaves differently from the equivalent filter (finding 1).
- **Smallest fix:** let a part filter test a slot's catalog attributes as well as its ID, starting with the fork kind and travel that coverage accepts, and use one fork vocabulary in both commands. Or record the omission where it will be picked up.

### 9. `/bike`'s `vary` is a new role, and a filter beside it can be silently ignored

- **Severity:** medium. **Confidence:** Plausible. Naming the role would change the role list in AGENTS.md's "One role per key".
- **Claim:** `vary` chooses which rows exist. AGENTS.md's role list says of rows that "no key selects them", and the design quotes that line for `/compare`. The design then lets a part filter on a slot the list doesn't vary go unused, citing a rule about settings.
- **Evidence:**
  - `bike` with seatpost `setback_0` in the build and a seatpost include filter naming `setback_25` returns rows that all break the filter, with no error and no count showing it.
  - "Narrowing a filter makes an inapplicable setting unused" is about a setting whose subject a filter removed. Here the thing ignored is a filter, which is a silent drop of what the user asked.
  - "Any list of slots" admits lists that can't be enumerated: varying the frame leaves the build's size and fork without meaning.
- **Smallest fix:** treat each slot the list doesn't vary as a one-option list holding the build's part, and apply filters to every slot alike. A filter that excludes the build's part then returns no rows, and the counts show it. State the closed list of slots `vary` accepts, and add the role to AGENTS.md's list if Matt agrees.

### 10. The outcome counts mix units

- **Severity:** low. **Confidence:** Confirmed with code.
- **Claim:** counting rows per outcome counts cockpits for three outcomes and framesets for the fourth.
- **Evidence:** the starting query's counts before cutoffs would read reached 8,129, hands out of range 343,473, rear limit 1,001,734, height out of range 494. By frameset they are 77, 29, 302 and 494. The 343,473 is mostly the non-reaching cockpits of framesets that do reach.
- **Also:** the 302 rear-limit framesets account for 74% of all enumerated setups. No stem or spacer stack changes their outcome or their angle miss, which is the design's stated reason for the height short-circuit. Expanding them is defensible, since their `grip_r` differs by cockpit, but the design should say so.
- **Smallest fix:** count framesets with their rear parts by best outcome, before and after the cutoffs, beside or in place of the row counts.

### 11. "Today's runtime holds" depends on parallel enumeration the design doesn't mention

- **Severity:** low. **Confidence:** Confirmed by measurement; the risk is Plausible.
- **Claim:** the 1.2 s figure is a parallel figure, and the callback shape set in slice 1 decides whether it can stay parallel.
- **Evidence:** the starting query takes 0.8 to 1.3 s on 8 cores and 2.95 s with `GOMAXPROCS=1`. `compare.Rank` runs one worker per core. A plain single-goroutine walk of the short-circuited table took 1.86 s before any clause work.
- **Smallest fix:** state in slice 1 whether the enumeration calls back from several goroutines. One pipeline per worker, merged at the end by the same order, gives the same result for distinct-on and for every limit.

### 12. Smaller points

- **Cutoffs compare unrounded values (low, Plausible).** Order keys are rounded to 1e-6 and cutoffs are not, so "at least 10 mm" can drop a row computed as 9.9999999999. Compare cutoffs on the same rounded value. Rounding also doesn't "never" flip a near-tie: two values either side of a rounding boundary still flip, only far more rarely.
- **The order list's shape is not a naming question (low, Confirmed).** `internal/document` panics on a slice of structs, which has no dotted form. A list of key and direction pairs must be a list of strings with a small syntax, or two parallel lists that must agree. Settle it in slice 1, not as spelling.
- **"Every reported scalar has a key" needs a definition (low, Confirmed).** One compare row holds 128 numbers, most of them landmark coordinates. Only 15 are the summary. The test needs a rule for which count as figures, or its exclusion list is the closed key list under another name.
- **The identity order can't match both of today's tie-breaks (low, Confirmed).** `/bike` breaks ties by fork before stem ID, and `/compare` by stem ID before frame, size and fork. No pin depends on it: the full compare output has no exact cross-fork ties.
- **Incompatible pairs before 6b (low, Plausible).** "Compatible combination" for the new dimensions is defined by 6b. All five seatposts mate with all 902 framesets today, so nothing aborts now. The first part that doesn't mate aborts the whole query until 6b lands.
- **A dropped sentence (low, Plausible).** The old phase 6 text put grip oval classification in the analysis layer. The 6a text drops that without comment, and the design fixes the result as the first sort key. The oval is a tolerance, so `grip_r` 0.999 always outranks 1.001 whatever the order keys say. The design settled outcome-first on purpose. It should also say that classification stays in `internal/fit`.

## The four questions

- **Is this the right shape?** Mostly. A fixed pipeline over streamed rows fits the Goal, and streaming is needed whatever the row model is. The alternative the design doesn't consider is two stages: order cockpits inside a build, then order builds. That makes finding 2 impossible by construction and leaves about 4,500 build rows, few enough to hold in memory. It can't express "the 50 best setups in the catalog" or "each frame's best 3 handlebars", so I would not switch. Declaring the levels (finding 1) gets most of its benefit.
- **What does it assume without saying?**
  - That slots are independent.
  - That every figure can be computed before `Place` and equals the figure `Place` later reports.
  - That every query sets a limit.
  - That enumeration stays parallel.
  - That the forms can already send back the starting clauses.
- **Where will first use surprise?** Findings 2, 4 and 3, in that order: an edge-of-oval cockpit on the first rail-room query, gigabytes of JSON from a query with no limit, and the El Jefe row on the unchanged page.
- **What will be hardest to change in a year?** The row shape and its slot list, because phase 7's scenario rows and phase 8's table are built on them. Then the outcome counts' unit, once agents read them. The key names are the easiest to change: this is one repository with one user.
