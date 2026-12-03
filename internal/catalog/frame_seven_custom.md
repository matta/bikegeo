# Seven Custom: source record

Catalog file: `frame_seven_custom.go`. Record written 2026-12-01, and checked the same day against Seven's confirmation form and frame preview drawing, which Matt added. This is Matt's custom Seven frame, so no public manufacturer chart exists.

## Sources

- S1: Seven Cycles "Frame Specification Confirmation" (page 1), "Component Specification Confirmation" (page 2) and "FRAME PREVIEW" drawing (page 3) for this order: Sola 29 S (straight-gauge titanium), dated 11-Nov-26, order date 30-Oct-26, through Cascade Bicycle Studio. Saved as `sources/seven_custom_design_drawing_2026-11-11.pdf`. Read 2026-12-01. The drawing is captioned "This drawing represents the actual dimensions of your frame."
- S2: https://sevencycles.com/category/bikepacking/bp-926d.php — Seven's public geometry footnote 9, read 2026-12-01, for the seat tube convention (see `frame_seven_expedition_926d.md`).

## Published geometry

### S1 page 1, "Frame Geometry" (as printed)

- Seat Tube Length (ctr to ctr): 42.5 cm
- Top Tube Length (effective): 61.8 cm
- Head Tube Angle: 70.0 deg
- Seat Tube Angle: 73.0 deg
- B.B. Drop: 7.9 cm
- B.B. Height (with optimal tire width): 29.5 cm
- Bottom Bracket: 73mm English
- Chain Stay Length: 46.3 cm
- Top Tube Slope (est.): 20 deg
- Toe Overlap*: Yes
- Estimated front center: 67.9 cm
- Head Tube Length (est.) (includes extension): 10.3 cm
- Head Tube Extension (effective): 0.0 cm
- Head Tube Diameter: 44mm
- Seatpost Diameter: 30.9
- ST Slot: Front
- Estimated standover: 81.4 cm
- Rear Axle Spacing: 148
- Wheel Size: 29
- Optimal Tire Width: 2.4
- Max Tire Width: 2.6

### S1 page 1, "Bike Specifications" (suggested specs)

- Recommended saddle height: 74.6 cm
- Plumb line from saddle nose to BB center: 7.6 cm
- Saddle length: 24.5
- Differential between saddle top and stem center: 3.7 cm
- Reach from saddle tail to handlebar: 80.3 cm
- Note: "Actual measurements may vary depending on final component choice." "Specs are determined with rider on bike."

Frame notes, verbatim excerpt: "Specs are based on Form Throne RS saddle on centermount post (24.5:10.2). > Specs are based on 5 cm rise handlebar. Saddle top is 1.3 cm under grip center."

Frame details: Brake Type Flat Mount Disc, Max Rotor 180; Ti Thraxle Flat Mount S Dropouts; Asymmetric UDH Dropout; Dropper Port Lower NDS ST; Moto Seat Stays.

### S1 page 2, "Component Specification Confirmation"

- Fork: Enve Mountain Fork Boost, Supplied by Seven; Steerer Dia.: Tapered; Rake: 5.2
- Stem (sourced by shop): Length 7 cm, Angle 84 deg
- Head Tube Spacer: Recommendation 0.0 cm
- Seat Post (sourced by shop): Center Mount
- Crankset: M8200; Chainrings: 34T

### S1 page 3, "FRAME PREVIEW" drawing labels (inches [mm])

- TT LENGTH 24.3 [618]
- STANDOVER 32.0 [814]
- HT LENGTH 4.1 [103]
- HT ANGLE 70°0'
- BB DROP 3.1 [79]
- ST ANGLE 73°0'
- SADDLE HEIGHT 29.4 [746.0]
- CS LENGTH 18.2 [463]
- ST LENGTH C-C 16.7 [425]
- 2.0 [50.0]: unlabeled vertical dimension above the stem
- HX 18.9 [481]: horizontal, BB center to a point above the stem
- HY 28.6 [727]: vertical, BB center to that point

My reading of the drawing, not labeled on it: the 50.0 mm is the 5 cm handlebar rise from page 1's frame notes, and HX/HY locate the grip center. That fits page 1's "Saddle top is 1.3 cm under grip center": 746 mm saddle height × sin 73° ≈ 713 mm saddle top, plus 13 mm ≈ 726 mm, against HY 727.

S1 prints no stack, reach or wheelbase, and no dimension to the top of the seat tube.

## Discrepancies

