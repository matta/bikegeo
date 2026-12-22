---
id: bike-9j0dzedj16
title: Compare text conditions with a structured JSON form
status: in_progress
created_at: 2026-12-22T13:09:21.769847+00:00
modified_at: 2026-12-22T17:34:12.303025+00:00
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

## Recommendation

**Keep text, for the filter, for `on`, and for order keys.** Claude recommends it; Matt hasn't decided. Gemini Neon compared the two separately, on the branch `condition-forms` at `d2b5568a`, and recommended the same. Its points that this comparison lacked are included below and credited to it.

- **The tree's main promise mostly fails.** Types generated from the Go structs can't check column names, operators, or whether a value suits its column.
- **The tree is hard to read and write by hand,** at 2 to 4 times the characters, and people and agents write these queries by hand.
- **Reading a filter back into web controls is cheap with text,** at about 50 lines of Go and no parser in the browser.
- **What text costs:** a scanner and grammar to maintain, already written and tested, and a second small syntax inside the document. Code size doesn't decide this (see "Code").

## Findings

Claude measured these on 2026-12-22 with a throwaway tree form in a copy of `83bf6108`. Line counts leave out comments and blank lines.

### What a tree looks like under our own rules

The example under "Problem" breaks two rules in AGENTS.md. `value` holds text in one place and a number in another, and `"="` isn't a `snake_case` word. A tree that follows the rules needs a separate field for each type of value:

```json
{"filter": [
  {"none_of": [
    {"all_of": [
      {"column": "frame.id", "operator": "equal", "text": "sklar-pbj"},
      {"column": "fork.travel_mm", "operator": "more_than", "number": 100}
    ]}
  ]}
]}
```

- **An object holds one of** `any_of`, `all_of`, `none_of`, or a `column` with an `operator`. An operator takes one of `text`, `number`, `other_column`, `texts`, or `numbers`.
- **`none_of` stands in for `not`,** because Go doesn't allow an `Optional` of a type inside that same type.
- **Firestore's REST API has the same shape for the same reason:** it writes `{"stringValue": "rigid"}`, and spells its operators `EQUAL` and `LESS_THAN_OR_EQUAL`.

### The cases both ways

The JSON above is this line of text:

```toml
filter = ["not (frame.id = 'sklar-pbj' and fork.travel_mm > 100)"]
```

The frame shortlist:

```toml
filter = [
    "frame.id = 'surly-krampus' and size.name = 'XL' or frame.id = 'seven-expedition-926f' and size.name = 'S 63cm' or frame.id = 'surly-ecr' and size.name = 'XL'",
]
```

```toml
filter = [
    { any_of = [
        { all_of = [
            { column = "frame.id", operator = "equal", text = "surly-krampus" },
            { column = "size.name", operator = "equal", text = "XL" },
        ] },
        { all_of = [
            { column = "frame.id", operator = "equal", text = "seven-expedition-926f" },
            { column = "size.name", operator = "equal", text = "S 63cm" },
        ] },
        { all_of = [
            { column = "frame.id", operator = "equal", text = "surly-ecr" },
            { column = "size.name", operator = "equal", text = "XL" },
        ] },
    ] },
]
```

Two columns compared:

```toml
filter = ["rail_room_back_mm > rail_room_forward_mm"]
```

```toml
filter = [
    { column = "rail_room_back_mm", operator = "more_than", other_column = "rail_room_forward_mm" },
]
```

Arithmetic, which neither form accepts yet. The tree gains a `calculation` that can stand where `column` does:

```toml
filter = ["abs(rail_room_forward_mm - rail_room_back_mm) <= 5"]
```

```toml
filter = [
    { calculation = { function = "abs", arguments = [
        { function = "subtract", arguments = [
            { column = "rail_room_forward_mm" },
            { column = "rail_room_back_mm" },
        ] },
    ] }, operator = "at_most", number = 5 },
]
```

