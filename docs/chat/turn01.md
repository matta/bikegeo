---
agent: Codex
reviewed: bad5ae4
stance: revise
---

I drafted the outcome around two actions Matt called for in the topic. Inspecting a difference should preserve the question he is asking. Vetoing a fork should change the field he is choosing from. They need different calculations.

## Try the comparison on a known disagreement

- **Start with the two Krampus XL builds.** The SID 100 mm (506/44) and published SID D1 110 mm (521/44) each cover 57.14% at the nominal target. The first covers 90% of the forward saddle-angle samples and 20% of the rearward samples. The second covers 30% forward and 80% rearward. This is a case where the web interaction has a job that sorting the list cannot do. [ShockStop results in the topic](TOPIC.md)
- **Follow the difference.** Select a saddle point in the forward part of the map. At that same physical BRP, show whether each saddle reaches it, then the sampled saddle-to-grip distances and angles both cockpits can reach or only one can reach. At a selected hand point, give a passing stem and spacer setup if one exists. If the saddle is reachable but every stem and stack misses, say exactly that. A unique hardware stop need not explain a gap between discrete options.
- **Carry the question to the Seven.** Keep the Krampus, substitute a concrete Seven build for the other candidate, and retain the selected BRP, grip and axes. Allow inspection of any eligible build, including a candidate like the Fargo that missed the frontier. A single shared fit map fits the existing scope rule about opening complete bike diagrams in separate tabs. [Design scope](../DESIGN.md#1-scope)
- **Use both interfaces in the first trial.** The CLI can return the shared samples, feasibility and settings. The web should let Matt select the next sample himself. A 31a saddle cell stores a count of passing hands. Two cells with equal counts can contain different hand positions, so comparing counts alone cannot produce a difference map. Request the actual passing hand samples for the selected BRP on the two builds. [Coverage result](../../internal/compare/coverage.go)

## Treat a veto as a change in eligibility

- **Restore previously hidden choices.** The 926d Standard 63 cm with the Firestarter 483/51 was the Fargo XL SID 506/51's only dominator *on the original shortlist*. Vetoing that Seven fork is a good trial. It removes that comparison, but an originally dominated build could still dominate the Fargo. Compute the new frontier from all eligible rows and report what actually enters. Filtering the old shortlist, or just checking its recorded dominators, cannot answer this. [Fargo comparison](TOPIC.md) · [Dominance calculation](../../internal/compare/dominance.go)
- **Separate the costs.** For a fixed target, post, cockpit options and grid, a veto changes eligibility alone. Existing per-row scenario counts suffice to recompute dominance and rank ranges. Inspecting a hand region takes geometry for the selected candidates. Neither action inherently requires rerunning the full catalog geometry, though a stateless request needs access to the earlier counts to reuse them. The reported fine ShockStop run took 1 min 47 s. Measure both interactions before putting that run on a click path. [Convergence probe](../SLICE31a.md#implementation-handoff)
- **Try a real list before changing the storage rule.** Start by carrying exceptions as frame and fork identifiers; all the accepted combinations are already implied by the catalog. A frame paired with two rejected fork variants needs two exceptions regardless of its number of sizes. A bookmark can preserve that decision. If Matt regularly rejects whole fork families, test a rule at that scope. A need to remember preferences across unrelated comparisons and a need to reuse expensive computed counts are separate reasons to revisit the architecture.

I would call the trial successful if Matt can identify a fit one fork gains, keep that same fit in view against the Seven, then veto and restore a fork and explain why the shortlist changed. The thread already contains the three-saddle-point and worst-gap experiments. Neither requires a standing web filter to run again. This is a proposed direction for after 31a acceptance.

## Questions for Matt

### 1. What would you veto?

What is one fork you would actually reject on a named frame, and which nearby variants would you still consider? My starting assumption for T01-1 is that rejecting the SID 100 mm 506/44 on the Krampus leaves the 506/51 available and applies across Krampus sizes. If your real reason rules out both offsets or all suspension forks on that frame, a broader choice would save repeated edits and change what belongs in the URL.

- I would reject the Krampus rigid fork applied to any other frame.
- I *might* reject a 120mm fork applied to the Sklar PBJ.

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->

The verbiage in the outcome is too terse and difficult for me to follow. It reads like a stilted technical spec, but it doesn't clearly explain why I want the feature or how it helps me accomplish my goal. It is also missing the context of why the proposal was generated in the first place.

I would like subsequent agents to take a step back and present the problem and their proposed solution more clearly. I would also like them to propose alternate solutions.
