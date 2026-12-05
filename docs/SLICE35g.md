# Slice 35g: BRP angle range and landmarks in bikegeo coverage

Status: Planned 2026-12-05
Implementer: High — new geometry (where the target's circle crosses the post's reachable BRP region) and an exhaustive-sampling requirement that must not lean on today's catalog.
Review: required — geometry math. `FramesetReach.SaddleReachable` and `HandReachable`, which the Stage 4 audit proved, are the independent oracles for every new value.

## Goal

Each `bikegeo coverage` build reports how far fore and aft its post lets BRP move at the target's BRP height, where in that range the hands fall short, and whether each `mark_brp_angle` landmark is reachable and how well the hands work there. This is the roadmap's "saddle range and landmarks" item under Comparison tooling. The seat tube angle figure is Slice 35h.

## Laws relied on

- `AGENTS.md` "Query Keys" (one role per key, report what the query specifies, use the coordinates the motion follows) and the angle convention and "BRP height" bullets under Architecture.
- `FramesetReach` holds the post's reachable BRP region as a parallelogram (insertion travel × rail offset travel); `SaddleReachable` decides membership within `fitBoundTolMm`. `HandReachable` decides whether some stem and spacer stack puts the grip in the fit oval around a HandGrip target.
- The hand target moves with the saddle by translation: a BRP at a landmark carries the target's BRP → HandGrip displacement with it. `polarCenter.brp` and `handOffset` already compute this for the neighborhood walk.
- `docs/RIDER_FIT.md`: fore-aft saddle moves hold BRP height constant.

## Design decisions (settled with Matt 2026-12-05)

- **The circle.** Everything in this slice lies on the target's circle: center BB, radius the target's BRP height (`|BRP − BB|`), at the nominal target. Positions on it are BRP angle deltas from the target's BRP angle, Cartesian: positive is counter-clockwise, so rearward and lower.
- **Header.** The result gains `target`: `brp_height_mm` and `brp_angle_deg` (absolute, Cartesian, counter-clockwise from +X; about 106.7° for the default target). These are the only absolute angles in the readout.
- **`mark_brp_angle`.** A repeatable reference key: each value is a BRP angle delta in degrees. It adds per-build figures and never adds, removes, or reorders a build or changes a fit count. Values must be finite numbers; duplicates are an error. Landmarks are reported in query order.
- **BRP angle range.** Each build gains `brp_angle_range`: `front_deg` and `rear_deg`, the exact deltas where the circle enters and leaves the post's region (`front_deg` ≤ `rear_deg`). The target is reachable exactly when `front_deg` ≤ 0 ≤ `rear_deg`. The range is one interval because insertion runs nearly along the radius; if the circle ever crosses the region in two separate intervals, coverage returns an error naming the build rather than reporting one. When the circle misses the region entirely, `brp_angle_range` is omitted (non-obvious default: Matt may veto).
- **Hands-short stretches.** Each build gains `hands_short`: a list (possibly empty) of `{front_deg, rear_deg}` stretches of the BRP angle range where the moved HandGrip target has no passing stem and spacer stack. Sample at every multiple of 0.1° from the target inside the range, plus both exact ends; a stretch spans a maximal run of failing samples, reported at those samples. Every failing stretch is listed, ends and interior alike, so the result holds for any stem set, spacer step, or oval size, down to 0.1°.
- **Landmarks.** Each build gains `landmarks`, one entry per `mark_brp_angle` value: `brp_angle_deg` (the delta, echoed), `reachable`, and then either
  - `hands_passing`, when reachable: how many of the neighborhood's hand positions (`FitNeighborhood.HandCount()`, 651 by default) pass with BRP at the landmark, or
  - `miss_deg`, when not: the signed delta past the nearer end (landmark minus `rear_deg` past the rear, landmark minus `front_deg` past the front, so positive is rearward). Omitted along with `brp_angle_range` when the circle misses the region.
  No hand count is reported at an unreachable landmark: it would describe a saddle position this build can't take. A what-if post is a second query with a different `post`.
- **The anchor** reports the same fields in its `anchor` object, since it is a `CoverageBuild`.
- **Computed in the core** (obvious mechanic): `compare.CoverageRequest` gains the landmark deltas; `coverExpandedRow` computes the range, stretches, and landmarks from the `FramesetReach` it already builds, at the nominal scenario's `polarCenter`, and stores them on `CoverageRow`. The query layer formats them. The circle-region crossing takes plain geometry (BB, radius, the parallelogram) so a test can feed it a synthetic region.
- **Spacer step:** landmark hand counts and stretches inherit the 5 mm `catalog.SpacerStepMm` defect the roadmap already tracks; this slice doesn't fix it.

## Commits

1. **Core.** The circle-region crossing, `CoverageRow`'s BRP angle range, hands-short stretches, and landmarks, with `CoverageRequest`'s landmark deltas. Core tests below.
2. **Readout.** `mark_brp_angle` parsing, the `target` header, the per-build JSON fields, and `coverageUsage` lines for the key and fields. Query and CLI tests below.

## Tests

- **Range ends against the oracle.** For several builds and posts (the default post and `setback_25`, frames with and without the target in range), `SaddleReachable` is true at the BRP for `front_deg` and `rear_deg` and false 1e-6° beyond each end, and true at sampled interior angles.
- **Target reachability.** A build reaches the target BRP (`SaddleReachable`) exactly when its range contains 0.
- **Synthetic regions.** A region the circle crosses twice returns the error; a region the circle misses gives no range.
- **Landmark hand counts.** For grid-aligned landmarks (multiples of 0.1° within ±1°), `hands_passing` equals the nominal `SaddleMap` cell at that saddle angle offset and zero distance offset.
- **Unreachable landmarks.** A landmark beyond each end reports `reachable: false`, no `hands_passing`, and `miss_deg` with the right sign and size.
- **Hands-short stretches.** Every sample inside a reported stretch fails `HandReachable` on the moved target and every sample outside passes. Cover a build with an end shortfall on the default cockpit, and a cockpit with a single stem, which forces an interior gap.
- **Reference role.** Adding `mark_brp_angle` values leaves every build's identity, order, fit count, overlap, and handling unchanged.
- **Query.** Repeated values parse in order; the `target` header equals the default target's BRP height and angle; the anchor object carries the new fields.
- **Negative.** Non-numeric, non-finite, and duplicate `mark_brp_angle` values are input errors.
- **Help text.** `TestRunCoverageHelp` checks the new key and output lines.

## Out of scope

- The seat tube angle figure (Slice 35h).
- The uncertainty frontier and the target-fit check against `bikegeo bike`.
- Fixing the spacer step.
- Landmarks at another BRP height, and polar target keys: the targets stay Cartesian.
- At acceptance, the roadmap's `mark_brp_x` input and "saddle's reachable fore-aft range" wording change to `mark_brp_angle` and the BRP angle range.
