# Static and dynamic transfer specification

Status: Ruled 2026-11-23 ([Q159–Q172](../DESIGN.md)). Expresses static and dynamic placement, target conversion, and saddle-to-cockpit coupling with `pose` transforms and rotations; `assembly.StaticTransfer` carries static workshop readings into the dynamic world.

## 1. Coordinate systems and variables

### Coordinate systems

1. **World coordinate system (bike frame at a given state):**
   - A 2D side-view plane with origin at `BB = (0, 0)`, `+X` horizontally forward along the leveled axle line (`0°` heading), and `+Y` vertically upward (`90°` heading). Positive turns are counter-clockwise.
   - Each build has two world states (Q169):
     - **Static world:** both wheels on level ground with the fork and seatpost fully extended (`0%` sag).
     - **Dynamic world:** both wheels on level ground with the fork and seatpost compressed to their steady seated sag (Q159, Q161).
2. **Seatpost coordinate system (invariant, owned by the seatpost):**
   - Fixed to the seatpost shaft itself; it never changes relative to the seatpost.
   - This is `parts.SeatpostLocal`:
     - **Origin:** the bottom tip of the seatpost shaft.
     - **Along-shaft direction (`local +X`):** points upward along the seatpost shaft from bottom to head.
     - **Setback direction (`local +Y`):** points rearward, perpendicular to the seatpost shaft (`90°` counter-clockwise from `local +X`).
   - The frame's seat tube collar has its own coordinate system, `parts.SeatTubeCollar`, with its origin at `SeatTubeTop` and the same axes. Clamping the post at `InsertionMm` places `SeatpostLocal`'s origin at `(−InsertionMm, 0)` in `SeatTubeCollar`, with no turn between them.
   - A `SeatpostLocal` point reaches a world through the rigid `SeatpostLocal → SeatTubeCollar → FrameLocal → world` chain. A pure displacement, such as a sag step, needs only that chain's rotation, which doesn't depend on insertion.

### Variables

- **`BRP_target`, `HB_target`:** The rider's desired saddle (`BRP`) and handgrip (`HB`) positions, expressed as points `(X, Y)` in the **dynamic world** coordinate system.
- **`brpToHbOffset = HB_target − BRP_target`:** The rider's desired 2D saddle-to-handgrip displacement vector `(ΔX, ΔY)` in the **dynamic world** coordinate system (Q172).
- **`BRP_dynamic`, `HB_dynamic`:** A build's placed saddle and handgrip points `(X, Y)` in the **dynamic world** coordinate system.
- **`coupledHbTarget = BRP_dynamic + brpToHbOffset`:** The front-cockpit handgrip target in the **dynamic world** coordinate system after fitting the saddle to `BRP_dynamic` (Q172).
- **`BRP_static`, `HB_static`:** A build's placed (or workshop-measured) saddle and handgrip points `(X, Y)` in the **static world** coordinate system.
- **Frame leveling pitch (`FramesetPlacement.BB.HeadingDeg()`):** The angle by which `Frameset.Place` rotates the unpitched chart frame about `BB` so the rear-to-front axle line is horizontal for the current fork length.
- **`forkSagPitchDelta`:** How many degrees the frame rotates about `BB` when the fork compresses from static (`0%` sag) to dynamic (seated sag):
  `forkSagPitchDelta = dynamicFrameset.PitchDeltaDeg(staticFrameset)`
  *(negative when fork sag drops the front end nose-down; `0°` for a rigid fork).*

## 2. Seatpost geometry in seatpost coordinates (`redshift_shockstop_pro`, Q159)

In the seatpost's invariant `SeatpostLocal` coordinates, `(alongShaft, rearwardSetback)` ([source record](../../internal/catalog/seatpost_redshift_shockstop_pro.md)):

- **Static (unloaded) rail cradle:** `(350, 7) mm` in `SeatpostLocal`: at the top of the 350 mm shaft, and `7 mm` rearward perpendicular to it. Measured from `SeatTubeTop` in `SeatTubeCollar`, that is `(ExposedMm, 7) mm`, where `ExposedMm = 350 − InsertionMm`.
  - The `7 mm` is the catalog's approximation. Redshift publishes a 7 mm rest offset without saying which direction it is measured in. The source record reads it as horizontal relative to the ground, about 6.7 mm perpendicular to the shaft, and keeps 7 mm because the difference is below the photo's resolution.
- **20% seated sag step (static → dynamic):** the ShockStop is a parallelogram linkage, so its rail clamp head translates along an arc without tilting relative to the shaft. The step is that arc's chord at 20% of the 35 mm travel: **4.3 mm down the shaft and 5.5 mm rearward perpendicular to it**, `postSagStep = (−4.3, +5.5) mm` in `SeatpostLocal`. The dynamic cradle sits at `(345.7, 12.5) mm` in `SeatpostLocal`, or `(ExposedMm − 4.3, 12.5) mm` from `SeatTubeTop`.
  - The source record derives the chord from Redshift's dimension photo and checks it against Redshift's published figures.
  - `parts.PostSagStep` reads the step from any `parts.Seatpost` as its dynamic rail-clamp origin minus its static one, and returns an error if the clamp head turns under sag.
