# Pass 9: Review of "Query-Defined Parts in Place of `vary`"

Reviewed: `proposal-defined-parts.md`, against `docs/QUERY_CLAUSES_DESIGN.md`, `HANDOFF.md`, `synthesis.md` (M6, M7, C4, Open Question 7), AGENTS.md, `docs/DESIGN.md`, and the code the proposal cites. Everything below was checked by reading the code; no figure was computed, so no temporary test was written.

## Verdict

**Sound after named changes, and it beats `vary`.** The core derivation is right: every selection is a filter, a single build is a query that keeps one combination, and alternatives are the same query with filters removed. That removes `vary`, removes the second row source, and makes the M6 counterexample impossible. I would adopt that half as written.

The half that supplies the missing rows is heavier than it needs to be, and the proposal undercounts it. "Defined parts" brings query-local IDs, a namespace rule, base-plus-override definitions, readout echoes, a product-or-generic question, a second definition kind for spacer stacks, and possibly a third for the basis. Every real case in the code is a catalog part with one measured dimension changed, and the project already has a pattern for exactly that: a setting keyed by part ID, as fork sag is. Finding 1 proposes that in place of defined parts. With it, the proposal adds no new concept at all.

Three gaps need a ruling before this can replace slice 7: the as-entered rear when a BRP target is set (finding 2), what a table row is when a target is absent (finding 3), and the basis (finding 5; I recommend option C).

## What I checked and found correct

- **Today's list and where it comes from.** `internal/query/bike.go:719-756` builds the list two ways. With `settings.fork_options = selected` it fits cockpits on the build's own frameset, including a typed-in fork length, a typed-in cup, or the basis (`bike.go:693`, `bike.go:740`). With `all` it uses the installed frame and each catalog fork at its catalog length and typical cup, dropping the typed-in values (`bike.go:745-752`, `bike.go:609-615`).
- **The basis fixes three things.** `ResolvedBike.FramePart` returns the published-chainstay frame for the basis and the installed frame otherwise (`bike.go:527-532`); `Assemble` pairs it with `Frame.BasisLowerCup` and `Frame.BasisFork` (`bike.go:575-576`). `internal/catalog/frame.go:74-84` documents that these may not be physical. The proposal's account is right. One refinement: the frame differs only on frames with sliding dropouts (`frame.go:135-141`); on the rest the chart frame and the installed frame are the same part.
- **The basis rejects typed-in values** (`bike.go:353-366`, pinned at `internal/query/bike_test.go:306-313`).
- **v2 had no query-defined parts.** `v2/crates/analysis/src/scenario.rs:544-567` holds only filters, bounds, order, grouping, and a limit over catalog IDs.
- **A derived fork needs no new core code.** `catalog.ForkOption.PhysicalForkWithA2c` (`internal/catalog/forks.go:108-123`) already builds a catalog fork at a different axle-to-crown length through `parts.NewRigidFork` and `parts.NewSuspensionFork`. A derived cup is what `ResolvedBike.LowerCup` already builds: the fork's cup standard with a typed-in stack (`bike.go:535-543`), validated by `parts.CheckSHIS` when the frameset is mated.
- **The engine does not need to know.** The handoff settles that the engine and the oracle take their option lists as an argument. A defined or re-measured part is one more resolved entry in a list, so all of this lives in the resolver in `internal/query`. That meets Matt's test that a new option or slot needs no significant engine change.

## Findings

### 1. Defined parts are more machinery than the real cases need; a per-part setting covers them

- **Severity:** high (it decides the shape of the proposal). **Confirmed** for the evidence, **Plausible** for the recommendation, which is a design judgment.
- **Evidence:**
  - Every non-catalog part the code can build today is a catalog part with one dimension replaced: fork axle-to-crown (`bike.go:368-372`) and cup stack (`bike.go:373-377`). The proposal says the same ("Most real cases are a catalog part with one measured dimension changed").
  - The project already expresses "this part, measured differently on this bike" as a setting keyed by part ID: `settings.sag_pct.<fork id>` (`bike.go:101-104`, `bike.go:405-423`). A setting "changes how every row is computed", which is exactly what a re-measured fork length does to every row holding that fork.
  - The one measured fork length the project relies on is not typed into a query at all. It is read from `data/fenrir.toml` into the catalog at load (`internal/catalog/fork_file.go:49`). A wholly new part has a home too: the catalog files, which carry source citations that a query cannot.
  - `docs/DESIGN.md:26` says "every part in a build or result row is a catalog item". Defined parts with their own IDs break that line. A catalog part with a measured dimension does not.
  - What defined parts cost that a keyed setting does not: local IDs and the rule that they must not collide with catalog IDs (a later catalog addition can then break a saved query); a base reference and an overridable-dimension list (the setting needs only the list); echoing definitions in readouts; a product-or-generic value (open point 3); a required sag entry under a second ID for what is physically the same fork; and add-versus-replace (finding 4).
