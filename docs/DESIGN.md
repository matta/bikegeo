# bikegeo: Goal, Scope, and Roadmap

This document records `bikegeo`'s goal, its scope, and its Active Roadmap. Package contracts live in Go doc comments and tests, and history lives in `git log`.

---

## 0. Goal

Explore how to express and compute answers to bicycle fit and geometry questions. The maintainer chooses what to explore, to learn which ideas are easy to conceptualize, implement, use, and describe.

Whatever is explored, these hold:

- **A solver without preferences.** The physical model computes facts and never chooses. Whoever asks the question states every preference, such as a tolerance or a sort order.
- **Correct answers.** The geometry and physics must be right. A wrong figure, or a result that is silently missing, is the worst kind of defect.
- **Independent checks.** Code that shares nothing with the solver tests its answers.

The near term goals are:

- **A general query language.** Ask for bike setups the way SQL asks for rows: filter, sort, group, and limit by any part or figure, with no preference hidden in the code. Learn whether an agent can write a correct query from the CLI help alone.
- **A thin web app.** Try the query language in a browser before the language is finished. Learn which of its planned features matter, and which questions are awkward to ask. Provide a convenient way to visually inspect the program's SVG output.
- **More independent checks.** Recompute a bike's positions with an outside library, and test that physical laws hold. Learn whether any answer is wrong in a way that the existing tests miss.

Still on the horizon:

- **A workbench.** One local web app, grown from the thin one, that answers the common questions without typing a query: choose parts, try changes, and see the diagram, the fit, and the room left to adjust.
- **Saved scenarios.** Keep the queries worth asking again as strict TOML files, which the CLI runs and the workbench opens.
- **From the workshop and back.** Turn measurements of a real bike into fit targets for the rider's saddle and hands (`cmd/geosolve` does this for one bike), and report a chosen setup as measurements to set it up by.

The original purchase-decision goal (*decide whether a custom Seven Cycles frame is warranted or an off-the-shelf frame can work*) is **on hiatus** while Matt's fit settles; see [FRAME_DECISION.md](FRAME_DECISION.md#7-pause-investigation-while-settling-fit) for the parked shortlist and re-entry point. [RIDER_FIT.md](RIDER_FIT.md) continues to hold the established fit facts and measurements.

For a refactor or port, use the existing tests as a reference and reproduce established results within their stated tolerances. For a correction to the physical model, identify the measurement, published dimension, or independently derived invariant that explains the changed result, and update the affected tests.

## 1. Scope

What `bikegeo` deliberately does not do:

- **No MCP server:** agents read/edit TOML scenario files and run the `bikegeo` CLI.
- **No chart-solver UI:** finding a chart's basis is an ingestion task for temporary tests, not a page.
- **No side-by-side setup or scenario view:** open setups or scenarios in separate browser tabs to compare them visually.
- **No `marimo` and no public API:** the browser UI is a React app over the localhost JSON and SVG API of `bikegeo serve`, as [WEB_API_DESIGN.md](WEB_API_DESIGN.md) describes. That API serves only this app, and the CLI's JSON reports remain the one-way escape hatch for notebooks.
- **JSON and SVG are the CLI's only outputs:** no Markdown digest, CSV, or JSONL—each would add another renderer to keep in step, Markdown summaries would put ranking judgment in a formatter, and CSV would require a flattening contract for status-tagged rows. Agents write their own plain-English summaries from the JSON, and the browser workbench is the human-readable view.
- **No 3D geometry:** every calculation and diagram is a side view, in the bicycle's plane of symmetry.
- **No partly specified parts:** every part in a setup or result row has all of its dimensions determined—as a catalog item (commercial product or generic stand-in), stated in full by the query, or copied from a catalog item with specific dimensions replaced—never with missing dimensions left unset or guessed.
- **No in-app editing or saving of scenario files:** saved scenarios are authored and edited as TOML files on disk or by agents; what-if overrides in the browser workbench, kept only in the page's URL, are in scope, and exploratory UI tweaks never overwrite persisted files.

---

## 2. Active Roadmap

No engineering slice is selected.

### Parked purchase work

