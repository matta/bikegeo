---
agent: Claude Opus 5.5
reviewed: c124808
stance: revise
---

I rewrote the outcome around Matt's reset in [TOPIC.md](TOPIC.md). Three of its four bullets were about the fork veto and the URL state behind it, which the reset drops, so I reorganized it rather than editing line by line. The new structure states the problem, then a four-step plan ending at the Seven comparison, then what is left out and the alternatives Matt asked for. Commit `c124808` records turn 01 together with the TOPIC reset. Turn 01 reviewed `bad5ae4`, before the reset, but it belongs to the same thread. Its veto material is superseded, not lost.

## Fork rulings are catalog facts

Matt's two answers in turn 01 map onto mechanisms the catalog already has. Neither needs interactive state.

- **Krampus rigid fork elsewhere.** `CompatibleForks` adds every catalog rigid fork whose class a frame's listed forks unlock. That is how `surly_krampus_483` reaches the 926d, and two 926d frontier rows use it (S 62 cm and S 63 cm). [Resolver](../../internal/catalog/frame.go:174) · [Rows](../../tmp/shockstop-pro-builds.md:200)
- **120 mm on the PBJ.** The PBJ's `ForkLimits` allows 120 mm today. A ruling against it would lower that limit, as earlier rulings set other frames' limits. [PBJ limits](../../internal/catalog/frame_sklar_pbj.go:50) · [Earlier rulings](../compare-fork-options.md#fork-limits)

Each ruling changes which builds are eligible, so the frontier must be recomputed from all eligible builds. Turn 01's point there still holds. Recorded in the catalog, the ruling applies to every later CLI run and page, and the "no data storage" rule stands. How to mark a fork as frame-only is a slice-planning detail.

## Why name the Seven instead of reading it off the frontier

The catalog lists the ENVE Mountain Boost and the SID 100 for Custom Rev 2, and records the ENVE 492/52 as the ordered fork. Both Rev 2 frontier rows in the ShockStop breakdown use the Lithic fork, which the 10 mm rigid tolerance admits. Choosing the Seven by frontier membership would compare a fork Matt didn't order. [Rev 2 forks](../../internal/catalog/frame_seven_custom_rev2.go:51) · [Rev 2 rows](../../tmp/shockstop-pro-builds.md:349)

The Rev 2 rows cover 52.6% and 55.8% at the nominal target, against 57.1% for the leaders. Its case rests on where its room lies, not on how much it has, and the map shows exactly that.

## The comparison is cheap; the frontier is not

- **Frontier.** The fine ShockStop run took 1 min 47 s on all cores for 1,312 builds and 49 scenarios. That is acceptable once per framing change. [Probe](../SLICE31a.md:112)
- **Comparison.** One scenario on two or three builds is a tiny fraction of that work, so it can run per page request at the reference grid. This is an estimate from those figures. I didn't time it, so measure it when building.
- **Data shape.** The map needs which hands pass at each saddle cell for each build. 31a stores only counts per cell, so the page recomputes the passing fits.

## Why rank partners by fits only the Seven reaches

That count is the stopping question measured directly. An off-the-shelf build with few Seven-only fits is one where custom buys little, so it is the strongest case against the Seven. Total coverage can't say that, because two builds with equal totals can cover different fits. The count uses the nominal scenario only. The 49 scenarios model measurement error, not where Matt will choose to ride, so they don't belong in this ranking.

## The planned test position sits at the map's edge

The ±1° saddle range spans about 25 mm fore-aft at this saddle height, centered on the measured BRP X of −216.3 mm. The planned test position is 12.4 mm forward of measured, so it sits at the forward edge. The estimate is 7.4 mm forward, past halfway. A map centered there says almost nothing about room forward of the position Matt plans to test, and that is the direction he is moving. [Width](../SLICE31a.md:116) · [Positions](../../tmp/shockstop-pro-builds.md:9)

## Scope drift

Slice 31b was going to put coverage on `/compare` and retire the weighted ranking there. Under the third principle, neither clarifies the Seven comparison. I listed them as deferred in the outcome rather than dropping them, since the roadmap still names them.

## Questions for Matt

### 1. 120 mm on the Sklar PBJ

All three PBJ frontier rows use 120 mm forks: the Fox Float 34 534/44 and two SID 120 variants. If you rule 120 mm out, the PBJ drops off the frontier unless one of its 100 or 110 mm builds enters on the recompute. Sklar lists 120 mm as its maximum. I'd keep 120 mm unless you have a riding reason against it, because ruling it out may remove a leading off-the-shelf candidate. Which is it?

<!-- Your response here. -->

Yes, 120mm forks are ruled out for the Sklar PBJ.

### 2. Where the comparison map centers

I recommend centering the comparison map on your setback estimate (BRP X about −209 mm), so the planned test position falls inside the map. The frontier would keep the measured center. If the map stays on the measured position instead, it shows a lot of rearward room you are moving away from and almost none forward of the planned test. A ride test that narrows the position would replace either choice.

<!-- Your response here. -->

Ok.

### 3. Which Seven

I've assumed "the Seven" means Custom Rev 2 with the ENVE Mountain Boost 492/52 as ordered. If you'd consider switching it to the Lithic, the comparison should include both Rev 2 builds, which doubles step 3.

<!-- Your response here. -->

Yes Rev 2. We should delete the other "Seven Custom" as it is way off...

### General feedback

This is much better—the scope is right and it stays focused on the Seven Rev 2 decision. Let's proceed with two small adjustments:

Sequence it: CLI first, Web second. Implement Steps 1 and 2 in the CLI first and show me the grouped frontier and the top off-the-shelf partners before building the interactive web view in Step 3. Seeing the actual numbers and finalists first will confirm whether we need the full interactive page or something even simpler.

Keep handling deltas alongside the map in Step 3. When comparing the Seven to a partner, show the raw handling differences (trail, BB drop, chainstay, wheelbase) right next to the fit map so I can see the full physical trade-off in one place.
