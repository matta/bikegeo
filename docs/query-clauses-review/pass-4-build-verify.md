# Pass 4: Build and Verify

Review of `docs/QUERY_CLAUSES_DESIGN.md` for the **Implementation complexity and maintenance** group (except "Where the hard code lives") and the **Testability and verification** group.

## Summary

- The tests will not catch the mistakes this design is most likely to make. No existing pin guards the order of setups on `/compare` or in the CLI: I reversed the `grip_r` order, dropped `grip_r` from the order, and swapped two outcome ranks, and every test in `internal/query` and `cmd/bikegeo` still passed. A snapshot of today's order has to be recorded before slice 1, because slice 2 deletes the only code that defines it.
- The height-out-of-range short-circuit is a second row shape, not a readout tweak. It reaches the starting `/compare` page (1 of its 17 rows, and 494 of the 902 rows behind them), and nothing that consumes a row today can hold a row with no cockpit.
- Not every new piece has one home. The design fixes the clause package only as "outside `corePackages`", which is the wrong test, and it leaves the figure list, the outcome order, the identity positions, and the part filters without a package.
- "A second handlebar needs only catalog data" is asserted and, as the code is built, cannot be tested above the engine in this phase.
- The brute-force oracle is a good idea, but the design does not say what it may share with the engine. The three brute-force tests that exist today all sort with the engine's own comparator.

## How I checked

- **Read:** the design and `TAKE_FROM_V2.md` from the main checkout, `DESIGN.md`, `TESTING.md`, `REJECTION_TESTS_PLAN.md`, and the code the design names (`internal/fit`, `internal/compare`, `internal/query`, `internal/catalog`, `internal/partdata`, `internal/document`, `internal/web`, `internal/layering`, the `Makefile`).
- **Mutation runs:** in a throwaway copy of the repository I changed the ranking code one way at a time and ran `go test ./internal/fit ./internal/compare ./internal/query ./internal/web ./cmd/bikegeo`. The results are under "Pins" below. No tracked file in the worktree was changed.
- **Scratch test:** a temporary `scratch_clauses_test.go` in `internal/query` ran the starting compare query for each catalog seatpost and counted rows by outcome. It is deleted.

Measured facts used below, all for the starting compare query (`redshift_shockstop_pro`):

- 902 frame, size, and fork rows and 2,991,934 setups, which is 3,317 per row (107 stems by 31 spacer stacks). This matches the design's "about 3.0 million".
- Of the 902 rows, 494 are height out of range, 302 rear limit, 77 reached, and 29 hands out of range.
- Of the 17 rows the starting page shows, 6 are reached, 10 rear limit, and 1 height out of range.
- The 494 height-out-of-range rows account for 1,638,598 of the 2,991,934 setups, or 55%.
- With the other four seatposts, 211 to 473 of the 902 rows are height out of range.
- No two catalog stems share a length and angle (107 stems, 0 shared pairs).

## Checkbox answers

### Implementation complexity and maintenance

- **Where the hard code lives:** not answered here; another pass owns it.
- **Data-only extension: no.** The design asserts it and names no test for it. The catalog is a process-wide singleton over embedded data (`internal/partdata/components.go:86`), the query layer resolves against it directly (`internal/query/compare.go:138`, `internal/query/bike.go:261`), the phase adds no second part, and the one handlebar's geometry is not catalog data at all (`internal/partdata/components.go:56`). See finding 5.
- **Figure list upkeep: no.** The rule ("every single-number figure a row reports") and the list disagree, the readouts are hand-written marshalers whose fields depend on the outcome, and the scalar-has-a-key test as described needs its own path-to-key list. See finding 6.
- **What gets deleted: no.** The design's list is the visible half. At least a dozen items survive that only the old rule needed, and several consumers of the deleted items are not mentioned. See "Deletions" and finding 8.
- **Layering: unclear, leaning no.** Enumeration and figures in the core and rejection in the web are stated. The clause package's layer, what it imports, and the homes of the figure list, outcome order, identity positions, and part filters are not. One clause concept (order and limits for coverage) stays in a `corePackages` member by the design's own Non-Goal. See "Layering" and finding 4.

### Testability and verification

- **Oracle independence: unclear.** The design says the test "materializes every row, runs the pipeline literally". It does not say the test has its own comparator, its own enumeration, or its own missing-value and quantization handling. Precedent points the wrong way: `internal/compare/compare_reference_test.go:81`, `internal/query/bike_internal_test.go:68`, and `internal/fit/fit_test.go:406` all sort the reference with `fit.CompareBuilds`. See finding 3.
- **Oracle coverage: no.** The design says only "a small catalog". It does not say what the catalog holds, which clause combinations run, or whether an empty case fails. See "Oracle".
- **Pins as a safety net: no.** `frame_decision_test.go`, the coverage pins, and the fork-count pins do not exercise the ranking order at all. The tests that do check order compare against `fit.CompareBuilds`, which slice 2 deletes. See "Pins" and finding 1.
- **Boundary tests: unclear.** The plan matches `TESTING.md` for single keys: one rejection test where the rule is enforced, asserting the path. It does not cover rules about combinations and list contents, and the page-rejection plan changes what `REJECTION_TESTS_PLAN.md` says a page owns without saying so. See "Rejection tests" and findings 7 and 9.

