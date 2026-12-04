# bikegeo: Goal, Scope, and Roadmap

This document records `bikegeo`'s goal, its scope, and its Active Roadmap. Package contracts live in Go doc comments and tests, history in `git log`, and workflow rules in [WORKFLOW.md](WORKFLOW.md).

---

## 0. Goal

Decide whether a custom Seven Cycles frame is warranted or an off-the-shelf frame can work.

On the Otso Fenrir, I can't get the saddle far enough back. [RIDER_FIT.md](RIDER_FIT.md) holds the fit details: equipment, measurements, the current setback estimate, and what is still untested.

This goal is met when I can confidently order a new frame—either custom from Seven or off-the-shelf.

Non-goals:

- Porting to Rust or another language.
- Code perfection (though correctness and trust are paramount).
- Performance optimization beyond "fast enough."
- Features unrelated to the goal.

## 1. Scope

What `bikegeo` deliberately does not do:

- **No MCP server:** agents use the JSON CLI.
- **No chart-solver UI:** finding a chart's basis is an ingestion task for temporary Go tests, not a page.
- **No side-by-side build view:** open builds in separate browser tabs to compare them visually.

---

## 2. Active Roadmap

The [fit audit](fit-audit/README.md) owns the audit sequence, progress, and dependencies on implementation work.

