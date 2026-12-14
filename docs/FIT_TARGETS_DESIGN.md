# Biomechanical Fit Targets Design

**Status:** Approved
**Last Updated:** 2026-12-13

## Context & Scope

This is phase 5 of [TAKE_FROM_V2.md](TAKE_FROM_V2.md) (section 2.2 gives the motivation). Today a fit target is two Cartesian points in DynamicWorld (`assembly.FitTarget{BRP, HandGrip *pose.Point}`, entered as `brp_x`/`brp_y` and `grip_x`/`grip_y`).

The rear is fitted by `RearCockpitDoF.FitToBRP` → `assembly.SolvePlanar2DoF`. When the target is outside the insertion-by-rail parallelogram, that solver clamps to the boundary point with the smallest `|ΔY|`, then the smallest `|ΔX|`. At a rail stop, that changes BRP height (the BB-to-BRP distance, i.e. leg extension). With tilted rails it can also run the saddle to a far rail stop.

Meanwhile `internal/compare` already computes exact reach at a fixed BRP height (`intersectBRPCircle` in [brp_reach.go](../internal/compare/brp_reach.go)), so `coverage` and `bike` disagree about where a limited saddle ends up.

Related hidden choices this phase removes:

- **Hand oval:** `fit.DefaultGripOval()` is called from six production sites.
- **Fork sag:** sag lives in fork catalog records (`seated_sag_pct`, the duplicate `sid_d1_*_sag15`/`_sag20` entries) and in `parts.ForkTravel.SeatedSagPct()`.
- **Rail pitch:** `/bike` fits every build at `LevelRailPitchDeg` whatever `rail_pitch` was submitted.
- **Bar orientation:** the handlebar is always mounted level (`parts.BarTurnForWorldHorizontal`).

## Goals

- A fit target is a BRP posture (BRP height and BRP angle) plus an explicit hand relation, `CoupledToBRP` or `FixedHands`.
  - The BRP angle follows the frame-chart seat tube angle convention: measured from horizontal on the forward side, so a larger angle is steeper, i.e. further forward.
  - No production fitting path takes a Cartesian BRP target.
- Rear fitting holds BRP height exactly whenever the target height is reachable. A test pins `|placed BRP − BB| = target height` for every `RearLimit` setup.
- A target height no seatpost position reaches gets its own `HeightOutOfRange` status, carrying the height miss.
- `bike`, `compare`, and `coverage` share one fixed-height intersection routine, so their reachable BRP angle ranges agree exactly.
- Saddle-top pitch, handlebar heading, per-fork sag, and the grip oval are explicit settings with one role each, applied to every evaluated setup. None has a default in code.
  - Deleted: `DefaultGripOval`, `SeatedSagPctOverride`, `ForkTravel.SeatedSagPct`, and the `/bike` rail-pitch override.

## Non-Goals

- **Layer-2/Layer-3 split, sort quantization, joint margins, unified miss signs, and typed `IncompatiblePair`s:** phase 6. This phase keeps `CompareBuilds` and only replaces its `RearLimit` keys.
- **Saved scenario TOML and `solve`/`check`:** phase 7. The target and setting types are shaped for scenarios, but only URL/CLI query keys land here.
- **Decoupling part ports from `FrameLocal`:** moved to phase 9, next to the standalone sub-assembly views that first use it.
- **Eccentric BB sweeps and out-of-plane geometry:** out of scope per the plan and [DESIGN.md](DESIGN.md) section 1.

## Proposed Design

### Overview

Fit the rear in polar coordinates about BB. Intersect the target-height circle with the seatpost's reachable BRP parallelogram, which yields the reachable BRP angle range, or a height miss when the circle misses the parallelogram. There are three outcomes:

- **Exact:** the target angle is in range, and the rear is solved exactly.
- **`RearLimit`:** the angle is out of range, and the saddle goes to the nearer end of the range on the same circle.
- **`HeightOutOfRange`:** the circle misses, and the saddle goes to the reachable BRP nearest the target height.

The hand target follows from the hand relation and the *placed* BRP. Every posture choice is an explicit setting applied to all setups.

```text
target posture (height, angle) ──► circle ∩ parallelogram ──► Exact | RearLimit (on circle) | HeightOutOfRange
                                                                  │
hand relation (CoupledToBRP | FixedHands) + placed BRP ──────────► effective HandGrip target ──► cockpit fit ──► GripOval (setting)
```

### Details & Key Decisions

