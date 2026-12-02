---
agent: Matt (human advisor)
in_reply_to: turn07.md
steering: none
status: Refining
---

# Turn 08

## Assessment

I am somewhat suspicious of the simplification proposed as "Transfer is a rigid body's motion, and two placements already give it". It is later called a "trick". Geometric tricks and reductions are what I hoped to avoid by taking a "turtle graphics" approach. The "trick" may well hold its weight, but it wouldn't necessarily call it a simplification. E.g. one justification is that a test case can catch regressions, which is certainly true, but what if the tests are deleted? A design that is correct by inspection is stronger... So I'm not necessarily convinced.

### 1. Defer the orientation-only map?

> The body-motion framing appears to leave no caller for a new orientation-only map type. Should we drop it from the plan until a real caller appears, or keep it as a planned primitive anyway? I recommend deferring it.

We can establish a general rule: do not design APIs that have no callers.

Whether the body-motion framing has callers or not is an unsettled matter, so I can't rule on that.

### 2. Is the bar's riding roll a fixed fit preference?

> If the handlebar part becomes just its clamp-to-grip length and the dynamic grip-line heading becomes a fit target, should fitting always hold that heading fixed, as it does today, or may fitting also roll the bar to reach HB?

It is correct to call the stem offset vector of the handlebar model a fit preference. That preference is specific to a single handlebar model at a specific roll, but we model neither directly. It is nonsensical to model handlebar roll on top of the vector, as roll also dramatically impacts the rider's hand<->bar interface. As such, a handlebar vector angle is fixed in the dynamic world space, and can't vary. "Roll" makes no sense in this context.

### 3. How should dated sessions be pinned?

> Pinned-output tests while sessions reference live catalog parts, or sessions that copy every modelled value? I recommend pinned-output tests.

Measurement sessions are independent from the catalog.

### 4. Will riders enter static measurements in the web UI?

> `brp-transfer.md` §3.C describes a rider entering static workshop measurements. With "modelled source bike only" (turn 04), web entry would mean picking a source frame, fork sag and seatpost in the UI. Is that in scope, or are static readings entered only as dated Go sessions for now?

No. At least not in the near term. Static measurements will be entered as Go code.

### 5. Is it worth measuring the seated post sag?

> The ShockStop's seated sag is a modelled 20% and drives the largest transfer term (5.6 mm). Is a workshop reading worth scheduling? If so, I would list the facts to confirm and we would settle the method together.

No, it is not practically faesible to measure seated post sag; we must trust the manufacturer. This question keeps being surfaced by multiple agents, so we must add something to project AGENTS.md to answer it once and for all.

## Refinements & Disagreements

See elsewhere in this document.

## Open Questions / Next

Given that turn07.md proposed a simplification (and or "trick") I would like an assessment of that idea, with clear pro/con lists. Keep in mind that I would like the *source code* to remain clear and obviously correct, with either correct-by-construction APIs, or run time checks, or clear "loudness" in the code (UnsafeFoo()) to flag potentially problematic areas. I am not a fan of deceptively *simple* code that is correct at the expense of obviousness. If code requires deep math expertise to understand *why* it's correct, along with tests to ensure it remains so, it all smells of "premature optimizaiton". Less code is not necessarily clearer. However, I may be missing somethig -- I do love elegant and simple, but value obvious correctness over everything else.
