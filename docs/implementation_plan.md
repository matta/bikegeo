# Implementation Plan: Development Workflow & Codebase Guardrails

This plan defines how `bikegeo` manages specifications, linting, Go type discipline, and Rust-migration readiness while keeping Go's fast iteration loop. It was adopted from the `docs/chat` workflow thread (last commit holding it: 6f3f90f). Sections 1–5 are the rules each stage applies; section 6 lists the stages.

## 1. Source of Truth & Markdown Hygiene

Keep empirical provenance and active working plans in Markdown, and move behavioral specifications into Go types, doc comments, and tests.

- **Keep provenance records:** Retain manufacturer and workshop evidence (`internal/catalog/*.md`, `docs/RIDER_FIT.md`, `docs/SQLAB_SADDLE.md`, `docs/fit-audit/`). These are primary data sources, not spec duplication.
- **Keep plans ephemeral:** Check in a slice plan (`docs/SLICE<n>.md` or active `docs/implementation_plan.md`) while the work is active, then delete it on acceptance so Git history serves as the archive.
- **Shrink persistent prose:** Keep `docs/TESTING.md` as the testing contract and slim `docs/DESIGN.md` and `docs/WORKFLOW.md` down so agents stop cross-checking duplicate prose against code (see `docs/chat/turn01.md` at commit 6f3f90f).
- **Thin `DESIGN.md`:** Cut it to about 60–100 lines of cross-cutting physical laws (coordinate conventions, Static/Dynamic, scoring intent) plus the Active Roadmap. Move per-package contracts into Go doc comments and tests, and edit `DESIGN.md` only when a law or roadmap item changes.
- **Short `WORKFLOW.md`:** Keep a lifecycle checklist (plan, atomic commits, risk-tiered review, delete the plan on acceptance). Drop the prompt bank, model-name table, and handoff template.
- **Code wins over prose:** When a test or doc comment disagrees with behavioral prose (such as `DESIGN.md` or workflow notes), fix the code or delete the prose; never keep both and reconcile them by hand. Empirical provenance records are data, not behavioral prose—verify them against primary sources instead.
- **Use `docs/chat` for hard design questions:** Iterate complex design issues through this cross-agent protocol, then apply the adopted outcome and archive the thread.
- **Apply existing rules instead of restating them:** Before adding a rule, check whether one already implies it. If so, follow that rule and add nothing. Add a rule only when none covers the case, and write it in general form, folding in any narrower rule it replaces. When trimming, delete a statement that another rule, a check, or the code already covers.
- **Judge each statement when trimming:** For each rule in `AGENTS.md`, `DESIGN.md`, or `WORKFLOW.md`, ask what failure it prevents and whether that failure has happened; delete it if neither is clear. Move a design decision about one package into that package's doc comment. Write what stays as one directive per bullet, for readers who know Go, with no project names in general rules.
- **Account for every removed statement:** In the commit message, mark each one kept, moved (and where), or deleted (and why).
- **Encode repeated mistakes as checks:** Turn recurring review catches into automated linters, `Makefile` checks, or invariant tests instead of adding narrative rules to `AGENTS.md`.
- **No unrequested standalone notes:** Remove stale design notes once their behavior is covered by tests, and do not add permanent status logs or changelogs.

## 2. Planning, Execution & Review Loop

Keep the lightweight Rolling-Wave cadence without heavy prompt or handoff ceremony.

- **Plan before editing:** Inspect committed code, state target files, behavioral/interface impacts, and verification cases in the active slice plan before changing source files.
- **Small atomic commits:** Keep each commit single-purpose and green under `make pre-commit`.
- **Closed-loop verification:** Run builds, linters, and tests after changes and report actual outcomes.
- **Protect tests:** Never weaken assertions, skip cases, or refresh expected numbers just to get a green build (enforced by [TESTING.md](TESTING.md)).
- **Risk-tiered review:** Focus human and frontier-model review on geometry math, physical invariants, state transitions, public interfaces, and test non-circularity; let automated checks carry routine refactors and wiring.

## 3. Go Linting & Deterministic Guardrails

Use static analysis aggressively in `make check` while preserving zero runtime dependencies in `cmd/bikegeo` (`make boundary`).

