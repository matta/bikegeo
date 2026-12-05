# Slice 35i: uncertainty frontier in bikegeo coverage

Status: Implemented 2026-12-05; awaiting Matt's acceptance
Implementer: Medium — specified multi-file readout work over results `compare.CompareCoverage` already computes; no new geometry or ranking math.
Review: optional — the dominance split, its order and its caps are already in the core and tested there; this slice parses a key, builds the scenarios and reports existing values.

## Implementation handoff

- **Model and date:** Claude Sonnet 5.5, 2026-12-05.
- **Commits:** "Cover the recorded measurement uncertainty box in coverage", then "Report the uncertainty frontier in coverage" (which carries this handoff).
- **Deviations:**
  - Added `compare.CoverageResult.RowsByCoverage`. With 49 scenarios the shortlist followed by the dominated rows is no longer most-fits-first, so `order=anchor_overlap` now sorts from this nominal order to stay unchanged.
  - The help text says an uncertainty query is much slower than a nominal one instead of giving a time.
- **Verification:**
  - `make pre-commit` passes.
  - Live run of `bikegeo coverage 'scenarios=uncertainty&top=1'` over the whole catalog: 1008 builds, 35 on the frontier from 6 frames, matching the plan's measurement, in 36 s.
  - Scenario checks: covering only the nominal target made `TestParseCoverageScenarios` report 1 scenario, want 49; sorting anchor overlap from the shortlist-first order made `TestCoverageAnchorOverlapOrderAndCaps` list the build with fewer fits first.
  - Readout checks: reporting every build on the frontier failed the independent-path, order and caps, and JSON shape tests; reporting the nominal count as the minimum failed the independent-path test; giving the anchor a `frontier` failed the anchor and JSON shape tests; reporting the fit range in nominal mode failed the JSON shape test; taking `fit_count` from the last target failed the independent-path and nominal-figures tests.
  - The new help text and negative-input assertions extend existing tests and were not broken separately.
- **Open issues:** none.

## Goal

`bikegeo coverage` answers "which builds are still contenders if my measured target is a few millimeters off?" With `scenarios=uncertainty`, every build is covered at 49 targets shifted within the recorded measurement uncertainty. Each build reports whether it is on the frontier (no other selected build covers at least as many fits at every one of the 49 targets and more at one), which frontier builds beat it, and the fewest and most fits it reaches across the 49 targets. This is the roadmap's "Frontier" item under Comparison tooling.

## Laws relied on

- `AGENTS.md` "Query Keys": one role per key, report what the query specifies, no nulls in readouts (fields present only because of a query key need no `status`).
- `compare.TargetBoxScenarios`: the 49 targets, index 0 nominal, then 1σ and 2σ single-coordinate shifts and box corners.
- `compare.Dominates` and `CompareCoverage`: `Shortlist` is the non-dominated set over exactly the filtered builds; each `Dominated` row's `DominatedBy` lists the shortlist rows that dominate it; the core lists the shortlist first and never cuts it with `top` or `top_per_frame`.
- `measurements.Fenrir2026_11_30().FitUncertainty`: the session's 1σ per coordinate, the same session `catalog.DefaultBrpTarget` and `DefaultGripTarget` come from.

## Design decisions (settled with Matt 2026-12-05)

- **`scenarios`.** A setting with values `nominal` (default) and `uncertainty`. Single-valued; anything else is an input error. `uncertainty` covers every build at the 49 targets.
- **The box.** The 49 targets shift whatever target the query gives (default or `brp_x`/`brp_y`/`grip_x`/`grip_y`) by the session's recorded 1σ and 2σ. They model how far off the measured position may be, not where the rider might move the saddle; `brp_reach` and `mark_brp_angle_delta` answer that. No σ keys. The help text says this.
- **Order and caps.** `order=coverage` keeps its rule: frontier builds first, then the rest, each group by fits at the given target, and the caps never cut the frontier. At the nominal target alone the frontier is the builds tied for the most fits, which is today's documented behavior; `uncertainty` only changes which builds the frontier holds. So `scenarios=uncertainty&top=1` returns exactly the frontier. `order=anchor_overlap` is unchanged: sorted by shared fits, caps cut every build uniformly.
- **Per build, only with `scenarios=uncertainty`:**
  - `frontier`: a tagged object. `status: "on_frontier"` with no other fields, or `status: "beaten"` with `beaten_by`, a list of `{frame_id, size, fork_id}` in shortlist order (from `DominatedBy`). Under `order=anchor_overlap` a listed beater may have been cut by the caps; it is still named.
  - `min_fit_count` and `max_fit_count`: the fewest and most fits the build reaches across the 49 targets.
  - Every other figure (`fit_count`, `brp_reach`, `landmarks`, `overlap`, handling) stays at the given target, scenario 0.