- **Comparison and setback test.** The comparison tooling below was built to show what fit freedom the custom Seven Rev 2 buys over an off-the-shelf build, and what it gives up. The planned setback test belongs to the same purchase investigation.
  - **Why.** The frame is bought once, for about $5,500 if custom, and must fit a rider whose preferred position is not yet known exactly. The current tool can't say whether a frame leaves room for that.
    - The target is uncertain. Matt's measured BRP.x is −216 mm, his estimate is about −209 mm, and the planned test rides about −204 mm. He has already changed his fit twice: the Drop Best, then an 80 mm to 110 mm stem. A frame that hits one point exactly can still fail the position he settles on.
    - Gates can't see that uncertainty. `fits_all` tests one target with a ±10 mm fore-aft BRP tolerance, about as wide as the whole uncertain range. A frame can pass while its saddle sits at a rail stop. The Stage 5 audit proved that neither the score nor the ranking reads rail or insertion margin, and found leaders with 2.4 mm of rail left, fits exactly on the X gate, and the El Jefe's rail at its stop in every nominal fit.
    - The order inside `fits_all` is a weighted total of assumed preference curves (stem length, spacers, rail offset, trail, BB drop, RC/WB ratio) that nothing has validated. The Stage 5 leaders differ by under half a point, and on four of the five posts the leader changes within the target's 1σ box.
    - The answer already moves with the target. In the Stage 5 sweep toward Matt's estimate, the stock-post leader changes from the Krampus to the Sklar and the number of fitting frames goes from 13 to 16. A single-target ranking is fragile exactly where the decision is.
    - Saddle and hand room can't be judged separately. Moving the saddle moves the hand target with it (T5), so spare rail travel is useless if no stem follows. Coverage tests whole fits.
    - The Fenrir's own problem is a coverage failure. It reaches the stock post's positions and the Drop Best's, but not the range between them, around Matt's estimate. Coverage measures that kind of gap directly for every candidate.
    - It is cheap. It repeats the solver the Stage 4 audit proved correct over a grid of targets, and needs no new physics.
    - The setback test alone can't settle it. It narrows the target, but it reaches only half of Matt's estimate, and his fit will keep drifting.
  - **Setback test.** Ride the planned on-bike setback test in [RIDER_FIT.md](RIDER_FIT.md) to narrow the target `BRP.x` range.
  - **Fit coverage (built in `internal/compare`).** Per-frame fit coverage and statewise dominance:
    - **Neighborhood.** A set of biomechanically related fits around the target:
      - Saddle: BRP angle about BB ±1°, at BB-to-BRP distance ±10 mm.
      - Hands: BRP-to-HandGrip distance ±10 mm, at angle −1° to +2°.
      - Hand angle is the BRP-to-HandGrip direction above horizontal, so positive is higher hands. The range leans toward stack on purpose.
      - These ranges are starting values and easy to change.
    - **One fit.** A fit passes when its BRP is reached exactly and some stem and spacer stack puts the grip inside the oval around that fit's coupled HandGrip target. The cockpit choices stay the catalog stems, with 1 mm spacer steps to match real spacers. Several passing combinations earn no extra credit: Matt rides one setup. If how far inside the oval a fit lands ever matters, measure that depth, not a count of combinations.
    - **A frame's coverage.** Which sampled fits it realizes and where in the neighborhood they lie. The fits are sampled on an even grid and count equally, with no weights. Sampling matters most for the hands. The saddle's reachable BRPs form a parallelogram (rail range by insertion range) with no holes, but stems come in steps, so the hand positions a frame reaches are separate patches with possible gaps between them.
    - **Ranking.** The target is uncertain, so frames are compared across scenarios, not at one target. Each scenario moves the neighborhood's center to a point in the target's uncertainty box, the same trials as the Stage 5 target shifts, and every frame faces the same scenarios. Frame A beats frame B when A's coverage is at least B's in every scenario and greater in at least one; if B wins any scenario, neither beats the other. This is statewise dominance from decision theory, with scenarios as the states; the shortlist below is the non-dominated (Pareto) set. The slice plan, code and docs use these names so a reader can look the method up. "Beats" chains correctly (A beats B and B beats C means A beats C), so no threshold or near-tie band is needed. The shortlist is the frames no other frame beats: each could be best, depending on where the target really is. The comparison tooling below reports each build's saddle range and handling to inform the choice among them. The other frames follow, sorted by coverage at the nominal target, each with the frames that beat it. Each build's fewest and most fits across the scenarios show how much its coverage swings inside the box.
    - **Display.** Superseded by the comparison tooling below: a CLI readout replaces the saddle maps and coarse words on `/compare`, which move to Deferred Follow-Ups.
    - **Grid and scenarios.** Settled: 0.1° angles and 1 mm distances (the reference grid), evaluated across exact X/Y shifts of the target's uncertainty box via precomputed frameset reach.
  - **Comparison tooling.** `bikegeo coverage` lets an agent compare any build with any other from the CLI, without writing code. It replaces Slice 31b's `/compare` wiring.
    - **Why.** Comparing the Seven with off-the-shelf builds took a temporary Go test each time. Each one rebuilt the same setup, worked around missing catalog facts, and inferred results the coverage output didn't carry.
    - **`bikegeo coverage [query]`.** Indented JSON with the same query and exit-code conventions as `bikegeo compare`, at the reference grid.
      - **Built.** The command takes `build.seatpost`, the targets, `limit.rows`, `limit.rows_per_frame`, a repeatable `filter.fork` filter, an optional anchor build, repeatable `landmarks.brp_angle_delta_deg` landmarks, an `order` key and a `scenarios` key. The result reports `target` (`brp_height_mm` and `brp_angle_deg`). The anchor is reported in full in its own `anchor` object and appears in `builds` only when the filter selects it. Each build reports frame, size, its fork as placed (travel, sag, rigid, dynamic axle-to-crown and offset), its handling (dynamic trail, leveled BB drop, rear center and wheelbase), its `brp_reach` (angle range and `hands_short` stretches, or `brp_height_miss_mm`), its `landmarks`, its fit count and its `bike_query`. With an anchor, each build also reports its anchor-only, build-only and shared fits and its handling minus the anchor's. With `scenarios=uncertainty`, each build also reports its frontier status and its fewest and most fits across the 49 targets, and the anchor its fit range. Spacers step by 1 mm, as "One fit" above specifies, in coverage and in `bikegeo bike`, `/bike` and `/compare`.
      - **Inputs.** The compare query's `build.seatpost` and targets. An optional anchor build (`anchor.frame`, `anchor.size`, `anchor.fork`), a reference: it adds the overlap numbers and never adds, removes or reorders a build. A repeatable `filter.fork` filter in the vocabulary of [compare-fork-options.md](compare-fork-options.md#query-and-results). Repeatable `landmarks.brp_angle_delta_deg` landmarks at the target BRP height, with the hands moving with the saddle. `scenarios=nominal` (default) or `uncertainty`. `limit.rows` and `limit.rows_per_frame` caps, keeping everything by default.
      - **Per build.** The fork as placed: travel, sag, dynamic axle-to-crown and offset. `brp_reach` at the target BRP height, computed from the post's exact limits (angle range and where hands fall short, or BRP height miss), and whether each landmark is reachable and how many hand positions pass there. The fits only the anchor reaches, only this build reaches, and both reach, from the actual passing fits. Dynamic trail, leveled BB drop, rear center and wheelbase, with differences from the anchor. A `bike_query` that rebuilds the build in `bikegeo bike`.
      - **Frontier.** `scenarios=uncertainty` covers the 49 shifts of Matt's recorded measurement uncertainty around the target. Each build also reports whether it is on the frontier, which frontier builds beat it, and the fewest and most fits it reaches across the 49 shifts, over exactly the builds the query selects. Frontier builds come first under `order=coverage`, and the caps never cut them.
      - **Order.** `order=coverage` (default) puts most fits first. `order=anchor_overlap` puts most fits shared with the anchor first, which is also fewest anchor-only fits first, and needs an anchor. Rigid builds stay as reference lines, marked rigid.
      - **Tests.** Shared plus build-only fits equal the build's fit count, and shared plus anchor-only fits equal the anchor's. The frontier matches `CompareCoverage`'s shortlist for the same builds.
    - **Provenance.** The design and its evidence are in the archived chat thread (see `git log -- docs/chat`).

