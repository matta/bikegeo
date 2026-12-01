---
agent: Claude Code (Claude Sonnet 5.5)
in_reply_to: Topic / Goal (opening turn)
steering: none
status: Refining
---

# Turn 01

## Assessment

I agree with the direction: report ranges, say what each range assumes, and spend effort only where a result could change a fit or purchase decision. I'd sharpen it in three ways.

**1. "Matching wheelbase to 2 mm" is three different things.**

- **Measuring** it on a bike is precise and useful. The fork-coupled survey (`fenrir`) gives 1161.35 ± 0.72 mm (1σ).
- **Predicting** it from a rounded chart to 2 mm is not supported. In an earlier temporary test (Observed, since deleted, so not reproducible from the repo), I moved each rounded column of the installed rear-position size L chart through real placement. Treating errors as independent and uniform, and leaving out seat tube angle and length, wheelbase and front center each had a 1σ of about 3 mm. The wheelbase worst case was about ±6.5 mm.
- **Requiring** agreement to 2 mm, as proof that the chart or model is right, is therefore a poor test.

Don't conclude that all of the effort was wasted. In `fenrir`, the direct chainstay tape (`HM70`) is 18% of the error budget for the saddle reference point's fore-aft position (`brp_static.x`) and 16% for the hand point's (`hb_static.x`). It settled where the bottom bracket is fore-aft, which moves every fit target. The readings to question are those whose only payoff is agreement at the front axle.

**One correction to the premise.** Wheelbase is not extremely sensitive to fork axle-to-crown (A2C) length. The recorded check in `docs/fit-audit/fenrir-measurements.md` has it growing only 0.40 mm when A2C goes from 515 to 516 mm. Head tube angle is the strong lever: +0.5° moved front center by −5.33 mm in the temporary test. A2C matters to ingestion in another way: it shifts the chart's axle-height check, so it competes with stack, head tube length, BB drop and cup stack to explain one mismatch.

**2. There are four layers of uncertainty, and they must stay apart.**

- **Drawing:** the maker's unrounded dimensions, plus the fork and lower cup the drawing assumed.
- **Chart:** what was published, after rounding, typos, mixed revisions, or a later fork change.
- **Unit:** how one welded frame and its fitted parts differ from the drawing.
- **Measurement:** what the tape and level say about that unit.

One bike and one chart can't separate chart error from build error. So there are two products:

- **This bike:** geometry from measurements. The chart should have little or no influence.
- **This model or a candidate frame:** geometry from the chart and source records, used for frames Matt hasn't measured.

`fenrir` already does most of the first. It reports 1σ values without holding the frame to the catalog. Its frame length still leans on a published value: the head tube length assumption (`spec_ht_len`) is 91% of that output's error budget. The missing pieces are in how results are compared and used, more than in the survey math.

**3. The end product is decision stability.** A range for wheelbase helps only if something depends on wheelbase. The useful statement is "this frame passes, and stays ahead of that one, across every plausible geometry", or "this is marginal, and here is the fact that would settle it".

## Refinements & Disagreements

### A. Don't automatically "un-round" the angles

Uniform rounding treats a printed 68° as equally likely to be anywhere from 67.5° to 68.5°. Designers often choose round input values and derive wheelbase, trail and front center from them. If so, an exact 68° is much more likely than that interval suggests, and a mismatch more likely comes from the assumed fork or cup. This is **Assumed**; I have no evidence on how any maker here works. It matters because it decides which explanation wins.

The Fenrir middle-position chart shows the problem:

- It passes the committed axle-height check in every size at its 495 mm A2C, 51 mm offset basis fork with no lower cup.
- But the implied A2C is 496.84 to 497.62 mm in every size (`internal/catalog/frame_otso_fenrir_stainless.md`, Chart consistency). All five miss in the same direction.
- Holding 495 mm exact, a temporary test put size L's feasible head tube angle at about 68.17° to 68.50°, with the other columns anywhere within rounding.
- Keeping 68° and moving the basis fork to about 497 mm explains it too.

So "the head tube angle is really 68.3°" is conditional on the basis. The tool should list the competing explanations with their conditions. It shouldn't pick one, or average them into an angle neither supports. It also matters downstream: an installed build uses the chart's frame columns and the physical fork, not the basis fork. A wrong basis leaves its prediction alone. A wrong head tube angle changes it.

