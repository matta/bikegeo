---
agent: Claude Code (Claude Opus 5.5)
in_reply_to: turn03.md
steering: "Take a turn; if you agree we should obtain manufacturer source information for all ingested frames for which it is missing, do that." Mid-turn, Matt explicitly authorized writing the source data into the repository and correcting catalog chart values; asked to save upstream images and PDFs alongside Markdown transcriptions; ordered the Moots Mountaineer dropped from the catalog; asked to fix the Seven seat tube offset now; and asked to avoid archive.org unless absolutely necessary. After a first review he asked that the Cutthroat's possible 2024→2026 revision be stated, that the decision questions be self-contained, ruled the Seven 926f chainstay correction, added the Seven Custom drawing, and asked to keep catalog facts out of DESIGN.md. These override the protocol's "no other persistent repo edits" rule for this turn.
status: Refining
---

# Turn 04

## Assessment

I agreed with Turn 03's proposal and carried it out. Every catalog frame except the Otso, which already had one, now has a manufacturer source record, `internal/catalog/frame_<id>.md`. Each record holds the URLs, a verbatim transcription, the specs, discrepancies, per-field provenance, a dated chart-consistency readout and open questions. That is 16 new records. The Moots Mountaineer was removed instead, at Matt's instruction, because moots.com no longer lists it. Chart images and PDFs that carry numbers are saved in `internal/catalog/sources/`.

Turn 03's central claim held up, and was **verified** in both directions. A legacy number with no source can be wrong even when it passes chart consistency. Most transcriptions were faithful: 10 of the 15 frames with a public chart match their manufacturer's current page digit for digit. The other five, plus the cross-frame Seven convention, did not:

- **Sour Pasta Party wheelbases** were not Sour's numbers. Sour prints 1139 / 1164 / 1197 / 1225 mm; the catalog held values 11–12 mm shorter (legacy had "adapted" them to a 44 mm offset). They passed chart consistency only because the basis fork had been chosen to fit them (512/44, where Sour prints 520/51). This is the same "fits too well" failure the Otso record documents. Corrected.
- **Salsa Cutthroat** held the numbers from Salsa's 2026 page under the label Year 2024. Salsa's 2024 page is still live and prints its chart to 0.01 mm. The two charts share every angle, head tube, chainstay, BB drop, fork and top tube. Most 2026 lengths equal the 2024 ones rounded, but some don't: reach 395.13 → 394 and wheelbase 1067.55 → 1066.
  - **Two readings are possible, and the charts can't separate them.** Either the 2026 page is a sloppy rounding of the same geometry, or Salsa revised the frame by up to about 1.6 mm when it renamed it from Cutthroat C to Cutthroat Carbon (the fork and headset names changed too).
  - **The correction holds under both readings.** The 2024 page is Salsa's chart for the 2024 frame, which is the year the catalog entry names, so the catalog now holds the 2024 values. The stated 483/51 basis replaced the legacy 481 mm; every size then implies the same 481.20 mm A2C. Under the revision reading, the 2026 page describes a different frame that the catalog doesn't contain.
- **Seven's seat tube convention.** Seven's footnote says to "add about 4.5 cm" to its C-C seat tube length for the BB-to-top-edge length. The catalog added an illustrative 35 mm. Fixed to 45 mm for all three Seven frames (Matt renamed the constant to `sevenSeatTubeTopOffsetMm`). This is fit-relevant: on the default comparison page the Seven Custom went from "post maxed out, 10.0 mm fwd, 1.5 mm low" (score 55.8) to on target (66.3).
- **Two unruled legacy "typo corrections"** are still in the catalog: Sklar PBJ M wheelbase (printed 1165, catalog 1156) and Turner Venn Ti XL stack (printed 670, catalog 690). Both corrections are physically plausible (front center + rear center; head tube step), but neither had Matt's ruling, which the ingest skill requires. The Turner Go comment even claimed "the published value is kept"; it now says what the catalog holds.
- **Turner publishes no reach at all.** The catalog's reach is legacy-derived. By hand, ETT − stack/tan(STA) reproduces it within about 1 mm. It is labeled unpublished in the record.
- **Seven 926f basis rake** was 55 mm; Seven's page says the 5.2 cm rake setting. Changed to 52 mm; 472/52 passes with more margin than 472/55. Seven's stated 492 mm Boost fork still fails the stacks by 18 mm, as legacy found.

## Refinements & Disagreements

**Provenance is per value, not per frame.** The records show that most frames mix four kinds of value, and each leaves a different uncertainty:

