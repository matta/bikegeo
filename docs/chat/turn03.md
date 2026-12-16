---
agent: Gemini 4 Carbon
reviewed: 1e99f4a3
stance: revise
---

## Assessment

Applied Matt's decision on `T02-1` (the interim TOML text box), formalized his cross-format serialization rubric as Section 5 of [OUTCOME.md](OUTCOME.md), and corrected five planning, codec, and implementation-order issues that [turn01.md](turn01.md) and [turn02.md](turn02.md) missed or mischaracterized. Two rubric collisions with existing project rules and Phase 6a query shapes are open for Matt's decision (`T03-1` and `T03-2`).

## Planning & Implementation-Order Audit

Auditing [turn02.md](turn02.md)'s proposed sequence against `internal/document`, `internal/query`, `internal/web`, `cmd/bikegeo`, `cmd/fielddocs`, and [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md) turned up seven concrete ordering and design traps:

1. **Governance updates must come *before* the TOML text-box commit, not after:**
   - Converting `/compare` and `/bike` into unbookmarkable `<form method="POST">` TOML text-box pages directly violates three current rules in root [AGENTS.md](../../AGENTS.md#L97-L107) ("HTMX & Web UI Discipline": `GET`-only forms, `POST` → `303` → `GET` redirects, and URL-encoded active state).
   - Updating [DESIGN.md](../DESIGN.md) (§0–1), [TAKE_FROM_V2.md](../TAKE_FROM_V2.md) (§1, §2.6, Phase 8), [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md) (Web pages, URL-only clause rules, Order of work), and [AGENTS.md](../../AGENTS.md) (via [UPDATING_AGENTS.md](../UPDATING_AGENTS.md)) must be Step 0 before landing code.

2. **`internal/document` JSON support is a prerequisite for deleting `dotted.go`—not Phase 6b/7 work:**
   - [turn02.md](turn02.md) scheduled deleting `dotted.go` (and switching the CLI to TOML/JSON while changing `coverage`'s `bike_query` from a flattened URL string to a `query.Bike` JSON object in [coverage.go](../../internal/query/coverage.go#L195)) *first*, while leaving JSON query encoding/decoding implied for the HTTP API at the end of Phase 6b. That dependency order is inverted: `coverage`'s `bike_query` cannot become a `query.Bike` JSON object that `bikegeo bike` accepts until query structs round-trip cleanly as JSON.
   - [turn02.md](turn02.md) also understated the `Optional[T]` bug: `encoding/json` writes `{}` for **both set and unset** `document.Optional[T]` because `value` and `set` are unexported ([optional.go](../../internal/document/optional.go#L11-L14)), and `encoding/json` writes `"null"` for `nil` slices and maps (`CoverageFilter.Fork`, `CoverageLandmarks.BRPAngleDeltaDeg`, `BikeSettings.SagPct`).
   - Verified with a temporary Go test on this repo's Go `1.27.2`: adding `IsZero() bool` and `MarshalJSON()` on `Optional[T]` (normalizing `-0.0` floats) paired with `omitzero` struct tags on `Optional` fields, optional section structs (`Limit`), slices, and maps makes `encoding/json` omit unset fields and empty sections while emitting `"rows": 0` for `Some(0)` and never emitting `null`.
   - On the input side, `document.ReadJSON` should use `json.Decoder.UseNumber()` so `document.Decode` ([document.go](../../internal/document/document.go#L257-L284)) parses integer tokens via `ParseInt` (rejecting `20.5` for integer fields) and float tokens via `ParseFloat`, while rejecting `null` and non-object roots. On the CLI ([main.go](../../cmd/bikegeo/main.go#L120-L133)), zero arguments should exit 2 with usage (today `arg == ""` falls through `url.ParseQuery("")`), and file/stdin auto-detection is unambiguous because valid JSON object roots begin with `{` after whitespace whereas valid TOML documents never do.

3. **Deleting `dotted.go` does not remove `internal/document`'s flat-schema panics for Slices 3 and 7, and touches ~50 test call sites:**
   - Inside `internal/document` itself (outside `dotted.go`), `Decode` still rejects `"."` in struct and map keys ([document.go](../../internal/document/document.go#L140-L143), [document.go](../../internal/document/document.go#L197-L200)), coerces single scalars into 1-element slices ([document.go](../../internal/document/document.go#L214-L219)), and panics on slices of structs ([document.go](../../internal/document/document.go#L420-L423)).
   - Worse, `document.Write` (used by `--example` *and* by the interim TOML pages' Inspect and Apply buttons) and `document.Fields` (used by `--help` and `cmd/fielddocs`) call scalar-only helpers on map and slice elements ([write.go](../../internal/document/write.go#L78-L109), [fields.go](../../internal/document/fields.go#L95-L105)), so both panic on nested collections (Slice 3's multi-sag) and on slices or maps of structs (Slice 7's query-defined forks and lower cups). Generalizing `Decode`, `Write`, and `Fields` together before resuming Slice 1 prevents mid-phase codec rewrites.
   - `git grep` shows `document.Flatten`/`Unflatten` at ~50 test sites across [cmd/bikegeo/main_test.go](../../cmd/bikegeo/main_test.go#L1130-L1185) (`withStartingQueryArgs` / `overlayValues`), [cmd/bikegeo/coverage_test.go](../../cmd/bikegeo/coverage_test.go#L80), `internal/query/*_test.go` negative decode tests, [internal/querytest/querytest.go](../../internal/querytest/querytest.go#L56-L80), and `internal/web/*_test.go`. Budget deleting `dotted.go` + converting negative decode tests to `map[string]any`/TOML/JSON + swapping the web pages to TOML text boxes as its own focused pre-Slice-1 batch rather than mixing it into Slice 1's `order` commit.

4. **Interim TOML page mechanics and Slice 7's `/bike` alternatives split:**
   - With no query in the URL, `GET /compare` and `GET /bike` render `start_compare.toml` and `start_bike.toml`, and `POST` evaluates the submitted `<textarea>` TOML directly. Not only `/compare` Inspect ([compare.html](../../internal/web/templates/compare.html#L916)) and `/bike` Apply ([bike.html](../../internal/web/templates/bike.html#L1420), [bike.html](../../internal/web/templates/bike.html#L1473)), but also `/bike`'s diagram-framing buttons (`bike` / `seat` / `stem`, currently `<a href>` links on `view.diagram` in [bike.html](../../internal/web/templates/bike.html#L1179)) must submit the active TOML via `POST` so switching zoom does not reset the user's edited TOML back to `start_bike.toml`.
   - [turn02.md](turn02.md)'s claim that *"later slices need no page work to stay in step"* holds for *form* work, not *result* adapters: Slices 2, 3, 5, and 6 still make small updates to `internal/web`'s result views (dropping basis-fork fit in Slice 2; new fork naming in Slice 3; replacing direct `catalog.DefaultSaddle()`/`WheelLabel()` calls in [web.go](../../internal/web/web.go#L437-L461) in Slice 5; per-row seatpost in Slice 6).
   - **Slice 7 is bigger:** [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L266-L268) removes `settings.fork_options` from `query.Bike` and removes `builds` (the top-5 cockpit alternatives) from `bikegeo bike` because alternatives become a separate derived `Compare` query. On the interim `/bike` page, either keep one `fork_options` radio (`selected` | `all`) beside the TOML box that runs the query-layer alternatives derivation, or drop `/bike`'s alternatives table until Phase 8 (where the React UI simply calls `POST /api/compare`).

5. **Readout completeness gaps beyond `/bike`'s chart comparison:**
   - Besides `/bike`'s published-chart comparison (`BasisHtaDeg`, `BasisWheelbaseMm`, `DeltaPitchDeg`, `PublishedWheelbaseMm`, and sliding-dropout note in [web.go](../../internal/web/web.go#L427-L460) and [bike_page.go](../../internal/web/bike_page.go#L450-L465)), keeping zero domain logic in TypeScript requires:
     - **`bike_query` on `CompareRow`:** Today `internal/web` calls `ResolvedCompare.BikeForRow(row)` in Go ([compare_page.go](../../internal/web/compare_page.go#L317)), while `CompareRow` JSON omits `bike_query` (unlike `CoverageBuild`). Emitting `bike_query: Bike` on each `CompareRow` keeps `BikeForRow` (especially with Slice 7 query-defined parts) out of TypeScript.
     - **Static workshop figures:** Phase 8's Selected Build inspector ([TAKE_FROM_V2.md](../TAKE_FROM_V2.md#L51)) shows static workshop stand measurements and static vs. dynamic handling, whereas `BikeResult` currently emits only dynamic `Placement`.
     - **Joint-margin warning thresholds:** `internal/web` currently hardcodes `30 mm` insertion and `5 mm` rail warnings ([web.go](../../internal/web/web.go#L377-L408), noted in [TAKE_FROM_V2.md](../TAKE_FROM_V2.md#L118)); Phase 8 must settle whether those thresholds become explicit settings or retire in favor of displaying raw bidirectional room figures.

6. **`cmd/fielddocs` and `document.Fields` cannot generate TypeScript types from today's readout structs:**
   - Both earlier turns assumed `cmd/fielddocs` / `internal/document/fields.go` can emit TypeScript types for query *and* readout structs. In fact, `document.Fields` panics on pointers, embedded structs ([document.go](../../internal/document/document.go#L391-L393)), and slices of structs, while every tagged readout (`BikeResult`, `BikeFit`, `SaddleFit`, `CompareRow`, `BRPReach`, `LandmarkReach`, `Frontier` in [bike_readout.go](../../internal/query/bike_readout.go), [coverage_brp.go](../../internal/query/coverage_brp.go), and [coverage_frontier.go](../../internal/query/coverage_frontier.go)) hides its wire fields inside custom `MarshalJSON()` methods and unexported/anonymous structs—forcing even Go CLI tests ([coverage_test.go](../../cmd/bikegeo/coverage_test.go#L116-L120)) to decode into `json.RawMessage`. Moving readouts to exported declarative wire structs in Phase 6b (`T03-1`) fixes Go unmarshaling and TypeScript codegen together.

7. **`.gitignore` trap for the committed frontend bundle:**
   - Root [.gitignore](../../.gitignore#L2) currently ignores `dist`. In Phase 8, Vite should build into a dedicated non-ignored embed directory (such as `internal/web/static` or scoping `.gitignore` to `/dist`) so the committed bundle isn't silently ignored.

## Tightening the Cross-Format Serialization Rubric

Matt's 8-point checklist is a strong foundation. Testing each rule against **JSON ∩ TOML ∩ YAML ∩ `proto3`** across **Go, Rust `serde`, JavaScript, and Python** surfaced five subtle traps that Section 5 of [OUTCOME.md](OUTCOME.md) now incorporates:

- **`proto3` forbids `optional` on `repeated` and `map` fields (correcting `turn02.md` on empty lists):** In `proto3`, an empty `repeated` list `[]` or `map` `{}` writes zero bytes and is indistinguishable from omitted unless wrapped in an optional sub-message, and Go's `encoding/json` serializes `nil` slices/maps as `"null"` unless `omitzero` is set. Therefore, [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L240)'s rule that an empty list (`filter = []`, `distinct = []`) means "unset" is *required* by `proto3`, not a URL relic to remove (`T03-2`).
- **`proto3` forbids nested bare collections (`[][]T` and `map<K, repeated V>`):** `map<string, repeated double>` is a syntax error in `proto3`, which directly catches [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L302-L310)'s provisional `map[string][]float64` multi-sag map (`[fork_sag_pct] sid_d1_110 = [15, 20]`). Moreover, `pike_120 = 20` alongside `sid_d1_110 = [15, 20]` (and `filter = "..."` alongside `filter = [...]`, enforced via [document.go](../../internal/document/document.go#L214-L219)) is the exact `10` vs `[10, 20]` untagged structural union the rubric bans (`T03-2`).
- **Payload-less union variants must serialize as `{}` (not bare strings):** In Rust `serde`'s default external tagging, a struct variant `Frontier::Beaten { beaten_by }` serializes as `{"beaten": {"beaten_by": [...]}}`, **but a unit variant `Frontier::OnFrontier` serializes as a bare string `"on_frontier"`**—producing a heterogeneous `string | object` field that breaks `proto3` `oneof` and TOML sub-tables. Requiring empty-struct variants (`Frontier::OnFrontier {}` → `{"on_frontier": {}}`, matching `proto3` `message OnFrontier {}`) keeps all four formats uniform.
- **`protojson` camelCase drift:** Canonical `protojson` rewrites `snake_case` field names (`frame_id`) to `lowerCamelCase` (`frameId`) unless configured with `UseProtoNames: true` (`preserving_proto_field_name=True` in Python). Mandating `snake_case` wire names keeps `proto3` JSON identical to TOML, Go, and `serde`.
- **Native TOML/YAML date literals:** Unquoted dates (`2026-11-30`) decode into format-specific `time.Time` / `Datetime` objects in TOML and YAML 1.1, failing string schemas; requiring quoted ISO-8601 / RFC 3339 strings avoids another cross-format trap.

## Questions for Matt

### 1. Should Phase 6b migrate readouts to externally tagged unions, or keep status-tagged readouts?

Your serialization rubric requires externally tagged single-key wrapper objects (`{"rear_limit": {...}}`) for sum types, whereas root [AGENTS.md](../../AGENTS.md#L139) currently mandates internally `status`-tagged objects (`{"status": "rear_limit", ...}`) across all JSON readouts (`BikeFit`, `SaddleFit`, `CompareRow`, `BRPReach`, `LandmarkReach`, `Frontier`), and [data/seatposts.toml](../../data/seatposts.toml#L6-L60) uses internal `kind = "rigid" | "linkage"` tagging. How strictly should we apply the external-tagging rule (`T03-1`)?

- **Option (a) — Apply everywhere, migrating readouts in Phase 6b and `seatposts.toml` in Slice 5 (recommended):** Replace `AGENTS.md`'s `status`-tagged rule with externally tagged single-key wrapper objects (for rows with many shared fields like `CompareRow`, keep shared fields flat on the row and put the status-specific fields in `outcome: {"reached": {}} | {"rear_limit": {...}}`, using `{}` for payload-less variants). Phase 6b already reshapes readout schemas for `IncompatiblePair` and unit-suffixed names, so doing this there deletes ~350 lines of custom `MarshalJSON` adapters, lets Go tests `json.Unmarshal` readouts directly without `json.RawMessage`, makes exported Go wire structs directly introspectable for TypeScript codegen, and guarantees `proto3` `oneof` / Rust `serde` parity. The cost is updating existing CLI readout consumers in Phase 6b and narrowing outcomes in TypeScript via `"rear_limit" in row.outcome` (or a small helper) instead of `switch (row.status)`.
- **Option (b) — Apply external tagging to inputs, queries, and new data schemas, but keep `status`-tagged readouts:** Preserves `AGENTS.md`'s `status`-tagged readout rule and idiomatic TypeScript `switch (row.status)` discriminated unions, at the cost of exempting readouts from `proto3` `oneof` compatibility, keeping custom Go marshalers, and requiring per-variant Go wire descriptors for TypeScript codegen.

**Recommendation:** Option (a), folded into Phase 6b (for readouts) and Phase 6a Slice 5 (for `seatposts.toml`).

<!-- Your response here. -->

Not sure; see my response below.

### 2. Should Phase 6a query schemas enforce the proto3 collection rules now?

Applying the rubric to [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md) catches three concrete query-schema details before Slices 3–7 freeze them (`T03-2`):

1. **Drop `T | T[]` scalar-to-list shorthand:** Remove [document.go](../../internal/document/document.go#L214-L219)'s URL-era coercion so list fields (`filter`, `order`, `distinct`, sag lists) are always written as arrays (`filter = ["..."]`), never bare scalars.
2. **Avoid `map[string][]float64` in Slice 3's multi-sag key:** Because `proto3` forbids `map<string, repeated double>`, model multi-sag per fork either as an array of records (`[[fork_sag]]` with `model = "sid_d1_110"` and one `sag_pct = 15` per entry, repeated for a second sag) or as a map to a single-field object (`[fork_sag.sid_d1_110]` with `sag_pct = [15, 20]`).
3. **Keep empty list `[]` equal to unset:** Keep [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L240)'s rule that `distinct = []` / `filter = []` means unset, matching `proto3` `repeated` presence rather than adding wrapper objects just to express SQL's empty-group-by collapse.

Should we enforce all three in `internal/document` and [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md) now?

**Recommendation:** Yes to all three (with `[[fork_sag]]` `{model, sag_pct}` or `[fork_sag.<model>]` `{sag_pct = [...]}` chosen when Slice 3 settles the sag key name). Choosing otherwise allows TOML/JSON query conveniences (`pike_120 = 20`, `map[string][]float64`) that cannot map cleanly to `proto3` without schema-breaking wrappers later.

<!-- Your response here. -->

Not sure; see my response below.

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->

#### Vite

Let's not embed the vite app into the Go binary. I want the Go build to be fast and simple. I want to benefit from the vite dev ecosystem (incrememtal reloads, etc). Let's run the two servers separately. ...unless I am missing something obvious here...

#### Scope of our data encoding rubric

The way we encode data must follow our rubric in all cases we encode data: program input, data format, program output. Please make this clear as part of part of the rubric work.

#### Redirection on the cross-format serialization rubric

The cross-format serialization rubric has gone off the rails. Consider this conversation seriously:

> This conversation has turned into a bit of a mess. What began as a simple request to design a JSON schema in a way that could easily interoperate across implementations from many languages turned into a big hairy mess with oneof variant types encoded in ways that are weird and difficult to use from Javascript and idiomatic in what I'd consider to be less "mainstream" use cases (protobuf and rust). What I was hoping to arrive at was something well thought out and considered...something like the way Google expresses their APIs, which are protobut derived but with a subset of semantics that ensure interop with a great many languages and libraries. Help me formulate a set of design guidelines that meet these goals.

The previous rubric got inverted because it treated Rust `serde`'s default enum layout (`{"variant_a": {}}`) as the target, when in fact **Google's Protobuf-to-JSON mapping (`protojson`) and Google's API Improvement Proposals (AIPs) do the exact opposite**.

In `protojson`, a `proto3` `oneof` does **not** create a wrapper object—its fields sit flat on the parent message, with an exclusive-presence constraint. And in Google's API guidelines, when consumers need to switch on a state or variant (especially in TypeScript/JavaScript), Google pairs flat or sub-message fields with an explicit discriminator string/enum (`status` or `kind`), or uses flat optional sub-objects where only one is populated.

Reframing the rubric around **idiomatic JSON and TypeScript ergonomics first**—using Google's `proto3` JSON subset as a discipline against dynamic-typing traps rather than a mandate to leak Rust enum quirks onto the wire—yields a much cleaner set of guidelines for `bikegeo`'s inputs, TOML catalog files, and JSON readouts.

---

## Core Design Principle

**JSON and TOML are the primary human and browser interfaces; static schemas (`proto3`-compatible discipline) are the structural guardrail.** Every payload—program input, on-disk TOML data, and program output—must be immediately ergonomic in TypeScript/JavaScript (`switch (x.status)`, dot-property access, no `null` vs. `undefined` traps) while decoding cleanly into statically typed structs in Go, Rust, and Python without Lossy dynamic guessing.

---

## Cross-Language Data & API Design Guidelines

### 1. Objects & Naming

* **Top-level objects only:** Every file, request, and response root is a JSON object / TOML table (e.g., `{"rows": [...]}` rather than a bare `[...]`). This keeps envelopes extensible (allowing metadata or warnings alongside results later) and satisfies TOML and Protobuf root rules.


* **Consistent `snake_case` field names:** Use `snake_case` everywhere on disk and on the wire (JSON, TOML, Go tags, TypeScript interfaces). Avoid `camelCase` translation layers so a field name in a TOML scenario, a Go struct tag, an error path (`limit.per_group.rows`), and a TypeScript property is literally the same string.



### 2. Presence, Omission, and Zero-Null Discipline

* **No `null` on the wire:** Omit unset optional fields rather than emitting `null`, and reject `null` literals on input. In JavaScript/TypeScript, missing keys become optional properties (`field?: T`), eliminating the `null` vs. `undefined` split.


* **Empty collections equal omitted:** An empty array `[]` or empty map `{}` carries the exact same meaning as an omitted key. Serializers should omit empty slices/maps (or emit `[]` consistently on readouts where helpful for UI iteration, never `null`), and decoders treat missing and empty collections identically.


* **Explicit presence for meaningful zeros:** Never rely on `0`, `""`, or `false` to mean "unset" if zero or false is a valid domain value (e.g., `0 mm` offset, `0°` angle delta, `rows = 0`). Use explicit optional scalar presence (Go `Optional[T]` with `omitzero`, `proto3` `optional`, TypeScript `field?: number`) so `{"offset_mm": 0}` is unambiguously set to zero and `{}` is unambiguously unset.



### 3. Variants & Polymorphism (The Google / TypeScript Way)

Ban untagged unions (`10` vs. `[10, 20]`, or `"auto"` vs. `42`) everywhere. When a value can take one of several shapes, pick between two standard, JS-friendly patterns depending on whether variants share fields:

* **Pattern A — Flat Discriminated Objects (for shared-field records, results, and catalog items):**
Use an explicit string discriminator field (`kind` for structural/catalog types like `"rigid" | "linkage"`, `status` for evaluation outcomes like `"reached" | "rear_limit"`). Variant-specific data lives either as flat optional properties or under a named optional sub-object when grouping clarifies ownership.


* *Why:* In TypeScript, `switch (row.status)` narrows discriminated unions natively with zero helper functions. In TOML (`seatposts.toml`), `kind = "rigid"` reads naturally in flat tables. In Go/Protobuf, it maps cleanly to an enum/string field plus optional fields (or ` serde(tag = "status")` in Rust).




* **Pattern B — Mutually Exclusive Named Fields (for pure "pick one criterion" inputs):**
When an input object chooses one of several distinct parameter blocks with no shared fields (e.g., targeting either Cartesian `xy` coordinates or `polar` reach/angle), put flat optional fields on the parent object (`{"xy": {...}}` vs. `{"polar": {...}}`) and validate that at most one is set.
* *Why:* That is how `protojson` actually serializes a `proto3` `oneof`—as normal optional fields on the parent object, without inventing dummy `{}` empty-object wrappers for unit states (which should simply be string enums like `mode = "auto"`).





### 4. Numbers, Strings, and Scalars

* **Safe integers & float distinction:** Keep numeric integers within IEEE 754 safe bounds ($\pm(2^{53}-1)$, preferring 32-bit bounds); encode 64-bit IDs or hashes as strings. Reject fractional numbers (`20.5`) when decoding integer fields.


* **Finite floats only:** Forbid `NaN` and `±Infinity` on the wire. Represent unbounded ranges by omitting `min` or `max` on a bounds object (`{"min": 10}` means $\ge 10$). Normalize `-0.0` to `0`.


* **Closed string enums (no magic integer enums):** Serialize enums as lowercase `snake_case` strings (`"rear_limit"`, `"rigid"`), never numeric enum codes (`0`, `1`, `2`). Validate against the closed set of known strings at decode time.
* **Formatted scalars as quoted strings:** Represent dates, timestamps (RFC 3339 / ISO-8601), and identifiers as quoted strings—never native TOML/YAML date types or unquoted YAML tokens (`NO`, `off`, `1.20`) that silently coerce in dynamic parsers.



### 5. Collections & Maps

* **Homogeneous arrays (no `T | T[]` shorthand):** Every list field is always encoded as an array (`filter = ["..."]`), never a bare scalar coerced to a 1-element list. Elements share a single static type (which may be a `kind`/`status`-discriminated object).


* **String-keyed maps with simple value types:** Map keys are UTF-8 strings (preferring ASCII identifiers `[a-z0-9_-]` so they work cleanly in TOML headers and JSON alike). Avoid bare multi-dimensional collections like `map<string, number[]>` or `number[][]` when an array of named objects (`[{"fork": "sid_d1_110", "sag_pct": 15}, ...]`) or a map to a named struct (`{"sid_d1_110": {"sag_pct": [15, 20]}}`) gives you a self-describing, extensible schema that works identically in JSON, TOML tables, and Protobuf.



---

## How This Cleans Up Your Open Project Questions

Applying this Google-style subset instead of the Rust-`serde` external-wrapper rubric immediately untangles the friction points in `turn03.md`:

1. **`status`-tagged readouts and `kind`-tagged `seatposts.toml` stay idiomatic (`T03-1`):** You do **not** break `AGENTS.md` or rewrite every JSON readout and `seatposts.toml` into awkward `{"on_frontier": {}}` wrapper objects. Instead, `status: "reached" | "rear_limit"` and `kind: "rigid" | "linkage"` are first-class Pattern A discriminated objects. To fix `turn03.md`'s Go unmarshaling and TypeScript codegen problem, you simply express those readouts in Go as declarative exported wire structs (`Status string` + `omitzero` optional fields/sub-structs) instead of opaque custom `MarshalJSON` closures—giving TypeScript native ` status: "reached"; ... | { status: "rear_limit"; ... }` discriminated unions.


2. **Collection ergonomics stay clean (`T03-2`):** Dropping the URL-era `T | T[]` shorthand, keeping `[]` equal to unset, and replacing bare `map[string][]float64` with either `[[fork_sag]]` records or `[fork_sag.<id>]` sub-tables all earn their keep on pure JSON/TOML clarity and extensibility, without forcing weird sum-type encodings anywhere else.
