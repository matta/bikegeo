# Cross-agent chat protocol

Matt poses a problem in `TOPIC.md`, chooses which agent reviews it each turn, and decides when the outcome has had enough scrutiny. Any agent may improve `OUTCOME.md`. It holds the answer someone could use today. The numbered turn files preserve each reviewer's reasoning and Matt's replies.

## Start a turn

1. Check the branch. Take turns on `chat`. From another branch, offer to create `chat` at the current commit if it is missing. If it exists, offer to move it to the current commit and switch only after verifying that its old tip is reachable from either the current branch (`git merge-base --is-ancestor chat HEAD`) or the repository's main branch (here, `git merge-base --is-ancestor chat main`). Either successful check preserves the old history. If neither succeeds, preserve the branch and offer to switch to it as it stands. Preserve pending work when switching.
2. Check `git status -- docs/chat`. If changes are pending there, commit only those paths with a plain-language subject. This records the previous turn together with any answers or edits Matt made afterward. Do not commit a turn file whose `reviewed` hash predates the commit that set the current `TOPIC.md`. An editor can re-save a file after an archive deletes it. Read it, since it may hold Matt's unrecorded answers, and raise it in your turn.
3. Read `TOPIC.md` and `OUTCOME.md` (which may be empty on turn 01) and form an initial view. Then read the numbered turns in order and apply Matt's answers. His latest prompt takes precedence over earlier steering. Keep any consequential steering given only in chat in this turn so the next reviewer sees it.
4. Check the evidence that matters to your assessment. Reuse earlier checks when their inputs and conclusions still hold. Cite the source of a consequential claim and identify assumptions. Clean up any temporary probes you create.

## Review the outcome

Draft or revise the answer when you can materially improve it. An endorsement is a complete turn. State what you checked and why you would use the outcome as written. Give Matt a reason to request another pass when a specific risk or an unreviewed change warrants one.

Edit `OUTCOME.md` surgically so diffs stay readable. Change only the lines affected by your findings, and leave untouched wording, headings, and ordering alone. Only reorganize the document when a decision invalidates its structure, and explain why in your turn file.

Format `OUTCOME.md` for raw-text reading and small diffs:

- Use bullet lists (`- **Label:** ...`), never Markdown tables.
- Keep prose paragraphs to 2–3 sentences. Split growing rules or caveats into a lead sentence and bullets instead of appending to one long line.
- Put evidence, examples, and debate in `turnNN.md` and link it rather than growing `OUTCOME.md` paragraphs inline.
- Before recording the turn, check `git diff --stat -- docs/chat/OUTCOME.md`. If it replaces most of the file, narrow it or justify it in your turn file.

Root `AGENTS.md` bans Markdown tables in checked-in Markdown files. The rule matters most here, where Matt reviews every turn as a raw diff.

Keep a short `## Open issues` section at the end of `OUTCOME.md` only while material objections or decisions are live. Give each issue a stable ID such as `T04-1` (first issue raised in turn 04). In one line, state the disputed point and what would settle it. Keep the original concern intact when editing the recommendation. Link the relevant turn for evidence, an answer, or a question to Matt.

- If you propose a fix or give evidence that answers an objection, mark it `proposed-resolved` and link your turn. A different reviewer checks the original concern and either removes the line or keeps it open with a specific reason. The original reviewer may also withdraw their objection. Git retains closed items.
- If evidence can settle the dispute, investigate it. If the remaining choice depends on Matt's goals, priorities, or tolerance for uncertainty, mark it `awaiting Matt`. Ask once in your turn, with a recommendation and the consequence of choosing otherwise. When evidence runs out, ask what assumption to proceed under if the choice matters. Link to a pending question until Matt answers. Apply his decision and remove the issue.

## Record the turn

Write the next `turnNN.md` (`turn01.md` for the opener) with this front matter and a brief assessment.

```yaml
---
agent: <agent or model>
reviewed: <short HEAD hash after the initial commit check>
stance: <endorse | revise | object>
---
```

Use `revise` for a draft or material change, including one that leaves an objection open. Use `object` for a material objection when you leave the recommendation in place. Otherwise use `endorse`. The hash identifies the input you reviewed. Explain the reason for your stance once. Refer to an issue by ID where it bears on that reason. Git shows the edits.

End the turn with questions for Matt in this shape, so he can answer in place the same way in every turn. Keep the general feedback prompt even when there are no questions, so Matt can steer an endorsement-only turn.

```markdown
## Questions for Matt

### 1. <Short title>

<Self-contained question, with your recommendation and the consequence of choosing otherwise.>

<!-- Your response here. -->

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->
```

Leave your turn and outcome edits uncommitted. Reply in chat with one line.

## Close a thread

Matt decides when a thread is finished. When he asks, an agent closes it in up to three commits:

1. Ask Matt to save and close any thread files open in his editor. Then commit the pending `docs/chat` changes so the final turn and his last answers are in history.
2. If Matt adopts the outcome, apply it where it belongs (a design doc, code, or root `AGENTS.md`) in its own commit.
3. Archive: `git rm` every `turnNN.md` and empty `TOPIC.md` and `OUTCOME.md` to zero bytes. Keep `AGENTS.md` and `CLAUDE.md`. Name the last commit that holds the thread, and where any adopted outcome went, in the commit message.

After archiving, `docs/chat` holds exactly `AGENTS.md`, `CLAUDE.md`, an empty `TOPIC.md`, and an empty `OUTCOME.md`.

## Start a new topic

Keep one active thread in this directory. Matt writes the new `TOPIC.md`. The first reviewer writes `turn01.md` and drafts `OUTCOME.md`. During a turn, agents edit only the current outcome and their own new turn file.
