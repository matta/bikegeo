---
id: bike-zx6ii1mefu
title: Decide when a suspension fork with no sag is an error
status: todo
created_at: 2026-12-22T04:29:26.683959+00:00
---

**Purpose:** fix which `compare` queries fail because a suspension fork has no sag, before slice 3 (`bike-6hlwer5fqc`) builds the check.

This task only decides. "Naming a fork, and its sag" in `docs/QUERY_CLAUSES_DESIGN.md` has the rule to change, and slice 3 builds it.

## Problem

A query states sag by a condition, so it can leave a suspension fork without one. That fork is skipped if the filter rules it out anyway. Otherwise the query fails with an error naming the fork, because dropping the fork silently would hide a missing result.

The design says that a fork is skipped only when "the facts known before computing any figure" already make the filter false. That lets the engine's order of work decide which queries fail. For example, take the filter `spacers_mm > 40`, when no fork allows more than 30 mm. An engine that checks the spacer stack first skips every fork and returns no rows. One that checks it later fails for the missing sag.

## Open questions

- **Which columns can rule a fork out?** Recommended: only the columns of the parts themselves, before any adjustment.
  - So `fork.kind = 'rigid'` rules out every suspension fork, and none needs a sag.
  - `fork.sag_pct`, `fork.dynamic_a2c_mm`, and every column that isn't a part's own count as unknown, even to `is null`. In the example above, the query always fails.
  - A suspension fork with no sag is an error unless the filter is false for every combination that includes it.
- **How does the CLI help list those columns?** A reader has to be able to tell which conditions spare a fork from needing a sag.

## When it is decided

**Policy change:** put the rule in "Naming a fork, and its sag", in place of the sentences about facts known before computing any figure.
