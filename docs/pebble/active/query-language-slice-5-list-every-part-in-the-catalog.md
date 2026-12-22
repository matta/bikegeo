---
id: bike-m31a4kj9r7
title: "Query language slice 5: list every part in the catalog"
status: todo
created_at: 2026-12-22T04:17:30.024798+00:00
needs:
  - bike-ruilj72kqm
---

**Purpose:** give every part slot a list of catalog parts with IDs.

The design is `docs/QUERY_CLAUSES_DESIGN.md`. Its "Speed targets" apply to any change to the engine.

## Scope

**Catalog slot lists.** Saddle, handlebar, wheel, and upper headset become ID'd lists, lower cups gain IDs and are offered per frameset, and every part gets the product-or-generic field. The handlebar's clamp-to-grip offset moves from the Fenrir measurement into its catalog entry, which is schema work, and its entry cites that measurement. `bike`, `coverage`, and the Fenrir survey accept a part for every slot under the one-option rule. Pins stay the same.

The `ingest-fork` and `ingest-frame` skills learn the product-or-generic field.

## What people see change

The plan names no change. One that turns up is a surprise and stops the work for Matt's decision.

## What gets deleted

`catalog.DefaultSaddle`, `catalog.DefaultHandlebar`, `catalog.WheelRadiusMm`, and `catalog.UpperHeadsetStackMm`, with their uses in `internal/survey/fenrir`.
