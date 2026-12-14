# Typed Test Queries Design

**Status:** Approved  
**Last Updated:** 2026-12-13  

## Context & Scope

Most tests of `/bike`, `/compare`, and coverage describe their scenario as a hand-written dotted query string, such as `"build.fork=basis"` or `fenrirAsSurveyed + "&build.post_insert_mm=122.7"`. The `querytest` helpers merge that string into the starting query, unflatten it, and decode it into a `query.Bike`, `query.Compare`, or `query.Coverage` before the test reaches the code it is about. About 340 such literals are spread across the test files. Most are in `internal/query` (`bike_test.go` 62, `coverage_test.go` 60, `compare_test.go` 57), `cmd/bikegeo` (about 70), and `internal/web` (about 55).

Those query structs are plain file-schema structs with exported fields, and `Resolve()` is where their invariants are checked. So a test can build the struct directly and skip the text form. Only tests whose subject is the text form (the dotted-key codec, form field names, and the CLI argument surface) need to write it.

## Goals

* A test that is not about query encoding builds its query as a `query.Bike`, `query.Compare`, or `query.Coverage` value, starting from the starting query and setting the fields it is about.
* Renaming a query field breaks scenario tests at compile time, and gopls rename updates them, instead of each test failing at runtime with an unknown-key error.
* The dotted-key codec is tested from inputs chosen to cover its encoding cases, not from business scenarios copied from other tests.
* Hand-written dotted strings stay only in tests of the text boundary.

## Non-Goals

* Changing the query structs, the dotted-key encoding, or the URL contract. Saved links and the CLI depend on these, and this change is about tests only.
* Typed builder or option-function APIs (`WithFork(...)`) over the query structs. Assigning fields directly is already typed, and a builder would be a second surface to keep in step with the structs.
* Converting every test in one change. The work goes package by package, and a test that is clearer as a string can stay one.

## Proposed Design

### Overview

Give `querytest` struct-taking versions of its helpers. A scenario test copies the starting query, assigns the fields its scenario changes, and resolves it:

```go
q := query.StartBike()
q.Build.ForkA2cMm = document.Some(495.0)
q.Build.PostInsertMm = document.Some(175.0)
q.Target = query.BikeTarget{} // no targets
b := querytest.MustResolveBike(t, q)
```

Codec tests keep their strings. The codec's round trip is tested in `internal/document`, and the query package round-trips only its starting queries.

### Details & Key Decisions

* **Helpers.** Add `querytest` functions that take a query value and return the resolved query. The bike helper keeps the job `BikeValues` does now: it adds the entry seated sag of every suspension fork the query does not set itself. The coverage helper keeps the job `CoverageValues` does: it drops entry sags of forks the query does not evaluate. These rules then work on the `SagPct` map directly, instead of on the resolver's error strings as `CoverageValues` does today, which removes that loop's string matching.
* **Failure messages.** A test that fails reports `document.Flatten(q).Encode()`, so a failing scenario can still be pasted into the browser or the CLI. This keeps the one real advantage of the strings: being able to reproduce a scenario by hand.
* **Scenarios become values.** Constants such as `fenrirAsSurveyed` and builders such as `frameCockpitsQuery` become functions that return a query struct. `frameCockpitsQuery` then assigns its `pose.Point` target directly instead of formatting it with `FormatFloat` and parsing it back.
* **Where scenarios live.** A scenario stays in the helpers of the package that uses it, and moves to `querytest` once a second package uses it. Today only the idmatch fit-jig targets qualify: `internal/query` and `internal/web` both use them. So `querytest` gets one helper that returns them, read from `measurements.IdmatchJig()`, which also gives them a single source. The Fenrir as surveyed is used only in `internal/query` and stays there. A deliberately altered copy of a scenario, such as the coverage test's BRP x of −219.000123 mm, stays local to its test. Repeated frame and size pairs are catalog IDs, not scenarios, and are not shared.
* **Round-trip tests.** The codec is tested on its own in `internal/document`. `TestFlattenRoundTrip` and its neighbours round-trip a sample struct that, with the three additions below, has every field type the query structs use, and `Flatten` panics on a type it does not support. So the query package does not test the codec again, by reflection or by hand-picked cases. Its round-trip test checks only that each starting query (bike, compare, and coverage) survives Flatten, Unflatten, and Decode unchanged, since those are the queries users start from.
  * `TestBikeQueryRoundTrips` drops `pinnedBikeQueries`. Its comment says the list holds the queries other tests pin, but it is a hand-copied duplicate that nothing keeps in sync, and it has already drifted: its "golden" entry is not the golden query in `TestBikeEvaluate`. Dropping it loses no coverage.
  * The coverage starting query gets the round trip that bike and compare already have.
  * The `internal/document` sample struct gains the three field types the query structs use that it lacks: an optional string (`target.hands`), an optional float (`build.fork_a2c_mm`), and a slice of a named float type (`landmarks.brp_angle_delta_deg`).