- **Unloading step (dynamic → static):** the inverse, `(+4.3, −5.5) mm` in `SeatpostLocal`.
- *(For a rigid seatpost, the step is `(0, 0)`.)*

Because the step is fixed to the post, its direction in a world depends on the frame's seat tube angle and pitch. It is carried into `DynamicWorld` by the rotation `SeatpostLocal → SeatTubeCollar → FrameLocal → DynamicWorld`: `SeatTubeSocket.PostRotationInFrame()` composed with the dynamic frame's rotation, as a `pose.Rotation`. Insertion moves the cradle along the shaft but doesn't change that rotation, so the step needs no point in the world.

## 3. Placement and transfer operations

### A. Fitting a candidate build in the Dynamic World (`OpenRearCockpit`, `AttachFront`, `OpenFrontCockpit`)

1. **Frameset:** Place the frame with the fork's dynamic A2C (at class sag, Q161) and level the axles (`dynamicFrameset`).
2. **Seatpost:** Insert the post in the seat tube (`RearCockpitDoF.FitToBRP`) and place it through `dynamicFrameset.FrameToWorld`. The post's dynamic rail clamp already includes the sag step, so the cradle lands at `dynamicCradle`.
3. **Saddle:** At `dynamicCradle`, set the rail heading against `DynamicWorld` (`+5°` on the SQlab 610, Q165), slide by `−RailOffsetMm`, and place `BRP_dynamic` and `SitBones_dynamic`.
   - Setting the rail heading is a clamping step: it records the clamped post-to-rail turn, which stays fixed in every load state.
   - Fit `InsertionMm` and `RailOffsetMm` to `BRP_target` (Q168), yielding the fitted `BRP_dynamic`.
4. **Cockpit (Q172 coupling):**
   - Compute `coupledHbTarget = BRP_dynamic + brpToHbOffset` (or `HB_target` when a `/bike` query has no BRP target).
   - At `BarClamp`, hold the bar at `0°` roll in `DynamicWorld` (Q163), recording the clamped stem-to-bar turn, and fit and score the cockpit against `coupledHbTarget`.

### B. Static placement of a fitted build (`Build.Place(Static)`)

To find `(BRP_static, HB_static)` for a fitted candidate build, nothing is unloaded in reverse. `Build.Place(Static)` runs the same forward chain from the static frameset, with every clamp left as fitted:

1. Place the frameset at the fork's static A2C (`0%` sag) and level the axles (`staticFrameset`).
2. Place the clamped post through `staticFrameset.FrameToWorld`. Its static rail clamp omits the sag step, so the cradle lands at `staticCradle`.
3. Place the saddle at `staticCradle` with the clamped post-to-rail turn, giving `BRP_static`.
4. Place the stem and bar through `staticFrameset.FrameToWorld` with the clamped stem-to-bar turn, giving `HB_static`.

This is equivalent to rotating `HB_dynamic` about `BB` by `−forkSagPitchDelta`, and `BRP_dynamic` by the same rotation after first applying the unloading step `(+4.3, −5.5) mm` in `SeatpostLocal`. `StaticTransfer` (§C) runs those steps forward, and its tests check them against both `Build.Place` states.

### C. Static → Dynamic target conversion (`assembly.StaticTransfer`)

Workshop measurements `(BRP_static, HB_static)` taken on a source bike are moved into `DynamicWorld` by `assembly.NewStaticTransfer(frameset, post)`, built from the source bike's modeled `Frameset` and `parts.Seatpost`. Each body moves on its own:

1. **Frame-fixed readings (`FramePoint`, `FrameVector`):** the fork's sag pitches the frame about `BB` by `forkSagPitchDelta`. The frame motion is the rigid transform `StaticWorld → FrameLocal → DynamicWorld`, built as `pose.Compose(staticFrameset.FrameToWorld.Inverse(), dynamicFrameset.FrameToWorld)`. `HB_static` maps through it to `HB_dynamic`. A measured clamp-to-grip vector maps through it unchanged in length.
2. **Saddle-fixed readings (`SaddlePoint`):** `BRP_dynamic` is the frame motion applied to `BRP_static`, plus the post sag step carried from `SeatpostLocal` into `DynamicWorld` by the rotation in §2.
3. `FramePitchDeltaDeg()` reports `forkSagPitchDelta`.

The caller picks the method by the body that carries the landmark: `SaddlePoint` for BRP, `FramePoint` for HB. Both take a `StaticWorld` point, so nothing stops `FramePoint(BRP_static)`, which would drop the post sag. `StaticTransfer` exports no bare `StaticWorld → DynamicWorld` transform, so the choice of body is always explicit at the call site. Every method panics on an input outside `StaticWorld`.

The Fenrir survey reconciliation ([reconcile.go](../../internal/survey/fenrir/reconcile.go)) applies this transfer with the catalog ShockStop to its solved static `BRP`, `HB`, and clamp-to-grip readings.
