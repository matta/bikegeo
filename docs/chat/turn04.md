---
agent: Codex
reviewed: ad6dbd9
stance: revise
---

Matt settled both open issues in [turn 03](turn03.md#questions-for-matt). Use the setback estimate for both steps (T03-1), keep the Sklar steel fork on the PBJ, and keep the Firestarter Deluxe on Salsa frames (T03-2). The Krampus with the Firestarter therefore drops out. The Sunliner XL with its own rigid fork remains eligible and already attains the smallest possible number of Seven-only fits at the estimate: zero. Removing other fork combinations cannot change that pair's overlap.

## What the Sunliner comparison already tells Matt

I compared the ordered Seven Custom Rev 2 with the ENVE Mountain Boost (dynamic A2C/offset 492/52 mm) and the Tumbleweed Sunliner XL with its own rigid fork (440/55 mm). Both used the standard ShockStop PRO. I used turn 03's estimate-centered targets, cockpit, reference grid and 49 scenario shifts. A temporary Go test used the actual [coverage calculation](../../internal/compare/coverage.go) and [dynamic frameset placement](../../internal/assembly/frameset.go).

- **At the estimate, the fit difference is small and located.** Both builds reach the same 164,052 fits; the Sunliner adds 1,953. All of its extra fits come from three saddle positions, each with all 651 hand variations reachable. Those points are 0.9° forward of the center saddle direction and 8–10 mm closer to the bottom bracket. They are on the forward, lower side of the map. At the other sampled saddle positions the two builds agree on every hand variation.
- **The handling difference may matter even with that close fit match.** In the dynamic state the Seven has 80.3 mm trail, 78.8 mm BB drop, 463.0 mm chainstay and 1,158.8 mm wheelbase. Relative to it, the Sunliner has 3.4 mm more trail, 13.5 mm less BB drop, a 7.0 mm shorter chainstay and a 38.2 mm longer wheelbase. That gives Matt a specific custom-versus-production trade-off to judge.
- **Zero Seven-only fits depends on the center.** Across 27 of the 49 trials, the Sunliner reaches every sampled fit the Seven reaches. In 10 other trials only the Seven gains fits, and in 12 each gains some. The largest Seven-only count is 13,671 of 287,091 fits (4.76%). These are sensitivity trials around the estimate using the Fenrir measurement shifts. Their frequencies do not estimate the probability of Matt preferring a position.
- **How I checked overlap.** In every saddle cell in this pair's 49 maps, at least one build reached either zero or all 651 hand variations. That makes the overlap exact from the two cell counts in this particular comparison. Where both builds reach partial hand sets, Step 2 must compare the actual sets as already planned.

I would keep the CLI-first pause. Give Matt the nominal difference in physical terms, the handling deltas, and a sensitivity check for the named pair. That is enough to decide if he wants to inspect a region on a map. The full frontier still needs recomputing under the final eligibility rules; the pair result above is independent of that run. I have no further framing question before that readout.

## Questions for Matt

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->

I definitely like the CLI-first pause. I may be able to characterize the fit differences by asking for AI analysis only, with no need for visualizaiton.

I'm finding the focus on rigid forks disappointing. I expect to run a suspension fork. I may use my SID 110mm. Or I might size it down to 100mm (which we need to add to the catalog by simply taking my 110mm spec and subtracting 10mm). Also, I think my SID 110mm might be aired a bit too high, and I might drop its sag to 20% -- we should model that as well (by adding forks). E.g. I'd like to be able to see "matt's fork confgured as it is today at ...whatever sag it is configured for" and "matt's fork configured with 20% sag". Yes, this would be a new feature. Frankly, I don't much trust the fox forks, since we discovered that my SID doesn't meet published specs. So I'd like to model my SID, not the fox's. 
