# RockShox SID fork measurements

## SID Ultimate 3P D1

RockShox lists these dimensions for the 29-inch SID Ultimate 3P, model `FS-SID-ULT3-D1`, with 35 mm upper tubes and a 15 × 110 mm front axle. The travel setting identifies the correct row. [2024 RockShox Front Suspension Specifications, p. 25](https://www.sram.com/globalassets/document-hierarchy/service-manuals/rockshox/front-suspension/2024-front-suspension-specifications.pdf#page=25)

- **100 mm travel:** 511 mm axle to crown at full extension, 44 mm fork offset
- **110 mm travel:** 521 mm axle to crown at full extension, 44 mm fork offset
- **120 mm travel:** 531 mm axle to crown at full extension, 44 mm fork offset

Matt identified his Fenrir fork as the 110 mm version on 2026-11-29. The owner record supplies the model and serial number. The dimensions come from RockShox. Its table labels the length “axle to crown” without specifying the measurement direction. The Fenrir static prediction used 521 mm parallel to the steerer, before the on-bike check below. `D1` is the chassis generation in the model code. It separates this 35 mm fork from the 32 mm SID SL (`FS-SIDS-…`). "Ultimate" and "3P" describe the damper and trim, not the geometry, so the name leaves them out. [Owner record HM1](../../docs/fit-audit/fenrir-measurements-manual.md#phase-0-fork-identification) · [Fenrir prediction](frame_otso_fenrir_stainless.md#matts-installed-fork)

The on-bike check found the fork resting short of full extension. The 2026-11-30 Fenrir workshop survey (readings taken 2026-11-29 through 2026-12-01) solves a static axle to crown of 514.50 ± 1.2 mm at 1σ, measured parallel to the steering axis from the axle to the crown race seat. That is 6.5 mm short of the published 521 mm. Pulling the bar up while pushing the front tire down extends the fork about 1 cm, so it rests below full extension (HM22). The session applies Matt's 16 mm of seated sag (HM2), 14.5% of the 110 mm travel, from that 514.50 mm resting length, for a dynamic axle to crown of 498.50 mm. [Fork length results](../../docs/fit-audit/fenrir-measurements.md#phase-3-as-ridden-drop-best-installed) · [Survey solver](../../docs/fit-audit/solver/README.md) (`go run ./cmd/geosolve fenrir`) · [Session values](../measurements/fenrir.go) · [Owner records HM2 and HM22](../../docs/fit-audit/fenrir-measurements-manual.md#phase-1-fork-sag)

## The catalog's SID D1 is Matt's fork

Matt's ruling, 2026-12-04: every SID D1 entry derives from his own fork as it rests on the Fenrir, and that resting length, 6.5 mm short of RockShox's figure, is how a D1 rests. A fork variant carries one static length, which both geometry and frame limits use; RockShox's published lengths are not in the catalog. The bench extension past the resting length (HM22) came from pushing the front tire down, which never happens on the trail.

- **Lengths, derived from measured.** 110 mm travel: 514.5 mm static, the 2026-11-30 workshop survey's resting length, read from the session record so it is written once. 100 mm and 120 mm: 504.5 mm and 524.5 mm, the measured length moved by 10 mm per 10 mm of travel, RockShox's published step in the D1 list above (511, 521 and 531 mm). Nobody has converted Matt's fork to 100 or 120 mm or measured it there.
- **Offset:** RockShox's published 44 mm at every travel, as the session records it.
- **Sags.** Each entry is one travel at one seated sag, named `sid_d1_TTT_sagSS`. 100 and 110 mm come at 15% and 20%; 120 mm at 20% only (Matt's ruling, 2026-12-04). Matt's measured 16 mm at 110 mm (HM2) is 14.5%, 0.5 mm from the 15% entry; `/bike` accepts `sag=14.5` to match it.
- **Removed 2026-12-04:** the published-length `sid_d1_110` (521 mm), `sid_d1_110_fenrir` and its sag entries (now the `sid_d1_110_*` entries), the 100 mm `sid_d1_100_fenrir*` entries, and `sid_120` (530 and 534 mm, generation and source unverified).

## No SID SL (Matt's ruling, 2026-12-04)

The catalog models no SID SL, and `sid_100` is retired. Reviewed at ingestion:

- **SID SL E1** (`FS-SIDS-SEL3-E1` and the other E1 SL trims): RockShox lists 511 mm at 100 mm and 521 mm at 110 mm, 44 mm offset, a DebonAir+ spring, 32 mm upper tubes. These are the SID D1's lengths, offset and spring. [2027 RockShox Front Suspension Specifications, p. 23](https://www.sram.com/globalassets/document-hierarchy/service-manuals/rockshox/front-suspension/2027-front-suspension-specifications.pdf#page=23)
- **Older SID SL D1** (`FS-SIDS-*-D1`): 506 mm at 100 mm, 516 mm at 110 mm, 44 mm offset, a DebonAir spring. [2024 specifications, p. 24](https://www.sram.com/globalassets/document-hierarchy/service-manuals/rockshox/front-suspension/2024-front-suspension-specifications.pdf#page=24) (100 mm only) · [2025 specifications, p. 23](https://www.sram.com/globalassets/document-hierarchy/service-manuals/rockshox/front-suspension/2025-front-suspension-specifications.pdf#page=23)
- **Why none:** an SL E1 entry at RockShox's lengths would be the D1 at the published figure, the second length the catalog no longer keeps. If it rests short like Matt's D1, it lands on the D1 entries. Nobody has measured an SL, so an entry would add a duplicate or a guess. The older SL D1 differs from the D1 entries by 1.5 mm.
- **Retired `sid_100`:** its 506 × 44 mm variant was the older SID SL D1 at 100 mm; its 506 × 51 mm variant was the 2017 29-inch SID with the 51 mm offset option ([2017 RockShox specifications, SID table](https://www.sram.com/globalassets/document-hierarchy/service-manuals/rockshox/front-suspension/2017-front-suspension-oil-air-coil-specifications-french.pdf)). Frames that listed it list `sid_d1_100_sag15`. No 100 mm suspension fork with a 51 mm offset remains.

## SID variants in the catalog

The catalog's SIDs are exactly these D1 entries. The identifiers in [forks.go](forks.go) group forks by travel. A model year and wheel size matter when choosing a specification for a particular fork.

- **`sid_d1_100_sag15`:** 100 mm travel, 504.5 mm static, 44 mm offset, 15% sag (dynamic 489.5 mm). Derived from Matt's fork.
- **`sid_d1_100_sag20`:** 100 mm travel, 504.5 mm static, 44 mm offset, 20% sag (dynamic 484.5 mm). Derived from Matt's fork.
- **`sid_d1_110_sag15`:** 110 mm travel, 514.5 mm static, 44 mm offset, 15% sag (dynamic 498.0 mm). Matt's fork as measured. [Session values](../measurements/fenrir.go)
- **`sid_d1_110_sag20`:** 110 mm travel, 514.5 mm static, 44 mm offset, 20% sag (dynamic 492.5 mm). Matt's fork as measured. [Session values](../measurements/fenrir.go)
- **`sid_d1_120_sag20`:** 120 mm travel, 524.5 mm static, 44 mm offset, 20% sag (dynamic 500.5 mm). Derived from Matt's fork.
