# Comparative assessment of the three v2.0 post-mortems

Inputs are the three files added in commit `af1014b` ("Add post-mortem architecture reviews for v2.0"):

- **A:** `POST_MORTEM_ANTIGRAVITY.md` (249 lines)
- **B:** `POST_MORTEM_CHATGPT.md` (57 lines)
- **C:** `POST_MORTEM_CLAUDE.md` (224 lines)

B and C each say they reviewed the repository at `522fd15`. A cites `522fd15` and `bba3adc` but does not name a cutoff. Each report is cited below as letter plus line number (for example A:62).

Sections 1 to 4 describe only what the reports say. Section 5 lists the checks needed to confirm or reject each claim. A few cheap checks were run at `522fd15` while writing this assessment. Their results are marked **[Pre-check]** and are kept apart from the report analysis so that the reports themselves are not mixed up with the repository.

Epistemic tiers used throughout:

- **Verified Evidence:** the report cites a concrete artifact such as a hash, path, line, count or test.
- **Unverified Assertion:** the report states something as fact with no artifact cited.
- **Conjecture:** a hypothesis about a cause, intent, a counterfactual or an expected benefit.

---

## 1. High-confidence consensus

Every point here appears in all three reports. Differences in wording or detail are noted.

### 1.1 Outcome of the original goal (observed fact)

- **The project's answer was "defer the custom frame because the fit has not settled."**
  - A:5 says "Matt's fit has not settled yet". B:3 says "his preferred riding position was still moving". C:7 says "my fit has not settled, so I can't justify a frame built to a moving target".
  - All three cite `docs/FRAME_DECISION.md`. C names section 7 and B names questions 6 and 7.
  - Tier: **Verified Evidence** (a document is cited for each).
  - Framing difference: A and B treat this as a success of the software. C says the answer was "already in RIDER_FIT.md's riding-history section" and that the software "didn't find it early" (C:7). See 2.4.
- **The amount at stake was about $5,500, and deferring avoided spending it** (A:5 and C:7). B does not mention the amount. Tier: **Unverified Assertion.** No report cites where $5,500 is recorded.

### 1.2 What worked in the core (observed fact, with some interpretation)

- **Points are kept separate from vectors, and values carry coordinate-system tags in `internal/pose`.**
  - Sources: A:24, B:9 and B:53, C:28.
  - Tier: **Verified Evidence** (path cited).
  - All three praise the design, and all three note that the tags are checked at run time, not at compile time (A:162, B:53, C:185).
- **Static and dynamic load states are modeled correctly.**
  - Sources: A:10 and A:24, B:9 and B:27, C:29.
  - Tier: **Verified Evidence.**
  - A adds rigid rail and bar locking (`assembly.Build.Place`) and T5 coupling (`CoupledHandGrip`). C adds the `Frameset → SeatedFrameset → Build` chain. B only says the core "distinguished points from displacements" and placed parts through transforms.
- **`frame_decision_test.go` keeps the FRAME_DECISION answers from going stale.**
  - Sources: A:25, B:19, C:31 and C:223.
  - Tier: **Verified Evidence** (path cited).
  - A alone gives examples of answers that broke tests and were then corrected (`4b634d0`, `c439468`).
- **The fit audit's evidence discipline is worth keeping.**
  - A:64 and C:65 both name the five labels (Proved, Tested, Observed, Measured, Assumed).
  - B:25 describes the same idea as three questions (physical agreement, mathematical consequence, implementation). C:65 also uses the three-way split.
  - Tier: **Verified Evidence** (`docs/fit-audit/` cited).

### 1.3 Primary failure mode: single-target weighted ranking (observed fact and cause)

- **Stage 5 found the weighted single-target ranking was not decision-grade, and that finding moved the project to coverage and dominance.**
  - Sources: A:11, A:29 and A:65; B:11 and B:25; C:36 and C:66.
  - A and C say the leader changes inside 1σ on four of five posts. B says only "a small shift in target could change the leader".
  - Tier: the Stage 5 finding is **Verified Evidence** (`docs/fit-audit/05-build-fitting-and-ranking.md` is cited). The claim that it caused the change in direction is a shared **inference**. It is plausible but not tied to a specific commit.
- **Coverage arrived as a second engine beside scoring, and scoring was never retired.**
  - A:13 and A:29 describe "two competing mental models". C:36 says coverage arrived "as a second ranking engine next to the first" and the weighted score is "still in the code". B:11 says the score "still returned a precise order".
  - Tier: **Unverified Assertion** in B and C. In A it is partly backed by line counts.

### 1.4 The URL query as the analysis API (observed fact)

- **`cmd/narrowing` builds URL strings and parses them back inside Go, which shows the API layer is missing.**
  - Sources: A:51–52 (cites `cmd/narrowing/main.go#L55-L63`, `url.QueryEscape` and `query.ParseCoverage`), B:19, C:39 and C:61.
  - Tier: **Verified Evidence.**
  - All three agree on the substance. B is the mildest: "keep the named experiment" and make the rule "readable in one place". A and C call it a textbook or notebook-cell symptom.
- **`1c82f62` moved a slow test (about 33 s) into `cmd/narrowing`.**
  - Sources: A:51 and A:34, B:19, C:20.
  - Tier: **Verified Evidence.**

### 1.5 Stage 6 of the audit never ran (observed fact)

