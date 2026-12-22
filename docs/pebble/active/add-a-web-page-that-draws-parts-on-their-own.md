---
id: bike-5mwfzplbb1
title: Add a web page that draws parts on their own
status: todo
created_at: 2026-12-22T05:00:28.020591+00:00
modified_at: 2026-12-22T05:18:21.959359+00:00
needs:
  - bike-yo5e113dla
tags:
  - phase
---

**Purpose:** a quick and dirty way to check by eye how parts draw, such as just a fork, or just a steerer with its spacers, stem, and handlebar.

Section 1 of `docs/TAKE_FROM_V2.md` describes the change to the parts. This was part of its phase 9.

## Decisions

Made by Matt on 2026-12-21:

- **It is an essential debugging facility.** Claude had proposed dropping it, having found no use case that asks for it.
- **It is a page in the web app** that lets you select what is drawn and manipulate it.
- **Eventually, each drawing might have knobs** that vary things such as the stem angle.
- **The details wait** until it is time to build it.

It needs only the thin web UI (`bike-yo5e113dla`), which is the first version of the app.

## What exists

- **Pictures to start from:** `v2/tests/snapshots/` has an SVG of each part and of several sub-assemblies, such as `fork_features.svg` and `front_cockpit_placement.svg`. `v2`'s tests record them. Go has no recorded SVGs.
- **Sketches in Go:** most parts already have their own, such as `Handlebar.LocalSketch` and `ForkSketch`. `diagram.Render` draws only a whole resolved bike.
- **In the way:** `SteererPort`, `SeatTubeSocket`, and `ClampedSeatpost` in `internal/parts` accept only positions relative to a frame (`FrameLocal`). Drawing a clamped stem or seatpost therefore takes a made-up frame until they accept any position.

## Review

Aim review-architecture at the ports in `internal/parts`: none should still require a frame.
