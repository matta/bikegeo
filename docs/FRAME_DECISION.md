# Frame decision: questions, answers and evidence

**Status:** on hiatus while Matt's fit settles. See [section 7](#7-pause-investigation-while-settling-fit) for the re-entry point. Some of section 6's figures are out of date; the note at its start says which.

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
- **Fenrir reference build:** `otso-fenrir-stainless-rear` size L, the Tuning Chip in the rear position as surveyed, with the fork, sag and lower cup of the survey session (question 5).
- **Where that puts the saddle:** placed the way question 5 places its tests, relative to the surveyed BRP: two placements on the same model Fenrir, the installed Drop Best and the stock post, differ by a step that is added to the measured BRP, so the frame chart's error cancels. Rails stay at the installed 6.5° static pitch.
  At the measured BRP height, the stock post's rearmost BRP is at its rearmost rail position at 118.5 mm insertion, 1.05° ahead of the measured Drop Best position. 10 mm back from there is about 0.29°, or about 4 mm, ahead of the measured position: BRP about (−212.6, 723.5) against the measured (−216.3, 722.4).
  In polar form about BB (`bounds.BRPPolar`), both are at a BRP height of 754.1 mm; the target is at a heading of 106.37° (16.37° behind vertical), the measured BRP at 106.67°.
- **Hands:** Hand position stays as measured with my approx 11cm stem. That is the measured HandGrip (453.8, 743.0); moving the saddle doesn't change the stem.
- **Candidate:** a build that reaches this fit exactly (saddle at the BRP, and some catalog stem and spacer stack puts the grip inside the fit oval), ordered by its coverage around this fit. The neighborhood moves the saddle ±1° about BB (about ±13 mm along the circle) and ±10 mm in BRP height, and the hands ±10 mm in distance from BRP and −1° to +2° in angle.

**Answer.**

- **76 of the catalog's 1008 builds reach this fit, from 7 frames:** Seven Expedition 926d (41 builds), Seven Expedition 926f (15), Surly Krampus XL (8), Seven Rev 2 (5), Salsa Fargo XL (3), Surly ECR (2) and Tumbleweed Sunliner XL (2). No Fenrir build reaches it, as the question expects: the stock post stops 10 mm short on the Fenrir. The Esker Hayduke, Sklar PBJ and Binary Havok do not reach it; questions 2 and 4 say how far off the Hayduke and PBJ are.
- **Coverage doesn't pick a winner.** Nine builds tie for the most coverage, reaching the same number of nearby fits: the Rev 2 (ENVE 490/44, ENVE 492/52, SID 100 at 15%), the 926f S 63cm (ENVE 490/44), the ECR L and XL (stock fork) and the Krampus XL (stock fork, ENVE 490/44, SID 110 at 20%). The 926f E 63cm with the ENVE 490/44 is next, under 0.1% behind them, and no build has more. For all nine, every saddle position the post can reach in the neighborhood also passes every hand position. So the stock post's rail and insertion range limits their coverage, not the frame or the cockpit.
- **Where the coverage lies does separate them.** Saddle travel behind and ahead of the target, among the leaders:
  - 926f S 63cm, ENVE 490/44: 12.4 mm behind, 3.2 mm ahead.
  - Krampus XL, SID 110 at 20%: 8.2 mm behind, 7.4 mm ahead.
  - ECR L and XL: 8.1 and 8.0 mm behind, 7.6 mm ahead.
  - Krampus XL, ENVE 490/44: 6.8 mm behind, 8.9 mm ahead.
  - Krampus XL stock fork and the three Rev 2 builds: 1.6 to 2.2 mm behind, 13.5 to 14.0 mm ahead.

**Evidence.** [`TestFrameDecisionTrialBRP`](../internal/query/frame_decision_test.go) asserts the target's Cartesian and polar coordinates above. [`TestFrameDecisionStockPostSaddleBack`](../internal/query/frame_decision_test.go), run with `go test ./internal/query -run TestFrameDecisionStockPostSaddleBack -v` to see every candidate's coverage, total, rearward and forward, and saddle travel behind and ahead. It asserts:

- the target sits about 0.29° ahead of the measured BRP;
- 76 builds from 7 frames reach the fit, and no Fenrir build does;
- the nine leaders reach it with equal coverage, every reachable saddle position passing every hand position;
- no build has more than 1% more coverage than the leaders;
- the 926f S 63cm with the ENVE 490/44 has at least five times the rearward coverage of the Rev 2 with the same fork.

