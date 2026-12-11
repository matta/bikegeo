# Rust Conventions

- **No project prefix on crate names:** name workspace crates for their role without a `bikegeo-` prefix.
- **No module cycles:** keep inter-module dependencies strictly acyclic.
- **No unwrap:** keep `unwrap` and `panic` out of production library and server code; return `Result` instead.
- **thiserror:** use `thiserror` v2 to define typed library errors.
- **Separate general mechanisms from domain rules:** keep reusable engines, data structures, and algorithms free of domain types and policies; put domain logic in a layer above with one-way dependencies (the mechanism never imports the domain) so core mechanics stay small, independently testable, and stable as domain rules evolve.
- **Thin `lib.rs`:** in multi-module crates, keep `lib.rs` (and any module root file) for module declarations, re-exports, and docs—no implementation logic.
- **Minimal visibility:** default to private; use `pub(crate)` for internal sharing and expose `pub` only at the crate's API boundary.
- **API re-exports:** re-export the public API from `lib.rs` or top-level modules so callers don't depend on internal submodule layout.
- **Signatures before bodies (core models only):** propose new or changed public types and function signatures before implementation for novel geometry/kinematics abstractions or unsettled domain models; skip the pause for straightforward TOML structs, view-models, CLI glue, and HTMX routes covered by an agreed plan.
- **Doc lints by layer:** enforce full rustdoc and `# Errors` / `# Panics` sections on reusable library crates; relax boilerplate doc lints on binary and UI route/markup code while following [../docs/COMMENTS.md](../docs/COMMENTS.md) for non-obvious contracts.
