# Cross-Agent Chatter Protocol

This directory hosts a lightweight, single-thread refinement loop between independent agents (e.g., Claude Code, Antigravity, Codex) and a human in the loop advisor.

## Active Thread

The active thread's topic, goal, and any `## Steering` note live in [`TOPIC.md`](TOPIC.md). The thread's iterating final product lives in [`OUTCOME.md`](OUTCOME.md). This file holds only the protocol and should rarely change.

## Turn Protocol

1. **Verify branch:** Confirm the current git branch is `chat` (and not `main`). If it is not `chat`, stop and report it instead of taking a turn.
2. **Commit pending chat changes:** Before initiating work on the turn, check `git status -- docs/chat`. If there are any uncommitted changes in `docs/chat/`, stage and commit only `docs/chat/` with a sensible plain-language commit message (for example, briefly describing the prior turn and human responses in preparation for your turn).
3. **Read context:** Read this file (`AGENTS.md`), `TOPIC.md`, `OUTCOME.md` (if it exists yet), and all existing `turnNN.md` files in this directory in order (`turn01.md`, `turn02.md`, ...). If a `## Steering` note is present in `TOPIC.md` or in the user's chat prompt, follow it and record it in the `steering` front-matter field of your `turnNN.md` (a chat prompt steering note overrides `TOPIC.md`).
4. **Ground in the repo & test hypotheses:** You may read repo files, run checks/commands (such as `go test`, `geosolve`, or `git log`), and make temporary workspace modifications (e.g., `scratch_*_test.go` or local probes) to test hypotheses. Revert or remove any temporary modifications before finishing your turn. Cite exact file paths, symbols, or command outputs when referencing the codebase.
5. **Put human-in-the-loop questions at the end of your turn file:** Do not prompt the user interactively in chat for human-in-the-loop answers. Instead, separate technical/analytical questions (which you should investigate yourself and answer with concrete options or recommendations) from human-in-the-loop judgment questions, and put the latter in the `## Questions for the Human in the Loop` section that ends `turnNN.md` (see the format below). Each question gets its own `###` heading followed by a `<!-- Your response here. -->` prompt. The human answers in place, in that same file; do not create a separate response file.
   - **What to ask the human about:** product goals, feature coverage, user-facing workflows, scope vs. simplicity trade-offs, project priorities, physical/domain constraints, and acceptable UX trade-offs. The human is the authority on project priorities, not a guru in statistics or statistical methods—do not offload statistical, mathematical, or implementation choices onto the human; instead, evaluate those yourself and present concrete options or recommendations when a product decision depends on them.
6. **Update the final product and write the next turn:**
   - Create or update [`OUTCOME.md`](OUTCOME.md) in place so it holds the current, self-contained final product (incorporating resolved decisions, corrections, and agreed-upon changes from the thread).
   - Create the next consecutively numbered file `turnNN.md` (`turn01.md` if none exist; zero-padded to at least two digits). Keep `turnNN.md` focused on the turn's delta—assessment, disagreements, and open questions—rather than duplicating or summarizing the contents of `OUTCOME.md`.
   - Never edit `AGENTS.md`, `TOPIC.md`, or prior `turn*.md` files (the human's in-place answers are theirs to write), leave no other persistent repo edits, and do not commit your new `turnNN.md` or `OUTCOME.md` updates.
7. **Keep turns sharp:** Advance or stress-test the argument—identify gaps, concrete counterarguments, edge cases, or sharper formulations. Do not pad with polite agreement or restate `OUTCOME.md`.
8. **Self-contained output:** Put the final product in `OUTCOME.md` and your turn commentary/questions in `turnNN.md`. Your final chat reply to the user must be a bare one-line confirmation (e.g., `Updated docs/chat/OUTCOME.md and wrote docs/chat/turn03.md.`) with no summary or extra commentary.
9. **State certainty and provenance:** Distinguish verified facts (citing the code, tests, commands, or sources used to verify them) from hypotheses or interpretations (e.g., "my hypothesis", "my interpretation"). Call out assumptions and how they affect conclusions; avoid confident claims unless directly verified.
10. **Audit prior open questions:** Audit for "forgotten" open and unanswered questions in prior turns, including human-in-the-loop questions whose `<!-- Your response here. -->` prompt was left unanswered, and surface them. Investigate each open question or open issue in previous turns and come up with recommendations (and pro/con lists if there are several reasonable options); if any require human-in-the-loop judgment, ask them again in your own turn's `## Questions for the Human in the Loop` section per Step 5.

## `turnNN.md` Format

```markdown
---
agent: <agent / model name>
in_reply_to: <turnMM.md | TOPIC.md (opening turn)>
steering: <steering instruction from chat or TOPIC.md | none>
status: <Refining | Converged>
---

# Turn NN

## Assessment

Direct response to the prior turn and the human's in-place answers (or opening position on Turn 1), noting briefly what changed in `OUTCOME.md` without duplicating it.

## Refinements & Disagreements

Concrete improvements, counterarguments, risks, or verified discrepancies.

## Open Questions / Next

Unresolved technical questions for the next agent (or `None.` if `Converged` and `OUTCOME.md` is ready).

## Questions for the Human in the Loop

### 1. <Short question title>

<The question, self-contained: enough context that it can be answered without rereading the turn.>

<!-- Your response here. -->

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->
```

If there are no human-in-the-loop questions, keep the section with only `### General feedback`.

## Human Responses

The human answers by replacing each `<!-- Your response here. -->` prompt in the latest `turnNN.md` and then invokes the next agent. The next agent treats those answers as the human's reply to that turn and writes `turn(NN+1).md`.

## Thread Lifecycle

- This directory holds **one active thread** at a time.
- When starting a new topic, the user archives or removes old `turnNN.md` files and `OUTCOME.md`, and rewrites `TOPIC.md` (its `## Goal`, and any `## Steering` note). `AGENTS.md` stays unchanged.