## 2. Consider Esker Hayduke S4

### Question

The Hayduke was considered, but I notice that high travel forks were chosen almost exclusively. Could I run it with my SID D1 at 120 mm? What would this imply for the available saddle range? What about the predominantly chosen front cockpits?

### Model inputs

- **Fit:** question 1's, unchanged: the stock `redshift_shockstop_pro`, BRP about (−212.6, 723.5), and the measured HandGrip (453.8, 743.0).
- **Frame:** `esker-hayduke` size S4.
- **"My SID D1 at 120 mm":** the catalog's SID D1 entry at 120 mm, built from Matt's measured fork with RockShox's 10 mm of extra axle-to-crown per travel step (524.5 mm static). Esker approves it: its Hayduke page lists the SID Ultimate at 120 mm, 44 mm offset, among the build options ([source record](../internal/catalog/frame_esker_hayduke.md)).
- **Sag:** section 0's realistic 15% to 25%, probed from 10% to 30% to show the trend. Matt's 110 mm fork runs about 15% (16 mm measured), the catalog's default for 120 mm forks is 20%, and Esker draws the frame at 30%.
- **Compared with:** the three forks question 1 favored on this frame, each at its entry sag: Fox 34 120 (534 mm, 44 offset), Fox 36 SL 120 and Fox 36 SL 130.
- **"The predominantly chosen front cockpits" (reading A, settled with Matt):** on the Hayduke S4, which catalog stem and spacer stacks put the grip inside the fit oval with the saddle at the target, for the Fox forks and for the SID.

### Answer

- **No. Nothing on the Hayduke S4 reaches the fit, with the SID at any sag from 10% to 30% or with the Fox forks.** The stock post's rearmost saddle position stops ahead of the target on every build. Fork length sets how far: a longer fork tilts the frame back, slackening the seat tube and moving the whole saddle range rearward. At 20% sag the SID at 120 is 500.5 mm axle-to-crown, against 510 to 513.5 mm for the Fox forks.
  - **SID at 10% sag (512.5 mm), firmer than realistic:** misses by about 1.4 mm.
  - **SID at 15% sag (506.5 mm), about what Matt runs now:** misses by about 4.6 mm.
  - **SID at 20%:** misses by about 7.8 mm; **25%** by about 11.1 mm. **30%, Esker's design sag but softer than realistic,** misses by about 14.3 mm.
  - **The Fox forks,** at their entry sags of 20% and 25%, come closest but still miss: the Fox 36 SL 130 by about 0.9 mm, the Fox 36 SL 120 by about 1.7 mm and the Fox 34 120 by about 2.8 mm.
- **Cockpit: none.** A cockpit passes only with the saddle at the target, so no stem and spacer stack passes on the Hayduke S4 with any of these forks. Esker draws the S4 around a 50 mm stem, against Matt's roughly 110 mm on the Fenrir.

### Evidence

[`TestFrameDecisionHaydukeS4SID`](../internal/query/frame_decision_test.go), run with `go test ./internal/query -run TestFrameDecisionHaydukeS4SID -v` to see each fork's saddle range and how far it misses the target. The saddle ranges come from coverage; the cockpits come separately from `bikegeo bike`'s ranked builds. It asserts:

- the SID's saddle range moves forward with every step up in sag;
- no fork reaches the fit at any sag tested;
- each Fox fork misses by under 0.25° (about 3.3 mm), and the SID at 15% by more than 0.3° (about 4 mm);
- no stem and spacer stack passes with the Fox 34 120 or with the SID at 15%.

### Decision

Exclude the Hayduke S4. At expected A2C values there is not enough wiggle room for saddle setback, which presents too high a tension between shock sag and saddle position.

If I were to ever put the Hayduke S4 back into consideration I'd also want it to work with Esker's Fork Yeah, a 495mm A2C rigid fork with 44mm offset.

## 3. Consider Surly Krampus

### Question

I'd like to characterize the SID D1 sag values that the Surly Krampus works well with, and for each, what the cockpit looks like.

### Model inputs

