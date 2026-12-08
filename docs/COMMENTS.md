# Rust Comment Style Guide

Comments keep code readable and maintainable, but self-documenting code always comes first. Prefer clear names, expressive types, and narrow scopes over comments that explain obscure code. Write for the next reader—human or AI—who needs to understand and safely modify the code.

## Comment Syntax

Use line comments consistently; avoid block comments (`/* */`, `/** */`, `/*! */`) except for rare inline call-site labels.

- `///` — Outer doc comments for items (`struct`, `enum`, `trait`, `fn`, `const`, `static`, `mod`, `type`). Rendered by `rustdoc` and formatted as Markdown.
- `//!` — Inner doc comments for the enclosing crate or module, placed at the top of the file.
- `//` — Regular comments for implementation notes, invariants, and internal explanations.

## Module and File Comments

When a crate root (`lib.rs`, `main.rs`) or module file declares multiple related user-facing abstractions, start the file with a `//!` doc comment describing:

- What the collection of abstractions provides.
- Scope boundaries—enough detail for future authors to know what does **not** belong in the module.

Keep detailed documentation on individual items, not at the module level. Omit file-level comments for test modules (`tests/`, `#[cfg(test)]`) or files centered on a single type that already has a `///` doc comment.

## Type and Trait Comments

Every non-obvious `struct`, `enum`, `trait`, or `type` alias must have a `///` doc comment describing what it is for, how and when to use it, and any invariants callers must uphold.

- Include a concise, runnable doc-test example when usage is non-obvious.
- Document concurrency and synchronization assumptions not already expressed by `Send` and `Sync` (e.g., lock ordering, interior mutability panics, or invariants behind `unsafe impl Send/Sync`).
- Place usage and contract documentation on the type or trait definition; place implementation notes inside `impl` blocks using `//`.

```rust
/// Iterates over entries in a [`GargantuanTable`] in lexical key order.
///
/// # Examples
///
/// ```
/// let mut iter = table.iter();
/// iter.seek("foo");
/// for (key, value) in iter {
///     process(key, value);
/// }
/// ```
pub struct GargantuanTableIterator<'a> {
    // ...
}
```

## Function and Method Comments

Doc comments (`///`) describe **what** a function does and **how to use it**. Comments inside the function body (`//`) describe **how** and **why** the implementation works.

### Doc Comments (`///`)

Document every non-obvious function and method, including private ones. Omit comments only when the signature is trivial and self-explanatory (e.g., simple getters like `fn len(&self) -> usize`).

- Start with a third-person singular verb phrase with an implied subject of "This function" (e.g., "Opens the file.", not "Open the file.").
- Reference parameter names in `` `backticks` `` and related items with intra-doc links (e.g., `` [`Iterator`] ``).
- Do not describe implementation details in `///` comments.

Include the following when applicable:

- **Inputs and outputs:** Clarify meanings or units not obvious from the types.
- **`Option` / `Result` behavior:** State when `None` is returned. For fallible functions, add an `# Errors` section explaining error conditions.
- **Panics:** Add a `# Panics` section if the function can panic on invalid input or state.
- **Safety:** Every `unsafe fn` must have a `# Safety` section listing the exact invariants the caller must uphold.
- **Mutation of `&mut` state:** Specify whether existing contents are overwritten, appended to, or potentially left partially modified on error.
- **Retention and side effects:** Note if the function stores a cloned handle (e.g., `Arc`), registers a callback, or relies on runtime borrow rules (e.g., `RefCell`).
- **Performance implications:** Note non-obvious allocations, algorithmic complexity, or blocking I/O.

```rust
/// Returns an iterator positioned at the first entry lexically greater than
/// or equal to `start_word`, or `None` if no such entry exists.
///
/// Equivalent to calling [`Self::iter`] followed by [`TableIter::seek`].
pub fn iter_from(&self, start_word: &str) -> Option<TableIter<'_>>
```

- **Trait implementations:** Document only behavior specific to that implementation. Omit the comment if the trait's own documentation suffices.
- **Constructors and `Drop`:** Do not write trivial comments like "Creates a new X" or "Drops X". Document non-obvious constructor defaults, validation, or resource acquisition, and document `Drop` only when cleanup has notable side effects (e.g., flushing I/O, blocking, or panicking).

