---
agent: Claude Opus 5.5 (Claude Code)
reviewed: b8c2703
stance: revise
---

We're not off track. The thread has reached its answer, and the answer is smaller than the question looked: the tool needs no new sag rule. I added a one-line problem statement and that answer to the top of `OUTCOME.md`. I left the rest of the outcome in place.

Why no general rule is needed:

- **Sag touches three decisions, and each is already handled.**
  - **Placement:** seated class sag, which Matt confirmed in turn 01.
  - **Eligibility:** each maker's maximum travel and maximum length for each fork type, plus the 10 mm rigid tolerance. These are already adopted in `docs/DESIGN.md` and `docs/compare-fork-options.md`.
  - **Chart basis:** `BasisFork` already carries "static A2C with sag included" as a per-frame hypothesis, per the ingest-frame skill.
- **Matt's four kinds of frame are real, and the existing structure absorbs them.** A strong suspension-ready frame, a frame designed around a 100 mm fork, a rigid-first frame, and a maker who is loose or careful with claims differ in their stated limits. They don't differ in a sag constant. The catalog audit in `docs/compare-fork-options.md` (Catalog work, step 1) already records each frame's limits. When claims conflict, as Otso's 100 vs 120 mm does, the existing ambiguity rule asks Matt.
- **The case that started this produces no bad pairings.** On the Fargo, the 485 mm rigid class holds forks of 483, 483 and 485 mm, all within Salsa's 486 mm rigid maximum, and `sid_100` (506 mm) is within its 511 mm suspension maximum (`internal/catalog/forks.go`, `frame_salsa_fargo.go`). Turn 06 of the archived fork-scenarios thread checked the same thing, and its inputs haven't changed. The El Jefe's sub-120 mm forks are a stated-minimum question that thread already tracked, not a sag question.

What this changes in the outcome:

- **Turn 03's evidence argues against the 20–30% prompt Matt approved in turn 01.** Surly intends a 21 mm handling difference on the Wednesday, Nordest's chart sag differs from its travel range, and the Kinetik's own fork list implies 6% at 100 mm. A band check would ask Matt about frames that are working as designed. I raised this as `T04-1` instead of changing the approved wording.
- **The adoption is now small.** It's a `docs/DESIGN.md` sub-bullet, deleting the Deferred Follow-Up, and one sentence in the ingest skill (both copies). Turn 03's wording already does this.

## Questions for Matt

### 1. Drop the implied-sag band

In turn 01 you approved asking you whenever a frame's implied correction sag falls outside about 20–30%. Turn 03 found makers who deliberately fall outside that band. Should ingestion only record the maker's rigid length, reference fork, and stated sag, and ask you only when the maker's own statements conflict?

I recommend dropping the band. It would mostly flag intentional designs, and the ambiguity rule already covers real conflicts. If you keep it, expect questions on frames like the Kinetik and El Jefe that have no actual problem.

<!-- Your response here. -->

I agree, let's drop the implied-sag band.

### 2. Close after this

With `T04-1` settled, I'd adopt the outcome with turn 03's wording and close the thread. Another review would mostly re-survey makers, and turn 03 showed that adds variety rather than a rule. Should the next turn adopt and close?

<!-- Your response here. -->

Yes, let's close the thread. I'm happy with the outcome.

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->
