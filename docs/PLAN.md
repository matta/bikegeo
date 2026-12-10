# v2 Schema, Query, and CLI Plan

This plan replaces P3 of the `v2-fit-lab-prep` sequence in [V2_CHARTER.md](V2_CHARTER.md) section 7. P1, P2, and P4 stand as written there. It turns Matt's `v2/sketch/bikegeo-schema` sketch into versioned JSON documents for catalog items, builds, queries, and results, read and written by a schema crate, run by a library crate, and driven by a thin CLI that replaces today's ad hoc `bikegeo-cli` flags and the fit-lab subcommands. The v1 Go CLI stays as the reference oracle.

Design is settled one question at a time with Matt in conversation. Sections below say whether each point is decided, open, or deferred.

---

## 1. Decided

### Placement

- **`bikegeo-schema`:** serde wire types only, depending on no other workspace crate, so JSON Schema export, Python, and wasm consumers can use it.
- **`bikegeo-data`:** loads catalog documents through the schema crate and converts them into core specs plus out-of-band provenance.
- **Orchestration library crate (name open):** runs a query or evaluates a build, using `bikegeo-core`, `analysis`, `bikegeo-data`, and `bikegeo-schema`. It takes over `lab.rs`'s batch and compare work from the `v2-fit-lab` branch.
- **`bikegeo-cli`:** a thin `enum Command` over the library, JSON in and out.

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

### Cross-language contract

- **Single source of truth:** the Rust wire types. schemars generates the JSON Schema for each kind, with an explicit optional `x_provenance` property per leaf and `additionalProperties: false`.
- **Go:** plain struct tags and `DisallowUnknownFields`, plus validation against the generated schema. Go's JSON package has no sum types and no required fields, so union, required, enum, and constant rules come from the schema.
- **TypeScript:** either Ajv on the generated schema or hand-written Zod with `strictObject` and `discriminatedUnion`.
- **Evidence:** a scratch interop project checked 3 valid and 14 broken documents on 2026-12-10. Rust, Go with the schema, Zod, and Ajv each rejected all 14 for the intended reason; plain Go rejected 6. Any test harness must compare each rejection's reason, not only that it failed.

### Part specs

A part's `spec` holds only physical facts about that part, as quoted. Rider and load choices are query settings; other parts are their own items.

- **`frame`:** `lower_bore`, a required `chart_basis`, and `sizes`.
  - **`chart_basis`:** `fork_axle_to_crown_mm`, `fork_offset_mm`, `lower_headset_stack_mm`: the state the chart was quoted in. When a maker does not print it, ingestion states it with `assumed` provenance. Every v1 frame already records it (`BasisFork`, `BasisLowerCup`).
  - **Each size:** `label`, `chart`, and optional published `max_post_insertion_mm` and `min_post_insertion_mm`.
  - **`chart`:** `reach` (`{"type": "reach", "reach_mm"}` or `{"type": "effective_top_tube", "effective_top_tube_mm"}`), `stack_mm`, `head_tube_angle_deg`, `seat_tube_angle_deg`, `head_tube_length_mm`, `seat_tube` (`{"type": "length", "length_mm"}` or `{"type": "center_to_center", "center_to_center_mm", "top_offset_mm"}`), `bb_drop_mm`, `chainstay_mm`.
  - **Flip chips:** each position is its own frame item. `otso-fenrir-stainless-rear` stays as v1 and v2 have it, because it is the frame Matt's survey measured, with its derived chart cited to `otso-fenrir-rear-chip`.
  - **Left out:** an embedded default cup, BB insert, chip deltas, and the sketch's `interfaces` block.
- **`fork`:** `axle_to_crown_mm` (unloaded, which is fully extended for a suspension fork), `offset_mm`, `steerer`, and `suspension: {"travel_mm"}` present only on a suspension fork. Sag percent is a query setting. A travel setting is its own item: SID D1 110 and SID D1 100.
- **`seatpost`:** `total_length_mm`, `min_insertion_mm`, `max_insertion_mm`, `setback_mm` (unloaded), `rail_clamp_length_mm`, and `suspension: {"cradle_displacement_along_shaft_mm", "cradle_displacement_rearward_mm"}` present only on a suspension post. That displacement is a fixed static-to-dynamic step, a modeling simplification the rider does not configure. The sag step it was measured at goes in its provenance note.
- **`saddle`:** the eight `SaddleMeasurements` fields as they are today.
- **`stem`:** `length_mm`, `angle_deg` (signed, positive rises), `clamp_height_mm`. No flipped flag.
- **`stem_family`:** shared `clamp_height_mm` and groups of `length_mm` with `angles_deg`. It expands into stem items with derived ids such as `stem-market/90x-6` and replaces `[[stem_groups]]`.
- **`handlebar`:** `clamp_to_grip_mm: {x_mm, y_mm}` in the bar's own coordinates. The Persuader becomes an item computed once from the survey, citing the survey session.
- **`lower_headset_cup`:** `standard` and `stack_mm`. There are two items, the assumed generic 12 mm EC44 and the Wolf Tooth 12.25 mm on the Fenrir.
- **`upper_headset`:** `stack_mm`.
- **`wheel`:** `radius_mm`, the outside radius with tire.
- **`bottom_bracket`:** concentric, or `eccentric: {"spindle_offset_mm", "min_rotation_deg", "max_rotation_deg"}`.
- **`cockpit.toml [defaults]` empties:** upper stack, wheel radius, and stem clamp height become items; spacer step, maximum spacers, and rail pitch become query settings.

### Build

