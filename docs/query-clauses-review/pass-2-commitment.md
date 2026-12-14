# Pass 2: Commitment and migration

Review of `docs/QUERY_CLAUSES_DESIGN.md` for the groups **Reversibility and commitment** and **Migration and rollout**. The design and `docs/TAKE_FROM_V2.md` were read from the main checkout, where phase 6 is already split into 6a and 6b.

## Summary

- The design names its one-way doors only as candidates in the review checklist. The body gives the most expensive ones (row grain, what an omitted clause means, the written shape of each clause) no more scrutiny than cheap ones, and files the clause shapes under "spellings".
- One clause does not fit the existing codec at all: an ordered list of (key, direction) pairs. `internal/document` panics on it, slice 1 needs it for `data/start_compare.toml`, and phase 7's files and phase 8's forms freeze whatever slice 1 picks.
- The height-out-of-range short-circuit contradicts three things the design says stay the same, and leaves a compare row with no way to open it in `/bike`.
- Slice 1 is not reviewable as one piece. It bundles a behavior-preserving restructure with quantization, an intended readout change, new readout counts, and the first new query keys. A split is proposed below.
- Phase 6b forces no redo of the clause model, provided three things are stated now: which scalars are keys, what happens on a mating error before 6b, and that 6b's renames follow 6a's key names.

## Review Criteria answers

### Reversibility and commitment

- **One-way doors named: no.**
  - The candidates appear only in the checklist (design L234). The body has no alternatives entry for the row grain, the fixed clause order, or "unset means no clause" (L151, one bullet). Package names and the row grain get the same treatment: one bullet each.
  - "Names" (L168 to L170) defers "every key, field, and package name" as spelling. The written shape of a clause is not a spelling. See finding 1.
  - My own ranking of the doors is under "One-way doors, ranked" below.
- **Phase 7 fit: no for the order clause, unclear for filters and cutoffs, yes for the rest.**
  - A list of (key, direction) pairs is a slice of structs. `internal/document/document.go:422` panics on one, and `docs/QUERY_DOCUMENTS_DESIGN.md` L126 settled that on purpose. A temporary test confirmed the panic.
  - Filters and cutoffs decode today only in one of two shapes, and the design doesn't pick. See the sketches below.
  - No clause needs state a file can't express. The reverse does occur: a file can hold an explicit empty list, and the dotted form can't (finding 9).
- **Phase 6b fit: unclear.** Nothing forces a redo of the clause model. Three places need a sentence each now, or 6b reopens them. See "Phase 6b fit" and findings 6 and 8.
- **Phase 8 fit: yes for six clauses, unclear for order, and two rejections have no recorded to-do.** See "Phase 8 fit".
- **Slice independence: no.** Slices 3, 5, and 7 can be reverted alone. Slices 1, 2, 4, and 6 can only be reverted last-in-first-out. Slice 1 is too large to review as one piece (finding 3).

### Migration and rollout

- **Retired keys: no.**
  - The design says the decoder "names each retired key, as earlier phases did" (L220). Earlier phases produce only `<key>: unknown key`, with no replacement (`internal/query/compare_test.go:316` to `:321`).
  - A temporary test decoding `build.seatpost=…&limit.rows_per_frame=1` into a struct without those fields returned `build: unknown key; limit.rows_per_frame: unknown key`. Once compare's `build` section is gone, the error names the section, not `build.seatpost` (`internal/document/document.go:146`). TAKE_FROM_V2's deferred findings already record this for `limit.rows` on `/bike`.
- **Behavior preserved where claimed: no.** The stop rule is stated (L217), but the design itself forces at least five pin or page changes it doesn't list (findings 2 and 7). Each would trip the stop rule as a surprise.
- **Docs follow the code: unclear.** The Docs bullets (L222 to L224) cover TAKE_FROM_V2 and one DESIGN.md entry. They don't plan the AGENTS.md, README, skill, or QUERY_DOCUMENTS_DESIGN edits the design requires, and don't say where this document's lasting contracts go (finding 10).

## Phase 7 fit: sketched scenarios

Key names below are placeholders. Each sketch says what decodes with today's codec. `bikegeo compare <file>` already reads a TOML file into `query.Compare` (`cmd/bikegeo/main.go:120`), so `data/start_compare.toml` is the first saved scenario and the file format is committed in slice 1, not phase 7.

**Sketch 1: today's default comparison, as `data/start_compare.toml` after slice 6.**

