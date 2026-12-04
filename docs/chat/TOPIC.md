Plan what we're doing after slice 31a, given what it discovered.

We discovered that the Pareto frontier for Shock Stop PRO build is large. Now a plan must be formed that helps me understand the tradeoffs between frames that are in the frontier.


I have engaged in a long conversation with multiple AI agents about this, and still haven't developed a plan that I'm confident in.

I am attracted to a plan that gives me a way to compare the tradeoffs between two options.

I think one issue with the way the Pareto frontier is computed is that it considers all fork choices the same, but I am likely to veto certain choices for certain frames. It should be easy to do so and then re-compute the frontier to see the effect. I wonder if this means it would be better to relax the "no data storage" requirement, because otherwise the URI schema is going to enormous if it must support all special cases.

I like the CLI/WEB split ideas that emerged in the conversation below.

Do not jump too quickly into interactive UI features and state management (fork vetoes, undo, URL state, veto-granularity rules) and miss the high-level principles for post-Pareto choice-making.

Let's reset around three principles:

Legibility over manipulation. Once the Pareto frontier is computed, the software's job is to make the physical trade-offs between finalists obvious—not to give me interactive controls to prune the frontier until one row is left.

Separate problem framing from finalist comparison. Excluding forks or requiring parts I already own is a problem-framing input (e.g., a config or CLI flag), not an interactive web workflow with undo and diffing. Drop the interactive fork-veto feature and T01-1.

Optimize for a one-time decision, not a reusable product. The stopping condition is being able to explain what fit freedom a custom Seven buys over the top 1–2 off-the-shelf builds. If a feature doesn't directly clarify that comparison, we don't need it.

Keep the First interaction (comparing two concrete builds on a common map and inspecting a point), because that directly serves legibility. Re-scope the rest of the plan around the smallest set of read-only views or CLI queries needed to understand the trade-offs among the finalists.

Conversation responses, separated by '---', below:

---

[Slice 31a](/Users/matt/src/bikegeo/docs/SLICE31a.md) lays out how Bikegeo will answer a new question: **How much room does each bike build give Matt to adjust his fit around the position measured on his Fenrir?**

- **Measure fit coverage.** For each frame, size, and fork combination, try small changes to saddle and hand position. A position counts if the saddle can reach its target exactly and at least one allowed stem and spacer setup puts the hands within the existing fit tolerance.
- **Account for measurement uncertainty.** Repeat the coverage calculation around 49 versions of the Fenrir fit target, including the original measurements. One build beats another only if it covers at least as many positions in every scenario and more in at least one. Builds with trade-offs or exact ties can stay on the shortlist.
- **Show where the adjustment room is.** Each retained build gets a saddle reach map and counts showing how much room it offers in each direction, such as moving the saddle rearward or raising the hands.
- **Verify the math and pick a sampling resolution.** Check the faster calculation against the existing fitting code, then test several sample spacings across all 18 catalog frames and 5 seatposts to see how spacing affects the shortlist, coverage figures, and runtime.

Slice 31a is planned work on the calculation core. Slice 31b will bring it to the web and CLI comparison views and replace the current weighted ranking across frames.

---

Annotation 1

**With the standard Redshift ShockStop PRO seatpost, the shortlist is useful for narrowing the search. I would keep a frame in consideration if it reaches your preferred positions, even when it misses the shortlist.** The strongest evidence is the Salsa Fargo XL. It misses the fine-grid shortlist, yet one Fargo build reaches all three saddle positions relevant to your setback question.

## How much does the shortlist narrow the field?

I ran the 31a comparison across all 18 catalog entries and 1,312 frame-size-fork combinations, using the standard ShockStop PRO without the Drop Best adapter. On the fine reference grid, **40 combinations across six frame entries** survive all 49 measurement scenarios. That eliminates about 97% of combinations and two-thirds of frame entries.

