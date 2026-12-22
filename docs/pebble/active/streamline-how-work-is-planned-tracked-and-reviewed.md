---
id: bike-bsdj45qq
title: Streamline how work is planned, tracked, and reviewed
status: in_progress
priority: 10
created_at: 2026-12-21T23:27:10.192003+00:00
modified_at: 2026-12-22T04:10:30.456871+00:00
needs:
  - bike-12xo9u9ag
  - bike-1ai7qede3
  - bike-4rkie6vv7
  - bike-72jiqu626
  - bike-bom5jx7v6
  - bike-bugumpul4p
  - bike-c07hb608o
  - bike-cx5yqv0c
  - bike-nyi1o9dte
  - bike-sqlwdrewp
  - bike-uddwztpea
  - bike-vppghpru76
  - bike-walwmmmjh
  - bike-yguz3ugnpn
  - bike-yixhtclao
  - bike-ylfuxv20a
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
- **One small task per branch.** Each remaining step is its own task, about one thing, that Matt can think over in about five minutes and land. Its proposals are Claude's until Matt agrees to them there.
  - **Rejected:** one branch that carries the whole checklist, which was far too much to go through at once.
- **Keep `v2/`.** It costs little, and agents aren't confused by it in practice. Rejected: removing it now and keeping a tagged worktree.

Not changing: the tests and brute-force comparisons, `docs/TESTING.md`, `docs/RIDER_FIT.md`, `docs/FRAME_DECISION.md`, the fit audit, and the catalog's source records. The program's correctness rests on them.

## Current state

The first steps have landed: Pebble is set up, `AGENTS.md` says what is worth doing, and `make land` lands a branch. Every remaining step is a task that this one needs, with the tag `workflow`. Close this one when they are all done or canceled, then go back to slice 3 of the query language.

## How to verify

- `make pre-commit` and `pebble check` pass.
- `git grep -nE "next-thing|kickoff\.md|query-clauses-review" -- ':!docs/pebble'` finds nothing.
- `pebble next` alone tells a fresh agent what to do next.
- After about ten finished tasks, check where the open tasks came from and whether `docs/` grew. Add more process only for a problem that actually happened.
