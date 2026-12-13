# Tumbleweed Sunliner: source record

Catalog chart in [frames.toml](../../data/frames.toml). Sources gathered 2026-12-01 from Tumbleweed's own site. Before this record the catalog values had no recorded source (legacy port, `legacy_frame_notes.md`).

## Sources

- S1: https://tumbleweed.cc/products/sunliner — Sunliner (steel) product page: description, complete-bike parts table, frame specifications, frame geometry (HTML). Read 2026-12-01. The site also lists `/products/sunliner-old`, not read.

## Published geometry

S1 "Frame Geometry", transcribed as printed. Sizes in order Small / Medium / Large / Extra Large.

- Effective Top Tube Length: 600mm / 620mm / 640mm / 660mm
- Seat Tube Length: 380mm / 430mm / 480mm / 545mm
- Head Tube Angle: 69° in every size
- Seat Tube Angle: 73° in every size
- Bottom Bracket Drop: 65mm in every size
- Chainstay Length: 456mm in every size
- Head Tube Length: 130mm / 150mm / 175mm / 210mm
- Fork Length: 440mm in every size
- Wheelbase: 1131mm / 1153mm / 1175mm / 1197mm
- Fork Offset: 55mm in every size
- Stack: 590mm / 608mm / 632mm / 664mm
- Reach: 420mm / 434mm / 447mm / 457mm
- Standover Height at center of top tube with 29x2.6" tire: 765mm / 795mm / 835mm / 875mm
- Recommended Rider Height: 5'2"-5'7" / 5'6"-5'10" / 5'10"-6'2" / 6'1"-6'7"
- Recommended Rider Saddle Height: 63-69cm / 68-73cm / 74-80cm / 80-88cm

## Published specs

S1 "Frame Specifications", verbatim:

- Sizes: Small - Medium - Large - Extra Large
- Tubing: Heat-treated, size-specific Chromoly tubing. Oversized triple and quad butted main triangle with integrated gussets
- Tire Clearance: Optimized for 29x2.6”, clearance for up to 29 x 3 (Tested with WTB Ranger tire on 40mm internal rim width)
- Head Tube Diameter: 44mm I.D. for ZS44 upper, EC44 lower cups
- Bottom Bracket: 73mm BSA threaded
- Spacing: Boost 148mm x 12mm thru axle (included)
- Seat Post Diameter: 31.6; Seat Collar Diameter: 35mm (included)
- Driveline: 1x drivetrain specific. Not designed to accommodate a front derailleur
- Chainring Clearance: 38 tooth max
- Brake Compatibility: 180mm or 160mm IS mount, front and rear, with external cable routing
- Fork: Heat-treated chromoly steel unicrown fork with rack and fender eyelets, triple bosses for front cargo racks, 30mm crown race, and 110x15mm thru-axle

S1 parts table: Headset "Cane Creek 40 — ZS upper, EC lower, 30mm Crown Race"; Fork "Steel Unicrown — 110mm Thru Axle Unicrown".

S1 description: "The Sunliner’s non-suspension corrected fork design creates a huge front triangle … The Sunliner can fit up to a 29x3.0" tire".

## Discrepancies

- None between S1 and the catalog. S1 doesn't state the lower cup stack behind the chart; its stock headset is a Cane Creek 40 with an EC44 lower cup and 30 mm crown race.

## Catalog values

- Reach, Stack, Head tube angle, Seat tube angle, Head tube length, BB drop, Chainstay, Seat tube length, Wheelbase: published, S1, digit for digit in every size.
- LowerBore `44_pressed`, DefaultLowerCup EC44 12 mm: published standard (S1); stack illustrative.
- BasisFork 440 mm, 55 mm offset: published (S1 Fork Length and Fork Offset rows).
- BasisLowerCup EC44 13 mm: hypothesis (legacy).
- Forks `sunliner440`: catalog (the stock unicrown fork; S1 says the frame is not suspension corrected).

## Fork limits

`ForkLimits` in the catalog file. Where no rigid maximum is published, rigid forks may run 10 mm past the reference length, a heuristic invented for this tool (Matt's ruling), not a published limit.

- No suspension fork: S1 says the fork design is not suspension corrected.
- Rigid reference 440 mm, longest admitted 450 mm: the unicrown fork. No rigid maximum published.

## Chart consistency

**2026-12-01, this source pass.** `measureChartConsistency` on the catalog values after this pass's corrections, from a temporary test (deleted). Mismatch, rounding budget and excess per size; excess ≤ 0 passes.

Basis: 440.0 mm A2C, 55.0 mm offset, lower cup EC44 13 mm.

- S: axle height +0.43 mm (budget ±3.76, excess -3.33); wheelbase +0.62 mm (budget ±6.34, excess -5.73)
- M: axle height -0.24 mm (budget ±3.82, excess -3.58); wheelbase -0.21 mm (budget ±6.51, excess -6.29)
- L: axle height +0.42 mm (budget ±3.90, excess -3.48); wheelbase -0.25 mm (budget ±6.71, excess -6.46)
- XL: axle height -0.25 mm (budget ±4.01, excess -3.76); wheelbase +0.29 mm (budget ±7.00, excess -6.71)

With the basis cup and offset, the published stacks imply 439.73–440.46 mm A2C (minimax 440.10 mm).

## Open questions

- None.
