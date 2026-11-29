# Manual Measurements

This document contains the manual measurements made against Matt's personal Otso Fenrir bicycle.

# Date: 2026-11-24

# Measurements

- Redshift Seat Post shaft inserted to the 12mm marking on the shaft.

- Redshift with Drop Best installed
  - Static setback with Drop Best installed. Measured by removing the seatpost and saddle from the frame, then leveling the seatpost shaft on a flat surface (the shop workbench) and measuring the distance from the bottom of the seatpost shaft (the edge closer to the workbench, the bottom edge in this orientation) to the workbench. I leveled the shaft relative to the workbench by ensuring the shaft was equidistant from the workbench at all points along its visible length. The rear edge of the saddle rests square on the workbench. The rearmost tail of the seat is touching the workbench. In seatpost relative coordinates, this measures the perpendicular rearward distance from the rear edge of the seatpost shaft (specifically, the rearmost point on the shaft) to the rear of the seat. Measurement: 12.8 cm using a ruler, eyeballing while viewing from the side. Accuracy is likely ±1 mm. I eyeballed the curved tangent of the round shaft from the side while holding a ruler upright by hand with the ruler squared to the bench and read at shaft-edge eye level. The 0 graduation on the ruler was flush with the workbench.
    - With this exact setup, the forward +30 mm graduation on the saddle rails (at the center of the rail) measured 14.4 cm vertically from the workbench using the same flush-0 ruler method. The saddle rails leaned ~8° from vertical, with the nose end tilting toward the bottom (open end) of the seatpost shaft (82° between the lower shaft and the noseward rails). The angle was measured with a Klein electronic digital angle gauge zeroed to 0° on the workbench, lined up with the rails by eye (approximate reading, higher uncertainty).

- SQLab 610 ERGOLUX active 2.1 (14 cm) saddle
  - **Bench measurements (2026-11-28; straight `7.0 mm` round saddle rails resting flat on workbench):**
    - Workbench (bottom of rails) to `BRP` (`W70`), perpendicular to workbench: `40.5–41.0 mm` (measured). Subtracting `3.5 mm` rail radius gives rail-centerline to `BRP` (`RailToBrpHeightMm`): **`37.0–37.5 mm`** (midpoint `37.25 mm`; supersedes the `45.0 mm` illustrative guess in `internal/catalog/saddle.go`).
    - Workbench (bottom of rails) to `SIT` (sit-bone support landmark), perpendicular to workbench: `53–54 mm` (measured). Subtracting `3.5 mm` rail radius gives rail-centerline to `SIT`: **`49.5–50.5 mm`**.
    - `SIT` elevation above `BRP` perpendicular to the straight rails (`SitBonesElevationMm`): **`12.0–13.5 mm`** (midpoint `12.75 mm`; reconciled 2026-11-28 — supersedes prior `+10.0 mm` in `docs/SQLAB_SADDLE.md`).
    - `BRP` (`W70`) longitudinal position on rails (`RailCenterToBrpMm`): **`+20.0 mm ± 2 mm`** (measured directly at the `+20 mm` rail graduation; supersedes the unverified `+32.0 mm` derivation in `docs/SQLAB_SADDLE.md` and agrees within `3 mm` of its `+23.0 mm` external estimate).
    - Overall length (`TIP` to `TAIL`): **`275 mm`** (`27.5 cm`, measured; supersedes prior `280 mm`).
    - `R-30` (`-30 mm` rail mark) to `TAIL` (rear of saddle), parallel to workbench: **`97 mm`** (measured; agrees within `1 mm` of prior `98 mm`, and implies `TIP` to `R+30 = 275 − 97 − 60 = 118 mm`).
    - `TAIL` (rear of saddle) to `SIT`: **`80 mm`** (reconciled 2026-11-28 — prior value retained; earlier `70 mm` bench reading was a mis-measurement) → implies `R-30` to `SIT = 97 − 80 = 17 mm` (`RailCenterToSitBonesMm = −47.0 mm`, agreeing within `1 mm` of prior `−48.0 mm`).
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

Readings for the [Fenrir physical check](fenrir-measurements.md). Each ID matches the plan, which says how to take the reading and what to expect. Write the date at the start of each session. Record raw values before any subtraction, and give R1 / R2 / R3 for readings marked ×3. Note the leveling option used (A floor or B board).

## Session 1: as ridden, Drop Best installed

Date: | Leveling option:

- HM1 BRP mark distance from the nose tip:
- HM2 Crank cap side offset (ruler-to-seat-tube gap / seat tube diameter):
- HM3 BB to BRP side mark ×3:
- HM4 BRP horizontal ×3:
- HM5 Hand point horizontal ×3:
- HM6 BRP to bridge top, vertical ×3 (normal / flipped):
- HM7 Grip diameter:
- HM8 Bridge thickness:
- HM9 Rail marks at the Drop Best clamp (front / rear):
- HM10 Static saddle angle, spot check (nose-up or nose-down):
- HM11 Seated fork sag:
- HM12 Crank cap height (Option B only):
- HM13 BRP height (Option B only):

## Session 2: stock Redshift head, saddle centered

Date: | Leveling option:

Post and saddle on the bench:

- HM14 Rail marks at the stock clamp (front / rear):
- HM15 Shaft lower edge height ×3:
- HM16 Rear clamp edge height:
- HM17 Front clamp edge height:
- HM18 Clamp length:
- HM19 Rail angle, spot check:
- HM20 BRP height:
- HM21 Collar ring to BRP along the shaft ×3:
- HM22 Shaft bottom to clamp center ×3:
- HM23 Shaft bottom to collar ring:

Back on the bike:

- HM24 BB to BRP side mark ×3:
- HM25 BRP horizontal ×3:
- HM26 Static saddle angle, spot check:
- HM27 Axle string to BB ×3:
- HM28 Wheelbase:
- HM29 Seat tube outer diameter at the top:
- HM30 BB to seat tube top:
- HM31 Seat tube top horizontal:
- HM32 Head tube outer diameter at the top:
- HM33 BB to head tube top ×3:
- HM34 Head tube top horizontal ×3:
- HM35 Lower cup outer diameter:
- HM36 Front axle end offset (inner dropout face to axle end):
- HM37 Fork crown to axle:
- HM38 Lower cup height:
- HM39 Hand point horizontal ×3:
- HM40 Bar front horizontal ×3:
- HM41 Head tube top to bar top, vertical:
- HM42 Bar top to bridge top, vertical ×3 (normal / flipped):
- HM43 BRP side mark to head tube top:
- HM44 Seat tube angle, spot check:
- HM45 Head tube angle, spot check:
- HM46 Crank cap height (Option B only):
- HM47 BRP height (Option B only):
- HM48 Seat tube top height (Option B only):
- HM49 Head tube top height (Option B only):

## Session 3: stem off the bike

Date:

- HM50 Stem orientation (rising or falling):
- HM51 Upper headset height:
- HM52 Spacers below the stem:
- HM53 Steerer clamp height:
- HM54 Steerer bore diameter:
- HM55 Bar top height:
- HM56 M ×3:
- HM57 Klein, top face (optional):
- HM58 Klein, flipped (optional):
- HM59 BB to BRP side mark after restoring:
