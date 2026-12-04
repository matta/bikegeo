# Binary Havok: source record

Catalog file: `frame_binary_havok.go`. Sources gathered 2026-12-01 from Binary Bicycles' own site. Before this record the catalog values had no recorded source (legacy port, `legacy_frame_notes.md`).

## Sources

- S1: https://binarybicycles.com/product/havok-titanium-adventure-bike-frame/ — product page: frame specifications and geometry notes (HTML). Read 2026-12-01.
- S2: https://binarybicycles.com/wp-content/uploads/2024/02/Havok-Geometry-Chart-2026.png — the geometry chart image embedded in S1 (1083×791). Read 2026-12-01. Saved as `sources/binary_havok_geometry_2026.webp` (the server sends WebP despite the `.png` name).

## Published geometry

S2, transcribed as printed. All values in millimeters except the angles. Sizes in order S / M / ML / L / XL.

- Effective Top Tube Length: 545 / 565 / 573 / 586 / 600
- Seat Tube Length: 460 / 480 / 500 / 525 / 555
- Seat Tube Angle: 74 / 74 / 74 / 74 / 74
- Head Tube Length: 115 / 120 / 135 / 150 / 165
- Head Tube Angle: 68.5 / 68.5 / 69 / 69 / 69
- BB Drop: 70 / 70 / 70 / 70 / 70
- Chainstay Length: 445-460 / 445-460 / 445-460 / 445-460 / 445-460
- Fork Length: 485 / 485 / 485 / 485 / 485
- Fork Offset: 45 / 45 / 45 / 45 / 45
- Wheelbase: 1072 / 1092 / 1096 / 1111 / 1126
- Stack: 621 / 627 / 642 / 656 / 670
- Reach: 367 / 386 / 389 / 398 / 408
- Front Center: 636 / 657 / 660 / 675 / 690
- Standover: 783 / 795 / 813 / 833 / 855

S1 notes under "Geometry & Fit", verbatim:

- "Geometry figures are based on a 485mm axle-to-crown fork and 29 x 2.4” tires."
- "Standover height is measured at the midpoint of the top tube."
- "All geometry measurements are listed in millimeters."

## Published specs

S1 "Complete Frame Specifications", verbatim:

- Butted 3AL-2.5V titanium tubing
- 12 x 148mm Boost rear spacing
- Rocker style dropouts (non-UDH currently | coming soon)
- Clearance for up to 29 x 3.0" tires
- Optimized for 485mm axle-to-crown rigid fork
- Suspension corrected for 100mm 29er fork
- 44mm head tube (ZS44 upper / EC44 lower)
- Tapered fork compatible
- 31.6mm seatpost (internal dropper compatible)
- 160mm post mount brake (180mm max with adapter)
- Threaded 73mm BSA bottom bracket
- MTB crank required (53mm chainline)
- Front derailleur compatible (38T/28T)
- External cable routing

## Discrepancies

1. The chart prints the chainstay as the dropout range `445-460` but gives a single wheelbase per size. It does not say which dropout position the wheelbase is drawn at. The catalog assumes the forward 445 mm position.
2. Neither S1 nor S2 states a lower headset cup stack for the chart.

## Catalog values

- Reach, Stack, Head tube angle, Seat tube angle, Head tube length, BB drop, Seat tube length, Wheelbase: published, S2, digit for digit in every size.
- ChainstayMm 445: published lower end of S2's `445-460` range.
- MaxChainstayMm 460: published upper end of S2's range.
- LowerBore `44_pressed`, DefaultLowerCup EC44 12 mm: standard published (S1 "ZS44 upper / EC44 lower"); 12 mm stack illustrative.
- BasisFork 485 mm, 45 mm offset: matches S2's "Fork Length" and "Fork Offset" rows and S1's note. The catalog comment still calls it a legacy hypothesis.
- BasisLowerCup EC44 10 mm: hypothesis (legacy); no source states a cup.
- Forks `sidD1_100Sag15`: catalog (in place of `sid100`, retired 2026-12-04). S1 says "Suspension corrected for 100mm 29er fork". See Fork limits.
- ChartPrecision: legacy, inferred from printed digits.
- Year 2026: S2's file name ("…-2026").

## Fork limits

`ForkLimits` in the catalog file. Where no rigid maximum is published, rigid forks may run 10 mm past the reference length, a heuristic invented for this tool (Matt's ruling), not a published limit.

- Suspension 100 mm: S1 "Suspension corrected for 100mm 29er fork". S1 states no maximum; the stated correction is treated as the limit. Live page rechecked 2026-12-03, with Binary's general FAQ: no fork maximum on either.
- Rigid reference 485 mm, longest admitted 495 mm: S1's "Optimized for 485mm axle-to-crown rigid fork". No rigid maximum published.
- The 495 rigid class is declared in `RigidClasses`, since the 100 mm listing unlocks only 485. The Lithic 498 mm position is beyond the limit.

## Chart consistency

**2026-12-01, this source pass.** `measureChartConsistency` on the catalog values after this pass's corrections, from a temporary test (deleted). Mismatch, rounding budget and excess per size; excess ≤ 0 passes.

Basis: 485.0 mm A2C, 45.0 mm offset, lower cup EC44 10 mm.

- S: axle height -0.06 mm (budget ±2.63, excess -2.57); wheelbase -0.11 mm (budget ±4.18, excess -4.07)
- M: axle height +1.29 mm (budget ±2.64, excess -1.35); wheelbase +0.73 mm (budget ±4.20, excess -3.47)
- ML: axle height -0.03 mm (budget ±2.64, excess -2.61); wheelbase +0.24 mm (budget ±4.26, excess -4.02)
- L: axle height -0.03 mm (budget ±2.66, excess -2.63); wheelbase -0.38 mm (budget ±4.33, excess -3.94)
- XL: axle height -0.04 mm (budget ±2.69, excess -2.65); wheelbase -0.01 mm (budget ±4.39, excess -4.38)

With the basis cup and offset, the published stacks imply 484.93–486.38 mm A2C (minimax 485.66 mm).

## Open questions

- Which dropout position the published wheelbases use.
- Whether the chart assumes a lower cup stack (the 10 mm basis cup is unsourced).