```toml
# [target] and [settings] as today

[filter.include]
seatpost = ["redshift_shockstop_pro"]

order = [
  { key = "brp_angle_miss_size_deg", direction = "asc" },
  { key = "brp_height_miss_size_mm", direction = "asc" },
  { key = "grip_r", direction = "asc" },
  { key = "spacers_mm", direction = "asc" },
  { key = "stem_length_mm", direction = "asc" },
  { key = "stem_angle_size_deg", direction = "asc" },
  { key = "stem_angle_deg", direction = "desc" },
]

[group]
slots = ["frame", "size", "fork"]

[limit.per_group]
slots = ["frame"]
rows = 1
```

- `order`: does not decode. The codec panics on a slice of structs.
- `filter.include`: decodes if it is a struct with one list field per slot, as v2's `RawSlotFilterTable` was (`v2/crates/analysis/src/scenario.rs:621`). As a `map[string][]string` it decodes and flattens, but `document.Write` panics (`internal/document/write.go:97` to `:106`), and `bikegeo compare --example` calls `Write` on the starting query (`cmd/bikegeo/help.go:41`).
- `group` and `limit.per_group`: decode today.

**Sketch 2: v2's `balanced-460.toml` ported.**

```toml
[filter]
status = ["reached", "hands_out_of_range", "rear_limit"]

[filter.maker]
seatpost = "product"

order = [{ key = "grip_r", direction = "asc" }]

[group]
slots = ["frame", "size", "seatpost"]
```

- The clauses map one to one. v2's `distinct_by = "per_frame_size_and_seatpost"` becomes a slot list.
- v2 fields with no counterpart in this design or a recorded deferral: `id`, `name`, `notes`; a target given as a survey trial (`[fit.target] kind = "survey"`); `settings.spacer_step_mm` and `settings.max_spacers_mm` (code constants in Go: `internal/catalog/stems.go:144`, `internal/parts/stem.go:13`); `fork_kind` (`scenario.rs:554`).
- The wrapper is phase 7's problem, but two existing decisions constrain it. The codec rejects embedded structs (`document.go:392`), and QUERY_DOCUMENTS_DESIGN L172 ruled out one scenario type with a command tag. So `id`, `name`, and `notes` go in a sibling section or the file name, and `solve` must learn which command a file belongs to some other way.

**Sketch 3: "frames that reach the fit with at least 10 mm of rail room both ways and a stem of 90 mm or less, each frame's best two size-and-fork choices, most rail room first".**

```toml
[filter]
status = ["reached"]

[cutoff.rail_room_least_mm]
min = 10

[cutoff.stem_length_mm]
max = 90

order = [{ key = "rail_room_least_mm", direction = "desc" }]

[group]
slots = ["frame", "size", "fork"]

[limit.per_group]
slots = ["frame"]
rows = 2
```

- `cutoff` as a map from figure key to `{min, max}` decodes and flattens today (`cutoff.rail_room_least_mm.min=10`), but `Write` panics on it, an unknown figure is caught only in `Resolve`, and the generated field reference can't list the keys.
- `cutoff` as a struct with one field per figure fits the codec and the field reference, and makes the closed figure list a Go type. `--example` would then print about 90 commented lines.

**Verdict.** With the order shape decided and filters and cutoffs typed to suit the codec (or the codec extended), a scenario file decodes straight into the clause types with no translation layer. The design should show these shapes, because slice 1 commits the first of them.

## Phase 6b fit: every place the design leans on a figure name, a miss sign, or fork filtering

- **Figure names.**
  - `grip_r` (L10, L105, L111), `rail_room_back_mm` (L72), the starting order (L105), and the figure list (L110 to L118). All provisional.
  - L109 decouples keys from readout JSON paths so 6b's renames don't break queries. That works, but leaves a figure with two names: the key an agent writes and the field it reads. Redo risk: none if the design says 6b renames readout fields to the 6a key names.
- **Miss signs.**
  - Every listed miss key is a size or a distance, and room is named by direction (L111 to L117). 6b's sign convention can't change those. No redo.
  - The rule at L109 is wider than the list: "every single-number figure a row reports" gets a key, and a test enforces it. Rows report signed misses today: `brp_angle_miss_deg`, `brp_height_miss_mm`, `grip_miss.x_mm` and `.y_mm` (`internal/query/bike_readout.go:263` to `:269`). If those become keys in slice 3, 6b's sign change silently flips saved cutoffs. See finding 8.
