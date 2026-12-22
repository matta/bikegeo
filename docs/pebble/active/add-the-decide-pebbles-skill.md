---
id: bike-uddwztpea
title: Add the decide-pebbles skill
status: done
priority: 10
created_at: 2026-12-22T00:37:20.865938+00:00
modified_at: 2026-12-22T00:48:15.075631+00:00
resolved_at: 2026-12-22T00:48:15.075629+00:00
tags:
  - workflow
---

**Purpose:** give Matt a way to answer the open questions in several tasks in one sitting, so that the work can go on without interruptions.

## Decisions

- **Add the skill** (Matt, 2026-12-21).
- **Ask up to four questions at a time, as Pebble's copy does, and save the answers after a series of questions** (Matt, 2026-12-21). Rejected: one question at a time, and saving after each answer, which costs tokens.
- **Differences from Pebble's copy** (Claude): it fits bikegeo's kinds of costly choices and its `AGENTS.md`, has the model check from `next-pebble`, and works in both Claude Code and Antigravity, without `$ARGUMENTS` or a named question tool.

## Scope

- **Policy change.** Copy the `decide-pebbles` skill from Pebble's repository, at `.claude/skills/decide-pebbles`, into `.agents/skills/`.