- **Run them through `golangci-lint`:** One `.golangci.yml` (config `version: "2"`) enables the linters below plus `nolintlint` and `forbidigo`. Install `golangci-lint` as an external pre-built release binary (via Homebrew or the official release script) rather than a `go.mod` `tool`, matching upstream guidance and keeping `go.mod` clean (see `docs/chat/turn03.md` at commit 6f3f90f). Upgrade the external binary when bumping `go.mod`'s Go version.
- **Pin the external version:** The Makefile records the expected release (`v2.15.0` today). `make check` fails with the install command when `golangci-lint version` reports a different one, so every machine runs the same checks (see `docs/chat/turn04.md` at commit 6f3f90f).
- **Catch silent footguns:** Enforce `errcheck` (no ignored errors), `staticcheck`, `exhaustive` (already wired), and stricter `go vet` analyzers (`nilness`, `unusedwrite`). Leave out `shadow`: 29 of its 32 baseline findings are routine `err` redeclarations (see `docs/chat/turn04.md` at commit 6f3f90f).
- **Ban unexplained suppressions:** Require specific linter names and a short justification on every `//nolint` directive.
- **Automate project rules:** Move prose-only rules into mechanical checks—starting with banning direct `math` trig calls outside `internal/pose` and `internal/survey` in non-test code, alongside existing `make boundary` and `make unsafe-entry`.
- **Keep checks fast and local:** Every guardrail belongs in `make check` with deterministic pass/fail output.

## 4. Expressing Design Constraints in Go

Prefer code-enforced invariants over "idiomatic Go" habits that weaken safety.

- **Reject useful zero values for domain objects:** Keep unexported fields, validating constructors, and `Valid()` on domain types (`pose`, `bounds`, `parts`, `assembly`).
- **Retire generic Go dogma:** Delete [WRITE_CODE.md](WRITE_CODE.md). Root `AGENTS.md` ("Idiomatic Go & Encapsulation") already holds the project-specific rules, so only its lead sentence needs to stop pointing at the essay.
- **Add scalar unit newtypes on demand:** Follow `pose.Deg` by wrapping other physical quantities (such as millimeters or dimensionless sag ratios) when a unit mix-up occurs or a new API introduces a confusable quantity, rather than sweeping existing `float64` lengths upfront.
- **Keep polymorphic part interfaces narrow:** Keep `parts.Fork` and `parts.Seatpost` narrow and behavioral; add an unexported sealing marker only if closed-variant enforcement is needed.
- **Keep runtime coordinate-system tags:** Don't add phantom-typed coordinate systems to `pose`. Go lacks parameterized methods and sum types, and runtime checks plus tests already catch these mistakes.

## 5. Invariant Testing & Rust-Migration Readiness

Stabilize and harden the Go codebase first; design module boundaries and tests so a future Rust port (core-only or full) has an exact behavioral oracle.

- **Preserve the pure calculation core:** Keep `pose`, `bounds`, `parts`, `assembly`, `scoring`, and `compare` free of I/O, HTTP, and global state that changes after package initialization. The `pose` coordinate-system registry is filled only by package-level `var` declarations, so it maps to fixed Rust markers or an enum.
- **Keep value semantics and explicit errors:** Continue passing immutable domain structs by value and returning typed errors (`bounds.InputError`) for invalid inputs, reserving panics for programmer/invariant violations.
- **Add property and fuzz tests:** Add Go native `Fuzz*` and property-based invariant tests over `pose`, `bounds`, `assembly`, and `scoring` (finiteness, no NaN/Inf, Static/Dynamic round-trips, clamped-length invariance, solver zero-miss when feasible).
- **Use CLI JSON and invariant tests as the parity oracle:** Treat `bikegeo compare` and `bikegeo bike` JSON outputs plus the core invariant suite as the exact contract if any core package is later ported to Rust.

## 6. Stages

Land each stage as its own commit (or short series), each green under `make pre-commit`:

- **`AGENTS.md`:** Apply "Code wins over prose" to root `AGENTS.md`. Keep rules, their reasons, and definitions the code can't carry; drop lists of current types, files, and call paths that the code already shows. Do it before the remaining `DESIGN.md` sections, so their overlap with `AGENTS.md` is easy to judge.
- **`DESIGN.md`:** Trim it one section per commit. Move each contract a section states into the owning Go doc comment or test (or confirm it is already there) before deleting it, and repoint links from `docs/fit-audit/` and other docs. Start with sections the fit audit doesn't link to. Start slowly: the first few changes stay small and each gets Matt's review before the next begins, until he says to take bigger steps.
- **Fuzz tests:** Add `Fuzz*` invariant tests for `pose`. Fuzz tests for `bounds`, `assembly`, and `scoring` become their own slices on the `DESIGN.md` Active Roadmap.
- **Cleanup:** Move any rules from sections 1–5 that are not yet in code or root `AGENTS.md` to where they belong. The rules for judging and trimming statements go into a repository document on how to update `AGENTS.md`. Then delete this file.
