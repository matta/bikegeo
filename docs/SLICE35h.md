# Slice 35h: 1 mm spacer steps

Status: Planned 2026-12-05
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
