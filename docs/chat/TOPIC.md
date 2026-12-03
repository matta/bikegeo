# Overview and Goal

I would like to get a handle on the development workflow in this repository. I have several primary concerns and goals:

- I like the development velocity of Go, but not the verbosity and type system. I prefer Rust, but feel a direct conversion to Rust at this time is probably ill advised. Still, I wouuld like to hedge against future conversion to Rust by developing the codebase in a way that will make it easier to convert to Rust in the future.
- I find the ad hoc way in which this project uses markdown for specifications is not idea. The agents spend a lot of effort cross checking markdown against code, and often cross checking markdown with other markdown. I'd like to move more in the direction of tests and design being the primary source of specification.
- As long as we're using Go, I'd like to take full advantage of Go linting to prevent footguns.
- I am not dogmatic about restricting the project to "idiomatic Go". I've long been a proponent of expressing the design constraints in the code itself. Expressing them through code is actually what Go is all about, but sometimes "idiomatic Go" leans away from this. I'm not sure what that means for this project.

Some of the items below I don't quite agree with. For example, a detailed plan in markdown checked into the repository is quite useful, but perhaps only for the life of the plan. I do agree this project has too much "markdown husbandry" going on, but doing things like saving provenance information in the repo (like it currently does in docs/architecture/pro) is not, in my opinion, a bad thing.

# Agentic Workflow & Codebase Guardrails Brainstorm

A consolidated brainstorm of high-level intents, workflows, verification strategies, and architectural ideas for stabilizing a Go geometry validator, comparator, and fitter project—and deciding whether or when to bring in Rust. Designed to give coding agents clear intent and constraints without locking them into rigid boilerplate configs or verbose code templates.

---

## 1. Documentation & Workspace Hygiene Intents

* **Enforce a strict file ceiling:** Limit persistent repository prose to a minimal entry point and a small active task list so documentation does not sprawl across dozens of files.
* **Keep plans ephemeral:** Treat implementation plans, trade-off notes, and scratch analyses as temporary working artifacts rather than permanent repository documents.
* **Delete completed work instead of archiving inside active docs:** Remove finished task items and close out stale notes rather than accumulating historical logs or changelogs inside active working files.
* **Quarantine and distill legacy markdown:** Gather scattered historical markdown files into an isolated temporary folder, extract only durable rules and active open tasks into clean minimal files, remove the temporary folder, and prohibit unrequested markdown creation going forward.
* **Use Git history as the archive:** Rely on atomic commits and version history for past decisions and completed steps rather than maintaining parallel status documents.
* **Keep sessions focused and context fresh:** Scope each agent session to a well-defined change, clear or restart context between distinct tasks, and anchor new sessions on current repository state rather than long conversational history.
* **Turn repeated mistakes into rules or checks:** Whenever an agent repeats a mistake, encode the prevention as an automated check, test invariant, or concise rule rather than writing a long narrative explanation.

---

## 2. Planning & Execution Loop Intents

* **Plan before editing:** Require the agent to inspect relevant code and present a concise plan—identifying target files, interface or behavioral impacts, and verification steps—before modifying source files.
* **Separate contract/test definition from implementation:** Establish or approve expected behaviors, edge cases, and invariants before or independently of writing implementation details.
* **Keep changes small and atomic:** Break work into narrow, single-purpose increments (such as types/interfaces first, then core logic, then wiring/tests) rather than sweeping multi-file rewrites.
* **Require closed-loop verification:** Require the agent to run builds, linters, and tests after changes, resolve failures cleanly, and report actual verification outcomes rather than assuming success.
* **Protect existing tests from being weakened:** Forbid relaxing assertions, skipping tests, or deleting test cases merely to get a green build; require fixing the implementation or deliberately updating the specification.

---

## 3. Code Review & Risk Triage Intents

