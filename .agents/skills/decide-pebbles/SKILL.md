---
name: decide-pebbles
description: Interview Matt about the unsettled choices in bikegeo's open Pebble tasks, and record the answers in the tasks so they can be built without interruption. Use when Matt wants to make decisions on pebbles, plan ahead, or unblock tasks.
---

# Decide pebbles

Settle the open decisions in Pebble tasks, so that a later session can build each task without asking. This session only decides and records. Don't implement anything.

Cover the task IDs that Matt gave along with this skill. If Matt gave none, cover all ready tasks, in the order of `pebble list --is-ready`.

First check your model as [next-pebble](../next-pebble/SKILL.md) says.

## Find the decisions

Read each task with `pebble show <id>`, then the code, documents, and older tasks it refers to. Open choices may be under `## Open questions` or `**For Matt to think about:**`, or not written down at all: think each build through far enough to see what it needs.

A decision is Matt's when it:

- is costly to reverse, such as the query language, the output or data file formats, or a new dependency
- names a package, query key, or output field
- changes what a task covers, cancels it, or changes a policy
- is a matter of taste with no clear winner

Settle everything else yourself. If the code, a document, or a rule already answers a question, don't ask it.

## Ask

Ask up to four questions at a time, in task order. Each question must make sense to someone who hasn't read the task:

- Say what happens today, and what would change.
- Put your recommendation first. Give each option its real cost.
- Offer canceling the task when that is a serious option.

If an answer raises a new question, ask it in the next batch.

If Matt wants research before deciding, don't press for an answer. Turn the task into that research, ending with a recommendation for Matt to decide on.

## Record

After a series of questions, write the answers into the tasks together:

- **`## Decisions`:** what was decided, why, and what was rejected. Say which ones Matt made and which you settled.
- **The rest of the body:** update the scope to match, and remove the questions that are now answered. Whatever Matt leaves open goes under `## Open questions`.
- **A canceled task:** say why in the body, then set its status to `canceled`.

Edit the body in the Markdown file, and the frontmatter with `pebble update`. Then run `pebble check` and commit.

## Report

List the decisions by task, including the ones you settled yourself, then what is still open and which task `pebble next` picks. Offer to land the branch.