- **Recommended fix:** replace "defined parts" with measured-dimension settings keyed by part ID, for example a fork's axle-to-crown length keyed by fork ID and a cup's stack keyed by cup ID (cup IDs arrive in slice 5). Rows stay "the candidates the catalog offers", so AGENTS.md's Rows bullet does not change and `docs/DESIGN.md:26` holds. The part keeps its ID, so the row is reproducible from the query and M7's "two rows share a fork ID" case cannot arise.
  - **What this gives up:** the same fork at two lengths in one result. AGENTS.md already answers that: "a figure that assumes a different part or setting belongs to a second query".
  - **What still needs a list:** which dimensions each slot lets a query re-measure. The proposal's Costs section needs the same list.
  - **If Matt keeps defined parts anyway:** allow derived definitions only (no from-scratch parts, which would pull the whole fork file schema, rigid classes and frame-maker rule included, into the query); make collisions impossible with a reserved form for local IDs; and fix findings 4 and 6.

### 2. A single build is not one row when a BRP target is set

- **Severity:** high. **Confirmed.**
- **Evidence:**
  - The design defines a row as having "the rear fitted to the target". The proposal says seatpost insertion and rail offset "are fitted when the query has a BRP target. Without one, an entered value is a setting". It does not say what an entered insertion means when a BRP target is also set.
  - Today that case is the page's main readout. `evaluate` places the build exactly as entered (`bike.go:672-676`), separately fits the rear to the BRP target (`bike.go:699-711`), and then reports how far the as-entered build is from the target (`fit.EvaluateSubmitted`, `bike.go:713`, `internal/fit/submitted.go:288-340`). The page shows all three, plus the list.
  - So with a BRP target, the as-entered build is not in the table: the table's row for those parts has a fitted rear. "A single build is a query that selects one combination" is true of the parts and false of the saddle position.
  - The insertion key's role then depends on whether another key is present, which is the kind of coupling the one-role rule exists to stop.
- **Recommended fix:** state one general rule for all three adjustments (spacer stack, seatpost insertion, rail offset): an adjustment the query states is a setting and applies to every row as stated; an adjustment the query leaves unset is fitted (rear) or enumerated (spacers). A target then has one role throughout: unset adjustments are fitted toward it, and every row's misses are measured from it. Under that rule the as-entered build with targets is one row, the saddle-fitted build is the same query with insertion and rail offset unset, and the list is that query with the stem filter and the spacer setting removed.
  - **Needs Matt's decision:** whether insertion and rail offset may be stated one without the other (today's solver fits both or neither), and what outcome an as-entered row reports.
  - This also removes the need for a "defined spacer stack": an off-grid stack is a stated adjustment, not a new option. The grid step is 1 mm up to 30 mm (`internal/catalog/stems.go:144`, `internal/parts/stem.go:13`), so the only off-grid stacks are fractional millimeters. A definition kind for that is generality with almost no use.

### 3. `vary`'s fourth undefined case is moved, not dissolved

- **Severity:** medium. **Confirmed.**
- **Evidence:** M6 lists four undefined cases.
  - **`vary` unset, `vary` empty:** dissolved. There is no key.
  - **`vary` naming frame or size:** dissolved. Removing the frame filter is a legal query, and it is `/compare`'s.
  - **No HandGrip target:** not dissolved. Today no HandGrip target means no list (`bike.go:719`), and `/compare` requires both targets (`internal/query/compare.go:81-82`). Under the proposal the table exists whatever the targets are, so the question becomes: what are a row's outcome, order, and fit figures when a target is absent? The proposal covers only the rear half (no BRP target), and there it leans on a default.
  - **New undefined cases the proposal adds:** a stated insertion that is out of range for some rows of a multi-frame or multi-seatpost query (today it is an error for the one build, `internal/query/bike_test.go:334-335`); and the midpoint-insertion and zero-offset rule applied to every row of a table query, which AGENTS.md's Setting role forbids as a "hidden default" in anything but name.
