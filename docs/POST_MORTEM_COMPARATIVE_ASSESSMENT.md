# Comparative assessment of the three v2.0 post-mortems

Inputs are the three files added in commit `af1014b` ("Add post-mortem architecture reviews for v2.0"):

- **A:** `POST_MORTEM_ANTIGRAVITY.md` (249 lines)
- **B:** `POST_MORTEM_CHATGPT.md` (57 lines)
- **C:** `POST_MORTEM_CLAUDE.md` (224 lines)

B and C each state that they reviewed the repository at `522fd15` (B:57, C:3). A gives no explicit cutoff. It implies `522fd15` in its prose ("`522fd15` back through `bba3adc`", A:19). Each report is cited below as letter plus line number (for example A:62).

Sections 1 to 4 describe only what the reports say. Section 5 holds every check made against the repository, with each result, and the checks still to run. Section 2 and 3 point to a check by its number (for example V18) rather than repeat its result.

## Tiers

Sections 1 to 4 label each claim by what the report itself offers:

- **Cited, pinned:** the report names a specific artifact: a file and line, a commit hash, an exact figure, or a named test or function.
- **Cited, loose:** the report links a whole document or directory (such as `docs/fit-audit/` or `docs/DESIGN.md`) without the passage that supports the claim.
- **Uncited Assertion:** the claim is stated as fact with no artifact.
- **Conjecture / Inference:** a causal claim, a counterfactual, an intent, or a projected benefit.

These map onto the three tiers requested for this assessment. The two "Cited" tiers together are the requested "Verified Evidence" (backed by a cited artifact). "Uncited Assertion" is "Unverified Assertion".

A citation is not a verification. A claim counts as **Verified** only when section 5 records a check against `522fd15` that confirms it. Section 5 also records **Partly verified**, **Refuted** and **Not checked**.

---

## 1. High-confidence consensus

Every point here appears in all three reports. Differences in wording or detail are noted.

### 1.1 Outcome of the original goal (observed fact)

- **The project's answer was "defer the custom frame because the fit has not settled."**
  - A:5 says "Matt's fit has not settled yet". B:3 says "his preferred riding position was still moving". C:7 says "my fit has not settled, so I can't justify a frame built to a moving target".
  - All three link `docs/FRAME_DECISION.md`. C names section 7 and B names questions 6 and 7.
  - Tier: **Cited, loose** (C and B narrow it to a section).
  - Framing difference: A and B treat this as a success of the software. C says the answer was "already in RIDER_FIT.md's riding-history section" and that the software "didn't find it early" (C:7). See 2.4.
- **The amount at stake was about $5,500, and deferring avoided spending it** (A:5 and C:7). B does not mention the amount.
  - Tier: **Uncited Assertion.** See V14.

### 1.2 What worked in the core (observed fact, with some interpretation)

- **Points are kept separate from vectors, and values carry coordinate-system tags in `internal/pose`.**
  - Sources: A:24, B:9 and B:53, C:28.
  - Tier: **Cited, loose** (package path).
  - All three praise the design, and all three note that the tags are checked at run time, not at compile time (A:162, B:53, C:185).
- **Static and dynamic load states and placement through transforms are modeled correctly.**
  - Sources: A:10 and A:24, B:9 and B:27, C:29.
  - Tier: **Cited, pinned** in A (`assembly.Build.Place`, `assembly.FitTarget.CoupledHandGrip`). **Cited, loose** in B and C.
  - Each report stresses something different:
    - A: rigid rail and bar locking across load states, and T5 coupling through `CoupledHandGrip`.
    - B:9: chart basis, fork, headset, wheels and suspension state accounted for before two charts are compared; points distinguished from displacements; coordinate systems tagged; components located through transforms; inverse fits checked by putting their settings back into a forward build.
    - C: the `Frameset → SeatedFrameset → Build` chain, with static and dynamic states sharing one chain of transforms.
- **`frame_decision_test.go` keeps the FRAME_DECISION answers from going stale.**
  - Sources: A:25, B:19, C:31 and C:223.
  - Tier: **Cited, pinned** (file named). A alone gives examples of corrections that would have broken stale answers (`4b634d0`, `c439468`). See V5.
- **The fit audit's evidence discipline is worth keeping.**
  - A:64 and C:65 name the five labels (Proved, Tested, Observed, Measured, Assumed).
  - B:25 describes the same idea as three questions (physical agreement, mathematical consequence, implementation). C:65 also uses the three-way split.
  - Tier: **Cited, loose** (`docs/fit-audit/`).

### 1.3 Primary failure mode: single-target weighted ranking (observed fact and cause)

- **Stage 5 found the weighted single-target ranking was not decision-grade, and that finding moved the project to coverage and dominance.**
  - Sources: A:11, A:29 and A:65; B:11 and B:25; C:36 and C:66.
  - A and C say the leader changes inside 1σ on four of five posts. B says only "a small shift in target could change the leader".
  - Tier: the Stage 5 finding is **Cited, loose** (`docs/fit-audit/05-build-fitting-and-ranking.md`; see V21). That it caused the change in direction is a shared **Inference**, not tied to a commit.
- Whether scoring stayed in place beside coverage is an A and C point, not a three-way one. See 3.1.

### 1.4 The URL query as the analysis API (observed fact)

- **`cmd/narrowing` builds URL strings and parses them back inside Go, which shows the API layer is missing.**
  - Sources: A:51–52 (cites `cmd/narrowing/main.go#L55-L63`, `url.QueryEscape` and `query.ParseCoverage`), B:19, C:39 and C:61.
  - Tier: **Cited, pinned** in A. **Cited, loose** in B and C.
  - All three agree on the substance. B is the mildest: "keep the named experiment" and make the rule "readable in one place". A and C call it a textbook or notebook-cell symptom.
- **`1c82f62` moved a slow test (about 33 s) into `cmd/narrowing`.**
  - Sources: A:51 and A:34, B:19, C:20.
  - Tier: **Cited, pinned** (hash). See V5 and V17.

### 1.5 Stage 6 of the audit never ran (observed fact)

- Sources: A:71, B:27, C:69.
- All three conclude that the presentation layer (CLI, HTML, diagrams, labels) is the least audited part.
- Tier: **Uncited Assertion** in A and C. **Cited, loose** in B (`docs/fit-audit/README.md`). See V25.

### 1.6 RIDER_FIT.md (observed fact and interpretation)

