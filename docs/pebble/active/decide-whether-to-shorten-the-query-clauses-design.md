---
id: bike-bom5jx7v6
title: Decide whether to shorten the query clauses design
status: done
priority: 10
created_at: 2026-12-22T00:37:20.895400+00:00
modified_at: 2026-12-22T05:38:16.243642+00:00
resolved_at: 2026-12-22T05:38:16.243640+00:00
needs:
  - bike-yixhtclao
tags:
  - workflow
---

**Purpose:** settle whether `docs/QUERY_CLAUSES_DESIGN.md` should hold only what a query means.

## Decisions

Matt agreed on 2026-12-21 to two cuts:

- **"Review Criteria" goes.** No slice task uses it, and slice 8 lists its own aims for the final review. Two things in it are kept elsewhere: ranking setups on two figures at once is in Deferred Follow-Ups in `docs/DESIGN.md`, and the decisions that are hard to reverse are listed under "Intent" in the design. That list follows the ranking in `docs/query-clauses-review/pass-2-commitment.md`, which differs from the candidates that "Review Criteria" named.
- **"Rule changes" and "Docs" under "Cross-Cutting Concerns & Rollout" go.** What was still to do is in the tasks for slices 6, 7, and 8. Two lines were dropped rather than moved:
  - Updating the README's `build.seatpost` example. That example is for `bike`, which slice 6 doesn't change, and `TestReadmeShowsBikeExample` keeps it current.
  - Updating the list of unset fields in `docs/QUERY_DOCUMENTS_DESIGN.md`, a design that is finished.

Everything else stays until the phase ends, because slices 3 to 8 are built from it.
