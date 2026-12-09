# Rust Conventions

- **No module cycles:** keep inter-module dependencies strictly acyclic.
- **No unwrap:** keep unwrap and panic out of production code. Return Result instead.
- **thiserror:** use thiserror crate to define custom errors.
- **Separate general mechanisms from domain rules:** keep reusable engines, data structures, and algorithms free of domain types and policies; put domain logic in a layer above with one-way dependencies (the mechanism never imports the domain) so core mechanics stay small, independently testable, and stable as domain rules evolve.
- **Thin `lib.rs`:** in multi-module crates, keep `lib.rs` (and any module root file) for module declarations, re-exports, and docs—no implementation logic.
- **Minimal visibility:** default to private; use `pub(crate)` for internal sharing and expose `pub` only at the crate's API boundary.
- **API re-exports:** re-export the public API from `lib.rs` or top-level modules so callers don't depend on internal submodule layout.
- **Signatures before bodies:** propose new or changed public types and function signatures before implementation.
