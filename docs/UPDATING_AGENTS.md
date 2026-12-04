# Updating AGENTS.md and Other Rule Documents

How to add, change, move, or delete a rule in `AGENTS.md`, [WORKFLOW.md](WORKFLOW.md), [TESTING.md](TESTING.md), or a skill under `.agents/skills/`. [WORKFLOW.md](WORKFLOW.md)'s "code wins over prose" decides conflicts between these documents and the code.

## Before adding a rule

- **Prefer a check:** turn a repeated mistake into a linter rule, `Makefile` check, or test rather than a sentence. A check belongs in `make check`, runs fast and locally, and passes or fails deterministically.
- **Apply an existing rule:** if a rule, check, or the code already implies the new one, follow it and add nothing.
- **Generalize:** when no rule covers the case, write the general form and fold in any narrower rule it replaces.

## Where a statement belongs

- **`AGENTS.md`:** rules every session needs, their reasons, and definitions the code can't carry. A ban belongs here, because it must be in context when an agent is about to break it.
- **A skill:** the procedure for a task an agent can recognize by name, such as adding a frame. `AGENTS.md` points to it in one line.
- **A package doc comment:** a design decision about one package.
- **A source record:** facts and their provenance.
- **Nowhere:** lists of current types, files, commands, or counts. The code shows them, and prose copies go stale.

## Writing it

- **One directive per bullet.**
- **Directives, not education:** readers know Go.
- **Generic general rules:** keep project names and jargon out of rules that apply to any Go code.
- **Don't restate checks:** name what a check can't enforce, not what it does.

## Trimming

- **Judge each statement:** ask what failure it prevents and whether that failure has happened. Delete it if neither is clear.
- **Delete what's covered:** a statement another rule, a check, or the code already carries goes.
- **Lose nothing useful:** before deleting a statement that carries a fact or reason found nowhere else, move it to where it belongs.
- **Account for every removed statement:** the commit message marks each one kept, moved (and where), or deleted (and why).
