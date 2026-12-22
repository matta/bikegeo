---
id: bike-prz5pgrgjy
title: Name what an adjustment entry is
status: todo
created_at: 2026-12-22T14:13:21.704497+00:00
---

**Purpose:** settle what one item of `adjustments.fork_sag` is and what to call it, before slice 3 (`bike-6hlwer5fqc`) builds the key. The answer may change how the key is spelled.

This task only decides. Matt asked for it on 2026-12-22, while deciding `bike-zx6ii1mefu`, and asked to keep the two apart.

## Problem

```toml
[adjustments]
fork_sag = [
    { on = "fork.travel_mm in (100, 110)", sag_pct = 15 },
    { on = "fork.travel_mm = 120", sag_pct = 20 },
]
```

The design has no defined word for one of these items. `docs/QUERY_CLAUSES_DESIGN.md` calls it an "entry", a "record", and a "rule", and "Terms" defines none of them. One sentence under "How a query supplies rows" says "A rule for a class and a record for one of its forks overlap". `docs/query_design_principles.md` says "Let a query state rules, not only expansions".

An agent explaining the sag question to Matt called the items "rules", and Matt could not follow the explanation. Matt sees that as a sign that a concept in the design is poorly expressed or left implicit.

## What SQL would do

Matt's suggested starting point. What follows is Claude's analysis:

- **The design's SQL shows `fork_sag` as a table joined to the forks,** so an item is a row of that table, and `on` is the join's `ON`.
- **That doesn't quite fit.** A SQL join has one `ON` for the whole table, as in `USING (travel_mm)` in the first case of `docs/query_use_cases.md`. Here every item has its own condition.
- **A closer match is one small `SELECT` for each item,** such as `SELECT *, 15 AS sag_pct FROM fork_option WHERE travel_mm IN (100, 110)`, with the list as their `UNION ALL`. An item then means "these forks, at this sag". If so, `on` may be the wrong word, because the condition is that `SELECT`'s `WHERE`.
- **The other adjustments have no condition.** An item of `spacers` or `saddle_position` is a value or a range that applies to every setup.

## Open questions

For Matt:

- **What is an item, in one sentence,** and which word names it?
- **Does the word belong in the key?** Matt's example is `rules.fork_sag` in place of `adjustments.fork_sag`.
- **Is `on` still the right key for the condition?**
- **Is it the same concept for `spacers`, `saddle_position`, and the lists under `parts`,** or does only fork sag need it?

## When it is decided

**Policy change:** define the word in "Terms", use it throughout the design and the principles, and update "Clause shapes" and "Names" if a key changes.
