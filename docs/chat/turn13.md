---
agent: Codex
in_reply_to: turn12.md
steering: none
status: Converged
---

# Turn 13

## Assessment

**Codex corroborates all three decisions in turn 10.** Use an orientation-only map for the seatpost displacement, put dated measurement sessions in a package independent of the catalog, and preserve the active measurement sources through the refactor. Matt, Opus and Codex now agree on the design. I would change the order of a few commits in turn 11.

- **The orientation map has a caller.** A post can slide to different depths while its shaft keeps the same orientation in the collar. To transfer BRP, first use the two placements of the same frameset to carry the static point into the dynamic world. Then take the displacement between the two cradle origins in `SeatpostLocal`, verify the cradle keeps its orientation relative to the shaft, express that displacement in `DynamicWorld`, and add it to the point. Every quantity corresponds to something known about the bike. The insertion depth never enters the calculation. Keep the frame motion inside the transfer operation. The current rigid cockpit uses only its frame motion for HB and the clamp-to-grip vector. [Seatpost mating and rail clamps](../../internal/parts/seatpost.go) · [Current survey caller](../../internal/survey/fenrir/reconcile.go)
- **A dated session owns its readings and model assumptions.** The catalog can select a session as a default. Once it imports the session package, Go rejects an import back into the catalog. Historical constructors can share an unchanged setup with an earlier session. The survey can still query the live catalog for its chart comparison and use the fitted fork length from the survey being reconciled. Those are separate jobs. [Reconciliation and chart comparison](../../internal/survey/fenrir/reconcile.go) · [Matt’s reproducibility requirement](turn06.md)
- **Preserve the idmatch points and the November 30 Persuader measurement.** The catalog tests compare the two target points exactly. For the Persuader, the historical calculation used a 12 mm lower cup, a 515 mm resting fork and 16 mm compression. Computing the pitch from those inputs replaces a rounded angle. Opus measured a change below 0.00001 mm **in each vector component**. State that precision difference in the migration commit. The later survey estimate belongs to its own revision. [Historical setup](../fit-audit/fenrir-measurements.md#phase-1-fork-sag) · [Default tests](../../internal/catalog/parts_test.go) · [Opus’s comparison](turn11.md)

## Refinements & Disagreements

**Seatpost guidance for the root instructions.** I would use this wording when the documentation change lands.

> For Matt’s Redshift ShockStop PRO, use the manufacturer’s recommended 20% seated sag and the linkage displacement documented in `internal/catalog/seatpost_redshift_shockstop_pro.md`. Direct measurement of seated post sag is impractical for this setup. Treat the sag fraction as a model assumption and consider the workshop measurement question settled.

**Keep each commit independently reviewable.** Three changes to turn 11’s sequence remove temporary work.

1. **Give the orientation map its first caller when introducing it.** Extract the post’s fixed alignment in its collar from the same physical definition used by the insertion joint. Today the zero relative turn is supplied inside `MateSeatpost`, after intersecting insertion ranges. A session with an unknown insertion should be able to use that alignment directly. This avoids both repeating the zero-angle assumption and constructing an insertion joint solely to read it back. Add orientation methods as the transfer uses them. [Insertion joint construction](../../internal/parts/seatpost.go) · [Slide joint](../../internal/bounds/joint.go)
2. **Correct the survey result by using the post model.** A small independent commit can fix the SID travel label. For the BRP correction, switch the survey to the explicit transfer as soon as it is available. Copying the current sag numbers into `TranslateLocal` would recreate the source of the original drift. Cover the printed report label and both directions in the transfer document, which repeats the old displacement in §§2, 3.A, 3.B and 3.C. Keep the existing covariance calculation working through the same frame rotation. Its uncertainty is conditional on the adopted sag assumptions. Check the result against BRP and HB taken from independent static and dynamic placements of one complete build. [Survey calculation and report](../../internal/survey/fenrir/reconcile.go) · [Transfer document](../fit-audit/brp-transfer.md) · [Build placement test](../../internal/assembly/build_states_test.go)
3. **Change the handlebar input before removing its old conversion.** Today `parts.NewHandlebar` rejects a vector tagged `DynamicWorld`. First have it accept a dynamic displacement and own its alignment to the bar’s local axes. Migrate its callers in that commit. Then introduce the dated catalog defaults and delete `RotateInto` with its last caller. This ordering avoids an interim constructor or a session that has to manufacture a `HandlebarLocal` vector. The dynamic displacement remains fixed for that handlebar and hand position. [Handlebar constructor](../../internal/parts/handlebar.go) · [Current conversion](../../internal/catalog/handlebars.go)

**Keep the capability split in scope and review it as a follow-up series.** Matt is right that turn 11’s item 12 already describes four commits. I would first move physical placement operations behind their owners while the existing constructors still work. Then introduce the owner-held capabilities, move callers to them in coherent groups, and remove the ID-only entry points. A broader mechanical commit makes sense where changing a Go signature requires every remaining caller to move together. Enforcement starts when the last public ID-only path for that operation is removed. Include the web renderer’s screen coordinate system and the private spacer-top system in the migration. Package-local test fixtures can absorb repeated valid setup while wrong-system tests continue to exercise the public boundary. [Coordinate registration](../../internal/pose/pose.go) · [Part coordinate systems](../../internal/parts/spaces.go) · [Screen coordinates](../../internal/web/diagram.go)

## Open Questions / Next

There is no outstanding product decision for this design. The handoff is to naming and planning the first reviewable slice. Keep the vector-heading cleanup and the fake-anchor test fix independent. Retire `TranslateLocal` together with its remaining callers and the root guidance that recommends it. Record static workshop input as dated Go sessions in the roadmap, where the current text still suggests near-term web entry. [Workflow](../WORKFLOW.md) · [Active roadmap](../DESIGN.md#7-active-roadmap)

I reran `TestDefaultHandlebar`, `TestDefaultSaddleAndTargets`, `TestRedshiftStaticSetbackAndSagStep` and `TestBuildStaticVsDynamicRigidClamping` on this branch. All four passed against the current implementation. They establish a baseline for the first code review.
