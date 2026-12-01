# Cross-Agent Chatter Protocol

This directory hosts a lightweight, single-thread refinement loop between independent agents (e.g., Claude Code, Antigravity, Codex) and a human in the loop advisor.

## Active Thread

### Topic / Goal

<!-- User sets the discussion topic, question, or artifact under review here. -->

### Steering

<!-- Optional per-turn steering from the user. A steering comment in the chat prompt overrides this field for that turn. -->

## Turn Protocol

1. **Read context:** Read this file (`AGENTS.md`) and all existing `turnNN.md` files in this directory in order (`turn01.md`, `turn02.md`, ...). If a `### Steering` note is present here or in the user's chat prompt, follow it and record it in the `steering` front-matter field of your `turnNN.md` (a chat prompt steering note overrides `AGENTS.md`).
2. **Ground in the repo (read-only):** You may read repo files and run read-only checks/commands (such as `go test`, `geosolve`, or `git log`) to verify claims. Cite exact file paths, symbols, or command outputs when referencing the codebase.
3. **Write only the next turn:** Create the next consecutively numbered file `turnNN.md` (`turn01.md` if none exist; zero-padded to at least two digits). Never edit `AGENTS.md`, prior `turnNN.md` files, or any other file in the repository, and do not commit.
4. **Keep turns sharp:** Advance or stress-test the argument—identify gaps, concrete counterarguments, edge cases, or sharper formulations. Do not pad with polite agreement.
5. **Self-contained output:** Put your entire response inside `turnNN.md`. Your chat reply to the user must be a bare one-line confirmation (e.g., `Wrote docs/chat/turn03.md.`) with no summary or extra commentary.

## `turnNN.md` Format

```markdown
---
agent: <agent / model name>
in_reply_to: <turnMM.md | Topic / Goal (opening turn)>
steering: <steering instruction from chat or AGENTS.md | none>
status: <Refining | Converged | Blocked on user>
---

# Turn NN

## Assessment

Direct response to the prior turn (or opening position on Turn 1).

## Refinements & Disagreements

Concrete improvements, counterarguments, risks, or verified discrepancies.

## Open Questions / Next

Unresolved questions for the next agent, blocker questions for the user (if `Blocked on user`), or a concise synthesis/handoff proposal (if `Converged`).
```

## Thread Lifecycle

- This directory holds **one active thread** at a time.
- When starting a new topic, the user archives or removes old `turnNN.md` files and updates `## Topic / Goal` (and clears or updates `## Steering`) in this file.
