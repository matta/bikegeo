---
id: bike-yo5e113dla
title: Build a thin web UI over compare and bike
status: todo
created_at: 2026-12-22T04:17:30.057949+00:00
needs:
  - bike-6hlwer5fqc
---

**Purpose:** try the query language in a browser before building slices 4 to 8, to see which of them matter.

It follows `docs/WEB_API_DESIGN.md`, with only the parts that this first version needs.

## Decisions

Made by Matt on 2026-12-21. `bike-cx5yqv0c` holds the reasons and what was rejected.

- **The app edits the query as text.** It opens with the starting comparison's results in a table. A box holds the whole query as JSON, with a Run button and Go's error messages beside it. Clicking a row shows that bike's figures and its diagram.
- **Only one part of `bike-45ia340hxu` comes first:** each `status` of a readout becomes its own exported Go struct. The JSON doesn't change. Signs and field names change under the UI later, and until then two misses in it may use opposite signs.
- **The two workarounds below are temporary, until slice 7.** Each one gets a `FIXME` comment in the code, and `bike-5gdn8eh0bo` removes them.

## Scope

- Split the readouts of `bike` and `compare` by `status`, and generate the TypeScript types from the Go structs.
- `bikegeo serve` answers `POST /api/compare` and `POST /api/bike`, sends the diagram as SVG, and gives the app the starting query through `GET /api/catalog`. Recorded requests and responses test it.
- `compare` rows gain a `bike_query`, so that the app doesn't work out a row's bike itself.
- The React app does what the first decision says.

These stay in `bike-kqgie74u77`: the coverage endpoint, the lists of parts and columns in `GET /api/catalog`, the comparison with the published chart, the note about sliding dropouts, and the warnings about little room left.

## Temporary workarounds in `bike_query`

Until slice 7, `bike` can't take the query that `compare` would naturally write, so a row's `bike_query` has to make up the difference:

- **State the fitted saddle position.** It sets `build.post_insert_mm` and `build.rail_offset_mm` from the row. Left unset, `bike` uses the middle of the seatpost's range and a centered rail, so a click would show a different bike. After slice 7, `bike` fits the saddle itself.
- **Name the fork by its old built ID,** such as `fox34_120-534x44`, and give its sag under that ID in `settings.sag_pct`. Slice 3 moves `compare` to the catalog entry and configuration, but `bike` takes the old form until slice 7.

Mark each place that does this, tests included, with a comment that starts `FIXME(bike-5gdn8eh0bo):` and says in plain English what `bike` can't do yet and what replaces the workaround. Keep each one in a single Go function, and none in TypeScript.

## Open questions for Matt

- **For Matt: which request returns the diagram?** The design names none.
- Choosing aspects of the TypeScript/React ecosystem: npm -vs- pnpm, prettier vs. biome, typescript linting (no type casting rules, strict TypeScript?), and any maner of other things that one could choose.
- How a Go + React repository should be laid out. What are the options, pros/cons, etc.
- How is the web app tested? Playwright? In CI? Do failures gate commit? Or are they run only on demand, at least to start?

## How to verify

- A test sends a row's `bike_query` to `bike` and gets the row's setup: the same parts, with BRP and HandGrip placed at the same points. It covers every `status`, a suspension fork, and a row whose fitted saddle isn't at the default position. It stays after slice 7.
- `git grep -n 'FIXME(bike-5gdn8eh0bo)' -- ':!docs/pebble'` finds both workarounds.
