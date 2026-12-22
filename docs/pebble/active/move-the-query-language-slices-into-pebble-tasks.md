---
id: bike-cx5yqv0c
title: Move the query language slices into Pebble tasks
status: todo
priority: 10
created_at: 2026-12-22T00:37:20.815764+00:00
tags:
  - workflow
---

**Purpose:** let `pebble next` say what comes next in the query language work.

**For Matt to think about:** nothing to decide. Check that each new task reads well on its own.

## Decisions

- Matt agreed on 2026-12-21 to make each unfinished slice its own task and to delete "Order of work", so that the plan isn't kept in two places. The cost Matt accepted: the plan reads as about six linked tasks instead of one section.

## Scope

- One task for each of slices 3 to 8 in "Order of work" in `docs/QUERY_CLAUSES_DESIGN.md`, linked in order with `needs`. Each holds its slice's text, plus its lines from the lists of what a person or agent sees change and what gets deleted. Slice 3's steps marked DONE stay out.
- The phase-end review goes in slice 8's task.
- Slice 3's task also gets this open question for Matt: build a thin web UI right after it? Matt said "probably makes sense". Real use would show which of slices 4 to 8 matter, but phase 6b renames readout fields later, which means some rework. To settle: what the first version shows, and whether any of 6b has to come first.
- Delete "Order of work", and fix the links to it.

Not here: the document's "Open Questions", and everything else in it.
