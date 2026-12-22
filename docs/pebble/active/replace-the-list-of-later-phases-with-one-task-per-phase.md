---
id: bike-c07hb608o
title: Replace the list of later phases with one task per phase
status: done
priority: 10
created_at: 2026-12-22T00:37:20.837484+00:00
modified_at: 2026-12-22T05:01:28.187589+00:00
resolved_at: 2026-12-22T05:01:28.187588+00:00
needs:
  - bike-cx5yqv0c
tags:
  - workflow
---

**Purpose:** make Pebble the only place that says what comes after the query language.

## Decisions

Made by Matt on 2026-12-21, about phases 6b to 10 in section 4 of `docs/TAKE_FROM_V2.md`:

- **Every phase becomes a task, tagged `phase`.**
- **Phase 6c, the web API, stays separate from phase 8, the workbench.** Rejected: Claude's proposal to merge them.
- **Phase 7 loses its `solve` and `check` commands.** `bikegeo compare <file>` and Go tests cover them.
- **Phase 9 becomes three tasks:** independent checks, drawing a part on its own, and diagrams that compare bikes. Claude proposed dropping the second. Matt keeps it as an essential debugging facility, and wants it as a page in the web app.

Settled by Claude: the checks wait for nothing, and the part drawing only for the thin web UI. Both come before `v2/` is deleted. The diagrams don't have to.

## Scope

- Each task holds its phase's text and links to the one before it with `needs`.
- Phase 7's task also needs `bike-ocj77s4kck`, because making `target` a list changes every saved query.
- Leave out of phases 6b and 6c what the thin web UI after slice 3 takes from them. Its task, which `bike-cx5yqv0c` files, says what that is.
- Delete section 4, and fix what points to it, including in `AGENTS.md`. The rest of the document stays.
