# Query Language Open Issues

What is unsettled about the query language as a whole. Questions about one key or slice are in the design's [Open Questions](QUERY_CLAUSES_DESIGN.md#open-questions).

## Open

### Two principles and a Scope line conflict with the new design

The design lets a supplied part start from a catalog part, and lets one record stand for several rows. These lines say otherwise. Each needs Matt's decision on the wording:

- **[Principles](query_design_principles.md), "Let a query bring its own data":** "A supplied part is defined in full, not as a patch on a catalog part."
  - Proposed: "A supplied part is complete before anything uses it, whether the query states every dimension or starts from a catalog part and states what differs."
- **[Principles](query_design_principles.md), "Write tables as lists of records":** "Each record is one row, each field holds one value".
  - Proposed: "Each record is one row, or a rule that gives several by a condition or a range, and each field holds one value or one range".
- **[DESIGN.md](DESIGN.md), Scope, "No partly specified parts":** every part is "either a catalog item (commercial product or generic stand-in) or defined in full by the query".
  - Proposed: "or supplied by the query and complete, with every dimension reported in the result".

### Three candidate principles (Matt, unvetted)

The new design follows all three. Adopting them as principles is still Matt's decision.

- **A query shows where its rows come from and how they combine.** Followed in part: a record shows which parts it applies to, but how parts join each other is fixed and documented, not written in the query.
- **Rows can be listed, generated, or derived. A query should be able to state the rule, not only its expansion.** Conditions, ranges, and `from` do this.
- **Everything that can vary gets its range the same way.** Sag, spacers, and saddle position take one form.

### What *must* means for building

Of the 28 [use cases](query_use_cases.md), 23 are *must*, including varying a custom frame's angles, which [DESIGN.md](DESIGN.md) defers. The design reads *must* as "the language has to be able to say it", not "build it in this phase", to stay within the Goal's "simplicity over generality". Matt hasn't confirmed that reading.

## Settled

### Rows a query supplies (2026-12-17)

**The concern (Matt):** [pass 13](query-clauses-review/pass-13-supplied-rows.md)'s conclusion, a `values` section of supplied tables, appeared sound but felt janky, ad hoc, and unfamiliar to someone who knows SQL and BigQuery.

**The answer:** the design itself was wrong, not only the way it was explained. `values` could only list rows, and five *must* cases need rows stated by a rule, made from a catalog part, or fitted to several targets. Parts, adjustments, and targets replace it. [Pass 14](query-clauses-review/pass-14-supplied-rows-reassessed.md) has the evidence, and the [design](QUERY_CLAUSES_DESIGN.md#rows-the-query-supplies) has the rule.

The questions that were open here:

- **Should a query state how its supplied rows are combined?** Yes, where the answer varies: an adjustment says which parts it applies to, by any of their columns. No, where it doesn't: which fork a frame takes is the same for every query.
- **Does a query need a `FROM`?** No. No use case changes how parts join each other. The design now shows, in SQL, how the table of setups is built from what the query supplies.
- **Can a query name a table of its own?** No. Each kind of adjustment is a fixed key with a documented rule. No use case needs more.
