# Fenrir physical check

Status: Active. Rewritten 2026-11-28 as three sessions and ready for measurement.

## Purpose

This check measures Matt's Otso Fenrir to answer three questions:

1. **Where does Matt sit and hold the bar today?** Session 1 measures the saddle reference point (BRP) and the hand point (HB) on the bike as ridden. These positions become his measured fit targets.
2. **Can `bikegeo` predict a real bike from its parts?** Session 2 puts the stock head back on the Redshift post. The catalog models the stock post, unlike the Drop Best. The model then has to predict where the saddle lands from the frame, the post, and the saddle alone. The session also checks the frame and cockpit. Every seatpost model, rigid or suspension, goes through the same placement code, so this session checks that code for other posts too.
3. **What are the stem and headset dimensions?** Session 3 takes the stem off the bike and measures the parts that aren't marked or visible.

The Drop Best stays out of the model. Session 1 measures the saddle directly instead of predicting it, so errors in modeling the adapter can't affect any result. Its [modeling plan](redshift-drop-best-plan.md) is shelved.

All three sessions fit in one workshop day, in order: Session 1, swap the post head, Session 2, Session 3, then restore the riding setup.

## Recording

- Every reading has an ID of the form `HM1`, `HM2`, and so on. IDs are unique and never reused.
- Record readings in [`fenrir-measurements-manual.md`](fenrir-measurements-manual.md) under the same ID, with the date. This plan says how to take each reading and what to expect; the manual holds the values.
- Record the raw number as read, before any subtraction. For a reading marked **×3**, record all three as R1, R2, R3.

## Conventions

- **Static state.** No rider is on the bike, and the fork and seatpost are fully extended. Leave the RockShox SID 110 installed.
- **Tuning Chip.** The rear dropout Tuning Chip is in its rearmost position (450 mm chainstay). Leave it there.
- **Coordinates.** The origin is the bottom bracket axis (BB). X points forward, Y points up, and both are measured on the leveled bike in its center plane.
- **The BB point.** A Hollowtech crank has a round plastic cap screwed into the end of the axle, at the center of the non-drive crank arm. The center of that cap, called the crank cap below, lies on the BB axis. If the cap is open in the middle, stick masking tape across it and mark its center, measuring from the cap's rim on opposite sides. Use the crank cap as the start of every tape reading from the BB and as the hanging point of the BB plumb string. Rotate the cranks so the arm and pedal don't block a string or tape.
- **Tape readings.** A tape's sliding hook has 0.5–1.5 mm of play. For every point-to-point tape reading, hold the 100 mm mark on the starting point and subtract 100 mm afterward.
- **Side offsets.** A tape between two points at different distances from the center plane reads long. From the crank cap, about 85 mm out, to a point on the center plane 750 mm away, the error is about 5 mm. The readings note which offsets to record. Part C uses `in-plane distance = √(tape² − Δz²)`, where Δz is the difference between the two points' side offsets.
- **Horizontal positions.** Run a strip of masking tape along the floor under the bike, parallel to it. Hang a weighted string from each landmark and mark the tape where the weight points; one of these marks is the BB mark. Measure from the BB mark to each other mark along the strip.
  - The strings must clear the tires, fork, and frame. Hang each from a ruler or square taped to the landmark and sticking out sideways, square to the bike. A sideways offset doesn't change the fore-aft position.
  - The floor under the strip only needs to be flat, not level. A 1° slope changes a 700 mm distance by about 0.1 mm.
- **Centers of holes.** Don't estimate the center of a hole or socket by eye. Measure to its two opposite edges and average.
- **Repeat readings.** Readings marked **×3** dominate the uncertainty of a result. Rehang the string, or reposition the tape or level, before each one.
- **Level readings.** Take each reading of the long level twice, flipping the level end-for-end between them, and average. Flipping cancels any error in the vial.
- **Angles are spot checks.** No result depends on a Klein gauge reading. Each angle the analysis needs is either worked out from lengths, or barely affects its result. Klein readings confirm those results.
- **Expected values.** The catalog models the middle Tuning Chip. The expected values below are those middle-chip model values hand-adjusted for the rear chip: about 10 mm more chainstay, and the frame tipped about 0.2° nose-up. They're meant only to catch gross misreadings. Part C recomputes every prediction once the catalog models the rear chip; see the [Active Roadmap](../DESIGN.md#7-active-roadmap).