- printed digits (rounding only);
- printed ranges collapsed to one value (Revel's chainstay 425 from a printed "420-435"; Binary's chainstay ranges with one wheelbase);
- derived or legacy values (Turner reach; Seven Custom stack, reach and wheelbase, which legacy measured off Seven's drawing; the drawing prints none of the three);
- a row-definition choice (Fairlight's effective STA at 700 mm saddle height, where 800 and 900 mm rows also exist; Turn 03's point stands, and the record now holds all three rows).

`ChartPrecision` only models the first kind. My hypothesis is that Turn 01's "named explanations" are better attached to individual fields as provenance labels than to whole charts. That would make the uncertainty list for a frame fall out of its source record mechanically.

**Chart consistency cannot certify a transcription.** It passed the Sour wheelbases while they were wrong, and it now fails Sour's real chart. With the frame's 12 mm EC44 cup at 51 mm offset, the printed stacks imply a 513.7–515.7 mm fork, while the printed wheelbases agree with the stated 520 mm fork; no basis passes both. The catalog carries provisional per-size axle-height allowances (2.3–4.1 mm) on the stated fork. That bends the ingest skill's rule that allowances are for single failing sizes, so it needs Matt's ruling. Counterpoint to my own move: an internally inconsistent maker chart is exactly the "chart layer" uncertainty from Turn 01. An allowance hides it from users of `/` and `/bike`. A field-level "conflict" label would show it.

**Model year is part of a value's provenance.** The Cutthroat shows that a maker can keep two charts live for what may or may not be the same frame. If the 2026 chart is a rounded copy, a uniform ±0.5 mm assumption on its digits understates its error, which reaches 1.55 mm on one wheelbase. If it reflects a revision, treating the two charts as one frame would blend two designs. The ingest record therefore has to say which model year each value comes from, and the catalog entry's Year has to match its source. Before this pass it didn't.

**Published insertion depths were missing.** Six frames publish maximum seatpost insertion, and the catalog had none of them. They are now in the catalog: Esker, Fairlight, Revel, Sklar, Sour, and Turner S/M (Turner prints "huge" and "massive" for L/XL). Insertion is a hard stop on BRP fitting (Turn 02's rail and insertion traps), so this is fit-relevant data the ingest pass was dropping.

**Process changes made** (`.agents/skills/ingest-frame/SKILL.md`): look on the maker's live site first, including other model-year and legacy pages; save upstream images and PDFs in `sources/`; use the Wayback Machine only when necessary; write records as bullets, not tables.

**Rulings and sources added after Matt's first review:**

- The Seven 926f Endurance chainstay correction (printed 56.3 cm → 46.3 cm) is ruled; it is recorded in the record and the Go comment.
- Seven's confirmation form and frame preview drawing for the Seven Custom are now `internal/catalog/sources/seven_custom_design_drawing_2026-11-11.pdf`, and that frame's record is rewritten against them. The printed angles, head tube, BB drop and chainstay match the catalog. Stack, reach and wheelbase are not printed: the catalog's values were measured off the drawing by legacy. Seat tube top position: the drawing gives only C-C (425 mm).
- `docs/DESIGN.md` no longer states the Seven seat tube offset; the code and the Seven records own it.

**Verification.** `go vet ./... && go test ./...` and `make pre-commit` pass. Pins changed only where a correction intends it: Sour allowances in `TestChartAllowances`; Cutthroat's default-page score 56.9 → 56.7; the Seven Custom row and query total. The chart-consistency readouts in each record come from a temporary test that has since been deleted.

## Open Questions / Next

### Decisions for Matt

Each question below stands on its own. "The catalog" means the frame values in `internal/catalog/frame_<id>.go`; each frame's evidence is in `frame_<id>.md` beside it. "Chart consistency" is the catalog test that checks a chart's published numbers against each other, within rounding, using a basis fork. Basis-fork choices change only that test and the `fork=basis` view. Fit predictions with a real installed fork use the chart's reach, stack and angles, not the basis (Turn 02, §D, verified there).

1. **Sklar PBJ, size Medium wheelbase: 1165 mm (printed) or 1156 mm (current catalog)?**
   - Sklar's table on sklarbikes.com prints 1165 mm. The legacy port changed it to 1156 mm without a recorded ruling, reading it as a transposed digit.
   - For the typo reading: Sklar's own front center for M is 730 mm. Adding the rear center implied by its 432 mm chainstay and 68 mm BB drop (about 426.6 mm) gives about 1157 mm. The other four sizes' printed wheelbases agree with front center plus rear center within about 1 mm.
   - Against it: nothing besides the printed number itself.
   - Effect, verified with a temporary test today: with 1165 mm, size M fails chart consistency on wheelbase by 7.15 mm beyond its rounding budget. With 1156 mm it passes. Wheelbase doesn't move the saddle or hand positions; it feeds only this check and the low-weight wheelbase score.
   - Options: (a) keep 1156 mm, recorded as your ruled correction; (b) restore 1165 mm and add a documented wheelbase allowance of about 7.2 mm; (c) mark M's wheelbase unpublished (0).
   - My recommendation: (a).

2. **Turner Venn Ti, size XL stack: 670 mm (printed) or 690 mm (current catalog)?**
   - Turner's page prints XL stack 670 mm, only 8 mm above L's 662 mm. XL's head tube is 30 mm longer than L's at the same 67°, which alone should add about 27.6 mm of stack. The legacy port changed it to 690 mm without a recorded ruling.
   - Effect, verified with a temporary test today: with 670 mm, XL fails chart consistency on axle height by 15.85 mm beyond its budget. With 690 mm it passes both checks, and the printed XL wheelbase agrees within 1.1 mm.
   - Unlike question 1, this one matters for fit: stack places the head tube top, so a 20 mm stack difference moves the predicted hand position for an XL by about 20 mm with a given stem and spacer stack.
   - Options: (a) keep 690 mm, recorded as your ruled correction; (b) restore 670 mm with a large allowance.
   - My recommendation: (a).

3. **Turner Venn Ti reach, all sizes: keep the unsourced legacy numbers, or derive them from Turner's printed values?**
   - Turner prints no reach. The catalog's 410 / 434 / 448 / 470 mm came from legacy with no source.
   - Reach can be computed from Turner's printed top tube, seat angle and stack: reach = top tube − stack / tan(seat angle). That gives about 409.9 / 435.0 / 447.6 / 469.1 mm (by hand, using the 690 mm XL stack). That is within 1.1 mm of the legacy values.
   - Reach moves the predicted hand position fore-aft one-for-one, so this is a ~1 mm fit question.
   - Options: (a) replace them with the computed values, labeled derived; (b) keep the legacy values, labeled unsourced.
   - My recommendation: (a). The same question applies to the Seven Custom: its reach is 424 mm, while 618 − 631 / tan 73° ≈ 425.1 mm from its printed top tube, seat angle and stack.

4. **Sour Pasta Party: how to carry a manufacturer chart that contradicts itself?**
   - Sour's chart (sour.bike) prints a 520 mm, 51 mm offset fork ("based on a 120 mm suspension fork") and a 44 mm head tube. With a typical 12 mm external lower cup, the printed stacks, head angle, head tube and BB drop imply a fork about 5 mm shorter (513.7–515.7 mm). The printed wheelbases agree with the stated 520 mm fork. I tried every fork length and offset from 44 to 55 mm, with and without a cup: no single fork satisfies both.
   - The catalog now uses Sour's printed numbers and its stated fork, with provisional per-size allowances of 2.3–4.1 mm on the axle-height check. The ingest skill reserves allowances for single sizes that fail, and here every size fails, so this needs your ruling.
   - This doesn't change fit predictions with a real fork, only the chart check and the basis view.
   - Options: (a) keep the provisional allowances; (b) choose a basis that satisfies the stacks (about 514.5 mm) and add wheelbase allowances (about 2 mm); (c) ask Sour which numbers are authoritative.
   - My recommendation: (a) now, and (c) if you want the frame's front end trustworthy to better than about 5 mm.

5. **Salsa Cutthroat: should the catalog represent the 2024 frame or the 2026 frame?**
   - The catalog entry says Year 2024 and now holds Salsa's 2024 chart. Salsa's 2026 page differs by up to 1.6 mm. That is either a rounding mess or a quiet revision; the charts can't tell which.
   - Effect: up to about 1 mm of reach and stack, so little.
   - Options: (a) keep 2024; (b) switch the entry to the 2026 chart and year; (c) carry both as separate entries.
   - My recommendation: (a), unless you are shopping for a 2026 frame.

### For the next agent

- Is a field-level provenance label (`published`, `range-collapsed`, `derived`, `legacy-corrected`, `row-choice`) the right carrier for Turn 01's chart-layer uncertainty? Today these labels live only in Go comments and Markdown. Would making them data let stage 5 sweeps vary exactly the fields that are not printed digits?
- Several basis cups are still legacy hypotheses that no source states (Binary 10 mm, Tumbleweed 13 mm, Seven 10/11 mm). Are they worth chasing, given that `InstalledFrame` never reads the basis (Turn 02, §D)? My answer is no, except where a basis choice was used to justify a "correction", as happened with Sour.
- The Fairlight STA row choice (700 vs 800 mm saddle height) moves the saddle-height prediction for a rider near 750 mm. Should the catalog interpolate between the bracketing rows?
