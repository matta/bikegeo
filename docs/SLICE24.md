# Slice 24 — Fit with Matt’s measured SQlab 610 saddle

Status: Implemented 2026-11-28; awaiting review\
Implementer: Medium — the existing placement and solver support pitched rails. The work connects measured part geometry to fitting, queries, and their tests.\
Review: required — verify the physical datums, the sign of the pitch, and agreement between fitted and placed builds.

## Implementation handoff

- **Who and when** — GPT-6.2 Sol, 2026-11-28.
- **Commit** — `Model the measured SQlab saddle and level it for fitting` includes this handoff.
- **Deviation** — The measured part and fitting changes share one commit so comparison and inspector fixtures are updated against the finished geometry once.
- **Verification** — `make pre-commit` passed. Live HTTP checks confirmed a submitted 0° rail pitch, a fitted +5° pitch, and +5° in the comparison’s inspector links.
- **Open issues** — Independent review is pending. The Fenrir physical check follows acceptance.

Complete this slice before resuming the Fenrir physical check. Its source is Matt’s 14 cm SQlab 610 ERGOLUX active 2.1. The bench record gives the measurements and their ranges. The design specifies the part and its installation. [Bench measurements](fit-audit/fenrir-measurements-manual.md) · [Saddle contract](DESIGN.md#saddle-internalpartssaddlego)

## 1. Model the measured saddle

In `SaddleLocal`, the origin is the midpoint of the marked straight rail span. Positive X runs along the rails toward the nose. Positive Y is perpendicular to the rails toward the saddle surface.

| Quantity | Model value | Basis |
| --- | ---: | --- |
| Usable marked rail span | 60 mm | −30 to +30 marks |
| BRP (W70) | (+20, +37.25) mm | W70 falls at +20 ±2 mm. Its height is the midpoint of the 37–37.5 mm range above rail centerline. |
| SIT | (−47, +50) mm | SIT is 80 mm forward of the tail. The height is the midpoint of the 49.5–50.5 mm range above rail centerline, or 12.75 mm above BRP. |
| Tail X | −127 mm | 97 mm aft of the −30 mark |
| Nose X | +148 mm | Measured overall length of 275 mm, starting at the tail |
| Rail heading with the leveling surface horizontal | +5° | Owner’s approximate reading with the flat nose level, positive counterclockwise toward the nose |

Carry both longitudinal body dimensions and the rail-to-leveling-surface relationship on the passive saddle. Expose the nose and tail stations to future renderers through the validated part. Derive overall length from their separation. Endpoint heights and the intervening profile would require additional measurements. Only the straight 60 mm span enters the clamp travel calculation.

In the same change, reconcile the coordinate tables and provenance in the [saddle specification](SQLAB_SADDLE.md), the model-derived SIT example in the [rider-fit record](RIDER_FIT.md), and the completed saddle entries in the [Fenrir worksheet](fit-audit/fenrir-measurements.md). The local BRP-to-SIT displacement is `(−67, +12.75) mm`. Use the rigid saddle-to-world transform for an installed example and identify its assumed installation pitch. The idmatch BRP and HandGrip observations belong to the same-saddle, unsagged transfer. Its installed rail pitch is unknown. The separate 82° bench observation is relative to the Fenrir post shaft.

## 2. Fit with the flat nose level

Use the saddle’s level-installation rail heading when opening the rear cockpit for a dynamic fit. The existing clamp transform places both landmarks and determines the direction of rail slide before fitting insertion and rail offset. The scorer consumes that fitted placement. When the build unloads, keep its physical clamp angle and let the rails rotate with the post and frame.

Use this rule for comparison, the inspector’s continuous fit and setback estimates, and ranked builds on the selected fork or across fork options. On the inspector, an explicit `rail_pitch` (including zero) describes the **submitted** installation. Show and score it at that pitch. Automatic fits use the level installation, including grip-only fits that retain the submitted insertion and rail offset. Distinguish the two angles in the inspector when they differ. An omitted pitch defaults to the level installation. Web and CLI results and links use the settings of the build they describe.

## Acceptance

- Check the real catalog saddle against the measured landmarks, the 67 mm longitudinal BRP-to-SIT span, the signed body endpoints and their 275 mm separation. Validate finite dimensions, correctly ordered nose and tail stations, and a finite angle. Exercise a different saddle angle to catch a global SQlab constant.
- With the SQlab at +5° in `DynamicWorld`, verify the transformed BRP and SIT and both components of motion along the rails. Fit a reachable BRP and place the result forward. Unload a build whose fork changes pitch and verify that the nose and rails follow the clamped assembly.
- Exercise the shared web/CLI entry points with omitted pitch, explicit zero, and a nonzero manual pitch. Check submitted and fitted settings, compare-to-inspector round trips, and fitted results for single- and multi-fork requests. Preserve the measured fit targets and existing scoring weights. Explain changed ranking expectations using the resulting placement.
- Land the measured part and provenance together, then wire level fitting through the application. Each implementation commit passes repository verification. Resume the installed Fenrir comparison after acceptance. Its Drop Best post geometry, static measurements, and future SVG profile drawing are separate work.
