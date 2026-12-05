# Slice 35d: The anchor as a reference in `bikegeo coverage`

Status: Implemented 2026-12-04; awaiting review
Implementer: High — changes which rows the coverage core ranks and how it covers the anchor beside the worker pool, and rewrites the readout's anchor and cap rules.
Review: required — it changes the coverage core's result and the set of rows its dominance and frame ranks cover.

## Implementation handoff

- **Model and date.** Gemini 4 Hydrogen (High), 2026-12-04.
- **Commits.** `26cf7c8` moves the anchor to `CoverageResult.Anchor` in `internal/compare`, reuses it when selected by `ForkFilter`, reports `query.CoverageBuild` (without `overlap`) in `anchor`, and makes anchored caps uniform in `orderWithAnchor`. This commit updates `bikegeo coverage --help` with the query language semantics and adds the CLI tests.
- **Deviations.** None (`query.CoverageResult.Anchor` reuses `*CoverageBuild` with `Overlap: nil`, as the plan suggested).
- **Verification.** `make pre-commit` (`go fix`, `go fmt`, `golangci-lint`, `boundary`, `unsafe-entry`, `md-links`, `go test -v ./...`) and `go test -race ./internal/compare ./internal/query ./cmd/bikegeo` passed. Live CLI checks confirmed `go run ./cmd/bikegeo coverage --help` prints the query roles and anchor rules and `go run ./cmd/bikegeo coverage 'anchor_frame=otso-fenrir-stainless&anchor_size=L&anchor_fork=sid_d1_100_sag20&fork=rigid&top=1'` prints `row_count: 388`, the full `anchor` object (without `overlap`), and `1` rigid build in `builds`.
- **Failure evidence.** Temporarily restoring the old `ForkFilter` exemption failed `TestCompareCoverageExcludedAnchorStaysOutOfRanking` (`RowCount = 13, unanchored filtered = 12`); removing the selected-anchor reuse in `forEachRow` failed `TestCompareCoverageSelectedAnchorCoveredOnceAndRankedNormally` (`anchor fork built 3 times across 2 sizes, want once per size`); restoring the cap exception in `orderWithAnchor` failed `TestCoverageAnchoredOrderAndCaps` under `&top=1` and `&top_per_frame=1` by keeping `binary-havok/S` outside the caps. Running `TestRunCoverageHelp` before updating `coverageUsage` failed on the missing role/AND-OR/anchor-reference lines and the two stale anchor sentences.
- **Open issues.** None.

### Review findings (Claude Opus 5.5, 2026-12-04)

- **No code defects found.** Checked for the usual slips: the anchor read concurrently by workers (read-only after it is covered, so safe), the selected anchor covered twice (reused, and a test proves it), ranks or `DominatedBy` leaking onto `CoverageResult.Anchor` (the ranked row is a copy), off-by-one in the uniform caps, a `null` instead of `[]` for empty `builds`, stale help or doc text (none left outside `DESIGN.md`), and failure evidence of the wrong kind (each failure is a test assertion, not a build error).
- **The plan's goal overstated the anchor's role (planner's error, not the implementation's).** It says the anchor never reorders builds, but the anchor switches the order to fewest anchor-only fits first, so under `top` or `top_per_frame` adding an anchor can change which builds are kept. The help text and `ParseCoverage` say this correctly. The anchor keys therefore still do two jobs, reference and order switch, until an explicit order key exists. At acceptance, the roadmap should say so and list the order key under "Still to add".
- **Handoff provenance.** The handoff names the implementer's tier as High; Matt reports it ran at a mid tier. Correct the record if so.
- **Readiness.** Ready for acceptance.

## Goal

Make every `bikegeo coverage` key do exactly one job, so questions about how keys interact answer themselves. Today the anchor is both a reference and a row that is "always included". That one overlap forces special rules: the anchor survives the fork filter, it takes a cap slot only sometimes, `row_count` counts it, and it takes part in beats and frame ranks against builds the filter chose. After this slice the anchor is only a reference. It is reported in full in its own `anchor` object and never adds, removes or reorders a build. This is the roadmap's first "Still to add" item under Comparison tooling in [DESIGN.md](DESIGN.md#2-active-roadmap), widened by Matt's choices below.

## Matt's choices (settled 2026-12-04)

- **One role per key.** Each coverage key is exactly one of:
  - a **filter**, which removes builds (`fork`);
  - a **reference**, which adds readout fields but never adds, removes or reorders builds by itself (the anchor keys);
  - a **setting**, which changes how every build is fitted (`post`, the targets);
  - a **limit**, which cuts the ordered list (`top`, `top_per_frame`).
  Different filter keys combine with AND, and repeats of one filter key combine with OR. Order is not a key yet: it is most fits first, or fewest anchor-only fits first when there is an anchor.
- **The anchor is reported in full in its own object.** The top-level `anchor` carries the same build fields as a row, `bike_query` included, whenever an anchor is given, whatever the filter or caps keep.
- **A selected anchor is also an ordinary row.** When the filter selects the anchor build, it also appears in `builds` like any other build, with zero anchor-only fits, and takes a cap slot by its position. The duplicate is deliberate: removing it would bring back an anchor exception in the filter.
- **One anchor, not a list.** Several anchors would need per-anchor overlap on each build: a feature of its own, out of scope.

