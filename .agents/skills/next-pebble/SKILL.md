---
name: next-pebble
description: Take the next Pebble task forward by one small, reviewable piece, whether it needs building, research, planning, or a decision. Use when asked to work on the next pebble, or on a given Pebble task ID.
---

# Next pebble

Finish one small piece of a Pebble task, report on it, and stop. `AGENTS.md` says how to branch, commit, check, and land.

Work on the task ID given along with this skill. If there is none, pick a task as described below.

## Check your model first

This needs Opus or Neon at high effort or above, or a stronger model. In Claude Code, `echo "$CLAUDE_EFFORT"` prints the effort. If you fall short or can't tell, reply only with what you are and a request to switch, and stop. Go on only if you have been told in this conversation that your model is fine.

## Pick up

- If the working tree has uncommitted changes, ask about them first.
- `pebble next --limit 5` lists the top tasks in order, and `pebble show <id>` prints one. Take the first unless another is a better use of this session, for example because it is more urgent or makes the first one easier.
- **Don't let the first task starve.** To take another, run `pebble update <id> --add-tag passed-over` on the first one, commit the tag with your work, and explain why. If the first task already has that tag, work on it, unless told otherwise.
- Being vague, hard, or "just an idea" is no reason to pass a task over. The work is then to move it forward: research it, weigh the options, and write the findings and a recommendation in the task. Whether to build it is for the maintainer to decide.
- Don't change a task's priority unless asked.
- A task may be under way or finished on another branch and still look `todo` here. Leave it out without tagging it, and say so.
- Weigh the task against "What Is Worth Doing" in `AGENTS.md` before you build anything. If it falls short, say what it would cost and gain, recommend canceling it, and stop.
- `## Decisions` in a task is settled. `## Open questions` is for the maintainer to answer.

## Offer before you change code

- **Choose a piece small enough to review:** one to three commits that make sense together, with at most a few hundred changed lines to read closely. Recorded test data, generated files, and mechanical renames don't count. Estimate from what similar recent commits took. Split a bigger task into steps that each pass every check.
- **Ask about every open choice that would be expensive to undo, or that names a package, query key, or output field.** Give your recommendation with each question. Ask at most four at a time, in as many rounds as it takes.
- **Make the other open choices yourself,** the ones that are cheap to undo and name none of those.
- **Then offer the piece in a few lines, and wait for a yes:** what you're taking, where you'll stop, and who should write it.
  - **A Sonnet or Hydrogen subagent** when your brief can settle every design choice.
  - **An Opus or Neon subagent** when the writer has to make real judgments.
  - **You** when the brief would be about as long as the change.
- **Name the effort along with the model,** and set both explicitly, because a subagent may otherwise inherit yours. From Claude Code, run Gemini models with the `agy` skill. If you can't start the subagent, give the brief in your reply, ready to paste into a new session.

## While you work

- **Stop and say so** when a pinned result or visible behavior changes in a way the task doesn't list, when the design doesn't fit the code, or when the piece is turning out much bigger than you said.
- Read a subagent's diff yourself before you report on it.

## Track

- Set the task to `in_progress` when you start, and remove its `passed-over` tag if it has one.
- Your context may be cleared any time after your report. Record decisions, findings, and progress in the task as you go, so that another session can continue from the task ID alone.
- File an unrelated problem as a new task, with the evidence, only if it meets the bar in "What Is Worth Doing". Otherwise give it one line in your report.
- Mark the task `done` on the branch that finishes it, along with any parent task that this completes. If work remains, leave it `in_progress` with the current state and next steps.

## Report, then stop

Keep it short enough to read before the diff:

- What works now that didn't before, in plain English.
- The commits, the files that most deserve attention as `file:line`, and what is safe to skim.
- The choices the maintainer might have made differently, each with its reason, including the ones a subagent made.
- Who wrote the code, and whether that was the right choice.
- Anything you skipped, couldn't verify, or found and left alone.
- The next piece you would take, and whether your context can be cleared now.

Don't start the next piece until asked. Make changes that come out of the discussion as new commits, to show what each comment did.