- Sources: A:71, B:27, C:69.
- All three conclude that the presentation layer (CLI, HTML, diagrams, labels) is the least audited part.
- Tier: **Unverified Assertion.** None cites the audit README line that records the deferral. B links `docs/fit-audit/README.md` in general.

### 1.6 RIDER_FIT.md (observed fact and interpretation)

- **It worked as a record of confirmed facts that stops agents re-asking.**
  - Sources: A:79, B:31, C:74–76.
  - Shared examples: the unsagged or uncompressed post during the idmatch transfer (B:31, C:76, A:79) and the 80 mm grip convention (B:31, A:79).
- **It works poorly as a target-selection interface or fit model.**
  - Sources: A:80–85, B:33, C:78–81.
  - All three say it mixes kinds of content and that figures are duplicated in `internal/measurements/fenrir.go` and `idmatch.go`. A and C name those files. B names `internal/measurements/fenrir.go`.
- Tier: the duplication is **Verified Evidence** (paths cited). "Agents kept re-asking" is an **Unverified Assertion**, although C:75 points at the text "Don't ask it again".

### 1.7 Recommendations shared by all three (action items)

- **Express the saddle as BRP height plus an effective seat angle in the chart convention.** Sources: A:101, B:41, C:89–97. Measured values stay Cartesian (A:103, B:41, C:99).
- **Express the hands relative to BRP as distance and angle.** Sources: A:102, B:41, C:98.
- **Make visualization a first-class output rendered from the same result as the CLI.** Sources: A:117–123, B:51, C:113–121. Each proposes overlaying builds at a common BB with reach regions and fit landmarks.
- **Treat Rust as a candidate for compile-time coordinate systems, units and sum types, and avoid type-level cleverness.**
  - Sources: A:170–182, B:53, C:192–203.
  - Each report is conditional in its own way. A favors Rust, with caveats. B says "evaluate on reviewability" and test it first. C recommends a Rust core but says staying in Go is defensible only if the representation changes too (C:205).
- **Use the existing tests and audit as the oracle for any port.** Sources: A:183, B:27 and B:55, C:206 and C:224.
- **Keep geosolve's approach of declarative observations with σ.** Sources: A:205 (keeps the workflow but would reimplement it), B:18, C:54 and C:221.

---

## 2. Direct disagreements and contradictions

### 2.1 The effective seat angle of the reference BRP

- **Contention:** what heading and angle describe the target.
- **A:97 and A:101:** heading 106.67°, which A converts to 73.33° at 754.1 mm. A calls this the representation of the target in general.
- **B:41:** "The balanced trial's 106.67° … 73.33° equivalent seat angle at 754.1 mm". Cites `docs/FRAME_DECISION.md` and `internal/bounds/brp_polar.go`.
- **C:91:** "The current target heading of 106.37° … 73.63°". No artifact cited.
- **Classification:** most likely the reports inspected **different referents**, not a factual contradiction.
- **[Pre-check]**
  - `docs/FRAME_DECISION.md:24` and `internal/query/frame_decision_test.go:136-145` give 106.37° for question 1's trial target (1 cm behind the stock post's rearmost position) and 106.67° for the measured BRP.
  - `FRAME_DECISION.md` section 5 makes the 460 mm test the anchor and "the measured BRP".
  - So A and B describe the measured/460 mm BRP, and C describes question 1's target. C's word "current" is imprecise.
- **Synthesis action:** name which BRP each angle refers to. The 0.30° gap is about 4 mm.

### 2.2 Whether the Seven Rev 2 adds anything

- **A:5:** the Rev 2 as drawn "adds zero unique reachable fits over a Surly Krampus XL at the 460 mm balanced fit".
- **B:3:** "The Seven Rev 2 as drawn could itself run short of saddle travel", and whether custom geometry helps "depended on which handling he wanted with which fork". B:11 says custom geometry sometimes added no position.
- **C:** does not assess the Rev 2.
- **Classification:** **difference in emphasis**, not a contradiction. Both statements can hold. A's framing implies the custom frame is useless. B's leaves room for one combination (archetype B handling with the 110 mm SID).
- **[Pre-check]** `FRAME_DECISION.md:283`, `:291` and `:294` support all three statements:
  - 0 unique fits against the Krampus XL with `sid_d1_100_sag15`.
  - About 2.0 mm short of 460 mm with that fork.
  - "The clearest case for a custom Seven" is archetype B with the 110 mm SID.
  - A's summary leaves out the qualifier in line 294.

### 2.3 Whether hand-writing the survey solver was worth it

- **A:69 and A:205:** over-investment. A says about 5,600 lines of hand-written linear algebra could have been a 150–250 line SciPy `least_squares` script.
- **B:18:** "geosolve earns its separate existence". B calls it the best precedent for a DSL.
- **C:54:** "the strongest piece of engineering in the project". C's complaints are about the hard-coded survey (730 lines in `fenrir/fenrir.go`), the separate 3D world joined by `reconcile.go`, and output that goes into prose, not about the solver itself.
- **Classification:** **difference in interpretation.** A's SciPy figure is **Conjecture**: it is a counterfactual size estimate with no prototype.
- **Artifacts to resolve:**
  - Line counts for `internal/survey` (A says 5,617) and `internal/survey/fenrir/fenrir.go` (C says 730).
  - Which features (data snooping, `--suggest-next`, observability checks) were used in the Fenrir audit history (`git log -- internal/survey cmd/geosolve docs/fit-audit/fenrir-measurements.md`).
  - Whether SciPy would have broken the zero-dependency rule (`AGENTS.md`). That rule is a project constraint, not something the counterfactual can ignore.

