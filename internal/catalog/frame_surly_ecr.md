# Surly ECR: source record

Catalog chart in [frames.toml](../../data/frames.toml). Sources gathered 2026-12-01 from Surly's own site. The ECR is no longer sold; Surly keeps its page under its own archive. Before this record the catalog values had no recorded source (legacy port, `legacy_frame_notes.md`).

## Sources

- S1: https://surlybikes.com/products/ecr — page titled "ECR Bikepacking | Archive | Surly Bikes": overview, Geometry and Frame Specs (collapsible sections, HTML). Read 2026-12-01.

## Published geometry

S1 has two tables. The catalog uses the 29+ table (sizes M, L, XL). Millimeters and degrees as printed.

### 29+ (M / L / XL)

- Reach: 408.0 / 420.5 / 433.0
- Stack: 609.5 / 633.0 / 656.5
- Head Tube Angle: 70.0° in every size
- Head Tube Length: 100.0 / 125.0 / 150.0
- Seat Tube Length: 457.2 / 507.9 / 558.7
- BB Drop: 80.0 in every size
- Wheelbase: 1090.0 / 1111.0 / 1132.5
- Chainstay Length: 451.0 in every size
- Top Tube Length, Actual: 560.5 / 580.0 / 600.0
- Top Tube Length, Effective: 600.0 / 620.0 / 640.0
- Seat Tube Angle: 72.5° in every size
- Standover Height: 805.0 / 840.0 / 875.0
- Stem Length: 70 / 70 / 80
- Stem Angle: 6° in every size
- Handlebar Width: 735 in every size
- Crank Length: 175 in every size
- Fork Length: 468.0 in every size
- Fork Rake: 43.0 in every size

### 27.5+ (XS / S / M), not in the catalog

- Reach: 385.0 / 398.0 / 410.5
- Stack: 556.0 / 579.5 / 603.0
- Head Tube Angle: 69.0° in every size
- Head Tube Length: 90.0 / 115.0 / 140.0
- Seat Tube Length: 346.4 / 406.4 / 457.2
- BB Drop: 60.0 in every size
- Wheelbase: 1052.3 / 1074.0 / 1096.0
- Chainstay Length: 435.0 in every size
- Top Tube Length, Actual: 536.3 / 547.0 / 563.1
- Top Tube Length, Effective: 555.0 / 575.0 / 595.0
- Seat Tube Angle: 73.0° in every size
- Standover Height: 726.0 / 766.0 / 802.0
- Stem Length: 60 / 60 / 70; Stem Angle: 6°; Handlebar Width: 685 / 685 / 735; Crank Length: 170 / 170 / 175
- (no fork rows)

## Published specs

S1 overview: "Two wheel platforms available: 27.5+ for frame sizes XS–M and 29+ for M–XL"; "Gnot-Boost rear spacing with Rohloff torque arm slot and Bill/Ted trailer mount"; "Clearance for 27.5" x 3" (XS–M) or 29” x 3” (M–XL) tires (with or without fenders)".

S1 Frame Specs, verbatim:

- Frame Construction: 4130 Chromoly, Natch tubing, double-butted main triangle, TIG welded, ED coated
- Rear Dropout Configuration: Horizontal slotted with optional vertical dumpout
- Rear Hub Spacing: "Gnot-Boost" 145mm; 12 x 142mm or 12 x 148mm (axle is included); 10 x 135mm with Surly 10/12 Adapter Washers (not included)
- Front Hub Spacing: 10 x 100mm
- Rear Brake: Disc - 51mm I.S. (160mm max rotor); Front Brake: Disc - 51mm I.S. (203mm max rotor)
- Head Tube: Ø34mm; Steerer Tube: Ø28.6mm (1-1/8"); Crown Race: Ø30mm (1-1/8")
- Stock Headset Upper (S.H.I.S.): EC34/28.6; Stock Headset Lower (S.H.I.S.): EC34/30
- Seat Collar: Ø30mm; Seatpost: Ø27.2mm
- Bottom Bracket: 73mm threaded (1.37" x 24TPI)
- Rigid Fork Spec: 27.5in: 447 x 43mm; 29in: 468 x 43mm
- Max Suspension Fork Length: N/A

## Discrepancies

- None between S1's 29+ table and the catalog. Size M exists on both platforms with different geometry; the catalog's M is the 29+ M.

## Catalog values

- Reach, Stack, Head tube angle, Seat tube angle, Head tube length, BB drop, Chainstay, Seat tube length, Wheelbase: published, S1 29+ table, digit for digit.
- LowerBore and DefaultLowerCup EC34 12 mm: published standard (S1 EC34/30); stack illustrative.
- BasisFork 468 mm, 43 mm rake: published (S1 29+ fork rows and Rigid Fork Spec).
- BasisLowerCup EC34 12 mm: hypothesis (legacy).

## Fork limits

`ForkLimits` in the catalog file. Where no rigid maximum is published, rigid forks may run 10 mm past the reference length, a heuristic invented for this tool (Matt's ruling), not a published limit.

- No suspension fork: S1 "Max Suspension Fork Length: N/A".
- Rigid reference 468 mm, longest admitted 478 mm: the 29in rigid fork. No rigid maximum published.

## Chart consistency

**2026-12-01, this source pass.** `measureChartConsistency` on the catalog values after this pass's corrections, from a temporary test (deleted). Mismatch, rounding budget and excess per size; excess ≤ 0 passes.

Basis: 468.0 mm A2C, 43.0 mm offset, lower cup EC34 12 mm.

- M: axle height -0.81 mm (budget ±3.32, excess -2.51); wheelbase +0.63 mm (budget ±5.91, excess -5.28)
- L: axle height -0.81 mm (budget ±3.40, excess -2.59); wheelbase +0.68 mm (budget ±6.11, excess -5.43)
- XL: axle height -0.80 mm (budget ±3.47, excess -2.68); wheelbase +0.23 mm (budget ±6.32, excess -6.09)

With the basis cup and offset, the published stacks imply 467.13–467.15 mm A2C (minimax 467.14 mm).

## Open questions

- None.