- **Recommended fix:** state that fit columns exist only when their target key is set. A cutoff or order key naming a column the query does not have is a typed error at parse, as an unknown column is in SQL. The outcome is defined over the targets that are set. For the stated-but-out-of-range adjustment, pick one: the row is kept with an outcome that says so, or the combination is treated as incompatible and has no row. For the unset rear with no BRP target, either require the adjustment to be stated or record the midpoint rule as an explicit, documented default that Matt approves.

### 4. The alternatives query cannot simply carry "the same part definitions"

- **Severity:** medium. **Confirmed.**
- **Evidence:** the proposal says alternatives are "the build's filters minus the slots to open, plus the same part definitions". A definition joins its slot's options. So opening the fork slot with a defined fork still in the query adds a row set today's list does not have: the typed-length fork beside the same fork at its catalog length. Today's `all` list drops typed-in values entirely (`bike.go:745-752`, `bike.go:609-615`). Rows would change, so the page would not render as today, and `limit.rows = 5` could surface a different top five.
- **Also unstated:** a definition adds an option; it never replaces one. A rider who measured the fork wants the measurement to stand in for the catalog figure, not sit beside it.
- **Recommended fix:** under finding 1 this goes away, because a keyed setting replaces. The page's derivation then decides one thing per opened slot: whether to keep that slot's measured settings. To render as today it drops the fork and cup settings when it opens the fork. If defined parts are kept, say that the derivation drops the definitions of every slot it opens, and say that definitions add and never replace.

### 5. The basis: A is hazardous, B is a row-selecting key in disguise, C fits the model

- **Severity:** medium. **Confirmed** for the evidence; the recommendation is a judgment.
- **Option A (a frameset option in the catalog table).**
  - It is the relationally honest answer to "the data is in the catalog": filter it out if unwanted.
  - Its real cost is worse than the proposal says. Every agent-written query that forgets the exclusion ranks non-physical builds (a sagged axle-to-crown length with no sag, a 0 mm cup) among real ones. That breaks the contract at `internal/catalog/frame.go:79-82`, which says the basis is not used when fitting frames to targets.
  - It also needs a product-or-generic value for a part that is neither, and it makes the frame's dimensions depend on the fork choice, which is the frame staying special.
- **Option B (a defined frameset).**
  - The definition supplies no data. The frame, size, chart dimensions, basis fork, and basis cup are all in the catalog already. By the proposal's own principle (supply as data what the table lacks), there is nothing to supply. What the key actually does is switch a set of catalog rows on, which is a key that selects rows: `vary`'s defect, smaller.
  - It also needs the engine's fork option to carry a fork that is not physical. Today `compare.Fork.Build` returns `parts.PhysicalFork` (`internal/compare/compare.go:41-47`), which `parts.BasisFork` deliberately is not (`internal/parts/fork.go:292-297`).
- **Option C (outside the table).**
  - The basis is already used as a reference, not a build: every `/bike` result places the chart frameset for the basis readouts and the pitch difference (`ResolvedBike.BasisFrameset`, `bike.go:617-629`, called at `internal/web/bike_page.go:146`). AGENTS.md's Reference role ("adds figures measured against it, and never adds, removes, or reorders a row") describes that use exactly.
  - `docs/DESIGN.md` scope already says chart work is an ingestion task, not a page.
  - **The cost is real and must be recorded:** `/bike` with `build.fork = basis` and targets set renders a saddle fit and a ranked list on the chart frameset today, and `internal/web/web_test.go` has about ten basis-page cases (for example 3121, 4203). Under C the placement and chart readouts stay and the fit and list on the basis go. That is a page change, so by the design's own rule it stops for Matt's decision.
