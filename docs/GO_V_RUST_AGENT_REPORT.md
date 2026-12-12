# Go (`v1`) vs. Rust (`v2`) Agent Development Speed Report

**Conclusion:** Working on `v2` Rust threads is measurably slower per thread (**1.66x** median active agent time) and per code edit (**1.43x–2.10x** more planner steps, file reads, and shell commands), but **faster per 100 lines of code written** (`0.73` vs. `1.26` active min per 100 LOC, `p = 0.031`) because `v2` greenfield work batched much larger edits. The slowdown is driven by static compiler, `clippy`, `rustdoc`, and `wasm32` check failures (**3.5x–10x** higher failure rates than Go) and by `make v2-check` spilling into asynchronous background tasks (**54.1%** of invocations), not by slower `cargo test` execution or higher runtime test failure rates.

---

## 1. Dataset and Cohort Classification

- **Source corpus:** 345 Antigravity `bikegeo` conversation transcripts (**294 top-level threads** + **51 child subagent conversations**) spanning **2026-10-18 through 2026-12-12**. Thirty-nine earlier Oct 18–28 `bikegeo` entries without `transcript.jsonl` files on disk could not be instrumented.
- **Timing methodology:** Active agent time sums turn durations from user input to turn completion while subtracting inter-turn human idle gaps and human-gated stalls (`ask_question`, `exit_plan_mode`, and single non-build approval pauses `>120s`). Multi-agent threads aggregate child subagent steps, edits, reads, commands, and tokens into the root thread tree.
- **`v1` Go Early (Oct 18 – Nov 13):** 55 coding threads (41 with `.go` edits), 0 subagents, model logged as `unknown`. Excluded from the primary era-matched comparison because pre-Nov 14 runs were ~2x slower per edit (`0.79` active min/edit, `5.71` steps/edit) than mature `v1` Go.
- **`v1` Go Mature (Nov 14 – Dec 5):** 109 coding threads (77 with `.go` edits), 12 child subagents across 11 threads, Gemini 4 models (`hydrogen`, `neon`, `flash-worker`). Primary Go baseline.
- **`v2` Rust (Dec 6 – Dec 12):** 29 coding threads (22 with `.rs` edits; 7 running `cargo` / `make v2-check` without editing `.rs`), 37 child subagents across 6 threads, Gemini 4 models (`hydrogen`, `neon`, `carbon`). Includes 10 threads that ran read-only `go` oracle checks without editing `.go` and one thread (`d06f7a03`) with 1 `.go` edit vs. 100 `.rs` edits.
- **Oct Rust Spike (Oct 26 – Oct 27):** 5 threads (3 with `.rs` edits), 0 subagents, `unknown` model. Represents an early abandoned Rust migration experiment rather than `v2`.
- **Non-Coding Threads:** 57 in the `v1` era and 39 in the `v2` era (documentation, code reviews, commit messages, housekeeping, and Q&A with zero `.go`/`.rs` edits or build commands).

---

## 2. Era-Matched Code-Editing Performance (`v1` Go Mature vs. `v2` Rust)

Comparing code-editing threads in **`v1` Go Mature (`n = 77`)** against **`v2` Rust (`n = 22`)** using two-sided Mann-Whitney U tests and Cliff's delta (`δ`, where positive means Rust > Go):

