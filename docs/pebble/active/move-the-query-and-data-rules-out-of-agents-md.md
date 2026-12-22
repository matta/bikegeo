---
id: bike-nyi1o9dte
title: Move the query and data rules out of AGENTS.md
status: canceled
priority: 10
created_at: 2026-12-22T00:37:20.932530+00:00
modified_at: 2026-12-22T01:07:49.192590+00:00
resolved_at: 2026-12-22T01:07:49.192588+00:00
tags:
  - workflow
---

**Purpose:** shorten `AGENTS.md`, which every session loads in full, by moving "Data Encoding" and "Queries and Readouts" to a document that agents read only when they work on those.

## Decisions

Canceled by Matt on 2026-12-21, on Claude's recommendation. The two sections stay in `AGENTS.md`.

- **Why:** nearly every task coming up (slices 3 to 8 of the query language, the web UI, and phases 6b and 7) works on queries or data, so agents would have to read the rules anyway. Many of them are bans, which have to be in context when an agent is about to break one.
- **Accepted cost:** sessions on other work load 721 words they don't need, out of 3,943.
- **Rejected:** moving both, because an agent could skip the document. Moving only "Queries and Readouts" into `docs/query_design_principles.md`, which saves 446 words.