### 2.4 Whether the software found the answer or confirmed it

- **C:7 and C:123:** the evidence "was already in RIDER_FIT.md's riding-history section by 2026-11-28". C says the software "confirmed that answer precisely" but "didn't find it early", and that a position-history plot "would likely have shown 'fit not settled' in week one".
- **A:5 and A:62:** credits the physical validation with ruling out model error, so the unsettled fit is shown to be the real bottleneck.
- **B:3:** credits bikegeo with the finding.
- **Classification:** a difference in interpretation, with a **checkable factual part** (the date).
- **[Pre-check]**
  - `docs/RIDER_FIT.md:83` records "changed his fit himself since the idmatch session (confirmed 2026-11-28)", and line 82 records the stem change from 80 to 110 mm.
  - The "setback estimate" about 10 mm beyond any ridden position is dated **2026-12-03** (`RIDER_FIT.md:86`), not 11-28.
  - C's "by 2026-11-28" is therefore only partly supported.
  - "Week one" is **Conjecture.**
- **Artifact to resolve:** `git log -S "Setback estimate" --format='%h %ad' -- docs/RIDER_FIT.md` and `git log -S "80 mm to 110 mm" -- docs/RIDER_FIT.md`.

### 2.5 How much documentation and process the project should have

- **A:238–241:** collapse governance to code, tests and snapshots, data files, and a 1–2 page DESIGN plus AGENTS. A would drop the "multi-stage audit binders or `Q#` ledgers".
- **C:213:** "Keep the workflow, but run exploratory spikes outside it". C:217 keeps the evidence vocabulary and the three-way premise split.
- **B:27:** "In v2 I would keep the derivations and independent measurements". B says nothing about process volume.
- **Classification:** **difference in interpretation.** A's position conflicts directly with B and C on keeping the audit documents.
- **Artifact:** none settles this. It is a value judgment for Matt.

### 2.6 How to express questions

- **A:137–153:** warns against a custom DSL and proposes TOML/YAML data plus a five-verb core exposed through PyO3 or DuckDB.
- **B:43:** "Start with ordinary typed library calls and named, inspectable values". B would adopt external syntax only after the operations prove useful. B's sketch is deliberately prose (B:45–47).
- **C:131–168:** two lingua francas: a typed mechanism graph with set algebra, and SQL or dataframes. C gives an illustrative SQL query (C:153–161) and suggests CUE, TOML or YAML.
- **Classification:** **difference in interpretation and sequencing.** B is the most incremental, and A and C both reach for an external layer from the start.
- **Artifact:** no repository artifact resolves this. B:55 proposes an experiment that would.

### 2.7 Exact geometry versus sampling for coverage

- **A:133 and A:194:** the brute-force 4D grid (287,091 fits × 49 scenarios, about 14 million evaluations) should become exact polygon and arc geometry, which A says would be "orders of magnitude faster".
- **B:49:** "The engine can retain its optimized coverage computation".
- **C:135–144:** reach regions as sets, with coverage defined as a measure. C takes no position on sampling.
- **Classification:** **difference in interpretation.** A's speed-up is **Conjecture.**
- **Artifacts to resolve:**
  - `internal/compare/coverage.go` and `brp_reach.go`: whether reach is already computed in closed form. C:144 names `brp_reach.go`, and DESIGN.md:52 mentions "precomputed frameset reach".
  - A profile of `go run ./cmd/narrowing` to see where the 33 s goes.

### 2.8 Smaller factual differences

- **Date of the web-to-CLI change.**
  - C:15 says the web app was "replaced by a zero-dependency CLI" on 2026-10-16.
  - A:9 describes the zero-JS SSR web app as Phase 1 and says it is still live.
  - Both can be true: `bikegeo serve` exists today, so the web app may have returned later.
  - **Artifact:** `git log --format='%h %ad %s' --date=short --since=2026-10-15 --until=2026-10-23` and `git log --diff-filter=A -- internal/web | tail`.
- **Number of commits to RIDER_FIT.md.**
  - A:77 says 19.
  - **[Pre-check]** `git log --oneline 522fd15 -- docs/RIDER_FIT.md | wc -l` gives 20. This is a minor counting difference.
- **Description of `c439468`.**
  - A:25 calls it "fixing the Fenrir fork audit".
  - **[Pre-check]** The commit subject is "Correct the Fenrir saddle fit audit for the 521 mm fork". A's wording is loose.
- **Size of the docs.**
  - C:3 says about 2,400 lines under `docs/`, excluding catalog source records.
  - A counts no docs. A:70 calls the docs "a dense corpus".
  - **Artifact:** `git ls-files 'docs/*' | xargs cat | wc -l`.
- **How Slice 31b ended.**
  - A:113 says it was "abandoned because wiring it into the SSR templates cost more effort than emitting CLI JSON".
  - C:109 says it was "parked".
  - **[Pre-check]** `docs/DESIGN.md:53` says coverage "replaces Slice 31b's `/compare` wiring", and `:74` parks the rest. Neither line gives A's stated reason, so A's reason is **Conjecture**.