## Layering

Each piece the design implies, the package it would have to live in, and whether the design says so.

- **Per-setup enumeration with a caller-supplied function:** the core. Stated. Which core package is not. Today the frame, size, and fork expansion is `expandRows` and `mate` in `internal/compare` (`compare.go:108`, `compare.go:139`), shared with coverage (`dominance.go:167`, `dominance.go:255`), and the stem and spacer loop is `fit.FitFrontBuilds` (`fit.go:666`). The design should say whether the new enumerator replaces `expandRows` for coverage too. If it does not, the repository keeps two frameset expansions.
- **Slot option types (ID plus physical part):** the core, beside the enumerator. `fit.StemOption` and `compare.Frame`, `Size`, and `Fork` already have this shape. Seatpost, saddle, handlebar, wheel, and upper headset need the same. Not stated.
- **The product-or-generic field:** `internal/catalog` data only. It is provenance, and AGENTS.md says core structs "hold only physical facts without provenance wrappers", so it must not ride on the slot option types. Not stated.
- **Part filters:** the design puts them in the clause pipeline, applied "before computing anything". The clean form narrows the option lists before the enumerator is called, so the core never sees a filter. A predicate passed into the enumerator would put a clause concept in the core. Not stated.
- **Figure values:** the core. Stated. That includes the derived ones: miss size, stem angle size, room in each direction, and "the smaller of the two directions". Room is computed in the web today (`internal/web/web.go:377`, `web.go:395`).
- **The closed key list (key, unit, missing-value rule):** no home stated. If the list lives in the clause package and computes room or miss size there, a physical fact lands in the clause package. If the enumerator computes only the figures a query uses, the key set crosses into the core, so the list has to be a core type. The design should pick one.
- **Wire names of keys:** `internal/query`, as for every other field. Implied by "keys are not readout JSON paths".
- **Outcome order:** a clause concept ("outcome always sorts first"). Today it is `fit.Status.Rank` and `fit.AllStatuses` "in rank order" in the core (`fit.go:154`, `fit.go:159`). The design does not move it.
- **Identity tie-break:** the clause package. Today its inputs are in the core: `compare.Row.sizeIndex` and `forkIndex` (`compare.go:85`) and `fit.Build.forkIndex` (`fit.go:379`). As written ("frame ID, declared size order, declared fork order within the frame, stem ID, and catalog ID otherwise") it is a per-slot special-case list, which the phase-end review forbids ("no slot special-cased in the clause model"). See finding 4 for a form that has no slot knowledge.
- **Quantization:** the clause package, since it is a rule about comparing. Not stated.
- **The height-out-of-range short-circuit:** the core enumerator. Stated. It is also a decision about row grain, which is a clause-model concept, so its doc comment should say why it is physical.
- **Cutoffs, order, grouping, limits, funnel counts, streaming and pruning:** the clause package. Stated.
- **Page rejection:** `internal/web`. Stated.

Checks against the enforced boundaries:

- **`make boundary`:** no risk. A new `internal/` package and the standard library (`container/heap`, `slices`, `cmp`) pass.
- **`make unsafe-entry`:** no risk from the engine, since cutoffs and figures are plain numbers. One practical risk: if the oracle's test catalog goes in a shared non-test helper package, as `internal/querytest` is, it may not call `bounds.Unsafe*` (the allowlist is `measurements`, `query`, and `survey`), `make deadcode` will list it, and the layering test will want a layer for it. Keep the fixture catalog in `_test.go` files, as `internal/parts/export_test.go` does.
- **`internal/layering/layering_test.go`:** two problems, both in finding 4. `corePackages` is an import-purity list, not a list of physical packages. And `compare` is layer 5 and `query` layer 6, so a clause package that imports an enumerator in `compare` and is imported by `query` has no layer to take.

## Deletions

For each item the design deletes: every caller, and what survives that only the old rule needed.

- **`fit.CompareBuilds` (`fit.go:603`):**
  - Production callers: `compareRows` (`compare.go:367`), and inside `fit` the in-loop prune of `FitFrontBuilds` and `InsertRankedBuild`.
  - Test callers, all using it as the expected order: `fit_test.go:406`, `fit_test.go:434` to `550`, `compare_test.go:244` and `275`, `compare_reference_test.go:81`, `94`, and `136`, `compare_internal_test.go:155`, `query/bike_internal_test.go:68`, `query/compare_test.go:559`, `query/bike_test.go:474` and `541`, `web/compare_test.go:277`. Nine test files lose their order reference.
  - Survivors only the old rule needed: `compareRank` and `compareBool` (`fit.go:614`, `fit.go:625`), `rearMiss.size` (`fit.go:196`), `Status.Rank` (`fit.go:159`, whose only caller is `compareRank`), `maxPreallocatedRows` (`fit.go:31`), and the fork tag on `fit.Build`: `hasForkOption`, `forkIndex`, `WithForkOption`, and `ForkOption` (`fit.go:379`, `fit.go:532`, `fit.go:542`). The fork tag's other callers (`query/bike.go:440`, `bike.go:762`) map a ranked build back to its fork ID, which a row that names its parts no longer needs.
