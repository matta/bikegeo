---
id: bike-sqlwdrewp
title: Clear out the list of deferred review findings
status: done
priority: 10
created_at: 2026-12-22T00:37:20.847228+00:00
modified_at: 2026-12-22T12:11:20.863122+00:00
resolved_at: 2026-12-22T12:11:20.863119+00:00
needs:
  - bike-c07hb608o
  - bike-cx5yqv0c
tags:
  - workflow
---

**Purpose:** delete section 5 of `docs/TAKE_FROM_V2.md`, a list of 33 leftover findings that nobody worked from.

## Decisions

Matt agreed to all of this on 2026-12-22. The findings were checked against the code at `45347dbd`, and none made `bikegeo` give a wrong answer. Git keeps the list, last at that commit.

- **Fixed (2):** `bikegeo compare --help` named the limits by their Go fields, and the diagram's HandGrip tooltip called the miss ratio `R`. Fixing each took one line, less than tracking it.
- **Moved to the task that changes the code (5):**
  - `ResolvedBike.Completed`, to slice 7 (`bike-5gdn8eh0bo`).
  - The placeholder stem and spacers in coverage's `bike_query`, two entries, to slice 8 (`bike-ms4l4khon9`).
  - The two directions of BRP angles, to `bike-45ia340hxu`.
  - The seatpost's two roles, to `bike-zogcagzoh0`.
- **Dropped, because the code they describe is gone or rewritten (13):** lost sag after a fork switch, browser validation, blank file strings, round-trip coverage, hand-written paths, when a rejection happens, the Q# test name, dropped sags, the `withStart` merge, remaining dotted strings, the unasserted field, `mustBikeLink`, and `overlayValues`.
- **Dropped, because they are planned elsewhere (2):** unchosen defaults, which slice 4 retires on `compare` and `--help` states for `coverage`, and warnings about little room left, which `bike-ha00je64d1` covers.
- **Dropped, because they are true but harmless (11):** unknown section errors, `BikeSettings`, float formatting, prose duplicates, `make deadcode` failing, the unnamed pitch error, repeated cockpit fields, `runCompare`'s exit code, the shared sag map, `idmatchTargets`, and merging the round-trip tests.
