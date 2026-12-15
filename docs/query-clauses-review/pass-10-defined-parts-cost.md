# Pass 10: What Query-Defined Parts Cost, Against Measured Settings Keyed by Part ID

Reviewed: Open Question 7's outcome in commit `9e8d06b7`, `proposal-defined-parts.md`, `pass-9-defined-parts.md`, `HANDOFF.md`, `docs/QUERY_CLAUSES_DESIGN.md`, AGENTS.md, `docs/DESIGN.md`, and the code in `internal/parts`, `internal/catalog`, `internal/partdata`, `internal/measurements`, `internal/assembly`, `internal/compare`, `internal/fit`, `internal/document`, and `internal/query`.

Each claim is marked **Confirmed** (read in the code or measured) or **Plausible** (a judgment or an estimate). Every key and type name below is a placeholder; names are settled with Matt.

## Verdict

Matt's objection holds. Pass 9 overstated what query-defined parts cost and understated what keyed settings cost. Adopt query-defined parts as the model, in a narrower form than the proposal's, and drop measured-dimension settings before they are built.

- **Query-defined parts are cheap where pass 9 said they were heavy.** A temporary test decoded all nine part slots (every slot but the spacer stack, with frame and size as one definition) from a query document in 128 lines, assembled a bike with no catalog lookup that matched the catalog-resolved bike exactly, and ran today's `compare.Rank` over query-defined frames, forks, and stems with no engine change. Most of pass 9's listed costs come from one design choice, "a catalog part plus overrides", which the feature doesn't need.
- **The real cost is somewhere pass 9 didn't look.** It is separating `internal/query`'s resolver and readouts from catalog lookups by ID, and one ruling on which frames offer a query-defined fork. I estimate 600 to 800 lines of code and 500 to 700 of tests for all ten slots, against 150 to 200 and about 200 for the two keyed settings the design has now.
- **Keyed settings are cheaper only while the list stays at two.** Each further attribute costs its own key, check, and tests, and the scheme can't express a part the catalog lacks at all. The code already holds six workarounds for that gap.
- **Sag is a poor template for a measured dimension.** Sag is an adjustment of an installed fork. An axle-to-crown length is part of what the fork is, and the catalog's fork IDs spell it out.
- **Stage it.** The model, the fork and the cup go into slice 7 in place of keyed settings. The other slots and the chart lookup are new features beyond the v2 port and belong in Deferred Follow-Ups until wanted. Building them now would be Goal drift.

## 1. Cost of query-defined parts, measured

### What was measured

