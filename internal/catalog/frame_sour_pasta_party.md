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
4. **The chart contradicts itself.** Matt ruled on 2026-12-01 to carry this with per-size axle-height allowances (see "How the catalog carries it" below).

   What the checks do. The chart-consistency test builds each size's front end from the printed reach, stack, head angle and head tube length, hangs the basis fork (length and offset) below the head tube on the basis lower cup, and then checks two things: that the front axle comes out level with the rear axle (the rear axle sits the printed BB drop above the bottom bracket), and that the distance between the axles equals the printed wheelbase. Each check has a budget: how far off it may be from rounding of the printed digits alone. Sour prints the head angle to a tenth of a degree (66,6), so its budgets are tight: about ±1.7 mm on axle height and ±2.3 mm on wheelbase.

   What the chart says. S1 prints a 520 mm fork with 51 mm offset ("based on a 120 mm suspension fork") and a 44 mm head tube, which takes an external lower cup; the catalog assumes a 12 mm EC44 cup, since S1 names none.

   What fails. With that fork and cup, every size's front axle comes out 3.9–5.8 mm below the rear axle (S −4.00, M −5.18, L −5.77, XL −3.94 mm), 2.2–4.1 mm beyond the budget. Turned around, the printed stacks imply a fork-plus-cup about 4–6 mm shorter along the steering axis: a 513.7–515.7 mm fork on the 12 mm cup. Yet with the stated 520 mm fork the printed wheelbases pass (excess −0.17 to −1.20 mm). Shortening the fork to satisfy the stacks also pulls the front axle back (a 5 mm shorter fork moves it about 2 mm rearward at 66.6°), and the wheelbases then fail.

   What was tried, in the temporary test of this source pass:
   - every fork length, with offsets from 44 to 55 mm, with and without a cup: no single basis passes both checks in every size;
   - the best basis for the stacks (514.5 mm, 51 mm offset, 12 mm cup): wheelbases fail by up to +2.02 mm beyond budget;
   - 520/51 on a bare head tube: both checks fail (axle +5.35, wheelbase +4.61 mm excess);
   - 520/51 on a 4 mm cup: both fail (axle +1.68, wheelbase +3.02 mm excess);
   - legacy's 512/44 basis: wheelbases fail by up to +9.44 mm excess.

   Possible causes, my hypotheses, none confirmed: Sour computed stacks and wheelbases with different fork or headset assumptions (for example the wheelbases with the 520 mm fork and the stacks with a sagged or shorter fork, or a different lower cup height); or one column was revised and the other not. S1 doesn't say which column is authoritative.

   What it affects. Fit predictions with a real fork don't read the basis: they place the frame from its printed reach, stack and angles and the chosen fork's own length, so the allowances don't change any prediction. The predictions are only as good as the printed stacks, though. If the stacks are the wrong column, the real head tube top sits roughly 4–6 mm higher than printed, and predicted hand positions are low by about as much. If the wheelbases or the stated fork are the wrong column, the stacks and the predictions stand. Measuring a real frame's stack would settle it. The basis view (`fork=basis`) builds the bike on the stated fork, so it inherits the mismatch.

   How the catalog carries it. The catalog keeps every printed number and the stated 520/51 fork, so the wheelbase check passes as printed, and gives each size an axle-height allowance just above its excess: S 2.3, M 3.5, L 4.1, XL 2.3 mm. The ingest skill normally reserves allowances for a single failing size; Matt ruled that this chart, where every size fails by a similar amount, is carried the same way rather than by choosing a basis that contradicts the printed fork.

## Catalog values

- Reach, Stack, Head tube angle (66.6), Seat tube angle, Head tube length, BB drop, Chainstay, Seat tube length: published, S1, digit for digit.
- WheelbaseMm: published, S1 (corrected in this pass; Discrepancy 1).
- MaxPostInsertionMm: added in this pass from S1 (185 / 215 / 265 / 315). S1 also gives a 120 mm minimum insertion.
- LowerBore `44_pressed`, DefaultLowerCup EC44 12 mm: standard from S1's "44 mm head tube"; EC44 and stack illustrative.
- BasisFork 520 mm, 51 mm offset: published (S1 Fork Length and Fork Offset rows); replaces the legacy 512/44.
- BasisLowerCup EC44 12 mm: hypothesis (legacy); S1 states no cup.
- Allowances: axle-height allowances on every size, 2.3 / 3.5 / 4.1 / 2.3 mm, by Matt's ruling (2026-12-01; Discrepancy 4).

## Chart consistency

**2026-12-01, this source pass.** `measureChartConsistency` on the catalog values after this pass's corrections, from a temporary test (deleted). Mismatch, rounding budget and excess per size; excess ≤ 0 passes.

Basis: 520.0 mm A2C, 51.0 mm offset, lower cup EC44 12 mm.

- S: axle height -4.00 mm (budget ±1.71, excess +2.29); wheelbase -2.04 mm (budget ±2.26, excess -0.22); allowance axle 2.3 / wheelbase 0.0 mm
- M: axle height -5.18 mm (budget ±1.72, excess +3.46); wheelbase -1.07 mm (budget ±2.26, excess -1.20); allowance axle 3.5 / wheelbase 0.0 mm
- L: axle height -5.77 mm (budget ±1.72, excess +4.05); wheelbase -2.08 mm (budget ±2.27, excess -0.19); allowance axle 4.1 / wheelbase 0.0 mm
- XL: axle height -3.94 mm (budget ±1.72, excess +2.22); wheelbase -2.11 mm (budget ±2.28, excess -0.17); allowance axle 2.3 / wheelbase 0.0 mm

With the basis cup and offset, the published stacks imply 513.72–515.70 mm A2C (minimax 514.71 mm).

No single basis passes both checks; Discrepancy 4 explains the conflict, what was tried and how the catalog carries it. Each allowance is within 0.1 mm above that size's excess.

## Open questions

- Which column is authoritative, the stacks or the wheelbases (Discrepancy 4)? Only Sour can say; asking matters only if the front end must be trusted to better than about 5 mm.
