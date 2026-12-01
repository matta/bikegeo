# Sour Pasta Party: source record

Catalog file: `frame_sour_pasta_party.go`. Sources gathered 2026-12-01 from Sour's own site. Before this record the catalog values had no recorded source (legacy port, `legacy_frame_notes.md`), and legacy said its wheelbases were "adapted to modern archetypical 44mm offset fork".

## Sources

- S1: https://sour.bike/bikes/mtb/pasta-party/ — Pasta Party page: geometry table with footnotes, frame text (HTML). Read 2026-12-01. (The older `sour-bicycles.com` domain did not load.)

## Published geometry

S1, transcribed as printed (the head angle uses a decimal comma). Sizes in order S / M / L / XL.

- ST Length (mm)*: 395 / 435 / 485 / 535
- TT Length (mm)**: 582 / 606 / 637 / 664
- Reach (mm): 415 / 437 / 467 / 491
- Stack (mm): 607 / 615 / 619 / 630
- HT Angle (°)***: 66,6 / 66,6 / 66,6 / 66,6
- HT Length (mm): 85 / 95 / 100 / 110
- ST Angle (°)****: 74 / 74 / 74 / 74
- CS Length (mm): 435 / 435 / 435 / 435
- BB Drop (mm): 65 / 65 / 65 / 65
- Wheelbase (mm): 1139 / 1164 / 1197 / 1225
- Fork Length (mm)*****: 520 / 520 / 520 / 520
- Fork Offset (mm): 51 / 51 / 51 / 51
- Wheel Size: 29 / 29 / 29 / 29
- Max Seatpost Insertion (mm)******: 185 / 215 / 265 / 315

Footnotes, verbatim:

- "* measured from the middle of the bottom bracket to the top of the seat tube"
- "** measured horizontal"
- "*** based on a 120 mm suspension fork"
- "**** based on a 120 mm suspension fork"
- "***** based on a 120 mm suspension fork"
- "****** min seat post insertion is 120 mm"

## Published specs

S1 text: "The 44 mm head tube delivers precise steering with minimal weight penalty, while modern standards like the T47 bottom bracket ensure robustness and serviceability under race conditions." The frame and fork specification sections are collapsed on the page and were not transcribed.

## Discrepancies

1. **Wheelbase.** The catalog stored 1128 / 1153 / 1185 / 1214 mm, 11–12 mm shorter than S1's 1139 / 1164 / 1197 / 1225 mm in every size. That matches legacy's note that its wheelbases were adapted to a 44 mm offset fork. This pass replaces them with S1's printed values.
2. **Basis fork.** S1 prints a 520 mm, 51 mm offset fork ("based on a 120 mm suspension fork"). The catalog's basis was 512 mm with 44 mm offset (legacy: a 120 mm fork at 15% sag).
3. S1's T47 bottom bracket differs from the 73 mm BSA that secondary coverage of the 2025 frame reported; not used by the catalog.

## Catalog values

- Reach, Stack, Head tube angle (66.6), Seat tube angle, Head tube length, BB drop, Chainstay, Seat tube length: published, S1, digit for digit.
- WheelbaseMm: published, S1 (corrected in this pass; Discrepancy 1).
- MaxPostInsertionMm: added in this pass from S1 (185 / 215 / 265 / 315). S1 also gives a 120 mm minimum insertion.
- LowerBore `44_pressed`, DefaultLowerCup EC44 12 mm: standard from S1's "44 mm head tube"; EC44 and stack illustrative.
- BasisFork 520 mm, 51 mm offset: published (S1 Fork Length and Fork Offset rows); replaces the legacy 512/44.
- BasisLowerCup EC44 12 mm: hypothesis (legacy); S1 states no cup.
- Allowances: provisional axle-height allowances on every size (Chart consistency).

## Chart consistency

**2026-12-01, this source pass.** `measureChartConsistency` on the catalog values after this pass's corrections, from a temporary test (deleted). Mismatch, rounding budget and excess per size; excess ≤ 0 passes.

Basis: 520.0 mm A2C, 51.0 mm offset, lower cup EC44 12 mm.

- S: axle height -4.00 mm (budget ±1.71, excess +2.29); wheelbase -2.04 mm (budget ±2.26, excess -0.22); allowance axle 2.3 / wheelbase 0.0 mm
- M: axle height -5.18 mm (budget ±1.72, excess +3.46); wheelbase -1.07 mm (budget ±2.26, excess -1.20); allowance axle 3.5 / wheelbase 0.0 mm
- L: axle height -5.77 mm (budget ±1.72, excess +4.05); wheelbase -2.08 mm (budget ±2.27, excess -0.19); allowance axle 4.1 / wheelbase 0.0 mm
- XL: axle height -3.94 mm (budget ±1.72, excess +2.22); wheelbase -2.11 mm (budget ±2.28, excess -0.17); allowance axle 2.3 / wheelbase 0.0 mm

With the basis cup and offset, the published stacks imply 513.72–515.70 mm A2C (minimax 514.71 mm).

No single basis passes both checks. With the frame's 12 mm EC44 cup and Sour's 51 mm offset, the printed stacks imply a 513.7–515.7 mm fork, while the printed wheelbases agree with the stated 520 mm fork (wheelbase excess −0.17 to −1.20 mm). In the same temporary test: the legacy 512/44 basis fails the printed wheelbases by up to +9.44 mm excess; 520/51 on a bare head tube fails both checks (axle +5.35, wheelbase +4.61); 520/51 with a 4 mm cup fails both (axle +1.68, wheelbase +3.02); the best axle-height basis at 51 mm (514.5 mm with a 12 mm cup) still fails the wheelbases by +2.02 mm. The catalog therefore keeps the stated 520/51 fork and carries **provisional** axle-height allowances (2.3 / 3.5 / 4.1 / 2.3 mm), each within 0.1 mm above that size's excess. They need Matt's ruling: the ingest skill reserves allowances for single failing sizes, and every size fails here.

## Open questions

- **Matt's ruling** on the chart's internal inconsistency: keep the provisional allowances, choose another basis, or treat one of the stack or wheelbase columns as unreliable.