- **`fit.InsertRankedBuild` (`fit.go:731`):**
  - Production caller: `fitAcrossForks` (`query/bike.go:831`). Tests: `fit_test.go:563` to `566` and `878`.
  - Survivors: `fitAcrossForks` itself (`bike.go:790`), `TestFitAcrossForksMatchesExhaustiveReference`, and `twinForkOptions`.
- **`FitFrontBuilds`'s limit:**
  - Callers of `FitFrontBuilds`: `compare.go:174`, `query/bike.go:740` and `825`; tests in `fit_test.go` (six sites), `compare_test.go:352`, and `reach_test.go:93` and `443`.
  - The function cannot survive with only its limit removed. Without a limit it returns every build fully placed, which contradicts "only surviving rows get a full `Build.Place`". The design should say it is replaced, and that `fit.Ranking` (`fit.go:658`) goes with it.
  - A consumer the design misses: coverage's parity tests use `FitFrontBuilds(..., 1)` and "the top build is reached" as their reference (`internal/compare/reach_test.go:93`, `reach_test.go:443`). Coverage "does not change", but its tests' reference is deleted, so those tests must be rebuilt in slice 2.
- **`RankedBuildLimit` (`query/bike.go:35`):**
  - Production callers: `web/bike_page.go:141` and `cmd/bikegeo/main.go:157`. About 25 test sites pass it to `Evaluate`, and `frame_decision_test.go:370` passes `math.MaxInt32`.
  - Survivor: the `limit` parameter of `ResolvedBike.Evaluate` (`bike.go:635`), which should go once the query carries `limit.rows`.
- **`compare.Rank`'s use of `CompareBuilds`:** the design does not say whether `compare.Rank` itself survives. If the pipeline is outside the core, then `Rank`, its worker pool (`compare.go:207`), `compareRows`, `Request.TopPerFrame` and `Top` (`compare.go:70`), `Row.sizeIndex` and `forkIndex`, `Row.Evaluated`, and `Ranking.RowCount` are all clause logic left in a core package. Callers of `Rank`: `web/compare_page.go:273`, `cmd/bikegeo/main.go:97`, and 14 test sites.
- **`limit.rows_per_frame` and the code default of 1:**
  - Production: the shared `Limit` section and `Limit.resolve` (`query/sections.go:94`, `sections.go:265`), the `/compare` form control `#ctrl-top-per-frame` (`web/compare_page.go:47`, `compare_page.go:78`), and `validatePruning` (`compare.go:297`), which coverage also calls (`dominance.go:251`).
  - Survivors: coverage keeps `limit.rows_per_frame`, its code defaults of 0 and 0 (`query/coverage.go:307`), and `validatePruning`. So the phase 5a finding "unchosen defaults in code" is retired for compare only. `limit.rows` still defaults to 0, and "0 keeps every row" (`sections.go:93`) survives in coverage while the design's model says unset means no limit. The design should say what 0 means for compare and bike.
- **`settings.fork_options`:**
  - Production: `query/bike.go:30`, `107`, `220`, `289`, `496`, `684`, and `730`; `query/compare.go:186`; `query/coverage.go:517`; `query/reference.go:102`; `web/bike_page.go:364`, `431`, `453`, `630`, and `632`.
  - Survivors the design does not mention: the `all_fork_options` field of the bike JSON readout (`query/bike_readout.go:179`), which agents parse, and `ResolvedBike.AllForkOptions` and `BikeResult.AllForkOptions`.
- **`build.seatpost` on compare:**
  - Production: `ComparisonBuild` (`query/sections.go:23`), which coverage shares (`query/coverage.go:38`); `ResolvedCompare.Post`; `BikeForRow` (`query/compare.go:157`); `query/reference.go:99`; and the `#ctrl-post` select on the page.
  - Survivors: `ComparisonBuild` stays for coverage alone and its name stops fitting. The top-level `post_id` of the compare readout (`query/compare.go:45`) has no meaning once rows name their seatposts.
- **`catalog.DefaultSaddle` and `catalog.DefaultHandlebar`:** the design names them as the hidden choice but does not say they are deleted. Callers outside `query`: `web/web.go:437` and `survey/fenrir/saddle_prediction.go:126`. The wheel and upper headset accessors have the same problem and more callers: `survey/fenrir/fenrir.go:79` and `80`, `survey/fenrir/reconcile.go:300` and `301`, and `query/bike.go:262`, `576`, `586`, `624`, and `813`.
- **Prose that restates the old rule and survives every slice:** `web/web.go:294` to `300` ("ordered by closest Oval R, then fewest spacers and shortest stem"), `web/templates/compare.html:890`, `web/templates/bike.html:1431` ("combinations placed; top N by fit status"), and `README.md:28`. Once the order lives in `data/start_compare.toml`, each of these is a second statement of the starting query that must be edited with it.
- **Counts built for the old pruning:** `evaluated` and `row_count` in the compare and bike readouts (`query/compare.go:46` and `47`, `query/bike_readout.go:363`, `query/bike.go:187`) and on both pages (`web/templates/compare.html:849`, `bike.html:1431`). The design adds funnel counts and does not say whether these stay, change meaning, or go. See finding 2.

