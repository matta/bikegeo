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

