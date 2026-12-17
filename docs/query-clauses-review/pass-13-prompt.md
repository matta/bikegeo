# Design question: how should a query supply rows that the catalog doesn't have?

Give your own reasoned judgment on one question of query-language design. Don't edit any files. You may read anything in this repository.

## Read first

- `docs/query-clauses-review/PRINCIPLES.md`: how Matt, who owns this project, wants query design approached. In short: design a general mechanism inspired by SQL's semantics, ground it in plausible use cases, look for the general rule before a special case, and don't favor an option because it is the least work.
- `docs/QUERY_CLAUSES_DESIGN.md`, especially "What a row is", "Part slots", "Naming a fork, and its sag", "`/bike`", "Clause shapes", "Names", and slices 3 to 8 of "Order of work".
- `AGENTS.md`, sections "Data Encoding" and "Queries and Readouts". Treat these as real constraints, but say so if you think one is wrong.

## Background

`bikegeo compare` takes a query, written as TOML or JSON, and answers it as if it had built one big table and applied SQL-like clauses to it. One row of that table is one complete bike: a frame size, a fork, a stem, a spacer stack, and so on, with figures such as trail and how far the hands land from their target. The clauses are `filter` (SQL's WHERE), `order`, `distinct`, and `limit`.

Most of the table's rows come from the catalog of parts. Some facts can't come from the catalog, so the query must supply them. The first case is **fork sag**: how far a suspension fork compresses under the rider, as a percent of its travel. It depends on the rider and the air pressure.

- Each catalog suspension fork can be given one sag or several, and each sag makes its own rows.
- A suspension fork that the filter could keep but that has no sag is an error, never silently dropped.
- A rigid fork takes no sag.
- The columns `fork.id`, `fork.travel_mm`, and `fork.sag_pct` already exist for use in `filter`, `order`, and `distinct`. Those names are settled.

Today sag is `settings.sag_pct`, a map from fork ID to one number. That can't hold two sags for one fork, and it sits under `settings`, although a second sag adds rows and a setting never does.

**This decision sets a precedent.** Other things a query will or might supply:

- **Planned:** parts the catalog lacks, defined in full by the query under an ID of its own. Forks and lower headset cups come first, then possibly every other kind of part. A defined suspension fork also needs a sag.
- **Plausible:** sag for a suspension seatpost, which is also a rider-dependent fact about a part.
- **Plausible:** several alternatives not tied to any part, such as two saddle positions (a seatpost insertion together with a rail offset) or several fit targets in one query.

## Scenarios

Each option below is shown on these:

- **S1:** one sag for each catalog suspension fork. This is the usual query. The starting query uses 15% at 100 and 110 mm of travel, 20% at 120 mm, and 25% at 130 mm, over ten forks. Excerpts show two forks.
- **S2:** the fork `sid_d1_110` at both 15% and 20%.
- **S3:** a measured fork that isn't in the catalog, at 20% sag.
- **S4:** two saddle positions: insertion 116 with rail offset -8, and insertion 120 with rail offset 0.

## Options

The key names are provisional. Judge the shape and the idea first, then the names.

### Option A: one section of supplied tables, as lists of rows

Modeled on SQL's `WITH fork_sag (fork_id, sag_pct) AS (VALUES (...), (...))`. Each list is a table, each entry a row, each field a column.

S1: `{ "values": { "fork_sag": [ { "fork_id": "sid_d1_110", "sag_pct": 15 }, { "fork_id": "pike_120", "sag_pct": 20 } ] } }`

S2: `{ "values": { "fork_sag": [ { "fork_id": "sid_d1_110", "sag_pct": 15 }, { "fork_id": "sid_d1_110", "sag_pct": 20 } ] } }`

S3: `{ "values": { "fork": [ { "id": "my_fork", "travel_mm": 120, "static_a2c_mm": 541, "offset_mm": 44, "steerer": "tapered" } ], "fork_sag": [ { "fork_id": "my_fork", "sag_pct": 20 } ] } }`

S4: `{ "values": { "saddle_position": [ { "seatpost_insertion_mm": 116, "rail_offset_mm": -8 }, { "seatpost_insertion_mm": 120, "rail_offset_mm": 0 } ] } }`

- **Pros:** one rule covers every scenario. It is the closest structural match to SQL tables. Each field holds one value. Values that belong together stay together in S4.
- **Cons:** the most repetitive, with 20 entries for ten forks at two sags. Duplicate rows and duplicate IDs need checks. It introduces a section name and the idea of a supplied table. The column is `fork.sag_pct`, but the field is `fork_sag[].sag_pct`.

### Option B: one key for sag, an object keyed by fork ID

This is the shape the design document shows now.

S1: `{ "fork_sag": { "sid_d1_110": { "sag_pct": [15] }, "pike_120": { "sag_pct": [20] } } }`

S2: `{ "fork_sag": { "sid_d1_110": { "sag_pct": [15, 20] } } }`

S3: as S2, with `my_fork` as the key. The fork's own dimensions go in some other key, not designed yet.

S4: has no ID to use as a key, so it needs a different shape.

- **Pros:** compact for several sags. A fork can't be listed twice. A "missing sag" error can name the exact key to add.
- **Cons:** it settles sag only. `sag_pct` is a list here but one number in each result row. The inner object has a single field, and exists because AGENTS.md bans a map of bare lists.

### Option C: everything a query says about a part, keyed by kind of part and then ID

Option B made general: catalog parts and query-defined parts share one place.

S1: `{ "fork": { "sid_d1_110": { "sag_pct": [15] }, "pike_120": { "sag_pct": [20] } } }`

S2: `{ "fork": { "sid_d1_110": { "sag_pct": [15, 20] } } }`

S3: `{ "fork": { "my_fork": { "travel_mm": 120, "static_a2c_mm": 541, "offset_mm": 44, "steerer": "tapered", "sag_pct": [20] } } }`

S4: has no ID. Two lists, `{ "seatpost_insertion_mm": [116, 120], "rail_offset_mm": [-8, 0] }`, could mean two positions or four.

- **Pros:** the path `fork.<id>.sag_pct` mirrors the column `fork.sag_pct`. A defined fork and its sag are in one place. IDs are unique by construction.
- **Cons:** `{ "fork": { "sid_d1_110": … } }` can look like a choice of which forks to compare, but it isn't one. A mistyped catalog ID looks like an incomplete definition. One key both refers to parts and defines them. S4 doesn't fit.

### Option D: one list of fork rows, whether from the catalog or defined

S1: `{ "values": { "fork": [ { "id": "sid_d1_110", "sag_pct": 15 }, { "id": "pike_120", "sag_pct": 20 } ] } }`

S2: `{ "values": { "fork": [ { "id": "sid_d1_110", "sag_pct": 15 }, { "id": "sid_d1_110", "sag_pct": 20 } ] } }`

S3: `{ "values": { "fork": [ { "id": "my_fork", "travel_mm": 120, "static_a2c_mm": 541, "offset_mm": 44, "steerer": "tapered", "sag_pct": 20 } ] } }`

S4: as Option A.

- **Pros:** the field names are exactly the settled column names, `fork.id` and `fork.sag_pct`. There is one table per kind of part.
- **Cons:** as in C, an entry sometimes refers to a part and sometimes defines one. A defined fork at two sags repeats all its dimensions, and the copies must agree. `id` isn't unique in the list.

### Option E: no key, with sag as a built-in range that the filter narrows

The table holds a row for every whole percent of sag, as it already holds one for every millimeter of spacers.

S1: `{ "filter": [ "fork.kind = 'rigid' or (fork.travel_mm <= 110 and fork.sag_pct = 15) or (fork.travel_mm = 120 and fork.sag_pct = 20)" ] }`

S2: `{ "filter": [ "fork.id = 'sid_d1_110' and fork.sag_pct in (15, 20)" ] }`

S3: the sag is a filter, as in S2. Defining the fork still needs a key.

S4: would also be a filter, over built-in grids of insertion and rail offset. Today an unset saddle position is fitted to the target, not enumerated.

- **Pros:** no new concept for sag. All selection is done by the filter. One condition on travel covers many forks.
- **Cons:** leaving the condition out gives no error, and the result shows whichever sag happens to fit best. Sags between grid steps are lost: Matt measured 16 mm of 110 mm, about 14.5%. The unfiltered table grows many times over. Query-defined parts still need a key.

### Option F: rules that assign sag by condition

Like a SQL CASE expression, or a join on a condition.

S1: `{ "fork_sag": [ { "where": "fork.travel_mm <= 110", "sag_pct": 15 }, { "where": "fork.travel_mm = 120", "sag_pct": 20 } ] }`

S2: `{ "fork_sag": [ { "where": "fork.id = 'sid_d1_110'", "sag_pct": 15 }, { "where": "fork.id = 'sid_d1_110'", "sag_pct": 20 } ] }`

S3: the sag works the same way. Defining the fork needs a key.

S4: doesn't apply.

- **Pros:** matches how the starting sags are really chosen, by travel. New catalog forks are covered automatically.
- **Cons:** two overlapping rules are ambiguous: does the first win, or does each add rows? It puts a second condition language use beside `filter`. It solves sag only.

## What to answer

1. Is "how does a query supply rows the catalog doesn't have?" the right general question, or is there a better one? In particular, are a rider-dependent fact about a part (sag), a part definition, and an alternative not tied to a part one concept or several?
2. Which option do you recommend as the precedent, and why? Propose a different one if it is better. Correct any pro or con above that is wrong or missing.
3. Show your recommendation as JSON for S1 to S4, and as TOML for S1 and S2.
4. Recommend names for the section, the keys, and the fields. Say how closely each follows SQL.
5. Which error or misreading is most likely with your recommendation, and how should the tool respond to it?
6. What future query would make your recommendation look like a mistake?

Write in plain English for a reader who hasn't seen your reasoning. Lead with your recommendation. Use bullets, not tables. Every time you refer to an option, name it. Say what you confirmed by reading the code or documents and what is your judgment.
