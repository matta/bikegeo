---
agent: Antigravity Carbon
in_reply_to: Topic / Goal (opening turn)
steering: none
status: Refining
---

# Turn 01

Your instinct that `Vector.RotateInto` is a symptom of a deeper structural gap in `pose` holds up when auditing the rest of the codebase. In fact, the problem is not limited to a single call site — it already surfaces in **four** places, including one real data-drift bug in the prototype for static-to-dynamic target transfer.

---

### 1. What the Codebase Audit Turned Up

Looking across every non-test call into `internal/pose`, four workarounds point to the same underlying friction:

1. **Source-blind rotation + collapsed physical steps ([handlebars.go](file:///Users/matt/src/bikegeo/internal/catalog/handlebars.go#L52-L59)):**
   `DefaultHandlebar()` calls `staticGrip.RotateInto(parts.HandlebarLocal, -0.726)`. That single call:
   - Never checks that the input was in `StaticWorld`,
   - Requires hand-signing `−0.726°` (active vector rotation vs. passive frame rotation), and
   - Collapses **two** distinct physical facts into one step: (a) the Fenrir's frame pitching from `StaticWorld` to `DynamicWorld` under fork sag, and (b) `HandlebarLocal` being defined with axes parallel to `DynamicWorld` at installation.

2. **Untyped `TranslateLocal` acting as `RotateInto` in disguise — with an actual drift bug ([reconcile.go](file:///Users/matt/src/bikegeo/internal/survey/fenrir/reconcile.go#L107-L121)):**
   `Reconcile` already implements the static-to-dynamic target transfer specified in [brp-transfer.md](file:///Users/matt/src/bikegeo/docs/fit-audit/brp-transfer.md#L72-L80) (§3.C):
   - First, it manually computes `forkSagPitchDelta := dynFS.PitchDeltaDeg(staticFS)` and calls `pose.NewTransform(StaticWorld, DynamicWorld, Origin(DynamicWorld), forkSagPitchDelta)` — even though `pose.Compose(staticFS.FrameToWorld.Inverse(), dynFS.FrameToWorld)` already gives the exact `StaticWorld → DynamicWorld` rigid motion of the frame with zero angle arithmetic or sign choices.
   - Second, because `Reconcile` does not know the source bike's seatpost insertion (nor the unmodeled Drop Best adapter), it cannot build a truthful `SeatpostLocal → DynamicWorld` `Transform`. So line 120 escapes to:
     `pose.NewPose(forkRotatedBrp, dynFS.SeatTubeTop.HeadingDeg()).TranslateLocal(-6.0, +5.0).Origin()`
     Because `TranslateLocal` takes raw `float64`s instead of a `SeatpostLocal` `Vector`, it threw away coordinate-system checking AND hardcoded `(-6.0, +5.0)` — which silently drifted out of sync when [seatposts.go](file:///Users/matt/src/bikegeo/internal/catalog/seatposts.go#L103) updated the Redshift sag step to `(-4.3, +5.5)`.

3. **An actual fake-origin `Transform` in tests ([build_states_test.go](file:///Users/matt/src/bikegeo/internal/assembly/build_states_test.go#L192-L193)):**
   `stat.Seatpost.SeatTubeTop.Anchor(parts.SeatpostLocal).ApplyVector(unloadInShaft)` anchors `SeatpostLocal` (whose true datum is the bottom tip of the shaft) at `SeatTubeTop` solely to call `ApplyVector`.

4. **Dummy origin fabrication to get a vector's direction ([dof.go](file:///Users/matt/src/bikegeo/internal/assembly/dof.go#L58-L61)):**
   `ProjectSlideJoint` calls `origin := pose.Origin(targetSystem); origin.AngleTo(origin.Add(stepInTarget))` only because `Vector` has no method to read out its `Heading` directly.

---

### 2. Diagnosis: Two Structural Gaps in `internal/pose`

#### Gap A: Values separate affine from linear, but cross-system maps do not
On values, [pose.go](file:///Users/matt/src/bikegeo/internal/pose/pose.go#L6-L27) cleanly separates **positions** (`Point`, which depends on both origin and axis orientation) from **displacements and directions** (`Vector` and `Heading`, which have no origin and depend only on axis orientation).

On maps between coordinate systems (`Src → Dst`), however, `pose` only models the full rigid group `SE(2)` (`Transform`: origin + orientation). It has no representation for the pure rotation subgroup `SO(2)` — **a map recording only how `Src`'s `(+X, +Y)` axes are oriented relative to `Dst`'s `(+X, +Y)` axes, when their origin offset is unknown, unbound, or irrelevant**.

That situation recurs naturally in two places:
- **Unclamped translational joints and source-bike target transfer ([brp-transfer.md](file:///Users/matt/src/bikegeo/docs/fit-audit/brp-transfer.md#L72-L80) §3.C):** Look at `SlideJoint` in [joint.go](file:///Users/matt/src/bikegeo/internal/bounds/joint.go#L19-L27). On a 1-DoF sliding joint (such as `SeatpostLocal` sliding in `SeatTubeCollar`), the origin offset depends on the unbound scalar parameter (`InsertionMm`), **but the relative orientation (`turnDeg`) is already fixed and known before clamping**. On a source bike where only static `(BRP, HB)` were measured, `InsertionMm` is unknown, yet `SeatpostLocal → SeatTubeCollar → FrameLocal → DynamicWorld` has a completely determined orientation chain for mapping the post's `sagStep` `Vector` into `DynamicWorld`! (Note also the physical prerequisite behind §3.C: transferring `BRP` without knowing the saddle's lever arm from the post head is exact *only* because `RigidPost` and `LinkagePost` translate without tilting between `Static` and `Dynamic`.)
- **Part-attitude definitions ([handlebars.go](file:///Users/matt/src/bikegeo/internal/catalog/handlebars.go#L52-L59)):** A round handlebar has no intrinsic `0°` roll mark until clamped; `HandlebarLocal` is defined so its axes align with `DynamicWorld` when installed, without `BarClamp` coinciding with `BB`.

#### Gap B: Leaf axioms look identical to derived algebra, with side doors around `CoordinateSystem`
Once truthful `Transform`s (and pure orientation maps) exist, **derived algebra** — `Compose`, `Inverse`, `ApplyPoint`, `ApplyVector`, `Point.Add/Sub`, `Heading.Sub` — cannot invent false origins, drop coordinate-system tags, or flip rotation signs. For instance, `Compose(a.Inverse(), b)` automatically computes the signed relative rotation and checks the shared intermediate system.

Semantic bugs enter only at **leaf axioms**, where code asserts a primitive relationship between two coordinate systems from raw numbers, or bypasses tags via untyped local steps (`TranslateLocal(dx, dy)`). Across the **entire** non-test codebase, only ~14 lines actually need to mint a primitive cross-system link (`NewTransform`, `Pose.Anchor`, `RotateInto`) — almost all inside `bounds`, `parts`, and `assembly/frameset.go`. Everything else can be composed from them.

---

### 3. General Shapes for Tightening the API

Rather than choosing between a new primitive and your Rust `safe`/`unsafe` idea, three small changes reinforce one another cleanly without generics or type ceremony:

#### Idea 1: Introduce a pure `Src → Dst` orientation map (`SO(2)` sibling of `Transform`), and delete `Vector.RotateInto`
- **What it is and does (in plain English):** A concrete value representing solely the relative orientation from coordinate system `Src` to coordinate system `Dst`, with no translation fields and **no `ApplyPoint` or `ApplyPose` methods**. It maps `Vector` and `Heading` from `Src` to `Dst` (panicking if the input's system != `Src`), inverts (`Dst → Src`), and composes (`A → B` with `B → C`).
- **How callers obtain one *without* raw angles or sign traps:**
  1. **Projecting from any `Transform`:** Every rigid `Transform` (`Src → Dst`) already contains a valid `Src → Dst` orientation map (discarding its translation).
  2. **From unclamped joints / ports (`SlideJoint`):** `SlideJoint` already holds `(childSystem, parentSystem, turnDeg)` independent of its slide value, so it can expose its `Child → Parent` orientation map directly without binding a fake parameter.
  3. **Aligning two `Heading`s (instead of passing a signed `Deg`):** When a leaf axiom *must* state how `Src` and `Dst` are oriented, stating *"this `Heading` in `Src` points in the same physical direction as this `Heading` in `Dst`"* checks both `CoordinateSystem`s and computes `dst − src` inside `pose`, eliminating the active-vs.-passive sign trap of `RotateInto(dst, deltaDeg)`.

#### Idea 2: Let domain owners (`parts`, `assembly`) own cross-system transitions and close the untyped side doors
- **Source-bike target transfer (`assembly` + `parts`):**
  - On `Frameset`, moving frame-fixed points (`HB`, or the fork-sag component of `BRP`, or `staticGrip` on the Fenrir) from `StaticWorld` to `DynamicWorld` is simply `Compose(staticFS.FrameToWorld.Inverse(), dynFS.FrameToWorld)` — a genuine rigid `Transform` (`BB = (0, 0)` in both worlds), with zero `NewTransform` or `PitchDeltaDeg` calls.
  - On `Seatpost`, the static-to-dynamic cradle displacement in `SeatpostLocal` is already determined by `RailClamp(Dynamic)` minus `RailClamp(Static)` (asserting `0°` relative cradle rotation), and maps into `DynamicWorld` through `SeatpostLocal → SeatTubeCollar → FrameLocal → DynamicWorld` via orientation composition — eliminating `reconcile.go`'s hardcoded `TranslateLocal(-6, +5)`.
- **Handlebar boundary ([handlebar.go](file:///Users/matt/src/bikegeo/internal/parts/handlebar.go#L24)):**
  Outside `parts` and `frameset.go`, [handlebars.go](file:///Users/matt/src/bikegeo/internal/catalog/handlebars.go#L54) and [seatposts.go](file:///Users/matt/src/bikegeo/internal/catalog/seatposts.go#L103) are the **only two lines in the entire non-test codebase** that reference any `parts.*Local` coordinate system! Every other part constructor (`NewFrame`, `NewSaddle`, `NewStem`, `NewRigidFork`, `NewRigidPost`) encapsulates its `*Local` coordinate system inside `parts`. If `parts.NewHandlebar` accepts the bar's riding-attitude clamp-to-grip `Vector` in `bounds.DynamicWorld` (and maps it into `HandlebarLocal` internally inside `parts`, which owns `HandlebarLocal`'s definition), then `DefaultHandlebar()` only converts `StaticWorld → DynamicWorld` on the Fenrir and never touches `parts.HandlebarLocal` at all.
- **Small `pose` cleanups:**
  - Give non-zero `Vector`s a direct way to read their `Heading` (eliminating `dof.go`'s dummy `Origin`).
  - Reconsider `Pose.TranslateLocal(dx, dy)`: it has only 4 non-test callers in the entire repo (`reconcile.go` where it hid the bug, `frame.go` at `0°` where `NewPoint` is clearer, and two SVG box-corner loops in `web/diagram.go`). Removing or restricting it closes the backdoor where untyped `(dx, dy)` floats stand in for a part-local `Vector`.

#### Idea 3: Your Rust `Safe` / `Unsafe` Boundary — High Leverage *If* Drawn at Cross-System Minting
Your `Unsafe` idea works remarkably well here **provided we put the boundary on *minting cross-system relationships*, not on single-system value construction**:

- **Where `Unsafe` would backfire (too broad):** Putting `Unsafe` on `NewPoint`, `NewVector`, or `NewHeading` would hit ~30 production ingestion sites and hundreds of test fixtures, causing reviewer banner fatigue for ordinary data entry into a single coordinate system.
- **Where `Unsafe` (or capability sealing) shines:** Marking **leaf cross-system constructors** — minting a primitive `Transform` (`NewTransform` / `Pose.Anchor`) or minting a primitive orientation-only map from scratch — touches **only ~12–15 lines in the entire production codebase** (confined to `bounds`, `parts`, and `assembly/frameset.go`).
  - **Code review payoff:** Any `Compose` / `Inverse` / `Apply*` chain outside `parts` and `bounds` is guaranteed safe by construction; any new cross-system axiom outside `parts` immediately stands out in `git diff` and `grep`.
  - **Author nudge:** Starting to write an `Unsafe` transform in `reconcile.go` or a test immediately prompts *"Wait — don't I already have two `Transform`s I can `Compose` and `Inverse` safely?"*
- **Go-encapsulation alternative/complement to `Unsafe` naming:** Notice *why* external packages can currently call `SeatTubeTop.Anchor(parts.SeatpostLocal)` at all: `parts.SeatpostLocal` is exported so callers/tests can inspect `.CoordinateSystem()`, and `pose` treats that read-only ID as sufficient authority to anchor or mint into that system. If `NewCoordinateSystem` additionally returned a small minting/anchoring capability value that `parts` keeps unexported inside `internal/parts`, forging a `Transform` or orientation map *into* or *out of* a `parts.*Local` system from outside `parts` becomes a **compile error**, leaving `Unsafe` (if still desired) only for world-level axioms (`StaticWorld`, `DynamicWorld`, `UnpitchedChart`).

---

### Questions to Discuss Next

1. **Pure orientation map (`SO(2)`):** Does adding an orientation-only `Src → Dst` map (composable, invertible, extractable from `Transform` and `SlideJoint`, with `Vector.RotateInto` removed) match the mental model you want for vector/heading conversions when origins are unknown?
2. **Trust boundary mechanism:** Between (a) loud naming (such as `Unsafe...`) on leaf cross-system map constructors, (b) unexported per-package minting capabilities so external packages *cannot* anchor `parts.*Local` systems at compile time, or (c) both together, where is your appetite on strictness vs. simplicity?
3. **Domain boundaries (`NewHandlebar`, `TranslateLocal`):** Do you like `parts.NewHandlebar` taking a `DynamicWorld` grip vector (so `HandlebarLocal` stays an internal concern of `parts`, and `DefaultHandlebar` only does Fenrir `StaticWorld → DynamicWorld`), and are you open to retiring `Pose.TranslateLocal(dx, dy)` so local 2D vectors can't be unpacked into raw floats on a world `Pose`?