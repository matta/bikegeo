# Principles for Designing the Query Language

**The current principles are in [query_design_principles.md](../query_design_principles.md),** and the questions to test a design against are in [query_use_cases.md](../query_use_cases.md). Read those first. This file is what reviewers were given from pass 11 to pass 13, and its advice on how to write a review still applies.

Read this before proposing or reviewing any part of the query design. Matt set these principles on 2026-12-15, after being offered a set of fork filter options that patched an existing vocabulary instead of designing one. A task prompt that points here says which question to answer; this file says how to think about it.

## Matt's principles

1. **We are designing a general query mechanism.** It is inspired by SQL semantics and must handle a flexible variety of queries. v1 (the Go app) and v2 (the Rust app) supply example scenarios. They are neither the requirements list nor the limit.
2. **Do not design minimally.** "Enough for today's web pages" is not the target, and neither is "enough for today's CLI" or "enough for v2 parity".
3. **Design for the future, within reason.** Imagine what people might plausibly want to ask, including questions nobody has asked yet. The bound on "reasonable" is SQL: if SQL's semantics express a kind of query naturally, it is fair to expect; a feature SQL has no counterpart for needs its own justification.
4. **Ground every choice in use cases.** Survey the landscape of plausible queries before listing options, and test each option against that survey. An option list without use cases behind it is not useful.
5. **Look for the general rule before the special case.** If one kind of part seems to need special treatment, first ask whether it is just one example of something true of every part. A special case that remains must be explained.
6. **Start from scratch.** Do not extend what has grown. Set the current design aside, work out what the right one is, and only then compare the two.
7. **Implementation cost is the only tie to the prior design.** Weigh it, and state it honestly. But the least work is not a virtue here: a better design that needs a full rewrite is the one we will choose.
8. **Recommend, with reasons.** Give a clear analysis of pros and cons, and preferably one recommendation. When you reject something an earlier reviewer suggested, say what they suggested and why you disagree.

## How to apply them

These are working rules that follow from the principles and from this repository's practice.

- **Earlier decisions are open.** That includes `docs/QUERY_CLAUSES_DESIGN.md`, the decisions in `HANDOFF.md`, and the rules in `AGENTS.md` and `docs/DESIGN.md`. If a better design contradicts one, propose it anyway and name what it overturns, so Matt can decide knowingly. Only Matt changes the Goal.
- **General does not mean elaborate.** A few concepts that combine well beat many special ones. Every concept a user must learn has to earn its place by the queries it makes possible or clear.
- **State meaning before syntax.** Say what a query means in relational terms, then how it is written. Names are provisional and are settled with Matt later.
- **Show real queries.** Write them out in full, in the forms people and agents will use: a TOML document and a URL query string.
- **Back claims with evidence.** A cost, a speed, or "the code can't do this" needs a code location, a measurement, or an estimate with its basis. Mark what is confirmed and what is judgment.
- **Write for Matt in plain English.** Use concrete examples, no coined shorthand, and bullets rather than tables.
