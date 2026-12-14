# Query Clauses Design Review Prompts

Seven prompts for reviewing `docs/QUERY_CLAUSES_DESIGN.md` before slice 1 starts. Run each one in its own fresh Claude Code session at the repository root, and paste the prompt text under its heading.

- Passes 1 to 6 are independent and can run in parallel. Pass 7 runs after all six have written their reports.
- Model: Fable 5.2 for every pass. Effort: `high`, except pass 1 at `xhigh`.
- Each pass writes its report to `docs/query-clauses-review/`. Nothing here is meant to be committed unless Matt decides otherwise.

## Shared instructions

Passes 1 to 5 tell the reviewer to read this section. Pass 6 must not read it, and pass 7 has its own instructions.

You are reviewing a design before any code is written for it. The design is the core of the query model that phases 7 and 8 build on, so a structural mistake here costs the most to undo. Be critical. A finding that turns out wrong costs Matt a few minutes; a structural flaw you let through costs him a phase. Don't soften findings, and don't pad the report with praise.

- **Read:** `docs/QUERY_CLAUSES_DESIGN.md` in full, `docs/DESIGN.md` (the Goal), and the parts of `docs/TAKE_FROM_V2.md` your pass needs. Read code whenever the design makes a claim about it: what exists, what gets deleted, what a pin covers, how long something takes. Don't take the design's word for the code. Read large files by line range; `internal/web/web_test.go` is about 3,900 lines.
- **Review rule:** this rule is quoted word for word from the design. "All requirements from AGENTS.md, DESIGN.md and other design files are open and available for re-evaluation. You are unconstrained by them, but a relaxation or change of an existing project rule or guideline must be explicitly called out in this design document, and considered and planned as a change on par with changing code itself." If a finding of yours would relax or change such a rule, say so in the finding and name the rule.
- **Answer every checkbox** in your assigned groups of the design's Review Criteria section with **yes**, **no**, or **unclear**. Back each answer with evidence: a section of the design, a code location as `path:line`, a measurement, or a short argument. A "yes" with no evidence counts as "unclear".
- **Then list findings.** A finding is a defect or risk in the design, whether or not a checkbox asked about it. Give each one:
  - a one-line claim;
  - severity: **high** (a structural mistake that later phases would build on), **medium** (a real defect that is cheap to fix now and expensive later), or **low**;
  - confidence: **Confirmed** (you showed it with code, a measurement, or a counterexample) or **Plausible** (a reasoned concern you could not settle);
  - the evidence;
  - the smallest design change that fixes it, or the Open Question it should become.
- **Counterexamples beat arguments.** Where a question asks whether something is total, complete, or always defined, try to build a concrete row, catalog, or query that breaks it before you answer yes.
- **Don't edit the design** or any tracked file. To check a claim with the real code, write a temporary `scratch_<topic>_test.go` in the package that owns the data, per AGENTS.md's One-off Investigations, and delete it when you're done.
- **Stay in your lane loosely:** your groups are your job, but report anything serious you trip over elsewhere under a final "Outside my groups" heading.
- **Report format:** write Markdown to the file your pass names, using bullets rather than tables. Order the findings most severe first. Lead with a three-to-five line summary of what you found, in plain English.

## Pass 1: Semantics and correctness

Effort: `xhigh`.

> Read the "Shared instructions" section of `docs/query-clauses-review/PROMPTS.md`, and only that section, then follow it.
>
> Your groups in the design's Review Criteria are **Semantic soundness** (all seven questions), plus the **Composition** question and the first question of **Implementation complexity and maintenance** ("Where the hard code lives").
>
> These questions depend on each other, so treat them as one problem. The ordering, quantization, missing-value, and grouping rules together decide whether the pipeline's output is a well-defined function of the table and the query. The pruning argument decides whether the streaming engine computes that function. Your central question: for every clause combination, is the streaming engine's output provably equal to the brute-force result of materializing the table and applying the clauses in order? Where it isn't, or where the design leaves the answer to the implementation, give the query and catalog that show it.
>
> Specifically try to break:
> - the identity tie-break, with height-out-of-range rows, a basis fork with a typed-in axle-to-crown from `/bike`, and rows that differ only in a fitted value;
> - quantization, with two figures that straddle a rounding boundary;
> - grouping and partitioning, when a row has no value for the grouping column;
> - the pruning, when a per-group limit and an overall limit interact, when grouping is unset with a per-group limit set, and with a limit of 0.
>
> For each fixed rule the engine keeps (outcome order, slot order in the tie-break, the height-out-of-range short-circuit, how fitting chooses saddle insertion and rail offset), say whether it is a physical fact, a stated clause, or a hidden preference.
>
> Write your report to `docs/query-clauses-review/pass-1-semantics.md`.

