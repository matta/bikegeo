# Pass 5: Performance (time and space)

Review of `docs/QUERY_CLAUSES_DESIGN.md`, group **Performance (time and space)**.

## Summary

- The engine's enumeration is cheap and the design's worst case is affordable: every seatpost open costs about 6 s on one thread with today's per-setup code. What is not affordable is the output. A row costs about 90 times more to write than to enumerate, and the design allows a query that keeps every row.
- That query (no grouping, no limit) cannot run with today's row and readout types. It runs out of this machine's 16 GB below one million rows, and the single-seatpost table already has 1.35 million. The design neither prices it nor says which boundary rejects it.
- The "1.2 s" baseline is the wall time of an 8-thread worker pool. The same work is 1.75 s on one thread. The design doesn't say whether the streaming pipeline keeps the pool, so "today's runtime holds" is not established.
- The "about 5×" and "about 15 million" figures count setups without the design's own height-out-of-range short-circuit. By the design's row definition the table is 9.65 million rows, and opening every seatpost costs 7.2 times the starting query, not 5.
- The design states no budgets. Proposals are at the end, for Matt to accept or change.

## How these were measured

- **Machine:** Apple M3 (4 performance and 4 efficiency cores), 16 GB, Go 1.27.2, code at commit `ea1f2393` (identical to `main`'s code).
- **Concurrent load:** five other reviewers shared the machine, and its load average ranged from 2.3 to 24 during the session. Absolute times may run high. Ratios between steps are more trustworthy than absolute times. Unless a bullet says otherwise, a figure comes from a run taken while the load average was between 2.3 and 3.8.
- **Method:** temporary `scratch_*_test.go` files in `internal/query` and `internal/web`, calling the real code, deleted afterwards. Each benchmark reported wall time and process CPU time (`getrusage`, user plus system). On one thread the two agreed within 2% in the quiet runs. Ranges are the lowest and highest of the stated number of runs.
- **One trap when reproducing:** with `-cpu 1,8`, the first `-cpu 1` line of a `b.Loop` benchmark is run at the default thread count. I dropped that line from every single-thread range.
- **The scratch benchmarks, by the names used below:**
  - `ScratchPages`: whole `/compare` and `/bike` requests through `web.NewHandler`, the same requests as `BenchmarkComparePage` and `BenchmarkBikePage`.
  - `ScratchCompareSteps`: the starting `/compare` request split into resolve, `compare.Rank`, `buildCompareView`, and `renderCompareTemplate`.
  - `ScratchResolve`, `ScratchMate`, `ScratchRear`: `StartCompare().Resolve()`; `assembly.MateFrameset` for all 902 framesets; `assembly.OpenRearCockpit` plus `fit.FitRear` for all 902.
  - `ScratchFront`: the stem and spacer loop of `fit.FitFrontBuilds`, rewritten with the same calls so the per-setup work could be varied. Run over every fifth rear (181 rears, 600,377 setups), 20 runs per variant in 10 interleaved rounds.
  - `ScratchSeatposts`: a one-thread streaming prototype. It mates each frameset once, then for each seatpost fits the rear and, for each stem and spacer stack, calls `AttachFront`, computes every cockpit figure, and keeps the best setup per rear under today's order.
  - `ScratchSweep`: the same prototype with each stem's HandGrip positions taken from two `AttachFront` calls per frameset and interpolated along the spacer stack.
  - `ScratchSortEveryRow`: every row of the table held as a 48-byte struct (slot choices plus today's order-key values) and sorted under today's order.
  - `TestScratchRowCounts`, `TestScratchRowMemory`, `TestScratchRowJSON`: table sizes by seatpost and outcome; retained heap per stored `fit.Build`; JSON bytes and encode time per `query.CompareRow`.
- **Commands:** `go test -run '^$' -bench <name> -benchmem -cpu 1 -count 5` (or more) in the owning package, and `go test -run <TestScratch…> -v` for the three tests.

## Measurements

### Today's starting `/compare` query

The design's "about 1.2 s" is roughly right as a wall time on a busy machine, and it is the time of eight threads, not of the work.

- **Whole page, 8 threads (measured, `ScratchPages/start-8`, 6 runs):** 556 to 589 ms wall, 3.32 to 3.36 s of CPU.
- **Whole page, 1 thread (measured, `ScratchPages/start`, 3 runs):** 1.76 to 1.78 s.
- **Under the other reviewers' load (measured, the existing `BenchmarkComparePage/start`, 5 runs each, load average 5 to 21):** 2.28 to 2.73 s at 8 threads after dropping an 11.0 s first run, and 3.6 to 6.4 s at 1 thread. The CLI (`bikegeo compare` with the `--example` query, one run at a load average near 2) took 0.83 s wall and 4.45 s of user CPU, process start and JSON included.
- **Table size (measured, the CLI's JSON and `TestScratchRowCounts`):** 902 frame, size, and fork rows and 2,991,934 setups, as the design says. That is 902 framesets times 107 stems times 31 spacer stacks.
- **Allocation (measured, `-benchmem`):** 3.49 GB and 3.18 million allocations per page request. `AttachFront` heap-allocates one 1,152-byte `assembly.Build` per setup (`internal/assembly/bike.go:327`).

Breakdown on one thread. Fitting the cockpit is 98% to 99% of the request, and everything else together is under 10 ms:

- **Parse and resolve (measured, `ScratchResolve`, 6 runs):** 0.33 ms.
- **Enumeration of framesets (measured, `ScratchMate`, 6 runs):** 1.64 to 1.65 ms for 902 framesets.
- **Rear fitting (measured, `ScratchRear`, 6 runs):** 3.13 to 3.17 ms for 902 rears.
- **Cockpit fitting (measured, `ScratchFront/fit_front_builds_limit_1` over all 902 rears, 6 runs):** 1.72 to 1.76 s, which is 0.58 µs per setup. `AttachFront` alone is 0.56 to 0.62 µs per setup (`ScratchFront/attach_only`), so nearly all of it.
- **Placement (count measured, time estimated):** today's loop calls `Build.Place` only when a setup beats the current best, 12,783 times in this query (counted in `ScratchFront/best_per_rear`). At 1.08 µs each (below) that is about 14 ms.
- **`compare.Rank` in total (measured, `ScratchCompareSteps/rank`):** 1.73 to 1.77 s on 1 thread (3 runs); 537 to 549 ms wall and 3.29 to 3.31 s of CPU on 8 threads (6 runs). The pool is 3.2 times faster in wall time and costs 1.9 times the CPU.
- **View and render (measured, `ScratchCompareSteps`, 6 runs each):** 1.95 to 2.65 ms and 0.59 to 0.72 ms.

### Today's `/bike` queries

- **Starting query (measured, `ScratchPages/default`):** 4.0 to 4.1 ms at 8 threads (6 runs), 5.1 ms at 1 thread (3 runs).
- **All fork options (measured, `ScratchPages/all_forks`):** 25.1 to 25.5 ms at 8 threads (6 runs), 30.8 to 31.3 ms at 1 thread (3 runs).

### The table with every seatpost

The "about 15 million" figure is right for setups and wrong for rows as the design defines them.

- **Setups (measured, `TestScratchRowCounts`):** 14,959,670, which is 5 seatposts times 2,991,934. Every seatpost mates with every frame, so no pair drops out.
- **Rows under the design's short-circuit (measured, same test):** 9,654,070. A frameset whose rear is height out of range is one row, and many are.
- **Per seatpost, framesets by rear outcome (reached, rear limit, height out of range) and rows:**
  - `setback_0`: 170, 521, 211; 2,292,258 rows.
  - `setback_15`: 201, 490, 211; 2,292,258 rows.
  - `setback_25`: 211, 480, 211; 2,292,258 rows.
  - `redshift_shockstop_pro` (the starting query's post): 106, 302, 494; 1,353,830 rows.
  - `redshift_shockstop_pro_drop_best`: 90, 339, 473; 1,423,466 rows.
- **Rows by outcome across all five posts:** 78,220 reached, 2,502,406 hands out of range, 7,071,844 rear limit, and 1,600 height out of range. Reached rows for the starting post alone: 8,129.
- **Other slots:** saddle, handlebar, wheel, and upper headset have one entry each, and each fork option brings one lower cup (`internal/catalog/frame.go:237`). So "every slot open" is the same 9,654,070 rows today.
- **Most fork options on one frame:** 16 (`revel-el-jefe`).

### Cost per row

Computing every figure is nearly free if the frameset and rear figures are computed once per rear. A full `Build.Place` per row is not.

Measured with `ScratchFront`, one thread, 20 runs each; lowest, median, and highest per setup:

- **`AttachFront` only:** 559, 604, 621 ns. One 1,152-byte allocation.
- **Plus `grip_r` and the outcome (today's work per setup):** 579, 628, 666 ns.
- **Plus every cockpit figure** (hand miss distance, stem length and angle, spacer room both ways, BRP-to-grip distance, sit-bones-to-grip rise), with frameset and rear figures computed once per rear: 605, 652, 768 ns. The difference from the line above is inside the noise.
- **Plus the 11 frameset figures recomputed for every setup** (the `FramesetPlacement` methods `summarizePlacement` calls): 835, 883, 966 ns. That is 35% more than the line above for figures that are identical across a rear's 3,317 cockpits.
- **Plus a full `Build.Place(Dynamic)` for every setup:** 1,663, 1,707, 2,070 ns, with 9 allocations and 2,768 bytes per setup. `Place` itself is therefore about 1.08 µs (estimated: 1,707 minus 628 ns) and 1,616 bytes of garbage, 2.7 times the cost of the row without it.
- **Plus today's order comparison, keeping the best per rear:** 594, 644, 663 ns.

Stored and written rows:

- **A row kept as today's `fit.Build` (measured, `TestScratchRowMemory`, 199,020 builds):** 4,147 bytes of retained heap. The struct is 2,208 bytes, of which `assembly.Placement` is 1,976; the rest is its 9 sketch nodes and their sketches.
- **A row kept as slot choices plus today's order-key values (measured, `ScratchSortEveryRow`):** 48 bytes.
- **Sorting every row (measured, `ScratchSortEveryRow`, 5 runs each):** 0.68 to 0.69 s for 1,353,830 rows; 5.71 to 5.75 s for 9,654,070 rows.
- **Writing a row as CLI JSON (measured, `TestScratchRowJSON`, 902 rows, 10 runs):** 9,874 bytes and 50 to 57 µs per row indented, as the CLI writes it (`cmd/bikegeo/main.go:110`); 5,831 bytes and 20 µs compact. Under heavier load the indented figure was 58 to 64 µs.

So enumerating a row costs about 0.6 µs and writing one costs about 52 µs plus about 1.7 µs to attach and place it: roughly 90 times more.

### The "about 5×" claim

Measured with `ScratchSeatposts`, one thread, 5 runs each:

- **Starting seatpost, no short-circuit (today's work):** 1.88 to 1.93 s for 2,991,934 setups.
- **Starting seatpost, with the short-circuit:** 0.85 to 0.87 s for 1,353,830 rows.
- **Every seatpost, no short-circuit:** 9.44 to 9.71 s for 14,959,670 setups. This is 5.0 times the first line, which is the design's claim.
- **Every seatpost, with the short-circuit:** 6.11 to 6.29 s for 9,654,070 rows. This is 7.2 times the short-circuited starting query, and 3.3 times today's one-thread starting query.

So the claim holds for an engine without the short-circuit, and slice 1 adds the short-circuit. Under the design as written, opening every seatpost costs about 7 times the starting query, because the starting seatpost has the most framesets that can't reach the target BRP height (494 of 902, against 211 for the generic posts).

### Headroom, if Matt wants it

This is not part of the design and not a recommendation to do it now. It is one measured step that would change what the budgets can be.

- **What it is:** HandGrip moves in a straight line as spacers are added, and doesn't depend on the seatpost or saddle. So each stem's HandGrip line on a frameset can come from two `AttachFront` calls and serve every spacer stack and every seatpost. TAKE_FROM_V2's phase 6 text used to name this ("linear spacer sweeps per stem"); the 6a text and this design don't.
- **Equivalence (measured, `TestScratchSweepMatchesAttachFront`, all 2,991,934 setups of the starting query):** worst HandGrip difference 2.3e-13 mm, worst `grip_r` difference 1.8e-14.
- **Time (measured, `ScratchSweep`, one thread, 5 runs each):** 0.101 to 0.102 s for the starting seatpost with the short-circuit, and 0.43 to 0.44 s for every seatpost. That is 8.5 and 14 times faster than the `AttachFront` prototype, and the every-seatpost query becomes faster than today's starting query on 8 threads.

## Estimated worst cases

Each line gives the arithmetic. Row counts and per-row costs are the measured ones above.

- **Every seatpost, with grouping or a limit that keeps the output small.** About 6.2 s on one thread (measured prototype). About 1.9 s if a worker pool gave the same 3.2 times it gives today (6.2 ÷ 3.2). Retained state is one row per group: 4,510 rows for today's grouping (902 × 5).
- **Every seatpost, no grouping, no limit, every row survives:**
  - Rows kept as today's `fit.Build`: 9,654,070 × 4,147 bytes = 40.0 GB.
  - Rows kept as 48-byte slot choices and keys: 9,654,070 × 48 = 463 MB, plus the 5.7 s sort (measured).
  - Placing each row for output: 9,654,070 × 1.7 µs = 16 s.
  - Writing them: 9,654,070 × 9,874 bytes = 95.3 GB of JSON, and 9,654,070 × 52 µs = 502 s. `json.Encoder.Encode` builds the whole document in memory before writing any of it, so the 95 GB is also a memory cost.
- **Starting seatpost, no grouping, no limit:** 1,353,830 rows. As `fit.Build`: 5.6 GB. JSON: 13.4 GB and 70 s.
- **Where memory runs out with today's types:** each row holds about 4,147 bytes as a `fit.Build`, 5,831 in the encoder's compact buffer, and 9,874 in its indented buffer, about 19.9 KB together. 16 GB ÷ 19.9 KB is about 860,000 rows. That is below the single-seatpost table.
- **A realistic unlimited query, "every setup that reaches the fit":** 78,220 rows across all posts is 772 MB of JSON and 4.1 s to encode (78,220 × 9,874 bytes; × 52 µs). For the starting post, 8,129 rows is 80 MB and 0.42 s.
- **The general catalog.** Each second entry in a one-entry slot doubles the table. A second saddle, handlebar, and wheel together give 8 × 9,654,070 = 77.2 million rows: 49 s on one thread at 0.63 µs per row, and 3.7 GB as 48-byte rows if all survive.
- **`/bike` with `vary` naming fork, seatpost, and stem on the frame with the most forks:** 16 × 5 × 3,317 = 265,360 setups × 0.63 µs = 0.17 s. If `vary` may also name frame and size, the worst case is the `/compare` one.

## Review Criteria answers

- **Budgets stated: no.** The design gives one baseline ("about 1.2 s", Context) and one multiplier ("about 5×", Cost bullet). It has no target for `/compare`, none for `/bike`, and no CLI worst case. The baseline is also an 8-thread wall time: 0.56 to 0.59 s idle, 1.76 to 1.78 s on one thread (measured above). See findings 2 and 4 and the proposals.
- **Space bound: no.** The query is allowed: "No limit keeps every row" and "Unset means every setup is its own group" (Grouping and limits; Part slots). The design states neither its memory cost nor a boundary that rejects it, and "The engine never stores all ~3 million setups" (Streaming bullet) is false for it. Measured: 9,654,070 rows with every seatpost, 40 GB as today's `fit.Build`, 95 GB of JSON. A full `Build.Place` per surviving row is affordable (16 s for the whole table); encoding the placement is what is not (502 s). See finding 1.
- **Work per row: unclear.**
  - *Part filters before geometry:* achievable. Today's only part filter, coverage's `filter.fork`, already deletes rows before any fitting (`internal/compare/dominance.go:190`). It works only if the pipeline filters each slot's list and hands the core the filtered lists. A filter applied inside the "caller-supplied function" would run after the geometry. The design's two sentences don't say which.
  - *Cutoffs before a full placement:* achievable, but only with a core change the design doesn't list. Today the summary figures exist only on a `Placement` (`summarizePlacement`, `internal/assembly/bike.go:533`, called from `Place` at `:471`). `compare.Rank` has no cutoffs; `FitFrontBuilds` prunes after `AttachFront` and `grip_r` and before `Place` (`internal/fit/fit.go:703`, `:714`, `:721`), and `Rank` applies its limits after all geometry (`internal/compare/compare.go:253`).
  - *Cost of every figure for every row:* not measured in the design. Measured here: no visible cost if frameset and rear figures are computed once per rear, 35% more if they are recomputed per row, and 2.7 times if each row gets a `Place`. See finding 3.
  - *A consequence the design should state:* the outcome counts "before the cutoffs" need each row's outcome, and reached versus hands out of range needs `grip_r`. So a cutoff never saves enumeration, even one on a frameset figure that rejects all 3,317 cockpits of a frameset. That matches "Work scales with the rows that survive the part filters".
- **Measured, not estimated: no.** Neither figure was measured for the design, and both are off against the design's own row definition: 9.65 million rows, not 15 million, and 7.2 times, not 5 (measured above). The prototype the criterion asks for is `ScratchSeatposts`, described under "How these were measured"; it took one thread and no concurrency. See finding 5.

## Findings

### 1. The query that keeps every row is allowed, unpriced, and cannot run with today's row and readout types

- **Severity:** high. Slice 1 sets what a retained row is and what a result is, and every later slice and phase 7 build on both.
- **Confidence:** Confirmed.
- **Evidence:**
  - The design allows it and says nothing of its cost (Space bound answer above).
  - A row kept as `fit.Build` is 4,147 bytes and its JSON is 9,874 bytes, built whole in memory. Memory runs out near 860,000 rows on this machine; the starting seatpost alone gives 1,353,830 rows (measured and estimated above).
  - Limits don't have to be absent for this to bite. "Every reached setup, every seatpost" is 78,220 rows and 772 MB of JSON.
  - The cost is in the output, not the engine: about 0.6 µs to enumerate a row against about 54 µs to place and write it.
- **Smallest design change:** state three things in "The row table and its enumeration".
  - A retained row is its slot choices, its spacer stack, and its figure values, not a placed build. It is placed when it is written. (48 bytes per row held 9.65 million rows in 463 MB here.)
  - What bounds the output. This is an Open Question for Matt, with the options and my recommendation under "Which query should a boundary reject" below.
  - The retained-row count for each clause combination: all rows with no grouping and no limit, one per group with grouping, k per partition with a per-group limit, n with only an overall limit.
- **Rule affected:** the recommended cap changes the design's own "No limit keeps every row" for large results. It should be written into the design as a stated rule.

### 2. The baseline is an 8-thread wall time, and the design doesn't say whether the worker pool survives

- **Severity:** medium.
- **Confidence:** Confirmed.
- **Evidence:**
  - `compare.Rank` fits rows on `GOMAXPROCS` goroutines (`internal/compare/compare.go:207`). Measured: 537 to 549 ms on 8 threads, 1.73 to 1.77 s on one.
  - The design replaces `Rank`'s per-row fitting with a core that "enumerates setups to a caller-supplied function" feeding one pipeline. A single callback with shared state is sequential unless the design says otherwise.
  - Sequential, with the short-circuit and no other change, the starting query takes 0.85 to 0.87 s (measured prototype). That is 1.5 times today's idle wall time. Without the short-circuit it would be 3.2 times. So "The starting queries pin today's parts, so today's runtime holds" is true only because the short-circuit happens to remove 55% of the starting query's setups, and even then not quite.
  - The Review Criteria cite "no concurrency" as the project's practice, while the code being replaced is concurrent.
- **Smallest design change:** add one sentence to the Cost bullet choosing one of:
  - sequential, accepting about 0.9 s for the starting `/compare`;
  - the pool kept, with one pipeline accumulator per worker merged at the end (the identity tie-break already makes the result independent of arrival order);
  - sequential plus the HandGrip-line step under "Headroom", about 0.1 s.

  This is Matt's call; it should be an Open Question until he makes it.

### 3. "Cutoffs before a full placement" and "every figure for every row" depend on a core function that doesn't exist and isn't planned

- **Severity:** medium.
- **Confidence:** Confirmed.
- **Evidence:**
  - Figures today come only from `Build.Place`, which also builds the sketch nodes: 1.08 µs and 1,616 bytes per row, 2.7 times the cost of a row (measured above).
  - The alternative of recomputing the summary's frameset figures per row costs 35% (measured above).
  - The cheap route, measured at no visible cost, computes figures at the level they vary: handling figures once per frameset, saddle, rail, insertion, and BRP figures once per rear, and only `grip_r`, hand miss, stem, spacer, and the two BRP-to-grip figures per cockpit. Doing that outside `internal/assembly` would restate `summarizePlacement`'s definitions in a second place.
  - The design's slices list no core change for it. Slice 1 says "Build the per-setup enumeration"; slice 3 says "The full figure list".
- **Smallest design change:** in "The row table and its enumeration", say that the core yields a setup's figures without sketch nodes, computed once per frameset, once per rear, and once per cockpit, and that `Build.Place` is called only for rows that are written. Name the slice that adds it (slice 1 needs the order keys; slice 3 the rest).

### 4. No budgets, and the cost multiplies with each catalog entry the Intent invites

- **Severity:** medium.
- **Confidence:** Confirmed.
- **Evidence:**
  - No target latency or worst case anywhere in the design (Budgets answer above).
  - "Build for the general catalog" makes every slot a row dimension. One more saddle, handlebar, and wheel is 77.2 million rows and 49 s on one thread (estimated above). The design's Cost bullet covers only seatposts.
- **Smallest design change:** add the budgets Matt accepts (proposals below), stated as rows per second as well as seconds, so a catalog addition shows its cost by arithmetic. Add a benchmark case per budget next to `BenchmarkComparePage`.

### 5. "About 5×" and "about 15 million" contradict the design's own row definition

- **Severity:** low. The error is in the favorable direction for absolute cost.
- **Confidence:** Confirmed.
- **Evidence:** 14,959,670 setups but 9,654,070 rows; 5.0 times without the short-circuit but 7.2 times with it (measured above). Also "The engine never stores all ~3 million setups" should read 1.35 million rows for the starting query once the short-circuit lands.
- **Smallest design change:** replace the Cost bullet's figures with the measured ones: about 1.35 million rows for the starting query, about 9.65 million with every seatpost, about 7 times the starting query's cost.

### 6. Nearly all the time is one allocation per setup, and the design dropped the step that removes it

- **Severity:** low.
- **Confidence:** Confirmed.
- **Evidence:** `AttachFront` is 0.56 to 0.62 µs of a 0.58 to 0.67 µs row and allocates 1,152 bytes each time: 3.49 GB per starting request today, 11.1 GB for the every-seatpost prototype (measured, `-benchmem`). The HandGrip-line prototype is 8.5 to 14 times faster and matches to 2.3e-13 mm (measured above).
- **Smallest design change:** none required. Record it as an Open Question or a Deferred Follow-Up: whether slice 1's enumeration computes HandGrip per stem line, as TAKE_FROM_V2's earlier phase 6 text said, or keeps `AttachFront` per setup. Per the project's practice it is one measured step for Matt to choose, and it decides whether finding 2 needs the pool at all.

## Proposed budgets

Proposals for Matt to accept or change. All are for his M3, idle, and each has the measurement it rests on.

- **`/compare`, starting query: 1.0 s, on one thread.** The sequential prototype with the short-circuit took 0.85 to 0.87 s. If the budget should instead be "no slower than today" (0.6 s), finding 2's pool or finding 6's step is needed.
- **`/bike`, starting query: 25 ms. Any `/bike` query the page accepts: 100 ms.** Today's are 4 to 5 ms and 25 to 31 ms.
- **CLI worst case, every slot open with the output bounded: 10 s on one thread for today's catalog.** The prototype took 6.1 to 6.3 s for 9,654,070 rows.
- **Throughput floor: 1.5 million rows enumerated per second per thread.** Measured 0.63 µs per row, which is 1.59 million per second. This is the budget that survives catalog growth.
- **Output: 60 µs and 10 KB per written row.** Measured 50 to 57 µs and 9,874 bytes.
- **Memory: 1 GB peak for any query a boundary accepts.** 9.65 million 48-byte rows took 463 MB, doubled by the sort's working copy in the scratch benchmark.

## Which query should a boundary reject, and is that a hidden preference

- **Not by rows enumerated.** Enumeration is bounded by the catalog, linear, and inside the 10 s proposal today. Rejecting on it would forbid legitimate grouped queries over the whole catalog.
- **By rows written.** I recommend the CLI boundary reject a result of more than a stated number of rows, with a typed error giving the row count and the cap and naming the clauses that reduce it (`limit.rows`, grouping, a cutoff). Proposed cap: 10,000 rows, which is 99 MB of JSON and about 0.5 s to write (10,000 × 9,874 bytes; × 52 µs). The pages need no cap of their own, since they accept only queries their forms produce. The boundary can pass the cap to the pipeline as the most rows to keep, so a query over the cap stops keeping rows and only counts them, and memory stays bounded by the cap.
- **Is that a hidden preference? No, on three conditions.**
  - It is an error, never a truncation. Truncating to the cap would choose rows the query didn't ask to drop.
  - It is one named number in the CLI help and in the error text.
  - It sits at the CLI boundary, not in the engine, so the engine still computes facts and never chooses.

  The repository already has this shape: `maxFitSpacerStacks` returns an error above 10,000 spacer stacks (`internal/fit/fit.go:30`, `:690`).
- **It is still a new fixed rule.** It narrows "No limit keeps every row", so it must be written into the design.
- **The alternatives, for Matt's choice:**
  - *No rejection:* rows kept lean, placed and encoded one at a time, and written as a stream. Memory stays flat and the cost is the user's stated choice: 95 GB and about 8.6 minutes for the whole table. It needs a streaming encoder in place of `enc.Encode(result)`, and the outcome counts would have to come after the rows or in a second pass.
  - *A required `limit.rows`:* no cap in code, since the query always states one. It contradicts the design's "Unset clauses mean no clause, as in SQL".
  - *A code default for `limit.rows`:* this one would be a hidden preference. It is the `rows_per_frame = 1` default the design retires.

## Outside my groups

- **The "builds evaluated" count changes in slice 1, and the design doesn't say so (medium, Confirmed).** The compare page prints `{{.Summary.Evaluated}} builds evaluated` (`internal/web/templates/compare.html:849`), and the CLI reports `evaluated` for the result and for each row (`internal/query/compare.go:47`, `internal/query/bike_readout.go:363`). With the short-circuit the starting query's total goes from 2,991,934 to 1,353,830, and each of its 494 height-out-of-range rows goes from 3,317 to 1. The design says the pages "render the same pages" and that pins change only by height-out-of-range rows losing their cockpit fields. Smallest change: add the count to slice 1's recorded changes, or say what `evaluated` means once rows are the unit.
- **More than half the starting query is framesets that can't reach the target BRP height (informational, Confirmed).** 494 of 902 framesets are height out of range with the starting seatpost, and only 8,129 of 2,991,934 setups (0.27%) reach the fit. The short-circuit is therefore worth 55% of the starting query's time, which is larger than the design suggests by listing it as a side item of slice 1.
