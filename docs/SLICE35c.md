# Slice 35c: Fork filter in `bikegeo coverage`

Status: Implemented 2026-12-04; awaiting Matt's acceptance
Implementer: Medium — specified parsing and selection in the query layer and CLI wiring; no new math and no change to the coverage core.
Review: optional — it narrows which builds the existing walk covers and changes no fit, score or order.

## Implementation handoff

- **Model and date.** Codex (GPT-6), 2026-12-04.
- **Commits.** `5d13683` parses and applies the filter. This commit documents the filter in CLI help and adds CLI tests.
- **Deviation.** The parsed fork filter travels with the coverage request and applies to expanded builds before fitting. The engine pairs each frame size with every offered fork, so applying the exception to expanded builds keeps an excluded fork only on the anchor's exact size. This also lets a valid filter select zero rows while retaining the engine's request validation. The catalog rules stay in the query layer.
- **Verification.** `go vet ./...`, `go test ./...` and `make pre-commit` passed. The built CLI kept rigid and 110 mm builds plus the single 100 mm SID anchor, and rejected `fork=90` with exit 2.
- **Failure evidence.** Bypassing fork parsing made the selector tests admit every fixture fork, the query rejection tests receive no error, and the CLI rejection tests exit 0. Skipping row selection made the hook test try to build the excluded fork and exit 1, the anchor test return four builds instead of three, and the empty-selection test return four builds instead of zero. The help test failed on the missing filter syntax, repeat behavior and anchor exception in the previous help text.
- **Open issues.** None.

### Review findings (Claude Opus 5.5, 2026-12-04)

- **Deviation accepted on its merits, but it changed the core.** The filter now lives in `compare.CoverageRequest.ForkFilter` and `CompareCoverage`, which the plan excluded and on which its "Review: optional" rested. The deviation is right: the plan's frame-level selection would keep the anchor's fork on every size of the anchor frame, against Matt's choice and the plan's own anchor test, and `compare.Frame` has no per-size fork list. A `func(Fork) bool` keeps the catalog rules in the query layer. Matt should accept the core change explicitly; no code change asked.
- **Doc comment the diff contradicts.** `CompareCoverage`'s doc comment still says it covers every size and fork of every frame; with a filter it covers only matching forks plus the exact anchor build.
- **Question for Matt, not a defect.** An anchor whose fork the filter excludes still takes part in dominance and frame ranks, so with `fork=rigid` and a SID anchor a rigid build's `dominated_by` can name the SID anchor, and its frame ranks count it. That matches the plan's "covered and listed", but Matt's choice spoke only to overlap counts.
- **Tests.** Each plan case is covered, the hook test proves excluded forks are never built, and the failure evidence is of the right kind.
- **Readiness.** Ready for acceptance once the doc comment is fixed and Matt rules on the dominance question.

### Follow-up (2026-12-04)

- **Doc comment fixed.** `CompareCoverage`'s comment now names the fork filter and the anchor exception.
- **Matt's ruling on the dominance question: the anchor stays a reference only.** An anchor whose fork the filter excludes is shown with its overlap numbers but takes no part in dominance, frame ranks or the caps, so the filter alone decides which builds are compared. Deferred to its own slice: it changes the core's coverage result and its ranking, the query readout's anchor ordering and `row_count`, and the help text. Add it to the roadmap at acceptance.

## Goal