## Pass 2: Commitment and migration

Effort: `high`.

> Read the "Shared instructions" section of `docs/query-clauses-review/PROMPTS.md`, and only that section, then follow it.
>
> Your groups in the design's Review Criteria are **Reversibility and commitment** and **Migration and rollout**.
>
> Your central question: which of this design's decisions will later phases, saved files, and URLs lock in, and does each of those one-way doors get scrutiny in proportion to its cost? Read the phase 6b, 7, and 8 entries in `docs/TAKE_FROM_V2.md` and any design docs they link, and check each phase's fit concretely:
> - **Phase 7:** sketch the TOML a saved scenario would need for two or three realistic queries, and say whether it decodes straight into the clause types or needs a translation layer. Compare with v2's scenarios in `v2/data/scenarios/*.toml` and `v2/crates/analysis/src/scenario.rs`.
> - **Phase 6b:** list every place this design names a figure, a miss sign, or relies on `catalog.Frame.CompatibleForks`' silent filtering, and say whether 6b's changes would force a redo.
> - **Phase 8:** for each clause, say whether a page could expose it without an engine change.
>
> For the slices in "Order of work", say whether each can be reverted alone, and whether slice 1 is small enough to review as one piece. If it isn't, propose a split.
>
> Write your report to `docs/query-clauses-review/pass-2-commitment.md`.

## Pass 3: Fitness for purpose and simplicity

Effort: `high`.

> Read the "Shared instructions" section of `docs/query-clauses-review/PROMPTS.md`, and only that section, then follow it.
>
> Your groups in the design's Review Criteria are **Expressiveness and fitness for purpose** and **Goal fit and simplicity**.
>
> These two groups pull against each other on purpose: one asks whether the design can say enough, the other whether it says more than it needs to. Weigh them in one place, and where they conflict, recommend a side and say why.
>
> Start by writing the real questions the tool exists to answer. Draw them from `docs/DESIGN.md`'s Goal, `docs/RIDER_FIT.md`, `docs/FRAME_DECISION.md`, the fit audit under `docs/fit-audit/`, and v2's saved scenarios in `v2/data/scenarios/`. Aim for eight to twelve. For each one, write the query this design would take, and judge whether it is short and clear. Then check the starting queries reproduce today's `/bike` and `/compare` pages.
>
> For v2 parity, check each v2 clause (`order_by`, `[bounds.<axis>]`, `status`, `[include]`, `[exclude]`, `[maker]`, `distinct_by`) against v2's code, not only against the design's list.
>
> For simplicity, list every new concept a reader of the CLI help must learn, and for each pair that might merge, say whether merging loses anything. For each piece of generality, name what justifies it (v2 parity, a question from your list, or removing a special case) or call it generality for its own sake. Apply AGENTS.md's one-role-per-key test to every key, `vary` especially.
>
> Write your report to `docs/query-clauses-review/pass-3-fitness.md`.

## Pass 4: Build and verify

Effort: `high`.

> Read the "Shared instructions" section of `docs/query-clauses-review/PROMPTS.md`, and only that section, then follow it.
>
> Your groups in the design's Review Criteria are **Implementation complexity and maintenance** (every question except "Where the hard code lives", which another pass owns) and **Testability and verification**.
>
> Your central questions: does every new piece have exactly one home in the package layering, and will the tests catch the mistakes this design is most likely to produce?
>
> - **Layering:** map each new type and function the design implies to the package it would live in, and check it against the existing package structure, AGENTS.md's Architecture rules, and `make boundary` and `make unsafe-entry`. Flag any clause concept that would land in a core package, or any physical fact in the clause package.
> - **Deletions:** for each item the design says it deletes, find every caller with grep and say whether anything survives that only the old rule needed.
> - **Data-only extension:** say concretely what test would prove a new slot or catalog entry needs no engine change, and whether the design's tests would.
> - **Oracle:** judge whether the brute-force oracle as described is simple enough to be obviously right, and whether it could end up sharing ordering or pruning code with the engine. Say what the small test catalog must contain to exercise every outcome, tie, missing figure, and clause combination, and whether randomized queries are worth adding.
> - **Pins:** for each existing pin (`frame_decision_test.go`, the coverage pins, the fork-count pins), say what kinds of wrong order or lost row it would catch and what it would miss. Name any pin that should be added before slice 1 changes the ranking path.
> - **Rejection tests:** check the plan against `docs/TESTING.md` and `docs/REJECTION_TESTS_PLAN.md`.
>
> Write your report to `docs/query-clauses-review/pass-4-build-verify.md`.

## Pass 5: Performance

Effort: `high`.

