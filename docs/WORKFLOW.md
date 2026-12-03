# bikegeo: Rolling-Wave Workflow

Plan just in time, one slice ahead, against committed code. Code and tests are the specification; Markdown holds direction, active plans, and provenance.

## Documents

- **[DESIGN.md](DESIGN.md):** cross-cutting physical laws and the Active Roadmap. Edit it in place, in present tense, only when a law or roadmap item changes. Git history holds superseded designs.
- **Slice plan:** `docs/SLICE<n>.md`, or the active stage of a multi-stage `docs/implementation_plan.md`. It exists only while its work is active.
- **[docs/chat](chat/AGENTS.md):** cross-agent threads for hard design questions. An adopted outcome moves into code, a plan, or `DESIGN.md`, and the thread is archived.
- **[Fit audit overview](fit-audit/README.md):** audit stage status and the work it blocks.

## Decisions

- **No permanent decision numbers:** number open questions `1, 2, 3` within one conversation only. Record a settled choice where it takes effect: code, tests, or the owning section of `DESIGN.md`.
- **Triage a question before escalating it:**
  - **Cross-slice fork** (physical model, scoring philosophy, package rules, removing a surface): ask Matt now.
  - **Slice-local choice:** defer until that slice is planned, then ask Matt briefly.
  - **Obvious mechanic:** choose the clean default consistent with existing invariants, and note a non-obvious default in one line of the plan so Matt can veto it.

## Planning a Slice

- **Gate:** don't plan a new slice while any `SLICE*.md` exists. Report its `Status:` line instead.
- **Split** a slice (`24` into `24a`, `24b`) when it mixes two risk areas, needs more than about four commits, or has an intermediate state worth testing on its own. Split when the slice reaches planning, not earlier.
- **Header lines** under the title:
  - `Status: Planned <YYYY-MM-DD>`
  - `Implementer: Low | Medium | High — <why>`, by difficulty: mechanical refactors and data entry are Low, specified multi-file work is Medium, and geometry, scoring, or tricky invariants are High.
  - `Review: required | optional — <why>`. Geometry or physics math, scoring logic, and package-boundary changes require review.
- **Contents:** goal, relevant `DESIGN.md` laws, key design and API decisions, a rough commit split, high-level test cases including negative cases, and what is out of scope.
- **Not in a plan:** dry runs, shell recipes, exhaustive caller lists, diff-stat counts, or pre-measured readouts. The exception is an independent math probe when a physical formula or scoring math changes, so expected values don't come from the code under test.
- **Small slices** (one commit, at most three files) get a sparse plan, and the planner may offer to implement them directly.

## Implementing and Accepting

- **Escalate design forks:** if implementation hits a design choice the plan doesn't cover, stop, set `Status: Blocked <date> on <question>`, and ask for a High-tier model.
- **Finish:** in the last implementation commit, set `Status:` to implemented (awaiting review or acceptance), partly implemented, or blocked, and add a short handoff: commits, deviations with reasons, verification, and open issues.
- **Accept:** after Matt accepts, one cleanup commit updates `DESIGN.md` if a law or the roadmap changed and deletes the plan. A multi-stage `implementation_plan.md` does this in its final stage.

## What's Next?

Check these in order, state the current phase, and recommend a tier:

- `git status` for uncommitted work.
- `docs/SLICE*.md` and `docs/implementation_plan.md` for an active plan and its `Status:`, `Implementer:`, and `Review:` lines. A blocked plan comes first.
- The [fit audit overview](fit-audit/README.md) for an audit stage or physical check that blocks planning.
- The `DESIGN.md` Active Roadmap for the next slice to plan.

Direction, planning, audit stages, review, and unblocking use a High-tier model.

## Review

- **Diff-only judgment:** read the diff against the plan, `DESIGN.md` laws, and `AGENTS.md`. Spend attention on what checks can't catch: geometry and physics math, edge cases, NaN safety, invariants, interface shape, and test quality.
- **Trust reported verification:** don't re-run builds or tests unless proving a specific finding or the handoff reports a skipped check.
- **Match rigor to the file:** full rigor for code and tests. For docs, report only contradictions between active rules, broken provenance, and broken links.
- **No nits:** skip stylistic preferences and ULP-level floating-point drift, which is meaningless at millimeter and 0.1° scale. NaN, Inf, cancellation, and drift that crosses a tolerance still count.
- **Senior-engineer bar:** report a finding only if a senior engineer would ask for the change. Never invent contrived misuse to justify one.
