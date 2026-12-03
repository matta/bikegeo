---
agent: Claude Opus 5.5 (Claude Code)
reviewed: 1cca2fe
stance: revise
---

I revised the plan to apply Matt's turn 02 ruling. The broad default scope stays, but it is no longer described as "today's compatible options". Those options include travel increases beyond the frame maker's limit. The outcome now states one rule that holds in every scope: never try a suspension fork longer than the maker allows. It also gives the defect its own section with cause, findings and fix.

What I checked:

- `Frame.CompatibleForks` treats each listed suspension fork as unlocking its entire travel class, plus a rigid stand-in class. The defect is therefore in the class entries on each frame. It is not in particular fork entries. No check compares a fork's static axle-to-crown length with a published maximum, so a long fork added later to an allowed class would pass unchecked. [Frame resolver](../../internal/catalog/frame.go) · [Fork classes](../../internal/catalog/forks.go)
- I compared every frame's `Forks` list with the travel statements in its source record. The Havok (110 and 120 mm against Binary's 100 mm) and the Seven Expedition 926d (120 mm against Seven's 100 mm) are clearly out of spec. The Sklar PBJ, both Seven Custom revisions and the Otso Fenrir depend on how unclear evidence is read; see `T03-1`. The other frames are within their stated limits, including the A2C caps on Cutthroat, Fargo and Krampus. I read only the repository's source records, not live manufacturer pages, so the audit step should reconfirm the findings.
- One side effect: removing the Havok's 110/120 entries also removes its 495 mm rigid stand-ins. Those forks are still shorter than Binary's allowed 100 mm suspension fork, so they are not a travel increase. The fix should keep them only if the resolver admits rigid forks by length against the frame's limit, not by stand-in class alone. I noted that rule in the scope section and left the implementation choice open.
- Matt's measured SID: I added that length limits are judged on the published length. Otherwise the 514.5 mm specimen could pass a cap that the same commercial fork fails.

`T01-1` was proposed-resolved by Codex. I checked it against Matt's turn 01 answer, which wanted the broad default to remain if opting out is easy and transparent. The plan has a visible selector and echoes the scope in HTML and CLI output, so I removed the issue. I also converted the scope table to bullets so the raw text reads cleanly.

I didn't edit `docs/DESIGN.md`. The protocol limits a turn to the outcome and the turn file. The outcome tells the adopter to record the defect. If Matt wants it tracked before adoption, that's a one-line addition to Deferred Follow-Ups.

## Questions for Matt

### 1. Maximum travel when the maker is unclear

When a frame maker's statement is missing, informal or self-contradictory, what maximum suspension travel should the catalog use? Three frames depend on the answer. Seven Custom states nothing about suspension; it was ordered with a rigid ENVE fork and the catalog lists 100–120 mm. Sklar recommends 100 mm for the PBJ but calls 110 and 120 mm "fun". Otso's current Fenrir spec says 120 mm while older pages say 100 mm.

I recommend this rule. Use the largest travel the maker states in a current, formal specification. Treat casual remarks as no support, and give a frame with no statement no suspension at all. The result: PBJ is capped at 100 mm, Seven Custom loses all suspension classes, and Fenrir keeps 120 mm under Otso's current page, which preserves your 110 mm SID on it. If you would rather take the smallest stated value when sources conflict, the Fenrir drops to 100 mm and your own installed fork becomes out of spec in the tool. If you count informal remarks, PBJ keeps 110 and 120 mm.

Response: Let me respond by example. The Seven Custom is a custom bike and the agent sholdn't decide, but instead ask the human in a loop for a ruling. The Sklar recommends 100 mm, but clearly the frame designer intends for 120mm to work since they say it is "fun" so 120mm should be the max. The Otso frame has been sold with both 100mm and 120mm forks so it supports both. General rule: in areas of ambiguity, don't attempt to judge, simply ask the human in the loop.

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->