- **`CompatibleForks`' silent filtering.**
  - "One row per compatible combination" (L55, L94) takes its row set from `Frame.ForkOptions()` (`internal/catalog/frame.go:237`). 6b's `incompatible` list is additive beside the rows and the outcome counts. No redo.
  - The identity tie-break uses "declared fork order within the frame" (L103), which is `ForkOptions()`' output order: listed forks, then other catalog forks that pass the filter. 6b must keep that order or pinned ties move.
  - Slice 6 enumerates seatposts, saddles, handlebars, and wheels. "Compatible" is undefined for those slots, and any mating error aborts the whole request today (`internal/compare/compare.go:160` to `:190`). See finding 6.
- **Readout shape.** 6a changes the compare row three times (slice 1 drops the cockpit from height-out-of-range rows and adds counts, slice 3 adds room figures, slice 6 names every part), then 6b renames fields. New 6a fields should be born unit-suffixed so 6b renames only old ones. The design's naming rule (L170) already implies it.

## Phase 8 fit: can a page expose each clause without an engine change

- **Part filters (include, exclude, maker):** yes. Checkboxes and selects per slot submit repeated keys, and all-unchecked is unset.
- **Outcome filter:** yes. Checkboxes.
- **Cutoffs:** yes, if the closed figure list is exported with each figure's unit and label. Otherwise the page keeps its own copy of the list.
- **Order keys:** unclear until the pair shape is fixed.
  - A pair written as one scalar works without JavaScript: one `<select name="order">` per position, each option a key and direction, blank ignored.
  - Two parallel lists don't work. `Unflatten` drops blank values (`internal/document/dotted.go:102`), so a blank key beside a set direction shifts the pairing.
- **Grouping:** yes. Checkboxes. A page offering "no grouping" needs the engine to bound the result (finding 4).
- **Per-group limit:** yes. Slot checkboxes plus a count.
- **Overall limit:** yes. Exists today.
- **`/bike`'s varied slots:** yes. A hidden `stem` input plus a select with a blank and a `fork` option reproduces today's control without JavaScript.
- **Rejections without a recorded phase 8 to-do:**
  - `/bike`'s `limit.rows` other than the starting 5. The form has no input for it, so the rejection rule (L164) must reject it, but neither L164 nor TAKE_FROM_V2's phase 8 entry lists it.
  - A per-group partition other than `[frame]`. Phase 8's entry says "grouping and per-group limits", which covers it. L164 says only "grouping".
- **Not a clause, but phase 8 needs it:** margin callouts (finding 11).

## Order of work: reverting each slice

- **Slice 1:** not alone once slice 2 lands. It also starts the URL lock-in, because the starting URL carries order keys from then on.
- **Slice 2:** alone until slice 3. It deletes `fit.CompareBuilds`, which six test files use as the definition of order (`internal/compare/compare_reference_test.go:81` and `:94`, `internal/query/bike_internal_test.go:68`, `internal/web/compare_test.go:277`, `internal/query/bike_test.go:474` and `:541`, `internal/query/compare_test.go:559`).
- **Slice 3:** alone. Additive keys.
- **Slice 4:** alone until slice 6, which extends its slot list.
- **Slice 5:** alone until slice 6. Independent of slices 1 to 4, so it could land first.
- **Slice 6:** alone until slice 7 uses the same slots. Every existing `/compare` URL stops decoding here, because `build.seatpost` is required today.
- **Slice 7:** alone.

## One-way doors, ranked

Most expensive to reverse first, with the scrutiny each gets in the design.

- **Row grain, including cockpit-less height-out-of-range rows.** Counts, cutoff meaning, grouping, row links, and phase 8's inspector all sit on it. One paragraph (L94), no alternatives entry, and unresolved consequences (finding 2).
- **What an omitted clause means.** Every saved file depends on it forever. One bullet (L151). See finding 4.
- **The written shape of each clause.** Committed by `data/start_*.toml` in slices 1 and 2. No scrutiny (finding 1).
- **Fixed clause order and the missing-value rule for cutoffs.** Expensive, but SQL's answers, with an alternatives entry for the second. Adequate.
- **Outcome as the fixed first key.** Cheap to relax later: allowing an explicit outcome key is additive, and saved queries keep their meaning. Adequate.
- **Slot vocabulary.** One `wheels` slot where v2 had `front_wheel`, `rear_wheel`, and `bottom_bracket` (`scenario.rs:223` to `:246`). The lower cup is listed as a slot (L27) but follows from frame and fork. Low cost, not discussed.
- **Figure key names.** Moderate. Start files, docs, and 6b depend on them. Deferred to conversation, which is fine.
- **Catalog list format.** Cheap. Every file is in the repository behind one decode struct. The checklist overrates it.
- **Deleting `CompareBuilds`.** Cheap as code. What is lost is the independent comparator the tests above rely on.

