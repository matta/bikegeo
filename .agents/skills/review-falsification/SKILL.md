---
name: review-falsification
description: Perform an adversarial falsification review of code changes—actively trying to disprove assumptions, invariants, and contracts with concrete evidence rather than reading charitably for intent. Use only when Matt explicitly asks for a falsification, hardening, or bug-hunting review.
disable-model-invocation: true
---

# Adversarial Falsification Review

Try to disprove the change's assumptions, contracts, and invariants with concrete evidence, rather than accepting guards or branches because their intent looks clear. The lenses below are this project's usual weak spots, not a limit. Do not excuse live defects because future work may refactor the code. Report the few findings most likely to be real defects, and stop when further probing is unlikely to turn up a high or medium one.

Review the target the user specifies; if unspecified, review all changes relative to the base branch—committed, staged, unstaged, and untracked—or `HEAD` when there are none, and state what you reviewed. A reviewer without the authoring conversation's history sees the change more clearly, so when the change is large or was written in a long session, you may delegate to a fresh subagent, passing the target, user constraints, and the path to this skill; otherwise review inline. Do not modify or stage tracked files, and leave no untracked or temporary files behind when finished; report findings only unless the user asks you to apply fixes.

Beyond your normal codebase exploration, inspect project rule or specification documents and real fixtures or source records whenever behavior depends on them. Where execution is available, test hypotheses empirically against the real code under test—cleaning up any temporary in-harness probes before finishing—rather than relying on static reading alone or testing a hand-copied re-implementation.

## Additional lenses

- **Realistic boundary & degenerate cases:** probe domain boundary states (zeros, stops, ties, empty intersections, collinear/parallel or tangent geometry, incompatible combinations) and plausible malformed or typoed external inputs. Never probe or report synthetic floating-point pathologies: `MaxFloat64`, subnormals, or astronomical finite magnitudes far outside real-world domain scale (even when validation checks only finiteness and sign); `-0.0` sign bits; `Nextafter` or sub-ULP rounding drift far below domain precision; or `NaN`/`±Inf` injected past input boundaries into internal helpers or struct literals.
- **Relational & metamorphic invariants:** test laws that must hold across related inputs or inverse operations, where single-input checks look fine.
- **Cross-stage assumption mismatches:** check handoffs where a producer's precision, normalization, clamping, or cardinality bounds disagree with what a downstream consumer assumes.
- **Removed guards & caller contracts:** verify that deleted or rewritten checks still preserve caller preconditions, error attribution, and invariants.
- **Test & oracle integrity:** verify that tests derive expectations independently rather than echoing the code under test, and that tests or oracles fail closed when expected cases are missing.
- **Cross-surface & snapshot fidelity:** confirm that different surfaces and updated golden artifacts agree on underlying semantics rather than accepting regenerated snapshots at face value.

## Verify before reporting

Verify each hypothesis against the codebase, upstream validation, and existing tests, dropping disproved candidates and any synthetic floating-point pathology excluded above or by project rules. Classify each surviving finding:

- **Confirmed:** reproduced against the real code or proved by an exact trace through reachable inputs.
- **Plausible:** trace holds up to an external condition you could not exercise locally; name that condition.

When a finding violates a documented project rule, cite the rule file and offending `file:line`.

## Report

Order findings by severity:

- `file:line` — one-sentence statement of the defect or test gap.
- **Witness:** concrete inputs, execution trace, or command demonstrating the failure (or what a missing guard/test must assert).
- **Severity:** high, medium, or nit (note `pre-existing` if not introduced by the change).
- **Status:** Confirmed or Plausible.

Close with open questions or assumptions, or state explicitly that nothing survived verification.
