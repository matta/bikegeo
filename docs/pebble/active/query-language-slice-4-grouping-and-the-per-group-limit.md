---
id: bike-ruilj72kqm
title: "Query language slice 4: grouping and the per-group limit"
status: todo
created_at: 2026-12-22T04:17:30.018159+00:00
modified_at: 2026-12-22T04:17:30.064665+00:00
needs:
  - bike-yo5e113dla
---

**Purpose:** let a `compare` query say how rows are grouped and how many each group keeps.

The design is `docs/QUERY_CLAUSES_DESIGN.md`. Its "Speed targets" apply to any change to the engine.

## Scope

**Grouping and the per-group limit** over column lists for `compare`, spelled out in its starting file. Retire `limit.rows_per_frame` there and split compare's limit section from coverage's. A limit of 0 comes to mean no rows on every command, coverage included, where it returns no framesets even from the frontier.

- **Large limits need a faster first cut.** `internal/clause` keeps each partition's rows in a sorted list, so a first cut that keeps many rows takes time that grows with the square of its count. Over 300,000 rows, a limit of 1,000 takes 0.02 s, 10,000 takes 0.8 s, and 100,000 takes 28 s, against 0.18 s to keep and sort every row (measured, Apple M3). Today's comparison never reaches this, because it always groups first and keeps one row per group. This slice makes grouping optional, so fix it here, for example with a heap, since `Finish` sorts what is kept anyway.
- **Measure the memory** that a grouping by nearly every column takes. It makes the engine hold nearly every setup, whatever the overall limit. See "First engine" in the design.

## What people see change

A limit of 0 returns no rows on every command.

Anything else that moves is a surprise and stops the work for Matt's decision.

## What gets deleted

`limit.rows_per_frame` on `compare`, and its defaults in code.