> Read the "Shared instructions" section of `docs/query-clauses-review/PROMPTS.md`, and only that section, then follow it.
>
> Your group in the design's Review Criteria is **Performance (time and space)**.
>
> Measure rather than estimate. Use temporary `scratch_<topic>_test.go` benchmarks against the real code, and delete them when you're done. Follow the project's performance practice: one measured step at a time, with no concurrency.
>
> - Measure today's starting `/compare` query to confirm or correct the 1.2 s baseline, and break it down at least into enumeration, fitting, and placement.
> - Count the table's rows with every seatpost and every slot open, to check the "about 15 million" figure.
> - Measure the per-row cost of a full `Build.Place` and of computing every figure, and from them estimate the cost of the design's worst cases. Estimate memory for the query with no grouping and no limit, where every row survives.
> - Check where part filters and cutoffs run relative to geometry in the current code, and whether the design's claimed order is achievable.
> - Check the "about 5×" claim, or say exactly what prototype would be needed to check it.
>
> Then answer the group's questions. Propose budgets for `/compare`, `/bike`, and the CLI worst case, labeled as proposals for Matt to accept or change. Say which query, if any, a boundary should reject on cost grounds, and whether that rejection would itself be a hidden preference.
>
> Label every number as measured (with the command or test that produced it) or estimated (with the arithmetic).
>
> Write your report to `docs/query-clauses-review/pass-5-performance.md`.

## Pass 6: Open review without the checklist

Effort: `high`. Don't give this session any other part of this file.

> You are reviewing a design before any code is written for it. The design is the core of the query model the next two phases build on, so a structural mistake here is the most expensive kind to undo. Be critical, and don't pad the report with praise.
>
> Read `docs/QUERY_CLAUSES_DESIGN.md` up to, but not including, its "Review Criteria" heading. Don't read that section or anything after it, and don't open anything under `docs/query-clauses-review/`. Someone else is working through a checklist; your job is to find what a checklist would miss. Also read `docs/DESIGN.md` (the Goal) and `docs/TAKE_FROM_V2.md`, and read code wherever the design makes a claim about it.
>
> All requirements from AGENTS.md, DESIGN.md, and other design files are open for re-evaluation. If a finding would relax or change one, say so and name the rule.
>
> Ask:
> - Is this the right design for the Goal, or would a different shape (simpler, or differently general) serve it better?
> - What does the design assume without saying?
> - Where will the first real use surprise its author?
> - What will be hardest to change in a year?
>
> For each finding, give a one-line claim; severity (**high**: a structural mistake later phases would build on; **medium**: a real defect cheap to fix now and expensive later; **low**); confidence (**Confirmed**, shown with code or a counterexample, or **Plausible**); the evidence; and the smallest design change that fixes it. Order the findings most severe first, and lead with a three-to-five line plain-English summary.
>
> Don't edit the design or any tracked file. To check a claim with the real code, write a temporary `scratch_<topic>_test.go` in the package that owns the data and delete it when you're done.
>
> Write your report to `docs/query-clauses-review/pass-6-open.md`, using bullets rather than tables.

## Pass 7: Synthesis

Effort: `high`. Run after passes 1 to 6 have all written their reports.

> Six reviewers have reviewed `docs/QUERY_CLAUSES_DESIGN.md`. Their reports are `docs/query-clauses-review/pass-1-semantics.md` through `pass-6-open.md`. Pass 6 reviewed without the Review Criteria checklist on purpose. Read all six reports, the design, and `docs/DESIGN.md`. Read code only to settle a dispute between reports.
>
> Fail closed: if any of the six reports is missing or empty, stop and say which one.
>
> Produce one report for Matt. You decide nothing and edit nothing but your report; Matt decides.
>
> - **Summary:** start with a short plain-English verdict. Is the design ready for slice 1, ready after named changes, or in need of a rethink? Name the two or three findings that drive the verdict.
> - **Merge** duplicate findings across reports, keeping the strongest evidence and the highest confidence any reviewer established. Note which passes raised each one.
> - **Conflicts:** where reports disagree, or where one pass's fix would break another's concern (simplicity against expressiveness is the likeliest), state both sides and their evidence and recommend one. Don't paper over the disagreement.
> - **Checkbox roll-up:** list every Review Criteria checkbox still answered "no" or "unclear", with the pass that answered it.
> - **Rule changes:** list every finding that would relax or change an AGENTS.md, DESIGN.md, or other design-file rule, since the design's review rule requires each to be called out and planned explicitly.
> - **Ranked actions:** split the merged findings into design changes to make before slice 1 (Confirmed high or medium); new Open Questions for Matt; and nits and Plausible findings to list but not act on.
> - **Goal drift:** flag any recommended change that stops serving the Goal in `docs/DESIGN.md`, in one line each.
>
> Use bullets rather than tables. Write the report to `docs/query-clauses-review/synthesis.md`.