A temporary test in `internal/query` (written under AGENTS.md's One-off Investigations rule and deleted) held a query section of parts keyed by a query-local ID, one map per slot, decoded by `document.Decode` and built by the existing constructors. **Confirmed**, all of it:

- **Size of the definitions.** Nine definition structs with their constructor calls took 128 lines and 49 fields. That covers frame, fork, lower cup, upper headset, wheel, seatpost, saddle, stem, and handlebar. Production code needs a doc comment per field for the generated CLI reference, so about 250 lines.
- **The codec already handles it.** `internal/document` decodes a map of structs and gives each field a dotted URL key (`document.go:188-211`, `document.go:367-372`). A misspelled field came back as `parts.stem.my-stem.lenght_mm: unknown key` with no new code.
- **A bike that carries all its parts equals the catalog bike.** The test read the starting bike's catalog parts back out as definitions, sent them through the dotted URL form, and assembled them with `assembly.MateFrameset`, `OpenRearCockpit`, `Clamp`, and `AttachFront` only. All 15 summary figures (trail, wheelbase, BRP height, and the rest) matched the catalog-resolved build bit for bit.
- **URL size.** Those definitions are 40 keys and 1,682 bytes encoded. Today's whole starting `/bike` URL is 448 bytes. A single query-defined fork is 4 keys.
- **The engine needs no change.** `compare.Rank` ranked cockpits over a query-defined frame, two query-defined forks (one suspension, at 14.5% sag), and two query-defined stems, and separately over the catalog's lists with one query-defined stem added. `internal/compare`, `internal/fit`, and `internal/assembly` have no catalog import in non-test code, and `compare.Request` takes parts, not IDs to look up (`internal/compare/compare.go:5-6`, `compare.go:24-72`).
- **Exporting a catalog build as definitions** took 46 lines, using accessors that already exist (`parts.Frame.Dimensions`, `parts.Saddle.Dimensions`, the stem and seatpost getters).

### Each slot

For each slot: the type and validating constructor, the file schema that decodes it, and what a query-supplied definition reuses. **Confirmed** unless marked.

- **Frame and size.**
  - **Part:** `parts.NewFrame(parts.FrameDimensions)` (`internal/parts/frame.go:32-45`, `frame.go:106`).
  - **File schema:** `frameFile` and `publishedSize` (`internal/catalog/frame_file.go:23-67`).
  - **Reused:** the constructor. A definition is the 12 fields of `FrameDimensions`. `data/fenrir.toml`'s `[frame]` table is already one, built at `internal/measurements/fenrir.go:107-119`.
  - **Not needed:** chart precision, allowances, published wheelbase, and the basis fork and cup. Chart consistency is checked by a catalog test (`internal/catalog/chart_consistency_test.go`), not by `NewFrame` or `readFrames`.
  - **New:** which forks a query-defined frame offers. The catalog decides that from listed forks, rigid classes, the maker rule, the ruled travel cap, and fork limits (`internal/catalog/frame.go:183-231`), none of which a bare frame has. This is the hard slot; see "Genuinely hard".
- **Fork.**
  - **Part:** `parts.NewRigidFork` and `parts.NewSuspensionFork` (`internal/parts/fork.go:337`, `fork.go:417`).
  - **File schema:** `forkFile` (`internal/catalog/fork_file.go:21-36`).
  - **Reused:** both constructors. A definition is 4 fields: static axle-to-crown, rake, steerer, travel.
  - **Not needed:** rigid class, frame maker, variants, and the Fenrir-relative length (`fork_file.go:101-112`). Those say which catalog forks a maker's frame plausibly takes, not whether a fork mates.
  - **New:** an offering rule, below.
- **Lower cup.**
  - **Part:** `parts.LowerCupSetup` with `Validate` (`internal/parts/fork.go:82-112`).
  - **File schema:** `componentFile.LowerCups` (`internal/partdata/components.go:49-53`).
  - **Reused:** `Validate`, and `parts.CheckSHIS` when the frameset is mated (`internal/assembly/frameset.go:78`). Two fields.
- **Upper headset and wheel.** One number each, checked inline today (`components.go:125`, `components.go:133`). Reused by moving each check into a small function.
- **Seatpost.**
  - **Part:** `parts.NewRigidPost` and `parts.NewLinkagePost` (`internal/parts/seatpost.go:139`, `seatpost.go:220`).
  - **File schema:** `seatpostFile` (`internal/partdata/seatposts.go:18-32`).
  - **Reused:** both constructors and `parts.MateSeatpost`. Five fields, or seven for a linkage post.
- **Saddle.** `parts.NewSaddle(parts.SaddleDimensions)` (`internal/parts/saddle.go:25-49`); file schema at `components.go:36-48`. Eight fields.
- **Stem.** `parts.NewStem` (`internal/parts/stem.go:165`); file schema `stemFile` (`internal/catalog/stems.go:22-32`). Three fields. The engine already takes `fit.StemOption{ID, Part}` (`internal/fit/fit.go:332-335`).
- **Handlebar.** `parts.NewHandlebar` (`internal/parts/handlebar.go:31`). Two numbers. The catalog has no schema for it yet: the bar comes from the Fenrir measurement (`internal/catalog/handlebars.go:24-30`), and slice 5 already plans the schema.
- **Spacers.** Not a part. Settled as a stated adjustment.

### The minimal shape

**Plausible** as a design; the prototype shows it works.

- **The query gains one section of parts,** a map per slot keyed by a query-local ID. Each entry is a complete definition, built by the constructors above. For example, `parts.fork.<id>.static_a2c_mm`, with filters and per-fork settings naming `<id>` exactly as they name a catalog ID.
- **The resolver builds each slot's option list from the catalog and then appends the query's.** This is the resolver slices 5 to 7 already write, and the lists are what the handoff already says the engine and oracle take as an argument. Part filters then apply to every option alike.
- **An option record holds an ID, a label, where it came from, the part, and its assumption notes.** Nothing after resolving may look a part up in the catalog by ID.
- **No overrides, no base part, no key that switches the catalog off.** A client that wants "this catalog fork, at my measured length" reads the catalog fork's definition and sends it changed.

### Size of the work

**Plausible** estimates, built from the measured pieces.

- **Definitions and constructors:** about 250 lines, one new file in `internal/query`.
- **Separating the resolver and readouts from catalog lookups by ID:** 150 to 250 lines changed. `internal/query` has 81 catalog references in non-test code. The ones that look a part up again after resolving are `resolveFittedStem` (`internal/query/bike.go:479-489`), the three assumption functions (`internal/query/assumptions.go:11-43`), `BikeForRow` (`internal/query/compare.go:157-190`), the sag checks (`internal/query/fork_sag.go:13-44`), and the fork labels on the pages (`internal/web/bike_page.go:177-227`, `internal/web/compare_page.go:311`).
- **Merging, ID collisions, offering rules:** 100 to 150 lines.
- **Error paths:** about 40 lines. Many constructors return a plain error with no `bounds.InputField` (`NewSaddle`, the seatpost constructors, `NewStem`'s clamp height), so a rejection names the part's path, such as `parts.saddle.<id>`, and the message names the dimension.
- **Tests:** 500 to 700 lines. A decode-and-reject test per slot, collision and unknown-ID tests, offering tests that assert the error or the absent row, and a round-trip test over the whole catalog.
- **Total for all ten slots:** 600 to 800 lines of code, 500 to 700 of tests, 10 to 12 files, about two slices.
- **Fork and cup only, with the general mechanism:** about 300 lines of code and 300 of tests.

### Pass 9's listed costs

- **Query-local IDs and a collision rule: real, small.** One check and one test: a query-defined ID that equals a catalog ID in its slot is a typed error. A later catalog addition can then break a saved query, loudly. That is not a new kind of breakage: adding any suspension fork to the catalog already breaks every saved compare query, because each needs a sag for it (`internal/query/sections.go:256-260`). **Confirmed.**
- **Overrides and a list of overridable dimensions: avoidable.** Complete definitions need neither. The list is in fact a cost of keyed settings, which pass 9 conceded ("What still needs a list").
- **Readout echoes: imaginary.** A row names its parts by ID and the reader holds the query. The placement readout already reports each installed dimension, such as `fork_a2c_mm` (`internal/query/placement_readout.go:104`). The one real item is that a row's `/bike` link must carry the parts section, which is a struct copy. **Confirmed.**
- **Product-or-generic: real, one ruling.** A query-defined part is neither. Give the field a third value.
- **Sag under a second ID: real, trivial.** A query-defined suspension fork takes `settings.sag_pct.<its id>` like any other. Two entries are needed only when a query holds both a catalog fork and a query-defined copy of it.
- **Add versus replace: imaginary as a difference.** The committed design has the same ruling in mirror image: the page "drops the build's measured fork and cup settings" when it opens the fork (`docs/QUERY_CLAUSES_DESIGN.md`, "`/bike`"). A definition adds an option, and a query that wants only that option filters to it.
- **Extra definition kinds for spacer stacks and the basis frameset: imaginary now.** The spacer stack is settled as a stated adjustment, and the basis needs only ordinary frame, fork, and cup definitions (section 5).
- **"From-scratch parts would pull the whole fork file schema, rigid classes and frame-maker rule included, into the query": wrong.** A fork needs 4 fields to be built and mated. **Confirmed** by the prototype.
- **"Every non-catalog part the code can build today is a catalog part with one dimension replaced": wrong.** `internal/measurements/fenrir.go:99-131` builds Matt's bike from a frame, fork, and cup that come from `data/fenrir.toml`, not the catalog. **Confirmed.**
- **Exact ties between a query-defined part and an identical catalog part: real, harmless.** The provisional ties rule allows them, and the starting queries define nothing.

### Genuinely hard

- **Which frames offer a query-defined fork, and which forks a query-defined frame offers.** **Plausible** ruling: the physical joints decide, and the catalog's curated rules (listed forks, rigid classes, the maker rule, the ruled travel cap) apply only between catalog parts. A query-defined fork is offered where a cup fits the frame's bore and its steerer (`catalog.LowerCupFor`, `internal/catalog/lower_cups.go:22`) and the frame's fork limits admit its travel and static length. `ForkLimits.Admits` reads only those two values (`internal/catalog/fork_limits.go:42-51`), and the handoff's decision to check a measured length against the limits already needs it called that way. A query-defined frame offers every fork that mates, and may state fork limits of its own. Matt must rule on this; the code is about 50 lines.
- **Two schemas for the same dimensions.** The catalog files decode with `toml` tags and `datafile.Dimension` wrappers; a query decodes with `json` tags and plain numbers. The constructors are shared, so validation is not duplicated, but the field lists are. A round-trip test (export every catalog part as a definition, decode it, and require an equal part) keeps them in step and fails when a field is missed.
- **The travel classes are a closed set.** `parts.ForkTravel` admits 0, 100, 110, 120, and 130 mm (`internal/parts/fork.go:214-233`), so a query-defined 140 mm fork is rejected, though `turner-venn-ti` allows 140 mm travel. See section 4 for the way round it.
- **Handlebar geometry is not in the catalog.** Slice 5 already owns that.
- **Forks without a steerer standard and bare-head-tube cups,** which only the chart basis needs (section 5).

## 2. Cost and limits of settings keyed by part ID

### What it costs now

- **The two keys the design has.** **Plausible:** 150 to 200 lines of code and about 200 of tests in slice 7, for two maps, their checks, the fork-limit check, the page's derivation, and the page rejections. Today's un-keyed versions of the same two values appear on 50 non-test lines and 114 test lines (**Confirmed** by search for the fork length and cup stack names in `internal/query` and `internal/web`).
- **It is not "no new concept".** Sag is a setting that leaves the part alone. A measured length is a setting that redefines a part, which the design does not have today, and it needs the list of dimensions each slot lets a query change.

### What each new attribute costs

- **Per attribute, Plausible:** a query field with its doc comment, a check that the ID names a catalog part of that slot, a range check, a rebuild path from the catalog part with one argument changed (`ForkOption.PhysicalForkWithA2c`, `internal/catalog/forks.go:108-123`, is the existing one), a compatibility re-check, a page rejection, a row-link entry, and their tests. About 40 to 80 lines of code and 60 to 100 of tests each.
- **Sag shows the running cost of the pattern.** Fork sag appears on 89 non-test lines across `internal/query`, `internal/web`, and `internal/compare`, and 244 test lines. **Confirmed.**
- **The limit of the scheme is the definition schema, turned sideways.** The slots have 49 dimensions between them. Making each one changeable gives 49 maps keyed by part ID, each validated alone, plus the cross-field checks the constructors do (a maximum insertion above the minimum, a fork's full-compression length above zero) repeated after merging. The crossover with query-defined parts is at roughly six to ten attributes. **Plausible.**
- **A changed part keeps an ID that describes the unchanged one.** Fork variant IDs spell out their length and rake: `lithic_carbon_mountain-495x44` (`internal/catalog/forks.go:74-82`). With a measured-length setting of 500 mm, every row names a fork `…-495x44` that is placed at 500. Stem IDs do the same (`generic-60--6`). **Confirmed.** Pass 9 counted "the part keeps its ID" as a benefit.
- **A latent limit on keys.** A map key may not contain "." (`internal/document/document.go:197-199`), and a multi-variant fork with a fractional length would get an ID such as `x-534.5x44` (`forks.go:81-86`), which then could not be a sag or measured-length key. Nothing in `readForks` rejects such an ID. No catalog fork triggers it today. **Confirmed** by reading, not run.

### What it can't express, or expresses awkwardly

- **A part the catalog lacks.** The only route is a catalog edit. The catalog is embedded in the binary (`data/embed.go:9`), and adding a fork also means updating count pins (`.agents/skills/ingest-fork/SKILL.md`, step 3). **Confirmed.**
- **The code already works around this in six places. Confirmed:**
  - `/bike`'s typed-in fork length and cup stack (`internal/query/bike.go:60-66`).
  - Matt's measured bike, built by its own code path from its own file (`internal/measurements/fenrir.go:99-131`).
  - The Fenrir's rear chip position, entered as a second catalog frame (`otso-fenrir-stainless-rear`, `data/frames.toml:113`), which `docs/DESIGN.md`'s Deferred Follow-Ups calls a stopgap.
  - The custom Seven draft, entered as a catalog frame (`seven-custom-rev2`, `data/frames.toml:198`).
  - All 107 catalog stems, which are invented generic stems with one assumed clamp height; none is a product (`data/stems.toml`).
  - The chart basis fork and cup, held on the frame because they are not parts (`internal/catalog/frame.go:74-84`).
- **Matt's point 2, the bike as charted.** Needs a catalog entry for every basis fork and cup and a new dropout adjustment, as the Deferred Follow-Up says.
- **Matt's point 3, invented or generic parts and hermetic queries.** Not expressible. A saved query's answer also moves when a catalog entry does: the SID lengths follow `data/fenrir.toml`'s resting length (`internal/catalog/fork_file.go:107-112`), so re-measuring Matt's fork changes every query that names a SID.
- **Matt's point 4, a feature that plays with stem length.** It must find a catalog stem to alter, and a 65 mm stem at −8° has none nearby to name honestly. The feature would send `settings.stem_length_mm.generic-60--6 = 65`.
- **The same part at two measured values in one result.** Pass 9 conceded this.
- **Testing above the engine with two options in a slot.** The design accepts that gap in writing. With query-defined parts a resolver test states two saddles in its query, and the gap closes with no injectable catalog.
- **Matt's escape hatch** (a hidden catalog entry created for an arbitrary part) needs somewhere to keep the entry. The server holds no state and never writes files on a what-if, so that is a second catalog file plus a flag every query must respect. A flag that hides rows unless named is the defect pass 9 found in basis option A.

## 3. Hermeticity and abstraction

- **A query can carry all its parts. Confirmed** by the prototype: one build, no catalog lookup, identical figures, 1.7 KB of URL.
- **Hermetic needs no key.** A query whose every slot is filtered to query-defined parts has an answer that no catalog entry can change, provided query-defined parts are joined by the physical rules alone (section 1). **Plausible.**
- **Running with no catalog at all is possible but not worth designing for.** The engine is catalog-free already. No feature asks for a binary without its embedded data. **Plausible.**
- **The catalog keeps both roles.** It must stay the default set of rows by reference: `/compare`'s 902 framesets and 107 stems can't travel in a URL. It also becomes a source a client reads definitions from. A client that wants a hermetic query looks parts up and sends them.
- **`/compare` over the catalog** is a query with no parts section and no filters, as now.
- **`/bike` over this bike** is a query that filters every slot to one ID, catalog or query-defined, under the one-option rule.
- **A feature that treats bikes in the abstract** states its parts and filters to them. It never names a catalog ID.
- **AGENTS.md's Rows rule should change,** through `docs/UPDATING_AGENTS.md`, to the proposal's wording: "the candidates the catalog offers, plus any parts the query defines; no key selects them." A definition supplies candidates and does not select among them, so the six roles stand.
- **`docs/DESIGN.md:26` should change** from "every part in a build or result row is a catalog item" to say a part is a catalog item or one the query defines in full. That line is Scope, not the Goal, but it is Matt's to change.
- **Provenance is unaffected.** AGENTS.md keeps citations in the catalog files, out of the core. A query-defined part has none, as today's typed-in fork length has none; its rows report no assumption notes for it.

## 4. Suspension forks

- **What the geometry uses is two axle positions. Confirmed.** `assembly.MateFrameset` takes a `parts.Fork` and reads `AxleInFork` for the static and the dynamic state (`internal/assembly/frameset.go:64`, `frameset.go:90-91`). Sag and travel are consumed inside `parts.NewSuspensionFork`, which turns them into a dynamic length (`internal/parts/fork.go:434`).
- **Matt's equivalence is right for every fit figure. Confirmed.** In the dynamic state a suspension fork returns `(dynamic length, rake)` and a rigid fork returns `(static length, rake)` (`fork.go:387-395`, `fork.go:499-509`), and AGENTS.md compares fit positions only in the dynamic state. It is not right for three things: static-state placement (`frameset.go:129`, `internal/assembly/transfer.go:57`), fork limits, which judge the static length and the travel (`fork_limits.go:42-51`), and readouts that report travel and sag (`frameset.go:222-234`).
- **Sag sits in three places today. Confirmed.**
  - Inside the part: `SuspensionFork` stores `sagPct` and the dynamic length (`fork.go:406-414`). So `parts.SuspensionFork` is really a fork as installed under a rider, not a product.
  - In the query, as a setting keyed by fork ID (`internal/query/sections.go:75-77`).
  - In the engine's input, as a map beside the fork list, with each fork passed as a function that still wants its sag (`compare.go:46`, `compare.go:53-56`). The two must agree, and a missing entry is a runtime error (`compare.go:109-110`). That is "inputs that must secretly agree".
- **The coherent model: a product fork plus a stated sag resolves to an installed fork.** Sag is neither a property of the product nor a general setting. It is an adjustment at the fork, stated because nothing fits it, like a stated saddle position. It is consumed when the query is resolved, and rows hold the installed fork. **Plausible.**
- **The model is inconsistent with the seatpost. Confirmed.** A linkage seatpost's sag is a catalog property of the part ("20% sag step", `data/seatposts.toml`; `internal/partdata/seatposts.go:29-30`), while a fork's is a query setting.
- **The measurement doesn't fit the model's units. Confirmed.** Matt's fork is recorded as a resting length and 16 mm of seated sag (`data/fenrir.toml`), and the code converts that to a percent of a travel class only because the constructor wants one (`fenrir.go:121-122`).
- **Why sag is a poor template for a measured dimension.** Sag doesn't change which part a row holds. A measured length does. Keying both by part ID hides that difference, and it is the root of the mislabelled IDs in section 2.
- **How it shapes each approach. Plausible.**
  - **Either approach:** the option lists the engine takes should hold installed forks, with sag already applied by the resolver. That removes `Request.ForkSagPct`, `Fork.Travel`, `Fork.Build`, and the missing-sag error from `internal/compare`. Slice 1 rewrites that code anyway.
  - **Query-defined parts:** Matt's equivalence becomes usable with no new modelling. A client that knows only a dynamic length defines a rigid fork of that length, and accepts that static readouts and limits are judged on it. A query-defined suspension fork takes a sag setting under its own ID. Do not add a second way to state sag inside the definition.
  - **Keyed settings:** every new fork fact becomes another map over fork IDs, and sag stays the pattern.
- **Not recommended now:** opening the travel set, or recording sag in millimeters. Each is a physical-model change with its own evidence to gather.

## 5. The chart basis under query-defined parts

The two steps, concretely:

1. **Look up.** A catalog function returns the charted bike for a frame and size as three definitions.
   - **Frame:** the published dimensions, `Frame.ChartFrame(size).Dimensions()`, with the published chainstay (`internal/catalog/frame.go:129-131`).
   - **Fork:** the basis length and rake (`Frame.BasisFork`).
   - **Cup:** the basis standard and stack (`Frame.BasisLowerCup`).
2. **Query.** An ordinary query carries those three as query-defined parts, filters the frame, fork, and cup slots to them, names a catalog seatpost and saddle, and leaves the stem and spacers open. The answer is the saddle fit and cockpit list on the charted bike. That is the feature slice 2 drops, back with no special case in the query language.

What it needs beyond query-defined parts for the frame, fork, and cup:

- **A fork definition with no steerer standard. Confirmed** as a need. `parts.BasisFork` has none and is not a `parts.PhysicalFork` (`internal/parts/fork.go:292-297`, `fork.go:517-523`). Nothing in the engine calls a fork's `Steerer()`; `compare.Fork.Build` returns `parts.PhysicalFork` as a guard, not from need (`compare.go:46`). So the definition's steerer becomes optional, and an unset one builds today's `BasisFork`, which mates with any cup that fits the bore.
- **A cup definition that may be a bare head tube. Confirmed** as a need. Five of the 17 catalog frames chart a bare head tube with a 0 mm cup, and `parts.CheckSHIS` already allows that only with a fork that has no steerer standard (`fork.go:191-196`).
- **No dropout adjustment and no catalog entries for basis parts.** The Deferred Follow-Up lists both as needs. The frame definition carries the published chainstay directly, so neither is needed. Six of the 17 frames have sliding dropouts, and on the rest the charted frame is the installed one.
- **A lookup an agent can run.** About 40 to 60 lines and a new CLI surface. **Plausible.**

What stays as decided:

- **The basis is still not a candidate.** No catalog query returns it. It appears only when a query defines it, so pass 9's objection to option A (unbuildable rows in every query that forgets to exclude them) doesn't apply.
- **`/bike` still places the charted bike as a reference** for its chart readouts and tilt comparison (`bike.go:617-629`).
- **The two steps having to agree is acceptable,** for the reason the handoff records: each definition has its own physical meaning, and the answer is true for the parts as stated whether or not they match the chart. AGENTS.md's "report what the query specifies" covers it.
- **Non-physical parts can then appear in rows,** but only because a query stated them.

## 6. Migration from what's committed

Nothing in `9e8d06b7` is code, so the change is to four documents.

- **`docs/QUERY_CLAUSES_DESIGN.md`:**
  - "A measured dimension is a setting keyed by part ID" becomes the query-defined parts bullet.
  - "A measured fork length is checked against each frame's fork limits" becomes the offering rule for a query-defined fork. The decision itself carries over.
  - "`/bike`", "Measured fork and cup": the page's two fields stay, and its derivation writes a query-defined fork and cup. "All" still drops them.
  - Alternatives Considered, "`/bike`'s list (Q9)": the rejection of parts defined inside the query is reversed, with this report as the reason. The "catalog mechanism" sentence goes.
  - Slice 7 and Migration: the two keys become definitions, not keyed settings.
  - Review Criteria: the questions about a measured setting's role and the concept list are reworded.
  - Testing: the accepted gap above the engine can close once a second slot's definitions land.
- **`docs/DESIGN.md`:** the "catalog parts only" Scope line, as section 3 above words it, and the Deferred Follow-Up for the charted bike, which loses its two prerequisites and gains the lookup.
- **AGENTS.md:** the Rows bullet, through `docs/UPDATING_AGENTS.md`.
- **`HANDOFF.md`:** the "No query-defined parts" decision and Matt's escape hatch are superseded.

Other decisions in the handoff:

- **One-option rule:** unchanged in wording. A query-defined part counts as an option, so defining a wheel beside the catalog's one wheel means the query must filter that slot.
- **Row cap:** unchanged.
- **Ties:** a query-defined part identical to a catalog part gives exact ties, which the provisional rule allows. The measurement that the starting queries have none still holds.
- **Fork-limit check:** kept, as above. A query-defined frame with no stated limits has none to check.
- **Stated adjustments as settings:** unchanged. An off-grid spacer stack is still a setting, not a part.
- **Chart basis as a reference (option C):** unchanged.
- **`bikegeo bike` returns only the build; coverage gains none of this:** unchanged.
- **Pages reject what their forms can't express:** a parts section is rejected except for the fork and cup the `/bike` form derives.
- **Readouts:** a bike with a typed-in fork length names its fork by the query's ID, not the catalog's, so the CLI pins that use `build.fork_a2c_mm` change. That stops for Matt's decision, as any pin change does.

## 7. Recommendation

Adopt query-defined parts as the model, staged, and don't build measured-dimension settings.

Write into the design:

- **Rows.** A row is one compatible combination of one option per slot, where a slot's options are the catalog's plus any the query defines.
- **A query-defined part is complete.** It has a query-local ID and every dimension its constructor needs. There are no overrides and no base part.
- **IDs.** A query-defined ID that matches a catalog ID in its slot is a typed error naming it.
- **Compatibility.** Query-defined parts join by the physical joints and stated limits alone. The catalog's curated offering rules apply between catalog parts. (Needs Matt's ruling.)
- **Origin.** The product-or-generic field gains a third value for a query-defined part.
- **Sag.** It stays a setting keyed by fork ID, described as a stated adjustment of the installed fork, and it applies to a query-defined fork by its ID. The option lists the engine takes hold installed forks.
- **No lookups after resolving.** A resolved option carries what readouts and links need.

Stage it:

- **Slice 7, in place of keyed measured settings:** the mechanism, and definitions for the fork and the lower cup. About 300 lines of code and 300 of tests, against 150 to 200 and 200 for the keyed settings. **Plausible.**
- **Deferred Follow-Ups, each landing when a feature wants it:** definitions for stem, handlebar, saddle, seatpost, wheel, and upper headset (10 to 25 lines each plus a test); then the frame, the fork without a steerer standard, and the chart lookup.

Why this and not the alternatives:

- **Against keeping keyed settings.** They are cheaper by about half in slice 7 and dearer from the third attribute on. Phase 7's scenario files will freeze whichever key vocabulary exists, so this is the cheap moment to choose. The six workarounds in section 2 are the evidence that parts the catalog lacks keep arriving.
- **Against the proposal as written.** Derived definitions, shorthand keys, and a frameset kind were the heavy parts, and pass 9 was right about those.
- **Against building all ten slots now.** That is where the Goal's "simplicity over generality or extra features" bites. Phase 6a ports v2's clauses, and v2 had no query-defined parts. Stages two and three would displace slices 3 to 6 and should be offered to Deferred Follow-Ups.

Goal drift, flagged:

- **The model change widens `docs/DESIGN.md`'s Scope line,** which only Matt may do.
- **Matt's long-run argument holds for the model and not for the schedule.** Deciding the model now is cheap and hard to reverse later. Building every slot's definitions now is a feature no current question asks for.
- **A cheaper option exists if the aim is only to finish 6a:** drop the typed-in fork length and cup stack entirely and add nothing. Matt's measured fork length is already in the catalog (`fork_file.go:107-112`), and his measured cup differs from the typical one by 0.25 mm (`data/fenrir.toml`). I don't recommend it, because the bike as measured is the tool's reference build, but it is the simplest design that works.

Nits, for Matt:

- **Fork IDs with a fractional length can't be map keys** (section 2). A check in `readForks` would close it under either approach.
- **`parts.SuspensionFork` and `parts.BasisFork` are both forks as installed,** and their names hide that. Worth a naming conversation when the engine's fork input is reshaped.
