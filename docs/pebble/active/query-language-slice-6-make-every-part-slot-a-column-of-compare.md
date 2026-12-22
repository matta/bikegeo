---
id: bike-skwgu5vj0d
title: "Query language slice 6: make every part slot a column of compare"
status: todo
created_at: 2026-12-22T04:17:30.033945+00:00
needs:
  - bike-m31a4kj9r7
---

**Purpose:** let a comparison vary, filter, and report every part of the bike.

The design is `docs/QUERY_CLAUSES_DESIGN.md`. Its "Speed targets" apply to any change to the engine.

## Scope

**Every slot a row column in `/compare`.** Enumerate every slot, including seatposts, saddles, handlebars, wheels, upper headsets, and lower cups. Add each slot's columns, including product or generic, and replace `build.seatpost` with a condition on `seatpost.id`. The filter itself does not change. An unknown key inside a section that no longer exists is reported in full (`build.seatpost`, where today's error says only `build`).

- **Before writing those options, propose shared builders for test parts to Matt.** The tests of `assembly`, `fit`, `compare`, and `query` each build their own frames, saddles, and seatposts, with their own `must…` helpers, and two options in every slot would add more. Share only the builders, which fail the test on an invalid part, and keep each test's dimensions written in that test. Shared dimensions would let a change made for one package's test break another's.
- **The brute-force test's catalog** gains two options in every slot, seatposts included, within one table.

**Documents:** "Seatpost option fitting" under Deferred Follow-Ups in `docs/DESIGN.md` is what this slice builds, so remove it from that list.

## What people see change

Each `compare` row names all its parts, and the top-level `post_id` goes.

Anything else that moves is a surprise and stops the work for Matt's decision.

## What gets deleted

`build.seatpost` on `compare` and `ResolvedCompare.Post`. `ComparisonBuild` is left to coverage alone and is renamed.
