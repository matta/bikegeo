# v2 Schema, Query, and CLI Plan

This plan replaces P3 of the `v2-fit-lab-prep` sequence in [V2_CHARTER.md](V2_CHARTER.md) section 7. P1, P2, and P4 stand as written there. It grew out of a schema sketch of Matt's and defines versioned JSON documents for catalog items, builds, queries, and results, read and written by a schema crate, run by a library crate, and driven by a thin CLI that replaces today's ad hoc `bikegeo-cli` flags and the fit-lab subcommands. The v1 Go CLI stays as the reference oracle.

Design is settled one question at a time with Matt in conversation. Sections below say whether each point is decided, open, or deferred.

---

## 1. Decided

### Premises

- **Side view only:** every document and figure is two-dimensional, in the bicycle's plane of symmetry.
- **Builds use catalog parts:** every part in a build or row is a catalog item, real or generic. A part that does not exist as an item is answered by a generic item or family, never by a free-floating dimension.
- **Matt's criteria for the design:** ease of implementation, robustness, clear semantics (principles of good design, including easy transcription into SQL), and ease of use by agents. The data should also harmonize with a future document store or SQL database.

### Scope of documents

- **Documents hold facts, references, and settings, never operations.** The query is the candidate selection of a pipeline; sweeps, offsets, comparisons between queries, and coverage are done by clients: JSON Lines into DuckDB or Polars, the notebook driving the library, agents chaining CLI calls. A reference to a stored document is a foreign key, not a calculation, and is allowed.
- **The domain keeps geometry out of clients** by choosing coordinates in which common edits are plain arithmetic (a fit target is BRP height and angle about the spindle, so "0.5° forward" is adding 0.5 to `brp.angle_deg`), and by exposing geometric conversions as library functions and CLI commands that return data.
- **The query document exists for the search no client should reproduce:** enumerating candidates and solving fit for each. The filter language stays closed: comparisons on paths, no arithmetic, no computed fields. `where`, `order`, and `limit_per` are its outer edge.
- **Test for a new proposal:** does it add a fact, a reference, or a setting, or an operation? Operations go to clients or library functions.

### Placement