- **It worked as a record of confirmed facts that stops agents re-asking.**
  - Sources: A:79, B:31, C:74–76.
  - Shared example: the post's unsagged or uncompressed state during the idmatch transfer (A:79, B:31, C:76).
  - The 80 mm grip convention on the swept bar is given only by B:31. A:79 mentions "what HandGrip means on a swept bar" without the convention.
  - "Agents kept re-asking" (A:79, C:75) is an **Uncited Assertion**. C:75 points at the text "Don't ask it again". See V46.
- **It works poorly as a target-selection interface or fit model.**
  - Sources: A:80–85, B:33, C:78–81.
  - All three say it mixes kinds of content and that figures are duplicated in `internal/measurements`. A and C name `fenrir.go` and `idmatch.go`. B names `fenrir.go`.
  - Tier: **Cited, pinned** for the duplication (files named).

### 1.7 Recommendations shared by all three (action items)

- **Express the saddle as BRP height plus an effective seat angle in the chart convention.** Sources: A:101, B:41, C:89–97. Measured values stay Cartesian (A:103, B:41, C:99).
  - Express the hands relative to BRP is also proposed by all three (A:102, B:41, C:98), but the reports disagree on whether the relationship is fixed by the type. See 2.8.
- **Keep the reference's measurement uncertainty separate from the range being explored.**
  - A:103 confines Cartesian values to the measurement boundary.
  - B:41 and B:51 call sampling uncertainty and exploring preference "two independent choices".
  - C:99 carries measured uncertainty into fit coordinates by a Jacobian. C:121 plots the uncertainty ellipse beside the position history. C:175 holds neighborhood and uncertainty as separate regions or distributions.
  - Difference: A and B frame the separation as a choice the author makes. C frames it as a mechanical conversion.
- **Make visualization a first-class output rendered from the same result as the CLI.** Sources: A:117–123, B:51, C:113–121. Each proposes overlaying builds at a common BB with reach regions and fit landmarks.
- **Use the existing tests and audit as the oracle for any port.** Sources: A:183, B:27 and B:55, C:206 and C:224.
- **Keep validating the model against a physically surveyed bike.** Sources: A:205, B:18 and B:27, C:221. The reports disagree on how the survey tool should be built. See 2.3.
- Rust appears in all three, but as a commitment in A and C and as an experiment in B. See 2.10.

---

## 2. Direct disagreements and contradictions

### 2.1 The effective seat angle of the reference BRP

- **Contention:** what heading and angle describe the target.
- **A:97 and A:101:** heading 106.67°, which A converts to 73.33° at 754.1 mm. A treats this as the representation of the target in general.
- **B:41:** "The balanced trial's 106.67° … 73.33° equivalent seat angle at 754.1 mm". Cites `docs/FRAME_DECISION.md` and `internal/bounds/brp_polar.go`.
- **C:91:** "The current target heading of 106.37° … 73.63°". No artifact cited.
- **Classification:** the reports appear to inspect **different referents**, not to contradict each other. Resolved by V18.
- **Synthesis action:** name which BRP each angle describes. The 0.30° gap is about 4 mm along the arc.

### 2.2 Whether the Seven Rev 2 adds anything

- **A:5:** the Rev 2 as drawn "adds zero unique reachable fits over a Surly Krampus XL at the 460 mm balanced fit".
- **B:3:** "The Seven Rev 2 as drawn could itself run short of saddle travel", and whether custom geometry helps "depended on which handling he wanted with which fork". B:11 says custom geometry sometimes added no position.
- **C:** does not assess the Rev 2.
- **Classification:** **difference in emphasis.** Both statements can hold. A's framing implies the custom frame is useless. B's leaves room for one combination of handling and fork.
- **Artifact to resolve:** V15.

### 2.3 Whether geosolve should be built the way it was

- **A:69 and A:205:**
  - The survey's goal was high-leverage, but the implementation was an over-investment.
  - A attributes the roughly 5,600 lines of hand-written linear algebra to applying the repository's zero-dependency Go rule inside `internal/survey`.
  - A proposes a 150–250 line SciPy `least_squares` script that emits a session file.
  - A keeps the survey **workflow** but not geosolve's design (blunder detection, next-reading suggestions, declarative observation models).
- **B:18:** "geosolve earns its separate existence". B calls it the best precedent for a domain-specific language, because declarations such as symmetry or a tape distance can be reviewed independently of the solver.
- **C:54 and C:221:** "the strongest piece of engineering in the project". C keeps the approach: "declarative observations with σ, a generic solver, blunder detection, and suggestions for the next reading". C's complaints are about the hard-coded survey (730 lines in `fenrir/fenrir.go`), the separate 3D world joined by `reconcile.go`, and output that goes into prose.
- **Classification:** **difference in interpretation**, with a **scope disagreement** at its root. A argues the metrology tool did not need to live under the main binary's zero-dependency rule. B and C value the solver's design itself.
- A's SciPy size estimate is **Conjecture**: a counterfactual with no prototype.
- **Artifacts to resolve:** V11 and V12 (sizes), V41 (what the zero-dependency rule covers and whether Python is already allowed), and the history of which solver features the Fenrir audit used (`git log -- internal/survey cmd/geosolve docs/fit-audit/fenrir-measurements.md`).

### 2.4 Whether the software found the answer or confirmed it

- **C:7 and C:123:** the evidence "was already in RIDER_FIT.md's riding-history section by 2026-11-28". C says the software "confirmed that answer precisely" but "didn't find it early", and that a position-history plot "would likely have shown 'fit not settled' in week one".
- **A:5 and A:62:** credits the physical validation with ruling out model error, so the unsettled fit is shown to be the real bottleneck.
- **B:3:** credits bikegeo with the finding.
- **Classification:** a difference in interpretation, with a **checkable factual part** (the date). "Week one" is **Conjecture.**
- **Artifact to resolve:** V42.

### 2.5 How much documentation and process the project should have

- **A:238–241:** collapse governance to code, tests and snapshots, data files, and a 1–2 page DESIGN plus AGENTS. A would drop the "multi-stage audit binders or `Q#` ledgers".
- **C:213:** "Keep the workflow, but run exploratory spikes outside it". C:217 keeps the evidence vocabulary and the three-way premise split.
- **B:27:** "In v2 I would keep the derivations and independent measurements". B says nothing about process volume.
- **Classification:** **difference in interpretation.** A conflicts directly with B and C on keeping the audit documents.
- **Artifact:** none settles this. It is a value judgment for Matt (5.3).

