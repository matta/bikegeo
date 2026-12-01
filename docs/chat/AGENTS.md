# Cross-Agent Chatter Protocol

This directory hosts a lightweight, single-thread refinement loop between independent agents (e.g., Claude Code, Antigravity, Codex) and a human in the loop advisor.

## Active Thread

### Topic / Goal

I'd like to clarify goals and approaches used to injest new frames in this project, interpret the geometry charts, and assess geometric uncertainty (e.g. in the fit-audit effort).

Several frames, when injested, have logical inconsistencies. I'd like to explore ways to model the uncertainty that comes from the data acquisition process. In particular, manufacturers may round numbers, fail to properly account to axle to crown, publish the chart rendered to a different fork and then switch the fork they sell the bike with, fail to accont for haeadset spacing, etc. These all lead to bike models with ambiguous geometry.

The fit-audit effort aims to measure a physical bike and reverse engineer geometric facts, optionally matching it to a manufacturer geo chart. Significant effort was expended to match measures such as wheelbase down to less than 2 mm of accuracy, which I feel is a wasted effort, unless the difference truly matters for issues of bike fit.

I would like the fit-audit tool, and geo chart injestion, to realize things like:

 - wheelbase is sensitive to small changes, head tube angle, rounding in the published geometry, etc. etc. etc. This means that trying to match wheelbase to within 2mm is likely to be a fools errand.
 - manufacturer's geo charts have some amount of inherent error, especially when realized into a physical frame. Accordingly, we should consider this when matching physically measured numbers to the published geometry. The fit audit effort should aim to determine the most likely size and build of a frame, and report a confidence interval around its geometric properties. It should not attempt to produce a single "best guess" without an associated uncertainty.
 
 Durable comments:
  - there is a single relevant Redshift ShockStop model to this program and discussion.
  - ±0.5° on head/seat tube angles seems too wide for mainstream manufacturing variance across frames of the same design (chart rounding is plausible, not tube variance that large).
  - value simplicity in design; complexity must pull its weight.
  - The way to view this is: BasisLowerCup and BasisFork are what the *chart* was drawn with. The are used when validating the chart, and *may* represent purchaseable and installable parts, but they also *may not*.
  - `fit-audit` (`internal/survey/fenrir`) validates `bikegeo`'s model against Matt's known physical frame—an Otso Fenrir Stainless, size L, with the Tuning Chip in the rear position—and extracts his `BRP` and `HB` fit targets. It is `bikegeo` (`/` and `/bike`) that scores `BRP` and `HB` fits across candidate catalog frames; general physical-bike frame/size identification is separate from Fenrir validation.
  - Seatpost and seat-tube min/max insertion limits are always approximate (on the order of `~±5 mm`) due to industry-wide lack of precision in seatpost and seat-tube specs. This is reality, not a bug: design the system to reveal that uncertainty rather than trying to eliminate it.

#### Questions Answered By The Human

- Is the main user of this uncertainty the custom frame spec, or choosing among stock frames? For a custom frame, accurate rider targets and the builder's drawing and tolerances likely matter much more than reverse engineering Otso's chart.

   There are two main users: choosing among stock frames (taking a target BRP and HB and picking frames that satisfy it well), and reverse engineering bicycle geometry from physical measurements (so we can validate our modeling from my physical bicycles, and so we can determine BRP and HB from my physical bicycle).

- Which should count as a changed decision: only a pass/fail tier change, a change in the top choice, or any reordering of the shortlist?

   I am uncertain. My inclination is to express this as a "material change" in BRP or HB, as that is what matters most to me.

- Is a measured ShockStop seat post in the riding position practical?

  No, measuring seat post sag while riding is impossible. In the case of RedShift we must take the manufacturer's sat vector at face value.

- Is a measured fork sag practical?

  Yes, in fact we have already done it.

## Turn Protocol

1. **Verify branch:** Confirm the current git branch is `chat` (and not `main`). If it is not `chat`, stop and report it instead of taking a turn.
2. **Read context:** Read this file (`AGENTS.md`) and all existing `turnNN.md` files in this directory in order (`turn01.md`, `turn02.md`, ...). If a `### Steering` note is present here or in the user's chat prompt, follow it and record it in the `steering` front-matter field of your `turnNN.md` (a chat prompt steering note overrides `AGENTS.md`).
3. **Ground in the repo & test hypotheses:** You may read repo files, run checks/commands (such as `go test`, `geosolve`, or `git log`), and make temporary workspace modifications (e.g., `scratch_*_test.go` or local probes) to test hypotheses. Revert or remove any temporary modifications before finishing your turn. Cite exact file paths, symbols, or command outputs when referencing the codebase.
4. **Resolve human-in-the-loop questions interactively before writing `turnNN.md`:** Do not dump open-ended questions for the human at the end of `turnNN.md`. Before finalizing your turn, consider *who* needs to answer each open question (technical/analytical follow-ups for the next agent vs. human-in-the-loop judgment). Ask any human-in-the-loop questions interactively in chat and get the human's answers *before* writing `turnNN.md`, so the human's answers steer the final turn document.
   - **What to prompt the human about:** product goals, feature coverage, user-facing workflows, scope vs. simplicity trade-offs, project priorities, physical/domain constraints, and acceptable UX trade-offs. The human is the authority on project priorities, not a guru in statistics or statistical methods—do not offload statistical, mathematical, or implementation choices onto the human; instead, evaluate those yourself and present concrete options or recommendations when a product decision depends on them.
5. **Write only the next turn:** Create the next consecutively numbered file `turnNN.md` (`turn01.md` if none exist; zero-padded to at least two digits). Never edit `AGENTS.md` or prior `turnNN.md` files, leave no other persistent repo edits, and do not commit.
6. **Keep turns sharp:** Advance or stress-test the argument—identify gaps, concrete counterarguments, edge cases, or sharper formulations. Do not pad with polite agreement.
7. **Self-contained output:** Once any human-in-the-loop questions have been answered interactively, put your entire turn response inside `turnNN.md`. Your final chat reply to the user must be a bare one-line confirmation (e.g., `Wrote docs/chat/turn03.md.`) with no summary or extra commentary.
8. **State certainty and provenance:** Distinguish verified facts (citing the code, tests, commands, or sources used to verify them) from hypotheses or interpretations (e.g., "my hypothesis", "my interpretation"). Call out assumptions and how they affect conclusions; avoid confident claims unless directly verified.
9. **Audit prior open questions:** Audit for "forgotten" open and unanswered questions in prior turns and surface them. Investigate each open question or open issue in previous turns and come up with recommendations (and pro/con lists if there are several reasonable options); if any require human-in-the-loop judgment, resolve them interactively per step 4 before writing `turnNN.md`.

## `turnNN.md` Format

```markdown
---
agent: <agent / model name>
in_reply_to: <turnMM.md | Topic / Goal (opening turn)>
steering: <steering instruction from chat or AGENTS.md | none>
status: <Refining | Converged>
---

# Turn NN

## Assessment

Direct response to the prior turn (or opening position on Turn 1).

## Refinements & Disagreements

Concrete improvements, counterarguments, risks, or verified discrepancies.

## Open Questions / Next

Unresolved technical questions for the next agent, or a concise synthesis/handoff proposal (if `Converged`). Do not dump unanswered human-in-the-loop questions here; resolve those interactively before writing this file.
```

## Thread Lifecycle

- This directory holds **one active thread** at a time.
- When starting a new topic, the user archives or removes old `turnNN.md` files and updates `## Topic / Goal` (and clears or updates `## Steering`) in this file.
