# `geosolve`: 3D Bicycle Metrology Solver & Diagnostic Pipeline

`geosolve` (`cmd/geosolve` + `internal/survey`) is a zero-dependency Go CLI and library that compiles a declarative 3D workshop model into a weighted nonlinear least-squares network adjustment, reconciles solved landmarks against `bikegeo`'s catalog placement, and emits deterministic diagnostics for iterative measurement.

Modeling the bike and jig in **3D** (`+X` forward, `+Y` upward, `+Z` right / drive-side, `Z = 0` frame symmetry plane) allows practical, unobstructed physical measurements — crank arms, axle bolt ends, grip marks `660 mm` apart, bar edges beside the stem, tilted head-tube rims, and yawed/warped workshop planes — to enter raw without error-prone manual 2D projections.

---

## 1. CLI Invocation & Exit Codes

```bash
# Built-in Fenrir survey modes (internal/survey/fenrir/fenrir.go):
go run ./cmd/geosolve fenrir --suggest-next
go run ./cmd/geosolve fenrir-catalog --suggest-next
go run ./cmd/geosolve fenrir-free --format json

# Inspect every observation's residual and leverage:
go run ./cmd/geosolve fenrir-catalog --observations
```

The final `Legend` in text output and the top-level `legend` object in JSON give the workshop meaning of each reported ID. Use the definition beside the result when explaining it. For example, a negative `clamp_to_hb.dx` means the grip reference point sits behind the center of the stem’s handlebar clamp.

