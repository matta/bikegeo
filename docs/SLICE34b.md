# Slice 34b: Retire `sid_100`; no SID SL

Status: Implemented 2026-12-04; awaiting Matt's acceptance
Implementer: Low — catalog listing swap, pins and source records; no model change.
Review: optional — the D1 100 entry already exists and is already offered wherever 100 mm is unlocked; this changes which fork frames list.

## Implementation handoff

- **Model and date:** Claude Opus 5.5, 2026-12-04.
- **Commits:** one, retiring `sid_100`, with this handoff.
- **Deviations:** 11 frames listed `sid_100`, not ten. Comments that counted fork models ("The 20 fork models") are reworded without counts, at Matt's request, so they can't go stale.
- **Verification:** `make pre-commit` passes. `TestSidD1Set` now also fails if any `sid_` entry outside the five D1 entries appears, or if any of the 11 frames stops listing `sid_d1_100_sag15`.
- **Pins and fixtures:** forks 20 to 19; fork-list placements 1154 to 1008; default frame's fork setups 16 to 14; `/bike` "all forks" builds 11984 to 10486. Tests that used `sid_100-506x44` as a generic suspension fork use `sid_d1_100_sag15`, 1.5 mm shorter: their A2C readouts drop 1.5 mm, and the Havok L's default-fork geometry pins move (wheelbase 1127.8 to 1127.2 mm, leveled reach 393.4 to 394.2 mm). The Havok gate-tradeoff test's BRP X target moves from −213.5 to −212.5 mm so it again sits just past rail travel (0.27 mm beyond the 10 mm gate at full rail).
- **Open issues:** none.

## Goal

Finish the roadmap's "Coherent SID set" in [DESIGN.md](DESIGN.md#2-active-roadmap): the catalog's SIDs become exactly the five D1 entries derived from Matt's fork.

## Matt's ruling (2026-12-04), after the review pause

- **No SID SL entry.** RockShox's 2027 Front Suspension Specifications, p. 23, list the SID SL E1 (all trims) at 511 and 521 mm for 100 and 110 mm, 44 mm offset, with a DebonAir+ spring, the same as the SID D1. An SL entry at those lengths would be the D1 at RockShox's figure, the second length Slice 34a removed; if it rests short like Matt's D1, it lands on the existing entries. Without a measured SL, an entry adds a duplicate or a guess.
- **`sid_100` goes,** both variants: 506 × 44 mm (the older SID SL D1, 2024 spec p. 24) and 506 × 51 mm (the 2017 SID). Frames that list it list `sid_d1_100_sag15` instead.

## Design

- Delete `sid100` from `forks.go` and `Forks()`.
- Every frame listing `sid100` lists `sidD1_100Sag15` in its place. The listing unlocks 100 mm travel and the 485 rigid class as before. The D1 100's 504.5 mm static length fits the two frames with a suspension A2C maximum: the Salsa Cutthroat (506 mm) and the Fargo (511 mm).
- The SID source record records the SL review, its figures and the ruling. Frame source records name the new listing. Dated fit-audit records and legacy notes keep their historical IDs.
- The catalog no longer has a 51 mm-offset suspension fork at 100 mm. The Fox 34 keeps 51 mm variants at 120 and 130 mm, so the Krampus, whose maker caps suspension at 550 × 51 mm, still has one.

## Commits

1. **Retire `sid_100`.** The listing swap, the fork deletion, test fixtures and pins (the commit message says why each moved), and the source records.

## Tests

- No catalog fork has an ID starting `sid_` other than the five `sid_d1_` entries.
- Each frame that listed `sid_100` lists `sid_d1_100_sag15`, and the Cutthroat and Fargo still offer it.
- `fork=sid_100-506x44` is rejected as an unknown fork.

## Out of scope

- Other forks' sources (Fox, Pike).
- `bikegeo coverage`: the next roadmap item.
