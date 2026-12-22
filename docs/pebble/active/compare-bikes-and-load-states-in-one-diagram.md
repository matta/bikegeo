---
id: bike-kya8hvui9e
title: Compare bikes and load states in one diagram
status: todo
created_at: 2026-12-22T05:00:28.040999+00:00
needs:
  - bike-ha00je64d1
tags:
  - phase
---

**Purpose:** show by eye what a table of figures makes hard to see.

Section 2.7 of `docs/TAKE_FROM_V2.md` describes these. This was part of its phase 9.

## Scope

- **Fit ranges of several frames,** drawn over each other from the same bottom bracket.
- **Static against dynamic,** for one bike.
- **What sag and fork length change,** as a plot.
- Recorded SVG files that a test compares with, so that a diagram never changes unnoticed.

`v2` has a reference picture of each in `v2/tests/snapshots/`: `bb_fit_envelope_overlay.svg`, `static_vs_dynamic_overlay.svg`, and `fork_a2c_sag_sensitivity.svg`.

## Open questions

- **Is `v2`'s label layout needed?** Go's diagrams already keep labels from colliding, and `TestDiagramZeroLabelCollisionsAndViewBoxContainment` checks it. Claude recommends porting `v2`'s only if these diagrams defeat Go's.
- **Do these belong in the CLI, the web app, or both?**
