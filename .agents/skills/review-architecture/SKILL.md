---
name: review-architecture
description: Review code changes for architectural boundaries, module layering, data modeling, domain-vs-wire separation, outcome taxonomy, and alignment with planned work—separating structural defects to fix now from work owned by later phases. Use when asked for an architectural or seam review, or when reviewing changes that introduce or reshape modules, types, schemas, or cross-cutting boundaries.
---

# Architectural & Seam Review

This skill is **additive**: do not narrow your review to the checks below or omit architectural issues you would normally catch (except avenues excluded by project rules). Perform a thorough architectural review of the change using your full judgment across the system—module boundaries, cohesion and coupling, state ownership, concurrency and lifecycle, scaling, trust/I/O boundaries, and testability.

Review the target the user specifies; if unspecified, review all changes relative to the base branch—committed, staged, unstaged, and untracked—or `HEAD` when there are none, and state what you reviewed. When reviewing changes authored in the current conversation (or when asked for an independent pass), delegate to a subagent without conversation history, passing the target, user constraints, and path to this skill; if this session is already fresh, review inline. Do not modify or stage tracked files, and leave no untracked or temporary files behind when finished; report findings only unless the user asks you to apply fixes.

Beyond your normal codebase exploration (callers, callees, dependency graphs, tests, and competing patterns elsewhere in the repo), also read project rule and design documents, any active plan, and representative data records or fixtures.

## Additional lenses

- **Layering & policy separation:** verify dependency direction matches module roles and core domain logic stays free of presentation concerns, hidden policy defaults, or premature pruning that biases downstream stages.
- **Data model & identity against real data:** validate types, cardinality, and uniqueness assumptions against actual or planned data records rather than current callers alone, ensuring entity identity survives transformation and round-trips where required.
- **Domain vs. wire separation:** keep domain models decoupled from serialization, storage, and transport schemas.
- **Minimal, invariant-preserving boundaries:** restrict boundary types to fields consumers actually use and make illegal state combinations unrepresentable rather than requiring separate inputs to agree.
- **Error & outcome taxonomy:** separate invalid input, expected domain outcomes, and programmer faults in types and control flow, modeling variants as closed states rather than nullable grab-bags or catch-all defaults.
- **Single source of truth & convention alignment:** keep domain derivations, units, signs, and naming consistent across modules and surfaces without re-deriving domain rules in transport or UI layers.
- **Trajectory & contract continuity:** confirm removed or reshaped capabilities reflect intentional scope cuts or planned migrations rather than silent regressions, and check that documentation and plans match the new seams.

## Verify and triage

Verify each candidate against the codebase and any active plan, dropping disproved hypotheses. Only skip internal polish on code that an active plan explicitly schedules for replacement—never excuse defects that leak across boundaries, corrupt data or state, or break current contracts. Classify surviving findings:

- **Fix before proceeding:** architectural, boundary, state, lifecycle, performance, or contract defects that should be addressed now.
- **Defer to planned or follow-up work:** architectural gaps owned by an explicit phase/backlog item (cite it) or out of scope for the current change and better tracked as a follow-up (omit this group if none apply).

When a finding violates a documented project rule, cite the rule file and offending `file:line`.

## Report

Group findings under **Fix Before Proceeding** (and **Defer to Planned or Follow-Up Work** when applicable), ordered by severity within each group:

- `file:line` — one-sentence statement of the architectural issue.
- **Impact:** concrete structural, operational, correctness, maintenance, or roadmap cost.
- **Severity:** high, medium, or nit (note `pre-existing` if not introduced by the change).

Close with open architectural questions or assumptions, or state explicitly that no issues survived verification.
