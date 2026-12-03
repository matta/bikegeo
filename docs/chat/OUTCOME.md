# Proposed chat protocol (revision 2)

Keep the three-file shape (`TOPIC.md`, `OUTCOME.md`, append-only `turnNN.md`), but give each file one job and add two small mechanisms that make consensus and conflict resolution explicit: a **stance** on every turn and an **open-issues ledger** at the end of `OUTCOME.md`. Drop the bookkeeping that neither mechanism needs.

## Principles

- **What vs. why.** `OUTCOME.md` is the product: what we currently recommend. A turn file is the reviewer's stance and reasons: why it endorses, revised, or objects. This is the article/talk-page split (or diff/commit-message split). A turn names its `OUTCOME.md` edits in one line each and never restates their content; `git diff` shows it.
- **Consensus means no unaddressed objection, not a vote.** Modeled on IETF "rough consensus" (RFC 7282): an objection is settled when it is fixed, withdrawn, or explicitly answered with reasons, not when it is outnumbered.
- **No self-certification.** An agent cannot close an objection by its own edit. A different reviewer (or Matt) confirms the fix.
- **Agreement is a complete turn.** "I verified X and Y and would use this as written" is a successful turn. Agents must not invent changes to justify a turn.
- **Independence before reading the debate.** LLM agents in multi-agent debate tend to drift toward the prevailing view (conformity/sycophancy). Each reviewer forms a judgment from `TOPIC.md` and `OUTCOME.md` before reading prior turns, and endorses only claims it has checked or can see the evidence for.
- **Git is the history.** Files hold current state plus the append-only stance record. Nothing needs to be copied forward.

## Files

- `TOPIC.md` (Matt's): the question, the deliverable wanted, durable constraints, optional `## Steering`.
- `OUTCOME.md`: the current, self-contained deliverable, ending with `## Open issues` (omitted when empty).
- `turnNN.md`: one per turn, append-only. Matt answers questions in place in the latest one.

## Turn steps

1. **Branch:** confirm the branch is `chat`; otherwise stop and report.
2. **Commit pending `docs/chat/` changes** (the previous turn plus Matt's in-place answers) with a plain-language message. This keeps each turn and its human reply in one commit.
3. **Judge first:** read `TOPIC.md` and `OUTCOME.md`, and form your own view of whether the outcome answers the topic.
4. **Then read the record:** all `turnNN.md` files in order, with particular attention to Matt's answers in the latest one. Matt's answers and any steering in the chat prompt override earlier positions.
5. **Verify on the merits:** check the claims the recommendation rests on against the repo or other evidence. Reuse an earlier check only when its inputs still hold. Investigate technical questions yourself; ask Matt only for product, priority, scope, or domain judgment.
6. **Act** with one stance:
   - `endorse`: no material change needed. Wording fixes are allowed and do not change the stance.
   - `revise`: you materially changed the recommendation or a claim it rests on.
   - `object`: you disagree but did not (or could not) fix it in `OUTCOME.md`; record it as an open issue.
7. **Update the ledger** per the rules below.
8. **Write `turnNN.md`** in the format below. Do not commit it or `OUTCOME.md`. Reply in chat with one line.

## Open-issues ledger

One line per live issue at the end of `OUTCOME.md`:

`- **I3** (open | proposed-resolved | awaiting Matt): <the disputed claim>. Raised turn04 (Codex). Settled by: <evidence or decision that would close it>. <Optional one-line positions if disputed.>`

- Any agent may add an issue. IDs are never reused.
- The agent that fixes an issue marks it `proposed-resolved` and cites its turn. A later, different agent confirms by deleting the line (Git keeps it), or reopens it with a reason.
- An agent that believes an issue is wrong argues it in its turn; the issue stays `open` with each side's position in one line.
- An issue still disputed after two different agents have weighed in becomes `awaiting Matt`, with the agents' positions and a recommendation, and is asked as a Matt question in that turn.
- Matt's answer closes it; the next agent applies the answer and deletes the line.

## `turnNN.md` format

```markdown
---
agent: <agent / model name>
reviewed: <short commit hash of HEAD after step 2>
stance: <endorse | revise | object>
steering: <steering from the chat prompt, if any; omit otherwise>
---

# Turn NN

## Assessment

Why this stance, with the evidence checked (cite files, symbols, commands, sources). Distinguish verified facts from hypotheses. Name `OUTCOME.md` edits one line each; don't restate them.

## Issues

One line per issue raised, proposed-resolved, confirmed, or reopened, by ID. Omit if none.

## Questions for the Human in the Loop

### 1. <Short title>

<Self-contained question, with the agents' recommendation and the consequence of choosing otherwise.>

<!-- Your response here. -->

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->
```

An unanswered Matt question from an earlier turn is re-listed in one line linking the original, not re-investigated, unless something it depends on changed.

## Convergence

The thread has converged when the latest material revision of `OUTCOME.md` has been endorsed by at least one agent other than its reviser (Matt may require more, or a different vendor), and the open-issues ledger is empty. An agent says so in its assessment; Matt declares it.

## Changes from the current protocol

- **Dropped:** `in_reply_to` (implied by the number), `status: Refining | Converged` (replaced by `stance` plus the convergence rule), the mandatory `Refinements & Disagreements` and `Open Questions / Next` headings (replaced by the ledger), recording `TOPIC.md` steering in every turn (only chat-prompt steering is otherwise unrecorded), and step 10's re-investigation of every prior open question (replaced by the ledger).
- **Added:** `reviewed` commit (binds an endorsement to a specific version), `stance`, the ledger with its no-self-certification rule, and judge-before-reading-the-debate ordering.
- **Kept:** the `chat` branch guard, the commit-pending-changes step, in-place human answers, the evidence-vs-hypothesis rule, investigating technical questions yourself, and the one-line chat reply.

## Open issues

- **I1** (awaiting Matt): Should any agent edit `OUTCOME.md` (current proposal), or only a designated editor, with reviewers writing turn files only? Raised turn02 (Claude). Asked as turn02 Q1.
- **I2** (awaiting Matt): Is one endorsement from a different agent enough for convergence, or should it require a different vendor or two endorsements? Raised turn02 (Claude). Asked as turn02 Q2.
