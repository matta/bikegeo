# bikegeo: Design Specification

This document is the present-tense normative specification for `bikegeo` (`cmd/bikegeo` and `internal/...`). Each component section mirrors its Go file so a part can be design-reviewed and code-reviewed in isolation. Historical decisions live in `git log`; workflow rules live in [WORKFLOW.md](WORKFLOW.md).

---

## 1. Requirements & Package Boundaries

### Core Requirements

- **Isolated, correct-by-construction components:** Each bicycle part (`Frame`, `Fork`, `Seatpost`, `Saddle`, `Stem`, `Handlebar`) defines its own local coordinate system, validates its intrinsic invariants at construction, and composes with adjacent parts through explicit mating ports and bounds.
- **Focused Web 1.0 interface:** Go-rendered HTML and schematic SVG driven by plain `GET` forms and URL query state with zero JavaScript, no cookies, and no build step. `/` is the multi-frame comparison matrix; `/bike` is the single-bike inspector with three fixed diagram views (`view=bike|seat|stem`). Open separate browser tabs to compare builds visually.
- **Validated Go catalogs & thin JSON CLI:** Compiled Go structs in `internal/catalog` validated by `go test` (chart consistency, fork compatibility, seatpost bounds), plus thin JSON CLI output (`bikegeo compare [query]`, `bikegeo bike [query]`) via `encoding/json` over internal result structs. No file-based catalog persistence, no MCP server, and no chart-solver UI.
- **Fitting, `0–100` weighted scoring, and multi-frame comparison:** Bounded 2-DoF continuous fitting and discrete build fitting over the stem catalog (`docs/stems.yaml`) and part options, ranked by a shared 4-tier fit gate and weighted `0–100` attribute scores.

### Layout & Dependency Rules

```text
cmd/bikegeo/          entrypoint: `serve` on :8080, plus URL-query JSON CLI (`compare`, `bike`)
internal/pose/        concrete 2D affine primitives, fluent turtle poses, rigid transforms, runtime CoordinateSystems
internal/bounds/      LoadState, InputField/InputError, BoundedRange, BoundStatus, 1-DoF SlideJoint
internal/parts/       sealed Frame, Fork, Seatpost, Saddle, Stem, Handlebar, typed ports, part-local Sketches
internal/assembly/    Frameset → SeatedFrameset → Build, joint-projected Planar2DoF solver, PlacedNode & Placement
internal/scoring/     0–100 weighted BuildScore, FitOval, 4-tier comparator, discrete FitFrontBuilds
internal/catalog/     19 frame charts, 16 forks, 15 bars, 4 seatposts, 107 stems, SQlab 610, default targets & weights
internal/compare/     multi-frame expansion, fitting, ranking, and pruning
internal/query/       shared url.Values parsing and catalog resolution for CLI and web (no net/http or templates)
internal/web/         pure Web 1.0 handlers, HTML/SVG views, PlacedNode SVG projection, embedded templates (no JS)
```

- Dependencies form a strict DAG:
  - `cmd → {web, query, compare}`
  - `web → {query, compare, catalog, scoring, assembly, parts, bounds, pose}`
  - `query → {compare, catalog, scoring, assembly, parts, bounds, pose}`
  - `compare → {scoring, assembly, parts, bounds, pose}`
  - `catalog → {scoring, assembly, parts, bounds, pose}`
  - `scoring → {assembly, parts, bounds, pose}`
  - `assembly → {parts, bounds, pose}`
  - `parts → {bounds, pose}`
  - `bounds → {pose}`
- Neither `parts`, `assembly`, `scoring`, nor `compare` imports `catalog`; callers pass catalog data explicitly so domain packages unit-test with small fixtures.
- `cmd/bikegeo` depends only on `bikegeo` packages and the Go standard library (`make boundary`).

### Go Idioms & Encapsulation Policy

- **Package-level sealing:** Go's privacy boundary is the package, not the struct. Separating `bounds`, `parts`, `assembly`, and `scoring` ensures outer layers cannot scrape private component or build fields or construct domain structs outside their validating constructors. Even within a package, files collaborate through constructors and methods rather than cross-file private field access.
- **Consumer-side thin interfaces + polymorphic part families:**
  - Single-implementation roles (`Frame`, `Saddle`, `Stem`, `Handlebar`, `Frameset`, `SeatedFrameset`, `Build`) export concrete structs with zero producer interfaces; orthogonal consumers (such as `web/diagram.go`) define 1–3 method interfaces at the point of use.
  - Polymorphic part families (`RigidPost` / `LinkagePost`; `RigidFork` / `SuspensionFork` / `BasisFork`) export one minimal 2–3 method physical interface from `internal/parts` (`parts.Seatpost`, `parts.Fork`, `parts.PhysicalFork`) so `catalog`, `compare`, and `assembly` hold and pass polymorphic part values without duplicating interface definitions across packages.
- **Delegation over type-switching & shadow bags:** `assembly`, `scoring`, and `web` never type-switch on concrete part types or reconstruct raw `BikeSetup` property bags. Adjustable joints carry their own local unit movement vectors (`bounds.SlideJoint`), parts expose their own local millimeter `Sketch` geometry in `PartLocal`, and readout structs (`Placement`, `FittedSettings`, `BoundStatus`, `BuildScore`, `Fitting`) use **exported fields** restricted to placed poses, bound statuses, and compact query settings.

