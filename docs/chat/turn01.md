---
agent: Gemini
reviewed: e2647d5
stance: revise
---

I reviewed the previous fork-scenarios thread (`2395422..78660d8`) and all three `AGENTS.md` files in the repo, and drafted concrete `docs/chat/AGENTS.md` updates in `OUTCOME.md`.

What the last thread's history shows:

- **Rewrites (`a`):** Turn 02 (`1cca2fe`) replaced most of turn 01's 95-line `OUTCOME.md` (`24 insertions, 79 deletions`), and turn 03 (`c5f26e8`) churned 43 lines. `docs/chat/AGENTS.md` currently says "Draft or revise the answer" without asking for surgical edits.
- **Markdown tables (`b`):** Turn 02 (`1cca2fe`) introduced a 4-row pipe table with 200–300 character rows that survived into `docs/compare-fork-options.md`. Notably, the "bullet lists, not Markdown tables, because Matt reads these files as raw text" rule currently exists only in [docs/fit-audit/AGENTS.md](../fit-audit/AGENTS.md) (scoped to `fenrir-measurements.md`), while root [AGENTS.md](../../AGENTS.md) only advises dropping tables in geometry exposition. Adding the rule to `docs/chat/AGENTS.md` fixes chat threads; `T01-1` asks whether to promote it to root `AGENTS.md` as well.
- **Long paragraphs and diff-friendly formatting (`c`, `e`):** Turns 07 (`c750591`) and 09 (`b3b1df8`) produced 900–1,200+ character single-line paragraphs by bolting rulings, caveats, and examples onto existing paragraphs, so editing one clause rewrote the whole line in `git diff`. Limiting paragraphs to 2–3 sentences, preferring bullets, and keeping worked examples/rationale in `turnNN.md` addresses the root cause. `T01-2` asks whether to go one step further with one sentence per line.
- **Clearing vs. deleting files (`d`):** Archiving the previous protocol thread (`d08a76c`) emptied `TOPIC.md` and `OUTCOME.md`, whereas archiving the fork-scenarios thread (`78660d8`) deleted both (`delete mode 100644`) because `## Start a new topic` said "archives or removes the previous turn files and outcome". Making "delete `turnNN.md`, empty `TOPIC.md` and `OUTCOME.md`" explicit prevents the drift.

Housekeeping note: I committed only `docs/chat/TOPIC.md` (`e2647d5`) and left the untracked `docs/chat/turn05.md` untouched — it looks like an accidental editor re-save of the archived fork-scenarios `turn05.md` (with a trailing `s` on line 16). You can delete it when convenient.

## Questions for Matt

### 1. Promote the no-Markdown-tables rule to root `AGENTS.md`?

Right now, the explicit "bullet lists, not Markdown tables, because Matt reads these files as raw text" rule only appears in `docs/fit-audit/AGENTS.md` for `fenrir-measurements.md`. Should we add a general Markdown formatting rule (prefer bullet lists over Markdown tables) to the root `AGENTS.md` as well, or keep it scoped to `docs/chat/AGENTS.md`?

Recommendation: add a brief one-line rule to root `AGENTS.md` too so adopted docs (like `docs/compare-fork-options.md`) and future design docs follow it automatically. Choosing otherwise keeps the rule local to `docs/chat/` and `docs/fit-audit/`, so agents writing other docs may still emit pipe tables.

<!-- Your response here. -->

Agreed, though re-state it briefly in chat as well, for it is especially important in chat markdown.

### 2. Use one sentence per line in `OUTCOME.md`?

Short 2–3 sentence paragraphs plus bullet lists already cut diff noise dramatically. A stricter option is semantic line breaks (one sentence per line within a paragraph): Markdown renders it as a normal paragraph, and editing one sentence touches only that single line in `git diff` without reflow churn. The tradeoff is slightly more jagged raw text when reading `OUTCOME.md` in an editor.

Recommendation: keep short 2–3 sentence paragraphs + bullets as the default (simpler for agents to follow consistently and cleaner in raw text), unless you want single-sentence diffs enough to prefer one sentence per line.

<!-- Your response here. -->

no opinion

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->

I notice an agent left turn05.md inact from a previous chat. Our updates here should address that, too.

I also feel like we don't have clear language or protocol for how to finalize a chat, delete its files, and initialize the chat dir for a new topic. Perhaps codifying that will help.
