Implement the phase of docs/TAKE_FROM_V2.md named in your context. The phase's
design doc is the plan. Before starting, tell me in a few lines what you
understand the phase to deliver, and wait for my go-ahead.

## Done means

- Every slice in the design doc's "Order of work" is committed, in that order,
  because each slice depends on the one before it.
- Each commit passes `make pre-commit` and is committed on a branch with a
  plain-language subject. I authorize these commits; don't land them.
- A review-architecture pass has run over the phase's commit range in a fresh
  subagent, aimed at what the phase's **Review:** line names. Fix its
  Confirmed high or medium findings, with a test that would have caught each
  one where a test can, and don't re-review the fixes.
- Your final report gives the commits; every changed pinned result
  (frame_decision_test.go, coverage pins, fork-count pins) and its cause; the
  findings you didn't fix; and anything for DESIGN.md's Deferred Follow-Ups.

## Context is the cost

Token cost is the sum of context size over every turn, so an agent that keeps
working in a context of 300k or more is the most expensive thing that happens
in this repo.

- Keep your own context for coordination. Delegate a slice when doing it
  yourself would fill your context with file reads and test output.
- Size each delegated slice to finish well within about 200k of context, and
  split a slice from the doc if it's bigger than that.
- Choose each subagent's model to fit its slice.
- Tell each implementer that context is the cost, and to read large files by
  line range (internal/web/web_test.go is about 3,900 lines).
- Tell each implementer that stopping early and reporting why is a good
  result when the slice is taking far more work than its size suggests, or
  when the design seems to fight the code. Pushing through either one wastes
  more than it saves.
- Subagents load AGENTS.md automatically, so don't tell them to read it.

## Stop and ask me

- A pinned result changes unexpectedly.
- The design can't be implemented as written, or a question it didn't settle
  turns out to matter. Raise it as soon as you see it: it costs far less
  before a slice lands than after.
- An implementer stops early, or fails the same slice twice.