---

## 2. Coordinate Systems, Affine Primitives, and `pose` Invariants

All trigonometry lives unexported inside `internal/pose`. Lengths are `float64` millimeters; scalar angles are `pose.Deg`.

### World & Part Coordinate Systems (`pose.CoordinateSystem`)

`pose.CoordinateSystem` is an opaque `uint16` identifier created via `pose.NewCoordinateSystem(name)` that names **both** a coordinate system's datum origin `(0, 0)` and its `(+X, +Y)` axes (`+Y` is `90°` counter-clockwise from `+X`). The zero `CoordinateSystem` is invalid, so any uninitialized zero-value geometric struct fails immediately on first use.

- **Ambient world coordinate systems** (shared datum `BB = (0, 0)`, `+X` horizontally forward, `+Y` vertically up, positive turns CCW):
  - `UnpitchedChart`: the chart reference attitude (`0°` frame pitch, `+X` along reach, `+Y` along stack).
  - `StaticWorld`: level-ground workshop attitude with no rider and all suspension at `0%` sag (`RearAxle.Y == FrontAxle.Y`).
  - `DynamicWorld`: level-ground riding attitude with the rider seated and suspension at seated sag (`RearAxle.Y == FrontAxle.Y`).
- **Component local coordinate systems** (invariant to the part; mapped into parent/world coordinate systems by rigid `pose.Transform`):
  - `FrameLocal`, `LowerHeadsetLocal`, `ForkLocal`, `SeatTubeCollar`, `SeatpostLocal`, `SeatpostCradle`, `RailClampLocal`, `SaddleLocal`, `SteererLocal`, `StemLocal`, `HandlebarLocal`.

### Primitives (`internal/pose`)

- **Affine separation (`Point` vs. `Vector`):** `Point` (position in a `CoordinateSystem`) and `Vector` (displacement in a `CoordinateSystem`) are distinct concrete structs. Subtracting two `Point`s in the same `CoordinateSystem` yields a `Vector`; adding a `Vector` to a `Point` in the same `CoordinateSystem` yields a `Point`; adding two `Point`s is unrepresentable; `Norm()` and `Dot(other)` exist only on `Vector`. `Point.MarshalJSON` emits `{"X": ..., "Y": ...}`.
- **`Heading`:** absolute angle in degrees within one `CoordinateSystem` (`0°` along `+X`, `90°` along `+Y`). `Turn(delta Deg)` rotates CCW; `Sub(other Heading)` asserts matching `CoordinateSystem` and returns `Deg`.
- **Fluent turtle `Pose`:** immutable `(Origin Point, Heading)` in one `CoordinateSystem` with dot-chained `Advance(distMm)`, `TranslateLocal(dx, dy)`, `Turn(delta Deg)`, and `Face(heading)` (asserting matching `CoordinateSystem`). `Anchor(childSystem CoordinateSystem)` returns the `Transform` mapping `childSystem` into `p.CoordinateSystem()`. `Pose.MarshalJSON` emits `{"Origin": ..., "HeadingDeg": ...}`.
- **Rigid `Transform`:** maps `Src CoordinateSystem → Dst CoordinateSystem` via rotation + translation. `ApplyPoint`, `ApplyVector`, and `ApplyPose` assert `input.CoordinateSystem() == t.Src()`; `Compose(ab, bc)` asserts `ab.Dst() == bc.Src()` and returns `ab.Src() → bc.Dst()`; `Inverse()` returns `t.Dst() → t.Src()`.
- **Deterministic runtime checks:** any `CoordinateSystem` mismatch or uninitialized zero `CoordinateSystem` panics immediately with both coordinate system names, catching both world-state mix-ups and origin mix-ups (`RailClamp` vs. `SaddleLocal`) deterministically in unit tests without generic type-parameter boilerplate.

---

## 3. Component & Mate Specifications

Each physical component lives in its own file under `internal/parts`, owns its local coordinate system and millimeter `Sketch` (`LocalSpan` and `LocalSegment` primitives with zero SVG/CSS knowledge), validates its own dimensions, and connects to neighbors exclusively through typed ports and `bounds.SlideJoint`s.

### Shared Bounds, Load States, and Sliding Joints (`internal/bounds`)

- `LoadState` is a closed enum (`Static`, `Dynamic`), checked by `exhaustive`, paired with the ambient world `CoordinateSystem`s (`UnpitchedChart`, `StaticWorld`, `DynamicWorld`).
- `InputField` and `*InputError` attribute validation failures and hardware bound clamps to a canonical physical input across `bounds`, `parts`, `assembly`, `scoring`, `query`, and `web`.
- `BoundedRange` holds a validated `[Min, Max]` interval with provenance labels (`MinSource`, `MaxSource`), supporting `IntersectRanges(a, b)` (taking the tighter bound and preserving its source), `Midpoint()`, `Clamp(v)`, and `Bind(field, value) (BoundStatus, error)`.
- `BoundStatus` is an exported readout struct (`Field`, `Value`, `Min`, `Max`, `MinSource`, `MaxSource`) with `MarginMm()`, `WithinMargin(mm)`, `AtMin(tol)`, and `AtMax(tol)`, serving fitting limits, UI notes, and workshop proximity warnings from one source of truth.
- `SlideJoint` encapsulates a bounded 1-DoF translational joint placing a child `CoordinateSystem` in a parent `CoordinateSystem` with fixed relative rotation `turnDeg` and unit-length movement vector `stepPerMm` (displacement of child origin per `+1 mm` of parameter increase), binding scalar values into `(pose.Transform, BoundStatus, error)` and projecting directly into world `LinearDoF` axes without external sign conventions.

