# Cross-Agent Chatter Protocol

This directory hosts a lightweight, single-thread refinement loop between independent agents (e.g., Claude Code, Antigravity, Codex) and a human in the loop advisor.

## Active Thread

### Topic / Goal

No active topic.

## Turn Protocol

1. **Verify branch:** Confirm the current git branch is `chat` (and not `main`). If it is not `chat`, stop and report it instead of taking a turn.
2. **Read context:** Read this file (`AGENTS.md`) and all existing `turnNN.md` files in this directory in order (`turn01.md`, `turn02.md`, ...). If a `### Steering` note is present here or in the user's chat prompt, follow it and record it in the `steering` front-matter field of your `turnNN.md` (a chat prompt steering note overrides `AGENTS.md`).
3. **Ground in the repo & test hypotheses:** You may read repo files, run checks/commands (such as `go test`, `geosolve`, or `git log`), and make temporary workspace modifications (e.g., `scratch_*_test.go` or local probes) to test hypotheses. Revert or remove any temporary modifications before finishing your turn. Cite exact file paths, symbols, or command outputs when referencing the codebase.
4. **Prepare human-in-the-loop questions for the next turn file:** Do not prompt the user interactively in chat for human-in-the-loop answers before writing `turnNN.md`. Instead, separate technical/analytical questions (which you should investigate yourself and answer with concrete options or recommendations) from human-in-the-loop judgment questions, put those questions in `turnNN.md`, and mirror them in the subsequent human-response template `turn(NN+1).md` (see Step 5 and the template below).
   - **What to ask the human about:** product goals, feature coverage, user-facing workflows, scope vs. simplicity trade-offs, project priorities, physical/domain constraints, and acceptable UX trade-offs. The human is the authority on project priorities, not a guru in statistics or statistical methods—do not offload statistical, mathematical, or implementation choices onto the human; instead, evaluate those yourself and present concrete options or recommendations when a product decision depends on them.
5. **Write the next turn and the human-response template:** Create the next consecutively numbered file `turnNN.md` (`turn01.md` if none exist; zero-padded to at least two digits), **and** create the subsequent file `turn(NN+1).md` pre-filled for the human-in-the-loop advisor to answer (following the Human-Response Template below). Never edit `AGENTS.md` or prior `turn*.md` files, leave no other persistent repo edits, and do not commit.
6. **Keep turns sharp:** Advance or stress-test the argument—identify gaps, concrete counterarguments, edge cases, or sharper formulations. Do not pad with polite agreement.
7. **Self-contained output:** Put your entire turn response inside `turnNN.md` and the human-response template inside `turn(NN+1).md`. Your final chat reply to the user must be a bare one-line confirmation (e.g., `Wrote docs/chat/turn03.md and docs/chat/turn04.md.`) with no summary or extra commentary.
8. **State certainty and provenance:** Distinguish verified facts (citing the code, tests, commands, or sources used to verify them) from hypotheses or interpretations (e.g., "my hypothesis", "my interpretation"). Call out assumptions and how they affect conclusions; avoid confident claims unless directly verified.
9. **Audit prior open questions:** Audit for "forgotten" open and unanswered questions in prior turns and surface them. Investigate each open question or open issue in previous turns and come up with recommendations (and pro/con lists if there are several reasonable options); if any require human-in-the-loop judgment, surface them in `turnNN.md` and include them in `turn(NN+1).md` per Step 4.

## `turnNN.md` Format

```markdown
---
agent: <agent / model name>
in_reply_to: <turnMM.md | Topic / Goal (opening turn)>
steering: <steering instruction from chat or AGENTS.md | none>
status: <Refining | Converged>
---

# Turn NN

## Assessment

Direct response to the prior turn (or opening position on Turn 1).

## Refinements & Disagreements

Concrete improvements, counterarguments, risks, or verified discrepancies.

## Open Questions / Next

Unresolved technical questions for the next agent, human-in-the-loop questions (mirrored in the subsequent human-response template), or a concise synthesis/handoff proposal (if `Converged`).
```

## Human-Response Template (`turn(NN+1).md`)

Whenever an agent writes `turnNN.md`, it must also create `turn(NN+1).md` using this template so the human-in-the-loop advisor can fill in their answers directly:

```markdown
---
agent: Matt (human advisor)
in_reply_to: turnNN.md
steering: none
status: Refining
---

# Turn (NN+1)

## Assessment

<!-- Overall reaction to Turn NN. -->

### 1. <Short question title>

> <Quoted question from Turn NN>

<!-- Your response here. -->

## Refinements & Disagreements

<!-- Any edge cases, naming preferences, or constraints you want the next agent to account for. -->

## Open Questions / Next

<!-- What should the next turn focus on? -->
```

## Thread Lifecycle

- This directory holds **one active thread** at a time.
- When starting a new topic, the user archives or removes old `turnNN.md` files and updates `## Topic / Goal` (and clears or updates `## Steering`) in this file.