---

## 3. Partial overlap and unique contributions

### 3.1 Majority agreement (two of three)

- **A and C: the web UI and visualization were the wrong investment, and the no-JS rule limited them.**
  - Sources: A:110–113, C:105–111.
  - Both cite the DESIGN.md scope line "No side-by-side build view".
  - B:51 only notes that the side-by-side view and saddle maps were deferred, and does not blame the no-JS rule.
  - Tier: **Verified Evidence** for the scope line. "Failed to give Matt visual intuition" is an **Unverified Assertion.**
- **A and C: the URL query is a god object, and its key roles are SQL clauses by convention.**
  - Sources: A:131 (25 keys on `/bike`, 16 on coverage, six clause roles), C:49 (help text of about 80 lines, the AGENTS.md comparison to SQL).
  - B:17 says "sharing the query vocabulary did not establish that all those results answer the same question", which is a softer form.
- **A and C: geosolve feeds the rest of the system by hand transcription into `internal/measurements/fenrir.go` and prose.**
  - Sources: A:49 (cites `fenrirStaticBrpXMm = -221.39`), C:55.
  - B does not raise this.
  - Tier: **Verified Evidence** in A.
- **A and C: the 3D survey and 2D pose worlds are parallel.**
  - Sources: A:49 (`internal/survey/space3d.go`), C:55 (`reconcile.go`).
  - B:18 frames the separation positively: "the planar placement engine can then be checked against the survey".
- **A and C: catalog, parts and rider data should move out of Go literals into schema-checked TOML/YAML (C also suggests CUE).**
  - Sources: A:139–142 and A:196–198, C:163–168.
  - B does not propose this and favors typed library calls first.
- **A and C: prose rules in AGENTS.md stand in for things the language cannot enforce.**
  - Sources: A:165 and A:225–227, C:187–188.
  - Both cite the "status names its case" convention for readouts.
  - C quotes several AGENTS.md rules: no struct literals, `Unsafe…` doc comments, errors versus panics.
- **A and C: the phantom-generics history and runtime checks.**
  - C:185 cites `1c6f0bb`, which replaced phantom generics with runtime FrameID checks.
  - A:162 and A:170 describe runtime `uint16` IDs, `SystemMint` and `sync.RWMutex`, but not the commit.
  - **[Pre-check]** `1c6f0bb` is dated 2026-11-26 with that subject.
- **A and C: Rust gives WASM for in-browser views and PyO3 for a Python analysis layer.** Sources: A:177, C:194–195. B does not mention either.
- **B and C: a coverage row and its reconstructed bike are not cross-checked, and that check is deferred.**
  - Sources: B:17 ("Even the cross-check between a coverage row and its reconstructed bike remains deferred"), C:49 ("`bike` and `coverage` can disagree … coverage target-fit check sits in Deferred Follow-Ups").
  - A does not mention it.
  - Tier: **Verified Evidence** (DESIGN.md is cited as the location). Worth confirming the exact line.
- **B and C: coverage counts are not probabilities, and grid precision is not decision value.**
  - B:11 says the grid "measures coverage of a specified neighborhood. Its counts do not estimate the probability that Matt will like a bike".
  - C:37 says the error budget is dominated by the rider and nothing in the architecture says so.
  - A touches this only through the ±2.5 mm saddle-locating floor (A:69).
- **A and B: separate the measurement uncertainty of the reference from the range being explored.** Sources: A:103, B:41 ("two independent choices") and B:51. C:99 proposes a Jacobian to carry uncertainty into fit coordinates, which is related but more mechanical.

### 3.2 Unique points (one of three)

#### A (Antigravity)

- **Artifact-backed:**
  - The layering DAG with levels 0–8 is enforced by `internal/layering/layering_test.go` and is called the strongest architectural choice (A:23). The others do not mention it.
  - Per-question detail on how each FRAME_DECISION question needed custom Go (A:31–34):
    - Question 1 bisects insertion with `lo, hi := 100.0, 260.0`, cancels `chartError`, and inverts rail pitch with `newFenrirRear` because `/bike` takes only dynamic rail pitch.
  - Fenrir validation numbers (A:62):
    - BRP predicted within about 2.3 mm, HandGrip within about 1.2 mm.
    - The installed SID measures 514.5 mm against RockShox's published 521 mm.
  - Pre-audit bugs (A:63):
    - Fabricated placeholder clamp widths, including an unsourced 30 mm clamp labeled "measured".
    - An FMA floating-point mismatch between the pruning score and the stored score in `FitFrontBuilds`. B:25 mentions "a pruning-score discrepancy" without the FMA detail.
  - Line counts by package (A:35 and A:43–50):
    - Web: 8,196 lines of Go plus 2,569 of HTML.
    - Query: 4,544. Survey: 5,617. Scoring: 3,012. Compare: 4,874.
    - Narrowing has 373 lines and no tests.
  - A cites `FitToBRP` at `internal/assembly/bike.go:126` and `BikeResult` at `internal/query/bike.go:116-128` (five nullable pointer fields) as evidence that Go signatures hide invariants (A:161–165).
  - Ride trials pasted as raw text inside FRAME_DECISION section 5 at lines 171–195 (A:83).
