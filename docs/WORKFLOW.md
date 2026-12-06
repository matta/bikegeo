# bikegeo: Rolling-Wave Workflow

Plan just in time, one slice ahead, against committed code. Code and tests are the specification; Markdown holds direction, active plans, and provenance. When prose disagrees with a test or doc comment, fix the code or delete the prose; never keep both and reconcile them by hand. Provenance records are data: check them against their sources instead.

## Documents

- **[DESIGN.md](DESIGN.md):** the project goal, scope, and the Active Roadmap. Physical laws and package contracts live in the doc comments and tests of the code that owns them.
- **Slice plan:** `docs/SLICE<n>.md`, or the active stage of a multi-stage `docs/implementation_plan.md`. It exists only while its work is active.
- **[docs/chat](chat/AGENTS.md):** cross-agent threads for hard design questions. An adopted outcome moves into code, a plan, or the roadmap, and the thread is archived.
- **[Fit audit overview](fit-audit/README.md):** audit stage status and the work it blocks.
- **No standing notes:** don't add status logs, changelogs, or design notes nobody asked for. Delete a note once tests cover what it describes.

## Decisions

- **No permanent decision numbers:** number open questions `1, 2, 3` within one conversation only. Record a settled choice where it takes effect: in code, its doc comments, or tests.
- **Triage a question before escalating it:**
  - **Cross-slice fork** (physical model, scoring philosophy, package rules, removing a surface): ask Matt now.
  - **Slice-local choice:** defer until that slice is planned, then ask Matt briefly.
  - **Obvious mechanic:** choose the clean default consistent with existing invariants, and note a non-obvious default in one line of the plan so Matt can veto it.

## Planning a Slice

- **Gate:** don't plan a new slice while any `SLICE*.md` exists, whatever its status, even when asked for a new plan. Report its `Status:` line and follow "What's Next?" instead.
- **Settle choices first:** before writing the plan, ask Matt the genuine slice-local choices.
- **Split** a slice (`24` into `24a`, `24b`) when it mixes two risk areas, needs more than about four commits, or has an intermediate state worth testing on its own. Split when the slice reaches planning, not earlier.
- **Header lines** under the title:
  - `Status: Planned <YYYY-MM-DD>`
  - `Implementer: Low | Medium | High — <why>`, by difficulty: mechanical refactors and data entry are Low, specified multi-file work is Medium, and geometry, scoring, or tricky invariants are High.
  - `Review: required | optional — <why>`. Geometry or physics math, scoring logic, and package-boundary changes require review.
- **Contents:** goal, the laws it relies on (by the code that states them), key design and API decisions, a rough commit split, high-level test cases including negative cases, and what is out of scope.
- **Not in a plan:** dry runs, shell recipes, exhaustive caller lists, diff-stat counts, or pre-measured readouts. The exception is an independent math probe when a physical formula or scoring math changes, so expected values don't come from the code under test.
- **Small slices** (one commit, at most three files) get a sparse plan, and the planner may offer to implement them directly.

## Implementing and Accepting

- **Atomic commits:** keep each commit single-purpose and green under `make pre-commit`.
- **Escalate design forks:** if implementation hits a design choice the plan doesn't cover, stop, set `Status: Blocked <date> on <question>`, and ask for a High-tier model.
- **Finish:** in the last implementation commit (or uncommitted beside partial work), set `Status:` to `Implemented <date>; awaiting review` (review required), `Implemented <date>; awaiting Matt's acceptance` (review optional), `Partly implemented <date>; stopped after <step>`, or `Blocked <date> on <question>`. Add a short `## Implementation handoff` under the header: model and date, commits, deviations with reasons (or none), verification (`make pre-commit`, a live check if the UI changed, and for each new check what was broken and the failure it produced), and open issues.
- **Leave the roadmap alone:** don't edit the `DESIGN.md` Active Roadmap during implementation.
- **Accept:** after Matt accepts, one cleanup commit updates the `DESIGN.md` roadmap if it changed, deletes the plan, and fixes links to it. A multi-stage `implementation_plan.md` does this in its final stage, including the fit audit overview's roadmap and links.

## What's Next?

Inspect `git status`, `docs/SLICE*.md` and `docs/implementation_plan.md` (their `Status:`, `Implementer:`, and `Review:` lines), the [fit audit overview](fit-audit/README.md), and the `DESIGN.md` Active Roadmap. Take the first state that applies, state the phase, recommend a tier, and don't edit files or investigate future slices until asked to act:

- **Plan blocked** (checked first, even with uncommitted work): resolve the question with Matt, High tier.
- **Uncommitted work:** finish it, pass `make pre-commit`, and commit before starting anything new, at the plan's `Implementer:` tier.
- **Plan planned or partly implemented:** implement it at its `Implementer:` tier.
- **Implemented, review required and not done:** diff-only review, High tier.
- **Implemented, review optional or done:** Matt accepts, then any model makes the cleanup commit.
- **No plan, and the fit audit names an active stage or physical check:** follow that stage, High tier, with Matt for measurements on the bike ([fenrir-measurements.md](fit-audit/fenrir-measurements.md)). Record audit progress only in `docs/fit-audit/`.
- **No plan, next roadmap item has an unresolved cross-slice fork:** resolve it with Matt, High tier.
- **No plan, next roadmap item is clear:** plan the next slice, High tier.
- **No plan or active roadmap item:** recommend one question that serves the Goal and say what would answer it. Leave selection to Matt.

Direction, planning, audit stages, review, and unblocking use a High-tier model with high reasoning effort where configurable.

## Review

- **Diff-only judgment:** read the diff against the plan, the doc comments it touches, and `AGENTS.md`. Spend attention on what checks can't catch: geometry and physics math, edge cases, NaN safety, invariants, interface shape, and test quality.
- **Trust reported verification:** don't re-run builds or tests unless proving a specific finding or the handoff reports a skipped check.
- **Prose the diff contradicts:** when a change alters behavior, a doc comment, README, or doc still describing the old behavior is a finding. So is a new count or list of current types, files, or commands in prose: it goes stale.
- **A new check's failure evidence:** a new test, lint rule, or `Makefile` check needs the handoff or commit message to say what was broken and how the check failed. Missing evidence, or a failure of the wrong kind (a build error instead of a test failure), is a finding. Don't rerun the experiment.
- **Rule edits:** in `AGENTS.md`, `WORKFLOW.md`, `TESTING.md`, or a skill, an added rule that an existing rule, check, or the code already covers is a finding, and so is a removed statement the commit message doesn't account for.
- **Record findings:** append them under the plan's `## Implementation handoff` without rewriting the implementer's record, and say whether the slice is ready for acceptance.
- **Match rigor to the file:** full rigor for code and tests. For docs, report only contradictions between active rules, broken provenance (such as an illustrative value labeled as measured), and broken links or workflow routing.
- **No nits:** skip stylistic preferences. Practical git-hygiene catches, such as a newly linked untracked file, are still welcome.
- **Floating-point drift:** ULP-level differences are meaningless at millimeter and 0.1° scale. Compare floats with tolerances in tests, and don't contort code to avoid drift or treat a JSON last-digit change as a behavior change. NaN, Inf, cancellation, and drift that crosses a fit or bound tolerance still count.
- **Competent reader:** don't flag a doc omission that the compiler or committed code makes obvious.
- **Senior-engineer bar:** report a finding only if a senior engineer would ask for the change. Never invent contrived misuse to justify one.
