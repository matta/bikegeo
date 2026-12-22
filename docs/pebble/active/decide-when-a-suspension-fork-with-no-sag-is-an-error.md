---
id: bike-zx6ii1mefu
title: Decide when a suspension fork with no sag is an error
status: done
created_at: 2026-12-22T04:29:26.683959+00:00
modified_at: 2026-12-22T17:30:15.484180+00:00
resolved_at: 2026-12-22T17:30:15.484177+00:00
---

**Purpose:** fix which `compare` queries fail because a suspension fork has no sag, before slice 3 (`bike-6hlwer5fqc`) builds the check.

This task only decides. "Naming a fork, and its sag" in `docs/QUERY_CLAUSES_DESIGN.md` has the rule to change, and slice 3 builds it.

## Problem

A query states sag by a condition, so it can leave a suspension fork without one. That fork is skipped if the filter rules it out anyway. Otherwise the query fails with an error naming the fork, because dropping the fork silently would hide a missing result.

The design said that a fork is skipped only when "the facts known before computing any figure" already make the filter false. That let the engine's order of work decide which queries fail. For example, take the filter `spacers_mm > 40`, when no fork allows more than 30 mm. An engine that checks the spacer stack first skips every fork and returns no rows. One that checks it later fails for the missing sag.

## Decisions

**Every suspension fork needs a sag, whatever the filter says.** Matt decided on 2026-12-22, on Claude's recommendation. The reasons:

- **It can be relaxed later.** If the rule proves annoying or confusing in practice, excusing some forks changes the answer of no query that works. Matt asked for this reason to be recorded.
- **The rule is one sentence.** It doesn't mention the filter, so it can't depend on the order an engine works in.
- **The error is easy to fix.** A sag never selects a fork, so the filter has to name the wanted fork anyway. An item with no `on` then covers every fork.

`docs/QUERY_CLAUSES_DESIGN.md` has the rule under "Naming a fork, and its sag", and the rejected choices under "Alternatives Considered". Claude settled these while writing it up:

- **The rule is about `compare`.** A `bike` query names its one fork, so only that fork needs a sag, as today.
- **The sample query under "Clause shapes" gained an entry,** because it gave no sag for the 100 mm and 130 mm forks.
- **The note that a column not known yet isn't a missing one** moved to "First engine", because only the early check on part facts needs it now.

## Evidence

Claude built the runner-up in a scratch copy on 2026-12-22: an error only if the filter could keep the fork, judged by the fork's own columns. Relaxing the rule would start from this.

- **Size:** about 20 lines in `internal/condition` to tell "unknown" from "missing", plus tests and the code that asks about each fork.
- **Reach:** a filter on rigid forks needed no sags, and one on a single SID needed one. A filter on `frame.id`, `status`, or `spacers_mm` still needed a sag for all 12 suspension forks.
