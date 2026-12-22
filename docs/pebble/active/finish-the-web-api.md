---
id: bike-kqgie74u77
title: Finish the web API
status: todo
created_at: 2026-12-22T05:00:27.940618+00:00
needs:
  - bike-45ia340hxu
  - bike-yo5e113dla
tags:
  - phase
---

**Purpose:** give the web app the facts and lists that the thin UI (`bike-yo5e113dla`) left out.

The design is `docs/WEB_API_DESIGN.md`. This was phase 6c of `docs/TAKE_FROM_V2.md`.

## Decisions

- **This stays separate from the workbench** (Matt, 2026-12-21). Claude had proposed building each piece along with the screen that uses it, because the thin UI edits the query as text and needs none of the lists.

## Scope

- `POST /api/coverage`.
- The lists of parts and columns in `GET /api/catalog`.
- The comparison with the published chart: head tube angle, wheelbase, and the change in pitch from the charted bike.
- The note for frames with sliding dropouts.
- The warnings when little seatpost insertion (30 mm) or saddle rail (5 mm) is left. The workbench task decides whether these thresholds become settings.

The last commit with code for the last three is `df17bee7`, in `internal/web`.

## Review

Aim review-architecture at having one contract for the CLI and the API, and no domain logic in TypeScript or the handlers.
