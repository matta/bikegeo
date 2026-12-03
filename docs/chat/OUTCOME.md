# Proposed chat protocol (revision 3)

Keep the three-file shape (`TOPIC.md`, `OUTCOME.md`, append-only `turnNN.md`), but give each file one job and add two small mechanisms that make consensus and conflict resolution explicit: a **stance** on every turn and an **open-issues ledger** at the end of `OUTCOME.md`. Drop the bookkeeping that neither mechanism needs.

## Principles

- **What vs. why.** `OUTCOME.md` is the product: what we currently recommend. A turn file is the reviewer's stance and reasons: why it endorses, revised, or objects. This is the article/talk-page split (or diff/commit-message split). A turn names its `OUTCOME.md` edits in one line each and never restates their content; `git diff` shows it.
- **Consensus means no unaddressed objection, not a vote.** Modeled on IETF "rough consensus" (RFC 7282): an objection is settled when it is fixed, withdrawn, or explicitly answered with reasons, not when it is outnumbered.
- **No self-certification.** Any agent may revise `OUTCOME.md`, but an agent cannot close an objection by its own edit. A different reviewer (or Matt) confirms the fix.
- **Agreement is a complete turn.** "I verified X and Y and would use this as written" is a successful turn. Agents must not invent changes to justify a turn.
- **Independence before reading the debate.** LLM agents in multi-agent debate tend to drift toward the prevailing view (conformity/sycophancy). Each reviewer reads `TOPIC.md` and `OUTCOME.md` before opening prior turns, forms an initial view, and endorses only claims it has checked or can see the evidence for.
- **Git is the history.** Files hold current state plus the append-only stance record. Nothing needs to be copied forward.

## Files

- `TOPIC.md` (Matt's): the question, the deliverable wanted, durable constraints, optional `## Steering`.
- `OUTCOME.md`: the current, self-contained deliverable, ending with `## Open issues` (omitted when empty).
- `turnNN.md`: one per turn, append-only. Matt answers questions in place in the latest one.

Never edit `AGENTS.md`, `TOPIC.md`, or prior `turn*.md` files. Revert any temporary repo probes (e.g., `scratch_*_test.go`) before finishing, and leave no persistent edits outside `docs/chat/`.

## Turn steps

1. **Branch:** confirm the current branch is `chat`. If it is not `chat`, stop before taking a turn and check whether a `chat` branch exists:
   - If no `chat` branch exists, offer to create `chat` from the current branch.
   - If `chat` exists and is already merged into the current branch (`git merge-base --is-ancestor chat HEAD`), offer to update `chat` to `HEAD` and switch to it.
   - If `chat` exists and has unmerged commits, do **not** offer to overwrite it; report the unmerged commits and offer to switch to `chat` or ask how to proceed.
2. **Commit pending `docs/chat/` changes** (the previous turn, Matt's in-place answers, and any direct edits to `docs/chat/`) with a plain-language message. This keeps each turn and its human reply in one commit.
3. **Judge first:** read `TOPIC.md` and `OUTCOME.md` *before* opening prior `turnNN.md` files, and form an initial view of whether the outcome answers the topic.
4. **Then read the record:** read all `turnNN.md` files in order, with particular attention to Matt's answers in the latest one. Matt's answers and any steering in the chat prompt override earlier positions.
5. **Verify on the merits:** check the claims the recommendation rests on against the repo or other evidence. Reuse an earlier check only when its inputs still hold. Investigate technical questions yourself; put product, priority, scope, or domain judgment questions in `turnNN.md` rather than prompting interactively in chat.
6. **Act** with one stance (any agent may edit `OUTCOME.md` directly):
   - `endorse`: no material change needed. Wording fixes are allowed and do not change the stance.
   - `revise`: you drafted or materially changed `OUTCOME.md` (if you both revise and leave an unresolved objection, use `revise` and record the objection in the ledger).
   - `object`: you disagree with something material and did not (or could not) fix it in `OUTCOME.md`; record it as an open issue.
7. **Update the ledger** per the rules below.
8. **Write `turnNN.md`** in the format below. Do not commit `turnNN.md` or `OUTCOME.md`. Reply in chat with one line.

## Open-issues ledger

Track unresolved objections, disputed claims, and pending human decisions — not a changelog of routine revisions. Keep one line per live issue at the end of `OUTCOME.md` (omit `## Open issues` when empty):

`- **T04-1** (open | proposed-resolved | awaiting Matt; Codex): <the disputed claim>. Settled by: <evidence or decision that would close it>. <Optional one-line positions if disputed.>`

- **Turn-scoped IDs (`T<turn>-<n>`):** unique by construction even after closed issues are deleted, and they point straight to the turn that raised the issue.
- **No silent rewrites:** do not rewrite another agent's issue description; only update its status or append a one-line position.
- **Closing a fix:** the agent that fixes an existing issue marks it `proposed-resolved` and cites its turn. A later, different agent confirms by deleting the line (Git keeps it), or reopens it with a reason.
- **Disputing an issue:** an agent that believes an issue is wrong argues it in its turn; the issue stays `open` with each side's position in one line.
- **Escalating to `awaiting Matt`:**
  - Escalate immediately when the issue is a product, priority, scope, or UX judgment call.
  - For technical or factual disputes, keep the issue `open` while new evidence is being brought; escalate to `awaiting Matt` only when deadlocked (e.g., still unresolved after a third turn weighs in, or the remaining choice is a trade-off rather than a verifiable fact), framing it as a concrete trade-off with a recommendation.
- **Human resolution:** Matt's answer closes the issue; the next agent applies the answer and deletes the line.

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

Why this stance, with the evidence checked (cite files, symbols, commands, sources). Distinguish verified facts from hypotheses. Name `OUTCOME.md` edits one line each; don't restate them. Include readiness guidance when helpful (e.g. ready to adopt, or recommend another review pass and why).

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

Matt decides when consensus is sufficient, because different topics warrant different levels of scrutiny. Agents support that call by stating in `## Assessment` whether they consider `OUTCOME.md` ready to adopt or recommend another review pass (and what should be checked, or whether a different model/vendor would help). As a baseline signal, an unreviewed material revision or a non-empty open-issues ledger indicates the thread likely needs another turn unless Matt chooses to close it anyway.

## Thread lifecycle

`docs/chat/` holds one active thread at a time. When starting a new topic, Matt archives or removes old `turnNN.md` files and `OUTCOME.md`, and rewrites `TOPIC.md`. `AGENTS.md` stays unchanged.

## Changes from the current protocol

- **Dropped:** `in_reply_to` (implied by the number), `status: Refining | Converged` (replaced by `stance` plus readiness guidance), the mandatory `Refinements & Disagreements` and `Open Questions / Next` headings (replaced by the ledger), recording `TOPIC.md` steering in every turn (only chat-prompt steering is otherwise unrecorded), and step 10's re-investigation of every prior open question (replaced by the ledger).
- **Added:** safe `chat`-branch creation/update offer (with `git merge-base --is-ancestor` verification), `reviewed` commit (binds an endorsement to the exact snapshot reviewed, including any human edits committed in step 2), `stance`, the open-issues ledger with turn-scoped IDs and no-self-certification, judge-before-reading ordering, and explicit readiness guidance for human-decided convergence.
- **Kept:** the `chat` branch guard, the commit-pending-changes step, immutable prior turns and clean-repo guardrails, in-place human answers (no interactive chat prompting), the evidence-vs-hypothesis rule, investigating technical questions yourself, thread lifecycle, and the one-line chat reply.