### Body Comments (`//`)

Add explanatory `//` comments inside a function body when the implementation is non-obvious. Cover:

- High-level overview of multi-step algorithms.
- Why this approach was chosen over a viable alternative.
- Subtle invariants or lock scopes (e.g., why a `MutexGuard` is dropped before an `.await` or callback).

Do not repeat the `///` doc comment inside the body.

## Field, Variant, Constant, and Static Comments

### Struct Fields and Enum Variants

If a field's type and name make its role clear (e.g., `num_events: usize`), no comment is needed. Otherwise, document:

- Invariants, units, or relationships between fields.
- Sentinel values when unavoidable (prefer `Option<T>` or an `enum` over magic numbers like `-1`).

```rust
struct Table {
    /// Used to bounds-check accesses. `None` indicates the entry count
    /// has not been computed yet.
    num_total_entries: Option<usize>,
}
```

### Constants and Statics

Document all module-level `const` and `static` items with what they represent, where they are used, and (for `static`) why global state is necessary.

```rust
/// Total number of test cases executed in the regression suite.
const NUM_TEST_CASES: usize = 6;
```

## Implementation Comments

Place `//` comments directly before tricky, non-obvious, or critical blocks of code.

- **Mandatory `unsafe` justification:** Every `unsafe` block must be preceded by a `// SAFETY:` comment explaining why every required invariant holds at that call site.

```rust
// SAFETY: `index` is bounds-checked against `self.len` immediately above,
// and `self.ptr` is valid for `self.len` initialized elements.
unsafe { &*self.ptr.add(index) }
```

## Function Argument Clarity

When arguments at a call site are hard to interpret, improve the API or call site in this order of preference:

1. **Named constants:** If a literal is repeated across calls under a shared constraint, extract a `const`.
2. **Enums over `bool`:** Replace opaque boolean flags with a descriptive two-variant `enum`.
3. **Options struct or builder:** Group multiple configuration arguments into a struct (with `Default`) or builder so fields are named at the call site and new options do not break callers.
4. **Newtypes:** Wrap primitives in distinct tuple structs (e.g., `struct Precision(u8)`) to prevent argument mix-ups.
5. **Named `let` bindings:** Extract complex nested expressions into local variables before the call.
6. **Call-site comments (last resort):** Label opaque literals inline with `/* param = */`.

Bad:

```rust
// Unclear what `7`, `false`, and `None` mean.
let product = calculate_product(&values, 7, false, None);
```

Good:

```rust
let options = ProductOptions {
    precision_decimals: 7,
    cache_policy: CachePolicy::Bypass,
    ..Default::default()
};
let product = calculate_product(&values, options, /* on_complete = */ None);
```

## Don'ts

Do not state what the code literally does for a reader who knows Rust. Explain **why** the code does it, or refactor so the code speaks for itself.

Bad (obvious):

```rust
// Check if the element is in the set.
if !seen.contains(&element) {
    process(element);
}
```

Better (explains intent):

```rust
// Process `element` only if it has not been handled in an earlier pass.
if !seen.contains(&element) {
    process(element);
}
```

Best (self-describing, no comment needed):

```rust
if !is_already_processed(&element) {
    process(element);
}
```

## Punctuation, Spelling, and Grammar

Write comments as clean, grammatical prose with proper capitalization and punctuation.

- Use complete sentences for doc comments and multi-line comments.
- Short end-of-line comments may be fragments if used consistently.
- Format doc comments as valid Markdown (headings, lists, `` `code` ``, fenced blocks).

## TODO Comments

Use `TODO` for temporary code, short-term workarounds, or deferred improvements.

- Write `TODO` in all caps.
- **Do not include usernames, personal names, or email addresses.**
- Reference an issue ID, tracking link, or design doc in parentheses when one exists; otherwise use `TODO:` directly.
- For deferred actions, specify either an exact date (`Fix by 2027-06-01`) or a concrete triggering event (`Remove once all clients support v2 responses`).

```rust
// TODO(#12345): Remove the legacy "last visitors" endpoint.
// TODO([https://example.com/design-doc](https://example.com/design-doc)): Replace linear scan with binary search.
// TODO: Remove this fallback once all clients support v2 responses.
// TODO(ISSUE-42): Migrate to the async client by 2027-06-01.
```