- **Seven Expedition 926f** — 12 combinations across five sizes.
- **Seven Expedition 926d** — 11 combinations across two sizes.
- **Surly Krampus** — 10 combinations, all XL.
- **Sklar PBJ** — 3 combinations, all L.
- **Surly ECR** — 2 combinations, one L and one XL.
- **Seven Custom Rev2** — 2 combinations of the same custom geometry.

Across all four tested grid resolutions, **the Krampus, PBJ, 926d, and 926f always survive**. The ECR and Custom Rev2 come and go. Fargo and Tumbleweed Sunliner each appear on one coarser grid. So the result identifies a repeatable group of four, with less certainty about the boundary around it.

## Does it select for the positions you care about?

I tested three specific positions using the project’s earlier setback sweep: the measured Fenrir position (**−216.3 mm**), your estimated preference (**−208.9 mm**), and the planned test position (**−203.9 mm**). I held saddle height fixed and moved the hand target forward with the saddle. A frame-size-fork combination had to reach each saddle position exactly and place the hands inside the fit oval. Adjustments could change between positions. Reaching all three is a diagnostic I chose, not an assumed purchase requirement. [Setback sweep](</Users/matt/src/bikegeo/docs/fit-audit/05-build-fitting-and-ranking.md:89>)

- **Sklar PBJ L and Surly Krampus XL give the clearest off-the-shelf signal.** All three shortlisted PBJ combinations reach all three positions. Four of the ten Krampus combinations do. For the Krampus, the fork choice matters even after the frame and size are settled.
- **The two Seven Expeditions tell different stories.** Five shortlisted 926d combinations reach all three positions. The 926f has the most shortlisted combinations, yet only three of its twelve reach your estimated position and none reaches the planned test position. Counting shortlist appearances would give the wrong impression here.
- **The ECR and Custom Rev2 split on the same question.** Both shortlisted ECR combinations reach your estimate, and both stop short of the planned test position. Both Custom Rev2 combinations reach all three.
- **The Fargo is the consequential omission.** The Fargo XL with the 100 mm SID, 506 mm axle-to-crown and 51 mm offset, reaches all three positions. It covers 49.3% of the nominal neighborhood, versus 57.1% for the leaders. Another combination can cover more sampled fits in every scenario while the Fargo still covers the particular fits you care about.

**For the purchase decision, I’d investigate the PBJ L and Krampus XL first and keep the Fargo XL in the comparison.** The first two earn that attention under both tests: they survive every grid resolution and have builds that span all three positions. The Fargo earns its place through the direct fit test. The Custom Rev2 provides a custom benchmark that also spans all three. On this seatpost, the evidence already identifies off-the-shelf candidates worth testing; the remaining question is which gives you adjustment room **around the position you settle on**.

---

Annotation 1

**Fit coverage measures something you explicitly value: the freedom to change where you sit and where your hands fall relative to the saddle.** My earlier answer gave too much weight to reaching three particular positions. All three preserved the same saddle-to-hand distance and angle, so that test left out half of what you designed coverage to capture.

I reran the comparison with that freedom included. **Nine of the 40 shortlisted frame-size-fork combinations reach every one of 651 hand variations at each of the three saddle positions.** They are four Surly Krampus XL builds, three Sklar PBJ L builds, and two Seven Custom Rev 2 builds.

Annotation 1

[**Full build breakdown — all 40 shortlisted combinations plus the Salsa Fargo XL**](/Users/matt/src/bikegeo/tmp/shockstop-pro-builds.md). Each entry gives the frame, size, fork model, static axle-to-crown length, offset, spacers, stem length and angle, post insertion, rail offset, and hand coverage at each saddle position. Where one cockpit works for all three central grips, I included that setup too.

## The nine builds with full hand coverage at all three saddle positions

Fork dimensions below are **static axle-to-crown / offset**, in mm. The stem and spacer settings shown are one concrete cockpit that works at all three **central** grip targets with only the saddle adjusted. Reaching the other hand variations can involve changing stems or spacers.

