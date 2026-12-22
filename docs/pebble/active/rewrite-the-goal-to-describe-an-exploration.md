---
id: bike-walwmmmjh
title: Rewrite the Goal to describe an exploration
status: done
priority: 10
created_at: 2026-12-22T00:37:20.885931+00:00
modified_at: 2026-12-22T12:44:35.880802+00:00
resolved_at: 2026-12-22T12:44:35.880800+00:00
tags:
  - workflow
---

**Purpose:** make the Goal in `docs/DESIGN.md` say what the project is for. Agents judge work against it.

## Decisions

Made by Matt on 2026-12-22, while editing the text in `docs/DESIGN.md`. They replace the single paragraph that Matt approved on 2026-12-21.

- **The Goal opens with exploring,** and names "the maintainer" as the one who chooses what to explore, not Matt.
- **It lists what always holds:** a solver without preferences, correct answers, and independent checks. Matt wanted these stated explicitly, not folded into the opening paragraph.
- **It lists near-term goals:** the query language, a thin web app, and more independent checks.
- **It keeps the old Goal's broader aims as goals on the horizon:** the workbench, saved scenarios, and workshop measurements. The text approved on 2026-12-21 dropped them, and Matt didn't want to lose them.
- **It drops the line "Exploring other languages or general-purpose APIs is out of scope".**
- **It drops "favoring simplicity over generality or extra features",** decided on 2026-12-21. The accepted cost: the Goal no longer gives agents a reason to turn down extra generality.
- **Rejected on 2026-12-21:** adding "Prefer simplicity over generality or extra features", which pulls against a query language that is meant to be general.

The paragraphs on the parked frame purchase and on the evidence that a changed result needs stay as they were.

## Scope

- **Policy change.** Rewrite the Goal up to the paragraph on the frame purchase.