### Frame & Headset (`frame.go`, `fork.go`)

- **Local coordinate system (`FrameLocal`):** origin `(0, 0)` at `BB`, `+X` along chart reach, `+Y` along chart stack.
- **Parameters (`FrameDimensions` → `NewFrame`):** `ReachMm > 0`, `StackMm > 0`, `HeadTubeAngleDeg ∈ (0°, 180°)`, `HeadTubeLengthMm > 0`, `SeatTubeAngleDeg ∈ (0°, 180°)` (straight effective STA for all catalog frames), `SeatTubeLengthMm > 0` (C-T), `BbDropMm`, `ChainstayMm > |BbDropMm|`, `LowerBore`, physical `DefaultLowerCup`, optional `MaxPostInsertionMm` (`0` = undeclared), optional `MinFrameInsertionMm` (`0` = none).
- **Sliding dropouts & Tuning Chips:** sliding-dropout frames evaluate at `MaxChainstayMm` on `/` and `/bike` (flagged `*`) and at published `ChainstayMm` for chart consistency and `fork=basis`. Discrete dropout settings can have separate catalog charts. The Fenrir has a published middle-position chart and a derived rear-position chart. Each is used as selected for both basis and installed forks.
- **Exposed ports in `FrameLocal`:**
  - `RearAxle()`: `Point` at `(-sqrt(ChainstayMm² − BbDropMm²), BbDropMm)`.
  - `HeadTube() HeadTubePort`: sealed port constructed by `Frame` carrying `SteererInFrame` (`SteererLocal → FrameLocal` at `HeadTubeTop` `(ReachMm, StackMm)` pointing up the steerer, `180° − HTA`), `LowerHeadsetInFrame` (`LowerHeadsetLocal → FrameLocal` at `HeadTubeBottom`, `HeadTubeLengthMm` down the steerer pointing along `-HTA`), `LowerBore`, and `DefaultLowerCup`. Distinct `SteererLocal` and `LowerHeadsetLocal` `CoordinateSystem`s ensure passing the bottom mount where an upper steerer transform is expected panics deterministically.
  - `SeatTube() SeatTubeSocket`: `CollarInFrame` (`SeatTubeCollar → FrameLocal` at `SeatTubeTop`, `SeatTubeLengthMm` along `180° − STA`), and `AllowedInsertion` (`[MinFrameInsertionMm, frameCap]`, where `frameCap` is `MaxPostInsertionMm` when `> 0`, else `SeatTubeLengthMm − 20 mm` for BB-shell clearance).
- **SHIS Lower-Headset Compatibility (single canonical rule in `fork.go`):**

| Lower Cup Standard | Typical Stack (Cane Creek 40) | Required `LowerBore` | Accepted Steerers |
| --- | ---: | --- | --- |
| `EC34` | `12 mm` (`> 0`) | `Bore34Pressed` | `Straight 1-1/8"` |
| `EC44` | `12 mm` (`> 0`) | `Bore44Pressed` | `Straight 1-1/8"` (`EC44/30`), `Tapered` (`EC44/40`) |
| `ZS44` | `4 mm` (`≥ 0`) | `Bore44Pressed` | `Straight 1-1/8"` (`ZS44/30`) only |
| `ZS56` | `4 mm` (`≥ 0`) | `Bore56Pressed` | `Straight 1-1/8"`, `Tapered` |
| `IS42` | `1 mm` (`≥ 0`) | `Bore42Integrated` | `Straight 1-1/8"` only |
| `IS52` | `1 mm` (`≥ 0`) | `Bore52Integrated` | `Straight 1-1/8"`, `Tapered` |
| `LowerCupBareHeadTube` | `0 mm` (exact) | Any recognized bore | `BasisFork` only |

- **Upper headset & steerer limit:** shared `DefaultUpperStackMm = 11 mm` (illustrative) above `HeadTubeTop` and conservative `DefaultMaxSpacersMm = 30 mm` spacer cap above the upper cover.
- **Cup resolution in `catalog`:** when pairing a compatible physical fork with a frame, keep the frame's `DefaultLowerCup.Standard` whenever it accepts the steerer (so a straight steerer in a `Bore44Pressed` frame keeps `ZS44` if the frame defaults to `ZS44` and `EC44` otherwise; a tapered steerer always takes `EC44`).

### Fork (`internal/parts/fork.go`)