* **Shift from line-by-line diff reading to behavioral and boundary verification:** Spend human review energy on public interfaces, domain rules, data/state transitions, and test quality rather than routine boilerplate.
* **Apply risk-tiered scrutiny:** Give deep human inspection to high-consequence logic (state transitions, data integrity, external inputs, complex math/fit formulas) and lighter, check-driven review to low-risk or routine changes.
* **Audit tests for circularity and weak assertions:** Check that tests verify real requirements and failure modes rather than merely echoing the implementation's happy path or over-mocking behavior.
* **Use runtime safety nets for harder-to-predict edge cases:** Pair pre-merge checks with clear diagnostics, structured error handling, and safe defaults so unexpected inputs fail loudly and predictably.

---

## 4. Deterministic Guardrails & Static Enforcement Intents

* **Make invalid states hard or impossible to construct:** Encapsulate internal fields, validate inputs at boundaries, and require explicit construction paths rather than allowing arbitrary unvalidated state assembly.
* **Eliminate silent error swallowing:** Require explicit handling or propagation of errors and forbid ignoring error returns or suppressing checks without an explicit reason.
* **Enforce exhaustive handling of discrete states and modes:** Require explicit handling across modes, statuses, or categories so adding a new state surfaces every affected branch instead of silently falling into a catch-all path.
* **Ban unannotated check suppressions:** Disallow blanket or unexplained linter/analyzer suppressions so bypasses remain visible and intentional.
* **Keep tooling fast and deterministic:** Favor fast local and CI verification commands that give immediate, unambiguous pass/fail feedback during agent iteration loops.

---

## 5. Testing & Mathematical Invariant Intents

* **Test boundary and degenerate cases systematically:** Explicitly test zero values, empty or extreme inputs, boundary thresholds, and invalid states alongside normal cases.
* **Verify mathematical and domain invariants under fuzzing or property testing:** Test properties that must hold across wide or randomized inputs—such as finiteness, non-NaN/non-Inf results, monotonicity, symmetry, bounds, and round-trip consistency.
* **Test full state-machine and multi-step sequences:** Verify allowed and disallowed state transitions across combinations and sequences of operations, not just isolated single calls.
* **Verify against real integration and end-to-end behavior:** Avoid over-relying on narrow isolated checks where end-to-end or realistic scenario tests catch integration mismatches.

---

## 6. Architectural Containment Intents

* **Isolate a pure calculation core:** Keep geometry validation, comparison, and fit math decoupled from I/O, rendering, persistence, and presentation concerns so core logic is easy to reason about and test deterministically.
* **Keep module boundaries narrow and explicit:** Use clear interfaces and explicit data structures between packages so an imperfect implementation inside one module cannot leak chaos across the whole program.
* **Make units and coordinate frames explicit:** Distinguish different physical units, reference frames, or measurement states cleanly so values cannot be silently conflated.
* **Design modules to be replaceable:** Structure components cleanly enough that if a specific module becomes tangled or benefits from another language/approach, it can be isolated or rewritten without destabilizing the rest of the system.

---

## 7. Go vs. Rust Strategic & Migration Intents

* **Stabilize Go before considering a Rust port:** Apply workflow hygiene, strict checks, and invariant tests to the existing Go codebase first to relieve process overwhelm and establish a clear behavioral baseline.
* **Separate workflow friction from language limitations:** Diagnose whether frustration comes from ad-hoc prompting, doc sprawl, and weak checks (fixable in Go) versus domain invariants that Go's type system cannot enforce at compile time (where Rust shines).
* **Use existing Go tests as a parity oracle if porting:** If a Rust port is pursued later, let the Go test suite and invariant checks define exact behavioral equivalence rather than porting messy code ad hoc.
* **Consider partial/incremental adoption rather than a big-bang rewrite:** Evaluate porting only a bounded, high-invariant core (such as geometry/fit rules and state transitions) rather than rewriting the entire application at once.
* **Weigh compile-time strictness against iteration speed:** Balance Rust's stronger compile-time guarantees and strict type/state enforcement against faster build/test iteration cycles and lower rewrite effort in Go.