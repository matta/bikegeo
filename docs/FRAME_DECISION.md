# Frame decision: questions, answers and evidence

Matt's questions about which frame to order, each with its answer, how his words became model inputs, and the committed Go tests that assert the answer's conclusions. When a test fails, the answer it supports is stale.

## 0. Guiding principles

- Realistic sag values for a fork 100, 110 or 120mm travel are 15-25%. Don't consider sag values outside this range as acceptable, though you may probe them for illustrative and informational purposes.
- **Coverage** is how many fits a build reaches in the neighborhood of related fits around the target, as [DESIGN.md](DESIGN.md) defines it under "Fit coverage". More coverage means the build still fits if Matt's position drifts. Rearward and forward coverage count the covered fits with the saddle behind or ahead of the target.
- **Saddle travel behind (or ahead of) the target** is how far, in mm along the arc about BB, the saddle can still move rearward (or forward) from the target BRP at its height, within the post's rail and insertion range.

## 1. Stock post, saddle 1 cm back: which frames are candidates?

**Question (Matt, 2026-12-05).** "I have my fit on my Fenrir, and I want to switch to my stock Redshift seat post, but on the Fenrir in that configuration I feel like I want to move the saddle back 1 cm. If I did this, what frames would be ideal candidates for such a fit?"

**Model inputs.**

- **Post:** the catalog `redshift_shockstop_pro`, without the Drop Best.
- **Saddle position:** the setback estimate in [RIDER_FIT.md](RIDER_FIT.md): 10 mm behind the rearmost BRP the stock post reaches on Matt's Fenrir, at the measured fit's BRP height. Fore-aft moves hold BRP height constant, so the move is an angle about BB. The 10 mm is taken along that circle; it differs from 10 mm horizontal by about 0.4 mm, well inside the 2.96 mm 1σ of the measured BRP.
- **Fenrir reference build:** `otso-fenrir-stainless` size L with the SID D1 110 at its class sag of 15%. The measured session's 16 mm fork compression changes its dynamic axle-to-crown by 0.5 mm, which is insignificant.
- **Where that puts the saddle:** at the measured BRP height, the stock post's rearmost BRP on the Fenrir is 1.43° ahead of the measured Drop Best position (`bikegeo coverage` `brp_reach.rear_delta_deg`). 10 mm back from there is about 0.67°, or about 9 mm, ahead of the measured position: BRP about (−207.8, 724.9) against the measured (−216.3, 722.4).
- **Hands:** Hand position stays as measured with my approx 11cm stem. That is the measured HandGrip (453.8, 743.0); moving the saddle doesn't change the stem.
- **Candidate:** a build that reaches this fit exactly (saddle at the BRP, and some catalog stem and spacer stack puts the grip inside the fit oval), ordered by its coverage around this fit. The neighborhood moves the saddle ±1° about BB (about ±13 mm along the circle) and ±10 mm in BRP height, and the hands ±10 mm in distance from BRP and −1° to +2° in angle.

**Answer.**

- **76 of the catalog's 1008 builds reach this fit, from 10 frames:** Esker Hayduke, Seven Rev 2, Sklar PBJ, Surly Krampus, Tumbleweed Sunliner, Seven Expedition 926d, Salsa Fargo, Surly ECR, Salsa Cutthroat and Binary Havok. No Fenrir build reaches it, as the question expects: the stock post stops 10 mm short on the Fenrir.
- **Coverage doesn't pick a winner.** Eleven builds tie for the most coverage, reaching the same number of nearby fits: the Hayduke S4 (Fox 34 120, Fox 36 SL 120), the Rev 2 (ENVE 490/44, SID 100 at 15%), the PBJ L (SID 110 at 15% and 20%, Lithic 495/44), the Krampus XL (stock fork, ENVE 492/52, SID 100 at 20%) and the Sunliner XL. One more Hayduke S4 build has under 1% more. For all eleven, every saddle position the post can reach in the neighborhood also passes every hand position. So the stock post's rail and insertion range limits their coverage, not the frame or the cockpit.
- **Where the coverage lies does separate them.** The Krampus XL with the ENVE 492/52 has most of its coverage rearward, with about 10 mm of saddle travel behind the target. The Hayduke S4 with the Fox 34 120 has about 1 mm behind and the rest ahead. Matt's position has moved rearward twice, so saddle travel behind the target is the figure to compare next; questions 2 to 4 report it for each frame.

**Evidence.** [`TestFrameDecisionStockPostSaddleBack`](../internal/query/frame_decision_test.go), run with `go test ./internal/query -run TestFrameDecisionStockPostSaddleBack -v` to see every candidate's coverage, total, rearward and forward. It asserts:

- the target sits about 0.67° ahead of the measured BRP;
- 76 builds from 10 frames reach the fit, and no Fenrir build does;
- the eleven leaders reach it with equal coverage, every reachable saddle position passing every hand position;
- no build has more than 1% more coverage than the leaders;
- the Krampus XL with the ENVE 492/52 has at least five times the rearward coverage of the Hayduke S4 with the Fox 34 120.

## 2. Consider Esker Hayduke S4

### Question

The Hayduke was considered, but I notice that high travel forks were chosen almost exclusively. Could I run it with my SID D1 at 120 mm? What would this imply for the available saddle range? What about the predominantly chosen front cockpits?

### Model inputs

- **Fit:** question 1's, unchanged: the stock `redshift_shockstop_pro`, BRP about (−207.8, 724.9), and the measured HandGrip (453.8, 743.0).
- **Frame:** `esker-hayduke` size S4.
- **"My SID D1 at 120 mm":** the catalog's SID D1 entry at 120 mm, built from Matt's measured fork with RockShox's 10 mm of extra axle-to-crown per travel step (524.5 mm static). Esker approves it: its Hayduke page lists the SID Ultimate at 120 mm, 44 mm offset, among the build options ([source record](../internal/catalog/frame_esker_hayduke.md)).
- **Sag:** section 0's realistic 15% to 25%, probed from 10% to 30% to show the trend. Matt's 110 mm fork runs about 15% (16 mm measured), the catalog's default for 120 mm forks is 20%, and Esker draws the frame at 30%.
- **Compared with:** the three forks question 1 favored on this frame, each at its class sag: Fox 34 120 (534 mm, 44 offset), Fox 36 SL 120 and Fox 36 SL 130.
- **"The predominantly chosen front cockpits" (reading A, settled with Matt):** on the Hayduke S4, which catalog stem and spacer stacks put the grip inside the fit oval with the saddle at the target, for the Fox forks and for the SID.

### Answer

- **Yes, but only at 15% sag, the firm end of realistic, and with almost no saddle travel behind the target.** Fork length decides it: a longer fork tilts the frame back, slackening the seat tube and moving the whole saddle range rearward. At 20% sag the SID at 120 is 500.5 mm axle-to-crown, against 510 to 513.5 mm for the Fox forks.
  - **10% sag (512.5 mm), firmer than realistic:** reaches the fit, with about 3.5 mm of saddle travel behind it.
  - **15% sag (506.5 mm), about what Matt runs now:** reaches it with under 1 mm behind it.
  - **20% sag:** misses by about 3 mm; **25%** by about 6 mm. **30%, Esker's design sag but softer than realistic,** misses by about 9 mm.
  - **The Fox forks,** at their class sags of 20% and 25%, keep about 2 to 4 mm behind the target. Matt's position has moved rearward twice, so the SID leaves the least margin where he has needed it.
- **Cockpit: a 40 to 60 mm stem whatever the fork.** No catalog stem longer than 60 mm puts the grip in the oval; Esker draws the S4 around a 50 mm stem, against Matt's roughly 110 mm on the Fenrir.
  - **Fox forks:** about 160 to 180 stem and spacer stacks pass, for example a 40 mm 0° stem with about 4 to 28 mm of spacers, or a 50 mm 0° stem with about 10 to 30 mm.
  - **SID at 10% sag (a probe):** practically the same as the Fox 36 SL 130.
  - **SID at 15% sag:** fewer stacks pass (143), and most stems need about 3 mm more spacers than with the Fox 34 120, since the shorter fork lowers the bars. The steepest negative-rise stems then pass only at or next to the catalog's 30 mm spacer limit.
  - **SID at 20% sag or softer:** none, because the saddle can't reach the target.

### Evidence

[`TestFrameDecisionHaydukeS4SID`](../internal/query/frame_decision_test.go), run with `go test ./internal/query -run TestFrameDecisionHaydukeS4SID -v` to see each fork's saddle range and every passing stem with its spacer range. The saddle ranges come from coverage; the cockpits come separately from `bikegeo bike`'s ranked builds. It asserts:

- the SID's saddle range moves forward with every step up in sag;
- the SID reaches the fit at 10% and 15% sag and misses it at 20%, 25% and 30%;
- at 15% it has under 0.1° (about 1.3 mm) behind the target, and each Fox fork more than 0.15° (about 2 mm);
- no passing stem is longer than 60 mm;
- with the SID at 15%, fewer stacks pass than with any of the Fox forks, every stem it shares with the Fox 34 120 needs at least as many spacers, and the 40 mm 0° stem strictly more;
- with the SID at 20%, no stack passes.

### Decision

Exclude the Hayduke S4. At expected A2C values there is not enough wiggle room for saddle setback, which presents too high a tension between shock sag and saddle position.

