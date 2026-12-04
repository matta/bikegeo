# Sklar PBJ: source record

Catalog file: `frame_sklar_pbj.go`. Sources gathered 2026-12-01 from Sklar's own site. Before this record the catalog values had no recorded source (legacy port, `legacy_frame_notes.md`).

## Sources

- S1: https://sklarbikes.com/products/pbj — PBJ frameset page: frame geometry table, specification table, FAQ (HTML). Read 2026-12-01.

## Published geometry

S1 "FRAME GEOMETRY", transcribed as printed. Sizes in order XS / Small / Medium / Large / XL.

- STACK: 574 / 588 / 615 / 641 / 670
- REACH: 411 / 433 / 461 / 475 / 508
- EFF. TOP TUBE: 569 / 602 / 637 / 659 / 700
- HEAD TUBE LENGTH: 70 / 85 / 110 / 140 / 170
- FRONT CENTER: 675 / 698 / 730 / 755 / 795
- BB DROP: 68 in every size
- BB HEIGHT: 317 in every size
- HEAD TUBE ANGLE: 68° / 68.5° / 69° / 69° / 69°
- EFF. SEAT TUBE ANGLE: 74.5° / 74° / 74° / 74° / 74°
- CHAINSTAY LENGTH (MIN): 432 in every size
- AXLE TO CROWN: 485 in every size
- SUS CORRECTED: 100mm in every size
- FORK OFFSET: 52 in every size
- WHEELBASE: 1098 / 1124 / 1165 / 1182 / 1222
- SEAT TUBE LENGTH: 360 / 410 / 440 / 505 / 530
- MAX DROPPER INSERTION: 172 / 223 / 251 / 316 / 340

## Published specs

S1 specification table, verbatim:

- Frame Material: Double butted heat treated Chromoly Steel
- Fork: Chromoly steel fork, 110x15mm spacing, 180mm rotor post mount, 1-1/8" steer tube, 30mm crown race internal dynamo wire routing
- Rear Spacing: 148x12mm Boost Spacing, 52mm Boost Chainline
- Rear Brake: 160mm Post Mount rear brake insert, 180mm max rotor size
- Tire Clearance: Designed for 29 x 2.6" tires (clears most 2.8's but optimized for 2.4-2.6")
- Seatpost: 31.6mm (stealth routing for dropper), 34.9mm seatpost clamp included
- Fork A-C: Designed for 485mm A-C fork (included) or 100mm suspension fork
- Bottom Bracket: 73mm BSA threaded
- Headtube: EC34mm/44mm - Sklar headset available
- Chainring Clearance: Up to 36T
- Single Speed Option: Dropout insert kit available (no derailleur hanger)
- SRAM Transmission: UDH Insert kit available for full mount derailleur

S1 FAQ, verbatim:

- "While 110mm travel or 120mm travel forks are fun, a 100mm fork will keep the PBJ geometry the same as the stock rigid fork. We like the Fox stepcast or the RockShox SID. Either 44mm or 51mm offset is fun for a suspension option on the PBJ."
- "The PBJ steel forks use a straight 1-1/8" steerer fork so make sure your headset is EC34/28.6 upper, EC44/30 lower. … allows you to run a suspension fork if you desire by simply swapping out the lower crown race for a larger one to accommodate a tapered steerer (33 or 40)."
- Thru-axles: "Rear: Length: 171mm, 12 x 1.5 thread; Front: Length 134mm x 15 x 1.5 thread"

## Discrepancies

1. **Medium wheelbase.** S1 prints 1165 mm. The catalog stores 1156 mm. Legacy made this correction without a recorded ruling; Matt ruled it on 2026-12-01 (keep 1156 mm as a correction of a transposed digit). The evidence: the published front center (730) plus a 432 mm chainstay at 68 mm drop (about 426.6 mm horizontally) gives about 1157 mm. The other sizes' wheelbases agree with front center plus rear center within about 1 mm.
2. S1 prints only the minimum chainstay (432). The catalog's 432–452 mm dropout range comes from legacy ("20mm of rear chainstay adjustment"); S1 doesn't state the maximum.

## Catalog values

- Reach, Stack, Head tube angle, Seat tube angle, Head tube length, BB drop, Chainstay, Seat tube length: published, S1, digit for digit.
- WheelbaseMm: published, S1, for XS, S, L and XL. M 1156 is Matt's ruled correction of S1's 1165 (2026-12-01; Discrepancy 1).
- MaxChainstayMm 452: legacy (Discrepancy 2).
- MaxPostInsertionMm: added in this pass from S1's "MAX DROPPER INSERTION" (172 / 223 / 251 / 316 / 340).
- LowerBore `44_pressed`, DefaultLowerCup EC44 12 mm: published standard (S1 "EC34mm/44mm"; FAQ "EC44/30 lower"); stack illustrative.
- BasisFork 485 mm, 52 mm offset: published (S1 Axle to Crown and Fork Offset rows).
- BasisLowerCup EC44 12 mm: hypothesis (legacy).
- Size L axle-height allowance 0.4 mm: catalog, reason in the Go file.

## Fork limits

`ForkLimits` in the catalog file. Where no rigid maximum is published, rigid forks may run 10 mm past the reference length, a heuristic invented for this tool (Matt's ruling), not a published limit.

- Suspension 120 mm: Sklar recommends 100 mm and calls 110 and 120 mm "fun"; Matt ruled 120 mm the maximum.
- Rigid reference 485 mm, longest admitted 495 mm: the included Sklar fork. No rigid maximum published.

## Ruled travel cap

`RuledMaxTravelMm` in the catalog file, on top of `ForkLimits`.

- Suspension 110 mm: Matt's ruling, 2026-12-04. The PBJ keeps Sklar's 120 mm in `ForkLimits`, but no catalog fork with more than 110 mm of travel is offered. Sklar calls 110 and 120 mm "fun" and recommends 100 mm (S1 and the footnote above); the cap is Matt's preference, not a Sklar limit.
- The PBJ's listed forks no longer include the Fox Float 34 120 mm, which the cap would exclude. A frame may not list a fork beyond its ruled cap.

## Chart consistency

**2026-12-01, this source pass.** `measureChartConsistency` on the catalog values after this pass's corrections, from a temporary test (deleted). Mismatch, rounding budget and excess per size; excess ≤ 0 passes.

Basis: 485.0 mm A2C, 52.0 mm offset, lower cup EC44 12 mm.

- XS: axle height -0.23 mm (budget ±2.61, excess -2.37); wheelbase +0.23 mm (budget ±3.98, excess -3.75)
- S: axle height -2.44 mm (budget ±2.61, excess -0.17); wheelbase -2.70 mm (budget ±4.05, excess -1.35)
- M: axle height -1.05 mm (budget ±2.63, excess -1.58); wheelbase -2.31 mm (budget ±4.16, excess -1.85)
- L: axle height -3.06 mm (budget ±2.68, excess +0.38); wheelbase -3.56 mm (budget ±4.28, excess -0.72); allowance axle 0.4 / wheelbase 0.0 mm
- XL: axle height -2.06 mm (budget ±2.73, excess -0.66); wheelbase +0.19 mm (budget ±4.40, excess -4.21)

With the basis cup and offset, the published stacks imply 481.73–484.75 mm A2C (minimax 483.24 mm).

## Open questions

- None.
