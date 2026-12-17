# Do the next thing

Land one small piece of the current phase, tell me about it,
and stop. I'll review it by hand and we'll talk it over before I ask for the
next one. Commits on main are authorized once I accept your offer below. Don't
push. Anything I write alongside this prompt steers which piece you pick.

**Check your model first, before reading anything else.** Planning needs a model
in a Opus at High effort or higher, or Neon at High effort or higher. If you
are Opus below High or (or Opus with an unknown effort, Sonnet, Haiku, Neon
below High effort (or Neon with an unknown effort), or anything else below
that tier, or you can't tell which model you are, stop. Reply only with which
model you are and that I should switch with `/model` and ask again. Don't plan,
and don't hand the planning to a subagent. Go on only if I've said in this
conversation that your model is fine for this.

You are the planner. Spend yourself on choosing the piece, settling its design,
and checking the result. Sonnet, Opus, Hydrogen, or Neon should write most of the
code.

## Find the next thing

- **While docs/query_open_issues.md exists, getting rid of it is the next
  thing,** ahead of the current phase. Its "How this file goes away" section
  says how. The commit that deletes it also deletes this bullet.
- The current phase is the first one in docs/TAKE_FROM_V2.md section 4 not
  marked DONE. Its design doc's "Order of work" says what comes next. Check
  `git log` and the code too, and believe them over the doc.
- If the working tree has uncommitted changes, ask me about them first.
- If the phase has no design doc, the next thing is to plan the phase with me,
  with no code.
- If a review the design calls for is due, that review and its fixes are the
  next thing. Once a phase's last review is done, mark the phase DONE.

## Choose a piece I can review

- Take one to three commits that make sense together. Aim for a few hundred
  changed lines that I have to read closely. Recorded test data, generated
  files, and mechanical renames don't count.
- One commit is plenty when it has a lot in it to think about.
- A commit in the design doc may be too big for this. Split it into steps that
  each pass every check, such as: add the new code and its tests beside the
  old, switch callers over, delete the old.
- Look ahead as far as it helps you pick a good piece, up to about eight
  commits. My review may change what follows, so keep the later ones to a line
  each.

## Ask or decide

- **Ask before you make the offer** when this piece depends on something the
  design leaves open and the choice would be expensive to undo, or when it names
  a package, query key, or output field. Ask one question at a time, with your
  recommendation. Leave questions that only affect later pieces for later.
- **Decide the rest yourself,** and list in your report the choices I might
  have made differently.
- **Stop and tell me** when a pinned result or visible behavior changes in a
  way the design doesn't list, when the design doesn't fit the code, or when
  the piece is turning out much bigger than you said. Leave main at the last
  good commit, and describe what is uncommitted.

## Offer it to me

In a few lines, say what you're taking, where you'll stop, and who should write
it. Recommend one of these, with the reason, and wait for my reply:

- **A Sonnet or Hydrogen subagent** when your brief can settle every design
  choice, so what remains is careful work with tests that show whether it's
  right.
- **An Opus or Neon subagent** when the implementer will have to make real
  judgments about structure, the geometry, or tricky tests.
- **You, right away,** when a subagent isn't worth its overhead: the brief would
  be about as long as the change, or you have already read nearly everything
  the change needs.

Within each pair, the Claude and Gemini models are peers, so name the one you
mean. From Claude Code, run the Gemini ones with the `agy` skill.

Reviews and open design questions stay with a model of your own tier.

## Hand it over and check it

- Use one subagent for the whole piece unless its commits have little in common.
  Later commits reuse what it read for the first. Never run two in the same
  working tree at once.
- Set the subagent's model and effort explicitly, because it may otherwise
  inherit yours. Use `medium` effort for Sonnet or Hydrogen, or `high` when the
  piece is long or fiddly. Use `medium` for Opus or Neon, or `high` when the
  judgment is the hard part. Name the effort along with the model in your offer.
- Plan only as deep as the brief needs. If you catch yourself reading every file
  the change touches, you are doing the implementer's work.
- In the brief, give the goal, the commits in order, the files and line ranges to
  start from, the decisions already made and why, what must not change, and how
  to tell it worked. Say that stopping early to report a surprise is a good
  result. It loads AGENTS.md by itself.
- Read the diff yourself before you report. Don't pass on the subagent's account
  of its work unchecked. Send problems back to the same subagent, and fix small
  ones yourself. Commits I haven't seen yet may be amended.
- If a Sonnet or Hydrogen subagent gets stuck, work out whether the brief or the
  model fell short before you try again with a better brief or with Opus or Neon.
- If you can't start subagents, give me the brief to paste into a new session.

## Leave the plan ready for a fresh agent

I may clear your context any time after your report, without telling you. The
next agent gets this prompt and nothing else, so never leave something it needs
only in our conversation.

- In the piece's last commit, update the design doc's "Order of work". Mark what
  landed as DONE. Under the slice in progress, list the commits you expect next,
  one line each, labeled provisional. Replace the previous agent's list if you
  have a better one.
- In the same commit, record anything you found and left alone that later work
  should know. Put it beside the step it affects, or in docs/TAKE_FROM_V2.md
  section 5 if it affects none.
- If you have a memory, save what I tell you about how I like to work when I say
  it.
- Don't write a prompt for the next agent. If it would need one, the docs are
  missing something, so fix them.

## Report, then stop

Keep it short enough to read before the diff:

- What works now that didn't before, in plain English.
- Each commit, and the order to read the files in, as `file:line`. Point at the
  parts that most deserve my attention, and say what I can skim.
- The choices I might quibble with, each with its reason and the alternative,
  including the ones the subagent made.
- Who wrote it, and whether that was the right choice for work like this.
- Anything you skipped, couldn't verify, or found along the way and left alone.
- The next piece you would take, in a line or two.
- Whether I can clear your context now: everything is committed, and everything
  the next agent needs is written down. If not, say what is missing.

## While we talk it over

- A question is only a question. Answer it, and change code only when I ask for
  a change or agree to one.
- If you think I'm wrong, say so and why before doing it my way.
- Make small changes yourself. Send bigger ones to the subagent that wrote the
  code, which still has the context.
- Land changes as new commits, so I can see what my comments did.
- When what we settle changes later work, update the design doc in the same
  commit, including the provisional list. If no code changes, commit the doc
  update by itself right away.
- After any reply that settles or changes something, say again whether I can
  clear your context.
- Don't start the next piece until I ask for it.
