# Slice 32: Report dynamic fork A2C everywhere a fit result states it

Status: Implemented 2026-12-04; awaiting Matt's acceptance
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

## Implementation handoff

- **Model and date:** Claude Haiku 5.5, 2026-12-04.
- **Commits:**
  - `5c3d60f` Remove the static fork label helper.
  - `781728d` Label the /bike fork menu's A2C as static.
  - `bf367ff` Pin dynamic fork A2C through ranked builds and compare rows.
  - `b6d0aa4` Record the dynamic fork A2C fix in the fit audit.
- **Deviations:**
  - The plan's sag `16/110` is not a valid `sag` query value, which takes a percentage. The test sets sag to 100 × 16 / 110 percent instead. The expected 498.5 mm still comes from the measured 16 mm compression.
  - The fork menu label reads "N mm static A2C / N mm rake". The plan did not fix the exact wording.
  - The chart basis fork label still says "mm A2C / mm rake", as the plan's decision said.
- **Verification:**
  - `make pre-commit` exits 0 on the final code commit (`bf367ff`). `go vet ./...` and `go test ./...` pass after the docs commit.
  - Live `/bike` check: I started `bikegeo serve` and fetched `/bike?frame=otso-fenrir-stainless&size=L`. Every fork option in the menu reads "static A2C" (for example "Lithic Carbon Mountain (Rigid, 495 mm static A2C / 44 mm rake)" and "RockShox SID 100mm (100 mm travel, 506 mm static A2C / 44 mm rake)"). `/bike?...&fork=sid_d1_110` returns 200 and renders its "Effective A2C" row.
  - New checks, and what each would catch:
    - Mutation: I made `ForkOption.PhysicalFork` ignore sag (passed 0 instead of `sagPct`), ran the new tests, then reverted the change with `git checkout`. Only `TestCompareRowReportsDynamicForkA2c` failed, with "compare A2C = 521.000, want 504.500". This is the only check I ran against a real regression.
    - The ranked-build tests (`TestRankedBuildsReportDynamicForkA2c`, `TestRankedBuildsFollowSagOverride`) and the negative check (`TestRankedBuildsOmitStaticForkA2c`) did not fail under that mutation. Ranked builds get their fork readings through a different path than `PhysicalFork`, so this mutation does not reach them.
- **Open issues:**
  - The ranked-build tests are not proven to guard the ranked-build readings. A second mutation, making `internal/query/bike.go`'s `fitAcrossForks` place each offered fork at sag 0 (`PhysicalFork(0 * o.SagPct)`), left all four new query tests passing. The path that the pinned ranked builds take is not yet identified, so the next step is to find which code builds their placed fork and mutate that.
  - The ShockStop PRO breakdown is not in the repository, so it is not corrected here.