* **Web tests.** Web tests build their request URLs from query structs with `document.Flatten(q).Encode()`. A test of the form's field names compares them with the keys `Flatten` writes rather than with literals, because the form has to produce exactly those keys.
* **Where strings stay.** Tests whose input no valid query struct encodes:
  * decoder tests: unknown or retired keys, a blank value meaning unset, Unflatten conflicts, and errors reported by dotted path;
  * web tests of half-filled or blank form submissions and malformed values;
  * CLI tests of the argument surface.

  `TestEntryURLsDecodeToStartingQueries` also stays as it is, since it decodes the entry URLs the code produces rather than literals.
* **Trade-offs accepted.**
  * A struct scenario is longer than a one-line string, especially for optional values (`document.Some(175.0)`) and map keys.
  * A test file no longer shows the exact URL a user would type. The failure message recovers it only when the test fails.

## Cost/Benefit

Benefits:

* **Compile-time checking.** A field rename or type change shows up in the build and in gopls rename, not as a scatter of runtime decode failures. This is where most of the present maintenance cost comes from.
* **Less incidental parsing.** Scenario tests stop depending on the codec, so a codec bug fails the codec tests, not 300 unrelated ones.
* **No float-to-text round trips** in test setup (`FormatFloat` of computed targets).
* **Codec coverage in one place.** The codec's own sample struct covers every field type the query structs use. Today the query package also round-trips six pinned scenarios, which cover only whatever those scenarios happen to set.
* **Intent is visible.** `q.Target = query.BikeTarget{}` says "no targets"; `"target.brp.x_mm=&target.brp.y_mm=&target.grip.x_mm=&target.grip.y_mm=&target.hands="` makes the reader decode it.

Costs:

* **Churn.** About 340 literals in roughly 15 files, though many sit in a few shared helpers and constants. Expect one commit per package: `internal/query` first, then `internal/web`, then a small one for `cmd/bikegeo`'s scenario constants.
* **Reviewer load.** Each converted test must keep its scenario exactly. Since the tests pin results, a mistranslated scenario fails loudly instead of passing silently. The exception is a test whose assertion holds for both the old and the new scenario, and review has to catch those.
* **Verbosity** for one-key scenarios such as `"build.fork=basis"`, which become two or three lines.
* **Overlap with the working tree.** The uncommitted phase work touches `start_test.go`, `querytest.go`, and several of the files to convert, so this should start after that work is committed.

On balance it is worth doing. Start with `internal/query`, where the literals are densest and the round-trip test is misdesigned, then do `internal/web`. In `cmd/bikegeo`, the CLI's input is a query string, so most of its literals test that boundary and stay. Only its few scenario constants convert.

## Alternatives Considered

* **Option A (Builder API in `querytest`):** option functions such as `querytest.Bike(WithFork("basis"), WithInsert(175))`. They read well but duplicate every field as a function that must be kept in step with the struct, which recreates the maintenance problem this design removes.
* **Option B (Named string constants for keys):** `query.KeyPostInsert + "=175"`. This catches key renames but keeps the text round trip, float formatting, and stringly scenarios, and adds a constant per field.
* **Option C (Reflection-driven round trips of each query type):** generate one query with every Optional set and one with every Optional unset, and round-trip both. This tests again what `internal/document` already tests with its sample struct, at the cost of a reflection walker in the query tests.
* **Option D (All scenarios in `querytest` up front):** gives every package the same scenarios, but grows `querytest` with scenarios only one package uses.
* **Option E (Do nothing / status quo):** works, but every field rename means fixing every string by hand, the pinned round-trip list keeps drifting, and the codec stays a hidden dependency of every scenario test.

## Cross-Cutting Concerns & Rollout

