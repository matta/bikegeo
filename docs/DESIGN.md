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

### Milestone 6: Static/Dynamic Model & Rider Fit Updates

- **Next:** Show static workshop readouts alongside dynamic fit results so Matt can reproduce a candidate setup.
- On `/compare`, check a finalist with the exact fork Matt would buy or reuse, within the frame maker's fork limits.

### Deferred Follow-Ups

- Seatpost option fitting: let `/compare` choose each frame's post from the catalog options, with a control to fix one post. Until then, run `/compare` once per post.
- Enter static workshop targets on `/bike` and carry the derived dynamic targets to `/compare`. The measured Fenrir session already supplies targets for the current comparison.
- Add the four fork scopes to `/compare` (all compatible, sold with frame, same class as sold, manufacturer-supported) and survey sold forks and fork limits across the catalog. [Fork scenario design](compare-fork-options.md)
- Radial BB-to-saddle distance (`|BRP − BB|`) fitting when rails clamp.
- Bent seat tube offsets (`revel-el-jefe`, `fairlight-holt-2`).
- Published seatpost insertion depths for frames beyond the Otso Fenrir Stainless.
- Physical upper headset standards and fork-specific steerer spacer limits.
- Additional saddle models (Berthoud Aspin Open, Selle Italia SLR Boost) with sit-bone transfer.
- Optimize compare performance only if a real frame comparison is too slow to use.
- Fuzz and property tests beyond `pose`, one slice per package: `bounds` (range intersection, slide-joint binding), `assembly` (finite placements, static/dynamic round-trips, clamped lengths unchanged between states), and `scoring` (scores within 0–100, zero miss when the target is reachable).
- Compare one frame: rank all its sizes and eligible forks together on `/compare`, linked from `/bike`.
- Show each row's score distance from the leader on `/compare`, so near-ties don't read as decisive ranks. If rows are grouped into a near-tie band, derive its width from score sensitivity to the fit targets' measured uncertainty, not from an arbitrary constant.
