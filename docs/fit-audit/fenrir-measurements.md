# Fenrir physical check

The physical check is closed (2026-12-03): Phases 0–3 and 5 are complete, Matt skipped Phase 4’s head swap, and Matt restores the bike (Phase 6) on his own. The as-ridden fit targets are static BRP (−221.39, 725.33) mm and HB (444.30, 748.65) mm from BB, with 1σ of about ±3.0 mm fore-aft and ±0.8 mm in height for BRP (including how repeatably it can be located on the saddle) and ±1.7 and ±1.3 mm for HB; the survey now solves BRP 0.3 mm forward of that, and Matt kept the targets (2026-12-05). The frame agrees with the catalog model, every output that feeds a decision meets its needed precision, the installed ShockStop with the Drop Best predicts static BRP within about 2.3 mm, and a nominal stem with the measured handlebar predicts HB within about 1.2 mm in each direction. Six readings taken on 2026-12-05 from the top cap to the saddle, the bar and the seat clamp, with the saddle slid 5 mm forward, all fit the survey within 1σ, so the saddle, frame and cockpit models agree with each other. [Frame decision question 5](../FRAME_DECISION.md#5-brp-investigation-and-adjustment), which these readings fed, is parked with the [purchase work](../FRAME_DECISION.md#7-pause-investigation-while-settling-fit). Details are in [Analysis after measuring](#analysis-after-measuring) and the [workshop readings](fenrir-measurements-manual.md#phase-2-jig-setup).

This plan is self-contained. Any agent can run it from this file, [`fenrir-measurements-manual.md`](fenrir-measurements-manual.md), and the repository, without relying on memory from earlier conversations.

## Purpose

This check measures Matt's Otso Fenrir to answer three questions:

1. **Where does Matt sit and hold the bar today?** Measure the saddle reference point (BRP) and the hand point (HB) on the bike as ridden. These become his measured fit targets.
2. **Can bikegeo predict a real bike from its parts?** The model has to predict where the saddle lands from the frame, post, and saddle, at the installed insertion and rail position, and the prediction is compared with the measured BRP. The installed post, the Redshift with the FAIR Drop Best, is in the catalog from its bench readings, so it gives this test without touching the bike. Phase 4 would repeat it with the stock Redshift head. Every seatpost model goes through the same placement code, so this tests that code for other posts too.
3. **What are the stem and headset dimensions?** The stem has no printed length or angle, and some headset dimensions are hidden.

The fit targets come from measuring the saddle directly with the Drop Best installed, so errors in the adapter's model can't enter them. The adapter's model comes from separate bench readings and is tested against those measurements instead. [Drop Best source record](../../internal/catalog/seatpost_redshift_shockstop_pro_drop_best.md)

## How to run this plan

The phases below list facts to confirm, not procedures. Detailed procedures written in advance proved cumbersome and sometimes physically impossible, such as a tape that would pass through the saddle, or a ruler balanced on the soft saddle. So the work runs live, in conversation, with Matt at the bike:

- **The agent** proposes the next fact to confirm. It says why the fact matters, how accurate it needs to be, and what will cross-check it.
- **Matt** proposes how to measure it from what he sees and the tools at hand. His physical judgment about what gives a good reading leads.
- **The agent** points out geometric problems with a method, using [Known pitfalls](#known-pitfalls), and otherwise goes with Matt's method. It suggests a method only when asked or when one is needed.
- **Recording, solver runs, units, and reporting** follow [`AGENTS.md`](AGENTS.md).

## Working agreement with Matt

These preferences are settled. Don't ask about them again.

- **Fewer, better readings.** Matt's time is the scarce resource. Prefer a few high-value readings. Redundancy is welcome when it's cheap, such as a quick extra tape reading that cross-checks another. Repeat a reading only when a cross-check or a pair disagrees, not automatically three times.
- **Physical practicality.** Holding a ruler takes two hands, so everything else has to stay put on its own. No measuring aid may pass through an object. Nothing may be perched or balanced on the saddle, which is soft, narrow, and curved. Aids attached to the side of the bike twist easily when viewed from above, and the twist moves any reading taken out at the side.
- **One jig setup.** The bike goes on the leveled board, held upright in Matt's bike stand, once. Order the work so it doesn't have to be set up again. The seatpost comes out and the stem comes off with the bike in place.
- **Klein angle gauge readings are spot checks.** Holding a level and reading the gauge at once is awkward, so no result may depend on a Klein reading. Each angle a result needs is either worked out from lengths, or barely affects the result.
- **Board warp.** Call the board's departure from flat its warp, not its height, which would suggest its thickness.

## Settled facts

Don't ask about these again.

- **Bike.** Size L Otso Fenrir Stainless with a 29-inch RockShox SID Ultimate 3P, 110 mm travel. The rear dropout Tuning Chip is in its rearmost position (450 mm chainstay), and stays there. The model must use the rear position; see [Phase 0](#phase-0-before-measurement-day).
- **Crank.** Shimano Hollowtech. A round plastic cap screws into the end of the axle at the center of the non-drive crank arm. The center of that cap, the crank cap, lies on the BB axis. There's no crank bolt.
- **Seatpost.** Redshift ShockStop PRO, 27.2 × 350 mm, with the FAIR Drop Best as ridden. It sits in a Cane Creek seatpost shim under a Paul Components Quick Release seat clamp, whose top stands 3.3 mm above the seat tube's top face (HM82). Matt has the stock Redshift clamp hardware. The [November 24 bench readings](fenrir-measurements-manual.md) measured the post with the Drop Best, and the catalog models it from them as `redshift_shockstop_pro_drop_best`. The stock head has never been measured on the post; only its clamp's length along the rails has been measured, loose: 44 mm (HM83).
- **Saddle.** SQlab 610 Ergolux active 2.1, 14 cm. Its bench-measured landmarks are in the [SQlab saddle specification](../SQLAB_SADDLE.md). BRP sits 147 mm ahead of the saddle's rearmost point along the rails. The tail is rounded, so it has a rearmost point and a separate, higher highest point, but no single "tail height".
- **Handlebar reference point (HB).** HB is the center of the grip, 80 mm in from each cut bar end of the Tumbleweed Persuader. On the bike it's marked 53 mm from the inboard clamp of the SQlab 711 grips, which Matt confirms is the same point, roughly, because the grips' rubber caps the bar end (HM60). The idmatch fitter's definition, the grip center on a flat bar with 0° sweep, belongs to the fit jig's bar. See [RIDER_FIT.md](../RIDER_FIT.md#handlebar-reference-point).
- **The handlebar model** is the side-view vector from the bar clamp center to HB, measured on this bike. Bar roll is never measured or adjusted. See the [Active Roadmap](../DESIGN.md#2-active-roadmap).
- **The idmatch comparison is a curiosity.** Matt has changed his fit himself since the idmatch session. Neither position is expected to match the report's BRP `(−219, 713.1) mm` or hand position `(481, 726) mm`.
- **Stem.** No printed length or angle.
- **Tools and site.** A level board and a bike stand that holds the bike upright on it. A porch window whose glass can be a vertical reference behind the rear wheel. A long level, a Klein digital angle gauge, calipers, tape measures, rulers, squares, and string for plumb lines.

## Definitions

- **Static state.** No rider. The fork and seatpost are fully extended.
- **Coordinates.** The origin is the BB axis. X points forward and Y points up, measured with the axle line level, in the bike's center plane.
- **BRP.** The point on the saddle's top centerline where the saddle is 70 mm wide.
- **HB.** See [Settled facts](#settled-facts). It's measured on both grips and averaged.
- **Model definitions.**
  - Stem length runs from the steerer axis, at mid-height of the stem's steerer clamp, to the bar clamp center.
  - Stem angle is measured from perpendicular to the steerer, positive when rising.
  - The head tube top is on the head tube axis at its top edge.
  - Fork A2C runs along the steerer from the axle to the crown race.

## Known pitfalls

Each of these is a geometric fact to check any proposed method against.

- **Side offsets.** A tape between two points at different distances from the center plane reads long, by about `Δz² / (2L)`. From the crank cap, about 85 mm out, to a point on the center plane 750 mm away, that's about 5 mm. The exact correction is `in-plane distance = √(tape² − Δz²)`.
- **Tapes that aren't level or straight.** The same error applies when a tape is meant to run horizontal or straight back but doesn't. A 20 mm mismatch over 700 mm adds only about 0.3 mm.
- **Leveling.** A 1° error in the axle line shifts the measured `BRP.x` by about 13 mm. A 1 mm difference in axle heights over the wheelbase is 0.05°.
- **Lean.** A point off the center plane moves up or down when the bike leans: 1° of lean at the crank cap, 85 mm out, is 1.5 mm.
- **Vertical references.** A reference that leans moves fore-aft readings by the lean times the height difference: 0.5° over 700 mm is 6 mm. Double-glazed windows can also bow with temperature. Measure the lean, and check for bowing, before using one.
- **Squareness to a reference.** If the bike isn't square to a fore-aft reference, a point's error is its distance from the center plane times the angle. A left-and-right pair of readings cancels it.
- **Skewed side aids.** An aid sticking out sideways moves a fore-aft reading by its length times its twist: 2° at 130 mm is 4.5 mm.
- **Robust references.** A rearmost, topmost, or frontmost point barely changes if the measuring tool touches slightly off target. A point in the middle of a slope or curve does change.
- **Centers of holes and caps.** Measure to two opposite edges and average.
- **Tape hooks.** A sliding hook has 0.5–1.5 mm of play. For point-to-point readings, hold the 100 mm mark on the start and subtract 100 mm.
- **The fork's O-ring** records the deepest compression since it was last pushed down. It shows sag only if it's reset at or below riding load and nothing loads the fork harder before it's read. After a ride it shows peak travel instead.
- **Board.** A board can be level overall and still warp. Heights read at points far apart along it pick up the warp.

## Phases

Each phase lists its facts, the accuracy needed, and what each fact cross-checks or feeds. The order keeps the jig setup to once.

**Expected frame measurements.** The predictions below use the size L rear-position chart, the fully extended SID and a 12 mm lower headset cup. The cup height is still an estimate. Record the actual height in Phase 3 and use it for the final comparison.

### Phase 0: before measurement day

Complete, 2026-11-29.

- **Rear Tuning Chip.** Select **Fenrir Stainless (rear chip)**, size L (`frame=otso-fenrir-stainless-rear&size=L`). Its chart uses a 450 mm chainstay and 72 mm BB drop on the chart fork. The change from the middle position tips the frame nose up by about 0.16° for size L. The other catalog entry is Otso's published middle position. [Derivation and placement check](../../internal/catalog/frame_otso_fenrir_stainless.md#installed-rear-tuning-chip)
- **Fork identified (HM1).** Matt confirmed model FS-SID-ULT3-D1. RockShox publishes **521 mm axle to crown and 44 mm offset** for the 29-inch, 110 mm version. Use these dimensions for the unloaded prediction. [Owner record](fenrir-measurements-manual.md#phase-0-fork-identification) · [SID fork source record](../../internal/catalog/fork_rockshox_sid.md#sid-ultimate-3p-d1)

### Phase 1: fork sag

- **Fork sag (HM2).** Use 16 mm for the seated position, or 14.5% of the fork's 110 mm travel. Both readings agreed. [Owner record](fenrir-measurements-manual.md#phase-1-fork-sag)
- **Dynamic pitch change: 0.726° nose-down** (recomputed 2026-11-29). Fork sag shortens the fork and pitches the frame nose-down; converting a static position to dynamic rotates it about BB by this angle.
  - Phase 3 found the fork rests at about 515 mm axle to crown, 6 mm short of published (HM22–HM27). With 16 mm of sag measured from that resting length, the dynamic axle to crown is 499 mm rather than 505 mm.
  - A temporary Go test (now deleted) placed the size L rear-position frame, 12 mm lower cup, equal 372 mm wheel radii, and `sid_120-530x44` (44 mm offset) at overridden axle-to-crown lengths: 515 → 499 mm gives **0.726°**, versus **0.723°** (originally 0.72°) for the published 521 → 505 mm. The 6 mm shorter start shifts the pitch change by only 0.003° because frame tilt depends on compression travel, not starting length.
- **Seatpost sag isn't measured.** The analysis uses the catalog ShockStop's 20% sag motion: 4.3 mm down the shaft and 5.5 mm rearward perpendicular to it, keeping the saddle's angle relative to the post. That step is the linkage's arc measured from Redshift's dimension photo, and it agrees with Redshift's published figures. [ShockStop source record](../../internal/catalog/seatpost_redshift_shockstop_pro.md)

### Phase 2: jig setup, once

At the bike, check what the stand grips so the post and stem can come off without disturbing the setup. If using the window, check whether the glass reaches down to crank-cap height and whether it is double-glazed.

- **The height reference is level and flat.** The board is level lengthwise and across, to about 0.1°, and flat to about 0.5 mm where heights are read.
- **Axle line (HM10–HM11).** The goal is for the axle centers to be level within 1 mm. Met: the rear axle is 1.0 mm higher than the front, 0.05° over the wheelbase.
  - Front center 372.5 mm above the board, the mean of the non-drive side's 372.75 mm and the drive side's 372.25 mm. Each side spans 8.5 mm, against the bolt's 8.26 mm caliper diameter (HM11).
  - Rear center 373.5 mm, from the non-drive side alone. The drive side is blocked by the derailleur. If the board's cross slope seen at the front also applies at the rear, this reads about 0.25 mm high.
  - HM7–HM8 are superseded.
- **Board warp (HM17, HM28–HM29).** Both sides rise to a hump near the head tube, about 250–350 mm behind the front axle, and dip under the BB. Correct each height reading by the warp at its own spot.
  - **Non-drive side.** The level rests on the hump and near the rear axle, with a 2 mm gap at the front axle. So the board under the head tube is 2 mm higher than under the front axle. The board under the BB is 0.81 mm below a straight line between the board points under the two axles (HM29). In HM29 the level touches at the head tube and the rear axle, with a 2.17 mm gap at the front axle. So the board under the head tube is 2.17 mm higher than under the front axle, refining HM28's 2 mm. That would raise the head tube estimates below by about 0.2 mm of A2C.
  - **Drive side.** The board under the BB is 0–0.8 mm below that line. The two ways of resting the level agree within 0.03 mm at the rear axle but differ by 0.8 mm at the BB, which sets that range.
- **Tire radii.** Matt reports the rear tire is more worn. Tire radii don't enter the coordinates, which are measured from the axle line.
- **Board cross slope (HM12).** 0.2°, lower on the non-drive side, consistent with the non-drive side reading 0.25–0.5 mm higher at the BB and front axle. Pairs of left and right readings cancel it.
- **The bike is upright,** within about 0.5°.
- **The fore-aft reference is characterized.** If the window glass is used, measure its lean to about 0.1°, check it for bowing, and measure the bike's angle to it in plan view to about 0.5°. Do this before relying on any reading from the glass.
  - **Glass (HM30, HM39).** Straight, with no bowing. The plumb thread ran from saddle height to about BB height and showed no tilt. The Klein, zeroed on the board, reads 0.1°. HM3's 6 mm widening came from the tilt of the level it was read against, which HM4 also saw.
    - **Plumb within about 0.01° (HM57).** A plumb thread was 4.2 mm from the glass at both saddle height and BB height, about 725 mm apart. A 0.1 mm difference would be 0.008°. The glass's lean now adds about 0.1 mm to fore-aft readings, down from the ±1.4 mm the Klein's 0.1° allowed. What remains is the board's lengthwise tilt from gravity, which the long level's bubble puts at level.
  - **Glass against the axle line.** The glass is referenced to gravity, so its angle to the bike also includes the board's lengthwise tilt from gravity. The long level's bubble, checked end for end, read level (HM6); the Klein's 0.2–0.4° is a spot check only. The axle line is 0.05° from the board (HM10), and the analysis rotates readings by it.
  - **Bike's turn to the glass.** About 1.8°, non-drive side nearer, from both the crank arms (HM14) and the rear axle ends (HM20). Measure every off-center point in left-right pairs, or correct it by the turn.

### Phase 3: as ridden, Drop Best installed

Change nothing on the bike before or during this phase. The frame and cockpit don't change in later phases, so every frame and cockpit fact is measured here, once.

- **BB position,** to ±1 mm in X and Y. Every other position is relative to it.
  - **Height (HM9):** 312.6 mm above the board, the mean of the two sides' midpoints. The non-drive side's midpoint is 312.75 mm and the drive side's is 312.5 mm. Their 0.25 mm agreement means the bike leans less than about 0.1°.
  - **BB drop: about 61.0 mm against the predicted 58.4 mm, after the warp correction (HM17, HM29).**
    - Non-drive side: 61.3 mm. Drive side: 60.3–61.0 mm, using the non-drive rear axle height lowered 0.5 mm for the cross slope seen at the front.
    - Uncorrected for warp, both sides gave 60.5 mm. The board dips under the BB, so the correction makes the difference larger, not smaller.
    - The cause is the fork resting shorter than published. Each millimeter of fork length moves the BB about 0.35 mm relative to the axle line, so 60.8–61.2 mm of drop corresponds to an A2C of 513–514 mm. See the fork entry below.
  - **Fore-aft position (HM13–HM15), not yet final.** 821.0 mm from the glass, the mean of the two downward-pointing crank arms. The non-drive arm's center is 818.5 mm and the drive arm's is 823.5 mm. Each tape span matches its caliper width within 0.8 mm (47.0 against 47.8 mm, and 49.0 against 48.4 mm).
    - The 5.0 mm left-right difference implies the bike is turned about 1.8° to the glass, seen from above, with the non-drive side nearer. That's outside the 0.5° target. The pair's mean cancels it, but any single-sided reading, such as the rear axle on the non-drive side, needs correcting for it.
    - The drive-side BB edges (HM13) center at 824.75 mm. That's consistent with the arm mean plus the turn, but which part they measured isn't recorded.
    - An arm that isn't exactly vertical moves its center by its tilt times the height of the reading below the BB.
    - The glass's lean relative to the board isn't settled yet. At the roughly 60 mm between rear axle height and BB height, 0.5° is 0.5 mm.
- **Static BRP,** to ±2 mm in X and Y. Cross-check it by a second route that doesn't share its main error source. The saddle's rearmost point is a robust fore-aft reference, and the saddle model ties it to BRP.
  - **Result: (−222.1, 725.4) mm,** relative to BB in the axle-line frame. Uncertainty about ±2 mm fore-aft and ±1.5 mm in height, at the limit of how repeatably BRP can be located on the soft saddle (2–3 mm, Matt's estimate).
  - **Height (HM31, HM35–HM36).** Each side repeats within 1 mm: non-drive 1037.7 mm (three readings), drive 1040.0 mm (three).
    - Board warp at the saddle, relative to each side's line between the axle spots: −1.58 mm non-drive, −0.92 mm drive. The drive figure assumes the level rested naturally, as in HM17's first setup.
    - Above BB: 724.0 mm from the non-drive side, 726.5–727.2 mm from the drive side. The difference is consistent between repeats, so it's systematic. Likely sources: the square's blade tilting with the upright level over the reach to BRP, and the drive side's assumed rear axle height and warp. A tilt common to both sides cancels in the mean, so the result uses the mean, 725.4 mm.
  - **Fore-aft (HM32).** R1 and R2 give 599.5 mm from the glass. R3, 595.9 mm, disagrees by 3.6 mm. The tail check favors R1 and R2, so the result uses 599.5 mm: 221.5 mm behind BB on the board, 222.1 mm in the axle-line frame.
    - The glass is plumb within about 0.01° (HM57), so its lean adds only about 0.1 mm. The Klein's 0.1° (HM39) had allowed ±1.4 mm.
  - **Tail cross-check (HM33, HM38).** The two lobes average to 454.0 mm from the glass. Their 4 mm difference matches the bike's 1.8° turn, so the saddle is straight on the bike.
    - BRP sits 145.5 mm ahead of the tail. At the measured 6.5° rail angle the saddle model gives 146.4–147.5 mm, depending on the unknown height of the tail's rearmost point. That agrees within 1–2 mm.
  - **Nose (HM34, HM37), a finding about the saddle model.** On the bike the nose is 279 mm ahead of the tail and 133.5–134 mm ahead of BRP.
    - At 6.5°, the bench figures give about 275.5 mm and 127–129 mm. The tail check passes, so the bench's nose station, 148 mm ahead of the rail center, is the likely error, by about 5 mm. Matt thinks the bench length was short.
    - It affects only how the saddle is drawn, not BRP or SitBones.
- **Static HB,** to ±2 mm in X and Y, on both grips.
  - **Result: (444.5, 748.8) mm,** relative to BB in the axle-line frame, about ±2 mm in each direction. HB's center is 666.6 mm ahead of BRP and 23.4 mm above it. Revised 2026-11-30 from (446.6, 749.6) mm.
    - **Fore-aft is the mean of four routes:** 446.5 (HM45, glass), 445.7 (HM40, BRP), 443.8 (HM61, BRP) and 442.1 mm (HM64 and HM68, saddle tip). See the bar clamp entry for the saddle-tip route.
    - **Height is the mean of the grip tops sighted by eye (HM47) and the string (HM58),** 749.9 and 747.6 mm. Both use the 33.83 mm caliper grip height (HM65), half of which is 16.9 mm. A sagging string would read low, and sighting by eye is good to about ±2 mm. Whether the string sags isn't settled.
  - **Readings are to tape marks at the top of each grip (HM40–HM46).** A grip's topmost point lies directly above its center, so its fore-aft position is the center's. The center is half the grip diameter below the mark: 16.9 mm from the 33.83 mm caliper reading (HM65), which replaces HM46's 34.5 mm and its 17.25 mm.
  - **Fore-aft (HM45).** The marks average 1268.0 mm from the glass, 447.2 mm ahead of BB along the bike after the 1.7° turn. That's 446.6 mm in the axle-line frame. The left-right average cancels the turn, which shifts each grip about 20 mm.
  - **In-plane distance from BRP (HM40, HM43).** From the two straight lines and the mark-to-mark distance, BRP to the midpoint between the marks is 669.1 mm. The glass puts them 668.8 mm apart fore-aft. With the Klein rise below, the two agree within 1 mm.
    - This distance can't give the height. BRP and HB are at almost the same height, so 1 mm of fore-aft error would move the height about 35 mm.
    - HM44's 666 mm is shorter than the 668.8 mm fore-aft separation, which is impossible, so it's set aside.
  - **Height from the Klein slopes (HM41), superseded by HM47–HM48.** The two slopes give rises of 29.7 mm to the right mark and 43.3 mm to the left, 36.5 mm on average, putting HB's center at 745.2 mm. The length-based height needs a mean slope of 3.1° rather than 2.8°, so the gauge read about 0.3° low, within its expected error.
  - **Left and right differ, but the average cancels it.** The left mark is 13.6 mm higher by the two slopes and 13.8 mm by HM42, so those agree.
    - In the bike's frame, the glass puts the left grip 25.6 mm ahead of the right. The two straight lines from BRP give about 12.6 mm. That disagreement isn't explained.
    - Turning the bar about the head tube's axis moves a grip up by 0.44 mm for each millimeter it moves forward. So a bar turned about 2° to the right would put the left grip about 11–14 mm higher. That fits the height difference.
    - Each of these effects cancels in the left-right average to within about 0.3 mm.
  - **Length-based height (HM47–HM48).** From the top of the level laid across the board, the grip tops are 1030 mm (left) and 1010 mm (right) above it, 1020 mm on average.
    - The level rocks side to side, which explains the left reading 6 mm more than the 13.7 mm left-right difference above. The board's 0.2° cross slope accounts for about 2 mm of it. A rocking level tilts the two readings in opposite directions, so the average stands.
    - The board at this station is about 1.5 mm above each side's line between the axle spots (HM17, HM29).
    - With the level's top 57 mm above the board (HM48), HB's center is 749.6 mm above BB.
    - Sighting the grip top by eye adds about ±2 mm per side.
- **Bar clamp center,** to ±1.5 mm, so that the clamp-to-HB vector, the handlebar model, is good to about ±1.5 mm in length and ±1° in direction. Expected vector about `(−67, +44) mm`.
  - **Result: (502.3, 712.8) mm,** relative to BB in the axle-line frame. About ±1 mm fore-aft and ±1.5 mm in height. Fore-aft is the mean of four routes that agree within 1.7 mm: 501.3 (HM59), 502.2 (saddle tip, HM63), 502.6 (HM49) and 503.0 mm (glass near edges). The height is the mean of two methods that agree within 1.9 mm: 711.8 mm from the two triangulated distances and 713.7 mm from the height above the board.
  - **Distance from BRP (HM49): 725.4 mm, straight line.** The bar's center on each tape line is the near reading plus the 15.9 mm radius, or the far reading minus it.
    - On the right side, the two readings are 31.0 mm apart against the 31.8 mm bar. That fits Matt's suspicion that the far reading comes out about 0.8 mm short. With that correction, the right near, right far and left far readings all give 725.4 mm.
    - The left near readings give 735.4 mm. Their 21 mm span is narrower than the bar, which is impossible for a round bar. They're set aside until explained.
    - Using the far readings from both sides cancels the steering turn found in the wheelbase entry. A 1.6° turn moves each point about 0.8 mm.
    - Removing the 30 mm sideways offset and the 12.6 mm drop from BRP leaves 724.7 mm fore-aft.
  - **Distance from the front axle (HM50–HM51): 680.6 mm, straight line, from the bolt top to the bar's center.** The readings average 664.3 mm on the left and 665.0 mm on the right, 664.7 mm overall, and the 15.9 mm radius is added.
    - With the T-square square to the tape and the tape's end resting on it about 1 cm from the contact point, the reading is the distance to the bar's nearest point along the tape. The 1 cm offset lengthens it by under 0.1 mm, which is ignored.
    - The bolt top is 4.13 mm above the axle center, half the 8.26 mm bolt (HM11).
    - The bolt ends are 95 mm from the center plane (HM51) and the bar points 90 mm, so the sideways offset is about 5 mm. It changes the distance by under 0.1 mm.
    - Steering turns the axle and the bar together, so it doesn't change these distances. The 0.7 mm left-right difference is reading scatter.
  - **Front axle position: (714.5, 61.0) mm,** from the wheelbase entry below and the measured BB drop.
  - **Triangulated height: 711.8 mm.** The two distances fix the clamp together, solved iteratively.
    - Each 1 mm of front axle X error moves the height 0.34 mm.
    - Each 1 mm of BRP fore-aft error moves the clamp 1 mm fore-aft and 0.34 mm in height.
    - Each 1 mm of error in the HM50 distance moves the height about 1 mm.
    - Each 0.4 mm of axle height error moves the height 0.4 mm.
  - **Height above the board (HM52): 713.7 mm.** The bar's underside averages 951.0 mm above the level's top, so its center is 951.0 + 57 + 15.9 = 1023.9 mm above the board. HM47 puts HB's center 1059.75 mm above the board, 35.85 mm higher, at a station with the same warp. So the clamp center is 749.6 − 35.85 = 713.75 mm above BB.
    - A tape leaning 3° from vertical over 950 mm reads about 1.3 mm long. That may account for part of the difference from the triangulated height.
    - The bar sits 2 mm higher on the left, which fits the steering turn. The mean cancels it.
  - **Clamp to HB: (−57.7, +36.0) mm, 68.0 mm long, pointing 148.1° from forward.** About ±2 mm in each direction, so about ±1.7° in direction, from the HB and clamp results. Revised 2026-11-30 from (−56.0, +36.8) mm. The analysis below led up to the revision.
    - Both fore-aft distances run from the same BRP, so BRP's fore-aft uncertainty cancels in X.
    - In height, the two methods give 37.8 mm (triangulated) and 35.85 mm (both heights above the board). The second shares the board, the level and the warp with HB, so those errors cancel in it.
    - **Board-free check (HM62): 33.35 mm, if the HB string doesn't sag.** The bar's underside is 66.5 mm below the string near the center. Removing the bar's 15.9 mm radius and the grip's 17.25 mm leaves 33.35 mm. Steering moves points vertically only in proportion to their sideways distance from center, so it doesn't change this reading near the center.
      - The string read against the board (HM58 against HM52) gives 33.65 mm, which agrees within 0.3 mm. Both read the string near its middle, so any sag lowers both equally.
      - HM47 sighted the grip tops themselves and gives 35.85 mm. A string sagging about 2.5 mm at its middle would explain the difference. A sag check settles which to use.
      - Matt bumped the bar several times during the session. Steering cancels in left-right pairs, but a change in the bar's roll in its clamp would not. So the clamp and HB fore-aft readings should come from one sitting.
  - **One sitting from the saddle's front (HM63–HM66). The clamp agrees with the earlier readings, but HB comes out 6–8 mm farther back.**
    - The saddle's front is at X = −88.0 mm, from HM34's 733 mm from the glass.
    - **Clamp: X = 502.2 mm,** from the HM63 edges, with the saddle tip 12.8 mm above the clamp center (HM69). The bar's center is 591.15 mm from the saddle's front, straight line. Each edge pair spans 31.6 and 31.0 mm, against the 31.8 mm bar.
      - Taking the points as 30 mm either side of center gives 590.4 mm fore-aft. Each 10 mm of error in that offset moves it about 0.6 mm.       - The four routes agree within 1.7 mm: 501.3 (HM59), 502.2 (here), 502.6 (HM49) and 503.0 (glass near edges).
      - HM66 repeats the first reading exactly, so the bar didn't move during the sitting.
    - **HB: X = 438.0 mm,** from the HM64 lines and the 660 mm between the marks (HM43). The median gives 528.4 mm from the saddle's front to the midpoint of the marks, straight line.
      - The saddle front's height wasn't measured. Taking the marks as 50 mm above it gives 526.1 mm fore-aft. Each 15 mm of error in that height moves HB about 1.4 mm. Each 10 mm of error in the 660 mm moves it about 3 mm.
      - Earlier routes gave 446.5 (HM45, glass), 445.7 (HM40, BRP) and 443.8 (HM61, BRP). Today's figure is 6–8 mm behind those, more than these uncertainties allow.
      - Clamp to HB fore-aft from this one sitting: −64.3 mm, against −56.5 mm before.
    - **Not a roll of the bar, and not steering or the frame moving.**
      - Matt rules out roll: the bar is very securely clamped in the stem, and the stem on the steerer.
      - Steering can't explain it. The median formula gives the exact distance to the midpoint between the marks for any turn, as long as the marks stay 660 mm apart.
      - The frame moving can't explain it. Every distance in this sitting runs from the saddle, which is on the frame, and the clamp-to-HB difference doesn't use the glass at all.
    - **What's left is the inputs to the HB lines:**
      - the two HM64 readings, single readings each;
      - the 660 mm between the marks, a single reading (HM43);
      - the saddle front's height, which is assumed.
      - With 660 mm, matching the earlier HB position needs the HM64 lines to average about 629 mm, not 623.
    - **Resolved by the retakes (HM67–HM69).**
      - The marks are 660 mm apart, confirmed.
      - The saddle tip is 725.6 mm above BB, level with BRP, so the grip tops are about 40 mm above it.
      - The retaken lines, 627 and 625 mm, give HB at X = 442.4 mm. The left lines agree (626 and 627 mm), but the right ones don't (620 and 625 mm). So HM64's right reading is set aside, and the route uses 626.5 mm left and 625 mm right: X = 442.1 mm.
      - Each 2 mm of error in the 660 mm moves the route about 0.6 mm. Each 3 mm of error in the grip-top height moves it about 0.2 mm.
      - That's within 2.4 mm of the BRP routes and 4.4 mm of the glass route. The HB result uses the mean of all four.
  - **Grip height at HB (HM65): 33.83 mm by calipers,** the mean of six readings. HM46's 34.5 mm was larger. Using the caliper figure puts HB's center 0.33 mm higher than the earlier analysis did.
    - The catalog's Persuader 20° has (−72.8, +45.5) mm, 85.8 mm long. Rolling the bar can't change that length, so a different roll can't explain the 18.8 mm difference. Either the catalog bar's shape is off, or the HB inset differs from what the catalog assumes. The plan measures this vector precisely because the catalog bar is unverified.
- **Static saddle angle,** a spot check on the flat top of the nose, with the gauge zeroed on the board. It records whether the saddle is nose-level, and it's the reference for restoring in Phase 6.
  - **Rails at 6.5° (HM38),** from a straightedge held parallel to the rails, because the nose's flat is slightly bowed. Use the same method in Phase 6. They rise toward the front, as the saddle model assumes, so the nose sits about 1.5° up from level; the rails sit at 5° with the nose level.
- **BB drop below the axle line,** to ±1 mm. Predicted 58.4 mm with the SID fully extended.
- **BB to rear axle, horizontal,** to ±1.5 mm. With the BB drop it gives the chainstay length, which directly tests the rear Tuning Chip position (450 mm). Predicted horizontal distance 446.2 mm.
  - **Measured 447.6 mm (HM14, HM20–HM21),** from the BB's 821.0 mm and the rear axle's 373.4 mm from the glass. That gives a chainstay of about 451.7 mm against 450 mm.
  - The rear axle's two ends center at 376.0 mm on the drive side and 370.75 mm on the non-drive side. Each tape span matches its caliper diameter within 0.2 mm. Their 5.25 mm difference confirms the 1.8° turn found at the crank arms, and their mean cancels it.
  - The glass is plumb (HM57), so its lean doesn't explain the 1.7 mm difference from the model.
- **Wheelbase,** to ±2 mm. Predicted 1165.6 mm.
  - **Measured 1162.1 mm, about ±1.5 mm (HM53–HM54),** the mean of the two sides. The model gives 1163.1 mm with the fork at its measured 515 mm, so they agree within 1 mm.
    - Non-drive side: 1164.25 mm. The front bolt center is 1155.0 mm along the level, whose scale starts at the butted end, and the rear axle center is 9.25 mm behind the front of the 18.5 mm bolt (HM21). The front bolt's near and far edges are 8.0 mm apart against its 8.26 mm caliper diameter (HM11).
    - Drive side: 1159.0 mm as read, and the near and far edges are again 8.0 mm apart. Matt thinks the reading angle took 1–2 mm off it, which would make it 1160–1161 mm.
  - **The steering is turned about 1.1–1.7° to the right.** Turning about the head tube's axis moves the front axle's bolt ends fore-aft in opposite directions. That explains the non-drive side reading 3–5 mm longer, and the mean cancels it. Other readings point the same way:
    - The bar is 2 mm higher on the left at 9 cm out (HM52), which fits a turn of 1.6°.
    - The grips' 25.6 mm fore-aft difference (HM45) and 13.7 mm height difference (HM41–HM42) fit a turn of 2–3°.
  - **Front axle X: 714.5 mm,** the wheelbase minus the measured 447.6 mm from BB to rear axle. The model gives 717.2 mm. The 2.7 mm difference mirrors the rear center reading 1.7 mm long, which isn't the glass's lean: HM57 found it plumb.
    - The model figures come from a temporary Go test (now deleted). It placed the installed L rear-chip frame with a 12 mm EC44 cup, 372 mm wheels and a rigid fork with 44 mm offset, static with the axles level:
      - A2C 521: front axle (719.36, 58.44), wheelbase 1165.55, rear center 446.19.
      - A2C 516: (717.58, 60.19), 1163.53, 445.96.
      - A2C 515: (717.22, 60.54), 1163.13, 445.91.
      - A2C 514: (716.87, 60.89), 1162.73, 445.86.
- **Fork static A2C,** to ±1.5 mm, and lower headset cup height. Compare the fully extended fork with RockShox's 521 mm figure. The model treats this as length along the steerer. Its predicted axle-to-crown diagonal in the bike’s center plane is 522.9 mm. A tape to the side of the cup also needs the side-offset correction. The assumed cup is 12 mm. Each millimeter of fork length changes the frame angle by about 0.05°.
  - **Lower cup (HM18): 12 mm,** as assumed.
  - **Rough fork length (HM19), low weight.** 518 mm from the axle center to the steerer center at the bottom of the lower cup, measured parallel to the bike's center plane, so no side-offset correction applies. The predicted diagonal is 522.9 mm. With the 44 mm offset, 518 mm is an A2C of about 516.1 mm along the steerer, about 4.9 mm short of 521 mm.
  - **The fork rests below full extension (HM22).** It doesn't sag under the bike's weight, but pulling the bar up while pushing the front tire down extends it about 1 cm. So at rest it sits short of the length RockShox publishes, and the bike is measured as it's ridden, at its resting length.
  - **Model sensitivity.** Checked 2026-11-29 with a temporary test in `internal/catalog`: the installed size L rear-position frame, a 12 mm EC44 cup, 372 mm wheels, and a fork with a 44 mm offset, placed static with level axles.
    - A2C 521 mm: HTA 66.094°, BB drop 58.44 mm, crown race 458.48 mm above the front axle, head tube top 597.44 mm above the front axle.
    - A2C 516 mm: 66.320°, 60.19 mm, 454.88 mm, 594.08 mm.
    - A2C 511 mm: 66.545°, 61.95 mm, 451.27 mm, 590.71 mm.
    - Per millimeter of A2C: 0.045° of HTA, 0.35 mm of BB drop, 0.72 mm at the crown race and 0.67 mm at the head tube top.
  - **Why the HTA is 66.1°, not 68°.** Otso's 68° is the middle chip with a 490–495 mm fork and no lower cup in the chart. The same test gives 67.41° at the rear chip with a 495/51 fork on the 12 mm cup. The SID's 521 mm is 26 mm longer than that fork, with less offset, which slackens the head tube another 1.3°.
  - **Fork angle (HM23).** The Klein gauge on the fork read 66.4–66.7°, mean 66.58°, relative to gravity. That matches an A2C of about 511.5 mm. Its uncertainty is a few tenths of a degree, from the board's tilt and the gauge (HM4–HM6), so about ±5 mm of A2C.
  - **Rim geometry.** A rim of radius `r`, perpendicular to the steerer, has its lowest point at the rear, `r × cos(HTA)` below the steerer center, and its highest at the front, the same distance above. At 66.3°: 11.1 mm for the 55 mm cup, 10.0 mm for the 50 mm head tube (HM25, HM27). Each head tube reading below is corrected by the 2 mm of warp under the head tube (HM28).
  - **Lower cup (HM26).** Its steerer center is 825.0 mm above the board, 454.3 mm above the front axle center. That matches an A2C of **515.2 mm**.
  - **Head tube bottom (HM26).** Its center is 837.0 mm above the board, 466.3 mm above the front axle. That matches an A2C of **516.6 mm**. It sits 13.1 mm above the cup's center along the steerer, against the 12 mm cup (HM18), so the two agree within about 1 mm.
  - **Head tube top (HM24, HM27), front point only.** A 50 mm rim should put the front point 20.1 mm above the rear, but they read 14.5 mm apart.
    - The front point gives a center 964.5 mm above the board and a head tube length of 139.1 mm, against the chart's 140 mm. It matches an A2C of **515.4 mm**.
    - The rear point gives a 145.2 mm head tube and 523.7 mm of A2C, so it's the misread one, by about 5.6 mm.
  - **Summary.** The resting A2C is about **515 mm**, 6 mm short of 521 mm. The fork readings agree within 1.5 mm: the lower cup 515.2, the head tube bottom 516.6, the head tube top 515.4, and HM19 516.1. The BB drop gives 513–514, and the gauge 511.5 with about ±5 mm uncertainty.
- **Fork offset confirmed in Phase 0 (HM1):** use 44 mm.
- **Frame landmarks before the jig comes down.** Matt wants the frame settled before teardown (2026-11-30). Predictions are for the fork at its measured 515 mm; the 521 mm figures are superseded.
  - **BB to each axle, straight lines, to ±1 mm.** These settle whether the BB's glass position is off by about 2 mm or the frame really differs. See the frame check in the analysis section.
  - **Head tube fore-aft, to ±1.5 mm,** which tests reach. Predicted head tube top center `(409.5, 654.0) mm`, a leveled reach of 409.5 mm.
  - **The seat tube line,** which gives the seat tube angle from lengths, several times better than the Klein gauge. Predicted 73.37°, with the seat tube top at `(−140.3, 469.5) mm`.
- **Marks for restoring:**
  - the post's insertion, as a tape ring flush with the seat tube top and a tick across it and the frame
  - the saddle rails' graduations at the Drop Best clamp edges
  - **Recorded (HM55–HM56).** The seat clamp's top is even with the post's printed "12" mark, so no tape ring is needed. The rails' rear graduation is at −30 at the clamp's rear edge, with the saddle slammed forward to SQlab's limit. Matt restores by the rear mark alone.
    - The front edge sits just past +10; Matt places it at +12 or +13. The 43 mm clamp length puts it at +13. That doesn't affect restoring.

### Phase 4: stock Redshift head

The Drop Best bench model already tested bikegeo's end-to-end saddle prediction (see [Analysis after measuring](#analysis-after-measuring), item 6). For the stock Redshift ShockStop PRO (`redshift_shockstop_pro`), the static setback direction and size are already established as **7 mm rearward** from Redshift's archived technical chart and dimension photo ([ShockStop PRO source record](../../internal/catalog/seatpost_redshift_shockstop_pro.md)). The **clamp length**, which sets the rail-offset stop on every `/compare` build using the stock post, is now measured.

**Clamp length along the rails, recorded 2026-12-03:** **44 mm** (HM83). It replaced the 30 mm illustrative placeholder in [`internal/catalog/seatposts.go`](../../internal/catalog/seatposts.go), with provenance in [`seatpost_redshift_shockstop_pro.md`](../../internal/catalog/seatpost_redshift_shockstop_pro.md).

**Head swap skipped, 2026-12-03.** Matt ruled that swapping the stock head onto the post isn't worth the work. The swap would have measured the stock head's setback, the shaft bottom to clamp center length, the insertion and the clamp angle, and repeated the saddle check on the bike with a centered saddle.

- **Setback** stays at Redshift's published 7 mm. A reading of their dimension photo gave about 8 mm. This is the doubt most able to change a comparison: in that day's default `/compare`, 8 of the 18 rows had the saddle at a rail stop (7 rearward, 1 forward), and a 1 mm setback error moves a truly limited build's saddle miss by up to 1 mm.
- **Length** stays at 350 mm, which agrees with Redshift's drawing. An error mostly shifts the reported insertion.
- **Clamp angle** barely matters: each degree moves the predicted BRP only about 0.7 mm.
- **Saddle placement** already passed an end-to-end test with the Drop Best, within about 2 mm.
- **Unaffected:** the fit targets, measured with the Drop Best, and the stock post's sag step, which this phase wouldn't have measured.

Revisit it if Matt expects to ride the stock head on a new frame and a serious candidate sits at a rail stop.

**Maximum insertion, updated 2026-12-03:** the stock post's catalog maximum is **260 mm**, the figure on Redshift's 350 mm ShockStop PRO clearance drawing, in place of an illustrative 250 mm. [Source record](../../internal/catalog/seatpost_redshift_shockstop_pro.md#dimensions-and-compatibility)

### Phase 5: front-cockpit check

`HB` and `clamp_to_hb` are measured directly from the survey, and Matt confirmed 0 mm spacers under the stem, so the stem facts below overdetermine the stem against `bar_clamp_static`: the check is an independent test rather than a fit. The stem came off the bike once, for the upper headset and clamp height readings, and is back on.

- **Spacers below the stem, recorded 2026-12-02:** **0 mm**, per Matt.
- **Stem angle, recorded 2026-12-03:** about **7.7° down** from perpendicular to the steerer, six Klein readings from 7.6° to 7.9° on the stem's slightly concave body (HM86). A spot check. Matt accepted its disagreement with the surveyed bar clamp; see the cockpit check under [Analysis after measuring](#analysis-after-measuring).
- **Upper headset height, recorded 2026-12-03:** **7.11 mm** from the head tube's top face to the top of the headset top cover, stem off (HM84). Its seating wasn't rechecked before the stem went back on. Matt ruled that bikegeo uses **6 mm**, the figure for the Wolf Tooth ZS44/28.6 Performance or Premium Upper Headset with the low-profile cover, instead, for every frame. [Source and provenance](../../internal/catalog/frame_otso_fenrir_stainless.md#upper-headset-stack)
- **Steerer clamp height, recorded 2026-12-03:** **41.1 mm**, the mean of 41.3, 41.01 and 41.01 mm (HM85). The catalog's 40 mm default describes its hypothetical stems and is unchanged. No markings on the clamp faces or underside.
- **Head tube length, recorded 2026-12-01.** HM80 measured 140 mm between bare faces, matching Otso’s size L chart. HM81 measured 151 mm to the same top face from the lower cup bottom. The survey weights HM80 at 0.5 mm and HM81 at 1.0 mm (1σ), allowing more error in locating the cup edge. The two readings share the bare upper face. Their 11 mm difference initializes the fit. With the other workshop readings, the survey gives 11.37 ± 0.99 mm of cup projection. [Workshop readings](fenrir-measurements-manual.md#phase-5-stem-off-the-bike)

### Phase 6: restore the riding setup

**Closed, 2026-12-03.** Matt restores the bike on his own, without recorded checks. The list below stays as the reference for it.

- **Stem** reinstalled at its alignment mark, with headset preload set.
- **Drop Best** reinstalled at the recorded rail graduations, and the post inserted until the seat clamp's top is even with the "12" mark.
- **Saddle angle** within 0.5° of Phase 3, on the same gauge zeroed on the board. A matching saddle position alone doesn't prove the tilt matches.
- **BRP** within 2 mm of Phase 3, from a single reading.

## Analysis after measuring

Use the rear-position chart identified in Phase 0. Run the analysis in a temporary `scratch_fenrir_check_test.go` in `internal/catalog`, calling the real catalog parts and the `parts` and `assembly` placement code with the measured inputs. Record its exact inputs and outputs here before deleting it.

1. **Static targets.** Record the static BRP, the static HB, and the offset between them, with uncertainty bands.
2. **Dynamic targets.** Tip the frame nose-down by the pitch change from the measured fork sag. Then move the saddle by the Redshift sag motion. The Drop Best rides rigidly on the linkage, so it doesn't enter this conversion. The dynamic saddle angle is the static angle minus the pitch change.
3. **idmatch differences,** recorded as a curiosity.
   - **Dynamic comparison, 2026-11-29.** The idmatch jig has no suspension, so its static and dynamic positions are the same. The Fenrir's fork and Redshift post sag when ridden, so only its dynamic positions can be compared with idmatch. To convert:
     - The static BRP (−222.1, 725.4) mm and HB (444.5, 748.8) mm were rotated 0.726° nose-down about BB, the dynamic pitch change from Phase 1.
     - The BRP was then moved by the catalog ShockStop's 20% sag step, 4.3 mm down the shaft and 5.5 mm rearward perpendicular to it, along the dynamic seat tube. Recomputed 2026-12-02 with `assembly.StaticTransfer`, from the same static readings, at the 515 mm resting fork length.
     - Dynamic BRP (−217.0, 722.5) mm against idmatch (−219, 713.1): 2.0 mm forward, 9.4 mm higher.
     - Dynamic HB (454.0, 743.1) mm against idmatch (481, 726): 27.0 mm less forward, 17.1 mm higher. Updated 2026-11-30 for the revised static HB.
     - Dynamic BRP to HB: 671.0 mm forward and 20.6 mm up, against 700 and 12.9: 29.0 mm shorter, 7.7 mm higher.
     - The HB definitions differ: the Persuader's 80 mm inset against the jig's flat-bar grip center.
4. **Post check.** Not run beyond the clamp length: Phase 4's head swap was skipped.
5. **Frame check.** Compare the BB drop, chainstay length, wheelbase, and any optional frame landmarks with the model's static placement at the rear Tuning Chip, using the measured fork A2C and offset. Compare the measured A2C with RockShox's published value.
   - **Interim frame check, 2026-11-30.** A temporary Go test (now deleted) placed the installed L rear-chip frame with a 12 mm EC44 cup, 372 mm wheels and a rigid fork with 44 mm offset, static with the axles level. Outputs relative to BB, in mm:
     - A2C 515: rear axle (−445.91, 60.54), front axle (717.22, 60.54). Head tube top (409.50, 653.95), head tube bottom (465.63, 525.70), lower cup bottom (470.44, 514.70). Seat tube top (−140.28, 469.49). Chainstay 450.00, wheelbase 1163.13, rear center 445.91, BB drop 60.54. HTA 66.365°, STA 73.365°. Leveled reach 409.50, leveled stack 653.95, effective top tube 604.90. Frame pitch 1.475°.
     - A2C 516: rear axle (−445.96, 60.19), front axle (717.58, 60.19). Head tube top (408.99, 654.27), head tube bottom (465.22, 526.06), lower cup bottom (470.04, 515.07). Seat tube top (−140.65, 469.38). Wheelbase 1163.53, BB drop 60.19, HTA 66.320°, STA 73.320°, leveled reach 408.99, leveled stack 654.27.
   - **Heights match within 1.6 mm at A2C 515,** measured minus model:
     - lower cup bottom center +0.6 (515.3 against 514.7);
     - head tube bottom center +1.6 (527.3 against 525.7);
     - head tube top center +0.75 (654.7 against 653.95), which is the leveled stack;
     - BB drop +0.46 (61.0 against 60.54).
     - The head tube measures 139.1 mm long against the chart's 140 mm. The Klein's 66.58° fork angle agrees with the model's 66.37° within its ±0.3°.
   - **Wheelbase matches within 1.0 mm,** 1162.1 against 1163.1. That reading doesn't involve the BB.
   - **The BB's fore-aft position is 2 mm uncertain.**
     - The glass puts the BB 1.7 mm farther from the rear axle than the model does: 447.6 against 445.9, which is a chainstay of 451.7 against 450.0.
     - It puts the BB 2.7 mm closer to the front axle: 714.5 against 717.2.
     - A single error of about 2.2 mm in the BB's glass reading (HM13–HM15) would explain both, leaving each within 0.5 mm. If that's the cause, every fit position measured from the glass shifts by the same amount.
     - The other explanation is a real frame difference: a longer chainstay and a shorter front.
     - Straight BB-to-axle distances tell the two apart. The model predicts 450.0 mm to the rear axle and 719.8 mm to the front. The glass readings predict 451.7 and 717.1.
   - **Chainstay: 450 mm direct, both sides (HM70), exactly the model's 450.0 mm.** With the 61.0 mm BB drop, the rear center is 445.85 mm, and the wheelbase leaves a front center of 716.25 mm against 717.2. So the frame matches within 1 mm, and the glass's 447.6 mm rear center is 1.75 mm long.
     - Either the BB's glass reading (HM13–HM15) is 1.75 mm too far from the glass, or the rear axle's (HM20) is 1.75 mm too near. The rear axle's edge spans matched its calipers within 0.2 mm. The crank arm readings depend on the arms hanging exactly vertical.
     - If the BB reading is the one that's off, every fit position measured from the glass moves 1.75 mm forward: BRP, HB and the bar clamp. The clamp-to-HB vector doesn't change. A direct glass reading to the BB's axis would settle it.
   - **Seat tube top: (−143.5, 469.7) mm, an effective STA of 73.0°, against the model's (−140.3, 469.5) and 73.37°.** Provisional.
     - Height (HM71–HM72, HM74): 469.6 mm measured from the BB reading on the same level, and 469.8 mm from the rear axle reading. Both include a correction for the level's 0.11° slope relative to the axle line.
     - On that level, the BB and rear axle both read about 1.6 mm higher than the established heights do. So the readings share an offset, and measuring the seat tube relative to them cancels it.
     - Fore-aft (HM73): the aft and fore sides center at 678.0 mm from the glass, 143.5 mm behind BB. If the BB's glass reading is 1.75 mm off, it's 141.5 mm, an STA of 73.23°.
     - **Collar heights from both sides (HM77), 2026-11-30.** The level, placed again on each side, read 730 and 721 mm to the front and rear of the collar on the non-drive side, and 729 and 720 mm on the drive side. All four fit within 1.1 mm. The 9 mm front-to-rear difference matches the 10.1 mm a Ø34.9 mm top face tilted with the seat tube predicts. The survey assumes each placement sits within 1 mm of the HM71 placement.
     - With HM77, the solver puts the seat tube top at (−141.9, 469.1) mm against the model's (−140.7, 469.4), an STA of 73.16° against 73.32°. The height is ±1.6 mm, still short of the ±1 mm Phase 4 needs. Most of what remains (73%) is how well HM72 and HM74 tie the level's height to the BB.
     - **Board heights (HM78) and BB above the level (HM79) settle the height, 2026-11-30.** The board to the front of the seat tube top read 788 mm on the non-drive side and 787 mm on the drive side, with the warp there interpolated between the gaps under the saddle and at the BB. From the level, the BB read 257 and 255 mm. The survey now ties the long level to the board through its 57 mm height (HM48), with a shared offset for anything that makes readings from its top start higher or lower.
     - Seat tube top height: 469.1 ± 0.75 mm against the model's 469.4, inside the ±1 mm Phase 4 needs. Every level and board reading fits within 1σ, and reduced chi² is 0.89.
     - The shared offset solves to −1.5 ± 0.7 mm: readings from the level's top start about 1.5 mm lower than its 57 mm height over the board predicts. That's the same offset noted above for HM71–HM74, and measuring relative to the BB on the same level cancels it.
   - **Head tube lowest point, from the saddle tip (HM75): X = 449.0 mm against the model's 442.7.** Excluded from the survey on 2026-11-30 as a likely misread; the raw reading stays in the log.
     - The point is the bottom rim's rearmost, lowest point. It sits 25 mm from the head tube's center along the rim, so 22.9 mm behind it and 10.0 mm below it: Y = 517.3 mm from the measured head tube bottom.
     - From the saddle tip (−88.0, 725.6), 576 mm gives 537.0 mm fore-aft. The model predicts a straight line of 570.2 mm, 5.8 mm shorter.
     - Matt confirms the tape ran clear of the top tube.
     - **The fork contradicts it.** The fork ties the front axle to the head tube. With the measured heights, a head tube 6.3 mm forward would put the front axle about 6 mm forward too. Instead, the wheelbase and the direct chainstay put the front axle 1 mm behind the model (716.25 against 717.2).
     - Reconciling the two would take an HTA of 67.15°, 0.8° steeper than the model's 66.37°. The Klein read 66.58°.
     - So HM75 more likely carries a reading error of about 6 mm. The rim's lowest point is hard to sight where the down tube meets the head tube.
   - **Head tube top to seat tube top (HM76) confirms reach.** With the saddle off, Matt taped from the rear edge of the head tube's top face to the front and rear edges of the seat tube's top face: 538 and 572 mm. Both fit within 0.6 mm. The survey models the seat tube top as Otso's Ø34.9 mm seat clamp size; its edges in HM73 and HM76 sit on that rim. From `go run ./cmd/geosolve fenrir` on 2026-11-30, HM75 excluded, measured against the model at the solved resting fork length of 516.0 mm:
     - Reach 407.8 ± 1.6 mm against 409.0. Stack 656.0 ± 0.9 against 654.3.
     - Head tube angle 66.47 ± 0.13° against 66.32°.
     - Head tube bottom center (463.8, 527.4) mm against (465.2, 526.0).
     - Seat tube top (−141.4, 469.7) mm against (−140.6, 469.4), an STA of 73.24° against 73.32°.
     - Every head tube and seat tube landmark agrees within about 1.5σ. Reduced chi² is 1.001.
   - **The front axle sits about 2.5 mm behind the model.** Wheelbase 1161.4 ± 0.7 mm against 1163.5, front center 714.9 ± 1.0 against 717.6. These are the only frame figures beyond 2σ.
     - The head tube is 1.4 mm behind the model and the front axle 2.6 mm behind, so the fork places the axle 1.2 mm farther back than its 44 mm offset and 516 mm length predict.
     - A direct BB-to-front-axle tape, like HM70 at the rear, would tighten front center to ±0.6 mm and show whether the difference is real.
     - **Accepted, 2026-11-30.** After HM70 was loosened to ±1.5 mm, the front axle sits 3.2 mm behind the model and the wheelbase 2.2 mm short. Matt ruled it doesn't matter. The front axle enters neither the fit targets, which were measured against the BB, nor the Phase 5 cockpit check, nor the custom frame. A fork offset or frame within a millimeter or two of spec explains it. Front center and wheelbase now need ±2 mm in the survey. Both meet it, and their differences are under the 4 mm that need tolerates, so the solver no longer suggests readings for them.
   - **Gap analysis against the catalog chart, 2026-12-02: the measured bike and the charted bike are the same bike, and no geometry or placement bug turned up.** The comparison set the surveyed Fenrir beside the catalog's rear-chip size L chart with the fork as measured (`sid_d1_110_fenrir`, 514.5 mm at rest).
     - **Whole survey.** `go run ./cmd/geosolve fenrir` leaves the frame free, and `go run ./cmd/geosolve fenrir-catalog` forces it to match the chart. Reduced chi² is 0.777 free (63 degrees of freedom) and 0.789 forced (70). Forcing the chart adds 7 constraints and raises total chi² by about 6.3, under 1 per constraint. In the free survey, every frame and fork comparison with the chart is within 1.23σ. The extremes are reach, 2.2 mm short (z −1.23), and the chainstay, 1.1 mm long (z +1.09).
     - **Placement code.** A temporary Go test (now deleted) built a frame from the survey's solved dimensions and placed it with bikegeo's own frameset code: reach 407.43, stack 654.29, HTA 66.43°, head tube 139.92, STA 73.14°, seat tube 490.14, BB drop 60.85, chainstay 451.13, with the 514.5 mm fork, 12.25 mm lower cup and 16 mm fork sag. It reproduced all six surveyed key points within 0.06 mm, which is output rounding, with a frame pitch of 0.0008°. These are the BB, both axles, the seat tube top, and the head tube top and bottom. So bikegeo's placement agrees with the survey's 3D geometry.
     - **Key points, chart against measurement, dynamic.** With the chart and `sid_d1_110_fenrir`, each key point sits 1.2 to 2.8 mm from the measured bike. That is about the survey's own 1σ, and well inside Otso's published rounding.
     - **Fork length matters.** RockShox's published 521 mm length (`sid_d1_110`) instead of the measured 514.5 mm moves the front axle about 5.6 mm and the BB about 2.4 mm. It also changes the fitted stem from 110 mm −7° to 110 mm −10°. Use the measured fork when checking this bike.
     - **Fitting.** With the Drop Best and the default fit targets, the measured frame and the charted frame both choose a 110 mm −7° stem with no spacers, scoring 94.9 and 97.2. Matt confirmed there are no spacers under his stem.
6. **Saddle prediction.** From the installed insertion, rail position, and saddle angle, predict static BRP and compare it with the measurement. If they disagree, the frame landmarks isolate the frame and the bench readings isolate the post.
   - **With the Drop Best, as ridden, 2026-12-02.** Insertion is 126 mm of shaft below the seat clamp's top (HM55, with the "12" mark 126 mm above the shaft bottom), less the clamp's 3.3 mm above the seat tube's top face (HM82): 122.7 mm. The rail offset is −8.5 mm, the forward limit for the 43 mm clamp (HM56). The static saddle angle is HM38's 6.5°, a spot check: each degree moves BRP about 0.7 mm. The prediction runs in `go run ./cmd/geosolve fenrir`, under "Installed Saddle Prediction", at the survey's solved fork length. Gaps are measured minus predicted, in mm. The part models' 1σ is about 2.9 in X and 2.7 in Y.
     - From BB: X −221.11 against −218.77, gap −2.34 (z −0.70). Y 725.34 against 723.61, gap +1.73 (z +0.63).
     - From the solved seat tube top, which leaves out the frame chart: X gap −0.24 (z −0.08), Y gap +2.23 (z +0.79).
     - So the catalog places the saddle within about 2.3 mm of where it is. The seat tube top comparison puts most of the X gap in the frame, and leaves a 2 mm height gap for the post and saddle, inside their uncertainty.
     - Fitting instead of predicting gives the same answer. `bikegeo bike` with the rear-chip frame, this post, and the fork as measured (`sid_d1_110_sag15`, 514.5 mm at rest) reaches the default BRP target. It chooses 120.5 mm insertion against the installed 122.7 mm, and a −5.4 mm rail offset against the installed −8.5 mm: the saddle about 2 mm higher and 3 mm farther back, about the same gap as the prediction. Using the published SID length (`fork_a2c=521`), the fit reaches the target height at the forward rail limit, with BRP 0.8 mm behind the target. Pinning the installed settings in `/bike` (`fork=sid_d1_110_sag15&post_insert=122.7&rail_offset=-8.5&rail_pitch=5.8`) puts dynamic BRP 3.1 mm forward of and 1.5 mm below the target, matching the prediction. Fitting sets the rails at the SQlab's 5° level pitch, a little under Matt's 5.8° as ridden.
   - **With the stock head.** Not run: Phase 4's head swap was skipped.
7. **Cockpit check.** With the Phase 5 stem and headset dimensions, predict the static bar clamp from the surveyed head tube top and steering direction, and compare it with the measured clamp. Report the surveyed head tube top’s horizontal and vertical offsets from the catalog prediction separately. Record the clamp-to-HB vector with its uncertainty, both as measured and rotated into the dynamic state by the fork-sag pitch change. This vector is the handlebar model.
   - **Stem check, 2026-12-03.** A temporary Go test (now deleted) in `internal/survey/fenrir` placed stems with a 41.11 mm clamp, 0 mm spacers and the 6 mm upper stack on the rear-chip size L frame, and laid each clamp offset along the surveyed steerer from the surveyed head tube top. The surveyed clamp sits 15.29 mm up the steerer and 110.93 mm forward of it from that top, which a 111.5 mm stem at −5.8° reproduces. Gaps are measured minus predicted clamp (X, Y), in mm:
     - 110 mm at −6°: (+1.3, +0.8).
     - 110 mm at −7°: (+0.8, +2.7).
     - 110 mm at −7.7°, the Klein angle: (+0.4, +4.0).
   - A nominal 110 mm stem at −6° fits the survey. The Klein angle puts the clamp about 4 mm low. The gauge sat on a concave surface that needn't be parallel to the stem's centerline. **Accepted, 2026-12-03.** Matt ruled the difference doesn't matter: the Klein reading is a spot check on a concave surface, and the stem angle doesn't enter the fit targets or the measured clamp-to-HB vector. The reading isn't encoded in the survey, so no needed precision changes. With HM84's 7.11 mm in place of 6 mm, the −6° gap is (+1.8, −0.2).
   - **Hand position prediction, 2026-12-03.** A temporary Go test (now deleted) in `internal/catalog` assembled `frame=otso-fenrir-stainless-rear&size=L&fork=sid_d1_110_fenrir&sag=14.545454545&cup=12.25&post=redshift_shockstop_pro_drop_best&post_insert=122.7&rail_offset=-7.5` with `query.ParseBike`, then attached a 110 mm −6° stem with a 41.11 mm clamp, 0 mm spacers and the measured Persuader, over the 6 mm upper stack. The fork is 514.5 mm at rest, with 16 mm of sag in the dynamic state. HB from BB, in mm, gaps measured minus predicted:
     - Static: predicted (445.15, 747.50) against (444.30, 748.65), gap (−0.85, +1.15).
     - Dynamic: predicted (454.59, 741.79) against (453.75, 742.96), gap (−0.84, +1.17).
     - The survey's HB σ is (1.68, 1.27), so both gaps are within 1σ.
     - The static gap is the frame chart's head tube top, (−2.20, +0.42), plus the stem check's clamp gap, (+1.3, +0.8).
     - This tests the frame, headset and stem placement from BB, but it isn't fully independent: the clamp-to-HB vector comes from the same survey, and 110 mm −6° is a nominal stem judged against that survey. Ten more millimeters of stem would move HB (+9.5, +3.0); a stem 1° lower, (+0.6, −1.8).
     - `/bike` uses the catalog's 40 mm stem clamp instead, and puts dynamic HB at (454.80, 741.28).
9. **Saddle fore-aft check, 2026-12-05.** For [frame decision question 5](../FRAME_DECISION.md#5-brp-investigation-and-adjustment), Matt slid the saddle forward and tied it, the bar and the seat clamp to the top cap on the steerer (HM87–HM92). The survey models the cap's hex socket on the steering axis, from the head tube's top face by the upper headset, the stem clamp and the 34 mm of spacers and cap above the stem (HM84, HM85, HM87), and the slid saddle as the surveyed one moved along the tail-to-BRP line, the rail direction HM38 measures. From `go run ./cmd/geosolve fenrir --observations`, measured against solved, in mm:
   - **Slide from the rail marks (HM88):** 5.0 against 5.4. The Drop Best's 43 mm clamp ran from −30 to +13 at the surveyed position; its front edge read +8.
   - **Saddle tip to cap (HM89):** 455 against 455.5 (0.4σ).
   - **Cap to the bar's near surface beside the stem (HM90):** 115 against 116.7 (0.5σ). The touch point's distance from the center plane wasn't recorded; the survey assumes 25 mm and carries a 3.5 mm σ.
   - **Seat clamp top to cap (HM91):** 580 against 578.2 (1.0σ).
   - **Cap to BRP, horizontal (HM92):** 589 against 589.9 (0.5σ).
   - **Cap height (HM87):** 82.22 against 82.5.
   - So the saddle, frame and cockpit models agree with these readings within their errors. Static BRP solves at (−221.11 ± 1.54, 725.34 ± 0.72), 0.28 mm forward of the targets, and the fork's resting length at 514.70 ± 1.12 mm. **Kept, 2026-12-05:** Matt left the session's targets and its 514.5 mm fork unchanged, since the shift is a tenth of BRP's 1σ.
   - **The tape held out, 2026-12-05.** HM89 also enters the fit, so its 0.4σ above checks agreement within the fit. Solved again without HM89, with a temporary output for the saddle tip to cap distance, the survey predicts 455.90 ± 1.42 mm from the other readings (largest error-budget shares: HM92 39%, HM88 15%, HM90 7%). The tape's 455 is 0.9 mm short, 0.4σ against the prediction and the tape's 1.5 mm combined, so no tape or modeling bias shows. HM92 is itself a tape reading from the same cap socket, so a bias at the cap end common to both would not show here.
   - **HM24.aft excluded by name, 2026-12-05.** The head tube top's rear reading is the misread one (Phase 3, head tube top). It had sat just past the solver's 3σ blunder cut; these readings moved it just inside, which would have lengthened the fork 1.4 mm and raised the stack 1.6 mm. Matt ruled it excluded.
8. **Updates.** Replace placeholders and targets with measured values:
   - ~~the upper headset height in `parts.DefaultUpperStackMm`~~ done 2026-12-03: 6 mm (Wolf Tooth ZS44/28.6 Performance or Premium Upper Headset with the low-profile cover), which the measured session also uses
   - the stock Redshift clamp length (done; its setback and length stay as published) in [`internal/catalog/seatposts.go`](../../internal/catalog/seatposts.go), with provenance in [`seatpost_redshift_shockstop_pro.md`](../../internal/catalog/seatpost_redshift_shockstop_pro.md)
   - the static and dynamic targets in [`RIDER_FIT.md`](../RIDER_FIT.md) and the catalog's default fit targets
   - the clamp-to-HB vector, the input to the one-handlebar model on the Active Roadmap

A difference larger than the combined uncertainty is a finding. It's one of: a model defect, a wrong catalog value, a wrong installed input, or a measurement error.
