# Testing Guidelines

How tests in this repository should choose their inputs, where their expected values come from, and what to do when one fails.

## Core principle

A test is only worth something if a correct program passes it and a broken one fails it. If the expected value came from running the code under test, the test can't tell those two apart: it records what the code does, not what it should do.

## Where expected values come from

Every expected value needs a source other than the code under test. Write the source in a comment next to the value when it isn't obvious. Good sources here:

- **Published data:** manufacturer geometry charts and fork drawings, as recorded in each part's source record (`internal/catalog/*.md`).
- **Workshop readings and their independent reduction:** `go run ./cmd/geosolve fenrir` reaches Fenrir landmarks by least squares over the raw readings, a different path from `assembly`'s forward placement. `TestFenrir2026_11_30` checks the session against it.
- **Hand calculations:** small cases worked in plain arithmetic, such as normalized oval radius at a known grip miss, or a placement on a frame simple enough to solve by hand.
- **Invariants and relationships** (see below), which need no expected number at all.

Running the code once and pasting its output is not a source. If a value can only be had that way, the test is a characterization test (see below), and it must say so.

## Prefer invariants to numbers

A relationship that must hold for any correct program survives data changes and still catches real bugs. Examples for this codebase:

- Moving a placement from StaticWorld to DynamicWorld and back gives the original coordinates, and clamped parts keep their lengths and relative angles in both worlds (the handlebar's clamp-to-grip length, for example).
- When fitting reports a target as reached, applying its settings leaves a miss of 0.0 mm.
- The coupled HandGrip target is the entered target moved by exactly the saddle's BRP miss.
- A `/compare` row opened through its `/bike` link reproduces the exact placement and fit outcome the row reported.
- Ranked rows are ordered by fit status, then by physical miss and hardware tie-breaks; every frame in the request produces at least one row.
- What a page or the CLI shows equals the formatted value from `internal/query`, not a literal typed into the test.

A fixed count or position ("row 3 is Salsa Cutthroat", "1355 rows") is a number that changes whenever the catalog does. Assert the relationship the count stands for instead.

## Choose inputs to fit the test

Most of the cost of a data change comes from tests that use the catalog defaults as their input without meaning to. Separate tests by what they are about:

- **Mechanics tests** (fitting, ranking, rendering, URL round trips) pass their own inputs: explicit `target.brp.*`/`target.grip.*` coordinates, trimmed frames (`trimFrames`), and the landmark fixtures in `internal/parts/export_test.go`. A change to the starting queries, default handlebar or catalog must not break them.
- **Starting-query tests** are few, and derive their expectations: "the starting query's BRP target is `Fenrir2026_11_30().Fit.BRP` rounded to 0.1 mm", "an entry link encodes the starting query in full". Never restate a starting value as a literal in a second place.
- **Catalog data tests** belong to `internal/catalog` and the ingest-frame skill: chart consistency, fork placement, seatpost bounds, catalog size.

## Scope each assertion

- **Assert only what the test is about.** A test of an invalid query checks the `bounds.InputError` field, not the full message text.
- **Test a rejection rule where it is enforced.** The package that enforces the rule tests each invalid value. A CLI command or web page tests only how it reports a rejection, with one case per kind of behavior (exit code, error output, invalid control), not one per invalid value.
- **Give each test one reason to fail.** If you can name several unrelated changes that would break it, split it or assert less. A page test may check many cells when every check is about rendering (the cell exists, is formatted, links correctly), not about the physics behind the number.
- **Tolerances carry meaning.** Use a tolerance that matches what the value means: about 0.05 mm for lengths shown at 0.1 mm, the survey's printed precision for survey values, exact equality for values the code only copies. A tolerance chosen because it makes the test pass is a pin in disguise.
- **Test behavior, not structure.** Assert what a function returns or a page shows, not which helpers ran.

## When exact pinning is right

Pin exact values only when the exact value is a contract that something outside the code depends on:

- CLI JSON field names and types, which agents parse.
- URL query keys and their encoding, which saved links and the CLI share.
- Display formatting rules: `(+0.4, +0.0) mm`, 0.1 mm rounding, tier labels.
- Published chart values in the catalog, which are never nudged.

### Golden scenarios

Numerical geometry can drift in ways no invariant notices, such as a quiet change in how pitch is applied. A small set of named end-to-end scenarios guards against that:

- Keep them few and in one place per package, each with a comment naming the scenario and its inputs.
- They pass explicit inputs, never catalog defaults, so only a physical-model change moves them.
- When one changes, the commit says why the new value is physically right. "The output changed" is not a reason.

### Characterization tests

Pins added before a refactor to show that behavior didn't change are temporary scaffolding. Mark them as such in a comment and delete or replace them once the refactor lands.

## When a test fails

- **Never change an expected value just to make a test pass.** If the new value is correct, the commit says why, with reference to the requirement, the measurement, or the physics.
- **A test that fails for a reason unrelated to its name has a bug.** Fix its coupling, usually by giving it its own inputs or asserting a relationship, rather than refreshing its literal.
- **If fixing a test is always "paste the new output", it costs more than it protects.** Rewrite it or delete it.

## Mechanics

- **Build scenario queries as structs:** a scenario test assigns fields on a query struct and resolves it with `querytest`; only a test of the text boundary (the dotted-key codec, form field names, the CLI argument surface) writes a dotted string.
- **Web tests are browserless:** serve each request through `web.New().ServeHTTP` with `httptest`, and read the HTML with `goquery` selectors.
- **CLI tests read JSON:** assert on the JSON the subcommands print, not on its formatting.
- **One-off questions:** use a scratch test, as AGENTS.md "One-off investigations" describes.
