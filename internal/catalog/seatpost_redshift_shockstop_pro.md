# Redshift ShockStop PRO Endurance seatpost

Source record for `redshift_shockstop_pro`, gathered 2026-11-23. Matt identified his post as the PRO Endurance with coil springs and elastomers. Redshift now lists that configuration as the ShockStop PRO. The catalog models the 27.2 × 350 mm version. [Rider fit record](../../docs/RIDER_FIT.md) · [Redshift product page](https://redshiftsports.com/products/shockstop-pro-suspension-seatpost)

## Suspension and fit transfer

Published quantities:

- **Total suspension travel:** 35 mm
- **Rearward offset at rest:** 7 mm
- **Rearward offset at 25% travel:** 12 mm
- **Saddle pitch through travel:** Constant with respect to the post’s mounting orientation
- **Spring preload:** Rider-adjustable

The two offsets differ by **5 mm**. The 25% figure identifies the state at which Redshift specifies the second offset. Actual seated sag depends on the rider and post setup. [Archived technical chart](sources/redshift_shockstop_pro_specs.png) · [Redshift linkage description](https://redshiftsports.com/products/shockstop-pro-suspension-seatpost) · [PRO instructions, revision 1](https://cdn.shopify.com/s/files/1/0089/1220/7951/files/Instructions_-_ShockStop_PRO_Seatpost_-_Rev_1.pdf?v=1775156766)

The chart says neither how travel and rearward offset are measured nor what drop goes with 25% travel. The linkage geometry below supplies both: travel measured along the arc, and offsets relative to the ground.

With the same saddle, installed pitch and bicycle attitude, the linkage translates BRP and the modeled SitBones landmark together. A measured BB-relative displacement of either landmark between unloaded and seated states can be applied directly to BRP and reversed for a transfer in the other direction. Matt’s idmatch BRP was taken unloaded. His seated displacement remains unmeasured. [Rider fit record](../../docs/RIDER_FIT.md)

### What the setup manuals establish

- **Endurance, 35 mm, coil springs:** Redshift’s setup guidance: To reproduce a rigid saddle position at the suggested 20% sag, start with the unloaded saddle 6 mm higher and 5 mm forward. The manual illustrates how to identify that sag by looking at the linkage with the rider seated. Evidence for vertical drop: About 6 mm down and 5 mm back at that setup. [Endurance instructions, rev. 6, p. 2](../../docs/sources/redshift_shockstop_endurance_rev6.pdf)
- **PRO Endurance, 35 mm, springs and elastomers:** Redshift’s setup guidance: Redshift explains how to tune preload for rider weight, position and preference. Both editions omit a numerical saddle-height correction. Evidence for vertical drop: Using the Endurance figure for this model requires an assumption about shared linkage motion. [PRO Endurance instructions, rev. 0](https://cdn.shopify.com/s/files/1/0089/1220/7951/files/Instructions_-_ShockStop_PRO_Endurance_Seatpost_-_Rev_0.pdf?v=1712780228) · [PRO instructions, rev. 1](https://cdn.shopify.com/s/files/1/0089/1220/7951/files/Instructions_-_ShockStop_PRO_Seatpost_-_Rev_1.pdf?v=1775156766)

### Linkage geometry and the 20% sag step

Measured 2026-12-01 from Redshift's PRO dimension photo ([archived copy](sources/redshift_shockstop_pro_dimensions.png), 3000 × 2000 px, SHA-256 below). The photo is a side view of the 350 mm post. These are photo measurements, not Redshift specifications.

- **Mechanism.** The four rivets form a parallelogram. The two front rivets are on the post, the two rear rivets are on the saddle head, and two equal links join them. Measured sides are 185 and 188 px for the links and 85 and 82 px for the rivet pairs, so they agree within about 2%. The saddle head therefore translates without tilting, and every point on it, including the rail clamp, follows a circular arc with the link's radius.
- **Pixel readings, full resolution.** Rivet centers, fitted as circles: front upper (456.5, 553.5), front lower (465.5, 638.5), rear upper (600.5, 436.5), rear lower (610.5, 518.0). Each center is good to about ±3 px. The shaft axis, fitted to the shaft's edges between rows 850 and 1450, leans 17.2° from the image vertical.
- **Scale.** The shaft looks wider lower in the photo, so the camera adds some perspective. Near the linkage, the 27.2 mm shaft width and the 350 mm dimension line both give about 4.0 px/mm. A range of 3.8 to 4.2 px/mm covers both.
- **Link.** Center to center, a link is about 47 mm long (44.5 to 49.2 mm across the scale range). At rest, the link from front pivot to rear pivot points 56.6° above the shaft's rearward perpendicular, which is 33.4° back from the shaft axis. That angle comes from pixel directions alone, so the scale doesn't affect it. It's good to about ±2°.
- **Rail clamp.** The clamp center sits about 8 mm behind the shaft axis in the photo, against Redshift's published 7 mm. That's consistent within the reading error.

**Sag at any fraction.** Write positions in `SeatpostLocal`, where `+X` points up the shaft and `+Y` points rearward perpendicular to it. Take link length `L = 47 mm`, rest link angle `a0 = 56.6°` above `+Y`, travel `T = 35 mm` measured along the arc, and sag fraction `s`. Compression swings the link down and back, so the clamp moves by:

`(L × (sin(a0 − s × T / L) − sin a0),  L × (cos(a0 − s × T / L) − cos a0))`

At `s = 0.20` this gives `(−4.28, +5.53) mm`, which the catalog rounds to `(−4.3, +5.5) mm`: 4.3 mm down the shaft and 5.5 mm rearward. The result barely depends on `L`. Across 44.5 to 49.2 mm it varies by about 0.04 mm. A ±2° change in `a0` moves each component by about ±0.2 mm.

**Checking against Redshift's figures.** On a 73° seat tube, the same model gives these displacements relative to the ground:

- At 25% travel, 4.9 mm rearward and 7.2 mm down. Redshift's chart gives the rearward offset as 7 mm at rest and 12 mm at 25%, which is +5 mm.
- At 20% travel, 4.0 mm rearward and 5.7 mm down. The Endurance manual says to start the unloaded saddle 6 mm higher and 5 mm further forward for 20% sag.

Both agree within about 1 mm. The match supports two readings that Redshift doesn't state: that the 35 mm of travel is measured along the arc, and that the published offsets and the manual's corrections are horizontal and vertical relative to the ground. Reading the 35 mm instead as straight drop along the shaft misses both figures by 2 to 3 mm. On that ground-relative reading, the 7 mm rest offset would be about 6.7 mm perpendicular to the shaft. The catalog keeps 7 mm because the 0.3 mm difference is below the photo's resolution.

**Coordinate systems.** The step is fixed to the post in `SeatpostLocal`, so its direction relative to the ground depends on the frame's seat tube angle and dynamic pitch. On a 75° seat tube, before pitch, it's about 4.2 mm rearward and 5.6 mm down. On a 72° seat tube it's about 3.9 mm rearward and 5.8 mm down. Unloading from dynamic to static applies the inverse step, `(+4.3, −5.5) mm`.

**Assumptions.** The step is the arc's chord at nominal 20% sag. A rider's actual seated sag depends on preload and weight and hasn't been measured on Matt's post. The geometry comes from one photo, of the PRO. The Endurance manual's figures serve only as a check. They are corrections relative to the ground, not distances along and across the shaft. [Design ruling Q159](../../docs/DESIGN.md) · [Endurance manual, p. 2](../../docs/sources/redshift_shockstop_endurance_rev6.pdf) · [PRO manual](../../docs/sources/redshift_shockstop_pro_rev1.pdf)

## Dimensions and compatibility

Redshift’s clearance drawing gives the following dimensions along the post for both 27.2 mm versions. Letters refer to the arrows in the drawing. [Archived dimension drawing](sources/redshift_shockstop_pro_dimensions.png)

Each entry gives the 280 mm post first, then the 350 mm post.

- **Stack height (A):** 90 mm / 90 mm
- **Rails to minimum insertion mark (B):** 205 mm / 275 mm
- **Total length (C):** 280 mm / 350 mm
- **Minimum insertion (D):** 75 mm / 75 mm
- **Maximum insertion (E):** 190 mm / 260 mm
- **Mass on dimension drawing:** 445 g / 502 g
- **Mass on technical chart:** 439 g / 547 g

The two manufacturer sources disagree on mass. The technical chart specifies 6061-T6 aluminum, a 110 kg rider limit, compatibility with 7 mm round and 7 × 9 mm oval rails, and ASTM F2043 Class 2 use with drops under 15 cm. The 350 mm version accepts a Di2 battery with the PRO kit. Redshift requires a shim at least 100 mm long when fitting a larger-diameter seat tube. [Archived technical chart](sources/redshift_shockstop_pro_specs.png) · [PRO instructions, p. 1](https://cdn.shopify.com/s/files/1/0089/1220/7951/files/Instructions_-_ShockStop_PRO_Seatpost_-_Rev_1.pdf?v=1775156766)

## Mapping to bikegeo

- The catalog uses a 7 mm static setback, measured perpendicular to the shaft, and a `(−4.3, +5.5) mm` sag step in `SeatpostLocal` that applies in the dynamic state (4.3 mm down the shaft, 5.5 mm rearward). Together they give a 12.5 mm dynamic setback. [Linkage geometry and the 20% sag step](#linkage-geometry-and-the-20-sag-step) gives the derivation. [Catalog entry](seatposts.go) · [Seatpost placement](../assembly/seatpost.go)
- The catalog uses 100 mm minimum insertion for the assembly with the 100 mm Cane Creek ST27316 shim. Its 260 mm maximum insertion is the figure on Redshift’s 350 mm Redshift ShockStop PRO clearance drawing, from the bottom of the shaft to the linkage flare ([dimensions](#dimensions-and-compatibility)). The catalog’s 44 mm clamp length along the rails is measured on Matt’s stock Redshift clamp (HM83, 2026-12-03). [Workshop readings](../../docs/fit-audit/fenrir-measurements-manual.md#phase-4-stock-redshift-head-saddle-centered) [Catalog entry](seatposts.go) · [Design rulings Q75c and Q78](../../docs/DESIGN.md)

## Archived sources

- **[Endurance installation manual, rev. 6](https://cdn.shopify.com/s/files/1/0089/1220/7951/files/Instructions_-_ShockStop_Seatpost_-_Rev_6.pdf?v=1704316459):** local copy [Endurance manual](../../docs/sources/redshift_shockstop_endurance_rev6.pdf), SHA-256 `31afa37ad605431770e89bfd348456b8a847efc09fcb691294530d2fa6477279`
- **[PRO installation manual, rev. 1](https://cdn.shopify.com/s/files/1/0089/1220/7951/files/Instructions_-_ShockStop_PRO_Seatpost_-_Rev_1.pdf?v=1775156766):** local copy [PRO manual](../../docs/sources/redshift_shockstop_pro_rev1.pdf), SHA-256 `540aff2042d59b34849830564535cf1ae548f6dbb1473b7bd4a67132d307eb6c`
- **[PRO technical specifications](https://cdn.shopify.com/s/files/1/0089/1220/7951/files/PRO_Seatpost_Tech_Specs_Chart_-_support_email.png?v=1795119300):** local copy [Technical chart](sources/redshift_shockstop_pro_specs.png), SHA-256 `0f6cc2540a07e9747325d13e0f3ec8fd8011179656900f870b4dddc15f7b7335`
- **[PRO Endurance clearance dimensions](https://cdn.shopify.com/s/files/1/0089/1220/7951/files/ShockStop_PRO_Endurance_Seatpost.png?v=1712852657):** local copy [Dimension drawing](sources/redshift_shockstop_pro_dimensions.png), SHA-256 `4047935d67dc20f48776375a1eda81d9496e21270831a8c85a49c8ff12290f62`
