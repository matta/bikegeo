---
id: bike-5mwfzplbb1
title: Draw a part or sub-assembly on its own
status: todo
created_at: 2026-12-22T05:00:28.020591+00:00
tags:
  - phase
---

**Purpose:** see what the model thinks a part is, such as just a fork, or just a steerer with its spacers, stem, and handlebar, without building a whole bike around it.

Section 1 of `docs/TAKE_FROM_V2.md` describes the change to the parts. This was part of its phase 9.

## Decisions

- **This is an essential debugging facility** (Matt, 2026-12-21). Claude had proposed dropping it, having found no use case that asks for it.

Settled by Claude: it waits for no other task, because debugging doesn't depend on the web UI.

## Scope

- **Let a part or sub-assembly be placed anywhere.** `SteererPort`, `SeatTubeSocket`, and `ClampedSeatpost` in `internal/parts` accept only positions relative to a frame (`FrameLocal`), so drawing a stem or a seatpost today takes a made-up frame. Most parts already have their own sketch, such as `Handlebar.LocalSketch` and `ForkSketch`.
- **Draw it as SVG** with its outline, joints, and named points. `diagram.Render` takes only a whole resolved bike.
- `v2` has a reference picture of each part and several sub-assemblies in `v2/tests/snapshots/`, such as `fork_features.svg` and `front_cockpit_placement.svg`.

## Open questions

- **How does someone ask for a drawing?** It could be a CLI command, an option of `bikegeo bike --svg`, or a helper that only tests call.
- **Which parts and sub-assemblies come first?**

## Review

Aim review-architecture at the ports in `internal/parts`: none should still require a frame.