## Findings

### 1. The order clause has no shape the codec can hold, and the design treats clause shapes as spelling

- **Severity:** high. **Confidence:** Confirmed.
- **Evidence:**
  - L102 defines order keys as "a list of (key, direction) pairs". `internal/document` panics on a slice of structs (`document.go:12`, `:422`), and a temporary test confirmed it.
  - QUERY_DOCUMENTS_DESIGN L126 made that a contract, because a slice of structs has no flat dotted form.
  - The alternatives each break a project rule. A string such as `"stem_angle_deg desc"` is a small query language inside a scalar, against Intent (L25). Two parallel lists are inputs that must secretly agree. A map loses the order.
  - Filters and cutoffs have a milder form of the same gap: maps decode but `document.Write` panics on them.
  - Slice 1 writes the order into `data/start_compare.toml` and every `/compare` URL.
- **Rule change:** adding slices of structs changes QUERY_DOCUMENTS_DESIGN's codec contract. The review rule requires the design to call that out.
- **Smallest fix:** add a "Clause shapes" subsection giving, for each clause, the Go type, the TOML, and the dotted form. Decide the order pair's shape there, and whether filters and cutoffs are structs or maps.

### 2. The height-out-of-range short-circuit breaks three "unchanged" claims and leaves a row that can't be opened

- **Severity:** medium. **Confidence:** Confirmed.
- **Evidence:**
  - With the starting query, 494 of 902 rows are height-out-of-range, and one is shown: row 17, `revel-el-jefe` XL, with stem `generic-70-+6` and 26 mm of spacers (temporary test, since deleted).
  - That row's cells for stem, spacers, and grip fit go blank. Goals says the pages "render the same pages for the starting queries" (L40).
  - Its inspect link carries `build.stem` and `build.spacers_mm` from the winning build (`internal/query/compare.go:178`, `:189`). Both are required on `/bike` (`internal/query/bike.go:68`, `:70`). A row with no cockpit has nothing to put there.
  - `/bike`'s list pins height-out-of-range builds with `stem_id`, `grip_r`, and `placement` (`cmd/bikegeo/main_test.go:913` to `:921`). L94's row definition removes them, but slice 2 says "Pins stay the same" (L178).
  - The compare page prints "N builds evaluated" (`internal/web/templates/compare.html:849`, pinned at `internal/web/compare_test.go:250`). The number falls from 2,991,934 to about 1,353,000.
- **Rule touched:** AGENTS.md says to "keep unreachable fit targets as normal inspectable rows". A row with no `/bike` link is not inspectable.
- **Smallest fix:** decide three things in the design. What a cockpit-less row links to (no link, or a link carrying a cockpit the query names). Whether `/bike`'s list short-circuits too. And list the page and pin changes as intended.

### 3. Slice 1 is five changes, three of which can move pins

- **Severity:** medium. **Confidence:** Confirmed.
- **Evidence:**
  - L176 puts in one slice: core enumeration, the pipeline, the identity tie-break, quantization, the short-circuit, outcome counts, order keys in the query and start file, and rewriting `Rank`.
  - It touches `fit`, `compare`, a new package, `query`, `document`, `web`, `cmd/bikegeo`, and `data`. About 20 files use `compare.Row`, `compare.Ranking`, or the limits.
  - If a pin moves, the cause could be the restructure, quantization, the tie-break, or the short-circuit.
  - L170 says names are settled "once the semantics are implemented and visible, before the slice that exposes each key lands". Slice 1 exposes seven figure keys and the order clause, so it needs a naming conversation in the middle.
