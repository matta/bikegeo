# Slice 35b: Anchor build and fit overlap in `bikegeo coverage`

Status: Implemented 2026-12-04; awaiting review
Implementer: Medium — specified wiring across compare, query and the CLI; the only new math is set counting over fits the core already tests.
Review: required — it changes the core's hot walk and the order agents read as a ranking.

## Implementation handoff

- **Implementation.** Codex, 2026-12-04. `549d7d6` counts nominal overlap, `fbcb3ed` parses the anchor, and `Report anchor overlap in bikegeo coverage` adds JSON, ordering, caps, help, and documentation.
- **Defaults.** The readout puts the builds that preserve the most anchor fits first because losing a fit the rider may settle on is the comparison an anchor is meant to expose. Stable ties preserve the ordinary coverage order. The query layer applies caps after sorting so the dominance calculation cannot discard a candidate based on the earlier order. An anchor outside the caps is included as an extra build to preserve its inspection link. When it ranks inside the caps it uses an ordinary slot. An anchor requires the three exact row identifiers so it refers to one build at the same seated sag that coverage uses for that row.
- **Verification.** `go vet ./...`, `go test ./...`, and `make pre-commit` passed for each implementation commit. The anchored overlap and worker checks passed under `go test -race`. A full-catalog CLI run with `top=1` returned its leader and the Fenrir L SID anchor, verified both overlap identities, and ran the anchor's `bike_query` through `bikegeo bike`. Unanchored JSON was byte-for-byte identical to the pre-slice build on the default query and a query using both caps. There was no web UI change.
- **Core regression probes.** Counting a union as shared disagreed with direct `Passes` probes. Adding overlap to an unanchored row failed the absence assertion. Changing the count according to the worker setting produced a serial and parallel disagreement. Accepting a missing anchor returned success where the test expected an error.
- **Parser regression probes.** An implicit anchor failed the default assertion. Forwarding the readout caps to the core left caps of 5 and 2 where the anchor test expects all candidates. Accepting partial keys, an invalid frame, an invalid size, an unavailable fork, or a repeated key returned success where the tests expected a keyed `InputError`.
- **CLI regression probes.** Serializing absent metadata emitted `anchor: null`, and renaming `shared` failed the JSON key assertion. A wrong anchor total disagreed with the ordinary build row. Sorting by total fits defeated the overlap ordering, and reversing the input order defeated the tie check. Dropping the anchor at the caps left only one build. Wrong exit handling produced 1 for invalid query keys and 2 for the anchor missing through the frame hook.
- **Deviations and open issues.** The pure-core import allowlist now includes `math/bits` for the population count. The required review and acceptance cleanup are pending.

## Goal

Let an agent ask what one build reaches that another doesn't. `bikegeo coverage` gains an optional anchor build. When it's given, each build reports the nominal fits only the anchor reaches, only this build reaches, and both reach, and the list runs fewest anchor-only fits first. This is the roadmap's anchor and overlap item under Comparison tooling in [DESIGN.md](DESIGN.md#2-active-roadmap).

## Matt's choices (settled 2026-12-04)

- **Caps follow the anchored order.** With an anchor, every build is sorted by fewest anchor-only fits, then by the unanchored order (most fits, then frame, size and fork). `top` and `top_per_frame` apply to that order. The anchor is always kept.
- **One slice,** about three commits.

## Laws and code relied on

- **Which fits pass:** `FramesetReach.walk` in `internal/compare/coverage.go` already decides every fit of a scenario. It keeps only counts today.
- **Fork sag:** coverage places each fork at its own sag, so the anchor is the catalog row at that sag, and its `bike_query` rebuilds it exactly as other builds' do.
- **Overlap identities:** for anchor fit set A and build fit set B, anchor-only is |A − B|, build-only is |B − A|, and shared is |A ∩ B|. So shared plus build-only is the build's fit count, and shared plus anchor-only is the anchor's. The roadmap's Tests line says the three counts "add up to each build's total". The acceptance cleanup should restate it as these two identities.

## Design