### 2.6 How to express questions

- **A:137–153:** warns against a custom DSL and proposes TOML/YAML data plus a core exposed through PyO3 or DuckDB.
- **B:43:** "Start with ordinary typed library calls and named, inspectable values". B would adopt external syntax only after the operations prove useful. B's sketch is deliberately prose (B:45–47).
- **C:146–168:** SQL or dataframes over a table of candidate builds. C gives an illustrative query (C:153–161) and suggests CUE, TOML or YAML for data.
- **Classification:** **difference in interpretation and sequencing.** B is the most incremental. A and C both reach for an external layer from the start.
- **Artifact:** none in the repository resolves this. B:55 proposes an experiment that would.

### 2.7 Exact geometry versus sampling for coverage

- **A:133 and A:194:** the brute-force grid (287,091 fits × 49 scenarios, about 14 million evaluations) should become exact polygon and arc geometry, which A says would be "orders of magnitude faster".
- **B:49:** "The engine can retain its optimized coverage computation".
- **C:135–144:** reach regions as sets, with coverage defined as a measure. C takes no position on sampling.
- **Classification:** **difference in interpretation.** A's speed-up is **Conjecture.**
- **Artifacts to resolve:**
  - `internal/compare/coverage.go` and `brp_reach.go`: whether reach is already computed in closed form. C:144 names `brp_reach.go`.
  - A profile of `go run ./cmd/narrowing` to see where the 33 s goes.

### 2.8 Hand targets: coupling fixed by the type, or chosen per experiment

- **A:102 and A:227:** `HandGrip` defined relative to BRP in the type itself, so "uncoupled world-coordinate hand shifts become unrepresentable" and coupling "holds by construction".
- **B:39 and B:53:** a saddle-only trial on the rider's fixed stem leaves the hands where they are in space. Comparing complete alternative fits can move the hands with the saddle. "Make the author choose which relationship is held fixed." B adds that no type system can decide "whether Matt meant fixed hands or coupled hands. That decision belongs in the experiment."
- **B:55:** uses the change from coupled to fixed hands as one of the test edits for judging whether a representation is reviewable.
- **C:98:** hands as distance and angle from BRP, or reach and drop from BRP; "Decide this with pictures". C does not say whether coupling is fixed.
- **Classification:** **difference in design**, and a direct conflict between A and B. A's design would make B's fixed-hands experiment hard to express.
- **Artifact:** `docs/FRAME_DECISION.md` question 1 ("moving the saddle doesn't change the stem") is a case where the hands stayed fixed. B cites this document. Whether that case is common enough to need first-class support is Matt's call (5.3).

### 2.9 The shape of the core model

- **A:144–149:** a concrete bike-domain API of five verbs: `assemble`, `place`, `reachable_brp`, `feasible_cockpits`, `evaluate`.
- **C:131–144 and C:200:** a generic typed planar mechanism. Parts are joined by typed joints with ranges, stored in an arena with indices. Reach, fit, coverage, dominance, margin and inverse fit all become set algebra over it. C says this replaces `brp_reach.go`, `neighborhood.go`, `coverage.go`, `dominance.go` and much of `scoring`.
- **B:49:** keep the existing optimized coverage engine and add on-demand reconstruction of a setup for a selected result. A passing result yields its settings, and a miss names the failed constraint.
- **Classification:** **difference in design.** It ranges from incremental (B) through domain-specific (A) to generic (C).
- **Artifact:** none settles this. C:134 quotes the reboot's rejection of a generic graph (V38), which is the closest repository evidence on the generic option.

### 2.10 Rust: commit now, or test the representation in Go first

- **A:187–206:** a pure-Rust `bikegeo-core` as the v2 blueprint.
- **C:206:** a Rust core for layers 1–4, WASM for visualization, and a Rust or Python analysis layer. C:205 adds that staying in Go is defensible only if the representation changes are made anyway.
- **B:53–55:** build the two-landmark question as a small typed Go client first. Then try the same interface in Rust over fixed reference cases before porting the catalog or survey. A Rust port "earns further work" only if it makes mistakes unrepresentable or makes the test edits easier for Matt to review.
- **Classification:** **difference in sequencing.** A and C would start the port. B would make the port conditional on an experiment.
- **Artifact:** none in the repository. B:55 is the only report that defines a test which could settle it.

### 2.11 Smaller report-to-report differences

- **When the web app existed.**
  - C:15 says the web app was "replaced by a zero-dependency CLI" on 2026-10-16.
  - A:9 describes a zero-JS server-rendered web app as Phase 1, still in place.
  - These can both be true if a web app returned later. See V3.
- **How Slice 31b ended.**
  - A:113 says it was "abandoned because wiring it into the SSR templates cost more effort than emitting CLI JSON".
  - C:109 says coverage on `/compare` was "parked".
  - See V37.

---

## 3. Partial overlap and unique contributions

### 3.1 Majority agreement (two of three)

- **A and C: coverage arrived as a second engine beside scoring, and scoring was never retired.**
  - A:13 and A:29 describe "two competing mental models", with `/compare`, `bikegeo compare` and `bikegeo bike` still wired to weighted scoring. C:36 says the weighted score is "still in the code waiting to be retired".
  - B:11 says the weighted score "still returned a precise order" in explaining why ranking misled. It does not say whether scoring was retired.
  - Tier: **Cited, loose** in A (package names). **Uncited Assertion** in C. See V30.
- **A and C: the web UI and visualization were the wrong investment, and the no-JS rule limited them.**
  - Sources: A:110–113, C:105–111.
  - Both cite the DESIGN.md scope line "No side-by-side build view".
  - B:51 only notes that the side-by-side view and saddle maps were deferred, and does not blame the no-JS rule.
  - Tier: **Cited, pinned** for the scope line. "Failed to give Matt visual intuition" (A:110) is an **Uncited Assertion** (V47).
- **A and C: the URL query is a god object, and its key roles are SQL clauses by convention.**
  - Sources: A:131 (25 keys on `/bike`, 16 on coverage, six clause roles), C:49 (help text of about 80 lines, the AGENTS.md comparison to SQL).
  - B:17 says "sharing the query vocabulary did not establish that all those results answer the same question", which is a softer form.
  - See V36.
