---
id: bike-ms4l4khon9
title: "Query language slice 8: give coverage the filter, and end the phase"
status: todo
created_at: 2026-12-22T04:17:30.050760+00:00
needs:
  - bike-5gdn8eh0bo
---

**Purpose:** let `coverage` take the same conditions as `compare`, then close phase 6a.

The design is `docs/QUERY_CLAUSES_DESIGN.md`. Its "Speed targets" apply to any change to the engine.

## Scope

**Coverage's filter.** `bikegeo coverage` takes the same conditions over its own column list in `internal/query`, which has no stem or spacers, and its anchor names a fork by entry and configuration. `filter.fork` becomes an unknown key. Delete the built fork IDs, whose last users are gone. Pins keep their values; those that name a built fork ID are respelled.

- **Shuffle coverage's ties.** Today frame ID, size, and fork position break them, so alphabetical order looks like a ranking. Shuffle the rows once, by a seed, before they are ranked, and drop those three tie-breaks. The order of each frameset's `beaten_by` list is unspecified too.
- **Cost:** about 0.05 ms for 902 rows, against about 0.25 s for the starting coverage query and 9 s with all 49 targets (measured, Apple M3). If a later optimization needs the shuffle gone, removing it changes no specification.
- **Tests:** in a trial, seven tests in `internal/compare` and `cmd/bikegeo` depended on the old tie order. Each fixes the seed or compares without regard to the order of ties. The frame decision tests didn't depend on it.
- **Say which parts of a `bike_query` are placeholders.** The `bike_query` that `bikegeo coverage` prints takes its stem and spacers from the starting bike query. They aren't chosen to reach the HandGrip target, because coverage picks no cockpit. Only a doc comment says so, since `--help` doesn't describe output fields.
- **Documents:** update what `docs/DESIGN.md` says about coverage's filter.

## What people see change

`coverage` takes the new filter and names forks the new way. Tied framesets change places between runs, and where a limit cuts between tied framesets, which of them appear can change. Frontier framesets are still never cut under `order = "coverage"`.

Anything else that moves is a surprise and stops the work for Matt's decision.

## What gets deleted

`Fork.VariantID` and the old words of `filter.fork`.

## Ending the phase

- [ ] Give one check a new home: that a comparison without limits returns a row for every size and fork of every catalog frame. Only `TestStartCompareOrderIsUnchanged` checks it, and the new test must not depend on the recorded order.
- [ ] Delete `TestStartCompareOrderIsUnchanged` and its recording.
- [ ] Move the design's lasting contracts to doc comments, where they aren't there already. `docs/DESIGN.md` keeps the reasons that span packages.
  - `internal/clause`: the clause order, the fixed first key, ties, and missing values.
  - The setup columns in `internal/query`: outcome as that first key.
  - `internal/condition`: the condition syntax.
  - The core function that computes HandGrip: its definition.
- [ ] Run review-architecture over the phase's commit range, aimed at:
  - no clause logic in `pose`, `bounds`, `parts`, `assembly`, or `fit`, and none added to `internal/compare`;
  - the fixed clause order (filter before order before grouping and limits);
  - one column list, shared by every clause;
  - one definition of HandGrip, shared by the engine and the oracle;
  - no slot special-cased in the clause model;
  - `internal/clause`, `internal/clausetest`, and `internal/condition` still know nothing about bikes: no imports from this module but each other, and no part, figure, outcome, or unit named in their code.
