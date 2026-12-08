# `bikegeo` v2.0 Provenance Design Assessment

> **Status:** Temporary early-stage v2 design reference for the open provenance review in [V2_CHARTER.md](V2_CHARTER.md) (section 6J). Intended to be deleted once the provenance redesign is settled and its contracts live in code and crate doc comments.

---

## Bottom-Line Assessment

Today's v2 provenance system (`Sourced<T>`, `Provenance`, `SourceId` in [provenance.rs](../v2/crates/bikegeo-core/src/provenance.rs)) puts **categorical bibliographic tags inside the pure geometry kernel (`bikegeo-core`)**, where **zero production code ever reads them**, every `features()` call immediately discards them, every test and parameter sweep must fabricate fake `Sourced::assumed(...)` wrappers to satisfy type signatures, and any calculation that touches two inputs (`sag / travel`, `(dx, dy)` rotation, `ETT + stack + STA -> reach`) either silently drops sources or drops provenance altogether.

Worse, it fails to solve the problem that originally burned the project: a categorical label like `Published` or `Assumed` cannot tell you **how many millimeters a rough guess might be off** or **whether that guess actually changes a fit or ranking**.

---

## 1. Roots in Git History & Post-Mortem Docs

Tracing `git log`, the archived design chats, and the post-mortems reveals a clear two-part story: a real v1 failure mode, followed by an unreviewed shortcut when drafting the v2 architecture.

### A. What happened in v1 (the ~1 cm surprises that scrambled rankings)

Several concrete incidents in v1 match the pattern of rough guesses or unverified numbers living silently as Go literals or comments and later shifting fit feasibility and rankings by ~1 cm:

- **Guessed `30 mm` seatpost rail clamps (`10–14 mm` error, directly changing rankings):** Both the stock Redshift ShockStop PRO and the generic rigid posts carried an unsourced `30 mm` rail-clamp width — on the generic posts it was literally commented `"measured"` with nothing backing it. Measuring the stock Redshift clamp at `44 mm` (commit `c22d2e0`, a `14 mm` error) and updating generic clamps to `40 mm` (commit `a827ceb`, a `10 mm` error) shrank usable rail travel on the `60 mm` SQlab rail span from `±15 mm` to `±8 mm` (`7 mm` lost at each stop), changing default rankings ([seatposts.go](../internal/catalog/seatposts.go), [05-build-fitting-and-ranking.md](fit-audit/05-build-fitting-and-ranking.md)).
- **Unmodeled or guessed headset stacks (`11–12 mm` errors):** Early comparisons omitted the `12 mm` physical EC44 lower cup stack on frames whose charts closed on a bare `0 mm` head tube (`76eca33`, `d5738e6`), and used an illustrative `11 mm` upper headset stack before changing it to `6 mm` from a search summary (`df7e02f`, `d124b0d`).
- **Unverified or agent-modified chart and part dimensions (`6.5–20 mm` errors):**
  - Commit `ea9d423` replaced Otso's published Fenrir chart with agent-derived rear-chip geometry, a nonexistent `54 mm` fork offset, and computed wheelbases that later made consistency checks look circularly corroborated (`b6d4a24`, `0b180d1`, [frame_otso_fenrir_stainless.md](../internal/catalog/frame_otso_fenrir_stainless.md)).
  - Legacy frame files carried an unrecorded `20 mm` (`2 cm`) stack edit on the Turner Venn Ti XL (`670 mm` printed vs. `690 mm` stored, `7ba7dfd`), unsourced legacy reach numbers, and a `12 mm` static-only ShockStop setback placeholder (`fd8c81b`).
  - Matt's physical RockShox SID D1 110 measured `514.5 mm` static A2C against RockShox's published `521 mm` (`6.5 mm` shorter, `83c9f27`), and fit summaries briefly compared `521 mm` full-extension A2C directly against rigid forks instead of `498.5 mm` dynamic A2C (`22.5 mm` difference, [fit-audit/README.md](fit-audit/README.md)).