- **A and C: geosolve feeds the rest of the system by hand transcription into `internal/measurements/fenrir.go` and prose.**
  - Sources: A:49 (cites `fenrirStaticBrpXMm = -221.39`), C:55. B does not raise this.
  - Tier: **Cited, pinned** in A. See V32.
- **A and C: the 3D survey and 2D pose worlds are parallel.**
  - Sources: A:49 (`internal/survey/space3d.go`), C:55 (`reconcile.go`).
  - B:18 frames the separation positively: "the planar placement engine can then be checked against the survey".
  - See V33.
- **A and C: catalog, parts and rider data should move out of Go literals into schema-checked TOML/YAML (C also suggests CUE).**
  - Sources: A:139–142 and A:196–198, C:163–168. B does not propose this and favors typed library calls first.
- **A and C: prose rules in AGENTS.md stand in for things the language cannot enforce.**
  - Sources: A:165 and A:225–227, C:187–188.
  - Both cite the "status names its case" convention for readouts.
  - C quotes several AGENTS.md rules: no struct literals, `Unsafe…` doc comments, errors versus panics. See V39.
- **A and C: the phantom-generics history and runtime checks.**
  - C:185 cites `1c6f0bb`, which replaced phantom generics with runtime FrameID checks.
  - A:162 and A:170 describe runtime `uint16` IDs, `SystemMint` and `sync.RWMutex`, but not the commit.
  - See V5.
- **A and C: Rust gives WASM for in-browser views and PyO3 for a Python analysis layer.** Sources: A:177, C:194–195. B does not mention either.
- **B and C: a coverage row and its reconstructed bike are not cross-checked, and that check is deferred.**
  - Sources: B:17 ("Even the cross-check between a coverage row and its reconstructed bike remains deferred"), C:49 ("`bike` and `coverage` can disagree … coverage target-fit check sits in Deferred Follow-Ups").
  - A does not mention it.
  - Tier: **Cited, loose** (DESIGN.md). See V35.
- **B and C: coverage counts are not probabilities, and grid precision is not decision value.**
  - B:11 says the grid "measures coverage of a specified neighborhood. Its counts do not estimate the probability that Matt will like a bike".
  - C:37 says the error budget is dominated by the rider and nothing in the architecture says so.
  - A touches this only through the ±2.5 mm saddle-locating floor (A:69).

### 3.2 Unique points (one of three)

#### A (Antigravity)

- **Cited, pinned:**
  - The layering DAG with levels 0–8 is enforced by `internal/layering/layering_test.go` and is called the strongest architectural choice (A:23). See V29.
  - Per-question detail on how each FRAME_DECISION question needed custom Go (A:31–34). Question 1 bisects insertion with `lo, hi := 100.0, 260.0`, cancels `chartError`, and inverts rail pitch with `newFenrirRear` because `/bike` takes only dynamic rail pitch. See V20.
  - Fenrir validation numbers (A:62): BRP predicted within about 2.3 mm, HandGrip within about 1.2 mm, and the installed SID at 514.5 mm against RockShox's published 521 mm. See V23.
  - Pre-audit bugs (A:63): fabricated placeholder clamp widths, including an unsourced 30 mm clamp labeled "measured", and an FMA floating-point mismatch between the pruning score and the stored score in `FitFrontBuilds`. B:25 mentions "a pruning-score discrepancy" without the FMA detail. See V22 and V24.
  - Line counts by package (A:35, A:43–50): web 8,196 Go plus 2,569 HTML; query 4,544; survey 5,617; scoring 3,012; compare 4,874; core (`pose`, `bounds`, `parts`, `assembly`) 11,870; narrowing 373 with no tests. See V9 to V13.
  - `FitToBRP` at `internal/assembly/bike.go:126` and `BikeResult` at `internal/query/bike.go:116-128` (five nullable pointer fields) as evidence that Go signatures hide invariants (A:161–165). See V31.
  - Ride trials pasted as raw text in FRAME_DECISION section 5 at lines 171–195 (A:83). See V19.
- **Conjecture or design proposals:**
  - Three standard plots: fit-envelope overlay, fork A2C/sag sensitivity, and handling delta scatter. A claims the sensitivity plot "completely replaces Questions 2, 3, and 4" (A:117–120).
  - v2 at "under one-third the size of v1" (A:189).
  - Property-based tests and brute-force oracles in place of multi-model prose review (A:231–234).
  - Multi-model review kept for physical premises only (A:235–237).
  - The "trust-deficit loop" explanation of the process overhead (A:213–219). This is a causal hypothesis.

#### B (ChatGPT)

- **Cited, pinned:**
  - The narrowing result: requiring both the 455 and 460 mm landmarks leaves **54 builds across six frames** of 1,008 (B:13). See V16.
  - The largest static Fenrir comparison gap was **1.23 standard deviations**, with shared readings across comparisons (B:25). See V23.
- **Cited, loose:**
  - Dynamic ShockStop motion depends on an assumption (B:27). A:69 states a related figure for the unmeasured seated sag step (V28).
  - "Moving the saddle back made Matt feel better supported, which made a longer stem comfortable" is the observation behind coupled hand targets (B:31). C:79 points at the same section without drawing out the causal link.
  - Separating changes to the candidates from anchors added only for comparison (B:49) is an existing distinction in DESIGN.md that B says to keep.
- **Conjecture or design proposals:**
  - Hold one audited example constant through every new presentation as it is built (B:27).
  - A changed physical prediction needs a measurement, published dimension or invariant that accounts for it. Parity with Go is not enough (B:27).
  - Give each observation or ride a stable reference, and make the choice of reference ride explicit and reversible (B:35).
  - A passing result should yield its settings, and a miss should name the failing constraint (B:49).
  - The proposed experiment (B:55): judge a representation by whether Matt can predict the effect of a change by reading the diff. This is the only falsifiable test of the language choice in any of the three reports.

#### C (Claude)