- **Next:** The comparison tooling below lets an agent say what fit freedom the custom Seven Rev 2 buys over an off-the-shelf build, and what it gives up. The setback test below can run in parallel.
  - **Why.** The frame is bought once, for about $5,500 if custom, and must fit a rider whose preferred position is not yet known exactly. The current tool can't say whether a frame leaves room for that.
    - The target is uncertain. Matt's measured BRP.x is −216 mm, his estimate is about −209 mm, and the planned test rides about −204 mm. He has already changed his fit twice: the Drop Best, then an 80 mm to 110 mm stem. A frame that hits one point exactly can still fail the position he settles on.
    - Gates can't see that uncertainty. `fits_all` tests one target with a ±10 mm fore-aft BRP tolerance, about as wide as the whole uncertain range. A frame can pass while its saddle sits at a rail stop. The Stage 5 audit proved that neither the score nor the ranking reads rail or insertion margin, and found leaders with 2.4 mm of rail left, fits exactly on the X gate, and the El Jefe's rail at its stop in every nominal fit.
    - The order inside `fits_all` is a weighted total of assumed preference curves (stem length, spacers, rail offset, trail, BB drop, RC/WB ratio) that nothing has validated. The Stage 5 leaders differ by under half a point, and on four of the five posts the leader changes within the target's 1σ box.
    - The answer already moves with the target. In the Stage 5 sweep toward Matt's estimate, the stock-post leader changes from the Krampus to the Sklar and the number of fitting frames goes from 13 to 16. A single-target ranking is fragile exactly where the decision is.
    - Saddle and hand room can't be judged separately. Moving the saddle moves the hand target with it (T5), so spare rail travel is useless if no stem follows. Coverage tests whole fits.
    - The Fenrir's own problem is a coverage failure. It reaches the stock post's positions and the Drop Best's, but not the range between them, around Matt's estimate. Coverage measures that kind of gap directly for every candidate.
    - It is cheap. It repeats the solver the Stage 4 audit proved correct over a grid of targets, and needs no new physics.
    - The setback test alone can't settle it. It narrows the target, but it reaches only half of Matt's estimate, and his fit will keep drifting.
  - **Setback test.** Ride the planned on-bike setback test in [RIDER_FIT.md](RIDER_FIT.md) to narrow the target `BRP.x` range.
  - **Fit coverage (built in `internal/compare`).** Per-frame fit coverage and statewise dominance:
    - **Neighborhood.** A set of biomechanically related fits around the target:
      - Saddle: BRP angle about BB ±1°, at BB-to-BRP distance ±10 mm.
      - Hands: BRP-to-HandGrip distance ±10 mm, at angle −1° to +2°.
      - Hand angle is the BRP-to-HandGrip direction above horizontal, so positive is higher hands. The range leans toward stack on purpose.
      - These ranges are starting values and easy to change.
    - **One fit.** A fit passes when its BRP is reached exactly and some stem and spacer stack puts the grip inside the oval around that fit's coupled HandGrip target. The cockpit choices stay the catalog stems, with 1 mm spacer steps to match real spacers. Several passing combinations earn no extra credit: Matt rides one build. If how far inside the oval a fit lands ever matters, measure that depth, not a count of combinations.
    - **A frame's coverage.** Which sampled fits it realizes and where in the neighborhood they lie. The fits are sampled on an even grid and count equally, with no weights. Sampling matters most for the hands. The saddle's reachable BRPs form a parallelogram (rail range by insertion range) with no holes, but stems come in steps, so the hand positions a frame reaches are separate patches with possible gaps between them.
    - **Ranking.** The target is uncertain, so frames are compared across scenarios, not at one target. Each scenario moves the neighborhood's center to a point in the target's uncertainty box, the same trials as the Stage 5 target shifts, and every frame faces the same scenarios. Frame A beats frame B when A's coverage is at least B's in every scenario and greater in at least one; if B wins any scenario, neither beats the other. This is statewise dominance from decision theory, with scenarios as the states; the shortlist below is the non-dominated (Pareto) set. The slice plan, code and docs use these names so a reader can look the method up. "Beats" chains correctly (A beats B and B beats C means A beats C), so no threshold or near-tie band is needed. The shortlist is the frames no other frame beats: each could be best, depending on where the target really is. The comparison tooling below reports each build's saddle range and handling to inform the choice among them. The other frames follow, sorted by coverage at the nominal target, each with the frames that beat it. Each frame's rank range across scenarios stays available as raw detail.
    - **Display.** Superseded by the comparison tooling below: a CLI readout replaces the saddle maps and coarse words on `/compare`, which move to Deferred Follow-Ups.
    - **Grid and scenarios.** Settled: 0.1° angles and 1 mm distances (the reference grid), evaluated across exact X/Y shifts of the target's uncertainty box via precomputed frameset reach.
  - **Comparison tooling.** A coherent SID set, then `bikegeo coverage`, let an agent compare any build with any other from the CLI, without writing code. They replace Slice 31b's `/compare` wiring.
    - **Why.** Comparing the Seven with off-the-shelf builds took a temporary Go test each time. Each one rebuilt the same setup, worked around missing catalog facts, and inferred results the coverage output didn't carry.
    - **Coherent SID set.** The SID entries grew one at a time from published, measured, derived and unverified sources, and the mix erodes trust in every comparison that places one. Replace them with one coherent set.
      - **SID D1 is Matt's fork.** Every D1 entry derives from Matt's own SID Ultimate 3P D1 110 mm, measured resting at 514.5 mm static on his Fenrir (2026-11-30 workshop survey), short of RockShox's published 521 mm. That shortfall is how a D1 rests (Matt's ruling, 2026-12-04). The 100 mm and 120 mm entries are 10 mm shorter and longer statically, RockShox's published differences between travels. Each entry's record says its length derives from Matt's measured fork, not RockShox's figure.
      - **One static A2C per fork.** Remove the model's distinction between measured and published A2C (`PublishedA2cMm` and the rated length behind frame limits). Each fork variant has one static A2C, chosen at ingestion, and geometry and frame limits both use it, so a fork can't be placed at one length and judged at another. For the D1 that is the length derived from Matt's fork (Matt's ruling, 2026-12-04): the bench extension past the resting length (HM22) came from pushing the front tire down, which never happens on the trail. So the D1 100 (504.5 mm) fits the Salsa Cutthroat's 506 mm maximum.
      - **IDs and sags.** `sid_d1_TTT_sagSS`, travel and sag in the ID: `sid_d1_100_sag15`, `sid_d1_100_sag20`, `sid_d1_110_sag15`, `sid_d1_110_sag20`, `sid_d1_120_sag20`. No 15% entry at 120 mm. The published-length `sid_d1_110`, the 16 mm sag entry and the unverified `sid_120` go.
      - **SID SL.** Model the SID SL (`FS-SIDS-SEL3-E1` or a close variant) at 100 and 110 mm from RockShox's published figures, replacing `sid_100` where frames list it. At ingestion, pause for Matt's review that the SL entries differ enough from the D1 entries to earn their place.
    - **`bikegeo coverage [query]`.** Indented JSON with the same query and exit-code conventions as `bikegeo compare`, at the reference grid.
      - **Inputs.** The compare query's `post` and targets. An optional anchor build (`anchor_frame`, `anchor_size`, `anchor_fork`), always included. A repeatable `fork` filter in the vocabulary of [compare-fork-options.md](compare-fork-options.md#query-and-results). Repeatable `mark_brp_x` saddle landmarks, with the hands moving with the saddle. `scenarios=nominal` (default) or `uncertainty`. `top` and `top_per_frame` caps, keeping everything by default.
      - **Per build.** The fork as placed: travel, sag, dynamic axle-to-crown and offset. The saddle's reachable fore-aft range at the target height, computed from the post's exact limits, and whether each landmark is reachable and how many hand positions pass there. Where in that range hands fall short, if anywhere. The fits only the anchor reaches, only this build reaches, and both reach, from the actual passing fits. Dynamic trail, leveled BB drop, chainstay and wheelbase, with differences from the anchor. A `bike_query` that rebuilds the build in `bikegeo bike`.
      - **Frontier.** `scenarios=uncertainty` covers the 49 shifts of Matt's recorded measurement uncertainty around the target. Each build also reports whether it is on the frontier, which frontier builds beat it, and its rank range, over exactly the builds the query selects.
      - **Order.** Fewest anchor-only fits first when anchored, otherwise most fits first. Rigid builds stay as reference lines, marked rigid.
      - **Tests.** A build's fork readout and handling equal `bikegeo bike`'s for its `bike_query`. The target fit passes exactly when the first of `bikegeo bike`'s `Builds` reaches the target BRP exactly with its grip inside the oval. Don't test against `Fitting`, which solves for any stem length. The three overlap counts add up to each build's total. The frontier matches `CompareCoverage`'s shortlist for the same builds.
    - **Provenance.** The design and its evidence are in the archived chat thread (see `git log -- docs/chat`).

