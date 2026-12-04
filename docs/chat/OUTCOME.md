# Feature work after Slice 31a: comparing the Seven with off-the-shelf builds

## The problem

Slice 31a counts, for each frame-size-fork build, how many nearby fits it can reach. It keeps every build that no other build beats across 49 measurement scenarios. With the standard ShockStop PRO post, 40 builds across six frame models survive, and by construction none is better than another everywhere.

Matt's decision is narrower than "pick one of 40". He has a custom Seven Rev 2 on order and needs to know whether it is warranted. This thread plans the bikegeo work that lets an agent answer that question reliably. Answering it is the work's job, not the thread's. The principles in [TOPIC.md](TOPIC.md) bound the plan: make the difference legible, keep framing out of the comparison, build nothing else.

## What the thread has learned

Turns 03–05 answered comparison questions with temporary Go tests. Each one rebuilt the same setup and worked around missing pieces, and none recorded its recipe. The workarounds show which missing features would make the answers trustworthy. [Turn 05's recipe and workarounds](turn06.md#how-turn-05-produced-its-numbers)

- **The question is cheap to compute.** Covering every eligible build at one target takes under a second. Only the 49-scenario frontier takes minutes.
- **The useful answer is a saddle range, not a percentage.** On the leading builds every hand position passes wherever the saddle can go. Those builds differ only in where the post's fixed range of saddle positions sits, so one sentence per build can describe it.
- **Matt's framing is settled.** Compare on his own SID D1, not published Fox figures, and keep rigid builds as reference lines because he may ride the frame with its rigid fork. [Answers](turn05.md#questions-for-matt)

## Plan

1. **Record the framing as catalog facts.** Every later answer depends on these, whatever else is built.
   - **Delete the superseded Seven Custom Revision 1** entry.
   - **Record Matt's fork rulings with his reasons**, kept distinct from the makers' limits. The Krampus rigid fork stays on the Krampus, the Sklar steel fork on the PBJ, and the Firestarter Deluxe on Salsa frames. 120 mm forks are ruled out on the PBJ. [Rulings](turn03.md#2-other-class-485-rigid-forks-across-frames)
   - **Add Matt's SID converted to 100 mm.** Its length comes from his measured 110 mm fork, shortened by RockShox's published difference between the two travels.
   - **Let a fork entry carry its own sag**, so his fork can appear at today's 16 mm and at 20%. Sag is fixed per travel class today.
   - **Anchor on Rev 2 with his SID at 100 mm**, keeping the ordered ENVE build as a reference. Matt is asking Seven what suspension the frame supports. Until Seven answers, the catalog's 100 mm limit stands.
2. **Give agents one coverage readout in the CLI.** This replaces the temporary tests. It takes the compare query's post and targets, and an anchor build. For each eligible build it reports:
   - where its range of saddle positions starts and ends, fore and aft of the target, and which of the measured, estimated and planned-test positions it covers;
   - where in that range the hands fall short, if anywhere;
   - which fits only the anchor reaches, only this build reaches, and both reach, computed from the actual passing fits;
   - its dynamic handling (trail, leveled BB drop, chainstay, wheelbase) beside the anchor's.

   Rigid builds appear as reference lines. The 49-scenario frontier is left out unless Matt asks for it (T06-2).
3. **Have readouts for Matt lead with a plain-English conclusion.** A list of numbers without an interpretation is hard for him to digest. That rule belongs in root `AGENTS.md` under Output Formatting, where it covers every reply.

The web map from earlier turns is not planned. If the readout leaves a question that only a picture answers, revisit it then.

## Left out on purpose

- **Interactive fork veto, undo and veto URL state.** Catalog rulings replace them.
- **Coverage on `/compare`, retiring the weighted ranking, and coarse-word summaries.** None helps the Seven comparison. Defer them.
- **The nine-build test, minimax regret and weighted scores.** They answer other questions.

## Alternatives

- **Promote the temporary test into a shared test helper and stop there.** Root `AGENTS.md` already calls for this when the same scratch helper is written twice, and three turns wrote this one. It is cheaper than a CLI command. But answers would still come from test output with no reviewed interface, and the sag and fork-length workarounds would remain. [Rule](../../AGENTS.md#one-off-investigations)
- **Slice 31b as first planned:** coverage on `/compare`, a web map, and the weighted ranking retired. That builds a reusable product, which the third principle rules out.

## Open issues

- **T06-1 · awaiting Matt.** Should Step 2 be a CLI command or a shared test helper? It decides whether the coverage work gets a reviewed interface. [Question](turn06.md#1-cli-command-or-shared-test-helper)
- **T06-2 · awaiting Matt.** Should the readout keep the 49-scenario frontier as an option? [Question](turn06.md#2-keep-the-frontier)
