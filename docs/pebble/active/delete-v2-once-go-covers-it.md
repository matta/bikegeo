---
id: bike-zw7cb5ppqv
title: Delete v2 once Go covers it
status: todo
created_at: 2026-12-22T05:00:28.059686+00:00
needs:
  - bike-5mwfzplbb1
  - bike-eyxh291bot
  - bike-ha00je64d1
tags:
  - phase
---

**Purpose:** leave one application in the repository.

This was phase 10 of `docs/TAKE_FROM_V2.md`. Matt decided on 2026-12-21 to keep `v2/` until then, because it costs little (`bike-bsdj45qq`).

## Scope

- Check that Go covers the exit scenarios in `docs/V2_CHARTER.md`, `v2`'s saved scenarios, and its workbench views. Tell Matt about anything missing before deleting.
- Delete `v2/`, the `v2-*` targets in the `Makefile`, `docs/V2_CHARTER.md`, and `docs/TAKE_FROM_V2.md`. First move what nothing else records to where it belongs.
- Point the remaining `v2` links in `docs/POST_MORTEM_V2_RUST.md` at a Git tag.
- Remove what `AGENTS.md` says about `v2/`.

The diagrams that compare bikes don't have to come first. Git keeps `v2`'s pictures and code.

## How to verify

`make pre-commit` passes, `make deadcode` shows nothing new, and `git grep -n 'v2/'` finds only history.
