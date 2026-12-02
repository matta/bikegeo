
# SQlab 610 ERGOLUX active 2.1 — Saddle Geometry Specification

## 1. Identification and manufacturer specifications

| Property | Value |
|---|---|
| Manufacturer | SQlab |
| Model | 610 ERGOLUX active 2.1 |
| Color | Black |
| Effective width | 140 mm |
| Overall length | Approximately 280 mm |
| Effective height | Approximately 55 mm |
| Weight (14 cm model) | Approximately 334 g |
| Rails | Hollow CrMo steel |
| Base | Glass-fiber-reinforced polyamide |
| Padding | Light Foam, 50 SQ-Shore |
| Active mechanism | Active Sport 2.1 |
| Intended use | Sport trekking / touring |
| Maximum rider weight | 100 kg |

**Source:** SQlab manufacturer specifications.

https://www.sq-lab.com/en/products/610-ergolux-active-2-1-57230-2017

The longitudinal geometry and SitBones elevation below are based primarily on the owner's physical measurements of one 14 cm saddle.

For Matt's confirmed equipment, fit-report measurements, unsagged same-saddle transfer and riding observations, see [RIDER_FIT.md](RIDER_FIT.md).

## 2. Reference points and coordinates

`SaddleLocal` has its origin at R0, the midpoint of the marked straight rail span. Positive X runs along the rails toward the nose. Positive Y runs perpendicular to the rails toward the saddle surface. Longitudinal distances are projections along the rails. TIP and TAIL mark the extreme front and rear of the saddle. Their X stations are known.

W70 is the longitudinal station where the saddle reaches 70 mm external width. BRP is the physical centerline landmark on the upper surface at that station. SitBones is the front foot of the raised rear lip on the middle seating shelf. It is a physical support reference. R+30 and R−30 are the centers of the rail graduations. [idmatch saddle adjustment](https://www.idmatch.cc/saddle-adjustment-brp/)

## 3. Owner measurements and model dimensions

Matt measured his actual 14 cm saddle with its straight 7 mm round rails flat on the bench. Subtracting the 3.5 mm rail radius converts a bench height to the perpendicular height above the rail centerline. [Raw measurements, 2026-11-28](fit-audit/fenrir-measurements-manual.md)

| Quantity | Value | Evidence |
|---|---:|---|
| TIP to TAIL | 275 mm | Measured on this saddle |
| R+30 to R−30 | 60 mm | Marked straight span |
| R−30 to TAIL | 97 mm | Measured parallel to the rails |
| TAIL to SitBones | 80 mm | Reconciled owner measurement |
| R0 to W70 | +20 ±2 mm | Observed at the +20 rail graduation |
| Bench to BRP | 40.5–41.0 mm | Measured perpendicular to the bench |
| Bench to SitBones | 53–54 mm | Measured perpendicular to the bench |

The saddle model uses the midpoint of 37.0–37.5 mm for BRP height and of 49.5–50.5 mm for SitBones height. This gives 12.75 mm elevation of SitBones above BRP along local +Y, within the measured difference of 12.0–13.5 mm. The earlier external estimate of W70 at +23 mm is within 3 mm of the new observation. The catalog uses the direct +20 mm measurement. [Catalog saddle](../internal/catalog/saddle.go)

| Reference | X from R0 | X from TIP | Height above rail centerline |
|---|---:|---:|---:|
| TIP | +148 mm | 0 mm | Unmeasured |
| R+30 | +30 mm | −118 mm | 0 mm |
| W70 / BRP | +20 mm | −128 mm | 37.25 mm |
| R0 | 0 mm | −148 mm | 0 mm |
| R−30 | −30 mm | −178 mm | 0 mm |
| SitBones | −47 mm | −195 mm | 50 mm |
| TAIL | −127 mm | −275 mm | Unmeasured |

TAIL is 97 mm behind R−30, giving `−30 − 97 = −127 mm`. TIP is 275 mm forward of TAIL, giving `−127 + 275 = +148 mm`. SitBones is 80 mm forward of TAIL, giving `−127 + 80 = −47 mm`. The local BRP-to-SitBones displacement is `(−67, +12.75) mm`.

### Longitudinal translations

Each cell is the destination X minus the source X, in millimeters. Positive displacement points toward the nose.

| From / to | TIP | R+30 | W70 | R0 | R−30 | SitBones | TAIL |
|---|---:|---:|---:|---:|---:|---:|---:|
| TIP | 0 | −118 | −128 | −148 | −178 | −195 | −275 |
| R+30 | +118 | 0 | −10 | −30 | −60 | −77 | −157 |
| W70 | +128 | +10 | 0 | −20 | −50 | −67 | −147 |
| R0 | +148 | +30 | +20 | 0 | −30 | −47 | −127 |
| R−30 | +178 | +60 | +50 | +30 | 0 | −17 | −97 |
| SitBones | +195 | +77 | +67 | +47 | +17 | 0 | −80 |
| TAIL | +275 | +157 | +147 | +127 | +97 | +80 | 0 |

For a clamp centered at a given station along the rail, subtract that station's X from each landmark's X to get the longitudinal offset from the clamp. Positive `RailOffsetMm` puts the clamp ahead of R0 and moves the saddle body rearward on the bike. The usable offsets depend on the clamp footprint and the 60 mm marked span.

## 4. Level installation and fit provenance

Matt reported that when the flat top of the nose is horizontal, the straight rails rise approximately 5° toward the nose. Automatic fitting uses +5° counterclockwise from horizontal in `DynamicWorld`, then locks the clamp relative to the seatpost. The build carries that angle as the frame pitches during unloading.

The measured idmatch BRP came from transferring this same saddle from the bike with its Redshift post unsagged. The installed rail pitch during that transfer is unknown. The separate Fenrir bench reading of approximately 82° references the shaft and the forward rails. [Rider fit provenance](RIDER_FIT.md) · [Fenrir bench notes](fit-audit/fenrir-measurements-manual.md)
