---
id: bike-bugumpul4p
title: Decide how designs are written and where they live
status: done
priority: 10
created_at: 2026-12-22T03:23:43.480339+00:00
modified_at: 2026-12-22T03:55:35.818527+00:00
resolved_at: 2026-12-22T03:55:35.818524+00:00
tags:
  - workflow
---

**Purpose:** settle what happens when Matt says "let's write a design doc exploring X", and with it what becomes of `docs/mini-design-doc.md`.

## Decisions

Made by Matt on 2026-12-21. `bike-vppghpru76` builds them.

- **Write a design doc when the right design isn't obvious, and others need to agree before starting.** Here the others are Matt and the agents.
  - **Why:** it is a tool to agree on a direction, and it gives context about what is intended and planned. Matt has also found that many ideas turn out to be bad once they are written out.
- **A design is a Pebble task** tagged `design`. Once it is done, the closed task remains as history.
  - **Accepted cost:** a very long design may be awkward to read as a task. Pebble's repository keeps its old designs this way, the longest about 7,400 words, but they were finished before they became tasks.
  - **Rejected:** a `docs/design/` folder, which needs its own rules for status and cleanup, and still needs a task to track each design. Leaving designs in `docs/`, where finished ones pile up.
- **A design needs the tasks that build it, and is `done` only when they are all closed.** They never need the design.
  - **Drafting:** the design has no building tasks yet, so `pebble next` can offer it as work.
  - **Approved:** the design records Matt's approval and its date under `## Decisions`. The same commit files the first building tasks with `pebble add --blocks <design>`, and the design stays `in_progress`.
  - **Building:** the design is updated as the work goes on. Later parts can stay a checklist in its body until they are clear enough to file.
  - **All parts closed:** `pebble next` offers the design again. Lasting rules then move to the code or the specification, the whole is checked, and the design is marked `done`.
  - **Why:** `needs` is Pebble's only link between tasks, and its specification has a parent need its children. The last step also prompts the cleanup that past designs never got.
  - **Accepted cost:** by default only a line in the design shows that it is approved, so no building task may be filed before then. A building task that also needs its design makes a cycle, which `pebble check` reports. Other work that waits for a design should need the one part it waits for.
  - **Rejected:** `done` on approval, with the building tasks needing the design. In a trial, nothing brought the design back once they were finished, and they lost its priority. `pebble archive` could also move the design away while it is being built. Also rejected: one task for the document and another for the building, which splits the plan from its progress.
- **To file building tasks before approval, add an approval task** tagged `approval`, such as "Matt approves design X", with an almost empty body. Each building task needs it, and the design needs the building tasks as usual. Matt closes it by approving the design. In a trial, the building tasks stayed blocked until then, and `pebble check` found no problem.
  - **Why only then:** for most designs, filing nothing before approval is enough, and an approval task would be one more file that does nothing.
  - **It also measures the gap.** Matt is bothered that Pebble has no approval of its own. `pebble list --all --tag approval` shows each time the simple rule wasn't enough. After about three, consider building approval into Pebble, with those as the examples.
  - **What it misses:** an agent that files or starts a building task too early without one. Git history can show it later, from each building task's `created_at` and the commit that recorded the approval. Matt decided on 2026-12-22 that closing a design doesn't include checking for it, because the check would prevent nothing and cost effort each time.
  - **Rejected for now:** a script or a `make check` rule, because no design has run this way yet.
- **Keep the template, `docs/mini-design-doc.md`, and have `AGENTS.md` link to it.** A design task must follow it.
  - **Why:** the rule is then always in view, including to a reviewer, and any agent harness can follow it. Matt doesn't yet trust skills to be portable and transparent. Writing a design is rare, so `AGENTS.md` says no more than that.
  - **Accepted cost:** one step of indirection. `AGENTS.md` already links to `docs/TESTING.md` and `docs/RIDER_FIT.md` in the same way.
  - **Rejected:** a `design` skill, whether it holds the template or points to it. Claude claimed that a skill would prompt better than the template, and had no evidence for it. Also a rule in `AGENTS.md` that replaces the template, and no guidance at all.
- **Rework the template,** because it kept the headings of [Design Docs at Google](https://www.industrialempathy.com/posts/design-docs-at-google/) and lost most of its advice. `bike-vppghpru76` lists the changes. Matt approved them as a first version, isn't convinced yet, and will review the result carefully as that task's last step.

Settled by Claude:

- **The template keeps its path.** Matt later had it renamed to `docs/design_doc_template.md`. A `docs/templates/` folder would hold one file.
- **No trial on phase 6b is planned.** Claude had proposed one. The next design that is needed will test the format.

## Problem

The repository has no defined way to handle a design. Each agent makes up its own steps, structure, location, and file name, and nothing says what becomes of the document once the work lands.

A task and a design differ in what they are for. A task is a unit of work with a status and an end. A design is a set of connected decisions that several pieces of work must agree on.

## Matt's first thoughts

Said on 2026-12-21, before deciding:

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
