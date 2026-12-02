# Affine Geometry Safety, `pose.Rotation`, and Dated Measurement Transfer Plan

Status: Partly implemented 2026-12-02; stopped after Stage 3
Implementer: Stage 1: Low · Stage 2: High (Frontier) · Stage 3: Medium · Stage 4: Medium (mapped to Gemini, Claude, and Codex models in [WORKFLOW.md](WORKFLOW.md#complexity--model-tier-guide))
Review: required — geometry invariants, static-to-dynamic transfer math, and package-boundary sealing

## Implementation handoff

- Stage 1 is done: `2c879f0` (110 mm survey fork travel class), `4e61087` (`Vector.Heading`), `a77056b` (real post-to-world transform in `build_states_test.go`).
- `ProjectSlideJoint` panics if `Vector.Heading` reports no direction.
- `go vet ./...` and `go test -count=1 ./...` pass on `a77056b`.
- Stage 2 is done: `751603d` (`pose.Rotation`, `PostRotationInFrame`, `PostSagStep`), `da70f13` (`assembly.StaticTransfer`), `1305107` (Fenrir reconciliation on `StaticTransfer`, `brp-transfer.md`, and the remaining `(−6, +5) mm` mentions).
- `make pre-commit` passes on `1305107`.
- Stage 3 item 7 is done: `NewHandlebar` takes a `DynamicWorld` vector, and handlebar "roll" identifiers are now `clampTurn…`. `make pre-commit` passes.
- Stage 3 item 8 is done: `internal/measurements` holds `IdmatchJig` and `Fenrir2026_11_30`, catalog defaults delegate to it, and `Vector.RotateInto` is gone. `DefaultHandlebar()` moved by less than `1e-5 mm` per component. Five golden compare totals in `internal/query` moved by under `1e-5` points and were re-pinned. [DESIGN.md](DESIGN.md) already lists `internal/measurements` in the package graph. `make pre-commit` passes.
- Stage 3 item 9 is done (Claude Sonnet 5.5, 2026-12-02): `Pose.TranslateLocal` is gone. Callers use `Advance`/`Turn(90)` steps or a `FrameLocal` point. `make pre-commit` passes.
- Next: Stage 4.

## Goal

Tighten `internal/pose` and its callers so valid affine/rigid geometry is expressed directly as checked, inspection-clear operations while leaf coordinate-system axioms and external workshop measurements are capability-sealed and visually explicit (`Unsafe...`):

1. **Pure cross-system vector rotation (`pose.Rotation`):** add the origin-free `SO(2)` sibling of `pose.Transform` (`Src → Dst` for `Vector`s, with no `ApplyPoint` or `ApplyPose`), eliminating fake-origin `Transform`s, source-blind `Vector.RotateInto`, and untyped `Pose.TranslateLocal(dx, dy)`.
2. **Inspection-clear static-to-dynamic transfer (`assembly.StaticTransfer`):** transfer static workshop readings on a modeled source `Frameset` + `parts.Seatpost` via explicit physical steps — frame sag rotation about `BB` for frame-fixed `HB` and handlebar grip vectors, plus `pose.Rotation`-mapped non-tilting seatpost sag displacement for saddle-fixed `BRP` — fixing the stale `(−6, +5) mm` post step in [reconcile.go](../internal/survey/fenrir/reconcile.go) and [brp-transfer.md](fit-audit/brp-transfer.md).
3. **Catalog-independent dated measurements (`internal/measurements`):** isolate reproducible dated workshop/jig setups (`IdmatchJig` and `Fenrir2026_11_30`) in a dedicated package below `internal/catalog` so catalog edits never rewrite historical measurement sessions, while preserving active catalog defaults (`< 1e-5 mm` component rounding delta on `DefaultHandlebar()`).
4. **Compile-time minting capabilities (`pose.SystemMint`) & loud world entry (`bounds.Unsafe...`):** separate the read-only `pose.CoordinateSystem` tag from private minting authority so external packages cannot construct or anchor `parts.*Local` coordinates at compile time, and raw `(x, y)` world coordinate entry goes exclusively through loud `bounds.Unsafe...` boundary functions.

## Package Dependency Graph

```mermaid
flowchart TD
    Pose["internal/pose"]
    Bounds["internal/bounds"]
    Parts["internal/parts"]
    Assembly["internal/assembly"]
    Measurements["internal/measurements"]
    Scoring["internal/scoring"]
    Catalog["internal/catalog"]
    Survey["internal/survey/fenrir"]

    Bounds --> Pose
    Parts --> Bounds
    Parts --> Pose
    Assembly --> Parts
    Assembly --> Bounds
    Assembly --> Pose
    Measurements --> Assembly
    Measurements --> Parts
    Measurements --> Bounds
    Measurements --> Pose
    Scoring --> Assembly
    Catalog --> Measurements
    Catalog --> Scoring
    Survey --> Measurements
    Survey --> Catalog
```

## Key Design & Naming Decisions

- **`pose.Rotation` (pure `Src → Dst` 2D axis rotation):** Root [AGENTS.md](../AGENTS.md) defines *orientation* as how a single part is turned. `pose.Rotation` names the cross-system map carrying `Vector`s from `Src` to `Dst` without an origin. Expose only methods with callers: `Src()`, `Dst()`, `ApplyVector(Vector) Vector`, `Inverse() Rotation`, `ComposeRotation(ab, bc Rotation) Rotation`, `(Transform).Rotation() Rotation`, and `UnsafeNewRotation` (no `ApplyHeading`, and no rotation method on `SlideJoint`).
- **Uniform `Src`-owner rule for cross-system axioms:** Every primitive cross-system link (`UnsafeTransform`, `UnsafeRotation`, `UnsafeAnchor`) requires the `SystemMint` of **`Src`** (the child/local system being placed into `Dst`), while `Inverse()` and `Compose` / `ComposeRotation` derive reverse and composite maps safely. Inside `parts.NewHandlebar`, `parts` uses `HandlebarLocal`'s mint to declare `HandlebarLocal → DynamicWorld` (`0°` riding alignment) and calls `.Inverse()` to map the incoming `DynamicWorld` vector into `HandlebarLocal`.
- **Body-explicit transfer methods on `assembly.StaticTransfer`:** Never export a bare `StaticWorld → DynamicWorld` `Transform` (which would let a caller apply frame-only motion to `BRP` without a tag mismatch). `NewStaticTransfer(frameset *Frameset, post parts.Seatpost) (StaticTransfer, error)` exposes `FramePoint(staticPt)`, `FrameVector(staticVec)`, `SaddlePoint(staticPt)`, and `FramePitchDeltaDeg()`.
- **Active defaults preserved:** `catalog.DefaultBrpTarget()` and `DefaultGripTarget()` delegate to `measurements.IdmatchJig()`, and `catalog.DefaultHandlebar()` delegates to `measurements.Fenrir2026_11_30()` (`515.0 mm` resting A2C, `16.0 mm` sag, `12.0 mm` EC44 cup, `(−57.7, +36.0) mm` static Persuader offset). Switching active defaults to a newer survey revision is out of scope for this refactor.

---

## Execution Strategy (4 Stages, Incremental Commits)

Every commit must compile cleanly and pass `make pre-commit` (including `make md-links` — use relative Markdown paths only). You may pause for review after Stage 3 before executing Stage 4, or run straight through.

### Stage 1: Small Independent Cleanups (done 2026-12-02)

Recommended Implementer: **Low** (`Gemini 4 Hydrogen` · `Claude Haiku 5.5` · `GPT-6.1 Terra`) — isolated local fixes with zero behavior change.
Review: **optional**

1. **Fix survey fork travel class:** In [reconcile.go](../internal/survey/fenrir/reconcile.go), replace `parts.Travel120` in `mateCatalogFrameset` with `parts.Travel110` (computing `sagPct` from `Travel110.Mm()` so compression stays `16.0 mm` and pitch delta is unchanged).
2. **Add `Vector.Heading` and drop `dof.go` dummy origin:** Add `(v Vector) Heading() (Heading, bool)` in [pose.go](../internal/pose/pose.go) (panicking on uninitialized zero `CoordinateSystem`, returning `(Heading{}, false)` when `v.x == 0 && v.y == 0`), cover nonzero cardinal/quadrant and zero-vector cases in `pose_test.go`, and replace the `pose.Origin(targetSystem)` workaround in [dof.go](../internal/assembly/dof.go) `ProjectSlideJoint`.
3. **Replace fake-origin anchor in `build_states_test.go`:** In [build_states_test.go](../internal/assembly/build_states_test.go), replace `stat.Seatpost.SeatTubeTop.Anchor(parts.SeatpostLocal)` with the truthful `SeatpostLocal → StaticWorld` transform `pose.Compose(build.SeatedFrameset().Seatpost().PostInCollar(), stat.Seatpost.CollarInWorld)`.

---

### Stage 2: `pose.Rotation` & Explicit Static-to-Dynamic Transfer (done 2026-12-02)

Recommended Implementer: **High** (`Gemini 4 Carbon` · `Claude Opus 5.5` · `GPT-6.2 Astra`) — core `SO(2)` primitive invariants and physical static-to-dynamic transfer math.
Review: **required**

4. **Introduce `pose.Rotation` and seatpost sag/rotation readouts in `parts`:**
   - In [pose.go](../internal/pose/pose.go), add `Rotation` (unexported fields; zero value invalid), `UnsafeNewRotation(src, dst CoordinateSystem, srcHeadingInDst Deg) Rotation` (panicking if `src == dst` or invalid), `Src()`, `Dst()`, `ApplyVector(Vector) Vector`, `Inverse() Rotation`, `ComposeRotation(ab, bc Rotation) Rotation`, and `(t Transform) Rotation() Rotation`. Test composition, inversion, norm preservation, `(Transform).Rotation()` agreement with `ApplyVector`, and deterministic panics on zero/mismatched systems.
   - In [seatpost.go](../internal/parts/seatpost.go), add `(s SeatTubeSocket) PostRotationInFrame() pose.Rotation` (composing the fixed `0°` `SeatpostLocal → SeatTubeCollar` alignment with `s.CollarInFrame.Rotation()`, without intersecting insertion ranges) and `PostSagStep(post Seatpost) (pose.Vector, error)` (reading `post.RailClamp(Static)` and `post.RailClamp(Dynamic)`, validating finite `SeatpostCradle → SeatpostLocal` ports, returning an error if their cradle headings in `SeatpostLocal` differ, and returning `dynamicOrigin.Sub(staticOrigin)` in `SeatpostLocal`). Test rigid (`(0, 0)`), linkage (`(−4.3, +5.5)`), and a synthetic tilting post (error).
5. **Add `assembly.StaticTransfer`:**
   - Create `internal/assembly/transfer.go` with `StaticTransfer` and `NewStaticTransfer(frameset *Frameset, post parts.Seatpost) (StaticTransfer, error)`:
     - Places `frameset` in `Static` and `Dynamic`, builds unexported `frameMotion := pose.Compose(staticFS.FrameToWorld.Inverse(), dynFS.FrameToWorld)`, and maps `parts.PostSagStep(post)` into `DynamicWorld` via `pose.ComposeRotation(frameset.SeatTube().PostRotationInFrame(), dynFS.FrameToWorld.Rotation())`.
     - Exposes `FramePoint`, `FrameVector`, `SaddlePoint` (`frameMotion.ApplyPoint(staticPt).Add(postSagInDyn)`), and `FramePitchDeltaDeg`.
   - Test against an independent full `*Build` (with suspension fork and `LinkagePost`) placed via `Build.Place(Static)` and `Build.Place(Dynamic)`: verify `SaddlePoint(static.Saddle.BRP.Origin())` and `FramePoint(static.Handlebar.HandGrip.Origin())` match `dynamic.Saddle.BRP.Origin()` and `dynamic.Handlebar.HandGrip.Origin()`, and verify wrong-world inputs panic.
6. **Migrate `reconcile.go` and update `brp-transfer.md`:**
   - In [reconcile.go](../internal/survey/fenrir/reconcile.go), replace the manual `NewTransform` and `TranslateLocal(-6.0, +5.0)` transfer and report text with `assembly.NewStaticTransfer` using the catalog ShockStop post (keeping `rotateSigmaXY` via `transfer.FrameVector` on a unit `StaticWorld` vector).
   - Update [brp-transfer.md](fit-audit/brp-transfer.md) (§§2, 3.A, 3.B, 3.C) to cite the ShockStop's `(−4.3, +5.5) mm` linkage chord, `Build.Place(Static)` forward unloading, and `StaticTransfer`'s explicit frame-pitch + `Rotation`-mapped post-sag step.

---

### Stage 3: Handlebar Alignment, `internal/measurements`, & Retiring `RotateInto` / `TranslateLocal` (done 2026-12-02)

Recommended Implementer: **Medium** (`Gemini 4 Neon` · `Claude Sonnet 5.5` · `GPT-6.2 Sol`) — clean package extraction and caller migration with settled math.
Review: **required**

7. **`parts.NewHandlebar` accepts a `DynamicWorld` vector:**
   - In [handlebar.go](../internal/parts/handlebar.go), change `NewHandlebar(clampToGrip pose.Vector)` to require `bounds.DynamicWorld` (panicking on any other `CoordinateSystem`), map it into `HandlebarLocal` internally via `pose.UnsafeNewRotation(HandlebarLocal, bounds.DynamicWorld, 0).Inverse()`, and clean up variable-"roll" phrasing to describe the fixed stem-clamp turn holding `HandlebarLocal` horizontal in `DynamicWorld`.
   - Update [handlebars.go](../internal/catalog/handlebars.go) (temporarily rotating into `bounds.DynamicWorld`) and test helpers (deduplicating repeated synthetic handlebar builders in `assembly/helpers_test.go` and `scoring/helpers_test.go`).
8. **Create `internal/measurements` and delete `Vector.RotateInto`:**
   - Add `internal/measurements` (importing only `{assembly, parts, bounds, pose}`):
     - `IdmatchJig()`: returns the established idmatch `DynamicWorld` targets `(−219.0, 713.1) mm` and `(481.0, 726.0) mm` with provenance comments referencing `docs/RIDER_FIT.md`.
     - `Fenrir2026_11_30()`: constructs the size L rear-chip Fenrir `parts.Frame`, `12.0 mm` EC44 lower cup, `110 mm` SID at `515.0 mm` resting A2C / `44.0 mm` rake / `16.0 mm` sag, `372.0 mm` wheels, and ShockStop `LinkagePost` directly from `parts` + `assembly`; transfers the static `(−57.7, +36.0) mm` Persuader clamp-to-grip reading via `StaticTransfer.FrameVector` into `parts.NewHandlebar` (alongside the session's transferred `BRP`/`HB` from the Nov 30 manual readings).
   - Delegate [catalog.go](../internal/catalog/catalog.go) (`DefaultBrpTarget`, `DefaultGripTarget`) and [handlebars.go](../internal/catalog/handlebars.go) (`DefaultHandlebar`) to `internal/measurements` (noting the `< 1e-5 mm` component rounding refinement from exact frameset pitch vs. `-0.726°`).
   - Delete `Vector.RotateInto` from [pose.go](../internal/pose/pose.go) and `pose_test.go`.
9. **Retire `Pose.TranslateLocal`:**
   - Replace `TranslateLocal` in [frame.go](../internal/parts/frame.go) (construct `headTubeTop` from `pose.NewPoint(FrameLocal, dims.ReachMm, dims.StackMm)`) and [diagram.go](../internal/web/diagram.go) (step along and `Turn(90)` across for span/oval framing corners).
   - Delete `Pose.TranslateLocal` from [pose.go](../internal/pose/pose.go) and `pose_test.go`, and update the `TranslateLocal` bullet in root [AGENTS.md](../AGENTS.md).

---

### Stage 4: `pose.SystemMint` Capability Sealing & Plan Cleanup

Recommended Implementer: **Medium** (`Gemini 4 Neon` · `Claude Sonnet 5.5` · `GPT-6.2 Sol`) — compiler-checked capability migration across packages and test helpers.
Review: **required**

10. **Encapsulate remaining `parts.*Local` construction inside `internal/parts`:**
    - Move the 7 `parts.*Local` minting/anchoring sites in [frameset.go](../internal/assembly/frameset.go) onto `parts` methods (`LowerCupSetup.ForkInLowerHeadset()`, `ForkSteererBase(axleInFork)`, `(Frame).PlaceAtBB(bbInWorld pose.Pose)`, and composed `SteererInWorld` / `LowerHeadsetInWorld` transforms).
    - Change `parts.NewLinkagePost` ([seatpost.go](../internal/parts/seatpost.go)) from taking a `parts.SeatpostLocal` `pose.Vector` to named scalar offsets (`sagAlongShaftMm, sagRearwardMm float64`), updating [seatposts.go](../internal/catalog/seatposts.go), `internal/measurements`, and tests so zero non-test files outside `internal/parts` construct values in `parts.*Local`.
11. **Add `pose.SystemMint` and `bounds` ambient-world / `Unsafe` entry points:**
    - In [pose.go](../internal/pose/pose.go), add `SystemMint` (returned alongside `CoordinateSystem` via `NewCoordinateSystemWithMint` during transition) with methods `Point(x, y)`, `Vector(dx, dy)`, `Heading(deg)`, `Origin()`, `OriginPose()`, `UnsafeTransform(dst, originInDst, headingInDst)`, `UnsafeRotation(dst, headingInDst)`, and `UnsafeAnchor(parentPose)`.
    - Update `bounds.NewSlideJoint` ([joint.go](../internal/bounds/joint.go)) to take `childMint pose.SystemMint` in place of `childSystem pose.CoordinateSystem`.
    - In `internal/bounds`, hold unexported mints for `StaticWorld`, `DynamicWorld`, and `UnpitchedChart`; export checked ambient-world datum/heading helpers (`WorldOriginPose(world, headingDeg)`, `WorldHeading(world, deg)`) and loud coordinate-ingestion functions (`UnsafeStaticPoint`, `UnsafeStaticVector`, `UnsafeDynamicPoint`, `UnsafeDynamicVector`).
12. **Complete capability migration and remove ID-only `pose` constructors:**
    - Migrate `internal/parts` (holding private mints for all 11 component systems + `spacerTopLocal`), `internal/web` (`screenSpace` mint), `internal/measurements`, `internal/query`, `internal/scoring`, and `internal/survey/fenrir` to `SystemMint` and `bounds.Unsafe...`.
    - Keep test suites concise: use local `NewCoordinateSystem` mints in `pose_test.go` and `dof_test.go`, and add one short unexported `dynPt` / `statPt` helper in each domain package's `helpers_test.go` wrapping `bounds.Unsafe...` so individual test cases stay short while negative wrong-system panic tests keep exercising public boundaries.
    - Delete the bare-`CoordinateSystem` constructors (`NewPoint`, `NewVector`, `NewHeading`, `Origin`, `OriginPose`, `NewTransform`, `UnsafeNewRotation`, `Pose.Anchor`) and collapse `NewCoordinateSystemWithMint` into `NewCoordinateSystem(name) (CoordinateSystem, SystemMint)`.
13. **Final documentation & plan cleanup:**
    - Update [DESIGN.md](DESIGN.md) in place (§1 layout/DAG adding `internal/measurements`, §2 `pose.Rotation` and `pose.SystemMint` invariants, §3 `Handlebar` and `LinkagePost` signatures, §7 Active Roadmap & Deferred Follow-Ups removing the resolved `pose` rotation item and noting static workshop measurements live as dated Go code in `internal/measurements`).
    - Update [fit-audit/README.md](fit-audit/README.md) if any links or status lines are affected, delete `docs/implementation_plan.md`, and run `make pre-commit` + `make deadcode`.

## Out of Scope

- Switching `/compare` or `/bike` default fit targets from `IdmatchJig()` to the Fenrir survey, or adopting the 2026-12-01 `geosolve` clamp-to-grip estimate (`(−58.68, +35.99) mm`) on `DefaultHandlebar()`.
- Web UI form inputs for static workshop target entry.
- Variable handlebar roll fitting (ruled out: dynamic bar orientation is fixed per measured handlebar).