### Deferred Follow-Ups

- **Query engine:**
  - Conditions across several setups, such as "sizes that reach the fit with both a rigid fork and the SID at 110 mm", a gate the frame decision needed. A new key beside `filter` would reuse the same conditions and keep or drop whole groups of rows. It comes before arithmetic. [Synthesis](query-clauses-review/pass-11-final-synthesis.md)
  - Arithmetic, then functions, in filter conditions and order keys, such as `rear_center_mm >= 0.38 * wheelbase_mm` or "closest to 100 mm of trail". The trigger is a real question that neither sorting nor a sensible named column answers. Phase 6a's parser is built to accept them without changing what an existing query means. [Synthesis](query-clauses-review/pass-11-final-synthesis.md)
  - Ranking setups on two figures at once, such as rail room and `grip_miss_ratio`. Order keys apply one after another, so the first decides everything it doesn't tie. Coverage's dominance check already does this for framesets. The trigger is a real question that no order answers.
  - Skipping work a query can't observe, such as height-out-of-range cockpits under an outcome filter that excludes them. Each figure would declare the slots, settings, and targets it depends on, and the code that enumerates setups would skip by those declarations, keeping them out of the general `internal/clause`. Once HandGrip comes from per-stem lines it saves at most about 0.11 s on the starting query, so it waits until a query needs it. [Review](query-clauses-review/pass-8-expand-proposal.md)
  - Showing the bike as its chart draws it, with a saddle fit and cockpit list on it: a catalog lookup returns a frame size's charted frame (published chainstay), basis fork, and basis cup as query-defined parts, and an ordinary query uses them. It needs frame definitions, a fork definition with no steerer standard, and a cup definition allowing a bare head tube. Phase 6a dropped `/bike`'s fit on the basis fork, which was unused. [Review](query-clauses-review/pass-10-defined-parts-cost.md)
  - Query-defined parts for the slots phase 6a doesn't cover (stem, handlebar, saddle, seatpost, wheel, upper headset, then frame), each when a feature needs it, through phase 6a's mechanism.
