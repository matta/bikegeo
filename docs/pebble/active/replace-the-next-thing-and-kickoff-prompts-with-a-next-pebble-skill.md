---
id: bike-12xo9u9ag
title: Replace the next-thing and kickoff prompts with a next-pebble skill
status: todo
priority: 10
created_at: 2026-12-22T00:37:20.858319+00:00
modified_at: 2026-12-22T00:41:13.998297+00:00
tags:
  - workflow
---

**Purpose:** let Matt say "do the next pebble" instead of pasting `docs/next-thing.md` or `docs/kickoff.md`.

**For Matt to think about:** which rules from the two prompts should the skill keep? Claude proposes keeping the model check, the offer before coding, small reviewable pieces, and the short report. Task files replace the rules about handing work to a fresh agent.

## Scope

- **Policy change.** Start from the `next-pebble` skill in Pebble's repository, at `.claude/skills/next-pebble`. bikegeo's skills live in `.agents/skills/`.
- Delete both prompts.
