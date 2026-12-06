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
  In polar form about BB (`bounds.BRPPolar`), both are at a BRP height of 754.1 mm; the target is at a heading of 106.0° (16.0° behind vertical), the measured BRP at 106.67°.
- **Hands:** Hand position stays as measured with my approx 11cm stem. That is the measured HandGrip (453.8, 743.0); moving the saddle doesn't change the stem.
- **Candidate:** a build that reaches this fit exactly (saddle at the BRP, and some catalog stem and spacer stack puts the grip inside the fit oval), ordered by its coverage around this fit. The neighborhood moves the saddle ±1° about BB (about ±13 mm along the circle) and ±10 mm in BRP height, and the hands ±10 mm in distance from BRP and −1° to +2° in angle.

**Answer.**

- **76 of the catalog's 1008 builds reach this fit, from 10 frames:** Esker Hayduke, Seven Rev 2, Sklar PBJ, Surly Krampus, Tumbleweed Sunliner, Seven Expedition 926d, Salsa Fargo, Surly ECR, Salsa Cutthroat and Binary Havok. No Fenrir build reaches it, as the question expects: the stock post stops 10 mm short on the Fenrir.
- **Coverage doesn't pick a winner.** Eleven builds tie for the most coverage, reaching the same number of nearby fits: the Hayduke S4 (Fox 34 120, Fox 36 SL 120), the Rev 2 (ENVE 490/44, SID 100 at 15%), the PBJ L (SID 110 at 15% and 20%, Lithic 495/44), the Krampus XL (stock fork, ENVE 492/52, SID 100 at 20%) and the Sunliner XL. One more Hayduke S4 build has under 1% more. For all eleven, every saddle position the post can reach in the neighborhood also passes every hand position. So the stock post's rail and insertion range limits their coverage, not the frame or the cockpit.
- **Where the coverage lies does separate them.** The Krampus XL with the ENVE 492/52 has most of its coverage rearward, with about 10 mm of saddle travel behind the target. The Hayduke S4 with the Fox 34 120 has about 1 mm behind and the rest ahead. Questions 2 to 4 report saddle travel behind and ahead of the target for each frame.

**Evidence.** [`TestFrameDecisionTrialBRP`](../internal/query/frame_decision_test.go) asserts the target's Cartesian and polar coordinates above. [`TestFrameDecisionStockPostSaddleBack`](../internal/query/frame_decision_test.go), run with `go test ./internal/query -run TestFrameDecisionStockPostSaddleBack -v` to see every candidate's coverage, total, rearward and forward. It asserts:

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
  - **The Fox forks,** at their class sags of 20% and 25%, keep about 2 to 4 mm behind the target. The SID leaves the least.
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
- **L margin: little saddle travel behind the target at realistic sag.** Each 1% softer moves about 0.6 mm of saddle travel from behind the target to ahead of it. With the SID at 110 mm: about 4.5 mm behind and 11 mm ahead at 15%, under 1.5 mm behind at 20%, and none at 22%. At every realistic sag more travel is ahead of the target than behind; it would split evenly only at 10%, firmer than realistic. For comparison, the Krampus XL with the SID at 110 mm keeps about 15 mm behind at 17%, the firm end of its window.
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

## 5. BRP investigation and adjustment

I have been moving my saddle fore and aft to test various changes to my fit. For each, I have measured the saddle fit by measuring tip of saddle to the center of the top of my steerer tube, which has been at a constant height thru-out. This measure serves as a rough indicator of the BRP angle change, but in reality I haven't been raising or lowering my saddle with each test, as you might expect if I wanted to keep my BRP radius constant. Instead, I've simply been moving the saddle fore aft while keeping the saddle at a constant height. The saddle has remained at an insertion depth defined by the numbered mark on the saddle labeled "12".

What I need you to do is ingest the following notes, estimate the BRP used for each, and append the notes to include the cartesian and polar coordinates of BRP used for the test.

Procedure:

