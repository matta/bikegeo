# Redshift ShockStop PRO with FAIR Drop Best

Source record for `redshift_shockstop_pro_drop_best`, gathered 2026-11-24 and 2026-12-02. This is Matt's installed post on his Otso Fenrir: the Redshift ShockStop PRO 27.2 × 350 mm, with the FAIR Drop Best rail-clamp adapter bolted onto the linkage head in place of Redshift's clamp. The shaft, linkage and insertion limits are the stock post's, from the [ShockStop PRO source record](seatpost_redshift_shockstop_pro.md). The length, setback and clamp footprint are bench measurements of the assembled post. The raw readings are in the [bench log](../../docs/fit-audit/fenrir-measurements-manual.md) (2026-11-24 section).

## Bench setup

Matt took the post out of the frame with the saddle still clamped. He laid the shaft level on the workbench, with the saddle's tail touching the bench. In that position the bench-perpendicular direction is the post's rearward direction, perpendicular to the shaft. The readings below were taken with a ruler, its 0 graduation flush with the bench.

## Parameters

Each value is in `SeatpostLocal`: origin at the bottom tip of the shaft, `+X` up the shaft centerline, `+Y` rearward perpendicular to it.

- **Total length: 357 mm, measured.** From the bottom tip of the shaft to the Drop Best rail-clamp center, parallel to the shaft. The mean of three readings: 35.6, 35.7 and 35.8 cm. The clamp center sits well behind the shaft, so holding the ruler parallel to the shaft is harder than the spread suggests. Estimated uncertainty ±2–3 mm.
- **Static setback: 37.1 mm, derived.** The shaft's lower edge sat 128.0 mm above the bench, so its centerline sat 128.0 + 13.6 = 141.6 mm above it (Ø27.2 mm shaft). The clamp's rear and front edges sat 83.0 and 126.0 mm above the bench. Their midpoint, 104.5 mm, gives 141.6 − 104.5 = 37.1 mm. The clamp's rear edge plus half its 43 mm length along rails tilted 8° gives 141.6 − (83.0 + 21.5 × cos 8°) = 37.3 mm, which agrees within 0.2 mm. Estimated uncertainty ±1.5–2 mm.
- **Rail clamp length: 43 mm, measured.** Along the saddle rails, 2026-12-05. The bench edge heights and the rail marks on the bike agree (below).
- **Minimum insertion: 100 mm, catalog.** The stock post's value, set by the 100 mm Cane Creek ST27316 shim. The adapter doesn't change it.
- **Maximum insertion: 260 mm, published.** Redshift's 350 mm dimension drawing gives 260 mm from the bottom of the shaft to the linkage flare. The adapter doesn't change it. The stock catalog entry uses the same figure.
- **Sag step: (−4.3, +5.5) mm, inferred.** The stock post's 20% sag chord: 4.3 mm down the shaft and 5.5 mm rearward. The linkage is a parallelogram, so its head translates without tilting, and every point on it moves by the same displacement. The Drop Best is rigid on the head, so the step applies to its clamp unchanged. The [ShockStop PRO source record](seatpost_redshift_shockstop_pro.md#linkage-geometry-and-the-20-sag-step) gives the derivation and its assumptions.

## Closure checks

The bench readings agree with each other within the ruler's ±1–2 mm.

- **Clamp length against the edge heights.** Rails tilted 8° from the bench perpendicular give a vertical span of 43.0 × cos 8° = 42.6 mm. The edges measured 126.0 − 83.0 = 43.0 mm apart, a 0.4 mm difference. The 8° rail angle is a Klein gauge reading lined up by eye.
- **Setback two ways.** 37.1 and 37.3 mm, as above.
- **Saddle rail span.** With the clamp's rear edge at the −30 mm rail mark, the +30 mm mark should sit 83.0 + 60.0 × cos 8° = 142.4 mm above the bench. It measured 144.0 mm, a 1.6 mm difference.

## Installed on the Fenrir

These describe Matt's installation, not the part. They are inputs to the Fenrir check, not catalog values.

- **Shaft graduations.** The printed marks run from "1", 23.6 cm above the bottom tip of the shaft, down to "12", 12.6 cm above it, in 1 cm steps. Matt confirmed the "12" position and its unit on 2026-12-02.
- **Insertion mark.** The top of the seat clamp is even with the "12" mark (HM55), so 126 mm of shaft sits below the top of the clamp. bikegeo measures insertion from the top of the seat tube. The clamp's top stands 3.3 mm above the tube's top face (HM82): the Cane Creek shim's 2 mm lip and the Paul Components Quick Release seat clamp's 1.3 mm above it. The installed insertion is 126 − 3.3 = 122.7 mm.
- **Rail position.** The clamp's rear edge is even with the −30 mm rail mark, which SQlab gives as the farthest-forward position (HM56). With a 43 mm clamp on a 60 mm marked rail span, that's the model's forward limit, a rail offset of −(60 − 43) / 2 = −8.5 mm. Negative slides the saddle forward. The clamp's front edge then sits at +13 mm, which agrees with HM56 (just past +10 and well short of +20) and with Matt's placing it at +12 or +13.
