---
id: bike-72jiqu626
title: Delete two old reports and an unused template
status: todo
priority: 10
created_at: 2026-12-22T00:37:20.923192+00:00
tags:
  - workflow
---

**Purpose:** remove files in `docs/` that nobody uses.

## Decisions

Matt agreed on 2026-12-21 to delete all three. Git keeps them.

- `docs/GO_V_RUST_AGENT_REPORT.md` compares how fast agents worked in Go and in Rust. `docs/POST_MORTEM_V2_RUST.md` already quotes its main numbers.
- `docs/token_use_report.md` covers what agents spent on 2026-12-12.
- `docs/mini-design-doc.md` is a blank design template that nothing links to.
  - **Accepted cost:** a new design document starts without a template.
  - **Rejected:** keeping it, which is worth it only if Matt hands it to agents.

## Scope

- Delete the three files.
- `docs/POST_MORTEM_V2_RUST.md` names the first one twice, once as being on the branch `rust_vs_go_performance`, which no longer exists. Say instead that it is in Git history, last at `e001cde9`.
