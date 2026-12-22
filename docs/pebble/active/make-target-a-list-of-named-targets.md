---
id: bike-ocj77s4kck
title: Make target a list of named targets
status: todo
created_at: 2026-12-22T04:29:26.699272+00:00
needs:
  - bike-5gdn8eh0bo
---

**Purpose:** let one query fit setups to several targets, such as saddle positions at 455 mm and 460 mm, and show how each setup changes between them.

"Several saddle positions at once" in `docs/query_use_cases.md` is the case, which Matt marked *must*. "Rows the query supplies" in `docs/QUERY_CLAUSES_DESIGN.md` has the design: `target` is a list even when it holds one target, each target makes its own rows, and a column names the target a row was fitted to.

## Open questions

- **When does it land?** It changes every saved query, so it has to land before `bike-zogcagzoh0` saves scenario files. No slice of the query language includes it. Claude recommends a piece of its own after slice 7 (`bike-5gdn8eh0bo`), which already changes a lot and gives `compare` a target for the hands alone. This task is linked that way for now.
- **Does `coverage` take a list too?** The design doesn't say. `coverage` already moves its one target around by itself, to test the uncertainty in it.
- **What are the field and the column called?** The design's names for them are placeholders.

## Watch for

"Rule changes" in the design has slice 7 change the Rows rule in `AGENTS.md` to say that a query supplies parts, adjustments, and targets. If this lands separately, the part about targets waits for it.
