---
id: bike-4rkie6vv7
title: Delete four finished design documents
status: done
priority: 10
created_at: 2026-12-22T00:37:20.913162+00:00
modified_at: 2026-12-22T13:15:10.358632+00:00
resolved_at: 2026-12-22T13:15:10.358630+00:00
needs:
  - bike-c07hb608o
tags:
  - workflow
---

**Purpose:** remove plans for work that has landed.

**For Matt to think about:** may these go? Git keeps them.

- `docs/FIT_TARGETS_DESIGN.md`
- `docs/QUERY_DOCUMENTS_DESIGN.md`
- `docs/QUERY_TEST_CONSTRUCTION_DESIGN.md`
- `docs/REJECTION_TESTS_PLAN.md`

## Scope

- First move any rule found nowhere else to the code that owns it, and tell Matt which ones moved.
- Fix the links in `docs/QUERY_CLAUSES_DESIGN.md` and `docs/TAKE_FROM_V2.md`.
- Three of them name later phases by number, a list that is gone. If one stays, name the Pebble tasks tagged `phase` instead.

## Outcome

Matt agreed on 2026-12-22 to delete all four. Two things were found nowhere else and moved:

- **Why fit targets are X/Y points and not a BRP height and angle:** to the doc comment on `assembly.FitTarget`.
- **What the deleted web pages did when a switch of frame or part made another choice invalid:** to `bike-ha00je64d1`.

`docs/TAKE_FROM_V2.md` no longer linked to any of them.
