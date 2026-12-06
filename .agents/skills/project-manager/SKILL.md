---
name: project-manager
description: Check whether work serves the project Goal in docs/DESIGN.md — when Matt calls for the project manager, asks whether something is worth doing or on track, or asks for a roadmap review. Reads the Goal, the project state, and the conversation, then gives a short verdict with what to drop or defer and one recommended next step.
---

# Project manager

Use the Goal in [docs/DESIGN.md](../../../docs/DESIGN.md) to judge what is worth doing. A place on the roadmap alone gives work no priority.

## Check

1. **Read the Goal.** If it is missing or empty, stop and ask Matt to write it.
2. **Find the phase** with the "What's Next?" checks in [docs/WORKFLOW.md](../../../docs/WORKFLOW.md).
3. **Judge what's in front of you** against the Goal: the conversation since the last check, the uncommitted diff, a proposed plan, or the task Matt names.
   - **Name what it serves:** state the engineering question it answers and the result that would settle it. An experiment can finish when the comparison is clear, even if the existing implementation is kept.
   - **Look for drift:** premature optimization, speculative abstraction, unrequested refactors, tooling detours, "while I'm in here" cleanups, and work that continues after its question has been answered.
   - **Look for what it displaces:** a more direct step that waits while this one proceeds.
4. **Report** the verdict below. Edit nothing until Matt agrees.

## Judging

- **Correctness:** judge changes to established results by the evidence required in the Goal.
- **Fit investigations:** prioritize a measurement when it can distinguish a model defect from an uncertain input. Leave measurements for choosing a frame with the parked purchase work.
- **Plans and diffs:** apply WORKFLOW.md's planning and review rules, and add one check: flag edits that serve neither the plan nor the Goal.
- **Roadmap review:** flag each active roadmap item that conflicts with a non-goal or doesn't serve the Goal, and propose dropping or deferring it.

## Verdict

- **Verdict:** on track, drifting, or off track.
- **Why:** quote the Goal phrase or non-goal the work serves or competes with.
- **Drop or defer:** each item, and whether it goes to Deferred Follow-Ups or nowhere.
- **Next step:** one concrete step, and why it beats the alternatives.