If I were to ever put the Hayduke S4 back into consideration I'd also want it to work with Esker's Fork Yeah, a 495mm A2C rigid fork with 44mm offset.

## 3. Consider Surly Krampus

### Question

I'd like to characterize the SID D1 sag values that the Surly Krampus works well with, and for each, what the cockpit looks like.

### Model inputs

- **Fit:** question 1's, unchanged: the stock `redshift_shockstop_pro`, BRP about (−207.8, 724.9), and the measured HandGrip (453.8, 743.0).
- **Frame:** `surly-krampus` size XL, the only Krampus size that reaches the fit in question 1.
- **SID D1:** the catalog's SID D1 at 100, 110 and 120 mm, built from Matt's measured 110 mm fork with RockShox's 10 mm of axle-to-crown per travel step, each swept from 5% to 35% sag in 1% steps; only section 0's 15% to 25% counts as working. Surly allows suspension forks up to 120 mm travel and 550 mm static axle-to-crown, so all three fit its limits. Surly lists a 51 mm offset for suspension forks; the SID's is 44 mm, and this answer doesn't weigh the handling difference ([source record](../internal/catalog/frame_surly_krampus.md)).
- **"Works well":** reaches the fit (the saddle at the target, and some catalog stem and spacer stack puts the grip inside the fit oval), with the saddle travel left ahead of and behind the target reported for each sag so Matt can weigh margin.
- **Cockpit:** which catalog stem and spacer stacks pass at each reaching sag, at 15%, 20% and 25%; summarized by how many pass, which stem lengths, and how many spacers a 70 mm 0° stem needs.

### Answer

- **Only the SID's dynamic axle-to-crown matters, and the Krampus XL reaches the fit between about 470.5 and 496.5 mm.** Travel and sag only set where the fork sits: equal axle-to-crown gives the same saddle range whatever the travel. A longer fork tilts the frame back and moves the saddle range rearward, until past about 496.5 mm the saddle can't come forward to the target.
- **Sag windows within realistic sag:**
  - **SID at 100 mm:** all of 15% to 25%. The full sweep reaches from 8% to 34%.
  - **SID at 110 mm, as Matt runs it:** 17% to 25%. The 15% he runs now misses by under 1 mm.
  - **SID at 120 mm:** only 24% and 25%.
- **Margin:** each 1% softer moves about 0.6 mm of saddle travel from behind the target to ahead of it.
  - **SID at 100 mm:** about 11.5 mm behind and 4 mm ahead at 15%, splitting evenly (about 8 mm each way) at 21%, near Surly's own 483 mm rigid fork, and 5.5 mm behind and 10 mm ahead at 25%.
  - **SID at 110 mm:** about 15 mm behind and under 1 mm ahead at 17%, 13 mm behind and 2.5 mm ahead at 20%, 10 mm behind and 5.5 mm ahead at 25%.
  - **SID at 120 mm:** about 15 mm behind and only about 1 mm ahead.
  - Matt's position has moved rearward twice, so the SID at 110 mm, at 20% to 25%, keeps the saddle travel behind the target he has needed, with some left ahead.
- **Cockpit: always a 60 to 90 mm stem; softer sag lowers the bars and needs more rise or spacers.**
  - **SID at 100 mm:** 15% sag, 360 stacks pass, a 70 mm 0° stem from 20 mm of spacers; 20%, 312 stacks, from 24 mm; 25%, 262 stacks, from 28 mm.
  - **SID at 110 mm:** 20% sag, 374 stacks, from 18 mm; 25%, 336 stacks, from 22 mm.
  - **SID at 120 mm:** 25% sag, 381 stacks, from 17 mm.
  - Every stem that passes is shorter than Matt's roughly 110 mm on the Fenrir. The test's log lists every passing stem with its spacer range at each sag.

### Evidence

[`TestFrameDecisionKrampusXL`](../internal/query/frame_decision_test.go), run with `go test ./internal/query -run TestFrameDecisionKrampusXL -v` to see every sag's axle-to-crown and saddle range and every passing stem with its spacer range. Saddle ranges come from coverage and cockpits from `bikegeo bike`'s ranked builds. It asserts:

- fork settings with equal axle-to-crown have equal saddle ranges, and the fit is reached exactly when the axle-to-crown is between 470 and 496.7 mm;
- the sag windows above, at every 1% step from 5% to 35%;
- within 15% to 25% sag, the saddle travel ahead of and behind the target is most nearly equal at 21% for 100 mm, and at 110 and 120 mm more is behind at every sag that reaches the fit;
- at 15%, 20% and 25% sag, every passing stem is 60 to 90 mm; within each travel, softer sag passes fewer stacks and needs more spacers under a 70 mm 0° stem; and a sag that misses the fit passes no stacks.

