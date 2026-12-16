---
agent: Gemini 4 Neon
reviewed: 5ed606a2
stance: revise
---

## Assessment

Drafted [OUTCOME.md](OUTCOME.md) recommending a staged move to a Go JSON/SVG API + embedded React/TypeScript SPA in Phase 8, while flagging the real toolchain and split-brain tradeoffs honestly.

**Goal/scope note:** [DESIGN.md](../DESIGN.md) section 1 currently excludes an external frontend protocol in favor of the in-process HTMX workbench, and building a new frontend now would displace Phase 6a's remaining slices. Adopting this direction requires Matt's explicit Scope update and staging the SPA into Phase 8 rather than starting it mid-6a.

## Evidence: Cost of Maintaining URI + HTML Form Compatibility

Inspecting the current codebase and the Phase 6a/8 designs shows that flat-URL + no-JS HTML form compatibility is now taxing three layers at once:

- **Current footprint (~13,150 lines outside SVG rendering):**
  - `internal/document`: `999` non-test lines + `582` test lines (`1,581` total) implementing a custom reflection codec to bridge TOML trees and flat `url.Values` ([document.go](../../internal/document/document.go), [dotted.go](../../internal/document/dotted.go)).
  - `internal/web` (excluding `diagram.go`'s `1,093` lines and `diagram_test.go`'s `719` lines): `1,699` non-test Go lines, `2,485` lines of `html/template` (`bike.html`, `compare.html`), and `5,573` lines of `goquery`/handler tests (`web_test.go` alone is `4,303` lines).
