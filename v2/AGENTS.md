# Rust Conventions

- **No module cycles:** keep inter-module dependencies strictly acyclic.
- **No unwrap:** keep unwrap and panic out of production code. Return Result instead.
- **thiserror:** use thiserror crate to define custom errors.
- **Separate general mechanisms from domain rules:** keep reusable engines, data structures, and algorithms free of domain types and policies; put domain logic in a layer above with one-way dependencies (the mechanism never imports the domain) so core mechanics stay small, independently testable, and stable as domain rules evolve.
- **Thin `lib.rs`:** in multi-module crates, keep `lib.rs` (and any module root file) for module declarations, re-exports, and docs—no implementation logic.
- **Minimal visibility:** default to private; use `pub(crate)` for internal sharing and expose `pub` only at the crate's API boundary.
- **API re-exports:** re-export the public API from `lib.rs` or top-level modules so callers don't depend on internal submodule layout.
- **Signatures before bodies:** propose new or changed public types and function signatures before implementation, making illegal combinations unrepresentable rather than accepting separable inputs that must secretly agree.
- **Minimal boundary types:** pass and store only the fields a boundary actually uses; if consumers ignore a field or callers or tests must fabricate dummy values to construct a type, split that field out. Name shared value types for what they mean to consumers rather than one producer's provenance, and re-check the name whenever reuse widens.
- **Preserve downgraded guarantees:** when replacing a compile-time constraint with a runtime check or broader type, keep rejection at every boundary that relied on it and add a negative test proving each still fails.
- **Validate the full exposed domain:** enforce invariants across the entire range an API exposes, including extremes and degenerate inputs, not just nominal cases.
- **Fail closed in tests and oracles:** verification checks and external oracles must fail when expected cases are missing, empty, or skipped rather than passing vacuously.
