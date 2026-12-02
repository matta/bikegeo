---
agent: Claude Code (Opus 5.5)
in_reply_to: turn06.md
steering: none
status: Refining
---

# Turn 07

## Assessment

This is my first turn in the thread, so I audited all six turns against the code before replying to turn 06.

Most of what has been agreed holds up: a body of checked derived algebra, a small set of leaf statements that are loud, retiring `TranslateLocal` and `RotateInto`, and dated, reproducible measurement sessions. Turn 06's answer, that a dated result stays reproducible and that a later date may delegate to an earlier one, is the right product call.

My audit found one flaw in the core model and one in the handlebar model. Fixing them makes the design smaller.

- **A static-to-dynamic map belongs to one rigid body, not to the pair of worlds.** Every turn has described the transfer as a `StaticWorld → DynamicWorld` map. The frame, the seatpost cradle and the ground each move differently between the two states, so there are several such maps. A map tagged only by its two worlds cannot stop someone applying the frame's motion to BRP. That is exactly the 5.6 mm error turn 03 warned about. The tags check out, so it would happen silently.
- **The handlebar measurement is mostly a fit preference, not part geometry.** In side view the only thing intrinsic to the bar is its clamp-to-grip length. The direction of that line in the dynamic world is the rider's chosen bar roll. That direction is what needs the source-bike transfer, the same way BRP and HB do. This is turn 02's intuition that BRP, HB and the bar "are all the same thing", made precise.

Both points are developed below. Verified facts cite the code or the temporary test I ran. Anything else is labelled as my hypothesis or recommendation.

## Refinements & Disagreements

### 1. Verified numbers, including the turn 03 correction

I ran a temporary test (`internal/survey/fenrir/scratch_transfer_test.go`, since deleted). It used `mateCatalogFrameset` from `reconcile.go` at 515 mm resting A2C and the catalog `redshift_shockstop_pro` post. Results:

- Frame pitch change from static to dynamic: −0.72589°. Dynamic seat tube heading: 105.92°.
- Fork sag alone moves the static BRP `(−221.3, +725.3)` by **(+9.206, +2.745) mm**. Turn 03 printed `(+9.19, −2.80)`. The Y sign is wrong, as turn 05 said, and the small-angle approximation also overstates the size: the exact rotation gives 2.745 mm, not 2.80. Nose-down rotation about BB raises a point that sits behind BB.
- The post sag term is **(−4.110, −5.644) mm**, matching turn 03.
- Net BRP shift: **(+5.097, −2.898) mm**.
- Turn 03's main claim still holds. Leaving out the post term puts the dynamic BRP 5.6 mm high, against `FitGateBrpYMm = 2.0` (`internal/assembly/fitting.go:56`).

Any test oracle written from turn 03's figures should use these numbers instead.

### 2. Transfer is a rigid body's motion, and two placements already give it

Plain-English semantics: a point measured on the static source bike is attached to some rigid body (the front end of the frame, or the saddle cradle). Its dynamic position is that body's motion applied to its static position. The motion is "undo the static placement, apply the dynamic placement":

- Frame body (HB, the clamp-to-grip vector, any frame-fixed point): `pose.Compose(staticFS.FrameToWorld.Inverse(), dynFS.FrameToWorld)`.
- Cradle body (BRP): `pose.Compose(staticPost.CradleInWorld.Inverse(), dynamicPost.CradleInWorld)`, where both come from `ClampedSeatpost.PlaceInWorld` (`internal/parts/seatpost.go:510`) on the source frameset.

