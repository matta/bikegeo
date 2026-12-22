---
id: bike-yguz3ugnpn
title: Say who decides without naming Matt in the rules
status: todo
created_at: 2026-12-22T04:10:30.456865+00:00
tags:
  - workflow
---

**Purpose:** let a second maintainer join the project without the rules reading as if they had to be Matt.

## Problem

Rules name one person where they mean a role, such as "Land only when Matt asks" in `AGENTS.md`. At `4613dda9`, these rule documents use the name:

- `AGENTS.md`
- `docs/chat/AGENTS.md` and `docs/fit-audit/AGENTS.md`
- the skills `next-pebble`, `decide-pebbles`, `project-manager`, and `ingest-frame`, some of them in the description too

## Decisions

Made by Matt on 2026-12-21:

- **Rules don't name Matt.**
- **Records may:** decisions, approvals, and the like keep the name, because it says who decided.

## Open questions

- **What should a rule say instead?** Claude recommends naming nobody where that reads naturally ("Don't land without being asked"), and "the maintainer" elsewhere.
  - "The user" is the usual word in agent instructions, but here it could mean someone who uses bikegeo.
  - "The owner" could mean who owns a file or a task.
  - "The operator" sounds like someone running a machine.
- **What about rules that concern Matt's body and bikes?** "Read it before asking him about his fit" in `AGENTS.md` is about the rider, who needn't be the maintainer. Claude suggests "the rider" in such rules. `docs/RIDER_FIT.md` itself holds facts about Matt and can keep the name.
- **Do the facts in `docs/DESIGN.md` stay as they are?** It names Matt only when it describes his fit and its history, so Claude would leave it alone.

## Scope

- **Policy change** in wording only. No rule may change its meaning.
- Reword the documents listed above, and any rule that names Matt by then.
- Reword "him", "he", and "his" along with the name.
- Say in `docs/UPDATING_AGENTS.md`, under "Writing it", that a rule names a role and not a person.

## How to verify

`git grep -nw Matt -- '*AGENTS.md' .agents docs/TESTING.md docs/UPDATING_AGENTS.md docs/design_doc_template.md ':!v2'` finds only records and facts.