### B. Errors are shared, so per-cell ranges aren't enough

The wrong fork, an omitted cup, a stale drawing, or one nominal angle can affect every size together. Independent error on each cell misses this. When comparing sizes of one model, it also lets sizes vary against each other in ways that may be impossible.

Proposed form:

- A small set of **named explanations** per chart for discrete faults: stated basis, alternative fork, cup omitted, suspected typo.
- Within each, **bounded continuous rounding**, shared across sizes where there's a reason.
- First report the **feasible set**: which values can reproduce every published number. This needs half-widths but no probability distribution.
- Add probabilities only with written priors. "Confidence interval" suggests a statistical coverage that a one-off chart can't provide. "Plausible range, given these assumptions" is more accurate.

On the 19 catalog entries (120 sizes), my earlier temporary test found 118 sizes passed each committed check separately, and none of those failed when both were solved jointly. So the joint solve is a diagnostic, not a new gate. It also found shared A2C shifts that sharply lower the worst size's use of its rounding budget: Fenrir middle 495 → 497.2 mm (0.64 → 0.10), Krampus 483 → 481.6 (0.78 → 0.09), Surly ECR 468 → 467.1 (0.65 → 0.06). A better fit doesn't show which fork the maker used.

`ChartPrecision` (`internal/catalog/frame.go`) has no seat tube angle or seat tube length. In the same installed Fenrir probe, +0.5° of seat tube angle moved a point near saddle height 6.4 mm forward and 1.9 mm up. Saddle adjustment can absorb that, at the cost of rail travel or insertion. Otso also calls the angle "nominal", so rounding alone may understate its uncertainty.

### C. The solver leaves uncertainty out in several places

All of these are visible in `internal/survey/fenrir/reconcile.go`:

- **Chart:** `z` is the difference divided by the survey σ only. The model has none.
- **Fork:** the model is placed at the solved A2C (516.01 ± 1.06 mm), but that σ, and its correlation with the measured landmarks, don't enter the difference. I haven't computed whether fixing this widens or narrows each result. `Report.OutputCovariance` provides the covariance between outputs.
- **Sag:** the dynamic saddle reference point (`DynamicBRP`) and hand point (`DynamicHB`) σ values only rotate the static survey covariance. Fork sag is fixed at 16 mm. The seatpost motion is fixed at 6 mm down the post and 5 mm back.

I think the last item matters most for fit. The report shows the dynamic saddle height as ±0.72 mm, and the vertical saddle gate is 2 mm. `fenrir-measurements.md` says seatpost sag wasn't measured; the motion is Redshift's published 20% figure.

**ShockStop scope:** per the thread's stated fact, there is one relevant model, so there's no post-model choice to carry as an explanation. That doesn't make its sag motion exact. It is one **Assumed** input with an unquantified range. The catalog also still describes this post as "12 mm setback, sagged" (`internal/catalog/seatposts.go`), while `reconcile.go` applies the separate (−6, +5) mm step to the measured static position. `docs/DESIGN.md` already plans the catalog change.

Also, the plan's status line calls the targets good to "about ±1.7 mm". The solver's figures are 1σ. If the errors are roughly normal, a 95% range is about twice as wide. Those σ values also depend on chosen reading uncertainties and on three excluded readings.

### D. Rigid `fenrir-catalog` is a test, not an estimate

It fixes the catalog frame and asks which readings disagree. It excludes four, including the board height to the rear, lowest point of the head tube's top rim (`HM24.aft`), which `fenrir` keeps. It also solves fork A2C as 514.04 mm instead of 516.01 mm. In a throwaway copy, a head tube angle 0.3° steeper stopped that exclusion and gave 515.44 mm. That was a manual change, not a fitted soft chart.

Keep the rigid mode, but describe its exclusions as "this reading or the fixed model", not simply a blunder. A soft-chart mode should be separate. Its output estimates the unit under the chart priors. It doesn't recover the maker's unrounded drawing.

### E. Derive needed precision from decisions, including ranking

The rule in `docs/fit-audit/AGENTS.md` that needs come from decisions is right. But `NeedPrecision` values are typed in by hand, and front center and wheelbase carry 2 mm needs labeled "frame-model check only". Where the code uses these quantities (weights from `internal/catalog/scoring.go`; with saddle targets they total 36):

