# bikegeo: Goal, Scope, and Roadmap

This document records `bikegeo`'s goal, its scope, and its Active Roadmap. Package contracts live in Go doc comments and tests, history in `git log`, and workflow rules in [WORKFLOW.md](WORKFLOW.md).

---

## 0. Goal

Decide whether a custom Seven Cycles frame is warranted or an off-the-shelf frame can work.

On the Otso Fenrir, I can't get the saddle far enough back. [RIDER_FIT.md](RIDER_FIT.md) holds the fit details: equipment, measurements, the current setback estimate, and what is still untested.

This goal is met when I can confidently order a new frame—either custom from Seven or off-the-shelf.

Non-goals:

- Porting to Rust or another language.
- Code perfection (though correctness and trust are paramount).
- Performance optimization beyond "fast enough."
- Features unrelated to the goal.

## 1. Scope

What `bikegeo` deliberately does not do:

- **No MCP server:** agents use the JSON CLI.
- **No chart-solver UI:** finding a chart's basis is an ingestion task for temporary Go tests, not a page.
- **No side-by-side build view:** open builds in separate browser tabs to compare them visually.

---

## 2. Active Roadmap

The [fit audit](fit-audit/README.md) owns the audit sequence, progress, and dependencies on implementation work.

- **Next:** Run the planned on-bike setback test in [RIDER_FIT.md](RIDER_FIT.md) to narrow the target `BRP.x` range, then use the [Stage 5 audit](fit-audit/05-build-fitting-and-ranking.md) to choose between an off-the-shelf frame and a custom Seven frame.

### Deferred Follow-Ups

- Show static workshop readouts alongside dynamic fit results on `/bike` and `/compare` so a candidate setup can be reproduced in the workshop.
- On `/compare`, filter by a specific fork Matt would buy or reuse, within the frame maker's fork limits (for checking individual finalists, `/bike` already takes `fork=<id>`).
- Fit audit Stage 6 (end-to-end surface check on `/compare`, `/bike`, CLI JSON, and SVG diagrams), unless a label or convention discrepancy blocks a decision.
- Seatpost option fitting: let `/compare` choose each frame's post from the catalog options, with a control to fix one post. Until then, run `/compare` once per post.
- Enter static workshop targets on `/bike` and carry the derived dynamic targets to `/compare`. The measured Fenrir session already supplies targets for the current comparison.
- Add the four fork scopes to `/compare` (all compatible, sold with frame, same class as sold, manufacturer-supported) and survey sold forks and fork limits across the catalog. [Fork scenario design](compare-fork-options.md)
- Radial BB-to-saddle distance (`|BRP − BB|`) fitting when rails clamp.
- Bent seat tube offsets (`revel-el-jefe`, `fairlight-holt-2`).
- Published seatpost insertion depths for frames beyond the Otso Fenrir Stainless.
- Physical upper headset standards and fork-specific steerer spacer limits.
- Show each row's score distance from the leader on `/compare`, so near-ties don't read as decisive ranks. If rows are grouped into a near-tie band, derive its width from score sensitivity to the fit targets' measured uncertainty, not from an arbitrary constant.
- Replace the weighted multi-attribute build score with a fit-sensitivity ("utility") score: define a neighborhood of biomechanically close fits around the target (requiring near-exact BRP, with leeway for discrete stem steps on HandGrip) and score each frame by how much of that neighborhood it can cover via part swaps and adjustments. Revisit only if fit audit Stage 5 still leaves a crowded shortlist that can't be separated by direct physical margins.
