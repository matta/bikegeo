# Post-Mortem: `v1` Go vs. `v2` Rust

This report evaluates the `v1` Go implementation against the `v2` Rust implementation across code readability, type design, defect history, agent development speed, feature completeness, and long-term maintenance cost.

> **Goal alignment note ([DESIGN.md](DESIGN.md)):** The active Goal in [DESIGN.md](DESIGN.md) currently specifies building the workbench and CLI in Rust (`v2/`). Questioning whether to continue in Rust or consolidate back onto Go pauses new `v2/` feature work in order to re-evaluate that Goal itself; per [../AGENTS.md](../AGENTS.md), [DESIGN.md](DESIGN.md) is left unchanged pending Matt's decision.

---

## 1. Executive Summary

**Conclusion:** Your first-blush assessment holds up across every quantitative and historical signal in the repository. `v2` succeeded as a **2.0 architectural research spike**—clarifying layer boundaries, coordinate representations, provenance tracking, visual verification, and independent physical oracles—while **underperforming as a language migration**.

- **Size and readability went the opposite way predicted:** An archived `v1` post-mortem (`f6c778d~1`) predicted `v2` Rust would come in under one-third the size of `v1` Go. Instead, `v2/` is already **52,761 lines of Rust** (`27,095` production lines + `25,666` test lines across 6 crates), surpassing the entire `v1` Go codebase (**47,535 lines of Go**: `22,546` production + `24,989` test lines, plus `2,569` lines of HTML templates) while implementing a fraction of `v1`'s catalog and analytical scope. Excluding `v1`'s 3D `geosolve` survey solver (`4,849` production lines), inline catalog literals (`3,470` production lines), and superseded weighted scorer (`731` production lines), `v2` Rust took **nearly twice as many production lines** (`27,095` vs. `~13,500`) to express comparable functionality.
- **Type ceremony obscured simple domain logic without preventing domain bugs:** Sealing `Mm`, `Deg`, and `BrpAngle` behind fallible constructors and checked arithmetic (`6695ab5`) produced **662 unit-unwrapping and overflow-checking call sites** (`.value()`, `try_new`, `from_const`, `checked_add`/`sub`/`mul`/`div`, `.expect`) in production `src/` files alone, alongside 3–5 parallel struct tiers per domain concept. Meanwhile, `v2` already rolled back three major type experiments within a single week (`198525e`, `be41de9`, `423a32c`), and still experienced the same classes of sign-convention, coupled-target, edge-case, and `f64::NAN`-sentinel bugs as `v1` (`70241f7`, `ceea65d`, `fdef3c2`, `5e7258d`, `ba6bee2`).
- **Agent iteration friction is real and structural to steady-state maintenance:** Across 345 instrumented conversation transcripts (`docs/GO_V_RUST_AGENT_REPORT.md`, in Git history, last at `e001cde9`), `v2` Rust required **1.66x** median active agent time per thread, **1.43x–2.10x** more steps, file reads, and shell commands per edit, **~2.0x–2.6x** more output and context tokens per edit, **4.3x** more compiler errors per 100 edits, and **~10x** more lint/doc/`wasm32` failures than mature `v1` Go—even though `cargo test` and `go test` had identical `3.0s` median runtimes.
- **Nearly all of `v2`'s real breakthroughs are language-independent 2.0 design wins:** Separating preference-free kinematics (Layer 2) from ranking and tolerances (Layer 3), modeling sag with passive joints verified against an external URDF oracle, expressing posture as `BRP height + BRP angle` with explicit `CoupledToBrp` vs. `FixedHands` hand relations, moving catalog/scenario inputs and `assumed` flags into declarative data files, and rendering BB-aligned visual comparison overlays can all be back-ported cleanly into `v1` Go.

**Summary recommendation:** Unless client-side browser WASM or practicing Rust for its own sake is a primary goal, **consolidate back onto Go** by selectively back-porting `v2`'s architectural and verification wins into `v1` while archiving `v2/` as a completed design prototype. Section 5 details both paths and what would need to change inside `v2` if you instead choose to stay in Rust.

---

## 2. Assessment of Your Initial Observations

### 2.1 "`v1` Go was adequate, and `v2` Rust feels like an interesting diversion"

- **Verdict:** Supported by project history, with one important distinction between the *purchase decision* and the *architectural discoveries*.
- **Why `v1` proved adequate:** Before `v2` began, `v1` Go had already answered the \$5,500 purchase question honestly ([FRAME_DECISION.md](FRAME_DECISION.md)): your riding position was still moving across stem and setback changes, and across 1,008 catalog candidates narrowed across the 455 mm and 460 mm landmarks, off-the-shelf builds (such as the Surly Krampus XL with your SID) covered the same reachable fits that the custom Seven Rev 2 as drawn did.
- **Why `v2` felt like a diversion:** Once the purchase decision went on hiatus on 2026-12-06, [DESIGN.md](DESIGN.md) pivoted to an open-ended software-architecture goal. Exploring a clean-sheet representation while no urgent frame order depended on it yielded valuable domain insights (section 3.2), but rewriting working functionality in a higher-friction language while leaving core capabilities unported created effort without advancing your ability to answer bicycle-fit questions beyond what `v1` already answered.

### 2.2 "Rust wasn't more readable—new types and parse-don't-validate gyrations reduced drop-in clarity and didn't raise confidence"

