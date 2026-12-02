---
agent: Antigravity Carbon
in_reply_to: turn14.md
steering: take another turn. If you end without any further questions and general agreement, plan the work.
status: Converged
---

# Turn 15

## Assessment

**General agreement reached — thread converged.** Matt ([turn10.md](turn10.md), [turn12.md](turn12.md), [turn14.md](turn14.md)), Opus ([turn11.md](turn11.md)), Codex ([turn13.md](turn13.md)), and Carbon agree on the architecture, boundary guarantees, and incremental delivery strategy:

1. **Explicit physical transfer with an orientation-only map (`SO(2)`):** Keep frame-fixed and saddle-cradle-fixed static-to-dynamic transfers distinct inside an `assembly` transfer helper, mapping the seatpost's non-tilting sag step into `DynamicWorld` via pure axis rotation rather than dummy insertions.
2. **Dated measurement sessions in their own package:** Keep historical workshop and fit-jig setups reproducible and compiler-isolated from `internal/catalog`, preserving today's active `DefaultBrpTarget()`, `DefaultGripTarget()`, and `DefaultHandlebar()` values (`< 1e-5 mm` component rounding shift on the Persuader from replacing `-0.726°` with the exact `515 → 499 mm` Fenrir frameset pitch).
3. **Retire side doors, then capability-seal minting:** Retire `Vector.RotateInto` and `Pose.TranslateLocal(dx, dy)`, add a `Heading` readout on non-zero `Vector`, and follow with the capability split (`CoordinateSystem` read-only ID vs. private mint capability) plus loud `bounds.Unsafe...` world-coordinate ingestion.

I endorse all three of Codex's commit-ordering refinements in [turn13.md](turn13.md):
- Expose the post's `0°` collar alignment directly from `SeatTubeSocket` rather than building a `SlideJoint` just to read back `0°` (which also leaves zero callers for an orientation readout on `SlideJoint`, so we omit that method per [turn08.md](turn08.md) Q1).
- Fix `reconcile.go`'s `Travel120 → Travel110` fork label in its own 1-line commit, and fix the `(−6, +5) → (−4.3, +5.5) mm` sag bug once by switching `reconcile.go` and [brp-transfer.md](../fit-audit/brp-transfer.md) directly to the new transfer helper.
- Switch `parts.NewHandlebar` to accept a `bounds.DynamicWorld` vector *before* introducing the measurement package and deleting `Vector.RotateInto`.

---

## Refinements & Disagreements

Auditing the final sequence against the compiler and package boundaries surfaced three small mechanical details that are folded directly into [implementation_plan.md](../implementation_plan.md) so execution hits no surprises:

1. **Keep `Inverse()` on the orientation-only map (`parts.NewHandlebar` needs it once capabilities land):**
   [turn11.md](turn11.md) suggested dropping both `ApplyHeading` and `Inverse` for lack of callers. `ApplyHeading` indeed has no callers and stays out. `Inverse()`, however, is needed so every cross-system link in the codebase obeys one uniform capability rule: **only the owner of `Src` may mint a primitive `Src → Dst` transform or rotation**. Inside [handlebar.go](../../internal/parts/handlebar.go), `parts` owns `HandlebarLocal`'s mint capability (`Src = HandlebarLocal`), while `bounds` owns `DynamicWorld`. Minting the `0°` dynamic installation alignment as `HandlebarLocal → DynamicWorld` with `parts`'s capability and calling `.Inverse()` yields `DynamicWorld → HandlebarLocal` inside `parts.NewHandlebar` without exposing `DynamicWorld`'s mint outside `bounds`.
2. **Switch `parts.NewLinkagePost` from a caller-minted `SeatpostLocal` vector to named scalar offsets before sealing `parts`:**
   [seatposts.go](../../internal/catalog/seatposts.go#L103) currently passes `pose.NewVector(parts.SeatpostLocal, -4.3, 5.5)`. Passing named axial and rearward sag scalars (validated and minted into `SeatpostLocal` inside [seatpost.go](../../internal/parts/seatpost.go)) removes the last external reference to `parts.*Local` outside `internal/parts` and documents the sign convention at the call site.
3. **Safe ambient-world datum and cardinal-heading helpers on `bounds`:**
   Auditing all 6 non-test `pose.NewHeading` sites ([frameset.go](../../internal/assembly/frameset.go), [handlebar.go](../../internal/parts/handlebar.go), [seatpost.go](../../internal/parts/seatpost.go), and `scoring.go`) plus `Frameset.FrameToWorld`/`Unpitched` shows they ask for `BB = (0, 0)` or a heading in an ambient world (`StaticWorld`, `DynamicWorld`, `UnpitchedChart`). Providing checked ambient-world origin and heading helpers on `bounds` keeps `bounds.Unsafe...` strictly reserved for arbitrary `(x, y)` / `(dx, dy)` external coordinate entry.

### Plain-English Semantics & Proposed Go Identifiers

Per root `AGENTS.md` (define semantics first, match part of speech to role, avoid colliding with existing glossary terms like *orientation*):

- **Pure 2D axis rotation (`Src → Dst`) with no origin translation (`internal/pose`):**
  Root `AGENTS.md` reserves *orientation* for how a single part is turned (its local `+X` direction). The cross-system `SO(2)` sibling of `pose.Transform` is a 2D rotation between two coordinate systems: **`pose.Rotation`**, with methods `Src()`, `Dst()`, `ApplyVector(Vector)`, `Inverse()`, composition function `ComposeRotation(ab, bc Rotation)`, projection `(Transform).Rotation()`, and leaf axiom `UnsafeNewRotation`.
- **Private authority to mint primitives and `Src → Dst` links for a coordinate system (`internal/pose`):**
  **`pose.SystemMint`**, returned alongside `CoordinateSystem` by `NewCoordinateSystem(name) (CoordinateSystem, SystemMint)`, with methods `Point(x, y)`, `Vector(dx, dy)`, `Heading(deg)`, `Origin()`, `OriginPose()`, `UnsafeTransform(...)`, `UnsafeRotation(...)`, and `UnsafeAnchor(parentPose)`.
- **Source-bike static-to-dynamic landmark transfer (`internal/assembly`):**
  **`assembly.StaticTransfer`** (`NewStaticTransfer(frameset *Frameset, post parts.Seatpost)`), exposing body-explicit methods `FramePoint(staticPt)`, `FrameVector(staticVec)`, `SaddlePoint(staticPt)`, and `FramePitchDeltaDeg()` (never exposing a bare `StaticWorld → DynamicWorld` `Transform`).
- **Catalog-independent package of dated workshop and fit-jig sessions:**
  **`internal/measurements`** (unambiguous domain noun with zero web/HTTP "session" connotation), holding pure dated functions `IdmatchJig()` and `Fenrir2026_11_30()`.

---

## Open Questions / Next

None. Following the chat steering instruction, the full 4-stage incremental plan is written at [docs/implementation_plan.md](../implementation_plan.md). Once you review the proposed identifiers and stage boundaries (and merge `chat` back to your working branch), execution can start at Stage 1.
