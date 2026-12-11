# v2 Schema, Query, and CLI Plan

This plan replaces P3 of the `v2-fit-lab-prep` sequence in [V2_CHARTER.md](V2_CHARTER.md) section 7. P1, P2, and P4 stand as written there. It grew out of a schema sketch of Matt's and defines versioned JSON documents for catalog items, builds, queries, and results, read and written by a schema crate, run by a library crate, and driven by a thin CLI that replaces today's ad hoc `bikegeo-cli` flags and the fit-lab subcommands. The v1 Go CLI stays as the reference oracle.

Design is settled one question at a time with Matt in conversation. Sections below say whether each point is decided, open, or deferred.

---

## 1. Decided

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

### Documents and envelope

- **Model:** the Kubernetes resource pattern. Every document has `kind` and `schema_version` as separate fields, so a store can select all of one kind across versions.
- **Catalog item envelope:** `kind`, `schema_version`, `id`, `name`, `maker`, `source`, `spec`.
  - **`id`:** a slug unique within its kind; the full key is `(kind, id)`. A reference's kind comes from the field holding it.
  - **`maker`:** `{"type": "product", "brand", "model", "year"}` or `{"type": "generic"}`, so rows can show which parts are stand-ins.
  - **`source`:** the default source for every leaf without its own provenance.
