---
agent: Codex
reviewed: 460678b
stance: revise
---

I would adopt the four scopes with one correction to the catalog checks. The previous plan checked suspension variants against a maximum and described rigid substitutes relative to the allowed suspension fork. The Fargo shows why the fork type matters. Salsa specifies a 486 mm upper bound for rigid forks and 511 mm for suspension. A 490 mm rigid fork would pass a shared 511 mm check. Today’s Fargo list already yields shorter rigid forks, so this is a regression case for future class expansion. The revised plan checks each concrete fork against its applicable limit in every scope. [Fargo specifications](../../internal/catalog/frame_salsa_fargo.md) · [Current Fargo fork entries](../../internal/catalog/frame_salsa_fargo.go) · [Class expansion](../../internal/catalog/frame.go)

Matt approved the previous turn. I found no further product decision needed before adoption. The Seven Custom travel ruling remains a question for Matt when that frame is audited. [Turn 03](turn03.md) · [Turn 04](turn04.md)

## Questions for Matt

### General feedback

The Fargo (and Cutthroat) are interesting cases. They were designed years ago when 100mm forks were the norm for all sorts of XC riding, so the frame was designed for them. I believe the trend has been to run such forks with less travel. So back when the Fargo was designed, a 100mm fork may have been routinely run with 20-30% sag but such forks are run with less sag now. Fork technology has improved, as has user taste. In any case, I have noticed a pattern: on frames where the manufacturer specified a rigid fork, in general the manufacturer's stated suspension forks generally run with higher static sag. Perhaps this is because they don't want the geometry to sag too far below the ridig fork A2C when trail riding. Please assess for patterns, both in this repository and across the market, to see if we can make sense of this mess. In any case, our solution should remain sensible and intuitive, without suggesting crazy pairings.
s