1. **Stack, reach and wheelbase are not printed.** Legacy measured stack 631, reach 424 and wheelbase 1136.2 mm off the drawing, yet the Go file labels the size "published". Two checks by hand from S1's printed values:
   - reach = effective top tube − stack / tan(seat tube angle) = 618 − 631 / tan 73° ≈ 425.1 mm, against the catalog's 424 (1.1 mm);
   - wheelbase ≈ front center + √(chainstay² − BB drop²) = 679 + √(463² − 79²) ≈ 1135.2 mm, against the catalog's 1136.2 (1.0 mm), using S1's front center, which S1 calls estimated.
2. **Seat tube top.** S1 gives only the 425 mm C-C length. The catalog adds Seven's public "about 4.5 cm" (S2) to reach the top of the seat tube; S1 doesn't confirm it for this frame.
3. **Saddle height.** Page 1 suggests 74.6 cm and the drawing shows 746.0 mm; these agree. Legacy also quoted 746 mm.
4. Head tube length is marked "(est.)" on page 1 and printed as 103 mm on the drawing.

## Catalog values

- Head tube angle 70, Seat tube angle 73, Head tube length 103, BB drop 79, Chainstay 463: published, S1, digit for digit.
- Stack 631, Wheelbase 1136.2: measured by legacy off the S1 drawing (Discrepancy 1).
- Reach: derived (Matt's ruling, 2026-12-01) as effective top tube − stack / tan(seat tube angle) = 618 − 631 / tan 73° ≈ 425.08 mm, computed from the size's `ReachFromEffectiveTopTubeMm` (618). It replaces legacy's 424 mm drawing measurement. The stack it uses is itself a drawing measurement.
- ChartPrecision: reach is derived, so ReachMm is 0 and the effective top tube gets 0.5 mm (whole millimeters). The chart-consistency check nudges the effective top tube, stack and seat tube angle (0.05°, from the printed "73.0") and re-derives reach each time (2026-12-01).
- SeatTubeLengthMm: S1's 425 mm C-C plus `sevenSeatTubeTopOffsetMm` (45 mm, from S2). This pass changed the offset from an illustrative 35 mm.
- LowerBore `44_pressed`, DefaultLowerCup EC44 12 mm: S1 "Head Tube Diameter: 44mm" and a tapered steerer; EC44 and stack illustrative.
- BasisFork 492 mm, 52 mm rake: S1's ENVE Mountain Fork Boost at rake 5.2; the 492 mm A2C is ENVE's figure for that fork (see `forks_rigid.md`).
- BasisLowerCup EC44 11 mm: hypothesis (legacy). S1's head tube spacer recommendation is 0.0 cm, which says nothing about the lower cup.

## Fork limits

`ForkLimits` in the catalog file. Where no rigid maximum is published, rigid forks may run 10 mm past the reference length, a heuristic invented for this tool (Matt's ruling), not a published limit.

- Suspension 100 mm: Matt's ruling, 2026-12-03. The sources contain no suspension statement.
- Rigid reference 492 mm, longest admitted 502 mm: the ordered ENVE Mountain Boost fork. No rigid maximum published.

## Chart consistency

**2026-12-01, coupled derived-reach rounding.** The check now nudges the effective top tube, stack and seat angle and re-derives reach, instead of nudging reach by ±0.65 mm. Values from a temporary test (deleted):

- Custom: axle height +0.33 mm (budget ±1.69, excess -1.36); wheelbase +1.22 mm (budget ±2.55, excess -1.33). The seat angle's 0.05° contributes 0.60 mm to the wheelbase budget.

The entry below is the earlier run.

**2026-12-01, after deriving reach.** `measureChartConsistency` on the catalog values after this pass's corrections, from a temporary test (deleted). Mismatch, rounding budget and excess per size; excess ≤ 0 passes.

Basis: 492.0 mm A2C, 52.0 mm offset, lower cup EC44 11 mm.

- Custom: axle height +0.33 mm (budget ±1.69, excess -1.36); wheelbase +1.22 mm (budget ±1.95, excess -0.72)

With legacy's 424 mm reach the wheelbase mismatch was +0.14 mm. The derived reach moves the front axle forward about 1.1 mm, so the drawing-measured wheelbase agrees less closely, though still within budget. The basis geometry now gives a wheelbase of about 1137.4 mm, against legacy's drawing measurement of 1136.2 mm and the 1135.2 mm computed from S1's estimated front center (Discrepancy 1).

With the basis cup and offset, the stack implies 492.35 mm A2C. That agreement is expected, not independent: legacy measured the stack and wheelbase off the drawing, which was drawn with this fork.

## Open questions

- Should stack and wheelbase be relabeled "derived (measured from the S1 drawing)"?
- The seat tube top position for this frame: ask Seven, or measure the frame when it arrives.