## Data-only extension

What "no engine change" can honestly mean, and the test for each part.

- **A new entry in an existing slot** (a second handlebar, saddle, wheel, or upper headset). This is the Intent's claim.
  - **Engine-level test, which this phase can have:** the engine takes its slot lists as an argument. A fixture supplies two physically different entries in every slot, including two wheels of different radius and two upper headsets of different stack. The oracle test runs over that fixture. Two more assertions: each surviving row's placement shows its own part (the row's wheel radius is the placement's wheel radius), and one table-driven test loops over the slot list and checks include, exclude, maker, grouping, partition, and the identity tie-break for each slot, failing if a slot is skipped.
  - **End-to-end test, which this phase cannot have as built:** a catalog file with two handlebars, decoded and resolved through `internal/query`, read out, linked to `/bike`, and rejected by the page. Nothing can run it. The catalog loads once from embedded data, `query` calls it through package-level functions, and the real data keeps one entry per slot. Single-valued fields such as `ResolvedCompare.Bar` (`query/compare.go:37`), `ResolvedBike.Bar`, and the page's handlebar summary are found wrong only when the second part arrives.
  - **The handlebar is not data today.** `[handlebar]` in `data/components.toml` holds an ID, a name, and a source. Its geometry comes from the Fenrir workshop session (`catalog/handlebars.go:24`). Slice 5 calls this "data and plumbing only", but a handlebar list needs a geometry schema that does not exist.
- **A new slot.** The checkbox asks about this; the Intent does not promise it. It can never be data-only, since the core must know how the part mates. The honest claim is "one enumerator change and one slot-list entry, and no change to filter, grouping, limit, or order code". The slot-list-driven test above proves that claim.
- **Would the design's tests prove either?** No. The brute-force test's catalog is unspecified, the hand-built clause tests use rows and not catalogs, and no test is described with a second saddle, handlebar, wheel, or headset.

## Oracle

- **Is it simple enough to be obviously right?** Yes, if it is written literally: filter by ID membership, drop rows outside each cutoff or lacking the figure, stable-sort by an explicit key tuple, keep the first row seen per group key, count rows per partition, cut to n. That is about 60 lines with `slices.SortStableFunc` and two maps.
- **Could it end up sharing code with the engine?** Yes, by default, in five places. The design should rule each one out.
  - **The comparator.** The clause package will have a function from order keys to a comparison, and "runs the pipeline literally" invites calling it. Then the test checks pruning only. All three existing brute-force tests do exactly this with `fit.CompareBuilds`.
  - **The enumerator.** If the oracle materializes rows by calling the core's enumerator with a collecting function, a skipped stem, a skipped seatpost, and the short-circuit itself are invisible. `referenceRows` (`compare_reference_test.go:40`) shows the right pattern: its own nested loops over the public slow path (`MateFrameset`, `OpenRearCockpit`, `FitRear`, `AttachAndEvaluate`).
  - **Figure values.** The engine computes figures on a fast path and places only survivors. The oracle should read every figure from a full `Build.Place`, so the two paths are checked against each other.
  - **Missing values and quantization.** The oracle needs its own two-line version of each. That requires the design to state the rounding rule, which it does not: round or floor, and on the value or on its size.
  - **Group keys and counts.** Its own map keyed by a tuple of slot IDs, and its own funnel counts.
- **What the oracle cannot show.** It proves that streaming equals the literal pipeline, not that the literal pipeline is what was meant, because one author writes both from one document. The design's worked example of six rows should become a test with its expected rows and funnel counts written out. I checked the example by hand and it is consistent. It does not exercise grouping or a limit, so it needs a second example that does.
- **A cross-check that disappears.** Today `/compare` and `/bike` rank through different code, so "a compare row is the build `/bike` ranks first" (`query/compare_test.go:501`) is a real check. It caught my wrong-winner mutation in four packages. After slice 2 both commands run one pipeline, and the invariant holds whatever the pipeline does.
- **What the small catalog must contain:**
  - **Every outcome among the setups:** a frameset and seatpost that is height out of range, one that is rear limit, and one whose rear reaches with some cockpits inside the oval and some outside.
  - **A twin in every slot:** the same part under a second ID, for frame, size, fork, seatpost, saddle, stem, handlebar, wheel, and upper headset. Twins tie on every order key, so only the identity key orders them. `twinKrampusRequest` and `twinForkOptions` do this today for two slots.
  - **Declared order that disagrees with ID order** for sizes and forks, so an identity key that used the ID where the design says declared order would fail.
  - **Shuffled input for the slots ordered by ID.** A stable engine fed catalog order gives the right answer even when a slot is missing from the identity key. Running the engine on shuffled lists and requiring the same output exposes that.
  - **Limits that cut between twins,** as `TestRankMatchesExhaustiveReference` does by looping the limit from 0 to one past the row count.
  - **Missing figures in every position:** a cutoff on a figure the height-out-of-range rows lack, an order key they lack, and grouping and a partition on a slot they lack (stem, handlebar).
  - **The `/bike` shapes:** a grip-only target, where the rear is clamped and not fitted (`query/bike.go:779`) and there is no BRP miss; a basis fork with a typed-in axle-to-crown; `vary` with and without the fork.
  - **Two values within 1e-6 of each other and two that straddle a bucket edge,** which hand-built rows can supply if geometry cannot.
  - **Workers.** If enumeration stays concurrent, as `compare.Rank` is, run the oracle at `GOMAXPROCS` 1 and 8, as `TestRankIsDeterministicAcrossWorkers` does.