- **Surly Krampus XL, RockShox SID 100 mm, 506/44** — 20 mm spacers, 80 mm stem at +7°.
- **Surly Krampus XL, RockShox SID 100 mm, 506/51** — 18 mm spacers, 80 mm stem at +10°.
- **Surly Krampus XL, ENVE Mountain Carbon Boost, 490/44** — 13 mm spacers, 80 mm stem at +12°.
- **Surly Krampus XL, ENVE Mountain Carbon Boost, 492/52** — 14 mm spacers, 80 mm stem at +12°.
- **Sklar PBJ L, Fox Float 34 120 mm, 534/44** — 29 mm spacers, 80 mm stem at −20°.
- **Sklar PBJ L, RockShox SID 120 mm, 534/44** — 29 mm spacers, 80 mm stem at −20°.
- **Sklar PBJ L, RockShox SID 120 mm, 530/44** — 30 mm spacers, 80 mm stem at −17°.
- **Seven Custom Rev 2, custom size, Lithic Carbon Mountain, 495/44** — 1 mm spacers, 100 mm stem at +10°.
- **Seven Custom Rev 2, custom size, Lithic Carbon Mountain, 498/51.5** — 1 mm spacers, 100 mm stem at +10°.

These setups minimize the worst grip error over the three central targets. Coverage itself has no preferred cockpit. For example, the PBJ and Krampus both offer full hand coverage in this test, but their representative setups achieve it with quite different stem angles and spacer heights.

## What the coverage number tells you

Annotation 2

At each saddle position I held BRP fixed and varied **saddle-to-hand distance by ±10 mm** and **saddle-to-hand angle from −1° to +2°**, independently. That gives 651 hand targets per saddle point. The three saddle points are the measured Fenrir position, your estimated preference, and the planned test position, all at the same height.

**The clearest example of what a single percentage loses is the Krampus XL compared with itself.** With the SID 100 mm **506/44** and the SID D1 110 mm **521/44**, it covers exactly the same **164,052 of 287,091 nominal fits, or 57.14%**. Both builds make the shortlist. Yet the first covers **651 / 651 / 651** hand variations at the three saddle positions. The second covers **651 / 0 / 0** because its saddle reaches the rail stop before the estimated and planned-test positions. Across the nominal neighborhood, the first covers 90% of forward saddle-angle samples and 20% of rearward ones. The second covers 30% forward and 80% rearward. **The total correctly measures how much room each build offers. The map tells you where you can use it.**

**The Fargo result also changes my earlier interpretation.** I previously described it as a consequential omission because it reaches all three central grips. Looking at adjustment room, the shortlist has a sound reason to favor another build:

- **Salsa Fargo XL, SID 100 mm 506/51** — 0 mm spacers and a 120 mm stem at −30° work at all three central grips. Around those grips it covers **650 / 519 / 363** of the 651 hand variations.
- **Seven Expedition 926d Standard 63 cm, Salsa Firestarter Deluxe 483/51** — 9 mm spacers and a 120 mm stem at −30° work at all three central grips. It covers **651 / 651 / 631** hand variations. This is the one shortlisted build whose aggregate coverage equals or exceeds the Fargo’s in every measurement scenario and beats it in at least one.

For the adjustment freedom you described, **the Fargo example supports coverage as a measure of utility**. A three-point pass makes the Fargo and 926d look equivalent. Varying saddle-to-hand distance and angle reveals how much more room the Seven retains as the saddle moves forward.

My assessment is that the **40-row shortlist is useful as a first cut**, and the **location of coverage is what makes it useful for purchase**. The nine builds above preserve the entire tested range of hand adjustment at three saddle positions of particular interest. That is a stronger finding than their place on the shortlist. It applies to those three saddle positions at the tested height; the broader saddle map still matters for changes in saddle height and for the positions between and beyond them.

---

Annotation 1

