# Surly Krampus: source record

Catalog file: `frame_surly_krampus.go`. Sources gathered 2026-12-01 from Surly's own site (the frame is still sold). Before this record the catalog values had no recorded source (legacy port, `legacy_frame_notes.md`).

## Sources

- S1: https://surlybikes.com/products/krampus-frameset-salmon-skin-silver — Krampus frameset page: specifications, metric geometry table, frame specs (HTML). Read 2026-12-01.

## Published geometry

S1 geometry table (Metric), transcribed as printed. Sizes in order Small / Medium / Large / X-Large.

- A. Effective Top Tube: 585.0 / 610.0 / 635.0 / 660.0
- B. Stand Over: 770.0 / 797.0 / 825.0 / 853.0
- C. Reach: 404.0 / 426.0 / 448.0 / 470.0
- D. Stack: 593.0 / 602.0 / 612.0 / 621.0
- E. Total Seat Tube Length: 368.0 / 419.0 / 470.0 / 521.0
- F. Headtube Length: 90.0 / 100.0 / 110.0 / 120.0
- G. Headtube Angle: 69.0 in every size
- H. Seat Tube Angle: 73.0 in every size
- I. BB Drop: 65.0 in every size
- K. Chainstay Length: 435.0 in every size
- L. Fork Length Axle to Crown: 483.0 in every size
- M. Fork Offset: 47.0 in every size
- N. Wheelbase: 1087.0 / 1113.0 / 1138.0 / 1164.0
- Crank Arm Length, Handlebar Width, Stem Length: blank
- Recommended Rider Height: 162.0 - 173.0 / 170.0 - 183.0 / 180.0 - 190.0 / 188.0 - 198.0

## Published specs

S1 Frame Specs, verbatim:

- Wheel/Tire Sizes: 29 x 3.0"
- Frame Construction: 4130 Chromoly, Natch tubing, double-butted main triangle, trumpet flared tubes, TIG welded, E.D. coated
- Suspension Fork Length (Travel): Max. Suspension fork length: 550 x 51mm (29+ 120mm) (Suspension fork length listed at full extension, not at sag)
- Rigid Fork Length: 483mm; Fork Offset: 47mm; Axle to Crown: 483mm
- Rear Spacing: "Gnot-Boost" 145mm; 12 x 142mm or 12 x 148mm (Surly axle included) / 10 x 135mm with Surly 10/12 Adapter Washers (not included)
- Rear and Front Brake (Rotor): Disc - 51mm I.S. (203mm max rotor)
- Headset - Upper: ZS44/28.6; Headset - Lower: EC44/30
- Front Spacing: 15 x 110mm
- Steerer Tube: Ø28.6mm (1-1/8"); Crown Race: Ø30mm (1-1/8"); Stem Clamp: Ø28.6mm (1-1/8")
- Seatpost: Ø30.9mm; Dropper Post Compatible: Yes; Seatpost Clamp: Ø33.1mm
- Bottom Bracket: 73mm threaded (1.37" x 24TPI)
- Crankset (Max Ring): 1x (Mtn): 28T / 1x (Boost): 30T / 2x (Boost): 24/36T
- Weight: Frame 9 lb. 10 oz. for Medium

S1 key feature: "Modern trail standards: dropper post compatibility, 44mm headtube, Gnot-Boost rear spacing, thru-axles, suspension corrected fork".

## Discrepancies

- None between S1 and the catalog. S1 doesn't state the lower cup stack behind the chart. The stock rigid fork has a straight 1-1/8" steerer in an EC44/30 lower cup.

## Catalog values

- Reach, Stack, Head tube angle, Seat tube angle, Head tube length, BB drop, Chainstay, Seat tube length, Wheelbase: published, S1, digit for digit in every size.
- LowerBore `44_pressed`, DefaultLowerCup EC44 12 mm: published standard (S1 EC44/30 lower); stack illustrative.
- BasisFork 483 mm, 47 mm offset: published (S1 rigid fork rows).
- BasisLowerCup EC44 12 mm: hypothesis (legacy).
- Forks `surlyKrampus483`, `sidD1_100Sag15`, `sidD1_110Sag15`, `fox34_120`: catalog (`sidD1_100Sag15` in place of `sid100`, retired 2026-12-04). The Fox 34 120's 534 × 51 mm variant keeps a 51 mm suspension offset. S1 caps suspension forks at 550 mm (static) with 51 mm offset (see Fork limits).

## Fork limits

`ForkLimits` in the catalog file. Where no rigid maximum is published, rigid forks may run 10 mm past the reference length, a heuristic invented for this tool (Matt's ruling), not a published limit.

- Suspension 120 mm and 550 mm static axle-to-crown: published, S1.
- Rigid reference 483 mm, longest admitted 493 mm: the Krampus fork. No rigid maximum published.

## Chart consistency

**2026-12-01, this source pass.** `measureChartConsistency` on the catalog values after this pass's corrections, from a temporary test (deleted). Mismatch, rounding budget and excess per size; excess ≤ 0 passes.

Basis: 483.0 mm A2C, 47.0 mm offset, lower cup EC44 12 mm.

- S: axle height -1.30 mm (budget ±3.70, excess -2.40); wheelbase +0.64 mm (budget ±6.39, excess -5.75)
- M: axle height -1.64 mm (budget ±3.73, excess -2.09); wheelbase +0.22 mm (budget ±6.47, excess -6.25)
- L: axle height -0.97 mm (budget ±3.76, excess -2.79); wheelbase +0.81 mm (budget ±6.55, excess -5.75)
- XL: axle height -1.31 mm (budget ±3.79, excess -2.49); wheelbase +0.39 mm (budget ±6.63, excess -6.24)

With the basis cup and offset, the published stacks imply 481.25–481.96 mm A2C (minimax 481.60 mm).

## Open questions

- None.
