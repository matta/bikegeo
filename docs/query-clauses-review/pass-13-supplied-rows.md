# Pass 13: How a Query Supplies Rows

Gemini 4 Carbon (high) wrote this on 2026-12-16, at commit `4b2854ca`, in answer to [its prompt](pass-13-prompt.md). Only its links were changed, to relative ones, and its line numbers are as of that commit.

**Outcome:** Matt adopted Option A on 2026-12-16, a `values` section of supplied tables, with `values.fork_sag` first. [Pass 14](pass-14-supplied-rows-reassessed.md) replaced it the next day, before any code used it. Read this for the options and their evidence, not for the current rule, which is in the [design](../QUERY_CLAUSES_DESIGN.md#rows-the-query-supplies).

**Weigh with care:**

- The prompt didn't say which option its author preferred, but it was Option A, and the same author wrote every pro and con. The agreement isn't fully independent.
- The prompt's scenario S1 asks for "one sag for each catalog suspension fork". Matt's question was one sag for each class of fork, which a list of rows can't state.
- The prompt's Option F example for S1 was wrong, as the answer points out: it gives rigid forks 15% sag.

---

**Recommendation (Judgment):** Adopt **Option A (supplied tables as lists of rows)** under a top-level `values` section as the single precedent for every table of facts a query supplies—starting with `values.fork_sag` in slice 3, `values.fork` and `values.lower_cup` in slice 7, and leaving one clear home for `values.seatpost_sag`, `values.saddle_position`, or multiple fit targets later.

- Every entry under `values` is a named input table written as a list of row objects, and every field inside a row holds one scalar value.
- Nothing in `values` selects rows (`filter` alone narrows), and nothing in `settings` ever multiplies rows.
- Claims below are marked **Confirmed** when verified directly in the repository's Go code, data files, or design documents, and **Judgment** where they reflect design evaluation.

---

### 1. Is "how does a query supply rows the catalog doesn't have?" the right general question?

- **A sharper general question (Judgment):** *"How does a query supply input tables of its own to the join that builds `Setups`?"*
  - **Confirmed** in [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L114-L118) and [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L231): the catalog does not hold rows of `Setups`. A row of `Setups` is one complete assembled bike; the catalog holds separate component tables (frames, sizes, forks, cups, seatposts, stems, and so on) that the resolver **joins**—along with the spacer grid and solved or stated adjustments—before `filter`, `order`, `distinct`, and `limit` run.
  - Framing the problem as "supplying missing rows of `Setups`" obscures why defining one fork can add thousands of setup rows, why a catalog suspension fork already exists in [forks.toml](../../data/forks.toml#L86-L186) yet still cannot produce a setup row on its own, and why two saddle positions double every build's rows. In SQL terms, `filter`, `order`, `distinct`, and `limit` are `WHERE`, `ORDER BY`, `DISTINCT ON`, and `LIMIT`; what is missing is the query's `WITH … AS (VALUES …)` input tables feeding `FROM`.

- **One concept in syntax and query role, three distinct join rules in meaning (Judgment):**
  - **One concept at the document level:** Fork sag, a query-defined part, and a pair of stated saddle positions all play the **Rows** role in [AGENTS.md](../../AGENTS.md#L142): they supply input tuples that determine which candidate setups exist, without filtering, ordering, or acting as a single-valued `setting` (which changes how every row is computed without changing which rows exist). Giving all three the same structural representation—named tables of scalar-valued rows under `values`—means a user or agent learns one data shape.
  - **Three distinct relational operations underneath** (which is why they must remain *separate* named tables inside `values`, rather than being merged into one table as **Option C (part map keyed by kind and ID)** and **Option D (combined fork list)** try to do):
    - **A part definition (`values.fork`, `values.lower_cup`, …) extends an existing slot table (`UNION ALL`):** Its `id` is a primary key—unique within `values.fork` and forbidden from colliding with any catalog fork ID (**Confirmed** rule in [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L233-L234)). Every physical dimension its constructor requires is mandatory.
    - **A rider-dependent fact about a part (`values.fork_sag`, and plausibly `values.seatpost_sag`) joins onto a slot table by foreign key (`JOIN` with required coverage):** Its `fork_id` is a foreign key referencing `fork.id` (catalog or query-defined), so `fork_id` repeats when one fork is tried at two sags; the composite pair `(fork_id, sag_pct)` is unique. Unlike a bare SQL `INNER JOIN`, which would silently drop unmatched suspension forks, any suspension fork that part-fact filters could keep must match at least one row or fail with a typed error (**Confirmed** in [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L260) and [AGENTS.md](../../AGENTS.md#L152)). Rigid forks do not join `fork_sag` and carry `0%` sag.
    - **An alternative not tied to a part (`values.saddle_position`, or multiple fit targets) cross-joins into `Setups` (`CROSS JOIN` replacing a solved or single-valued input):** It has no part ID; its composite tuple `(seatpost_insertion_mm, rail_offset_mm)` is unique, keeping paired numbers together. Unlike an empty SQL `CROSS JOIN`, omitting `values.saddle_position` falls back to the unset physical rule—fitting the saddle continuously to `target.brp`, or leaving it unplaced when no BRP target is given (**Confirmed** in [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L116)).

---

### 2. Why Option A (supplied tables as lists of rows) wins, what it overturns, and corrections to the pros and cons

#### Why Option A (supplied tables as lists of rows) is the right precedent (Judgment)

- **Every row in input data is one tuple of scalars.** No field is a list in the input (`[15, 20]`) while turning into a scalar (`15`) in each result row. Paired quantities that only make physical sense together—such as `(seatpost_insertion_mm, rail_offset_mm)` in S4, or a linkage seatpost's two-dimensional sag vector `(sag_along_shaft_mm, sag_rearward_mm)` (**Confirmed** in [seatpost.go](../../internal/parts/seatpost.go#L214-L223) and [seatposts.toml](../../data/seatposts.toml#L46-L47))—automatically stay paired in one row object without Cartesian-product ambiguity.
- **IDs stay data values rather than schema keys.** Codd's rule—keep entity keys as values inside columns rather than turning them into field names—pays off directly in this codebase:
  - **Confirmed** in [document.go](../../internal/document/document.go#L190-L199) and [document_test.go](../../internal/document/document_test.go#L349-L386): `internal/document` already decodes, validates, describes (`--help`), and round-trips slices of structs in both TOML and JSON, reporting indexed paths like `values.fork_sag[1].sag_pct` (whereas a dotted map key produces ambiguous error paths like `named.fork.1.y_mm` in [document_test.go](../../internal/document/document_test.go#L376-L380)).
  - Generated TypeScript types for the React workbench (**Confirmed** plan in [WEB_API_DESIGN.md](../WEB_API_DESIGN.md#L15)) become uniform typed arrays (`ForkSagRow[]`, `ForkRow[]`, `SaddlePositionRow[]`), whether a table's key is one ID (`id`), a composite pair (`fork_id`, `sag_pct`), or value-only (`seatpost_insertion_mm`, `rail_offset_mm`).
- **Required fields stay enforced by the schema.** Separating `values.fork` (definitions) from `values.fork_sag` (sags) lets every field of `values.fork[]` and `values.fork_sag[]` be a plain required scalar in `internal/document`, so `--help`, TypeScript, and `document.Decode` agree on what a valid entry requires.
- **`bikegeo bike` and `bikegeo compare` can share `values` verbatim.** When `compare` emits a `bike_query` for a row ([WEB_API_DESIGN.md](../WEB_API_DESIGN.md#L43)) or a client derives an alternatives `compare` query from a `bike` query ([QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L266)), copying `values` carries defined parts and sags across without reshaping.

#### Earlier proposals and `AGENTS.md` constraints this touches

- **Overturns the provisional `fork_sag` shape in [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L294-L299) (**Option B (sag keyed by fork ID)**),** which left slice 3 open between `[fork_sag.<id>]` and a list of records. **Option B (sag keyed by fork ID)** solves sag alone and breaks as soon as a part state has two coupled fields.
- **Disagrees with Pass 10's map-per-slot shape (`parts.fork.<id>`) in [pass-10-defined-parts-cost.md](pass-10-defined-parts-cost.md#L64) (and with a hybrid of map-keyed `parts` plus row-list `values`).** Pass 10 assumed sag would stay a single-valued map `settings.sag_pct.<id>` ([pass-10-defined-parts-cost.md](pass-10-defined-parts-cost.md#L228)), which Pass 11 later overturned ([HANDOFF.md](HANDOFF.md#L107)). Keeping maps-by-ID for `parts` alongside lists-of-rows for `values.fork_sag` and `values.saddle_position` would split one role (**Rows**) across two top-level sections and two collection shapes, and a map keyed by `frame.id` cannot hold two sizes of one query-defined frame (`id`, `size`) without nesting another collection inside the frame entry.
- **Refines "stated adjustments are settings" ([QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L116), Pass 9 finding 2) if S4 is wanted on `compare` (Judgment):** A 1-row `values.saddle_position` evaluates every build at that one stated saddle position, and a 2-row `values.saddle_position` evaluates both. Putting `saddle_position` under `values` in `compare` from the day `compare` accepts a stated saddle position (slice 7) avoids introducing a scalar `settings.saddle_position` now and a conflicting `values.saddle_position` later.
- **Evaluation of [AGENTS.md](../../AGENTS.md#L121-L153) constraints (Judgment):**
  - **"No bare nested collections" ([AGENTS.md](../../AGENTS.md#L136)) is right and should stay.** Allowing `{"fork_sag": {"sid_d1_110": [15, 20]}}` to rescue **Option B (sag keyed by fork ID)** would strip the field's unit suffix (`_pct`) off the value (forcing it onto the map name), break unit and doc-comment discovery in [reference.go](../../internal/query/reference.go#L94-L108), and still fail on two-field part states like linkage seatpost sag.
  - **One small wording update in [AGENTS.md](../../AGENTS.md#L142) when S4 lands:** widen the **Rows** bullet from *"plus any parts and fork sags the query supplies"* to *"plus any input tables (parts, part states such as sag, and stated alternatives such as saddle positions) the query supplies; no key selects them."*

#### Corrections and additions to the prompt's pros and cons

- **Option A (supplied tables as lists of rows):**
  - *Correction to con ("the most repetitive"):* True when sweeping many forks across several sags (10 × 2 = 20 rows), **not** in S1 (the usual starting query: 10 forks at 1 sag each). Written as a TOML list of inline tables under `[values]` (**Confirmed** supported by [read.go](../../internal/document/read.go#L18-L24) and [document.go](../../internal/document/document.go#L307-L323)), S1 for all 10 catalog suspension forks is **12 lines**—one line shorter than today's 13-line `[settings.sag_pct]` in [start_compare.toml](../../data/start_compare.toml#L42-L54), and under half the 30 lines [write.go](../../internal/document/write.go#L130-L135) emits for 10 `[fork_sag.<id>]` tables in **Option B (sag keyed by fork ID)**.
  - *Correction to con ("Duplicate rows and duplicate IDs need checks"):* Duplicate-value checks do not disappear in **Option B (sag keyed by fork ID)** or **Option C (part map keyed by kind and ID)**—both still have to reject `"sag_pct": [15, 15]` (**Confirmed** in [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L304)). Checking unique `(fork_id, sag_pct)` on a slice of structs is the exact same invariant.
  - *Correction to con ("The column is `fork.sag_pct`, but the field is `fork_sag[].sag_pct`"):* The leaf attribute name (`sag_pct`) is identical; the table prefix differs because `sag_pct` is not an attribute of an uninstalled fork definition (`values.fork`), only of the joined setup view `Setups`.
  - *Missing con:* When a required fork is omitted from `values.fork_sag`, the error path in **Option A (supplied tables as lists of rows)** can only point to `values.fork_sag` (naming the missing `fork_id` in the message), whereas **Option B (sag keyed by fork ID)** can emit the exact missing map path `fork_sag.pike_120`.

- **Option B (sag keyed by fork ID):**
  - *Correction to pro ("A fork can't be listed twice"):* The fork key cannot repeat, **but a sag value inside `sag_pct = [15, 15]` still can**, so code still has to check duplicates.
  - *Correction to pro ("compact for several sags"):* Compact for S2 (one fork at several sags), but noisier for S1 (one sag per fork), where every fork wraps a single number in both a one-field object and a one-element list (`{ "sag_pct": [15] }`).
  - *Missing con:* **Option B (sag keyed by fork ID)** breaks even for rider-dependent part states once a state needs two coupled numbers—for example, comparing two sag states on a linkage seatpost, which [seatpost.go](../../internal/parts/seatpost.go#L220) parameterizes by paired `(sag_along_shaft_mm, sag_rearward_mm)` (**Confirmed**). Two parallel lists inside `{ "<id>": { ... } }` immediately hit the 2-positions-vs-4 ambiguity noted under **Option C (part map keyed by kind and ID)**.

- **Option C (part map keyed by kind and ID):**
  - *Missing con (schema and `--help` damage):* Because `fork.<id>` either attaches sag to a catalog fork (where `travel_mm`, `static_a2c_mm`, `offset_mm`, and `steerer` **must be omitted**, since partial overrides of catalog parts are banned in [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L233)) or defines a new fork (where all four are required, while `sag_pct` **must be omitted** on a defined rigid fork), [document.go](../../internal/document/document.go#L125-L130) forces every field on `fork.<id>` to be `document.Optional` (**Confirmed**). Generated TypeScript types and `bikegeo compare --help` would then report every fork dimension as optional.
  - *Missing con:* Violates "One role per key" and "Variants with nothing in common" ([AGENTS.md](../../AGENTS.md#L132-L141)): one map key acts as both a primary-key definition and a foreign-key reference.

- **Option D (combined fork list):**
  - *Missing con:* Directly violates [AGENTS.md](../../AGENTS.md#L55)'s "No inputs that must secretly agree" rule (and Third Normal Form) whenever a query-defined fork is evaluated at two sags, because `travel_mm`, `static_a2c_mm`, `offset_mm`, and `steerer` must be repeated identically across rows sharing `"id": "my_fork"`.
  - *Missing con:* Inherits the optional-field schema blurring of **Option C (part map keyed by kind and ID)**: every dimension field and `sag_pct` must be optional in Go and TypeScript so catalog-sag rows, defined-rigid rows, and defined-suspension rows can share one struct.
  - *Correction to pro ("field names are exactly the settled column names"):* Only for `id`, `travel_mm`, `static_a2c_mm`, `offset_mm`, and `sag_pct`; a defined fork also requires `steerer` (not among the 7 fork columns in [compare_clauses.go](../../internal/query/compare_clauses.go#L63-L69) today, **Confirmed**) and must forbid derived columns like `fork.kind` and `fork.dynamic_a2c_mm`.

- **Option E (built-in sag grid):**
  - *Missing con (silent drops and hidden preferences):* Look at the prompt's own S1 filter for **Option E (built-in sag grid)**: it omits `130 mm` forks. Instead of failing with a missing-sag error for `fox34_130`, `fox34_sl_130`, and `fox36_sl_130`, **Option E (built-in sag grid)** silently filters every 130 mm fork out of the comparison—violating [AGENTS.md](../../AGENTS.md#L152). Conversely, omitting a `fork.sag_pct` condition altogether silently picks whichever whole-percent sag on the built-in range fits best, violating [AGENTS.md](../../AGENTS.md#L88)'s ban on hidden preferences in the physical core.
  - *Confirmed precision loss:* In [fenrir.go](../../internal/measurements/fenrir.go#L123-L124), Matt's measured 16 mm sag on a 110 mm SID is `16 / 110 * 100 = 14.545454545454545%`, which a discrete percent grid cannot express.
  - *Impossible on S4:* Unset saddle position is continuously solved (for example `116.05 mm` insertion on the starting bike, **Confirmed** in [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L430)); turning insertion × rail offset into a built-in grid across ~3 million setups would blow the virtual table up to billions of rows while losing exact BRP placement.

- **Option F (conditional sag rules):**
  - *Correction to con ("two overlapping rules are ambiguous: does the first win, or does each add rows?"):* Look at S2 under **Option F (conditional sag rules)**, where two rules carry the identical condition `where = "fork.id = 'sid_d1_110'"`. For S2 to produce two rows, first-match-wins (SQL `CASE`) is already ruled out—every matching rule **must** add a row. Consequently, adding `{ "where": "fork.id = 'sid_d1_110'", "sag_pct": 14.55 }` below a travel rule `{ "where": "fork.travel_mm <= 110", "sag_pct": 15 }` quietly gives `sid_d1_110` *both* sags unless the travel rule is rewritten to exclude `sid_d1_110`.
  - *Missing con (rigid-fork trap in S1):* Because [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L200) settled that rigid forks have `fork.travel_mm = 0` (**Confirmed**), the prompt's S1 rule `"where": "fork.travel_mm <= 110"` matches **every rigid fork in the catalog** and tries to assign 15% sag to rigid forks unless the user remembers to write `"fork.kind = 'suspension' and fork.travel_mm <= 110"`.
  - *Missing con:* `fork_sag[].where` runs before figures are computed, so it would have to be a restricted dialect of `filter` that rejects figure columns (`trail_mm`, `status`) and cockpit columns (`stem.length_mm`).

---

### 3. Recommended JSON (S1 to S4) and TOML (S1 and S2)

The excerpts below show the `values` (and, where needed, `filter`) keys inside a `bikegeo compare` query.

- **S1 in JSON** (shown in full for all 10 suspension fork entries in [forks.toml](../../data/forks.toml#L86-L186), replacing the 12 built variant keys in [start_compare.toml](../../data/start_compare.toml#L42-L54); both offsets of `fox34_120` and `fox34_130` share their entry's sag):

```json
{
  "values": {
    "fork_sag": [
      { "fork_id": "sid_d1_100", "sag_pct": 15 },
      { "fork_id": "sid_d1_110", "sag_pct": 15 },
      { "fork_id": "sid_d1_120", "sag_pct": 20 },
      { "fork_id": "fox34_sl_120", "sag_pct": 20 },
      { "fork_id": "pike_120", "sag_pct": 20 },
      { "fork_id": "fox34_120", "sag_pct": 20 },
      { "fork_id": "fox36_sl_120", "sag_pct": 20 },
      { "fork_id": "fox34_sl_130", "sag_pct": 25 },
      { "fork_id": "fox34_130", "sag_pct": 25 },
      { "fork_id": "fox36_sl_130", "sag_pct": 25 }
    ]
  }
}
```

- **S2 in JSON** (`sid_d1_110` at 15% and 20%; includes `filter` so the other 9 catalog suspension forks do not fail the missing-sag check):

```json
{
  "filter": [
    "fork.id = 'sid_d1_110'"
  ],
  "values": {
    "fork_sag": [
      { "fork_id": "sid_d1_110", "sag_pct": 15 },
      { "fork_id": "sid_d1_110", "sag_pct": 20 }
    ]
  }
}
```

- **S3 in JSON** (a query-defined 120 mm suspension fork at 20% sag; shown filtered to `my_fork`—to compare `my_fork` *against* catalog forks instead, omit `filter` and include S1's 10 `fork_sag` rows alongside `my_fork`):

```json
{
  "filter": [
    "fork.id = 'my_fork'"
  ],
  "values": {
    "fork": [
      {
        "id": "my_fork",
        "travel_mm": 120,
        "static_a2c_mm": 541,
        "offset_mm": 44,
        "steerer": "tapered"
      }
    ],
    "fork_sag": [
      { "fork_id": "my_fork", "sag_pct": 20 }
    ]
  }
}
```

- **S4 in JSON** (two stated saddle positions; combined with S1's `fork_sag` rows if suspension forks remain open):

```json
{
  "values": {
    "saddle_position": [
      { "seatpost_insertion_mm": 116, "rail_offset_mm": -8 },
      { "seatpost_insertion_mm": 120, "rail_offset_mm": 0 }
    ]
  }
}
```

- **S1 in TOML** (all 10 catalog suspension forks in 12 lines using inline tables; **Confirmed** accepted by `document.ReadTOML` and `document.Decode` in [read.go](../../internal/document/read.go#L18-L24) and [document.go](../../internal/document/document.go#L307-L323), while `[[values.fork_sag]]` array-of-tables blocks also decode identically and are what [write.go](../../internal/document/write.go#L137-L141) currently writes for `--example`):

```toml
[values]
fork_sag = [
    { fork_id = "sid_d1_100", sag_pct = 15 },
    { fork_id = "sid_d1_110", sag_pct = 15 },
    { fork_id = "sid_d1_120", sag_pct = 20 },
    { fork_id = "fox34_sl_120", sag_pct = 20 },
    { fork_id = "pike_120", sag_pct = 20 },
    { fork_id = "fox34_120", sag_pct = 20 },
    { fork_id = "fox36_sl_120", sag_pct = 20 },
    { fork_id = "fox34_sl_130", sag_pct = 25 },
    { fork_id = "fox34_130", sag_pct = 25 },
    { fork_id = "fox36_sl_130", sag_pct = 25 },
]
```

- **S2 in TOML:**

```toml
filter = ["fork.id = 'sid_d1_110'"]

[values]
fork_sag = [
    { fork_id = "sid_d1_110", sag_pct = 15 },
    { fork_id = "sid_d1_110", sag_pct = 20 },
]
```

---

### 4. Recommended names and how closely each follows SQL

- **Section name: `values` (Judgment).**
  - Directly echoes SQL's `VALUES (...)` literal-table constructor, while the enclosing `{ "<table_name>": [...] }` object plays the role of SQL's `WITH <table_name> AS (VALUES ...)`.
  - Why `values` over `with`: `with` is SQL's exact CTE keyword, but `with` is a preposition rather than a noun (violating [AGENTS.md](../../AGENTS.md#L19)'s rule that TOML and data fields are nouns) and is a reserved keyword in JavaScript/TypeScript destructuring (`const { with } = query` fails in the React workbench). `values` is a plural noun matching `settings`, reads naturally to a cyclist who does not think in SQL CTEs, and stays collision-free in TypeScript.

- **Table keys inside `values`: singular nouns—`fork_sag`, `fork`, `lower_cup`, `saddle_position` (and later `stem`, `seatpost`, `saddle`, `handlebar`, `wheel`, `upper_headset`, `frame`, `seatpost_sag`) (Judgment).**
  - Follows standard SQL singular relation naming (`CREATE TABLE fork`, `CREATE TABLE fork_sag`).
  - Part-definition table keys match the exact singular slot prefixes of the settled column names (`fork.*`, `stem.*`, `seatpost.*`, **Confirmed** in [compare_clauses.go](../../internal/query/compare_clauses.go#L61-L79)), and in TOML `[[values.fork]]` / `[[values.saddle_position]]` reads naturally because each header introduces *one* row.

- **Field names inside each table (Judgment, aligned with confirmed columns):**
  - **`values.fork_sag[]`:** `fork_id` and `sag_pct`.
    - Follows SQL primary/foreign-key convention strictly: an entity table calls its own primary key `id` (`values.fork[].id`), while a dependent table calls its foreign key `<table>_id` (`fork_id`), making it visually clear why `fork_id` can repeat across rows in S2 while `id` in `values.fork` cannot. `sag_pct` matches the attribute half of settled column `fork.sag_pct` ([compare_clauses.go](../../internal/query/compare_clauses.go#L69)).
  - **`values.fork[]`:** `id`, `travel_mm`, `static_a2c_mm`, `offset_mm`, `steerer`.
    - `id`, `travel_mm`, `static_a2c_mm`, and `offset_mm` match the settled `fork.*` setup columns word-for-word (**Confirmed** in [compare_clauses.go](../../internal/query/compare_clauses.go#L63-L68))—deliberately using `offset_mm` rather than [forks.toml](../../data/forks.toml#L12)'s older internal `rake_mm` so queries have one spelling ([AGENTS.md](../../AGENTS.md#L126)).
    - `travel_mm` should be **required** (`0` for rigid, `100`/`110`/`120`/`130` for suspension, matching [forks.toml](../../data/forks.toml#L8)), and `kind` must **not** be a field on `values.fork[]`: `fork.kind` is derived from `travel_mm == 0` versus `travel_mm > 0`, so accepting both `kind` and `travel_mm` would create two inputs that must secretly agree ([AGENTS.md](../../AGENTS.md#L55)).
  - **`values.saddle_position[]`:** `seatpost_insertion_mm` and `rail_offset_mm`.
    - Identical word-for-word to the settled setup columns `seatpost_insertion_mm` and `rail_offset_mm` (**Confirmed** in [compare_clauses.go](../../internal/query/compare_clauses.go#L80-L82)), retiring [bike.go](../../internal/query/bike.go#L64)'s older `post_insert_mm` abbreviation.

- **Three intentional departures from bare SQL (Confirmed against project rules, Judgment on fit):**
  - **Named fields instead of positional `VALUES` tuples:** JSON/TOML objects label every column explicitly rather than relying on column position.
  - **`values.fork` unions with the catalog instead of shadowing it:** In SQL, `WITH fork AS (...)` shadows a base table named `fork`; here `values.fork` appends to the catalog's forks (`UNION ALL`) with a disjoint-ID check, because queries extend the catalog rather than re-declaring it.
  - **Loud validation instead of silent join drops or duplicate rows:** Bare SQL `VALUES` permits duplicate rows, and `INNER JOIN fork_sag` silently drops unmatched forks; here duplicate keys, unknown or rigid `fork_id`s, and filter-eligible suspension forks missing from `fork_sag` are typed errors, and an omitted `values.saddle_position` triggers continuous BRP fitting rather than an empty `CROSS JOIN`.

---

### 5. Most likely error or misreading, and how the tool should respond

- **Most likely semantic misreading (Judgment): assuming `values` selects what to compare**—writing `values.fork_sag` for `sid_d1_110` alone (S2) or defining `my_fork` in `values.fork` + `values.fork_sag` (S3) while leaving `filter` unset, expecting `bikegeo compare` to evaluate *only* that fork (or starting from `bikegeo compare --example` and leaving `limit.per_group` / `distinct` in place so a supplied alternative is collapsed or outranked by a catalog fork).
  - **How the tool should respond when `filter` is forgotten on S2 or S3:** Other catalog suspension forks remain filter-eligible and lack sag. Today [sections.go](../../internal/query/sections.go#L252-L256) (**Confirmed**) emits one `"required: suspension fork … needs a seated sag"` error per missing fork—which nudges an agent or user to paste 9 unwanted sags instead of adding a filter. Under **Option A (supplied tables as lists of rows)**, the error on `values.fork_sag` should name **both** remedies explicitly:
    `values.fork_sag: suspension fork "fox34_120" (and 8 others) could match filter and has no sag; add a values.fork_sag row for each, or narrow filter (for example, "fork.id = 'sid_d1_110'")`.
  - **How `--help` should prevent silent grouping collapse on S2 and S4:** Collapsing across sags or saddle positions in `distinct` or `limit.per_group` must **not** be an error—*"which of my two saddle positions gives each frame its best fit?"* is a valid query that deliberately omits `seatpost_insertion_mm` and `rail_offset_mm` from `distinct`. Instead, the field doc comments on `values.fork_sag` and `values.saddle_position` (rendered into `bikegeo compare --help` by [reference.go](../../internal/query/reference.go#L56-L78), **Confirmed**) should state in one sentence: *"Adds candidate rows without filtering to them; use `filter` to restrict parts, and include `fork.sag_pct` (or `seatpost_insertion_mm` and `rail_offset_mm`) in `distinct` and `limit.per_group.by` when you want a separate result row for each supplied value."*

- **Most likely structural slip (Judgment): putting `sag_pct` inside `values.fork` (writing Option D (combined fork list) by guess), or putting a catalog fork ID inside `values.fork`.**
  - If someone writes `"id": "sid_d1_110"` in `values.fork[0]`, the collision error at `values.fork[0].id` should explain the split: `"sid_d1_110" is already a catalog fork (values.fork defines new forks; put sags in values.fork_sag and select catalog forks with filter)`.
  - Mention right in `values.fork`'s doc comment (`--help`) that a defined suspension fork takes its sag in `values.fork_sag`, so agents reading `--help` do not hit `values.fork[0].sag_pct: unknown key` first.

---

### 6. What future query would make Option A (supplied tables as lists of rows) look like a mistake?

Two plausible shifts in how `bikegeo` is used would expose the limits of literal row tables (Judgment, grounded in existing roadmap notes):

- **Wide comparisons over a 50+ fork catalog where sag is chosen by travel class:**
  - Today [forks.toml](../../data/forks.toml#L86-L186) has **10** suspension fork entries (**Confirmed**), so listing all 10 in `values.fork_sag` takes 12 lines of TOML. If the catalog grew to 50 or 80 suspension forks across gravel, XC, and trail, every unfiltered saved scenario file in phase 7 would have to carry 50–80 `fork_sag` rows, and ingesting one new suspension fork into `data/forks.toml` would break every saved unfiltered scenario until a row for that fork was added (**Confirmed** existing behavior noted in [pass-10-defined-parts-cost.md](pass-10-defined-parts-cost.md#L83)). That is the scenario where **Option F (conditional sag rules)**—or a default sag profile by travel—would look tempting.

- **Fine-grained numeric sweeps and parametric part design inside a single query file:**
  - In [FRAME_DECISION.md](../FRAME_DECISION.md#L96) (**Confirmed**), `TestFrameDecisionKrampusXL` sweeps three SID travels across 31 sag steps (`5%` to `35%` in `1%` steps)—**93 rows** of `values.fork_sag` if written as a single saved TOML query.
  - Worse, [DESIGN.md](../DESIGN.md#L84)'s Deferred Follow-Up for parametric frame optimization (*"sweeping seat tube angle on a custom frame sketch"*, say 11 seat tube angles × 5 head tube angles = **55 candidate frames**) would require **55 complete 12-field `values.frame` rows**, repeating the 10 unchanged frame dimensions 55 times, because **Option A (supplied tables as lists of rows)** with complete part definitions is purely extensional (like SQL `VALUES`) and has neither a range generator (SQL's `generate_series`) nor partial variations of a base part. If humans regularly hand-edited parametric grid sweeps in TOML rather than running outer scripts or discrete comparisons, literal row tables would feel heavy until a generator construct was added beside `values`.
