---
id: bike-45ia340hxu
title: Report parts that don't fit together, and settle miss signs and names
status: todo
created_at: 2026-12-22T05:00:27.908286+00:00
needs:
  - bike-ms4l4khon9
tags:
  - phase
---

**Purpose:** show which parts were left out of a comparison and why, and make every miss read the same way.

The motivation is section 2.3 of `docs/TAKE_FROM_V2.md`. This was its phase 6b.

## Scope

- **Report pairs that don't fit together,** beside the rows, naming the joint that fails. Today `catalog.Frame.CompatibleForks` leaves out a fork that a frame doesn't accept without saying so, and any other pair that won't mate stops the whole query with an error. The checks are in `parts` and `assembly` (`MateSeatpost`, `OpenRailClamp`, `CheckSHIS`) and in the catalog's fork limits.
- **Use one sign convention for every miss:** placed minus target, or target minus placed. Signed misses can then become columns, which `docs/QUERY_CLAUSES_DESIGN.md` holds back until this is settled.
  - **BRP angles turn both ways in the code.** `internal/compare` takes and returns them counter-clockwise, so positive is slacker, and `internal/query` negates them. The results all follow the chart convention, where positive is steeper, as `assembly`'s rear fit does. Settle whether `internal/compare` should too.
- **Put the unit in every field name,** such as `grip_miss_mm`, in the results of `bike`, `compare`, and `coverage`.
- **Give each `status` its own exported Go struct** in the readouts that the thin web UI (`bike-yo5e113dla`) didn't split, so that TypeScript types can be generated from them.

Renamed fields and changed signs break saved queries and the web UI, so all of them land here, before queries are saved as scenario files.

## Review

Aim review-architecture at the typed incompatible pairs, and at whether every miss sign and field name agrees.
