---
id: bike-bsdj45qq
title: Streamline how work is planned, tracked, and reviewed
status: in_progress
priority: 10
created_at: 2026-12-21T23:27:10.192003+00:00
modified_at: 2026-12-21T23:30:54.062045+00:00
tags:
  - workflow
---

Give each kind of information one home, say what is worth doing, and shorten the path from a design to something usable. Pebble's repository made the same kind of change in its task `pebl-bcy9uneidqn`.

## Problem

Seen at `ad9749dd`:

- Work is tracked in five places: `docs/TAKE_FROM_V2.md` (phases, and deferred findings in section 5), "Order of work" and "Open Questions" in `docs/QUERY_CLAUSES_DESIGN.md`, "Deferred Follow-Ups" in `docs/DESIGN.md`, and `docs/next-thing.md`.
- Deferred findings go stale. Several in section 5 describe `internal/web` and its tests, which are deleted.
- `docs/` holds about 212,000 words. `docs/query-clauses-review/` is about 104,000 of them, and `QUERY_CLAUSES_DESIGN.md` is about 19,000.
- Since 2026-12-14, 81 of 155 commits touched no Go code or data.
- The Go app has no browser UI until phase 6c, which waits for slices 4 to 8 of phase 6a and all of 6b.
- `docs/next-thing.md` says "Don't push", and nothing says when to. `main` is 63 commits ahead of `origin/main`. CI runs only on pushes and pull requests, so it hasn't checked those commits either.

## Decisions

Made by Matt on 2026-12-21:

- **Track work in Pebble,** starting with this task.
- **Matt reviews key policy changes as they go.** That covers `AGENTS.md`, skills, specifications, and documents of the same kind. No branch that changes one lands until Matt has reviewed that change.
- **Work on short-lived branches, and land them often.** Each line of work gets a branch. Agents commit to it in targeted steps without waiting for review, and Matt says when to land it.
  - **Why:** what a branch has that `main` doesn't is exactly the work that Matt hasn't accepted yet, so nothing is forgotten. The gap between `main` and `origin/main` gave that signal for only one line of work at a time.
  - **Rejected:** Claude's suggestion of a small `make land` for `main` only, which keeps that limit.
- **Agents commit nothing straight to `main`,** not even a task filing or a one-line fix. It goes on the current branch, or on a small branch that lands at once.
  - **Why:** `main` then always equals `origin/main`, and `git branch --no-merged main` lists every local branch that waits for Matt.
  - **Why no exception for small changes:** agents judged badly what could go on `main`. Matt often ended up with multi-commit changes there, or with agents asking to create a branch after the fact.
  - **Also in Pebble's repository:** its `AGENTS.md` allowed small, obvious changes on `main`. It now has the same rule, landed as `38c4a93` with Matt's edits. Start from that wording for bikegeo's `AGENTS.md`.
  - **Rejected:** allowing small, obvious changes on `main`. Pebble's script refuses to land a branch while `main` has unpushed commits, so a forgotten one would block the next landing.
- **Agents point out each policy change twice, without stopping for it.** It goes in its own commit, with any code fixes it needs to pass the checks. The agent describes it in the next report to Matt, and again at the top of the request to land: what it adds, drops, and changes in meaning.
  - **What counts:** a change to the meaning of what agents must do (`AGENTS.md` files, skills, `docs/TESTING.md`, `docs/UPDATING_AGENTS.md`), of what the program is for or what its answers mean (the Goal and Scope in `docs/DESIGN.md`, the query design principles, the query specification), or of what has to pass (the `Makefile`, `.golangci.yml`, the CI workflow). Fixing a link or typo, or ticking off a step, doesn't count.
  - **Why:** Matt can object before much is built on a rule, and still reviews them all in one place.
  - **Rejected:** only listing them when asking to land, which can come after more work was built on a rule Matt dislikes. Stopping for approval each time, which halts work too often.
