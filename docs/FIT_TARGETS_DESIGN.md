# Biomechanical Fit Targets Design

**Status:** Approved
**Last Updated:** 2026-12-13

## Context & Scope

This is phase 5 of [TAKE_FROM_V2.md](TAKE_FROM_V2.md) (section 2.2 gives the motivation). A fit target is two Cartesian points in DynamicWorld (`assembly.FitTarget{BRP, HandGrip *pose.Point}`, entered as `target.brp.{x_mm,y_mm}` and `target.grip.{x_mm,y_mm}`).

The rear is fitted by `RearCockpitDoF.FitToBRP` → `assembly.SolvePlanar2DoF`. When the target is outside the insertion-by-rail parallelogram, that solver clamps to the boundary point with the smallest `|ΔY|`, then the smallest `|ΔX|`. At a rail stop, that changes BRP height (the BB-to-BRP distance, i.e. leg extension). With tilted rails it can also run the saddle to a far rail stop.

Meanwhile `internal/compare` already computes exact reach at a fixed BRP height (`intersectBRPCircle` in [brp_reach.go](../internal/compare/brp_reach.go)), so `coverage` and `bike` disagree about where a limited saddle ends up.

The defect is in where a limited saddle goes, not in how the target is written. A target is a position, measured in the workshop as X/Y and recorded that way in [RIDER_FIT.md](RIDER_FIT.md), the survey, and coverage's uncertainty box (±2.96 mm fore-aft but ±0.76 mm in height). Polar coordinates about BB are the coordinates a saddle move at fixed leg extension follows, so they belong to motions: the fit's search for a reachable BRP, its misses, and coverage's ranges, neighborhood, and landmarks.

Related hidden choices this phase removes:

- **Hand oval:** `fit.DefaultGripOval()` is called from six production sites.
- **Fork sag:** sag lives in fork catalog records (`seated_sag_pct`, the duplicate `sid_d1_*_sag15`/`_sag20` entries) and in `parts.ForkTravel.SeatedSagPct()`.
- **Rail pitch:** `/bike` fits every build at `LevelRailPitchDeg` whatever rail pitch was submitted.
- **Hand coupling:** whether the hand target moves with a limited saddle is fixed in code (`FitTarget.CoupledHandGrip`).

## Goals

- A fit target stays a Cartesian BRP point and HandGrip point in DynamicWorld, as they are measured, plus an explicit hand relation, `CoupledToBRP` or `FixedHands`.
- Rear fitting works in polar coordinates about BB and holds BRP height exactly whenever the target height is reachable. A test pins `|placed BRP − BB| = |target BRP − BB|` for every `RearLimit` setup.
- A target height no seatpost position reaches gets its own `HeightOutOfRange` status, carrying the height miss.
- `bike`, `compare`, and `coverage` share one fixed-height intersection routine, so their reachable BRP angle ranges agree exactly.
- Reported BRP angles follow the frame-chart seat tube angle convention: measured from horizontal on the forward side, so a larger angle is steeper, i.e. further forward.
- Saddle-top pitch, per-fork sag, and the grip oval are explicit settings with one role each, applied to every evaluated setup. None has a default in code.
  - Deleted: `DefaultGripOval`, `SeatedSagPctOverride`, `ForkTravel.SeatedSagPct`, and the `/bike` rail-pitch override.

## Non-Goals

- **Polar target entry:** entering a target as BRP height and angle is a Deferred Follow-Up in [DESIGN.md](DESIGN.md).
- **Layer-2/Layer-3 split, sort quantization, joint margins, unified miss signs, and typed `IncompatiblePair`s:** phase 6. This phase keeps `CompareBuilds` and only replaces its `RearLimit` keys.
- **Saved scenario TOML and `solve`/`check`:** phase 7. The target and setting types are shaped for scenarios, but only URL/CLI query fields land here.
- **Decoupling part ports from `FrameLocal`:** moved to phase 9, next to the standalone sub-assembly views that first use it.
- **Eccentric BB sweeps and out-of-plane geometry:** out of scope per the plan and [DESIGN.md](DESIGN.md) section 1.

## Proposed Design

### Overview

Fit the rear in polar coordinates about BB. The target BRP point's distance from BB is its target height. Intersect the circle of that height with the seatpost's reachable BRP parallelogram, which yields the reachable BRP angle range, or a height miss when the circle misses the parallelogram. There are three outcomes:

- **Exact:** the target's angle is in range, and the rear is solved exactly.
- **`RearLimit`:** the angle is out of range, and the saddle goes to the nearer end of the range on the same circle.
- **`HeightOutOfRange`:** the circle misses, and the saddle goes to the reachable BRP nearest the target height.

The hand target follows from the hand relation and the *placed* BRP. Every posture choice is an explicit setting applied to all setups.

```text
target BRP point ──► its height circle ∩ parallelogram ──► Exact | RearLimit (on circle) | HeightOutOfRange
                                                                  │
hand relation (CoupledToBRP | FixedHands) + placed BRP ──────────► effective HandGrip target ──► cockpit fit ──► GripOval (setting)
```