## 4. Consider Sklar PBJ

### Question

I'd like to characterize the SID D1 sag values that the Sklar PBJ works well with, and for each, what the cockpit looks like.

### Model inputs

- **Fit:** question 1's, unchanged: the stock `redshift_shockstop_pro`, BRP about (−207.8, 724.9), and the measured HandGrip (453.8, 743.0).
- **Frame:** `sklar-pbj` sizes L and XL, the PBJ sizes that reach the fit in question 1.
- **SID D1:** the catalog's SID D1 at 100 and 110 mm, each swept from 5% to 35% sag in 1% steps; only section 0's 15% to 25% counts as working. The PBJ offers no 120 mm fork, by Matt's ruled 110 mm cap. Sklar designs the frame around its 485 mm rigid fork or a 100 mm suspension fork, and names the SID with 44 or 51 mm offset as a suspension option; its rigid fork has 52 mm, and this answer doesn't weigh the handling difference ([source record](../internal/catalog/frame_sklar_pbj.md)).
- **"Works well":** as in question 3: reaches the fit, with the saddle travel left ahead of and behind the target reported for each sag.
- **Cockpit:** which catalog stem and spacer stacks pass at each realistic sag that reaches the fit, at 5% steps; summarized by stem lengths and how many spacers a 70 mm 0° stem needs.

### Answer

- **The PBJ wants a long fork, the opposite of the Krampus.** On the PBJ the saddle range sits forward, so a short fork leaves the saddle unable to reach back to the target; on the Krampus a long fork left it unable to come forward. Firmer sag lengthens the fork and moves the range rearward. Sklar's own 485 mm rigid fork misses on both sizes.
- **L: works only with the SID at 110 mm, from 15% to 22% sag.** The fit is reached whenever the dynamic axle-to-crown is at least about 490 mm; below that the saddle can't reach back to the target, and the hands never limit it.
  - **SID at 110 mm:** 22% sag and firmer.
  - **SID at 100 mm:** 14% sag and firmer, so none of it at realistic sag.
- **L margin: little saddle travel behind the target at realistic sag.** Each 1% softer moves about 0.6 mm of saddle travel from behind the target to ahead of it. With the SID at 110 mm: about 4.5 mm behind and 11 mm ahead at 15%, under 1.5 mm behind at 20%, and none at 22%. At every realistic sag more travel is ahead of the target than behind; it would split evenly only at 10%, firmer than realistic. For comparison, the Krampus XL with the SID at 110 mm keeps about 15 mm behind at 17%, the firm end of its window. Matt's position has moved rearward twice, so the PBJ L leaves little of the rearward travel he has needed.
- **XL: works only at 15% sag on the SID at 110 mm.** The saddle reaches back to the target from about 492 mm, as on the L, but the grip lands in the fit oval only from about 497.5 mm: 15% sag and firmer at 110 mm, 7% and firmer at 100 mm. At 15% it has about 3.5 mm behind the target.
- **Cockpit, L, SID at 110 mm: a 50 to 80 mm stem; softer sag needs more spacers.** About 470 stacks pass at 15% and 20%; a 70 mm 0° stem needs 2 mm of spacers at 15%, 7 mm at 20%.
- **Cockpit, XL: only a 40 mm stem.** At 15% sag, 11 stacks pass: a 40 mm stem at 0° with 4 to 6 mm of spacers, at +6° with up to 2 mm, or at −6° with 7 to 11 mm.
- Every stem that passes on either size is shorter than Matt's roughly 110 mm on the Fenrir. The test's log lists every passing stem with its spacer range at each sag.

### Evidence

[`TestFrameDecisionPBJ`](../internal/query/frame_decision_test.go), run with `go test ./internal/query -run TestFrameDecisionPBJ -v` to see every sag's axle-to-crown and saddle range and every passing stem with its spacer range. Saddle ranges come from coverage and cockpits from `bikegeo bike`'s ranked builds. It asserts:

- on both sizes, the saddle travel behind the target shrinks with every 1% softer sag;
- on the L, the saddle reaches back to the target, and the fit is reached, exactly when the axle-to-crown is at least 489.8 mm;
- the sag windows above, at every 1% step from 5% to 35%, and that on the XL the SID at 100 mm and 12% sag reaches the saddle target but misses the fit;
- on the L with the SID at 110 mm, 0.3° to 0.4° (about 4 to 5 mm) behind the target at 15% sag, and on either fork more travel ahead than behind at every sag from 15% to 25%;
- with the SID at 110 mm, stacks pass on the L at 15% and 20% sag, every stem 50 to 80 mm and a 70 mm 0° stem needing more spacers at 20%; on the XL at 15%, only 40 mm stems.
