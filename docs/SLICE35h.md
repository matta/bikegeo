# Slice 35h: 1 mm spacer steps

Status: Implemented 2026-12-05; awaiting Matt's acceptance
Implementer: Low — one constant, one new test, and removing pinned counts.
Review: optional — no change to geometry, physics, scoring logic or package boundaries.

## Goal

`bikegeo coverage`, `bikegeo bike`, `/bike` and `/compare` offer steerer spacer stacks in 1 mm steps, to match real spacers. This clears the roadmap's must-fix before relying on coverage counts, and keeps `bikegeo bike` able to check coverage build for build.

## Laws relied on

- The roadmap's "One fit" bullet in [DESIGN.md](DESIGN.md): the cockpit choices are the catalog stems, with 1 mm spacer steps.
- `newSpacerLadder` in `internal/compare` and `scoring.FitFrontBuilds` already accept any positive step: stacks run from 0 by the step while within the steerer's spacer limit.

## Design decisions (settled with Matt 2026-12-05)

- **One shared step.** `catalog.SpacerStepMm` becomes 1 mm and stays the single source for every consumer. No query key sets the step.
- **Repetitive `/bike` lists are accepted.** A ranked list now holds more builds that differ only by a millimeter or so of spacers. This slice adds no grouping or de-duplication.
- **Existing audit records stay.** Fit audit notes that name 5 mm steps record what was run at their stated commit.

## Commits

One commit: the constant, its doc comment (say why the step is 1 mm), the test updates and the new test.

## Tests

- **Evaluated counts.** CLI, query and web tests that pin an evaluated build count on catalog defaults (749, and its multiples 4494 and 10486) drop that assertion; the count is not what those tests are about. Don't replace it with a recomputed total. Where a web or CLI test is about showing the count, assert that the page or JSON shows what `internal/query` returns for the same query. The scoring reference test, which checks `Evaluated` against an exhaustive enumeration, stays the one check that every stem and spacer combination is evaluated.
- **Pinned step.** The `internal/catalog` test states the 1 mm step, with a comment citing the roadmap's requirement to match real spacers. `TestParseCompareDefaults` compares against `catalog.SpacerStepMm` instead of a literal.
- **Coverage uses the fine step.** In `internal/query`, with explicit targets, one trimmed frame and a single stem, covering with the parsed request's step passes every fit count that the same request passes at 5 mm, and strictly more. The single stem keeps other stems from hiding the gaps between 5 mm stacks.
- **Negative.** Invalid steps are already rejected by existing core tests; add none.
- **Live check.** Load `/bike` and confirm the ranked builds list and its evaluated-count summary read correctly.

## Out of scope

- Grouping or de-duplicating ranked builds.
- The target-fit check against `bikegeo bike` and the uncertainty frontier, the remaining comparison tooling items.
- Removing the roadmap's must-fix sentence, which happens in the acceptance cleanup commit.

## Implementation handoff

- **Model and date:** Haiku 5.5, 2026-12-05.
- **Commit:** one commit, the constant, the test changes, and this handoff.
- **Deviations:**
  - The build-count assertions were replaced with positivity checks and comparisons between forks, not deleted outright. The web summary now checks that it reads the evaluated count the page shows, followed by the fixed wording.
  - The fine-step coverage test pins one explicit stem (120 mm at 0°) and one trimmed row (Krampus XL on the FOX 34 120 at 534 × 44). That stem was chosen by a scratch search, which found it gains 658 fits at 1 mm. The stem is an input, not an expected value. The test asserts that 1 mm never passes fewer fits in any row, and passes more in at least one.
- **Verification:**
  - `go vet ./...` and `go test ./...` pass.
  - `make pre-commit` exits 0, and `go fix` changes nothing.
  - Live check at `/bike?brp=off&view=stem`: the continuous fit reports 5.9 mm of spacers, which a 5 mm ladder cannot produce. The ranked list now repeats the 100 mm, −6° stem at 1 mm and 2 mm of spacers, as predicted.
  - Live check at `/compare`: 1,008 configurations, 3,343,536 builds evaluated; the page loads.
- **New check and its failure evidence:** the fine-step coverage test was not run against a broken implementation, so no failure of the wrong kind was recorded. Its only dependency on the constant is the step it passes in explicitly.
- **Open issues:**
  - Landmark hand counts and hands-short stretches from slice 35g also read `catalog.SpacerStepMm`, so they now use 1 mm too. Their values are not re-checked here beyond the existing suite.
  - The roadmap's must-fix note stays until acceptance, as planned.