- **Verdict:** Confirmed by both line counts and side-by-side code inspection.
- **Codebase volume comparison (`v2` Rust vs. `v1` Go):**
  - **`v2` Rust (`52,761` total `.rs` lines across 6 crates, plus `833` Python oracle lines and `502` TOML data lines):**
    - `kinematics`: `1,840` production lines (`1,704` code, `136` doc comments) and `1,144` test lines.
    - `bike`: `9,376` production lines (`8,338` code, `1,038` doc comments) and `9,690` test lines.
    - `data`: `2,756` production lines (`2,414` code, `342` doc comments) and `2,549` test lines.
    - `analysis`: `5,435` production lines (`4,805` code, `630` doc comments) and `6,171` test lines.
    - `svg`: `5,666` production lines (`5,452` code, `214` doc comments) and `4,094` test lines.
    - `app`: `2,022` production lines (`1,969` code, `53` doc comments) and `2,018` test lines.
  - **`v1` Go (`47,535` total `.go` lines + `2,569` template lines):** `22,546` production lines (`19,482` code, `3,064` comments) and `24,989` test lines—*including* `4,849` production lines for `cmd/geosolve` and `internal/survey`, `3,470` production lines for the 17-frame / 19-fork Go catalog, and `731` production lines for legacy `internal/scoring`.
  - **Type density:** `v2` defines **302** `struct`, `enum`, and `type` items across `src/` compared with **263** across all of `v1` Go (including `geosolve` and `web`).
- **Source 1 of visual noise — fallible unit sealing against `f64` overflow (`6695ab5`):**
  - In [../v2/crates/kinematics/src/units.rs](../v2/crates/kinematics/src/units.rs) and [../v2/crates/bike/src/units.rs](../v2/crates/bike/src/units.rs), `Mm`, `Deg`, and `BrpAngle` wrap a private `f64` guaranteeing only `is_finite()` across the full `±1.8e308` range. Because `1e308 + 1e308` overflows to `inf`, standard `+` and `-` operators were omitted in favor of `checked_add`, `checked_sub`, `try_new`, `from_const`, and `.value()`.
  - Across `v2`'s production `src/` files (excluding tests), that single choice generated **332** `.value()` calls, **106** `try_new(` calls, **96** `from_const(` calls, **95** `checked_add`/`sub`/`mul`/`div` calls, and **33** `.expect(` calls (**662** ceremony calls guarding bicycle dimensions of `0–2,000 mm` against `1.8e308`).
  - Compare placing a frame's head tube and seat tube in `v1` Go ([../internal/parts/frame.go](../internal/parts/frame.go)):
    ```go
    headTubeTop := pose.NewPose(frameMint.Point(dims.ReachMm, dims.StackMm), 180.0-dims.HeadTubeAngleDeg)
    headTubeBottom := headTubeTop.Turn(180.0).Advance(dims.HeadTubeLengthMm)
    seatAxis := frameRoot.Turn(180.0 - dims.SeatTubeAngleDeg)
    seatTubeTop := seatAxis.Advance(dims.SeatTubeLengthMm)
    ```
    against the identical geometry in `v2` Rust ([../v2/crates/bike/src/parts/frame.rs](../v2/crates/bike/src/parts/frame.rs)):
    ```rust
    let head_tube_top = Pose::new(
        Point::new(spec.reach(), c.stack),
        Heading::new(
            Deg::from_const(180.0)
                .checked_sub(c.head_tube_angle)
                .expect("validated HTA"),
        ),
    );
    let head_tube_bottom = head_tube_top
        .turn(Deg::from_const(180.0))
        .advance(c.head_tube_length);
    let seat_tube_axis = Pose::at_origin().turn(
        Deg::from_const(180.0)
            .checked_sub(c.seat_tube_angle)
            .expect("validated STA"),
    );
    let collar = seat_tube_axis.advance(spec.seat_tube_length());
    ```
- **Source 2 of cognitive load — multi-tier "parse-don't-validate" shadow types:**
  - Because each crate enforces its own boundary invariants, a single domain concept is re-encoded across 3 to 5 distinct types:
    - **Frames:** `FrameRecord` / `FrameSizeRecord` / `FrameChartRecord` (wrapping every number in `ValueRecord` in `data`) → `FrameChart` (`ReachDimension`, `SeatTubeDimension`) → `FrameSpec` → `Frame` → `CatalogFrame` / `CatalogFrameSize` → `PartLink` → `kinematics::Link<FeatureKind>`.
    - **Fit targets:** `FitSpec` / `FitTargetSpec` / `SurveyHandsSpec` / `ExplicitHandsSpec` (`f64` TOML types in `analysis`) → `ResolvedFitTarget` / `ResolvedHandsRelation` → `FitTarget` / `BrpPosture` / `HandRelation` (`Mm`, `BrpAngle`, `Deg` in `bike`) → `RearFitGoals`.
    - **Grip tolerances and 2D offsets:** `GripOvalSpec` → `GripOval` → `TargetEllipse`; `Vector2dRecord` → `Vector2dMm` → `Vector<World>` → `PlacedVector`.
  - When dropping into a function cold, a reader has to trace conversion glue across three crates before reaching the 10 lines of geometry that actually move a saddle or stem. More moving parts lower human review confidence because subtle semantic bugs hide inside adapter layers (as happened in `ceea65d` when `scenario_scene` converted `ResolvedFitTarget` back into `FitTarget` and lost the clamped `placed_brp` anchor).

### 2.3 "`v2` got the benefit of being a 2.0—could its winning parts back-port to Go?"

- **Verdict:** Yes—this is the central confounding variable of `v2`.
- ChatGPT's archived `v1` post-mortem (`f6c778d~1:docs/POST_MORTEM_CHATGPT.md`) specifically warned against changing the domain representation and the implementation language at the same time, proposing a small representation prototype in Go first because *"if the Go version passes that test, the representation supplied much of the gain."* Jumping straight into Rust credited Rust with cleanups that actually came from throwing out `v1`'s historical baggage (legacy 0–100 weighted scoring, Cartesian target drift, URL-query god-objects, and inline Go catalog literals).
- As itemized in section 3.2, every major architectural improvement in `v2` uses plain data structures, runtime link/feature names, external JSON/TOML files, SVG emission, and black-box verification tests—all of which translate directly to Go without generics gymnastics.