## Leveling the bike

Level the bike so the line between the two axle centers is horizontal. Leveling the axle line, rather than the floor, keeps floor slope out of every reading. A 1° error would move the saddle's measured setback by about 13 mm.

**Option A: on the floor.**
- Find a flat strip of floor about 1.2 m long. Lay the long level on it to confirm there are no dips or crowns.
- Stand the bike on the strip and hold the long level across both axle centers. Shim under one tire until the level reads level.
- If the axle ends stick out far enough, rest the level on them to free both hands.

**Option B: on a level board.**
- Lay a straight board long enough for both wheels on the floor. Lay the long level on the board and shim under the board until it reads level.
- Stand the bike on the board. Measure from the board up to each axle center with a ruler. If the two heights differ by more than 1 mm, shim the lower tire until they match. A 1 mm difference over the wheelbase is a 0.05° tilt.
- The board gives a level surface for the Klein gauge, so zeroing the gauge on the board makes its spot checks more trustworthy.
- Heights measured up from the board are true heights. The readings marked "Option B only" use this to cross-check heights worked out from tape readings.
- Put the horizontal-position tape strip on the board.

---

## Session 1: as ridden, Drop Best installed

**Proves:** Matt's static saddle and hand positions.

Don't change anything on the bike before or during this session.

### Setup

1. Level the bike; see [Leveling the bike](#leveling-the-bike).
2. **Mark BRP on the saddle.** With calipers, find where the saddle is 70 mm wide. Put painter's tape across the saddle's centerline there and draw a sharp crosshair. Leave it in place for both sessions.
3. **Fit the BRP side ruler.** A tape can't run straight from the crank cap to the crosshair, because it would have to pass through the saddle. Instead, bring the crosshair out to the side of the saddle, where a tape can reach it:
   - Lay a flat steel ruler, at least 300 mm long, across the saddle top, square to the bike. Put its rear edge along the crosshair's crosswise line, with its middle on the centerline, so the crosshair stays visible. Tape it down.
   - On the non-drive side, mark the bottom corner of the ruler's rear edge 50 mm out from the centerline. This side mark sits at BRP's height and fore-aft position. The saddle is 35 mm to each side of center at the crosshair, so the mark is 15 mm clear of it.
   - Hold the bike upright and set the ruler level side to side with a small level. A 1° tilt moves the side mark about 1 mm up or down.
   - To check that the ruler is square to the bike, mark its rear edge 150 mm out on each side. The two marks should be the same distance from the saddle's nose tip, within about 2 mm.
   - The ruler comes off with the saddle when the post comes out in Session 2. Refit it the same way before each reading that uses it.
4. **Build the hand-point bridge.** Mark each grip 80 mm in from its cut bar end. Tape a straight dowel or ruler across the tops of both grips at those marks, then mark its midpoint. The midpoint lies in the bike's center plane, directly above the hand point. Measuring from the bridge avoids stretching a tape out to a grip about 320 mm off center, which would read about 57 mm long. Leave the bridge in place through Session 2.
5. Lay the horizontal-position tape strip and mark the BB plumb point on it.

### Readings

- **HM1 BRP mark distance from the nose tip.** Straight-line distance from the front tip of the saddle to the crosshair, measured along the saddle top. Expected about 130 mm. This records where the mark is on the saddle.
- **HM2 Crank cap side offset.** How far the crank cap's face sits out from the bike's center plane, in the direction the axle points. The center plane runs through the middle of the seat tube, so measure out from the seat tube:
  1. Rotate the cranks so the non-drive arm points straight down.
  2. Hold a ruler flat against the outer face of the arm at the cap, pointing straight up past the seat tube. Keep it parallel to the bike.
  3. About 50 mm above the BB shell, measure the gap from the inside face of that ruler across to the nearest side of the seat tube, square to the bike.
  4. At the same height, measure the seat tube's diameter with calipers.
  5. Record both. The side offset is the gap plus half the diameter. Expected about 75–90 mm.

  This reading only needs to be within about 5 mm. A 5 mm error here changes the corrected BB-to-BRP distance by under 1 mm.
- **HM3 BB to BRP ×3.** Tape from the crank cap center up to the side ruler's 50 mm mark. The tape runs beside the seat tube and the saddle; remove a seat tube bottle if it's in the way. Expected about 750 mm.
- **HM4 BRP horizontal ×3.** Floor-mark distance from the BB mark to the BRP mark. Hang the BRP string from the side ruler's 150 mm mark on the non-drive side, which clears the stays and the rear tire. Expected roughly 200–240 mm behind the BB.
- **HM5 Hand point horizontal ×3.** Floor-mark distance from the BB mark to the hand-point mark. Hang the string from the bridge about 150 mm to one side of center, where it clears the bike; any point along the bridge has the same fore-aft position. Expected roughly 480 mm ahead of the BB.
- **HM6 BRP to bridge top, vertical ×3.** Rest the long level on the bridge, reaching back over the saddle, with its bubble centered. Measure from the BRP crosshair up to the level's underside. Take normal and flipped readings each time.
- **HM7 Grip diameter.** Calipers at the 80 mm mark. Expected 30–34 mm.
- **HM8 Bridge thickness.** Calipers.
- **HM9 Rail marks at the Drop Best clamp.** The rail graduations at the front and rear clamp edges. These let the riding setup be restored after Session 2.
- **HM10 Static saddle angle (spot check).** Klein gauge on the flat top of the nose. Note nose-up or nose-down. This shows whether the saddle is nose-level.
- **HM11 Seated fork sag.** See [Fork sag](#fork-sag).
- **HM12 Crank cap height (Option B only).** From the board up to the crank cap center.
- **HM13 BRP height (Option B only).** From the board up to the side ruler's 50 mm mark.

### Fork sag

The fork's O-ring records the deepest compression since it was last pushed down. After a ride it shows peak travel from bumps and braking, which reads well above sag. To measure sag:

1. Push the O-ring down against the fork seal.
2. Get into riding position, with hands on the bars and feet on the pedals. Lean against a wall or have a helper hold the bike. Most fork sag comes from weight on the bars.
3. Settle for a few seconds. Then step off gently without pushing down on the bars.
4. Measure the O-ring's distance from the seal in millimeters.

If a ring reading after a ride is wanted as well, record it separately and label it as peak travel.

### Results

- **BRP, static.** X from HM4. Y from `√(d² − X²)`, where d is HM3 corrected for side offsets, with Δz equal to HM2 minus 50 mm. Expected precision ±2.4 mm in X and ±2.4 mm in Y.
- **Hand point, static.** X from HM5. Y is BRP.Y plus HM6, minus `HM7 / 2 + HM8`. Expected precision about ±2.4 mm in both X and Y.
- **BRP-to-hand-point offset.** The hand point minus BRP.
- **With Option B.** BRP.Y also equals HM13 minus HM12. The two values of BRP.Y should agree within about 2 mm.

### Comparison with idmatch

Matt has changed his fit himself since the idmatch session, so neither position is expected to match the report. Record both differences as a curiosity, not as a correctness check:

- the report's BRP `(−219, 713.1) mm`
- the report's hand position `(481, 726) mm`, which is the grip center on the jig's flat bar with 0° sweep

---

## Between sessions: swap to the stock Redshift head

1. **Mark the riding setup** so it can be restored:
   - Wrap painter's tape around the post shaft flush with the top of the frame's seat tube, and draw a tick across the tape and the frame.
   - Mark the saddle rails at the Drop Best clamp edges.
2. Pull the post and saddle out together. Swap the Drop Best for the stock Redshift clamp, and center the saddle on its rails.
3. Do the Session 2 bench readings before putting the post back in the frame.

---

## Session 2: stock Redshift head, saddle centered

**Proves:** the model predicts where the saddle lands from the frame, the stock post, and the saddle alone. The session also checks the frame and cockpit.

Centering the saddle takes the rail travel limits and the clamp length out of the prediction, so they can't introduce error.

### Post and saddle on the bench

Use the method from the [November 24 Drop Best measurements](fenrir-measurements-manual.md):

- Lay the post and saddle on the workbench with the saddle's tail resting on the bench and the shaft parallel to the bench. Confirm the shaft is parallel by checking that its lower edge sits at the same height at several points along its length.
- Read heights with a ruler standing on the bench, its 0 mark flush with the bench, sighting at eye level.
- To find a position along the shaft, stand a square on the bench against the feature, and mark the bench at the square's base.

In this position, height above the bench runs perpendicular to the shaft. That's the direction of the post's setback, and of BRP's offset from the shaft.

- **HM14 Rail marks at the stock clamp.** The rail graduations at the front and rear clamp edges. They should be equal and opposite, which confirms the saddle is centered.
- **HM15 Shaft lower edge height ×3.** At two or more points along the shaft.
- **HM16 Rear clamp edge height.** Where the rails leave the rear of the clamp.
- **HM17 Front clamp edge height.** Where the rails leave the front of the clamp.
- **HM18 Clamp length.** Ruler along the rails. The catalog uses 30 mm, which is a placeholder.
- **HM19 Rail angle (spot check).** Zero the Klein gauge on the bench, then read it along the rails. This is the saddle's clamp angle relative to the post. Each degree of error moves the predicted BRP only about 0.7 mm.
- **HM20 BRP height.** From the bench up to the BRP crosshair.
- **HM21 Collar ring to BRP along the shaft ×3.** Bench-mark distance, parallel to the shaft, between the square at the collar tape ring and the square at the BRP crosshair.
- **HM22 Shaft bottom to clamp center ×3.** Tape parallel to the shaft. The catalog uses 350 mm.
- **HM23 Shaft bottom to collar ring.** Tape parallel to the shaft. Expected 126 mm if the shaft's "12" mark means 12.6 cm.

Add 13.6 mm, half the 27.2 mm shaft, to the shaft's lower-edge height to get the shaft centerline height.
- **Setback.** The post's setback is the shaft centerline height minus the clamp center height, where the clamp center height is the average of HM16 and HM17. Redshift publishes 7 mm unloaded but doesn't say which direction it's measured in; this reading settles that.
- **BRP offset.** The shaft centerline height minus HM20 is BRP's offset rearward of the shaft. Together with HM21, it gives the post-and-saddle offset from the collar using lengths alone.
- **Length and insertion.** HM22 tests the post's length and its 90 mm head height. HM23 gives insertion directly, and settles whether the shaft's "12" mark means 12 mm or 12.6 cm.

### Back on the bike

Reinstall the post flush with the tape ring, with the tick aligned. Level the bike and refit the BRP side ruler as in Session 1.

Mark the top of the seat tube and the top of the head tube on the side of each tube, at its top edge, midway front to back. A mark there sits on the tube's axis fore-aft, and half the tube's outer diameter off the center plane.

- **HM24 BB to BRP ×3.** As HM3.
- **HM25 BRP horizontal ×3.** As HM4.
- **HM26 Static saddle angle (spot check).** As HM10.
- **HM27 Axle string to BB ×3.** Stretch a thin string tight between the centers of the two non-drive-side axle ends. Measure square to the string, from the string down to the crank cap center. This is the static BB drop below the axle line. Expected about 58–60 mm.
- **HM28 Wheelbase.** Tape along the string, from axle-end center to axle-end center. Expected about 1166 mm.
- **HM29 Seat tube outer diameter at the top.** Calipers. Half of it is the seat tube mark's side offset.
- **HM30 BB to seat tube top.** Tape from the crank cap to the seat tube mark.
- **HM31 Seat tube top horizontal.** Floor-mark distance from the BB mark. Expected seat tube top at about (−143, 469) mm.
- **HM32 Head tube outer diameter at the top.** Calipers. Half of it is the head tube mark's side offset.
- **HM33 BB to head tube top ×3.** Tape from the crank cap to the head tube mark.
- **HM34 Head tube top horizontal ×3.** Floor-mark distance from the BB mark. Expected head tube top at about (406, 656) mm.
- **HM35 Lower cup outer diameter.** Calipers. Half of it is the cup's side offset.
- **HM36 Front axle end offset.** With a ruler along the axle, measure from the fork's inner dropout face to the axle end. The axle end's side offset is 55 mm, half the 110 mm hub, plus this reading.
- **HM37 Fork crown to axle.** Tape from the front axle end's center to the side of the lower headset cup at its bottom edge. Expected about 523 mm. Part C converts this diagonal to the fork's length along the steerer, using its 44 mm offset.
- **HM38 Lower cup height.** Ruler along the steerer. Expected 12 mm.
- **HM39 Hand point horizontal ×3.** As HM5. The cockpit hasn't changed, but the bike has been re-leveled.
- **HM40 Bar front horizontal ×3.** Floor-mark distance from the BB mark to where a string hangs from the front of the bar's straight clamping section, just beside the faceplate. To hang it, hold a square against the front of the bar with its blade sticking out sideways past the tire.
- **HM41 Head tube top to bar top, vertical.** Rest the long level on top of the bar's clamping section, reaching back over the head tube. Measure down to the head tube mark.
- **HM42 Bar top to bridge top, vertical ×3.** From the top of the bar's clamping section up to the underside of the long level resting on the bridge. Take normal and flipped readings each time.
- **HM43 BRP to head tube top.** Tape from the side ruler's 50 mm mark to the head tube mark, as a cross-check. A tape from the crosshair itself would pass through the saddle nose.
- **HM44 Seat tube angle (spot check).** Klein gauge on the post shaft. Expected about 73.0°.
- **HM45 Head tube angle (spot check).** Klein gauge on the head tube. Expected about 66.0°.
- **HM46 Crank cap height (Option B only).** As HM12.
- **HM47 BRP height (Option B only).** As HM13.
- **HM48 Seat tube top height (Option B only).** From the board up to the seat tube mark.
- **HM49 Head tube top height (Option B only).** From the board up to the head tube mark.

**Notes:**
- **Bar clamp center.** The bar clamp center sits 15.9 mm, the radius of a 31.8 mm bar, behind the bar-front string and below the bar top.
- **Bar vector.** The vector from the bar clamp center to the hand point has these components:
  - **Horizontal:** HM39 − HM40 + 15.9 mm.
  - **Vertical:** HM42 + 15.9 mm − `HM7 / 2 + HM8`.

  The current spec-based model gives about `(−67.3, +44.4) mm` for an uncut bar at 0° roll. Use that only to catch a gross misreading.
- **This vector is the handlebar model.** bikegeo will use it in place of the Persuader's published rise and sweep, so bar roll never has to be measured. Its length is good to about ±1.5 mm, and its direction to about ±0.9°. See the [Active Roadmap](../DESIGN.md#7-active-roadmap).
- **Seat tube angle from lengths.** The seat tube angle is the direction of the line from the BB to the seat tube top position, given by HM30 and HM31. Over 490 mm, a 1.5 mm position error is about 0.2°, several times better than the Klein gauge.

---

## Session 3: stem off the bike

**Proves:** the stem's length and angle, and the headset and spacer dimensions the model uses.

Do this after all on-bike readings, because removing the stem disturbs the cockpit.

### Before removing the stem

- **HM50 Stem orientation.** Note whether the stem is installed rising or falling.
- Mark the stem's alignment with tape across the stem and the top spacer.
- Leave the Persuader clamped in the stem so its roll is preserved.
- Remove the top cap, loosen the steerer bolts, and slide the stem and bar off together.

### Headset and spacers

- **HM51 Upper headset height.** Ruler from the top edge of the head tube to the top of the headset cover, where the lowest spacer sits. The model uses 11 mm, which is a placeholder.
- **HM52 Spacers below the stem.** Calipers across the whole stack. The catalog uses 20 mm.
- **HM53 Steerer clamp height.** Calipers along the stem's steerer clamp. The catalog uses 40 mm.
- **HM54 Steerer bore diameter.** Calipers inside the bore. Expected 28.6 mm.

### Stem length and angle

This method follows how the model defines a stem. Length runs from the steerer's centerline, at mid-height of the steerer clamp, to the bar center. Angle is measured from perpendicular to the steerer. Any flat table works, level or not. Standing the stem on its steerer clamp sets the steerer square to the table.

1. **Stand the stem.** Lay a sheet of paper on the table. Stand the stem on the flat end of its steerer clamp with the body rising. Let the bar ends hang past the table edge so they can't touch the table. The bar's weight will try to tip the stem forward, so hold the clamp flat and check that it doesn't rock before each reading.
2. **HM55 Bar top height.** Lay a straightedge across the top of the bar's straight clamping section, just beside the faceplate. Stand a ruler on the table next to it and read where the straightedge's underside meets the ruler.
3. **Trace the bore.** Hold the stem still and trace the inside of the steerer bore onto the paper.
4. **Mark the bar's front.** Stand a square on the table to one side of the stem, clear of the faceplate. Slide it back until its vertical face touches the front of the bar's clamping section. Draw along its base, then lift the stem away and extend the line past the traced circle with a ruler.
5. **HM56 M ×3.** M is the perpendicular distance from the far side of the traced circle, the side away from the line, to the line. Reposition the square and redraw the line before each reading.
6. **Compute:**
   - vertical rise `= HM55 − 15.9 mm − HM53 / 2`
   - horizontal reach `X = HM56 − HM54 / 2 − 15.9 mm`
   - length `L = √(X² + rise²)`
   - angle `= atan(rise / X)`, positive if HM50 says rising and negative if falling

   The result doesn't have to come out at exactly 100 or 110 mm. The model uses the measured length and angle.
7. **HM57 and HM58 Klein cross-check (optional).** This needs flat top and bottom faces on the stem body.
   - Zero the gauge on the table, then read it on the top face (HM57).
   - Flip the stem onto the other end of its steerer clamp and read the face now on top (HM58, a negative number).
   - The angle is `(HM57 − HM58) / 2`. This cancels both taper in the stem body and slope in the table.

### Restore the riding setup

1. Reinstall the stem with the same spacers and the tape alignment, set headset preload, and tighten.
2. Reinstall the Drop Best at the HM9 rail marks and insert the post to the tape ring.
3. **HM59 BB to BRP after restoring.** Refit the side ruler, then take one reading as HM3. It should match Session 1 within about 2 mm.

---

## Part C: analysis after measurement

Part C needs the catalog to model the Fenrir's rear Tuning Chip first; see the [Active Roadmap](../DESIGN.md#7-active-roadmap). Run the analysis in a temporary `scratch_fenrir_check_test.go` in `internal/catalog`. It calls the real catalog parts and the `parts` and `assembly` placement code with the measured inputs. Record its exact inputs and outputs here before deleting it, per [`AGENTS.md`](../../AGENTS.md).

1. **Repeatability.** For each ×3 reading, record the mean and spread. A spread above about 3 mm means one reading needs to be taken again.
2. **Side offsets.** Correct every tape reading for its side offsets before using it.
3. **Session 1 targets.**
   - Record the static BRP, the static hand point, and the offset between them, with their uncertainty bands.
   - Derive the riding targets. The frame tips nose-down by the pitch change from the measured fork sag (HM11). The Redshift linkage then moves the saddle 6 mm down and 5 mm back along the post at 20% sag, keeping its angle relative to the post. The Drop Best rides rigidly on the linkage, so it doesn't enter this conversion.
   - The riding saddle angle is the static angle minus that pitch change.
   - Record the idmatch differences as a curiosity.
4. **Post check.** Compare the bench results with the stock Redshift model: setback and its direction, length to the clamp center, head height, and clamp length. Record insertion from HM23.
5. **Frame check.** Compare the measured BB drop, wheelbase, seat tube top, head tube top, and the seat tube angle from lengths with the model's static placement. Use the rear chip, the measured fork length, and the lower cup. Use the Klein angles only as spot checks.
6. **Saddle prediction.**
   - Starting from the measured insertion, a centered saddle, and the HM19 clamp angle, predict BRP from the frame, the stock post model, and the SQlab saddle model. Compare the prediction with the Session 2 BRP.
   - Independently, place the bench's post-and-saddle offset (HM20 and HM21) at the measured seat tube top along the seat tube angle from lengths. This gives a second BRP that uses no angle reading.
   - If the predictions and measurement disagree, the seat tube top check isolates the frame, and the bench readings isolate the post.
7. **Cockpit check.**
   - With the Session 3 stem and headset dimensions, compare the head-tube-top-to-bar-clamp offset with the model.
   - Record the clamp-to-hand-point vector with its uncertainty, both as measured and rotated into the riding state by the fork-sag pitch change. This is the handlebar model.
   - Check the BRP-to-head-tube-top tape reading (HM43) against the two measured positions.
8. **Error bands.** Propagate the measurement uncertainties into every derived result and confirm the expected precisions above.
9. **Updates.** Replace placeholder values with the measured ones:
   - the upper headset height in `parts.DefaultUpperStackMm`
   - the stock Redshift setback, length, and clamp length in [`internal/catalog/seatposts.go`](../../internal/catalog/seatposts.go), with provenance in [`seatpost_redshift_shockstop_pro.md`](../../internal/catalog/seatpost_redshift_shockstop_pro.md)
   - the static and riding targets in [`RIDER_FIT.md`](../RIDER_FIT.md) and the catalog's default fit targets
   - the measured clamp-to-hand-point vector, which becomes the input for the one-handlebar model on the Active Roadmap

   A difference larger than the combined uncertainty is a finding: a model defect, a wrong catalog value, a wrong installed input, or a measurement error.
