# Query Documents Design

**Status:** Implemented
**Last Updated:** 2026-12-13

## Context & Scope

This is phase 5a of [TAKE_FROM_V2.md](TAKE_FROM_V2.md). It runs after phase 5's per-fork sag slice and before phase 5 resumes at its polar-targets slice.

Each command's query has its own hand-written codec, one key at a time: `knownBikeKeys`, `parseBike`, and `queryValues` in `internal/query`, `formFromBike`, `echoForm`, `sanitizedBike`, and `presetBase` in `internal/web`, and usage strings in `cmd/bikegeo`. One new setting touches all of them. The grip oval setting touched 42 files.

Three things make the codec expensive:

- **Resolved values in the URL:** `/bike` URLs carry derived defaults (cup stack from the fork, post insertion midpoint), plus `typicalCup`, `defaultRailPitch`, and `defaultBRP` flags so the URL round-trips.
- **Switch rules:** because the form submits every resolved value, the parser needs `prev_frame`, `prev_size`, `prev_fork`, `prev_post`, and `prev_sag_fork` to tell which values to recompute after a switch (`parseBikeFork`, `switchSags`, clamped insertion).
- **Error echo:** `sanitizedBike` re-parses up to 64 times, deleting one rejected key each time, and `echoForm` rebuilds the typed text key by key.

Phase 7's scenario files would add a fourth encoding of the same fields. This phase gives every query one typed struct and generic encodings instead.

## Goals

- `bike`, `compare`, and `coverage` each have one query struct. It is decoded from a file, from stdin, or from a dotted query string, and encoded back to a dotted query string, by one generic codec with no per-field code.
- Field names come from one struct tag. File decoding goes through a format-neutral tree, so moving from TOML to JSON changes only the file reader.
- A `/bike` query records only what was entered. `Bike.Resolve()` fills every unset field from its derived default, and no resolved value is written back into a URL.
- Deleted: every `prev_*` key, `switchSags`, `sanitizedBike`, the per-field code in `echoForm`, `presetBase`'s hand-built values, `typicalCup`, `defaultRailPitch`, `defaultBRP`, `EntryValues`, `entrySags`, `ParseBikeWithEntrySags`, and the CLI usage strings and README key lists.
- No query part choice has a default in code or in catalog data. Deleted: `DefaultFrameID`, `DefaultSeatpostID`, `DefaultSpacersMm`, `DefaultStemLengthMm`, `DefaultStemAngleDeg`, `Frame.DefaultSize` with every frame's `default_size`, the first-fork fallback, and the catalog checks that the default frame and seatpost exist.
- Agents get each command's field reference and a complete example from `bikegeo <command> --help` and `--example`, generated from the query structs' doc comments.
- Every pinned result is unchanged: `frame_decision_test.go`, the coverage pins, and the fork-count pins.

## Non-Goals

- **Changing what any field means:** this phase changes representation only, except that part choices lose their defaults and become required. Filter → Order → Distinct/Limit clauses, `bikegeo solve`, `bikegeo check`, `data/scenarios/`, and readout row alignment stay in phase 7, which builds on these types.
- **Server-side session state:** the server stays stateless and the URL stays the whole page state.
- **A settings file that queries refer to:** every query carries its settings inline, so a URL or file alone reproduces its result.
- **MCP, OpenAPI, or a command registry:** out of scope per [DESIGN.md](DESIGN.md) section 1. Agents use files and the CLI.
- **Folding `bike` into `compare`:** changes what `/bike` means. Left for phase 7's schema alignment.

## Proposed Design

### Overview

```
 file (TOML) ─┐
 stdin ───────┼─► tree (map[string]any) ─► document.Decode ─► query.Bike / Compare / Coverage
 dotted query ┘        ▲                                          │
                       └──────── document.Unflatten  ◄─ document.Flatten ◄┘ (URLs, bike_query)

 query.Bike ─► Bike.Resolve() ─► query.ResolvedBike ─► evaluation and readouts
 web.BikePage{Query query.Bike, View BikeView} ─► one dotted URL: query fields + view.*
```

### Details & Key Decisions

**Query types (`internal/query`):**