- **Why ~1 cm flipped rankings so violently:** Under v1's single-target `0–100` weighted score, leaders sat within `0.5` points of each other (flipping inside `1σ` ≈ `±3 mm`) while rail stops and `±10 mm` fore-aft gates acted as hard cliffs ([05-build-fitting-and-ranking.md](fit-audit/05-build-fitting-and-ranking.md)).

### B. How v1 solved it — and how `Sourced<T>` entered v2 anyway

- **v1's actual fix was source records + quantitative bounds, not provenance enums:** v1 introduced Markdown source records (`frame_<id>.md`, `b6d4a24`) for human auditability and numeric `ChartPrecision` / `1σ` bounds for sensitivity. During the Dec 1 uncertainty design thread (`3df0190~1:docs/chat/turn04.md` and `turn05.md`), an agent proposed per-field provenance enums and the converged architecture explicitly rejected them (*"Keep `ChartPrecision` + explicit intervals ... Add zero provenance-enum or height-interpolated-frame machinery"*).
- **How v2 reversed that without a design review:**
  - [POST_MORTEM_CLAUDE.md](POST_MORTEM_CLAUDE.md) included a 4-line bullet proposing that every declarative data value carry *"its source and evidence kind (published, measured, inferred, hypothesis), using the audit's own vocabulary, along with its precision"* so uncertainty propagates automatically and queries can exclude hypotheses.
  - Commit `1f68305` copied that bullet into Section 6C of [V2_CHARTER.md](V2_CHARTER.md) — **dropping the numeric precision/uncertainty part** and mandating a per-value `Copy` enum (`Published`, `Measured`, `Derived`, `Assumed`, `Hypothesis`) + `Option<SourceId>` inside `bikegeo-core` `Spec` structs.
  - Commits `f43d038` and `0b2d003` wrapped every numeric `Spec` field across `bikegeo-core` in `Sourced<T>` and turned every scalar in `v2/data/*.toml` into `{ value, provenance, source }`.
  - Hours later (`bce6be3`, `aa2fb6a`), code review uncovered five mislabeled or lossy records and noted in [V2_CHARTER.md](V2_CHARTER.md) section 6J that per-value provenance had never had a design review.

---

## 2. Root-Cause Diagnosis: Why v2's Current Design Fails

- **Wrong layer — polluting the pure parametric kernel (`bikegeo-core`):**
  - Outside of TOML parsing and assertions in [catalog_spec_test.rs](../v2/crates/bikegeo-data/tests/catalog_spec_test.rs), **nothing in `bikegeo-core`, `bikegeo-svg`, or `bikegeo-cli` ever reads `.provenance` or `.source`**. Every constructor and `features()` function strips `.value` and throws the metadata away ([frame.rs](../v2/crates/bikegeo-core/src/parts/frame.rs), [saddle.rs](../v2/crates/bikegeo-core/src/parts/saddle.rs)).
  - Yet every caller constructing or varying a `Spec` — unit tests, SVG snapshot tests, and future Layer-3 design optimization loops ([V2_CHARTER.md](V2_CHARTER.md) section 6) — must wrap plain numbers in `Sourced::assumed(...)` ([fork.rs](../v2/crates/bikegeo-core/src/parts/fork.rs), [svg_snapshots_test.rs](../v2/crates/bikegeo-svg/tests/svg_snapshots_test.rs)). That degrades `"Assumed"` from an audit warning into boilerplate dummy noise.
  - `SourceId(u32)` smuggles a foreign-key index from `bikegeo-data`'s `sources.toml` into `bikegeo-core`, making `PartialEq` on core `Spec`s depend on loader table indices rather than geometry.