- **Cited, pinned:**
  - The timeline (C:14–20), including the TypeScript scaffold converted to Go, templ and HTMX on 10-09, the reboot from 11-18 to 11-22 through `docs/reboot` and `docs/chat`, and 185 commits on 12-03. See V1 to V4.
  - `5ba5098` (BRPPolar) and `74f1812` (angle conventions) both on 12-05 (C:87). See V5.
  - Precision mismatch (C:37): survey constraints default to σ = 0.05 mm, while BRP.x has σ ≈ 3 mm and the preference moved 5–15 mm. See V27 and V45.
  - Coverage's uncertainty scenarios are "exact X/Y shifts of the target's uncertainty box" (C:87). A:96 agrees. See V34.
  - About 80 plan/review/accept slice commits, and coverage took slices 35a to 35i (C:10, C:213). See V6.
  - The reboot rejected a generic graph ("A generic graph of untyped nodes would lose the same per-stage checks") (C:134). See V38.
  - About 150 `HM` references in the 730-line Fenrir survey, selected by a `switch` on target names (C:55). See V11.
  - 1° of effective seat angle is about 13 mm at a 754 mm BRP height (C:93).
- **Uncited Assertion:**
  - The rider's uncertainty box is one that "no key changes" (C:38). See V43.
- **Conjecture or design proposals:**
  - Model the bike as a typed planar mechanism, with every question reduced to set algebra (C:131–144).
  - A cheap spike first: a spreadsheet plus a plot of position history (C:210).
  - Decide what objective the decision needs before auditing the solver (C:67, C:211).
  - A visible rider error budget on every result (C:212).
  - Process grew with rigor rather than with risk (C:213).
  - Restarting without changing the problem representation reproduces the old shape (C:22). This is a causal reading of the reboot.
  - F# and Julia were considered and rejected (C:205).

---

## 4. Scope, emphasis and blind spots

### 4.1 How each report spreads its attention

- **A (Antigravity):** the widest and most quantitative, with heavy emphasis on code size and systemic design.
  - It spends about a third of its length on the v2 blueprint and Rust.
  - It is the only report with a full section on **process and tooling for agents** (section 7), with the strongest prescriptions: retire the audit binders and the Q-ledgers.
  - Its tone is the most certain ("completely replaces", "literally cannot commit"), which raises the share of its claims that are conjecture stated as fact.
- **B (ChatGPT):** the shortest and the most careful about epistemics.
  - It focuses on decision semantics: what a result means, fixed versus coupled hands, and measurement versus exploration.
  - It makes few quantitative claims, and those it makes are tied to documents.
  - It weights recommendations toward one falsifiable experiment rather than a full design.
  - It has almost nothing on process, testing tools or code size.
- **C (Claude):** a balance of history and systemic design.
  - It is the only report with a dated timeline and commit-level evidence for when ideas arrived.
  - It is the most critical of the project's sequencing ("built machinery for two months, and the decisive fact was in its own narrative notes").
  - It proposes the most comprehensive alternative abstraction: mechanism plus set algebra plus SQL.
  - It treats process briefly and moderately.

### 4.2 Dimensions all three treat lightly or leave out

- **A quantified timeline of the decision.**
  - Only C dates events. No report measures time spent per phase or how long the purchase question stayed open.
  - Which work was on the critical path to "fit not settled" is asserted (C), not measured.
- **Cost and effort.**
  - None quantifies agent sessions, review hours or Matt's time.
  - "Asking a new question cost too much" (C:10) and "slowed iteration" (A:70) have no measure behind them.
- **Defect history.**
  - A lists bug classes the audit caught (A:63), but no report counts or dates defects found later, or ties regressions to commits.
  - There is no account of errors that reached FRAME_DECISION answers and were corrected afterwards, beyond A's two examples.
- **Test-suite health.**
  - All three treat the suite as an oracle for a port.
  - None reports its run time (apart from the 33 s case that was removed), flaky tests, coverage gaps, or how many tests pin catalog counts rather than behavior.
- **How chart error reaches the conclusions.**
  - A:62 treats the Fenrir survey as an empirical proxy for trusting unowned published charts. B:27 notes the validation covers one static bike. C:30 credits `ChartPrecision` and the source records.
  - None analyzes how chart-error bounds carry into the Krampus or Rev 2 conclusions, which rest on charts of bikes nobody surveyed.
- **The reboot of 11-18 to 11-22.** Only C mentions it and draws a lesson from it. A and B treat the architecture as one continuous v1.
- **Risks and scope of the v2 proposals themselves.**
  - C:197–203 and A:179–183 list Rust costs.
  - None estimates the cost of porting `internal/survey`, the catalog or the web UI.
  - The purchase goal is on hiatus and an engineering goal was opened to make representation and architecture ends in themselves (B:5, C:20). None of the reports asks how much of that goal a full language rewrite should consume compared with a bounded representation experiment. B:55 comes closest by defining such an experiment.
- **What Matt said in the four observations.**
  - A and C answer "Matt's four observations" (A:89, C:83). B addresses them implicitly.
  - None quotes the observations verbatim, so a reader cannot check whether each report answered the question Matt asked. The observations are not in the repository; they appear to have been in the prompt the reports received.

---

## 5. Reality-check and verification matrix for synthesis

### 5.1 Instructions for the synthesis agent

- Run every check against the tree the reports reviewed, not the working tree. Create a detached worktree once and run each command inside it:
  - `git worktree add --detach ../bikegeo-522fd15 522fd15`
  - Remove it afterwards with `git worktree remove ../bikegeo-522fd15`.
  - History commands below name `522fd15` explicitly and work from either tree.
- A claim enters the final post-mortem as fact only if a check confirms it. Cite the artifact (path:line, hash or command output) next to it.
- A claim marked **Not checked** must be checked or labeled "Unverified (stated by X)". A claim marked **Refuted** must be corrected or dropped. Never merge either into the prose silently.
- Label all counterfactuals and projected benefits in 5.2's last group as **Conjecture** with their source report.
- Where reports differ in design or values (2.3, 2.5, 2.6, 2.8, 2.9, 2.10), present the positions and the evidence for each. Do not pick a winner unless an artifact settles it. 5.3 lists those decisions for Matt.
- Results marked **Verified**, **Partly verified** or **Refuted** below come from one pass at `522fd15`. Rerun them before relying on them.
- Follow the repository's doc conventions: no Markdown tables, and state provenance once.

### 5.2 Checklist

#### Timeline and counts

- **V1. 1,048 commits from 2026-10-09 to 2026-12-06** (A:5, C:3).
  - Check: `git rev-list --count 522fd15` and `git log --reverse --format=%ad --date=short 522fd15 | head -1`.
  - **Verified:** 1,048 commits; the first is dated 2026-10-09.
- **V2. 185 commits on 2026-12-03** (C:19).
  - Check: `git log --format=%ad --date=short 522fd15 | grep -c 2026-12-03`.
  - **Verified:** 185.
