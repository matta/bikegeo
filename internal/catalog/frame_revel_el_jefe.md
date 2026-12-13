# Revel El Jefe: source record

Catalog chart in [frames.toml](../../data/frames.toml). Sources gathered 2026-12-01 from Revel's own site. Before this record the catalog values had no recorded source (legacy port, `legacy_frame_notes.md`).

## Sources

- S1: https://revelbikes.com/products/revel-el-jefe-sram-eagle-90-kit — El Jefe complete-bike page: frame geometry, frame specifications, build table and FAQ (HTML). Read 2026-12-01.

## Published geometry

S1 "FRAME GEOMETRY", transcribed as printed. Sizes in order SMALL / MEDIUM / LARGE / XL.

- A Effective Top Tube Length: 590mm / 615mm / 640mm / 670mm
- B Seat Tube Length: 374mm / 420mm / 455mm / 460mm
- C Seat Tube Angle: 75°/73.3° in every size
- D Chain Stay Length: 420-435mm in every size
- E Bottom Bracket Drop: 68mm in every size
- F Bottom Bracket Height: 299mm in every size
- G Head Tube Angle: 67.5° in every size
- H Wheel Base: 1121mm / 1146mm / 1167mm / 1199mm
- I Head Tube Length: 86mm / 96mm / 106mm / 116mm
- J Axle to Crown: 510mm in every size
- K Fork Offset: 44mm in every size
- L Trail: 112mm in every size
- M Stack: 599mm / 607mm / 615mm / 627mm
- N Reach: 435mm / 455mm / 474mm / 499mm
- O Standover: 700mm / 735mm / 770mm / 790mm

## Published specs

S1 "FRAME SPECIFICATIONS", verbatim:

- Wheel Size: 29"
- Front Travel: 120mm min / 130mm max
- Rear Travel: 0mm
- Hub Spacing: Boost 148mm rear / 110mm front
- Axles: 177 x 12 x 1.0
- Seatpost Diameter: 31.6mm, 34.9mm Seat Clamp
- Max Seatpost Insertion Depth: SM 180mm, MD 220mm, LG 245mm, XL 275mm
- Rear Brake: 160mm post mount / 180mm max
- Rear Tire Clearance: 29" x 2.6"
- Bottom Bracket: 73mm BSA Threaded
- Max Chainring: 36T max, 55mm Chainline
- Tapered Headtube: IS42 Upper / IS52 Lower
- Bottle Bosses: 3 sets for SM frame (no seatube); 4 sets for MD - XL frames

S1 body text: "Sliding dropouts with 420-435mm chain stay adjustability".

S1 build table: Fork "RockShox SID Ultimate 120mm" in all three builds; Headset "FSA Orbit No.42" (Eagle 90, X0) or "Wolf Tooth Premium" (XX).

S1 FAQ, verbatim:

- "CAN I RUN A RIGID FORK ON THE JEFE? Yes! Just make sure that you've got enough tire clearance and the axle-to-crown length is as close to 510mm as possible."
- "IS THE JEFE'S HEADTUBE ANGLE MEASURED AT SAG? Yes!"

## Discrepancies

1. **Chainstay.** The chart prints only the range `420-435mm`. The catalog's ChainstayMm 425 isn't printed anywhere; legacy inferred it from the wheelbases ("published wheelbases match a 425mm 3D chainstay / 420mm horizontal rear center position").
2. **Seat tube angle** prints as `75°/73.3°` without saying which is which. The catalog uses 75, which matches legacy's reading of it as the effective angle of a bent seat tube.
3. **Fork basis.** The chart prints 510 mm A2C, 44 mm offset, and the FAQ says the head angle is "measured at sag". The catalog's basis is 506 mm (legacy: a 530 mm SID at 20% sag), not the printed 510.
4. XL seat tube (460 mm) is only 5 mm longer than L (455 mm), where the other steps are 35–46 mm. Printed as shown; not obviously a typo.

## Catalog values

- Reach, Stack, Head tube angle, Head tube length, BB drop, Seat tube length, Wheelbase: published, S1, digit for digit in every size.
- SeatTubeAngleDeg 75: published, first value of S1's `75°/73.3°` (Discrepancy 2).
- ChainstayMm 425: derived (legacy, from the wheelbases); not printed (Discrepancy 1).
- MaxChainstayMm 435: published upper end of S1's range.
- MaxPostInsertionMm: added in this pass from S1 (180 / 220 / 245 / 275).
- LowerBore `52_integrated`, DefaultLowerCup IS52 1 mm: standard published (S1 "IS42 Upper / IS52 Lower"); 1 mm stack illustrative.
- BasisFork 506 mm, 44 mm offset: hypothesis (legacy). S1 prints 510 mm (Discrepancy 3).
- BasisLowerCup bare head tube: hypothesis (legacy); with an integrated IS52 cup this is nearly the same.

## Fork limits

`ForkLimits` in the catalog file. Where no rigid maximum is published, rigid forks may run 10 mm past the reference length, a heuristic invented for this tool (Matt's ruling), not a published limit.

- Suspension 130 mm: published "Front Travel: 120mm min / 130mm max". Forks below the minimum stay (Matt's ruling: a shorter fork steepens the geometry rather than stressing the frame).
- Rigid reference 510 mm, longest admitted 520 mm: the chart's 510 mm and the FAQ's "as close to 510mm as possible". No rigid maximum published.

## Chart consistency

**2026-12-01, this source pass.** `measureChartConsistency` on the catalog values after this pass's corrections, from a temporary test (deleted). Mismatch, rounding budget and excess per size; excess ≤ 0 passes.

Basis: 506.0 mm A2C, 44.0 mm offset, lower cup bare_head_tube 0 mm.

- S: axle height +0.90 mm (budget ±2.63, excess -1.73); wheelbase +0.72 mm (budget ±4.09, excess -3.37)
- M: axle height -0.34 mm (budget ±2.65, excess -2.31); wheelbase -0.45 mm (budget ±4.14, excess -3.69)
- L: axle height -1.58 mm (budget ±2.67, excess -1.09); wheelbase +1.38 mm (budget ±4.18, excess -2.80)
- XL: axle height +1.19 mm (budget ±2.68, excess -1.50); wheelbase -1.80 mm (budget ±4.22, excess -2.42)

With the basis cup and offset, the published stacks imply 504.29–507.28 mm A2C (minimax 505.79 mm).

The printed 510 mm, 44 mm basis on a bare head tube fails axle height (worst excess +2.60 mm; wheelbase −1.28 mm passes), so the catalog keeps the legacy 506 mm basis, which passes. The FAQ says the head angle is measured at sag; 510 mm may be the fork's nominal A2C rather than the sagged one the chart is drawn at.

## Open questions

- None. (The printed 510 mm basis fails; see Chart consistency.)
