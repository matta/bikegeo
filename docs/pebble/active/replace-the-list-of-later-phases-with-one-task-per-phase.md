---
id: bike-c07hb608o
title: Replace the list of later phases with one task per phase
status: todo
priority: 10
created_at: 2026-12-22T00:37:20.837484+00:00
needs:
  - bike-cx5yqv0c
tags:
  - workflow
---

**Purpose:** make Pebble the only place that says what comes after the query language.

**For Matt to think about:** are phases 6b, 6c, 7, 8, 9, and 10 in section 4 of `docs/TAKE_FROM_V2.md` all still wanted? Claude proposes one task for each that is, without a detailed plan, and deleting the list.

## Scope

- Each task holds its phase's text and links to the one before it with `needs`.
- Phase 7's task also needs `bike-ocj77s4kck`, because making `target` a list changes every saved query.
- Leave out of phases 6b and 6c what the thin web UI after slice 3 takes from them. Its task, which `bike-cx5yqv0c` files, says what that is.
- Delete section 4, and fix what points to it, including in `AGENTS.md`. The rest of the document stays.
