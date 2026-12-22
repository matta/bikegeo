---
id: bike-ylfuxv20a
title: Delete the folder of query clauses reviews
status: in_progress
priority: 10
created_at: 2026-12-22T00:37:20.904599+00:00
modified_at: 2026-12-22T12:59:24.011250+00:00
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
