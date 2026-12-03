# Development Workflow & Codebase Guardrails

This document defines how `bikegeo` manages specifications, linting, Go type discipline, and Rust-migration readiness while keeping Go's fast iteration loop.

## 1. Source of Truth & Markdown Hygiene

Keep empirical provenance and active working plans in Markdown, and move behavioral specifications into Go types, doc comments, and tests.

- **Keep provenance records:** Retain manufacturer and workshop evidence (`internal/catalog/*.md`, `docs/RIDER_FIT.md`, `docs/SQLAB_SADDLE.md`, `docs/fit-audit/`). These are primary data sources, not spec duplication.
- **Keep plans ephemeral:** Check in a slice plan (`docs/SLICE<n>.md` or active `docs/implementation_plan.md`) while the work is active, then delete it on acceptance so Git history serves as the archive.
- **Shrink persistent prose:** Keep `docs/TESTING.md` as the testing contract and slim `docs/DESIGN.md` and `docs/WORKFLOW.md` down so agents stop cross-checking duplicate prose against code (see [turn01.md](turn01.md)).
- **Thin `DESIGN.md`:** Cut it to about 60–100 lines of cross-cutting physical laws (coordinate conventions, Static/Dynamic, scoring intent) plus the Active Roadmap. Move per-package contracts into Go doc comments and tests, and edit `DESIGN.md` only when a law or roadmap item changes.
- **Short `WORKFLOW.md`:** Keep a lifecycle checklist (plan, atomic commits, risk-tiered review, delete the plan on acceptance). Drop the prompt bank, model-name table, and handoff template.
- **Code wins over prose:** When a test or doc comment disagrees with Markdown, fix the code or delete the prose; never keep both and reconcile them by hand.
- **Use `docs/chat` for hard design questions:** Iterate complex design issues through this cross-agent protocol, then apply the adopted outcome and archive the thread.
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

- **Run them through `golangci-lint`:** One `.golangci.yml` (config `version: "2"`) enables the linters below plus `nolintlint` and `forbidigo`. Pin the linter as a `go.mod` `tool` like `exhaustive` and `deadcode`, so it is built with the module's Go version (see [turn02.md](turn02.md#golangci-lint-must-be-built-with-the-repositorys-go)).
- **Catch silent footguns:** Enforce `errcheck` (no ignored errors), `staticcheck`, `exhaustive` (already wired), and stricter `go vet` analyzers (`shadow`, `nilness`, `unusedwrite`).
- **Ban unexplained suppressions:** Require specific linter names and a short justification on every `//nolint` directive.
- **Automate project rules:** Move prose-only rules into mechanical checks—starting with banning direct `math` trig calls outside `internal/pose` and `internal/survey` in non-test code, alongside existing `make boundary` and `make unsafe-entry`.
- **Keep checks fast and local:** Every guardrail belongs in `make check` with deterministic pass/fail output.

## 4. Expressing Design Constraints in Go

Prefer code-enforced invariants over "idiomatic Go" habits that weaken safety.

- **Reject useful zero values for domain objects:** Keep unexported fields, validating constructors, and `Valid()` on domain types (`pose`, `bounds`, `parts`, `assembly`).
- **Retire generic Go dogma:** Delete [WRITE_CODE.md](../WRITE_CODE.md). Root `AGENTS.md` ("Idiomatic Go & Encapsulation") already holds the project-specific rules, so only its lead sentence needs to stop pointing at the essay.
- **Use distinct scalar types for physical units:** Follow `pose.Deg` by wrapping other physical quantities (such as millimeters and dimensionless sag ratios) where bare `float64` risks unit mix-ups.
- **Seal closed variant families:** Keep `parts.Fork` and `parts.Seatpost` narrow and sealed so variant handling stays bounded and predictable.
- **Keep runtime coordinate-system tags:** Don't add phantom-typed coordinate systems to `pose`. Go lacks parameterized methods and sum types, and runtime checks plus tests already catch these mistakes.

## 5. Invariant Testing & Rust-Migration Readiness

Stabilize and harden the Go codebase first; design module boundaries and tests so a future Rust port (core-only or full) has an exact behavioral oracle.

- **Preserve the pure calculation core:** Keep `pose`, `bounds`, `parts`, `assembly`, `scoring`, and `compare` free of I/O, HTTP, and global state that changes after package initialization. The `pose` coordinate-system registry is filled only by package-level `var` declarations, so it maps to fixed Rust markers or an enum.
- **Keep value semantics and explicit errors:** Continue passing immutable domain structs by value and returning typed errors (`bounds.InputError`) for invalid inputs, reserving panics for programmer/invariant violations.
- **Add property and fuzz tests:** Add Go native `Fuzz*` and property-based invariant tests over `pose`, `bounds`, `assembly`, and `scoring` (finiteness, no NaN/Inf, Static/Dynamic round-trips, clamped-length invariance, solver zero-miss when feasible).
- **Use CLI JSON and invariant tests as the parity oracle:** Treat `bikegeo compare` and `bikegeo bike` JSON outputs plus the core invariant suite as the exact contract if any core package is later ported to Rust.

## 6. Adoption Order

Land these as separate commits, each green under `make pre-commit`:

- **Linter:** Add `golangci-lint` as a `go.mod` tool and `.golangci.yml`, swap it into `make check` in place of `go vet` and `exhaustive`, and fix or annotate the baseline findings.
- **Trig rule:** Add the `forbidigo` rule and change root `AGENTS.md` from "Enforced by code review" to naming the check.
- **Prose:** Delete `WRITE_CODE.md`, trim `WORKFLOW.md` and `DESIGN.md`, then rewrite root `AGENTS.md` "Workflow" so it no longer sends agents through four documents.
- **Fuzz tests:** Add `Fuzz*` invariant tests one package at a time, starting with `pose`.

## Open issues

- **T02-1 (`awaiting Matt`):** Scalar newtypes (`Mm`, `SagFraction`) were adopted, but Matt notes unit mix-ups haven't happened; sweep them in now, or add one only where a mix-up occurs? See [turn02.md](turn02.md#1-newtypes-now-or-on-demand).
- **T02-2 (`awaiting Matt`):** Pin `golangci-lint` as a `go.mod` `tool` or as a Makefile `go install ...@version` into `bin/`? See [turn02.md](turn02.md#2-where-to-pin-golangci-lint).