- **Other documents (build, query, result):** `kind` and `schema_version`, plus optional `id` and `name` when saved. No `maker`, `source`, or `spec`.
- **Embedding:** embed what an item owns (a frame's sizes); reference by id what exists on its own (forks, cups, sources).
- **Units in field names:** `stack_mm`, `head_tube_angle_deg`.
- **Data variants:** an internal `type` discriminator field. Result cases use `status`, per [AGENTS.md](../AGENTS.md).
- **A fact stated by absence:** an optional object such as a fork's `suspension` is present or absent. There is no `{"type": "rigid"}` placeholder.
- **No nulls:** an optional field is present with a value or absent. The JSON Schema export removes the `null` branches schemars adds for `Option` fields. Rust serde still reads `null` as absent, but bikegeo never writes one.
- **Strict decoding everywhere:** `deny_unknown_fields` on every struct and no `#[serde(flatten)]`, which breaks it.
- **Enum values with digits:** name them explicitly (`#[serde(rename = "pressed_44")]`), because serde's `snake_case` gives `pressed44`.

### Provenance

- **Shape:** a sibling field `x_provenance` next to each annotated leaf `x`, holding `{"type": "cited", "sources": [...], "note"?}` or `{"type": "assumed", "note": "..."}`. This is today's `FieldOrigin` enum.
- **Leaves only:** `x` must be a scalar or an array of scalars annotated as a whole, never an object.
- **Defaults:** the envelope's `source` covers every leaf without its own `x_provenance`. A leaf with neither fails to load.
- **Rust:** plain fields on the wire structs (`stack_mm` and `stack_mm_provenance: Option<Provenance>`), decoded by derive alone. Core specs never see provenance.

### Storage

- **JSON only:** stored data, CLI input, and output are all JSON. Agents or a future UI write the files, and any explanation that matters must be a field (`note`, a provenance note) that every reader sees, never a comment.
- **One document per file:** `v2/data/catalog/<kind>/<id>.json`, `v2/data/sources/<id>.json`, `v2/data/registry/<kind>/<id>.json`. Loading fails when a file's name or directory disagrees with its `id` or `kind`.
- **Canonical form:** serde_json's pretty printer in struct field order. A test re-encodes every data file through the Rust types and requires byte equality, which also catches unknown keys and formatting drift.
- **Sources:** documents of `kind: source` with `id`, `record`, `note`. A citation of a missing source fails to load.
- **Generated families:** only the family file is stored; members exist in the loaded catalog and in exports.
- **Export:** `bikegeo export` writes JSON Lines, one document per line with families expanded, for DuckDB, Polars, Go, and TypeScript.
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
- **Evidence:** a scratch interop project checked 3 valid and 14 broken documents on 2026-12-10. Rust, Go with the schema, Zod, and Ajv each rejected all 14 for the intended reason; plain Go rejected 6. Any test harness must compare each rejection's reason, not only that it failed.

### Interface standards

- **Closed enums in the schema crate; rules in core code.** No interface registry document (a stored list of interface ids, each naming the ids it accepts): the rules are facts from published standards, a handful of cases tests already check, and a data table would be one more input that must agree with the code. Revisit when BB shell, axle, or brake interfaces arrive.
- **Spelling:** lower snake case, family first, each value with an explicit `rename`.
  - **Bore:** `pressed_34`, `pressed_44`, `pressed_56`, `integrated_42`, `integrated_52`.
  - **Lower cup (SHIS codes):** `ec34`, `ec44`, `zs44`, `zs56`, `is42`, `is52`.
  - **Steerer:** `straight_1_1_8`, `tapered_1_1_8_to_1_1_2`; the name says which taper the code models, since 1⅛″-to-1¼″ steerers also exist.
- **Discovery:** `schema` lists allowed values and `paths` shows them for every enum path.
- **Adding a value is a schema change,** because strict readers reject unknown values; version dispatch handles it.

### Part specs

A part's `spec` holds only physical facts about that part, as quoted. Rider and load choices are query settings; other parts are their own items.

- **`frame`:** `lower_bore`, a required `chart_basis`, and `sizes`.
  - **`chart_basis`:** `fork_axle_to_crown_mm`, `fork_offset_mm`, `lower_headset_stack_mm`: the state the chart was quoted in. When a maker does not print it, ingestion states it with `assumed` provenance. Every v1 frame already records it (`BasisFork`, `BasisLowerCup`).
  - **Each size:** `label`, `chart`, and required `min_post_insertion_mm` and `max_post_insertion_mm`. When a maker does not publish one, ingestion writes it with `assumed` provenance: 0 for the minimum, seat tube length less a 20 mm cushion for the maximum.
  - **`chart`:** `reach` (`{"type": "reach", "reach_mm"}` or `{"type": "effective_top_tube", "effective_top_tube_mm"}`), `stack_mm`, `head_tube_angle_deg`, `seat_tube_angle_deg`, `head_tube_length_mm`, `seat_tube` (`{"type": "length", "length_mm"}` or `{"type": "center_to_center", "center_to_center_mm", "top_offset_mm"}`), `bb_drop_mm`, `chainstay_mm`.
  - **Flip chips:** each position is its own frame item. `otso-fenrir-stainless-rear` stays as v1 and v2 have it, because it is the frame Matt's survey measured, with its derived chart cited to `otso-fenrir-rear-chip`.
  - **Left out:** an embedded default cup, BB insert, chip deltas, and a block of interface ids for headset, BB, rear axle, brake, seatpost, and wheels (see Deferred).
- **`fork`:** `axle_to_crown_mm` (unloaded, which is fully extended for a suspension fork), `offset_mm`, `steerer`, and `suspension: {"travel_mm"}` present only on a suspension fork. Sag percent is a query setting. A travel setting is its own item: SID D1 110 and SID D1 100.
- **`seatpost`:** `total_length_mm`, `min_insertion_mm`, `max_insertion_mm`, `setback_mm` (unloaded), `rail_clamp_length_mm`, and `suspension: {"cradle_displacement_along_shaft_mm", "cradle_displacement_rearward_mm"}` present only on a suspension post. That displacement is a fixed static-to-dynamic step, a modeling simplification the rider does not configure. The sag step it was measured at goes in its provenance note.
- **`saddle`:** the eight `SaddleMeasurements` fields as they are today.
- **`stem`:** `length_mm`, `angle_deg` (signed, positive rises), `clamp_height_mm`. No flipped flag: a flipped stem is the item with the negated angle, which a `stem_family` generates by listing both signs.
- **`stem_family`:** shared `clamp_height_mm` and groups of `length_mm` with `angles_deg`. It expands into stem items with derived ids such as `stem-market/90x-6` and replaces `[[stem_groups]]`.
- **`handlebar`:** `clamp_to_grip_mm: {x_mm, y_mm}` in the bar's own coordinates. The Persuader becomes an item computed once from the survey, citing the survey session.
- **`lower_headset_cup`:** `standard` and `stack_mm`. There are two items, the assumed generic 12 mm EC44 and the Wolf Tooth 12.25 mm on the Fenrir.
- **`upper_headset`:** `stack_mm`.
- **`wheel`:** `radius_mm`, the outside radius with tire.
- **`bottom_bracket`:** concentric, or `eccentric: {"spindle_offset_mm", "min_rotation_deg", "max_rotation_deg"}`.
- **`cockpit.toml [defaults]` empties:** upper stack, wheel radius, and stem clamp height become items; spacer step, maximum spacers, and rail pitch become query settings.

### Build

- **Shape:** `parts` maps each slot (`frame`, `bottom_bracket`, `lower_headset_cup`, `fork`, `front_wheel`, `rear_wheel`, `upper_headset`, `stem`, `handlebar`, `seatpost`, `saddle`) to `{"item": id}` plus the value of the joint that attaches that part: `size` on the frame, `sag_pct` on a suspension fork, `spacers_mm` on the stem, `heading_deg` on the handlebar, `insertion_mm` on the seatpost, `rail_offset_mm` and `rail_pitch_deg` on the saddle, and `rotation_deg` on an eccentric BB.
- **Why per part:** in the kinematic tree each non-base part hangs from one joint, so its value goes on the child part.
- **Workshop quantities, not raw joint values:** each field's schema doc states its zero and sign.
  - **`saddle.rail_pitch_deg`:** the rails' angle from horizontal, static on level ground, positive nose-up.
  - **`handlebar.heading_deg`:** the heading of the bar's reference direction (its local +X), static on level ground. Each handlebar item's doc says what that direction is; for the Persuader, horizontal-forward as surveyed on the Fenrir, so 0 means rolled as surveyed.
  - **`saddle.rail_offset_mm`:** zero centered on the rail markings, positive forward.
  - **`seatpost.insertion_mm`, `stem.spacers_mm`, `fork.sag_pct`:** natural zeros, unchanged. The eccentric BB's `rotation_deg` waits for an eccentric frame.
  - **Placement stays forward:** saddle and bar are tree leaves that do not affect how the bike sits on the ground, so a world angle becomes a joint value by placing the rest and subtracting the parent's heading.
  - **Static in the build, dynamic in the goal:** the query's fit goals stay dynamic for comparison across bikes; a row's build carries the static values to set in the workshop.
- **No defaults:** every value is required. A value that exists only for some items (`sag_pct`, `rotation_deg`) is checked against the item at assembly, with a typed error.
- **Build and query stay separate kinds:** a build is one bike by id; a query is a search. They share slot names, every result row embeds a build, and a separate command evaluates one build by forward placement without fit.

### Survey

- **Document:** one `survey` per measuring session at `v2/data/surveys/<id>.json`, with `id`, `name`, `source` (the default provenance for its measurements), no `maker`, and a `spec`.
- **`parts`:** catalog item references for only the slots reconciliation uses (frame with size, fork, lower headset cup, wheels, seatpost, handlebar), never copied part numbers. The inline 372 mm radius becomes a generic wheel item with `assumed` radius.
- **`measurements`:** static and Cartesian as taken: `static_brp_mm`, `static_grip_mm`, `static_clamp_to_grip_mm` (each `{x_mm, y_mm}`), `fork_seated_sag_mm`, and `uncertainty_mm` for BRP and grip.
- **`trials`:** embedded, each `{label, brp_angle_delta_deg, verdict, note}` relative to the session. `verdict` is an enum (`balanced`, `tested`); the v1 sign conversion moves into the 455 mm trial's note.
- **Derived handlebar:** the Persuader item is computed once at ingestion from `static_clamp_to_grip_mm` and cites the survey.
- **Seated sag vs. `fork_sag_pct`:** the survey's sag is a measured fact used to reconcile the session; the query setting is the sag a candidate fork is computed at.
- **No `rider` kind** until a second rider exists.
- **`resolve-fit`** prints the resolved target for any fit section, the starting point for client arithmetic. A saved what-if such as "460 mm plus 0.5°" is a `fit` registry entry with an explicit `target` and a note; it keeps its numbers if the survey is reconciled again, and each result's `resolved_fit` shows what ran.

### Query

- **Fit target:** BRP posture (height and angle) plus a hand relation (`coupled_to_brp` or `fixed_hands` with `grip_delta_mm`). It is always dynamic and measured from the BB spindle.
  - **Forms:** `survey` (a survey session id, a trial label, and a required `hands` choice), or `target` (explicit numbers).
  - **Goals beside the position:** `saddle_rail_pitch_deg` and `bar_heading_deg`. The charter treats bar orientation as a fit goal, solved like saddle tilt.
  - **Resolved numbers:** every result echoes the resolved target. Stored derived targets would go stale when the survey is reconciled again; stored recipes (section 1, Registry) do not.
- **Grip oval:** removed from `FitTarget` and from layer 2. In a query it is the setting `grip_oval`, which adds the row figure `grip_oval_r`. Filtering and ordering on it use ordinary paths.
- **Part selection:** each slot in `parts` holds one filter expression. A missing slot means every item of that kind compatible with the rest of the build. Pinning is an `id` filter. There is no `"free"`, `"pinned"`, or `"parametric"`.
- **Filter language:** `all`, `any`, `not`, and leaves `{"field": {"path": "...", <op>: ...}}` with ops `eq`, `in`, `gte`, `lte`, `between`, `exists`.
  - **Paths:** dotted paths checked against the generated schema when the query is read. An unknown path or a wrong op for the type fails.
  - **Frames:** a frame candidate is one frame in one size, so paths reach the size through `size.…`. In SQL this is a lateral join over `spec->'sizes'`.
  - **Row filter:** the top-level `where` uses the same language on result rows, after computation. Slot filters run before.
  - **No exact equality on decimal numbers:** `eq` and `in` apply to strings, booleans, and integers.
  - **Absent fields:** a comparison on an absent field is false; only `exists` tests absence. In SQL, `COALESCE(…, false)`.
  - **Discovery:** `bikegeo schema` prints schemas and `bikegeo paths` the filterable paths per slot.
- **Order:** a list of `{"path", "direction"}`, applied in turn like `ORDER BY`. There are no weights and no `score`. Figures such as `rail_margin_min_mm` exist on rows so they can be ordered on. Rows still tied are output in identity order (frame, size, fork, stem, spacers) only for repeatability; this is not a preference. Rows lacking a figure sort after rows that have it.
- **Limits:** `limit` and `limit_per: {"partition": [paths], "count"}`, like SQL's `ROW_NUMBER() OVER (PARTITION BY …)`. These replace `group_by_frame` and `top_per_frame`.
- **Stand-ins:** generic catalog items, including generated families such as the stem grid. A row with a generic stem is the answer to "what would this frame need".

### Query document and settings

- **Top-level keys follow the roles in AGENTS.md's order:** `parts` (filters on candidates), `fit` and `settings` (settings), `where` (row filter), `order`, `limit`, `limit_per`.
- **`settings`:** `fork_sag_pct`, `spacer_step_mm`, `max_spacers_mm`, `grip_oval`, `eccentric_bb_step_deg`.
- **No defaults in code:** every setting that can affect a row is required. The result echoes the resolved query.
- **Settings that depend on the candidates:** `fork_sag_pct` is required when the filtered fork slot includes a suspension fork and rejected when it cannot. `eccentric_bb_step_deg` follows the same rule for eccentric BBs. Both are checked after slot filtering, with a typed error.
- **One value per setting:** comparing two sag values takes two queries, because a figure that assumes a different setting belongs to a second query.

### Registry

- **Purpose:** named, documented fits, option families, and settings bundles that Matt works with for a while and then tweaks, and that agents can discover instead of relying on hidden defaults.
- **Kinds:** `fit` (a position recipe plus goals), `parts` (an option family of slot filters), `settings` (a settings bundle), and saved `query` documents. Each section kind is named for the query section it fills.
- **References:** a query's `parts`, `fit`, or `settings` is `{"ref": "id"}` or `{"inline": {…}}`. A reference replaces the section whole. There is no merging: to tweak, copy the entry under a new name or write the section inline. Registry entries cannot reference other entries.
- **Required `note`:** every registry entry says what it is for.
- **Discovery:** `bikegeo list <kind>` shows ids, names, and notes; `bikegeo show <kind> <id>` prints one entry. An unknown `ref` fails, listing the ids that exist.
- **Reproducibility:** references are live, so editing an entry changes later runs. Each result echoes the fully resolved query and the ids it used, and git keeps each entry's history.

### Results

- **Row:** one candidate build and what fit made of it, as a union on `status`. Fit misses are rows.
  - **`reached`:** `parts`, `handling`, `build`, `setup`.
  - **`rear_limit`:** the same plus `angle_miss_deg`; its setup is the clamped one.
  - **`height_out_of_range`:** `parts`, `handling`, `miss_mm`. No configuration exists, so there is no `build` or `setup`.
- **`parts` (every case):** item ids per slot plus what the query fixed (frame size, fork sag), never joint values, so `where` and `limit_per` paths such as `parts.frame.item` reach every row.
- **`handling` (every case):** `static` and `dynamic` objects with the same fields: `head_tube_angle_deg`, `seat_tube_angle_deg`, `trail_mm`, `wheelbase_mm`, `rear_center_mm`, `bb_drop_mm`, `reach_mm`, `stack_mm`, `effective_top_tube_mm`, `fork_axle_to_crown_mm`, `pitch_deg`. Static serves workshop reproduction; dynamic serves comparison.
- **`build`:** a complete build document, including joint values, that can be saved and re-run.
- **`setup`:** what fit solved, in the coordinates the motion follows.
  - **`brp`:** `height_mm` and `angle_deg` about the dynamic spindle.
  - **`bb_height_mm`.**
  - **`grip_miss_mm`:** `{x_mm, y_mm}`, placed grip minus target. It is a difference, not a position, so it does not say `delta`.
  - **`grip_oval_r`:** present only when the query sets `grip_oval`.
  - **`brp_reach`:** at the target BRP height, the reachable `min_angle_deg` and `max_angle_deg` (absolute, in the target's coordinates) plus `forward_room_deg` and `rearward_room_deg`, which exist so rows can be filtered and ordered by room. On a `rear_limit` row one room is negative and equals `angle_miss_deg`. It depends only on the rear of the bike, so rows that differ in cockpit parts repeat it. Whether the hands can follow across the range is a client coverage question.
  - **`margins`:** one entry per adjustable joint (`seat_insertion`, `rail_offset`, `stem_spacers`, and `bb_rotation` in degrees for an eccentric BB), each with `to_min_mm`, `to_max_mm`, `min_mm`.
- **Incompatible parts are not rows:** the result's `incompatible` list has one entry per mismatched joint: `joint` (`lower_cup_in_bore` or `steerer_in_lower_cup`), `host: {slot, item, accepts: [standards]}`, and `inserted: {slot, item, standard}`. `accepts` says directly what would fix the mismatch. The core's typed error carries the same three facts.
- **Bad data fails the whole query:** a catalog value that fails validation is an error, not an incompatibility.
- **Result document:** `kind: result` with
  - **`query`:** the query as it ran, registry references expanded;
  - **`refs`:** the registry ids it used;
  - **`resolved_fit`:** the fit as explicit numbers in the inline `target` shape, ready to paste into a what-if query;
  - **`matched_row_count`:** rows that passed `where`, before `limit` and `limit_per`;
  - **`rows`, `incompatible`;**
  - **`assumed_inputs`:** every `assumed` value behind the returned rows, plus the survey session's when the fit came from the survey, listed once per result with `kind`, `id`, dotted `path` (frames through `size.…`), `value`, `note`.
- **Errors:** a failed query (bad path, unknown ref, missing or rejected setting, bad catalog data) writes `{"kind": "error", "errors": [{"code", "at", "message", "expected"?}]}` to stdout with a non-zero exit. `code` is a stable enum, and every problem found is reported at once. Incompatible parts and fit misses are not errors.

### CLI

- **Binary:** `bikegeo-cli` while v1's Go `bikegeo` is the oracle; `bikegeo …` in this plan means this binary.
- **Commands (verbs; input a document file or `-` for stdin, never flags repeating document fields):**
  - **`query`:** a query document to a `result`.
  - **`evaluate`:** a `build` document placed without fit, to an `evaluation` (the row's `handling` plus placed BRP, grip, BB height, margins).
  - **`render`:** an SVG side view of a build; the one non-JSON output.
  - **`resolve-fit`:** a fit section exactly as a query's `fit` holds it (`ref`, inline survey trial, or target) to its resolved target.
  - **`list <kind>`:** JSON Lines of `{kind, id, name, note}` for items, sources, surveys, and registry entries.
  - **`show <kind> <id>`:** one stored document as written.
  - **`export`:** JSON Lines of every document, families expanded.
  - **`schema <kind>`:** the JSON Schema for any kind, including `query`, `result`, `error`.
  - **`paths <kind>`:** every filterable and orderable path for a slot or for rows, with type and allowed operators, produced by the same walker that validates paths.
- **Conventions:** pretty canonical JSON on stdout (JSON Lines for `list` and `export`); an `error` document with non-zero exit on failure; zero rows is success.
- **`--data <dir>`:** the one global flag, where the data lives; absent, the `v2/data` of the checkout the binary was built from.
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