### 2.4 "`v2` is still not as capable as `v1` Go (e.g., `geosolve`)"

- **Verdict:** Verified—and the capability gap spans six major areas beyond `geosolve`:
  - **3D workshop metrology (`cmd/geosolve` + `internal/survey`):** `v1` has `4,849` production lines of 3D nonlinear least-squares survey reduction, declarative observation types (tape distances, plumb/level offsets, symmetry), blunder/residual analysis, next-reading leverage rankings, and the 153-reading Fenrir survey ([../internal/survey/fenrir/fenrir.go](../internal/survey/fenrir/fenrir.go)). `v2` has no survey solver and consumes pre-solved Fenrir landmarks copied into [../v2/data/surveys.toml](../v2/data/surveys.toml).
  - **Catalog breadth and manufacturer fork rules:** `v1` models **17 frames across 112 sizes** and **19 fork models** with variants, rigid classes, sold-with-frame pairings, and manufacturer travel/axle-to-crown admissibility rules ([../internal/catalog/fork_limits.go](../internal/catalog/fork_limits.go)). `v2` models **3 frames across 6 sizes** and **5 forks**, with no manufacturer fork-limit rules.
  - **4D fit-neighborhood coverage and 49-scenario statewise dominance (`bikegeo coverage`):** `v1` evaluates the 287,091-fit neighborhood across 49 measurement-uncertainty shifts, computes the Pareto-optimal (`frontier`) shortlist, anchor overlap (`shared`, `anchor_only`, `build_only`), saddle maps, and directional coverage ([../internal/compare/coverage.go](../internal/compare/coverage.go), [../internal/compare/dominance.go](../internal/compare/dominance.go)). In `v2`, [../v2/crates/analysis/src/coverage.rs](../v2/crates/analysis/src/coverage.rs) is a 47-line `TODO` helper called only by `v1_oracle_test.rs`, and `bikegeo solve` solves single-target scenarios only.
  - **Multi-landmark funnel and executable decision pins:** `v1` includes `cmd/narrowing` (intersecting feasible setups across both the 455 mm and 460 mm ride trials) and [../internal/query/frame_decision_test.go](../internal/query/frame_decision_test.go) pinning every prose conclusion in [FRAME_DECISION.md](FRAME_DECISION.md). `v2` has neither.
  - **Chart-basis search and ingestion skills:** `v1` includes [../internal/catalog/chart_consistency_test.go](../internal/catalog/chart_consistency_test.go), [../internal/catalog/basis_search_test.go](../internal/catalog/basis_search_test.go), and the `ingest-frame` and `ingest-fork` skills; `v2` defers `chart_basis` metadata and eccentric-BB chart normalization.
  - **Interactive browser exploration:** `v1`'s `/bike` and `/compare` allow interactive what-if parameter tweaks directly in HTML forms; `v2`'s `/workbench` ([../v2/crates/app/src/web.rs](../v2/crates/app/src/web.rs)) is strictly a read-only viewer over on-disk `v2/data/scenarios/*.toml` files.

### 2.5 "Noticeable drop in apparent agent velocity due to compilation errors"

- **Verdict:** Quantitatively confirmed by `docs/GO_V_RUST_AGENT_REPORT.md`, in Git history, last at `e001cde9` (analyzing 345 conversation transcripts across 294 top-level threads from 2026-10-18 to 2026-12-12).
- **What the era-matched telemetry (`v1` Go Mature `n = 77` vs. `v2` Rust `n = 22` code-editing threads) shows:**
  - **Slower per thread and per surgical edit:** Median active agent time per thread rose **1.66x** (`8.88 min` in Go vs. `14.74 min` in Rust), median wall-clock span rose **2.16x** (`23.37 min` vs. `50.42 min`), median shell commands per thread rose **2.18x** (`25.0` vs. `54.5`, `p = 0.047`), commands per edit rose **1.65x** (`1.19` vs. `1.96`, `p = 0.049`), planner steps per edit rose **1.43x** (`2.29` vs. `3.29`), and file reads per edit rose **1.92x** (`1.38` vs. `2.65`). That per-edit drag persisted within identical model families (`hydrogen` and `neon`) and within single-agent threads.
  - **Doubled token burn per edit:** Pooled across all coding threads in each era, `v2` Rust consumed **1.98x** more output tokens (`5.04k` vs. `2.55k`) and **2.57x** more context tokens (`810k` vs. `315k`) per code edit than mature `v1` Go.
  - **Static gates—not test runtimes—caused the drag:** Synchronous `cargo test` (`n = 262`) and `go test` (`n = 810`) ran at identical speed (**`3.0s` median**, `4.0s` mean, `7.0s` p90) with nearly identical runtime test failure rates (`3.0` vs. `3.6` failures per 100 edits). Instead, agents repeatedly bounced off static pre-test gates:
    - **4.3x higher compile error rate:** `11.9` compile errors per 100 edits in `v2` Rust vs. `2.8` in `v1` Go (`cargo check` failed **50.6%** of invocations).
    - **~10x higher lint/doc/`wasm32` failure rate:** `6.4` lint/clippy/doc/fmt/`wasm32` errors per 100 edits in `v2` Rust vs. `0.6` in `v1` Go (`cargo clippy` failed **35.0%** of runs; `make v2-check` failed **33.1%** vs. **9.5%** for `make pre-commit`).
    - **Async background spillover (`make v2-check`):** Because `make v2-check` chains eight sequential commands (formatting, native `clippy -D warnings`, `wasm32` `clippy -D warnings`, `cargo doc -D warnings`, `cargo test`, `bikegeo check`, and two `uv run` Python oracles), **54.1%** of `make v2-check` runs spilled into background tasks, driving **7.5x more** task-polling/scheduling tool calls per thread (`2.34` vs. `0.31`).
  - **The greenfield batching nuance—and why it favors Go for long-term maintenance:** `v2` Rust actually wrote code **faster per 100 LOC** (`0.73` vs. `1.26` active min per 100 LOC, `p = 0.031`), producing `52.8k` lines in one week because greenfield porting batched `3.6x` larger file edits (`73.2` vs. `20.4` lines/edit). Long-term maintenance, however, consists of small, targeted edits rather than 500-line greenfield file dumps—meaning future maintenance pays Rust's **1.4x–2.1x per-edit iteration tax and 2x token cost** without getting the bulk-porting discount. (About half of the `make v2-check` async drag is fixable by separating a fast `cargo test` inner loop from pre-commit lints, as noted in section 5.2, though the `4.3x` `rustc` compile-error rate remains intrinsic.)

