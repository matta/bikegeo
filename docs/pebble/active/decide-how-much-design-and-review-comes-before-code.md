---
id: bike-1ai7qede3
title: Limit how much design and review comes before code
status: canceled
priority: 10
created_at: 2026-12-22T00:37:20.876414+00:00
modified_at: 2026-12-22T03:02:31.285433+00:00
resolved_at: 2026-12-22T03:02:31.285432+00:00
tags:
  - workflow
---

**Purpose:** shorten the path from an idea to something Matt can use, by adding three rules that Claude proposed to `AGENTS.md`.

## Decisions

Canceled by Matt on 2026-12-21. `AGENTS.md` and `review-architecture` stay as they are. None of the three rules prevents a problem that agents have been causing:

- **Settle only what the next slice needs.** Matt's messages in past Claude Code sessions show that Matt asked for the query language design's broad scope and for most of its reviews. For exploratory parts, `AGENTS.md` already says to settle open design questions by building the smallest version Matt can use.
- **Get at most one second opinion on a design.** No agent has ever sought one on its own.
- **Leave nits out of reviews.** Matt wants to see them. Agents aren't told to act on them, and have no history of doing so.
