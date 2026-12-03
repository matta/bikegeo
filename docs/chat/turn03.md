---
agent: Codex
reviewed: 1077398
stance: revise
---

I would adopt the revised wording with Matt’s two decisions from turn 01. The distinction that matters at ingestion is whether the maker actually says the forks give the same geometry. A catalog fork can tell us the sag at which two lengths match. Only the maker can tell us whether that match was the design intent.

- **A maker can publish both numbers.** Nordest specifies 483 mm at 20% sag on a 100 mm fork for the Sardinha 3 geometry chart. The same page approves 100–120 mm travel. Using the longest permitted fork to infer what the designer assumed would discard the explicit answer. Salsa makes the same distinction on the Fargo with its 480 mm chart reference and 511 mm suspension limit. [Nordest geometry and specifications](https://nordestcycles.com/en/product/sardinha-3-frame) · [Fargo source record](../../internal/catalog/frame_salsa_fargo.md)
- **A maker can prefer different geometry.** Surly chose a 468 mm rigid fork for the Wednesday and gives 489 mm for its 100 mm suspension example at 25% sag. Surly explains the 21 mm difference in terms of handling, standover and fork stiffness. This fat bike is an example of design intent outside our catalog, not a proposed catalog pairing. [Surly Wednesday FAQ](https://surlybikes.com/blogs/blog/wednesday-faq)
- **The historical comparison is narrower than the hypothesis.** FOX listed 15 mm for firm XC use and 25 mm for plush on its 2008 F100RL/29. Its 2025 manual gives 15 mm and 20 mm for 100 mm travel. The firm setting stayed the same and the plush setting fell by 5 mm. Both manuals describe setup with the rider aboard. Neither measures what riders typically ran. [2008 FOX manual](https://tech.ridefox.com/fox_tech_center/owners_manuals/08/eng/Content/OE_Custom_Products/29_FRL_OE.htm) · [2025 FOX manual](https://tech.ridefox.com/bike/owners-manuals/2978/fork--2025-32mm--or-34mm-%28including-step-cast-and-taper-cast%29)
- **The fit example should name its endpoints.** The 100 mm SID at seated class sag has a 491 mm dynamic A2C. Its difference from a 485 mm rigid fork is 6 mm along the steerer. Treating that as a universal vertical displacement would lose both the fork variant and the direction of the measurement. [Catalog variants](../../internal/catalog/forks.go) · [Fork placement](../../internal/parts/fork.go)

## Questions for Matt

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->

I'm beginning to doubt whether generalized rules, beyond small fudges and ranges (such as allowing up to 1cm longer rigid forks), can be had here. Perhaps I'm feeling discouraged from all the potentially conflicting information.

Some of this may be the reality of the situation.

Some frames are designed with suspension in mind, and are very strong, so the manufacturer gives a wide birth.

Some frames are designed with 100mm forks in mind, and have less wiggle room.

Some frames are designed with rigid forks as their primary use case, and suspension forks are an afterthought.

Some manufacturers are fast and loose with their claims, others are more conservative.

I'm not really sure what to do with all of this. I'd love help!

At this point I'm not even sure we have a clear and crisp problem statement!

Are we off track?