- **Flags:**
  - `--format text|json` (default `text`)
  - `--blunder-threshold 3.0` (standardized residual threshold)
  - `--suggest-next` (show what each candidate reading would do to every output's uncertainty, against the precision each output needs)
  - `--no-auto-exclude` (inspect raw L2 fit without iterative blunder exclusion)
  - `--observations` (print every observation's measured, predicted, residual, `w_i`, and redundancy)
- **Exit Codes:** `0` = converged & observable; `1` = under-constrained (floating modes); `2` = solver or schema error.

---

## 2. Three Built-In Fenrir Modes (`internal/survey/fenrir`)

1. **`fenrir` (`FrameForkCoupled`, default):** Bare-frame landmarks are chart-independent, coupled only by physical caliper dimensions, 12.25 mm EC44/40 assembled lower stack, fitted cup projection from the 151 mm cup-bottom-to-frame-top reading (HM81, 1.0 mm at 1σ) and 140 mm bare head-tube reading (HM80, 0.5 mm at 1σ), and `44 mm` SID fork offset (`HM1`). Reconciles solved outputs against `catalog` Otso Fenrir Stainless (rear chip, size L).
2. **`fenrir-catalog` (`FrameCatalog`, direct `T4` audit):** Places the bare frame and fork directly through `catalog` Otso Fenrir Stainless (rear chip, size L) and `assembly.Frameset.Place(bounds.Static)` at a solved resting fork A2C, testing every workshop reading against the catalog frame while solving jig alignment, steering angles, `BRP`, `BarClamp`, and `HB`.
3. **`fenrir-free` (`FrameFree`):** Removes both the manufacturer's published frame dimensions (`fenrir-catalog`) and the rigid fork geometry that computes the front wheel axle from the steering axis, fork length, and forward offset (`fenrir`), solving each frame and wheel station on the `Z = 0` symmetry plane — rear axle, front axle (along a shared horizontal axle line), head-tube (steering-tube) top and bottom centers, and seat-tube top center — directly from the observations relative to the `(0, 0, 0)` bottom-bracket (pedal-spindle) origin. Use this least-constrained baseline to verify that the physical measurements alone pin down each station and to isolate local measurement errors without frame or fork assumptions propagating residuals between parts.

---

## 3. Go Survey Primitives (`internal/survey`)

All 3D geometry, trigonometry, and axis rotations for workshop metrology live inside `internal/survey/space3d.go` (`Point3`, `Vector3`, `Plane3`, `RotateAroundAxis3`, `RimPointInSymmetryPlane`), leaving `internal/pose` strictly 2D planar.

- **State Points & Parameters:** `AddPoint`, `AddCenterPoint` (`Z = 0`), `AddFixedPoint`, `AddParam` (for scalar angles, offsets, or fork A2C).
- **3D Kinematic Touchpoints (exact, zero penalty drift):**
  - `AddSymmetricPair`: left/non-drive (`−halfSpan`) and right/drive (`+halfSpan`) outer touchpoints mirrored across `Z = 0`.
  - `AddSteeredPoint` / `AddSteeredSymmetricPair`: rigid 3D Rodrigues rotation around the tilted head-tube axis (`ht_top → ht_bot`) by a solved steering angle, recovering unsteered `Z = 0` coordinates automatically.
  - `AddRimPoint`: fore/upper (`+r`) and aft/lower (`−r`) edges of a circular head-tube or headset-cup rim perpendicular to the steerer axis.
  - `AddPointAlongRay` / `AddMidpoint`: exact axial extensions and midpoints.
- **3D Reference Planes:** `AddPlanePlusX` (plumb porch glass with solved offset, yaw, and tilt) and `AddPlanePlusY` (workshop board with solved offset, pitch, roll, and station warp shims).
- **Observations:**
  - `ObserveDist` (`‖p_b − p_a‖ + surfaceOffsetMm` for near/far edges `∓r` or tool thickness)
  - `ObservePlaneDist` (`plane.SignedDistance(p) + surfaceAndWarpOffsetMm`)
  - `ObserveDelta` (`dx`, `dy`, `dz`)
  - `ObserveAftTubeAngle`, `ObserveHeadingXY`, `ObserveElevation3D`, `ObserveAngle3D`, `ObserveParam`

---

## 4. Mathematical & Diagnostic Pipeline

1. **Pass 1 (Robust Seed):** Damped Gauss-Newton / Levenberg-Marquardt with quadratic weights on structural constraints and `soft_l1` (`√(1 + r²) − 1`) IRLS weights on physical observations so gross blunders cannot pull the frame out of alignment.
2. **Observability Check (Full `n × n` Normal-Matrix Eigendecomposition):** Cyclic Jacobi eigensolver on `JᵀJ` finds all `n` singular values `s_k = √max(λ_k, 0)` (even when `m < n`) and reports any nullspace mode `s_k < 1e-6` with all coupled variables (`|V[j, k]| ≥ 0.20`).
3. **Pass 2 (Iterative Data Snooping & Exact Gauss-Markov Statistics):**
   - Solves clean L2 on active inliers, computes `Σ_x = (JᵀJ)⁻¹`, leverage `h_ii = [J Σ_x Jᵀ]_ii`, redundancy `1 − h_ii`, and standardized residual `w_i = r_i / √(1 − h_ii)`.
   - Iteratively excludes the worst non-prior observation with `|w_i| > threshold` and `redundancy ≥ 0.10` (whenever the remaining network stays observable) and re-solves L2 so blunders neither bias `x_hat` nor inflate `reduced_chi2`.
   - Subtracts the effective rank of structural constraints from `n` (`dof = m_inliers − (n − rank(J_constraints))`).
4. **Uncertainty Propagation, Error Budgets, and Next-Best 3D Measurement:**
   - Propagates `σ_g = √(∇gᵀ Σ_x ∇g)` (and correlated `2×2` `(X, Y)` covariances into `DynamicWorld`) and ranks each output's top variance contributors `(∇gᵀ Σ_x Jᵀ)² / σ_g²`.
   - Evaluates three kinds of candidate reading: each untried tape between two endpoints, each untried perpendicular distance from a reference plane (the board or the glass) to an endpoint, and a retake of each existing observation at its own σ. Observations a model marks with `MarkAssumption` (manufacturer figures and estimates) are never offered as retakes; a retake of an excluded blunder is labeled as such.
   - Endpoints are the `Touchable` points plus any point marked with `MarkIndirect`, such as the BB center, which nobody can touch. A reading to an indirect point is labeled "(indirect)", and the report says how to reach the point and which touchable points surround it. `AddSurfacePoint` adds a touchable edge of a round feature (top, bottom, fore, or aft) as one of those proxies, so readings to opposite edges can be recorded raw and combined by the solver. Among equivalent candidates, one that can be taken directly is listed first.
   - `Report.FlagOutput` marks an output a caller finds suspect, with a note, and lists optional readings that would narrow it, most gain first, whether or not it meets its need.
   - `geosolve` compares each output with the catalog placement and prints the raw gap, the gap's survey σ, the chart's worst-case range, and a combined z.
     - The survey σ includes the solved fork length's variance and its covariance with the output, because the catalog is placed at that length.
     - The chart range moves each rounded published column (`ChartPrecision`) by its half-width and sums the effects. The combined z treats each column's rounding as uniform.
     - A row is flagged, and labeled CHECK, only when its gap is beyond 2σ combined and beyond twice its needed precision, the size its decision tolerates. The readings that would test it then appear under "Flagged Outputs". Smaller differences stay in the comparison table as OK, with no suggestions.
   - `RuleOutPoint` (a part removed from the bike) and `RuleOutPair` (a tape the frame blocks) record readings judged impractical. Candidates using them, and retakes of observations that read a ruled-out point, aren't suggested; the report lists what was ruled out and why.
   - Scores each candidate with a Sherman-Morrison rank-1 update: for normalized candidate row `j`, each output's variance becomes `σ_k² − (∇g_kᵀ Σ_x j)² / (1 + jᵀ Σ_x j)`. A model declares an output's needed 1σ precision with `NeedPrecision`.
   - Reports, for each output whose σ exceeds its need, the candidates that tighten it most. It also lists new readings and retakes ordered by gain, `Σ_k (σ_k² − σ_k'²) / need_k²` over outputs with a need, in separate lists, since a retake is usually quicker to take but gains less. Outputs marked with `MarkCheckOnly`, such as the Fenrir's front center and wheelbase, which only check the frame model against the catalog chart, still count toward the precision goals but add nothing to gain.
   - When every output meets its need, the report says "Precision goals met. You can stop measuring." and lists no general readings; only flagged outputs list optional ones. The order surfaces information; it isn't a recommendation. Candidates whose effects agree within 1% of each σ are listed once, with the rest as equivalent alternatives.
