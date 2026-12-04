# Slice 34a: One static A2C per fork, and the SID D1 set from Matt's fork

Status: Implemented 2026-12-04; awaiting Matt's acceptance
Implementer: Medium — specified catalog and model changes across several files; no geometry or scoring math.
Review: required — frame limits change rule, so which builds every page offers changes.

## Implementation handoff

- **Model and date:** Claude Opus 5.5, 2026-12-04, with a self-review of the whole diff.
- **Commits:** `cbad282` one static A2C per fork; `3b45f11` the SID D1 set; `3981e5e` literal static and dynamic pins for each D1 entry (Matt asked for these during implementation); a last commit drops stale "published" wording from fork comments and records this handoff.
- **Deviations:** the extra pin commit. `FenrirSession.ForkSeatedSagMm` was removed, as planned, since only the 16 mm entry read it.
- **Verification:** `make pre-commit` passes after each commit. Mutation checks on `TestSidD1Set`: an 11 mm travel step fails three entries; a 21% sag fails the ID check. The old limit test, which expected a 515 mm maximum to reject the 514.5 mm fork, now checks it admits at 515 mm and rejects at 514 mm.
- **Pins:** forks 22 to 20; fork-list placements 1270 to 1280 (commit 1, D1 100 on the Cutthroat) then 1154; default frame's fork setups 19 to 16; `/bike` "all forks" evaluated builds 14231 to 11984. No top-ranked build changed.
- **Open issues:** a `/compare` fork cell repeats the sag ("RockShox SID D1 110mm, 15% sag (from Matt's fork), 15% sag (498/44)"), because the name must carry the sag to tell the `/bike` options apart.

## Goal

The first half of the roadmap's "Coherent SID set" in [DESIGN.md](DESIGN.md#2-active-roadmap). A fork variant carries one static A2C, chosen at ingestion, and every SID D1 entry derives from Matt's measured fork. Slice 34b, planned after this one, models the SID SL and replaces `sid_100`.

## Matt's rulings (2026-12-04)

- **One static A2C.** The model has no "measured versus published" A2C. Geometry and frame limits use the same static length, so a fork can't be placed at one length and judged at another.
- **The D1 is Matt's fork.** His SID Ultimate 3P D1 110 mm rests at 514.5 mm static on the Fenrir (2026-11-30 workshop survey), short of RockShox's 521 mm. That is how a D1 rests. The 100 mm and 120 mm entries are 10 mm shorter and longer, RockShox's published difference between travels (511, 521 and 531 mm).
- **Frame limits use that length.** The bench extension past the resting length (HM22) came from pushing the front tire down, which never happens on the trail.
- **IDs and sags.** `sid_d1_TTT_sagSS`: `sid_d1_100_sag15`, `sid_d1_100_sag20`, `sid_d1_110_sag15`, `sid_d1_110_sag20`, `sid_d1_120_sag20`. No 15% entry at 120 mm.
- **Removed:** the published-length `sid_d1_110`, every `sid_d1_*_fenrir*` entry (including the 16 mm entry) and the unverified `sid_120`.
- **Provenance stays clear.** Each entry's record says its length derives from Matt's measured fork.

## Laws and rules relied on

- **Frame limits:** `ForkLimits.Admits` in `internal/catalog/fork_limits.go` judges a variant. It now reads `StaticA2cMm` directly.
- **Own sag:** `Fork.EffectiveSeatedSagPct` (Slice 33) places each entry at its sag. Every D1 entry sets its sag explicitly, so the ID and the value can't disagree.
- **Single source:** the 110 mm length and offset are read from `measurements.Fenrir2026_11_30()`, so they stay written once.

## Design

- Delete `ForkVariant.PublishedA2cMm` and `ratedA2cMm`.
- One constructor builds every D1 entry from travel and sag, deriving ID, name and static length, so the five entries can't drift apart. The 10 mm step is one named constant whose comment cites RockShox's 511/521/531 mm.
- Frames that listed `sid_d1_110` list `sid_d1_110_sag15`; the Fenrir drops its separate listing of the measured fork. The El Jefe lists `sid_d1_120_sag20` instead of `sid_120`. A listed fork only unlocks its travel, so the other sag at that travel is still offered as a compatible fork.
- `FenrirSession.ForkSeatedSagMm`, added only to feed the 16 mm entry, goes if nothing else reads it.
- Dated fit-audit records keep their historical query strings: they record exact inputs at the time. Live guidance (`compare-fork-options.md`, frame and fork source records) moves to the new IDs.

## Commits

1. **One static A2C per fork.** Remove `PublishedA2cMm` and `ratedA2cMm`; limits read `StaticA2cMm`. Ranking pins move where a Fenrir-derived SID now passes a limit it failed before (the D1 100 on the Cutthroat); the commit message says why.
2. **Rebuild the SID D1 set from Matt's fork.** Replace the D1 and `sid_120` entries with the five `sid_d1_TTT_sagSS` entries, update frame listings, `fork_rockshox_sid.md`, the affected frame source records, live docs and pins, following the [ingest-fork](../.agents/skills/ingest-fork/SKILL.md) skill.

## Tests

- **One A2C:** the D1 100 (504.5 mm) is offered on the Salsa Cutthroat (506 mm maximum) and the Fargo (511 mm).
- **D1 set:** exactly five `sid_d1_` entries; each ID's travel and sag equal the entry's travel and effective sag; static lengths 504.5, 514.5 and 524.5 mm, all at 44 mm offset; the 110 mm length equals the Fenrir session's.
- **Dynamic A2C** through `bikegeo bike` and the `/compare` row: 489.5 and 484.5 mm at 100 mm, 498.0 and 492.5 mm at 110 mm, 500.5 mm at 120 mm.
- **Removed IDs:** `fork=sid_d1_110`, `fork=sid_d1_110_fenrir` and `fork=sid_120` are rejected as unknown forks.
- **No 15% at 120 mm:** no `sid_d1_120_sag15`.

## Out of scope

- **The SID SL and `sid_100`:** Slice 34b, with Matt's review at ingestion.
- **Other forks' sources:** Fox and Pike entries stay as they are.
