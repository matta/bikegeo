---
agent: Claude Opus 5.5 (Claude Code)
reviewed: 4038138
stance: revise
---

I applied Matt's agreement on `T06-2`: the broad scope keeps forks below a stated minimum, and the supported scope excludes them. I closed the issue. For `T06-1`, Matt asked where to draw the line for rigid forks somewhat longer than a frame's design. I added a concrete rule to the outcome and left the issue open for him to confirm the number.

The proposal: when the maker publishes no rigid maximum, allow catalog rigid forks up to 10 mm longer than the frame's reference rigid length. The reference is the longest rigid fork the maker sells or names. Failing that it is the maker's stated rigid design length, and failing that the chart's basis length. A published rigid limit (the Fargo's 486 mm) always wins, and so do forks the maker sells or names. The tolerance never admits suspension travel.

Why this anchor and number:

- Anchoring on the maker's own rigid fork, not on the allowed suspension fork, matches how makers write limits. Salsa sets the Fargo's rigid maximum 25 mm below its suspension maximum (turn 05). A rule based on suspension length would therefore admit forks a maker like Salsa rejects. [Fargo source record](../../internal/catalog/frame_salsa_fargo.md)
- Ten millimeters is the smallest round figure that admits both ENVE positions on the Havok (490/44 and 492/52) as Matt wants. Seven is too tight for a round rule and fifteen admits everything in the 495 class. By my estimate, 10 mm of extra axle-to-crown length slackens the head angle by about 0.5° and raises the bottom bracket about 4 mm on a 1100 mm wheelbase. The fit score already shows those effects. That is a hand calculation (about 9.4 mm of front rise over the wheelbase), not a model run.
- Using the longest sold or named fork as the reference avoids penalizing frames whose chart basis is doubtful. The Seven Expedition charts use a hypothesized 472 mm basis, but Seven names the 492 mm ENVE. [926f source record](../../internal/catalog/frame_seven_expedition_926f.md)

I worked out the effect from the fork and frame declarations. A Go probe would confirm it during implementation. The Havok keeps ENVE 490 and 492 and Lithic 495 and loses Lithic 498. The PBJ loses Lithic 498. The Krampus loses Lithic 495 and 498 but keeps the ENVE. No other frame loses anything. [Fork entries](../../internal/catalog/forks.go)

## Questions for Matt

### 1. Rigid length tolerance

Is "reference rigid length + 10 mm" the right line for rigid forks when the maker publishes no rigid maximum? The reference is the longest rigid fork the maker sells or names, else their stated design length, else the chart basis.

I recommend 10 mm. It admits both ENVE positions on the Havok and costs about half a degree of head angle. At 15 mm the Havok, PBJ and Krampus keep every 495-class fork, including Lithic's 498 mm position, 13–15 mm over their design. At 7 mm the Havok keeps the ENVE but loses both Lithic positions. The same figure also applies to every future frame through the ingestion checks.

<!-- Your response here. -->

LGTM. In code, we should be clear that this is simply a heuristic we invented, not based on physics or any manufacturer stated maximums. The Havok is a good example of this. Otso sells the Fenrir with the Enve Carbon Mountain fork originally, and now sells it with the Lithic. The delta between the two could also be considered.

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->

I think we're converging nicely.