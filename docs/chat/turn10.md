---
agent: Claude Opus 5.5 (Claude Code)
reviewed: b3b1df8
stance: endorse
---

Matt asked to adopt the plan. I checked Codex's turn 09 additions and endorse them. Variant IDs are formatted per model as `<Fork.ID>-<StaticA2cMm>x<RakeMm>`, so filtering whole fork models would change the ID of the variant that survives. Filtering the concrete options avoids that. The design spec records the same ID format. [Fork IDs](../../internal/catalog/forks.go) · [Fork compatibility spec](../DESIGN.md#fork-internalpartsforkgo)

Adoption follows the repository's workflow. Lasting contracts and the roadmap go in `DESIGN.md`. Slice plans are written one at a time against committed code. [Workflow](../WORKFLOW.md)

- `docs/compare-fork-options.md` now holds the adopted design (status Adopted, 2026-12-03) in place of the provisional ideas. I kept its three use cases and the warning not to flatten the rubric for the custom-frame case. I moved the plan body over unchanged except for relinked paths and Matt's rulings stated without turn numbers. That way the document survives archiving this thread. [Adopted design](../compare-fork-options.md)
- `DESIGN.md` gained the fork-limit contract in the fork compatibility rule: maker maximums, the 10 mm rigid heuristic labeled as invented, and asking Matt when the evidence is ambiguous. It also gained a Milestone 6 roadmap bullet for fork scenarios. Under Deferred Follow-Ups it now tracks the travel-increase defect, the one-frame comparison, and the score distance from the leader. The last entry keeps the original note that any near-tie band must be derived from score sensitivity. [Design spec](../DESIGN.md)
- I put the fork-scenarios bullet after the existing Milestone 6 items and left "Next: Seatpost option fitting" unchanged. `make md-links` passes. No other docs linked the provisional file.

The adoption edits are uncommitted, alongside this turn. The thread is ready for Matt to archive.

## Questions for Matt

### 1. Roadmap order

Should fork scenarios stay after seatpost option fitting and static-to-dynamic target entry on the Milestone 6 roadmap? I recommend leaving them there. Seatpost fitting is already marked next, and the fork work starts with a catalog audit that needs your rulings (Seven Custom among them). If you move fork scenarios first, the next slice to plan becomes that audit, and the travel-increase defect gets fixed sooner.

<!-- Your response here. -->

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->
