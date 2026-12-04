# Choosing among fit-coverage finalists

## The problem

Slice 31a counts, for each frame-size-fork build, how many nearby fits it can reach. It keeps every build that no other build beats in all 49 measurement scenarios. With the standard ShockStop PRO post, 40 builds across six frame models survive, and by construction none is better than another everywhere.

The decision behind it is narrower than "pick one of 40". Matt has a custom Seven on order (Revision 2, drawn 18 Nov 2026) and needs to know whether it is warranted. The work can stop when he can say what fit freedom that Seven buys over the best one or two off-the-shelf builds, and what it gives up. The principles in [TOPIC.md](TOPIC.md) follow from that: make the difference legible, keep framing out of the comparison, build nothing else.

## Plan

1. **Settle the framing, then compute the frontier once.** These are inputs fixed before any comparison.
   - **Fork rulings go in the catalog.** They are lasting facts, like the fork limits already recorded there with Matt's rulings. The Surly Krampus rigid fork stays on the Krampus. A ruling against 120 mm on the Sklar PBJ would be a `ForkLimits` change. No URL state or storage is needed. [Why this fits](turn02.md#fork-rulings-are-catalog-facts)
   - **"The Seven" is named, not found.** Use Custom Rev 2 with the fork as ordered, and include it in every comparison whether or not it is on the frontier.
   - **Run the frontier from the CLI at the reference grid** (0.1°, 1 mm). It takes about two minutes per post, which suits a one-time decision and retires 31a's open question about a coarser default. Print it grouped by frame and size, with forks nested.
2. **Choose the off-the-shelf partners by the stopping question.** For each off-the-shelf frontier build, count the fits only the Seven reaches, only that build reaches, and both reach. The builds with the fewest Seven-only fits are where custom buys the least, so they are the honest comparison. This ranks partners for one comparison; it does not choose the bike.
3. **Compare the Seven with each partner on one map.** This is the first interaction from turn 01, on the web and through the CLI.
   - Shade each saddle cell by hand positions both reach, only the Seven reaches, and only the partner reaches. Mark the measured, estimated and planned-test saddle positions.
   - Selecting a saddle cell shows both builds' reachable hand region there. Selecting a hand point shows each build's stem and spacer setup, or which check failed: saddle out of range, or no stem and stack inside the grip oval.
   - Swapping one build keeps the selected point, the other build and the map axes.
4. **Write the answer and stop.** In a few sentences: where the Seven gains room, where it loses room, and whether either falls near the position Matt expects to ride. Fits the partner reaches and the Seven misses are input to the Seven drawing, not only a vote for off-the-shelf.

## Why it stays small

- **Only the frontier is slow.** It runs 49 scenarios over 1,312 builds. The comparison needs one scenario on two or three builds, so a page can compute it on request at the reference grid. [Cost evidence](turn02.md#the-comparison-is-cheap-the-frontier-is-not)
- **The comparison needs which fits pass, not counts.** A 31a saddle cell stores how many hands pass. Two equal counts can be different hands, so the page recomputes the selected builds' passing fits rather than reading stored counts.

## Left out on purpose

- **Interactive fork veto, undo and veto URL state.** Matt's reset drops them; catalog rulings replace them.
- **The frontier on the web, retiring the weighted ranking on `/compare`, and coarse-word summaries.** None clarifies the Seven comparison. Defer them.
- **The nine-build test, minimax regret and weighted scores.** They answer other questions. An agent can run them from the CLI if one comes up.

## Alternatives

- **CLI and agent only.** An agent writes the comparison as text, like the ShockStop breakdown. Cheapest, but it loses the map that showed two Krampus forks with equal totals put their room in opposite directions.
- **A static report per pair.** One generated map with no selection. Cheaper than a page, but you can't ask why a region is missing.
- **Partners chosen by eye** from the grouped frontier instead of step 2. Fine if favorites already exist (PBJ L and Krampus XL earlier); risks comparing against a build that isn't the Seven's strongest rival.
- **Setback test first.** If the ride test narrows the saddle position, center the comparison there before reading it. Steps 1–3 can be built meanwhile.

## Open issues

- **T02-1 · awaiting Matt.** Is 120 mm ruled out on the Sklar PBJ? All three PBJ frontier rows use 120 mm forks, so the answer decides whether the PBJ stays a candidate. [Question](turn02.md#1-120-mm-on-the-sklar-pbj)
- **T02-2 · awaiting Matt.** Should the comparison map center on the measured saddle position, as the frontier does, or on the estimate, so the planned test position isn't at the map's edge? [Question](turn02.md#2-where-the-comparison-map-centers)