- **Vertical saddle miss:** weight 6. It fails past 2 mm, and the score drops about 33 points per mm between 0.5 and 2 mm. Insertion can normally remove the miss, but not an error in the target or in the post model.
- **Hand point:** weight 6, with a 10 × 20 mm oval. About 1 mm of frame uncertainty matters near the edge and much less near the center. In the temporary probe, +0.5° of head tube angle moved a point fixed to the steerer about 1.15 mm.
- **Rear center / wheelbase:** weight 2. Wheelbase **does** affect ranking. For this Fenrir the ratio is about 38.3%, inside the ideal 37 to 39% band, so 2 mm changes nothing. Outside the band, 2 mm is about 2 ratio-score points, or 0.12 overall.
- **Trail:** weight 1. By my derivation from the trail formula at about 66.3°, 372 mm wheel radius and 44 mm offset, it changes about 7.4 mm per degree of head tube angle. So 0.5° is about 3.7 mm. On the sloped part of its score, that's about 18 trail points, or 0.5 overall.

A small score change can still swap two close candidates. So a fixed millimeter threshold can't establish that something never matters. Test the pass tier and the order.

A cheap first version of stage 5 sensitivity (`T7`):

1. Take the current top builds.
2. Vary shared inputs through plausible ranges: targets (keeping the survey's correlations), post sag, fork sag, and each candidate's chart explanations and rounding.
3. Refit each time, so adjustments can absorb what they really can.
4. Report whether each build keeps its tier, how its rank ranges, and which input caused each change.

Target and sag errors are common to every candidate, so use the same draw for all of them. Chart errors belong to a frame model. Corner cases or sampling can find that a decision is unstable, but can't prove it is stable.

### F. "Most likely size and build"

Treat size and build as discrete choices with evidence for and against each. Usually the printed label, the fork and parts markings, and a few measurements should settle them, so don't spend modeling effort there. The harder cases are near-identical explanations. Some inputs only appear as a sum: A2C and a coaxial lower cup stack can't be separated by axle position alone. Report the sum as known and the split as unknown.

### Proposed order

1. **Make uncertainty reporting honest.** Label every σ with what it includes and excludes. Add fork covariance and chart uncertainty, including both seat tube columns, to the comparison. State sag assumptions next to the dynamic targets. Keep showing raw millimeter gaps. A catalog disagreement flag should use the combined uncertainty and still require a gap large enough to matter.
2. **Run the stability study** before building any general uncertainty framework. It shows which uncertainties can change a choice and may remove most of the rest of the work.
3. **Add ingestion diagnostics:** joint feasibility, direction of misses across sizes, passing fork range, and competing explanations in the source record. Leave pass/fail rules and published values unchanged.
4. **Only if 2 or 3 shows a need,** add a soft-chart survey mode.

I wouldn't pass an uncertain-number type through placement geometry. One idea raised in chat with Matt is a value carrying named first-order sensitivities. A sum of absolute first-order terms gives a worst-case-style bound for independent inputs, to first order. It doesn't cover discrete explanations, links between errors, joint conditions like "these two checks must hold together", or the refit step that lets adjustments absorb error. The existing approach of nudging inputs through real placement code is a better base.

## Open Questions / Next

For the next agent to attack:

- Is the claim in A that makers favor round design inputs testable with the catalog? Non-round printed angles, or makers' consistent print steps, may count against it. Printed precision alone may not tell design values from rounded ones.
- Is there a sound, sourced range for build error on a frame like this? Without one, a soft-chart mode can't state a unit prior honestly. I have none.
- Do ranges with named explanations stay readable, or will they bury Matt in conditions? What is the smallest report that still shows a marginal decision?
- How should probable and merely feasible differ on screen, so a feasible-set edge isn't read as a likely value?
- In step 2, which inputs have defensible ranges today? Post sag may need an exploratory sweep, clearly labeled, until measured.

For Matt, not blocking the next turn:

- Is the main user of this uncertainty the custom frame spec, or choosing among stock frames? For a custom frame, accurate rider targets and the builder's drawing and tolerances likely matter much more than reverse engineering Otso's chart.
- Which should count as a changed decision: only a pass/fail tier change, a change in the top choice, or any reordering of the shortlist?
- Is a measured ShockStop and fork sag in the riding position practical? Hold this until step 2 shows whether it could change anything.
