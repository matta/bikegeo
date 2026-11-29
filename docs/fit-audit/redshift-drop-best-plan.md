# Modeling Plan: Redshift ShockStop PRO + FAIR Drop Best Seatpost

Status: **Shelved 2026-11-28. Don't implement.** The Fenrir check now measures the saddle position directly with the Drop Best installed, and it tests the seatpost model with the stock Redshift head instead. This file remains as the record of the Drop Best bench measurements. [Fenrir physical check](fenrir-measurements.md)

## 1. Goal

Model Matt's installed **Redshift ShockStop PRO (27.2 × 350 mm) with the FAIR Drop Best** rail-clamp adapter as a `parts.LinkagePost` in `internal/catalog`, backed by physical bench measurements from [`fenrir-measurements-manual.md`](fenrir-measurements-manual.md) and Redshift's published specifications in [`seatpost_redshift_shockstop_pro.md`](../../internal/catalog/seatpost_redshift_shockstop_pro.md).

This model stays distinct from the stock `redshift_shockstop_pro` entry so existing catalog tests, comparisons, and Milestone 6 physical-model baselines remain untouched until explicitly wired in.

---

## 2. Settled Parameters for `parts.LinkagePost`

`parts.NewLinkagePost` (in [`internal/parts/seatpost.go`](../../internal/parts/seatpost.go)) takes six physical parameters in `parts.SeatpostLocal` (origin at the bottom tip of the shaft, `+X` up along the shaft centerline, `+Y` perpendicular rearward):

| Parameter | Value | Evidence | Basis / notes |
| --- | --- | --- | --- |
| `totalLengthMm` | `357.0 mm` (`±2–3 mm`) | **Measured** | Mean of three bench measurements parallel to the shaft from the bottom tip of the Redshift shaft to the Drop Best rail-clamp center (`35.6`, `35.7`, `35.8 cm`), with `±2–3 mm` estimated uncertainty due to the rearward projection. |
| `minInsertionMm` | `100.0 mm` (with shim) / `75.0 mm` (bare) | **Published** | Redshift drawing (`75 mm`) and 100 mm Cane Creek ST27316 shim requirement. Unchanged by Drop Best. |
| `maxInsertionMm` | `260.0 mm` | **Published** | Redshift 350 mm dimension drawing (`E = 260 mm` from shaft bottom to linkage flare). Unchanged by Drop Best. |
| `staticSetbackMm` | `37.1 mm` (`±1.5–2 mm`) | **Derived** | Bench setup: shaft bottom edge at `128.0 mm` → shaft centerline `128.0 + 13.6 = 141.6 mm` above workbench (`Ø27.2 mm` shaft). Midpoint of the two Drop Best clamp-edge heights `(83.0 + 126.0) / 2 = 104.5 mm` gives `141.6 − 104.5 = 37.1 mm` perpendicular rearward. Independently corroborated within `0.8 mm` by rear edge + half of `45 mm` clamp: `141.6 − (83.0 + 22.5 × cos(8°)) = 36.3 mm`. |
| `railClampLengthMm` | `45.0 mm` | **Measured** | Measured with a ruler down the center of the saddle rails. Corroborated by its vertical projection `45.0 × cos(8°) = 44.6 mm` vs. the measured clamp-edge vertical span `126.0 − 83.0 = 43.0 mm` (`1.6 mm` residual). |
| `sagStep` | `(-6.0, +5.0) mm` | **Published / Assumed** | Redshift 20% sag displacement in `parts.SeatpostLocal` (Q159). Because the Drop Best bolts rigidly onto the top of the parallelogram linkage, it translates rigidly with the linkage without rotating. *(Note: current stock catalog entry still uses `(0, 0)` until Milestone 6 switches sagged posts over; choose the matching convention at implementation time.)* |

---

## 3. Independent Bench Closure Checks

All bench measurements close within stated ruler uncertainties (`±1–2 mm`):

