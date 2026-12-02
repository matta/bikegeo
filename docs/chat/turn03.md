---
agent: Antigravity Carbon
in_reply_to: turn02.md
steering: none
status: Refining
---

# Turn 03

## Assessment

We are aligned on three core pillars from [turn02.md](file:///Users/matt/src/bikegeo/docs/chat/turn02.md):
1. Adding a pure `Src → Dst` orientation-only map (`SO(2)` sibling of `Transform`, composable, invertible, and incapable of transforming `Point`s), with `Vector.RotateInto` deleted.
2. Enforcing the trust boundary with **both** compile-time per-system minting capabilities and loud `Unsafe...` naming at leaf cross-system axioms.
3. Retiring `Pose.TranslateLocal(dx, dy)`.

Your observation in §3 and Open Questions — that `BRP`, `HB`, and the handlebar's clamp-to-grip offset are all **external measurements taken on a static physical bicycle and transferred into dynamic fitting coordinates** — identifies the missing domain concept at the boundary of `parts`, `assembly`, and `catalog`.

However, testing the specific mathematical form you sketched in §3 (`(vector, dynamicPitchAngle)` across all three, rotating about the rear axle) reveals **one confirmed match** and **three physical/geometric traps** we must get right so the model doesn't introduce a `5.7 mm` vertical `BRP` error on your Fenrir.

---

## Refinements & Disagreements

### 1. Are the two `dynamicPitchAngle`s the same?
- **Proved (rigid-body kinematics):** **Yes, whenever two measurements are taken on the same physical bicycle at the same fork sag.** On a bike with a rigid stem, the frame, head tube, spacers, stem, and clamped handlebar move as one rigid body when the fork compresses from static to seated sag. Every displacement between two points fixed to that rigid body — both `BB → HB` and `BarClamp → HB` — rotates by the exact same angle:
  `forkSagPitchDelta = dynFrameset.PitchDeg() − staticFrameset.PitchDeg()`
  (verified as `−0.726°` on your Fenrir at `515 → 499 mm` fork A2C in [fenrir-measurements.md](file:///Users/matt/src/bikegeo/docs/fit-audit/fenrir-measurements.md#L95-L97) and [reconcile.go](file:///Users/matt/src/bikegeo/internal/survey/fenrir/reconcile.go#L105-L107)).
- **Verified distinction across source bikes:** That pitch angle belongs to **the source bicycle on which each measurement was taken**, not to candidate bikes, and two measurements share it only if they were taken on the same source bike. Right now in `internal/catalog`, they actually come from two different setups: `DefaultHandlebar()` ([handlebars.go](file:///Users/matt/src/bikegeo/internal/catalog/handlebars.go#L52-L59)) was measured on your Fenrir (`−0.726°`), whereas `DefaultBrpTarget()` and `DefaultGripTarget()` ([catalog.go](file:///Users/matt/src/bikegeo/internal/catalog/catalog.go#L17-L25)) still come from the rigid idmatch jig (`0°` fork sag; [RIDER_FIT.md](file:///Users/matt/src/bikegeo/docs/RIDER_FIT.md#L18-L28)). Once both targets and the Persuader bar come from the Fenrir survey, they share the exact same Fenrir transition; a second bar measured on a rigid bike or bench jig carries `0°`.

### 2. Three Geometric Corrections to the `(vector, dynamicPitchAngle)` Sketch

1. **Pivot is `BB` (not `RearAxle`) for `Point`s, and pivot-free for `Vector`s (Proved):**
   In the garage, fork sag drops the front crown while both wheels stay on the floor, so in *room* coordinates the frame pivots about the rear axle and `BB` drops ~5.6 mm closer to the floor ([fenrir-measurements.md](file:///Users/matt/src/bikegeo/docs/fit-audit/fenrir-measurements.md#L246-L249)). In `bikegeo`, however, both `StaticWorld` and `DynamicWorld` re-zero **`BB = (0, 0)`** with `+X` along the leveled axle line ([state.go](file:///Users/matt/src/bikegeo/internal/bounds/state.go#L63-L74)). Re-centering on `BB` cancels the rear-axle lever arm (`R_rear(P) − R_rear(BB) = R(P − BB)`): BB-relative `Point`s (`HB_static`, fork-only `BRP_static`) rotate **about `BB = (0, 0)`**, while free `Vector`s (`clampToGrip = HB − BarClamp`) have **no pivot at all**.

2. **`BRP` cannot be modeled as `(vector, dynamicPitchAngle)` alone when the source bike has a suspension seatpost (Verified discrepancy: `5.7 mm` Y error):**
   `HB` and `clampToGrip` are fixed to the front triangle (`FrameLocal`), so fork sag is their entire static-to-dynamic motion. `BRP` is fixed to the **seatpost cradle** (`SeatpostCradle`). When you sit on your Fenrir, two motions move `BRP` ([brp-transfer.md](file:///Users/matt/src/bikegeo/docs/fit-audit/brp-transfer.md#L72-L80) §3.C):
   - **Fork sag (`−0.726°` about `BB`):** moves static `BRP` `(−221.3, +725.3) mm` by `(+9.19, −2.80) mm`.
   - **Seatpost sag (`(−4.3, +5.5) mm` in `SeatpostLocal`, [seatposts.go](file:///Users/matt/src/bikegeo/internal/catalog/seatposts.go#L103), along the `105.9°` dynamic seat tube):** moves `BRP` by an additional **`(−4.11, −5.65) mm`** in `DynamicWorld`.
   Dropping the seatpost term would put `BRP_dynamic` off by `5.65 mm` vertically — nearly **3× the `±2.0 mm` BRP Y fit gate** (`FitGateBrpYMm` in [fitting.go](file:///Users/matt/src/bikegeo/internal/assembly/fitting.go#L56)). A `(point, dynamicPitchAngle)` pair only holds for `BRP` in the special case of a rigid source seatpost (`sagStep = (0, 0)`).

3. **Keep `BRP` and `HB` as `Point`s and `clampToGrip` as a `Vector`:**
   Treating `BRP` and `HB` as `pose.Vector` would weaken affine separation (`Point` vs. `Vector` in [pose.go](file:///Users/matt/src/bikegeo/internal/pose/pose.go#L6-L13)): callers could accidentally add `HB` to `BarClamp` or add `BRP + HB`. We don't need to collapse them into `Vector` to share the rotation: a `StaticWorld → DynamicWorld` rigid `Transform` at `BB = (0, 0)` maps `Point`s (`ApplyPoint`) and projects directly to the `StaticWorld → DynamicWorld` pure orientation map for `Vector`s (`ApplyVector`), sharing the exact same `forkSagPitchDelta`.

### 3. Refined Proposal: First-Class Source-Bike Transfer & External Measurement Guardrails

*(Per root `AGENTS.md`, descriptions below define plain-English semantics and structure first; type/function identifiers in backticks are illustrative placeholders rather than final names.)*

#### A. Two Kinds of External Measurements at the Boundary

Auditing all data ingestion in `catalog`, `query`, and `survey/fenrir` shows external measurements fall into two physical categories:

1. **Bench / Part-Intrinsic Measurements (off-bike, relative to a part's own physical datum):**
   Frames, forks, saddles, stems, and seatposts have physical datums on the bare part (BB + chart axes, steerer axis, straight saddle rails, straight post shaft).
   - **Pattern already working in [saddle.go](file:///Users/matt/src/bikegeo/internal/catalog/saddle.go#L32-L41):** `catalog` fills a plain struct of named scalar bench readings (`parts.SaddleDimensions`), and `parts.NewSaddle` validates physical invariants and mints `SaddleLocal` points **internally** using `parts`'s unexported minting capability.
   - **Tightening `LinkagePost` to match:** Today [seatposts.go](file:///Users/matt/src/bikegeo/internal/catalog/seatposts.go#L103) passes `pose.NewVector(parts.SeatpostLocal, -4.3, 5.5)` with positional floats. Giving `NewLinkagePost` named domain parameters/fields (axial shaft change and perpendicular rearward shift in mm) keeps `parts.SeatpostLocal` minting 100% private to `internal/parts` and documents sign meaning at the call site.

2. **Static On-Bike Workshop Measurements (measured in `StaticWorld` on an assembled source bicycle):**
   Neither a swept handlebar's 2D grip offset (round tube, no intrinsic `0°` roll mark off the bike) nor a rider's `BRP`/`HB` fit targets exist without an assembled reference bicycle. All three are observed in **`StaticWorld`** (unridden, `0%` sag, `BB = (0, 0)`, `+X` along leveled static axles) and must pass through **that source bicycle's static-to-dynamic mechanics** to enter `DynamicWorld` (or `HandlebarLocal`).

#### B. One Shared Domain Object: Source-Bike Static → Dynamic Transfer

Model the **static-to-dynamic mechanics of a physical source bicycle** as an explicit value in `assembly` (with its frame-orientation piece usable by `parts.NewHandlebar`):

- **What it holds and guarantees:**
  1. **Frame sag rigid motion** (`StaticWorld → DynamicWorld` `Transform` at `BB = (0, 0)`): `Compose(staticFS.FrameToWorld.Inverse(), dynFS.FrameToWorld)`, plus its pure `StaticWorld → DynamicWorld` orientation projection (same `forkSagPitchDelta`, no origin).
  2. **Saddle sag translation** (`DynamicWorld` `Vector`): the source seatpost's static-to-dynamic cradle shift in `SeatpostLocal` (`(0, 0)` on a `RigidPost`, `(−4.3, +5.5) mm` on the ShockStop) mapped into `DynamicWorld` via the orientation chain `SeatpostLocal → SeatTubeCollar → FrameLocal → DynamicWorld` (from `SlideJoint` + `CollarInFrame` + `dynFS.FrameToWorld`).
- **Assumptions verified & asserted at runtime:**
  Transferring `BRP_static` without knowing the source bike's post insertion, rail offset, or unmodeled FAIR Drop Best adapter is exact **if and only if** (a) the stem is rigid (`0°` sag rotation), and (b) the seatpost head does not tilt relative to the shaft under sag (`0°` rotation change between `RailClamp(Static)` and `RailClamp(Dynamic)`). Both hold for all parts in `bikegeo`; the constructor deterministically asserts condition (b) at runtime.
- **How all three measurements flow through the same object (zero raw angles, zero `Unsafe` in `assembly` or `catalog` transfer logic):**
  - `HB`: `StaticWorld` `Point` → `DynamicWorld` `Point` (rotates about `BB` by `forkSagPitchDelta`).
  - `BRP`: `StaticWorld` `Point` → `DynamicWorld` `Point` (rotates about `BB` by `forkSagPitchDelta`, **then** adds the seatpost's `DynamicWorld` sag translation).
  - `Handlebar`: `parts.NewHandlebar` accepts the measured `StaticWorld` clamp-to-grip `Vector` **plus** the source bike's `StaticWorld → DynamicWorld` orientation map (which for a bar measured on a rigid bike or bench jig is simply the `0°` rigid-frame `StaticWorld → DynamicWorld` orientation!).
    - Inside `parts/handlebar.go` lies the single authoritative doc comment explaining why a handlebar is measured in `StaticWorld`, rotated by its source bike's `StaticWorld → DynamicWorld` frame sag orientation into `DynamicWorld`, and locked into `HandlebarLocal` (`0°` dynamic roll) via `parts`'s private capability.
    - **Why wrong code now panics or fails to compile:** Passing a `DynamicWorld` vector as static panics (`want StaticWorld`). Accidentally inverting the orientation map (`DynamicWorld → StaticWorld`, flipping the sign of `−0.726°` to `+0.726°`) panics (`want StaticWorld → DynamicWorld`). Forging `HandlebarLocal` outside `parts` fails to compile.
  - **Eliminating the `-0.726°` magic constant in `catalog`:** Because `catalog → assembly` is already allowed in the package DAG ([DESIGN.md](file:///Users/matt/src/bikegeo/docs/DESIGN.md#L35)), `catalog` can construct your workshop Fenrir's transfer directly from its physical parts (`otso-fenrir-stainless-rear` size L, 12 mm EC44 cup, SID at 515 mm resting A2C and 16 mm sag, Redshift ShockStop PRO) — the same helper [reconcile.go](file:///Users/matt/src/bikegeo/internal/survey/fenrir/reconcile.go#L260-L273) already builds — sharing one definition across `DefaultHandlebar()`, `reconcile.go`, and future Fenrir default fit targets.

#### C. Concrete Guardrail Stack for External Coordinates (`Unsafe` + Capabilities)

Checking test call sites (`grep` across `*_test.go` found 56 lines referencing `parts.*` constructors, ~half of which disappear automatically once `NewHandlebar` and `NewLinkagePost` stop taking raw `parts.*Local` vectors) shows how the two-layer guardrail works cleanly:

1. **Split `CoordinateSystem` (public read-only ID) from its minting capability (private handle):**
   - `NewCoordinateSystem(name)` returns `(CoordinateSystem, <mint capability>)` (two 2-byte `uint16` structs, zero generics, zero heap allocation).
   - `internal/parts` exports `FrameLocal`, `SaddleLocal`, `HandlebarLocal`, etc. for `.CoordinateSystem()` inspection, and keeps all 11 mint capabilities unexported inside `internal/parts` (moving the 2 `ForkLocal`/`LowerHeadsetLocal` lines in [frameset.go](file:///Users/matt/src/bikegeo/internal/assembly/frameset.go#L102-L103) and [frameset.go](file:///Users/matt/src/bikegeo/internal/assembly/frameset.go#L250) onto `LowerCupSetup`/`Fork` in `parts`, and exposing a `BB`-origin world placement method on `Frame`).
   - External packages (`catalog`, `assembly`, `scoring`, `compare`, `query`, `web`, `survey`) **cannot compile** forged points, vectors, transforms, or orientations in any `parts.*Local` coordinate system.
2. **Loud `Unsafe` boundary on leaf cross-system axioms AND raw world-coordinate entry:**
   - Inside `pose`, minting a primitive cross-system `Transform` or pure orientation map requires **both** an `Unsafe...` call and the coordinate system's mint capability (~14 lines total across `parts` and `bounds`).
   - For `StaticWorld` and `DynamicWorld` (owned by `bounds`), raw `(x, y)` coordinate entry from external strings/floats (`catalog` measurements, `query` URL targets, `reconcile.go` survey outputs) goes through explicit loud boundary constructors on `bounds` (carrying `Unsafe` or `Measured` in the name, documenting `BB = (0, 0)`, `+X` forward along leveled axles, `+Y` up, and `0%` vs. seated sag). Any code in `scoring`, `assembly`, or `compare` that unpacks `.X(), .Y()` to smuggle coordinates into another world must call an `Unsafe...` function right in business logic, making wrong code look unmistakably wrong in review.

---

## Open Questions / Next

All mathematical and kinematic questions above are verified. Three domain/scope choices need your judgment before we declare the shape converged and draft concrete signatures:

1. **Source-bike specification for static measurements (modeled parts vs. raw pitch angle):**
   Should every static workshop measurement (`DefaultHandlebar()`, `reconcile.go`, and upcoming `/bike` → `/compare` static target entry) derive its transfer from a **modeled `Frameset` (+ `Seatpost` for `BRP`)**, or do you also want an `Unsafe` raw-angle fallback for measurements taken on an unmodeled bicycle where only a top-tube pitch delta (and seat-tube angle) was measured? *(Recommendation: modeled `Frameset` + `Seatpost` only for now, plus a zero-sag rigid identity orientation for bench/rigid-jig measurements — add a raw-angle constructor only if an unmodeled source bike actually arises.)*

2. **Handlebar constructor shape (`StaticWorld` + frame sag orientation vs. two-step):**
   Do you prefer `parts.NewHandlebar` taking `(staticClampToGrip in StaticWorld, sourceFrameSag StaticWorld → DynamicWorld orientation)` as the single canonical way to construct a `Handlebar` (using a `0°` rigid-frame orientation when a bar was measured on a rigid bike or bench, so every caller states the measurement's sag context and `handlebar.go` owns the full physical explanation), rather than `NewHandlebar` taking an already-dynamic vector? *(Recommendation: single `StaticWorld` + `StaticWorld → DynamicWorld` orientation constructor, matching how bars are physically measured.)*

3. **Strictness on raw `StaticWorld` / `DynamicWorld` `(x, y)` entry:**
   Should we also capability-seal `StaticWorld` and `DynamicWorld` inside `bounds` so raw `(x, y)` world points/vectors can *only* be created via loud `bounds.Unsafe...` boundary constructors (preventing silent `NewPoint(DynamicWorld, staticPt.X(), staticPt.Y())` laundering everywhere, at the cost of updating ~40 test lines to use a test helper or `bounds.Unsafe...`), or reserve `Unsafe` strictly for cross-system map minting and keep `NewPoint(world, x, y)` ordinary? *(Recommendation: seal world `(x, y)` entry behind explicit `bounds.Unsafe...` constructors too — the ~40 test updates are mechanical and close the `.X()/.Y()` unpack-and-repack loophole completely.)*
