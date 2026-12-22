---
id: bike-eyxh291bot
title: Check Go's geometry with independent tests
status: todo
created_at: 2026-12-22T05:00:28.001016+00:00
tags:
  - phase
---

**Purpose:** catch a wrong answer from the geometry core with checks that share no code with it.

Section 2.7 of `docs/TAKE_FROM_V2.md` has the motivation. This was part of its phase 9. Matt agreed on 2026-12-21 to split it out, because it needs no UI and can be done at any time. It has to be done before `v2/` is deleted.

## Scope

- **Randomized tests of physical laws:** rigid distances are the same in both load states, fitting a setup and then placing it returns the same setup, moving the world changes no measurement, and a longer fork always slackens the seat angle. See `v2/crates/bike/tests/physical_laws_test.rs`.
- **A brute-force check of what a setup can reach,** by placing many setups and comparing with the exact answer. See `v2/crates/bike/tests/reach_oracle_test.rs`. The brute-force test in `internal/query` checks the filter, order, and limits of a comparison, not the geometry.
- **An outside library that recomputes the positions.** `v2/tools/urdf_oracle.py` does this for `v2` with `yourdfpy` and SciPy. Export Go's placements as URDF, move the script to `tools/`, and run it in `make pre-commit`. It fails if an expected case is missing.
- **Decide what happens to `v2/tools/layer1_sketch_oracle.py`,** which checks frame charts with SciPy.

First list what the tests in `internal/assembly`, `internal/fit`, and `internal/bounds` already check, and add only what is missing.
