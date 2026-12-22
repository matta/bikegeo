---
id: bike-zogcagzoh0
title: Save queries as scenario files
status: todo
created_at: 2026-12-22T05:00:27.959932+00:00
needs:
  - bike-kqgie74u77
  - bike-ocj77s4kck
tags:
  - phase
---

**Purpose:** keep the queries worth asking again as files in the repository, which the CLI runs and the web app lists.

Section 2.3 of `docs/TAKE_FROM_V2.md` has the motivation. This was its phase 7.

## Decisions

Made by Matt on 2026-12-21:

- **No `solve` command.** `v2` had one to run a saved scenario, and `bikegeo compare <file>` already runs a saved query.
- **No `check` command.** Go tests already load the catalog, and a test here loads every saved query. The accepted cost: a file can't be validated without running it or the tests.

## Scope

- A folder of saved queries, such as `data/scenarios/`, in the same format that the CLI reads.
- A test that every saved query still loads. It fails if it finds none.
- The list of saved queries in `GET /api/catalog`, and the link `?scenario=<id>`, as `docs/WEB_API_DESIGN.md` describes.

`bike-ocj77s4kck` comes first because making `target` a list changes every saved query.

## Open questions

- **How does a file say which command it is for?** `bike`, `compare`, and `coverage` take different fields.
- **Does a file carry an ID, a name, and notes?** `v2`'s do.
- **Can a target name a ridden trial from a survey** instead of repeating its coordinates? `v2`'s do: `survey = "fenrir-2026-11-30"`, `trial = "460mm"`.
- **Can one file serve both `compare` and `coverage`?** If so, reconcile the seatpost, which has a different role in each: from slice 3 on, a condition in `compare`'s filter, and in `coverage` the one part that every build shares (`build.seatpost`).
- **How are saved files updated when a query key is renamed?** From here on, a rename breaks them.

`v2/data/scenarios/` has three examples.

## Review

Aim review-architecture at whether a file loads into the existing query types, with no second set of types.
