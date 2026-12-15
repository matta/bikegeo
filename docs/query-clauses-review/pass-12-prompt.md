Review a design document before implementation starts. Work in the bikegeo repository at commit ccbe08a3 or later. You have no prior context, and that is intentional.

THE GOAL
docs/QUERY_CLAUSES_DESIGN.md redesigns how queries filter, order, group, and limit bicycle setups. Find the problems that would cause wrong results, force a later redesign, or leave an implementer guessing. Its "Order of work" starts with slices 0, 1, and 2, so those must be ready to build.

READING ORDER
1. AGENTS.md, then the Goal in docs/DESIGN.md.
2. docs/QUERY_CLAUSES_DESIGN.md, in full.
3. The code it describes: internal/fit, internal/compare, internal/query, internal/document, internal/web, internal/layering, and data/start_*.toml.
4. Write down your findings.
5. Only then read docs/query-clauses-review/HANDOFF.md, which records decisions already made and earlier findings. Drop findings it already answers. If you still think a recorded decision is wrong, keep the finding, name the decision, and give evidence the record doesn't consider. Don't reopen decisions on taste.

Don't read the pass-*.md or synthesis.md files in that folder unless HANDOFF.md points you to one for a specific finding.

QUESTIONS TO ANSWER
1. Meaning: is the result defined for every combination of filter, order, grouping, per-group limit, and overall limit, including missing values, tied rows, empty lists, and a limit of 0? Work small examples by hand, including the document's own worked example. Where it claims to follow SQL, does it?
2. Engine: is the rule for dropping rows early correct? Try to construct a query where it returns a wrong answer, including one with tied rows.
3. Tests: could the engine and the brute-force test share a mistake and both pass? Could the brute-force test reject a correct answer? Would the slice 0 snapshots catch a changed order?
4. Order of work: can each slice be built, tested, and committed using only what earlier slices provide? Does anything get deleted while something still uses it? Does each slice's list of visible changes match what the code would actually do?
5. Facts: do the claims about today's code, data counts, and behavior hold? Check the ones the plan depends on.
6. Consistency: does any part of the document contradict another part, AGENTS.md, or docs/DESIGN.md without saying so?
7. Simplicity: is anything here unnecessary for the Goal, or is there a materially simpler design with the same results?

RULES
- Don't change the design, the code, or any existing file, and don't commit. v2/ is a read-only reference.
- To check behavior, write a temporary Go test named scratch_<topic>_test.go in the package that owns the data, and delete it when done. Never restate physical formulas in a separate script.
- Follow the floating-point threat model in AGENTS.md: don't report extreme magnitudes or sub-micrometer drift.
- Names in the document are provisional. Don't review naming.
- Say how you know each thing: measured, read in code, or reasoned. Don't present a guess as a finding.

OUTPUT
Write the report to docs/query-clauses-review/pass-12-fresh-review.md, in plain English, with bullets and no Markdown tables. Include:
- A verdict first: ready for slice 0, ready after named fixes, or not ready.
- Findings, most serious first. For each: severity (high, medium, low), the section or file:line, what is wrong, a concrete example of the failure, your evidence, and the smallest fix.
- Choices that only Matt can make, separate from defects.
- What you checked and found sound, briefly, and what you did not check.

A short report with a few well-supported findings is better than a long one. If you find nothing serious, say so.
