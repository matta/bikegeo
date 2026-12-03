# Proposed improvements to `docs/chat/AGENTS.md`

Update `docs/chat/AGENTS.md` so `OUTCOME.md` stays easy to read as raw text, produces small line-based diffs between turns, and keeps empty `TOPIC.md` and `OUTCOME.md` files between threads.

## 1. Require surgical edits to `OUTCOME.md`

Add an explicit editing rule under `## Review the outcome`:

- Edit `OUTCOME.md` surgically: change only the specific bullets, sentences, or sections affected by your turn.
- Do not rewrite, rephrase, or reorder unchanged sections.
- Only reorganize the document when a ruling invalidates its current structure, and explain why in your turn file.
- Before recording the turn, check `git diff --stat -- docs/chat/OUTCOME.md`. If the diff replaces most of the file, narrow it or justify it in your turn file.

## 2. Keep `OUTCOME.md` diff-friendly and readable as raw text

Add a short formatting block under `## Review the outcome`:

- **Use bullet lists, never Markdown tables.** Represent options, scopes, rules, and comparisons as bullets (`- **Label:** ...`) so they read cleanly as raw text and produce small diffs.
- **Keep paragraphs short.** Limit prose paragraphs to 2–3 sentences. When a point accumulates caveats, examples, or rulings across turns, convert it into a short lead sentence followed by bullets rather than appending sentences to one long line.
- **Keep `OUTCOME.md` focused on the current decision.** Put evidence, worked examples, and turn-by-turn rationale in `turnNN.md` and link it, rather than bolting commentary onto `OUTCOME.md` paragraphs.
- **Keep headings stable.** Avoid renaming or renumbering headings across turns unless the topic itself changed.

## 3. Clear `TOPIC.md` and `OUTCOME.md` instead of deleting them

Update `## Start a new topic` and step 3 of `## Start a turn`:

- Under `## Start a new topic`: state that archiving a finished thread deletes the `turnNN.md` files and empties `TOPIC.md` and `OUTCOME.md` to zero bytes rather than deleting them, so both files stay present and ready for the next topic.
- Under `## Start a turn` step 3: change `OUTCOME.md (if present)` to `OUTCOME.md (which may be empty on turn 01)`.

## 4. State the no-tables rule in root `AGENTS.md` too

Matt agreed in [turn01.md](turn01.md#1-promote-the-no-markdown-tables-rule-to-root-agentsmd) to add the rule repo-wide and still restate it briefly in `docs/chat/AGENTS.md`. Today it appears only in `docs/fit-audit/AGENTS.md`, scoped to `fenrir-measurements.md`.

- Add one bullet to root `AGENTS.md` under `## Output Formatting`, which already governs chat output.
- Keep the restatement in the `docs/chat/AGENTS.md` formatting block (section 2).

## 5. Define how a thread closes and how a stray file is handled

The protocol never says who closes a thread or how, so each archive improvised. The fork-scenarios archive deleted `TOPIC.md` and `OUTCOME.md` (`78660d8`). Four minutes later, Matt's editor re-saved the deleted `turn05.md` with new feedback that no agent ever saw ([turn02.md](turn02.md)).

- **Close in ordered commits:** first record pending turn edits, then adopt the outcome (if Matt adopts it), then archive.
- **Archive to a fixed end state:** `docs/chat` keeps `AGENTS.md`, `CLAUDE.md`, and empty `TOPIC.md` and `OUTCOME.md`, with no turn files.
- **Guard against stray files:** at the start of a turn, do not commit a turn file that predates the current topic. Read it and raise it with Matt, since it may hold his unrecorded answers.

## Proposed wording for `docs/chat/AGENTS.md`

Append to step 2 of `## Start a turn`:

```markdown
Do not commit a turn file whose `reviewed` hash predates the commit that set the current `TOPIC.md`. An editor can re-save a file after an archive deletes it. Read it, since it may hold Matt's unrecorded answers, and raise it in your turn.
```

Under `## Review the outcome`, add after the opening paragraph:

```markdown
Edit `OUTCOME.md` surgically so diffs stay readable. Change only the lines affected by your findings, and leave untouched wording, headings, and ordering alone. Only reorganize the document when a decision invalidates its structure, and explain why in your turn file.

Format `OUTCOME.md` for raw-text reading and small diffs:

- Use bullet lists (`- **Label:** ...`), never Markdown tables.
- Keep prose paragraphs to 2–3 sentences. Split growing rules or caveats into a lead sentence and bullets instead of appending to one long line.
- Put evidence, examples, and debate in `turnNN.md` and link it rather than growing `OUTCOME.md` paragraphs inline.
- Before recording the turn, check `git diff --stat -- docs/chat/OUTCOME.md`. If it replaces most of the file, narrow it or justify it in your turn file.

Root `AGENTS.md` bans Markdown tables repo-wide. The rule matters most here, where Matt reviews every turn as a raw diff.
```

Replace `## Start a new topic` with:

```markdown
## Close a thread

Matt decides when a thread is finished. When he asks, an agent closes it in up to three commits:

1. Ask Matt to save and close any thread files open in his editor. Then commit the pending `docs/chat` changes so the final turn and his last answers are in history.
2. If Matt adopts the outcome, apply it where it belongs (a design doc, code, or root `AGENTS.md`) in its own commit.
3. Archive: `git rm` every `turnNN.md` and empty `TOPIC.md` and `OUTCOME.md` to zero bytes. Keep `AGENTS.md` and `CLAUDE.md`. Name the last commit that holds the thread, and where any adopted outcome went, in the commit message.

After archiving, `docs/chat` holds exactly `AGENTS.md`, `CLAUDE.md`, an empty `TOPIC.md`, and an empty `OUTCOME.md`.

## Start a new topic

Keep one active thread in this directory. Matt writes the new `TOPIC.md`. The first reviewer writes `turn01.md` and drafts `OUTCOME.md`. During a turn, agents edit only the current outcome and their own new turn file.
```

Add to root `AGENTS.md` under `## Output Formatting`:

```markdown
Use bullet lists (`- **Label:** ...`), never Markdown tables, in docs and chat replies. Matt reads Markdown as raw text.
```

## Open issues

- `T02-1` (`awaiting Matt`): Where to keep the unrecorded fork-sag feedback in the untracked `docs/chat/turn05.md` before deleting that file. See [turn02.md](turn02.md#1-save-the-stray-fork-sag-feedback).