- **Conjecture or design proposals:**
  - Three standard plots: fit-envelope overlay, fork A2C/sag sensitivity, and handling delta scatter. A claims the sensitivity plot "completely replaces Questions 2, 3, and 4" (A:117–120).
  - v2 at "under one-third the size of v1" (A:189).
  - Moving HandGrip relative to BRP in the type so coupling holds by construction (A:102).
  - Property-based tests and brute-force oracles in place of multi-model prose review (A:231–234).
  - Multi-model review kept for physical premises only (A:235–237).
  - The "trust-deficit loop" explanation of the process overhead (A:213–219). This is a causal hypothesis.

#### B (ChatGPT)

- **Artifact-backed:**
  - The narrowing result: requiring both the 455 and 460 mm landmarks leaves **54 builds across six frames** of 1,008 (B:13).
    - **[Pre-check]** `FRAME_DECISION.md:269-271` confirms this.
  - The largest static Fenrir comparison gap was **1.23 standard deviations**, with shared readings across comparisons (B:25).
  - Dynamic ShockStop motion depends on an assumption (B:27). A:69 states a related figure for the unmeasured seated sag step.
  - "Moving the saddle back made Matt feel better supported, which made a longer stem comfortable" is the observation behind coupled hand targets (B:31). C:79 points at the same section without drawing out the causal link.
  - Separating changes to the candidates from anchors added only for comparison (B:49) is an existing distinction in DESIGN.md that B says to keep.
- **Conjecture or design proposals:**
  - Hold one audited example constant through every new presentation as it is built (B:27).
  - A changed physical prediction needs a measurement, published dimension or invariant that accounts for it. Parity with Go is not enough (B:27).
  - Give each observation or ride a stable reference, and make the choice of reference ride explicit and reversible (B:35).
  - Make the author state which relationship stays fixed (fixed hands or coupled hands) as part of the experiment (B:39 and B:53).
  - A passing result should yield its settings, and a miss should name the failing constraint (B:49).
  - The proposed experiment (B:55): build the same two-landmark question as a typed Go client first, then in Rust. Judge success by whether Matt can predict the effect of a change by reading the diff. This is the only falsifiable test of the language choice in any of the three reports.

#### C (Claude)

- **Artifact-backed:**
  - The timeline (C:14–20), including:
    - TypeScript scaffold converted to Go, templ and HTMX on 10-09.
    - The reboot from 11-18 to 11-22, designed through `docs/reboot` and `docs/chat`.
    - 185 commits on 12-03.
  - **[Pre-check]**
    - 1,048 commits.
    - The first commits on 2026-10-09 match C's description.
    - 185 commits on 2026-12-03.
    - `5ba5098` (BRPPolar) and `74f1812` (angle conventions) are both dated 12-05, matching C:87.
  - Precision mismatch (C:37): survey constraints default to σ = 0.05 mm, while BRP.x has σ ≈ 3 mm and the preference moved 5–15 mm.
    - **[Pre-check]** `internal/survey/survey.go:16` has `DefaultConstraintSigmaMm = 0.05`.
    - The "5–15 mm" preference drift is an **Unverified Assertion.**
  - Coverage's uncertainty scenarios are still "exact X/Y shifts of the target's uncertainty box" (C:87). A:96 agrees. **[Pre-check]** `docs/DESIGN.md:52` has this wording.
  - About 80 plan/review/accept slice commits, and coverage took slices 35a to 35i (C:10 and C:213). **[Pre-check]** A grep of commit subjects finds 81.
  - The reboot rejected a generic graph ("A generic graph of untyped nodes would lose the same per-stage checks"), and C answers that objection with a typed graph (C:134).
  - About 150 `HM` references in the 730-line Fenrir survey, selected by a `switch` on target names (C:55). **[Pre-check]** 153 matches.
  - A worked rule of thumb: 1° of effective seat angle is about 13 mm at a 754 mm BRP height (C:93). FRAME_DECISION.md:26 uses the same figure.
- **Unverified assertions:**
  - The rider's uncertainty box is one that "no key changes" (C:38).
    - **[Pre-check]** The literal phrase was not found. `AGENTS.md:76` says "no key selects them" about rows, which is a different claim.
    - Treat this as **unverified paraphrase** until the source is located.
- **Conjecture or design proposals:**
  - Model the bike as a typed planar mechanism, with every question reduced to set algebra (C:131–144).
  - A cheap spike first: a spreadsheet plus a plot of position history (C:210).
  - Decide what objective the decision needs before auditing the solver (C:67 and C:211).
  - A visible rider error budget on every result (C:212).
  - Process grew with rigor rather than with risk (C:213).
  - Restarting without changing the problem representation reproduces the old shape (C:22). This is a causal reading of the reboot.
  - F# and Julia were considered and rejected (C:205).

---

## 4. Scope, emphasis and blind spots

### 4.1 How each report spreads its attention

- **A (Antigravity):** the widest and most quantitative, with heavy emphasis on code size and systemic design.
  - It spends about a third of its length on the v2 blueprint and Rust.
  - It is the only report with a full section on **process and tooling for agents** (section 7). It has the strongest prescriptions there: retire the audit binders and the Q-ledgers.
  - Tone is the most certain ("completely replaces", "literally cannot commit"). This raises the share of its claims that are conjecture stated as fact.
