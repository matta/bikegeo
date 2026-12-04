# Choosing among fit-coverage finalists

## The problem

Slice 31a counts, for each frame-size-fork build, how many nearby fits it can reach. It keeps every build that no other build beats in all 49 measurement scenarios. With the standard ShockStop PRO post, 40 builds across six frame models survive, and by construction none is better than another everywhere.

The decision behind it is narrower than "pick one of 40". Matt has a custom Seven on order (Revision 2, drawn 18 Nov 2026) and needs to know whether it is warranted. The work can stop when he can say what fit freedom that Seven buys over the best one or two off-the-shelf builds, and what it gives up. The principles in [TOPIC.md](TOPIC.md) follow from that: make the difference legible, keep framing out of the comparison, build nothing else.

## Plan

1. **Settle the framing, then compute the frontier once.** These are inputs fixed before any comparison.
   - **Apply Matt's fork choices before comparing.** Keep the Krampus rigid fork on the Krampus, the Sklar steel fork on the PBJ, and the Firestarter Deluxe on Salsa frames. Exclude 120 mm forks on the PBJ. Record the purchasing reasons alongside the catalog choices so a later reader can distinguish them from the makers' physical limits. [Matt's rulings](turn03.md#2-other-class-485-rigid-forks-across-frames)
   - **Compare on Matt's own suspension fork.** He expects to run his SID D1, not a rigid fork, and doesn't trust published Fox figures. [Matt's steering](turn04.md#general-feedback)
     - Model four forks: his SID at 110 mm as measured (514.5 mm static) and converted to 100 mm (504.5 mm, 10 mm shorter, as RockShox's own 100 and 110 mm lengths differ), each at today's 16 mm sag and at 20%.
     - Sag is currently fixed per travel class, so per-fork sag is a small new catalog capability.
     - Frames that accept neither travel drop out: the Sunliner, ECR, 926f, Hayduke and Venn. [Which frames remain](turn05.md#what-matts-fork-does-to-the-field)
   - **"The Seven" is named, not found.** Delete the superseded Revision 1 `seven-custom` entry. Use Custom Rev 2 and include it in every comparison whether or not it is on the frontier. Its 100 mm limit means Matt's SID goes on it only at 100 mm. Keep the ordered ENVE 492/52 build as a reference until Matt picks (T05-1).
   - **Center the CLI frontier and the partner comparison on the same setback estimate** (BRP X −208.88 mm, coupled HandGrip X 461.22 mm). Use the reference grid (0.1°, 1 mm). It takes about two minutes per post, which suits a one-time decision and retires 31a's open question about a coarser default. Print it grouped by frame and size, with forks nested at dynamic axle-to-crown.
2. **Rank off-the-shelf partners in the CLI, then pause before building the web view.** Center the comparison on Matt's setback estimate (BRP X −208.9 mm, coupled HandGrip X 461.2 mm).
   - For every eligible off-the-shelf build—not only frontier survivors—count the fits only the Seven reaches, only that build reaches, and both reach, grouped by frame and size alongside dynamic handling deltas (trail, leveled BB drop, chainstay, wheelbase). [Why scan all builds](turn03.md#why-step-2-scans-all-eligible-builds-at-the-estimate-center)
   - The builds with the fewest Seven-only fits are where custom buys the least, so they are the honest comparison. For the top one or two partners, locate the differences and check whether the conclusion holds when the target shifts. Review that evidence and the handling deltas before deciding on Step 3.
   - **Report each build's saddle window, not only counts.** Among the leading suspension builds, every hand variation passes wherever the saddle reaches. Each one's coverage is the same window, about 14 mm fore-aft, set by the ShockStop's rail travel; builds differ in where that window sits. A line per build giving the window's ends relative to the three marked positions, and any place hands limit, can be read without a map. [Evidence](turn05.md#the-leaders-differ-only-in-where-the-saddle-window-sits)
   - **First result with Matt's fork.** The Sklar PBJ L with his 110 mm SID at today's sag reaches the same window as the Seven, shifted by one 0.1° step (about 1.3 mm). Its handling differs far more: about 15–22 mm more trail, 18–19 mm less BB drop and 37–48 mm more wheelbase than the Seven, and close to the Fenrir. [Pair readout](turn05.md#first-readout-sklar-pbj-l-against-the-seven)
3. **Compare the Seven with each partner on one map, if the CLI numbers leave spatial questions open.** This is the first interaction from turn 01, exposed in the CLI and—if needed after Step 2—on the web.
   - Center the map on the setback estimate, where ±1° spans all three markers: measured, estimated, and planned-test saddle positions. Shade each saddle cell by hand positions both reach, only the Seven reaches, and only the partner reaches.
   - Show the raw dynamic handling differences between the Seven and the partner (trail, leveled BB drop, chainstay, wheelbase) next to the map so the fit and handling trade-offs sit in one place.
   - Selecting a saddle cell shows both builds' reachable hand region there. Selecting a hand point shows each build's stem and spacer setup, or which check failed: saddle out of range, or no stem and stack inside the grip oval.
   - Swapping one build keeps the selected point, the other build and the map axes.
4. **Write the answer and stop.** In a few sentences: where the Seven gains room, where it loses room, and whether either falls near the position Matt expects to ride. Fits the partner reaches and the Seven misses are input to the Seven drawing, not only a vote for off-the-shelf.

## Why it stays small

- **Only the frontier is slow.** It runs 49 scenarios over the eligible builds; the reported timings precede Matt's final fork restrictions. The comparison needs one scenario on two or three builds, so a page can compute it on request at the reference grid. [Cost evidence](turn02.md#the-comparison-is-cheap-the-frontier-is-not) · [Measured timing](turn03.md#measured-timings-and-stage-6-fork-readouts)
- **The comparison needs which fits pass, not counts.** A 31a saddle cell stores how many hands pass. Two equal counts can be different hands, so the page recomputes the selected builds' passing fits rather than reading stored counts.

## Left out on purpose

- **Interactive fork veto, undo and veto URL state.** Matt's reset drops them; catalog rulings replace them.
- **The frontier on the web, retiring the weighted ranking on `/compare`, and coarse-word summaries.** None clarifies the Seven comparison. Defer them.
- **The nine-build test, minimax regret and weighted scores.** They answer other questions. An agent can run them from the CLI if one comes up.

## Alternatives

- **CLI and agent only.** An agent writes the comparison as text, like the ShockStop breakdown. Cheapest. The map was needed to show two Krampus forks putting equal room in opposite directions, but a saddle-window readout states the same thing in one line. With Matt's fork the leaders differ only in window position, so this may be enough.
- **A static report per pair.** One generated map with no selection. Cheaper than a page, but you can't ask why a region is missing.
- **Partners chosen by eye** from the grouped frontier instead of step 2. Fine if favorites already exist (PBJ L and Krampus XL earlier); risks comparing against a build that isn't the Seven's strongest rival.
- **Setback test first.** If the ride test narrows the saddle position, center the comparison there before reading it. Steps 1–3 can be built meanwhile.

## Open issues

- **T05-1 · awaiting Matt.** Which Seven build is the comparison's anchor: Rev 2 with the ordered ENVE rigid fork, or Rev 2 with his SID converted to 100 mm? The two windows sit two 0.1° steps apart, which changes which partner is closest. [Question](turn05.md#1-which-seven-build-anchors-the-comparison)
- **T05-2 · awaiting Matt.** Should rigid off-the-shelf builds leave the field entirely, or stay as a reference? The Sunliner was turn 04's closest partner and accepts only its rigid fork. [Question](turn05.md#2-rigid-builds-out-or-kept-for-reference)
