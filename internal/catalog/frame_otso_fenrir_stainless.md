# Otso Fenrir Stainless: source record

Catalog file: `frame_otso_fenrir_stainless.go`. Gathered 2026-11-21; catalog re-ingested 2026-11-22 (Slice 16e, Q126, Q140–Q143).

The middle-position entry (`otso-fenrir-stainless`) transcribes S1's nominal middle Tuning Chip chart (`68°` HTA, `75°` STA, `70 mm` BB drop, `440 mm` chainstay, unpublished wheelbases) with `495/51` on the bare head tube, all five published seatpost insertion depths, and `enve_mountain_boost` included in the listed forks. See **Catalog values**, **Chart consistency**, and **Open questions**.

## Installed rear Tuning Chip

Matt rides the separate rear-position entry (`otso-fenrir-stainless-rear`), size L. Both entries are ordinary fixed charts. S1 gives the endpoints of the chainstay and BB drop ranges as 450 mm and 72 mm. Both drops (70 mm middle, 72 mm rear) describe the chart fork with level axles. Installing a longer fork changes the measured drop.

For each size, locate the front axle at the middle chart's 70 mm height above BB and 51 mm forward of the steering axis, measured perpendicular to it. With the same fork the BB-to-front-axle distance stays fixed. Rotate the frame nose up about BB until that axle is 72 mm high. Rotate the head tube top and both tube directions by that same angle. In these rear-position coordinates the rear axle is 72 mm above BB and 450 mm from it. Tube lengths and insertion limits carry over from the printed chart.

This uses the chart's two drop values directly. Its rounded dimensions already put the 495 mm basis fork's front axle roughly 2 mm above the nominal middle axle line. Treating that mismatch as chip movement would lose most of the 2 mm change we are trying to model. Each entry checks its own chart against the same 495/51 mm basis fork and bare head tube.

Checked 2026-11-29 with a temporary catalog test using the installed frame and the chart-consistency check. The derived nose-up turns from XS through XL were 0.175°, 0.170°, 0.165°, 0.160° and 0.156°. Each rounds to 0.2° at the precision of S2. S1 gives 0.25° and prints the drop endpoints to the nearest millimeter. For L the rear-position reach and stack are 426.20 and 643.20 mm, with head and seat tube angles of 67.840° and 74.840°. These describe the rear position at chart height. All five rear sizes passed the same 495/51 mm bare-head-tube check without allowances. Rear axle-height residuals (front minus rear) were +1.70, +2.43, +1.88, +2.34 and +1.80 mm, respectively, within rounding budgets of ±3.82 to ±4.05 mm. Extra decimal places in the derived chart preserve the rotation for placement. The uncertainty still comes from the rounded Otso figures.

### Matt's installed fork

The static prediction uses the published dimensions for Matt's 29-inch, 110 mm RockShox SID Ultimate 3P. Phase 3 checks the fork length on the bike. The catalog now lists it on both Fenrir entries as `sid_d1_110_sag15`, at the measured 514.5 mm rather than the published length. [SID fork source record](fork_rockshox_sid.md#sid-ultimate-3p-d1)

For the static prediction, the test mated the installed L frame, the catalog's 12 mm EC44 lower cup and a tapered fork with its axle fixed at the fully extended 521/44 mm position. Both wheel radii were 372 mm. With level axles, the model gave 1165.55 mm wheelbase, 446.19 mm horizontally from rear axle to BB and 58.44 mm BB drop. Relative to BB, the seat tube top was at (−142.49, 468.82) mm and the head tube top at (406.42, 655.88) mm. The head and seat tube angles were 66.094° and 73.094°. The axle-to-crown diagonal in side view was 522.85 mm. On 2026-12-01 Matt measured an 11 mm exposed cup below the frame. Wolf Tooth publishes 12.25 mm for the assembled lower stack. [Headset sources and workshop endpoints](lower_cups.md#fenrir-stainless-lower-headset)

## Sources