1. **Clamp length vs. clamp-edge vertical span:** `45.0 × cos(8°) = 44.6 mm` predicted vs. `126.0 − 83.0 = 43.0 mm` measured (`−1.6 mm` residual).
2. **`staticSetbackMm` two ways:** `37.1 mm` (clamp-edge midpoint) vs. `36.3 mm` (rear edge `83.0 mm` + `22.5 × cos(8°)`) (`0.8 mm` agreement).
3. **Saddle rail span (`60 mm` SQlab 610):** With the saddle installed at its forwardmost stop (`-30 mm` mark flush with the `83.0 mm` rear clamp edge), predicted `+30 mm` rail height is `83.0 + 60.0 × cos(8°) = 142.4 mm` vs. `144.0 mm` measured (`+1.6 mm` residual).

---

## 4. Installed Fenrir Reference (Outside the Part Model)

These values describe Matt's specific installation on the Fenrir for Stage 2 verification, not parameters of `parts.LinkagePost`:

- **Installed `RailOffsetMm`:** At the forwardmost legal stop (`-30 mm` rail mark flush with rear clamp edge), `parts.OpenRailClamp` yields `limit = (60.0 − 45.0) / 2 = 7.5 mm`, so `RailOffsetMm = −7.5 mm` (negative = saddle slid forward).
- **Installed `InsertionMm` (reference-mark conversion):** Redshift's shaft graduations (`"1"` at `23.6 cm` from the shaft bottom down to `"12"` at `12.6 cm` from the shaft bottom — `11` steps of `1 cm`) are reference marks only and are not part of the `bikegeo` seatpost model. For the installed Fenrir check, inserting to the `"12"` mark corresponds to `InsertionMm = 126.0 mm` (`ExposedMm = 357.0 − 126.0 = 231.0 mm`, pending confirmation that `12.6` was `cm` rather than `mm`).

---

## 5. Implementation Steps (Deferred Until Ready)

When ready to implement:

1. **Settle naming & update raw notes:**
   - Record the final bench values (`totalLengthMm = 357 mm`, `railClampLengthMm = 45 mm`, clamp edges `8.3` and `12.6 cm`) in [`fenrir-measurements-manual.md`](fenrir-measurements-manual.md).
   - Agree on the catalog seatpost `ID` and display `Name` (for example, `redshift_shockstop_pro_drop_best`) before writing code.
2. **Add catalog source record:**
   - Document all measured and published inputs, derivations, and uncertainties alongside [`seatpost_redshift_shockstop_pro.md`](../../internal/catalog/seatpost_redshift_shockstop_pro.md) (either a dedicated `internal/catalog/seatpost_redshift_shockstop_pro_drop_best.md` or a clearly labeled section in the existing Redshift source record).
3. **Add `parts.LinkagePost` entry in `internal/catalog/seatposts.go`:**
   - Construct the new seatpost with `mustLinkagePost(357.0, 100.0, 260.0, 37.1, 45.0, sagStep)` without altering `DefaultSeatpostID` or existing `redshift_shockstop_pro` behavior.
   - Update any catalog count/pin tests in `internal/catalog` or `internal/web` if they pin the number of seatposts.
4. **Verify via tests and Stage 2 Fenrir cross-check:**
   - Add unit coverage in `internal/catalog` verifying `InsertionLimits`, `RailClamp(Static)` vs. `RailClamp(Dynamic)`, and SQlab 610 rail compatibility (`45.0 mm <= 60.0 mm`, `±7.5 mm` rail travel).
   - Run `make pre-commit`.
   - Use the modeled post in the Stage 2 Fenrir check ([`fenrir-measurements.md`](fenrir-measurements.md)) to compare `Build.Place(bounds.Static)` at Matt's installed `InsertionMm` (`126 mm`) and `RailOffsetMm` (`−7.5 mm`) against the directly measured `BB → BRP` coordinates.