- **Fit:** question 1's, unchanged: the stock `redshift_shockstop_pro`, BRP about (−212.6, 723.5), and the measured HandGrip (453.8, 743.0).
- **Frame:** `surly-krampus` size XL, the only Krampus size that reaches the fit in question 1.
- **SID D1:** the catalog's SID D1 at 100, 110 and 120 mm, built from Matt's measured 110 mm fork with RockShox's 10 mm of axle-to-crown per travel step, each swept from 5% to 35% sag in 1% steps; only section 0's 15% to 25% counts as working. Surly allows suspension forks up to 120 mm travel and 550 mm static axle-to-crown, so all three fit its limits. Surly lists a 51 mm offset for suspension forks; the SID's is 44 mm, and this answer doesn't weigh the handling difference ([source record](../internal/catalog/frame_surly_krampus.md)).
- **"Works well":** reaches the fit (the saddle at the target, and some catalog stem and spacer stack puts the grip inside the fit oval), with the saddle travel left ahead of and behind the target reported for each sag so Matt can weigh margin.
- **Cockpit:** which catalog stem and spacer stacks pass at each reaching sag, at 15%, 20% and 25%; summarized by how many pass, which stem lengths, and how many spacers a 70 mm 0° stem needs.

### Answer

- **Only the SID's dynamic axle-to-crown matters, and the Krampus XL reaches the fit between about 478.3 and 505.5 mm.** Travel and sag only set where the fork sits: equal axle-to-crown gives the same saddle range whatever the travel. A longer fork tilts the frame back and moves the saddle range rearward, until past about 505.5 mm the saddle can't come forward to the target; below about 478.3 mm it can't go back to it. Surly's own 483 mm rigid fork sits inside this window.
- **Sag windows within realistic sag:**
  - **SID at 100 mm:** all of 15% to 25%. The full sweep reaches from 5% to 26%.
  - **SID at 110 mm, as Matt runs it:** all of 15% to 25%, including the 15% he runs now. The full sweep reaches from 9% to 32%.
  - **SID at 120 mm:** 16% to 25%. The full sweep reaches from 16% to 35%; at 15% it misses by under 1 mm.
- **Margin:** each 1% softer moves about 0.6 mm of saddle travel from behind the target to ahead of it.
  - **SID at 100 mm:** more ahead than behind at every realistic sag: about 6.5 mm behind and 9 mm ahead at 15%, 3.5 mm behind and 12 mm ahead at 20%, and under 1 mm behind and 15 mm ahead at 25%.
  - **SID at 110 mm:** about 11.5 mm behind and 4 mm ahead at 15%, splitting evenly (about 8 mm each way) at 20% to 21%, and 5 mm behind and 10.5 mm ahead at 25%.
  - **SID at 120 mm:** more behind than ahead at every realistic sag: about 15.5 mm behind and nothing ahead at 16%, 13 mm behind and 3 mm ahead at 20%, and 9.5 mm behind and 6.5 mm ahead at 25%.
- **Cockpit: always a 60 to 90 mm stem; softer sag lowers the bars and needs more rise or spacers.**
  - **SID at 100 mm:** 15% sag, 360 stacks pass, a 70 mm 0° stem from 20 mm of spacers; 20%, 312 stacks, from 24 mm; 25%, 262 stacks, from 28 mm.
  - **SID at 110 mm:** 15% sag, 376 stacks, from 15 mm; 20%, 374 stacks, from 18 mm; 25%, 336 stacks, from 22 mm.
  - **SID at 120 mm:** 20% sag, 378 stacks, from 13 mm; 25%, 381 stacks, from 17 mm.
  - Every stem that passes is shorter than Matt's roughly 110 mm on the Fenrir. The test's log lists every passing stem with its spacer range at each sag.

### Evidence

[`TestFrameDecisionKrampusXL`](../internal/query/frame_decision_test.go), run with `go test ./internal/query -run TestFrameDecisionKrampusXL -v` to see every sag's axle-to-crown and saddle range, the saddle travel in mm at each realistic sag, and every passing stem with its spacer range. Saddle ranges come from coverage and cockpits from `bikegeo bike`'s ranked builds. It asserts:

- fork settings with equal axle-to-crown have equal saddle ranges, and the fit is reached exactly when the axle-to-crown is between 478.3 and 505.5 mm;
- the sag windows above, at every 1% step from 5% to 35%;
- within 15% to 25% sag, the saddle travel ahead of and behind the target is most nearly equal at 21% for 110 mm; at 100 mm more is ahead at every sag, and at 120 mm more is behind at every sag that reaches the fit;
- at 15%, 20% and 25% sag, every passing stem is 60 to 90 mm; within each travel, softer sag needs more spacers under a 70 mm 0° stem; and a sag that misses the fit passes no stacks.

