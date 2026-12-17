# Query Language Open Issues

## query-clauses-review/pass-13

I'm vaguely disatisfied with the way pass 13 of the query-clauses-review went. The conclusion appears sound but it feels janky to me for some reason. In response, I added the query principles and use cases doc, as well as this doc. Still need to resolve how I feel about the design choice.

## Uncategorized, unvetted, new principles

A query shows where its rows come from and how they combine.

Rows can be listed, generated, or derived. A query should be able to state the rule, not only its expansion.

Everything that can vary gets its range the same way. This may be the deepest gap. Sag, spacers, and saddle position are all adjustments, but each works differently:

Spacers come from a built-in 1 mm grid.
Sags are listed in values.
One saddle position is a setting, while two would be rows in values.

## The query has no FROM

**The concern (Matt, 2026-12-17):** the `values` design for supplied rows feels ad hoc and unfamiliar to someone who knows SQL and BigQuery. This is a possible explanation, not a settled one.

**The likely cause:** the design borrowed SQL's way of writing rows, but not `FROM`, the clause that says how those rows are used. Nothing in a query says how its data is combined.

- **Naming a table is enough to change the answer.** In SQL, a `WITH` table does nothing until `FROM` or a join names it. Here, a table under `values` takes effect because the engine recognizes its name.
- **The table's name also picks how it is combined,** and the query doesn't show which way:
  - `fork`, for defined parts, adds rows to the catalog's forks, as `UNION ALL` does.
  - `fork_sag` joins to the forks by ID.
  - `saddle_position`, if it is added, would pair every position with every bike, as `CROSS JOIN` does.
- **The query can't choose what to join on.** The usual sags are four facts about fork travel, but `fork_sag` joins only on fork ID, so the starting query needs a row for each of ten forks.
- **A query can't name a table of its own.** Each new kind of table needs a new name and a new joining rule in the engine.
- **The design doesn't mention the gap.** Its [pipeline](QUERY_CLAUSES_DESIGN.md#overview) starts from a finished table, `Setups`, and never says how `values` changes it. That conflicts with the [principle](query_design_principles.md) that every clause corresponds to a named relational operation, with each departure from SQL stated and justified.

For comparison, this is roughly what the starting query means in SQL, leaving rigid forks aside. Every source of rows is visible, and so is the way it is combined:

```sql
FROM frames
JOIN forks ON <compatible>
JOIN UNNEST([STRUCT(100 AS travel_mm, 15 AS sag_pct),
             (110, 15), (120, 20), (130, 25)]) USING (travel_mm)
CROSS JOIN UNNEST(GENERATE_ARRAY(0, 30)) AS spacers_mm
```

**A second possible cause:** rows under `values` can only be typed out. SQL's `WITH` tables are mostly used to derive rows with a `SELECT`, and ranges can be generated.

**A way to tell the two apart:** imagine `values` described as table arguments to a function, `Setups(fork_sag => ...)`, which is its closest match in BigQuery.

- If that removes the discomfort, the comparison to `WITH` was the problem, and explaining `values` differently may be enough.
- If it doesn't, the design itself needs another look.

**Questions to settle:**

- Should a query state how its supplied rows are combined, or is a fixed, documented rule for each table enough?
- If it should, how much does it state? Choosing the column to join on is a small step. A full `FROM`, in which a query also joins the catalog's parts, is a large one, and would strain the Goal's "simplicity over generality" in [DESIGN.md](DESIGN.md).
- Which [use cases](query_use_cases.md) need it? The usual sag for each class of fork, sag across a range, and several saddle positions test it most directly.