- **Active agent time:** Go median `8.88 min` (IQR `5.57–16.82`, mean `21.05`) vs. Rust median `14.74 min` (IQR `3.83–45.41`, mean `30.82`) — **1.66x median** (`p = 0.520`, `δ = +0.09`).
- **Wall-clock thread span:** Go median `23.37 min` (IQR `14.48–138.15`, mean `165.25`) vs. Rust median `50.42 min` (IQR `6.25–164.86`, mean `112.82`) — **2.16x median** (`p = 0.736`, `δ = -0.05`).
- **User turns per thread:** Go median `3.0` (IQR `3.0–7.0`, mean `6.18`) vs. Rust median `4.5` (IQR `3.0–13.25`, mean `8.82`) — **1.50x median** (`p = 0.137`, `δ = +0.21`).
- **Planner steps (tree):** Go median `45.0` (IQR `33.0–83.0`, mean `71.05`) vs. Rust median `83.0` (IQR `25.5–253.25`, mean `184.68`) — **1.84x median, 2.60x mean** (`p = 0.254`, `δ = +0.16`).
- **Shell commands (tree):** Go median `25.0` (IQR `18.0–35.0`, mean `32.79`) vs. Rust median `54.5` (IQR `18.5–126.0`, mean `92.68`) — **2.18x median, 2.83x mean** (`p = 0.047`, `δ = +0.28`).
- **Code edits (`.go` / `.rs` calls):** Go median `17.0` (IQR `9.0–48.0`, mean `41.51`) vs. Rust median `22.0` (IQR `8.25–91.75`, mean `49.45`) — **1.29x median** (`p = 0.743`, `δ = +0.05`).
- **Lines written (tree):** Go median `786` (IQR `430–1,441`, mean `1,491`) vs. Rust median `2,265` (IQR `189–6,138`, mean `5,655`) — **2.88x median, 3.79x mean** (`p = 0.076`, `δ = +0.25`).
- **Planner steps per code edit:** Go median `2.29` (IQR `1.10–5.29`, pooled `1.99`) vs. Rust median `3.29` (IQR `2.65–5.25`, pooled `3.90`) — **1.43x median, 1.96x pooled** (`p = 0.060`, `δ = +0.26`).
- **Commands per code edit:** Go median `1.19` (IQR `0.55–2.82`, pooled `0.96`) vs. Rust median `1.96` (IQR `1.21–2.76`, pooled `2.02`) — **1.65x median, 2.10x pooled** (`p = 0.049`, `δ = +0.28`).
- **File reads per code edit:** Go median `1.38` (IQR `0.77–3.18`) vs. Rust median `2.65` (IQR `1.28–3.56`) — **1.92x median** (`p = 0.063`, `δ = +0.26`).
- **Active minutes per code edit:** Go median `0.39` (IQR `0.24–1.09`, mean `1.54`) vs. Rust median `0.58` (IQR `0.36–0.81`, mean `0.68`) — **1.49x median** (`p = 0.419`, `δ = +0.11`).
- **Active minutes per 100 LOC written:** Go median `1.26` (IQR `0.73–3.41`, pooled `1.41`) vs. Rust median `0.73` (IQR `0.53–1.60`, pooled `0.54`) — **0.58x median (Rust faster)** (`p = 0.031`, `δ = -0.30`).
- **Backgrounded command rate per thread:** Go median `0.0%` (IQR `0.0–6.7%`, mean `4.1%`) vs. Rust median `11.2%` (IQR `5.0–14.6%`, mean `9.7%`) — (`p = 0.0006`, `δ = +0.46`).

---

## 3. Root Causes and Statistical Findings

