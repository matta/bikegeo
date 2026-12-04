# Feature work after Slice 31a: comparing the Seven with off-the-shelf builds

## The problem

Slice 31a counts, for each frame-size-fork build, how many nearby fits it can reach. It keeps every build that no other build beats across 49 measurement scenarios. With the standard ShockStop PRO post, 40 builds across six frame models survive, and by construction none is better than another everywhere.

Matt's decision is narrower than "pick one of 40". He has a custom Seven Rev 2 on order and needs to know whether it is warranted. This thread plans the bikegeo work that lets an agent answer that question reliably. Answering it is the work's job, not the thread's. The principles in [TOPIC.md](TOPIC.md) bound the plan: make the difference legible, keep framing out of the comparison, build nothing else.

## What the thread has learned

Turns 03–05 answered comparison questions with temporary Go tests. Each one rebuilt the same setup and worked around missing pieces, and none recorded its recipe. The workarounds show which missing features would make the answers trustworthy. [Turn 05's recipe and workarounds](turn06.md#how-turn-05-produced-its-numbers)

- **The question is cheap to compute.** Covering every eligible build at one target takes under a second. Only the 49-scenario frontier is slow: it took minutes before `main` started each hand check at the last stem that worked.
- **The useful answer is a saddle range, not a percentage.** On the leading builds every hand position passes wherever the saddle can go. Those builds differ only in where the post's fixed range of saddle positions sits, so one sentence per build can describe it.
- **Matt's framing is settled.** Compare on his own SID D1, not published Fox figures, and keep rigid builds as reference lines because he may ride the frame with its rigid fork. [Answers](turn05.md#questions-for-matt)

## Plan

1. **Record the framing as catalog facts.** Every later answer depends on these, whatever else is built.
   - **Delete the superseded Seven Custom Revision 1** entry.
   - **Record Matt's fork rulings with his reasons**, kept distinct from the makers' limits. The Krampus rigid fork stays on the Krampus, the Sklar steel fork on the PBJ, and the Firestarter Deluxe on Salsa frames. 120 mm forks are ruled out on the PBJ. [Rulings](turn03.md#2-other-class-485-rigid-forks-across-frames)
   - **Add Matt's SID converted to 100 mm.** Its length comes from his measured 110 mm fork, shortened by RockShox's published difference between the two travels.
   - **Let a fork entry carry its own sag**, so his fork can appear at today's 16 mm and at 20%. Sag is fixed per travel class today.
   - **Anchor on Rev 2 with his SID at 100 mm**, keeping the ordered ENVE build as a reference. Matt is asking Seven what suspension the frame supports. Until Seven answers, the catalog's 100 mm limit stands.
2. **Add `bikegeo coverage [query]` in the CLI.** This replaces the temporary tests with one reviewed, JSON-output command (same URL-query and exit-code conventions as `bikegeo compare` and `bikegeo bike`, running at the `0.1°`, `1 mm` reference grid). [Spec details and design notes](turn07.md#cli-spec-bikegeo-coverage-query) · [Turn 08 review](turn08.md)
   - **Query keys:** `post`, `brp_x`, `brp_y`, `grip_x`, `grip_y` (same defaults as `compare`); optional `anchor_frame`, `anchor_size`, `anchor_fork` (all three together); repeatable `fork` (omitted = all compatible; the anchor is always included); repeatable `mark_brp_x` (saddle X landmarks at target `brp_y`, with coupled HandGrip shifted by the same ΔX); optional `scenarios` (`nominal`, the default, or `uncertainty`); optional `top_per_frame` and `top` (default `0` = keep all).
   - **One fork vocabulary.** `fork` takes the values already designed for `/compare`: a model ID, a variant ID, `rigid`, `suspension`, or a travel in millimeters. Here it may repeat. [Fork filter design](../compare-fork-options.md#query-and-results)
   - **Per-build JSON fields:** identity and dynamic fork readout (`frame_id`, `size`, `fork_id`, `rigid`, `travel_mm`, `sag_pct`, `dynamic_a2c_mm`, `fork_rake_mm`); exact continuous saddle X range at target `brp_y` (`saddle_x_min_mm`, `saddle_x_max_mm`, fore/aft room from target) plus reachability and passing hands at each `mark_brp_x`; coverage and hand-limit summary (`passed`, `reachable_saddle_cells`, `full_hand_cells`, `min_passing_hands`, `directions`); exact fit-set difference vs. the anchor (`both`, `anchor_only`, `build_only`); dynamic handling (`trail_mm`, `bb_drop_mm`, `chainstay_mm`, `wheelbase_mm`) with build-minus-anchor deltas; and `bike_query`, the `bikegeo bike` query that rebuilds it at the target.
   - **Frontier on request.** `scenarios=uncertainty` covers each build across the 49 shifts of Matt's recorded measurement uncertainty around the query's target. Each build then also reports whether it is on the frontier, which frontier builds beat it, and its rank range. The frontier is computed over exactly the builds the query selects, so a new framing or a different anchor is one command, with no new code. The anchor's entry shows whether any selected build beats it in every scenario.
   - **Ordering and scope:** sorted by ascending `anchor_only` (then descending `build_only`) when anchored, or descending `passed` when unanchored. Rigid builds carry `rigid: true` so agents can separate them as reference lines. Omits the 441-cell saddle matrix.
   - **Tests that it represents builds properly.** Each build's fork readout and handling equal what `bikegeo bike` reports for its `bike_query`. The target fit passes in `coverage` exactly when `bikegeo bike`'s best build reaches the target BRP with zero miss and lands inside the grip oval (`GripR <= 1`), not merely `fits_all` (which allows ±10 mm BRP X and ±2 mm BRP Y miss). The best build is the first of its `Builds`, which use catalog stems and 1 mm spacer steps as coverage does. Its `Fitting` result solves for any stem length and can't serve as this check. `both` plus `anchor_only` equals the anchor's `passed`, and `both` plus `build_only` equals the build's. With `scenarios=uncertainty`, the frontier matches 31a's `CompareCoverage` shortlist for the same builds.
3. **Have readouts for Matt lead with a plain-English conclusion.** A list of numbers without an interpretation is hard for him to digest. That rule belongs in root `AGENTS.md` under Output Formatting, where it covers every reply.

The web map from earlier turns is not planned. If the readout leaves a question that only a picture answers, revisit it then.

## Left out on purpose

- **Interactive fork veto, undo and veto URL state.** Catalog rulings replace them.
- **Coverage on `/compare`, retiring the weighted ranking, and coarse-word summaries.** None helps the Seven comparison. Defer them.
- **The nine-build test, minimax regret and weighted scores.** They answer other questions.

## Alternatives

- **Promote the temporary test into a shared test helper and stop there.** Root `AGENTS.md` already calls for this when the same scratch helper is written twice, and three turns wrote this one. It is cheaper than a CLI command. But answers would still come from test output with no reviewed interface, and the sag and fork-length workarounds would remain. [Rule](../../AGENTS.md#one-off-investigations)
- **Slice 31b as first planned:** coverage on `/compare`, a web map, and the weighted ranking retired. That builds a reusable product, which the third principle rules out.