# Why keep fit coverage, and how to choose among 40 builds

**Keep fit coverage. Present the 40 builds as 12 frame-and-size choices across six frame models, with the fork trade-offs visible inside each choice. I would leave weighted scoring out of the default ranking.** The strongest result of Slice 31 is that it measures something Matt wants to buy: the freedom to move the saddle, change the distance and angle from saddle to hands, and still assemble a bike that fits.

## What the ShockStop PRO comparison established

Consider the **same Surly Krampus XL with two forks**. With either the SID 100 mm, 506/44, or the SID D1 110 mm, 521/44, it reaches exactly 57.14% of the sampled fits around the measured Fenrir position. But the first build covers **90% of the forward saddle-angle samples and 20% of the rearward ones**. The second covers **30% forward and 80% rearward**. Both fit the measured position. Buying one commits Matt to a substantially different adjustment range from buying the other. The old single-position score could rank those builds, but it could not tell him that. [ShockStop PRO build breakdown](/Users/matt/src/bikegeo/tmp/shockstop-pro-builds.md)

That example explains both the value and the limit of coverage. **The fit map records which positions are possible. The percentage counts them.** Counting is a reasonable first comparison when every sampled position deserves equal credit. Once Matt cares more about particular directions, the map already contains the evidence needed to make that judgment. There is no need to discard the underlying work or pretend that 57.14% tells the whole story.

## Why 40 builds survive

The fine-grid comparison reduced 1,312 frame-size-fork combinations to 40. A build survives if no rival covers at least as many fits in **all 49 measurement scenarios** and more in at least one. This is a demanding rule for eliminating a build. A small advantage in one scenario can preserve a row despite larger disadvantages elsewhere. The scenarios also represent uncertainty about the measured target. They carry no probabilities or evidence about which position Matt will eventually prefer. [Slice 31a handoff](/Users/matt/src/bikegeo/docs/SLICE31a.md)

Three different problems are hiding inside “40 is overwhelming”:

- **Presentation.** Ten rows are the same Krampus XL with different forks. Grouping by frame and size cuts the first reading pass to 12 choices without throwing away evidence. Each group should still show what changes with the fork. Combining the best parts of several forks’ maps would describe a bike Matt cannot assemble.
- **Meaningful trade-offs.** More forward adjustment, more rearward adjustment, and a wider choice of hand positions at a particular saddle height are distinct benefits. A better build is one whose extra room lies where Matt values it. Two builds can remain serious alternatives for a good reason.
- **Numerical sensitivity.** Four frame models survived every tested sampling resolution, while others entered or left. Small differences near the shortlist boundary deserve less purchase significance than a repeatable difference such as hitting a rail stop before an entire region of interest. [Resolution results](/Users/matt/src/bikegeo/docs/SLICE31a.md:35)

## Where the nine-build result belongs

I would offer it as an **optional filter**: *show builds that preserve the entire sampled hand range at these three saddle positions*. That takes 40 to nine and has a clear physical meaning. It gives three selected saddle positions, all at one height, veto power over the rest of the map. Matt has not said that is his decision rule.

The Seven 926d illustrates the cost of making it the default. Its Standard 63 cm build with the Firestarter 483/51 reaches **651, 651, and 631 of 651** hand variations at the three positions. The nine-build rule excludes it. Whether the missing 20 matter depends on *which hand positions they are* and whether Matt wants them. A useful comparison lets him see that boundary before making the cut. [Build-level results](/Users/matt/src/bikegeo/tmp/shockstop-pro-builds.md)

## How to decide among the remaining builds

Multi-criteria decision analysis offers several ways to proceed. Each answers a different purchase question.

