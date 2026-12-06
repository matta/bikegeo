# Manual Measurements

This document contains the manual measurements made against Matt's personal Otso Fenrir bicycle.

# Date: 2026-11-24

# Measurements

- Redshift Seat Post shaft inserted to the "12" mark printed on the shaft.
- Redshift shaft graduations: the printed marks run from "1", 23.6 cm above the bottom tip of the shaft, down to "12", 12.6 cm above it, in 1 cm steps. They are reference marks only. Matt confirmed the "12" position and its unit on 2026-12-02.

- Redshift with Drop Best installed
  - Static shaft-edge-to-saddle-tail distance with Drop Best installed. Measured by removing the seatpost and saddle from the frame, then leveling the seatpost shaft on a flat surface (the shop workbench) and measuring the distance from the bottom of the seatpost shaft (the edge closer to the workbench, the bottom edge in this orientation) to the workbench. I leveled the shaft relative to the workbench by ensuring the shaft was equidistant from the workbench at all points along its visible length. The rear edge of the saddle rests square on the workbench. The rearmost tail of the seat is touching the workbench. In seatpost relative coordinates, this measures the perpendicular rearward distance from the rear edge of the seatpost shaft (specifically, the rearmost point on the shaft) to the rear of the seat. Measurement: 12.8 cm using a ruler, eyeballing while viewing from the side. Accuracy is likely ±1 mm. I eyeballed the curved tangent of the round shaft from the side while holding a ruler upright by hand with the ruler squared to the bench and read at shaft-edge eye level. The 0 graduation on the ruler was flush with the workbench.
    - The 12.8 cm reading above is the height of the shaft's lower edge, so the shaft centerline sat 128.0 + 13.6 = 141.6 mm above the workbench (Ø27.2 mm shaft).
    - Drop Best rail-clamp edges above the workbench, in the same setup: rear edge **83.0 mm**, front edge **126.0 mm**.
    - Drop Best rail-clamp length, along the center of the saddle rails with a ruler: **45 mm**.
      - Re-measured 2026-12-05 along the rails: **43 mm**. This reading replaces the 45 mm one; the clamp-edge heights above (43.0 mm apart) and the rail marks on the bike (rear edge at −30, front edge at +12 or +13) agree with it.
    - Bottom tip of the shaft to the Drop Best rail-clamp center, parallel to the shaft: **35.6**, **35.7**, **35.8 cm** (three readings). The clamp center sits well behind the shaft, so the ruler reading carries an estimated ±2–3 mm.
    - With this exact setup, the forward +30 mm graduation on the saddle rails (at the center of the rail) measured 14.4 cm vertically from the workbench using the same flush-0 ruler method. The saddle rails leaned ~8° from vertical, with the nose end tilting toward the bottom (open end) of the seatpost shaft (82° between the lower shaft and the noseward rails). The angle was measured with a Klein electronic digital angle gauge zeroed to 0° on the workbench, lined up with the rails by eye (approximate reading, higher uncertainty).