- **B (ChatGPT):** the shortest and the most careful about epistemics.
  - It focuses on the decision semantics: what a result means, fixed versus coupled hands, and measurement versus exploration.
  - It makes few quantitative claims, and those it makes are tied to documents.
  - It weights recommendations toward a single falsifiable experiment rather than a full design.
  - It has almost nothing on process, testing tools, or code size.
- **C (Claude):** a balance of history and timeline with systemic design.
  - It is the only report with a dated timeline and commit-level evidence for when ideas arrived.
  - It is the most critical of the project's sequencing ("built machinery for two months, and the decisive fact was in its own narrative notes").
  - It proposes the most comprehensive alternative abstraction: mechanism plus set algebra plus SQL.
  - It treats process briefly and moderately.

### 4.2 Dimensions all three treat lightly or leave out

- **A quantified timeline of the decision.**
  - Only C dates events, and no report measures time spent per phase or how long the purchase question stayed open.
  - Which work was on the critical path to "fit not settled" is asserted (C), not measured.
- **Cost and effort.**
  - None quantifies agent sessions, review hours, or Matt's time.
  - "Asking a new question cost too much" (C:10) and "slowed iteration" (A:70) have no measure behind them.
- **Defect history.**
  - A lists bug classes the audit caught (A:63), but no report counts or dates defects found after release, or ties regressions to commits.
  - There is no account of bugs that reached FRAME_DECISION answers and were corrected afterwards, beyond A's two examples.
- **Test-suite health.**
  - All three treat the suite as an oracle for a port.
  - None reports its run time (apart from the 33 s case that was removed), flaky tests, coverage gaps, or how many tests pin catalog counts rather than behavior.
- **Catalog accuracy.** Only C:30 credits `ChartPrecision` and the source records. No report checks how many catalog frames were verified against a real bike (only the Fenrir was) or how chart errors spread to the Rev 2 or Krampus conclusions.
- **The reboot of 11-18 to 11-22.** Only C mentions it, and only C draws a lesson from it. A and B treat the architecture as one continuous v1.
- **Risks of the v2 proposals themselves.**
  - C:197–203 and A:179–183 list Rust costs.
  - None estimates the cost of porting `internal/survey`, the catalog, or the web UI.
  - None asks whether an Engineering Goal on hiatus justifies a language change.
- **What Matt said about the four observations.**
  - A and C answer "Matt's four observations" (A:89, C:83). B addresses them implicitly.
  - None quotes the observations verbatim, so readers cannot check whether each report answered the question Matt asked. The observations are not in the commit; they appear to be in the prompt the reports received.

---

## 5. Reality-check and verification matrix for synthesis

### 5.1 Instructions for the synthesis agent

- Run every check below against `522fd15`, the tree the reports reviewed. Do not use HEAD unless a claim is about current state.
- A claim enters the final post-mortem as fact only if a check confirms it. Cite the artifact (path:line, hash or command output) next to it.
- A claim that cannot be confirmed either goes under a heading such as "Unverified (stated by X)" or is dropped. Never merge it into the prose silently.
- Label all counterfactuals and projected benefits as **Conjecture** with their source report. This includes "would have shown it in week one", "a 150–250 line script", "under one-third the size", "orders of magnitude faster" and "completely replaces questions 2–4".
- Where reports differ in interpretation (section 2.3, 2.5 and 2.6), present the positions and the evidence for each. Do not pick a winner unless an artifact settles it. Leave value judgments to Matt.
- **[Pre-check]** results below came from one pass and should be rerun, not trusted as final.
- Follow the repo's doc conventions: no Markdown tables, and state provenance once.

### 5.2 Checklist

#### Timeline and counts

- [ ] **1,048 commits from 2026-10-09 to 2026-12-06** (A:5, C:3).
  - Check: `git rev-list --count 522fd15` and `git log --reverse --format=%ad --date=short 522fd15 | head -1`.
  - **[Pre-check]** 1,048. The first commit is 2026-10-09.
- [ ] **185 commits on 2026-12-03** (C:19).
  - Check: `git log --format=%ad --date=short 522fd15 | grep -c 2026-12-03`.
  - **[Pre-check]** 185.
- [ ] **TypeScript to Go/templ/HTMX on 10-09; web replaced by CLI on 10-16** (C:14–15).
  - Check: `git log --format='%h %ad %s' --date=short --since=2026-10-09 --until=2026-10-23 522fd15`.
  - **[Pre-check]** The 10-09 conversion is confirmed (`66253a4`). The 10-16 claim is not yet checked.
- [ ] **The reboot ran 11-18 to 11-22, designed by ChatGPT, Gemini and Codex through `docs/reboot` and `docs/chat`, with rulings from Q65 onward** (C:17).
  - Check: `git log --format='%h %ad %s' --date=short --since=2026-11-17 --until=2026-11-23 522fd15` and `ls docs/reboot docs/chat`.
- [ ] **`5ba5098` (BRPPolar) and `74f1812` (angle rule) on 12-05; `1c6f0bb` (phantom generics removed) on 11-26; `1c82f62` (narrowing)** (C:87, C:185, A:51).
  - Check: `git log -1 --format='%h %ad %s' <hash>`.
  - **[Pre-check]** All four match.
- [ ] **About 80 plan/review/accept slice commits; coverage was slices 35a–35i** (C:10, C:213).
  - Check: `git log --format=%s 522fd15 | grep -ciE '^(plan|review|accept).*slice'` and `git log --format=%s 522fd15 | grep -E 'slice 35[a-i]'`.
  - **[Pre-check]** 81.