- **Schema constraints forced by flat dotted URLs:**
  - Slices of structs are impossible (`checkType` panics in [document.go](../../internal/document/document.go#L420-L423)), forcing micro-syntaxes or dot-free ID maps.
  - Map keys cannot contain `.` ([document.go](../../internal/document/document.go#L197-L199)), which creates a latent hazard for fractional fork lengths like `534.5` ([pass-10-defined-parts-cost.md](../query-clauses-review/pass-10-defined-parts-cost.md#L115)).
  - HTML forms submit empty inputs as `key=`, requiring `queryText`, `blank`, `isBlank`, and `rejectUnknownKeys` ([document.go](../../internal/document/document.go#L328-L377)), while URLs cannot distinguish a 1-element list from a scalar ([document.go](../../internal/document/document.go#L214-L219)) or an empty list from unset—forcing [QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L240) to diverge from SQL on empty `distinct` and leaving blank-string/empty-map mismatches in [TAKE_FROM_V2.md](../TAKE_FROM_V2.md#L108).
  - Readability is already lost: SQL filter expressions (`filter=fork.kind+%3D+%27rigid%27`), multi-key `order`, `distinct`, and query-defined parts (`1,682` bytes / 40 keys for one hermetic bike in [pass-10-defined-parts-cost.md](../query-clauses-review/pass-10-defined-parts-cost.md#L26)) are no longer human-editable URLs.
- **Server-side form-state and error-recovery gymnastics:**
  - Because form submission wipes browser state, `internal/web` must partially decode invalid URLs ([decodeBikePage](../../internal/web/bike_page.go#L68-L106)), filter cascading errors (`followsFromTarget`, [bike_page.go](../../internal/web/bike_page.go#L126-L135)), synthesize `<option value="">Invalid: ...</option>` entries ([bike_page.go](../../internal/web/bike_page.go#L317-L326)), clone `url.Values` for every `ResetURL`/`ClearTargetsURL`/`BasisForkURL`/`ApplyURL`, and merge `StartCompare` into error pages ([compare_page.go](../../internal/web/compare_page.go#L429-L445)).
  - Any field without a rendered `<input>` is silently lost on submit—causing the "lost sag after a fork switch" bug ([TAKE_FROM_V2.md](../TAKE_FROM_V2.md#L105)), forcing Phase 6a slice 1's hidden inputs and "must equal `start_compare.toml`" rejection fence ([QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L359-L360)), and forcing slice 4 to special-case dropping `limit.per_group.by` when `limit.per_group.rows` is cleared ([QUERY_CLAUSES_DESIGN.md](../QUERY_CLAUSES_DESIGN.md#L381)).
- **Duplicated presentation & leaky tests:**
  - `internal/web` maps placements a second time into parallel `*View` structs alongside `internal/query`'s JSON readouts; ad-hoc `1e-4` hardware bound probing (`brpFitNote`, `formatRailPosition` in [compare_page.go](../../internal/web/compare_page.go#L210-L254)) drifted into the web layer as a result.
  - Meanwhile, `5,239` lines of `goquery` tests scrape HTML attributes but still cannot observe real browser form behavior (such as HTML5 `min`/`max` blocking submits in [TAKE_FROM_V2.md](../TAKE_FROM_V2.md#L106)).
- **Phase 8 scaling wall:**
  - Exposing arbitrary filter lists, multi-key sort reordering, arbitrary `distinct`/`per_group` column pickers, multi-seatpost comparisons, `map[string][]float64` multi-sag-per-fork lists, query-defined parts, polar-vs-Cartesian BRP switching ([DESIGN.md](../DESIGN.md#L88)), and interactive fit-envelope/coverage views in no-JS `GET` forms requires a bespoke server-side form-to-clause translator plus `POST`→`303`→`GET` loops ([pass-11-final-synthesis.md](../query-clauses-review/pass-11-final-synthesis.md#L260)). HTMX does not remove that server-side state serialization cost under the no-JS rule.
- **Who actually uses `Flatten`/`Unflatten` today:**
  - `git grep` shows almost every production call lives in `internal/web` and URL link builders (`CompareEntryURL`, `BikeEntryURL`, `RowBikeURL`), plus only two CLI touchpoints: [cmd/bikegeo/main.go](../../cmd/bikegeo/main.go#L129) (accepting dotted strings on the CLI) and `coverage`'s `bike_query` field ([internal/query/coverage.go](../../internal/query/coverage.go#L195)), which could instead emit a structured JSON `query.Bike` object.

## Tradeoff Comparison: Go SSR vs. Go JSON/SVG API + React SPA

| Dimension | Current: Go SSR + Dotted URLs + HTML Forms (+ HTMX) | Proposed: Go JSON/SVG API + Embedded React/TS SPA |
|---|---|---|
| **Query codec** | Bridges TOML ↔ flat `url.Values` (`Flatten`/`Unflatten`, `blank`, no struct slices, no dot keys). | Standard JSON for HTTP API + TOML for files; `dotted.go` and blank-form handling can retire. |
| **Go web layer** | ~1,700 Go lines + 2,485 template lines + ~5,570 `goquery` test lines, growing sharply in Phase 8. | Thin ~250–400 line HTTP JSON/SVG router sharing CLI structs, plus `go:embed` of built assets. |
| **Error handling** | Server partial-decodes, echoes raw text, fakes `<option>`s, clones reset URLs, preserves hidden inputs. | Client keeps JSON query in memory; `400` returns `[{path, message}]` and UI highlights fields in place. |
| **UI scalability** | Fights HTML forms on dynamic lists, multi-sag maps, custom parts, polar/Cartesian toggle, SVG brushing. | Natural fit; handles arbitrary TOML/JSON scenarios without "form can't express this" rejections. |
| **Split-brain risk** | Very low (no client JS). | Real risk: requires strict rule that Go owns all physics, validation, query execution, and SVG generation. |
| **Cold-start durability** | Highest: Go stdlib + `BurntSushi/toml`, zero frontend build, ~3s `go test ./...` ([POST_MORTEM_V2_RUST.md](../POST_MORTEM_V2_RUST.md#L171-L173)). | Adds Node.js + `npm` + Vite + React + TypeScript + `node_modules`. Manageable with lockfile + `go:embed`, but permanently ends pure-Go zero-build simplicity. |
| **Go ↔ UI testing** | Single-process `goquery` HTML tests (fast, brittle on markup, blind to browser quirks). | Fast Go tests on the JSON API + generated TS types (`go generate`) + targeted Vitest tests. |

### What a next reviewer should scrutinize

1. **Cold-start / dormancy cost vs. `v2` Rust post-mortem:** [POST_MORTEM_V2_RUST.md](../POST_MORTEM_V2_RUST.md#L169-L173) valued zero-dependency cold-start durability after months away on the bike. Verify whether a committed `package-lock.json` + committed or CI-built `dist/` bundle keeps cold-start friction acceptable, or whether committing generated `dist/` into git creates noisy diffs.
2. **Role of `internal/document` without dotted URLs:** Even without `dotted.go`, `internal/document` still provides strict unknown-key rejection across TOML/JSON, `Optional[T]`, `Write` (commented `--example` TOML), and `Fields` (`--help` and future TS codegen). Check how much of `internal/document` actually shrinks versus stays.
3. **Middle-ground check:** If the web UI only needs `v2`'s read-only scenario viewer plus a few simple what-if controls (leaving complex relational queries in TOML + CLI), pure-Go SSR avoids a second toolchain altogether. That scope choice is Matt's (`T01-1`).

## Questions for Matt

### 1. Should `bikegeo` pivot to a Go JSON/SVG API + React SPA, or narrow the SSR web UI?

Given that Phase 6a's relational query engine is much richer than flat HTML forms, do you want the web workbench to grow into a full interactive explorer for it (justifying a Go JSON/SVG API + embedded React/TypeScript SPA), or would you rather keep pure-Go SSR/HTMX by deliberately scoping the browser UI to a simpler viewer/tweak surface while complex queries stay in TOML + CLI?

**Recommendation:** Pivot to a Go JSON/SVG API + minimal embedded React/TypeScript SPA for Phase 8, keeping all physics, validation, query execution, and SVG rendering strictly in Go. Staying on no-JS HTML forms while exposing Phase 6a's clauses in Phase 8 will cost more total complexity for a worse UI; narrowing SSR avoids the Node toolchain permanently, at the cost of keeping rich query exploration CLI-only.

<!-- Your response here. -->

I'm inclined to agree.

Honestly, I'd slightly prefer a purely server side architecture, like Phoenix or Rails, but I'm not sure those exist for Go in a viable form, and I don't want to take on a dependency on a niche or "toy" subsystem.

### 2. Should the CLI drop dotted query strings along with the web forms?

If the web moves to JSON API requests, the only remaining users of `document.Flatten`/`Unflatten` are CLI dotted-string arguments (`bikegeo compare "build.seatpost=..."`) and `coverage`'s `bike_query` string. Should we retire dotted URL queries altogether (CLI takes TOML/JSON files or stdin `-`, and `coverage` emits a structured JSON `bike_query` object), or keep dotted strings as a CLI one-liner convenience?

**Recommendation:** Drop dotted query strings and delete `dotted.go` + blank-form handling. Agents already prefer TOML/JSON files and stdin for Phase 6a's multi-clause queries, and dropping flat encoding removes the ban on slices of structs and dot-free map keys. Keeping dotted strings preserves short CLI one-liners at the cost of maintaining `dotted.go` and its flat-schema restrictions forever.

<!-- Your response here. -->

Yes, if we go this route, definitely yes.

### 3. What happens to the current SSR `/bike` and `/compare` pages during Phase 6a–7?

Phase 6a slice 1's next commits add hidden inputs and a per-field rejection fence on `/compare`, and slices 3–7 add more temporary form workarounds—all slated for replacement in Phase 8. If you adopt the API + React path, should we (a) skip new form-rejection fences and freeze/park the existing SSR pages on starting queries (or delete them early once the JSON API exists) until Phase 8 builds the React workbench, or (b) keep maintaining SSR parity through Phase 6a–7 so you have working browser pages every day in the meantime?

**Recommendation:** Option (a)—stop building throwaway form-rejection fences and hidden-input workarounds in Phase 6a (either keep `/bike` and `/compare` minimally working for starting queries or retire them once the JSON API lands), so Phase 6a–7 focus purely on the query engine, incompatibilities, and saved scenarios. Choosing (b) keeps the old web pages strictly rejecting unsupported URLs during Phase 6a–7 at the cost of writing and testing temporary form code you plan to delete in Phase 8.

<!-- Your response here. -->

Agreed.

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->

I generally agree. Subject to an option that hasn't been considered yet, I am happy with this path in general.