### 2.6 "Unsure Rust's compiler and stronger types caught the kinds of errors found in the Go post-mortem"

- **Verdict:** Confirmed by auditing both `v1`'s post-mortem defect history and `v2`'s own bugfix commits.
- **What actually bit `v1` Go in git history:**
  - **1. Unverified or placeholder physical dimensions (~6.5–20 mm errors that flipped rankings):** Unsourced `30 mm` rail-clamp lengths on the stock Redshift ShockStop PRO (actually `44 mm`, `c22d2e0`) and generic posts (`40 mm`, `a827ceb`), omitted `12 mm` EC44 lower headset cups (`d5738e6`), guessed `11 mm` vs. `6 mm` upper headset covers (`df7e02f`, `d124b0d`), an unrecorded `20 mm` Turner Venn Ti stack edit (`7ba7dfd`), agent-fabricated Fenrir rear-chip chart numbers (`ea9d423`), and `521 mm` published vs. `514.5 mm` physical SID axle-to-crown (`83c9f27`). **Rust's type system catches none of these:** `Mm::from_const(30.0)` compiles just as cleanly as `Mm::from_const(44.0)`. They were caught by source records, physical `geosolve` measurement, chart-closure tests, and `v2`'s out-of-band `assumed_inputs` list.
  - **2. Flawed decision objective:** Relying on an unvalidated 9-attribute `0–100` weighted single-target score whose leaders flipped inside `1σ` (`±3 mm`) while sitting on rail stops ([fit-audit/05-build-fitting-and-ranking.md](fit-audit/05-build-fitting-and-ranking.md)). **Language-independent.**
  - **3. Physical-model, coordinate-origin, and numerical subtleties:** Not re-leveling both axles across fork offset changes (`7499401`), reporting static rather than dynamic fork A2C (`95164ef`), taking handlebar grip offsets in local vs. dynamic world orientation (`4a08f5d`), FMA rounding divergence between pruned and stored scores (`1608ab1`), and grazing-corner tolerances in `SolvePlanar2DoF` (`3a7fc2b`).
- **Counterfactual proof from `v2` Rust's own Dec 9–11 commits:** Even with `rustc`, unit newtypes, and strict enums, `v2` suffered the exact same class of domain and boundary defects:
  - **Flipped sign convention (`70241f7`):** Saddle rail offset was oriented along `SlideDirection::NegativeX` instead of `SlideDirection::PositiveX`, requiring sign fixes across `assembly.rs`, `seatpost.rs`, `v1_oracle_test.rs`, `urdf_trees.rs`, and SVG snapshots. Both variants are legal members of `SlideDirection`.
  - **Uncoupled hand target on clamped `RearLimit` misses (`8f9a7f9`, `ceea65d`):** `FitTarget::grip_offset()` anchored `CoupledToBrp` hands to the *unclamped nominal* target BRP rather than where the saddle actually clamped; even after `fit_cockpit` was fixed, `scenario_scene` in `analysis/src/view.rs` called `fit_target.grip_offset()` and drew the target grip and acceptance oval in the wrong place (`ceea65d`). Every type (`PlacedPoint`, `Vector<World>`, `HandRelation`, `Mm`) lined up and compiled without warning.
  - **`f64::NAN` sentinels inside `solve.rs` despite sealed `Mm`/`Deg` (`fdef3c2`):** Because readout and sort structs in `analysis` drop back to `f64`, solver code still stored `stem_length_mm: f64::NAN` and `.unwrap_or(f64::NAN)` alongside `.expect(...)` and `unreachable!(...)` until caught by code review.
  - **Kinematic & UI edge cases (`5e7258d`, `4045b85`, `ba6bee2`, `4fdb799`, `a533f19`):** Hoisted EBB sweeps missing axles mounted on the BB link (`5e7258d`), unwrapped survey pitch deltas outside `[-180°, 180°]` (`4045b85`), `-0.00°` display formatting and misleading empty-cockpit funnel diagnostics (`ba6bee2`), and SVG plot/scene layout defects (`4fdb799`, `a533f19`).
  - **How `v2` actually caught them:** Not via `rustc`, but via `v1_oracle_test.rs`, `urdf_oracle.py`, round-trip invariant tests, SVG snapshot inspection, and adversarial `bikegeo-review` passes—all mechanisms that work identically in Go.

### 2.7 "Some Rust type machinations miss the mark and cost more ceremony than they are worth"

