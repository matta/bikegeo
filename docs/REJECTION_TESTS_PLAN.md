# Rejection Tests by Owner Plan

**Status:** Approved  
**Last Updated:** 2026-12-13  

## Context & Scope

Since phase 5a, every query surface rejects invalid input the same way. `bikegeo bike`, `compare`, and `coverage` and the `/bike` and `/compare` pages turn their input into a tree. They decode it with `internal/document` and resolve it with `internal/query`. Those two packages hold every rule about which values are valid, and their own tests check those rules, naming the rejected path.

Several surface tests still restate those rules, one row per invalid value, through the whole CLI or HTTP handler:

* **`bikegeo coverage`:** `TestRunCoverageRejectsInvalidInput` has 25 rows. Nearly all repeat `TestParseCoverageRejectsInvalidQueries` in `internal/query`: the same `filter.fork`, `limit.rows`, `scenarios`, `brp_x`, `view.mode`, and anchor cases.
* **`bikegeo compare`:** most rows of `TestRunCompareErrors` are unknown keys (`bar_option`, `brp`, `frame`, `rail_pitch`) that `TestResolveCompareRejectsInvalidQueries` already rejects.
* **`bikegeo bike`:** the unknown frame, multi-variant fork, out-of-bounds insertion, and half target rows of `TestRunBikeHelpAndErrors` repeat `internal/query` bike rejections.
* **`/bike`:** `TestBikeWorkbenchRejectsInvalidQuery` has 14 rows of validation reasons, several for the same field (`-1` and `NaN` for `build.lower_cup_mm`). `TestBikeFormHasEveryQueryField` already checks, for every field by reflection, that a rejected value is echoed and its control is marked invalid. That test is the model this plan follows.

Repeating a rule at a surface costs a test edit in three places whenever the rule changes. It also makes it unclear which test owns a rule. When a surface test fails, it doesn't say whether the rule or the surface broke.

The other commands are not affected. `cmd/geosolve` tests one unknown target, `cmd/narrowing` has no tests, and `cmd/fielddocs` takes no query.

Two coverage rows target `1.7e308`. The floating-point threat model in [AGENTS.md](../AGENTS.md) bans testing astronomical magnitudes, so those rows go whatever this plan decides.

## Goals

* Each rejection rule is tested once, in the package that enforces it: `internal/document` for decoding, `internal/query` for resolving.
* Each surface tests only what it owns, with one case per kind of behavior, not one per invalid value.
* No rejection rule loses its test when surface rows are deleted.

## Non-Goals

* Changing any rejection rule or error message.
* The typed test queries work in [QUERY_TEST_CONSTRUCTION_DESIGN.md](QUERY_TEST_CONSTRUCTION_DESIGN.md). The two are independent, but this plan shrinks that one's `cmd/bikegeo` and `internal/web` steps, so it should land first.
* Tests of surface behavior that only looks like a rule, such as how `/bike` shows a half-entered target. Those stay.

## What each surface owns

### The CLI

`readDocument` in `cmd/bikegeo/main.go` and each command's run function own:

* choosing stdin, a dotted query, or a file from the one argument, and reporting a missing file;
* `url.ParseQuery` errors, which the CLI reports as "invalid query" (`%zz` escapes, `;` separators);
* argument count, usage text, and `--help`;
* exit codes: 2 for bad input, 1 for a failed evaluation or a failed write;
* nothing on stdout on error, with the rejected path on stderr;
* applying no default of its own. `TestRunRejectsMissingSag` and `TestRunRejectsQueriesMissingGripOval` check that the CLI injects no sag or grip oval, which is a claim about the CLI, not about `internal/query`. They stay.

Each command keeps one case for each of these, plus one decode rejection and one resolve rejection to prove both kinds reach stderr with exit 2.

### The web pages

The handlers and templates own:

* status 400 with a full HTML page, an error banner, a reset link, and no results or diagram;
* echoing each rejected field's raw text in its control and marking that control invalid, which `TestBikeFormHasEveryQueryField` and `TestCompareFormHasEveryQueryField` already cover for every field;
* page-specific presentation of an error, such as which control a half-entered target marks, or showing a rejected select option as "Invalid: nope";
* recovering from an error through the reset and preset links.

A web test row is kept when it checks one of these, and goes when it only shows that another value of an already-covered field is rejected.

## Plan

Each step is one commit that passes `go vet ./... && go test ./...`, and `make pre-commit` before committing.

1. **Find the gaps mechanically.** Before deleting anything, measure which lines of `internal/document` and `internal/query` only the surface rejection tests reach. Run the surface rejection tests with `-coverpkg=./internal/document,./internal/query` and the two packages' own tests with the same flag. Any line covered by the first and not the second is a rule tested only at a surface. Read each such row by hand too, since coverage misses a rule whose code also runs for valid input. Likely gaps are the BRP-to-HandGrip closure check and the `landmarks.brp_angle_delta_deg` rejections.
2. **Move the gaps down.** Add each missing rule to the `internal/query` or `internal/document` rejection tables, asserting the rejected path and reason, as AGENTS.md requires. Drop the two `1.7e308` rows instead of moving them.
3. **Trim the CLI tables.** Reduce `TestRunCompareErrors`, `TestRunBikeHelpAndErrors`, and `TestRunCoverageRejectsInvalidInput` to the cases the CLI owns. The three commands share `readDocument` and the same exit code rules, so one table over all three commands replaces the three tables. The table holds errors only, including too many arguments printing the usage line with exit 2.

   Help moves to `help_test.go`, which already loops over every query command. `--help` is a success path (exit 0, output on stdout, empty stderr), so it doesn't belong in a table of errors. One test checks, for each query command, that `<command> --help` exits 0 with an empty stderr and prints `usageLine()`. This replaces the hand-written usage strings in `TestRunCompareHelpAndUsage`, `TestRunCoverageHelp`, and the help half of `TestRunBikeHelpAndErrors`. A second test checks that `bikegeo` and `bikegeo --help` list the commands. The three doc-comment phrases `TestRunCoverageHelp` looks for are dropped: `TestHelpListsEveryFieldOnce` checks that every field is listed, and `cmd/fielddocs`' freshness test checks that the field docs follow the doc comments. A new command, such as phase 7's `solve`, then needs only an entry in the command list.
4. **Trim the web tables.** Reduce `TestBikeWorkbenchRejectsInvalidQuery` and similar tables to the cases each page owns. Keep the half-entered target tests, select-option echo tests, and recovery tests.
5. **Record the rule.** Add a line to [TESTING.md](TESTING.md), following [UPDATING_AGENTS.md](UPDATING_AGENTS.md): a rejection rule is tested in the package that enforces it, and a surface test checks how the surface reports a rejection, with one case per kind of behavior.

## Reviews

Run [review-falsification](../.agents/skills/review-falsification/SKILL.md) after step 4, in fresh context. Ask it to check that every deleted row's rule still fails a test in `internal/document` or `internal/query` for the same path and reason, and that each surface still fails a test when its own reporting breaks, for example when an exit code changes, stdout is written on error, or a control is no longer marked invalid. Then run [review-simplification](../.agents/skills/review-simplification/SKILL.md) on the trimmed tables. No production code changes, so review-architecture is not needed.

## Open Questions

None.