- **Are randomized queries worth adding?** Yes. The key and slot lists are closed and typed, so a generator is short: any subset of slots for grouping and for the partition, any figures for order and cutoffs with thresholds drawn from the values in the table so that cutoffs land on and between them, and limits near the group counts. A structured sweep covers the combinations someone thought of, and random queries cover the rest, such as a partition that is not a subset of the grouping with a descending key that some outcome lacks. Use fixed seeds and print the failing query in a form that can be rerun.
- **Fail closed.** The run must assert its own coverage: every clause removed at least one row and kept at least one in some case, some limit cut between identity-tied rows, every outcome was present after the filters in some case, and no more than a stated share of cases were empty.

## Pins

What each existing pin would catch and miss, with the mutation results.

- **`internal/query/frame_decision_test.go`:**
  - Its coverage assertions go through `compare.CompareCoverage`, which this phase does not touch. They would catch a break in what coverage shares with ranking: `expandRows`, `mate`, the rear fit, and `fit.SpacerLadder`.
  - Its cockpit assertions go through `Evaluate(math.MaxInt32)` and keep only reached builds, as a map from stem to spacer stacks (`frame_decision_test.go:360`). They are order-blind by construction. They assert relationships: every passing stem is 60 to 90 mm, the 70 mm 0° stem's lowest passing stack rises with sag, and nothing passes where the fit is not reached.
  - Catches: a setup wrongly classed as reached on those framesets, and the loss of the lowest passing stack of one stem.
  - Misses: any wrong order, any limit or grouping mistake, anything on `/compare`, and most lost rows. When I made the enumeration skip the top spacer stack, and separately the last stem, this file still passed.
- **The coverage pins** (`cmd/bikegeo/coverage_test.go`, `coverage_uncertainty_test.go`, `internal/query/coverage_test.go`, `internal/compare/dominance_test.go`, `reach_test.go`): coverage counts fits through `FramesetReach`, a separate path. They catch a break in the shared expansion and, through the parity tests, a lost stem or spacer stack (both of my enumeration mutations failed them). They will also catch a slip in slice 5's saddle and handlebar plumbing, since any change to either part moves the fit counts. They say nothing about setup order or limits.
- **The fork-count pins** (`TestForks`, the web tests of fork lists, `TestCatalogFrames`): they are catalog-size pins. They catch a dropped fork or a changed compatibility rule. `TestParseCompareDefaultAllFrames` derives the row count from the catalog (`query/compare_test.go:542`) and catches a lost frame, size, and fork row before limits. None of them sees a setup.
- **Mutation results.** "Order tests" means the unit tests of `CompareBuilds` and `compareRows` and the tests that sort with them, all of which are deleted or rewritten along with the code.
  - Farthest grip first (reverse the `grip_r` comparison): `internal/query` passed and `cmd/bikegeo` passed. Outside the order tests, only four `/bike` page tests with literal expected rows failed (`TestBikeWorkbenchAppliesCandidateBuild`, `TestBikeWorkbenchBuildRankingKeepsSaddleFitAndTargets`, `TestBikeWorkbenchForkOptionsWithSaddle`, `TestDiagramTargetsPassFailZonesAndMissVectors`). No `/compare` test failed.
  - `grip_r` dropped from the order: the same, with three of those four page tests.
  - Rear limit ranked above hands out of range: only two unit tests in `internal/fit` failed.
  - Frame ID tie-break reversed: only `TestCompareRowsTieBreaks` and `TestRankMatchesExhaustiveReference` failed.
  - Fork order tie-break reversed: only `TestCompareRowsTieBreaks` failed.
  - Spacer stack and stem length swapped in priority, and negative stem angle first: only the `CompareBuilds` unit test failed. These keys matter only on exact `grip_r` ties, which real data does not produce.
  - Each compare row keeps its second-best cockpit: caught in all four packages, through the compare-row-equals-`/bike`-top invariant. That invariant stops being independent after slice 2.
  - The per-frame cut keeps each frame's second row: caught in `compare`, `query`, and `web`.
- **What this means.** A wrong order-key sequence, a wrong direction on a key, or a wrong outcome order in the new comparator would pass every pin the design names, and would pass the oracle too if the oracle shares the comparator.

Pins to add before slice 1 changes the ranking path. `TESTING.md` calls these characterization tests: mark them as temporary and say which commit produced them.