- **V3. TypeScript converted to Go/templ/HTMX on 10-09; web app replaced by a CLI on 10-16; a server-rendered web app present at 522fd15** (C:14–15, A:9).
  - Check: `git log --format='%h %ad %s' --date=short --since=2026-10-09 --until=2026-10-17 522fd15`, then `git log --diff-filter=A --format='%h %ad %s' --date=short 522fd15 -- internal/web | tail -1`.
  - **Verified:** `66253a4` (10-09) converts to Go, templ and HTMX. `bd81ea0` (10-16) "Replace web app with zero-dependency CLI and enforce strict CAD validation". The current `internal/web` arrived with the reboot in `7b59ecd` (11-22, "Move the reboot packages to internal and cmd/bikegeo"). A and C are both right about different web apps.
- **V4. The reboot ran 11-18 to 11-22, designed by ChatGPT, Gemini and Codex through `docs/reboot` and `docs/chat`, with rulings from Q65 onward** (C:17).
  - Check: `git log --format='%h %ad %s' --date=short --since=2026-11-17 --until=2026-11-23 522fd15`, `git log --oneline 522fd15 -- docs/reboot`, `git ls-tree --name-only 522fd15 docs/chat`, and `git log --format='%h %ad %s' --date=short 522fd15 | grep -E 'Q65'`.
  - **Partly verified:** `bb5603d` (11-20) "Incorporate reboot specification review rulings Q65-Q70". `docs/reboot` no longer exists at `522fd15`; `1044117` (11-22) moved it to `docs/`. `docs/chat` exists. The attribution to ChatGPT, Gemini and Codex is **Not checked** (`git grep -n -i -E 'gemini|codex|chatgpt' 522fd15 -- docs/chat`).
- **V5. Commit hashes cited in the reports** (A:25, A:51, C:87, C:185).
  - Check: `git log -1 --format='%h %ad %s' --date=short <hash>` for each.
  - **Verified:**
    - `5ba5098` (12-05) "Add polar BRP coordinates and test the trial BRP".
    - `74f1812` (12-05) "Record query key roles, angle conventions and BRP height".
    - `1c6f0bb` (11-26) "Replace phantom generics in pose with runtime FrameID checks".
    - `1c82f62` (12-06) "Replace slow narrowing test with cmd/narrowing tool".
    - `4b634d0` (12-05) "Correct the Drop Best rail clamp to 43 mm", matching A:25.
    - `bba3adc` (12-05) "Accept slice 35i: uncertainty frontier in coverage".
  - **Partly verified:** `c439468` (12-05) is "Correct the Fenrir saddle fit audit for the 521 mm fork". A:25 calls it "fixing the Fenrir fork audit", which is loose.
- **V6. About 80 plan/review/accept slice commits; coverage was slices 35a–35i** (C:10, C:213).
  - Check: `git log --format=%s 522fd15 | grep -ciE '^(plan|review|accept).*slice'` and `git log --format=%s 522fd15 | grep -ciE 'slice 35[a-i]'`.
  - **Verified:** 81 slice-workflow commits and 23 commits naming slices 35a–35i. The second grep needs `-i`; without it, it misses subjects starting "Slice" and finds 17.
- **V7. RIDER_FIT.md has 19 commits** (A:77).
  - Check: `git log --oneline 522fd15 -- docs/RIDER_FIT.md | wc -l`.
  - **Refuted (minor):** 20.
- **V8. About 2,400 lines of docs under `docs/`, excluding catalog source records** (C:3).
  - Check, inside the worktree: `cat docs/*.md | wc -l`, then `git ls-files docs/<dir> | xargs cat | wc -l` for each of `docs/chat`, `docs/fit-audit` and `docs/sources`.
  - **Verified:** top-level `docs/*.md` 809, `docs/chat` 79, `docs/fit-audit` 1,485, totalling 2,373. `docs/sources` adds 11,931 (source captures, including PDFs), which C's figure plainly excludes.

#### Code size

- **V9. 22,546 lines of non-test Go, 24,989 lines of test Go, 2,569 lines of templates** (A:35, C:3).
  - Check, inside the worktree: `git ls-files '*.go' | grep -v _test.go | xargs cat | wc -l`, the same for `_test.go`, and `git ls-files internal/web | grep -v '\.go$' | xargs cat | wc -l`.
  - **Verified:** all three figures match.
- **V10. Per-package figures: web 8,196; query 4,544; survey 5,617; scoring 3,012; compare 4,874** (A:29, A:35, A:110, A:131).
  - Check: the same commands per package, once with and once without `_test.go`.
  - **Partly verified:** the figures match only when test files are included. Without tests, scoring is 731 and query is 1,874. A's "internal/scoring (3,012 lines) implements…" and "internal/query grew to 4,544 lines parsing…" overstate production size. The synthesis must say these counts include tests.
- **V11. narrowing 373 lines with no tests; diagram.go 1,105; fenrir.go 730 with about 150 HM references** (A:50, A:112, C:55).
  - Check: `wc -l cmd/narrowing/main.go internal/web/diagram.go internal/survey/fenrir/fenrir.go`, `grep -c HM internal/survey/fenrir/fenrir.go`, and `git ls-tree -r --name-only 522fd15 cmd/narrowing`.
  - **Verified:** 373, 1,105, 730 and 153. The test-file listing is **Not checked**.
- **V12. cmd/bikegeo is 404 production / 1,559 test lines; geosolve 4,849 / 1,057** (A:43, A:47).
  - Check: line counts over `cmd/bikegeo`, and over `cmd/geosolve` plus `internal/survey`, split by `_test.go`. State which directories each figure includes.
  - **Not checked.**
- **V13. Core packages (`pose`, `bounds`, `parts`, `assembly`) total 11,870 lines, over half tests** (A:35).
  - Check: `git ls-files internal/pose internal/bounds internal/parts internal/assembly | grep '\.go$' | xargs cat | wc -l`, then the same with `grep -v _test.go`.
  - **Verified** for the 11,870 total including tests. The test share is **Not checked**.

#### Decision content (FRAME_DECISION.md)

- **V14. About $5,500 at stake** (A:5, C:7).
  - Check: `git grep -n -E '5,500|5500' 522fd15 -- docs AGENTS.md`.
  - **Verified:** `docs/DESIGN.md:32` ("about $5,500 if custom") and `docs/RIDER_FIT.md:84`.