- **Local coordinate system (`ForkLocal`):** origin `(0, 0)` at the crown race seat (mating `LowerCupBottom`), `+X` down the steerer axis, `+Y` forward perpendicular to the steerer (rake direction, `90°` CCW from steerer-down).
- **Polymorphic fork family** (`parts.Fork` exports `CheckHeadset`, `AxleInFork(LoadState)`, and physical `SagStatus() (ForkTravel, float64, bool)`; `parts.PhysicalFork` embeds `Fork` and adds `Steerer() PhysicalSteerer`):
  - `RigidFork`: physical steerer (`Straight 1-1/8"` or `Tapered`), `StaticA2cMm > 0`, finite `RakeMm`; `AxleInFork(_)` is `(StaticA2cMm, RakeMm)` in both states; `SagStatus()` returns `(TravelRigid, 0, false)`.
  - `SuspensionFork`: physical steerer, `StaticA2cMm > 0`, closed `ForkTravel`, `SagPct ∈ [0, 100]` with dynamic `A2C > 0`; `AxleInFork(Static)` is `(StaticA2cMm, RakeMm)`, `AxleInFork(Dynamic)` is `(StaticA2cMm − Travel·SagPct/100, RakeMm)`, and `SagStatus()` returns `(Travel, SagPct, true)`.
  - `BasisFork`: chart-basis hypothesis (no physical steerer, no travel); `CheckHeadset` accepts `LowerCupBareHeadTube` or any physical cup fitting `LowerBore`; `AxleInFork(_)` is `(BasisA2cMm, RakeMm)`; `SagStatus()` returns `(TravelRigid, 0, false)`.
- **Closed travel classes and seated class sag:** each suspension travel class has one seated sag, the sag a rider typically runs on a fork of that travel. Forks with less travel run slightly less sag. Fitting never chooses sag and scoring never ranks it, so a fitter varies front-end height by choosing among travel classes and rigid forks. Compare places each suspension fork at its class sag. `/bike` defaults to it and accepts an explicit `sag=` override within `[0, 100]%` to inspect a real bike.
  - `Travel100` (`100 mm`): `15%` seated sag; also unlocks `RigidClass485`.
  - `Travel110` (`110 mm`): `15%` seated sag; also unlocks `RigidClass495`.
  - `Travel120` (`120 mm`): `20%` seated sag; also unlocks `RigidClass495`.
  - `Travel130` (`130 mm`): `25%` seated sag; unlocks no rigid class.
- **Open fork compatibility (`catalog`):** Each fork model owns its published `(StaticA2cMm, RakeMm)` variants; a model is compatible in all its variants or none. A frame's listed forks are a minimum set: a listed rigid fork unlocks only its own `RigidClass` (`440`, `470`, `485`, `495`); a listed suspension fork unlocks its `ForkTravel` row and any stand-in rigid class above (one-way: rigid never unlocks suspension). Every compatible fork must also fit the frame's `LowerBore` in a valid lower cup. Multi-variant query IDs format as `<Fork.ID>-<StaticA2cMm>x<RakeMm>`.

### Seatpost & Head Clamp (`internal/parts/seatpost.go`)

- **Local coordinate systems:**
  - `SeatpostLocal`: origin `(0, 0)` at the bottom tip of the shaft, `+X` upward along the shaft centerline, `+Y` perpendicular rearward (`90°` CCW).
  - `SeatpostCradle`: origin `(0, 0)` at the rail-clamp pivot (the transverse axis where the clamp head pivots), `+X` parallel to the shaft centerline.
  - `RailClampLocal`: origin `(0, 0)` at the rail-clamp pivot, rotated by `railTurnFromCradle` so `+X` points forward along the clamped saddle rails; owns the `ClampLengthMm` (`30 mm`) clamp-jaw footprint (`SpanRailClamp`).
- **Intrinsic invariants:** `0 < MinInsertionMm ≤ MaxInsertionMm < TotalLengthMm` (guaranteeing positive head/linkage stack height `TotalLengthMm − MaxInsertionMm`), `SetbackMm ≥ 0`, `RailClampLengthMm > 0`.
- **Concrete seatpost types** (immutable value structs satisfying `parts.Seatpost{TotalLengthMm, InsertionLimits, RailClamp}`):
  - `RigidPost`: constant cradle at `NewPoint(SeatpostLocal, TotalLengthMm, SetbackMm)` at `0°` relative rotation in both `Static` and `Dynamic`.
  - `LinkagePost`: static cradle at `NewPoint(SeatpostLocal, TotalLengthMm, StaticSetbackMm)`, dynamic cradle shifted by `sagStep Vector` in `SeatpostLocal` at `0°` relative rotation (keeping rail pitch constant relative to the shaft through travel). Catalog dimensions, shim/illustrative assumptions, and the Endurance-manual-inferred 20% sag vector for the 350 mm Redshift ShockStop PRO Endurance (whose rider-seated sag remains unmeasured) live in [seatpost_redshift_shockstop_pro.md](../internal/catalog/seatpost_redshift_shockstop_pro.md).
- **Shaft mate (`MateSeatpost(socket SeatTubeSocket, post Seatpost)`):**
  - Intersects `post.InsertionLimits()` with `socket.AllowedInsertion`; rejects incompatible pairs immediately.
  - Exposes `InsertionJoint() bounds.SlideJoint` in `SeatTubeCollar` (`stepPerMm = (−1, 0)`). Binding `InsertionMm` places shaft coordinate `X = InsertionMm` at `(0, 0)` of `SeatTubeCollar`, so `SeatpostLocal` sits at `(−InsertionMm, 0)` in `SeatTubeCollar` (`SeatpostPlacement.ExposedMm = TotalLengthMm − InsertionMm`), and records `Insertion BoundStatus`.
