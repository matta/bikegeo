# Pass 8: the "one row shape" proposal

Review of the proposal to remove the height-out-of-range short-circuit from the meaning of `Setups`, treat the remaining missing figures as SQL `NULL`s, let figure dependency sets license engine skipping, and get the starting query's speed from per-stem HandGrip lines. Checked against the code on `main` (`00d0f8f3`), not against the docs' claims.

## Verdict

**Sound after named changes.**

- Points 1 to 3 (one row shape, the two remaining absent figures, "not interested" as a query clause) are sound and match today's code exactly. I would adopt them.
- Point 5 (per-stem HandGrip lines) is sound and measured: the fully expanded starting query takes 0.20 s on one thread, 2.8 times faster than today's eight-thread page. It needs one rule the proposal lacks: which computation defines a row's HandGrip, so the engine and the brute-force oracle can agree bit for bit (finding 2).
- Point 4 (dependency sets licensing skipping) is where the changes are. Its dependency claims are wrong for two figures, its unit is wrong (the row's outcome is not a rear figure), its claim that the starting query can skip nothing is false, and once the lines exist it saves at most about 0.11 s on the starting seatpost. I recommend the design state the one physical fact underneath it and leave skipping out of the design and the slice plan (findings 1, 3, 4).
- The "open for Matt" question is framed on the wrong axis. Removing the short-circuit costs nothing against today, because today has no short-circuit. The slowdown in the proposal's numbers is the loss of the worker pool (finding 5).

## How the figures below were measured

Every figure marked measured comes from one temporary test and benchmark in `internal/query` (`scratch_expand_test.go`, deleted afterwards), run on `main` at `00d0f8f3`, Apple M3 (8 cores), Go 1.27.2 darwin/arm64, load average 1.6 to 2.4 on single-thread runs and up to 3.6 on the eight-thread run. It resolved `data/start_compare.toml` through `query.StartCompare().Resolve()` and called the real code: `assembly.MateFrameset`, `assembly.OpenRearCockpit`, `fit.FitRear`, `RearSetup.GripTarget`, `SeatedFrameset.AttachFront`, `GripOval.NormalizedRadius`, `fit.NewSpacerLadder`, and `compare.Rank`. Single-thread timings ran with `GOMAXPROCS=1`, five runs of three iterations each; ranges are the lowest and highest run. Each variant kept the best setup per frameset under today's order, so the timings include the comparison. Figures marked estimated give their arithmetic. Everything else is read from the cited code.

## Measurements

- **Table size (measured):** 902 framesets, 107 stems, 31 spacer stacks, 2,991,934 setups. Rear outcomes on the starting seatpost: 106 reached, 302 rear limit, 494 height out of range. The 494 hold 1,638,598 setups. All match passes 1 and 5.
- **Today's `compare.Rank` (measured):** 1.71 to 1.83 s on one thread; 0.553 to 0.566 s on eight threads.
- **Fully expanded, `AttachFront` per setup, one thread (measured):** 1.78 to 1.91 s. This is today's work without the pool.
- **Fully expanded, per-stem HandGrip lines, one thread (measured):** 0.195 to 0.200 s for all 2,991,934 setups. This replaces the proposal's 0.22 s estimate. Each line came from two `AttachFront` calls per stem per frameset.
- **For comparison, with height-out-of-range cockpits skipped (measured):** 0.80 to 0.84 s with `AttachFront`, 0.092 to 0.097 s with lines, both for 1,353,336 setups.
- **Every seatpost, fully expanded, lines, one thread (measured):** 0.99 to 1.12 s for 14,959,670 setups, with the lines rebuilt for each seatpost. Sharing them across seatposts would be faster; I did not measure that.
- **Rear fitting alone (measured):** 4.9 to 5.3 ms for all 902 framesets, mating included.
- **Lines against `AttachFront` (measured, all 2,991,934 setups):** worst HandGrip difference 2.34e-13 mm, worst `grip_r` difference 1.82e-14. No setup changes between reached and hands out of range; the nearest `grip_r` to the oval threshold is 1.19e-6 away. The winning setup of all 902 framesets and the order of the 902 rows are identical under both methods.
- **Bar grip offset (measured, all setups):** HandGrip minus BarClamp equals the handlebar's own clamp-to-grip vector, (−58.219, 36.731) mm, within 5.73e-14 mm on every setup of every frameset.
- **HandGrip across seatposts (measured, every seventh frameset, every stem, three spacer stacks, five seatposts, 207,045 comparisons):** bitwise identical.
- **Height-out-of-range cockpit figures (measured):** all 1,638,598 such setups have a finite `grip_r` and grip miss. `grip_r` runs from 0.006 to 21.9, and 41,225 of them sit inside the grip oval.
- **What the starting query's output can depend on (measured count):** only `revel-el-jefe` has no frameset that reaches the target height (64 framesets). Framesets that can supply their frame's one shown row hold 1,565,624 setups, 52% of the table.

## Answers to the six checks

### 1. Is every cockpit figure defined on a height-out-of-range setup?

- **Confirmed: yes, in today's code.**
  - The saddle is placed at the reachable point nearest the target height (`internal/assembly/bike.go:192-196`, `internal/assembly/brp_circle.go:157-185`) and clamped into a real `SeatedFrameset`.
  - The grip target comes from that placed saddle (`internal/fit/fit.go:316-328`), and `FitFrontBuilds` evaluates every stem and spacer stack against it whatever the rear status (`fit.go:700-725`). `classifyStatus` gives the row the rear's status and leaves `grip_r` intact (`fit.go:585-593`).
  - `newBuild` accepts a height-out-of-range build with a full placement, grip target, grip miss, and `grip_r` (`fit.go:417-421`).
  - A CLI test already pins this on `/bike`: a height-out-of-range list entry must carry `stem_id`, `grip_r`, `grip_miss`, `grip_target`, and `placement` (`cmd/bikegeo/main_test.go:913-921`).
  - Rail room and insertion room are defined too: the rear is clamped at real values inside its bounds. A sample row reads insertion 100 of 100 to 260 mm and rail offset −8 of −8 to 8 mm.
- **Confirmed: BRP angle miss and saddle room at the target height are the only figures absent there.** `RearFit.AngleMissDeg` is set only on `RearLimit` (`bike.go:201-202`), and no code computes a saddle room at the target height on any row yet.
- **Refuted in part: "true unknowns".** Both are absent by a settled choice, not because they can't be computed. The placed BRP has a chart angle (`bike.go:197` computes both polar forms), and at the placed height the saddle's angular room is 0 in both directions, since the nearest point is a tangent point or a corner. `docs/FIT_TARGETS_DESIGN.md:75` and its Option D chose to carry only the height miss. Dropping such rows under a cutoff is still the right behavior; the design should say "not applicable by the fit targets rule", not "unknown".
- **Figures the proposal forgot:**
  - **Hands outcome is not a figure on these rows.** A height-out-of-range row has outcome height out of range whether its hands land in the oval or not (41,225 do). The proposal lists "hands outcome" as defined; what is defined is `grip_r`.
  - **No BRP target on `/bike`:** both miss figures and saddle room have no target to refer to (`internal/query/bike.go:777-788`, pass 1 finding 6). The proposal's "what remains" list covers only height out of range.
  - **Fixed hands:** the grip target then ignores the saddle (`internal/assembly/fitting.go:139-144`), which matters for check 2.

### 2. Are the dependency claims right?

- **Confirmed: nothing about the dynamic state, sag, or frameset placement depends on the cockpit, seatpost, or saddle.** The frameset's dynamic placement is taken from the frameset alone (`bike.go:54`), and its frame-to-world transform uses only the rear axle and the fork's dynamic axle (`internal/assembly/frameset.go:250-258`). Seatpost sag moves the saddle, not the frame (`internal/assembly/transfer.go:17-27`).
- **Confirmed: HandGrip does not depend on the seatpost or saddle.** `AttachFront` reads only the frameset's steerer and the frameset's dynamic placement (`bike.go:310-331`). Measured bitwise across five seatposts.
- **Confirmed, and stronger than claimed: the bar's grip offset is one world vector per handlebar**, the same on every frameset, stem, and spacer stack (`internal/parts/handlebar.go:90-96`, measured above).
- **The stated reason is not the one the lines need.** HandGrip is linear in the spacer stack because the stem and bar move rigidly along the steerer and the bar's clamp turn depends on the stem's world heading, which spacers don't change. That holds for any fixed bar orientation rule.
- **Refuted: "only `grip_r` and the hands outcome join both".** Two placement summary figures also join the rear and the cockpit: BRP-to-grip distance and sit-bones-to-grip rise (`bike.go:548-549`, `580-589`). Hand miss distance joins both too. The design's figure list makes every summary scalar a key.
- **Refuted in part: the dependency of `grip_r` is not fixed.** Under `target.hands = fixed` it depends on the frameset and cockpit only. A declaration per figure must be per hand relation, or be the superset.
- **Dependency sets that are not obvious:**
  - **The row's outcome.** Reached against hands out of range needs `grip_r`. Only the three-valued rear outcome (`RearSetup.SaddleStatus`) is a rear fact, and it is not in the figure list.
  - **Upper headset** is a frameset input in code (`MateFrameset` takes it) but affects only the steerer, so no rear figure depends on it. "Frameset" is too coarse a unit; the sets must be over slots and settings.
  - **Spacers that could be added:** steerer limit (a setting today, `compare.Request.MaxSpacersMm`) and the spacer stack, not the stem.
  - **Saddle room at the target height:** rear parts plus the BRP target and saddle-top pitch, so settings and targets belong in the sets.
  - **Stem length, stem angle, spacer stack:** slot values with no geometry at all.
  - **`evaluated` and `row_count`,** if they stay: counts, not figures of a row.

### 3. Can dependency-based skipping change the output?

Not if the engine still computes the following. Each is a case where a skipped cockpit matters.

- **Counts before the cutoffs.** A height-out-of-range frameset contributes one row per cockpit that survives the part filters. The engine can count them without geometry (stems × spacer stacks × handlebars), but only while every combination is a row. Once phase 6b reports incompatible stem, steerer, and bar pairs, the count needs those part-level checks.
- **Counts after the cutoffs.** A cutoff on `grip_r`, hand miss, BRP-to-grip distance, or sit-bones-to-grip rise needs that figure for every height-out-of-range row, even when no such row can reach the output. Skipping is available only when a rear-level cutoff already removes them: the outcome filter, a BRP height miss maximum, or any cutoff on BRP angle miss or saddle room, which drops them by the `NULL` rule.
- **The shown cockpit.** With grouping and no cockpit-level order key or cutoff, the identity tie-break picks the first stem ID at 0 mm of spacers. The engine must still place that one cockpit to report it. This is synthesis Open Question 4, unchanged.
- **Order keys.** Any cockpit-level key (the starting order's `grip_r`) needs every cockpit of every group that can reach the output.
- **Per-group limit and overall limit.** Outcome sorts first and the rear outcome is known after 5 ms of rear fitting, so a group whose rear is height out of range can be skipped whenever its partition or the overall limit is already filled by rows of a better outcome that survive the cutoffs. That requires evaluating better rears first.
- **A tie count,** if Open Question 4 adds one: combinatorial when every order key is rear-level, otherwise it needs the figures.
- **Errors.** Today a failed `AttachFront` or a non-finite metric aborts the whole query (`fit.go:703-711`). The oracle would raise it and a skipping engine would not. No physically plausible input reaches those errors today (the spacer ladder stays inside the steerer's range), so this is Plausible, not Confirmed.
- **`evaluated`.** It must be defined as a row count, not as work done, or skipping changes it.

**Refuted: "the starting query genuinely needs every height-out-of-range cockpit and dependency sets save nothing there."** The starting query keeps one row per frame. Sixteen of the 17 frames have a frameset that is not height out of range, and outcome sorts first, so the 430 height-out-of-range framesets of those frames cannot supply a shown row. With no cutoffs, their counts are combinatorial. Only 1,565,624 of the 2,991,934 setups can affect the output (measured count). The saving needs outcome-first plus the per-frame limit, not the dependency declarations alone. I am not recommending the engine do this; it shows the proposal's own account of point 4 is incomplete in both directions.

### 4. Measurement

Done; see "Measurements". The setup count is confirmed at 2,991,934. The 0.22 s estimate is replaced by 0.195 to 0.200 s measured on one thread, against 1.78 to 1.91 s with `AttachFront` per setup and 0.553 to 0.566 s for today's eight-thread `compare.Rank`.

### 5. What else relies on the short-circuit, and rule conflicts

- **Code: nothing.** The short-circuit is not implemented. `/compare` and `/bike` expand height-out-of-range framesets today, so the proposal is the status quo and every pin holds. Slice 1 becomes a refactor with no pin change, which is what a slice 0 snapshot (synthesis A2) can check byte for byte.
- **Design text that must change (Confirmed, each names the short-circuit or a cockpit-less row):**
  - the worked example's row 6, and "row 6 (no rail figure)": the row now has a stem, spacers, and a rail figure, so the cutoff's result changes;
  - the "Rows" bullet, "Missing figures", and the parenthesis in "Outcome always sorts first" ("a height-out-of-range row has no stem");
  - "No silent drops" (its example is a cockpit cutoff removing every such row) and Alternatives Q6;
  - the "Cost" bullet: "about 5×" and "about 15 million" become right again (14,959,670 measured), reversing synthesis A12's replacement figures;
  - slice 1 ("Add the height-out-of-range short-circuit", and the pin exception), the phase-end review focus list, the Pins bullet, and two Review Criteria items.
- **`docs/TAKE_FROM_V2.md`:** the 6a line. Its section 2.3 sentence needs no change.
- **Synthesis:** A1 shrinks to its levels paragraph, which finding 1 below still needs. Open Question 1 dissolves. Open Question 2 loses its odd case, and "no rows" becomes plain SQL, but it still needs its one sentence. M13's first two bullets and M21's unit problem dissolve. A5, A11, and Open Question 8 are affected by the lines.
- **v2 parity (Confirmed, unrecorded):** v2 had the short-circuit as meaning. Its `HeightOutOfRange` row variant "emits once per frameset without cockpit expansion" (`v2/crates/analysis/src/solve.rs:292-295`). The proposal departs from v2, and the design's Intent says departures are recorded. "Restores TAKE_FROM_V2's inspectable rows rule" overstates it: v2's cockpit-less row satisfied that sentence by carrying its clamped rear.
- **AGENTS.md:**
  - **Physical core against analysis:** the proposal fits better than the design. The short-circuit was a judgment (a height miss isn't worth a cockpit) built into the table.
  - **Report what the query specifies:** holds. Every figure on the row is for the build as placed.
  - **No nulls in readouts:** holds if BRP angle miss and saddle room sit inside the status-tagged case, as the angle and height misses do today.
  - **Inspectable rows:** holds, and the `/bike` link works.
  - **References are not choices:** no conflict. The level bar is a reference, and the lines don't depend on it.
  - **Perf practice (one measured step, no concurrency):** the lines are one such step and remove the need for the pool.

### 6. What the proposal gets wrong or misses

See the findings. In one line each: the skipping machinery is unneeded once the lines exist; the lines need a single definition of HandGrip for the oracle to hold; the dependency claims are wrong for three things; the starting-query claim is wrong; the open choice is about the pool; output volume grows; and one result the design could express is no longer one query.

## Findings

### 1. Point 4 adds a planner the measured numbers don't justify

- **Severity:** medium. **Confidence:** Confirmed for the numbers, judgment for the recommendation.
- **Claim:** dependency declarations, an engine that skips by them, and a declaration test are three new pieces whose whole benefit, once the lines exist, is at most about 0.11 s on the starting seatpost.
- **Evidence:**
  - Fully expanded with lines: 0.195 to 0.200 s. With every height-out-of-range cockpit skipped: 0.092 to 0.097 s (both measured). Every seatpost fully expanded: about 1.0 s (measured).
  - The Overview paragraph already permits any skipping that matches the oracle. Nothing needs to be designed for it to be allowed later.
  - The declaration test cannot fail closed as described. Saddle, handlebar, wheel, and upper headset have one catalog entry each, so "varying a slot outside the set" needs made-up parts, and a too-narrow declaration is caught only if the made-up part happens to move the figure.
  - The skip path is exercised by the oracle test only if the small catalog has height-out-of-range framesets and the generated queries exclude them. Otherwise it passes without ever running.
- **Smallest change:** drop point 4 from the design and the slices. Keep one sentence of physical fact in "The row table and its enumeration": given a frameset, the rear (seatpost, saddle, pitch, BRP target) and the cockpit (upper headset, stem, spacers, handlebar) are placed independently, and only figures measured between saddle and hands join them. That sentence serves the lines, the once-per-level figure computation (pass 5 finding 3), and the help text synthesis M2 asks for. Record skipping as a Deferred Follow-Up with the 0.11 s figure.

### 2. The lines and the brute-force oracle compute HandGrip two ways

- **Severity:** medium. **Confidence:** Confirmed that the values differ; Plausible that it ever changes a result.
- **Claim:** "the oracle stays brute force" with `AttachFront` and an engine on lines cannot give identical output, and the proposal doesn't say which value a row reports.
- **Evidence:**
  - Line and `AttachFront` HandGrip differ by up to 2.34e-13 mm and `grip_r` by up to 1.82e-14 (measured). The design requires "identical output".
  - On today's table nothing flips: no outcome changes, all 902 winners and their order agree (measured). That is a property of this catalog, not a guarantee.
  - If survivors are re-placed with `AttachFront` for the readout, a row is ordered on one `grip_r` and reports another (pass 1 finding 11), and the `/bike` page a row links to classifies with the `AttachFront` value.
- **Smallest change:** one sentence: a row's HandGrip figure has one defining function in the core, evaluated as the zero-spacer point plus spacer stack times the per-millimeter vector, never accumulated. The engine and the oracle both call it; the oracle still shares no enumeration, pruning, or ordering code. A separate core test holds the function to `AttachFront` within a stated tolerance over the whole catalog. Say that the placement drawn for a row may differ from its figures by that tolerance.

### 3. The dependency claims are wrong for three things

- **Severity:** medium if point 4 stays, low if finding 1 is taken. **Confidence:** Confirmed.
- **Claim and evidence:** see check 2. BRP-to-grip distance, sit-bones-to-grip rise, and hand miss distance join rear and cockpit. The row's outcome is not a rear figure; only the rear outcome is. `grip_r`'s set depends on the hand relation.
- **Smallest change:** if any declaration survives, make it over slots, settings, and targets, declare the superset for `grip_r`, and name the rear outcome as its own thing, distinct from the row's outcome.

### 4. "Dependency sets save nothing on the starting query" is false

- **Severity:** low. **Confidence:** Confirmed.
- **Claim and evidence:** see check 3. Only 1,565,624 of 2,991,934 setups can affect the starting query's output.
- **Smallest change:** delete the sentence. Don't build the pruning; finding 1's numbers apply.

### 5. The open choice for Matt is about the worker pool, not the short-circuit

- **Severity:** medium, because it is the decision being put to Matt. **Confidence:** Confirmed.
- **Claim:** "1.9 s without the short-circuit against about 1.2 s today" compares a one-thread prototype with an eight-thread page, both under load.
- **Evidence (measured, same machine, light load):** today's eight-thread `Rank` is 0.55 to 0.57 s. Sequential `AttachFront`, fully expanded, is 1.78 to 1.91 s, the same as today's `Rank` on one thread (1.71 to 1.83 s). Sequential lines are 0.195 to 0.200 s.
- **Smallest change:** put the choice as three options with these numbers. Slice 1 keeps the pool and `AttachFront`: no change in speed, 0.56 s. Slice 1 goes sequential with `AttachFront`: 3.3 times slower, 1.8 s. Slice 1 goes sequential on lines: 2.8 times faster, 0.20 s, with finding 2's rule and a new core function in the slice. This also answers synthesis Open Question 8.

### 6. Output volume and counts grow, and the proposal doesn't say so

- **Severity:** low. **Confidence:** Confirmed.
- **Evidence:** an ungrouped, unlimited query returns 2,991,934 rows on the starting seatpost, not 1,353,830, and 14,959,670 with every seatpost, not 9,654,070. "Every height-out-of-range row" is 1,638,598 rows, not 494. The starting query's height-out-of-range count reads 1,638,598.
- **Smallest change:** note it under synthesis Open Question 3 (what bounds the output), whose numbers change, and reverse A12's cost figures.

### 7. One result the design could give is no longer one query

- **Severity:** low. **Confidence:** Confirmed.
- **Claim:** "every cockpit where the height is reached, one row per frameset where it isn't" was the design's default result. Grouping applies to every row alike, so under the proposal it takes two queries. To get one row per frameset and rear, the grouping must also list every non-cockpit slot, and a slot added to the catalog later changes what a saved grouping means.
- **Smallest change:** say so beside point 3, as an accepted cost. No new clause.

### 8. Smaller points

- **Severity:** low. **Confidence:** Confirmed.
- **"True unknowns":** reword as in check 1.
- **Presence rule:** pass 1 finding 6's test (a figure's presence depends only on the outcome and the query) is still needed, and the no-BRP-target case still needs its sentence. The tie rule alone is not all that remains.
- **Record the departure from v2's row shape** in the design's Alternatives, with the reason.
- **Open Question 4 is untouched,** as the proposal says. On the starting order it does not bite, since `grip_r` picks the cockpit; on a height-out-of-range frameset grouped under a rear-level order it shows the first stem ID at 0 mm.