**Target types (beside today's `assembly.FitTarget`):**

- **`BRPPosture`:** height (mm, > 0) and chart-convention BRP angle, built by a validating constructor.
  - Conversion to and from a point goes through `bounds.BRPPolar`. The chart angle is 180° minus the CCW heading, so a Fenrir BRP at heading ≈ 106.7° is a BRP angle ≈ 73.3°.
  - The angle wraps into one turn at the boundary.
- **`HandRelation`:** a small sealed interface with one method, `GripTarget(placedBRP pose.Point) pose.Point`, so callers delegate rather than type-switch. Each implementation is built by its own constructor, so "both modes" and "mode without its fields" cannot be represented:
  - **`CoupledToBRP`:** BRP-to-HandGrip distance and angle above horizontal, the same quantities as the coverage neighborhood's hand distance and angle. This keeps today's `CoupledHandGrip` behavior: hands move with the placed saddle.
  - **`FixedHands`:** a HandGrip point in DynamicWorld (Cartesian, BB at origin). It does not move when the saddle is limited.

**Rear fitting (`internal/assembly`):**

- **Move the intersection:** `intersectBRPCircle` and `inBRPRegion` move from `compare` into the rear-fitting layer as the single fixed-height intersection. `compare.FramesetReach` calls it.
- **Replace `FitToBRP`:** a posture fit returns the three outcomes above:
  - **Exact:** insertion and rail offset come from the existing affine decomposition.
  - **`RearLimit`:** carries the angle miss. Its placed BRP height equals the target height.
  - **`HeightOutOfRange`:** carries the height miss. The placed BRP is the parallelogram point nearest the target circle, chosen by angle where several points tie at that height.
- **Delete the height-first clamp:** `fitBox`'s edge search, `heightFirst`, `prefersHeightFirst`, and `fitEdge` go. `SolvePlanar2DoF` shrinks to the exact in-box solve.
- **Retire a follow-up:** this also retires the "radial BB-to-saddle distance fitting when rails clamp" Deferred Follow-Up in [DESIGN.md](DESIGN.md).

**Statuses and readouts (`internal/fit`, `internal/query`, `internal/web`):**

- **New status:** `fit.StatusHeightOutOfRange` joins the three existing statuses, ranked last.
- **Miss fields:** `BRPMiss() pose.Vector` becomes a status-tagged angle miss (`RearLimit`) or height miss (`HeightOutOfRange`).
- **`CompareBuilds` ordering:** `RearLimit` orders by `|angle miss|` and `HeightOutOfRange` by `|height miss|`.
- **Sign:** stays `target − placed` until phase 6 settles one convention.
- **Coverage's existing figures:**
  - `brp_angle_deg` switches to chart convention.
  - `landmarks.brp_angle_delta_deg` flips sign, so positive is steeper (forward).
  - `brp_height_miss_mm` keeps its meaning.

**Settings and query keys:**

- **Key format:** flat keys, role prefix then quantity, no unit; readout fields carry the unit.
- **Missing keys are errors:** every setting key is required. A missing one is an `*InputError` naming it.
  - For agents, the CLI rejects incomplete queries.
  - For people, the web entry links and forms carry fully specified URLs whose values come from `DefaultBike` and the Fenrir survey, so every value is visible in the URL and form.
- **Targets:**
  - `brp_height` and `brp_angle` replace `brp_x`, `brp_y`, and `brp`.
  - `hands=coupled` takes `grip_distance` and `grip_angle`.
  - `hands=fixed` takes the existing `grip_x` and `grip_y`.
  - The parser rejects a key that does not belong to the chosen mode, and the combined `grip` key is removed.
- **`saddle_top_pitch`:** degrees from horizontal, positive nose-up. It replaces `rail_pitch` on `bike` and is added to `compare` and `coverage`. The rail pitch is derived as saddle-top pitch plus the saddle's `LevelRailPitchDeg`, for the submitted and every fitted build alike, so `FittedRailPitch` and its "differs from submitted" display go.
- **`handlebar_heading`:** the HandGrip orientation in DynamicWorld, 0 meaning level forward. It replaces the fixed `BarTurnForWorldHorizontal` mount.
- **Per-fork sag:** every suspension fork a query evaluates needs an explicit seated-sag percentage, and rigid forks take none. Each one is given by a repeatable `sag=<fork id>:<pct>` key; repeating a fork ID, or naming a rigid fork or a fork the query does not evaluate, is an error naming the offending value.
  - The `sid_d1_*` travel lengths become one catalog entry each, with no sag in their IDs, and `seated_sag_pct`, `SeatedSagPctOverride`, and `ForkTravel.SeatedSagPct` are deleted.
  - A query that selects a suspension fork without a sag fails, naming the fork.
- **`grip_oval_minor`, `grip_oval_major`, `grip_oval_heading`:** threaded through `compare.Request`, `compare.CockpitSetup`, the `bike` query, and the diagram renderer. `DefaultGripOval` is deleted.

**Order of work:** sliced into atomic commits, each passing `make pre-commit`; the architecture → falsification → simplification reviews run once, at phase end:

1. **Grip oval setting:** behavior-neutral at the URL values 10 × 20 mm, 60°.
2. **Per-fork sag:** the setting and the fork catalog collapse.
3. **Polar targets:** `BRPPosture` and `HandRelation` types and query keys in chart convention, still fitted through the old solver and identical wherever the target is reached.
4. **Fixed-height rear fitting:** fitting on the target-height circle, `RearLimit` on the circle, and `HeightOutOfRange`.
5. **Saddle-top pitch.**
6. **Handlebar heading.**

## Alternatives Considered

- **Option A (Polar keys only, Cartesian solver kept):** convert `brp_height`/`brp_angle` to a point at the boundary and keep `SolvePlanar2DoF`. This is the smallest diff, but a limited saddle still changes leg extension, and `coverage` and `bike` still disagree.
- **Option B (v2's per-joint clamp):** v2 reports the angle miss from the circle but places the saddle by clamping insertion and rail offset independently (`RearFitAccumulator::record_bb_step`). The reported miss describes a point the saddle is not at, and leg extension still drifts.
- **Option C (nearest straight-line boundary point):** this trades leg extension against fore-aft in proportions set by the parallelogram's shape, which have no biomechanical meaning.
- **Option D (`RearLimit` also carrying a height miss, no `HeightOutOfRange`):** a `RearLimit` row would then carry one of two different misses, which is the same two cases hidden inside one status. A missed height also needs a different post or frame, while an angle miss only needs more rail or insertion.
- **Option E (one sag for all forks, or a sag per travel class):** this misstates mixed-travel comparisons, and a per-class default is a hidden choice in code.
- **Option F (one `sag` key per selected fork position, or deferring multi-fork sag to phase 7 scenarios):** a position-based key breaks whenever a filter changes the fork list, and deferring would leave `compare` and `coverage` without explicit sag for a whole phase.
- **Option G (polar `FixedHands`):** a HandGrip given as a distance and angle from BB. Hands do not move on a circle about BB, so these are not the coordinates any hand motion follows. They would also add a conversion and two new keys, where the Cartesian `grip_x`/`grip_y` keys, survey storage, and grip oval check already exist.
- **Option H (do nothing):** the defect and the hidden choices above remain, and phase 6 would have no fixed-height outcome to build on.

## Cross-Cutting Concerns & Rollout

- **Testing & Observability:** each slice runs `go vet ./... && go test ./...`, and the last runs `make pre-commit`. Planned tests:
  - **Polar round-trip:** posture → point → posture is the identity, including chart-angle wrapping.
  - **Chart convention:** the Fenrir survey BRP reads ≈ 73° and agrees with the seat tube angle reading of a BRP on the seat axis.
  - **Constant height at limits:** `|placed BRP − BB|` equals the target height on every `RearLimit`.
  - **Tangency:** the circle tangent to an edge and through a vertex, at both reachable-range ends.
  - **Coverage parity:** coverage's angle range equals the fit's exact/limit boundary for the same build.
  - **Hand relations:** `CoupledToBRP` vs. `FixedHands` on `RearLimit` and `HeightOutOfRange`.
  - **Negative tests:** one per new key, asserting the offending key name: a missing setting, a mode key mixed with the other mode's fields, a suspension fork without a sag, a sag on a rigid fork, a repeated or unevaluated fork ID in `sag`, a non-positive height, and a non-finite angle.
  - **Result changes:** `frame_decision_test.go`, coverage pins, and fork-count pins (19 → 17 forks) change wherever a rear limit binds or a sag value changed. Each change is explained by the constant-height invariant or the explicit sag value, per [DESIGN.md](DESIGN.md) section 0. Reached builds reproduce today's results within existing tolerances, and v2 is the differential oracle for reachable angle ranges.
  - **Phase-end reviews:** architecture → falsification → simplification.
- **Security / Privacy / Migration:**
  - **Security and privacy:** none; this is a local tool with no new data.
  - **Old URLs:** URLs that use `brp_x`, `rail_pitch`, or a `*_sag15` fork ID, or that omit a now-required setting, stop working. The strict parser names the offending key or ID, and since nothing persists queries there is nothing to migrate.
  - **Fork data:** fork IDs change through the [ingest-fork](../.agents/skills/ingest-fork/SKILL.md) skill.
  - **Rollback:** each slice is its own commit.

## Open Questions

None. Matt settled the last three on 2026-12-13:

- **`RearLimit` placement:** a limited saddle keeps the target BRP height and moves along that circle to the nearer reachable angle. Leg extension is the protected coordinate, and the angle is the reported miss.
- **Fixed hands coordinates:** Cartesian `grip_x` and `grip_y`, matching how the survey measures and stores HandGrip.
- **Per-fork sag syntax:** a repeatable `sag` key whose value pairs a fork ID with a percentage (`sag=<fork id>:<pct>`), one per suspension fork the query evaluates.