- **The branch workflow is bikegeo's own policy,** and belongs in its `AGENTS.md`. Pebble only tracks tasks in Markdown files, and prescribes no branch policy. What follows from using it is that a task, its status, and its code change are all part of the source, so they are committed and merged together.
- **Copy Pebble's `scripts/land.py` into bikegeo,** and have it run `make pre-commit` in place of `just gauntlet`. Any clone of bikegeo can then land a branch.
  - **Rejected:** running one shared copy from `~/src/pebble`, which would need that checkout and would run any half-finished edit in it. A `pebble land` command, which means a rewrite in Rust and adds Git landing to a tool that only tracks tasks.
  - **Accepted cost:** a fix to either copy has to be carried to the other by hand.
- **Matt chooses the direction, and each part of the project has its own level of finish.** The wording is in `AGENTS.md`, under "What Is Worth Doing".
  - **Why:** the project explores a problem space, and Matt is learning what is easy to conceptualize, implement, use, and describe. Nobody can say in advance which ideas are good, so agents can't judge that from the Goal.
  - **Why levels:** Matt wants rock solid tests and polished APIs in some parts, such as the core geometry model, and the quickest route to an answer in others, such as `geosolve`.
  - **The query language is exploratory but aims to be foundational,** because agents and the web will use bikegeo through it. Matt considers the length of `QUERY_CLAUSES_DESIGN.md` warranted, and accepts that it is time to build and test its ideas.
  - **Rejected:** one bar for every change (Matt asked for it, it went wrong in real use, or it corrects a wrong answer). It didn't tie work to the project's goals, and it treated every part alike.
- **Keep `v2/`.** It costs little, and agents aren't confused by it in practice. Rejected: removing it now and keeping a tagged worktree.

Proposed by Claude, and not agreed. Confirm each one with Matt before starting a checklist step that carries it out, and name everything the step deletes:

- **Rewrite the Goal in `docs/DESIGN.md`** from Matt's description of the project as an exploration, recorded above.
- **One tracker.** The remaining steps of phase 6a, its open questions, and the deferred findings that are wrong answers become tasks, and the lists they came from are deleted. Later phases become one task each, without detailed plans. Ideas that wait on a trigger stay in a short list in `docs/DESIGN.md`, because Pebble would show them as ready.
- **Skills instead of `docs/next-thing.md`.** Bring over Pebble's `next-pebble` and `decide-pebbles`. Keep the model check, the offer before coding, small reviewable pieces, and the short report. Task bodies replace the handoff rules.
- **Delete finished documents.** Git keeps them.
- **Less design and review up front.** Settle only what the next slice needs. Get one second opinion, and only on a choice that is costly to reverse. Keep `review-architecture` at its current checkpoints. Don't ask code reviews for nits or bugs that predate the change.

Not changing: the tests and brute-force comparisons, `docs/TESTING.md`, `docs/RIDER_FIT.md`, `docs/FRAME_DECISION.md`, the fit audit, and the catalog's source records. The program's correctness rests on them.

## Open questions

All for Matt.

- [ ] **Build a thin web UI right after slice 3 of phase 6a?** Matt: "probably makes sense".
  - **For:** real use would show which of slices 4 to 8 matter.
  - **Against:** some rework when phase 6b renames readout fields and gives each `status` its own Go struct.
  - **To settle:** what the first version shows, and whether any of 6b has to come first.

## Current state

As of 2026-12-21, the checked steps below have landed. The next two are on the branch `check-deferred-findings`.

All 33 findings in section 5 of `TAKE_FROM_V2.md` are checked against the code at `00355b8a`. None is a wrong answer, so none needs a task of its own. Nothing is filed or deleted yet: that carries out part of "One tracker", which Matt hasn't agreed to. Proposed for each:

