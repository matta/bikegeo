# Query Language Open Issues

What is unsettled about the query language as a whole. Questions about one key or slice are in the design's [Open Questions](QUERY_CLAUSES_DESIGN.md#open-questions).

## How this file goes away

This file is temporary, and [next-thing.md](next-thing.md) puts clearing it ahead of other work. Add no new issues here: put them in the design's Open Questions.

1. **Settle each issue under "Open" with Matt,** one question at a time. An issue is finished here once its decisions are recorded where they belong and any work left is a step in the design's [Order of work](QUERY_CLAUSES_DESIGN.md#order-of-work). The work itself doesn't have to be done first.
2. **Check that each decision under "Settled" is recorded somewhere else,** along with its reason, and move any that isn't.
3. **Delete this file,** the bullet about it in [next-thing.md](next-thing.md), and every link to it. Find them with `grep -rn query_open_issues --include='*.md' .`, because `make md-links` doesn't notice a link to a missing file.

## Open

### The repo says "build" where it means a setup

**The defect:** [QUERY_CLAUSES_DESIGN.md](QUERY_CLAUSES_DESIGN.md#terms) defines a *setup* as one way to build and adjust a bike. "Setup" should be the word for that everywhere, but the Go code, the query and result fields, the CLI help, and the older documents were written with "build", and many still use it. The two words read as two concepts where there is one.

**Corrected so far:** the query design documents and [DESIGN.md](DESIGN.md), except where they name existing code and fields, quote Matt, or describe coverage.

**Why it isn't a search and replace:**

- **"Build" also means other things.** In coverage's `builds`, it is a frame, size, and fork at its sag, with no stem, spacer stack, or saddle position chosen. That isn't a setup and needs a name of its own. In a query, the `build` section holds most of a setup for `bike`, its part choices and adjustments, but only a seatpost for `compare` and `coverage`.
- **"Setup" already means other things.** In `parts.LowerCupSetup`, `assembly.WheelSetup`, and `compare.CockpitSetup`, it means a part's dimensions or a collection of options. Those need other names, or the word stays ambiguous.
- **Some types hold more than a setup.** `assembly.Build` is a setup's parts placed in space, and `fit.Build` adds how well it fits. Their names should say so.
- **Renaming a field breaks saved queries.** The `build` section and coverage's `builds` are part of the query language and its results, so their names are settled with Matt first.

**To settle:** the name for coverage's frame, size, and fork; whether the `build` section is renamed or goes away as its keys move into other clauses; and when to make the change. New code and documents should say "setup" in the meantime.

## Settled

### Rule wording, candidate principles, and *must* priorities (2026-12-17)

- **Conflicting principles and Scope line:** updated "Let a query bring its own data" in [query_design_principles.md](query_design_principles.md) and "No partly specified parts" in [DESIGN.md](DESIGN.md) using observable-behavior framing so supplied parts derived from a catalog item are complete without leaving dimensions unspecified. Rewrote "Write tables as lists of records" in [query_design_principles.md](query_design_principles.md) as a pure document-schema rule ("Encode structured collections as arrays of objects, not ID-keyed maps"), separated from the abstract model and implementation concerns.
- **Three candidate principles:** adopted all three into [query_design_principles.md](query_design_principles.md) as *"Avoid hidden rules for combining inputs"*, *"Let a query state rules, not only expansions"*, and *"Use one mechanism for every adjustment and every range"*, along with a decision-check note (SQL/BigQuery including false friends, plus TS/OpenAPI/JSON/TOML) and the separation of concerns (abstract model, document schema, implementation, product scope).
- **What *must* means for building:** confirmed and recorded in [query_use_cases.md](query_use_cases.md) that *must* is a language-design requirement (the language must express the case cleanly without redesign), not a commitment to build every feature in the current phase.
- **Slice 3 sag semantics and names:** settled overlapping sag entries as both-apply (SQL `JOIN ... ON`), and locked in `adjustments`, `fork_sag`, `on`, `sag_pct`, `sag_pct_range`, and inclusive `start`/`end`/`step` in [QUERY_CLAUSES_DESIGN.md](QUERY_CLAUSES_DESIGN.md).

### Rows a query supplies (2026-12-17)

**The concern (Matt):** [pass 13](query-clauses-review/pass-13-supplied-rows.md)'s conclusion, a `values` section of supplied tables, appeared sound but felt janky, ad hoc, and unfamiliar to someone who knows SQL and BigQuery.

**The answer:** the design itself was wrong, not only the way it was explained. `values` could only list rows, and five *must* cases need rows stated by a rule, made from a catalog part, or fitted to several targets. Parts, adjustments, and targets replace it. [Pass 14](query-clauses-review/pass-14-supplied-rows-reassessed.md) has the evidence, and the [design](QUERY_CLAUSES_DESIGN.md#rows-the-query-supplies) has the rule.

The questions that were open here:

- **Should a query state how its supplied rows are combined?** Yes, where the answer varies: an adjustment says which parts it applies to, by any of their columns. No, where it doesn't: which fork a frame takes is the same for every query.
- **Does a query need a `FROM`?** No. No use case changes how parts join each other. The design now shows, in SQL, how the table of setups is built from what the query supplies.
- **Can a query name a table of its own?** No. Each kind of adjustment is a fixed key with a documented rule. No use case needs more.