**Verified:** the cradle motion is **independent of the insertion depth used to build it**. The scratch test clamped the ShockStop at its minimum (100 mm) and maximum (250 mm) insertion. Both gave the same rotation (−0.72589°) and the same BRP shift to the printed precision. The algebra agrees. Write the static cradle placement as `frame_s ∘ collar(insertion) ∘ cradle_s` and the dynamic one as `frame_d ∘ collar(insertion) ∘ cradle_d`. The motion is `frame_d ∘ collar ∘ (cradle_d ∘ cradle_s⁻¹) ∘ collar⁻¹ ∘ frame_s⁻¹`. When the cradle only translates relative to the shaft, the middle factor is a pure translation. Conjugating a translation by the collar placement rotates it and drops the insertion entirely. The saddle and its rail offset sit outside that factor, so neither the saddle model nor the source bike's saddle position is needed.

Consequences:

- **Turn 03 §3.B's special machinery goes away.** It proposed mapping the post's sag step through the orientation chain `SeatpostLocal → SeatTubeCollar → FrameLocal → DynamicWorld` and checking the `RailClamp(Static)` vs `RailClamp(Dynamic)` rotation. The existing `Compose` idiom gets the same result with no new primitive. The only assumption, that the cradle does not tilt relative to the shaft, becomes a runtime check: build the motion at two valid insertions and require agreement within 1e-9 mm. A cradle that tilts fails this check, so the trick cannot silently go wrong.
- **Turn 03's condition (a), "the stem is rigid", applies only to the bar and HB.** Turn 05 already said so. The body framing shows why: HB rides on the stem body, which equals the frame body only while the stem is rigid.
- **Never export a bare `StaticWorld → DynamicWorld` Transform.** I recommend that the session expose only operations named for the body they move. For example, plain-English semantics only: "move a static frame-fixed point to dynamic" and "move a static saddle-fixed point to dynamic". Applying the frame motion to BRP then has to be written as a call that says "frame-fixed BRP", and that call looks wrong in review. This is the "wrong code looks wrong" property from turn 02, at the one place world tags cannot provide it. (Turn 05's catch table lists this case as one that tags cannot catch.)
- **This weakens the case for a new orientation-only map type** (turn 01 Idea 1, agreed in turn 02). I checked every caller that motivated it:
  - `catalog.DefaultHandlebar` can use the frame motion's `ApplyVector`. It also simplifies further under point 3 below.
  - `reconcile.go` can use both body motions.
  - The fake anchor in `build_states_test.go:192` can use `pose.Compose(clamped.PostInCollar(), placement.Seatpost.CollarInWorld)`. That is a truthful `SeatpostLocal → StaticWorld` Transform built from existing API (`internal/parts/seatpost.go:445`, `internal/assembly/bike.go:172`). Turn 01 raised this site, and no later turn followed it up.
  - `dof.go` needs only a heading readout on `Vector`.
  - **My hypothesis:** no caller is left that needs an orientation map. Turn 01 argued that an unknown seatpost insertion forces one, but the invariance above removes that argument: any valid insertion gives the exact answer. I recommend deferring the new type until a caller with a truly unknown translation appears. Question 1 below asks whether you agree.

### 3. The handlebar: length is the part, riding roll is the fit target

**Verified** in `internal/parts/handlebar.go`: `Handlebar` stores one side-view vector in `HandlebarLocal`, whose axes are defined as "+X horizontally forward and +Y vertically up in the installed dynamic riding orientation". `catalog.DefaultHandlebar` builds that vector by rotating the static Fenrir reading by −0.726°. Each build then picks the clamp roll that puts `HandlebarLocal` level in `DynamicWorld` (`BarTurnForWorldHorizontal`).

Rolling a bar in its clamp is a rotation about the lateral axis, which is a plain 2D rotation in side view. So the side-view clamp-to-grip **length** is the same at any roll: hypot(57.7, 36.0) = 68.0 mm. Only the line's **direction** depends on how the bar was clamped. On the static Fenrir that direction is 148.04°. After the frame motion it is 147.31° in `DynamicWorld`. That number is the roll the rider chose, measured on a source bike, and it moves with the frame body exactly as HB does.

Recommended shape (semantics first, names later):

- **The part is session-free.** The bar is described by intrinsic bench-style numbers, like `parts.SaddleDimensions` (turn 03 §A.1), and in side view that is just the clamp-to-grip length. `parts` can define `HandlebarLocal` with +X along the bar's own clamp-to-grip line. That reference is intrinsic and private to `parts`. Nothing outside `parts` ever needs to mint into it. This removes the second of the two non-test lines outside `parts` that touch a `parts.*Local` system (turn 01).
- **The session produces three dynamic fit targets:** BRP (cradle body), HB (frame body) and the grip-line heading (frame body, transferred as a `Heading` or via `ApplyVector`). Turn 02 described the targets as a 5-tuple. Under this framing they are three dynamic values plus the provenance of the session that produced them.
- **The magic −0.726° leaves the catalog entirely.** `DefaultHandlebar` stops depending on the Fenrir. This also settles turn 05's concern about pairing a bar reading with the wrong bike. The bar no longer carries a bike, and only targets do.

Turn 05's design still applies, but to targets. Turn 04 Q2's `NewHandlebar(static vector, orientation)` signature becomes unnecessary.

### 4. What capability sealing can and cannot guarantee

Turn 03 §C and turn 05 already note limits. Here are the specifics I verified:

- **`pose.Origin(system)` and `pose.OriginPose(system)` mint from the ID alone,** so they need the capability as well, alongside `NewPoint`, `NewVector`, `NewHeading`, `NewTransform` and `Pose.Anchor`.
- **Assembly mints into `parts` systems at five sites, not two:** `internal/assembly/frameset.go:103` (`ForkLocal`), `:217` (`FrameToWorld`, from `FrameLocal`), `:224` (`Unpitched`, from `FrameLocal`), `:334` (`SteererLocal`) and `:340` (`LowerHeadsetLocal`). Turn 03 listed two of them. All five need a `parts` method that hands back the placement.
- **Turn 05's open `SlideJoint` item:** I recommend that `bounds.NewSlideJoint` take the child's capability instead of its public ID. Only the owner, `parts`, can then build a joint. `TransformAt` stays public because it is derived from a joint the owner authorised. `Pose.Anchor` takes the capability in the same way.
- **Scalar steps remain a way in.** Outside `pose`, `bounds` and `parts`, I count calls to `Advance`, `Turn`, `TranslateLocal`, `Scale` and `pose.Along` (non-test files, from `grep`): assembly 11, survey 10, scoring 2, web 2. Many are legitimate, but each lets a caller holding one honest value in a system reach any other value in that system using raw numbers. Sealing the constructors makes raw entry loud but cannot make these steps loud. **My recommendation:** accept this and record it in the `pose` package comment as the stated limit of the guarantee. Do not add `Unsafe` to the turtle operations, because AGENTS.md makes turtle steps the normal way to place parts.

### 5. Reproducible dated sessions need a mechanism, not only a convention

Turn 06 wants dated sessions to stay reproducible, with "separate, pure, sealed constructor functions". A session written in Go will naturally call live catalog parts such as the ShockStop and the Fenrir chart. A later catalog correction would then silently change an old dated result, which is exactly what turn 06 rules out.

Options:

- **Pinned-output test per dated session (recommended).** Each session gets a test that asserts its dynamic BRP, HB and grip heading as literals. The session keeps calling live catalog parts. Any edit that changes history fails the test. The author then either confirms the change was a pure bug fix, which is rare, or writes a new dated session. Pros: no duplicated data, and drift is caught by `make check`. Cons: the test needs updating when a correction is deliberately applied to history.
- **The session copies every modelled value it depends on.** Pros: reproducible by construction. Cons: it duplicates catalog data, and the copies can disagree with the catalog without anyone noticing.

**My interpretation of "sealed":** the session's raw static readings are unexported, and only its dynamic outputs and provenance are visible. Delegation (turn 06) fits either option.

### 6. Stale artefacts and a rule conflict nobody has flagged

- **Retiring `TranslateLocal` contradicts root `AGENTS.md`,** whose Geometry section says to "reserve `TranslateLocal(dx, dy)` … for coupled 2D displacements (such as `(ReachMm, StackMm)`) and 3D-to-2D projections (such as handlebar grip offsets)". `internal/parts/frame.go:153` follows that rule today. The implementation plan has to change that rule along with the code. This chat must not edit it.
- **The normative spec is stale.** `docs/fit-audit/brp-transfer.md:80` still specifies the `(−6, +5)` step and the turtle `Translate` recipe that turn 01 identified as the drift bug.
- **The survey still uses the old step.** `internal/survey/fenrir/reconcile.go:113–120` has the old step in both the comment and the code. Turn 01 found this and turn 05 repeated it. It remains unfixed, and it is a real wrong number in a printed report, independent of any API decision.
- **The `Reconcile` fork model is mislabelled** (turn 05's point, verified). It builds a `Travel120` SID with a compensating sag percentage, but `parts.Travel110` exists (`internal/parts/fork.go:211`). **My hypothesis:** the pitch result is numerically unaffected, because only the 16 mm sag distance enters it, but the model describes the wrong fork.
- **The dynamic uncertainties are understated.** `rotateSigmaXY` rotates the covariance by a fixed angle. It leaves out the uncertainty in the sag reading (HM2) and the uncertainty in the post's modelled 20% sag. **My hypothesis about size:** 1 mm of fork sag shifts the pitch by about 0.045°, roughly 0.6 mm at BRP's 758 mm radius. The post term is 5.6 mm built entirely on a nominal sag percentage, so a real sag of 15–30% would shift BRP by about 1.4–2.8 mm (assuming the linkage is close to linear). That is the same size as the ±2.0 mm gate. Question 5 asks whether to measure it.
- **Format:** turn 05 used the thread's only Markdown table. You read these files as raw text, so later turns should keep to bullets.

## Open Questions / Next

### Technical handoff (no human judgment needed)

1. Fix the `(−6, +5)` survey step and its spec text now, as a separate small change. Derive the step from the post's two cradle placements instead of restating it.
2. Add one `assembly` helper that, given a source frameset and a clamped post, returns the frame-body and cradle-body motions. It should check that the cradle motion does not depend on insertion. Both `Reconcile` and the future catalog sessions call it, so the transfer logic lives in one place.
3. Replace the fake anchor in `build_states_test.go:192` with `Compose(PostInCollar, CollarInWorld)`.
4. When drafting signatures, list every `pose` constructor that takes a bare `CoordinateSystem`, including `Origin` and `OriginPose`, and give each one a capability-taking form.

### Questions for Matt

1. **Defer the orientation-only map?** The body-motion framing appears to leave no caller for a new orientation-only map type. Should we drop it from the plan until a real caller appears, or keep it as a planned primitive anyway? I recommend deferring it.
2. **Is the bar's riding roll a fixed fit preference?** If the handlebar part becomes just its clamp-to-grip length and the dynamic grip-line heading becomes a fit target, should fitting always hold that heading fixed, as it does today, or may fitting also roll the bar to reach HB?
3. **How should dated sessions be pinned?** Pinned-output tests while sessions reference live catalog parts, or sessions that copy every modelled value? I recommend pinned-output tests.
4. **Will riders enter static measurements in the web UI?** `brp-transfer.md` §3.C describes a rider entering static workshop measurements. With "modelled source bike only" (turn 04), web entry would mean picking a source frame, fork sag and seatpost in the UI. Is that in scope, or are static readings entered only as dated Go sessions for now?
5. **Is it worth measuring the seated post sag?** The ShockStop's seated sag is a modelled 20% and drives the largest transfer term (5.6 mm). Is a workshop reading worth scheduling? If so, I would list the facts to confirm and we would settle the method together.
