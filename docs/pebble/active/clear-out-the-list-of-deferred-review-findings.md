---
id: bike-sqlwdrewp
title: Clear out the list of deferred review findings
status: todo
priority: 10
created_at: 2026-12-22T00:37:20.847228+00:00
needs:
  - bike-c07hb608o
  - bike-cx5yqv0c
tags:
  - workflow
---

**Purpose:** delete section 5 of `docs/TAKE_FROM_V2.md`, a list of 33 leftover findings that nobody works from.

**For Matt to think about:** are you happy to drop the 26 findings below, and keep the other 7 as lines in the tasks for later work?

## Findings

Checked against the code at `00355b8a`. None makes `bikegeo` give a wrong answer.

**Keep, by adding a line to a later task (7):**

- **Slice 4:** `bikegeo compare --help` says `RowsPerFrame`, where a query needs `rows_per_frame`.
- **Slice 7:** `ResolvedBike.Completed` is a leftover that only a test reads.
- **Slice 8 (two entries):** the `bike_query` that `bikegeo coverage` prints uses the starting bike's stem and spacers, which aren't chosen to reach the hands, and `--help` doesn't say so.
- **`bike-45ia340hxu`, on miss signs:** `internal/compare` measures BRP angles in the opposite direction from the results, which all agree.
- **`bike-kqgie74u77`, on the web API:** the diagram's HandGrip tooltip says `R = 11.01`, and should say "miss ratio 11.01".
- **`bike-zogcagzoh0`, on scenario files:** the seatpost is a filter in `compare` and a fixed part in `coverage`.

**Drop, because the code they describe is gone (13):** lost sag after a fork switch, browser validation, blank file strings, round-trip coverage, hand-written paths, when a rejection happens, the Q# test name, dropped sags, the `withStart` merge, remaining dotted strings, the unasserted field, `mustBikeLink`, and `overlayValues`.

**Drop, because they are planned elsewhere (2):**

- Unchosen defaults: slice 4 retires the ones on `compare`. The ones on `coverage` remain, and its `--help` states them.
- Warnings about little room left: `docs/WEB_API_DESIGN.md` leaves them to `bike-ha00je64d1`.

**Drop, because they are true but harmless (11):** unknown section errors, `BikeSettings`, float formatting, prose duplicates, `make deadcode` failing, the unnamed pitch error (it takes a nearly vertical saddle), repeated cockpit fields, `runCompare`'s exit code, the shared sag map, `idmatchTargets`, and merging the round-trip tests.