- **Recommendation: C**, stated generally: "the chart basis is a reference a row's figures may be measured against; it is not a candidate." If Matt wants cockpits ranked on the chart frameset kept, B is the fallback, named honestly as a row source with the engine change above.
- **An observation, not a recommendation:** part of what "basis" bundles is physical. The dropout position on a sliding-dropout frame is an adjustment the tool pins at the rearmost (`frame.go:71-73`). If that ever becomes a stated adjustment, the frame half of the basis stops being special. That is new scope and belongs in Deferred Follow-Ups if anywhere.

### 6. The Compatibility bullet contradicts itself on fork length limits

- **Severity:** medium. **Confirmed.**
- **Evidence:** the proposal says a defined part "obeys the same join conditions as a catalog one" and then that "a defined fork is offered where its base fork is offered". A frame offers a fork variant only if `ForkLimits.Admits` passes its static axle-to-crown length (`internal/catalog/frame.go:245-248`, `internal/catalog/fork_limits.go:42-51`), and `internal/catalog/forks.go:18-19` says limits judge a fork by that one length. A fork re-measured longer can exceed a limit its base passes. Today's typed-in length skips the check: `PhysicalForkWithA2c` never calls `Admits`.
- **Recommended fix:** choose one and state it. Judging by the measured length is the consistent rule, and it means a too-long fork yields no rows on that frame. Keeping today's behavior means writing down that a measured length is exempt from the frame's limits, and why. Either way add a test at the resolver, since the engine's equivalence test does not cover join conditions.

### 7. The shorthand keys and the relative cup definition are inputs that must agree

- **Severity:** medium. **Confirmed.**
- **Evidence:**
  - "The cup this frame and fork take, at 8 mm stack" is defined relative to a row's other slots. It has one meaning only when the query fixes one frameset. In a multi-frame query the standard differs per frameset.
  - `build.fork_a2c_mm` as shorthand needs to know which fork it re-measures, so it works only beside a fork filter naming exactly one fork. The fork key would then be a filter and a definition's base at once: two roles.
- **Recommended fix:** retire both shorthands from the query model. Under finding 1 each becomes a setting keyed by the part's own ID, which needs no other key to agree with it. The `/bike` form keeps its two fields as form state and the query layer's derivation function writes the keyed settings from them, so the page renders as today.

### 8. "The six roles are unchanged" is not quite true if defined parts stay

- **Severity:** low. **Confirmed.**
- **Evidence:** AGENTS.md says "every query key ... plays exactly one role", and of Rows that "no key selects them". A definition key supplies rows. That is a better fit than `vary` because it does not depend on any other key's value, but it is still a key under a role that today has none.
- **Recommended fix:** under finding 1 nothing changes. Otherwise word the Rows bullet so the role owns its keys ("... plus any parts the query defines; a definition key adds candidates and no key selects among them") and take it through `docs/UPDATING_AGENTS.md`. Either way `docs/DESIGN.md:26` must be changed in the same step if rows can hold non-catalog parts.

### 9. The single-build consumer needs two things the table model does not give it

- **Severity:** low. **Confirmed.**
- **Evidence:**
  - **The one-option rule changes shape.** In a table query an unfiltered slot means every option. For one build it must mean "exactly one, or a typed error naming the slot" (handoff decision). Those cannot both be the meaning of an absent filter. The general form is a requirement on the readout: a single-build readout needs exactly one row, and the error names each slot that still has more than one option. This restates the handoff decision and does not change it, but the proposal should say it.
  - **Zero rows.** The handoff rules that an emptied list gives no rows. For one build that is an error, and today it names the cause (`bike.go:344-346`, "frame has no fork"). AGENTS.md asks for incompatible pairs to be reported by mismatched joint. The single-build readout must keep that until phase 6b's typed incompatibilities land.
  - **Unknown IDs.** State that a filter naming an ID that exists nowhere is a typed error, and one naming a real but incompatible part gives no rows.

### 10. Coverage should not gain this

- **Severity:** low. **Confirmed.**
- **Evidence:** the proposal says `/compare` and `coverage` "gain the ability to include defined parts". The design's Non-Goals say coverage gains only the part choices the catalog change requires.
- **Recommended fix:** drop coverage from the sentence, or record the widening as a deliberate change.

## Simplicity and Goal fit

Counting what a reader of the CLI help must learn:

- **The `vary` design adds:** the `vary` key; a second row source built from the build; the list of slots it accepts; the rule for a filter on a slot it does not vary; four boundary rulings; a rule change to AGENTS.md's Rows bullet; and the build remains "not a row". The typed-in fork length and cup stay as they are.
- **The proposal as written adds:** definitions with a shape per slot; local IDs and a collision rule; base-plus-override and its dimension list; readout echoes; a product-or-generic ruling; a spacer-stack definition; a basis decision that may add a third definition kind or a frameset slot; two shorthand keys; the page's derivation function; and the same Rows rule change. It removes `vary`, the second row source, and "the build is not a row".
- **The proposal with findings 1, 2, and 5 applied adds:** measured-dimension settings keyed by part ID (an existing pattern); the rule that a stated adjustment is a setting; and the page's derivation function. It removes everything the proposal removes, and changes no AGENTS.md rule.

So the first-principles half is simpler than `vary`. Defined parts as written are not clearly simpler, and from-scratch definitions, defined spacer stacks, and a defined frameset are generality without a recorded question behind them, against the Goal's "favoring simplicity over generality or extra features". I would not call the proposal Goal drift: it is answering a blocking Open Question. The drift risk is in how far "defined parts" is allowed to grow.

One real benefit the proposal does not claim: the single build becomes a row, so the as-entered build, the fitted build, and the list finally share one definition and one oracle.

## Implementation risks

- **Hardest to build:** the derivation from the `/bike` form to its queries, because it must reproduce today's three readouts and both list modes exactly, including the dropped typed-in values under `all` (finding 4) and the grip-only case where the rear stays as entered for every fork (`bike.go:779-788`).
- **Where the oracle and the engine could diverge:** not in the engine, since both take the same option lists. The risk is above it, in the resolver that builds those lists: join conditions for re-measured parts (finding 6), and per-frameset cup offering. The handoff accepts in writing that nothing above the engine runs with two options per slot, so these need their own resolver tests with assertions on the error or the absent row.
- **Exact ties:** a defined fork equal to its base gives two rows equal on every figure, which the ties decision allows but the "starting queries have no exact ties" measurement did not consider. A keyed setting cannot produce this.
- **Migration:** `settings.fork_options` retires either way. If CLI `bike` stops returning the list, its `builds` field goes and `cmd/bikegeo` pins change. Row-to-`/bike` links (`internal/query/compare.go:157-190`) must carry any measured settings, where today they carry `build.fork_a2c_mm` through `withSettings`.
- **Order of work:**
  - Slice 2 can stay where it is. The resolver hands the engine one-option lists for the build's frameset and the full stem list; no filter keys are needed yet.
  - Slice 7 becomes "the build as a row, stated adjustments, measured settings, and the page's derivation", and it must come after slice 6, since it needs part filters on every slot.
  - Slice 5 gains the cup IDs that a keyed cup-stack setting depends on.
  - The basis decision should be made before slice 2, because slice 2 is where `/bike`'s list on the chart frameset either moves onto the pipeline or is dropped.
  - Rewrite the Alternatives entry for Q9 and the Goals line "`/bike`'s fitted list varies a chosen set of slots".

## Recommendations on the five open points

1. **Is the derivation sound and simpler than `vary`?** The derivation is sound once findings 2 and 3 are ruled on. It is simpler than `vary` only with finding 1 applied; as written it trades one odd key for a larger new concept.
2. **Which basis option?** C, worded as a reference, with the loss of the fit and list on the chart frameset recorded as a page change for Matt to approve. B is the fallback. Not A.
3. **Should a defined part inherit product-or-generic?** Inherit. A product fork measured on the bench is still that product, and a third value would add a filter value every query must think about. Under finding 1 the question does not arise.
4. **Should CLI `bike` keep a list section?** No. One query, one answer: agents run the table query, and the page calls the query-layer derivation. Record the removed `builds` field under Migration.
5. **Does it break a decision?** No handoff decision is reversed. Three need rewording or recording: `docs/DESIGN.md:26` ("catalog parts only") if defined parts stay; the one-option rule's form (finding 9); and the Non-Goal on coverage (finding 10). The ties measurement needs the note in Implementation risks.