- **Verdict:** Proved directly by `v2`'s own git log—three major type machinations were already rolled back within days of creation, and a fourth remains the primary drag on readability:
  - **1. Fourteen per-joint phantom coordinate types → rolled back (`198525e`):** Encoding `SteererLocal`, `CollarLocal`, and twelve other joint spaces in `Point<S>` blocked uniform tree operations and cluttered signatures, so all fourteen were collapsed into a single `PartLocal` marker after days of churn.
  - **2. `StaticWorld` and `DynamicWorld` phantom types → rolled back (`be41de9`):** `v2` initially encoded load state in the coordinate-space type parameter, then discovered ([V2_CHARTER.md](V2_CHARTER.md) section 6E) that threading type parameters through every signature fought runtime data (`load = "static"` in TOML) and was harder to audit than runtime tags—re-learning the exact lesson `v1` Go learned on 2026-11-26 when `1c6f0bb` replaced phantom generics in `internal/pose` with runtime `CoordinateSystem` checks.
  - **3. `Sourced<T>` provenance wrappers in core → rolled back (`f43d038` → `423a32c`):** Wrapping every geometry input in `Sourced<T>` inside the pure kernel forced tests and parameter sweeps to fabricate dummy `Sourced::assumed(...)` wrappers while two-input arithmetic silently discarded provenance anyway (`f6c778d~1:docs/V2_PROVENANCE_ASSESSMENT.md`). It was ripped out of `bike` two days later.
  - **4. `Measurement` link-provenance wrapper → rolled back (`b20c498`):** Carrying mandatory link names on placed coordinates forced callers without a link to invent dummy values, leading to replacement by plain `PlacedPoint` and `PlacedVector`.
  - **5. Still present — fallible `Mm`/`Deg`/`BrpAngle` arithmetic (`6695ab5`) and multi-crate DTO mirroring:** Guarding against `1e308` float overflow via `checked_add`/`checked_sub` and duplicating structs across `data`, `bike`, and `analysis` imposes daily reading and editing friction while raw `f64` reappears at the `analysis` boundary anyway.

### 2.8 "Go would be perfectly adequate given proper test coverage, which we write regardless"

- **Verdict:** Strongly supported.
- Both implementations maintain slightly over a **1:1 test-to-production ratio** (`24,989 / 22,546 = 1.11x` in `v1` Go; `25,666 / 27,095 = 0.95x` in `v2` Rust).
- `bikegeo` is a deterministic, single-user planar calculation tool and localhost viewer—not an internet-facing multi-tenant daemon, kernel driver, or lock-free concurrent engine where memory safety without GC or `Send`/`Sync` lifetime proofs prevent production outages.
- In `v1` Go, `internal/pose` *already* enforces `Point` vs. `Vector` affine separation at compile time, `SystemMint` + `Makefile`'s `unsafe-entry` rule restricts raw coordinate construction to ingestion packages, runtime `CoordinateSystem` checks panic immediately with both system names on any mix-up during `go test`, and [.golangci.yml](../.golangci.yml) statically enforces `errcheck` (no ignored errors), `exhaustive` (every enum `switch` handles every constant without relying on `default`), and `forbidigo` (banning raw `math.Sin`/`Cos`/`Tan`/`Atan2` outside `internal/pose` and `internal/survey`). Combined with `v2`-style property laws, `urdf_oracle.py`, and SVG snapshots, Go's verification net catches the same bugs at substantially lower syntactic cost.

### 2.9 "Lack of operator overloading in Go is a non-issue—almost all `bikegeo` code is not math"

- **Verdict:** Confirmed quantitatively—and where `bikegeo` *does* do math, `v1` Go often reads cleaner than `v2` Rust.
- **Only ~3.3% of `v2` production code is planar math:** `kinematics/src/units.rs` (`245` non-test lines) and `kinematics/src/geometry.rs` (`596` lines) total under `900` lines out of `27,095` production lines. The other **~96.7%** is schema decoding, validation, part feature construction, mating rules, candidate filtering/sorting, SVG layout, and CLI/HTTP HTML rendering.
- **Turtle geometry avoids raw vector algebra by design:** Both `v1` and `v2` express part placement fluently (`pose.Turn(...).Advance(...)`, `transform.Compose(...)`) rather than chaining `+` and `*` across matrices. And for scalar angles and lengths (`180.0 - dims.HeadTubeAngleDeg`), Go's `type Deg float64` gives native arithmetic and untyped numeric constants, whereas `v2`'s sealed `Mm` and `Deg` disabled `+` and `-` in favor of `.checked_sub(...).expect(...)`. Even `geosolve`'s 3D Gauss-Newton solver (`internal/survey/linalg.go`) is already written, tested, and fast in plain Go loops.

---

## 3. Separating Language Properties from 2.0 Design Wins

To make a sound long-term decision, it helps to separate what genuinely came from **Rust the language** versus what came from **getting a second shot at the architecture**.

### 3.1 Genuine Rust Language Advantages (What You Lose Going Back to Go)