- **Crate names:** no crate takes a `bikegeo-` prefix. Existing crates are renamed `bikegeo-core` → `bike` (not `core`, which collides with Rust's built-in crate), `bikegeo-data` → `data`, `bikegeo-svg` → `svg`, `bikegeo-cli` → `cli` with an explicit `[[bin]] name = "bikegeo-cli"`.
- **`schema`:** serde wire types only, depending on no other workspace crate, so JSON Schema export, Python, and wasm consumers can use it.
- **`data`:** loads catalog documents through the schema crate and converts them into core specs plus out-of-band provenance.
- **`api`:** turns request documents into documents, using `bike`, `analysis`, `data`, and `schema`. It resolves registry references and survey trials, checks filter paths, enumerates candidates, fits each one, applies `where`, `order`, and limits, and assembles rows, `incompatible`, `assumed_inputs`, and errors; it also serves `list`, `show`, and `export`. It has no geometry and no preferences of its own. Modules are named for the requests: `query`, `evaluate`, `resolve_fit`, `browse`. The fit-lab branch's `lab.rs` orchestration is rewritten here around documents, not moved.
- **`cli`:** a thin `enum Command` over the library, JSON in and out.
- **Dependencies:** `kinematics` ← `bike` ← `analysis`; `schema` ← `data` (which also uses `bike`); `api` uses `bike`, `analysis`, `data`, `schema`, and `svg` (for `render`); `cli` uses `api`.

### Kinds

- **Catalog items (`v2/data/catalog/<kind>/`):** `frame`, `fork`, `seatpost`, `saddle`, `stem`, `stem_family`, `handlebar`, `lower_headset_cup`, `upper_headset`, `wheel`, `bottom_bracket`.
- **Records:** `source` (`v2/data/sources/`), `survey` (`v2/data/surveys/`).
- **Registry (`v2/data/registry/<kind>/`):** `fit`, `parts`, `settings`, `query`.
- **Requests:** `build` (input to `evaluate` and `render`), `query`.
- **Outputs:** `result`, `evaluation`, `error`. `resolve-fit` prints a fit section in its `target` form, not a new kind.

### Documents and envelope

- **Model:** the Kubernetes resource pattern. Every document has `kind` and `schema_version` as separate fields, so a store can select all of one kind across versions.
- **Why an envelope around `spec`:** the envelope fields are the same for every kind, so a document store indexes them uniformly and a SQL table is `(kind, id, schema_version, name, maker, source, spec)` with `spec` as a JSON column. Nesting `spec` instead of flattening it keeps envelope and spec field names from colliding and keeps strict decoding possible (serde's `flatten` disables `deny_unknown_fields`). The sketch decoded without `deny_unknown_fields`, so a query typo like `allow_stem_flp` decoded as flipping off; adding it to the sketch's flattened item rejected even valid documents (``unknown field `kind` ``).
- **Catalog item envelope:** `kind`, `schema_version`, `id`, `name`, `maker`, `source`, `spec`.
  - **`id`:** a slug unique within its kind; the full key is `(kind, id)`. A reference's kind comes from the field holding it. No `frame:` prefix, which would have to agree with `kind`, and no `@2025`-style immutability suffix, since git keeps history. Generated family members get derived ids such as `stem-market/90x-6`.
  - **`maker`:** `{"type": "product", "brand", "model", "year"}` or `{"type": "generic"}`, so rows can show which parts are stand-ins.
  - **`source`:** the default source for every leaf without its own provenance.
- **Other documents (build, query, result):** `kind` and `schema_version`, plus optional `id` and `name` when saved. No `maker`, `source`, or `spec`.
- **Embedding:** embed what an item owns (a frame's sizes, so one frame model holds all its sizes rather than one record per size); reference by id what exists on its own (forks, cups, sources).
- **No `weight_g` or free-form `attrs`:** nothing reads them, and a free-form bag would make the JSON layout itself the query API (see Deferred).
- **Units in field names:** `stack_mm`, `head_tube_angle_deg`.
- **Data variants:** an internal `type` discriminator field, as OpenAPI's `discriminator` does; in SQL it is a plain column (`spec->>'type'`). Result cases use `status`, per [AGENTS.md](../AGENTS.md).
- **Query expressions are operator-keyed** (`{"all": [...]}`, `{"field": {...}}`), as MongoDB's and Elasticsearch's query languages are.
- **A fact stated by absence:** an optional object such as a fork's `suspension` is present or absent. There is no `{"type": "rigid"}` placeholder.
- **No nulls:** an optional field is present with a value or absent. Validators disagreed on an explicit `null` for an optional field (Rust serde, Go, and Ajv accepted it; Zod rejected it), so the schema forbids it. The JSON Schema export removes the `null` branches schemars 1.x adds for `Option` fields; schemars has no setting for this, so the export applies a transform. Rust serde still reads `null` as absent, but bikegeo never writes one.
- **Strict decoding everywhere:** `deny_unknown_fields` on every struct and no `#[serde(flatten)]`, which breaks it.
- **Enum values with digits:** name them explicitly (`#[serde(rename = "pressed_44")]`), because serde's `snake_case` gives `pressed44`.

### Provenance

- **Shape:** a sibling field `x_provenance` next to each annotated leaf `x`, holding `{"type": "cited", "sources": [...], "note"?}` or `{"type": "assumed", "note": "..."}`. This is today's `FieldOrigin` enum.
- **Leaves only:** `x` must be a scalar or an array of scalars annotated as a whole, never an object.
- **Defaults:** the envelope's `source` covers every leaf without its own `x_provenance`. A leaf with neither fails to load.
- **Rust:** plain fields on the wire structs (`stack_mm` and `stack_mm_provenance: Option<Provenance>`), decoded by derive alone. Core specs never see provenance. Cited-with-no-sources and assumed-with-sources are unrepresentable, replacing today's runtime check in `ValueRecord`.
- **Alternatives weighed** (local = the note sits beside its value; plain = every value stays a bare number; reorder-safe = no array positions):
  - **Inline union (today's TOML), `stack_mm: 643.2` or `{value, sources}`:** local but not plain; every reader handles two shapes.
  - **Always an object, `{value, sources}` (Wikidata statements):** local but not plain; every read unwraps `.value`.
  - **A provenance list addressed by JSON Pointer (`/spec/sizes/0/...`):** plain but not local, and not reorder-safe.
  - **A list addressed by JSONPath, or separate provenance documents (W3C PROV):** plain and reorder-safe but not local.
  - **Authoring one form and storing another:** two formats and a converter.
  - **Chosen: sibling fields,** after HL7 FHIR's `_birthDate` next to `birthDate`: local, plain, and reorder-safe. Matt chose a `_provenance` suffix over FHIR's `_` prefix: it reads as English, the Rust field and the JSON key are the same name, and nothing needs special handling.
  - **A loader pre-pass that strips annotations before decoding:** rejected for plain derive; no step rewrites input before decoding.
  - **`patternProperties` for annotations:** a pattern cannot catch a misspelled annotation; an explicit property per leaf can.
  - **Object-level annotations setting subtree defaults:** they need precedence rules between an object's annotation and its leaves'; leaf-only has none. The cost is small: the Fenrir's four combined-source fields each carry their own annotation.
- **Scalars, not just numbers:** a bore or cup standard is a cited fact as much as a length is, so strings and booleans take annotations too.

### Storage

- **JSON only:** stored data, CLI input, and output are all JSON. Agents or a future UI write the files, and any explanation that matters must be a field (`note`, a provenance note) that every reader sees, never a comment.
- **One document per file:** `v2/data/catalog/<kind>/<id>.json`, `v2/data/sources/<id>.json`, `v2/data/registry/<kind>/<id>.json`. Loading fails when a file's name or directory disagrees with its `id` or `kind`.
- **Canonical form:** serde_json's pretty printer in struct field order. A test re-encodes every data file through the Rust types and requires byte equality, which also catches unknown keys and formatting drift.
- **Sources:** documents of `kind: source` with `id`, `record`, `note`. A citation of a missing source fails to load.
- **Generated families:** only the family file is stored; members exist in the loaded catalog and in exports.
- **Export:** `bikegeo export` writes JSON Lines, one document per line with families expanded, for DuckDB, Polars, Go, and TypeScript.
- **Why not TOML:** Matt never hand-writes these files; agents or a UI do. TOML's comments invite facts that no consumer, page, or result can show, and two such facts exist today in comments. JSON is one format from file to CLI to store, editors validate it against the same schema, and pretty-printed JSON with one key per line diffs as well as TOML.
- **Also rejected:** JSON5 and JSONC (comments return; nonstandard for stores and validators) and YAML (implicit typing, indentation-sensitive structure).
- **Why one document per file:** a file maps onto one stored document or table row, git diffs stay with the item that changed, and ingestion adds a file instead of editing a shared one. Field order follows the struct, not sorted keys, so a value stays next to its provenance and the file reads like the type.
- **Migration:** today's TOML moves in one mechanical step checked by oracle parity. Comments that carry meaning become fields: the Redshift shim fact becomes the provenance note on `min_insertion_mm`, and the 455 mm trial's sign conversion becomes a note on that trial.

### Versions

- **One live version per kind:** the program reads and writes only the current version of each kind. It reads `kind` and `schema_version` first, then decodes into that version's type; an old or unknown version fails with an `error` naming the version needed.
- **A bump migrates all stored data in the same commit:** a one-off Rust function from the old version to the new, run over `v2/data`, checked by the canonical re-encoding test and oracle parity, then deleted. No old decoders stay in the binary.
- **What counts as a change:** any difference in the kind's generated JSON Schema, including a new enum value or optional field. A checked-in schema snapshot per kind and a test comparing it to the generated schema make this mechanical.
- **Shared types count:** a change to `Provenance`, the filter language, `maker`, or a standards enum bumps every kind that embeds it.
- **No freeze yet:** every kind stays at version 1 and may change freely until the plan's last step lands; the snapshot test and the bump rule start then.
- **Results are not migrated:** an old result stays readable as JSON, and its echoed query migrates like any other document.

### Cross-language contract

- **Single source of truth:** the Rust wire types. schemars generates the JSON Schema for each kind, with an explicit optional `x_provenance` property per leaf and `additionalProperties: false`.
- **Go:** plain struct tags and `DisallowUnknownFields`, plus validation against the generated schema. Go's JSON package has no sum types and no required fields, so union, required, enum, and constant rules come from the schema.
- **TypeScript:** either Ajv on the generated schema or hand-written Zod with `strictObject` and `discriminatedUnion`.
- **Implementation notes from the interop check:** Go validated with `santhosh-tekuri/jsonschema/v6`; TypeScript with Zod 4 and with Ajv's 2020-12 build (`Ajv2020`), which needs `addFormat` for the `uint`, `uint8`, `uint16`, `uint32`, `uint64`, and `double` formats schemars emits. Union errors from Ajv sometimes name the wrong branch (see Deferred).
- **Evidence:** a scratch interop project checked 3 valid documents (a frame quoted by reach, one quoted by effective top tube, a generic stem) and 14 broken ones on 2026-12-10. Each broken one had one defect: a misspelled field; a misspelled `_provenance` field; `assumed` with `sources`; `cited` without `sources`; an unknown provenance `type`; an unknown `kind`; an unknown `schema_version`; a missing number; a field from the other reach variant; a product maker without a brand; a generic maker with one; a frame spec under `kind: stem`; a number given as a string; `weight_g` in the envelope. Rust, Go with the schema, Zod, and Ajv each rejected all 14 for the intended reason; plain Go rejected 6. Any test harness must compare each rejection's reason, not only that it failed: one Rust fixture was first rejected for the wrong reason (serde's `snake_case` spelled `Pressed44` as `pressed44`).

### Interface standards

- **Closed enums in the schema crate; rules in core code.** No interface registry document (a stored list of interface ids, each naming the ids it accepts): the rules are facts from published standards, a handful of cases tests already check, and a data table would be one more input that must agree with the code. Revisit when BB shell, axle, or brake interfaces arrive.
- **Spelling:** lower snake case, family first, each value with an explicit `rename`.
  - **Bore:** `pressed_34`, `pressed_44`, `pressed_56`, `integrated_42`, `integrated_52`.
  - **Lower cup (SHIS codes):** `ec34`, `ec44`, `zs44`, `zs56`, `is42`, `is52`.
  - **Steerer:** `straight_1_1_8`, `tapered_1_1_8_to_1_1_2`; the name says which taper the code models, since 1⅛″-to-1¼″ steerers also exist.
- **Discovery:** `schema` lists allowed values and `paths` shows them for every enum path.
- **Adding a value is a schema change,** because strict readers reject unknown values; version dispatch handles it.

### Part specs

A part's `spec` holds only physical facts about that part, as quoted (unloaded). Rider and load choices are query settings; other parts are their own items. Today's data mixes the three: sag percent is baked into fork identity (three SID records for two physical forks), `cockpit.toml [defaults]` holds choices such as spacer step, and each frame embeds a default lower cup although cups, headsets, and wheels are parts in the tree.

- **`frame`:** `lower_bore`, a required `chart_basis`, and `sizes`.
  - **`chart_basis`:** `fork_axle_to_crown_mm`, `fork_offset_mm`, `lower_headset_stack_mm`: the state the chart was quoted in. Reach, stack, and the angles hold only for an assumed fork and lower cup (and any chip setting), so a chart without its basis is not a fact about the frame. When a maker does not print it, ingestion states it with `assumed` provenance. Every v1 frame already records it (`BasisFork`, `BasisLowerCup`).
  - **Each size:** `label`, `chart`, and required `min_post_insertion_mm` and `max_post_insertion_mm`. When a maker does not publish one, ingestion writes it with `assumed` provenance: 0 for the minimum, seat tube length less a 20 mm cushion for the maximum.
  - **`chart`:** `reach` (`{"type": "reach", "reach_mm"}` or `{"type": "effective_top_tube", "effective_top_tube_mm"}`), `stack_mm`, `head_tube_angle_deg`, `seat_tube_angle_deg`, `head_tube_length_mm`, `seat_tube` (`{"type": "length", "length_mm"}` or `{"type": "center_to_center", "center_to_center_mm", "top_offset_mm"}`), `bb_drop_mm`, `chainstay_mm`.
  - **Where the basis matters, the Fenrir:** Otso publishes one chart at the middle Tuning Chip position, quoted with a 495 mm / 51 mm fork on a bare head tube, plus chainstay and BB drop for the chip endpoints (440/70 middle, 450/72 rear, "with the chart fork and level axles"). The rear-position chart was derived by rotating the frame about BB until the chart fork's front axle reached the rear position's drop, by hand in a temporary test, and stored as a second frame. That derivation needs the basis; the basis also feeds the chart-consistency check when it moves to v2. The basis is model-level because Otso quotes one fork for every size; a maker quoting a fork per size needs a new schema version.
  - **Flip chips:** each position is its own frame item. Modeling adjustments properly is deferred (`frame@2`) because combinations explode: a rear chip times a suspension chip on a bike like the Tallboy. Conceptually a chip is a component choice like any other, so it belongs on the frame once modeled. Chip labels would also run through builds, row identity, filters, `limit_per` partitions, and `incompatible`, touching every document kind for one frame today. `otso-fenrir-stainless-rear` stays as v1 and v2 have it, because it is the frame Matt's survey measured, with its derived chart cited to `otso-fenrir-rear-chip` and the same 495/51 bare-head-tube basis; the derivation stays documented in that source record until `frame@2` moves it into code.
  - **Left out:** an embedded default cup, BB insert, chip deltas, and a block of interface ids for headset, BB, rear axle, brake, seatpost, and wheels (see Deferred).
- **`fork`:** `axle_to_crown_mm` (unloaded, which is fully extended for a suspension fork; "rigid" and "suspension" are the industry terms), `offset_mm`, `steerer`, and `suspension: {"travel_mm"}` present only on a suspension fork. Sag percent is a query setting, so two physical SIDs are two items rather than today's three sag-named records. A travel setting is its own item (SID D1 110 and SID D1 100): an internal spacer is an adjustment with its own geometry, deferred with chips. `suspension` sits inside `spec` rather than as a union at its top, so shared facts appear once. `offset_mm`, not `rake_mm`: charts, v1's basis forks, and `chart_basis` all say offset. Left out: axle standard, wheel size, and maximum tire (Deferred).
- **`seatpost`:** `total_length_mm`, `min_insertion_mm`, `max_insertion_mm`, `setback_mm` (unloaded), `rail_clamp_length_mm`, and `suspension: {"cradle_displacement_along_shaft_mm", "cradle_displacement_rearward_mm"}` present only on a suspension post. That displacement is a fixed static-to-dynamic step, a modeling simplification the rider does not configure; the sag step it was measured at (20%) goes in its provenance note, so nothing looks like a setting. Fork sag can be a setting because its effect follows from a model (travel times sag along the leg); a linkage post's cradle motion depends on linkage geometry the core does not model and was measured at one load. Insertion limits are as published, including the Redshift's 100 mm shim minimum; if shims become parts, that limit moves to the shim.
- **`saddle`:** the eight `SaddleMeasurements` fields as they are today.
- **`stem`:** `length_mm`, `angle_deg` (signed, positive rises), `clamp_height_mm`. No flipped flag: a flipped stem is the item with the negated angle, which a `stem_family` generates by listing both signs.
- **`stem_family`:** shared `clamp_height_mm` and groups of `length_mm` with `angles_deg`. It expands into stem items with derived ids such as `stem-market/90x-6` and replaces `[[stem_groups]]`.
- **`handlebar`:** `clamp_to_grip_mm: {x_mm, y_mm}` in the bar's own coordinates. The Persuader becomes an item computed once from the survey, citing the survey session.
- **`lower_headset_cup`:** `standard` and `stack_mm`. There are two items, the assumed generic 12 mm EC44 and the Wolf Tooth 12.25 mm on the Fenrir; queries pick whichever they mean, so there is no hidden default. "Lower headset cup" and "upper headset" are the industry terms; the core's `LowerCup` type names can follow later.
- **`upper_headset`:** `stack_mm` (generic item, assumed 6 mm). Maximum spacers is a query setting because it is a choice limited by the steerer cut, not a fact about the headset.
- **`wheel`:** `radius_mm`, the outside radius with tire. One generic 29 × 2.35–2.4 item at an assumed 372 mm.
- **`bottom_bracket`:** concentric, or `eccentric: {"spindle_offset_mm", "min_rotation_deg", "max_rotation_deg"}`.
- **`cockpit.toml [defaults]` empties:** upper stack, wheel radius, and stem clamp height become items; spacer step, maximum spacers, and rail pitch become query settings.

### Build

- **Shape:** `parts` maps each slot (`frame`, `bottom_bracket`, `lower_headset_cup`, `fork`, `front_wheel`, `rear_wheel`, `upper_headset`, `stem`, `handlebar`, `seatpost`, `saddle`) to `{"item": id}` plus the value of the joint that attaches that part: `size` on the frame, `sag_pct` on a suspension fork, `spacers_mm` on the stem, `heading_deg` on the handlebar, `insertion_mm` on the seatpost, `rail_offset_mm` and `rail_pitch_deg` on the saddle, and `rotation_deg` on an eccentric BB.
- **Why per part:** in the kinematic tree each non-base part hangs from one joint, so its value goes on the child part. It reads like a mechanic's build sheet. Fork sag sets the passive joint for the dynamic load, so static and dynamic placements both come from one build. Front and rear wheels are separate entries, so mixed wheel sizes need nothing special.
- **Workshop quantities, not raw joint values:** each field's schema doc states its zero and sign.
  - **`saddle.rail_pitch_deg`:** the rails' angle from horizontal, static on level ground, positive nose-up.
  - **`handlebar.heading_deg`:** the heading of the bar's reference direction (its local +X), static on level ground. Each handlebar item's doc says what that direction is; for the Persuader, horizontal-forward as surveyed on the Fenrir, so 0 means rolled as surveyed.
  - **`saddle.rail_offset_mm`:** zero centered on the rail markings, positive forward.
  - **`seatpost.insertion_mm`, `stem.spacers_mm`, `fork.sag_pct`:** natural zeros, unchanged. The eccentric BB's `rotation_deg` waits for an eccentric frame.
  - **Placement stays forward:** saddle and bar are tree leaves that do not affect how the bike sits on the ground, so a world angle becomes a joint value by placing the rest and subtracting the parent's heading.
  - **Static in the build, dynamic in the goal:** the query's fit goals stay dynamic for comparison across bikes; a row's build carries the static values to set in the workshop.
- **No defaults:** every value is required. A value that exists only for some items (`sag_pct`, `rotation_deg`) is checked against the item at assembly, with a typed error.
- **No `stem_flipped` or `steerer_cut`:** a flip is a different stem item, and steerer cut is deferred with catalog breadth.
- **Build and query stay separate kinds:** a build is one bike by id; a query is a search. Unifying them was considered and rejected: a query that matches one bike today can match two after a catalog change, while a build is fixed by its ids; and a build fixes joint values (forward kinematics) that a query leaves for fit to solve (inverse kinematics), which would otherwise need equality filters on solved decimals. A query pinning every part by id with joints free is still a query, "fit this parts list". They share slot names, every result row embeds a build, and a separate command evaluates one build by forward placement without fit.

### Survey

- **Document:** one `survey` per measuring session at `v2/data/surveys/<id>.json`, with `id`, `name`, `source` (the default provenance for its measurements), no `maker`, and a `spec`.
- **Why references:** a corrected catalog value then reaches the survey reconciliation too; today's `rider_fit.toml` copies fork and cup numbers.
- **`parts`:** catalog item references for only the slots reconciliation uses (frame with size, fork, lower headset cup, wheels, seatpost, handlebar), never copied part numbers. The inline 372 mm radius becomes a generic wheel item with `assumed` radius.
- **`measurements`:** static and Cartesian as taken: `static_brp_mm`, `static_grip_mm`, `static_clamp_to_grip_mm` (each `{x_mm, y_mm}`), `fork_seated_sag_mm`, and `uncertainty_mm` for BRP and grip.
- **`trials`:** embedded, each `{label, brp_angle_delta_deg, verdict, note}` relative to the session. Trials are a recorded fact; a what-if becomes a trial only once ridden and added here. `verdict` replaces `status`, which AGENTS.md reserves for result cases. `verdict` is an enum (`balanced`, `tested`); the v1 sign conversion moves into the 455 mm trial's note.
- **Derived handlebar:** the Persuader item is computed once at ingestion from `static_clamp_to_grip_mm` and cites the survey.
- **Seated sag vs. `fork_sag_pct`:** the survey's sag is a measured fact used to reconcile the session; the query setting is the sag a candidate fork is computed at.
- **No `rider` kind** until a second rider exists.
- **`resolve-fit`** prints the resolved target for any fit section, the starting point for client arithmetic. A saved what-if such as "460 mm plus 0.5°" is a `fit` registry entry with an explicit `target` and a note; it keeps its numbers if the survey is reconciled again, and each result's `resolved_fit` shows what ran.

### Query

- **Fit target:** BRP posture (height and angle) plus a hand relation (`coupled_to_brp` or `fixed_hands` with `grip_delta_mm`). It is always dynamic and measured from the BB spindle.
  - **Polar BRP:** saddle fore-aft at a fixed BRP height moves on a circle about BB (charter section 2). Fixed hands stay a Cartesian offset, because a fixed grip really is a fixed point.
  - **No BRP tolerance:** fit reaches BRP exactly or reports a rear-limit miss with its angle shortfall; a tolerance box would be a second pass/miss rule that disagrees with fit.
  - **No load-state field:** a target means something only dynamic, so a field that can hold one value would just be another way to make a mistake.
  - **Forms:** `survey` (a survey session id, a trial label, and a required `hands` choice, which replaces the CLI's `--hands`), or `target` (explicit numbers).
  - **Goals beside the position:** `saddle_rail_pitch_deg` and `bar_heading_deg`. The charter treats bar orientation as a fit goal, solved like saddle tilt.
  - **Resolved numbers:** every result echoes the resolved target. Stored derived targets would go stale when the survey is reconciled again; stored recipes (section 1, Registry) do not.
- **Grip oval:** removed from `FitTarget` and from layer 2, because it is a judgment about which frames are close enough, not a measurement of the fit.
  - **The leak it fixes:** `fit` used the oval to choose `Reachable` over `HandsOutOfRange`, and `CockpitReach` dropped spacer steps outside it: choices inside the layer that never chooses. The fact underneath, each setup's grip error, was already computed.
  - **Why not optional on `FitTarget`:** two fits with the same position would disagree about pass and miss; a pass/miss threshold removes rows, which makes it a filter; and a saved fit would carry a tolerance chosen for one question.
  - **In a query:** the setting `grip_oval`, which adds the row figure `grip_oval_r`. Filtering (today's pass rule is `grip_oval_r` at most 1.0) and ordering on it use ordinary paths.
- **Part selection:** each slot in `parts` holds one filter expression. A missing slot means every item of that kind compatible with the rest of the build. The sketch's `free`/`pinned`/`where`/`parametric` slot forms collapse into this: free is a missing slot, pinned is an `id` filter, and parametric is deferred.
- **Filter language:** `all`, `any`, `not`, and leaves `{"field": {"path": "...", <op>: ...}}` with ops `eq`, `in`, `gte`, `lte`, `between`, `exists`.
  - **Why paths, not typed leaves per slot:** a new spec field is filterable with no new code, and dotted paths translate directly to MongoDB and SQL. The risk that the JSON layout becomes the query API, so a renamed field quietly matches nothing, is closed by checking paths and by versioning: a rename is a schema change whose migration updates stored queries. MongoDB-style keys (`{"size.chart.stack_mm": {...}}`) were rejected because data in keys defeats strict typing of the query; the leaf is named `field` (the sketch's `attr`) because the free-form `attrs` bag is gone.
  - **Paths:** dotted paths checked against the generated schema when the query is read. An unknown path or a wrong op for the type fails. One generic walker follows the schema's `properties`, `$ref`, and `oneOf`, so path checking needs no per-kind code; evaluation runs on the decoded document as `serde_json::Value`. Unlike the rejected provenance pre-pass, this check runs after decoding and rewrites nothing; it is needed because a path's validity depends on another kind's schema, which the query's own decoder cannot know. Errors name the path and the valid next segments.
  - **Frames:** a frame candidate is one frame in one size, so paths reach the size through `size.…`, avoiding MongoDB's "any element matches" behavior. In SQL this is a lateral join over `spec->'sizes'`.
  - **Row filter:** the top-level `where` uses the same language on result rows, after computation. Slot filters run before.
  - **No exact equality on decimal numbers:** `eq` and `in` apply to strings, booleans, and integers, because decimal values carry measurement and rounding error; use `between`.
  - **Absent fields:** a comparison on an absent field is false (for example `reach_mm` on an effective-top-tube chart); only `exists` tests absence, and `not` simply flips. In SQL, `COALESCE(…, false)`; MongoDB's `$not` differs, and this follows SQL.
  - **Discovery:** `bikegeo schema` prints schemas and `bikegeo paths` the filterable paths per slot.
- **Order:** a list of `{"path", "direction"}`, applied in turn like `ORDER BY`. There are no weights and no `score`: v1's weighted total of unvalidated preference curves reordered its leaders within the target's uncertainty, and layer 2 never chooses, so every preference is one the user writes and sees. Figures such as `rail_margin_min_mm` exist on rows so they can be ordered on; this replaced an earlier list of named criteria (`closest_grip`, `most_rail_margin`) so filters and order share one path language. Rows still tied are output in identity order (frame, size, fork, stem, spacers) only for repeatability; this is not a preference. Rows lacking a figure sort after rows that have it.
- **Limits:** `limit` and `limit_per: {"partition": [paths], "count"}`, like SQL's `ROW_NUMBER() OVER (PARTITION BY …)`. These replace `group_by_frame` and `top_per_frame`; `limit_per` on frame and size is the sketch's frame-ranking mode.
- **Stand-ins:** generic catalog items, including generated families such as the stem grid. A row with a generic stem is the answer to "what would this frame need", with exact figures, through the same filters and order as every row, and reproducible because generic items have ids. The cost: answers are limited to the catalog's grid (10 mm stem lengths at market angles), which is also what can be bought.

### Query document and settings

- **Top-level keys follow the roles in AGENTS.md's order:** `parts` (filters on candidates), `fit` and `settings` (settings), `where` (row filter), `order`, `limit`, `limit_per`.
- **`settings`:** `fork_sag_pct`, `spacer_step_mm`, `max_spacers_mm`, `grip_oval`, `eccentric_bb_step_deg`.
- **No defaults in code:** every setting that can affect a row is required. The result echoes the resolved query.
- **Settings that depend on the candidates:** `fork_sag_pct` is required when the filtered fork slot includes a suspension fork and rejected when it cannot. `eccentric_bb_step_deg` follows the same rule for eccentric BBs. Both are checked after slot filtering, with a typed error.
- **One value per setting:** comparing two sag values takes two queries, because a figure that assumes a different setting belongs to a second query. The spike's mix of sag values across frames was ad hoc.
- **Shorthand comes from the registry, not defaults:** named entries give brevity without hiding values in code.

### Registry

- **Purpose:** named, documented fits, option families, and settings bundles that Matt works with for a while and then tweaks, and that agents can discover instead of relying on hidden defaults.
- **Kinds:** `fit` (a position recipe plus goals), `parts` (an option family of slot filters), `settings` (a settings bundle), and saved `query` documents. Each section kind is named for the query section it fills.
- **References:** a query's `parts`, `fit`, or `settings` is `{"ref": "id"}` or `{"inline": {…}}`, keyed so decoding stays strict. A reference replaces the section whole. There is no merging: to tweak, copy the entry under a new name or write the section inline. JSON Merge Patch (RFC 7396) was rejected because it adds precedence rules and deletes keys with `null`. Registry entries cannot reference other entries, so there are no chains or cycles.
- **`fit` is its own top-level section** so a fit and a settings bundle can be referenced independently.
- **Required `note`:** every registry entry says what it is for.
- **Discovery:** `bikegeo list <kind>` shows ids, names, and notes; `bikegeo show <kind> <id>` prints one entry. An unknown `ref` fails, listing the ids that exist.
- **Reproducibility:** references are live, so editing an entry changes later runs. Each result echoes the fully resolved query and the ids it used, and git keeps each entry's history.

### Results

- **Row:** one candidate build and what fit made of it, as a union on `status`. Fit misses are rows, so a near miss and its size are visible and can be ordered and filtered like any row. `status` sits on the row because `build` and `setup` exist only in some cases.
  - **`reached`:** `parts`, `handling`, `build`, `setup`.
  - **`rear_limit`:** the same plus `angle_miss_deg`; its setup is the clamped one.
  - **`height_out_of_range`:** `parts`, `handling`, `miss_mm`. No configuration exists, so there is no `build` or `setup`.
- **Why one row per complete setup:** the fit-lab branch pre-picked one setup per parts combination and hid a passing 90 mm stem (`docs/blockers.md` 1.3 on that branch); with every setup a row, filters drop setups before anything is chosen. Counts across setups are aggregates, left to clients. Flat rows read directly into `jq`, DuckDB, and Polars.
- **Why misses are rows:** a rear-limit miss of 0.15° is often the most useful row in a comparison. The notebook's "Reachable only" toggle becomes a `where` on `status`.
- **`parts` (every case):** item ids per slot plus what the query fixed (frame size, fork sag), never joint values, so `where` and `limit_per` paths such as `parts.frame.item` reach every row.
- **`handling` (every case):** `static` and `dynamic` objects with the same fields: `head_tube_angle_deg`, `seat_tube_angle_deg`, `trail_mm`, `wheelbase_mm`, `rear_center_mm`, `bb_drop_mm`, `reach_mm`, `stack_mm`, `effective_top_tube_mm`, `fork_axle_to_crown_mm`, `pitch_deg`. Static serves workshop reproduction; dynamic serves comparison.
- **`build`:** a complete build document, including joint values, that can be saved and re-run.
- **`setup`:** what fit solved, in the coordinates the motion follows.
  - **`brp`:** `height_mm` and `angle_deg` about the dynamic spindle.
  - **`bb_height_mm`.**
  - **`grip_miss_mm`:** `{x_mm, y_mm}`, placed grip minus target. It is a difference, not a position, so it does not say `delta`.
  - **`grip_oval_r`:** present only when the query sets `grip_oval`.
  - **`brp_reach`:** at the target BRP height, the reachable `min_angle_deg` and `max_angle_deg` (absolute, in the target's coordinates) plus `forward_room_deg` and `rearward_room_deg`, which exist so rows can be filtered and ordered by room. On a `rear_limit` row one room is negative and equals `angle_miss_deg`. It depends only on the rear of the bike, so rows that differ in cockpit parts repeat it. Rail margin alone hides a build whose limit is seatpost insertion. Whether the hands can follow across the range is a client coverage question.
  - **`margins`:** one entry per adjustable joint (`seat_insertion`, `rail_offset`, `stem_spacers`, and `bb_rotation` in degrees for an eccentric BB), each with `to_min_mm`, `to_max_mm`, `min_mm`.
- **Incompatible parts are not rows** (no bike can be assembled from them, and with a free fork slot most of the Cartesian product is incompatible and would swamp the real rows). They are not silent either: the fit-lab branch dropped `assembly_error` rows without a word (`docs/blockers.md` 1.4). The result's `incompatible` list has one entry per mismatched joint between two parts, not one per full combination: `joint` (`lower_cup_in_bore` or `steerer_in_lower_cup`), `host: {slot, item, accepts: [standards]}`, and `inserted: {slot, item, standard}`. `accepts` says directly what would fix the mismatch. The core's typed error carries the same three facts.
- **Bad data fails the whole query:** a catalog value that fails validation is an error, not an incompatibility.
- **Result document:** `kind: result` with
  - **`query`:** the query as it ran, registry references expanded;
  - **`refs`:** the registry ids it used;
  - **`resolved_fit`:** the fit as explicit numbers in the inline `target` shape, ready to paste into a what-if query;
  - **`matched_row_count`:** rows that passed `where`, before `limit` and `limit_per`;
  - **`rows`, `incompatible`;**
  - **`assumed_inputs`:** every `assumed` value behind the returned rows, plus the survey session's when the fit came from the survey, listed once per result with `kind`, `id`, dotted `path` (frames through `size.…`), `value`, `note`.
- **Assumptions reach the user one way:** core fallbacks moved into the data as `assumed` values (see the frame's insertion limits), so code assumptions and catalog assumptions both appear in `assumed_inputs`.
- **Errors:** a failed query (bad path, unknown ref, missing or rejected setting, bad catalog data) writes `{"kind": "error", "errors": [{"code", "at", "message", "expected"?}]}` to stdout with a non-zero exit, so an agent always parses JSON. `code` is a stable enum, and every problem found is reported at once. Incompatible parts and fit misses are not errors.

### CLI

- **Binary:** `bikegeo-cli` while v1's Go `bikegeo` is the oracle; `bikegeo …` in this plan means this binary.
- **Commands (verbs; input a document file or `-` for stdin, never flags repeating document fields):**
  - **`query`:** a query document to a `result`.
  - **`evaluate`:** a `build` document placed without fit, to an `evaluation` (the row's `handling` plus placed BRP, grip, BB height, margins).
  - **`render`:** an SVG side view of a build; the one non-JSON output.
  - **`resolve-fit`:** a fit section exactly as a query's `fit` holds it (`ref`, inline survey trial, or target) to its resolved target, in the inline `target` shape a result's `resolved_fit` uses. One command covers every fit form, so "460 mm plus 0.5°" is `resolve-fit`, then adding 0.5 to `brp.angle_deg`, then a query.
  - **`list <kind>`:** JSON Lines of `{kind, id, name, note}` for items, sources, surveys, and registry entries.
  - **`show <kind> <id>`:** one stored document as written.
  - **`export`:** JSON Lines of every document, families expanded. Not called `catalog`, which names only the data layer.
  - **`schema <kind>`:** the JSON Schema for any kind, including `query`, `result`, `error`.
  - **`paths <kind>`:** every filterable and orderable path for a slot or for rows, with type and allowed operators, produced by the same walker that validates paths.
- **Conventions:** pretty canonical JSON on stdout (JSON Lines for `list` and `export`); an `error` document with non-zero exit on failure; zero rows is success.
- **`--data <dir>`:** the one global flag, where the data lives (not a calculation setting, so the no-defaults rule does not apply); absent, the `v2/data` of the checkout the binary was built from.
- **`render` and overlays:** multi-bike overlays like the fit-lab branch's `compare-svg` become client work or a later reference feature.
- **Retired:** `--hands`, `--trial`, `--out-dir`, and the fit-lab branch's `batch`, `compare-svg`, and `catalog`. Comparison logic in `lab.rs` goes to the library or to clients.

### Layer 1 and 2 changes implied

- **`fit` classifies the rear only:** `Reachable`, `BrpHeightOutOfRange`, or `RearLimit`. `HandsOutOfRange` and `FitGoals.grip_oval` go away. `CockpitReach` reports grip positions for every spacer step, and the oval cut moves to layer 3. The v1 oracle pass counts (651 and 0) then come from the layer-3 filter and must match.
- **`analysis`:** the hidden tie-break chain in `preference.rs` goes away; the query's order is the whole chain.
- **`BikeError::IncompatibleHeadset(String)`** becomes a typed error naming the joint and both sides.
- **`ForkSpec`:** loses sag; `rake` is renamed `offset`.
- **Rail offset slides along +X** in the core, so positive is forward without a sign flip in any loader; its tests and oracle comparisons update with it.
- **No insertion fallbacks in the core:** `FRAME_INSERTION_CUSHION` and the zero minimum leave `frame.rs` and `catalog.rs`; both limits are required inputs, and the cushion moves to ingestion as an assumed value.

---

## 2. Open

- **Saved builds:** where a build saved with an `id` lives (for example `v2/data/builds/`), and whether builds join the registry.
- **`evaluation` fields:** the plan names its contents (`handling`, placed BRP and grip, BB height, margins); the exact shape is settled with the signatures.
- **Eccentric-BB handling:** handling depends on the BB's rotation, so a height-miss row on an eccentric frame has no single rotation to report. Settle it when an eccentric frame enters the data.

---

## 3. Deferred

- **Union error clarity:** OpenAPI's `discriminator` keyword in the exported schema, so outside validators such as Ajv name the right union branch. The CLI's own errors already do; add it with a schemars transform when an outside validator exists.

- **Query forms for operations:** offsets from a trial, sweeps, and neighborhoods. Non-goals under "Scope of documents"; clients compose them.

- **Frame adjustments (`frame@2`):** flip chips and other adjustments as a per-size, settings-tagged `charts` list, with sag in `chart_basis`. The motivating case is a full-suspension bike with chips, such as the Santa Cruz Tallboy. Fork travel spacers belong to the same design.
- **Parametric slots and `needs`:** design optimization in layer 3, looping through layer-1 parameters.
- **Interfaces and catalog breadth:** BB shell, axle, brake, and wheel-size interfaces, tire clearance, `weight_g`, free-form attributes, hoods/drops/tops grip positions, bar width, steerer cut length, and seatpost shims.
- **Frame fork limits:** a frame's allowed fork axle-to-crown and offset ranges, and an `incompatible` entry when a fork falls outside them.
- **Dominance:** statewise dominance as a kind of order.
- **Pinning shorthand:** sugar for pinning one frame size.
- **Reference builds:** a query naming a build as a reference, like v1's coverage anchor and `mark_brp_angle_delta` landmarks: it adds figures measured against the build and never changes which rows appear.
- **More `chart_basis` fields:** a chart quoted at sag or at an eccentric BB's nominal position, a chart assuming mixed wheel sizes, and a fork basis quoted per size.
- **More provenance variants:** `measured` and `derived`, using the charter's evidence words, when a reader needs to tell them apart.
- **Exact stand-in dimensions:** answers such as "a 97 mm stem at −4°" need the deferred parametric slots.

---

## 4. Implementation sequence

1. Design questions settled with Matt (2026-12-10).
2. P1 and P2 as the charter states, plus the layer-2 changes in section 1.
3. Rename the existing crates (no behavior change) and add the no-prefix rule to `v2/AGENTS.md` following [UPDATING_AGENTS.md](UPDATING_AGENTS.md).
4. Write the `schema` crate at `v2/crates/schema` from this plan, with signatures proposed first, strict round-trip and negative fixture tests checked by reason, and JSON Schema export.
5. Load the catalog through the schema in `data`, with oracle parity unchanged.
6. The `api` crate and the thin CLI replace `evaluate`, `render`, and the `lab.rs` subcommands.
7. P4: port the fit-lab notebook onto query documents.
8. Add the per-kind schema snapshot test, which starts the version bump rule.
9. Rewrite charter section 7's P3 to point here and replace the charter's TOML wording (sections 2 and 6C) with JSON, then move settled contracts into crate docs as they land.
