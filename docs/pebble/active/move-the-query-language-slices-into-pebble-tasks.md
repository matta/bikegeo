---
id: bike-cx5yqv0c
title: Move the query language slices into Pebble tasks
status: done
priority: 10
created_at: 2026-12-22T00:37:20.815764+00:00
modified_at: 2026-12-22T04:18:08.739692+00:00
resolved_at: 2026-12-22T04:18:08.739690+00:00
tags:
  - workflow
---

**Purpose:** let `pebble next` say what comes next in the query language work.

## Decisions

Made by Matt on 2026-12-21:

- **Each unfinished slice becomes its own task, and "Order of work" goes,** so that the plan isn't kept in two places. The cost Matt accepted: the plan reads as several linked tasks instead of one section.
- **Build a thin web UI right after slice 3,** before slices 4 to 8. Using the filter in a browser shows which of those slices matter.
  - **Accepted cost:** those slices and phase 6b then change query keys and result fields that the UI uses.
  - **Rejected:** building it after slice 4, whose grouping a results table would want controls for, and waiting for phase 6c as planned.
- **The first version edits the query as text.** It opens with the starting comparison's results in a table. A box holds the whole query as JSON, with a Run button and Go's error messages beside it. Clicking a row shows that bike's figures and its diagram.
  - **Why:** anything a query can say can be tried, and slices 4 to 8 need no new controls.
  - **Accepted cost:** the user types JSON, and has to know the key and column names.
  - **Rejected:** one box for the filter, because trying another target, order, or sag would mean going back to the command line. Controls for each part, which are the most work, and which slices 4 to 8 would change.
- **Only one part of phase 6b comes before the UI:** each `status` of a readout becomes its own exported Go struct, so that the generated TypeScript types say which figures each outcome has. The JSON doesn't change.
  - **Accepted cost:** signs and field names change under the UI later, and until then two misses in it may use opposite signs.
  - **Rejected:** settling every name and sign first, which delays the UI. Doing none of 6b, which leaves most figures optional in the generated types.

Settled by Claude:

- **Slice numbers stay in the task titles,** because the rest of `docs/QUERY_CLAUSES_DESIGN.md` refers to slices by number.
- **"First engine" and "Speed targets" stay in that document,** each under its own heading. They sit inside "Order of work" but belong to no slice.
- **The new tasks get no priority,** which puts them after the `workflow` tasks. Priorities are Matt's to set.

## Scope

- One task for each of slices 3 to 8 in "Order of work" in `docs/QUERY_CLAUSES_DESIGN.md`. Each holds its slice's text, plus its lines from the lists of what a person or agent sees change and what gets deleted. Slice 3's steps marked DONE stay out.
- One task for the thin web UI, described below.
- Link them in order with `needs`: slice 3, the web UI, then slices 4 to 8.
- Slice 8's task also gets:
  - the phase-end review;
  - deleting `TestStartCompareOrderIsUnchanged` and its recording. It is the only test that a comparison without limits returns a row for every size and fork of every catalog frame, so that check needs a new home first.
- Delete "Order of work", except for the two parts that stay, and fix what refers to it, which includes "The as-if rule" and "Review Criteria" in the same document.
- Update step 3 of "Order of work" in `docs/WEB_API_DESIGN.md`, which puts the first React app after phase 6b.

Not here: the document's "Open Questions", and everything else in it.

## The web UI task

It follows `docs/WEB_API_DESIGN.md`, with only the parts that the first version needs:

- Split the readouts of `bike` and `compare` by `status`, as decided above, and generate the TypeScript types from the Go structs.
- `bikegeo serve` answers `POST /api/compare` and `POST /api/bike`, sends the diagram as SVG, and gives the app the starting query through `GET /api/catalog`. Recorded requests and responses test it.
- `compare` rows gain the `bike_query` that the design plans, so that the app doesn't work out a row's bike itself.
- The React app does what "The first version edits the query as text" says.

These stay in phase 6c: the coverage endpoint, the lists of parts and columns in `GET /api/catalog`, the comparison with the published chart, the note about sliding dropouts, and the warnings about little room left.

Give the task this open question for Matt: which request returns the diagram? The design names none.
