# Esker Hayduke: source record

Catalog chart in [frames.toml](../../data/frames.toml). Sources gathered 2026-12-01 from Esker's own site. Before this record the catalog values had no recorded source (legacy port, `legacy_frame_notes.md`).

## Sources

- S1: https://eskercycles.com/2026-hayduke/ — "2026 Hayduke" frame page: Geometry, Frame Specs and build-option tables (HTML). Read 2026-12-01.

## Published geometry

S1 Geometry table, transcribed as printed. Sizes in order S1/SM / S2/MD / S3/LG / S4/XL.

- Effective TT Length: 597 / 626 / 649 / 683
- Reach: 420 / 450 / 470 / 500
- Stack: 615 / 620 / 630 / 645
- HT Angle: 67.5 / 67.5 / 67.5 / 67.5
- HT Length: 105 / 110 / 120 / 140
- Effective ST Angle: 74 / 74 / 74 / 74
- ST Length: 380 / 435 / 485 / 530
- Max Seat Tube Insertion: 260 / 265 / 315 / 360
- Chainstay Length - Adjustable: 440-454 in every size
- Fork Offset: 44 in every size
- Fork Length: 495 in every size
- BB Drop: 65 in every size
- Wheelbase - Forward Position: 1130 / 1160 / 1183 / 1218
- Stem Length: 50 in every size
- Estimated Rider Height: 5'3"-5'7" / 5'6"-5'10" / 5'9"-6'1" / 6'0"-6'4"

The page's HTML merges the "BB Drop" and "Wheelbase - Forward Position" rows into one row label with paired cells ("65 1130", "65 1160", …); split here as the two rows the cells imply.

## Published specs

S1 Frame Specs, verbatim:

- Frame Material: Custom seamless, quadruple-butted, tapered, Drawn Over Mandrel, size-specific, ED Coated, 4130 Chromoly
- Frame Weight: 3,016 grams for Medium - Weight includes dropouts, UDH, axle, seat collar, and cable guides
- Recomended Fork Travel [sic]: 120mm suspension fork at 30% sag (495mm A-C) - Forks within +/- 10mm approved
- Headset Specs: ZS44 upper // EC44 lower
- Rear Dropout: Esker Portage Dropout - Adjustable - UDH // 148mm Hub Spacing // M12 x 1.0 x 180mm Axle // 180mm PM native
- Tire Clearance: Designed around 29x2.6" Accommodates up to 29x3.0" *Clearance will vary based on your drivetrain choice (Chainline), rim width, actual tire measurement, and dropout position*
- Seatpost Specs: 34.9 clamp, 31.6 post, internally routed
- Bottom Bracket: Threaded 73mm BSA
- Chainring Specs: Maximum = 34t round / 32t oval 52mm or 55mm Chainline

S1 build-option fork list: "Esker Cycles Fork Yeah! - Steel: 495 A-C// 44mm offset"; "ENVE Mountain Fork - Carbon: 490/492 A-C // 44/52mm offset"; "Rockshox REBA Gold / PIKE Ultimate / SID Ultimate: 120mm travel // 44mm offset".

## Discrepancies

1. S1 is the 2026 model page; the catalog says Year 2024. Every catalog value matches S1 anyway.
2. S1 doesn't state a lower cup stack for the chart.

## Catalog values

- Reach, Stack, Head tube angle, Seat tube angle, Head tube length, BB drop, Seat tube length, Wheelbase: published, S1, digit for digit in every size.
- ChainstayMm 440 and MaxChainstayMm 454: published ends of S1's adjustable range; the wheelbase row says "Forward Position".
- MaxPostInsertionMm: added in this pass from S1's "Max Seat Tube Insertion" (260 / 265 / 315 / 360).
- LowerBore `44_pressed`, DefaultLowerCup EC44 12 mm: standard published (S1); 12 mm stack illustrative.
- BasisFork 495 mm, 44 mm offset: S1's Fork Length/Offset rows and "120mm suspension fork at 30% sag (495mm A-C)".
- BasisLowerCup EC44 12 mm: hypothesis (legacy); unsourced.
- S4 axle-height/wheelbase allowance: catalog, documented in the Go file.

## Fork limits

`ForkLimits` in the catalog file. Where no rigid maximum is published, rigid forks may run 10 mm past the reference length, a heuristic invented for this tool (Matt's ruling), not a published limit.

- Suspension 130 mm: S1 recommends 120 mm travel, "Forks within +/- 10mm approved".
- Rigid reference 495 mm, longest admitted 505 mm: Esker's own steel fork, 495 mm. No rigid maximum published.

## Chart consistency

**2026-12-01, this source pass.** `measureChartConsistency` on the catalog values after this pass's corrections, from a temporary test (deleted). Mismatch, rounding budget and excess per size; excess ≤ 0 passes.

Basis: 495.0 mm A2C, 44.0 mm offset, lower cup EC44 12 mm.

- S1: axle height +1.42 mm (budget ±2.67, excess -1.24); wheelbase +0.03 mm (budget ±4.17, excess -4.14)
- S2: axle height +1.80 mm (budget ±2.67, excess -0.87); wheelbase +1.94 mm (budget ±4.19, excess -2.25)
- S3: axle height +2.57 mm (budget ±2.69, excess -0.13); wheelbase +2.77 mm (budget ±4.23, excess -1.46)
- S4: axle height -0.91 mm (budget ±2.73, excess -1.81); wheelbase +5.42 mm (budget ±4.31, excess +1.11); allowance axle 0.0 / wheelbase 1.2 mm

With the basis cup and offset, the published stacks imply 494.01–497.78 mm A2C (minimax 495.89 mm).

**2026-12-03, shared-input check (fit audit Stage 5).** The check above gives axle height and wheelbase separate worst-case rounding budgets. A temporary test (deleted) asked instead whether one set of column values, each within its rounding half-width, passes both checks at once. It linearized each check in each column and tested exactly whether the reachable pair of mismatches meets the allowances. S1–S3 have such a realization. S4 does not; the nearest misses by 0.66 mm. Explanation: the S4 wheelbase is 5.42 mm long, and the 1.2 mm allowance was sized assuming a 0.25° steeper head angle shortens it by 2.54 mm. That same head angle lowers the front axle by 1.26 mm, and the axle is already 0.91 mm low; the other columns can raise it by only about 1.46 mm. With no axle-height allowance, a shared realization needs a 2.69 mm wheelbase allowance; with a 0.5 mm axle-height allowance, 1.68 mm. The allowances do not enter fitting, and no nominal fit uses S4.

## Open questions

- None new beyond the unsourced basis cup.
- Should the S4 wheelbase allowance widen to 2.69 mm, so one chart realization passes both checks (Chart consistency, 2026-12-03)?
