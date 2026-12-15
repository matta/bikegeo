# Pass 11 Prompt: Part Selection

The prompt given to a Codex sub-agent on 2026-12-15, word for word below the line. It relies on `PRINCIPLES.md` in this folder. The report goes to `pass-11-part-selection-codex.md`.

---

You are designing one part of a query language from scratch. The repository is /Users/matt/src/bikegeo, a Go bicycle fit and geometry tool. Start by reading docs/query-clauses-review/PRINCIPLES.md in full. It is the standing guidance for this work and overrides the instinct to patch what exists.

## The question

How should a query say which parts it wants?

It came up as "what may a fork filter name?", but Matt reads that as a symptom: there is no coherent story for selecting parts in queries. He asked why forks should be a complex case at all, and whether general part-query semantics could make forks just one example. Design that general story. Every part slot is in scope: frame, size, fork, lower cup, upper headset, seatpost, saddle, stem, handlebar, wheels. Ideally cover filters in general: whether conditions on a part's attributes and conditions on a whole setup's computed figures (trail, rail room, fit miss) should be one mechanism or two, and why.

## Background you need

- The tool conceptually builds a table with one row per compatible combination of one part per slot plus a spacer stack. Each row has computed fit and handling figures. A query filters, orders, groups, and limits that table. The table defines the meaning; the engine may compute the answer any way that gives the same result.
- A query may also define its own complete parts, which join the candidates beside the catalog's.
- People use web pages; agents use the CLI. Queries are written as TOML documents and as URL query strings, decoded strictly into typed Go structs by internal/document. Later, saved scenario files will hold queries too.
- The engine embeds no SQL engine today, and that was a deliberate choice. SQL is the semantic model. You may reopen this if you can make the case.

## Where to look

- The data, to see what attributes parts really have: data/*.toml, internal/parts, internal/catalog.
- The questions people have really asked: docs/FRAME_DECISION.md, docs/compare-fork-options.md (including its sold-with-the-frame, same-class, and maker-supported scopes, which are facts about a frame and fork pair), docs/DESIGN.md (Goal, Scope, roadmap, Deferred Follow-Ups), docs/RIDER_FIT.md.
- v2's approach: v2/crates/analysis/src/scenario.rs and v2/data/scenarios/*.toml.
- Today's one part filter: internal/query/coverage_forks.go and internal/query/coverage.go. The codec: internal/document.
- The current design and the decisions behind it: docs/QUERY_CLAUSES_DESIGN.md and docs/query-clauses-review/HANDOFF.md. Read these after you have drafted your use cases and your own model, so they don't anchor you. Earlier reviewers' proposals for this question are in synthesis.md (finding M20, Open Question 10, and "Goal drift") and in pass-3 and pass-6 in the same folder. Read those last, and answer them explicitly.

Read AGENTS.md too, for terminology and the "Queries and Readouts" rules. Those rules are open to change, as PRINCIPLES.md says.

## What to work through

1. **Survey the use cases first.** Who asks, what they want, and what selection that implies. Include past questions from the docs and plausible future ones. Start with forks (what kinds of forks might someone reasonably want to select?), then do the same for the other slots, and then for conditions that span slots or compare one part with another. Consider a catalog many times today's size with attributes it doesn't record yet. Separate the likely from the merely possible, and say which cases you think are out of reasonable bounds and why.
2. **Find what the cases have in common.** What is a part, relationally? What are its attributes, and what types do they have? Work through identity, models and variants, categories, numeric ranges, attributes that only some parts have (a rigid fork has no travel), facts about a pair of parts, combinations of AND, OR, and NOT, and query-defined parts.
3. **Develop genuinely different designs,** not variations on one. Consider at least a structured set of typed conditions per attribute, named sets of parts, and a real boolean expression language, plus any better idea you have. Write the same representative queries in each, as TOML and as a URL, including the awkward ones that tell the designs apart.
4. **Compare them** on what they can and can't express, how clear they are to read and write for a person and for an agent, how errors are caught (unknown attributes, unknown IDs, conditions that can never match), how they grow when a part or attribute is added, how they treat missing values, how a web form could expose them later, how they sit beside ordering, grouping, and settings, and implementation cost.
5. **Recommend,** ideally one design. Give its exact semantics, the representative queries written in it, why it beats the others, its real weaknesses, and what would change your mind. Say which earlier decisions, AGENTS.md rules, and docs it overturns or confirms, and how the plan's slices would change. If part of it should be built later, say what, and why waiting wouldn't force a redesign.

Where a claim about cost or feasibility matters to the choice, test it with a small prototype instead of asserting it. Follow AGENTS.md's One-off Investigations rule: a gitignored scratch_<topic>_test.go, deleted when you finish.

## Output

Write your report to docs/query-clauses-review/pass-11-part-selection-codex.md. Open with your recommendation in a few plain sentences, then the reasoning. End with the decisions Matt needs to make, in the order to take them, each with your recommendation. Change no other file, and don't commit. Run `make md-links` when you're done and confirm with git status that only your report was added (PRINCIPLES.md is also untracked; leave it alone). Do the work yourself instead of launching other agents.

Then reply with a summary of no more than 600 words: the recommendation, the strongest alternative and why it lost, the use cases that decided it, what it overturns, the main weaknesses, and anything you could not settle.
