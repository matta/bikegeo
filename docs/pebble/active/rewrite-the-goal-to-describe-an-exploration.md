---
id: bike-walwmmmjh
title: Rewrite the Goal to describe an exploration
status: todo
priority: 10
created_at: 2026-12-22T00:37:20.885931+00:00
tags:
  - workflow
---

**Purpose:** make the Goal in `docs/DESIGN.md` say what the project is for. Agents judge work against it.

## Decisions

Matt approved this text on 2026-12-21, to replace the first paragraph of the Goal:

> `bikegeo` explores how to express and compute answers to bicycle fit and geometry questions. Matt chooses what to explore, to learn which ideas are easy to conceptualize, implement, use, and describe. The answers must be right: a physical model that holds no preferences computes them, and independent checks test them.

- **What it drops:** the list of things to build (workbench, CLI, `geosolve`, TOML data), and "favoring simplicity over generality or extra features".
- **Accepted cost:** the Goal no longer gives agents a reason to turn down extra generality.
- **Rejected:** adding "Prefer simplicity over generality or extra features", which pulls against a query language that is meant to be general. Keeping the old Goal, which describes a product to build.

Settled by Claude: the other paragraphs of the Goal stay as they are. They rule out other languages, park the frame purchase, and say what evidence a changed result needs.

## Scope

- **Policy change.** Replace that paragraph. Nothing else in the Goal changes.
- "Simplicity against generality" under "Review Criteria" in `docs/QUERY_CLAUSES_DESIGN.md` quotes the dropped phrase. Reword it so that it doesn't rely on the Goal.
