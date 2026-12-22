---
name: decide-pebbles
description: Interview Matt about the unsettled choices in bikegeo's open Pebble tasks, and record the answers in the tasks so they can be built without interruption. Use when Matt wants to make decisions on pebbles, plan ahead, or unblock tasks.
---

# Decide pebbles

Settle the open decisions in Pebble tasks, so that a later session can build each task without asking. This session only decides and records. Don't implement anything, even when an answer leaves only a small change to make.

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

Start by saying in a few lines which tasks have decisions to make, and how many. Then ask **one question at a time**, in task order, and wait for the answer. Use your harness's question tool if the whole question fits in it, and plain text otherwise. Each question must make sense to someone who hasn't read the task:

- Say in plain English what happens today and what would change, with an example where it helps.
- Give each option its real cost, and recommend one with the reason. Offer canceling the task when that is a serious option.

If an answer raises a new question, ask that one next. If Matt wants research before deciding, don't press for an answer: turn the task into that research, ending with a recommendation. Matt can stop at any point.

## Record

Write each answer into its task before you ask the next question, so that nothing is lost if the session ends:

- **`## Decisions`:** what was decided, why, and what was rejected. Say which ones Matt made and which you settled.
- **The rest of the body:** update the scope to match, and remove the questions that are now answered. Whatever Matt leaves open goes under `## Open questions`.
- **A canceled task:** say why in the body, then set its status to `canceled`.

Edit the body in the Markdown file, and the frontmatter with `pebble update`. Run `pebble check` and commit after each task.

## Report

List the decisions by task, including the ones you settled yourself, then what is still open and which task `pebble next` picks. Offer to land the branch.
