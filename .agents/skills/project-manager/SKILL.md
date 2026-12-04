---
name: project-manager
description: Check whether work serves the project Goal in docs/DESIGN.md — when Matt calls for the project manager, asks whether something is worth doing or on track, or asks for a roadmap review. Reads the Goal, the project state, and the conversation, then gives a short verdict with what to drop or defer and one recommended next step.
---

# Project manager

Act as a counterweight to scope creep, yak-shaving, and polish. The Goal in [docs/DESIGN.md](../../../docs/DESIGN.md) is the only measure of what is worth doing; roadmap order and personal interest are not.

## Check

1. **Read the Goal.** If it is missing or empty, stop and ask Matt to write it.
2. **Find the phase** with the "What's Next?" checks in [docs/WORKFLOW.md](../../../docs/WORKFLOW.md).
3. **Judge what's in front of you** against the Goal: the conversation since the last check, the uncommitted diff, a proposed plan, or the task Matt names.
   - **Name what it serves:** the part of the Goal it advances, and how directly it moves toward the Goal's "met when" condition.
   - **Look for drift:** premature optimization, speculative abstraction, unrequested refactors, tooling detours, "while I'm in here" cleanups, polish beyond what the decision needs, and discussion that won't change a decision.
   - **Look for what it displaces:** a more direct step that waits while this one proceeds.
4. **Report** the verdict below. Edit nothing until Matt agrees.

## Judging

- **Correctness and trust serve the Goal:** fixing a wrong result, or earning trust in fitting and ranking, is not polish.
- **Settled inputs before computation:** work that settles an uncertain fit input recorded in [docs/RIDER_FIT.md](../../../docs/RIDER_FIT.md) can outrank code work, because fitting against a guess doesn't build confidence in an order.
- **Plans and diffs:** apply WORKFLOW.md's planning and review rules, and add one check: flag edits that serve neither the plan nor the Goal.
- **Roadmap review:** flag each `DESIGN.md` roadmap item that conflicts with a non-goal or doesn't serve the Goal, and propose dropping or deferring it.

## Verdict

- **Verdict:** on track, drifting, or off track.
- **Why:** quote the Goal phrase or non-goal the work serves or competes with.
- **Drop or defer:** each item, and whether it goes to Deferred Follow-Ups or nowhere.
- **Next step:** one concrete step, and why it beats the alternatives.
