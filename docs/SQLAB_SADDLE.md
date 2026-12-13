
# SQlab 610 ERGOLUX active 2.1 — Saddle Geometry Specification

## 1. Identification and manufacturer specifications

- **Manufacturer:** SQlab
- **Model:** 610 ERGOLUX active 2.1
- **Color:** Black
- **Effective width:** 140 mm
- **Overall length:** Approximately 280 mm
- **Effective height:** Approximately 55 mm
- **Weight (14 cm model):** Approximately 334 g
- **Rails:** Hollow CrMo steel
- **Base:** Glass-fiber-reinforced polyamide
- **Padding:** Light Foam, 50 SQ-Shore
- **Active mechanism:** Active Sport 2.1
- **Intended use:** Sport trekking / touring
- **Maximum rider weight:** 100 kg

**Source:** SQlab manufacturer specifications.

https://www.sq-lab.com/en/products/610-ergolux-active-2-1-57230-2017

The longitudinal geometry and SitBones elevation below are based primarily on the owner's physical measurements of one 14 cm saddle.

For Matt's confirmed equipment, fit-report measurements, unsagged same-saddle transfer and riding observations, see [RIDER_FIT.md](RIDER_FIT.md).

## 2. Reference points and coordinates

`SaddleLocal` has its origin at R0, the midpoint of the marked straight rail span. Positive X runs along the rails toward the nose. Positive Y runs perpendicular to the rails toward the saddle surface. Longitudinal distances are projections along the rails. TIP and TAIL mark the extreme front and rear of the saddle. Their X stations are known.

W70 is the longitudinal station where the saddle reaches 70 mm external width. BRP is the physical centerline landmark on the upper surface at that station. SitBones is the front foot of the raised rear lip on the middle seating shelf. It is a physical support reference. R+30 and R−30 are the centers of the rail graduations. [idmatch saddle adjustment](https://www.idmatch.cc/saddle-adjustment-brp/)

## 3. Owner measurements and model dimensions

Matt measured his actual 14 cm saddle with its straight 7 mm round rails flat on the bench. Subtracting the 3.5 mm rail radius converts a bench height to the perpendicular height above the rail centerline. [Raw measurements, 2026-11-28](fit-audit/fenrir-measurements-manual.md)

- **TIP to TAIL:** 275 mm. Measured on this saddle.
- **R+30 to R−30:** 60 mm. Marked straight span.
- **R−30 to TAIL:** 97 mm. Measured parallel to the rails.
- **TAIL to SitBones:** 80 mm. Reconciled owner measurement.
- **R0 to W70:** +20 ±2 mm. Observed at the +20 rail graduation.
- **Bench to BRP:** 40.5–41.0 mm. Measured perpendicular to the bench.
- **Bench to SitBones:** 53–54 mm. Measured perpendicular to the bench.

The saddle model uses the midpoint of 37.0–37.5 mm for BRP height and of 49.5–50.5 mm for SitBones height. This gives 12.75 mm elevation of SitBones above BRP along local +Y, within the measured difference of 12.0–13.5 mm. The earlier external estimate of W70 at +23 mm is within 3 mm of the new observation. The catalog uses the direct +20 mm measurement. [Catalog saddle](../internal/catalog/saddle.go)

- **TIP:** X from R0 +148 mm, X from TIP 0 mm, height above rail centerline Unmeasured
- **R+30:** X from R0 +30 mm, X from TIP −118 mm, height above rail centerline 0 mm
- **W70 / BRP:** X from R0 +20 mm, X from TIP −128 mm, height above rail centerline 37.25 mm
- **R0:** X from R0 0 mm, X from TIP −148 mm, height above rail centerline 0 mm
- **R−30:** X from R0 −30 mm, X from TIP −178 mm, height above rail centerline 0 mm
- **SitBones:** X from R0 −47 mm, X from TIP −195 mm, height above rail centerline 50 mm
- **TAIL:** X from R0 −127 mm, X from TIP −275 mm, height above rail centerline Unmeasured

TAIL is 97 mm behind R−30, giving `−30 − 97 = −127 mm`. TIP is 275 mm forward of TAIL, giving `−127 + 275 = +148 mm`. SitBones is 80 mm forward of TAIL, giving `−127 + 80 = −47 mm`. The local BRP-to-SitBones displacement is `(−67, +12.75) mm`.

### Longitudinal translations

Each value is the destination X minus the source X, in millimeters. Positive displacement points toward the nose.

- **From TIP:** to TIP 0, to R+30 −118, to W70 −128, to R0 −148, to R−30 −178, to SitBones −195, to TAIL −275
- **From R+30:** to TIP +118, to R+30 0, to W70 −10, to R0 −30, to R−30 −60, to SitBones −77, to TAIL −157
- **From W70:** to TIP +128, to R+30 +10, to W70 0, to R0 −20, to R−30 −50, to SitBones −67, to TAIL −147
- **From R0:** to TIP +148, to R+30 +30, to W70 +20, to R0 0, to R−30 −30, to SitBones −47, to TAIL −127
- **From R−30:** to TIP +178, to R+30 +60, to W70 +50, to R0 +30, to R−30 0, to SitBones −17, to TAIL −97
- **From SitBones:** to TIP +195, to R+30 +77, to W70 +67, to R0 +47, to R−30 +17, to SitBones 0, to TAIL −80
- **From TAIL:** to TIP +275, to R+30 +157, to W70 +147, to R0 +127, to R−30 +97, to SitBones +80, to TAIL 0

For a clamp centered at a given station along the rail, subtract that station's X from each landmark's X to get the longitudinal offset from the clamp. Positive `rail_offset` slides the saddle forward (`+X`, toward the nose, moving BRP forward relative to the clamp and putting the clamp behind R0) and negative slides it rearward (`-X`). The usable offsets depend on the clamp footprint and the 60 mm marked span.

## 4. Level installation and fit provenance

Matt reported that when the flat top of the nose is horizontal, the straight rails rise approximately 5° toward the nose. Automatic fitting uses +5° counterclockwise from horizontal in `DynamicWorld`, then locks the clamp relative to the seatpost. The build carries that angle as the frame pitches during unloading.

The measured idmatch BRP came from transferring this same saddle from the bike with its Redshift post unsagged. The installed rail pitch during that transfer is unknown. The separate Fenrir bench reading of approximately 82° references the shaft and the forward rails. [Rider fit provenance](RIDER_FIT.md) · [Fenrir bench notes](fit-audit/fenrir-measurements-manual.md)
