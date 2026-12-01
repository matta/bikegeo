# Seatpost insertion as a workshop warning

Status: Reviewed 2026-12-01; awaiting Matt's acceptance
Implementer: Medium (Sol) — coordinated scoring and presentation changes with settled fit rules.
Review: required — ranking and the score breakdown must agree across surfaces.

## Implementation handoff

- GPT-6.2 Sol, 2026-12-01.
- Commit: this implementation commit, “Warn about seatpost insertion near its limits”.
- Deviations: None.
- Verification: `go vet ./...`, `go test ./...`, and `make pre-commit` passed. Local HTTP checks verified the comparison breakdown and both selected and fitted inspector warnings, including the inclusive threshold and a setting just outside it.

Independent review of `ec7cddc` found no outstanding issues. Direct scoring and ranked fitting use the same active weights. Regression tests exercise equally fitting builds with different insertion margins and a build whose physical insertion stop causes a signed saddle miss. Both web views derive their warnings from the relevant placement, and CLI JSON retains the insertion setting and bounds. The screen-reader captions flagged during review were corrected in the implementation commit.

## Scope

Pull this item from [Milestone 6](DESIGN.md#milestone-6-staticdynamic-model--rider-fit-updates) ahead of further Fenrir measurements. A legal insertion with little adjustment left calls for a workshop check. A physical stop matters to fit when it prevents the saddle from reaching its target.

- Remove insertion as a score attribute throughout scoring, normalization, optimized ranking and the displayed breakdown. Keep the actual insertion bounds, fitted setting and signed BRP misses.
- On the comparison and bike inspector, warn when the fitted or selected insertion is within 30 mm of either limit (inclusive), even for an exact saddle fit. Give the remaining margin and which limit it refers to, with the roughly ±5 mm uncertainty of the limits. Use existing placement bounds. Rail proximity and other Milestone 6 work are separate.
- Verify that builds differing only in spare insertion travel have equal scoring and ranking treatment, and that an unreachable saddle target still incurs its BRP miss. Cover both ends of the range, the warning threshold, and a legal setting outside it. Exercise the normal web and CLI results.

Deliver the scoring and warning changes together in one implementation commit, including tests and the verification handoff.