- **Data-carrying sum types (`enum`) with exhaustive `match` and `serde` tagging:** This is Rust's one undeniable ergonomic and safety win in `bikegeo`. `ScenarioRow` (`Reached`, `HandsOutOfRange`, `RearLimit { angle_miss_deg }`, `HeightOutOfRange { height_miss_mm }`), `HandRelation` (`CoupledToBrp`, `FixedHands`), `FitTargetSpec` (`Survey`, `Explicit`), `ReachDimension` (`Reach`, `EffectiveTopTube`), `JointMotion` (`Fixed`, `Prismatic`, `Revolute`), and `BrpArcReach` carry variant-specific data without nullable pointers, and `rustc` forces every caller and renderer to handle every case. In Go, `exhaustive` checks `iota` tag switches, but variant payloads require either interfaces with unexported marker methods or structs whose unused fields sit zeroed/nil (such as `v1`'s `BikeResult` with five nullable pointers in [../internal/query/bike.go](../internal/query/bike.go)).
- **No implicit zero-value structs and immutability by default:** Go allows `Frame{}` or `Build{}` anywhere, which forced `v1` to maintain `valid bool` fields, `requireValid()` panics across `internal/parts` and `internal/assembly`, and prose bans on struct literals in `AGENTS.md`. Rust module privacy and constructor functions eliminate uninitialized domain values by construction.
- **Declarative strict schema decoding (`#[serde(deny_unknown_fields)]`):** Deriving strict TOML/JSON decoders over nested tagged unions in `data` and `analysis` takes far less manual glue than custom `UnmarshalJSON` tag dispatch in Go.
- **First-class `wasm32-unknown-unknown` compilation:** If you ever wanted a serverless, static-file browser app running the solver client-side without `bikegeo serve`, Rust's five library crates already compile to `wasm32` cleanly (whereas Go WASM binaries carry the Go runtime and are heavier). Under [DESIGN.md](DESIGN.md) section 1's localhost HTMX scope, however, this capability goes unused while taxing every `make v2-check` run.

### 3.2 Language-Independent 2.0 Architecture Wins (100% Portable to Go)