- **Head-clamp mate (`OpenRailClamp` / `ClampedRailHead` on the seatpost head):**
  - Physically, both saddle tilt and fore-aft rail clamping are adjustments on the seatpost's head clamp. Mating `RailClampPort` with a passive `Saddle` rejects `ClampLengthMm > saddle.RailLengthMm()`, locks physical `railTurnFromCradle` (orienting `RailClampLocal`, solved via `RailTurnForWorldPitch` during dynamic fitting), and slides `SaddleLocal` along `RailClampLocal` via `RailSlideJoint` (`stepPerMm = (−1, 0)` in `RailClampLocal`) within `[−limit, +limit]` where `limit = (RailLengthMm − ClampLengthMm)/2` (positive `RailOffsetMm` slides the saddle rearward).

### Saddle (`internal/parts/saddle.go`)

- **Local coordinate system (`SaddleLocal`):** origin `(0, 0)` at `RailCenter` (midpoint of the straight clamping span), `+X` forward along the rails toward the nose, `+Y` perpendicular upward (`90°` CCW).
- **Passive intrinsic geometry (`Saddle`):**
  - `Saddle` is a purely passive rigid component owning its rail clamping span (`RailLengthMm`), landmarks, and local `Sketch` (`SpanSaddleRail` centered at `(0, 0)` along `+X`, plus `SegSaddleProfile` from `SIT` to `BRP`), with zero tilt or clamp state.
  - `BRP` (top surface on centerline where saddle is 70 mm wide, W70): `NewPoint(SaddleLocal, RailCenterToBrpMm, RailToBrpHeightMm)`.
  - `SIT` (saddle support landmark, currently `SitBones` in code/UI until Milestone 6 rename): `NewPoint(SaddleLocal, RailCenterToSitBonesMm, RailToBrpHeightMm + SitBonesElevationMm)` (`SitBonesElevationMm` is height above BRP).
  - On Matt’s 14 cm SQlab 610 ERGOLUX active 2.1, BRP is at `(+20, +37.25) mm` and SIT at `(−47, +50) mm` in `SaddleLocal`. SIT is 12.75 mm above BRP along local +Y. The marked clamping span is 60 mm. The nose and tail have signed longitudinal positions of +148 mm and −127 mm from rail center, giving 275 mm overall length along the rails. Their surface heights are unknown. [Owner’s bench measurements](fit-audit/fenrir-measurements-manual.md)
  - Dynamic fitting mounts the saddle level. On this SQlab the leveling surface is the flat top of the nose. When it is horizontal, the straight rails rise toward the nose by an owner-estimated 5°. Fitting uses a rail heading of +5° counterclockwise from horizontal in `DynamicWorld`. The saddle owns the angle between its leveling surface and its rails. The seatpost clamp sets the installation angle once. BRP, SIT, and rail travel all follow that clamped orientation through placement and scoring in the fitted build.

### Stem & Handlebar (`internal/parts/stem.go`, `internal/parts/handlebar.go`)

- **Steerer mate (`SteererPort` + `MountStem`):**
  - `SteererPort` carries a sealed `SteererInFrame` transform (`SteererLocal → FrameLocal`, constructed by `Frame`/`Frameset` with `(0, 0)` at `HeadTubeTop` and `+X` pointing up the steerer), `UpperStackMm` (`11 mm`), and `AllowedSpacers` (`[0, 30] mm`).
  - `Stem` holds pure physical dimensions (`ClampHeightMm > 0`, `LengthMm > 0`, finite `AngleDeg` CCW from perpendicular to the steerer) with no solver search bounds.
  - `SteererPort` owns both `SpacersJoint()` and `StemExtensionJoint(spacersMm, clampHeightMm, angleDeg, lengthRange)`, sharing the exact steerer-clamp center datum (`UpperStackMm + spacersMm + clampHeightMm/2`, turned `−90° + angleDeg`) with `MountStem` so continuous stem fitting and forward stem placement can never diverge.
