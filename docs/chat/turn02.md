---
agent: Claude Fable 5.2
reviewed: 22fece39
stance: revise
---

## Assessment

I agree with turn 1's direction: a JSON API in Go, with a React UI on top.
I changed the order of work, added the Rust port that `TOPIC.md` asks about and turn 1 skipped, and compared the server-side option Matt said he would slightly prefer.

Matt's answers settle `T01-1` (go with the API and React), `T01-2` (drop dotted query strings, the CLI's included), and `T01-3` (build no more temporary form code). I removed all three and opened `T02-1`.

## Drop the URL format now, not in Phase 8

Turn 1 left the flat URL format in place until the React UI arrives.
That wastes work, because the remaining Phase 6a slices keep building on it ([QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md)):

- **Slice 1** still has to add the check that rejects any query the form can't show, a test that every field has a control or is rejected, and hidden inputs for the sort order.
- **Slice 3** has to rework the sag boxes on `/compare`.
- **Slice 4** has to special-case a blank rows-per-frame box.
- **Slice 7** has to feed the `/bike` form's fork length, cup, and fork-options controls into new query code.
- **Some query rules exist only because of URLs.** An empty list means "unset" because a URL can't tell the two apart, and a fork ID can't contain a dot. Both should be decided on their merits before saved scenario files depend on them in Phase 7.

Freezing the pages, as turn 1 suggested, isn't free either.
They read the same Go structs that slices 3 to 7 reshape, so each slice would have to repair them or break them.

A text box holding the query as TOML avoids all of this.
The page passes the text to the reader the CLI already uses, so it accepts every new clause the day the CLI does.
The results tables and the diagram stay as they are.
Links that carry a query today, such as Inspect and Apply, become buttons that submit the TOML for that bike.

## The server-side option

Matt asked whether Go has a solid equivalent of Phoenix or Rails.

