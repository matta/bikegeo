# Slice 35a: Bare `bikegeo coverage` command

Status: Implemented 2026-12-04; awaiting Matt's acceptance
Implementer: Medium — specified query and CLI wiring across a few files, reusing compare's parsing and the tested coverage core; no geometry or scoring math.
Review: optional — no math, scoring, or package-boundary change; the one silent risk (coverage installing different hardware than compare) has its own test.

## Implementation handoff

- **Model and date** Codex (GPT-6), 2026-12-04.
- **Commits** `caec81c` shares the hardware defaults, `aea07b9` parses the coverage query, and `Add bikegeo coverage` delivers the CLI and this handoff.
- **Deviations** None. Coverage reports collapsed or non-finite fit distances as input errors so the CLI can distinguish them from internal failures.
- **Verification** `go vet ./...`, `go test ./...`, and `make pre-commit` passed. A full-catalog CLI run returned every build in descending fit-count order, and its first `bike_query` resolved to the reported frame, size, fork, and sag in `bikegeo bike`.
- **Parser failure checks** An alternate grid step and default cap failed the defaults test. An incremented explicit cap failed the explicit-query test. A changed spacer step failed the hardware parity test. Bypassing key checks made the rejection test receive no error for unknown and repeated keys.
- **Result failure checks** Reversing the row groups made fit counts increase and broke the kept-row comparison. Zeroing reported sag made the bike query round trip disagree on the suspension fork. Inverting `rigid` failed both fork classifications. Disabling indentation failed the JSON output check.
- **CLI failure checks** Removing the tied-leaders note failed the help test. Returning exit 1 for bad input and exit 2 for internal failures failed their respective tests, including the encoder write failure.
- **Open issues** None.

## Goal

Give an agent fit coverage from the CLI, at the nominal target, without writing a Go test. This is the first slice of the roadmap's Comparison tooling item in [DESIGN.md](DESIGN.md#2-active-roadmap). Anchor and overlap counts, the fork filter, the fork and handling readout, saddle range and landmarks, the uncertainty frontier, and a cross-check against `bikegeo bike`'s builds each come in later slices.

## Matt's choices (settled 2026-12-04)

- **Smallest useful command.** Frame, size, fork, sag, rigid flag, fit count and `bike_query` per build. No target-fit cross-check against `bikegeo bike` in this slice.
- **One flat list** of builds, most fits first. Shortlist and frontier fields wait for the uncertainty slice, where dominance means more than "tied for most fits".

## Laws and code relied on

- **Coverage and its order:** `compare.CompareCoverage` in `internal/compare/dominance.go`. With one scenario, every row short of the most fits is dominated by a row that has them, so the shortlist followed by the dominated rows is already most-fits-first with the core's tie-break.
- **Reference grid:** `compare.DefaultNeighborhoodSpec` at 0.1° and 1 mm.
- **Fork sag:** `CatalogFrames` passes each fork's own sag, and `bikegeo bike` defaults `sag` to the same fork's own sag (`TestParseBikeDefaultSagIsForkOwnSag`), so a `bike_query` without `sag` places the fork as coverage did.

## Design

- **Query.** `query.ParseCoverage` accepts `post`, the BRP and HandGrip targets in compare's forms, `top` and `top_per_frame`. Any other key is rejected, as in `ParseCompare`.
- **Non-obvious default:** `top` and `top_per_frame` default to 0 (keep everything), unlike compare's `top_per_frame=1`, as the roadmap specifies. Because the core always keeps shortlist rows, `top=1` can return several builds tied for the most fits; the usage text says so.
- **One source for the hardware.** Coverage installs the post, saddle, rail pitch, stem clamp height, stems, spacer step, handlebar, wheels, upper stack and spacer cap from the same catalog defaults `ParseCompare` uses. Factor those defaults into one helper that both parsers call, so they can't drift apart.
- **Result.** `fit_total` (fits sampled), `row_count` (builds covered before the caps), and `builds`: for each, frame ID, size, fork ID, sag percent, whether the fork is rigid, passing fit count at the nominal target, and `bike_query`.
- **`bike_query`.** Frame, size, fork, post, both targets and `fork_options=selected`, with no fitted settings and no `sag`, so `bikegeo bike` fits the build itself. Coverage rows carry no fitted settings, so this is not compare's `RowBikeURL`. It is a bare query string that `bikegeo bike` accepts.
- **CLI.** `bikegeo coverage [query]` follows `bikegeo compare`'s conventions: help text, indented JSON, exit 2 for bad input, exit 1 for an internal failure. It takes frames through the same `compareFrames` hook so tests can pass a small set.

## Commits

1. **Share compare's catalog hardware defaults.** Behavior-neutral refactor of `ParseCompare`.
2. **Parse the coverage query.** `ParseCoverage` and its `compare.CoverageRequest`, with tests.
3. **Add `bikegeo coverage`.** The result type, `bike_query`, the subcommand, usage text, and the README's CLI section.

Each commit passes `make pre-commit`.

## Tests

- **Parsing:** defaults give the default post, Fenrir targets, the reference grid and a single nominal scenario, and keep everything. Explicit `top` and `top_per_frame` pass through.
- **Same hardware as compare:** for one query, the coverage request's cockpit, wheels and stack limits equal the compare request's.
- **Rejections (negative cases):** an unknown key, a repeated key, an unknown post, a negative `top`, and a malformed target are each an `*InputError` naming that key. Through the CLI they exit 2; so does an extra argument.
- **Order:** on a small frame set, fit counts never increase down the list, and the list holds exactly the core's kept rows.
- **`bike_query` round trip:** `ParseBike` of each build's `bike_query` resolves the same frame, size and fork, with the sag coverage reported.
- **Rigid flag:** true for a rigid fork and false for a suspension fork on the same frame.
- **CLI:** help exits 0; valid output is indented JSON that decodes into the result type.

## Out of scope

- Anchor build and the three overlap counts.
- The `fork` filter and `mark_brp_x` landmarks.
- Fork-as-placed and handling readouts.
- Saddle fore-aft range and where hands fall short.
- `scenarios=uncertainty`, the frontier, and rank ranges.
- Checking that the target fit passes exactly when `bikegeo bike`'s first build reaches it.
- Any change to `/compare` or the web.
