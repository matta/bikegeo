# Slice 35f: fork and handling readout in bikegeo coverage

Status: Implemented 2026-12-04; awaiting Matt's acceptance
Implementer: Medium — specified multi-file readout work that reads existing placement accessors; no new geometry.
Review: optional — no physics, scoring, or package-boundary change, and an equality test against `bikegeo bike` guards every new value.

## Implementation handoff

- GPT-6, 2026-12-04. Core commit `4c34ff6` records dynamic geometry in coverage rows. The commit containing this handoff adds the JSON readout, help, and tests.
- The acceptance checks use the catalog forks specified in the refreshed plan. The measured SID D1 110 reads 498 mm A2C and 44 mm offset at 15% sag. The Lithic checks cover both axle positions.
- `go vet ./... && go test ./...` and `make pre-commit` passed. A live `bikegeo coverage` query confirmed the measured SID dimensions, zero handling deltas for the selected anchor row, and omission of `handling_vs_anchor` from the reference object.
- With static placement substituted, both the `bikegeo bike` comparison and the pinned fork dimensions failed, including the SID reading 514.5 mm A2C instead of 498 mm. Reversing trail subtraction failed the anchor delta check. Making `handling_vs_anchor` unconditional failed the JSON field check on the reference and on unanchored builds. Removing the new help lines failed the help check.
- Awaiting acceptance and the roadmap wording update from chainstay to rear center.

### Review (Claude Opus 5.5, 2026-12-04)

The core and readout code match the plan: one dynamic placement per row, values read from the same `FramesetPlacement` methods `BuildSummary` uses, deltas computed only when anchored, and the anchor object omitting overlap and deltas. The failure evidence covers each new check.

- **Finding: the equality test skips the sag-override fork.** `TestRunCoverageGeometryMatchesBike` covers `fox34_120-534x44`, `sid_d1_110_sag15`, and both Lithic settings, all at their travel class's sag (110 mm class sag is 15%). The plan asked for a sag-override fork and wrongly named the measured SID as one; the plan's error, not the implementer's. A build whose sag differs from its class's is where coverage and `bikegeo bike` could pick different sags, so it is the case most worth pinning. `coverageSuspension` (`sid_d1_100_sag20`, 20% against a 15% class) is that fork; add it to the test's `forkIDs`.
- **Minor: the help lost what the anchor omits.** The `anchor` output line and the `CoverageResult.Anchor` comment dropped "(omits overlap)" and don't say the anchor also omits `handling_vs_anchor`. Restore one short note, such as "(omits overlap and handling_vs_anchor)".

Ready for acceptance once the sag-override fork is in the equality test.

### Review follow-up (GPT-6, 2026-12-04)

- The equality test now includes `sid_d1_100_sag20`, which uses 20% sag against the 100 mm class default of 15%. Forcing class sag in coverage made both SID subtests fail, with 489.5 mm A2C against 484.5 mm from `bikegeo bike`.
- The help and result comment now state that `anchor` omits `overlap` and `handling_vs_anchor`. Removing the help note made `TestRunCoverageHelp` fail on the missing text.
- Both findings are resolved. Ready for Matt's acceptance.

## Goal

Each `bikegeo coverage` build reports its fork as placed and its handling, so an agent can weigh fit coverage against how the bike steers and sits without running `bikegeo bike` per build. With an anchor, each build also reports its handling differences from the anchor. This is the roadmap's "fork and handling readout" item under Comparison tooling.

## Laws relied on

- `assembly.Frameset.Place(bounds.Dynamic)` levels the axles with the fork at its seated sag. Its `FramesetPlacement` carries `EffectiveA2cMm` and `ForkRakeMm` for the placed fork, and its `TrailMm`, `LeveledBbDropMm`, `RearCenterMm`, and `WheelbaseMm` methods give the handling values. `assembly.BuildSummary` reads the same methods, so `bikegeo bike` reports the same numbers.
- `Frameset.ForkTravel()` and `ForkSagPct()` give the fork's travel and sag; `ForkTravel.IsSuspension()` decides rigid.
- The fit audit's dynamic-A2C fix: every A2C reported as a fit result is the placed fork's dynamic length at its sag, never the static length.

## Design decisions (settled with Matt 2026-12-04)

- **Rear center, not chart chainstay.** Report `rear_center_mm`, the leveled horizontal rear-axle-to-BB distance `bikegeo bike` reports. It moves with fork and sag; the chart chainstay does not. The roadmap's "chainstay" becomes "rear center" at acceptance.
- **Nested objects.** Each build gains:
  - `fork`: `travel_mm`, `sag_pct`, `rigid`, `a2c_mm` (dynamic, at sag), `offset_mm`. `sag_pct` and `rigid` move here from the top level. `fork_id` stays beside `frame_id` and `size` as part of the build's identity.
  - `handling`: `trail_mm`, `bb_drop_mm` (leveled), `rear_center_mm`, `wheelbase_mm`.
- **Anchor deltas.** With an anchor, each build in `builds` gains `handling_vs_anchor` with the same four keys, each build minus anchor (+5 trail is 5 mm more trail than the anchor). It is omitted without an anchor, and the `anchor` object omits it, as it omits `overlap`. A selected anchor's own row reads all zeros.
- **Computed in the core** (obvious mechanic): `coverExpandedRow` already mates each frameset, so it places the frameset dynamically once and stores the fork and handling facts on `compare.CoverageRow`. The query layer only formats them and computes the deltas from the anchor row. The cost is one placement per build, small beside the coverage walk.
- **No rounding.** Values are reported at full float precision, like the rest of the JSON.

## Commits

1. **Core.** `compare.CoverageRow` gains the placed fork and handling values from the dynamic placement, for the anchor row too.
2. **Readout.** `CoverageBuild` gains the `fork` and `handling` objects (moving `sag_pct` and `rigid`) and `handling_vs_anchor`; `coverageUsage` describes the new output fields. Add the tests below.

## Tests

- **Equality with `bikegeo bike`.** For a set of builds, run each build's `bike_query` through `ParseBike` and the bike evaluation, and check that the first ranked build's placement gives the same A2C, offset, trail, BB drop, rear center, and wheelbase within a float tolerance, and the same sag and travel. Cover a suspension fork at its class sag, a fork with a sag override (`sid_d1_100_sag20`), a rigid fork, and a fork with a non-default lower cup or axle setting (the Lithic's two axle settings).
- **Acceptance values.** The pairs `internal/query/fork_a2c_test.go` pins read the same through coverage: `sid_d1_110_sag15`, Matt's measured fork, reads 498/44 at 15% sag, and the Lithic reads 495/44 and 498/51.5. Use the catalog forks; no fixture.
- **Anchor deltas.** Each build's `handling_vs_anchor` equals its handling minus `anchor.handling`; a selected anchor's own row reads zero; the field is absent without an anchor and always absent on `anchor`.
- **Help text.** `TestRunCoverageHelp` checks the new output lines.
- **Negative.** None new: the readout adds no query keys.

## Out of scope

- Saddle range and landmarks, the uncertainty frontier, and the target-fit check: each is its own later slice.
- Head tube angle, RC/WB ratio, static workshop values, and the chart chainstay.
- Fork deltas against the anchor (travel and A2C differences are read off the `fork` objects).
