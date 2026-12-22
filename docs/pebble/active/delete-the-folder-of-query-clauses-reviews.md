---
id: bike-ylfuxv20a
title: Delete the folder of query clauses reviews
status: done
priority: 10
created_at: 2026-12-22T00:37:20.904599+00:00
modified_at: 2026-12-22T12:59:47.173251+00:00
resolved_at: 2026-12-22T12:59:47.173249+00:00
needs:
  - bike-bom5jx7v6
tags:
  - workflow
---

**Purpose:** remove `docs/query-clauses-review/`, which is about 104,000 of the 212,000 words in `docs/`.

**For Matt to think about:** may the folder go, once the reasoning that other documents link to is copied into them? Git keeps the rest.

## Scope

- `docs/DESIGN.md`, `docs/QUERY_CLAUSES_DESIGN.md`, and `docs/query_use_cases.md` link to it. Open tasks may too.
- Check that the design gives its reasons for each decision under "Hard to reverse", and copy over any that only the reviews hold.

## Decisions

- **The folder goes** (Matt, 2026-12-22). Git keeps it, last at `062d3f90`.
- **Copied into `docs/QUERY_CLAUSES_DESIGN.md` first:** why an order key is text, why the clauses have one fixed order, why grouping needs no order key, the agent trial of the filter syntax, and an example of two named targets. Matt's reason for stating sag as a percent was added too. No review gave one.
- **Coverage of the check:** the handoff, the final filter synthesis, and passes 2 and 14 were read in full. The rest were searched or skimmed.
