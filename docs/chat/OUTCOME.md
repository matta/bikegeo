# Proposed improvements to `docs/chat/AGENTS.md`

Update `docs/chat/AGENTS.md` so `OUTCOME.md` stays easy to read as raw text, produces small line-based diffs between turns, and keeps empty `TOPIC.md` and `OUTCOME.md` files between threads.

## 1. Require surgical edits to `OUTCOME.md`

Add an explicit editing rule under `## Review the outcome`:

- Edit `OUTCOME.md` surgically: change only the specific bullets, sentences, or sections affected by your turn.
- Do not rewrite, rephrase, or reorder unchanged sections.
- Only reorganize the document when a ruling invalidates its current structure, and explain why in your turn file.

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

## Proposed wording for `docs/chat/AGENTS.md`

Under `## Review the outcome`, add after the opening paragraph:

```markdown
Edit `OUTCOME.md` surgically so diffs stay readable. Change only the lines affected by your findings, and leave untouched wording, headings, and ordering alone. Only reorganize the document when a decision invalidates its structure, and explain why in your turn file.

Format `OUTCOME.md` for raw-text reading and small diffs:

- Use bullet lists (`- **Label:** ...`), never Markdown tables.
- Keep prose paragraphs to 2–3 sentences. Split growing rules or caveats into a lead sentence and bullets instead of appending to one long line.
- Put evidence, examples, and debate in `turnNN.md` and link it rather than growing `OUTCOME.md` paragraphs inline.
```

Replace `## Start a new topic` with:

```markdown
## Start a new topic

Keep one active thread in this directory. When archiving a finished thread, delete the `turnNN.md` files and empty `TOPIC.md` and `OUTCOME.md` rather than deleting them, so both files stay ready for the next topic. During a turn, agents edit only the current outcome and their own new turn file.
```

## Open issues

- `T01-1` (`awaiting Matt`): Whether to also add the "bullet lists, never Markdown tables" rule to the root `AGENTS.md` (currently it only lives in `docs/fit-audit/AGENTS.md` for `fenrir-measurements.md`) — see [turn01.md](turn01.md#1-promote-the-no-markdown-tables-rule-to-root-agentsmd).
- `T01-2` (`awaiting Matt`): Whether to also adopt one sentence per line (semantic line breaks) in `OUTCOME.md` for single-sentence diffs — see [turn01.md](turn01.md#2-use-one-sentence-per-line-in-outcomemd).
