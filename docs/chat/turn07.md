---
agent: Gemini 4 Neon (Medium)
reviewed: d170d7a
stance: revise
---

I revised Step 2 of [OUTCOME.md](OUTCOME.md) into a concrete specification for `bikegeo coverage [query]`, closing `T06-1` after Matt chose a CLI command conditional on a clear, stable spec. I replaced `T06-2` with `T07-1` only to confirm whether his `"Yes."` agreed with turn 06's recommendation to leave the 49-scenario frontier out or answered the heading ("Keep the frontier"). This turn runs no new geometry analysis.

## CLI spec: `bikegeo coverage [query]`

The command follows the same URL-query and indented-JSON pattern as `bikegeo compare` and `bikegeo bike` ([main.go](../../cmd/bikegeo/main.go#L23-L27)), with exit codes `0` (ok), `2` (invalid query or input), and `1` (internal or I/O error). Every query key and JSON field maps directly to a workaround recorded in [turn 06](turn06.md#how-turn-05-produced-its-numbers), leaving out anything this decision does not need.

- **Query keys (all nouns, single-value except `fork` and `mark_brp_x`):**
  - **`post`, `brp_x`, `brp_y`, `grip_x`, `grip_y`:** shared with `bikegeo compare` ([query/compare.go](../../internal/query/compare.go#L55-L60)), with the same catalog defaults.
  - **`anchor_frame`, `anchor_size`, `anchor_fork`:** optional anchor build. All three must appear together (or none) and resolve to one concrete catalog build. Keeping the anchor as a query input avoids hardcoding Matt's Seven in `internal/query` and lets the same command compare any two builds.
  - **`fork` (repeatable):** restricts candidate forks without deleting published Fox or RockShox entries from the catalog. Accepts a fork model ID, a concrete variant ID, or the keyword `rigid` (all compatible rigid forks). Omitting `fork` evaluates every compatible fork; the anchor build is always evaluated regardless of `fork`.
  - **`mark_brp_x` (repeatable):** dynamic BRP X coordinates (mm from BB, at target `brp_y`, with coupled `HandGrip` shifted by the same ΔX) to test exact saddle reachability and passing-hand count at named landmarks—such as measured (`−216.3`), estimated (`−208.9`), and planned-test (`−203.9`)—without hardcoding December's sweep in Go.
  - **`top_per_frame`, `top`:** optional non-negative caps, both defaulting to `0` (keep all), because comparing fork variants on the same frame is central to this readout.
- **Example invocation for the Seven comparison:**
  - `bikegeo coverage 'post=redshift_shockstop_pro&brp_x=-208.9&brp_y=722.4&grip_x=461.2&grip_y=743.0&anchor_frame=seven-custom-rev2&anchor_size=Custom&anchor_fork=sid_d1_100_fenrir-20&fork=sid_d1_100_fenrir&fork=sid_d1_110_fenrir&fork=rigid&mark_brp_x=-216.3&mark_brp_x=-208.9&mark_brp_x=-203.9'`
- **JSON output:**
  - **Top level:** `post_id`, `target` (`brp`, `grip`), `fit_total`, `hand_total`, `marks` (echoed `mark_brp_x` values, omitted when none), `anchor` (the anchor's build entry, omitted when unanchored), and `builds`.
  - **Identity and dynamic fork readout (per Stage 6):** `frame_id`, `size`, `fork_id`, `rigid`, `travel_mm`, `sag_pct`, `dynamic_a2c_mm`, `fork_rake_mm`. Every A2C comes from the placed dynamic frameset (`EffectiveA2cMm`), never full-extension static A2C ([fit-audit README](../fit-audit/README.md#immediate-fix-report-dynamic-fork-a2c)).
  - **Exact continuous saddle range at target `brp_y`:** `saddle_x_min_mm`, `saddle_x_max_mm` (null if `brp_y` is unreachable), `saddle_fwd_mm` (`max − target`), and `saddle_rear_mm` (`target − min`), intersected directly from `RearCockpitDoF.Planar2DoF()`'s BRP parallelogram rather than inferred from grid columns. Plus `marks` (`brp_x_mm`, `saddle_reachable`, `passing_hands`, `hand_total`) when `mark_brp_x` is set.
  - **Coverage and hand-limit summary:** `passed`, `reachable_saddle_cells`, `full_hand_cells`, `min_passing_hands` (lowest passing-hand count across reachable saddle cells), and `directions` (existing `DirectionalCoverage`). That tells an agent at a glance whether cockpit hardware limits any part of the saddle window, and in which direction, without dumping a 441-cell matrix per build.
  - **Exact fit-set difference vs. anchor** (omitted when unanchored): `both`, `anchor_only`, `build_only`, computed over the actual passing `(saddle, hand)` fits rather than bounded from cell counts.
  - **Dynamic handling:** `trail_mm`, `bb_drop_mm`, `chainstay_mm`, `wheelbase_mm`, plus `handling_delta` (build minus anchor) when anchored. Chainstay comes from the frame's installed dimensions (`Frame.InstalledDims`).
- **Sorting and fixed grid:**
  - Sorted by ascending `anchor_only`, then descending `build_only`, then `frame_id`, `size`, `fork_id` (or descending `passed` when unanchored).
  - Fixed at the `0.1°`, `1 mm` reference grid (`287,091` fits), nominal scenario only; no grid-step flags.

## Implementation notes for slice planning

- **Per-variant sag in `internal/catalog` (Step 1):** Adding an optional `SeatedSagPct float64` on `catalog.ForkVariant` (`0` = travel class default) and carrying `SagPct` on `compare.Fork` removes turn 06's sag workaround cleanly without changing `parts.ForkTravel` ([forks.go](../../internal/catalog/forks.go#L16-L22), [compare.go](../../internal/compare/compare.go#L139)). Note one edge case for slice planning: `Fork.VariantID` currently formats `<id>-<a2c>x<rake>`, which would collide if two variants of one fork share `514.5/44` and differ only in sag (`14.5%` vs. `20%`); either give each sag its own fork entry or include sag in `VariantID` when `SeatedSagPct != 0`.
- **Slice split:** Step 1 (catalog rulings, deleting `seven-custom`, Matt's 100 mm SID and per-variant sag) and Step 2 (`internal/compare` exact diff + continuous saddle X range + `bikegeo coverage` CLI) divide cleanly into two slices after Slice 31a acceptance and the Stage 6 dynamic fork A2C fix.

## Questions for Matt

### 1. Confirm leaving the 49-scenario frontier out

In turn 06, question 2's heading said "Keep the frontier" while the body recommended leaving the 49-scenario frontier out of the new CLI readout, and your reply was "Yes." I assumed you agreed with leaving it out (`T07-1`). Confirm we should leave the 49-scenario frontier out of `bikegeo coverage`? If you want it in, adding an optional `frontier=1` flag is small, though it adds a ~2-minute mode and a second ranking to the output.

<!-- Your response here. -->

No, I want the CLI to allow agents to compute a new frontier. I want the flexibility of testing any basis bike. E.g. if I'm about to buy the Sklar, I could set *that* as my basis bike and go from there. Note: the basis bike need not be configurable by CLI -- that can be a code change, but I'd rather not force agents to write bespoke code just to do the Pareto dance.

### 2. Does the `bikegeo coverage` CLI spec look right?

Check the query keys and JSON fields in Step 2 of [OUTCOME.md](OUTCOME.md) (especially `anchor_*`, repeatable `fork` with `rigid`, repeatable `mark_brp_x`, continuous saddle X range, hand-limit summary, exact set diff, and dynamic handling deltas). I recommend adopting this spec as written and closing the thread so we can plan the slices. Is anything missing, or anything you'd cut?

<!-- Your response here. -->

I am trusting AI agent review here. Frankly, I don't care much about the details, so long as it proeprly represents builds.

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->
