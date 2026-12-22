---
id: bike-72jiqu626
title: Delete two old reports and an unused template
status: todo
priority: 10
created_at: 2026-12-22T00:37:20.923192+00:00
modified_at: 2026-12-22T03:23:43.480344+00:00
needs:
  - bike-bugumpul4p
tags:
  - workflow
---

**Purpose:** remove files in `docs/` that nobody uses.

## Decisions

Matt agreed on 2026-12-21 to delete the two reports. Git keeps them.

- `docs/GO_V_RUST_AGENT_REPORT.md` compares how fast agents worked in Go and in Rust. `docs/POST_MORTEM_V2_RUST.md` already quotes its main numbers.
- `docs/token_use_report.md` covers what agents spent on 2026-12-12.

## Open questions

- **Should `docs/mini-design-doc.md` go too?** `bike-bugumpul4p` decides that, so this task waits for it.
  - Matt first agreed to delete it, when this task said it was worth keeping only if Matt hands it to agents. Matt had in fact done so four times, and reopened the question the same day.
  - Claude proposes to delete it as part of a new way to handle designs. Matt has approved none of that.

## Scope

- Delete the two reports.
- Do what `bike-bugumpul4p` decides about the template.
- `docs/POST_MORTEM_V2_RUST.md` names the first one twice, once as being on the branch `rust_vs_go_performance`, which no longer exists. Say instead that it is in Git history, last at `e001cde9`.