- [ ] **RIDER_FIT.md has 19 commits** (A:77).
  - Check: `git log --oneline 522fd15 -- docs/RIDER_FIT.md | wc -l`.
  - **[Pre-check]** 20.

#### Code size (A's quantitative argument)

- [ ] **22,546 lines of non-test Go, 24,989 lines of test Go, 2,569 lines of templates** (A:35, C:3).
  - Check: `git ls-files '*.go' | grep -v _test.go | xargs cat | wc -l`, the same with `_test.go`, and the non-Go files under `internal/web`.
  - **[Pre-check]** All three match.
- [ ] **Per-package figures: web 8,196; query 4,544; survey 5,617; scoring 3,012; compare 4,874** (A:29, A:35, A:110, A:131).
  - **[Pre-check]** These match only if test files are included. Non-test figures: scoring is 731 and query is 1,874.
  - A's "internal/scoring (3,012 lines) implements…" and "internal/query grew to 4,544 lines parsing…" therefore overstate production size. The synthesis must state that these counts include tests.
- [ ] **narrowing 373 lines and no tests; diagram.go 1,105; fenrir.go 730 with about 150 HM references** (A:50, A:112, C:55).
  - **[Pre-check]** 373, 1,105, 730 and 153. No `_test.go` was found in `cmd/narrowing`; rerun to confirm.
- [ ] **cmd/bikegeo is 404 production / 1,559 test lines; geosolve 4,849 / 1,057** (A:43, A:47).
  - Check: `wc -l` over those directories, split by `_test.go`. State which directories each figure includes.

#### Decision content (FRAME_DECISION.md)

- [ ] **Rev 2: 0 unique fits against the Krampus XL at 460 mm; about 2 mm short with the SID 100; archetype B with the 110 mm SID is the case for a custom frame** (A:5, B:3).
  - Check: `docs/FRAME_DECISION.md:283`, `:291` and `:294`, and whether a test asserts the zero.
  - **[Pre-check]** All three lines exist. Section 6 says it has no committed test (line 298).
  - The synthesis should note that the zero-unique result comes from `cmd/narrowing` output, not a test.
- [ ] **54 builds across six frames of 1,008** (B:13).
  - Check: `FRAME_DECISION.md:269-271`.
  - **[Pre-check]** Confirmed.
- [ ] **287,091 sampled fits, 49 scenarios, about 33 s** (A:34, A:133).
  - Check: `FRAME_DECISION.md:277`, `:298` and `:308`, and `time go run ./cmd/narrowing`.
  - **[Pre-check]** The document figures are confirmed. The time has not been rerun.
- [ ] **Heading and seat angle of the target: 106.67° → 73.33° (A, B) versus 106.37° → 73.63° (C)** (section 2.1).
  - Check: `FRAME_DECISION.md:24` and section 5's anchor list, and `internal/query/frame_decision_test.go:136-145`.
  - **[Pre-check]** 106.37° is question 1's target and 106.67° is the measured/460 mm BRP. The synthesis must name the referent.
- [ ] **Ride trials pasted as raw text in FRAME_DECISION section 5 at lines 171–195** (A:83).
  - Check: `sed -n 158,200p docs/FRAME_DECISION.md`.
- [ ] **Each question needed custom Go; question 1 bisects insertion with `lo, hi := 100.0, 260.0`, uses `chartError` and `newFenrirRear`** (A:31–34).
  - Check: `grep -n 'lo, hi\|chartError\|newFenrirRear' internal/query/frame_decision_test.go`.

#### Audit and physical validation

- [ ] **Stage 5: the leader changes inside 1σ on four of five posts, and leaders differ by under half a point** (A:29, C:36).
  - Check: `docs/fit-audit/05-build-fitting-and-ranking.md`, using the exact sentence and table.
- [ ] **FMA mismatch between pruning and stored score in `FitFrontBuilds`** (A:63; B:25 says "pruning-score discrepancy").
  - Check: `grep -n -i 'fma\|pruning' docs/fit-audit/05-*.md` and `git log -S FitFrontBuilds --oneline`.
- [ ] **Fenrir validation: BRP within about 2.3 mm, HandGrip within about 1.2 mm, SID measures 514.5 mm against the published 521 mm** (A:62). **Largest gap 1.23σ** (B:25).
  - Check: `docs/fit-audit/02-forward-placement.md`, `docs/fit-audit/fenrir-measurements.md`, `grep -rn '514.5\|1.23' docs/fit-audit`.
  - Make sure the "~2.3 mm" and "1.23σ" figures describe the same comparison before treating them as agreeing.
- [ ] **An unsourced 30 mm clamp labeled "measured"** (A:63).
  - Check: `git log -S '30' --oneline -- internal/catalog` is too broad. Search the audit stage documents for "30 mm" and "placeholder".
- [ ] **Stage 6 deferred** (all three).
  - Check: `docs/fit-audit/README.md`, using the status line.
- [ ] **Rulings Q159–Q172; "over 170 numbered rulings"** (A:70, C:68).
  - Check: `grep -rhoE '\bQ[0-9]{1,3}\b' docs | sort -u | wc -l` and the location of the ledger.
  - "Over 170" is an **Unverified Assertion** until counted.
