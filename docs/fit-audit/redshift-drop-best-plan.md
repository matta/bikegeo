# Plan: Redshift ShockStop PRO + FAIR Drop Best

Status: **Active, unshelved 2026-12-02.** It was shelved on 2026-11-28 so that errors in an adapter model couldn't enter the fit targets. Those targets are now measured directly with the Drop Best installed, so the adapter can be modeled without affecting them. Comparing its model with them tests the catalog's placement of Matt's real bike. [Fenrir physical check](fenrir-measurements.md)

## Goal

Put Matt's installed post into the catalog so the Fenrir can be built in `/bike` and `/compare` with the parts he rides. Then check that the catalog Fenrir L, with this post at its installed insertion and rail position, predicts the surveyed static BRP.

## Done

- **Catalog entry.** `redshift_shockstop_pro_drop_best`, a `parts.LinkagePost`: 357 mm long, 100–260 mm insertion, 37.1 mm static setback, 45 mm clamp, and the stock post's (−4.3, +5.5) mm sag step. The stock `redshift_shockstop_pro` entry and the default seatpost are unchanged. [Bench dimensions](../../internal/measurements/fenrir.go) · [Catalog entry](../../internal/catalog/seatposts.go)
- **Source record.** The bench readings, derivations, closure checks, and installed reference marks are in the [Drop Best source record](../../internal/catalog/seatpost_redshift_shockstop_pro_drop_best.md). The raw readings are in the [bench log](fenrir-measurements-manual.md).
- **Survey transfer.** The Fenrir reconciliation and the 2026-11-30 session record now name this post. They read only its sag step, the same as the stock post's, so the fit targets didn't change.

## Saddle prediction: done 2026-12-02

The catalog predicts static BRP within about 2 mm of the survey, z under 0.8 in every comparison. `geosolve fenrir` reports it, `saddle_prediction_test.go` in `internal/survey/fenrir` checks it against a hand calculation and the survey, and the results are in the [Fenrir check analysis](fenrir-measurements.md#analysis-after-measuring). The steps below record how it was set up.

1. **Installed insertion.** HM55 puts the top of the seat clamp at the "12" mark, 126 mm above the bottom of the shaft. bikegeo measures insertion from the seat tube's top face, and the clamp's top stands 3.3 mm above it (HM82), so installed insertion is 122.7 mm.
2. **Prediction.** Place the catalog Fenrir L (rear chip) at the survey's fork length with this post, the SQlab 610, that insertion, a −7.5 mm rail offset (HM56), and HM38's 6.5° static rail angle. Read static BRP. Compare it with the survey's static BRP, both from BB and from the solved seat tube top. The second comparison leaves out frame-chart error.
3. **Uncertainty.** The survey's BRP σ, plus the part model's, found by moving each input by its uncertainty: post length ±2.5 mm, setback ±1.75 mm, rail position ±2 mm (BRP's place on the rails and reading the rail mark), insertion ±1 mm, and rail angle ±0.8°.
4. **Where it lives.** Every `geosolve` run reports it after the frame comparisons. Read it from `geosolve fenrir`, whose frame is solved from the readings; `fenrir-catalog` pins the frame to the catalog. The result is recorded in [`fenrir-measurements.md`](fenrir-measurements.md) under the analysis's saddle prediction.

## Next

- **HB.** HB can't be predicted until Phase 5 measures the stem.

When HB is recorded, delete this file. The source record keeps the part's facts.