- **S1:** https://otsocycles.com/products/fenrir-stainless-frameset — Live product page: Build Specs, Frame Specs, and Geometry tables (HTML). Read 2026-11-21.
- **S2:** S1's product gallery, `otsocycles.com/cdn/shop/products/Otso-Fenrir_size_chart_69d560f9-….jpg?v=1664562021` (the full file name trips `make boundary`) — Geometry image, uploaded 2022-09-30 (`v=` timestamp). Read 2026-11-21.
- **S3:** https://otsocycles.com/pages/bike-specs-tables — "Fenrir Stainless Frame" spec list (no geometry). Read 2026-11-21.
- **S4:** https://web.archive.org/web/20221205004229/https://otsocycles.com/products/fenrir-stainless-frameset — Launch-era product page, 2022-12-05. Read 2026-11-21. This is the archived copy.
- **S5:** https://web.archive.org/web/20220526235331/https://www.enve.com/product/mountain-fork/ — ENVE Mountain Fork spec table, 2022-05-26. Read 2026-11-21. This is the archived copy.
- **S6:** https://cdn.shopify.com/s/files/1/1225/6884/files/Lithic-MTN-FORK_Dimensions_08b7b414-b334-4ef3-9e7d-e76e2634810e.jpg?v=1738005543 — Lithic Mountain Fork dimension drawing. Read 2026-11-21. Archived copy: linked from S7.
- **S7:** https://web.archive.org/web/20250328115844/https://otsocycles.com/products/lithic-carbon-mountain-fork — Lithic Carbon Mountain Fork product page, 2025-03-28 (no longer live). Read 2026-11-21. This is the archived copy.
- **S8:** https://www.wolftoothcomponents.com/products/wolf-tooth-performance-ec-headsets-external-cup — Wolf Tooth Performance EC headset (the headset in S1/S4 Build Specs). Read 2026-11-21.

Also read with nothing new: `/collections/fenrir-stainless`, `/products/fenrir-stainless-drop-bar` (same Geometry table as S1), `/search?q=fenrir`, `/collections/bikepacking-bikes`, and `/pages/tech-documents-and-manuals` (Slice 16b P1).

## Published geometry

S1 (live HTML), transcribed as printed:

Sizes in order XS / S / M / L / XL.

- **Recommended rider height:** 4'10"-5'4" / 5'3"-5'7" / 5'7"-5'11" / 5'11"-6'3" / 6'3"-6'6"
- **Inseam:** 29"-30" / 30"-31" / 31"-32" / 32"-33" / 33"-34"
- **Effective top tube:** 547mm / 565mm / 583mm / 600mm / 618mm
- **Nominal head tube angle:** 68° in every size
- **Tuning Chip-induced head/seat tube angle change from middle position:** ±0.25° in every size
- **Head tube length:** 90mm / 100mm / 120mm / 140mm / 160mm
- **Nominal seat tube angle:** 75° in every size
- **Seat tube length:** 360mm / 400mm / 450mm / 490mm / 530mm
- **Bottom bracket drop:** 68-72mm in every size
- **Chainstay length:** 430-450mm in every size
- **Wheelbase:** 1090-1110mm / 1110-1120mm / 1130-1150mm / 1150-1170mm / 1170-1190mm
- **Trail:** 88mm in every size
- **Fork offset:** 51mm in every size
- **Rigid fork axle to crown length:** 495mm in every size
- **Stack:** 595mm / 605mm / 623mm / 642mm / 660mm
- **Reach:** 387mm / 403mm / 416mm / 428mm / 441mm
- **Standover:** 754mm / 777mm / 810mm / 838mm / 866mm

S2 (image) differs from S1 only in:

- Head tube angle row label: "Nominal head tube angle (Rigid and 100 mm suspension fork)", printed `68.0°`.
- Tuning Chip row: `±0.2°`, labelled "Tuning Chip induced head/seat tube angle change".
- Rider heights match S4.

S4 (2022-12-05 HTML) differs from S1 only in:

- Tuning Chip row: `±0.2°`, with no "from middle position".
- Rider heights: S 5'2"-5'7", M 5'6"-5'11", L 5'10"-6'3", XL 6'2"-6'6"; no Inseam row.
- Typos: XL top tube `618m`, M head tube `120m`.

Every geometry number in S1, S2, and S4 is otherwise identical, including `495mm` A2C, `51mm` offset, and `88mm` trail. The chart has not changed since at least 2022.

## Published specs

S1 Frame Specs (live), verbatim:

