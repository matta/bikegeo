---
id: bike-3pwa5yuvn2
title: Decide what stays fixed when a query changes a frame's angle
status: todo
created_at: 2026-12-22T04:29:26.708933+00:00
needs:
  - bike-5gdn8eh0bo
---

**Purpose:** settle what a query means when it takes a catalog frame and changes its seat tube or head tube angle, before anything lets a query define a frame.

"A custom frame, varied over its angles" in `docs/query_use_cases.md` is the case, which Matt marked *must*. No slice of the query language builds it. Slice 7 (`bike-5gdn8eh0bo`) lets a query define forks and lower cups, with `from` to copy a catalog part and change some of its dimensions. Defining frames the same way is in "Deferred Follow-Ups" in `docs/DESIGN.md`.

This task only decides.

## Problem

`from` keeps every other dimension that the frame's chart gives, so the answer depends on how the chart was drawn. The drawing of the Seven Custom Rev 2 gives the effective top tube and not the reach, so a steeper seat tube lengthens the reach. On a frame charted by its reach, the same change keeps the reach and shortens the effective top tube.

## Open questions

- **Which dimensions stay fixed?** Matt hasn't said which question he means to ask of a custom frame. The choices so far:
  - **Whatever the chart gives,** as `from` works for every other part. It needs no new rule, but the same change means different things on different frames.
  - **What the query says to hold,** such as the reach. The meaning is the same on every frame, but the language gains a key.
