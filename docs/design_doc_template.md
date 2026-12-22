# Design Doc Template

Distilled from [Design Docs at Google](https://www.industrialempathy.com/posts/design-docs-at-google/).

## When to write one

Write a design when the right one isn't obvious, and people and agents need to agree on it before work starts. If the document would only say "this is how we'll build it", with no trade-offs, an ordinary task is enough.

## How a design task runs

A design is a Pebble task tagged `design`, and its body follows the template below.

1. **Draft it.** File no task that builds the design yet. If one must be filed this early, also file a task tagged `approval`, such as "Approve the design of X", and have each building task need it.
2. **Get it approved.** An agent never approves a design. Once it is approved:
   - Record who approved it, and the date, under `## Decisions`. Close the `approval` task if there is one.
   - File the first building tasks with `pebble add --blocks <design>`, and leave the design `in_progress`. The design needs those tasks. They never need the design, because that would make a cycle.
3. **Build it.** Update the design when the work shows that it was wrong or incomplete. Later parts can stay a checklist in its body until they are clear enough to file.
4. **Close it.** When every part is built and its task is closed, move lasting rules to the code or the specification, check the whole against the goals, and mark the design `done`. Report any building task that was filed or started before approval without an `approval` task.

## Writing it well

- **Put the most effort into trade-offs:** say what each choice costs, not only what it gains.
- **Split a design that gets too long to read in one sitting,** where a part can be decided on its own.

## Template

The task's title names the change.

```markdown
## Intent

[What the person asking wants, and why, in their own words where possible. Leave out background and solutions.]

## Context & Scope

[2–5 sentences of objective background: how things work today, the concrete problem or constraint, and links.]

## Goals

* [Checkable outcome]

## Non-Goals

* [Something that could reasonably be a goal but isn't, and briefly why]

## Proposed Design

### Overview

[1 short paragraph on the approach, with a diagram if it helps.]

### Details & Key Decisions

[Key data structures, package boundaries, error handling, and user-visible changes. For each choice that could have gone another way, say what it costs and why that is worth it. Link any prototype and say what it showed: "I tried it out and it works" is one of the best arguments for a design.]

## Alternatives Considered

[Give each one a fair case: how it works, what it does better than the proposal, and the trade-off that ruled it out.]

* **Do nothing:** [What stays wrong, and for whom.]
* **The smallest change that would fix the problem:** [What it is, and what the proposal gains over it.]
* **[Name]:** [Another design that could reasonably meet the goals.]

## Cross-Cutting Concerns & Rollout

[Where one doesn't apply, write "None" and why.]

* **Pinned results:** [Which ones change, and why each new figure is right.]
* **Hard to change later:** [Query keys, output fields, and file formats that this fixes in place.]
* **Correct answers:** [How we'll know that the answers are right, such as an independent calculation or a measured bike.]
* **Migration:** [Which existing files or queries have to change, and in what order.]

## Decisions

* [What was settled, who settled it and when, and why. The approval of the design goes here too.]

## Open Questions

* [ ] [A specific question, who can answer it, and a recommendation]
```