- SQLab 610 ERGOLUX active 2.1 (14 cm) saddle
  - **Bench measurements (2026-11-28; straight `7.0 mm` round saddle rails resting flat on workbench):**
    - Workbench (bottom of rails) to `BRP` (`W70`), perpendicular to workbench: `40.5–41.0 mm` (measured). Subtracting `3.5 mm` rail radius gives rail-centerline to `BRP` (`RailToBrpHeightMm`): **`37.0–37.5 mm`** (midpoint `37.25 mm`; supersedes the `45.0 mm` illustrative guess in `internal/catalog/saddle.go`).
    - Workbench (bottom of rails) to `SitBones` (sit-bone support landmark), perpendicular to workbench: `53–54 mm` (measured). Subtracting `3.5 mm` rail radius gives rail-centerline to `SitBones`: **`49.5–50.5 mm`**.
    - `SitBones` elevation above `BRP` perpendicular to the straight rails (`SitBonesElevationMm`): **`12.0–13.5 mm`** (midpoint `12.75 mm`; reconciled 2026-11-28 — supersedes prior `+10.0 mm` in `docs/SQLAB_SADDLE.md`).
    - `BRP` (`W70`) longitudinal position on rails (`RailCenterToBrpMm`): **`+20.0 mm ± 2 mm`** (measured directly at the `+20 mm` rail graduation; supersedes the unverified `+32.0 mm` derivation in `docs/SQLAB_SADDLE.md` and agrees within `3 mm` of its `+23.0 mm` external estimate).
    - Overall length (`TIP` to `TAIL`): **`275 mm`** (`27.5 cm`, measured; supersedes prior `280 mm`).
    - `R-30` (`-30 mm` rail mark) to `TAIL` (rear of saddle), parallel to workbench: **`97 mm`** (measured; agrees within `1 mm` of prior `98 mm`, and implies `TIP` to `R+30 = 275 − 97 − 60 = 118 mm`).
    - `TAIL` (rear of saddle) to `SitBones`: **`80 mm`** (reconciled 2026-11-28 — prior value retained; earlier `70 mm` bench reading was a mis-measurement) → implies `R-30` to `SitBones = 97 − 80 = 17 mm` (`RailCenterToSitBonesMm = −47.0 mm`, agreeing within `1 mm` of prior `−48.0 mm`).
  - **Prior hand-measured dimensions retained from `docs/SQLAB_SADDLE.md`:**
    - Marked straight rail span (`R+30` to `R-30` → `RailLengthMm`): **`60.0 mm`** (measured).
    - Rail pitch with flat nose horizontal: **`~+5°`** rising rear-to-front (owner-reported 2026-11-23).
  - **Mapping to `parts.SaddleDimensions`** (longitudinal stations and heights use rail-centered `SaddleLocal`):
    - `RailLengthMm`: **`60.0 mm`** (settled).
    - `RailCenterToBrpMm`: **`+20.0 mm ± 2 mm`** (settled — directly measured at `+20 mm` rail mark).
    - `RailCenterToSitBonesMm`: **`−47.0 mm`** (settled — `−30 mm` minus `97 − 80 = 17 mm`; agrees within `1 mm` of prior `−48.0 mm`).
    - `RailToBrpHeightMm`: **`37.25 mm`** (`37.0–37.5 mm`, settled — `40.5–41.0 mm` minus `3.5 mm` rail radius).
    - `SitBonesElevationMm`: **`12.75 mm`** (`12.0–13.5 mm`, settled — perpendicular to straight rails).
    - `TailXMm`: **`−127 mm`** from R0 (`−30 − 97`). `NoseXMm`: **`+148 mm`** (`−127 + 275`). Both stations are projected along the rails.
    - `LevelRailPitchDeg`: **`+5°`** (owner estimate of the rail pitch counterclockwise from horizontal with the flat nose level).

# Fenrir check readings

The running log for the [Fenrir physical check](fenrir-measurements.md). The plan lists the facts to confirm. Methods are settled during measurement, so each entry records how its reading was taken. Entry conventions are in [`AGENTS.md`](AGENTS.md).

## Phase 0: fork identification

