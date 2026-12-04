# Binary Kinetik: source record

Catalog file: `frame_binary_kinetik.go`. Sources gathered 2026-12-01 from Binary Bicycles' own site. Before this record the catalog values had no recorded source (legacy port, `legacy_frame_notes.md`).

## Sources

- S1: https://binarybicycles.com/product/kinetik-titanium-bikepacking-expedition-frame/ — product page: key features and geometry notes (HTML). The older URL `/product/kinetik-titanium-expedition-frame/` redirects here. Read 2026-12-01.
- S2: https://binarybicycles.com/wp-content/uploads/2024/02/Kinetik-Geometry-Chart-2026.png — the geometry chart image embedded in S1 (1149×843). Read 2026-12-01. Saved as `sources/binary_kinetik_geometry_2026.webp` (the server sends WebP despite the `.png` name).

## Published geometry

S2, transcribed as printed. Millimeters except angles and inseam. Sizes in order S / SMD / M / ML / L / XL.

- Inseam Length: 28-30 / 29-31.5 / 31-32.5 / 32-33.5 / 32.5-34 / 33.5+
- Effective Top Tube Length: 593 / 609 / 613 / 625 / 638 / 651
- Seat Tube Length: 390 / 415 / 420 / 440 / 480 / 508
- Seat Tube Angle: 74 / 74 / 74 / 74 / 74.5 / 74.5
- Head Tube Length: 100 / 100 / 110 / 130 / 145 / 160
- Head Tube Angle: 67 / 67 / 67 / 67 / 67 / 67
- BB Drop: 60 / 60 / 60 / 60 / 60 / 60
- Chainstay Length: 455-472 in every size
- Fork Length: 512 in every size
- Fork Offset: 44-51 in every size
- Wheelbase: 1151 / 1167 / 1172 / 1187 / 1208 / 1223
- Stack: 616 / 616 / 625 / 643 / 657 / 671
- Reach: 417 / 433 / 434 / 441 / 456 / 465
- Front Center: 703 / 719 / 724 / 738 / 759 / 774
- Standover: 771 / 792 / 821 / 840 / 867 / 887

S1 notes under "Kinetik Titanium Expedition Frame Geometry", verbatim:

- "Geometry numbers are in millimeters."
- "Dimensions are using an unsagged 29er 120mm fork and 29 x 3.0 wheels and tires."
- "Standover is measured from the midpoint between the seat tube and the head tube."
- Small and Small-Medium have a curved top tube; Medium through X-Large a straight one.

## Published specs

S1 "Key features", verbatim:

- MATERIAL: Butted titanium tubing — 3Al-2.5V (Grade 9)
- TRAVEL: 100mm up to 120mm; "29er 100mm fork recommended for sizes SM & SMD"; "Rigid forks ~500mm axle to crown"; "44m-51mm offset" [sic]
- WHEEL and TIRE SIZE: 27.5 x 3.0 max; 29 x 3.0 max
- HUB SPACING: 12mm x 148mm
- DROPOUTS: rocker-style; adjustable; non-UDH at this time
- REAR BRAKE: 160mm post mount / 180mm max with adapter
- SEATPOST: 31.6mm diameter; 35mm seat post clamp; internal dropper compatible
- BOTTOM BRACKET: threaded 73mm BSA
- CHAINRING: 38T; CHAINLINE: 55mm
- HEADTUBE: 44mm straight; tapered fork compatible; ZS44 upper / EC44 lower headset
- CABLE GUIDES: external

## Discrepancies

1. **Fork length vs. "unsagged".** S1 says the chart uses "an unsagged 29er 120mm fork", but S2's Fork Length is 512 mm in every size. The catalog's 120 mm forks are 530–536 mm static (`fox34_120` is 534 mm). The legacy port explained 512 as a 530 mm fork at 15% sag. The two readings can't both be right: either the note is wrong about sag, or the chart's basis fork is an unusually short 120 mm fork.
2. Chainstay is printed as the range `455-472`, with one wheelbase per size; the dropout position behind the wheelbase isn't stated.
3. Fork offset is printed as the range `44-51`; the wheelbase and front center can only correspond to one offset.

## Catalog values

- Reach, Stack, Head tube angle, Seat tube angle, Head tube length, BB drop, Seat tube length, Wheelbase: published, S2, digit for digit in every size.
- ChainstayMm 455: published lower end of S2's range. MaxChainstayMm 472: upper end.
- LowerBore `44_pressed`, DefaultLowerCup EC44 12 mm: standard published (S1); 12 mm stack illustrative.
- BasisFork 512 mm, 44 mm offset: the A2C matches S2's Fork Length; 44 mm is one end of S2's offset range. The catalog comment's "120 mm fork at 15% sag" story is legacy and conflicts with S1's "unsagged" note (Discrepancy 1).
- BasisLowerCup EC44 10 mm: hypothesis (legacy); unsourced.
- Forks `fox34_120`, `sidD1_110Sag15`, `sidD1_100Sag15`: catalog (`sidD1_100Sag15` in place of `sid100`, retired 2026-12-04).
- ChartPrecision: legacy, inferred from printed digits.
- Year 2026: S2's file name.

## Fork limits

`ForkLimits` in the catalog file. Where no rigid maximum is published, rigid forks may run 10 mm past the reference length, a heuristic invented for this tool (Matt's ruling), not a published limit.

- Suspension 120 mm: published travel "100mm up to 120mm".
- Rigid reference 500 mm, longest admitted 510 mm: "Rigid forks ~500mm axle to crown". No rigid maximum published.

## Chart consistency

**2026-12-01, this source pass.** `measureChartConsistency` on the catalog values after this pass's corrections, from a temporary test (deleted). Mismatch, rounding budget and excess per size; excess ≤ 0 passes.

Basis: 512.0 mm A2C, 44.0 mm offset, lower cup EC44 10 mm.

- S: axle height +0.64 mm (budget ±3.96, excess -3.32); wheelbase +0.56 mm (budget ±6.62, excess -6.06)
- SMD: axle height +0.64 mm (budget ±3.96, excess -3.32); wheelbase +0.56 mm (budget ±6.62, excess -6.06)
- M: axle height +0.43 mm (budget ±3.99, excess -3.56); wheelbase +0.47 mm (budget ±6.70, excess -6.23)
- ML: axle height +0.02 mm (budget ±4.06, excess -4.04); wheelbase +0.29 mm (budget ±6.87, excess -6.58)
- L: axle height +0.22 mm (budget ±4.11, excess -3.90); wheelbase +0.15 mm (budget ±6.99, excess -6.84)
- XL: axle height +0.41 mm (budget ±4.16, excess -3.75); wheelbase +0.01 mm (budget ±7.11, excess -7.10)

With the basis cup and offset, the published stacks imply 512.02–512.69 mm A2C (minimax 512.36 mm).

The printed 512 mm, 44 mm basis fits the chart closely: every wheelbase is within 0.56 mm. At 51 mm offset the same fork fails the wheelbase check (excess +0.41 mm), so the chart is drawn at the 44 mm end of the printed offset range.

## Open questions

- Is the 512 mm basis sagged or not (Discrepancy 1)?
- Which offset (44 or 51) and dropout position the wheelbases use.
