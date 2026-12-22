---
id: bike-yguz3ugnpn
title: Say who decides without naming Matt in the rules
status: done
created_at: 2026-12-22T04:10:30.456865+00:00
modified_at: 2026-12-22T13:41:23.835261+00:00
resolved_at: 2026-12-22T13:41:23.835260+00:00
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

Made by Matt on 2026-12-22:

- **Prefer to say what agents must or must not do,** as in "Don't land until asked" rather than "Only the maintainer can land". Most readers of these rules are agents, so this is usually natural.
- **Say "the maintainer" where that is clearer.** The term is fine. Avoiding it is a preference for where that reads naturally, never a reason for stilted or awkward wording.
- **Avoid stark terms** such as "the operator".
- **A record of a decision should name who made it,** a person or an agent. This strengthens "Records may" above, and is a rule of its own in `AGENTS.md`, not part of how to word a rule.
- **The Goal in `docs/DESIGN.md` keeps "The maintainer chooses what to explore",** and the facts there about Matt's fit keep the name.

Settled by Claude:

- **Rules about fit don't need "the rider" as a stand-in.** "Read it before asking about rider fit" reads naturally.
- **`docs/chat/AGENTS.md` uses "the maintainer" most,** because it describes what the person does between turns. Its `awaiting Matt` mark is now `awaiting an answer`.
- **`decide-pebbles` looks for "a similar heading"** instead of `**For Matt to think about:**`, which only finished tasks still use.

## Scope

- **Policy change** in wording only. No rule may change its meaning.
- Reword the documents listed above, and any rule that names Matt by then.
- Reword "him", "he", and "his" along with the name.
- Say in `docs/UPDATING_AGENTS.md`, under "Writing it", how to word a rule without naming a person.

## How to verify

`git grep -nw Matt -- '*AGENTS.md' .agents docs/TESTING.md docs/UPDATING_AGENTS.md docs/design_doc_template.md ':!v2'` finds only records and facts.