- **Strict three-layer split with a preference-free physical core:** Layer 1 builds part features and sketches from specs; Layer 2 places, fits, and computes exact 2D reachability without choosing a "best" setup or hiding tolerances; Layer 3 applies user-visible tolerances (`GripOval`), filters, ordering, and grouping. Retiring `internal/scoring` (`731` lines) and separating setup generation from preference ordering in Go requires zero Rust features.
- **Kinematic tree with passive sag joints and the external URDF oracle:** Modeling suspension forks and linkage seatposts as two rigid links connected by a passive prismatic joint (`fork_sag`, `post_sag`) unified static/dynamic placement and `transfer()`, and exporting trees to XML for `v2/tools/urdf_oracle.py` (`yourdfpy` + `scipy.optimize.least_squares`) gave independent verification to `1e-13 mm`. Because `v2`'s tree deliberately uses runtime link/frame names and runtime `FeatureKind` values ([V2_CHARTER.md](V2_CHARTER.md) sections 6D and 6H), it is plain data-oriented code that maps 1-to-1 to Go.
- **Biomechanical fit coordinates and explicit hand coupling:** Expressing saddle posture as `BRP height + chart-convention BRP angle` (building on `v1`'s 30-line [../internal/bounds/brp_polar.go](../internal/bounds/brp_polar.go)), making `CoupledToBrp` vs. `FixedHands` an explicit choice per scenario, and stating saddle pitch against the saddle top rather than the rails (`saddle_top_pitch_deg`) are tiny, high-clarity data changes in Go.
- **Declarative data files with surfaced `assumed_inputs`:** Storing scenarios, surveys, and catalog records as strict data files on disk—and collecting every `assumed = true` dimension used by a calculation into the JSON report—directly cures `v1`'s silent `30 mm`-clamp and `6 mm`-headset-stack surprises. In Go, `cmd/geosolve` lives in the same module and can emit survey data directly without manual copy-paste into `fenrir.go`.
- **Visual-first multi-frame SVG overlays and property/brute-force oracles:** BB-aligned fit-envelope overlays (`bb_fit_envelope_overlay.svg`), fork-A2C/sag sensitivity plots (`fork_a2c_sag_sensitivity.svg`), randomized rigid-distance and inverse-roundtrip property tests, and the ~20-line brute-force reachability sampler are pure domain logic and SVG generation that work identically in `go test`.

---

## 4. Long-Term Maintenance Evaluation

`bikegeo` has a distinct operational profile: **one owner-engineer**, **intermittent dormancy separated by intense bursts** (the frame purchase is currently paused for months while on-bike fit settles), **agent-written diffs reviewed by a human**, and **a local CLI + localhost HTMX workbench**. Against that profile, the two stacks trade off very differently:

- **Dormancy and bit-rot resilience ("cold-start in 12 months"):**
  - **Go wins decisively.** `cmd/bikegeo` has **zero runtime dependencies** (`make boundary` restricts imports to the Go standard library: `net/http`, `html/template`, `encoding/json`, `math`, `flag`), backed by Go's strict Go 1 compatibility guarantee. Coming back after nine months of riding requires `go test ./...` (`~3s`) with zero ecosystem churn.
  - **Rust carries ongoing ecosystem maintenance.** `v2/Cargo.lock` pulls in **99 external crates** (`tokio`, `axum 0.8`, `maud 0.27`, `tower 0.5`, `hyper`, `serde`, `toml`, `thiserror`, `proptest`), requires a `wasm32-unknown-unknown` target toolchain plus a `uv` Python environment (`yourdfpy`, `scipy`) for `make v2-check`, and enforces `-D warnings` across `clippy` and `rustdoc`—which routinely flags new lints across routine Rust toolchain updates. Using `axum` even required `tokio::task::spawn_blocking` (`7dea77e`) just to read local TOML files on a single-user localhost server, something Go's goroutine-per-request `net/http` handles implicitly.
- **Cold-readability for an intermittent maintainer:**
  - **Go wins.** After months away from the codebase, flat Go functions, ordinary arithmetic (`180.0 - angle`), and direct control flow require almost zero warm-up to audit.
  - **Rust requires active ceremony discipline.** Even if `v2`'s fallible `Mm`/`Deg` arithmetic is simplified (section 5.2), trait bounds, conversion layers, macro-generated HTML (`maud`), and strict crate boundaries demand more context reconstruction—reflected in agents needing **1.92x** more file reads per edit in `v2`.
- **Asymmetry of remaining work to reach one complete system:**
  - **Finishing `v2` Rust requires porting the missing majority of domain assets:** To retire `v1` Go, `v2` still needs 14 more catalog frames (106 sizes), 14 more fork models, manufacturer fork-limit rules, 49-scenario uncertainty coverage and statewise dominance, multi-landmark narrowing, `frame_decision` regression tests, chart-basis consistency checks, updated `ingest-frame`/`ingest-fork` skills, and either a port of `geosolve` (`4,849` lines) or a permanent two-language repository where Go stays alive for workshop metrology anyway.
  - **Consolidating on Go harvests `v2` incrementally without losing capabilities:** `v1` Go *already* has all 17 frames, 19 forks, fork limits, `geosolve`, Fenrir survey integration, 49-scenario statewise dominance, `frame_decision_test.go`, and interactive web pages—and its forward/inverse physics already match `v2` to `< 1e-9 mm` (`v1_oracle_test.rs`). You do **not** need to rewrite `internal/assembly` from scratch to back-port `v2`'s real wins; you can retire `internal/scoring`, adopt `v2`'s target/coupling model, declarative scenario files, `assumed` provenance tracking, and comparison SVGs incrementally while keeping a single, feature-complete codebase.

---

## 5. Strategic Options: Pros and Cons

### Option A: Consolidate on Go ("Go 2.0" — Back-Port `v2`'s Design Wins, Archive `v2/`)

Freeze and remove (or archive on a tag/branch) `v2/` after harvesting its architectural, visual, and testing improvements into the root Go codebase.

- **Pros:**
  - **Immediate full capability in one language:** Preserves `cmd/geosolve`, the 17-frame / 112-size / 19-fork catalog, manufacturer fork-limit rules, 49-scenario uncertainty statewise dominance, `cmd/narrowing`, `frame_decision_test.go`, and existing catalog ingestion skills with zero porting tax.
  - **Zero-dependency durability across long riding hiatuses:** Keeps `cmd/bikegeo` on the Go standard library (`make boundary`), immune to crate/async-ecosystem churn while your fit settles on the road.
  - **Higher human cold-readability and ~1.5x–2x faster, cheaper agent edits:** Restores mature `v1` Go's low compile-error rate (`2.8` vs. `11.9` per 100 edits), half the token burn per edit, and fast synchronous `make pre-commit` cycles.
  - **Selective, high-leverage refactoring:** You only pay to change what actually hurt in `v1`—deleting `internal/scoring` (`731` lines), promoting `BRPPolar` + explicit `CoupledToBrp`/`FixedHands` + saddle-top pitch into the primary target model, adding declarative scenario/trial files (strict `encoding/json` with `DisallowUnknownFields()` keeps zero external dependencies, or a single TOML parser if preferred) with surfaced `assumed_inputs`, porting `v2`'s BB-aligned fit-envelope and sag-sensitivity SVG renderers, and keeping `urdf_oracle.py` + property-law tests.
- **Cons:**
  - **Writes off `v2`'s Rust code investment:** Roughly one week of agent-heavy implementation (`52.8k` lines of Rust) becomes a completed research spike rather than production code.
  - **Loses Rust sum types and zero-value prevention:** Readout variants (`Reached`, `HandsOutOfRange`, `RearLimit`, `HeightOutOfRange`) and union specs must be modeled in Go with interfaces or status-tagged structs backed by constructor discipline, `exhaustive` lint rules, and tests rather than algebraic enums.
  - **Requires disciplined cleanup of `v1`'s web/query layer:** `v1`'s `internal/web` and `internal/query` still carry legacy weighted-scoring wiring and flat URL-query complexity that need pruning so `v1` doesn't stay split between two ranking paradigms.

### Option B: Continue with `v2` Rust (De-Ceremonialize the Types and Finish the Port)

Commit to `v2/` as the sole product, retire `v1`'s `cmd/bikegeo` (keeping or replacing `cmd/geosolve`), and actively strip out the type ceremony and build-gate friction that bogged `v2` down.

- **Pros:**
  - **Preserves the clean-sheet three-layer kinematic-tree engine:** `kinematics`, `bike`, `data`, `analysis`, `svg`, and `app` already have clean acyclic crate boundaries, eccentric-BB support, exact 2D reachability geometry, strict `#[serde(deny_unknown_fields)]` TOML schemas, and exhaustive status-tagged `ScenarioRow` enums with zero legacy weighted-scoring remnants.
  - **Strongest compile-time data modeling for union states:** Sum types keep multi-outcome fit results, hand coupling modes, and scene primitives impossible to mis-destructure or serialize with accidental `null` combinations.
  - **Keeps future native WASM open:** All core and SVG crates already build cleanly for `wasm32-unknown-unknown` if a zero-server static browser tool ever becomes desirable.
- **Cons:**
  - **Large remaining port backlog before reaching `v1` parity:** Still requires ingesting 14 frames (106 sizes) and 14 forks with fork-limit rules, designing and building Layer-3 neighborhood coverage and 49-scenario uncertainty dominance, rewriting `ingest-frame`/`ingest-fork` skills and chart-basis checks, and either porting `geosolve` or maintaining Go alongside Rust indefinitely.
  - **Permanently higher per-edit agent friction and dependency surface:** Even after build-loop tuning, Rust edits incur ~2x token cost, stricter borrow/type compilation round-trips, and a 99-crate `Cargo.lock` (`tokio`/`axum`/`maud`/`serde`) to maintain across hiatuses.
  - **Requires immediate refactoring of `v2` itself to fix readability:** Continuing with `v2` *as written* leaves the `Mm`/`Deg` checked-arithmetic ceremony and multi-tier shadow structs in place. To make `v2` pleasant to read and maintain, four concrete simplifications would be needed first:
    - **1. Put normal `+`, `-`, `*`, `/` operators back on `Mm`, `Deg`, and `BrpAngle`:** Validate finiteness and physical domain ranges (`0..=10_000 mm`, `-360..=360°`) once at ingestion/construction boundaries so internal geometry uses `Deg(180.0) - c.head_tube_angle` instead of 662 `.value()`, `from_const`, `checked_sub`, and `.expect` calls.
    - **2. Collapse redundant shadow DTOs across `data`, `bike`, and `analysis`:** Let domain types implement `Serialize`/`Deserialize` (via `#[serde(try_from = ...)]` where invariant checks are needed) instead of hand-maintaining parallel `*Record`, `*Spec`, domain, and `*Readout` structs for the same concept.
    - **3. Split `make v2-check` into a fast inner loop and a pre-commit gate:** Give agents a `~3s` `make v2-test` (`cargo test -q`) for edit iterations and reserve `wasm32` `clippy`, `cargo doc -D warnings`, and the two Python `uv` oracles for pre-commit, eliminating the `54.1%` async background spillover.
    - **4. Leave `geosolve` outside Rust:** Either keep `cmd/geosolve` as a frozen standalone Go utility (or replace it later with a compact `scipy.optimize.least_squares` script alongside `v2/tools/`) rather than porting `4,849` lines of bespoke 3D linear algebra to Rust.

### Option C: Keep Both `v1` Go and `v2` Rust Active Indefinitely

- **Verdict:** Not recommended. Carrying two parallel 50k-LOC implementations of the same bicycle geometry domain doubles catalog maintenance, confuses skills and `AGENTS.md` instructions, and splits test authority for a single-person project. Whichever language wins should own `bikegeo`, while the other is tagged in git history and retired from active maintenance.

---

## 6. Recommendation

**Take Option A: return to Go, harvest `v2`'s architectural and verification wins selectively, and archive `v2/` on a git tag.**

Here is why the tradeoff tilts clearly toward Go for this specific project:

- **Your real domain bottleneck is physical and epistemic, not type-theoretic:** Every high-impact surprise in `bikegeo`'s history—rider fit drift (`5–15 mm`), unmeasured clamp and headset dimensions (`10–14 mm`), published vs. physical fork A2C (`6.5 mm`), fragile single-point weighted scores, sign conventions (`PositiveX` vs. `NegativeX`), and coupled-hand anchoring on rail-limited setups—lived in physical premises, measurements, and domain semantics that compiled cleanly in both Go and Rust. What actually caught and prevented those errors was physical survey ground-truth (`geosolve`), source records with explicit `assumed` tracking, set-valued coverage/dominance, visual SVG overlays, and invariant/oracle tests—all of which Go runs cleanly.
- **Go matches how this repository will actually be lived in:** With the frame purchase on hiatus while your fit settles on the bike, `bikegeo`'s steady state is months of dormancy punctuated by focused weekend investigations ("what happens on the catalog shortlist if my settled position moves another 5 mm back or 10 mm higher?"). Zero-dependency Go wakes up instantly after a year untouched, reads top-to-bottom without type archaeology, already holds the entire 17-frame / 19-fork catalog plus `geosolve` and 49-scenario uncertainty dominance, and lets agents execute surgical edits with half the command churn and token cost.
- **`v2` already paid off its real value:** Treating `v2/` as a successful architectural lab rather than a sunk-cost obligation lets you keep 100% of what it taught—preference-free physical solving, biomechanical `BRP height + BRP angle` targets with explicit `CoupledToBrp` vs. `FixedHands`, declarative scenario files with surfaced `assumed_inputs`, BB-aligned fit-envelope and sag-sensitivity SVG overlays, and URDF/property-law verification—without paying an ongoing tax in readability, dependency churn, and porting backlog.

### Suggested Next Steps (If Adopting Option A)

- **1. Tag and archive `v2/`:** Tag the current `main` commit (for example, `v2-rust-charter-complete`) so the complete 6-crate Rust implementation, URDF exporter, and SVG snapshots remain permanently referenceable in git, then update [DESIGN.md](DESIGN.md) and [../AGENTS.md](../AGENTS.md) to restore Go as the active codebase before removing `v2/` (preserving `v2/tools/urdf_oracle.py` if desired as a cross-check).
- **2. Prune `v1` before adding:** Delete `internal/scoring` (`731` production lines + `2,281` test lines) and unwire the legacy weighted `0–100` score from `/bike`, `/compare`, and `cmd/bikegeo` so coverage, concrete setup readouts, and explicit user-chosen sort keys become the single decision model.
- **3. Back-port `v2`'s four highest-leverage wins into Go (without needlessly rewriting `internal/assembly`):**
  - Upgrade fit targets to `BRP height + chart-convention BRP angle` (extending [../internal/bounds/brp_polar.go](../internal/bounds/brp_polar.go)) plus explicit `CoupledToBrp` vs. `FixedHands` hand relations and per-saddle top-pitch goals.
  - Introduce strict declarative scenario/trial files (and direct JSON/TOML survey export from `cmd/geosolve`) that surface any `assumed` part or chart inputs in reports.
  - Port `v2`'s BB-aligned multi-frame fit-envelope overlay and fork-A2C/sag sensitivity SVG generators so every CLI scenario emits both JSON and a human-verifiable diagram.
  - Port `v2`'s randomized physical-law invariant tests (rigid distances preserved across load states, inverse-forward roundtrip identity, monotonic fork-A2C seat-angle shift) alongside `frame_decision_test.go`.

*(Conversely, if you want to stay in Rust because you enjoy owning a Rust + HTMX + WASM-ready codebase, keep `v2/` and execute the four de-ceremonialization steps in Option B **before** porting the remaining 14 frames, 14 forks, and uncertainty-dominance engine.)*
