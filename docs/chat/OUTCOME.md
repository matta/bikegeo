# Development Workflow & Codebase Guardrails

This document defines how `bikegeo` manages specifications, linting, Go type discipline, and Rust-migration readiness while keeping Go's fast iteration loop.

## 1. Source of Truth & Markdown Hygiene

Keep empirical provenance and active working plans in Markdown, and move behavioral specifications into Go types, doc comments, and tests.

- **Keep provenance records:** Retain manufacturer and workshop evidence (`internal/catalog/*.md`, `docs/RIDER_FIT.md`, `docs/SQLAB_SADDLE.md`, `docs/fit-audit/`). These are primary data sources, not spec duplication.
- **Keep plans ephemeral:** Check in a slice plan (`docs/SLICE<n>.md` or active `docs/implementation_plan.md`) while the work is active, then delete it on acceptance so Git history serves as the archive.
- **Shrink persistent prose:** Keep `docs/TESTING.md` as the testing contract and slim `docs/DESIGN.md` and `docs/WORKFLOW.md` down so agents stop cross-checking duplicate prose against code (see [turn01.md](turn01.md)).
- **Encode repeated mistakes as checks:** Turn recurring review catches into automated linters, `Makefile` checks, or invariant tests instead of adding narrative rules to `AGENTS.md`.
- **No unrequested standalone notes:** Remove stale design notes once their behavior is covered by tests, and do not add permanent status logs or changelogs.

## 2. Planning, Execution & Review Loop

Keep the lightweight Rolling-Wave cadence without heavy prompt or handoff ceremony.

- **Plan before editing:** Inspect committed code, state target files, behavioral/interface impacts, and verification cases in the active slice plan before changing source files.
- **Small atomic commits:** Keep each commit single-purpose and green under `make pre-commit`.
- **Closed-loop verification:** Run builds, linters, and tests after changes and report actual outcomes.
- **Protect tests:** Never weaken assertions, skip cases, or refresh expected numbers just to get a green build (enforced by [TESTING.md](../TESTING.md)).
- **Risk-tiered review:** Focus human and frontier-model review on geometry math, physical invariants, state transitions, public interfaces, and test non-circularity; let automated checks carry routine refactors and wiring.

## 3. Go Linting & Deterministic Guardrails

Use static analysis aggressively in `make check` while preserving zero runtime dependencies in `cmd/bikegeo` (`make boundary`).

- **Catch silent footguns:** Enforce `errcheck` (no ignored errors), `staticcheck`, `exhaustive` (already wired), and stricter `go vet` analyzers (`shadow`, `nilness`, `unusedwrite`).
- **Ban unexplained suppressions:** Require specific linter names and a short justification on every `//nolint` directive.
- **Automate project rules:** Move prose-only rules into mechanical checks—starting with banning direct `math` trig calls outside `internal/pose` and `internal/survey` in non-test code, alongside existing `make boundary` and `make unsafe-entry`.
- **Keep checks fast and local:** Every guardrail belongs in `make check` with deterministic pass/fail output.

## 4. Expressing Design Constraints in Go

Prefer code-enforced invariants over "idiomatic Go" habits that weaken safety.

- **Reject useful zero values for domain objects:** Keep unexported fields, validating constructors, and `Valid()` on domain types (`pose`, `bounds`, `parts`, `assembly`).
- **Retire generic Go dogma:** Remove or replace [WRITE_CODE.md](../WRITE_CODE.md) with project-specific guidance on where stricter types beat Go convention.
- **Use distinct scalar types for physical units:** Follow `pose.Deg` by wrapping other physical quantities (such as millimeters and dimensionless sag ratios) where bare `float64` risks unit mix-ups.
- **Seal closed variant families:** Keep `parts.Fork` and `parts.Seatpost` narrow and sealed so variant handling stays bounded and predictable.
- **Keep runtime tags where Go generics hurt ergonomics:** Evaluate compile-time phantom coordinate systems carefully against Go's method and sum-type limits before changing `pose` (see `T01-3`).

## 5. Invariant Testing & Rust-Migration Readiness

Stabilize and harden the Go codebase first; design module boundaries and tests so a future Rust port (core-only or full) has an exact behavioral oracle.

- **Preserve the pure calculation core:** Keep `pose`, `bounds`, `parts`, `assembly`, `scoring`, and `compare` strictly free of I/O, HTTP, and mutable global state.
- **Keep value semantics and explicit errors:** Continue passing immutable domain structs by value and returning typed errors (`bounds.InputError`) for invalid inputs, reserving panics for programmer/invariant violations.
- **Add property and fuzz tests:** Add Go native `Fuzz*` and property-based invariant tests over `pose`, `bounds`, `assembly`, and `scoring` (finiteness, no NaN/Inf, Static/Dynamic round-trips, clamped-length invariance, solver zero-miss when feasible).
- **Use CLI JSON and invariant tests as the parity oracle:** Treat `bikegeo compare` and `bikegeo bike` JSON outputs plus the core invariant suite as the exact contract if any core package is later ported to Rust.

## Open issues

- **T01-1 (`awaiting Matt`):** How thin should `docs/DESIGN.md` become—cross-cutting physical laws plus roadmap only, or drop the prose spec entirely? See [turn01.md](turn01.md#1-how-thin-should-docsdesignmd-become).
- **T01-2 (`awaiting Matt`):** Adopt `golangci-lint` for `make check`, or stay on individual `go.mod` `tool` analyzers? See [turn01.md](turn01.md#2-golangci-lint-vs-individual-gomod-tools).
- **T01-3 (`awaiting Matt`):** Stop at scalar unit newtypes (`Mm`, `SagFraction`) and dropping `WRITE_CODE.md`, or also experiment with phantom-typed coordinate systems in `pose`/`bounds`? See [turn01.md](turn01.md#3-how-far-to-push-go-types-newtypes-vs-phantom-spaces).
- **T01-4 (`awaiting Matt`):** Trim `docs/WORKFLOW.md` by dropping the prompt bank, model-name table, and formal handoff template while keeping ephemeral slice plans? See [turn01.md](turn01.md#4-trimming-docsworkflowmd).