- **Like Rails:** the standard library with `html/template` and HTMX is the normal Go way to do this, and it is neither niche nor a toy. But browsers submit forms as flat key and value pairs, so nested queries would still need something like today's dotted format.
- **Like Phoenix LiveView:** nothing in Go has that standing. The most active library I found is [jfyne/live](https://github.com/jfyne/live), still at version 0.16 in February 2026 with roughly 740 stars. [canopyclimate/golive](https://pkg.go.dev/github.com/canopyclimate/golive) appears to have stopped in 2024.
- **The serious candidate is Datastar.** The browser holds the page's state as nested JSON and sends it with each request, and Go replies with HTML. That removes the flat format without Node or TypeScript. It reached 1.0 in April 2026 according to [its podcast listing](https://podcasts.apple.com/us/podcast/datastar-the-hypermedia-framework/id1792334300), and it has an [official Go SDK](https://github.com/starfederation/datastar-go). I did not find the official release notes or try it.

I still recommend React, for two reasons:

- **Rust.** With server-side HTML, the UI is part of the server, so a port has to rewrite every template. With an API, the UI is untouched.
- **Maturity.** Datastar's 1.0 is eight months old, and Matt has ruled out depending on something niche.

Datastar wins on having one language and no frontend build. If Matt cares more about that than about Rust, it is a reasonable choice and I would prototype it before committing.

## What the Rust port would and wouldn't get

- **It gets a clean swap.** A Rust server could also take over one endpoint at a time and pass the rest to Go.
- **It still has to port everything behind the API**, including the diagram code (`internal/web/diagram.go`, 1,093 lines).
- **It isn't a reason to choose Rust.** [POST_MORTEM_V2_RUST.md](../POST_MORTEM_V2_RUST.md) found that Rust took nearly twice the production code for comparable features, and the Goal in [DESIGN.md](../DESIGN.md) rules out exploring other languages. The recorded API cases are worth having without a port, so that is all the outcome asks for.

## Corrections to turn 1

- **Less code disappears than its line counts suggest.** Of the 2,485 template lines, 1,655 are CSS and about 330 are form markup. React also needs its own form code. The case for the move is that new query features stop costing page and URL work, not that the total shrinks.
- **The query structs can't be sent as JSON yet.** I tested it: an unset `Optional` is written as `{}`, and decoding the starting `/compare` query back fails on `limit.rows` and `limit.rows_per_frame`. Whole numbers need care too, because `document.Decode` accepts only `int64` for them and Go's JSON decoder produces `float64` by default.
- **The CLI readout is not yet enough for the page.** The `/bike` page's comparison with the published chart is computed in `internal/web` and appears nowhere in `bikegeo bike`'s JSON.
- **`?q=<base64url JSON>` brought back what Matt objected to**, a request packed into URL arguments. The outcome now keeps that state after the `#`, where only the browser reads it.
- **Cold start:** turn 1 asked whether to commit the built frontend. I say yes, because `go:embed` fails to compile when the files are missing. The cost is a noisy generated file in diffs.

## Questions for Matt

### 1. What should the browser show until Phase 8?

You agreed to stop building temporary form code. That leaves what happens to `/compare` and `/bike` in the meantime:

- **Text box (recommended).** Each page has one box containing the query as TOML, a submit button, and today's results and diagram below. You lose the dropdowns and number fields until the React UI arrives, and pages can no longer be bookmarked. In return, the pages can run every new query feature as it lands.
- **No pages.** Delete both now and use only the CLI until Phase 8. This is the least work, but you have no diagram or results table for all of Phases 6a to 7.

Would you use the text box enough to make it worth keeping the results pages working through those phases?

**Recommendation:** the text box. If you choose no pages, the order of work stays the same and the pages are deleted instead of converted.

<!-- Your response here. -->

Text box is fine.

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->

I think we have consensus on the Go layer becoming a CLI and API server, both serving essentially the same API; as well as a simple idiomatic React app UI layer.

What remains is all the planning work to integrate this change of direction into the current query evaluator rewrite. This turn has rightly identified some edge cases. I want the next turn to look for planning and implementation order issues as well; don't trust turn02.md to have identified or characterized them all correctly.

The point about JSON representability is an important realization, and I think we need a project-wide rubric for designing our serialization objects that avoids them. Let's formalize that and use it going forward. What follows is my imitial stab at such a checklist:

# Cross-Format & Cross-Language Serialization Danger Zones

When designing data models (configurations, persisted records, queries, and wire payloads) intended to round-trip losslessly across **JSON, TOML, YAML, and Protocol Buffers (`proto3`)** using canonical libraries in **Go, Rust (`serde`), JavaScript, and Python**, schemas must stay within the strict structural intersection of all four formats and runtimes.

Below are the primary serialization danger zones and how to avoid them.

* **Distinguishing Unset, `null`, and Zero Values (`0`, `""`, `false`):**
  * **The Trap:** JavaScript distinguishes `undefined` (omitted) from `null`, while JSON and YAML allow explicit `null` literals. However, TOML has no `null` concept at all (missing values must be omitted keys), and standard `proto3` scalar fields use implicit presence—meaning `0`, `""`, and `false` are not written to the wire and collapse into "unset" upon deserialization.
  * **The Rule:** Never attach distinct semantics to `null` versus omitted fields. Design complete records and configurations so that a field's natural zero value (`0`, `""`, `false`, or an `UNSPECIFIED = 0` enum variant) is semantically identical to "unset." Where `0` or `false` is an active, meaningful target value (such as signed coordinates, zero-offset measurements, or filter predicates in queries), either wrap the criterion in an optional sub-object/message (which retains explicit presence across all four formats), use an explicit multi-state enum, or mandate `proto3` `optional` presence consistently.

* **64-Bit Integer Precision Loss in JavaScript:**
  * **The Trap:** Go, Rust, Python, TOML, and Protobuf natively support signed and unsigned 64-bit integers (`int64` / `uint64`). JavaScript's standard `JSON.parse` decodes all numbers into IEEE 754 double-precision floats (`Number`), silently corrupting integers outside the safe range of $\pm(2^{53} - 1)$ (`9,007,199,254,740,991`).
  * **The Rule:** Restrict raw numeric integer fields to values within $\pm(2^{53} - 1)$ (or 32-bit integer bounds where practical). Serialize full 64-bit integers, bitmasks, high-precision timestamps, and large identifiers as strings (matching canonical `protojson` behavior for `int64`/`uint64`).

* **Non-Finite Floating-Point Values (`NaN`, `Infinity`, `-Infinity`):**
  * **The Trap:** IEEE 754 floats in Go, Rust, Python, JS, TOML, YAML, and Protobuf binary wire format can represent `NaN` and `±Infinity`, but RFC 8259 JSON strictly forbids them. Standard JSON serializers either error out at runtime or silently rewrite them to `null`.
  * **The Rule:** Prohibit `NaN` and `±Infinity` in externalized data structures; reject them at serialization boundaries or represent domain concepts like "unbounded" using explicit schema fields or sub-objects.

* **Polymorphism and Tagged Unions (Sum Types):**
  * **The Trap:** Internally tagged unions (`{"type": "foo", "x": 1}`) and untagged structural unions (`10` vs `[10, 20]`) are common in handwritten JSON/TypeScript, but `proto3` cannot express them natively, Go's `encoding/json` requires custom unmarshaler boilerplate for every format, and YAML parsers frequently misguess untagged scalar types.
  * **The Rule:** Represent sum types strictly as externally tagged single-key wrapper objects (e.g., `{"variant_a": {...}}`). This layout maps directly to `proto3` `oneof`, Rust's default `serde` enum representation, and plain Go structs with optional pointer fields without custom parser code.

* **Non-Object Root Payloads:**
  * **The Trap:** JSON and YAML allow bare primitives (`42`, `"ok"`) or bare arrays (`[1, 2, 3]`) at the document root. TOML documents and Protobuf messages strictly require a top-level key-value table/message.
  * **The Rule:** Every top-level payload must be a key-value object/struct. Wrap top-level lists inside a named field on a root object (e.g., `{"items": [...]}`).

* **Heterogeneous Arrays and `null` Array Elements:**
  * **The Trap:** JSON, YAML, and dynamic languages allow mixed-type arrays (`[1, "two", true]`) and sparse arrays containing `null` (`[1, null, 3]`). Protobuf `repeated` fields require homogeneous element types and forbid `null` elements; Go, Rust, and older TOML 0.5 parsers also expect typed, non-null elements.
  * **The Rule:** Arrays must contain homogeneous, non-null elements. If elements vary in shape, make it a homogeneous array of externally tagged union objects.

* **Non-String Map Keys:**
  * **The Trap:** YAML and Python allow integers, tuples, or booleans as dictionary keys, and Protobuf allows integer map keys (`map<int32, string>`), whereas JSON and TOML strictly require map/table keys to be UTF-8 strings.
  * **The Rule:** Restrict all map/dictionary keys to valid UTF-8 strings (preferring simple ASCII identifiers where keys may become TOML table headers).

* **YAML Implicit Scalar Coercion (The "Norway Problem"):**
  * **The Trap:** Unquoted strings in YAML 1.1/1.2—such as `NO`, `off`, `yes`, `1.20`, `0123`, or `2026-12-16`—can be silently parsed into booleans, floats, octal numbers, or native date objects by dynamic YAML loaders before reaching application logic.
  * **The Rule:** Deserialize YAML strictly against static target schemas (typed Go/Rust structs or validated schemas in Python/JS) rather than untyped generic maps, and quote ambiguous string literals when emitting YAML.
