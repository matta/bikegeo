---
id: bike-yixhtclao
title: Move the query language's open questions into the tasks they block
status: done
priority: 10
created_at: 2026-12-22T00:37:20.827689+00:00
modified_at: 2026-12-22T04:29:42.991800+00:00
resolved_at: 2026-12-22T04:29:42.991798+00:00
needs:
  - bike-cx5yqv0c
tags:
  - workflow
---

**Purpose:** put each open question where the work that needs its answer will find it.

## Decisions

Matt asked on 2026-12-21 for the larger questions to become tasks of their own. Claude chose which:

- **When a suspension fork with no sag is an error:** `bike-zx6ii1mefu`, which slice 3 now needs.
- **When `target` becomes a list:** `bike-ocj77s4kck`. No slice included it.
- **What stays fixed when a supplied frame changes an angle:** `bike-3pwa5yuvn2`. No slice included it either.

The two smaller ones, whether a comparison must state its spacer stacks and how `from` names a fork with several configurations, are in slice 7 (`bike-5gdn8eh0bo`).

The names of new keys, fields, and packages have no task, because "Names" in the design already says that they are settled before the slice that exposes each one.

## Scope

- Copy each unanswered question, with its recommendation, into the `## Open questions` of the slice it names. For one that names no slice, propose a task to Matt.
- Delete the section, and fix the links to it.