- **Proposed split:**
  - **1a. Restructure only.** Core enumeration plus the pipeline, with today's rule as a Go comparator in the analysis layer. No new key, no quantization, no short-circuit. Add the brute-force test, and a differential test against the old `Rank` over the full catalog for all five seatposts while the old code still exists. Run review-architecture here.
  - **1b. Complete identity tie-break, then quantization,** as separate commits. Pins must hold.
  - **1c. The short-circuit,** alone, with finding 2's decisions made.
  - **1d. Outcome counts.**
  - **1e. Order keys exposed:** clause shape, names, start file, form inputs, page rejection.
- **Alternative for 1e:** move it into slice 3, where the full figure list is named. Slices 1 and 2 then change no URL and revert cleanly.

### 4. An omitted clause now means the whole table in catalog order

- **Severity:** medium. **Confidence:** Confirmed for the mechanics, Plausible for how often it bites.
- **Evidence:**
  - L151: no grouping keeps every setup, no limit keeps every row, no order keys means outcome then identity.
  - A query that omits them returns about 1,353,830 rows for the starting parts (408 rows that reach the target height × 3,317 cockpits, plus 494), each with a full placement.
  - v2 guarded this. Partitioned `distinct_by` policies "require a non-empty `order_by` list so picking one representative never falls back to arbitrary alphabetical IDs" (`scenario.rs:416` to `:418`). The design drops that guard without saying so.
  - During the phase, existing CLI queries change meaning silently. Today's starting query has no `[limit]` and relies on the code default (`internal/query/compare.go:80`). From slice 1 the same string ranks by frame ID. From slice 4 it returns every setup. It fails loudly only at slice 6.
- **Smallest fix:** adopt v2's rule (grouping or a limit with no order key is an error), decide whether a query with no grouping and no limit is allowed, and add the mid-phase window to Migration. This overlaps the Performance group's space-bound question.

### 5. Retired keys fail without naming their replacement, and one names only its section

- **Severity:** medium. **Confidence:** Confirmed.
- **Evidence:** see the Retired keys answer above. Two of the three keys also stay valid elsewhere: coverage keeps `build.seatpost` and `limit.rows_per_frame`, and `/bike` keeps `build.seatpost`. So the message must be per command.
- **Smallest fix:** either reword L220 to say the error is `unknown key` and accept it, or give each command a small table of retired paths and replacements at the query boundary, with a test asserting the replacement text.

### 6. Slice 6 opens four more slots before anything says what an incompatible pair does

- **Severity:** medium. **Confidence:** Plausible.
- **Evidence:**
  - Any error from `mate`, `OpenRearCockpit`, or `FitRear` aborts `Rank` (`compare.go:160` to `:190`). `MateSeatpost` returns an untyped error when frame and post allow no insertion (`internal/parts/seatpost.go:337`).
  - Today nothing fails: all five seatposts mate with all 902 rows (temporary test). So nothing forces the decision until a part is added.
  - Intent says a new part "must need only catalog data, never an engine change" (L27). Until 6b, the first part that fails to mate with one frame aborts every unfiltered comparison, or tempts a silent skip.
- **Smallest fix:** state the interim rule (a mating error aborts with an error naming the pair, never a skip), and give slice 1's enumeration a per-combination error path, so 6b turns an abort into a collected list without reshaping the pipeline's input.

### 7. Coverage's starting query is derived from compare's, which loses the fields coverage keeps

- **Severity:** medium. **Confidence:** Confirmed.
- **Evidence:**
  - `StartCoverage()` copies `Build`, `Settings`, and `Limit` from `StartCompare()` (`internal/query/start.go:34` to `:44`). Slice 6 removes compare's `build` section and slice 4 its `rows_per_frame`, while Non-Goals says coverage keeps both (L47).
  - Coverage's readout changes too. Each build's `bike_query` gains the required saddle and handlebar in slice 5 and swaps `settings.fork_options` for the varied-slots key in slice 7. Compare's top-level `post_id` moves into rows in slice 6.
  - Slice 5 says "pins stay the same" (L181), and L217 stops work on any unlisted pin change.
  - `catalog.DefaultSaddle`, `WheelRadiusMm`, and `UpperHeadsetStackMm` are also called from `internal/survey/fenrir` (`fenrir.go:79`, `reconcile.go:300`, `saddle_prediction.go:126`), which slice 5 doesn't mention.
- **Smallest fix:** give coverage its own starting file in the slice that splits the sections, and list these readout changes beside slice 1's.

### 8. "Every reported scalar is a key" pulls signed misses into the key list before 6b fixes their sign

