---
id: bike-4rkie6vv7
title: Delete four finished design documents
status: todo
priority: 10
created_at: 2026-12-22T00:37:20.913162+00:00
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