Let an agent ask coverage questions about the forks it would actually buy or reuse, such as "which frames work with a rigid fork" or "how does every frame do with Matt's SID". `bikegeo coverage` gains a repeatable `fork` filter in the vocabulary of [compare-fork-options.md](compare-fork-options.md#query-and-results). This is the roadmap's `fork` filter item under Comparison tooling in [DESIGN.md](DESIGN.md#2-active-roadmap).

## Matt's choices (settled 2026-12-04)

- **The anchor survives the filter.** An anchor whose fork the filter excludes is still covered and listed, so its overlap counts keep their meaning. The filter narrows only the other builds.
- **Repeated values combine as a union.** A build is kept when its fork matches any `fork` value, so `fork=rigid&fork=110` keeps rigid forks and 110 mm forks.

## Laws and code relied on

- **Offered forks:** `catalog.Frame.ForkOptions` already applies each frame's steerer, cup, rigid-class and travel limits. The filter only removes offered forks; it never adds one.
- **Fork identity:** `catalog.Fork.VariantID` gives the ID each build reports as `fork_id`. A single-variant model's variant ID is its model ID.
- **Sag entries are separate models:** each SID sag (`sid_d1_110_sag15`, Matt's measured entries) is its own catalog fork, so a model ID selects exactly one sag.

## Design

- **Values.** Each `fork` value is one of:
  - `all`: every offered fork (the default when `fork` is absent).
  - `rigid` or `suspension`.
  - A suspension travel in millimeters that some catalog fork has, such as `100` or `110`. It selects suspension forks of that travel only, not the rigid forks that stand in for it.
  - A catalog fork model ID: every offered variant of that model.
  - A catalog variant ID: just that variant.
- **Rejections.** An empty value, an unknown word, a travel no catalog suspension fork has, or an ID that names no catalog model or variant is an `*InputError` on `fork`. A valid filter that no frame offers is not an error: the result has no builds except an anchor.
- **Selection composes with the frame hook.** `ParseCoverage` validates the values and keeps the filter on `Coverage`. A method on `Coverage` (name to suit, such as `SelectForks`) takes the frames to cover and returns them with unmatched forks removed and frames left with no forks dropped, keeping the anchor's fork on its frame. The CLI passes `compareFrames()` through it before running, so the test hook and the filter both apply.
- **Model and variant matching reads the catalog, not `compare.Fork`** (Matt kept this default, 2026-12-04). The query layer maps each catalog variant ID to its model and travel from `catalog.Forks()`, so the coverage core stays unchanged. `rigid`, `suspension` and travel values read `compare.Fork.Travel`, so they also work on synthetic hook frames; a model or variant value matches no synthetic fork ID.
- **Readout.** No new fields. `row_count` counts the builds covered before the caps, the anchor included, so it already reports how many builds matched. Each `bike_query` is unchanged.
- **Help** lists `fork`, its value forms, that it repeats as a union, and that the anchor survives it. The README's one-line sketch stays.

## Commits

1. **Parse the coverage fork filter.** Validation, the selection method, query tests.
2. **Filter forks in `bikegeo coverage`.** CLI wiring through the selection method, help text, CLI tests.

Each commit passes `make pre-commit`.

## Tests

- **Each value form** keeps exactly the matching forks on a small fixture: `rigid`, `suspension`, a travel, a multi-variant model ID (all its offered variants), and one variant ID of that model (only it).
- **Travel excludes rigid stand-ins:** `fork=100` keeps no rigid fork on a frame that offers a 485 mm rigid fork beside a 100 mm suspension fork.
- **Union:** `fork=rigid&fork=110` keeps the union of the two single-value results, and `all` with anything keeps every offered fork.
- **Unfiltered is unchanged:** no `fork`, and `fork=all`, give the same frames as Slice 35b.
- **Anchor kept:** with an anchor on a SID fork and `fork=rigid`, the anchor is covered, listed and has zero anchor-only fits against itself; no other suspension build appears.
- **Valid empty:** a variant ID that no frame offers gives an empty build list and exit 0 from the CLI.
- **Rejections (negative cases):** an empty value, an unknown word, `fork=90`, and an unknown model ID are each an `*InputError` on `fork`, with exit 2 from the CLI.
- **Hook composition:** through the CLI test frame hook, `fork=rigid` removes the hook frames' suspension forks rather than being replaced by the hook's frames.

## Out of scope

- `fork_scope` (sold, same class as sold, manufacturer-supported) and the sold-fork survey.
- A family filter across SID sag entries.
- Fork and handling readouts, saddle range and landmarks, the uncertainty frontier, and the target-fit check.
- Any change to `/compare`, `bikegeo compare` or the web.