- **Wrong algebra — single-source inline wrappers cannot survive math:**
  - `Sourced<T>` holds *one* `Provenance` and *at most one* `SourceId`. The moment two values combine, the representation breaks:
    - In [rider_fit.rs](../v2/crates/bikegeo-data/src/rider_fit.rs), dividing `seated_sag_mm` (`Measured`, survey) by `travel_mm` (`Published`, RockShox) via `Sourced::map` labels the percentage `Measured` and silently erases RockShox's travel spec.
    - In [rider_fit.rs](../v2/crates/bikegeo-data/src/rider_fit.rs), rotating `(dx, dy)` through `StaticTransfer` depends on `dx`, `dy`, the frame chart, lower cup, fork, wheel radius, and seatpost — yet stamps `Derived` with `dx.source` alone.
    - In [frame.rs](../v2/crates/bikegeo-core/src/parts/frame.rs), `FrameSpec::reach()` combines `EffectiveTopTube` (`Published`), `stack` (`Derived`), and `seat_tube_angle` (`Published`), gives up, and returns bare `Mm`.
- **Wrong taxonomy — the 5-variant enum conflates orthogonal dimensions and failed to stop mislabeling:**
  - Even with verbose per-field inline tables in `0b2d003`, agents immediately misclassified five records ([V2_CHARTER.md](V2_CHARTER.md) section 6J), including labeling the unverified `6 mm` search-summary upper stack `"published"` under Wolf Tooth's lower-cup source ([cockpit.toml](../v2/data/cockpit.toml)).
  - `Published | Measured | Derived | Assumed | Hypothesis` mixes **evidence pedigree** (verified manufacturer spec vs. physical measurement vs. unverified estimate) with **calculation step** (`Derived`). Almost every workshop dimension (such as subtracting two bench ruler readings in [cockpit.toml](../v2/data/cockpit.toml)) and every adjusted chart (such as Fenrir's rear flip-chip in [frames.toml](../v2/data/frames.toml)) involves arithmetic; calling it `Derived` erases whether it came from caliper readings, a published chart, or a guess.
  - It also forces **experiment and policy settings** (`spacer_step_mm = 1.0`, `max_spacers_mm = 30.0`, `dynamic_rail_pitch_deg = 5.0`, `sag_pct = 15.0`) to wear `"assumed"`, mixing intentional model settings with unknown physical part dimensions.
- **Disconnected from the actual decision question:**
  - Every build in `v2/data/` uses at least three `"assumed"` values (`default_lower_cup.stack_mm`, `upper_stack_mm`, `wheel_radius_mm`, `sag_pct`). Worst-case taint would mark *every* build and *every* SVG landmark `"Assumed"`.
  - Meanwhile, some assumed inputs have **zero** effect on fit (equal front/rear `wheel_radius_mm` cancels out identically in BB-relative `BRP` and `HandGrip`; `±1.5 mm` on `upper_stack_mm` is absorbed silently whenever spacers aren't pegged at `0` or `30 mm`), whereas `±7 mm` on `rail_clamp_length_mm` shifts the rear rail stop 1-for-1.

---

## 3. A Fresh Look: Separate Input Provenance from Pure Kinematics

### Metrological Basis: Why Unifying Input Uncertainties Fails

Experience from `fit-audit` gives a clear **metrological basis** for why unifying chart rounding, workshop measurements, and unverified estimates into one per-field tolerance schema would be a mistake:

- **Chart rounding is typography, not physical tolerance:** Designers usually pick exact round driving angles in CAD (`68°`, `73°`) and round driven outputs, while some brands print `.0` on every integer cell. Decimal-place rounding budgets are mathematically valid **only for ingestion self-consistency checks** (catching typos like Turner's `670 mm` stack or wrong basis forks in [layer1_sketch_oracle.py](../v2/tools/layer1_sketch_oracle.py)), not as physical frame tolerances in [frames.toml](../v2/data/frames.toml).
- **Workshop accuracy is tool-, span-, and network-dependent:** Calipers on a loose clamp (`~±0.3 mm`), soft-saddle BRP locating (`~±3 mm`), and a two-hand tape stretched past arm's reach across a `1161 mm` wheelbase (`~±1.5–3 mm`) combine through 3D geometry into correlated landmark `1σ` values (`sigma_mm` in [rider_fit.toml](../v2/data/rider_fit.toml)), not independent part-field boxes.
- **Unverified assumptions (`assumed`) are epistemic gaps:** A `12 mm` typical EC44 cup or `6 mm` search-summary upper cover isn't measurement noise — it's an unchecked part spec.

### Two Out-of-Band Jobs Outside `bikegeo-core`

When we separate *what we actually want to know*, provenance splits cleanly into two out-of-band jobs outside `bikegeo-core`:

- **Job 1 — Input Auditability in `bikegeo-data` ("Where did each stored physical dimension come from, and which ones are unverified estimates?"):**
  - Keep `bikegeo-core` (`Spec`, `Features`, `Tree`, `place`, `fit`, `reach`) **100% pure numeric** (`Mm`, `Deg`, `SagPct` — delete `provenance.rs` from `bikegeo-core`).
  - Track provenance strictly as **catalog/input metadata in `bikegeo-data`** on physical leaf measurements and specs (not on solver or policy settings like `spacer_step_mm = 1.0`).
  - Separate **verification status** (backed by cited primary source(s)/measurements vs. unverified estimate/placeholder) from **citations & derivation notes** (one or more source references + how it was obtained if computed offline, eliminating the `Measured`-vs-`Derived` and single-`SourceId` traps).
  - Keep TOML concise: allow a part or chart block to declare its common source once, with field-level overrides and mandatory explanatory notes on any unverified physical dimension.
- **Job 2 — Quantitative Sensitivity in Layer 3, when needed ("Does an unverified or uncertain input actually affect a decision, and what should I verify next?"):**
  - Because `bikegeo-core` is pure, fast, and parametric, any future Layer-3 sensitivity check can perturb uncertain inputs across plausible bounds and re-run `place` / `fit` / `reach` without touching Layer 1 or Layer 2.

---

## 4. Proposed Goals and Non-Goals

### Goals

- **G1. Pure numeric geometry core:** `bikegeo-core` (Layers 1 and 2) knows nothing about provenance, citations, or `SourceId`. Constructing, comparing, or sweeping `Spec`s in Rust, tests, Python, or WASM uses plain unit types (`Mm`, `Deg`, `SagPct`).
- **G2. Complete auditability of physical leaf inputs:** Every physical part, chart, and workshop dimension stored in `v2/data/*.toml` is traceable in `bikegeo-data` to either (a) one or more cited source records (with an optional derivation note when computed offline from multiple readings), or (b) an explicitly flagged unverified estimate carrying a plain-English reason note.
- **G3. Clean separation of physical facts from scenario/policy settings:** Rider choices and analysis policies (spacer step size, max spacer policy, nominal dynamic rail pitch, nominal fork sag scenario) are modeled as explicit experiment or build settings, never conflated with unverified physical dimensions of parts.
- **G4. Low-ceremony, human-readable TOML:** Common single-source charts and parts declare their source once at the record level rather than repeating 65-character inline metadata tables on every line; field-level metadata appears only when a field overrides its parent source or flags an unverified assumption, keeping TOML readable for humans and external tools like [layer1_sketch_oracle.py](../v2/tools/layer1_sketch_oracle.py).
- **G5. (Deferred to Layer 3) Quantitative decision-sensitivity over categorical taint:** If and when fit/purchase sensitivity is needed in Layer 3, evaluate input uncertainties by perturbing Layer-1 numeric parameters through the pure solver rather than propagating categorical tags.

### Explicit Non-Goals

- **NG1. No inline provenance propagation or algebra:** Never combine, lattice-join, or map provenance enums across arithmetic or geometric transforms.
- **NG2. No categorical "taint" badges on placed points:** Do not badge world coordinates (`BRP`, `HandGrip`) as `"Assumed"` just because a build contains an assumed input.
- **NG3. No dead metadata fields without an active consumer:** Do not require per-field numeric tolerances in TOML until an active check or Layer-3 analysis consumes them.

---

## 5. Proposed Success Criteria

### Immediate Criteria (Job 1 — Core Cleanup & Data Auditability)

- **SC1. Zero provenance types in `bikegeo-core`:** `bikegeo-core` exports no `Provenance`, `SourceId`, or `Sourced<T>`. Two `Spec`s with identical dimensions are `==`, and a Layer-1 parameter sweep (`seat_tube_angle` `72.0°..75.0°`) constructs `FrameSpec`s directly from `Mm` and `Deg` with zero dummy wrappers.
- **SC2. Zero lossy or forced classifications on the five Charter 6J defects:** Every one of the five problem cases listed in [V2_CHARTER.md](V2_CHARTER.md) section 6J represents its real-world truth cleanly without losing sources or forcing a false `Measured`-vs-`Derived` / `Published`-vs-`Derived` choice:
  - `upper_stack_mm = 6.0` is recorded as an unverified estimate with a clear note rather than citing Wolf Tooth's lower-cup spec.
  - Fenrir rear-chip geometry cites both Otso's published chart endpoints and the rear-chip reconstruction without hiding published `72 mm` / `450 mm` figures.
  - SQlab 610 bench coordinates cite the owner bench record without false `Measured`-vs-`Derived` ambiguity.
  - Survey `sag_pct` and `dynamic_clamp_to_grip` compute pure numbers in `resolve_survey_session` from independently documented leaf survey/catalog inputs, with zero source-dropping `.map()` calls.
- **SC3. Schema enforcement against silent guesses:** `bikegeo-data` rejects at load time (a) any verified physical input whose cited source ID does not exist in `sources.toml`, and (b) any unverified (`assumed`) physical input that omits an explanatory `note`.
- **SC4. Build assumption audit:** For any candidate build, `bikegeo-data` can list every unverified physical assumption entering that build (part, field, value, and note) — excluding policy/scenario settings and unused catalog parts.
- **SC5. Existing v2 trust suite stays green:** All v1 oracle parity tests, property-based physical laws, brute-force reachability oracles, constraint-sketch and URDF oracles, and SVG visual snapshots continue to pass.

### Deferred Criteria (Job 2 — If/When Layer-3 Sensitivity Lands)

- **SC6. Perturbation catches real fragility and ignores benign assumptions:** Perturbing an equal front/rear `wheel_radius_mm` reports `0.0 mm` fit impact; perturbing `upper_stack_mm` within slack spacer travel reports no feasibility flip; perturbing `rail_clamp_length_mm` across a `±10 mm` rough-guess bracket flags `rail_clamp_length_mm` by name when it flips a boundary trial between `Reachable` and `RailLimit`.

---

## 6. Follow-Up Design Trade-Offs & Recommendations (Adopted Option 1A + Option 2B on 2026-12-08)

### Question 1: Scope of sensitivity checks in v2 right now

- **Option 1A — Do Job 1 now (strip `Sourced<T>` from `bikegeo-core`, move lean provenance to `bikegeo-data`) and defer Job 2 (sensitivity sweeps) to Layer 3:**
  - **Pros:** Directly serves the active [DESIGN.md](DESIGN.md) Goal (CAD parts + robotics kinematic tree) and unblocks Charter migration steps 4–7 (`tree`, `place(.., load)`, `fit`, part-sketch SVGs); avoids writing perturbation code against `bike.rs` right before `bike.rs` is retired; adds zero lock-in because pure numeric `Spec`s can be perturbed externally at any time.
  - **Cons:** Sensitivity remains a deferred Layer-3 capability rather than an active CLI command today.
- **Option 1B — Build both Job 1 and a Layer-3 perturbation/sensitivity runner now:**
  - **Pros:** Proves end-to-end automated detection of rough-guess fragility (SC6) immediately.
  - **Cons:** Scope drift while the purchase decision is on hiatus; displaces finishing the kinematic-tree migration; forces rework once Step 5 (`place(.., load)`) and Step 6 (`fit(tree, goals) -> FitOutcome`) replace `bike.rs`; risks prematurely inventing sensitivity output formats before Layer 3 (`coverage`, `dominance`, preferences) exists.
- **Recommendation — Option 1A:** Defer sensitivity analysis. Building it now would displace the kinematic-tree migration and require immediate rework after Step 6, while pure numeric `Spec`s in `bikegeo-core` already guarantee that Layer 3 can perturb any parameter later without touching core code.

### Question 2: Chart rounding vs. workshop measurement accuracy vs. unverified estimates

Physical reality separates input uncertainty into three incompatible phenomena:

- **Manufacturer chart rounding:** Decimal places on a web chart (`"68°"` vs. `"68.0°"`, or Surly printing `.0` on every integer cell) reflect typography, not CAD intent or welding tolerances. Designers normally choose exact round driving angles in CAD and round driven outputs. Decimal-place rounding budgets have a sound mathematical basis **only in chart-consistency checks at ingestion time** (such as [layer1_sketch_oracle.py](../v2/tools/layer1_sketch_oracle.py) catching typos like Turner's `670 mm` stack or wrong basis forks), not as physical manufacturing tolerances in `frames.toml`.
- **Workshop measurements:** Accuracy depends on the tool, geometry, and human span — calipers on a loose clamp (`~±0.3 mm`), soft-saddle BRP repeatability (`~±2.5–3 mm`), or a two-hand tape stretched past arm's reach across a `1161 mm` wheelbase (`~±1.5–3 mm`). In a multi-reading network (`geosolve`), those errors combine into correlated landmark `1σ` values (`sigma_mm` in [rider_fit.toml](../v2/data/rider_fit.toml)), which the SVG overlay already consumes directly.
- **Unverified estimates (`assumed`):** Placeholders like a `12 mm` typical EC44 cup, a `6 mm` search-summary upper cover, or a `40 mm` generic rail clamp are epistemic gaps ("not yet checked on the real part"), not random measurement noise.

Comparing how `bikegeo-data` should model this right now:

- **Option 2A — Unified per-field numeric bounds (`plus_minus` / `[min, max]`) across charts, measurements, and estimates:**
  - **Pros:** One uniform numeric interval shape if a generic sensitivity loop runs later.
  - **Cons:** High TOML ceremony; forces agents to invent tolerances where no engineering basis exists; conflates typography rounding, correlated `geosolve` `1σ`, and epistemic guesses; creates unread metadata while sensitivity is deferred.
- **Option 2B — Citations + explicit `assumed` flag with required `note` in `bikegeo-data`; no per-field numeric bounds in catalog TOML yet (keep `sigma_mm` on survey sessions and chart-rounding rules in the ingestion consistency oracle):**
  - **Pros:** Simplest mechanism; **zero invented numbers** and **zero dead fields** (every piece of uncertainty in the repo has a live consumer today: SVG consumes `sigma_mm`, the sketch oracle consumes chart rounding, and `bikegeo-data` enforces source citations and `assumed` notes); keeps 90% of TOML fields as plain numbers under a record-level `source`; non-breaking to add an optional `range` on `assumed` overrides later if Layer-3 sensitivity ever needs one.
  - **Cons:** Does not rank *how wide* an `assumed` placeholder's plausible bracket is in machine-readable numbers (only in its `note`) until Layer 3 adds bounds.
- **Option 2C — Add machine-readable `[min, max]` / `plus_minus` bounds on `assumed` placeholders only (omitting them on published charts and bench specs):**
  - **Pros:** Respects the metrological split (no fake chart tolerances) while distinguishing tight assumptions (`6 ± 1.5 mm` upper stack) from wide guesses (`30 ± 10 mm` clamp).
  - **Cons:** Until Layer-3 sensitivity is built, nothing in Rust computes with those bounds, violating NG3 (avoiding unread metadata that agents must populate by guesswork).
- **Recommendation — Option 2B now (leaving Option 2C as the exact hook if Layer-3 sensitivity is ever built):** Keep catalog TOML to plain nominal numbers with record-level `source` citations and explicit `assumed` + `note` overrides, keep `sigma_mm` at the survey-session level, and keep chart-rounding budgets inside the ingestion consistency oracle. That avoids repeating `Sourced<T>`'s mistake of forcing agents to populate metadata fields that have no runtime consumer.