- **Set minimum requirements.** If a fork Matt would reuse, a saddle adjustment range, or a region of hand positions is essential, require it explicitly. Apply that filter to the **full candidate set** before recomputing the shortlist. A build previously eliminated on total coverage can still meet a new requirement that its former rival misses. This is the natural role for the nine-build test if Matt adopts its premise.
- **Choose for robustness.** One rule is *minimax regret*: in each scenario, measure how many percentage points of coverage a fixed build gives up to that scenario’s leader, then choose the build with the smallest worst gap. I applied that rule to the existing fine-grid counts. It selects the **Krampus XL with Matt’s measured SID D1 110 mm, 514.5/44**, which stays within **2.49 percentage points** of the leader in every scenario. Yet its saddle reaches a rail stop before the planned-test position. That is an instructive disagreement: protecting total adjustment room against measurement error and protecting a particular part of the fit map are genuinely different objectives.
- **Compare finalists on their actual differences.** Show where one gains fit room and what it gives up in handling, fork choice, or cockpit setup. Often a concrete question such as *“Would I give up this much rearward room to use the fork I already own?”* is easier to answer than assigning abstract weights to coverage and fork preference. A clear preference can settle that comparison without requiring a universal ranking.
- **Use weights when the trade-offs are understood.** A weighted score is defensible if Matt can express how much a *specific gain* in one attribute is worth relative to a *specific loss* in another. This is called **swing weighting**. Vary the weights afterward and see whether the choice changes. Restoring the old weights would also restore assumptions about stem rarity, spacer height, rail offset, and handling that the coverage experiment did not validate. [Guide to multi-criteria decision analysis](https://analysisfunction.civilservice.gov.uk/policy-store/an-introductory-guide-to-mcda/)

**My recommendation for the purchase view is to show the 12 frame-and-size choices, make the fit maps directly comparable, and give each fork variant a plain-English explanation of what it gains and loses.** Let Matt apply a requirement or inspect a robustness ranking when it answers a question he actually has. The project succeeds when he can explain **what useful fit freedom a custom Seven would buy over the best off-the-shelf alternative**. A credible answer to that question is worth more than reducing 40 rows to one winner.

---

**I’d make the Pareto frontier the starting view, then give you three things you can do: inspect a fit, compare two alternatives, or change what qualifies.** Inspecting and comparing should leave the shortlist intact. Changing what qualifies should recompute it. That distinction resolves most of the ambiguity around “filters.”

### What the nine-build result actually says

Annotation 1

Yes. **I started with the 40 builds already on the fine-grid Pareto frontier and checked which of those passed an additional test.** I fixed each build’s frame, size, fork, seatpost, saddle, and handlebar. At each of three saddle positions, all at the same height, I asked whether **every one of 651 sampled saddle-to-hand distances and angles** was attainable within the grip tolerance. Each hand target could use a different stem and spacer stack. Nine of the 40 passed.

That tells you something precise about those nine. It does **not** establish that only nine builds in the catalog pass, that those nine cover every saddle position between the three tested, or that the other 31 offer too little adjustment. One of the excluded builds reached **651, 651, and 631** hand targets at the three saddle positions. The binary filter hides the most interesting question about that build: *where are the 20 it misses?*

**I’d drop the nine-build filter as a proposed control.** A more intuitive interaction is: **pick a saddle position and ask “Where can my hands go from here?”** Bikegeo could show the reachable hand distances and angles for the selected build. Pick another saddle position or another fork and see what changes. If you later decide that a particular region is essential, that becomes an explicit requirement and should be checked against the full catalog. [ShockStop PRO results](/Users/matt/src/bikegeo/tmp/shockstop-pro-builds.md)

### What “within 2.49 points of the leader” means

Annotation 2

Imagine committing to the **Krampus XL with your measured SID D1 110 mm fork** today. Later you learn that the center of your measured fit was slightly different. Looking back, how much *total fit coverage* could you have gained by choosing the best frame-size-fork combination for that corrected center?

Bikegeo already computed the inputs to that question. I checked the underlying counts:

- **At the nominal measurements**, your Krampus configuration covers **56.46%** of the sampled fits. The best configuration covers **57.14%**. The cost of having chosen the Krampus is **0.68 percentage points** of coverage.
- **In the scenario where measured saddle X moves 2.96 mm forward and the other measured coordinates stay fixed**, the Krampus covers **55.10%**. The Seven Custom Rev 2 with the Lithic 495/44 leads at **57.60%**. Using the unrounded counts, the gap is **2.49 points**.
- **Across all 49 scenarios**, 2.49 points is the largest such gap for this Krampus. Every other fixed configuration has a worst gap at least that large. Choosing the configuration with the smallest worst gap is called *minimax regret*.

It is quite possible for that Krampus to stay close to the leader in total coverage **and** run out of rail before your planned-test saddle position. The first statement concerns *how many* whole fits it covers as measurement assumptions change. The second identifies *which* fits disappear. Also, measurement uncertainty and a deliberate change of riding position are different reasons for moving the target. The 49 scenarios model the former.

**Bikegeo could make this easy with one optional readout:** “Largest coverage gap across measurement scenarios: 2.49 points.” Opening it should reveal the shifted measurements, both coverage percentages, and the competing build. That gives you an inspectable comparison. I see little reason to make minimax regret the default sort, particularly while shortlist membership is sensitive to grid resolution.

### What happens after the frontier

Annotation 3
Annotation 5

I’d organize the next step around the question you already agreed is useful: **“What do I gain or give up by choosing this one?”** Concretely:

1. **Browse by the decision you are making.** Start with the 12 frame-and-size choices. Expand *Krampus XL* to see its 10 surviving fork configurations. Keep each fork’s map separate so every result still describes a build you could assemble.
2. **Inspect where a build gives you room.** Show the saddle map on common axes. At a selected saddle position, show the reachable hand region. Let you recognize a useful shape before asking you to declare any part of it mandatory.
3. **Compare two actual alternatives.** For example, compare the Krampus XL with the SID 100 mm, 506/44, against the same frame with the published SID D1 110 mm, 521/44. Both cover exactly **57.14%** at nominal. Yet they cover **90% versus 30%** of the forward saddle-angle samples, and **20% versus 80%** of the rearward samples. Show those differences alongside the fork and handling changes. Now there is a concrete trade-off you can judge.
4. **Recompute only when the question changes.** “Show me the Krampus rows” narrows the display. “I’m reusing my measured SID” changes eligibility and calls for a fresh frontier among **all** compatible candidates. “I now believe my preferred saddle position is farther forward” changes the target and calls for a fresh coverage calculation. Applying either of the latter two only to the original 40 could hide the best answer to the new question.

You can stop after any comparison. There is no obligation to assign a number to a trade-off, eliminate another build, or end with exactly one.

### What belongs in bikegeo, a spreadsheet, and an agent conversation

Annotation 4

- **In bikegeo:** Own the physical and repeatable facts. Given a frame, size, fork, target, and allowed parts, compute reachable positions, scenario counts, actual stem/spacer setups, and handling differences. Expose enough of those results through the CLI that another tool can ask *which hand positions fail here?* without reimplementing bicycle geometry.
- **In an agent conversation:** Explore what those facts mean for your choice. “Compare reusing my SID with buying the rigid fork” is a good agent request. The agent can call bikegeo, identify where the maps differ, and discuss whether the difference matters to you. This is also where I’d try new summaries such as worst-case coverage gap before promoting them into the software.
- **In a spreadsheet:** Use one when you want to vary explicit trade-offs yourself. It is useful for “How much would I need to value reusing this fork for my preference to switch?” I would introduce weights only once you can name the exchange you are trying to understand. Keep the physical fit calculations in bikegeo.

**My first addition would be the saddle-position-to-hand-region query in the CLI.** It directly answers your original reason for developing coverage: *if I change where I sit, how much freedom do I retain to change my reach and hand height?* Use it in a few real comparisons between an off-the-shelf finalist and the custom Seven. The questions you keep asking in those comparisons are the ones worth turning into permanent controls.

---

Annotation 1

I suggested the CLI first because we were still discovering which questions were worth asking. It was cheap to try “which builds cover all three saddle positions?” and learn from your reaction that the question felt arbitrary. I wanted to avoid turning that experiment into a permanent web filter. **I put too much emphasis on how to prototype the calculation and too little on how you would actually explore it.** The agent could ask a follow-up question. You should be able to do that from the web interface, too.

I read *fungible* here as **being able to take a result and use it as the starting point for a question of your own**. A page can have plenty of controls and still feel rigid if they only adjust the inputs to the same report. The test I’d use for bikegeo is this: *when you notice something interesting in a result, can you investigate it while keeping the rest of the comparison in view?*

Take the two Krampus XL builds that both had 57.14% nominal coverage. Imagine this sequence in the web interface:

1. You open the Krampus XL and select the SID 100 mm and SID D1 110 mm forks. Their saddle maps use the same axes, so you can see where one gains room and the other loses it.
2. You pick a saddle position **where the maps disagree**. Both builds now show the hand distances and angles they can reach from that exact saddle position. *You* chose the interesting point. The software didn’t ask you to adopt my three-point test.
3. You pick a hand position. For each build, bikegeo shows a stem and spacer setup that reaches it, or identifies the limit that prevents it. Now you know whether the difference you saw comes from saddle rail travel or from the cockpit.
4. You substitute the custom Seven for one of the forks’ builds. **The selected saddle and hand positions stay put.** You can immediately ask whether custom geometry buys you anything at the point that prompted the investigation.

That last behavior matters as much as the map. If changing frames resets the target, recenters the view, or makes you reconstruct the previous setup in another tab, the interface has lost your question. Preserving the selected fit, the comparison candidate, and the map scale would make a small number of views much more useful. This works with bikegeo’s existing shareable URLs and server-rendered links and forms.

**I would build that exploration into the web interface.** My first increment would be modest: let you select any sampled saddle point on a coverage map, see its reachable hand region, and carry that same selection to another frame-size-fork combination. That one interaction would tell us whether you actually want richer side-by-side comparison, finer sampling around a boundary, or a way to mark a region you care about. Each is a different next step, and using the first interaction will reveal which one earns its place.

I’d still give the CLI access to the same calculation. An agent is useful when your question is broad, like “find the forks that most change my forward adjustment room.” The web is where I’d want you to be able to **notice something neither of us thought to ask about**, follow it, and see the physical explanation yourself.

---

Stepping back is the smartest thing you can do right now. You have built a genuinely sophisticated piece of engineering—modeling coupled contact points, measurement uncertainty across 49 scenarios, and statewise dominance is real decision science. The reason you are exhausted is that **you are asking the software to do a job that math cannot do.**

In multi-variable decision-making, there are really only two phases, and they require completely different tools.

The first phase is **elimination (satisficing)**. This is where `bikegeo` shines. You define what "good enough" looks like—hitting your BRP and hand position without being pinned against a rail stop, with usable room to move rearward—and you ruthlessly cut everything that fails.

The second phase is **choosing among the survivors**, which is where you are stuck. By using statewise dominance, Slice 31 is literally computing a **Pareto frontier**: the set of frames where no single option is strictly better than another in every scenario. By definition, once you are on the Pareto frontier, there is no mathematically "correct" winner. Frame A might give you more rearward saddle room, while Frame B gives you closer-to-ideal trail or a cleaner spacer stack. Running a finer grid for four minutes instead of one minute won't break that tie—it will only confirm, with higher precision, that it is a tie.

When experienced engineers and decision-makers hit this wall, they don't refine the model further. They switch to a **process of progressive refinement** using human judgment:

* **Turn the score into a pass/fail gate.** Stop trying to rank the ~10 frames from 1 to 10. Use your saddle map to ask one blunt question: *Does this frame give me the rearward adjustment room I know I want around my target?* If it's a "maybe" or only works on the edge of a tolerance, cut it.
* **Decide by regret, not by weighted average.** Weighted 0–100 scores hide compromises. Instead, look at the remaining 3 or 4 finalists and ask which *flaw* you would actually resent six months from now. Would you be more annoyed by running out of rearward rail travel, or by a slightly taller spacer stack, or by waiting for and paying for a custom Seven?
* **Let non-geometric factors break the tie.** Once two or three frames all pass your fit and adjustment-room bar, they are functionally equivalent on paper. At that point, price, lead time, tire clearance, aesthetics, or simply which frame makes you want to go ride *are* the rational tiebreakers.

You don't need to solve the grid-resolution problem in Slice 31b to buy a bike. If a frame only makes the shortlist depending on whether you sample at 1 mm or 2 mm, it is a borderline candidate anyway—not a slam-dunk purchase. You can freeze the code where it is, let it hand you the 3 or 4 frames that clearly clear the bar, and make the final call as a rider rather than a programmer.

---

Your coding agent’s division of labor is fundamentally right, with one important caveat: **it is designing a great exploratory tool, which is slightly different from the fastest path to buying a bike.**

The Krampus XL example proves why you can't just export a spreadsheet of percentages. Two builds with the exact same `57.14%` coverage have completely opposite adjustment ranges (one forward-biased, one rearward-biased). A spreadsheet of summary numbers will hide that. You need to see *where* the adjustment room lives and *which physical stop* cuts it off.

Here is the cleanest way to split the work so you get the answer without building a whole new application.

### 1. What actually belongs in `bikegeo`

You only need two things after the Pareto frontier is computed:

* **Group by frame and size.** Turning 40 rows into 12 frame-and-size groups (with forks nested underneath) is just basic hygiene.
* **A "build diff" and "point inspect" query.** The agent’s proposed primitive—*pick a saddle point, show the reachable hand region, and name the exact physical limit (rail stop, insertion, or cockpit) that blocks what’s missing*—is the single most useful feature you can add. Even better is a direct **A vs. B diff**: given two builds (e.g., Krampus XL + your SID vs. Seven Custom), show only the region where they disagree.

Skip minimax regret, skip custom weighting, and skip the 9-build binary filter. They are just new ways to compress a 2D spatial trade-off back into a single number.

### 2. Web UI vs. CLI + Agent

Don't build both at full fidelity. Match the interface to the job:

* **Use the Web UI only for spatial shape.** Humans read 2D maps much faster than text. If you can already render a saddle map in HTML, adding the single interaction your agent suggested—click a saddle point to see the hand region, and keep that point selected when you switch to another frame—is high leverage. Stop there. Don't build filter panels or complex state management.
* **Use the CLI + Agent for everything else.** Instead of coding web controls for every question ("What if I reuse my SID?", "Which of these 12 frames actually gives me rearward room?"), expose the inspect/diff data via CLI and let the agent query it, summarize the physical differences, and act as your analyst. That saves you days of UI work.

### 3. What belongs in a spreadsheet (or plain Markdown table)

Keep all geometry and fit math *out* of spreadsheets. Only open a spreadsheet—or a 5-row Markdown table—at the very end, once you have narrowed it down to 3 or 4 finalists that all pass your visual sanity check.

At that point, the columns aren't percentages; they are the real-world tiebreakers:

* **What fit freedom does it buy?** (e.g., "+15 mm rearward rail room at my target")
* **Reuses my existing SID fork?** (Yes/No)
* **Handling delta vs. Fenrir** (trail, BB drop, wheelbase)
* **Cost & lead time**

If you want to break out of analysis paralysis, build the CLI inspect/diff command first and run it on just **two** bikes: your best off-the-shelf candidate (like the Krampus XL with your SID) and the custom Seven. Seeing the exact physical difference between those two will immediately tell you whether you even need the web explorer.