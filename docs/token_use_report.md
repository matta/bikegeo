# Antigravity Token Use: 2026-12-12 (bikegeo)

## Bottom line

Review guidance wasn't the biggest cost. **The cost came from context size × number of turns**, and three habits drove it:

1. **Long sessions that did planning, implementation, *and* orchestration.** One Phase 2 conversation alone used **87M tokens (25% of the day)**. It ran 328 turns from 3 user messages, and 114 of those turns carried more than 350k tokens of context.
2. **A review → fix → re-review loop on every commit, with no stopping rule.** 35 review subagents used **104M tokens (30%)** and produced 42% of all output tokens. In Phase 3, the per-commit loop was about 45% of the phase's cost. Autonomous orchestration itself was cheap. The guidance asks for reviews at phase checkpoints. Your in-session instructions ("review after each commit", "double adversarial review") made them run per commit, and the falsification skill's open-ended "be thorough, additive" mandate has no severity bar that ends the loop.
3. **Review rituals pointed at the wrong things.** Some reviews added floating-point guards, and later commits deleted them (`af042d8`, `b265266`). Three code-review passes ran over prose edits to SKILL.md. Seven reviewers ran at the xhigh tier (46M).

**The guidance changed four times today, and most of the expensive review behavior came from versions you have since fixed.** Before 16:31, AGENTS.md said "Validate the full exposed domain… including extremes", and the falsification skill said "stress the widest and most degenerate inputs". That wording invited the floating-point churn. After the 16:58 threat model, review subagents cost about half as much each (1.7M vs 3.2–3.7M). The problems still in today's guidance are the missing stop rule, the mandatory fresh-context handoff, and the per-commit cadence you asked for in session. See [Guidance timeline](#guidance-timeline).

Your geometry correctness comes mostly from deterministic oracles (geosolve, coverage dominance, v2 differential checks), not from LLM review. Spend the review budget once per phase, on geometry and sign conventions, and let tests carry the rest.

---

## Guidance timeline

The guidance commits (`git log -- AGENTS.md .agents/skills docs/TESTING.md`) mapped to the work that ran under each version. Token figures are by conversation start time, so they're approximate.

- **07:37 `e660df9`:**
  - **Guidance in force:** Single **bikegeo-review** skill: "start from your normal, *thorough* code review—everything…" plus line-by-line, callers, conventions, tests, SVG, and docs passes, all in one review. AGENTS.md: **"Validate the full exposed domain… including extremes"**, and new: "After **every** Go code change: go vet && go test"
  - **Work under it:** Phase 2 (07:40–10:51) with per-commit reviews you asked for at 08:10; the 12:03 phase-2 review and skill design discussion; the 13:17 skill rewrite
  - **Top-level:** 120M (4)
  - **Review subagents:** 35M (11, ≈3.2M each; 4 of them reviewed prose)
  - **Implementer subagents:** — (Phase 2 implemented inline)
- **14:13 `a006255`:**
  - **Guidance in force:** Split into **architecture / falsification / simplification**. Falsification: **"additive… do not narrow"** and **"Permitted extremes: stress the widest and most degenerate inputs that validation actually allows"**. AGENTS.md Workflow: one pass at a time, "resolving any actionable findings" before the next pass, recommend rather than auto-run. 14:17: per-phase review checkpoints added to TAKE_FROM_V2
  - **Work under it:** `findings_gemini` fixes (14:20) and Phase 3 start (15:30). You asked for review between every commit (15:56) and a double adversarial review (16:15). All 7 xhigh reviewers ran in this window
  - **Top-level:** 39M (5)
  - **Review subagents:** 44M (12, ≈3.7M each)
  - **Implementer subagents:** 30M (9)
- **16:31 `25c722f`:**
  - **Guidance in force:** First correction: "realistic inputs rather than synthetic floating-point extremes"
  - **Work under it:** Phase 3 continues; you said "tilting at windmills" at 16:33
  - **Top-level:** 6M
  - **Review subagents:** 10.5M (3)
  - **Implementer subagents:** 7M (2)