- Bottom bracket standard: Shimano english thread BSA, Ø73mm
- Maximum chainring size: 1x: 40T round or 38T oval
- Headset: ZS44/28.6 upper, EC44/40.0 lower
- Seatpost diameter: Ø31.6mm; Seatpost clamp: Ø34.9mm
- Internal dropper post routing: Yes. Exit port on bottom of seat tube
- Front/rear hub standard: 110x15mm thru axle / 148x12mm thru axle
- Front/rear axle: Ø15x100mm front, TP=1.5, TL=15mm / Ø12x187mm rear, TP=1.5, TL=12mm
- Derailleur hanger: Wolf Tooth Tuning Chip Right Dropout
- Fork axle-to-crown: 490mm (suspension-corrected for 120mm suspension fork)
- Fork offset: 44mm or 52mm
- Bare frame weight (L): 5.7 lbs. (2580g)
- Fork weight (Enve rigid fork): 676g
- Tire clearance (frame): 2.3" at 420mm chainstay position, 2.8" (for 27.5" wheels) or 2.6" (for 29" wheels) at 430/440mm chainstay positions
- Tire clearance (fork): Max clearance 29" x 2.8" or 27.5" x 3.0"
- Seatpost Insertion Depth: X-Small 170mm; Small 210mm; Medium 260mm; Large 290mm; X-Large 330mm
- Max weight (rider + gear): 275 lbs
- Max spacer stack under stem: 40mm; above stem: 10mm; max stem bolt torque: 6 Nm

S3 matches S1 except: "490mm (suspension-corrected for 100mm suspension fork)".

S4 (2022) matches S1 except: "suspension corrected for 100mm suspension fork"; tire clearance "2.6" at 430/440mm"; fork clearance "29x3.0""; no insertion depth, max weight, or spacer lines.

Build Specs, fork row: S4 (2022) "Carbon Enve Mountain Fork, 15mm thru axle"; S1 (live) "Carbon Lithic Mountain Fork, 15mm thru axle". Headset in both: "Wolf Tooth Performance Headset".

## Component specs

**ENVE Mountain Fork** (S5; the fork the frame shipped with in 2022, per S4):

- **Boost 15 x 110mm:** 44mm offset, 490mm axle to crown
- **Boost 15 x 110mm:** 52mm offset, 492mm axle to crown
- **Non-Boost 15 x 100mm:** 44mm offset, 470mm axle to crown
- **Non-Boost 15 x 100mm:** 52mm offset, 472mm axle to crown

Crown race diameter 1.5". The Fenrir's 110x15 front hub (S1) makes it the Boost version. S1's "490mm … 44mm or 52mm" Frame Specs lines are this fork's numbers.

**Lithic Carbon Mountain Fork** (S6, S7; the fork it ships with now):

- Rear position: 495.0 mm rear axle to crown, 44.0 mm rear offset.
- Front position: 498.0 mm front axle to crown, 51.5 mm front offset.
- S7: "it has an adjustable offset of 7.5mm" (flip chip).
- Steerer Ø28.6 to Ø39.8 crown race, 275.0 mm uncut steerer.

Both flip-chip positions put the axle at almost the same height below the crown at the chart's 68°, so axle height can't tell them apart; only the wheelbase and trail can.

**Wolf Tooth Performance EC headset** (S8): lower assembly "12.25mm stack". Upper "5mm top cover = 16mm total stack".

## Upper headset stack

bikegeo uses **6 mm** from the head tube's top face to the bottom of the first spacer or stem, for this frame and, as the default, for every other (`parts.DefaultUpperStackMm`). It is the figure for the Wolf Tooth ZS44/28.6 Performance or Premium Upper Headset with the low-profile cover, including the cup lip and the factory preload shims (±0.25 mm per shim). Matt relayed it on 2026-12-03 from a Google search summary; it has not been checked against a Wolf Tooth page, which rate-limited automated reads that day.

Matt measured 7.11 mm on his bike (workshop reading HM84, cover seating not rechecked) and chose the 6 mm figure for the Wolf Tooth ZS44/28.6 Performance or Premium Upper Headset with the low-profile cover. Other frames' upper headsets are unknown. [Workshop readings](../../docs/fit-audit/fenrir-measurements-manual.md#phase-5-stem-off-the-bike)

## Discrepancies

1. **A2C and offset rows (S1/S2/S4) match no fork position.** The geometry table's `495mm` with `51mm` isn't an ENVE position (490/44, 492/52) or a Lithic one (495/44, 498/51.5). It predates the Lithic fork (S4, 2022).
2. **Suspension correction:** 120 mm (S1 Frame Specs) vs 100 mm (S2 image label, S3, S4).
3. **Chainstay positions:** the Geometry table says 430-450mm. The tire-clearance line names 420, 430, and 440 mm positions.
4. **Tuning Chip angle change:** ±0.25° (S1 live) vs ±0.2° (S2, S4).
5. **S wheelbase `1110-1120mm`** is 10 mm wide where every other size is 20 mm wide. It looks like a typo for 1110-1130.
6. **Axle width:** front hub "110x15mm" vs front axle "Ø15x100mm" in the same Frame Specs list.

## Catalog values

As of Slice 16e (`Q126`, `Q128`, `Q133`, `Q136`, `Q140`–`Q143`).

- **Reach, Stack, Head tube length, Seat tube length:** as S1. Provenance: published. Source or derivation: S1.
- **HeadTubeAngleDeg:** 68. Provenance: published. Source or derivation: S1 nominal middle Tuning Chip.
- **SeatTubeAngleDeg:** 75. Provenance: published. Source or derivation: S1 nominal middle Tuning Chip.
- **BbDropMm:** 70. Provenance: derived. Source or derivation: Midpoint of S1 `68-72mm` range (`Q140`).
- **ChainstayMm:** 440. Provenance: derived. Source or derivation: Midpoint of S1 `430-450mm` range (`Q140`).
- **MaxChainstayMm:** 0. Provenance: catalog. Source or derivation: `Q140`: Tuning Chip alters drop/angles/chainstay together rather than sliding horizontally.
- **WheelbaseMm:** 0. Provenance: unpublished. Source or derivation: `Q57`, `Q141`: S1 prints only 10-mm-rounded ranges (`1090-1110` to `1170-1190mm`).
- **MaxPostInsertionMm:** 170 / 210 / 260 / 290 / 330. Provenance: published. Source or derivation: S1 / S3 across XS–XL (`Q143`).
- **LowerBore, DefaultLowerCup:** `44_pressed`, `EC44 12 mm`. Provenance: published standard; illustrative stack. Source or derivation: S1 headset (`ZS44/28.6` upper, `EC44/40.0` lower); Cane Creek 40 typical lower stack (`Q136`; S8 Wolf Tooth is `12.25 mm`).
- **BasisLowerCup:** bare head tube (`0 mm`). Provenance: hypothesis. Source or derivation: `Q142` (S1 omits lower cup stack).
- **BasisFork:** `495 mm`, `51 mm` offset. Provenance: hypothesis. Source or derivation: `Q142` (matches S1's printed `495mm` A2C, `51mm` offset, `88mm` trail).
- **Forks:** `lithic_carbon_mountain`, `enve_mountain_boost`, `sid_d1_100_sag15`, `sid_d1_110_sag15`, `fox34_120`. Provenance: catalog. Source or derivation: `Q128`, `Q133` (`enve_mountain_boost` 490/44 & 492/52 from S5; `lithic_carbon_mountain` 495/44 & 498/51.5 from S6); `sid_d1_110_sag15` is Matt's installed fork at 15% sag, its 514.5 mm length measured on this frame ([SID record](fork_rockshox_sid.md#the-catalogs-sid-d1-is-matts-fork)); it replaced the published-length `sid_d1_110` (added 2026-12-01) on 2026-12-04.
- **ChartPrecision:** lengths `0.5`, HTA `0.5`, STA `0.5`. Provenance: derived. Source or derivation: Inferred from S1 printed digits (`68°`, `75°`, whole mm) (`Q80`, `Q142`).
- **Year:** 2024. Provenance: catalog. Source or derivation: Chart dates to 2022 (`S2` upload, `S4`).

## Fork limits

`ForkLimits` in the catalog file. Where no rigid maximum is published, rigid forks may run 10 mm past the reference length, a heuristic invented for this tool (Matt's ruling), not a published limit.

- Suspension 120 mm: sold with 100 and 120 mm forks; Matt ruled both supported. Applies to both Tuning Chip charts.
- Rigid reference 498 mm, longest admitted 508 mm: the Lithic fork's 498 mm position, the longest Otso sells. No rigid maximum published.

## Chart consistency

**2026-11-22, Slice 16e.** Committed `TestEveryChartIsConsistent` and `TestBasisSearchCatalogFrames` on the nominal S1 chart (`68°`, `70 mm` drop, `440 mm` CS, `PublishedWheelbaseMm = 0`, HTA half-width `0.5°`, bare head tube):

- **At `495 / 51` (`BasisFork`):** all 5 sizes pass axle height with zero allowances: `XS +1.70 mm` (`±3.81`), `S +2.43 mm` (`±3.84`), `M +1.89 mm` (`±3.91`), `L +2.34 mm` (`±3.97`), `XL +1.80 mm` (`±4.04`); worst excess `-1.41 mm` (`S`).
- **`searchBasis` at `51 mm` offset:** implied A2C `XS 496.84`, `S 497.62`, `M 497.04`, `L 497.53`, `XL 496.94 mm` (range `496.84–497.62 mm`, minimax `497.23 mm`, rounded `497.0 mm`); passing A2C interval `493.50–500.95 mm`; passing offset interval at `497.0 mm` A2C `41.45–59.90 mm`.

**2026-11-21, Slice 16b P2/P3 (prior catalog revision).** The earlier `ea9d423` chart at `495/54` on a bare head tube implied `494.61–495.40 mm` A2C.

**2026-11-21, Slice 16b review** (temporary tests, axle-height budget about ±2.0 mm, wheelbase budget about ±3.0 mm):

1. **The prior `ea9d423` catalog chart fit too well.** At 495/54 on a bare head tube, axle-height mismatch was within 0.4 mm and wheelbase within 0.3 mm in every size. That confirmed its wheelbases were computed from that basis.
2. **S1's nominal chart** (68°, 70 mm drop, 440 mm chainstay, range-midpoint wheelbases) with the Lithic fork on a bare head tube:
   - Axle height passes in every size at both positions: −0.9 to −0.2 mm at 495/44 and at 498/51.5.
   - It passes only up to a 1.2 mm lower cup (0.8 mm at HTA ±0.05).
   - Wheelbase is short of the range midpoints by about 10.5 mm at 51.5 mm and 18.5 mm at 44 mm, in every size.
3. **The same nominal chart with the ENVE Boost fork:**
   - Axle height passes only with an EC44 cup of 3.9–7.4 mm (52 mm position) or 2.6–6.2 mm (44 mm position). At HTA ±0.05 the ranges are 4.2–7.0 mm and 3.0–5.8 mm.
   - The spec'd Wolf Tooth cup is 12.25 mm (S8), so with the shipped headset the chart doesn't fit.
   - Wheelbase is short by about 10.5 mm (52) or 19 mm (44).
4. **Every Tuning Chip pairing** (67.75/68.25° × 68/72 mm × 430/450 mm, endpoint wheelbases) fails the wheelbase check by 7–21 mm against 495/54, 495/44, and 498/51.5.
5. **Trail (hand estimate, not a catalog test):** 88 mm trail at 68° with a 29" wheel matches a 51–52 mm offset, not 44 or 54 mm.

Reading: the chart's front end fits a 495–498 mm fork at about 51 mm offset with no lower cup. That is the chart's own "495mm / 51mm" rows drawn without the headset's lower cup. No Otso wheelbase range fits any basis; they run about 10 mm long.

## Open questions

All open questions resolved in Slice 16e (`Q128`, `Q133`, `Q140`–`Q143`):

1. ~~Which chip position the catalog transcribes.~~ Ruled in **Q140** (2026-11-22): nominal middle (`68°`, `75°`, `70 mm` drop, `440 mm` chainstay) with `MaxChainstayMm: 0` (Tuning Chip is not modeled as a sliding dropout).
2. ~~The basis.~~ Ruled in **Q142** (2026-11-22): `495 mm` A2C / `51 mm` offset on a bare head tube (`0 mm`).
3. ~~Wheelbase.~~ Ruled in **Q141** (2026-11-22): `PublishedWheelbaseMm: 0` (unpublished; printed ranges kept in this record).
4. ~~HTA precision.~~ Ruled in **Q142** (2026-11-22): `0.5°` (from S1's `68°`).
5. ~~The fork list.~~ Ruled in **Q128** and **Q133** (2026-11-22): `[lithic_carbon_mountain, enve_mountain_boost, sid_100, fox34_120]`, with `enve_mountain_boost` trimmed to `490/44` & `492/52` (S5) and `lithic_carbon_mountain` trimmed to `495/44` & `498/51.5` (S6).
6. ~~Insertion depths for XS, S, M, and XL.~~ Ruled in **Q143** (2026-11-22): all five published S1/S3 depths (`170 / 210 / 260 / 290 / 330 mm`) populated.
