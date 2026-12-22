---
id: bike-bugumpul4p
title: Decide how designs are written and where they live
status: todo
priority: 10
created_at: 2026-12-22T03:23:43.480339+00:00
tags:
  - workflow
---

**Purpose:** settle what happens when Matt says "let's write a design doc exploring X", and with it what becomes of `docs/mini-design-doc.md`.

**Nothing here is approved.** Matt likes the direction, and on 2026-12-21 put off deciding. Everything under "Claude's proposal" is Claude's, down to the names. Don't build any of it, or treat any of it as settled, until Matt has decided.

## Problem

The repository has no defined way to handle a design. Each agent makes up its own steps, structure, location, and file name, and nothing says what becomes of the document once the work lands.

A task and a design differ in what they are for. A task is a unit of work with a status and an end. A design is a set of connected decisions that several pieces of work must agree on.

## Matt's view so far

Said on 2026-12-21, as thoughts and not as decisions:

- A design document is for a bigger task that needs more detailed planning. Its headings prompt the writer to work through issues that might be overlooked.
- Plan mode or a "grill me" interview may already do this job in AI harnesses.
- Codifying the structure, location, naming, and treatment of designs could have small benefits, such as blanket rules for the files in one folder, or for tasks with a `design` tag.
- Don't over-engineer the process.

## Findings

From Git history and Matt's Claude Code, Codex, and Antigravity sessions. Matt asked for a mini design doc by name four times, all on 2026-12-13 and 14:

- **`docs/FIT_TARGETS_DESIGN.md`:** the draft drew several decisions out of Matt. It listed eight alternatives but not the one that won, keeping Cartesian targets and fixing the solver. The approved polar targets (`5b626c50`) were reversed about four hours later (`ee47632f`).
- **`docs/QUERY_TEST_CONSTRUCTION_DESIGN.md`:** the best case. Working through its open questions with Matt overturned one of the draft's own proposals.
- **`docs/QUERY_DOCUMENTS_DESIGN.md`:** mostly a record of questions that Matt had already answered in conversation. Writing it raised one more.
- **`docs/QUERY_CLAUSES_DESIGN.md`:** also mostly a record. Matt had to ask for its "Intent" section, which the template lacks.

What follows from them:

- **The documents were useful** while work was being designed and built. "Open Questions", "Alternatives Considered", and the conversation with Matt did the most.
- **The trouble came afterwards.** Four documents for finished work are still in `docs/`, and `QUERY_CLAUSES_DESIGN.md` grew to about 19,000 words as plan, progress log, list of open questions, and specification in one.
- **Headings alone do little for an agent,** which can fill any of them with something plausible. This is Claude's judgment, not a measurement.

## Claude's proposal

- **A short `design` skill replaces the template.** An agent reads the code, interviews Matt, writes the design, and stops for approval. The skill asks for:
  - the intent, in Matt's words
  - non-goals
  - alternatives, always including the smallest change that would fix the problem
  - open questions
- **A design is a Pebble task tagged `design`.** The tasks that build it need it, so it has a status, links, and an end without new rules.
- **A settled design is marked `done`.** As the work lands, lasting rules move to the code or the specification, and the closed task remains as history.
- **Try it on phase 6b,** which needs its own design.
- **Delete `docs/mini-design-doc.md`** once the skill exists.

**Main risk:** a design for a whole phase may be awkward as a task. Nothing in bikegeo has tested that. If it is, the design could move to `docs/` and the skill could stay.

**Left out on purpose:** numbered designs, templates by size, review stages, and status values beyond Pebble's own. Nothing in the history shows a problem that they would have prevented.

## Open questions

All are for Matt:

- Is a defined workflow for designs worth having at all? Plan mode or an interview may be enough.
- If it is, should it be a skill, a template, or rules for a kind of file?
- Should a design live in a Pebble task or in a folder such as `docs/design/`? A folder needs its own rules for status and cleanup, and `AGENTS.md` notes that instructions in subdirectories don't load in every harness. It also sends cross-package design rationale and active plans to `docs/` today, so choosing tasks changes that rule.
- What should happen to `docs/mini-design-doc.md`: delete it, keep it, or keep it with an "Intent" section?

## Scope

- Ask Matt the open questions, and record the answers here.
- Then update `bike-72jiqu626` to match, and file a task for anything Matt wants built. A new skill or a change to `AGENTS.md` is a policy change.