- **Gone with the pages and the dotted format (13), delete:** lost sag after a fork switch, browser validation, blank file strings, round-trip coverage, hand-written paths, when a rejection happens, the Q# test name, dropped sags, the `withStart` merge, remaining dotted strings, the unasserted field, `mustBikeLink`, and `overlayValues`.
- **Already planned elsewhere (2), delete:**
  - Unchosen defaults: slice 4 of phase 6a retires the ones on `compare`. The ones on `coverage` remain, and its `--help` states them.
  - Warnings that flag a row: `docs/WEB_API_DESIGN.md` leaves the thresholds to phase 8.
- **Move into the task for the work that settles it (5):**
  - `ResolvedBike.Completed`, which only a test reads: slice 7.
  - The two entries on the starting stem and spacers in coverage's `bike_query`: slice 8. `bikegeo coverage --help` still doesn't say that they aren't chosen to reach the hands.
  - The two angle conventions: phase 6b. Every reported BRP angle already follows the chart convention, and only `internal/compare` works in the other one.
  - The seatpost's two roles: phase 7.
- **Small wording fixes (2), make now:** `R = ` in the HandGrip tooltip, and `RowsPerFrame` in `bikegeo compare --help`.
- **Still true, but harmless (11), delete:** unknown section errors, `BikeSettings`, float formatting, prose duplicates, `make deadcode`, the unnamed pitch error (it takes a nearly vertical saddle), repeated cockpit fields, `runCompare`'s exit code, the shared sag map, `idmatchTargets`, and merging the round-trip tests.

Slices 7 and 8 and phases 6b and 7 get their tasks in the next checklist step, so do both steps on one branch and delete section 5 once those tasks hold its five entries.

## Checklist

One commit per step. **(Review)** marks a step that changes policy or a specification.

- [x] Settle the open questions, except the web UI. That one can wait until slice 3 is nearly done.
- [x] **(Review)** `AGENTS.md`: say what is worth doing, and point to `.pebble/AGENTS.md`. Fold in "Flag drift" and the rule to list nits and Plausible findings. Keep the `project-manager` skill.
- [x] Land the commits waiting on `main`.
- [x] **(Review)** Copy in the landing script and its tests, add `make land`, and add the branch rules to `AGENTS.md`. Its Python rule allows only verification oracles, so widen that too.
- [ ] Check each finding in section 5 of `TAKE_FROM_V2.md` against the code. File the ones that are still wrong answers, and delete the section.
- [ ] File the remaining phase 6a steps, its open questions, and the later phases as tasks, linked with `needs`. Delete the lists they came from.
- [ ] **(Review)** Add the `next-pebble` and `decide-pebbles` skills, and delete `docs/next-thing.md` and `docs/kickoff.md`.
- [ ] **(Review)** Cut `QUERY_CLAUSES_DESIGN.md` down to what a query means. Ask Matt whether to do this at all, since Matt considers its length warranted. First move in any reasoning it still links to in `docs/query-clauses-review/`, then delete that folder and fix the links to it in `docs/DESIGN.md` and `docs/query_use_cases.md`.
- [ ] Delete `FIT_TARGETS_DESIGN.md`, `QUERY_DOCUMENTS_DESIGN.md`, `QUERY_TEST_CONSTRUCTION_DESIGN.md`, `REJECTION_TESTS_PLAN.md`, `mini-design-doc.md`, `GO_V_RUST_AGENT_REPORT.md`, and `token_use_report.md` from `docs/`. First move any contract found nowhere else to the code that owns it.
- [ ] **(Review)** Trim `AGENTS.md`. Move the query and data-encoding rules to a document that agents read for that work.

Then go back to slice 3.

## How to verify

- `make pre-commit` and `pebble check` pass.
- `git grep -nE "next-thing|kickoff\.md|query-clauses-review" -- ':!docs/pebble'` finds nothing.
- `pebble next` alone tells a fresh agent what to do next.
- After about ten finished tasks, check where the open tasks came from and whether `docs/` grew. Add more process only for a problem that actually happened.