## 4. Consider Sklar PBJ

### Question

I'd like to characterize the SID D1 sag values that the Sklar PBJ works well with, and for each, what the cockpit looks like.

### Model inputs

- **Fit:** question 1's, unchanged: the stock `redshift_shockstop_pro`, BRP about (−212.6, 723.5), and the measured HandGrip (453.8, 743.0).
- **Frame:** `sklar-pbj` sizes L and XL, the PBJ sizes nearest the fit.
- **SID D1:** the catalog's SID D1 at 100 and 110 mm, each swept from 5% to 35% sag in 1% steps; only section 0's 15% to 25% counts as working. The PBJ offers no 120 mm fork, by Matt's ruled 110 mm cap. Sklar designs the frame around its 485 mm rigid fork or a 100 mm suspension fork, and names the SID with 44 or 51 mm offset as a suspension option; its rigid fork has 52 mm, and this answer doesn't weigh the handling difference ([source record](../internal/catalog/frame_sklar_pbj.md)).
- **"Works well":** as in question 3: reaches the fit, with the saddle travel left ahead of and behind the target reported for each sag.
- **Cockpit:** which catalog stem and spacer stacks pass at each realistic sag that reaches the fit.

### Answer

- **No SID D1 setting at realistic sag works on either size.** On the PBJ the saddle range sits forward, so a short fork leaves the saddle unable to reach back to the target; firmer sag lengthens the fork and moves the range rearward. That is the opposite of the Krampus, where a long fork left the saddle unable to come forward. On both sizes the saddle alone decides the fit; the hands never limit it.
- **L:** the fit is reached from a dynamic axle-to-crown of about 499 mm. That takes 14% sag or firmer on the SID at 110 mm, and 5% on the SID at 100 mm. At Matt's 15% on the 110 mm fork the saddle stops about 0.4 mm short of the target; at 20% about 3.5 mm, at 25% about 6.6 mm. On the 100 mm fork it stops 5 to 11 mm short across 15% to 25%.
- **XL:** the fit is reached from about 501 mm, 12% sag or firmer on the SID at 110 mm, and never on the SID at 100 mm. At 15% on the 110 mm fork the saddle stops about 1.4 mm short; at 20% about 4.4 mm, at 25% about 7.4 mm. On the 100 mm fork it stops 6 to 11.5 mm short.
- **Sklar's own 485 mm rigid fork** misses by about 9.5 mm on the L and 10 mm on the XL.
- **Cockpit: none.** A cockpit passes only with the saddle at the target, so no stem and spacer stack passes at realistic sag on either size.

### Evidence

[`TestFrameDecisionPBJ`](../internal/query/frame_decision_test.go), run with `go test ./internal/query -run TestFrameDecisionPBJ -v` to see every sag's axle-to-crown and saddle range and how far each fork misses the target at 15%, 20% and 25% sag. Saddle ranges come from coverage and cockpits from `bikegeo bike`'s ranked builds. It asserts:

