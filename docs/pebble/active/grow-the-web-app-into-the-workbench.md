---
id: bike-ha00je64d1
title: Grow the web app into the workbench
status: todo
created_at: 2026-12-22T05:00:27.981246+00:00
needs:
  - bike-zogcagzoh0
tags:
  - phase
---

**Purpose:** answer the questions that `bikegeo` can answer without typing a query.

Section 2.6 of `docs/TAKE_FROM_V2.md` describes the layout, and `docs/WEB_API_DESIGN.md` the app. This was phase 8 of the former.

## Scope

- **`v2`'s layout:** a fixed left rail, a steady diagram, an inspector for the selected build, and a results table that highlights tight margins. It works on a narrow screen. The design tokens are in `v2/crates/app/assets/workbench.css`.
- **Saved scenarios and what-if controls** in one place. A what-if never changes a saved file.
- **Controls for everything a query accepts:** order keys, filters on every slot and figure, grouping and limits, several seatposts in one comparison, several sags for one fork, part choices in every slot, and alternatives to one build.
- **Every status, limit, and margin shown comes from the solver's results.** The app never works one out with a tolerance of its own.
- **Static workshop measurements** of the selected build, which appear nowhere today.

The thin web UI should show which of these are worth building, so plan from what using it taught.

## Findings

The web pages deleted from the Go app followed these rules when the rider switched frame, size, fork, or seatpost. They are worth considering for the workbench:

- **Keep the size and fork only if the new frame offers them.** Otherwise, mark the old choice as invalid, list what the new frame does offer, and show no result until the rider chooses.
- **Leave a typed value as typed,** even when the switch puts it out of range, and report that it is.

## Open questions

- **Do the thresholds for little room left (30 mm of insertion, 5 mm of rail) become settings,** or does the app show only the room left?

## Review

Aim review-architecture at the app's skeleton once it stands: query state kept in the URL, and no geometry or tolerances in TypeScript.