- **`v2` engineering:**
  - Browser-edited scenarios, URL-encoded deltas from persisted scenarios, and in-app persistence (scenarios stay read-only `v2/data/scenarios/*.toml` files edited on disk).
  - Frame flip chips and fork travel spacers: keep distinct chip positions as separate frame entries (such as `otso-fenrir-stainless-rear`) until a second multi-chip frame enters the catalog.
  - Eccentric-BB chart normalization and `chart_basis` metadata: keep `chart_basis` out of `frames.toml` until an eccentric-BB frame enters `frames.toml` or a test needs it to check frames against their charts, so unused basis hypotheses cannot leak into `assumed_inputs`.
  - 49-scenario uncertainty coverage and statewise dominance: port `v1`'s uncertainty-box statewise dominance into `analysis` as an analysis mode after single-target scenario solving settles in the workbench.
  - Parametric frame optimization: looping Layer 3 over Layer 1 parameters (such as sweeping seat tube angle on a custom frame sketch) waits until `Scenario` comparison is in daily use.
  - Expanded mechanical standards: bottom-bracket shell standards, axle spacing, brake mounts, tire clearance, steerer cut limits, and seatpost shims remain out of scope until catalog breadth requires them.
- **Engineering (`v1` legacy):**
  - Fit audit Stage 6 (end-to-end surface check on `/compare`, `/bike`, CLI JSON, and SVG diagrams).
  - Polar target entry: entering a BRP target as BRP height and angle beside X/Y, for switching between the two forms in the workbench. It needs a mode field so the two forms can never be submitted to disagree. Readouts may already show both.
  - Bent seat tube offsets (`revel-el-jefe`, `fairlight-holt-2`).
  - Physical upper headset standards and fork-specific steerer spacer limits.
- **Parked with the purchase work:**
  - Coverage on `/compare` (Slice 31b's original scope): saddle maps and coarse-word summaries. Also a web view of two builds' fit maps, if the CLI readout leaves a question only a picture answers.
  - Show static workshop readouts alongside dynamic fit results on `/bike` and `/compare` so a candidate setup can be reproduced in the workshop.
  - On `/compare`, filter by a specific fork Matt would buy or reuse, within the frame maker's fork limits (for checking individual finalists, `/bike` already takes `build.fork=<id>`).
  - Seatpost option fitting: let `/compare` choose each frame's post from the catalog options, with a control to fix one post. Until then, run `/compare` once per post.
  - Enter static workshop targets on `/bike` and carry the derived dynamic targets to `/compare`. The measured Fenrir session already supplies targets for the current comparison.
  - Add the four fork scopes to `/compare` (all compatible, sold with frame, same class as sold, manufacturer-supported) and survey sold forks and fork limits across the catalog. [Fork scenario design](compare-fork-options.md)
  - Published seatpost insertion depths for frames beyond the Otso Fenrir Stainless.