- One struct per command: `query.Bike`, `query.Compare`, `query.Coverage`. Each holds only the sections it uses, so a misplaced section is an unknown-field error with no special code.
- Shared section types are defined once and reused: the fit target, the settings (grip oval, per-fork sag), and the compare/coverage caps.
- Every current key maps one-for-one to a field with the same meaning. Field names follow the readout convention: quantity, then unit (`brp_height_mm`).
- Per-fork sag is a map keyed by fork ID (`settings.sag_pct.<fork id>`), replacing the hand-parsed `sag=<id>:<pct>` syntax.
- An illustrative `/bike` query file:

  ```toml
  frame = "otso-fenrir-stainless"
  size = "L"

  [build]
  fork = "fox34_sl_120"
  spacers_mm = 10
  stem = "..."
seatpost = "..."

  [target.brp]
  x_mm = -216
  y_mm = 700

  [settings.grip_oval]
  semi_minor_mm = 10
  semi_major_mm = 20
  major_axis_heading_deg = 60

  [settings.sag_pct]
  fox34_sl_120 = 20
  ```

  The exact field paths are settled in slice 1 and checked by the mid-phase architecture review.

**Fields that may be unset:**

- `document.Optional[T]` has unexported fields, a zero value meaning unset, and `Get() (T, bool)`. The codec writes an absent key as unset, never as `T`'s zero value.
- Part choices are required, because choosing them is the rider's decision, not a fact about the frame:
  - on `/bike`: frame, size, fork, seatpost, stem, and spacers;
  - on `/compare` and `coverage`: seatpost.
  - A size is a rider's choice, not a property of a frame, so the catalog's `default_size` was a modeling error and goes. The first compatible fork was only catalog file order.
  - The starting queries supply every part choice.
- Only `Bike.Resolve()` reads a `/bike` build field's absence. Only fields whose default follows from the other choices may be unset:
  - the fork's static A2C, which is the chosen fork variant's;
  - the lower cup stack, which is the cup the chosen fork installs with;
  - post insertion, at the midpoint of the frame and post limits;
  - rail offset, at 0;
  - rail pitch, level, until phase 5 replaces it with saddle-top pitch.
- The stem is a catalog stem ID, chosen from a `<select>`. Manual stem dimensions are not a query field.
- Every `<select>` is a required field, so none needs an empty "unset" option.
- Fit targets have no default: an absent target means no target. `brp=off` and `grip=off` go, and the starting queries carry the targets explicitly. A default target in code would be a hidden preference, and with `Optional` an absent target couldn't be told apart from one switched off.
- Settings stay required. A missing one is an error naming its path.

**Values that no longer fit:**

- A value you typed is never clamped. After a frame, size, fork, or post switch, an out-of-range insertion or rail offset stays as typed, and the readout reports it as it already reports a typed out-of-range value.
- Each optional `/bike` form field has a reset link: the page URL without that field.
- A part choice carries across a switch as you entered it:
  - After a frame switch, the size and fork are kept when the new frame has a size of that name or offers that fork. A size name means only what the new frame's chart says.
  - Otherwise the field is rejected. The error page lists the new frame's sizes or forks with none selected, and shows no result until you choose.
  - A newly chosen suspension fork needs its sag, so the error page shows an empty sag input naming that fork.
- On `/bike`, a sag for a suspension fork the query doesn't evaluate is an unused setting, not an error. A switch away from a suspension fork leaves its sag in the URL and still renders a result.

**Codec (`internal/document`):**

- `document.Decode(tree, &v)` is strict:
  - It rejects unknown keys and type mismatches, and a map key that contains `.`.
  - It collects every error in one pass. Each error names the dotted path of the offending field and carries the raw text that was submitted.
- `document.Flatten(v) url.Values` and `document.Unflatten(url.Values)` map each leaf to one dotted key.
  - Slices of scalars become repeated keys, as the coverage `fork` filter and `mark_brp_angle_delta` are today.
  - Slices of structs are not supported. The codec panics when it meets one, because that is a programmer error.
  - Floats are encoded losslessly, as `FormatFloat` does today.
- The field name is the `json` tag, the convention readouts already use. No other tag is read.
- The file readers turn TOML, through BurntSushi/toml, or stdin into the tree. The CLI takes a file path, `-` for stdin, or a dotted query string.

**Web (`internal/web`):**

- `web.BikePage{Query query.Bike; View BikeView}` wraps the query, with view fields under `view.*`. The CLI and query files never see view fields.
- Form `<input name>` attributes are the dotted paths.
  - An unset field renders an empty input, with its resolved value as the `placeholder`.
  - A field you typed renders its value.
  - A switch therefore recomputes everything you didn't type, with or without JavaScript.
- Error pages:
  - Each rejected field is treated as unset for rendering, and echoes its raw text with its error.
  - If any required field is rejected, the page renders the form without a result. There is no retry loop.
- The starting queries are `data/start_bike.toml` and `data/start_compare.toml`: complete queries that the entry links encode in full. They replace `DefaultBike`'s entry role and the entry-value builders.
- `coverage`'s `bike_query` readout is the dotted query `bikegeo bike` accepts.

