# Salsa Fargo: source record

Catalog file: `frame_salsa_fargo.go`. Sources gathered 2026-12-01 from Salsa's own site. Before this record the catalog values had no recorded source (legacy port, `legacy_frame_notes.md`).

## Sources

- S1: https://www.salsacycles.com/products/2026-fargo-steel-frameset — "Fargo Steel Frameset" page: product details, metric geometry table, FAQ (HTML). Read 2026-12-01.
- Also on S1, read and not kept because they hold no geometry: the Fargo rider size chart PDF (rider height vs. inseam only), the Alternator dropout instructions PDF (hardware only, no chainstay range), and a generic lettered geometry diagram with no numbers.

## Published geometry

S1 geometry table (Metric), transcribed as printed. Sizes in order X-Small / Small / Medium / Large / X-Large.

- A. Effective Top Tube: 520.0 / 540.0 / 565.0 / 590.0 / 620.0
- B. Stand Over: 690.0 / 732.0 / 778.0 / 821.0 / 859.0
- C. Reach: 352.0 / 366.0 / 371.0 / 388.0 / 412.0
- D. Stack: 584.0 / 605.0 / 633.0 / 661.0 / 680.0
- E. Total Seat Tube Length: 355.6 / 406.4 / 457.2 / 508.0 / 558.8
- F. Headtube Length: 90.0 / 110.0 / 140.0 / 170.0 / 190.0
- G. Headtube Angle: 68.5 / 69.0 / 69.0 / 69.0 / 69.0
- H. Seat Tube Angle: 74.0 / 74.0 / 73.0 / 73.0 / 73.0
- I. BB Drop: 70.0 in every size
- J. BB Height: 303.0 in every size
- K. Chainstay Length: 462.0 in every size
- L. Fork Length Axle to Crown: 483.0 in every size
- M. Fork Offset: 51.0 in every size
- N. Wheelbase: 1067.0 / 1083.0 / 1099.0 / 1126.0 / 1158.0
- Crank Arm Length, Handlebar Width, Stem Length: blank
- Recommended Rider Height: 147.0 - 160.0 / 157.0 - 170.0 / 168.0 - 180.0 / 178.0 - 191.0 / 188.0 - 201.0

## Published specs

S1 product details, verbatim: Frame "Fargo Steel"; Fork "Cutthroat Deluxe"; Headset "FSA Orbit ITA"; Weight "7 lbs. 15 oz with fork, front and rear axle, seat collar, and headset"; "*Specifications are subject to change without notice".

S1 text: "Alternator 1.0 Flat Mount dropouts"; Alternator Dropouts "Adjusts chainstay length to modify ride traits and tire fit (with adjustable swing plates)".

S1 FAQ, verbatim:

- "Can I use a suspension fork on this frame? Yes, this frame was designed and tested for use with a suspension fork with an axle-to-crown length up to 511mm (typically 100mm of travel). … Forks with 45mm offset are recommended, but 51mm offset is also acceptable (decreases mechanical trail by 6mm)."
- "Can I run 29+ rims and tires on this frameset? Yes, on sizes Small through X-Large. 29+ is not possible on size X-Small due to toe overlap."
- 27.5" (650b): "No, you cannot."

## Discrepancies

1. S1 doesn't print the Alternator chainstay range. The catalog's 445–462 mm range (and the legacy name "Alternator 1.5") is unverified; S1 says "Alternator 1.0".
2. S1 doesn't state the head tube standard; the catalog's ZS44/EC44 comes from legacy.
3. S1 is the 2026 page; the catalog says Year 2024. Every catalog chart value matches S1.

## Catalog values

- Reach, Stack, Head tube angle, Seat tube angle, Head tube length, BB drop, Chainstay, Seat tube length, Wheelbase: published, S1, digit for digit in every size.
- MaxChainstayMm 462: catalog (legacy dropout range, unverified; Discrepancy 1). The chart's 462 is the same value.
- LowerBore `44_pressed`, DefaultLowerCup EC44 12 mm: legacy (Discrepancy 2); stack illustrative.
- BasisFork 483 mm, 51 mm offset: matches S1's fork rows (the Cutthroat Deluxe fork).
- BasisLowerCup bare head tube: hypothesis (legacy).
- Forks `firestarterDeluxe483`, `sid100`: catalog. S1 limits suspension forks to 511 mm A2C.

## Chart consistency

**2026-12-01, this source pass.** `measureChartConsistency` on the catalog values after this pass's corrections, from a temporary test (deleted). Mismatch, rounding budget and excess per size; excess ≤ 0 passes.

Basis: 483.0 mm A2C, 51.0 mm offset, lower cup bare_head_tube 0 mm.

- XS: axle height -0.44 mm (budget ±2.59, excess -2.16); wheelbase -0.88 mm (budget ±4.01, excess -3.14)
- S: axle height -0.34 mm (budget ±2.61, excess -2.27); wheelbase -0.21 mm (budget ±4.10, excess -3.89)
- M: axle height -0.34 mm (budget ±2.65, excess -2.31); wheelbase -0.46 mm (budget ±4.22, excess -3.76)
- L: axle height -0.35 mm (budget ±2.70, excess -2.35); wheelbase +0.29 mm (budget ±4.34, excess -4.05)
- XL: axle height -0.02 mm (budget ±2.73, excess -2.71); wheelbase -0.54 mm (budget ±4.43, excess -3.89)

With the basis cup and offset, the published stacks imply 482.53–482.98 mm A2C (minimax 482.75 mm).

## Open questions

- The Alternator chainstay range and head tube standard need a source.