This replaces the 2026-12-04 choice that an anchor "survives the filter" as a covered and listed build. Its purpose, overlap numbers that keep their meaning, holds unchanged: overlap is computed against the anchor's passing fits whether or not the filter selects it.

## Laws and code relied on

- **Overlap:** `CompareCoverage` covers the anchor first and shares its nominal passing fits read-only with the workers; each row's `AnchorOverlap` comes from those fits. Shared plus build-only equals the build's fit count, and shared plus anchor-only equals the anchor's.
- **Ranking:** `rankCoverage` sets frame ranks, splits rows by `Dominates`, and prunes over exactly the rows it is given.
- **Anchor validity:** `parseCoverageAnchor` already rejects an anchor whose frame, size or fork names no offered build, independent of the filter.
- **Anchored readout:** `Coverage.orderWithAnchor` sorts by anchor-only fits, stable over the core's most-fits-first order, and applies the caps in that order.

## Design

- **Core.** `CoverageRequest.Anchor` becomes a reference only:
  - The fork filter applies to every expanded row, the anchor's included; the anchor exemption goes.
  - `CompareCoverage` finds the anchor among the unfiltered expanded rows, covers it once, and reports it in a new `CoverageResult` field (name to suit, such as `Anchor *CoverageRow`). When the filter also selects it, the row in the ranked set reuses that coverage rather than covering the build twice.
  - The reported anchor carries its key, sag, rigid flag and scenario counts. Its frame ranks and `DominatedBy` are left zero: they belong to rows. Its own `AnchorOverlap` is all shared, as today.
  - `rankCoverage` sees only the filtered rows, so `RowCount`, dominance, `DominatedBy` and frame ranks never involve an anchor the filter excluded. An anchor that names no expanded row is still an error.
  - Doc comments on `CoverageRequest.Anchor`, `ForkFilter`, `CoverageResult` and `CompareCoverage` state these rules.
- **Readout.**
  - `CoverageResult.Anchor` in `internal/query` reports the anchor with the build fields (`frame_id`, `size`, `fork_id`, `sag_pct`, `rigid`, `fit_count`, `bike_query`), reusing `CoverageBuild` if that reads cleanly. The anchor object omits `overlap` (Matt confirmed 2026-12-04): against itself it is always zero anchor-only, zero build-only and all shared, which its `fit_count` already says.
  - `orderWithAnchor` applies the caps uniformly. The exception that keeps the anchor outside the caps goes, since its `bike_query` now lives in the `anchor` object.
  - `row_count` counts the builds the filter selected, before the caps.
  - The one-role-per-key rule and the AND/OR rule go in `ParseCoverage`'s doc comment, where the keys are parsed.
- **Help.** States that the anchor is a reference reported in `anchor`, and appears in `builds` only when the filter selects it. Drops the sentences on the anchor surviving the filter and taking a cap slot only within the caps.
- **Unanchored queries are unchanged.**

## Commits

1. **Report the coverage anchor beside the ranked rows.** Core and readout together, since the readout reads the anchor from the core result; existing tests that relied on the old anchor rules are updated in the same commit.
2. **Document the anchor as a reference.** Help text and the new CLI tests.

Each commit passes `make pre-commit`.

## Tests

- **Core: an excluded anchor stays out of the ranking.** On a fixture where the anchor would dominate the filtered rows, with a filter that excludes it: the shortlist and every `DominatedBy` omit it, `RowCount` counts only filtered rows, frame ranks match an unanchored run over the same filter, and the reported anchor and every row's overlap match an unfiltered anchored run.
- **Core: a selected anchor is covered once and ranked normally.** Its row in the ranked set equals the reported anchor's coverage and has all-shared overlap.
- **Anchor never changes which builds appear:** with no caps, the set of build keys and `row_count` are the same with and without the anchor, filtered and unfiltered.
- **Filter excludes the anchor:** with a SID anchor and `fork=rigid`, `builds` holds only rigid builds, the `anchor` object has the SID build's fields and a `bike_query` equal to the one an unfiltered run gives that build, and each rigid build's overlap equals its unfiltered overlap.
- **Filter selects the anchor:** it appears once in `builds` with zero anchor-only fits, and also in `anchor`.
- **Caps are uniform:** an anchored `top=1` returns exactly one build, and an anchor ranked outside the caps is absent from `builds` but present in `anchor`.
- **Valid empty with an anchor:** a filter that no frame offers gives empty `builds`, `row_count` 0 and a full `anchor`, exit 0.
- **Negative cases:** an anchor that names no offered build is still an `*InputError` on its key, exit 2; an anchor whose fork the filter excludes is not an error.
- **Help** names the `anchor` object and the selected-anchor rule.

## Acceptance cleanup

The roadmap's "Inputs" line still says the anchor is always listed and becomes a reference only when the filter excludes its fork. At acceptance it states the anchor is a reference reported in `anchor`, and the first "Still to add" item is removed.

## Out of scope

- Several anchors, or per-anchor overlap.
- Splitting `fork`'s value forms (classes, travels, IDs) into separate keys.
- Applying the one-role-per-key rule to `bikegeo compare` or the web query.
- An explicit order key, the uncertainty frontier, and the other "Still to add" readouts.
