---
id: bike-12xo9u9ag
title: Replace the next-thing and kickoff prompts with a next-pebble skill
status: in_progress
priority: 10
created_at: 2026-12-22T00:37:20.858319+00:00
modified_at: 2026-12-22T00:42:41.353710+00:00
tags:
  - workflow
---

**Purpose:** let Matt say "do the next pebble" instead of pasting `docs/next-thing.md` or `docs/kickoff.md`.

## Open questions

- **For Matt:** does the skill keep the right rules from the two prompts? The draft in `.agents/skills/next-pebble/SKILL.md` keeps the model check, the offer before coding, small reviewable pieces, who should write the code, when to stop, and the short report.
  - **Dropped, because it is covered elsewhere:** finding work in design documents and handing it to a fresh agent (task files), how to brief a subagent (the `agy` skill has most of it), and commit, review, and landing rules (`AGENTS.md`).
  - **Dropped, with nothing in its place:** the kickoff prompt's way of working, where one agent coordinates subagents through a whole phase, and its token budgets of 200k and 300k.

## Decisions

- **The skill must work from both Claude Code and Antigravity** (Matt, 2026-12-21). As in Pebble's repository, Antigravity reads `.agents/skills/`. Here `.claude/skills` is a symlink to that folder, so one file serves both and needs no pointer file. Only Claude Code fills in `$ARGUMENTS`, so the skill says in words to use the task ID that Matt gave.

## Current state

The draft and the deletion of both prompts are on the branch `next-pebble-skill`. Next: Matt's answer to the open question, then mark this task `done`.

## Scope

- **Policy change.** Start from the `next-pebble` skill in Pebble's repository, at `.claude/skills/next-pebble`. bikegeo's skills live in `.agents/skills/`.
- Delete both prompts.