- **The full starting `/compare` order.** With every row kept (`limit.rows_per_frame = 0`), record all 902 rows in order: frame, size, fork, outcome, stem ID, and spacer stack. Record it for the starting seatpost and one rigid post; each run takes about 1.2 s. After slice 1 the new pipeline, with grouping by frame, size, and fork and no per-group limit, must reproduce it exactly, ignoring the cockpit of height-out-of-range rows. Also record the 17-row default and one `limit.rows` cut.
- **The full `/bike` list** for a handful of builds: a reached rear, a rear-limit rear, a height-out-of-range rear, a grip-only target, the basis fork, and `fork_options = all` on a frame with many forks. Record the complete list from `Evaluate(math.MaxInt32)` in order: fork, stem ID, spacer stack, and outcome. This is the only thing that will catch a changed identity order across forks (see the first item under "Outside my groups").
- **The starting page's height-out-of-range row.** Not a pin to add but a decision to record first: one of the 17 rows changes shape in slice 1.

## Rejection tests

Checked against `TESTING.md` and `REJECTION_TESTS_PLAN.md`.

- **Consistent:** one rejection test per key in the package that enforces it, asserting the path and not the message. No new CLI rows are planned, which is right: the CLI keeps one decode and one resolve case per command.
- **Consistent, with a caveat:** a page rejection test per key belongs in `internal/web`, because the web enforces that rule. A hand-written row per key is not needed and will not scale. Cutoffs alone are about 40 figures by 2 bounds, and filters are 10 slots by 3 kinds. See finding 7.
- **Gap, combination rules.** The plan is "each new key gets a rejection test". Several rules are not about one key. See finding 9.
- **Gap, the decoder's shapes.** `internal/document` panics on a slice of structs (`document/document.go:9`). "A list of (key, direction) pairs" must therefore be a list of strings that `internal/query` parses, and that parser owns rejections the design does not list.
- **Conflict with `REJECTION_TESTS_PLAN.md`.** The plan says a page owns "echoing each rejected field's raw text in its control and marking that control invalid ... for every field". Clause keys have no control. This is a change to a recorded guideline and the design does not call it out. See finding 7.

## Findings

### 1. No pin guards setup order on `/compare` or the CLI, so "pins stay the same" proves almost nothing about slices 1 and 2

- **Severity:** high. Slices 1 and 2 replace the ranking path and then delete the only definition of today's order. After that, today's order exists only in git history.
- **Confidence:** Confirmed.
- **Evidence:** the mutation results under "Pins". Reversing `grip_r`, dropping it, and swapping two outcome ranks leave `internal/query` (including `frame_decision_test.go`) and `cmd/bikegeo` green. Every order assertion on `/compare` compares against `fit.CompareBuilds` (`query/compare_test.go:559`, `web/compare_test.go:277`, `compare/compare_test.go:244`).
- **Smallest fix:** add a slice 0 to the Order of work that records the two characterization snapshots named under "Pins", and change the Goal's wording from "every pinned result ... is unchanged" to name those snapshots as the acceptance test for slices 1 and 2.

### 2. The height-out-of-range short-circuit creates a second row shape that the design treats as a readout note

- **Severity:** high. Every consumer of a row is built on `fit.Build`, and phases 7 and 8 will build on whatever row type slice 1 introduces.
- **Confidence:** Confirmed.
- **Evidence:**
  - It is not a corner case. 494 of the 902 starting rows are height out of range, and 1 of the 17 rows on the starting page is.
  - A row with no cockpit cannot be a `fit.Build`. Its `assembly.Placement` holds a stem, a handlebar, and spacer settings.
  - The compare and bike row JSON requires `grip_target`, `grip_r`, `grip_miss`, and `placement` (`query/bike_readout.go:256` to `270`).
  - The page prints the stem, spacers, and grip fit of every row (`web/compare_page.go:330` to `380`).
  - The row-to-`/bike` link needs a stem and a spacer stack, which have been required since phase 5a (`query/bike.go:68` and `70`), and takes them from the row (`query/compare.go:178`). A row with no stem has none to give. Inventing one repeats the deferred finding about coverage's `bike_query`.
  - `TESTING.md`'s invariant "a `/compare` row opened through its `/bike` link reproduces the exact placement and fit outcome the row reported" has no meaning for such a row.
  - The page's "N builds evaluated" falls from 2,991,934 to about 1,353,830 for the starting query.
  - Slice 2 says "pins stay the same", but `/bike`'s list for a height-out-of-range build goes from five rows to one.
  - All of this contradicts the Goal "`/bike` and `/compare` render the same pages for the starting queries".
- **Smallest fix:** add a section to the design that defines the two row shapes and their core types. It should say what the page shows and what the `/bike` link carries for a row with no cockpit, what `evaluated` and `row_count` become, and that the page Goal holds "except for height-out-of-range rows". Slice 2 should name the `/bike` list change. If the link question has no good answer, make it an Open Question.

### 3. The design does not say what the oracle may share with the engine, and every precedent shares the comparator

- **Severity:** medium. It is one paragraph to fix now. Later it is an oracle that cannot fail for the bugs in finding 1.
- **Confidence:** Confirmed for the precedent, Plausible for the outcome.
- **Evidence:** `compare_reference_test.go:81` and `94`, `query/bike_internal_test.go:68`, and `fit_test.go:406` all sort the reference with `fit.CompareBuilds`. The five sharing points are listed under "Oracle". The compare-against-`/bike` cross-check stops being independent after slice 2.
- **Smallest fix:** in Cross-Cutting Concerns, state the rule. The oracle may use the slow-path constructors (`MateFrameset`, `OpenRearCockpit`, `FitRear`, `AttachAndEvaluate`, `Build.Place`) and nothing else from the engine. It has its own loops, comparator, missing-value handling, rounding, group keys, and counts. Add the worked example as a test with its expected output written out, plus the catalog contents and fail-closed conditions listed under "Oracle".

