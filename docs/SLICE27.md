# Slice 27: Saddle-to-cockpit coupling

Status: Implemented 2026-12-01; awaiting Matt's acceptance
Implementer: Medium (mid-tier): Sonnet sub-agent, reviewed and amended by Opus in the same session
Review: done in session. The coupling is one vector addition, but it moves many pinned scores.

## Implementation handoff

- **Who and when:** Claude Sonnet 5.5 implemented it and Claude Opus 5.5 reviewed it, 2026-12-01.
- **Commits:** none yet. The work is uncommitted on `seated-class-sag-travel110`, on top of Slice 26, which is also still awaiting acceptance. This slice was started at Matt's request although the planning gate would normally wait for Slice 26.
- **Deviations:**
  - The `/bike` submitted-build score also uses coupling, against that build's own placed BRP. The formula is defined on each scored build's `BRP_dynamic`, so one rule covers every build.
  - Review addition: the `/bike` Cockpit Fitting panel now also shows "Target for fitted saddle" and the fitted cockpit's remaining miss from it. Before this, the target the fitted stem and spacers aimed at was never shown.
  - The stale "11-attribute score breakdown" labels now say 10.
- **Verification:** `make pre-commit` passes. Committed tests cover the new behavior:
  - `TestCoupledHandGrip` and `TestFittingGripMissUsesCoupledTarget` in assembly.
  - `TestFitBuildsMovesGripTargetWithInsertionLimitedSaddle` in scoring. The reference ranking oracle applies the coupling with its own arithmetic.
  - `TestBikeWorkbenchSaysGripTargetMovedWithSaddle` in web.

  A CLI run with an insertion-limited BRP target put the fitted grip exactly on the coupled target.
- **Open issues:**
  - Every pinned value that changed belongs to a build whose saddle misses its BRP target. Builds that reach the target are unchanged.
  - Default Fenrir fits now aim the hands 19.5 mm farther forward (the rail limit, idmatch target) to 56 mm farther forward (fixture setups). Many Fenrir rows end at the longest stem, 120 mm at −30°, with grip score 0. The cause is the large BRP miss of the mixed-state idmatch target, which coupling exposes. Static-to-dynamic target entry should remove it.

## Goal

Make the hand target follow the saddle. When an insertion stop or rail limit keeps the saddle off its BRP target, every cockpit fit and grip score aims at `coupledHbTarget = BRP_dynamic + (HB_target − BRP_target)`.

## Spec

- [DESIGN.md §5](DESIGN.md#explicit-2-dof-affine-solver-internalassembly): the "Saddle-to-cockpit coupling" bullet and the HandGrip Fit Oval bullet.
- [brp-transfer.md §3A step 4](fit-audit/brp-transfer.md).

## Design

- `assembly.FitTarget.CoupledHandGrip(placedBrp)` is the only implementation of the rule. It returns the entered HandGrip when there is no BRP target.
- `Fitting.Target` and the URLs keep the entered targets. The coupled target is derived from the placement wherever it's needed, with no new stored state. `Fitting.GripMiss`, `ScoredBuild.Target`, the grip oval, and the diagram all use the coupled target.

## Out of scope

- The HB and SIT renames. The code keeps `HandGrip` until the terminology slice.
- Static-to-dynamic target entry.
