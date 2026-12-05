# Slice 35g: BRP angle range and landmarks in bikegeo coverage

Status: Implemented 2026-12-05; awaiting review
Implementer: High — new geometry (where the target's circle meets the post's reachable BRP region, and that region's nearest and farthest BRP heights) and an exhaustive-sampling requirement that must not lean on today's catalog.
Review: required — geometry math. `FramesetReach.SaddleReachable` and `HandReachable`, which the Stage 4 audit proved, are the independent oracles for every new value.

## Implementation handoff

- Codex (GPT-6), 2026-12-05. `d2fd4ef` adds the core geometry and coverage fields. `98a5ce0` handles roundoff at rotated tangencies. The commit containing this handoff adds the query, JSON, help, and readout tests.
- The readout uses `[]` for `landmarks` when the query supplies no landmarks. A synthetic interval crossing the signed-angle boundary stays continuous on the turn whose midpoint is closest to the target. The tangency correction is a separate core commit.
- `go vet ./... && go test ./...` and `make pre-commit` passed. Live full-catalog and anchored queries returned the target, the expected tagged cases, and landmarks in query order. The full-catalog readout contained no JSON nulls.
- Shifting a range end by 0.01° made `SaddleReachable` pass outside the reported range. Reversing the height miss failed the catalog and synthetic height checks. Allowing a second interval failed the two-arc and isolated-contact checks. Before the tangency correction, a rectangle rotated by 4° reported a multiple-interval error at one point of contact.
- Zeroing the landmark hand count and reversing the front miss failed the checks against the saddle map and signed range ends. Skipping tenths and moving the end samples inward caused `HandReachable` mismatches on the default cockpit and inside the single-stem gap.
- Before the CLI readout, a repeated landmark key was rejected, the target fields decoded to zero, and the new help and JSON fields were missing. Removing finite and duplicate validation let invalid marks through. Omitting zero and empty fields dropped `front_delta_deg: 0` and `hands_short: []`. Letting marks cap the result changed the build list under both orders.
- The existing 5 mm spacer step applies to landmark hand counts and hands-short stretches. Geometry review is pending.

## Goal

Each `bikegeo coverage` build reports how far fore and aft its post lets BRP move at the target's BRP height (or how far that height is out of reach), where in that range the hands fall short, and how each `mark_brp_angle_delta` landmark fares. This is the roadmap's "saddle range and landmarks" item under Comparison tooling. The seat tube angle figure is Slice 35h.

## Laws relied on

- `AGENTS.md` "Query Keys" (one role per key, report what the query specifies, use the coordinates the motion follows, no nulls in readouts) and the angle convention and "BRP height" bullets under Architecture.
- `FramesetReach` holds the post's reachable BRP region as a parallelogram (insertion travel × rail offset travel); `SaddleReachable` decides membership within `fitBoundTolMm`. `HandReachable` decides whether some stem and spacer stack puts the grip in the fit oval around a HandGrip target.
- The hand target moves with the saddle by translation: a BRP at a landmark carries the target's BRP → HandGrip displacement with it. `polarCenter.brp` and `handOffset` already compute this for the neighborhood walk.
- `docs/RIDER_FIT.md`: fore-aft saddle moves hold BRP height constant.

## Design decisions (settled with Matt 2026-12-05)

- **The circle.** Everything in this slice lies on the target's circle: center BB, radius the target's BRP height (`|BRP − BB|`), at the nominal target. Positions on it are BRP angle deltas from the target's BRP angle, Cartesian: positive is counter-clockwise, so rearward and lower.
- **Naming.**
  - An angle that locates a position relative to the target contains `delta`; an absolute angle never does. ("Offset" would collide with the fork's `offset_mm`.) A miss is a difference, not a position, so it is `miss_deg`.
  - A query key is role prefix, then quantity, with no unit (like `anchor_frame` and `brp_x`). A JSON field is quantity, then unit.
- **Header.** The result gains `target`: `brp_height_mm` and `brp_angle_deg` (absolute, Cartesian, counter-clockwise from +X; about 106.7° for the default target). These are the only absolute angles in the readout.
- **`mark_brp_angle_delta`.** A repeatable reference key: each value is a BRP angle delta in degrees. It adds per-build figures and never adds, removes, or reorders a build or changes a fit count. Values must be finite numbers; duplicates are an error. Landmarks are reported in query order.
- **`brp_reach`.** Each build gains one tagged object, its `status` naming the case:
  - `in_range`: the circle meets the post's region. Fields:
    - `front_delta_deg` and `rear_delta_deg`, the exact deltas where the circle enters and leaves the region (front ≤ rear). The target is reachable exactly when front ≤ 0 ≤ rear.
    - `hands_short`: a list (possibly empty) of `{front_delta_deg, rear_delta_deg}` stretches where the moved HandGrip target has no passing stem and spacer stack. Sample at every multiple of 0.1° from the target inside the range, plus both exact ends; a stretch spans a maximal run of failing samples, reported at those samples. Every failing stretch is listed, ends and interior alike, so the result holds for any stem set, spacer step, or oval size, down to 0.1°.
  - `height_miss`: the post can't place BRP at the target's BRP height at any angle. Field: `brp_height_miss_mm`, the target's BRP height minus the nearest BRP height the region reaches. Positive means the target is higher than the post reaches (too small a frame), negative lower.
  - The range is one interval because insertion runs nearly along the radius. If the circle ever meets the region in two separate intervals, coverage returns an error naming the build rather than reporting one.
- **`landmarks`.** Each build gains one entry per `mark_brp_angle_delta` value: `brp_angle_delta_deg` (echoed) and a `status`:
  - `reachable`: `hands_passing`, how many of the neighborhood's hand positions (`FitNeighborhood.HandCount()`, 651 by default) pass with BRP at the landmark.
  - `out_of_range`: `miss_deg`, the landmark minus the nearer range end, so positive is past the rear end and negative past the front.
  - `height_miss`: no further fields; it repeats the build's `brp_reach` case so each entry reads on its own.
  - No hand count is reported where the saddle can't go: it would describe a position this build can't take. A what-if post is a second query with a different `post`.
- **Go shape.**
  - `internal/query` writes each tagged object as a sealed interface (`BRPReach`, `LandmarkReach`) with one struct per case. Each case's `MarshalJSON` adds its `status` beside its own fields, through a method-free copy of its type to avoid recursion. No case field uses `omitempty`; `hands_short` encodes an empty list as `[]`.
  - `compare.CoverageRow` holds plain values (whether the circle meets the region, the range ends, the stretches, the height miss, and per landmark its count or miss); the query layer picks the case.
- **The anchor** reports the same fields in its `anchor` object, since it is a `CoverageBuild`.
- **Computed in the core** (obvious mechanic): `compare.CoverageRequest` gains the landmark deltas; `coverExpandedRow` computes the reach, stretches, and landmarks from the `FramesetReach` it already builds, at the nominal scenario's `polarCenter`. The circle-region crossing and the region's nearest and farthest BRP heights take plain geometry (BB, radius, the parallelogram), so tests can feed them synthetic regions.
- **Spacer step:** landmark hand counts and stretches inherit the 5 mm `catalog.SpacerStepMm` defect the roadmap already tracks; this slice doesn't fix it.

## Commits

1. **Core.** The circle-region crossing, the region's BRP height span, and `CoverageRow`'s reach, hands-short stretches, and landmarks, with `CoverageRequest`'s landmark deltas. Core tests below.
2. **Readout.** `mark_brp_angle_delta` parsing, the `target` header, the tagged `brp_reach` and landmark types, and `coverageUsage` lines for the key and fields. Query and CLI tests below.

## Tests

- **Range ends against the oracle.** For several builds and posts (the default post and `setback_25`, frames with and without the target in range), `SaddleReachable` is true at the BRP for each range end and false 1e-6° beyond it, and true at sampled interior angles.
- **Target reachability.** A build reaches the target BRP (`SaddleReachable`) exactly when its range contains 0.
- **Height miss against the oracle.** For a catalog build whose post can't reach the target's BRP height, the region point at the nearest BRP height passes `SaddleReachable`, its height equals the target's minus `brp_height_miss_mm`, and no point on the target's circle at 0.1° steps passes.
- **Synthetic regions.** A region the circle meets in two intervals returns the error; regions wholly inside and wholly outside the circle give a height miss of the right sign.
- **Landmark hand counts.** For grid-aligned landmarks (multiples of 0.1° within ±1°), `hands_passing` equals the nominal `SaddleMap` cell at that saddle angle offset and zero distance offset.
- **Out-of-range landmarks.** A landmark beyond each end reports `out_of_range` with `miss_deg` of the right sign and size.
- **Hands-short stretches.** Every sample inside a reported stretch fails `HandReachable` on the moved target and every sample outside passes. Cover a build with an end shortfall on the default cockpit, and a cockpit with a single stem, which forces an interior gap.
- **Reference role.** Adding `mark_brp_angle_delta` values leaves every build's identity, order, fit count, overlap, and handling unchanged.
- **JSON shape.** Each `status` case decodes with exactly its own fields; `hands_short` is `[]` when empty; a 0.0 range end is written, not dropped.
- **Query.** Repeated values parse in order; the `target` header equals the default target's BRP height and angle; the anchor object carries the new fields.
- **Negative.** Non-numeric, non-finite, and duplicate `mark_brp_angle_delta` values are input errors.
- **Help text.** `TestRunCoverageHelp` checks the new key and output lines.

## Out of scope

- The seat tube angle figure (Slice 35h).
- The uncertainty frontier and the target-fit check against `bikegeo bike`.
- Fixing the spacer step.
- Landmarks at another BRP height, and polar target keys: the targets stay Cartesian.
- At acceptance, the roadmap's `mark_brp_x` input and "saddle's reachable fore-aft range" wording change to `mark_brp_angle_delta` and `brp_reach`.