### 4. "Outside `corePackages`" is the wrong layering test, and several pieces have no stated home

- **Severity:** medium.
- **Confidence:** Confirmed.
- **Evidence:**
  - `corePackages` (`layering_test.go:85`) is checked only for which standard packages it imports. It already contains `internal/compare`, which is analysis: dominance, coverage order, and limits.
  - Coverage keeps "its own order ... and limits" by the design's Non-Goal, and they live in `compare` (`dominance.go:226`, `dominance.go:336`, `dominance.go:428`). So the phase-end check "no clause logic in `corePackages`" cannot pass as written.
  - Keeping the clause package out of `corePackages` exempts it from the pure-import check. That is backwards: the pipeline should be pure too.
  - `compare` is layer 5 and `query` is layer 6 (`layering_test.go:42` and `43`). A clause package that imports an enumerator in `compare` needs a layer above 5, and `query` needs it below 6.
  - The homes of the key list, the outcome order, the identity positions, the part filters, quantization, and the product-or-generic field are not stated. See "Layering".
  - The identity tie-break as written special-cases slots.
- **Smallest fix:** replace the Layering bullet with a short list like the one under "Layering" above. In it:
  - State the boundary as "no clause logic in `pose`, `bounds`, `parts`, `assembly`, or `fit`, and none added to `compare`".
  - Add the clause package to the pure-import check.
  - Say where the enumerator lives and renumber the layers if needed.
  - Move the outcome order out of `fit`.
  - Give each row an ID and a position for each slot, assigned by whoever builds the option lists (frames and stems in ID order, sizes and forks in declared order). The identity key then compares positions in one fixed slot order with no slot knowledge.

### 5. "Catalog data only" is untestable above the engine in this phase, and two slots have no explicit choice

- **Severity:** medium.
- **Confidence:** Confirmed.
- **Evidence:**
  - The catalog is a singleton over embedded data and `query` reaches it through package functions. See "Data-only extension".
  - The handlebar's geometry is workshop data, not catalog data.
  - The phase adds no parts.
  - The `/bike` section and slice 5 make the saddle and handlebar explicit but say nothing of the wheel and upper headset, which become lists too. `query/bike.go:262` and `576`, `survey/fenrir/fenrir.go:79`, and `reconcile.go:300` would then take "the first entry", a hidden default of the kind the Intent rules out.
- **Smallest fix:**
  - State that the engine takes slot lists as an argument, and add the two-of-everything fixture test and the slot-list-driven test.
  - Give slice 5 the handlebar geometry schema as real work.
  - Add wheel and upper headset to the explicit choices on `bike`, `coverage`, and the Fenrir survey.
  - Make "how are the paths above the engine verified with two entries in a slot" an Open Question. The options are an injectable catalog, a generic stand-in entry in each list with the starting queries pinning today's parts, or accepting the gap in writing.

### 6. The figure rule, the figure list, and the scalar-has-a-key test do not agree, and the test needs the parallel list it is meant to prevent

- **Severity:** medium.
- **Confidence:** Confirmed.
- **Evidence:**
  - The rule is "every single-number figure a row reports". A row reports many scalars the list omits: seatpost insertion, rail offset, rail pitch, fork axle-to-crown, lower cup, sag, and wheel radius (`query/placement_readout.go:103`); effective axle-to-crown and fork rake (`placement_readout.go:143`); exposed seatpost length (`placement_readout.go:171`); three bounds with a value, a minimum, and a maximum each; the grip miss components; and about 25 landmark poses.
  - Row JSON comes from hand-written `MarshalJSON` methods whose fields depend on the outcome (`query/bike_readout.go:273`). A test cannot list "reported scalars" from types. It has to walk real output for a row of every outcome and then map each path to a key or to an exemption.
  - Because keys are deliberately not readout paths, that map is a second list edited in step with the readout.
  - Figures the pages compute themselves, such as the rail and insertion warnings, are invisible to it.
- **Smallest fix:** define a figure as an entry in one list (key, unit, value, and whether a row has it), and have the readout emit its figure values from that list so the two cannot drift. Define the test as: marshal one row of each outcome, fail if an outcome is missing, and require every numeric leaf to be a figure or a member of a short named exemption set (landmark coordinates and echoed inputs). Then decide, figure by figure, whether insertion, rail offset, and exposed length are keys. They look like real sort keys.

### 7. The page-rejection plan drops a tested guarantee without saying so, and its plumbing list is incomplete