- [ ] **Survey constraint σ defaults to 0.05 mm; BRP σ.x is 2.96 mm** (C:37, A:69).
  - Check: `internal/survey/survey.go:16`, `grep -n fenrirBrpSigmaXMm internal/measurements/fenrir.go`.
  - **[Pre-check]** 0.05 is confirmed. 2.96 appears in `FRAME_DECISION.md:20`.
- [ ] **Unmeasured ShockStop seated sag step of 4.3 mm down and 5.5 mm back** (A:69).
  - Check: `grep -rn '4\.3\|5\.5' docs/RIDER_FIT.md docs/fit-audit internal/measurements`.

#### Architecture claims

- [ ] **The layering DAG with levels 0–8 is enforced by a test** (A:23).
  - Check: `internal/layering/layering_test.go`.
- [ ] **`/compare`, `bikegeo compare` and `bikegeo bike` are still wired to weighted scoring, and coverage has no web page** (A:29, A:45).
  - Check: `grep -rn 'scoring\.' internal/web internal/query cmd/bikegeo` and the routes in `internal/web`.
- [ ] **`FitTarget` is two `*pose.Point` values at `internal/assembly/fitting.go:17-20`; `FitToBRP` is at `bike.go:126`; `BikeResult` has five nullable pointers at `query/bike.go:116-128`** (A:93, A:161, A:165).
  - Check: `sed -n` on each range.
- [ ] **geosolve output reaches `internal/measurements/fenrir.go` only by hand transcription** (A:49, C:55).
  - Check: `grep -rn 'survey' internal/measurements` for any import or generated file, and `git log -p -S fenrirStaticBrpXMm`.
- [ ] **`internal/survey/space3d.go` and `reconcile.go` form a separate 3D stack** (A:49, C:55).
  - Check: `ls internal/survey` and `go list -deps ./internal/survey | grep internal/pose`.
- [ ] **Coverage scenarios are still Cartesian X/Y shifts** (A:96, C:87).
  - Check: `internal/query/coverage_frontier.go` and `docs/DESIGN.md:52`.
  - **[Pre-check]** The DESIGN.md wording is confirmed.
- [ ] **The coverage-to-bike cross-check is deferred** (B:17, C:49).
  - Check: `grep -n -i 'target-fit\|cross-check' docs/DESIGN.md`.
- [ ] **The coverage help text is about 80 lines; `/bike` has 25 keys and coverage 16** (C:49, A:131).
  - Check: `go run ./cmd/bikegeo coverage -h | wc -l` and the key lists in `internal/query`.
- [ ] **Slice 31b abandoned because SSR wiring cost too much** (A:113).
  - Check: `docs/DESIGN.md:53` and `:74`, and `git log --format='%h %s' 522fd15 | grep -i '31b'`.
  - **[Pre-check]** DESIGN.md records that it was replaced and parked, with no reason given. Treat A's reason as **Conjecture.**
- [ ] **The reboot rejected a generic graph and said so** (C:134).
  - Check: `grep -rn -i 'generic graph' docs`.
- [ ] **AGENTS.md rules that C quotes: no nulls in readouts, no struct literals, `Unsafe…` doc comments, errors for bad input and panics for bugs** (C:186–188).
  - Check: `grep -n` for each phrase in `AGENTS.md` and `internal/*/AGENTS.md`.
- [ ] **"Three AGENTS files, three skills"** (C:213).
  - Check: `git ls-files | grep -c AGENTS.md` and `ls .claude/skills`.

#### Rider record

- [ ] **The fit-not-settled evidence was in RIDER_FIT.md by 2026-11-28** (C:7).
  - Check: `git log -S 'Setback estimate' --format='%h %ad' -- docs/RIDER_FIT.md` and `git log -S '80 mm to 110 mm' --format='%h %ad' -- docs/RIDER_FIT.md`.
  - **[Pre-check]** The stem change and the "changed his fit" confirmation are dated 11-28 in the text. The 10 mm setback estimate is dated 12-03. C's claim is only partly supported.
- [ ] **"No key changes" the uncertainty box** (C:38).
  - Check: locate the source text.
  - **[Pre-check]** The literal phrase was not found. Label it as paraphrase or drop it.
- [ ] **About half of RIDER_FIT.md is about the superseded idmatch session** (A:84).
  - Check: count lines per section with `grep -n '^## ' docs/RIDER_FIT.md`.
- [ ] **Matt's preference moved 5–15 mm** (C:37).
  - Check: the trial range in FRAME_DECISION section 5 and the RIDER_FIT riding history. Otherwise label it unverified.

#### Untestable against the repository (label as Conjecture in synthesis)

- [ ] A SciPy survey in 150–250 lines would have done the same job (A:69, A:205).
- [ ] v2 under one-third the size of v1 (A:189).
- [ ] Exact geometry is "orders of magnitude faster" (A:133).
- [ ] The fork-A2C plot "completely replaces Questions 2, 3, and 4" (A:119).
- [ ] A position-history plot "would likely have shown 'fit not settled' in week one" (C:123).
- [ ] `cmd/narrowing` becomes "about 30 lines" of SQL or Python (A:152, C:150).
- [ ] Rust makes review easier for Matt. B:55 gives the only test that could settle this, and that experiment is still to be run.
- [ ] The "trust-deficit loop" as the cause of the process overhead (A:213–219), and process growing "with rigor rather than with risk" (C:213).
