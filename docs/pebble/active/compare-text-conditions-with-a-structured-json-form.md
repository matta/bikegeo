---
id: bike-9j0dzedj16
title: Compare text conditions with a structured JSON form
status: todo
created_at: 2026-12-22T13:09:21.769847+00:00
---

**Purpose:** decide whether a query writes its conditions as text or as a tree of JSON and TOML objects, before slice 3 (`bike-6hlwer5fqc`) connects the text parser to `compare`.

This task only compares and decides. Matt asked for it on 2026-12-22. `docs/QUERY_CLAUSES_DESIGN.md` specifies text today, under "The filter" and "Clause shapes".

## Problem

The same condition in both forms, with placeholder names in the second:

```toml
filter = ["fork.kind = 'rigid' or fork.id = 'sid_d1_110'"]
```

```json
{"filter": [
  {"any": [
    {"column": "fork.kind", "op": "=", "value": "rigid"},
    {"column": "fork.id", "op": "=", "value": "sid_d1_110"}
  ]}
]}
```

Matt chose text on 2026-12-15. A nested structured form was hardly considered:

- **The parser's cost was weighed.** It was estimated at 500 to 700 lines before tests, and the design accepts it.
- **Condition groups without nesting were weighed,** and lost because independent choices multiply. The design has the reasons, under "How a filter is written (Q7)".
- **Nested conditions got one sentence,** in Codex's review: nesting "fixes the duplication but introduces a recursive document format with a dotted path for every node". The dotted format was deleted the next day.
- **TypeScript was never part of the choice.** The React app and JSON API were adopted on 2026-12-16, and the principle that queries represent naturally in TypeScript came on 2026-12-17.

The reviews are in Git, last at `062d3f90`, under `docs/query-clauses-review/`. The passage is in `pass-11-part-selection-codex.md`, at the end of "Common conditions plus alternative records".

## What to weigh

Claude's list, not measured:

- **For a tree:** TypeScript could check column names, operators, and value types. The web app could read a saved filter back into its controls without a parser. `internal/condition` would need no scanner or grammar.
- **For text:** it is much shorter, above all in TOML and once arithmetic arrives. It reads as SQL, which agents know: in a small trial they answered 22 of 22 questions right with it. The parser exists.
- **The same either way:** Go checks units, allowed values, and missing values, and suggests near matches. At `a0f317ba`, `internal/condition` is about 1,010 lines before tests. Scanning and grammar are at most about half.

## Checklist

- [ ] Write several cases from `docs/query_use_cases.md` both ways, in TOML and JSON. Include the frame shortlist, a comparison of two columns, a `not`, and one with arithmetic.
- [ ] Sketch how one web control reads a saved filter back, for each form. For text, consider having the API return the parsed condition.
- [ ] Check what `internal/document` and the generated field help and TypeScript types would need for a type that contains itself.
- [ ] Estimate the code each form adds and removes.
- [ ] Recommend one, and record Matt's decision here and in the design.

## Open questions

For Matt, once the comparison is written:

- **Text or a tree?** Claude leans towards text, because people and agents read and write these files. Accepting both would leave two public ways to write a filter, which the design already counts against condition groups.
- **Do the other places that take a condition or a column follow?** The `on` of a sag adjustment is a condition too, so it should take the same form. An order key such as `"stem.angle_deg desc"` is also text that needs parsing. The design's reason for it, that text can later hold a calculation, is weak, because a record's column field could hold one too. Matching SQL's `ORDER BY` and being short are better reasons.