- on both sizes, the saddle travel behind the target shrinks with every 1% softer sag;
- the saddle reaches back to the target, and the fit is reached, exactly when the axle-to-crown is at least 498.8 mm on the L and 500.8 mm on the XL;
- the sag windows above, at every 1% step from 5% to 35%;
- with the SID at 110 mm and 15% sag, the saddle stops under 0.05° (about 0.7 mm) short on the L and 0.05° to 0.15° (about 0.7 to 2 mm) short on the XL;
- no stem and spacer stack passes on either size with the SID at 110 mm and 15% sag.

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
- **The tape reads changes 1:1.** The tape runs about 7.5° off the rails, so a rail slide changes it by the slide times cos 7.5°: under 0.2 mm across 449 to 470 mm, below the tape's own 0 to 3 mm. The absolute tape agrees with the survey model too. Solved without the 455 mm reading, the survey predicts that saddle tip to cap distance at 455.9 ± 1.4 mm from the rail marks, the cap stack and the other cap readings of 2026-12-05; the tape's 455 is 0.9 mm short, inside 1σ ([analysis](fit-audit/fenrir-measurements.md#analysis-after-measuring)). The BRP horizontal reading that dominates that prediction also runs from the cap socket, so a bias at the cap end common to both would not show.
- **The stock post at 445 mm puts BRP about 14.5 mm ahead of the 460 mm test at practically the same height.** The stock clamp sits 30 mm farther forward of the shaft than the Drop Best's and 7 mm lower along it, and its rearmost rail position is 16.5 mm farther back along the rails; those nearly cancel in height. Matt's tape put it 15 mm ahead, so the model and the tape agree within 0.6 mm.
  - **Angle and BRP height:** about 1.05° ahead of the 460 mm test about BB, and 4 mm less BRP height, because at the same height a point farther forward is closer to BB.
  - **How far it could be off.** The answer moves BRP by the difference between the two posts placed on the same frame, so frame and saddle errors cancel, and so does the shared insertion; what's left is the two post models. The stock post's 350 mm length and 7 mm setback are Redshift's figures, never measured on Matt's post, since the head swap was skipped; its 44 mm rail clamp is measured. Assumed tolerances at 1σ, each with its effect on the displacement (fore-aft, height), in mm:
    - stock post length ±3 mm: (0.9, 2.9);
    - stock post setback ±2 mm: (1.9, 0.6);
    - stock head clamp angle ±1° against the surveyed 6.5°: (0.7, 0.1);
    - stock clamp's rearmost rail position ±1 mm along the rails: (1.0, 0.1);
    - Drop Best length ±2.5 mm, from its bench readings: (0.7, 2.4);
    - Drop Best setback ±1.75 mm, from its bench readings: (1.7, 0.5).
  - Together the displacement from the 460 mm test is uncertain by about ±3.0 mm fore-aft and ±3.8 mm in height. Setback errors move it mostly fore-aft and length errors mostly up and down. The tape's agreement within 0.6 mm checks the fore-aft part of the displacement; nothing checks the height.
  - The absolute 445 mm BRP adds the anchor's own uncertainty, the measured BRP's ±3.0 mm fore-aft and ±0.8 mm in height, for about ±4.2 mm fore-aft and ±3.9 mm in height. The Drop Best tests carry the anchor's uncertainty and about 1 mm more along the rails from the tape.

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

## 6. Suggest next avenues of investigations

**Out of date (checked 2026-12-16).** The figures below count the SID D1 at 100 and 110 mm twice, at 15% and at 20% sag. `cmd/narrowing` now gives each fork one sag, 15% for those two, so it prints different numbers:

- **Build counts:** 902 builds in all, not 1,008; 70 reach 455 mm, not 85; 46 cover 455 and 460 mm, not 54; 24 also reach 465 mm, not 27. Adding the 20% sag builds back gives the old counts exactly.
- **Fork gate:** 2 builds with the SID at 110 or 120 mm, not 3; 11 with any SID, not 19.
- **Frontier:** 30 builds, not 35.
- **Salsa Fargo XL:** one build, with 3.5 mm behind 460 mm and 67,486 min fits. The low ends of its ranges are not in the output.
- **Overlaps that put the SID 100 at 20% sag:** the recorded queries set it to 15%, so they don't give the 926d and Rev 2 comparisons with the Krampus.
- **Archetype B wheelbase:** the range covers only the larger 926d sizes. Across every 926d build covering 455 and 460 mm, it runs down to 1090 mm, 66 mm shorter than the Fenrir.

The same frames pass each gate, and the builds listed as leading the frontier have the same fit counts. Rerun `cmd/narrowing` and revise this section before relying on it for a purchase.

### Question

Suggest actions I might take to whittle down the set of frames which might be candidates. I am a little bit at a loss as to how to proceed.

In the analysis, consider decision-making approaches applicable to multi-variable decisions like this one, and computational attribute analysis, clustering, summarization, etc., available in `bikegeo` that haven't been used in this document yet.

### Model inputs

- **Post:** the stock `redshift_shockstop_pro`, as in questions 1–4.
- **Target:** the 460 mm balanced fit from question 5 — the default measured dynamic BRP (−216.3, 722.4), BRP height 754.1 mm at 106.67° (16.67° behind vertical), and HandGrip (453.8, 743.0).
- **Ridden landmarks (`landmarks.brp_angle_delta_deg`):** evaluated at the 460 mm BRP height (within 1–2 mm of question 5's rail-slide heights), matching question 5's dynamic headings as chart-angle deltas, positive steeper: 450 mm (+0.75°), 455 mm (+0.38°), 460 mm (0°), 465 mm (−0.37°, midpoint to rearward limit), and 470 mm (−0.74°).
- **Uncertainty frontier (`scenarios=uncertainty`):** all 49 measurement-uncertainty shifts around the 460 mm target across all 1,008 catalog builds.
- **Anchors:**
  - Handling anchor: Matt's Fenrir (`otso-fenrir-stainless-rear`, size L, `sid_d1_110` at 15% sag) — trail 109.1 mm, BB drop 66.5 mm, rear center 445.1 mm, wheelbase 1156.4 mm.
  - Fit-set overlap anchors: `surly-krampus` XL with `sid_d1_110` at 20% sag, and `seven-custom-rev2` with `sid_d1_100` at 15% sag.

### Answer

- **Decision-making approach.** Because only a handful of frames survive hard fit constraints while the target is a band (455–460 mm) and the remaining trade-offs (fit margin, handling, fork versatility, cost) are incommensurable, avoid weighted point scores and combine five tools:
  - **Elimination by aspects (sequential hard gates):** cut frames on non-negotiable gates in order (covers 455–460 mm with rearward margin, then fork requirement, then handling/cockpit).
  - **Pareto / dominance filtering (`scenarios=uncertainty`):** drop any build beaten across all 49 uncertainty scenarios before weighing personal trade-offs.
  - **Minimax robustness:** favor builds with the highest worst-case coverage (`min_fit_count`) across uncertainty shifts and across fork swaps.
  - **Anchor-and-delta comparison (`anchor.*`, `order=anchor_overlap`):** judge candidates by concrete fit-set overlap and handling deltas from a reference build rather than abstract scores.
  - **Value of information:** only run another ride test or ingest another frame if its outcome could change the winner.
- **Constraint funnel (elimination trace) cuts 17 frames down to 3 serious contenders:**
  - **All catalog builds:** 1,008 builds, 17 frames.
  - **Reaches 455 mm (+0.38°):** 85 builds, 10 frames (drops Fenrir, Binary Havok and Kinetik, Fairlight Holt 2, Revel El Jefe, Turner Venn Ti).
  - **Covers both 455 and 460 mm (+0.38° and 0°):** 54 builds, 6 frames (`surly-krampus`, `surly-ecr`, `salsa-fargo`, `seven-expedition-926f`, `seven-expedition-926d`, `seven-custom-rev2`; drops Esker Hayduke, Sklar PBJ, Tumbleweed Sunliner, Salsa Cutthroat).
  - **Also reaches 465 mm (−0.37°, ~5 mm behind 460):** 27 builds, **3 frames** (`surly-krampus`, `seven-expedition-926f`, `seven-expedition-926d`; drops Salsa Fargo at max 3.5 mm behind, Surly ECR at 4.2 mm, and Seven Custom Rev 2 at max 1.4 mm).
  - **Fork gate on the 455+460 mm survivors:**
    - **SID D1 110 or 120 mm:** 3 builds, **1 frame (`surly-krampus` XL)**.
    - **Any SID D1 (100/110/120 mm):** 19 builds, 3 frames (`surly-krampus` XL, `seven-expedition-926d`, `salsa-fargo` XL).
    - **Both rigid and SID D1 on the same frame+size:** only **Surly Krampus XL** (100/110/120 mm SID + ENVE 490/492) and **Seven 926d** (100 mm SID + ENVE 490/492, sizes S 59–63cm and E 62–63cm).
- **Uncertainty Pareto frontier around 460 mm (out of 287,091 sampled fits):** 35 builds sit on the non-dominated frontier. Leading minimax-robust builds covering 455, 460 and 465 mm:
  - **Surly Krampus XL, `sid_d1_110` at 15% sag (Matt's exact fork and sag):** `156,891` min fits (`162,099` nominal), **7.5 mm behind / 8.1 mm ahead** of 460 mm — the highest worst-case coverage in the entire catalog.
  - **Seven 926f S 63cm, `enve_mountain_boost-492x52` (rigid):** `155,589` min fits (`162,750` nominal), **8.0 mm behind / 7.7 mm ahead** (with `enve_mountain_boost-490x44`: `150,381` min, `164,052` nominal, 8.5 mm behind / 7.1 mm ahead).
  - **Surly Krampus XL, `sid_d1_120` at 20% sag:** `150,381` min fits (`159,495` nominal), **8.9 mm behind / 6.7 mm ahead**.
  - **Seven 926d S 63cm, `sid_d1_100` at 15% sag:** `130,776` min fits (`160,039` nominal), **8.2 mm behind / 7.4 mm ahead** (with `enve_mountain_boost-490x44`: `124,935` min, 8.5 mm behind / 7.1 mm ahead).
  - **Surly ECR XL, `surly_ecr_468` (rigid):** `123,039` min fits (`164,052` nominal), **4.2 mm behind / 11.5 mm ahead** — covers 450, 455 and 460 mm, stopping just short of 465 mm.
  - **Seven Custom Rev 2:** as drawn, stops about 2.0 mm short of 460 mm with `sid_d1_100` at 15% sag and reaches 460 mm only on 495–498 mm rigid forks with 1.2–1.4 mm of rearward margin (`95,697` min fits). A custom Seven ordered around 460 mm needs a slacker seat tube than the Rev 2.
- **Handling archetypes among the 6 frames covering 455+460 mm (deltas vs. Matt's Fenrir L rear-chip):**
  - **Archetype A — Trail / ATB (`surly-krampus` XL):** closest to Fenrir trail (90–102 mm, −7 to −19 mm), higher BB (58–62 mm drop, −5 to −8 mm), shorter rear center (431 mm, −14 mm), longer wheelbase (1164–1172 mm, +8 to +16 mm). Highest fit robustness and widest fork versatility.
  - **Archetype B — Low-BB, long-rear touring/bikepacking (`seven-expedition-926f`, `seven-expedition-926d`, `seven-custom-rev2`, `surly-ecr`):** less trail (81–93 mm, −16 to −28 mm), deeper BB drop (70–80 mm, +4 to +13 mm), longer rear center (444–457 mm, 0 to +12 mm), and shorter-to-equal wheelbase (1112–1161 mm; 926d is shortest at −25 to −36 mm).
  - **Archetype C — Fenrir-like BB, thin fit margin (`salsa-fargo` XL):** Fenrir-like BB drop (66–68 mm) and wheelbase (1153–1155 mm) with a longer rear center (457 mm, +12 mm), but only reaches 455+460 mm on a 100 mm SID with 0.6–3.5 mm behind 460 mm and much lower worst-case coverage (`52,642–67,486` min fits).
- **Fit-set overlap (anchor-and-delta at 460 mm):**
  - **Krampus XL (`sid_d1_110` at 20% sag) vs. Surly ECR XL:** identical fit sets (`164,052` shared, `0` unique to either). The choice between them is pure archetype and fork (ECR is rigid-only, +19 mm deeper BB drop, +13 mm longer rear center, −32 mm shorter wheelbase).
  - **Krampus XL (`sid_d1_110` at 20% sag) vs. Seven 926d S 63cm (`sid_d1_100` at 20% sag):** 93% shared (`151,952` shared, `12,100` Krampus-only, `3,255` 926d-only); 926d trades −12 mm trail, +13 mm deeper BB drop, +16 mm longer rear center and −36 mm shorter wheelbase.
  - **Seven Custom Rev 2 (`sid_d1_100` at 15% sag) vs. Krampus XL (`sid_d1_100` at 20% sag):** Rev 2 has `0` unique fits (`123,039` shared, `13,671` Krampus-only), confirming Rev 2 as drawn buys no fit freedom at 460 mm.
- **Two decisions left to whittle the shortlist down to a frame:**
  - **1. Archetype & fork:** choose between **Archetype A (`surly-krampus` XL)** with Matt's 110–120 mm SID D1 (plus rigid-fork swap option) and **Archetype B (low-BB, long-rear touring/bikepacking)**.
  - **2. If Archetype B:** decide whether a **rigid fork or 100 mm SID** works (putting **Seven 926f/926d** or **Surly ECR** in play) or whether Matt wants **Archetype B handling with his 110 mm SID D1** — the one combination no off-the-shelf frame in the catalog offers, which would be the clearest case for a **custom Seven** with a slacker seat tube than the Rev 2.

### Evidence

Computed by [`cmd/narrowing`](../cmd/narrowing/main.go), which runs `bikegeo coverage` via `internal/query` and `internal/compare` and summarizes the funnel, Pareto frontier, multi-fork versatility, handling archetypes, and anchor overlaps (no committed Go test, since the 49-scenario uncertainty sweep across every catalog build takes about 10 s):

- **Re-run:** `go run ./cmd/narrowing` (default `-scenarios=uncertainty`; pass `-scenarios=nominal` for a pass under 1 s when iterating on catalog changes, or `-post=<id>` to try another seatpost).
- **Underlying `bikegeo coverage` queries,** each joined with `&` to the shared settings and the fork sags:
  - **Shared settings:** `build.seatpost=redshift_shockstop_pro&target.brp.x_mm=-216.3&target.brp.y_mm=722.4&target.grip.x_mm=453.8&target.grip.y_mm=743&settings.saddle_top_pitch_deg=0&settings.grip_oval.semi_minor_mm=10&settings.grip_oval.semi_major_mm=20&settings.grip_oval.major_axis_heading_deg=60`
  - **Fork sags:** `settings.sag_pct.sid_d1_100=15&settings.sag_pct.sid_d1_110=15&settings.sag_pct.sid_d1_120=20&settings.sag_pct.pike_120=20&settings.sag_pct.fox34_120-534x44=20&settings.sag_pct.fox34_120-534x51=20&settings.sag_pct.fox34_sl_120=20&settings.sag_pct.fox36_sl_120=20&settings.sag_pct.fox34_130-544x44=25&settings.sag_pct.fox34_130-544x51=25&settings.sag_pct.fox34_sl_130=25&settings.sag_pct.fox36_sl_130=25`, except that the Krampus overlap query sets `settings.sag_pct.sid_d1_110=20`
  - **Landmarks, uncertainty frontier, and Fenrir handling deltas:** `scenarios=uncertainty&anchor.frame=otso-fenrir-stainless-rear&anchor.size=L&anchor.fork=sid_d1_110&landmarks.brp_angle_delta_deg=0.75&landmarks.brp_angle_delta_deg=0.38&landmarks.brp_angle_delta_deg=0&landmarks.brp_angle_delta_deg=-0.37&landmarks.brp_angle_delta_deg=-0.74`
  - **Fit-set overlap anchored to Krampus XL (`sid_d1_110` at 20% sag):** `anchor.frame=surly-krampus&anchor.size=XL&anchor.fork=sid_d1_110&order=anchor_overlap`
  - **Fit-set overlap anchored to Seven Custom Rev 2 (`sid_d1_100` at 15% sag):** `anchor.frame=seven-custom-rev2&anchor.size=Custom&anchor.fork=sid_d1_100&order=anchor_overlap`
- **How the output is interpreted:**
  - **Constraint funnel:** a build covers a landmark when that entry in `landmarks` has `status == "reachable"` and `hands_passing > 0`; fork gates filter on `fork.rigid` and `fork_id`.
  - **Saddle travel behind/ahead of 460 mm:** `-brp_reach.rear_delta_deg` and `brp_reach.front_delta_deg` converted to arc length in mm at `target.brp_height_mm` (754.1 mm).
  - **Uncertainty frontier:** builds with `frontier.status == "on_frontier"`, sorted by worst-case `min_fit_count` against `fit_total` (287,091).
  - **Handling archetypes and overlap:** survivors covering 455 and 460 mm grouped by `handling` and `handling_vs_anchor` (Fenrir anchor); fit-set overlap read from `overlap.shared`, `overlap.anchor_only`, and `overlap.build_only`.

## 7. Pause Investigation While Settling Fit

This program has helped me understand that my bike fit has not settled, and so I cannot justify purchase of a bespoke frame designed to a moving target.

- **Status (on hiatus):** The frame-buying decision is paused while my fit settles. No further frame ingestions, ride-test sweeps, or shortlist-narrowing work is active.
- **Parked re-entry point:** If I revisit the purchase later, resume from Section 6's shortlist (`surly-krampus` XL vs. Archetype B / custom Seven), [`cmd/narrowing`](../cmd/narrowing/main.go), and the committed assertions in [`internal/query/frame_decision_test.go`](../internal/query/frame_decision_test.go).
- **Engineering work remains open:** Pausing the purchase decision does not freeze software work. Polishing the implementation, rethinking the problem representation, changing the architecture, and re-implementing in other languages are all open under [DESIGN.md](DESIGN.md).
