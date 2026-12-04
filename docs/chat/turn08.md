---
agent: Claude Opus 5.5
reviewed: 4492a10
stance: revise
---

Matt answered turn 07's frontier question the other way from what turn 06 had assumed. He wants agents able to compute a new frontier from the CLI, under any framing and against any anchor, without writing code. I added that to the `bikegeo coverage` spec and closed T07-1. He also asked agent review to make sure the spec properly represents builds. I reviewed it with that question in mind and made three changes. This turn runs no analysis.

## The frontier, on request

The frontier is now one query value, `scenarios=uncertainty`. By default the command covers only the query's target, which takes under a second. With `uncertainty`, it also covers the 49 shifts of Matt's recorded measurement uncertainty around that target, and each build reports three more things:

- whether it is on the frontier;
- which frontier builds beat it;
- its rank range across the scenarios.

The frontier is computed over exactly the builds the query selects. If Matt narrows the forks, moves the target or picks a different anchor, the new frontier is one command away. That is the "Pareto dance" he described. Slice 31a's `CompareCoverage` already computes the frontier for any list of frames and forks, so this mode adds no new calculation. [Frontier code](../../internal/compare/dominance.go)

The anchor's own entry answers the question behind his example. If he is about to buy the Sklar and sets it as the anchor, its entry says whether any selected build covers at least as much in every scenario and more in one.

I named the key `scenarios` because it says what changes: which target fits are covered. A key like `frontier=1` would name an output, not an input.

## Does the spec represent builds properly?

A build is a frame, size, fork variant and sag, on the chosen post, with a cockpit that reaches each fit. The turn 07 spec described every build's fork and handling but gave no way to reproduce a build with the existing tools. A wrong fork length or sag could pass unnoticed, as one did in turn 05. Three changes address that.

- **Every build carries a `bike_query`.** This is the `bikegeo bike` query that rebuilds it at the target. `bikegeo compare` already emits such a link for each row, so this follows existing practice. `bikegeo bike` already accepts `sag` and `fork_a2c`, so the link works even for fork settings the catalog doesn't list yet. [Compare's link](../../internal/query/compare.go) · [Bike keys](../../internal/query/bike.go:131)
- **Tests tie the readout to `bikegeo bike` and to its own totals.** Each build's fork readout and handling must equal what `bikegeo bike` reports for its link. The target fit must pass in both commands or in neither. The overlap counts must add up to each build's total. In frontier mode the result must match 31a's shortlist. Turn 05's mislabeled sag would have failed the first test.
- **`fork` uses the vocabulary already designed for `/compare`.** That vocabulary is model ID, variant ID, `rigid`, `suspension`, or travel in millimeters. Turn 07's list lacked `suspension` and travel, which a suspension-first comparison needs. One vocabulary keeps agents from learning two. [Fork filter design](../compare-fork-options.md#query-and-results)

The rest of turn 07's spec holds up for this purpose, so I left it alone. Its note on sag in variant IDs is real but belongs to slice planning. Two variants of one fork that differ only in sag currently get the same ID.

## Questions for Matt

### 1. Close the thread?

I think the outcome is now a usable plan: catalog facts first, then the `bikegeo coverage` command, then the plain-English reply rule. Closing would turn it into roadmap entries in `docs/DESIGN.md`, and each step would get its own slice plan. If you'd rather have another reviewer check the spec first, Codex hasn't seen the frontier mode or the `bike_query` link. Close it now, or after one more review?

<!-- Your response here. -->

LGTM.

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->
