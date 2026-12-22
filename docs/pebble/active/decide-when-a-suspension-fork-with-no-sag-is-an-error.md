---
id: bike-zx6ii1mefu
title: Decide when a suspension fork with no sag is an error
status: in_progress
created_at: 2026-12-22T04:29:26.683959+00:00
modified_at: 2026-12-22T14:18:27.745135+00:00
---

**Purpose:** fix which `compare` queries fail because a suspension fork has no sag, before slice 3 (`bike-6hlwer5fqc`) builds the check.

This task only decides. "Naming a fork, and its sag" in `docs/QUERY_CLAUSES_DESIGN.md` has the rule to change, and slice 3 builds it.

## Problem

A query states sag by a condition, so it can leave a suspension fork without one. That fork is skipped if the filter rules it out anyway. Otherwise the query fails with an error naming the fork, because dropping the fork silently would hide a missing result.

The design says that a fork is skipped only when "the facts known before computing any figure" already make the filter false. That lets the engine's order of work decide which queries fail. For example, take the filter `spacers_mm > 40`, when no fork allows more than 30 mm. An engine that checks the spacer stack first skips every fork and returns no rows. One that checks it later fails for the missing sag.

## Current state

Discussed with Matt on 2026-12-22, and not decided. Matt leans towards choice 2 below, but wants to be sure it isn't over-engineered, and will come back to it.

**When it comes up.** The catalog holds no sag, so a suspension fork has none when no item of the query's `adjustments.fork_sag` matches it. Matt expects most queries to give a sag for each travel, as the starting query does. Those cover every fork, so every choice below treats them alike. The choices differ only for a query that leaves some forks out, such as one about rigid forks or about a single SID.

## Open questions

**Which choice?** The analysis is Claude's. Matt asked for it in terms of the as-if rule, what SQL would do, and which choices are hard to undo.

1. **Follow SQL: a fork with no sag has no rows, and there is no error.** It needs no check. But a forgotten sag, or a new catalog fork with an uncovered travel, goes missing silently. It is also the hard one to undo, because making it an error later breaks queries that ran.
2. **A fork with no sag adds one incomplete row to the imagined table (Claude recommends).** Only the fork's own columns are known: `fork.id`, `fork.kind`, `fork.travel_mm`, `fork.offset_mm`, and `fork.static_a2c_mm`. Everything else is unknown, even to `is null`. If the filter isn't definitely false for that row, the query is an error naming the fork.
   - It costs one filter check for each fork with no sag, before any geometry, however many part slots there are.
   - It is a guess of 30 to 40 lines plus tests, mostly to tell "unknown" from "missing" in `internal/condition`. The design's early check on known part facts needs that too.
   - The cost is that `frame.id = 'salsa-cutthroat'` needs a sag even for forks that frame can't take, and `spacers_mm > 40` fails instead of returning no rows.
3. **Every suspension fork needs a sag, whatever the filter.** This is today's rule and the simplest. A query about rigid forks or one SID must then give a sag for forks it filters out, though one item with no `on` covers them all.

**Choices 2 and 3 can be loosened later.** A query that either accepts gives the same answer under all three, so loosening only makes some failing queries work.

**Rejected by Claude:** excusing a fork by any part's column, or by any figure that doesn't depend on sag. Either check covers combinations of parts, so it grows with each part slot. The second also needs a list of which figures depend on sag, and from slice 7 that varies by query.

## When it is decided

**Policy change:** put the rule in "Naming a fork, and its sag", in place of the sentences about facts known before computing any figure.