- **V15. Rev 2: 0 unique fits against the Krampus XL at 460 mm; about 2 mm short with the SID 100; archetype B with the 110 mm SID is the case for a custom frame** (A:5, B:3).
  - Check: `sed -n '283p;291p;294p;298p' docs/FRAME_DECISION.md`.
  - **Verified:** all three statements are in those lines. The zero-unique result is `cmd/narrowing` output, not an assertion in a committed test (line 298). A's summary leaves out the qualifier in line 294.
- **V16. 54 builds across six frames of 1,008** (B:13).
  - Check: `sed -n 269,271p docs/FRAME_DECISION.md`.
  - **Verified.**
- **V17. 287,091 sampled fits, 49 scenarios, about 33 s** (A:34, A:133).
  - Check: `grep -n -E '287,091|49|33 s' docs/FRAME_DECISION.md` and `time go run ./cmd/narrowing`.
  - **Verified** for the document figures (lines 277, 298, 308). The run time is **Not checked**.
- **V18. Heading and seat angle of the target: 106.67° → 73.33° (A, B) versus 106.37° → 73.63° (C)** (2.1).
  - Check: `sed -n 24p docs/FRAME_DECISION.md`, the anchor list in its section 5, and `sed -n 132,146p internal/query/frame_decision_test.go`.
  - **Verified:** 106.37° is question 1's trial target (1 cm behind the stock post's rearmost position). 106.67° is the measured BRP, which section 5 makes the 460 mm anchor. C's word "current" is imprecise.
- **V19. Ride trials pasted as raw text in FRAME_DECISION section 5 at lines 171–195** (A:83).
  - Check: `sed -n 158,200p docs/FRAME_DECISION.md`.
  - **Not checked.**
- **V20. Each question needed custom Go; question 1 bisects insertion with `lo, hi := 100.0, 260.0`, uses `chartError` and `newFenrirRear`** (A:31–34).
  - Check: `grep -n -E 'lo, hi|chartError|newFenrirRear' internal/query/frame_decision_test.go`.
  - **Not checked.**

#### Audit and physical validation

- **V21. Stage 5: the leader changes inside 1σ on four of five posts, and leaders differ by under half a point** (A:29, C:36).
  - Check: the exact passage in `docs/fit-audit/05-build-fitting-and-ranking.md`.
  - **Not checked.**
- **V22. FMA mismatch between pruning and stored score in `FitFrontBuilds`** (A:63; B:25 says "pruning-score discrepancy").
  - Check: `grep -n -i -E 'fma|pruning' docs/fit-audit/05-*.md` and `git log -S FitFrontBuilds --oneline 522fd15`.
  - **Not checked.**
- **V23. Fenrir validation: BRP within about 2.3 mm, HandGrip within about 1.2 mm, SID at 514.5 mm against the published 521 mm** (A:62). **Largest gap 1.23σ** (B:25).
  - Check: `grep -rn -E '514\.5|1\.23|2\.3 mm|1\.2 mm' docs/fit-audit`. Confirm that the "~2.3 mm" and "1.23σ" figures describe the same comparison before treating them as agreeing.
  - **Not checked.**
- **V24. An unsourced 30 mm clamp labeled "measured"** (A:63).
  - Check: search the audit stage documents for "30 mm" and "placeholder".
  - **Not checked.**
- **V25. Stage 6 deferred** (A:71, B:27, C:69).
  - Check: the status line in `docs/fit-audit/README.md`.
  - **Not checked.**
- **V26. Rulings Q159–Q172; "over 170 numbered design rulings"** (A:70, C:68).
  - Check: `git grep -I -hoE 'Q[0-9]{1,3}' 522fd15 -- docs | sort -u` for what remains, and `git log -p 522fd15 -- docs | grep -oE 'Q[0-9]{1,3}' | sort -u | wc -l` for what was ever written. `git log -S'Q150' --oneline 522fd15` finds where older rulings lived. Use `-I`; without it, two PDFs under `docs/sources` match.
  - **Partly verified:** numbering reaches Q172 in `docs/`, so about 172 rulings were numbered. Only 23 distinct ruling IDs remain in `docs/` at `522fd15`, because older rulings lived in slice and design documents that were later consolidated. A count of 23 does not refute A; the count across history is **Not checked**.
- **V27. Survey constraint σ defaults to 0.05 mm; BRP σ.x is 2.96 mm** (C:37, A:69).
  - Check: `sed -n 16p internal/survey/survey.go` and `grep -n fenrirBrpSigmaXMm internal/measurements/fenrir.go`.
  - **Verified:** `DefaultConstraintSigmaMm = 0.05`. The 2.96 mm figure appears in `docs/FRAME_DECISION.md:20`. The constant in `fenrir.go` is **Not checked**.
- **V28. Unmeasured ShockStop seated sag step of 4.3 mm down and 5.5 mm back** (A:69).
  - Check: `grep -rn -E '4\.3|5\.5' docs/RIDER_FIT.md docs/fit-audit internal/measurements`.
  - **Not checked.**

#### Architecture claims

- **V29. The layering DAG with levels 0–8 is enforced by a test** (A:23).
  - Check: `internal/layering/layering_test.go`.
  - **Not checked.**
- **V30. `/compare`, `bikegeo compare` and `bikegeo bike` are still wired to weighted scoring, and coverage has no web page** (A:29, A:45, C:36).
  - Check: `grep -rn 'scoring\.' internal/web internal/query cmd/bikegeo` and the routes registered in `internal/web`.
  - **Not checked.**
- **V31. `FitTarget` is two `*pose.Point` values at `internal/assembly/fitting.go:17-20`; `FitToBRP` is at `bike.go:126`; `BikeResult` has five nullable pointers at `query/bike.go:116-128`** (A:93, A:161, A:165).
  - Check: `sed -n` on each range.
  - **Not checked.**
- **V32. geosolve output reaches `internal/measurements/fenrir.go` only by hand transcription** (A:49, C:55).
  - Check: `grep -rn survey internal/measurements` for any import or generated file, and `git log -p -S fenrirStaticBrpXMm 522fd15`.
  - **Not checked.**
- **V33. `internal/survey/space3d.go` and `reconcile.go` form a separate 3D stack** (A:49, C:55).
  - Check: `ls internal/survey` and `go list -deps ./internal/survey | grep internal/pose`.
  - **Not checked.**
- **V34. Coverage scenarios are still Cartesian X/Y shifts** (A:96, C:87).
  - Check: `sed -n 52p docs/DESIGN.md` and `internal/query/coverage_frontier.go`.
  - **Verified** for the DESIGN.md wording ("exact X/Y shifts of the target's uncertainty box"). The code is **Not checked**.
- **V35. The coverage-to-bike cross-check is deferred** (B:17, C:49).
  - Check: `grep -n -i -E 'target-fit|cross-check' docs/DESIGN.md`.
  - **Not checked.**
- **V36. The coverage help text is about 80 lines; `/bike` has 25 keys and coverage 16** (C:49, A:131).
  - Check: `go run ./cmd/bikegeo coverage -h 2>&1 | wc -l` and the key lists in `internal/query`.
  - **Not checked.**
- **V37. Slice 31b abandoned because SSR wiring cost too much** (A:113) or parked (C:109).
  - Check: `sed -n '53p;74p' docs/DESIGN.md` and `git log --format='%h %s' 522fd15 | grep -i 31b`.
  - **Partly verified:** DESIGN.md:53 says `bikegeo coverage` "replaces Slice 31b's `/compare` wiring", and DESIGN.md:74 parks the rest. That supports C. Neither line gives A's reason, which stays **Conjecture**.
- **V38. The reboot rejected a generic graph and said so** (C:134).
  - Check: `git grep -n -i 'generic graph' 522fd15 -- docs`.
  - **Not checked.**
- **V39. AGENTS.md rules that C quotes: no nulls in readouts, no struct literals, `Unsafe…` doc comments, errors for bad input and panics for bugs** (C:186–188).
  - Check: `grep -n` for each phrase in `AGENTS.md`, `docs/chat/AGENTS.md` and `docs/fit-audit/AGENTS.md`.
  - **Not checked.**
- **V40. Three AGENTS files and three skills** (C:213).
  - Check: `git ls-tree -r --name-only 522fd15 | grep -cE '(^|/)AGENTS\.md$'` and `git ls-tree --name-only 522fd15 .agents/skills/`. `.claude/skills` is a symlink to `.agents/skills`, so list the target.
  - **Verified:** `AGENTS.md`, `docs/chat/AGENTS.md` and `docs/fit-audit/AGENTS.md`; skills `ingest-fork`, `ingest-frame` and `project-manager`. An unanchored `grep -c AGENTS.md` also counts `docs/UPDATING_AGENTS.md`.
- **V41. What the zero-dependency rule covers, and whether Python is already allowed** (A:69, A:205; see 2.3).
  - Check: `sed -n 1,10p AGENTS.md`.
  - **Verified:** `AGENTS.md:3` calls the repository "a zero-dependency **Go** command-line application (`bikegeo`)". `AGENTS.md:7` says to run Python with `uv run python`. Whether an offline metrology tool falls under the first rule is interpretation, not fact.

#### Rider record

- **V42. The fit-not-settled evidence was in RIDER_FIT.md by 2026-11-28** (C:7).
  - Check: `sed -n 77,87p docs/RIDER_FIT.md`, `git log -S 'Setback estimate' --format='%h %ad' --date=short 522fd15 -- docs/RIDER_FIT.md` and `git log -S '80 mm to 110 mm' --format='%h %ad' --date=short 522fd15 -- docs/RIDER_FIT.md`.
  - **Partly verified:** the stem change from 80 to 110 mm (line 82) and the confirmation that Matt changed his fit since the idmatch session (line 83, "confirmed 2026-11-28") support C. The 10 mm setback estimate is dated 2026-12-03 (line 86), so that part of C's claim is not supported by 11-28. The commit dates are **Not checked**.
- **V43. An uncertainty box that "no key changes"** (C:38).
  - Check: `git grep -n -i 'no key' 522fd15 -- AGENTS.md docs internal`.
  - **Refuted as a quotation:** the phrase was not found. `AGENTS.md:76` says "no key selects them" about rows, which is a different claim. Label it paraphrase or drop it.
- **V44. About half of RIDER_FIT.md is about the superseded idmatch session** (A:84).
  - Check: `grep -n '^## ' docs/RIDER_FIT.md` and count lines per section.
  - **Not checked.**
- **V45. Matt's preference moved 5–15 mm** (C:37).
  - Check: the trial range in FRAME_DECISION section 5 and the RIDER_FIT riding history.
  - **Not checked.**
- **V46. Agents kept re-asking settled questions** (A:79, C:75).
  - Check: `grep -n -i 'ask it again' docs/RIDER_FIT.md`.
  - **Partly verified:** `docs/RIDER_FIT.md:45` records "The question had already come up several times, so don't ask it again." That is Matt's record of the problem, not a count.
- **V47. The web UI "failed to give Matt visual intuition"** (A:110).
  - The repository cannot settle this; it is a claim about Matt's experience. Present it as Matt's own observation if he confirms it, otherwise as A's interpretation.

#### Untestable against the repository (label as Conjecture in synthesis)

- A SciPy survey in 150–250 lines would have done the same job (A:69, A:205).
- v2 under one-third the size of v1 (A:189).
- Exact geometry is "orders of magnitude faster" (A:133).
- The fork-A2C plot "completely replaces Questions 2, 3, and 4" (A:119).
- A position-history plot "would likely have shown 'fit not settled' in week one" (C:123).
- `cmd/narrowing` becomes "about 30 lines" of SQL or Python (A:152, C:150).
- Rust makes review easier for Matt. B:55 gives the only test that could settle this, and that experiment is still to be run.
- The "trust-deficit loop" as the cause of the process overhead (A:213–219), and process growing "with rigor rather than with risk" (C:213).

### 5.3 Open decisions for Matt

These are value or design choices where the reports disagree and no repository artifact can decide. The synthesis should present them, not resolve them.

- **Rust now, or a Go-first representation experiment** (2.10).
- **geosolve: keep and generalize its declarative design, or replace it with a short Python/SciPy script outside the Go binary** (2.3).
- **Core model shape: a concrete bike API, a generic typed mechanism graph, or an incremental refactor of the coverage engine** (2.9).
- **Hand coupling: fixed by the type, or chosen explicitly per experiment** (2.8).
- **Question layer: Python, SQL or WASM from the start, or typed library calls first** (2.6).
- **Governance: lean code-and-data authority, or keep the audit documents and rulings** (2.5).
