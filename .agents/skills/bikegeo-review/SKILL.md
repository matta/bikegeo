---
name: bikegeo-review
description: Review bikegeo changes thoroughly—combining a general code review (design, clarity, idioms, missing cases, security, I/O) with adversarial probing for bugs, regressions, input coupling, boundary types, weakened guarantees, modeling fidelity, and missing tests. Use whenever the user asks to review code changes (a diff, commit, commit range, or branch), and for any request for an adversarial review or a review of geometry, API invariants, or verification gaps.
---

# bikegeo Code Review

Review the target the user names. When they leave the target open, inspect `git status --short --untracked-files=all` and `git diff main...HEAD`:

- **`git diff main...HEAD` is non-empty:** review `git diff main...HEAD`, plus any `git diff --cached`, `git diff`, and relevant untracked files.
- **No commits beyond `main`, with uncommitted changes:** inspect `git diff --cached` for staged changes, `git diff` for unstaged changes, and the contents of relevant untracked files.
- **No commits beyond `main`, and clean:** review the current tip commit with `git show HEAD`.

State which target you reviewed.

When the user asks for an independent or fresh-context review, delegate to a reviewer with no inherited conversation history. Pass the repository location, the review target, and the user's constraints. Ask the reviewer to read `.agents/skills/bikegeo-review/SKILL.md`, inspect the changes directly, and return their findings.

Read the full diff, the surrounding code in all touched files, any applicable design contracts (`docs/V2_CHARTER.md`, `AGENTS.md`, package doc comments), and any relevant domain source records (`internal/catalog/*.md`, `v2/data/*.toml`).

## Find candidates

Start from your normal, thorough code review—everything you would ordinarily check (such as bugs, missing cases, design, clarity, idioms, dead code, duplication, error messages, security, concurrency, and resource handling). In addition, act as an adversarial caller trying to make the code give a wrong result and run each pass below on its own. Keep every concrete candidate for verification; don't drop half-believed ones here.

- **Line by line:** read every hunk, then the whole function around it. For each line, ask what input, state, or ordering makes it wrong: an inverted condition, an off-by-one, a wrong variable, a swallowed error, a zero or empty value treated as missing, a numerical failure (division by zero, `NaN`/`Inf`, cancellation), or an obvious performance blowup (unbounded or quadratic work on growing inputs).
- **Removed behavior:** for every deleted or replaced line, name the guarantee it gave, such as a guard, an error path, a validation, or a test case, and find where the new code gives it. If nothing does, it is a candidate.
- **Callers and callees:** search for every caller of each changed function, type, or rule, and check whether the change breaks it with a new precondition, a changed result, a new error, or an ordering dependency. Check that other changes in the diff don't make a call it makes unsafe.
- **Conventions:** read every `AGENTS.md` that governs a changed file (the root one and any in an ancestor directory, such as `v2/AGENTS.md`). Flag a violation only when you can quote the exact rule and the exact line that breaks it, and give the rule's file in the finding. For a "Minimal boundary types" violation, cite the ignored field, fabricated dummy value, or mismatched producer by `file:line`.
- **Tests:** check every added or changed test against `docs/TESTING.md`: where each expected value comes from, whether a mechanics test leans on catalog defaults, whether a pin is a contract or named golden scenario, whether each tolerance matches the value's meaning, and whether the test fails for the bug its name implies yet survives a pure refactor. Quote the rule a finding breaks.
- **SVG snapshots:** when the diff changes a file in `v2/tests/snapshots/`, compare the old and new SVG, rendered if you can, otherwise by their coordinates. A change the code diff doesn't explain is a finding, and so is a flipped sign, tilted rail, wrong offset direction, or implausible reach patch.
- **Modeling fidelity:** check whether field names, exported values, or UI labels misrepresent what the model stores, compared with the source records.
- **Docs and comments:** when the diff changes behavior, check doc comments, README, and docs for descriptions the change contradicts.

## Verify before reporting

Treat each candidate finding as a hypothesis. Re-read the code it depends on—and for behavioral defects, trace the failure scenario through callers, validation, and tests that might already prevent it. Drop a candidate if the code disproves it. Mark each behavioral survivor:

- **Confirmed:** the trace shows the wrong result, or a scratch test reproduces it.
- **Plausible:** the trace holds but depends on something you could not check. Name it.

For design, clarity, or idiom findings, verify against the surrounding code that the cost is real rather than an existing pattern required elsewhere.

## Report

List findings as bullets, most severe first. Each one gives:

- `file:line` and a one-sentence statement of the defect or design/clarity issue.
- **Failure scenario** (for bugs, regressions, risks, or test gaps) or **Impact** (for design, clarity, or idiom findings): the concrete inputs or state and the wrong output, crash, or test that still passes—or the concrete readability, idiom, or maintenance cost. For a testing gap, name the changed behavior that lacks coverage and what a test should establish.
- **Severity:** important (the change introduces or worsens a bug, regression, missing test, or material design/clarity issue), pre-existing (it was there before the change), or nit (a small real improvement or git-hygiene catch, such as a minor clarity fix, a broken rule that harms no result, or a newly linked untracked file).
- Confirmed or plausible (for behavioral defects).

After the findings, list unresolved questions and assumptions. If nothing survives verification, say so.