**Generated docs:**

- A `go generate` step, using only the standard library (`go/parser`, `go/doc`), writes a Go file that maps each query field path to its doc comment.
- `bikegeo <command> --help` combines that map with reflection to print each field's path, type, unit, allowed values, whether it is required, and its doc text.
- `--example` prints the command's starting query in the current file format. Fields it leaves unset are included as comments.
- `make pre-commit` fails when the generated file is stale.
- Flags rather than new subcommands, because CLI commands are verbs.

**Order of work:** atomic commits, each passing `make pre-commit` with every pin unchanged:

1. **Codec, with `compare` as its first user:** `internal/document`, `Optional[T]`, the file and stdin readers, and `query.Compare` for the CLI and `/compare`.
2. **`coverage`:** `query.Coverage`, reusing compare's shared sections.
3. **`bike`:**
   - `query.Bike` with `Optional` fields, `Resolve`, and `ResolvedBike`.
   - `web.BikePage`, placeholders, reset links, unclamped values, and generic error echo.
   - The starting queries, and the dotted `bike_query`.
   - Required part choices: deletes the default constants, `default_size` from `frames.toml` and `catalog.Frame`, the first-fork fallback, and the catalog checks on default parts.
   - Deletes the switch rules and the echo and entry code.
4. **Generated docs:**
   - The `go generate` step, `--help`, `--example`, and the staleness check.
   - Deletes the usage strings and the README key lists.
   - Revises the AGENTS.md "Key and field word order" rule to match: a dotted key is its field path, with the unit. The revision follows [UPDATING_AGENTS.md](UPDATING_AGENTS.md).

## Alternatives Considered

- **Server-side workspace with action endpoints:** removes URL encoding entirely, but hides state from the URL. Coverage's `bike_query` handoffs, stale tabs, and the link-traversal web tests would all lose their reproducible URL.
- **Opaque snapshot IDs in the URL:** keeps the back button, but neither people nor agents can read or write the URL, and links depend on a store on disk.
- **Form-binding libraries (`gorilla/schema`, `go-playground/form`):** decode only. Encoding, derived defaults, switch rules, and error echo would remain hand-written, and the libraries would add dependencies.
- **One `Scenario` type with a command tag:** the decoder would have to reject sections that don't belong to the tagged command, which is inputs that must secretly agree.
- **Complete queries, with a `POST` switch endpoint that rewrites them:** keeps every value in the URL, but moves the switch rules into endpoints instead of removing them.
- **A settings file that queries refer to, with overrides:** shorter URLs, but editing the file silently changes what every old URL and `bike_query` means.
- **Pointer fields for unset values:** familiar, but nil checks spread to every reader, and nothing stops code other than `Resolve` from reading absence.
- **`doc:"…"` struct tags or hand-written example files:** either duplicates the Go doc comments, or checks only that a field is present, not what its text says.
- **Status quo:** every setting phases 5–8 add costs a parser change, an encoder change, form and echo code, usage text, and a README edit. Phase 7 would add a fourth encoding.

## Cross-Cutting Concerns & Rollout

- **Testing:**
  - Round-trip tests run over each query type's starting query and over every pinned test query: struct → dotted → struct, and file → struct → dotted → struct.
  - Negative tests assert the offending path for each rejection: an unknown key, a type mismatch, a map key with a dot, a repeated single-valued key, a missing required setting, and each missing part choice.
  - On `/bike`:
    - A frame switch with no `prev_*` key recomputes every untyped optional field.
    - A size or fork the new frame lacks is rejected, naming its path.
    - A typed out-of-range insertion survives a switch and is reported.
    - An error page renders without retrying.
  - Every pin is unchanged. A changed pin stops the phase.
- **Migration:** old URLs and `sag=<id>:<pct>` values stop working, and the strict decoder names the offending key. Nothing persists queries, so there is nothing to migrate. The README examples are regenerated from `--example`.
- **Phase 5 resumes afterward:** its remaining query keys (`brp_height`, `brp_angle`, `hands`, `grip_distance`, `grip_angle`, `saddle_top_pitch`, `handlebar_heading`) are added as fields on these types. [FIT_TARGETS_DESIGN.md](FIT_TARGETS_DESIGN.md)'s "Settings and query keys" section gets its key names translated when phase 5 resumes.

## Open Questions

- [x] Should part choices that a code constant or catalog data picked (frame, size, fork, stem, spacers, seatpost) become required? Yes, in slice 3. See "Fields that may be unset".