* **Testing & Observability:** for each package, `go vet ./... && go test ./...` passes before and after with the same test names. A failing scenario prints its dotted URL.
* **Security / Privacy / Migration:** none. The change is test-only, and the query structs and URL contract do not change.
* **Docs:** when the first package lands, add a line to [TESTING.md](TESTING.md) saying scenario tests build queries as structs and only boundary tests write dotted strings, following [UPDATING_AGENTS.md](UPDATING_AGENTS.md).

## Open Questions

None.

## Implementation Plan

Each step is one commit that passes `go vet ./... && go test ./...`, and `make pre-commit` before it is committed.

### Ground rules for every conversion

* **A conversion changes inputs, never expectations.** A commit that converts tests changes how each query is built and nothing else. If an expected value, tolerance, or assertion has to change, the struct does not describe the old scenario: fix the translation instead of the expectation.
* **Prove each translation mechanically.** While a file is being converted, a temporary `scratch_query_translation_test.go` checks, for each converted scenario, that `document.Flatten` of the new struct (with the sags `querytest` adds) equals the old string's `querytest.BikeValues`, `CompareValues`, or `CoverageValues`. A translation that passes that check is exact, so review can spend its time on what a converted test still proves. Delete the scratch file before committing.
* **No test disappears.** Compare the list of test names from `go test -list . ./<pkg>` before and after each conversion.

### Steps

1. **Commit the work in progress.** The current working tree does not compile, and every later step needs a green `make pre-commit`. Nothing in this plan starts until then.
2. **Fill the codec sample's gaps.** Add an optional string, an optional float, and a slice of a named float type to the `internal/document` sample struct, and update `TestFlattenRoundTrip` and its neighbours to match.
3. **Add the struct helpers and fix the round-trip tests.**
   * Add struct-taking resolve helpers for bike, compare, and coverage to `querytest`, with the sag rules applied to the `SagPct` map, and a helper that returns the idmatch targets from `measurements.IdmatchJig()`. Keep the `url.Values` helpers until their last caller is converted.
   * Add the coverage starting-query round trip, and remove `pinnedBikeQueries` from `TestBikeQueryRoundTrips`.
4. **Convert `internal/query`,** one or two test files per commit, starting with `start_test.go` and the shared builders in `frame_decision_test.go` and `helpers_test.go`, then `bike_test.go`, `compare_test.go`, and `coverage_test.go`. In the first commit, add the line to [TESTING.md](TESTING.md) described under Cross-Cutting Concerns, so later conversions follow it.
5. **Convert `internal/web`.** Request URLs come from `document.Flatten(q).Encode()`, and form field name tests compare with the keys `Flatten` writes. Strings stay only for the boundary inputs listed under Where strings stay.
6. **Remove the `url.Values` helpers** from `querytest` once nothing calls them, including the error-string loop in `CoverageValues`.
7. **Convert `cmd/bikegeo`'s scenario constants.** The CLI's input is a query string, so most of this package's literals test that boundary and stay strings. These are the rejection tables in `coverage_test.go` and `main_test.go`: bad escapes, `;` separators, unknown and retired keys, repeated keys, `NaN`, and cleared required fields. The few constants that describe a fit to run rather than CLI syntax become query structs, which the tests pass to the CLI as `document.Flatten(q).Encode()`. These are `coverageFit`, `coverageAnchorFit`, the anchor keys, `reachedQuery`, `farHandsQuery`, and the compare query in `main_test.go`. This step is one small commit after step 5 and may land before step 6.

### Reviews

Run each review in fresh context, one pass at a time, and resolve its findings before the next, as [AGENTS.md](../AGENTS.md) requires.

* **After step 4 (`internal/query`) and again after step 5 (`internal/web`):**
  1. [review-falsification](../.agents/skills/review-falsification/SKILL.md) first. The main risk in this change is a converted test that still passes but no longer proves what it did, for example an assertion that holds for both the old and the new scenario, or a boundary test converted to a struct and so no longer exercising the boundary. Point the reviewer at the ground rules above.
  2. [review-simplification](../.agents/skills/review-simplification/SKILL.md) second. Its test-hygiene mode checks for verbose struct setup that should be a shared helper, helpers that only one test uses, and dead `querytest` surface.
* **Skip [review-architecture](../.agents/skills/review-architecture/SKILL.md)** unless the `querytest` API grows beyond the helpers in step 3. No production package, type, or boundary changes, and a test-only helper package with this narrow job has no layering to review.