1. Anchor the BRP position at the 460 mm test. It is the configuration the Fenrir survey measured for the fit audit: the Drop Best installed, the post inserted to the "12" mark, and the saddle at the farthest-forward position its rail marks allow, with the Drop Best's 43 mm rail clamp running from the −30 mark to about +12 or +13. A recheck of the 455 mm test on 2026-12-05 put the clamp's front edge at the +8 mark, ±1 mm: 5 mm forward of the anchor, as the tape says. I'd like to know whether my absolute tape readings agree with the survey model, and to find any modeling error if they don't. I measure from the center of the Wolf Tooth-style top cap, which with its 26 mm of spacers stands 34 mm above the stem, with a corner of the tape's tab in the cap's hex socket, to a sight line above the saddle tip. Readings repeat within 1 mm and could carry 0 to 3 mm of error.
2. For the other Drop Best tests, model the saddle sliding along its rails through the Drop Best's clamp by the change in the tip-to-steerer measure, and calculate the resulting BRP. Nothing else moved between these tests: the Drop Best stayed in the same orientation, the post stayed at "12", and the rail pitch stayed as surveyed.
3. For the 445 mm test, which used the stock Redshift clamp without the Drop Best, place the catalog's stock ShockStop PRO at the same "12" insertion with the saddle at its rearmost marked rail position and the same rail pitch, and calculate the resulting BRP; its tip-to-steerer measure then checks the model rather than setting the position. I'm curious how the stock clamp changes the BRP angle and BRP height. The survey audited only the Drop Best configuration, so explain how far the stock configuration's result could be off.
4. In a list below the notes, report the association from the measures given (e.g. 460 mm) to the resulting BRP, static as I measured it and dynamic for comparison with the other questions, each in Cartesian and polar coordinates.

```
Redshift ShockStop Pro, possibly with a Drop Best installed to give more rear offset to the saddle. All measurements are taken with the saddle un-sagged!

All measurements are using the SQlab 610 ERGOLUX® active 2.1, 14 cm saddle.

I went through a series of fit tests. In each I measured tip of saddle to top of steerer tube (e.g. 445 mm) and the distance from center of the bottom bracket to the sit bone position (the position slightly ahead of the rear lip, on the middle shelf). I then noted ride impressions.

445 mm  - this is the rear-most position available when using the Redshift ShockStop Pro alone while keeping the saddle rails in a legal position. I felt too far forward with this fit, though I successfuly rode the length of Washington State in this configuration. In part, I did so with a shorter (80mm stem) using the Tumbleweed Prospector 20 degree bars. With a 110mm stem the reach feels less cramped but with this seat position the weight on the bars was noticeable.

All fits that follow use the Fair Bicycles Drop Best device to get the seat farther back, with the Tumbleweed Prospector 20 degree bar and 110mm stem.

449 mm — Drop Best fully forwarded (beyond limits of seat rail markers).

450 mm  — Drop Best on Redshift un-sagged seat fully forward. Felt much the same as the 445mm position. I can ride this, but I notice weight on hands soon after initiating a ride.

455 mm — Drop Best with saddle shoved forward slightly past saddle rail limit marks. Felt okay. After riding two hours, felt like I wanted the handlebars to be farther forward by about 1cm, not necessarily the saddle farther back.

460 mm  —  — Drop Best with the saddle as far forward as the saddle rails indicate is safe and approved. Felt pretty balanced. Weight on hands was noticeably less.

470 mm — Weight on hands was much less, though I felt like the fit was a hair too far back. This is what I'd consider to be the limit -- about as far back as I’d like to go.

450 mm — Retested this fit. Felt weight on hands, felt a bit too far forward.

460 mm  — Retested this fit. Felt pretty balanced.
```

### Answer

