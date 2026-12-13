---
name: review-simplification
description: Perform a simplification and test-hygiene review of passing code—identifying accidental complexity, dead surfaces, speculative abstractions, and brittle or tautological tests while preserving contracts and validation guards. Use when asked for a simplification or test-hygiene review, or when reviewing passing changes for accidental complexity, dead code, and brittle or tautological tests.
---

# Simplification & Test Hygiene Review

This skill is **additive**: do not narrow your review to the lenses below or omit simplification, idiomaticity, or test-quality improvements you would normally catch (except avenues excluded by project rules). Perform a thorough simplification and test-hygiene review of the change using your full judgment—finding opportunities to reduce accidental complexity in production code, tests, and comments while strictly preserving public contracts, invariants, and domain validation guards.

Review the target the user specifies; if unspecified, review all changes relative to the base branch—committed, staged, unstaged, and untracked—or `HEAD` when there are none, and state what you reviewed. When reviewing changes authored in the current conversation (or when asked for an independent pass), delegate to a subagent without conversation history, passing the target, user constraints, and path to this skill; if this session is already fresh, review inline. Do not modify or stage tracked files, and leave no untracked or temporary files behind when finished; report findings only unless the user asks you to apply fixes.

Beyond your normal codebase exploration, inspect project coding and testing guidelines and run any available dead-code or unused-symbol checks, focusing findings on code touched or stranded by the change.

## Additional lenses

- **Stranded surfaces & migration remnants:** identify unreachable or unreferenced exports, orphaned branches, unused test helpers, and temporary shims or characterization pins whose migration has landed.
- **Speculative & defensive bloat:** collapse premature abstractions, pass-through wrappers, reinvented standard-library or codebase primitives, and defensive guards or tests for synthetic floating-point extremes outside realistic domain scale—without widening illegal domain states or weakening input validation.
- **Independent test expectations:** flag tautological tests whose expected values were pasted from running the code under test or computed by restating the production formula rather than derived from an independent source or invariant.
- **Test decoupling & assertion scope:** flag tests coupled to unrelated global defaults, internal implementation structure, or arbitrary tolerances chosen merely to pass rather than matching domain precision.
- **Signal-only comments & docs:** trim comments that restate what code or tests already express, carry transient process artifacts, or have drifted out of date with behavior.

## Verify before reporting

Verify against callers, interfaces, and tests that each proposed deletion or simplification preserves behavior, error contracts, and module boundaries. When a finding violates a documented project or testing rule, cite the rule file and offending `file:line`.

## Report

Order findings by leverage:

- `file:line` — one-sentence statement of what to delete, collapse, rewrite, or decouple.
- **Impact:** concrete complexity, maintenance, performance, or test-brittleness cost removed (and, for flawed tests, what to assert instead).
- **Severity:** high, medium, or nit (note `pre-existing` if not introduced by the change).

Close with any open trade-offs, or state explicitly that the change and its tests are already minimal.