- **A calculation on the right-hand side is awkward for a tree** (Gemini Neon's point). `rear_center_mm >= 0.38 * wheelbase_mm` needs either a full expression on each side of every test from the start, which makes simple tests longer, or more fields later, such as a calculation beside `other_column`. Text already reads both sides the same way.
- **Both forms can say all of them.** Nine filters, most of them from `docs/query_use_cases.md`, ran in both forms over the starting query's 2,991,934 setups, and each pair kept exactly the same ones. Arithmetic wasn't run.
- **Size as compact JSON,** text then tree, in bytes:
  - frame shortlist: 172 and 426
  - rigid or my SID: 60 and 142
  - room left to adjust, five tests: 111 and 311
  - the `not` above: 68 and 163
  - two columns: 55 and 104
- **The text shortlist is one long line.** It is the hardest of these to read as text, and the tree's layout is clearer there. A TOML `"""` string can break the line, but JSON has nothing like it.
- **`--example` would print a tree badly.** `document.Write` gives each object its own `[[filter.any_of]]` section, with a comment for each unset field. The six-line "rigid or my SID" filter comes out at 20 lines, and the shortlist at 69. The writer would have to learn inline tables. A tree written by hand can be laid out freely, because our TOML library accepts line breaks inside `{ }`.

### What TypeScript would check

Checked with Deno's TypeScript, on a type written as the Go struct would generate it:

- **Caught:** a misspelled field name, and text in `number`.
- **Not caught:** the column `fork.knd`, the value `rigd`, the operator `biggest`, `text` given for a length, no value at all, and an empty object.
- **A stricter type is possible,** with one variant for each column. It needs a second generator that reads the column list. It would also reject a control whose column name arrives at run time, and `docs/WEB_API_DESIGN.md` has the app get its columns from `GET /api/catalog`.
- **No generated type could check the ID of a part that the query defines itself** (Gemini Neon's point).
- **The first web UI gains nothing either way.** Matt decided that it edits the whole query as JSON in a text box (`bike-yo5e113dla`), so Go does all the checking.

### Reading a saved filter back into a control

Take a control that picks forks.

- **With text,** Go says what each condition holds when it is a list of values or a range on one column, and the API returns that beside the results. `fork.id in ('sid_d1_110', 'pike_120')` comes back as `{"column": "fork.id", "texts": ["sid_d1_110", "pike_120"]}`.
  - It takes 48 lines of Go. The result is flat, so the API needs no tree.
  - It recognizes two spellings of one condition, such as `fork.id = 'a' or fork.id = 'b'`, because it reads the parsed condition.
  - The browser finds the control's column in one line, and writes a condition with one line that adds quotes.
  - A condition no control can show, such as a comparison of two columns, stays an editable line of text.
  - The catch, which Gemini Neon pointed out: a control can't fill in until Go has answered, or from a condition with a syntax error. Until then it shows the text.
- **With a tree,** the browser matches the object itself, in about 6 lines for one spelling. Each other spelling is another case. A tree saves the parsing but not the recognizing. A condition no control can show needs a nested editor or raw JSON.
- **Each entry of the list stands alone in both forms,** so a control replaces its own entry and leaves the rest.

### Code

The two forms cost about the same, so code size shouldn't decide this.

- **A tree would remove about 370 lines** from `internal/condition`: the scanner (100) and the grammar (about 270). The other half of the package stays, because both forms need columns, evaluation, type and quantity checks, and near matches.
- **A tree would add at least 190:** 166 to check and compile it, and about 25 so that `internal/document` accepts a type that contains itself. Today `Decode` and `Fields` both overflow the stack on one. This comes from the prototype, which leaves out doc comments, help output, and better `--example` output.
- **Gemini Neon estimated that a tree would add 400 to 590 lines,** comments included, for a net change from nothing to 170 more. That counts help output, and pointer support that `none_of` avoids. The true figure is probably between the two.
- **Text would add about 50,** for the web controls, when they are built.
- **The generated field help works** once `Fields` stops at a type it is already inside. It lists ten fields for one condition. Which combinations are allowed still has to be explained in prose.
- **Generated TypeScript types** would need nothing special, because an interface can name itself.

### What a tree does better

- **Every mistake is reported at once, with a path,** such as `filter[0].any_of[1].column`. Text reports the first mistake in each condition, at an offset.
- **Grouping is always explicit.** In text, `a or b and c` means `a or (b and c)`, which is easy to misread. Writing the filter as a list avoids most such cases.
- **Mistakes in spelling the syntax can't happen,** such as a missing quote or a comparison with null.

### Correcting the record

- **The agent trial doesn't favor text over a tree.** It compared text (22 of 22) with condition groups that couldn't nest (17 of 22), and all five misses were questions the groups couldn't express. A tree can express them. No trial has compared text with a tree.
- **Google's advice is text.** [AIP-160](https://google.aip.dev/160), its API design rule for filters, says a request should have one `string filter`, because filtering needs change often and a string can grow without updating every client. Its Firestore API uses a tree instead, so both forms are established.

### When this gets expensive to change

Saved queries (`bike-zogcagzoh0`) come before the workbench's controls (`bike-ha00je64d1`), so the form locks in before any control has tested it. That is why the read-back was prototyped here. Until queries are saved, only the starting files and hand-written queries would need rewriting.

## Checklist

- [x] Write several cases from `docs/query_use_cases.md` both ways, in TOML and JSON. Include the frame shortlist, a comparison of two columns, a `not`, and one with arithmetic.
- [x] Sketch how one web control reads a saved filter back, for each form. For text, consider having the API return the parsed condition.
- [x] Check what `internal/document` and the generated field help and TypeScript types would need for a type that contains itself.
- [x] Estimate the code each form adds and removes.
- [ ] Recommend one, and record Matt's decision here and in the design. The recommendation is above. Once Matt decides, update "How a filter is written (Q7)" and "How an order key is written" in the design, where the tree is missing or this task is named.

## Open questions

For Matt:

- **Text or a tree?** Claude recommends text, for the reasons under "Recommendation". Accepting both would leave two public ways to write a filter.
- **Do `on` and order keys follow the filter?** Claude recommends that both stay text.
  - `on` is a condition, so it should take the filter's form whichever that is.
  - An order key such as `"stem.angle_deg desc"` reads as SQL's `ORDER BY`, and most keys are only a column name. If the filter became a tree, order keys should become records too, because nothing else in a query would need parsing.