- **Anchor.** The `anchor` object adds `min_fit_count` and `max_fit_count` only, never `frontier`. When the filter keeps the anchor, its row in `builds` carries `frontier` like any other build.
- **No rank range.** `CoverageRow.MinFrameRank` and `MaxFrameRank` stay in the core and are not reported.
- **Defaults Matt can veto:**
  - `catalog` gains a `DefaultFitUncertainty()` beside `DefaultBrpTarget`, returning the session's `FitUncertainty`; `internal/query` converts it to `compare.TargetUncertainty`.
  - An uncertainty query over the whole catalog takes about a minute (measured with a temporary test: 35 frontier builds from 6 frames on the stock post, 26 from 6 on `setback_25`). Tests use a fork filter to keep runs small.
  - In nominal mode none of the new fields appear.

## Commits

1. **Scenarios.** `DefaultFitUncertainty`, `scenarios` parsing, and `CoverageRequest.Scenarios` built from `TargetBoxScenarios` around the parsed target. Parse tests below.
2. **Readout.** `frontier`, `min_fit_count` and `max_fit_count` on builds and the anchor, and `coverageUsage` lines for the key, the box, the fields and the frontier under `order=coverage`. Readout and CLI tests below.

## Tests

- **Scenarios follow the target.** With default targets and with explicit `brp_x`/`brp_y`/`grip_x`/`grip_y`, `uncertainty` yields 49 scenarios equal to `TargetBoxScenarios` of the parsed target and the session σ; `nominal` and the default yield one.
- **Fit range against an independent path.** With a fork filter that selects a handful of builds, for each of the 49 scenario targets run a nominal coverage query whose `brp_x`/`brp_y`/`grip_x`/`grip_y` are that target; each build's `min_fit_count` and `max_fit_count` equal the least and greatest of its 49 nominal `fit_count`s, and `fit_count` equals the scenario 0 count.
- **Frontier against an independent path.** From those same 49 nominal counts, recompute dominance pairwise; the builds reporting `on_frontier` are exactly the non-dominated ones, and each `beaten_by` lists exactly the non-dominated builds that dominate it. This is the roadmap's "frontier matches `CompareCoverage`'s shortlist" check, done without reading the shortlist.
- **Setting leaves nominal figures alone.** With no caps, every build's `fit_count`, `brp_reach`, `landmarks`, handling and (anchored) `overlap` are equal under `nominal` and `uncertainty`.
- **Order and caps.** Under `order=coverage`, every `on_frontier` build precedes every `beaten` one, and `top=1` keeps every frontier build and nothing else. Under `order=anchor_overlap`, the order and uniform caps match the nominal rules.
- **Anchor.** The `anchor` object has the fit range and no `frontier`, with the anchor kept and excluded by the filter; when kept, its `builds` row has `frontier`.
- **JSON shape.** `on_frontier` decodes with only `status`; `beaten` with `status` and a non-empty `beaten_by`; in nominal mode no build or anchor has `frontier`, `min_fit_count` or `max_fit_count`.
- **Negative.** `scenarios=foo` and a repeated `scenarios` are input errors (exit 2 in the CLI). An empty value means the default, as for `order`.
- **Help text.** `TestRunCoverageHelp` checks the new key and output lines.

## Out of scope

- The target-fit check against `bikegeo bike` (the next roadmap item).
- σ keys or any box other than the recorded session's.
- Reporting or removing the core's frame rank range.
- Collapsing fork variants of one frame and size into one frontier line.
- At acceptance, the roadmap's Frontier bullet changes "its rank range" to the fit count range, and "Still to add" drops the frontier.
