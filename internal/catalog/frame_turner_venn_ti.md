# Turner Venn Ti: source record

Catalog file: `frame_turner_venn_ti.go`. Sources gathered 2026-12-01 from Turner's own site. Before this record the catalog values had no recorded source (legacy port, `legacy_frame_notes.md`).

## Sources

- S1: https://turnerbikes.com/products/2024-venn — "VENN TI" product page: geometry table, frame-spec table, build table (HTML). Read 2026-12-01. It is the only Venn page Turner's site search returns. Its geometry image (`scrub-geo.png`) is a numbered diagram with no values and was not kept.

## Published geometry

S1, transcribed as printed. Sizes in order SMALL / MEDIUM / LARGE / X-LARGE.

- 1. RIDER HEIGHT: 5'2"-5'6" / 5'6"-5'10" / 5'10"-6'2" / 6'2"-6'6"
- 2. EFFECTIVE TT: 590mm / 620mm / 650mm / 680mm
- 3. STACK: 628mm / 645mm / 662mm / 670mm
- 4. SEAT TUBE LENGTH: 410mm / 450mm / 490mm / 530mm
- 5. SEAT TUBE ANGLE: 74° / 74° / 73° / 73°
- 6. HEAD TUBE LENGTH: 90mm / 110mm / 130mm / 160mm
- 7. HEAD TUBE ANGLE: 67° in every size
- 8. BB DROP: 65mm / 65mm / 62mm / 62mm
- 9. CHAINSTAY: 445mm in every size
- 10. WHEELBASE: 1137mm / 1170mm / 1190mm / 1224mm
- 11. MAX POST INSERTION: 270mm / 380mm / huge / massive
- 12. GEO BASED FORK LENGTH: 130mm in every size

S1 prints no reach row.

## Published specs

S1 frame-spec table, verbatim:

- SEAT POST DIAMETER: 30.9mm
- HEADSET DIMENSIONS: ZS 44/56 semi integrated
- BB SHELL: T47 Threaded, 92mm, Internal bearings
- FORK LENGTH: 120-140mm max — "Geo based on 130mm fork"
- POST MOUNT REAR BRAKE: 200mm max
- MAX TIRE CLEARANCE: 29" x 2.8" — "Plenty of clearance!"
- MAX CHAINRING SIZE: 34t — "52mm-55mm chainline"

S1 build table: FORK "PIKE Ultimate 140mm"; HEADSET "Enduro Maxhit".

## Discrepancies

1. **No reach.** Turner doesn't publish reach. The catalog's reach (410 / 434 / 448 / 470 mm) came from legacy with no recorded source. My check by hand: reach = effective top tube − stack / tan(seat tube angle) gives about 409.9 / 435.0 / 447.6 / 469.1 mm with the catalog's XL stack of 690 mm (475.2 mm with S1's 670 mm). So the catalog's reach is consistent with S1's top tube, seat angle and the corrected stack to within about 1 mm, but it is not published.
2. **XL stack.** S1 prints 670 mm. The catalog stores 690 mm, a legacy correction with no recorded ruling: XL's head tube is 30 mm longer than L's at 67°, which adds about 27.6 mm of stack to L's 662 mm, and legacy cites the 1224 mm wheelbase and 680 mm top tube. The Go file's doc comment says "the published value is kept", which is wrong: the catalog holds 690.
3. **Fork length** is given only as travel (130 mm). The catalog's 541 mm static A2C is legacy's choice of a 130 mm fork; S1 gives no A2C or offset.
4. Max post insertion for L and XL is printed as "huge" and "massive".

## Catalog values

- Stack (S, M, L), Head tube angle, Seat tube angle, Head tube length, BB drop, Chainstay, Seat tube length, Wheelbase: published, S1, digit for digit.
- Stack XL 690: legacy correction of S1's 670 (Discrepancy 2).
- Reach: legacy, unpublished; consistent with S1's ETT/STA/stack (Discrepancy 1).
- MaxPostInsertionMm: added in this pass for S and M only (270 / 380); L and XL stay undeclared (0) because S1 prints words.
- LowerBore and DefaultLowerCup ZS56 4 mm: published standard (S1 "ZS 44/56 semi integrated"); stack illustrative.
- BasisFork 541 mm, 44 mm offset, 0% sag: hypothesis (legacy) for S1's "Geo based on 130mm fork".
- BasisLowerCup bare head tube: hypothesis (legacy).

## Chart consistency

**2026-12-01, this source pass.** `measureChartConsistency` on the catalog values after this pass's corrections, from a temporary test (deleted). Mismatch, rounding budget and excess per size; excess ≤ 0 passes.

Basis: 541.0 mm A2C, 44.0 mm offset, lower cup bare_head_tube 0 mm.

- S: axle height -0.65 mm (budget ±3.99, excess -3.34); wheelbase +0.28 mm (budget ±6.70, excess -6.42)
- M: axle height -2.06 mm (budget ±4.06, excess -2.00); wheelbase -0.90 mm (budget ±6.87, excess -5.96)
- L: axle height -0.47 mm (budget ±4.12, excess -3.66); wheelbase +1.34 mm (budget ±7.02, excess -5.68)
- XL: axle height -0.08 mm (budget ±4.23, excess -4.15); wheelbase +1.06 mm (budget ±7.26, excess -6.20)

With the basis cup and offset, the published stacks imply 538.77–540.91 mm A2C (minimax 539.84 mm).

## Open questions

- **Matt's ruling** on the XL stack: keep the legacy 690 mm correction or restore S1's printed 670 mm.
- Whether reach derived from S1's top tube, seat angle and stack should replace the unsourced legacy reach, and be labeled derived.
