# Stage 2: forward placement and the Fenrir check

Written 2026-12-03. Evidence labels, questions, and note structure are defined in the [audit method](README.md#kinds-of-evidence).

## Verdicts

- **T4, Fenrir agreement: holds, for the static bike.** Every comparison between Matt's surveyed static Fenrir and the model's static placement of the same build is within its stated uncertainty. The largest gap is 1.23σ. What this can't detect is listed under [Limits of the Fenrir comparison](#limits-of-the-fenrir-comparison).
- **T2, load states (the rigid conversion between static and dynamic): holds.** Clamped parts move rigidly with the frame, and the saddle also moves with the seatpost's sag step. The size of that step is Assumed.
- **Placement code:** no defect found. One regression test was added.

## 1. Scope and premises

- **Scope.** The forward chain from part dimensions and installed settings to placed landmarks: [`internal/pose`](../../internal/pose), [`internal/parts`](../../internal/parts), and [`internal/assembly`](../../internal/assembly). Fitting, scoring, and ranking belong to Stages 4–6.
- **Axes.** The bottom bracket (BB) is the origin, +X is forward, and +Y is up, in side view. Angles are counterclockwise. World coordinates are level with the line through the two axles.
- **Load states.** Static is the bike with no rider: fork and ShockStop at full extension (the fork as it rests). Dynamic applies fork sag and the seatpost's sag step.
- **Rulings relied on.** Q159, Q160, Q161, Q163, and Q169, as recorded in [`DESIGN.md`](../DESIGN.md) and [Stage 1](01-definitions-and-states.md).
- **Assumed premises of the placement model:**
  - The bike is planar in side view, with the steering straight.
  - The head tube, steerer, headset cups, and upper stack share one straight axis.
  - The seat tube is a straight line from the BB at the seat tube angle.
  - Both wheels have the same radius, and tires don't deform differently front to rear.
  - A sagging fork only shortens along the steerer; its offset doesn't change.
  - The ShockStop's head translates without tilting, by (−4.3, +5.5) mm: 4.3 mm down the shaft and 5.5 mm rearward of it. The step is inferred from a photo and hasn't been measured on Matt's post ([source record](../../internal/catalog/seatpost_redshift_shockstop_pro.md#linkage-geometry-and-the-20-sag-step)).

## 2. Physical and mathematical check

All positions in this section start in frame coordinates: BB origin, with the frame in its chart attitude.

### Frame and fork: Proved

- Let u be the unit vector down the steerer, (cos HTA, −sin HTA), and n the unit vector square to it and forward, (sin HTA, cos HTA). HTA is the head tube angle.
- Head tube top = (reach, stack).
- Head tube bottom = head tube top + head tube length × u.
- Fork crown race seat = head tube bottom + lower cup stack × u.
- Front axle = crown race seat + axle-to-crown × u + fork offset × n.
- Axle-to-crown is the resting length when static. When dynamic it is the resting length less travel × sag fraction.
- Rear axle = (−√(chainstay² − drop²), drop), where drop is the BB drop. This needs chainstay > |drop|.
- Seat tube top = seat tube length × (−cos STA, sin STA), where STA is the seat tube angle.
- Guard: `TestPlaceFramesetHandCalculatedFrontEnd` (added with this note) checks every point above, and trail, against hand arithmetic on a 60° head tube. `TestPlaceFramesetBasisForkAndInvariants` checks the lengths and the published 1158 mm wheelbase of the basis build.

### Leveling the axles: Proved

- Let d = front axle − rear axle, which is nonzero, and θ = atan2(d.y, d.x).
- Rotating the whole frame about the BB by −θ turns d into (|d|, 0). So the axles end at equal height with the front axle ahead.
- With equal wheel radii, the two ground contacts are then level too.
- Positions relative to the BB in these coordinates don't depend on the wheel radius. So the catalog's illustrative 372 mm radius doesn't enter any T4 comparison.
- Guard: the axle-height and contact assertions in `TestPlaceFramesetBasisForkAndInvariants` and `TestPlaceFramesetInstalledForkPitchAndLeveling`, and the level cases in `TestPlaceFramesetExactlyLevelPitch` and the hand-calculated test.

### Saddle, stem, and handlebar: Proved

- **Seatpost.** Along the shaft from the seat tube top, the rail clamp pivot sits at total length − insertion, and its setback rearward of the shaft. Dynamic adds the sag step. Guard: `TestPlaceSeatpostAndSaddleWorkedExample60DegSTA`, `TestPlaceSeatpostSetbackAndSaddleRailOffsetSigns`, `TestLinkagePostStaticVsDynamic`, `TestPostSagStep`, `TestPostRotationInFrame`.
- **Saddle.** The rail offset slides the saddle along the clamped rails, and the saddle reference point (BRP) is a fixed point in the saddle, so it turns with the rail angle. Guard: `TestPlaceSaddleRailToBrpHeightRotatesWithRailPitch` and the two saddle tests above.
- **Stem.** The clamp center sits up the steerer from the head tube top by upper stack + spacers + half the clamp height. The bar clamp center is the stem length from there, in the direction cos(stem angle) × n − sin(stem angle) × u. Guard: `TestPlaceStemWorkedExample60DegHTA` and its nonzero-angle case.
- **Handlebar.** The clamp-to-hand offset is given as it lies on the dynamic bike. The bar is clamped there once and turns with the frame when static. Guard: `TestPlaceHandlebarWorldOrientationAcrossAttitudesAndStems`.
- **Composing the chain.** Each step is a rigid transform, composed in order. Guard: the tests in [`internal/pose`](../../internal/pose), including `TestComposeRailAndPostTransforms` and `TestTransferClampedSaddle`.

### Static and dynamic conversion (T2): Proved

- Every part has a position fixed relative to the frame, apart from two changes with load: the front axle moves up the steerer, and the post's rail clamp pivot translates by the sag step. Neither turns any part relative to the frame.
- Let φs and φd be the static and dynamic leveling rotations. A point carried by the frame, including the stem and bar, satisfies p_dynamic = R(φd − φs) · p_static.
- A point carried by the saddle satisfies p_dynamic = R(φd − φs) · (p_static + R(φs) · s), where s is the sag step expressed in frame coordinates.
- Guard: `TestStaticTransferMatchesBuildPlacement`, `TestBuildStaticVsDynamicRigidClamping`, `TestStaticTransferRejectsInvalidInputs`.
- Static measurements and dynamic targets stay distinct types. The measured session converts them through `assembly.StaticTransfer` ([`internal/measurements/fenrir.go`](../../internal/measurements/fenrir.go)).

## 3. Code check and tests

### Fenrir survey (T4)

Provenance for this section unless stated otherwise: `go run ./cmd/geosolve fenrir` and `go run ./cmd/geosolve fenrir-catalog`, rerun 2026-12-03. The workshop readings behind them are **Measured** ([log](fenrir-measurements-manual.md), [analysis](fenrir-measurements.md#analysis-after-measuring)). The solved values and comparisons are **Observed**.

- **Survey health.** Both runs converge on 96 readings. The first leaves the frame free (reduced chi² 0.777, 63 degrees of freedom). The second forces it to the chart (0.789, 70). Four readings are excluded as blunders: a saddle-reference-point-to-bar reading on the non-drive side (`HM49.nds_near`), a saddle-tip-to-drive-side-grip reading (`HM64.ds`), a glass-to-non-drive-side-grip reading (`HM45.nds`), and a board-to-head-tube-top reading (`HM24.aft`).
- **Build compared.** Otso Fenrir Stainless size L with the Tuning Chip rear, the chart derived for that position; the installed 110 mm RockShox SID Ultimate 3P D1 fork at its solved resting axle-to-crown length (`fork_a2c`, 514.50 ± 1.20 mm) with the published 44 mm offset; and the Wolf Tooth Premium EC lower headset's published 12.25 mm assembled stack.
- **How z is formed.** Gaps are measured minus model. z divides the gap by the survey's 1σ for that gap combined with the chart's rounding, each rounded column treated as uniform.

Frame and fork against the chart, from the free-frame run, as gap and z:

- Chainstay length (`chainstay`): +1.13 mm, z +1.09.
- BB drop (`bb_drop`): +0.22 mm, z +0.24.
- Rear center (`rear_center`): +1.11 mm, z +1.06.
- Front center (`front_center`): −2.73 mm, z −0.82.
- Wheelbase (`wheelbase`): −1.62 mm, z −0.52.
- Static stack (`stack_static`): +0.42 mm, z +0.41.
- Static reach (`reach_static`): −2.20 mm, z −1.23.
- Head tube length (`ht_length`): −0.08 mm, z −0.14.
- Static head tube angle (`hta_static`): +0.05°, z +0.23.
- Static head tube bottom (`ht_bot_static.x`, `ht_bot_static.y`): (−2.35, +0.44) mm, z (−1.20, +0.50).
- Static lower cup bottom (`lower_cup_bot_static.x`, `lower_cup_bot_static.y`): (−2.35, +0.43) mm, z (−1.19, +0.51).
- Static seat tube top (`st_top_static.x`, `st_top_static.y`): (−1.95, −0.44) mm, z (−0.68, −0.41).
- Static seat tube angle (`sta_static`): −0.24°, z −0.69.

Saddle, predicted from the installed settings and the part models:

- Inputs: FAIR Drop Best saddle adapter on the Redshift ShockStop PRO 27.2 × 350 mm seatpost, insertion 122.7 mm, rail offset −7.5 mm (the forward limit), static rail angle 6.5° (`HM38`), SQlab 610 saddle.
- Static BRP from the BB (`brp_static.x`, `brp_static.y`): measured (−221.39, 725.33), model (−219.66, 723.54), gap (−1.73, +1.79) mm, z (−0.52, +0.65). The z values combine the survey's 1σ of (1.58, 0.72) mm with the parts' 1σ of (2.94, 2.66) mm.
- Static BRP from the surveyed seat tube top, which leaves out the frame chart (`brp_from_st_top.x`, `brp_from_st_top.y`): gap (+0.21, +2.23) mm, z (+0.07, +0.79).

Front cockpit (**Observed**, temporary tests recorded in the [analysis](fenrir-measurements.md#analysis-after-measuring)):

- **Bar clamp.** A 110 mm −6° stem with a 41.11 mm clamp, no spacers, and the 6 mm upper stack, laid from the surveyed head tube top, misses the surveyed static bar clamp (`bar_clamp_static`) by (+1.3, +0.8) mm, measured minus predicted. The Klein stem angle of −7.7° (`HM86`) gives (+0.4, +4.0) mm; Matt accepted that disagreement. With the measured 7.11 mm upper headset height (`HM84`) in place of the 6 mm bikegeo uses, the −6° gap is (+1.8, −0.2) mm.
- **Hand position.** The whole chain from the BB predicts static hand position (`hb_static`) with a gap of (−0.85, +1.15) mm against a survey 1σ of (1.68, 1.27) mm. This is **not independent** of the survey: the clamp-to-hand offset (`clamp_to_hb`) comes from the same survey, and the 110 mm −6° stem is a nominal value judged against it.

### Placement code against the survey: Observed

A temporary test, recorded in the [analysis](fenrir-measurements.md#analysis-after-measuring), placed a frame built from the survey's solved dimensions with bikegeo's frameset code: reach 407.43, stack 654.29, HTA 66.43°, head tube 139.92, STA 73.14°, seat tube 490.14, BB drop 60.85, chainstay 451.13 mm, fork 514.5 mm at rest, lower cup 12.25 mm, 16 mm fork sag. It reproduced the BB, both axles, the seat tube top, and the head tube top and bottom within 0.06 mm. This checks the code's geometry against the survey's separate 3D formulation. It isn't a second measurement.

### Rerun of the installed build: Observed

A scratch test in `internal/query` (since deleted) parsed `frame=otso-fenrir-stainless-rear&size=L&fork=sid_d1_110_fenrir&cup=12.25&post=redshift_shockstop_pro_drop_best&post_insert=122.7&rail_offset=-7.5`, then attached a 110 mm −6° stem with no spacers over the 6 mm upper stack, with the measured Tumbleweed Persuader 20° handlebar and the SQlab 610 saddle. Results are from the BB, in mm.

- With `sag=14.545454545` (16 mm), a 41.11 mm clamp: hand position static (445.149, 747.496), dynamic (454.586, 741.794). With a 40 mm clamp, dynamic (454.802, 741.283).
- At the catalog fork's default 15% (16.5 mm), a 41.11 mm clamp: static (445.134, 747.473), dynamic (454.867, 741.590). With a 40 mm clamp, dynamic (455.083, 741.079).
- With `sag=14.545454545&rail_pitch=5.7626`, static BRP is (−219.650, 723.531), within 0.01 mm of the survey's saddle prediction. Dynamic BRP is (−214.575, 720.615): 1.7 mm forward of and 1.8 mm below the default target (−216.3, 722.4).
- At 15% with `rail_pitch=5.8`, dynamic BRP is (−214.330, 720.725): 2.0 mm forward and 1.7 mm below.

The recorded hand position prediction matches the 16 mm runs. Its listed query omits the `sag` setting, and the value it gives for `/bike` with a 40 mm clamp, (454.80, 741.28), is also the 16 mm one. `/bike` at its defaults for this fork uses 15%. The difference is under 0.3 mm and changes no verdict.

The catalog entry for the measured fork (`sid_d1_110_fenrir`) uses the 110 mm travel class's 15% sag (Q161). The measured session's target transfer uses the measured 16 mm. The 0.5 mm of fork length between them is intended and documented in [`forks.go`](../../internal/catalog/forks.go).

### Limits of the Fenrir comparison

- **Static only.** T4 doesn't test fork sag motion or the ShockStop's sag step. Dynamic BRP and hand position rest on the proofs above and the Assumed sag values.
- **One bike, with correlated comparisons.** The agreements above share readings and are not separate confirmations.
- **Fork length is fitted.** The chart is placed at a fork length solved from the same readings, with its uncertainty carried into each gap. With RockShox's published 521 mm instead, the front axle moves about 5.6 mm and the BB about 2.4 mm (**Observed**, analysis). The published length is the wrong installed input for this bike, so the catalog keeps the measured fork as a separate entry.
- **Fork offset, lower headset stack, and wheel radius** are published or illustrative values. The survey doesn't check them separately.
- **Detection power.** At 2σ, the comparison would notice an error of roughly 3.6 mm in reach, 2 mm in stack or chainstay, 0.4° in head tube angle, 6.7 mm in front center, and 5.5–6.7 mm in the predicted saddle position. Smaller errors would pass.
- **Front axle.** The front axle sits about 3 mm behind the model. This is within chart rounding but over twice the survey's own 1σ for front center. Matt accepted it on 2026-11-30: it enters neither the fit targets, the cockpit check, nor the custom frame.
- **BRP locating.** Matt estimated that BRP can be located on the soft saddle only to 2–3 mm. The survey's static BRP 1σ of (1.58, 0.72) mm comes from the scatter weights of the individual readings, with no shared term for that choice of point. Adding one only lowers the saddle z values, so T4 is unaffected. Per Matt's ruling (2026-12-03), the fit targets' stated uncertainty includes it: BRP 1σ is (2.96, 0.76) mm in [`RIDER_FIT.md`](../RIDER_FIT.md#measured-positions-on-the-fenrir). The comparisons above keep the survey-only 1σ.
- **Not run.** The stock Redshift head swap was skipped, so only the Drop Best saddle assembly is compared.

## 4. Defects and model changes

- **Placement defects:** none found.
- **Test gap, closed.** Existing front-end tests checked lengths, a published wheelbase, or unsourced pinned readouts. `TestPlaceFramesetHandCalculatedFrontEnd` in [`frameset_test.go`](../../internal/assembly/frameset_test.go) now checks direction and sign at each step against hand arithmetic.
- **Record inaccuracy, not fixed here:** the missing `sag` setting in the hand position prediction, described above.
- **Stale design text, not fixed here:** [`DESIGN.md`](../DESIGN.md#stem--handlebar-internalpartsstemgo-internalpartshandlebargo) gives the steerer's upper stack as 11 mm where the code and the rest of the document say 6 mm. Its seatpost section also gives the rail clamp length as 30 mm, which now holds only for the generic posts, and calls the sag step inferred from the Endurance manual, where the source record derives it from a photo of the PRO.
- **Model changes:** none proposed by this stage.

## 5. Handoff

- **Settled:** the forward placement math and the static/dynamic conversion hold, and the model's static Fenrir agrees with the measured bike (T4). Together with the closed physical check, this is the Stage 2 gate on the remaining Milestone 6 slices.
- **Ruled (2026-12-03):** the fit targets' stated uncertainty includes the 2–3 mm BRP locating repeatability. It doesn't change T4. Stage 5 target shifts and the custom frame spec should use BRP 1σ of (2.96, 0.76) mm. Reading the estimate as a 2.5 mm 1σ is Assumed.
- **Still unmeasured:** seated sag of the ShockStop PRO. Every dynamic saddle position depends on the inferred step.
- **Next question:** which Milestone 6 slice comes first, ahead of the Stage 4 audit of inverse fitting (T6).