- **Severity:** medium. **Confidence:** Confirmed that the rule and the list disagree.
- **Evidence:** see "Miss signs" above. A row also reports about 25 landmark poses, each with three scalars (`internal/query/placement_readout.go:132` to `:222`). Read literally, the rule makes each one a key.
- **Smallest fix:** say which scalars count. For example: the figures in the list, plus the placement summary, with signed misses and landmark coordinates excluded. Add that 6b's readout renames follow the 6a key names.

### 9. A file can say "empty list" and a URL can't

- **Severity:** low. **Confidence:** Confirmed.
- **Evidence:** a temporary test decoded `group = []` from a file as a non-nil empty list, and `Flatten` wrote no key for it. A blank `group=` in a URL decodes as unset.
- **Smallest fix:** state that an empty list equals unset for order, grouping, the per-group slots, and the varied slots. For grouping, note that this departs from SQL, where `DISTINCT ON ()` keeps one row.

### 10. The design changes project rules without listing them, and the Docs plan is short

- **Severity:** medium. **Confidence:** Confirmed.
- **Evidence:** the review rule (L230) requires each rule change to be called out and planned. The design has no such list. Candidates:
  - AGENTS.md, Queries and Readouts: "Rows: the candidates the catalog offers; no key selects them". The varied-slots key selects `/bike`'s rows, and those rows are "built from the build rather than taken from the catalog table" (L156).
  - AGENTS.md's role list has no cutoff stage after settings and no per-group limit.
  - AGENTS.md: "keep unreachable fit targets as normal inspectable rows" (finding 2).
  - QUERY_DOCUMENTS_DESIGN's codec contract (finding 1).
- **Docs the plan omits:**
  - `README.md:33`, which cites `build.seatpost`.
  - DESIGN.md's coverage description (L62 to L63).
  - The `ingest-frame` and `ingest-fork` skills, which must teach the new required product-or-generic field. Editing them follows `docs/UPDATING_AGENTS.md`.
  - Where this document's lasting contracts go at phase end: the clause order, outcome first, and the missing-value rule.
- **Smallest fix:** add a "Rule changes" list and extend the Docs bullets.

### 11. Phase 8's margin callouts need a threshold that flags without filtering

- **Severity:** low. **Confidence:** Plausible.
- **Evidence:** Non-Goals keeps the pages' fixed 30 mm and 5 mm warnings "until phase 8 builds the page around the new room figures" (L44). A warning threshold is a preference, so by AGENTS.md it must be a visible setting. A cutoff removes rows, so it can't serve. No clause flags a row and keeps it.
- **Smallest fix:** record an Open Question for phase 8: is the threshold a reference-role key in the engine, or does the page show room figures with no threshold?

### 12. A limit of 0 has no stated meaning, and today it means "keep all"

- **Severity:** low. **Confidence:** Confirmed that it is unstated.
- **Evidence:** today "0 keeps every row" (`internal/query/sections.go:92` to `:93`), and the compare form's inputs allow 0 (`compare.html:832` to `:836`). L151 follows SQL, where `LIMIT 0` returns nothing. `limit.rows` survives the phase, so its 0 would change meaning without failing.
- **Smallest fix:** state it. Keeping 0 as "no limit" preserves the page. Rejecting 0 is the loud option.

## Outside my groups

- **Performance figures are off by the design's own short-circuit.**
  - With the starting seatpost, 494 of 902 rows never expand a cockpit, so the starting query places about 1.35 million setups, not 3.0 million.
  - Opening all five seatposts gives 2,910 rows that reach the target height (height-out-of-range counts per post: 211, 211, 211, 494, 473), about 9.65 million setups, not "about 15 million" (L97). That is about 7 times the new starting cost.
- **`Rank` is concurrent today** (`compare.go:207` to `:240`). The 1.2 s baseline includes a worker pool. The design doesn't say whether the streaming pipeline keeps it.
- **v2 parity gaps not recorded as deferred:** `fork_kind`, `settings.spacer_step_mm`, and `settings.max_spacers_mm`. Coverage's `filter.fork` already accepts `rigid`, `suspension`, and a travel (`internal/query/coverage_forks.go`), so after 6a the two commands filter forks in two dialects, and compare's can't say "rigid only".
- **`/bike` with no BRP target** fits the list on a fixed rear (`internal/query/bike.go:779`). L94 defines a row as "the rear fitted to the target", and "saddle room at the target BRP height" has no target height there. The design doesn't define those rows' figures.