- **Core: nominal pass set.** The walk records which fits pass in the nominal scenario, as a bit set indexed by saddle position, then hand offset, the order the walk already uses. Other scenarios stay count-only.
- **Core: anchor.** `CoverageRequest.Anchor` is an optional `RowKey`. When it's set, `CompareCoverage` covers the anchor row first, then compares each row's nominal pass set with the anchor's and keeps only the three counts, on `CoverageRow` as an `AnchorOverlap` value that's absent when there's no anchor. Each row's own set is dropped once it's counted, so memory doesn't grow with the catalog. An anchor that names no row is an error.
- **Non-obvious default, for your veto: anchored order and caps live in the query layer.** The core's job is dominance ranking. Anchored order is a readout choice. So with an anchor, `ParseCoverage` asks the core to keep every row (caps 0). `ResolveResult` stable-sorts the core's most-fits-first list by anchor-only fits, applies `top` and `top_per_frame`, and keeps the anchor even when the caps would drop it. Unanchored output stays exactly as in Slice 35a.
- **Query.** `anchor_frame`, `anchor_size` and `anchor_fork` must come together. `anchor_fork` is the fork ID a build reports, which is valid on that frame. A partial set, an unknown frame, a size the frame lacks, or a fork the frame doesn't offer is an `*InputError` naming the key.
- **Result.** When anchored, a top-level `anchor` gives the anchor's frame, size, fork and fit count, and each build carries `anchor_only`, `build_only` and `shared`, grouped so they're absent when unanchored. The anchor also appears as an ordinary build in the list.
- **Help and README** describe the three keys, the anchored order, and that the anchor survives the caps.

## Commits

1. **Count nominal fit overlap with an anchor row.** Pass set in the walk, `CoverageRequest.Anchor`, `AnchorOverlap`, core tests.
2. **Parse the coverage anchor.** The three keys and their rejections.
3. **Report anchor overlap in `bikegeo coverage`.** Anchored order and caps, the JSON fields, help text and README.

Each commit passes `make pre-commit`.

## Tests

- **Brute-force overlap (independent check):** on a coarse neighborhood, for two framesets, list every fit's BRP and grip and test each with `FramesetReach.Passes`, which doesn't use the walk's last-stem shortcut. The three counts from those sets must equal the core's.
- **Identities:** for every row of a small catalog run, shared plus build-only equals its fit count, and shared plus anchor-only equals the anchor's.
- **Anchor against itself:** zero anchor-only, zero build-only, shared equal to its fit count.
- **Unanchored rows** carry no overlap, and Slice 35a's CLI tests pass unchanged.
- **Worker count** doesn't change any overlap count.
- **Anchored order:** anchor-only fits never decrease down the list, and within equal anchor-only counts, fit counts never increase.
- **Anchor kept:** with `top=1`, and separately `top_per_frame=1`, on a fixture where another build sorts ahead of the anchor, the anchor is still in the list.
- **Rejections (negative cases):** each partial set of anchor keys, an unknown frame, a missing size, and a fork the frame doesn't offer are `*InputError`s naming their key, with exit 2 from the CLI. An anchor that names no row, through the test frame hook, exits 1.

## Out of scope

- Anchor overlap in the uncertainty scenarios.
- Handling and fork readouts, and differences from the anchor.
- The `fork` filter and keeping an anchor the filter would exclude.
- Saddle range, landmarks and hand shortfall.
- Any change to `/compare` or the web.

### Review (Claude Opus 5.5, 2026-12-04)

Ready for acceptance once the uncommitted review fixes below are committed. Diff-only review of `549d7d6..550a474` against the plan. The core and query code is correct: the anchor is covered first and its set of passing fits shared read-only, each row's set is dropped after counting, the overlap identities hold, and the anchored sort is stable over the core's order.

- **Fixed: tests depended on catalog geometry.** `TestRunCoverageAnchorOrder` and `TestRunCoverageAnchorSurvivesCaps` needed the real Fenrir rows at a hand-picked target to fall in a particular order. One required the rigid L to lead and the anchor to come second. Any Fenrir, SID or default-hardware change could break them without a bug. Replaced by `TestCoverageAnchoredOrderAndCaps` in `internal/query`, which passes synthetic rows to `ResolveResult` and checks orders worked out by hand from the rule. Failure evidence: keeping the anchor only within the caps failed `top=1` and `top_per_frame=1`; sorting by fit count failed the uncapped order; letting the anchor skip its cap slot failed `top=2`.
- **Fixed: parser tests named catalog IDs.** `TestParseCoverageAnchor` and the anchor rejections now find their frame, size, fork, model ID and other frame's fork in the catalog, instead of naming the Fenrir, Lithic and Krampus entries.
- **Fixed: repeated rejection cases.** The CLI rejection test repeated all nine parser anchor cases. It keeps one, which shows that an anchor input error exits 2.
- **Fixed: README held command help and rationale.** The CLI section now gives each command one sentence. `bikegeo coverage --help` lists the output fields and the anchored order, and the reason for that order is in `orderWithAnchor`'s doc comment.
- **Left as is:** the core overlap test's fixture uses test-only frames, so catalog changes can't break it. The CLI tests' `coverageFrames` fixture from Slice 35a still names Fenrir fork IDs, but only to pick rows. Its remaining assertions are relationships: anchor overlap equals its own fit count, `bike_query` round trips, and JSON key names, which are a contract.