### Details & Key Decisions

**Target types (`internal/assembly`, beside `FitTarget`):**

- **Points stay Cartesian:** the BRP and HandGrip targets stay `pose.Point`s. The rear fit reads the BRP target's height and angle through `bounds.BRPPolar`, and no new posture type is added.
- **Chart angle:** a reported BRP angle is 180° minus the CCW heading, so a Fenrir BRP at heading ≈ 106.7° reads ≈ 73.3°. It wraps into one turn.
- **`HandRelation`:** a small sealed interface with one method, `GripTarget(placedBRP pose.Point) pose.Point`, so callers delegate rather than type-switch. Each implementation is built by its own constructor:
  - **`CoupledToBRP`:** built from the BRP and HandGrip targets. It holds their offset, and its grip target is the placed BRP plus that offset, so hands move with the placed saddle. This is today's `CoupledHandGrip` behavior.
  - **`FixedHands`:** built from the HandGrip target. It does not move when the saddle is limited.

**Rear fitting (`internal/assembly`):**

- **Move the intersection:** `intersectBRPCircle` and `inBRPRegion` move from `compare` into the rear-fitting layer as the single fixed-height intersection. `compare.FramesetReach` calls it.
- **Replace `FitToBRP`:** the fit takes the BRP target point and returns the three outcomes above:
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

**Settings and query fields:**

- **Field paths:** the phase 5a convention. The section carries the role, and the field is its quantity, then its unit.
- **Missing fields are errors:** every setting is required. A missing one is an error naming its path.
  - For agents, the CLI rejects incomplete queries.
  - For people, the web entry links and forms carry fully specified URLs whose values come from the starting queries (`data/start_*.toml`) and the Fenrir survey, so every value is visible in the URL and form.
- **Targets:**
  - `target.brp.{x_mm,y_mm}` and `target.grip.{x_mm,y_mm}` keep their meaning. On `/bike`, an absent target still means no target.
  - A BRP target at or below BB (`target.brp.y_mm ≤ 0`) is an error naming that path.
  - `target.hands` is `coupled` or `fixed`. It is required when a grip target is given and is an error without one.
  - `coupled` needs a BRP target, and without one the error names `target.brp`.
  - `bike` and `compare` take `target.hands`. Coverage's hand neighborhood is defined around the BRP-to-HandGrip offset, so coverage is always coupled and takes no `target.hands`.
- **`settings.saddle_top_pitch_deg`:** degrees from horizontal, positive nose-up. It replaces the rail pitch on `bike` and is added to `compare` and `coverage`. The rail pitch is derived as saddle-top pitch plus the saddle's `LevelRailPitchDeg`, for the submitted and every fitted build alike, so `FittedRailPitch` and its "differs from submitted" display go.
- **Per-fork sag (done):** `settings.sag_pct.<fork id>` gives each suspension fork's seated sag. A query that evaluates a suspension fork without one fails, naming the fork. The `sid_d1_*` travel lengths are one catalog entry each.
- **Grip oval (done):** `settings.grip_oval.{semi_minor_mm,semi_major_mm,major_axis_heading_deg}`, threaded through `compare.Request`, `compare.CockpitSetup`, the `bike` query, and the diagram renderer.

**Order of work:** sliced into atomic commits, each passing `make pre-commit`; the architecture review runs once, at phase end:

1. **(DONE) Grip oval setting:** behavior-neutral at the URL values 10 × 20 mm, 60°.
2. **(DONE) Per-fork sag:** the setting and the fork catalog collapse.
3. **(DONE) Hand relation:** the `HandRelation` types and `target.hands`, with targets left Cartesian, still fitted through the old solver. Behavior-neutral at `coupled`.
4. **(DONE) Fixed-height rear fitting:** fitting on the target-height circle, `RearLimit` on the circle, `HeightOutOfRange`, and coverage's chart-convention angles. One `/bike` pin moved because a rail-limited saddle now keeps the target height: insertion 189.2 → 179.0 mm, and its miss reads 2.78° forward instead of (−37.6, 0.0) mm.
5. **(DONE) Saddle-top pitch:** the start queries use 0 (level), because the Fenrir survey records no saddle-top pitch. No pins moved.
6. **(DROPPED) Handlebar heading:** the level bar mount is not a hidden choice. `parts.Handlebar`'s clamp-to-grip offset is measured with the bar as ridden, so the rider's bar roll is already in it, and a heading setting would count roll twice.

**Phase-end review (done):** the architecture review found three medium defects, all fixed: coverage rejected a sag for a fork its filter drops, callers passed a rail pitch that had to agree with the saddle, and `FitTarget` kept exported fields beside its constructor. Its verdicts on the open points:

- **Coverage's other angles:** `front_delta_deg`, `rear_delta_deg`, `hands_short` and `miss_deg` follow chart convention along with the landmarks, so every coverage angle reads the same way.
- **Submitted builds:** a `saddle_off_target` build keeps its Cartesian `brp_miss`, because it is not a fit outcome. Phase 6's unified misses revisit it.
- **No v2 oracle test (struck):** the intersection's own tests check it against hand-derived geometry (3-4-5 triangles, edge and corner tangency, wrapping, inside and outside circles), and the parallelogram it intersects comes from placement already matched to v2, so a v2 comparison would add little.
- **Pitch parallel to the seat axis:** `/bike` names `settings.saddle_top_pitch_deg`. `compare` and `coverage` return the typed error without a path, because which frames reject a pitch depends on each seat angle.
- **Literal fit targets:** fixed; `NewFitTarget` is the only way to build a non-empty target.

## Alternatives Considered

- **Option A (Polar keys only, Cartesian solver kept):** convert a BRP height and angle to a point at the boundary and keep `SolvePlanar2DoF`. This is the smallest diff, but a limited saddle still changes leg extension, and `coverage` and `bike` still disagree.
- **Option B (v2's per-joint clamp):** v2 reports the angle miss from the circle but places the saddle by clamping insertion and rail offset independently (`RearFitAccumulator::record_bb_step`). The reported miss describes a point the saddle is not at, and leg extension still drifts.
- **Option C (nearest straight-line boundary point):** this trades leg extension against fore-aft in proportions set by the parallelogram's shape, which have no biomechanical meaning.
- **Option D (`RearLimit` also carrying a height miss, no `HeightOutOfRange`):** a `RearLimit` row would then carry one of two different misses, which is the same two cases hidden inside one status. A missed height also needs a different post or frame, while an angle miss only needs more rail or insertion.
- **Option E (one sag for all forks, or a sag per travel class):** this misstates mixed-travel comparisons, and a per-class default is a hidden choice in code.
- **Option F (one `sag` key per selected fork position, or deferring multi-fork sag to phase 7 scenarios):** a position-based key breaks whenever a filter changes the fork list, and deferring would leave `compare` and `coverage` without explicit sag for a whole phase.
- **Option G (polar `FixedHands`):** a HandGrip given as a distance and angle from BB. Hands do not move on a circle about BB, so these are not the coordinates any hand motion follows.
- **Option H (do nothing):** the defect and the hidden choices above remain, and phase 6 would have no fixed-height outcome to build on.
- **Option I (polar targets, v2's posture):** a `BRPPosture` target of BRP height and chart angle, with coupled hands as a BRP-to-HandGrip distance and angle. Polar and Cartesian describe the same point, so this changes no fit. The fixed-height fit needs only the target's distance from BB, which a point already gives. Meanwhile the measurements, the rider-fit record, and the uncertainty box are all Cartesian, and converting them puts unmeasured decimals (754.0872 mm, 73.3313°) in every query in place of the measured (−216.3, 722.4) mm.

## Cross-Cutting Concerns & Rollout

- **Testing & Observability:** each slice runs `go vet ./... && go test ./...`, and the last runs `make pre-commit`. Planned tests:
  - **Polar round-trip:** point → `BRPPolar` → point is the identity, and the chart angle wraps into one turn.
  - **Chart convention:** the Fenrir survey BRP reads ≈ 73° and agrees with the seat tube angle reading of a BRP on the seat axis.
  - **Constant height at limits:** `|placed BRP − BB|` equals the target height on every `RearLimit`.
  - **Tangency:** the circle tangent to an edge and through a vertex, at both reachable-range ends.
  - **Coverage parity:** coverage's angle range equals the fit's exact/limit boundary for the same build.
  - **Hand relations:** `CoupledToBRP` vs. `FixedHands` on `RearLimit` and `HeightOutOfRange`.
  - **Negative tests:** one per new field, asserting the offending path: a missing setting, a grip target without `target.hands`, `target.hands` without a grip target, `coupled` without a BRP target, an unknown `target.hands` value, a BRP target at or below BB, and a non-finite saddle-top pitch.
  - **Result changes:** `frame_decision_test.go` and coverage pins change wherever a rear limit binds. Each change is explained by the constant-height invariant, per [DESIGN.md](DESIGN.md) section 0. Reached builds reproduce today's results within existing tolerances.
  - **Phase-end review:** architecture.
- **Security / Privacy / Migration:**
  - **Security and privacy:** none; this is a local tool with no new data.
  - **Old URLs:** URLs that use the rail pitch, or that omit a now-required field, stop working. The strict parser names the offending path, and since nothing persists queries there is nothing to migrate.
  - **Rollback:** each slice is its own commit.

## Open Questions

None. Matt settled these on 2026-12-13:

- **`RearLimit` placement:** a limited saddle keeps the target BRP height and moves along that circle to the nearer reachable angle. Leg extension is the protected coordinate, and the angle is the reported miss.
- **Target coordinates:** targets stay Cartesian, as measured. Polar coordinates about BB measure motions: the rear fit, its misses, and coverage's ranges and landmarks (Option I).
- **Fixed hands coordinates:** Cartesian `target.grip.{x_mm,y_mm}`, matching how the survey measures and stores HandGrip.
- **Per-fork sag syntax:** a map keyed by fork ID, `settings.sag_pct.<fork id>`, one per suspension fork the query evaluates.
