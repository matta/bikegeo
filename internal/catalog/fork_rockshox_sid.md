# RockShox SID fork measurements

## SID Ultimate 3P D1

RockShox lists these dimensions for the 29-inch SID Ultimate 3P, model `FS-SID-ULT3-D1`, with 35 mm upper tubes and a 15 × 110 mm front axle. The travel setting identifies the correct row. [2024 RockShox Front Suspension Specifications, p. 25](https://www.sram.com/globalassets/document-hierarchy/service-manuals/rockshox/front-suspension/2024-front-suspension-specifications.pdf#page=25)

| Travel | Axle to crown at full extension | Fork offset |
| --- | --- | --- |
| 100 mm | 511 mm | 44 mm |
| 110 mm | 521 mm | 44 mm |
| 120 mm | 531 mm | 44 mm |

Matt identified his Fenrir fork as the 110 mm version on 2026-11-29. The owner record supplies the model and serial number. The dimensions come from RockShox. Its table labels the length “axle to crown” without specifying the measurement direction. The Fenrir prediction uses 521 mm parallel to the steerer. The catalog carries this fork as `sid_d1_110`, named "RockShox SID D1 110mm". `D1` is the chassis generation in the model code. It separates this 35 mm fork from the 32 mm SID SL (`FS-SIDS-…`), which the catalog does not model separately. "Ultimate" and "3P" describe the damper and trim, not the geometry, so the name leaves them out. [Owner record HM1](../../docs/fit-audit/fenrir-measurements-manual.md#phase-0-fork-identification) · [Fenrir prediction](frame_otso_fenrir_stainless.md#matts-installed-fork)

The on-bike check found the fork resting short of full extension. The 2026-11-30 Fenrir workshop survey (readings taken 2026-11-29 through 2026-12-01) solves a static axle to crown of 514.50 ± 1.2 mm at 1σ, measured parallel to the steering axis from the axle to the crown race seat. That is 6.5 mm short of the published 521 mm. Pulling the bar up while pushing the front tire down extends the fork about 1 cm, so it rests below full extension (HM22). The session applies Matt's 16 mm of seated sag (HM2), 14.5% of the 110 mm travel, from that 514.50 mm resting length, for a dynamic axle to crown of 498.50 mm. The catalog's `sid_d1_110` keeps the published 521 mm. A second entry, `sid_d1_110_fenrir`, named "RockShox SID D1 110mm, as measured on Matt's Fenrir", carries the surveyed 514.50 mm and the published 44 mm offset, read from the session record so the length is written once. It's compatible on every 110 mm frame (including the Fenrir and the other 100–120 mm frames), so `/bike` and `/compare` can rank all of them with his fork as it rests. Like every 110 mm fork, it's placed at the class's 15% seated sag, 16.5 mm, against Matt's measured 16 mm. `/bike` accepts `sag=14.5` to match. [Fork length results](../../docs/fit-audit/fenrir-measurements.md#phase-3-as-ridden-drop-best-installed) · [Survey solver](../../docs/fit-audit/solver/README.md) (`go run ./cmd/geosolve fenrir`) · [Session values](../measurements/fenrir.go) · [Owner records HM2 and HM22](../../docs/fit-audit/fenrir-measurements-manual.md#phase-1-fork-sag)

## SID variants in the catalog

The identifiers in [forks.go](forks.go) group forks by travel. A model year and wheel size matter when choosing a specification for a particular fork.

| Catalog ID | Travel | Axle to crown | Offset | Source for this pair |
| --- | --- | --- | --- | --- |
| `sid_d1_110` | 110 mm | 521 mm | 44 mm | Matt's installed fork, from the D1 table above. [2024 RockShox specifications, p. 25](https://www.sram.com/globalassets/document-hierarchy/service-manuals/rockshox/front-suspension/2024-front-suspension-specifications.pdf#page=25) |
| `sid_d1_110_fenrir` | 110 mm | 514.5 mm | 44 mm | Matt's installed fork as it rests on his Fenrir, from the 2026-11-30 workshop survey, with RockShox's offset. [Session values](../measurements/fenrir.go) |
| `sid_100` | 100 mm | 506 mm | 44 mm | Matches the 29-inch SID **SL** Ultimate 3P, `FS-SIDS-ULT3-D1`, with 32 mm upper tubes. [2024 RockShox specifications, p. 24](https://www.sram.com/globalassets/document-hierarchy/service-manuals/rockshox/front-suspension/2024-front-suspension-specifications.pdf#page=24) |
| `sid_100` | 100 mm | 506 mm | 51 mm | Matches the 2017 29-inch SID with a 15 × 100 mm axle and the 51 mm offset option. [2017 RockShox specifications, SID table](https://www.sram.com/globalassets/document-hierarchy/service-manuals/rockshox/front-suspension/2017-front-suspension-oil-air-coil-specifications-french.pdf) |
| `sid_120` | 120 mm | 530 mm | 44 mm | The project's El Jefe notes use this pair for its stock SID Ultimate. The fork generation and manufacturer specification remain unverified. [Legacy frame notes](legacy_frame_notes.md) |
| `sid_120` | 120 mm | 534 mm | 44 mm | Carried into the catalog in commit `4df6e5b`. The original measurement source and fork generation remain unknown. |