- **16:58 `8216330`:**
  - **Guidance in force:** Full **floating-point threat model** in AGENTS.md and all three skills
  - **Work under it:** 17:29 `af042d8` removed the earlier synthetic guards; at 17:31 you stopped double reviews; per-commit falsification continued to 19:09; 18:54 arch + simplification passes
  - **Top-level:** 2M
  - **Review subagents:** 15M (9, **≈1.7M each**)
  - **Implementer subagents:** 33M (8)

What this shows:

- **The float churn was caused by the guidance, and the guidance has fixed it.** "Validate the full exposed domain" (AGENTS.md, from 07:37) and "Permitted extremes" (falsification skill, from 14:13) told reviewers to hunt for extremes. The guards in `de7c12d`, `d4045ad`, `8b95cc4`, and `047479e` landed under those rules, and `af042d8` and `b265266` removed them after the 16:31 and 16:58 corrections.
- **Review got cheaper once the threat model landed.** Reviewers after 16:58 averaged ≈1.7M against ≈3.2–3.7M before. Part of that also comes from moving off xhigh and stopping double reviews.
- **Some problems survived every revision.** These are still in today's skills:
  - the "additive… do not narrow" mandate with no stop rule;
  - "resolving any actionable findings", which leaves "actionable" undefined, so nits count;
  - the forced fresh-subagent handoff;
  - "after **every** Go code change".
- **The per-commit cadence never came from checked-in guidance.** It came from your in-session instructions, which went against the AGENTS.md "recommend rather than auto-run" and TAKE_FROM_V2 per-phase checkpoints added at 14:13–14:17.
- **The biggest single cost (Phase 2, 87M) came before the review split.** It was mostly about context length, not review wording.

---

## The numbers

> [!NOTE]
> Source: `transcript_full.jsonl` for every conversation active 2026-12-12 local time. That's 68 conversations, with one forked duplicate removed and this conversation excluded. Token counts are per model turn, as the harness reports them. I don't know how Antigravity weights cache reads against quota, so I give raw totals and shares.

- **Model turns:** 2,367
- **Total tokens processed:** **~346M**
- **Cache-read input:** 343M (**94%**)
- **Fresh input:** 20M (6%)
- **Output:** 2.8M (<1%)
- **Commits today:** 42 (11 of them, 19:20–20:22, have no Antigravity transcript)

Because 94% of tokens are cached context re-sent on every turn, **cost ≈ Σ(context size per turn)**. You can cut it in only two ways: fewer turns in large contexts, or smaller contexts.

### By workstream (approximate; subagents assigned by time window)

- **Phase 3 (orchestrated, 15:30–19:10):**
  - **Tokens:** 124M
  - **Conversations:** 32
  - **Notes:** ~13 commits, ≈ 9.5M per commit
- **Phase 2 (07:40–10:51):**
  - **Tokens:** 119M
  - **Conversations:** 8
  - **Notes:** 7 commits, ≈ 17M per commit
- **`findings_gemini` fixes (14:20–15:28):**
  - **Tokens:** 52M
  - **Conversations:** 13
  - **Notes:** 5 findings, implementer plus reviewer per finding
- **Guidance/skill rewriting and reviews of it:**
  - **Tokens:** 46M
  - **Conversations:** 9
  - **Notes:** Meta work on the review skills themselves
- **Other small tasks:**
  - **Tokens:** 6M
  - **Conversations:** 6
  - **Notes:** Commits, cleanups, status checks

### By role

- **Top-level (you talking to it):**
  - **Conversations:** 14
  - **Tokens:** 172M
  - **Share:** 50%
  - **Output:** 0.9M
- **Review subagents:**
  - **Conversations:** 35
  - **Tokens:** 104M
  - **Share:** 30%
  - **Output:** **1.17M**
- **Implementation subagents:**
  - **Conversations:** 19
  - **Tokens:** 69M
  - **Share:** 20%
  - **Output:** 0.57M

### Most expensive single conversations