- **Shape:** `parts` maps each slot (`frame`, `bottom_bracket`, `lower_headset_cup`, `fork`, `front_wheel`, `rear_wheel`, `upper_headset`, `stem`, `handlebar`, `seatpost`, `saddle`) to `{"item": id}` plus the value of the joint that attaches that part: `size` on the frame, `sag_pct` on a suspension fork, `spacers_mm` on the stem, `roll_deg` on the handlebar, `insertion_mm` on the seatpost, `rail_offset_mm` and `tilt_deg` on the saddle, and `rotation_deg` on an eccentric BB.
- **Why per part:** in the kinematic tree each non-base part hangs from one joint, so its value goes on the child part.
- **No defaults:** every value is required. A value that exists only for some items (`sag_pct`, `rotation_deg`) is checked against the item at assembly, with a typed error.
- **Build and query stay separate kinds:** a build is one bike by id; a query is a search. They share slot names, every result row embeds a build, and a separate command evaluates one build by forward placement without fit.

### Query

- **Fit target:** BRP posture (height and angle) plus a hand relation (`coupled_to_brp` or `fixed_hands` with `grip_delta_mm`). It is always dynamic and measured from the BB spindle.
  - **Forms:** `survey` (a recorded trial label plus a required `hands` choice), or `target` (explicit numbers).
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
  - **Discovery:** `bikegeo schema` prints the item and row schemas or the filterable paths per slot.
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

- **Row:** one complete setup: an embedded build (every part plus joint values) and its figures.
- **Fit misses are rows:** `brp` is `{"status": "reached"}`, `{"status": "rear_limit", "angle_miss_deg"}` (a complete clamped setup), or `{"status": "height_out_of_range", "miss_mm"}` (parts only, no joint values).
- **Incompatible parts are not rows:** the result's `incompatible` list has one entry per mismatched joint between two parts: `joint` (an enum), the two `parts`, and `required` and `offered` standards (enums).
- **Bad data fails the whole query:** a catalog value that fails validation is an error, not an incompatibility.

### Layer 1 and 2 changes implied

- **`fit` classifies the rear only:** `Reachable`, `BrpHeightOutOfRange`, or `RearLimit`. `HandsOutOfRange` and `FitGoals.grip_oval` go away. `CockpitReach` reports grip positions for every spacer step, and the oval cut moves to layer 3. The v1 oracle pass counts (651 and 0) then come from the layer-3 filter and must match.
- **`analysis`:** the hidden tie-break chain in `preference.rs` goes away; the query's order is the whole chain.
- **`BikeError::IncompatibleHeadset(String)`** becomes a typed error naming the joint and both sides.
- **`ForkSpec`:** loses sag; `rake` is renamed `offset`.

---

## 2. Open, not yet discussed

- **Result row schema:** which figures, static and dynamic readouts, joint margins, handling (dynamic trail, BB height, wheelbase), the echoed query, and a flag when the core used a fallback such as the 20 mm insertion cushion.
- **Interface standards:** how ids such as `pressed_44`, `ec44`, and `tapered` map onto the core's `LowerBore`, `LowerCupStandard`, and `Steerer` enums. Proposed so far: no registry document until a part needs one.
- **Storage layout:** TOML or JSON for authored files; one file per item or per kind; where registry entries live; how `sources.toml` becomes documents; JSON Lines output for DuckDB and Polars.
- **Rider record:** how `rider_fit.toml` (survey session, trials, measured seated sag) becomes documents, and whether the survey refers to a build document.
- **Survey delta form:** a `survey` fit with a raw `brp_angle_delta_deg` instead of a trial label, for named what-if fits such as "460 mm plus 0.5°" in the registry.
- **CLI command set:** `query`, build evaluation, `schema`, `list` and `show`, catalog JSON Lines export, SVG rendering, and the retirement of `evaluate` and `render`.
- **Joint angle conventions:** `tilt_deg` and `roll_deg` against the core's joint definitions in `assembly.rs`.
- **Version dispatch:** decoding on `(kind, schema_version)` once a second version of any kind exists.
- **Error clarity:** OpenAPI's `discriminator` keyword in the exported schema for clearer union errors.
- **Library crate name.**

---

## 3. Deferred

- **Frame adjustments (`frame@2`):** flip chips and other adjustments as a per-size, settings-tagged `charts` list, with sag in `chart_basis`. The motivating case is a full-suspension bike with chips, such as the Santa Cruz Tallboy. Fork travel spacers belong to the same design.
- **Parametric slots and `needs`:** design optimization in layer 3, looping through layer-1 parameters.
- **Interfaces and catalog breadth:** BB shell, axle, brake, and wheel-size interfaces, tire clearance, `weight_g`, free-form attributes, hoods/drops/tops grip positions, bar width, steerer cut length, and seatpost shims.
- **Frame fork limits:** the sketch's `OutOfRange` incompatibility reason.
- **Dominance:** statewise dominance as a kind of order.
- **Pinning shorthand:** sugar for pinning one frame size.

---

## 4. Implementation sequence

1. Finish the design questions above with Matt.
2. P1 and P2 as the charter states, plus the layer-2 changes in section 1.
3. Promote the schema crate to `v2/crates/bikegeo-schema`, with signatures proposed first, strict round-trip and negative fixture tests checked by reason, and JSON Schema export.
4. Load the catalog through the schema in `bikegeo-data`, with oracle parity unchanged.
5. The orchestration library and the thin CLI replace `evaluate`, `render`, and the `lab.rs` subcommands.
6. P4: port the fit-lab notebook onto query documents.
7. Rewrite charter section 7's P3 to point here, then move settled contracts into crate docs as they land.
