---
id: bike-5gdn8eh0bo
title: "Query language slice 7: make bike a query for one setup"
status: todo
created_at: 2026-12-22T04:17:30.042648+00:00
needs:
  - bike-skwgu5vj0d
---

**Purpose:** make a `bike` query mean one row of the same table that `compare` searches.

The design is `docs/QUERY_CLAUSES_DESIGN.md`. Its "Speed targets" apply to any change to the engine.

## Scope

**One setup as a query.** Needs slice 6's columns for every slot. The `bike` query fixes every slot and is one row; the saddle position and the spacer stack are stated as adjustments, in `compare` as well as `bike`, and the resolver's midpoint insertion and zero rail offset go; `saddle_off_target` joins the outcomes; the query-defined parts mechanism, with fork and cup definitions, offered by physics and stated limits, and based on a catalog part with `from` where the query asks; `bikegeo bike` names a fork by entry and configuration; and `compare` takes a HandGrip-only target with a stated saddle position, with a brute-force case for it.

**Policy change:** the "Rows" role in `AGENTS.md`, under Queries and Readouts, says that a query may supply "parts and fork sags". It should say parts, adjustments, and targets. Follow `docs/UPDATING_AGENTS.md`.

**A leftover to delete:** `ResolvedBike.Completed` in `internal/query` records the defaults that this slice rewrites. It was for the forms of the deleted web pages, and only a test reads it.

## Open questions

- **Must a comparison state the spacer stacks it tries?** Recommended: yes, because a range that the engine supplies is a hidden default. The scope above and "What people see change" below assume so.
- **How does `from` name a fork that comes in several configurations?** `fox34_120` has two offsets, so its ID alone doesn't say which dimensions to copy. Recommended: make `from` a condition that must match exactly one configuration, since `on` in a sag entry is a condition too. The design's examples write `from` as a plain ID.

## Remove the web UI's temporary workarounds

`bike-yo5e113dla` makes each `compare` row's `bike_query` state the fitted saddle position and use the old built fork ID, because `bike` needs both until this slice. Both go here:

- [ ] Run `git grep -n 'FIXME(bike-5gdn8eh0bo)' -- ':!docs/pebble'` before starting. It should find both. If it doesn't, find the code from that task's description.
- [ ] Leave the saddle position out of `bike_query` where `bike` now fits the same one. A row whose query states a saddle position still passes it on.
- [ ] Name the fork by entry and configuration, and state its sag the new way.
- [ ] Update the recorded API requests and responses. The test that a row's `bike_query` gives the same setup as the row stays, and passes unchanged.
- [ ] The same `git grep` finds nothing.

## What people see change

The spacer stacks a comparison tries are written in its query. Every `bike_query` and link names its fork by entry and configuration. With a BRP target and no stated saddle position, `bikegeo bike` places the fitted saddle instead of a default one: the starting bike moves from 180 mm of insertion and centered rails to 116.05 mm and −8 mm (measured).

Anything else that moves is a surprise and stops the work for Matt's decision.
