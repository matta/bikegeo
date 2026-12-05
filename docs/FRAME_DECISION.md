# Frame decision: questions, answers and evidence

Matt's questions about which frame to order, each with its answer, how his words became model inputs, and the committed Go tests that assert the answer's conclusions. When a test fails, the answer it supports is stale.

## 1. Stock post, saddle 1 cm back: which frames are candidates?

**Question (Matt, 2026-12-05).** "I have my fit on my Fenrir, and I want to switch to my stock Redshift seat post, but on the Fenrir in that configuration I feel like I want to move the saddle back 1 cm. If I did this, what frames would be ideal candidates for such a fit?"

**Model inputs.**

- **Post:** the catalog `redshift_shockstop_pro`, without the Drop Best.
- **Saddle position:** the setback estimate in [RIDER_FIT.md](RIDER_FIT.md): 10 mm behind the rearmost BRP the stock post reaches on Matt's Fenrir, at the measured fit's BRP height. Fore-aft moves hold BRP height constant, so the move is an angle about BB. The 10 mm is taken along that circle; it differs from 10 mm horizontal by about 0.4 mm, well inside the 2.96 mm 1σ of the measured BRP.
- **Fenrir reference build:** `otso-fenrir-stainless` size L with the SID D1 110 at its class sag of 15%. The measured session's 16 mm fork compression changes its dynamic axle-to-crown by 0.5 mm, which is insignificant.
- **Where that puts the saddle:** at the measured BRP height, the stock post's rearmost BRP on the Fenrir is 1.43° ahead of the measured Drop Best position (`bikegeo coverage` `brp_reach.rear_delta_deg`). 10 mm back from there is about 0.67°, or about 9 mm, ahead of the measured position: BRP about (−207.8, 724.9) against the measured (−216.3, 722.4).
- **Hands:** Hand position stays as measured with my approx 11cm stem. That is the measured HandGrip (453.8, 743.0); moving the saddle doesn't change the stem.
- **Candidate:** a build that reaches this fit exactly (saddle at the BRP, and some catalog stem and spacer stack puts the grip inside the fit oval), ordered by its room: how many fits it reaches in the coverage neighborhood around this one. That neighborhood moves the saddle ±1° about BB (about ±13 mm along the circle) and ±10 mm in BRP height, and the hands ±10 mm in distance from BRP and −1° to +2° in angle.

**Answer.**

- **76 of the catalog's 1008 builds reach this fit, from 10 frames:** Esker Hayduke, Seven Rev 2, Sklar PBJ, Surly Krampus, Tumbleweed Sunliner, Seven Expedition 926d, Salsa Fargo, Surly ECR, Salsa Cutthroat and Binary Havok. No Fenrir build reaches it, as the question expects: the stock post stops 10 mm short on the Fenrir.
- **Room doesn't pick a winner.** Eleven builds tie for the most room: the Hayduke S4 (Fox 34 120, Fox 36 SL 120), the Rev 2 (ENVE 490/44, SID 100 at 15%), the PBJ L (SID 110 at 15% and 20%, Lithic 495/44), the Krampus XL (stock fork, ENVE 492/52, SID 100 at 20%) and the Sunliner XL. One more Hayduke S4 build has under 1% more. For all eleven, every saddle position the post can reach in the neighborhood also passes every hand position. So the stock post's rail and insertion range limits their room, not the frame or the cockpit.
- **Where the room lies does separate them.** The Krampus XL with the ENVE 492/52 keeps most of its room behind the target, about 10 mm of saddle travel rearward. The Hayduke S4 with the Fox 34 120 has about 1 mm rearward and the rest forward. Matt's position has moved rearward twice, so rearward room is the figure to compare next; question 2 (saddle centered on its rails) asks about it directly.

**Evidence.** [`TestFrameDecisionStockPostSaddleBack`](../internal/query/frame_decision_test.go), run with `go test ./internal/query -run TestFrameDecisionStockPostSaddleBack -v` to see every candidate's room, rearward and forward. It asserts:

- the target sits about 0.67° ahead of the measured BRP;
- 76 builds from 10 frames reach the fit, and no Fenrir build does;
- the eleven leaders reach it with equal room, every reachable saddle position passing every hand position;
- no build has more than 1% more room than the leaders;
- the Krampus XL with the ENVE 492/52 has at least five times the rearward room of the Hayduke S4 with the Fox 34 120.

## 2. Consider Esker Hayduke S4

### Question

The Hayduke was considered, but I notice that high travel forks were chosen almost exclusively. Could I run it with my SID D1 at 120 mm? What would this imply for the available saddle range? What about the predominantly chosen front cockpits?

### Model inputs

- **Fit:** question 1's, unchanged: the stock `redshift_shockstop_pro`, BRP about (−207.8, 724.9), and the measured HandGrip (453.8, 743.0).
- **Frame:** `esker-hayduke` size S4.
- **"My SID D1 at 120 mm":** the catalog's SID D1 entry at 120 mm, built from Matt's measured fork with RockShox's 10 mm of extra axle-to-crown per travel step (524.5 mm static). Esker approves it: its Hayduke page lists the SID Ultimate at 120 mm, 44 mm offset, among the build options ([source record](../internal/catalog/frame_esker_hayduke.md)).
- **Sag:** not settled by the question, so the answer sweeps 10% to 30%. Matt's 110 mm fork runs about 15% (16 mm measured), the catalog's default for 120 mm forks is 20%, and Esker draws the frame at 30%.
- **Compared with:** the three forks question 1 favored on this frame, each at its class sag: Fox 34 120 (534 mm, 44 offset), Fox 36 SL 120 and Fox 36 SL 130.
- **"The predominantly chosen front cockpits" (reading A, settled with Matt):** on the Hayduke S4, which catalog stem and spacer stacks put the grip inside the fit oval with the saddle at the target, for the Fox forks and for the SID.

### Answer

- **Yes, but only at firm sag, and with no saddle room behind the target.** Fork length decides it: a longer fork tilts the frame back, slackening the seat tube and moving the whole saddle range rearward. At 20% sag the SID at 120 is 500.5 mm axle-to-crown, against 510 to 513.5 mm for the Fox forks.
  - **10% sag (512.5 mm):** reaches the fit, with about 3.5 mm of saddle travel behind it.
  - **15% sag (506.5 mm), about what Matt runs now:** reaches it with under 1 mm behind it.
  - **20% sag:** misses by about 3 mm; **25%** by about 6 mm; **30%, Esker's design sag,** by about 9 mm.
  - **The Fox forks** keep about 2 to 4 mm behind the target. Matt's position has moved rearward twice, so the SID leaves the least margin where he has needed it.
- **Cockpit: a 40 to 60 mm stem whatever the fork.** No catalog stem longer than 60 mm puts the grip in the oval; Esker draws the S4 around a 50 mm stem, against Matt's roughly 110 mm on the Fenrir.
  - **Fox forks:** about 160 to 180 stem and spacer stacks pass, for example a 40 mm 0° stem with about 4 to 28 mm of spacers, or a 50 mm 0° stem with about 10 to 30 mm.
  - **SID at 10% sag:** practically the same as the Fox 36 SL 130.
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

## Question

Similar to question 2, I'd like to evaluate the Surly Krampus for the same attributes.