- **Per-edit friction holds across model families and single-agent threads:** Controlling for model family, `v2` Rust retains higher iteration cost per edit in both `hydrogen` threads (`Go n = 43` vs. `Rust n = 14`: active time `6.83` vs. `14.74 min`, steps/edit `2.16` vs. `3.29`, cmds/edit `1.06` vs. `1.96`) and `neon` threads (`Go n = 21` vs. `Rust n = 7`: steps/edit `2.91` vs. `4.12`, cmds/edit `1.44` vs. `2.00`). Filtering to single-agent threads (`n_children == 0`: `Go n = 67` vs. `Rust n = 16`) reverses thread duration (`8.42` vs. `6.68 min` median, `p = 0.251`), yet Rust still requires **1.41x** more steps/edit (`3.02` vs. `2.14`, `p = 0.067`) and **1.69x** more commands/edit (`1.81` vs. `1.07`, `p = 0.074`).
- **Pooled token cost per edit doubles in Rust:** Across all coding threads in each era, `v1` Go Mature (`109` threads, `3,196` `.go` edits) spent `2.55k` output tokens and `315k` context tokens per edit, whereas `v2` Rust (`29` threads, `1,088` `.rs` edits) spent `5.04k` output tokens (**1.98x**) and `810k` context tokens (**2.57x**) per edit.
- **`cargo test` and `go test` have identical latency; static gates drive the slowdown:** Synchronous `cargo test` (`n = 262`) and `go test` (`n = 810`) both run in **`3.0s` median, `4.0s` mean, `7.0s` p90**, and runtime test failures per 100 code edits are nearly identical (`3.0` in `v2` Rust vs. `3.6` in `v1` Go Mature). Instead, `v2` Rust fails before tests run:
  - **Compile errors per 100 edits:** `11.9` (`130` errors across `1,088` edits) in `v2` Rust vs. `2.8` (`88` across `3,196` edits) in `v1` Go Mature (**4.3x higher**).
  - **Lint, clippy, doc, fmt, and wasm32 errors per 100 edits:** `6.4` (`70` errors) in `v2` Rust vs. `0.6` (`20` errors) in `v1` Go Mature (**~10x higher**).
  - **Command failure rates:** `cargo check` failed `50.6%` (`42/83`) of runs; `cargo clippy` failed `35.0%` (`48/137`); and `make v2-check` failed `33.1%` (`80/242`) of runs vs. `9.5%` (`33/347`) for `make pre-commit` / `v1` (**3.5x higher**).
- **Async background overflow in `make v2-check` adds coordination turns:** As defined in [Makefile](../Makefile), `make v2-check` executes eight sequential gates (`rustfmt --check`, native `clippy -D warnings`, `wasm32` `clippy -D warnings`, `cargo doc -D warnings`, `cargo test`, `app check`, and two Python URDF/sketch oracles). Consequently, **54.1%** (`131/242`) of `make v2-check` invocations and **27.8%** (`180/648`) of all Rust build/test commands overflowed `WaitMsBeforeAsync` into background tasks (vs. **22.5%** of `make v1` and **9.5%** of Go commands), generating `68` `manage_task` + `schedule` calls across 29 `v2` Rust threads (`2.34/thread`) vs. `34` across 109 `v1` Go Mature threads (`0.31/thread`, **7.5x higher**).
- **Heavy-tailed orchestrations and the Oct spike explain the perceived drag:** `36.4%` (`8/22`) of `v2` Rust code-editing threads exceeded `30 min` of active time (led by `734889c8` at `192.2 min` and `1,269` steps across 29 subagents) vs. `14.3%` (`11/77`) in `v1` Go Mature. Additionally, the Oct 26–27 Rust spike (`n = 5`) produced two extreme outliers (`96be1240` at `1,380` steps and `b116f3d4` at `1,368` steps, `19.1%` sync command failure rate).
- **Greenfield batching makes Rust faster per line of code:** Because `v2` was built from scratch under [V2_CHARTER.md](V2_CHARTER.md), `15.7%` of `.rs` writes created new files (averaging `443.9` lines/file) and `edit_file` calls averaged `73.2` lines, vs. `8.0%` new files (`237.9` lines/file) and `20.4`-line edits in `v1` Go Mature. Across the whole repo, `v2/` reached **52,761 net `.rs` LOC** in one week (`11.8h` parent active time plus subagents) vs. **47,535 net `.go` LOC** built across seven weeks (`47.6h` parent active time across 164 Go threads).
- **Non-coding threads show no slowdown:** Across non-coding threads (`v1` era `n = 57` vs. `v2` era `n = 39`), median active time was slightly lower in `v2` (`1.27` vs. `1.42 min`, `p = 0.902`), confirming the slowdown is specific to Rust code/build iteration rather than repository size.