- **Severity:** medium.
- **Confidence:** Confirmed.
- **Evidence:**
  - Today every query field has exactly one form control, checked by reflection (`web/compare_test.go:471`, `web/web_test.go:548`). `REJECTION_TESTS_PLAN.md` records "echoing each rejected field's raw text in its control" as what a page owns "for every field".
  - Because unset means no clause, the form must itself submit the starting order, grouping, partition, and limits as hidden inputs. Otherwise its own submit produces a query with no order and no grouping.
  - The design lists two pieces of plumbing. It omits the hidden inputs, the seatpost select writing the seatpost filter, and `#ctrl-top-per-frame` (`web/compare_page.go:78`) writing the per-group limit.
  - "Each slice that adds a key adds its page rejection" relies on memory. The failure it produces is the silent acceptance the Intent forbids.
  - Echoing a rejected value into a hidden input would resubmit it forever.
- **Smallest fix:** one rule in place of per-key rejections: a field with no visible control must equal the starting query's value, or the page rejects it by path. Implement it once over `document.Fields`. Change the two `FormHasEveryQueryField` tests to "every field path has one control or is rejected by name", iterating the figure and slot lists for keyed fields and failing closed. This keeps the guarantee AGENTS.md's "Preserve downgraded guarantees" asks for. Say in the design that `REJECTION_TESTS_PLAN.md`'s list of what a page owns changes, and complete the plumbing list.

### 8. The deletion list stops at the named functions

- **Severity:** medium, because most of it is cheap now and each survivor is clause logic or a second statement of the order left in the core, the readout, or the page.
- **Confidence:** Confirmed.
- **Evidence:** the "Deletions" section. The main items: `Status.Rank`, `rearMiss.size`, the fork tag on `fit.Build`, `fit.Ranking`, `fitAcrossForks`, all of `compare.Rank` with its `Request` and `Row` fields, `all_fork_options` and `post_id` in the readouts, `evaluated` and `row_count`, four prose statements of the old order, and coverage's parity tests that use `FitFrontBuilds` as their reference.
- **Smallest fix:** extend the Goals bullet and slices 1, 2, and 6 with these names, and state for each readout field whether it goes, stays, or changes meaning.

### 9. The rejection plan covers keys but not combinations or list contents

- **Severity:** low.
- **Confidence:** Plausible. The design gives no key shapes, so I cannot show a failing case.
- **Evidence:** rules the plan does not name, each needing a test where it is enforced:
  - a cutoff whose minimum exceeds its maximum (AGENTS.md: reject "empty or inverted ranges");
  - a per-group limit with slots and no count, or a count and no slots (AGENTS.md: "no inputs that must secretly agree");
  - a duplicate key in the order list, or a duplicate slot in a grouping, partition, or `vary` list;
  - an unknown part ID in an include or exclude filter;
  - whether `vary` may be empty or may name frame or size;
  - what a limit of 0 means;
  - the parser for order-key strings.
- **Smallest fix:** add these to the Testing bullets as rules to be decided and tested in `internal/query`. Encode the per-group limit so the slots and the count cannot be given separately.

### 10. Slice 1 does not say what happens to the worker pool

- **Severity:** low.
- **Confidence:** Plausible.
- **Evidence:** `compare.Rank` runs rows on `GOMAXPROCS` workers (`compare.go:207`), and the 1.2 s baseline is with them. "Enumerates setups to a caller-supplied function" reads as serial. If workers stay, the merge of per-worker survivors is new pruning code where a row can be lost. If they go, the runtime claim needs a new measurement.
- **Smallest fix:** say which. If workers stay, require the oracle and the snapshots to run at `GOMAXPROCS` 1 and 8.

## Outside my groups

- **Today's two commands break exact ties differently, so one fixed slot order cannot keep both.** `/compare` orders tied builds by stem ID, then frame ID, size, and fork (`fit.go:653`, then `compare.go:365`). `/bike` across forks orders them by fork, then stem ID (`fit.go:651` to `653`). The design's claim that the identity key "keeps today's pinned order" holds only because no pin and no catalog data reaches such a tie: no two stems share a length and angle today. A real product stem with a generic twin, which the product-or-generic field anticipates, would reach it. For pass 1.
- **Quantization is a tolerance fixed in code.** AGENTS.md's Architecture says "any preference, tolerance, default pick, filter, or sort order is an explicit user-visible setting in the analysis layer". By the review rule, the design should either make it a setting or call out the exception. It should also say whether cutoffs compare rounded or raw values. For pass 1.
- **The design's row counts predate its own short-circuit.** The starting table is about 1.35 million rows, not 3.0 million, since 55% of today's setups sit under height-out-of-range rows. "About 15 million" for every seatpost is likewise high. For pass 5.
- **Funnel counts mix two grains.** A height-out-of-range frameset counts once, and every other frameset counts once per cockpit, 3,317 times in the starting query. A reader comparing the counts will be misled unless the readout says so. For pass 3.
- **`/bike` has a row shape the missing-figure rule does not cover.** With a grip target and no BRP target the rear is clamped, not fitted (`query/bike.go:779`). There is no BRP miss and no "saddle room at the target BRP height". The design says a miss is 0 where the target was hit and does not say what it is where there is no target. For pass 1.
- **`filter.fork` will mean two things.** Coverage's `filter.fork` takes `rigid`, `suspension`, a travel, or an ID (`query/coverage.go:86`). The new per-slot filters are include, exclude, and maker. If compare's fork filter takes the same key name with a different vocabulary, one key has two grammars across commands. For pass 3.
