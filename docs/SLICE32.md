# Slice 32: Report dynamic fork A2C everywhere a fit result states it

Status: Planned 2026-12-04
Implementer: Low — one dead label helper removed, one form label reworded, and pinning tests; no geometry or scoring changes.
Review: optional — no math, scoring, or package-boundary change; the tests pin values the fit audit already states.

## Goal

Close the fit audit's [immediate fix for dynamic fork A2C](fit-audit/README.md#immediate-fix-report-dynamic-fork-a2c). Every A2C stated as a fit result is the placed fork's dynamic axle-to-crown length at the build's sag. A published or measured static length appears only where it is labeled static.

## What the trace found

- **Fit results are already dynamic.** `bikegeo bike` `Placement` and every ranked build in `Builds`, the `/bike` "Effective A2C" metric and build rows, and the `/compare` fork cell all read `assembly.FramesetPlacement.EffectiveA2cMm`, which carries the placed fork for its load state. A `sag` override reaches the ranked builds.
- **The audit's acceptance values already hold** in `bikegeo bike` output: catalog SID D1 110 reads 504.5/44 at 15% sag, Matt's measured SID 498/44 at 15%, and 498.5/44 at his measured 16 mm compression. The Lithic reads 495/44 and 498/51.5.
- **One static length is formatted like a fit result.** `catalog.ForkOption.Name()` appends the static `(<A2C>/<Rake>)`, the same `521/44` form the build rows use for dynamic values. No production code calls it; only its own test does. It is the likely source of the "521/44" in the agent-written ShockStop PRO summary.
- **One static length is unlabeled.** The `/bike` fork menu says "521 mm A2C / 44 mm rake" without saying it is the static length.
- **Nothing pins absolute values through fitting.** Existing tests check that the build-row label equals the placement's fields, and that a sag change moves the `/bike` metric on `sid_100`. None pins the audit's values through ranked builds or `/compare` rows, or changes sag on the same fork and checks the ranked builds.

## Laws relied on

- **Dynamic A2C:** static A2C less sag fraction times travel, as `parts.SuspensionFork` states; rigid forks are equal in both states.
- **Placed fork readout:** `assembly.FramesetPlacement.EffectiveA2cMm` and `ForkRakeMm` carry the placed fork for the placement's load state.

## Decisions

- **Delete `ForkOption.Name()`** rather than rename it to say static: nothing needs a static fork label in that form, and keeping one invites the same mistake.
- **Label the `/bike` fork menu "static A2C"** rather than show a dynamic value there. The menu lists every option at once, sag is set separately, and the static length is the part's specification. For the measured Fenrir SID the static length is the measured resting length, which "static" still describes.
- **The chart basis fork keeps its "A2C" label:** it is rigid at 0% sag, so static and dynamic are equal.

## Commits

1. **Remove the static fork label helper.** Delete `catalog.ForkOption.Name()` and its test cases in `internal/catalog/parts_test.go`.
2. **Label the `/bike` fork menu's A2C as static.** Change `makeForkOption` in `internal/web/bike_page.go` and any `/bike` test that matches the old label text.
3. **Pin dynamic A2C through fit outputs.** Add `internal/query` tests:
   - `bikegeo bike` ranked builds on the Fenrir: `sid_d1_110` reads 504.5/44 at its default sag; `sid_d1_110_fenrir` reads 498/44 at its default sag and 498.5/44 at sag `16/110` of travel; both Lithic variants read 495/44 and 498/51.5.
   - Same fork, changed sag: the ranked builds' A2C and `SagPct` follow the `sag` query value, and differ from the default-sag result.
   - `bikegeo compare`: the Fenrir row with `sid_d1_110` reads 504.5/44.
   - Negative case: no ranked SID build reports its static length (521 or 514.5).
4. **Record the fix in the fit audit.** Mark the immediate fix done in `docs/fit-audit/README.md`, with what the trace found and the tests that guard it. Stage 6's wider surface audit stays deferred.

## Out of scope

- **The ShockStop PRO breakdown.** It is not in the repository, so there is nothing to correct here. Regenerate it from `bikegeo bike` output if it is still needed.
- **Static workshop readouts on `/bike` and `/compare`.** Already a Deferred Follow-Up.
- **Per-fork sag and the other catalog framing items.** They are the next roadmap slice.