- **Handlebar (`HandlebarLocal`):**
  - Origin `(0, 0)` at `BarClamp` center, `+X` forward at `0°` roll, `+Y` upward along rise/upsweep.
  - `Handlebar` separates 3D bar geometry (`StockWidthMm`, `CurrentWidthMm`, `GripInsetMm`, `BendStartMm`, `StatedRiseMm`, `RiseMode` [`standard_knuckle` or `bar_end_center`], `BacksweepDeg`, `UpsweepDeg`) from its analytical 2D sagittal projection `GripInBar() pose.Point` (at `HandLateralMm = effectiveWidth/2 − GripInsetMm`, with `sweptSpan = max(0, HandLateralMm − BendStartMm)`). Catalog handlebars standardize on `GripInsetMm = 80 mm` (`8 cm` from the cut bar end). This inset is the convention used in bikegeo for swept handlebars. The idmatch report measured the grip center on a flat bar with 0° sweep so the inset is not relevant. [Handlebar reference point](RIDER_FIT.md#handlebar-reference-point)
  - `MountHandlebar` locks physical `rollTurnFromStem` relative to `Stem` (computed via `BarTurnForWorldRoll` when orienting the bar in `DynamicWorld`, where positive `BarRollDeg` rolls the top clockwise = `−BarRollDeg` CCW).

---

## 4. Incremental Assembly & Load States

Assembly progresses monotonically through immutable, unforgeable domain objects:

1. **`Frameset` (`MateFrameset`):**
   - Validates SHIS `(LowerBore, LowerCup, fork)` and positive `WheelSetup.RadiusMm` (`372 mm` catalog default, equal front and rear radii; tire compression ignored).
   - Computes `rearAxle` and `frontAxle(state)` in `FrameLocal`.
   - **Single-pass placement:**
     - `Unpitched()` maps `FrameLocal → UnpitchedChart` at `0°` pitch (used by catalog chart-consistency tests).
     - `Place(state)` (`Static` or `Dynamic`) computes `pitch = −rearAxle.AngleTo(frontAxle(state)).Deg()`, builds `frameToWorld` (`FrameLocal → StaticWorld` or `DynamicWorld`) in one pass, transforms all frame/headset/fork landmarks, and drops plumb-down (`−90°`) tire contacts one wheel radius below each leveled axle.
2. **`RearCockpitDoF` → `SeatedFrameset` (`OpenRearCockpit`):**
   - Mates `SeatTubeSocket`, `postMounter`, and `Saddle` immediately, checking insertion and rail bounds upfront.
   - Clamping via `.Clamp(insertionMm, railOffsetMm)` or solving via `.FitToBRP(brpTarget)` locks the rear cockpit and returns `*SeatedFrameset`.
3. **`Build` (`(*SeatedFrameset).AttachFront`):**
   - Single canonical front-cockpit assembly path: mates `(spacersMm, Stem, Handlebar)` at `SteererPort`, locks physical `rollTurnFromStem`, retains the already-computed `DynamicStem` and `DynamicHandlebar` placements (so `scoring.FitFrontBuilds` evaluates candidates directly via `AttachFront` without duplicating front-cockpit mounting steps), and returns `*Build`.
4. **Unified Multi-State Evaluation (`(*Build).Place(state LoadState) Placement`):**
   - Placing a `*Build` in `Static` and `Dynamic` runs the **exact same `pose.Compose` chain** using `Frameset.Place(state)` and `ClampedSeatpost.PlaceInWorld(frameToWorld)`.
   - Clamped saddle and handlebar orientations move rigidly with the post head and frame pitch between states without re-leveling to gravity.
   - Returns an exported-field `Placement` readout snapshot (`State`, `Settings`, `Frameset`, `Seatpost`, `Saddle`, `Stem`, `Handlebar`, `Bounds`, `Summary`, plus `Nodes []PlacedNode` carrying `json:"-"` for uniform SVG `Sketch` projection) with derived readout methods (`SeatAxisToPostTopMm`, `SaddleHeightMm`, `BrpToGripDistMm`, `SitBonesToGripRiseMm`). `Settings` (`FittedSettings`) holds strictly the 11 scalar installation settings mirroring `query.BikeParams` for lossless `/bike` URL round-tripping and CLI JSON output, while placed measurements (`FramesetPlacement.EffectiveA2cMm`, `ForkRakeMm`, `WheelRadiusMm`, and `SeatpostPlacement.ExposedMm`) live on their owning placement structs.

---

## 5. Degrees of Freedom, Fitting, and `0–100` Scoring

### Explicit 2-DoF Affine Solver (`internal/assembly`)

Continuous fitting (`FitToBRP`, `OpenFrontCockpit`, and `FitPostSetback`) projects pairs of `bounds.SlideJoint`s through their parent-to-world `pose.Transform`s into a standalone `Planar2DoF` value (origin point plus two bounded `LinearDoF` movement headings in `DynamicWorld`) solved via `SolvePlanar2DoF`:

- **Reachable target:** exact 2×2 decomposition (`pose.DecomposeAlong`) within bounds (`fitBoundTolMm = 1e-9 mm`).
- **`PriorityNearest` (cockpit & setback):** minimizes Euclidean miss over the feasible boundary.
- **`PriorityBRPGate` (saddle):** prefers any legal point passing the BRP fit gate (`|ΔY| ≤ 2.0 mm` and `|ΔX| ≤ 10.0 mm`) first; within the same pass/fail class, minimizes `(|ΔY|, |ΔX|)` lexicographically (height first, fore-aft second).
- Every fitted result is verified by forward `Build.Place(Dynamic)`.
- **Saddle-first rule:** saddle fit is primary; build fitting fits the saddle once per fork configuration and holds it fixed while evaluating front-cockpit options.
- **Saddle-to-cockpit coupling:** the rider's hands sit relative to the saddle, so the HandGrip target is defined relative to the BRP target. `brpToHbOffset = HandGrip target − BRP target` (dynamic world, X and Y), and every cockpit fit and grip score aims at `coupledHbTarget = BRP_dynamic + brpToHbOffset`, where `BRP_dynamic` is the placed saddle BRP of the build being fit or scored (`FitTarget.CoupledHandGrip`). When a seat-tube insertion stop or rail-slide limit holds the saddle off its BRP target, the HandGrip target moves with it by the same displacement; when the saddle reaches its target exactly, or there is no BRP target (`brp=off` on `/bike`), the coupled target is the entered HandGrip target. `Fitting.Target` and the `/bike` URL keep the entered targets; `Fitting.GripMiss`, `ScoredBuild.Target`, the grip oval, and the diagram's grip target use the coupled one.

### Discrete Build Fitting & `0–100` Weighted Scoring (`internal/scoring`)

- **Stem catalog (`docs/stems.yaml` → `internal/catalog/stems.go`):** 107 concrete `(length, angle)` stems across `40–120 mm`, each carrying a composite `0–100` score from four sub-attributes: length availability (35), angle availability (30), length room in `40–100 mm` (20), and angle room in the length's mainstream span (15).
- **HandGrip Fit Oval:** centered on the coupled HandGrip target (the entered target moved with the placed saddle BRP; see Saddle-to-cockpit coupling), semi-minor `10 mm`, semi-major `20 mm`, major axis tilted `30°` clockwise from vertical (`60°` world heading). Normalized radius `R ≤ 1.0` passes the grip gate.
- **10 scored attributes.** The default weights total 32. With `brp=off` on `/bike`, the three saddle attributes are inactive and the weights total 20. Fork sag is not scored: each fork sits at its travel class's seated sag.
  - Overall score (`0–100`) = `Σ(weight × score) / Σ(active weight)`.
  - Fit-gate attributes use 3-breakpoint piecewise linear ramps (`100` ideal → gate-edge score → `0` worst); non-fit range attributes use single linear ramps.

| Attribute | Fit Gate | Weight | `100` (Ideal) | Gate Edge | `0` (Worst) |
| --- | --- | ---: | --- | --- | --- |
| HandGrip (`R`) | `R ≤ 1.0` | 6 | `R = 0` | `90` at `R = 1.0` | `R ≥ 2.0` |
| Saddle BRP Y | `|ΔY| ≤ 2.0 mm` | 6 | `|ΔY| ≤ 0.5 mm` | `50` at `2.0 mm` | `|ΔY| ≥ 4.0 mm` |
| Saddle BRP X | `|ΔX| ≤ 10.0 mm` | 4 | `|ΔX| ≤ 1.0 mm` | `50` at `10.0 mm` | `|ΔX| ≥ 20.0 mm` |
| Stem (composite) | No | 5 | Mainstream `70–80 mm` (`100`) | — | Extreme (`0`) |
| Handlebar sweep | No | 3 | `16°–20°` | — | `≤ 10°` or `≥ 26°` |
| Spacers | No | 2 | `0–20 mm` | — | `30 mm` |
| Saddle rail offset | No | 2 | `−5` to `+5 mm` | — | `±15 mm` |
| RC / WB ratio | No | 2 | `37–39%` | — | `≤ 34%` or `≥ 42%` |
| Leveled BB drop | No | 1 | `65–75 mm` | — | `≤ 45 mm` or `≥ 95 mm` |
| Trail | No | 1 | `98–106 mm` | — | `≤ 78 mm` or `≥ 126 mm` |

- Spare insertion travel carries no score or ranking preference. If an insertion stop prevents the saddle from reaching its target, the resulting BRP miss counts under the usual fit criteria.
- **Unified 4-Tier Ranking Comparator (`CompareFitRank`):**
  1. `FitsAll` (passes BRP + Grip): descending `Total` → ascending `GripR` → ascending `|ΔY|` → ascending `|ΔX|`.
  2. `FitsBRP` (passes BRP, misses Grip): ascending `GripR` → descending `Total` → ascending `|ΔY|` → ascending `|ΔX|`.
  3. `FitsGrip` (passes Grip, misses BRP; also the only passing tier when `brp=off` on `/bike`): descending `Total` → ascending `|ΔY|` → ascending `|ΔX|` → ascending `GripR`.
  4. `FitsNeither`: ascending `GripR` → descending `Total` → ascending `|ΔY|` → ascending `|ΔX|`.
- **Deterministic tie-breaks:**
  - Within a bike (cockpit choice): fewer spacers → shorter stem → smaller `|stem angle|` (`+` over `−`) → handlebar order → fork order.
  - Across rows (`compare`): `FrameID` ascending → declared size order → declared fork order.

---

## 6. Web, CLI JSON, and Catalog Validation

### Web Surfaces (`internal/web`, `internal/query`)

- **Shared strict query parsing (`internal/query`):** parses `url.Values` for both CLI and HTTP with zero `net/http` dependency, rejecting any unrecognized query key with a field-attributed `*query.InputError`.
- **Defaults:** Otso Fenrir Stainless L, `redshift_shockstop_pro` (carrying the mixed-state caveat note until static-to-dynamic target entry lands), `persuader20_800`, and idmatch targets `BRP (−219, 713.1)` / `HandGrip (481, 726)`.
- Compare and the single-bike inspector default to the saddle’s level installation. An explicit `/bike?rail_pitch=…` describes the submitted build’s rail heading in `DynamicWorld`. Its placement and submitted-build score use that heading. Automatically fitted builds use the level saddle, and their links carry the fitted settings.
- **Cleared targets:** `brp=off` / `grip=off` (or empty submitted pairs) persist across links on `/bike`; `/` compare requires both targets and returns `400` with a Reset Defaults link if either is cleared.
- The comparison and bike inspector warn when the fitted or selected seatpost insertion is within 30 mm of either limit, including exactly 30 mm. The warning names each nearby limit, gives the remaining travel, and explains that the limits are approximate (roughly ±5 mm).
- **`/` Compare Workbench:** ranks every size and compatible fork (each suspension fork at its seated class sag) of all 19 catalog entries (`top_per_frame` default `1`, `top` default `0`/unlimited), presenting three rank-aligned one-row-per-bike tables (Fit & Winning Build, Leveled Geometry & Handling, and collapsed 10-attribute score breakdown) with lossless `/bike?...` inspect links (`strconv.FormatFloat(v, 'f', -1, 64)`).
- **`/bike` Single-Bike Inspector:** unified workbench toolbar (`prev_*` manual-switch clamping on frame/size/fork/post changes while direct invalid URLs return `400` with echoed values and explicit `Invalid: ...` `<option>` markers), 2-column hero pairing the schematic SVG (`view=bike|seat|stem`, target crosshairs, tolerance zones, miss vectors, curated per-view labels with collision avoidance) with structured geometry readouts, submitted-build score for catalog stems, continuous fitting, setback notes, and ranked builds. `fork=basis` locks chart A2C, basis cup, and `0%` sag read-only.

### Catalog Validation (`internal/catalog`)

- **Provenance:** every catalog value is labelled `published`, `catalog`, `measured`, `owner-reported`, or `illustrative`. Each newly ingested or updated frame keeps a source record at `internal/catalog/frame_<id>.md`.
- **Chart consistency (`chart_consistency_test.go`):** runs `Frameset.Unpitched()` on every frame size's published chart with its `BasisFork` and `BasisLowerCup`, nudges each rounded chart column by `±ChartPrecision`, sums per-column rounding terms, and verifies axle-height and wheelbase (when `PublishedWheelbaseMm > 0`) mismatches stay within rounding budget plus any documented `ChartAllowance` (strictly necessary, mandatory `Reason`, within `0.5 mm` of excess).
- **Basis search (`basis_search_test.go`):** committed helper and regression tests used as the template for temporary ingestion tests per the `ingest-frame` skill.
- **Fork-list & seatpost checks (`frames_test.go`, `parts_test.go`):** verify every frame size mates with every compatible fork at its seated class sag and every catalog seatpost without error.

---

## 7. Active Roadmap

The [fit audit](fit-audit/README.md) owns the audit sequence, progress, and dependencies on implementation work.

### Milestone 6: Static/Dynamic Model & Rider Fit Updates

- Seated fork sag per travel class (`15%` / `20%` / `25%`) and seatpost option fitting.
- **Matt's SID Ultimate 3P 110.** Add his installed fork, `521 mm` A2C with `44 mm` offset ([fork record](../internal/catalog/fork_rockshox_sid.md)), and add it to the Otso Fenrir Stainless fork list.
  - **New travel class.** Add `Travel110` to the closed `ForkTravel` set, revising Q129. Settle its row in the travel table above: recommended sag, default sag, seated class sag, and the stand-in rigid class it unlocks. Matt's measured seated sag is `16 mm`, or `14.5%` (HM2).
  - **Why with this milestone.** The seated class sag work above already revises each travel class, so adding the class here avoids reworking sag twice. The Fenrir check doesn't need it, because its analysis uses the installed fork directly.
- **One measured handlebar.** bikegeo supports only Matt's Tumbleweed Persuader.
  - **Model.** The bar is the side-view vector from the bar clamp center to the hand point 80 mm from the cut bar end, measured on the Fenrir ([fenrir-measurements.md](fit-audit/fenrir-measurements.md)).
  - **Why.** There's no settled convention for the reference that rise and sweep are quoted from, or for bar roll. Roll also sets grip and wrist orientation. So bikegeo neither derives the bar's position from published specs nor adjusts roll during fitting.
  - **Riding state.** The vector keeps the world orientation measured on the Fenrir, rotated by the Fenrir's fork-sag pitch change. Each build installs the bar at whatever roll gives that orientation. The bar then stays clamped to the stem when the build unloads.
  - **Removals.** Remove the other catalog handlebars, handlebar options, the bar roll input, the rise, sweep, and upsweep projection, and the handlebar sweep score attribute.
- Saddle-to-cockpit coupling (`coupledHbTarget = BRP_dynamic + (HB_target − BRP_target)`).
- Static-to-dynamic target entry on `/bike` → `/`, static workshop readouts alongside dynamic fit results, workshop warnings at `≤ 5 mm` of usable rail slide, and `SIT` / `BRP.x` terminology updates.
- **Coupled `ETT`-derived reach uncertainty:** when a frame chart omits reach and derives it from effective top tube, stack, and seat tube angle (`reachFromEffectiveTopTube`), chart-consistency and sensitivity perturbations must vary `(ETT, Stack, STA)` together rather than treating `Reach` as a small `±0.65 mm` independent rounding half-width (which understates BB-relative reach uncertainty by roughly an order of magnitude when `STA` is rounded to whole degrees and misses the `ETT` coupling between seat tube and head tube).

### Deferred Follow-Ups

- Radial BB-to-saddle distance (`|BRP − BB|`) fitting when rails clamp.
- Bent seat tube offsets (`revel-el-jefe`, `fairlight-holt-2`).
- Published seatpost insertion depths for frames beyond the Otso Fenrir Stainless.
- Physical upper headset standards and fork-specific steerer spacer limits.
- Additional saddle models (Berthoud Aspin Open, Selle Italia SLR Boost) with sit-bone transfer.
- Vendored single-file HTMX if plain `GET` forms feel clunky in daily use.
- Further compare performance optimizations if benchmarks show a need.