- HM1, 2026-11-29. Matt identified his 110 mm RockShox fork as a SID Ultimate 3P, model `FS-SID-ULT3-D1`, serial `49t42942566`. [Fork dimensions](../../internal/catalog/fork_rockshox_sid.md#sid-ultimate-3p-d1) · [Fenrir predictions](../../internal/catalog/frame_otso_fenrir_stainless.md#matts-installed-fork)

## Phase 1: fork sag

- HM2, reported 2026-11-29. Matt measured fork sag twice on the installed SID. R1 = 16 mm. R2 = 16 mm. The plan uses these as seated sag. Matt did not specify the measuring method or rider position.

## Phase 2: jig setup

Reported 2026-11-29. The bike is on the board with the rear tire pressed against the window glass.

- **HM3 — Glass.** Matt measured the gap from the upright reference level to the glass. The gap was **12 cm at axle height** and **12.6 cm at seat height** (Matt corrected the seat-height unit to cm). The gap widened by **6 mm** between those heights. HM30 finds the glass plumb, so this widening reflects the reference level's tilt, not the glass's.
- **HM4 — Local tilt readings.** The uncalibrated Klein read **“0.5% degrees”** on the board under the rear tire and **“0.6%”** on the reference vertical level, in Matt’s wording. The display units and direction of tilt are unconfirmed.
- **HM5 — Tilt over the wheelbase.** Matt laid a long level on the board lengthwise, spanning the front and rear axle positions. The level is about **10 cm longer than the wheelbase**. The Klein on the long level read **0.2°**. Matt suspects some warp in the board.
- **HM6 — Instrument comparison.** The bubbles on two levels appeared level when the Klein showed **0.2° to 0.4°**. Matt also confirmed he had completed the end-for-end check on the long level. The cause of the discrepancy is open.
- **HM7 — Front axle.** With the bike upright, Matt read from the board to the front axle bolt with the ruler at the board's edge, directly below the bolt end, so it had no sideways slant. **36.9 cm** at the bottom edge and **37.25 cm** at the top edge. **Discarded** 2026-11-29: its 3.5 mm span fails the bolt-width check (HM11). Replaced by HM10.
- **HM8 — Rear axle.** Same method as HM7. **36.6 cm** at the bottom edge and **38.3 cm** at the top edge. **Superseded** 2026-11-29 by Matt's retake in HM10.
- **HM10 — Axle heights, retaken.** Same method as HM7, from the board to the bottom and top edges of each axle bolt end.
  - Non-drive side rear: **36.4 cm** and **38.3 cm**.
  - Non-drive side front: **36.85 cm** and **37.7 cm**.
  - Drive side front: **36.8 cm** and **37.65 cm**.
  - Drive side rear: not measurable, because the derailleur is in the way.
- **HM11 — Front axle bolt diameter.** Calipers. R1 = **8.24 mm**, R2 = **8.28 mm**.
- **HM12 — Board under the BB.** Matt reports the board is flat under the BB, reading **0.2°**, lower on the non-drive side.
- **HM16 — Board warp, non-drive side.** Matt laid the long level along the board from axle to axle, under the non-drive crank. A **1.6 mm** shim slips under the level at the BB before it fills the gap. **Superseded** 2026-11-29 by HM29, because how the level rested wasn't recorded.
- **HM17 — Board warp, drive side.** There's a crown about **35 cm** behind the front axle.
  - With the level resting on the board: a **2.5 mm** shim fits under it at the front axle, and a **1 mm** shim under the BB.
  - With the level pressed down at the front axle, pivoting on the crown: a **4.4 mm** shim fits under the BB and a **5.8 mm** shim under the rear axle.
- **Note on the tires.** Matt reports the rear tire is more worn than the front.
- **HM18 — Lower headset cup.** **12 mm**.
- **HM19 — Fork length, unloaded.** From the center of the front axle bolt to the approximate center of the steerer at the bottom of the lower headset cup, measured parallel to the bike's center plane, by eyeballing a line perpendicular to the steerer across a large gap. R1 = **51.8 cm**, R2 = **51.8 cm**, taken two different ways. It reads the same on both sides. Matt rates it rough and asks that it get low weight: the gap made the perpendicular hard to judge, and the distance is beyond what his eyes can focus on clearly.

## Phase 3: as ridden, Drop Best installed

- **HM9 — BB height.** Reported 2026-11-29. Matt measured vertically from the board up to the BB on both sides. Non-drive side: **30 cm** and **32.55 cm**. Drive side: **29.9 cm** and **32.6 cm** (Matt's wording: "drive side rear").
- **HM13 — Glass to BB, drive side.** Horizontal from the rear glass to the near and far edges of the BB on the drive side. R1: **81.3 cm** and **83.7 cm**. R2: **81.3 cm** and **83.6 cm**.
- **HM14 — Glass to crank arms.** Horizontal from the rear glass to the near and far edges of each crank arm, with that arm pointing down.
  - Non-drive arm: **79.5 cm** and **84.2 cm**.
  - Drive arm: **79.9 cm** and **84.8 cm**.
- **HM15 — Crank arm widths.** Calipers, across each arm in the same direction as its HM14 reading.
  - Drive arm: R1 = **48.17 mm**, R2 = **48.78 mm**, R3 = **48.21 mm**.
  - Non-drive arm: R1 = **47.77 mm**, R2 = **47.92 mm**, R3 = **47.59 mm**.
- **HM20 — Glass to rear axle.** Horizontal from the rear glass to the near and far edges of each axle end.
  - Drive side, to the edges of the hollow axle's bore: **37.3 cm** and **37.9 cm**. R1 and R2 the same.
  - Non-drive side, to the edges of the axle bolt: **36.15 cm** and **38 cm**. R1 and R2 the same.
- **HM21 — Rear axle end diameters.** Calipers. Drive side hollow axle bore: **6.18 mm**. Non-drive side axle bolt: **18.5 mm**.
- **HM22 — Fork extension.** Matt reports the fork doesn't sag under the bike's weight. Pushing down on the front tire while pulling up on the bar extends it **a centimeter or so**. He doesn't know whether this is a setup issue, normal for a fork converted from 120 mm to 110 mm travel, or something else.
- **HM23 — Fork angle.** Klein gauge on the fork, relative to gravity: **66.6°**, **66.4°**, **66.6°**, **66.7°**.
- **HM24 — Head tube top, non-drive side.** From the board to the top edge of the head tube, not including the headset cap, sighting horizontally by eye across to the point in the bike's center plane. Rearward, lowest point: **96 cm**. Forward, highest point: **97.4 cm** or **97.5 cm**, which was harder to read.
- **HM25 — Head tube end diameters.** Lower headset cup: **55 mm**. The frame's head tube at its lower end: **50 mm**.
- **Method note.** Matt sighted horizontally by eye to each point for HM24, so these readings carry that error.
  - The rearward 96 cm reading is discarded (2026-12-05): against the head tube's rim geometry and the forward reading, it's misread by about 5.6 mm.
- **HM26 — Lower headset cup and head tube bottom, non-drive side.** From the board to each lowest point, sighting horizontally by eye as in HM24. Lowest point of the lower headset cup: **81.4 cm**. Lowest point of the frame's head tube: **82.7 cm**.
- **HM27 — Head tube top diameter.** Matt reports **50 mm**, the same as at the bottom.
- **HM28 — Board warp, non-drive side, at the head tube.** With the long level laid from axle to axle, the board rises right about where the head tube readings were taken. A **2 mm** shim fits under the level directly under the front axle. No shim fits under it directly under the head tube.
- **HM29 — Board warp, non-drive side, retaken.** The level laid from axle to axle on the non-drive side, resting naturally. Shim gaps under it at the spots where the heights were read: front axle **2.17 mm**, BB **1.64 mm**, rear axle **0.00 mm**, directly below the head tube **0.00 mm**.
- **HM30 — Glass.** Matt reports the glass is straight, with no detectable warping or bowing. A plumb bob, a small bolt on sewing thread hung close to the glass, showed no noticeable tilt.
- **HM31 — BRP height.** From the board to BRP, using the long level and a carpenter's square. Non-drive side: R1 = **103.7 cm**, R2 = **103.8 cm**. Drive side: R1 = **104.0 cm**, R2 = **104.0 cm**.
- **HM32 — Glass to BRP.** Horizontal. R1 = **59.9 cm**, R2 = **60.0 cm**, R3 = **59.59 cm**.
- **HM33 — Glass to the saddle's rearmost points.** The tail has a rearmost lobe on each side. Non-drive lobe: **45.2 cm**. Drive lobe: **45.6 cm**. Each measured twice with the same result. Matt checked that the saddle points straight toward the bar.
- **HM34 — Glass to the front of the saddle.** **73.3 cm**.
- **HM35 — Board warp under the saddle.** Shim gaps under the long level: non-drive side **2 mm**, drive side **1.4 mm**.
- **HM36 — BRP height, retaken.** Non-drive side: **103.8 cm**. Drive side: **104.0 cm**. Method, also used for HM31: the long level stands on the board as a straightedge, with cm marks every 2 mm. A carpenter's square slides along it, its long edge parallel to the level, and is lowered until it touches BRP. The reading is where the square's corner falls on the level's marks. Both readings sat close to a 2 mm mark.
- **Note on locating BRP.** The saddle's sides are soft, so each time Matt applies the 70 mm jig to find BRP, it may land in a slightly different place. He estimates 2–3 mm.
- **HM37 — Nose to BRP.** **13.4 cm**.
- **Note on saddle length.** Matt thinks the bench's 275 mm length (2026-11-28) is short, because the rounded ends were measured along the rails rather than horizontally on the bike.
- **HM38 — Rail angle, static.** Matt held a straightedge parallel to the saddle rails by eye and read it with the Klein gauge: **6.5°**. The gauge was zeroed on the long level resting on the board between the two axles. The flat of the nose is slightly bowed, so it wasn't used. Matt confirmed the rails rise toward the front.
- **HM39 — Glass, plumb check details.** The thread hung from slightly above saddle height down to about BB height, where the glass ends. Matt saw no tilt at all, though he notes the check is hard to read against clear glass. The Klein gauge, zeroed on the board as in HM38, reads the glass at **0.1°**.
- **HB marks.** Matt marked HB on tape at the top of each grip and measured to those marks, because they can be found again exactly. He didn't measure to the grips' front and rear edges, which would need sighting by eye.
- **HM40 — BRP to HB marks, straight line.** Left: **75.2 cm**. Right: **74 cm**.
- **HM41 — Slope from BRP to HB marks.** Klein gauge along each line. Right: **2.3°**. Left: **3.3°**. The gauge's zeroing wasn't stated.
- **HM42 — Slope between the HB marks.** Klein gauge: **1.2°**, left higher.
- **HM43 — HB mark to HB mark, straight line.** **66 cm**.
- **HM44 — BRP to the HB midpoint.** From the midpoint of the line between the HB marks, projected rearward to BRP, meant as the distance in the bike's center plane: **66.6 cm**.
- **HM45 — Glass to HB marks.** Horizontal. Left: **127.1 cm**. Right: **126.5 cm**.
- **HM46 — Grip diameter at HB.** Vertical: **34.5 mm**.
- **HM47 — HB marks above the level laid across the board.** The long level lay across the board, parallel to the bar and almost directly under the grips. It wobbles side to side easily there. The tape couldn't reach the top of the grip directly, so Matt sighted by eye where the top was. From the top of the level to the top of each grip above HB: left **103 cm**, right **101 cm**.
- **HM48 — Height of the level used for HM47.** Calipers, from its resting face to its top face: **57 mm**.
- **HM49 — BRP to the bar beside the stem clamp, straight line.** From static BRP to the bar's far (front) and near (rear) edges as seen from above, at points 3 cm either side of the stem clamp's center. Two passes each. "As seen from above" only names which edges were read. The tape ran straight from BRP down to the bar, not in a horizontal plane, because the two ends are at different heights.
  - Right: far **74.0** and **74.1 cm**; near **70.9** and **71.0 cm**.
  - Left: far **74.0** and **74.1 cm**; near **71.9** and **72.0 cm**.
  - Matt suspects the far reading comes out up to 1 mm short, because of how the tape meets the bar.
- **HM50 — Front axle bolt top to the bar's underside, straight line.** From the top of the front axle bolt end on each side to the bar, at points 9 cm either side of the stem clamp's center. The bar's clamp area is a constant diameter that far out. "Underside" means the bar's nearest point along the tape, not its lowest point by gravity. Matt found it with a T-square held against the tape, sighting perpendicular to the tape where it meets the bar.
  - Left: **66.3**, **66.5**, **66.5 cm**.
  - Right: **66.4**, **66.6**, **66.5 cm**.
  - Method, for all six readings: the T-square was butted against the bar, perpendicular to the tape. The end of the tape rested on the T-square about 1 cm from the point where it touched the bar.
- **HM51 — Front axle bolt ends, left to right.** **19 cm** apart. Matt's words: "or 9cm from center plane to bolt end on each side".
- **HM52 — Bar underside above the level on the board.** Vertically from the bottom of the bar, 9 cm either side of the bike's center plane, down to the top of the level laid on the board (the 57 mm level, HM48). Left: **95.2 cm**. Right: **95.0 cm**.
- **HM53 — Wheelbase, non-drive side.** The end of the long level was butted against the front of the rear axle bolt end, which protrudes. Read along the level to the front axle bolt end: near edge **115.1 cm**, far edge **115.9 cm**. Matt confirmed the level's scale starts exactly at the butted end.
- **HM54 — Wheelbase, drive side.** The tape was held by hand at the rear axle's center, judged by eye, and read to the front axle bolt end: near edge **115.5 cm**, far edge **116.3 cm**. The frame gets in the way of placing anything precisely on the rear axle there, so Matt read the front end at an angle. He thinks that may have read up to 1–2 mm short.
- **HM55 — Seatpost insertion mark.** The top of the seat clamp is even with the **"12"** mark printed on the seatpost. No tape ring is needed.
- **HM56 — Saddle rail graduations at the Drop Best clamp.** Rear edge even with **−30**. Front edge just past **+10** and well short of **+20**. Matt sets the saddle by the rear mark alone, slammed as far forward as SQlab allows.
- **HM57 — Glass lean, plumb thread.** A plumb thread hung slightly away from the glass. Gap from the thread to the glass: **4.2 mm** at saddle height and **4.2 mm** at BB height. The two looked exactly the same to Matt.
- **HM58 — HB string above the long level.** A string taped between the HB marks on top of the grips. The long level lay on the board along the wheels, axle to axle, as in the warp checks. Vertically from the level up to the string, left and right of center: left **102 cm**, right **101.5 cm**.
- **HM59 — BRP to the bar's front, retaken with a T-square.** The T-square sat beside the stem, its long edge touching the bottom of the bar and its short edge touching the front. The tape ran above the bar, hooked on the short end of the T-square, to static BRP. Matt notes this reads 25.6 mm longer than the true distance to the bar's front, the width of the T-square. Left **76.5 cm**, right **76.6 cm**.
- **HM60 — HB on the grips.** HB is set **53 mm** from the inboard clamp of the SQlab 711 grips on the bike. That's where Matt's middle finger rests naturally on these grips. Matt confirms it's the same point as 80 mm in from the cut bar end, though only roughly: the grips cap the bar end with rubber, so the end can't be measured from exactly.
- **HM61 — BRP to the HB string, straight line.** From static BRP to the string between the HB marks, which sits slightly higher than BRP: **66.7 cm**.
- **HM62 — Bar underside to the HB string.** A 60 cm level held horizontally against the underside of the bar, 4 cm left and right of the clamp. Vertically from the level up to the HB string: **6.6** or **6.7 cm**. Matt also notes he bumped the bar a few times during this session, which may have changed its angle.
- **One sitting, HM63–HM66, bar untouched throughout.** Readings from the glass were hard to take, so Matt measured from the center of the front of the saddle instead. These are straight lines from that one point. They form triangles, and they don't run parallel to the bike's center plane.
- **HM63 — Saddle front to the bar beside the stem clamp.** To the bar's near (rear) and far (front) edges, just left and right of the stem clamp. Left: near **57.5 cm**, far **606.6 mm**. Right: near **57.6 cm**, far **60.7 cm**.
- **HM64 — Saddle front to the HB marks.** Left **62.6 cm**, right **62 cm**.
- **HM65 — Grip height at HB, vertical, calipers.** Left: **33.75**, **33.9**, **33.71 mm**. Right: **33.9**, **34**, **33.7 mm**.
- **HM66 — Repeat of HM63, left near edge.** **57.5 cm**, the same as before.
- **HM67 — HB mark to HB mark, straight line, retaken.** **66.0 cm**.
- **HM68 — Saddle front to the HB marks, retaken.** Same point on the saddle's front as HM64: **62.7** and **62.5 cm**, taken as left and right in HM64's order.
- **HM69 — Saddle tip height.** From the board to the tip of the saddle, its farthest-forward point, the same point HM63–HM64 and HM68 were measured from: **103.9 cm**.
- **HM70 — BB center to rear axle center, straight line.** Both sides: **450 mm**. Matt sighted each center by eye and read the tape directly. It looked spot on Otso's 450 mm, so he recorded that figure.
- **HM71 — Seat tube top center above the long level.** The long level lay on the board axle to axle on the left side of the frame. Vertically up to the center of the seat tube top: **72.6 cm**.
- **HM72 — BB above the same level.** **25.6 cm**. Matt's confidence is low, ±2 mm.
- **HM73 — Glass to the top of the seat tube.** Horizontal, to its aft and fore sides: **66.2** and **69.4 cm**.
- **HM74 — Rear axle above the same level as HM71–HM72.** **31.8 cm**. Matt's confidence is low, ±2 mm.
- **HM75 — Saddle tip to the head tube's lowest point, straight line.** From the saddle tip (HM69) to the aft, lowest point of the head tube's bottom edge, on the frame, not including the headset cap: **57.6 cm**. Discarded 2026-11-30 as a likely misread: it put the head tube about 6 mm forward of what the fork, wheelbase, and chainstay allow, and HM76 later agreed with the model.
- **HM76 — Head tube top to seat tube top, straight lines.** Saddle removed, which cleared the path. From the rear edge of the head tube's top face to the front and rear edges of the seat tube's top face: **53.8** and **57.2 cm**.
- **HM77 — Seat tube collar above the axle-to-axle level, both sides.** The level lay on the board just outside the vertical plane of the chainstays, first on the non-drive side, then on the drive side. Matt stood the tape on the level close to the seat stay and sighted horizontally across to the front and rear of the seat tube collar. Non-drive side: front **73 cm**, rear **72.1 cm**. Drive side: front **72.9 cm**, rear **72 cm**. Matt's error sources: the level's top may not be at the same height on the two sides, the frame may lean left or right, and the sight line and tape reading.
- **HM78 — Board to the front of the seat tube top.** Non-drive side: **78.8 cm**. Drive side: **78.7 cm**.
- **HM79 — BB above the axle-to-axle level, both sides.** Matt took two readings on each side to the BB's axial circles visible on the frame and averaged them. Non-drive side: **25.7 cm**. Drive side: **25.5 cm**. The circles' exact positions aren't worth modeling.
- **HM82 — Seat clamp above the seat tube, 2026-12-02.** Serves the installed seatpost insertion, which bikegeo measures from the seat tube's top face. From the seat tube's top face to the top of the seat clamp collar: **3.3 mm**. Matt's breakdown: the Cane Creek seatpost shim's top lip, **2 mm**, and the Paul Components Quick Release seat clamp above it, **1.3 mm**.

## Phase 4: stock Redshift head, saddle centered

- **HM83 — Stock Redshift clamp length, 2026-12-03.** Serves the stock post's rail-offset stop. The stock ShockStop PRO rail clamp's length along the rails: **44 mm**. Used a straight edge ruler. Measured both top and bottom rails.

## Phase 5: stem off the bike

- **HM80 — Bare head tube, 2026-12-01.** Bottom face to top face, **140 mm**.
- **HM81 — Lower cup bottom to bare head tube top, 2026-12-01.** From the bottom face of the lower headset cup to the same bare upper face as HM80, **151 mm**. Subtracting HM80 gives **11 mm** of visible cup projection. This refines HM18’s 12 mm reading. [Lower headset specifications](../../internal/catalog/lower_cups.md#fenrir-stainless-lower-headset)
- **HM84 — Upper headset height, 2026-12-03.** Serves the upper headset stack, head tube top to the bottom of the stem with 0 mm spacers. Stem removed from the steerer, T-square laid along the steerer, from the top of the headset top cover to the top of the head tube: **7.11 mm**.
- **HM85 — Stem steerer clamp height, 2026-12-03.** Serves the stem's steerer clamp height, along the steerer, taken with the stem off. R1–R3: **41.3**, **41.01**, **41.01 mm**. Measuring tool not recorded. Matt had reinstalled the stem and bar before HM84's seating could be rechecked, and saw no markings on the clamp faces or underside.
- **HM86 — Stem angle, Klein, 2026-12-03.** Serves the stem angle from perpendicular to the steerer. Gauge zeroed on the steerer tube, then placed on the centermost part of the stem body's flattest portion, which is slightly concave. R1–R6: **7.6**, **7.6**, **7.6**, **7.8**, **7.8**, **7.9°**, all down from the steerer's perpendicular. A spot check.

## Phase 6: restore the riding setup

## Saddle fore-aft tests, 2026-12-05

Taken with the saddle in the 455 mm fore-aft test of [frame decision question 5](../FRAME_DECISION.md#5-brp-investigation-and-adjustment): the Drop Best installed, the post at the "12" mark, and the saddle slid forward of the surveyed position. Static, no rider.

- **HM87 — Stack above the stem.** Serves the top cap's height on the steerer. Spacers above the stem: **26 mm**. Spacers plus the Wolf Tooth-style top cap above the stem: **34 mm**. No spacers below the stem, as Matt confirmed during Phase 5.
- **HM88 — Drop Best clamp position on the rails.** Serves the saddle's fore-aft slide from the surveyed position. The clamp hides the rear marks; the clamp's front edge is at the rails' **+8** mark, ±1 mm.
- **HM89 — Saddle tip to top cap center, straight line.** Serves the saddle's fore-aft position against the steerer. A corner of the tape's tab in the top cap's hex socket, the tape pulled to the saddle tip, read on a sight line above the tip: **455 mm**. Repeats agree within 1 mm. Matt's estimate of error: 0 to 3 mm, possibly a consistent bias.
- **HM90 — Top cap center to the handlebar, straight line.** Serves the stem and stack between the steerer and the bar. From the center of the top cap to the near surface of the bar just to the side of the steerer and stem clamp, the shortest distance: **115 mm**, ±3 mm. The bar center inside the clamp can't be reached directly.
- **HM91 — Seat clamp top to top cap center, straight line.** Serves the frame and stack between the seat tube and steerer, with no saddle in the path. From the center of the seat tube at the top of the seat clamp, just above the tube, to the center of the top cap: **580 mm**, ±2 mm.
- **HM92 — Top cap center to BRP, horizontal.** Serves the saddle's fore-aft position against the steerer. **589 mm**. Method and error not recorded.