- **[Phase 2 /grill-me](conversation://b1e9289b):**
  - **Tokens:** 87M
  - **Turns:** 328
  - **Peak context:** 512k
  - **What happened:** Planned, implemented (153 edits, 230 file reads), and orchestrated 7 per-commit reviews in one context
- **[Phase 3](conversation://0b701e7f):**
  - **Tokens:** 34M
  - **Turns:** 167
  - **Peak context:** 505k
  - **What happened:** Orchestrator, 29 subagents, plan-mode cycles, 12 steering messages
- **[Phase 2 review → findings_gemini](conversation://73fc46f6):**
  - **Tokens:** 21M
  - **Turns:** 67
  - **Peak context:** 510k
  - **What happened:** Read whole v2 Rust files (3,700 lines) plus the post-mortem, then 8 rounds of design discussion in the same context
- **[Review skill rewrite](conversation://b3b69f6f):**
  - **Tokens:** 12M
  - **Turns:** 97
  - **Peak context:** 197k
  - **What happened:** Rewrote skills, then ran arch, falsification, and simplification review subagents over the prose

### Phase 3 breakdown

The Phase 3 orchestrator ([0b701e7f](conversation://0b701e7f)) and every subagent it started, grouped by whether the work would have happened without your 15:56 "code review between each commit":

- **Orchestrator: planning, plus commits 1–3 written inline before 15:56:**
  - **Tokens:** 14.3M
  - **Needed without per-commit review?:** Yes, but inline implementing made it bigger
- **Orchestrator: the rest (sending out work and reading results):**
  - **Tokens:** 19.8M
  - **Needed without per-commit review?:** Partly. About 8M went to sending out and reading 20 review-related subagents
- **Implementer subagents, commits 4–8:**
  - **Tokens:** 34.3M
  - **Needed without per-commit review?:** Yes
- **Phase-end architecture and simplification reviews, plus their cleanup:**
  - **Tokens:** 5.9M
  - **Needed without per-commit review?:** Yes
- **Per-commit review loop (20 subagents: reviews, fixups, re-reviews, polish):**
  - **Tokens:** **47.8M**
  - **Needed without per-commit review?:** **No**
- **…of which the double adversarial reviews:**
  - **Tokens:** 15.6M
  - **Needed without per-commit review?:** No
- **Total:**
  - **Tokens:** **≈122M**

Without the per-commit loop, Phase 3 comes to about 34M implementers + 6M phase-end review + 26M orchestrator ≈ **66M, about half**. A middle option, one review per commit with no fixup re-reviews or double reviews, comes to roughly 95–100M.

The orchestrator saving is the softest figure. It subtracts about 0.4M for each review subagent sent out and read back. It ignores the fact that review reports also made every later orchestrator turn more expensive, so the real saving is probably somewhat larger. Some implementer tokens also went into guards that `af042d8` later removed, and those aren't counted as savings.

---

## Root causes

### 1. Long-lived contexts (the biggest lever, independent of guidance version)
- In the Phase 2 session, the average turn carried **~260k tokens**. Full reads of 700–1,550-line files (`internal/web`, `internal/query`, compare/bike pages, 30–40 KB each) stayed in context for every later turn.
- The orchestrator implemented work itself while also orchestrating reviews, so its context never shrank. Every subagent result and every `go test` output piled on top.
- The 73fc46f6 review kept 500k of v2 source in context through 8 later discussion turns about review-skill design.

### 2. Per-commit review loops with no exit criterion
- In Phase 3, the per-commit loop cost 47.8M in subagents plus about 8M in orchestrator turns. That's about 45% of the phase's ≈122M (see [Phase 3 breakdown](#phase-3-breakdown)).
- One Phase 3 commit (Commit 3) went through **review → fixup → re-review → polish → double-review A (pro) → double-review B (inherit)**: six subagents for one small change. Commits 4, 6, and 7 each followed similar 3–5-subagent cycles.
- The falsification skill tells the reviewer to be exhaustive ("additive… do not narrow… full judgment"), and its report section asks for nits. Reviewers almost always return *something*. With no rule such as "fix only Confirmed high/medium", each nit set off a fixup and then a re-review.
- The project guidance ([AGENTS.md](../AGENTS.md) Workflow and the per-phase **Review:** lines in [TAKE_FROM_V2.md](TAKE_FROM_V2.md#L65-L84)) is already phase-gated and moderate. **The per-commit cadence came from in-session instructions**, not from the checked-in guidance.

### 3. Reviews that produced negative work
- `8b95cc4` ("pin exact extreme-angle remainders"), `d4045ad`, and `047479e` added guards and tests in response to falsification findings. Then `af042d8` ("Remove synthetic floating-point guards and tests outside physical scale") and `b265266` ("Simplify redundant Phase 3 guards…") removed them. You paid for each of those lines three times: review, implement, remove.
- These guards landed under "Validate the full exposed domain" and "Permitted extremes" (both since replaced). The 16:58 floating-point threat model fixes the most common source of this. Keep it.

### 4. Forced fresh-context handoffs and duplicated reads
- [review-falsification](../.agents/skills/review-falsification/SKILL.md#L10) (and its siblings) *require* a fresh subagent whenever the code was written in the current conversation. Each reviewer then re-reads AGENTS.md, the skill, the diff, and surrounding files from zero. Typical cost: 25–33 turns and 100–230k peak context, so **3–7M tokens per review even for a 2-file diff**.
- Orchestrator-written subagent prompts told reviewers to "first read AGENTS.md", which the harness already injects as a user rule. That's a duplicate read every time.

### 5. Model tier choices
- Seven reviewers ran at **xhigh** (46M, 13% of the day) on small diffs. Many implementers ran at tiered-high. For diff-sized review, medium is enough. Save the top tier for the once-per-phase geometry review.

### 6. Meta-work
- About 46M tokens (13%) went to designing, rewriting, and *code-reviewing* the review skills. Three code-review passes on prose diffs don't fit the task. One read-through by you does that job better.

### 7. Always-on guidance (minor)
- [AGENTS.md](../AGENTS.md) is ~2,800 words (~3.7k tokens). Across 2,367 turns it costs roughly 9M tokens, **under 3%**. Trimming it is worth doing for clarity, not for quota. It already has no ALL-CAPS boosters or reasoning scaffolds.

---

## Assessment against the Claude Code checklist

- **Emphatic boosters:**
  - **Status in this repo:** ✅ None in AGENTS.md or skills (orchestrator-written subagent prompts use MUST/NEVER)
  - **Action:** None
- **Reasoning scaffolds:**
  - **Status in this repo:** ✅ None
  - **Action:** None
- **Verification rituals:**
  - **Status in this repo:** ⚠️ "After **every** Go code change: `go vet && go test`" makes agents run tests 10–28× per session, and each output stays in context
  - **Action:** Change to "before reporting done or committing"
- **Goals, not micro-steps:**
  - **Status in this repo:** ⚠️ Review skills are mostly goal-shaped, but missing the *end state* ("stop when…")
  - **Action:** Add a severity bar and stop rule
- **Narrow skill triggers:**
  - **Status in this repo:** ⚠️ Falsification trigger includes "when reviewing bug fixes and settled logic", which is broad
  - **Action:** Trigger only on explicit request or a phase checkpoint
- **Mandatory planning:**
  - **Status in this repo:** OK. /grill-me and plan mode were your choice and proportionate for phases
  - **Action:** None
- **Final checks over per-step gates:**
  - **Status in this repo:** ❌ Per-commit adversarial review is exactly the anti-pattern
  - **Action:** **Biggest change: review once per phase**
- **MCP tools:**
  - **Status in this repo:** N/A: no project MCP servers involved
  - **Action:** None
- **Rigid role mandates:**
  - **Status in this repo:** ❌ Skills mandate a fresh subagent for self-authored changes
  - **Action:** Make it optional; inline review is fine for small diffs
- **Duplicated lookups:**
  - **Status in this repo:** ❌ Reviewers re-read AGENTS.md and whole files
  - **Action:** Pass the diff plus the file list; drop "read AGENTS.md"

---

## Recommendations (ranked by expected savings)

### A. Orchestrate autonomously, but keep the orchestrator thin (largest saving, no guidance change needed)
- **Keep orchestrating whole phases.** You don't need to drive each commit by hand. Without the per-commit review loop, orchestrated Phase 3 would have cost ≈5M per commit (see [Phase 3 breakdown](#phase-3-breakdown)), close to the ≈4M a hand-driven session per commit would cost. The ≈1M difference buys you not having to type "next" after every commit.
- **Don't let the orchestrator implement.** It should plan, send each commit to an implementer subagent, read the result, and commit. Its context then grows by a report per commit, not by every file read, edit, and `go test` output. Phase 2 implemented inline in one context (87M for 7 commits). The Phase 3 orchestrator also wrote commits 1–3 itself before handing work to subagents.
- **Start the orchestrator after planning.** Plan in one conversation, write the plan to `TAKE_FROM_V2.md` or an artifact, then start a fresh orchestrating conversation from the written plan. Phase 3's planning reads cost 10M, and the orchestrator carried them through every later turn. Use `/compact` when a session passes ~150k.
- Large files (1,000+ lines in `internal/web`, `internal/query`) make every full read expensive. Splitting them is optional, but it pays back in every session.

### B. Make review a phase-end check with an exit criterion
Proposed edits (not applied):

- **AGENTS.md Workflow:** replace "resolving any actionable findings" with an explicit bar, and add: "Review at the checkpoints in TAKE_FROM_V2.md only; never per commit unless Matt asks. Fix Confirmed high/medium findings; list nits and Plausible findings for Matt instead of fixing them. Re-review a fix only when it addressed a high-severity finding."
- **Review skills:**
  - Replace the "additive… do not narrow" paragraph with a bounded goal: "Report the few findings most likely to be real defects; stop when further probing is unlikely to find high or medium issues."
  - Change the delegation sentence from *must delegate* to *may delegate when the diff is large or you authored it in a long session*.
- **Falsification focus for this project:** point it at what you care about. That means geometry and sign conventions, coordinate frames, cross-command parity (`coverage` ↔ `bike` ↔ `compare`), and oracle integrity. Not input validation trivia.

### C. Put correctness into oracles, not reviews
- You want to *know* the geometry is right. Deterministic checks give that knowledge permanently, for ~3 seconds per run: v2 differential tests, `cmd/geosolve` reproducing Fenrir measurements, coverage dominance, and the planned URDF oracle. An LLM review gives a one-time opinion at 3–7M tokens.
- When a review finds a real geometry bug, ask for a **test that would have caught it**, and skip the re-review.

### D. Right-size models
- Implementers: medium tier for mechanical changes. Reviewers: medium for diffs, and high (not xhigh) for the one phase-end geometry review. Use xhigh only when you're debugging something stuck.

### E. Smaller items
- Change "after **every** Go code change" to "before reporting done or committing" (`make pre-commit` already covers it).
- Don't run code-review skills on prose. For skill and AGENTS.md edits, [UPDATING_AGENTS.md](UPDATING_AGENTS.md) plus your own read is enough.
- Batch tiny tasks ("commit X with a sensible message") into the session that did the work, so a fresh context doesn't re-read the diff.

### Rough estimate

Assume both phases had used a thin autonomous orchestrator, one phase-end review, and no per-commit reviews:

- **Phase 3:** about **66M instead of ~122M**. This comes from the [Phase 3 breakdown](#phase-3-breakdown).
- **Phase 2:** 7 commits at Phase 3's ≈5M per commit, plus a phase-end review, comes to about **40–45M instead of ~119M**. This is an extrapolation.
- **Together:** about **105–110M instead of ~243M**, a little over 2× less. These are estimates from today's transcripts, not measurements.

---

## Did the stricter guidance pay off?

Partly. The Phase 2 review ([findings_gemini.md](findings_gemini.md)) found real structural problems: wire serialization in core layers, unsealed `fit.Build` invariants, and lost submitted-build fit evaluation. Those were worth one high-tier pass. The per-commit falsification loops in Phase 3 mostly produced edge-case guards that were later deleted. **Keep the phase-end architecture review and drop the per-commit adversarial loop.**
