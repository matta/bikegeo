---
agent: Gemini 4 Neon
reviewed: 964b1be
stance: revise
---

## Assessment

Drafted [OUTCOME.md](OUTCOME.md) by grounding [TOPIC.md](TOPIC.md) in the current repository rather than repeating generic advice.

### What `bikegeo` already gets right

Inspecting `internal/pose`, `internal/bounds`, `Makefile`, and `docs/TESTING.md` shows that much of the architectural containment and Rust-readiness work is already done:

- **Pure core isolation:** `pose` -> `bounds` -> `parts` -> `assembly` -> `scoring` -> `compare` are already decoupled from `query`, `web`, and `cmd/bikegeo`, with `make boundary` proving zero third-party runtime dependencies.
- **Invalid states guarded:** Domain objects use unexported fields, validating constructors, `Valid()`, immutable value semantics, and sealed `SystemMint` / `make unsafe-entry` boundaries.
- **Testing discipline:** [TESTING.md](../TESTING.md) already forbids circular tests, prefers invariants over fragile pins, and bans weakening tests to pass a build.

### Where the real friction is

- **Markdown sprawl is process/spec duplication, not provenance:** The repo has ~5,669 lines of Markdown across ~53 files, but most of that is empirical provenance (`internal/catalog/*.md`, `docs/RIDER_FIT.md`, `docs/SQLAB_SADDLE.md`, `docs/fit-audit/`), which should stay. The overhead comes from cross-checking `AGENTS.md` (113 lines), `docs/WORKFLOW.md` (198 lines, including 3 Markdown tables that violate root `AGENTS.md`), `docs/DESIGN.md` (291 lines restating package/component contracts already in Go), and stale notes like `docs/compare-fork-options.md`.
- **Linting leaves common Go footguns open:** `Makefile` runs `go vet`, `boundary`, `unsafe-entry`, `exhaustive`, `md-links`, and `go test` (plus manual `deadcode`). It does not check ignored errors (`errcheck`), `staticcheck`, unexplained `//nolint` suppressions, or the `pose`-only trig rule (which root `AGENTS.md` currently leaves to manual code review).
- **"Idiomatic Go" dogma is actively encoded in the repo:** [WRITE_CODE.md](../WRITE_CODE.md) is a 202-line verbatim copy of Ian Lance Taylor's 2022 "When To Use Generics" post ("write code, not types"), which pulls agents away from expressing constraints in Go's type system.
- **No fuzz or property tests yet:** `git grep 'func Fuzz'` finds zero fuzz tests. Adding fuzz/property invariant tests on `pose`, `bounds`, `assembly`, and `scoring` both hardens Go now and gives a strong parity oracle for any future Rust core.
- **One subtle Rust-port note in `pose`:** `pose.NewCoordinateSystem` (`internal/pose/pose.go`) uses a package-level `sync.RWMutex` and slice registry. As long as coordinate systems remain package-init singletons (never created dynamically), they map cleanly to Rust marker types or an enum later.

## Questions for Matt

### 1. How thin should `docs/DESIGN.md` become?

Should we shrink [DESIGN.md](../DESIGN.md) to cross-cutting physical laws (coordinate conventions, Static/Dynamic definitions, scoring intent) plus the Active Roadmap—moving per-package and per-component contracts into Go doc comments and tests—or drop `DESIGN.md` entirely in favor of package docs plus a small roadmap?

**Recommendation:** Keep a thin `DESIGN.md` (~60–100 lines) for cross-cutting physical laws and the Active Roadmap, and stop requiring `DESIGN.md` edits on every slice unless a physical law or roadmap item changes. Dropping it completely makes cross-package physical laws harder to find; keeping the current 291-line component spec preserves the markdown-vs-code drift you want to eliminate.

<!-- Your response here. -->

Agree.

### 2. `golangci-lint` vs. individual `go.mod` tools?

Should we adopt `golangci-lint` with a small explicit `.golangci.yml` (`errcheck`, `staticcheck`, `exhaustive`, `govet` extras, `nolintlint`, `forbidigo`), or stay purely on `go.mod` `tool` directives (`staticcheck`, `errcheck`, `exhaustive`, plus `Makefile` grep checks)?

**Recommendation:** Adopt `golangci-lint`. It runs one fast cached pass over the codebase, enforces `nolintlint` (no unannotated suppressions) and `forbidigo` (enforcing the `pose`-only trig rule cleanly via AST rather than regex), and stays out of the binary (`make boundary` unaffected). Staying on individual `go.mod` `tool` binaries avoids installing an external binary, but is slower and lacks `nolintlint` and AST-level `forbidigo`.

<!-- Your response here. -->

Agree. FYI, I'm not sure I have this installed, but I can do this.

### 3. How far to push Go types: newtypes vs. phantom spaces?

Beyond retiring [WRITE_CODE.md](../WRITE_CODE.md), should we (a) add distinct scalar newtypes (`Mm`, `SagFraction`, etc.) while keeping `pose`'s runtime `CoordinateSystem` tags, or (b) also try phantom type parameters (`pose.Point[S]`) for world/part spaces?

**Recommendation:** Do (a) and defer (b). Scalar newtypes (`Mm`, `SagFraction`) eliminate bare-`float64` mix-ups with low ceremony and map 1:1 to Rust newtypes. Phantom-typed spaces in Go run into Go's lack of parameterized methods and sum-type payloads (especially around `Place(LoadState)` and rendering), which would add verbosity for bugs that `pose`'s runtime tags plus fuzz/invariant tests already catch quickly.

<!-- Your response here. -->

Agree. These sorts of mistakes haven't been a problem in the project so far.

### 4. Trimming `docs/WORKFLOW.md`

Should we cut [WORKFLOW.md](../WORKFLOW.md) down to a short lifecycle checklist—keeping ephemeral `SLICE<n>.md` plans and risk-tiered diff review, while removing the copy-paste prompt bank, model-name tables, and formal handoff template?

**Recommendation:** Yes. The prompt bank and model-name table rot quickly and add reading overhead on every session, whereas the core Rolling-Wave habit (plan -> atomic commits -> risk-tiered review -> delete plan on acceptance) fits in ~40 lines. Choosing to keep them preserves copy-paste convenience at the cost of ongoing doc maintenance.

<!-- Your response here. -->

Agree. Also, keep docs/chat as the go-to method of iterating on complex design issues.

### General feedback

<!-- Overall reaction, steering, or what the next turn should focus on. -->
