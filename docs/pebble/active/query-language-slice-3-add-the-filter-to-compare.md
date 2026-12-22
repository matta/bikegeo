---
id: bike-6hlwer5fqc
title: "Query language slice 3: add the filter to compare"
status: todo
created_at: 2026-12-22T04:17:30.008336+00:00
modified_at: 2026-12-22T14:13:21.704501+00:00
needs:
  - bike-9j0dzedj16
  - bike-prz5pgrgjy
  - bike-zx6ii1mefu
---

**Purpose:** let a `compare` query filter on any part or figure, and state each fork's sag by a condition.

The design is `docs/QUERY_CLAUSES_DESIGN.md`. Its "Speed targets" apply to any change to the engine.

## Current state

The figures and their columns, the condition parser in `internal/condition`, and the fork columns are done. Nothing calls the parser yet, so `make deadcode` lists it until `compare` filters.

## Checklist

The order and the split are provisional.

- [ ] Give `/compare` sags stated by condition, as a value or a range (see "Rows the query supplies"), and name each row's fork by entry and configuration. Every suspension fork needs a sag, whatever the filter says (see "Naming a fork, and its sag"). The error should name the forks with none and say that an item with no `on` covers every fork. `fork.travel_mm` is the one number column no row reports, so decide then whether a row should.
- [ ] Wire the filter into `/compare`, with the early check on known part facts, the IDs of the catalog in use as the ID columns' allowed values, CLI help with each column's quantity, and the row cap. An unknown column in `order` gets no suggestion today, and could use the conditions' near matches.
- [ ] Add filters and a two-sag fork to the brute-force tests in `internal/clausetest` and `internal/query`.
- [ ] Settle the Go type names with Matt, then rename everything that says "build" or "setup" for something else, in one piece. See "Say what is meant" below.
- [ ] Run the CLI help check with fresh agents.
- [ ] Run review-architecture, because slices 6 to 8 build on the column list and the filter.

## Details

- **Forks and sags:** `compare` names forks by `fork.id` and configuration, and takes several sags per fork. Until slice 4, its fixed grouping treats each sag as its own group. Coverage keeps today's sag key and fork IDs until slice 8.
- **The brute-force test** gains filters, the worked example's filter step among them, and a fork at two sags.
- **Say what is meant.** The code and the older documents use "build" for a setup and for a frameset, and "setup" for other things. One piece makes them all match Terms. It comes before the help check, because help that mixes up the words would spoil that check, and before slices 4 to 8 add code under the old names. Until then, new code and documents follow Terms.
  - **Not a search and replace.** "Build" stays where it means part choices, as in the `build` section, and where it is the ordinary verb.
  - **Coverage's result fields:** `builds` becomes `framesets`, and `build_only` becomes `frameset_only`. `cmd/narrowing` reads them, and `docs/FRAME_DECISION.md` names `overlap.build_only`.
  - **Go types that hold a setup or a frameset:** `assembly.Build` is a setup's parts placed in space, and `fit.Build` adds how well it fits. `query.CoverageBuild` and `CoverageBuildKey` are framesets.
  - **Go types where "setup" means something else:** `parts.LowerCupSetup` and `assembly.WheelSetup` are a part's dimensions, `compare.CockpitSetup` is a collection of options, and `query.BikeSetup` is the `build` section. `fit.RearSetup` needs a look too.
  - **Prose:** CLI help, doc comments, the README, AGENTS.md, and the older documents.
- **Fork type names.** Settle new names for `parts.SuspensionFork` and `parts.BasisFork` in the same conversation. Both are forks as installed: a `SuspensionFork` is a fork at one rider's sag, not a product.
- **The row cap,** since several sags can pass 1,000 rows.
- **Help check.** Fresh agents write queries from the real CLI help. Its purpose is to find wording to fix, not to reopen the syntax. The failure to watch for is a query that runs and returns the wrong rows.

## What people see change

`compare` rows name a fork by entry and configuration, report the new figures, and list an estimated insertion limit among `assumed_inputs`. A query states sag by a condition on the fork, as a value or a range, so one rule can cover every fork of a travel. `coverage`'s result renames `builds` to `framesets` and `build_only` to `frameset_only`, and the CLI help says "setup", "build", and "frameset" as Terms defines them.

Anything else that moves is a surprise and stops the work for Matt's decision.
