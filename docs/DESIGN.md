# bikegeo: Goal, Scope, and Roadmap

This document records `bikegeo`'s goal, its scope, and its Active Roadmap. Package contracts live in Go doc comments and tests, and history lives in `git log`.

---

## 0. Goal

Build a small, durable bicycle fit and geometry workbench and CLI in Go—combining a preference-free physical solver, biomechanical fit targets, workshop metrology (`cmd/geosolve`), strict declarative TOML data and scenarios, a unified localhost workbench, and independent verification oracles—while preserving geometric and physical correctness and favoring simplicity over generality or extra features.

Exploring other languages or general-purpose APIs is out of scope.

The original purchase-decision goal (*decide whether a custom Seven Cycles frame is warranted or an off-the-shelf frame can work*) is **on hiatus** while Matt's fit settles; see [FRAME_DECISION.md](FRAME_DECISION.md#7-pause-investigation-while-settling-fit) for the parked shortlist and re-entry point. [RIDER_FIT.md](RIDER_FIT.md) continues to hold the established fit facts and measurements.

For a refactor or port, use the existing tests as a reference and reproduce established results within their stated tolerances. For a correction to the physical model, identify the measurement, published dimension, or independently derived invariant that explains the changed result, and update the affected tests.

## 1. Scope

What `bikegeo` deliberately does not do:

- **No MCP server:** agents read/edit TOML scenario files and run the `bikegeo` CLI.
- **No chart-solver UI:** finding a chart's basis is an ingestion task for temporary tests, not a page.
- **No side-by-side build or scenario view:** open builds or scenarios in separate browser tabs to compare them visually.
- **No `marimo` or external frontend protocol:** interactive visual exploration uses the in-process localhost HTMX workbench (`bikegeo serve`), with the CLI's JSON reports as the one-way escape hatch for notebooks.
- **JSON and SVG are the CLI's only outputs:** no Markdown digest, CSV, or JSONL—each would add another renderer to keep in step, Markdown summaries would put ranking judgment in a formatter, and CSV would require a flattening contract for status-tagged rows. Agents write their own plain-English summaries from the JSON, and `bikegeo serve` is the human-readable view.
- **Side view only, catalog parts only:** every calculation and diagram is two-dimensional in the bicycle's plane of symmetry, and every part in a build or result row is a catalog item (commercial product or generic stand-in).
- **No in-app editing or saving of scenario files:** saved scenarios are authored and edited as TOML files on disk or by agents; stateless `GET`-form what-if overrides in the browser workbench are in scope, and exploratory UI tweaks never overwrite persisted files.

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
    - **One fit.** A fit passes when its BRP is reached exactly and some stem and spacer stack puts the grip inside the oval around that fit's coupled HandGrip target. The cockpit choices stay the catalog stems, with 1 mm spacer steps to match real spacers. Several passing combinations earn no extra credit: Matt rides one build. If how far inside the oval a fit lands ever matters, measure that depth, not a count of combinations.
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

- **`v2` engineering:**
  - Browser-edited scenarios, URL-encoded deltas from persisted scenarios, and in-app persistence (scenarios stay read-only `v2/data/scenarios/*.toml` files edited on disk).
  - Frame flip chips and fork travel spacers: keep distinct chip positions as separate frame entries (such as `otso-fenrir-stainless-rear`) until a second multi-chip frame enters the catalog.
  - Eccentric-BB chart normalization and `chart_basis` metadata: keep `chart_basis` out of `frames.toml` until an eccentric-BB frame enters `frames.toml` or `bikegeo check` adds chart-consistency verification, so unused basis hypotheses cannot leak into `assumed_inputs`.
  - 49-scenario uncertainty coverage and statewise dominance: port `v1`'s uncertainty-box statewise dominance into `analysis` as an analysis mode after single-target scenario solving settles in the workbench.
  - Parametric frame optimization: looping Layer 3 over Layer 1 parameters (such as sweeping seat tube angle on a custom frame sketch) waits until `Scenario` comparison is in daily use.
  - Expanded mechanical standards: bottom-bracket shell standards, axle spacing, brake mounts, tire clearance, steerer cut limits, and seatpost shims remain out of scope until catalog breadth requires them.
- **Engineering (`v1` legacy):**
  - Fit audit Stage 6 (end-to-end surface check on `/compare`, `/bike`, CLI JSON, and SVG diagrams).
  - Radial BB-to-saddle distance (`|BRP − BB|`) fitting when rails clamp.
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
- **Query documents (known gaps after phase 5a):**
  - **Unchosen defaults in code:** `limit.rows_per_frame` and `limit.rows` default to 1 and 0, and coverage's `scenarios` and `order` default to `nominal` and `coverage`. None of them is on [QUERY_DOCUMENTS_DESIGN.md](QUERY_DOCUMENTS_DESIGN.md)'s list of fields that may be unset. Decide whether each becomes required, carried by the starting queries, or joins that list.
  - **Coverage `bike_query`:** it takes its stem and spacers from `data/start_bike.toml`, because coverage varies neither.
  - **Lost sag after a fork switch:** a sag for a fork the `/bike` query doesn't evaluate stays in the URL but has no form input. The next submit drops it, so switching back to that fork fails with "sag required". A hidden input for each unevaluated sag would keep it.
  - **Browser validation:** `/bike` inputs keep `min`/`max` and the form has no `novalidate`. A typed out-of-range value that survives a switch may then block every submit in a browser until it is fixed. goquery tests can't observe this, so it is unconfirmed.
  - **Unknown section errors:** `limit.rows=5` on `/bike` reports only `limit: unknown key`, without the full key or its raw text.
  - **Blank file strings:** a query file with `order = ""` or `scenarios = ""` fails to resolve, while the dotted `order=` reads as unset. An empty `fork = []` or `[settings.sag_pct]` decodes as nil, not an empty value.
  - **Round-trip coverage:** bike's pinned queries round-trip only struct → dotted → struct, not through a TOML file. The frame-decision queries built from computed floats (`stockPostSaddleBackBRP`, `frameSizeCoverage`, `fenrirRear.place`) are in no round-trip list. Probes showed all of them hold.
  - **Hand-written paths in `internal/web`:** about 35 dotted path literals and the `settings.sag_pct.` prefix repeat field paths that `internal/query` holds as unexported constants. Exporting them would make a renamed field fail to compile.
  - **`BikeSettings`:** it repeats `GripOval` and `SagPct` instead of embedding the shared `Settings` section.
  - **Float formatting:** `query.FormatFloat` duplicates the zero handling in `internal/document`'s scalar formatter.
  - **Prose duplicates:** README states the per-fork sag values that `data/start_compare.toml` holds. `docs/FRAME_DECISION.md` cites stale `filter.fork` values such as `sid_d1_110_sag15`.
  - **`make deadcode`:** it fails both with and without `-test`, as it did before phase 5a. The `querytest` helpers are non-test code, so the pass without `-test` lists them. Both passes also list `web.isFiniteFloat` and several `survey` helpers.