- **The anchor is the measured BRP.** The 460 mm test is the configuration the survey measured, so its BRP is the measured one. Each other Drop Best test slides the saddle along its rails by the change in the measure, a shorter measure sliding it forward. Along the 6.5° rails each millimeter forward raises BRP about 0.11 mm, and BRP height falls slightly, since the saddle moves toward the line above BB.
- **The tape reads changes 1:1.** The tape runs about 7.5° off the rails, so a rail slide changes it by the slide times cos 7.5°: under 0.2 mm across 449 to 470 mm, below the tape's own 0 to 3 mm. The absolute tape agrees with the survey model within about 2 mm too; readings on 2026-12-05 tying the top cap to the saddle, bar and seat clamp all fit the survey within 1σ ([analysis](fit-audit/fenrir-measurements.md#analysis-after-measuring)).
- **The stock post at 445 mm puts BRP about 14.5 mm ahead of the 460 mm test at practically the same height.** The stock clamp sits 30 mm farther forward of the shaft than the Drop Best's and 7 mm lower along it, and its rearmost rail position is 16.5 mm farther back along the rails; those nearly cancel in height. Matt's tape put it 15 mm ahead, so the model and the tape agree within 0.6 mm.
  - **Angle and BRP height:** about 1.05° ahead of the 460 mm test about BB, and 4 mm less BRP height, because at the same height a point farther forward is closer to BB.
  - **How far it could be off.** The answer moves BRP by the difference between the two posts placed on the same frame, so frame and saddle errors cancel; what's left is the two post models. The Drop Best's setback and length are bench readings (±1.5 to 2 mm and ±2 to 3 mm). The stock post's 350 mm length and 7 mm setback are Redshift's figures, never measured on Matt's post, since the head swap was skipped; its rail clamp is measured (44 mm). The stock head's clamp angle is assumed to match the surveyed 6.5°; each degree moves BRP about 0.7 mm. Together they put the 445 mm BRP within roughly ±2.5 mm fore-aft and ±4 mm in height, at 1σ: setback errors move it mostly fore-aft and length errors mostly up and down. The tape's agreement within 0.6 mm fore-aft is a check on the fore-aft part; nothing checks the height.

BRP for each test, from BB in mm, with polar coordinates about BB as BRP height and heading (counter-clockwise from forward; also as degrees behind vertical):

- **445 mm, stock post at its rearmost marked rail position:**
  - Static: (−206.9, 725.4); 754.3 mm at 105.92° (15.92° behind vertical).
  - Dynamic: (−201.8, 722.3); 750.0 mm at 105.61° (15.61° behind vertical).
- **449 mm, Drop Best, 11 mm forward of the anchor along the rails:**
  - Static: (−210.5, 726.6); 756.4 mm at 106.15° (16.15°).
  - Dynamic: (−205.3, 723.5); 752.1 mm at 105.84° (15.84°).
- **450 mm, 10 mm forward:**
  - Static: (−211.5, 726.5); 756.6 mm at 106.23° (16.23°).
  - Dynamic: (−206.3, 723.4); 752.3 mm at 105.92° (15.92°).
- **455 mm, 5 mm forward:**
  - Static: (−216.4, 725.9); 757.5 mm at 106.60° (16.60°).
  - Dynamic: (−211.3, 722.9); 753.2 mm at 106.29° (16.29°).
- **460 mm, the anchor, the measured BRP:**
  - Static: (−221.4, 725.3); 758.4 mm at 106.97° (16.97°).
  - Dynamic: (−216.3, 722.4); 754.1 mm at 106.67° (16.67°).
- **470 mm, 10 mm rearward:**
  - Static: (−231.3, 724.2); 760.2 mm at 107.71° (17.71°).
  - Dynamic: (−226.2, 721.4); 756.1 mm at 107.41° (17.41°).

### Evidence

[`TestFrameDecisionFitTests`](../internal/query/frame_decision_test.go), run with `go test ./internal/query -run TestFrameDecisionFitTests -v` to see every test's coordinates. It places the installed build with `bikegeo bike`'s code on the rear-chip Fenrir L with the measured fork and its 16 mm of sag, the post at the "12" mark and the rails at 6.5° static. It asserts:

- the 460 mm test is the measured static BRP;
- each Drop Best test moves BRP along the rails by exactly the change in the measure, forward for a shorter one, and where the saddle stays within the rail marks, clamping it there moves BRP the same way;
- the stock post at 445 mm moves BRP about (+14.45, 0) mm static, within 1.5 mm of the tape's 15 mm.
