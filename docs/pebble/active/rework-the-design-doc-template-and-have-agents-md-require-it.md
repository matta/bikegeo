---
id: bike-vppghpru76
title: Rework the design doc template and have AGENTS.md require it
status: in_progress
priority: 10
created_at: 2026-12-22T03:55:23.287673+00:00
modified_at: 2026-12-22T13:20:29.091285+00:00
needs:
  - bike-bugumpul4p
tags:
  - workflow
---

**Purpose:** give a design one format and one home, so that agents stop making up their own. `bike-bugumpul4p` holds the reasons and what was rejected.

## Decisions

Matt approved these on 2026-12-21, and the template's contents only as a first version: "I approve the initial contents but am not convinced yet."

- **A design is a Pebble task** tagged `design`, and its body follows `docs/design_doc_template.md`. It stays open until everything that builds it is closed.
- **The template is renamed** from `docs/mini-design-doc.md`, so that its name says what it is. Matt asked for this on 2026-12-22. No new skill, and no `docs/templates/` folder.
- **`AGENTS.md` only links to the template.** What a design contains, and when to write one, is said in the template.
- **Closing a design doesn't include checking for work that started before approval.** Matt cut that step on 2026-12-22, and `bike-bugumpul4p` says why.

## Scope

**Policy change,** in its own commit.

In `AGENTS.md`:

- Add one rule, roughly: "Write a design as a Pebble task tagged `design`, following docs/design_doc_template.md."
- Stop sending active plans to `docs/`. Lasting design rationale that spans packages still goes there. The plans already in `docs/` stay where they are.

In the template, starting from [Design Docs at Google](https://www.industrialempathy.com/posts/design-docs-at-google/), which the template was distilled from:

- **Say when to write one, at the top:** when the right design isn't obvious, and Matt and the agents need to agree before starting. A document that would only say "this is how we'll build it", with no trade-offs, isn't needed.
- **Say how a design task runs:**
  - File no task that builds the design before Matt approves it. If some must be filed earlier, add a task tagged `approval` that each of them needs, and close it when Matt approves the design.
  - On approval, record it with its date under `## Decisions`, file the first building tasks with `pebble add --blocks <design>`, and leave the design `in_progress`. The design needs those tasks, and they never need the design.
  - When they are all closed, move lasting rules to the code or the specification, check the whole, and mark the design `done`.
- **Add:**
  - an "Intent" section, for what Matt wants and why. It is separate from "Context & Scope", which holds objective background.
  - the smallest change that would fix the problem, as an alternative that every design considers
  - a prompt to mention any prototype. The article calls "I tried it out and it works" one of the best arguments for a design.
- **Add advice:**
  - Put the most effort into trade-offs. The template asks for only one or two sentences on each alternative, in what the article calls one of the most important sections.
  - Split a design that gets too long.
  - Update the design while the work is being built.
- **Replace security, privacy, and observability** with bikegeo's own concerns: which pinned results change, which query keys or file formats get locked in, and how we'll know that the answers are right. Claude drew this list from the project's rules, not from a problem that happened, so it deserves the most doubt.
- **Remove "Status" and "Last Updated".** Pebble tracks both.

Don't name Matt in the template or in the new rule, as `bike-yguz3ugnpn` decides. This task names him only to say who decides.

Keep the other headings, and keep it short: it is a template, not a copy of the article.

## Checklist

- [x] Change the template and `AGENTS.md`
- [x] `make md-links` and `make pre-commit` pass
- [ ] Matt reviews the template carefully, and it is changed to match. This is the last step: until Matt has done it, leave this task `in_progress`, and don't treat the contents as settled.

## Current state

The first version is on the branch `design-doc-template`, waiting for the review that ends the checklist.
