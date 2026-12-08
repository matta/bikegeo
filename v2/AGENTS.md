# Rust Conventions

- **No module cycles:** keep inter-module dependencies strictly acyclic.
- **No unwrap:** keep unwrap and panic out of production code. Return Result instead.
- **thiserror:** use thiserror crate to define custom errors.
- **Separate general mechanisms from domain rules:** keep reusable engines, data structures, and algorithms free of domain types and policies; put domain logic in a layer above with one-way dependencies (the mechanism never imports the domain) so core mechanics stay small, independently testable, and stable as domain rules evolve.