### Deferred Follow-Ups

- Coverage on `/compare` (Slice 31b's original scope): saddle maps, coarse-word summaries, and retiring the cross-frame weighted ranking. Also a web view of two builds' fit maps, if the CLI readout leaves a question only a picture answers.
- Retire the weighted build score on `/bike` and `bikegeo bike`.
- Show static workshop readouts alongside dynamic fit results on `/bike` and `/compare` so a candidate setup can be reproduced in the workshop.
- On `/compare`, filter by a specific fork Matt would buy or reuse, within the frame maker's fork limits (for checking individual finalists, `/bike` already takes `fork=<id>`).
- Fit audit Stage 6 (end-to-end surface check on `/compare`, `/bike`, CLI JSON, and SVG diagrams), unless a label or convention discrepancy blocks a decision.
- Seatpost option fitting: let `/compare` choose each frame's post from the catalog options, with a control to fix one post. Until then, run `/compare` once per post.
- Enter static workshop targets on `/bike` and carry the derived dynamic targets to `/compare`. The measured Fenrir session already supplies targets for the current comparison.
- Add the four fork scopes to `/compare` (all compatible, sold with frame, same class as sold, manufacturer-supported) and survey sold forks and fork limits across the catalog. [Fork scenario design](compare-fork-options.md)
- Radial BB-to-saddle distance (`|BRP − BB|`) fitting when rails clamp.
- Bent seat tube offsets (`revel-el-jefe`, `fairlight-holt-2`).
- Published seatpost insertion depths for frames beyond the Otso Fenrir Stainless.
- Physical upper headset standards and fork-specific steerer spacer limits.
