# Matt's Rider Fit: Facts and Measurement Provenance

This is the persistent record of Matt's fit history, confirmed directly by Matt on 2026-11-15, with saddle measurements clarified on 2026-11-16. Consult it before asking about his saddle, seatpost, handlebar reference point, fit measurements, or transfer procedure. The facts below are established history; the biomechanical suitability of the resulting position remains open to testing.

## Confirmed Equipment

- **Saddle:** SQlab 610 ERGOLUX® active 2.1, black, 14 cm. Order description: `SQLab 610 ERGOLUX® active 2.1 20NO × 1 900 black / 14cm`.
- **Same physical saddle during fitting:** The fitter moved Matt's saddle from his own bike to the test jig bike. This was not a substitution with a different saddle model.
- **Seatpost on Matt's bike:** Redshift ShockStop PRO Endurance, the suspension version using both coil springs and elastomers. Matt recalls that the current product may be called simply PRO; the spring-and-elastomer configuration is the identifying fact.
- **Setback adapter:** FAIR bicycle Drop Best compatible with the Redshift post. FAIR lists the corresponding [Drop Best UC M6 redshift](https://www.fairbicycle.com/product-page/drop-best-uc-m6-redshift) with 27 mm of nominal forward or rearward offset. This specification does not independently establish the exact change in Matt's BRP coordinates after installation and adjustment.

The confirmed saddle matches bikegeo's reference `sqlab-610-ergolux` / SQlab 610 Ergolux Active 2.1. An earlier conversational description of it as an Ergowave was superseded by the exact order description above.

The owner-measured geometry of that saddle uses a 12.75 mm SitBones elevation above BRP, perpendicular to the rails. [SQlab saddle specification](SQLAB_SADDLE.md)

Redshift’s published offsets at rest and at 25% travel, the linkage’s effect on saddle pitch, and the catalog’s placement assumptions are documented in the [ShockStop PRO source record](../internal/catalog/seatpost_redshift_shockstop_pro.md).

## Confirmed idmatch Measurement and Transfer Procedure

Matt described the procedure as follows:

1. The fitter placed the idmatch saddle measurement device on the saddle mounted on Matt's own bike.
2. **The Redshift seatpost was unsagged (uncompressed) for that measurement.** The source saddle position was not measured with the post compressed under Matt's weight.
3. The fitter removed that same saddle from Matt's bike and installed it on the test jig bike.
4. The fitter used the same idmatch measurement device to place the saddle in the same measured location on the test jig bike.
5. The purpose was to assess Matt with the saddle in the location copied from his own bike. Matt reports the fitter's conclusion as, “yeah, I don't see a major problem with this fit”.

**The transfer reference was the unsagged source-bike saddle position.** Do not describe the source measurement as rider-loaded or assume that the transfer reproduced the saddle's position while the Redshift post was compressed during riding. No measured compression or numerical sag correction has been supplied. Do not invent one or silently alter the fit targets to account for it.

## Report Values and Their Status

Matt confirmed that the fit report's BRP and handlebar X/Y coordinates match the values already recorded in bikegeo:

- **`BRP.x` (horizontal position relative to BB):** −219 mm
- **BRP height (BB-to-BRP distance):** 746 mm
- **BRP coordinates, X forward / Y upward:** Approximately (−219, 713.1) mm
- **Report handlebar coordinates (HandGrip):** Approximately (481, 726) mm

Confirmed by Matt on 2026-11-20: `(481, 726) mm` represents the physical hand grip (`HandGrip`) location rather than the stem clamp. See [DESIGN.md](DESIGN.md) (coordinate and sign conventions, cockpit placement) for the coordinate definitions, and `IdmatchJig` in [`internal/measurements/idmatch.go`](../internal/measurements/idmatch.go) for these report values as a dated session (the default targets now come from the Fenrir workshop session); the transfer procedure above separately establishes the unsagged saddle measurement state.

The report documents the tested setup at `BRP.x = −219 mm`.

### Handlebar reference point

Matt confirmed these facts on 2026-11-28. The question had already come up several times, so don't ask it again.

- **The fitter's definition.** The idmatch fitter told Matt verbally that the report's handlebar position is the center of the grip on a flat bar with 0° sweep. On a straight bar with no sweep, the grip center lies on the bar's centerline in side view, so it matters little where along the grip the point is taken.
- **Matt's convention on his swept bar.** On his Tumbleweed Persuader, the backsweep moves the side-view position as the hand moves along the grip. Matt chose the point 80 mm inward from each cut bar end. This is his convention, not the fitter's. The catalog applies the same 80 mm inset to every handlebar. [Catalog handlebars](../internal/catalog/handlebars.go)
- **What follows.** The report's HandGrip `(481, 726) mm` belongs to the jig's flat bar. A hand position measured 80 mm in on the Persuader belongs to a different bar. A difference between them shows where the hands sit on two bars and isn't evidence of a measurement error by itself.

## Measured Positions on the Fenrir

Matt's saddle and hand positions as ridden on his Otso Fenrir, with the Drop Best installed, from the workshop survey of readings taken 2026-11-29 through 2026-12-01. These are the current fit targets. Coordinates are millimeters from BB, X forward and Y up, and ± is 1σ. The BRP ± includes how repeatably BRP can be located on the saddle. [Fenrir physical check](fit-audit/fenrir-measurements.md) · [Measured session](../internal/measurements/fenrir.go)

- **Static** (no rider, fork and ShockStop at full extension), the state that was measured:
  - BRP: (−221.39 ± 2.96, 725.33 ± 0.76)
  - HandGrip, 80 mm in from each cut bar end of the Persuader: (444.30 ± 1.68, 748.65 ± 1.27)
- **Dynamic** (seated sag), calculated from the static positions:
  - BRP: (−216.29 ± 2.96, 722.44 ± 0.76)
  - HandGrip: (453.75 ± 1.68, 742.96 ± 1.27)
- **BRP locating.** The saddle's sides are soft, so the 70 mm jig may land in a slightly different place each time; Matt estimates 2–3 mm. The survey alone gives (±1.58, ±0.72). The ± above adds, in quadrature, 2.5 mm fore-aft and the 0.25 mm of height that such a slip makes on the saddle's roughly 0.1 surface slope near BRP. Reading Matt's estimate as a 1σ of 2.5 mm is an assumption.
- **How the dynamic positions are derived.** The frame pitches by the change from 16 mm of measured fork sag, and BRP also moves by the catalog ShockStop's 20% sag step. That step is inferred from Redshift's dimension photo and wasn't measured on Matt's post. The ± values don't include its uncertainty. The 20% is Redshift's recommended seated sag. Measuring seated post sag directly is impractical on this setup, so it stays a model assumption and the measurement question is settled.
- **Default targets.** `/compare` and `/bike` use the dynamic positions rounded to 0.1 mm: BRP (−216.3, 722.4) and HandGrip (453.8, 743.0).

## Saddle Measurements and Derived SitBones Coordinates

**SitBones** denotes the physical saddle landmark at the front foot of the raised rear lip, on the middle seating shelf. It is a support reference, not an independently measured location of Matt's pelvis, sit bones or contact-pressure center. **W70** names the saddle-local longitudinal station of the physical BRP landmark; bicycle-relative BRP coordinates describe that landmark after installation. BRP is not a term reserved for bicycle-coordinate values.

The November 28 bench measurements place BRP at `(+20, +37.25) mm` and SitBones at `(−47, +50) mm` in `SaddleLocal`. The origin is the center of the marked rail span. X runs forward along the rails and Y runs perpendicular to the rails toward the saddle surface. The resulting BRP-to-SitBones displacement in that coordinate system is `(−67, +12.75) mm`. [SQlab saddle specification](SQLAB_SADDLE.md)

For a **modeled level-nose installation**, use the rigid transform from `SaddleLocal` to `DynamicWorld` with +5° rail pitch and BRP anchored to the report coordinates `(−219, 713.1) mm`. Transforming the BRP-to-SitBones displacement gives about `(−67.86, +6.86) mm` in `DynamicWorld`. The resulting modeled SitBones is approximately `(−286.9, 720.0) mm`, or **286.9 mm behind BB**.

This example uses the report BRP as a target for a level-nose riding setup. The report records a transfer from the unsagged source bike, and the rail pitch during the transfer is unknown. SitBones is a model-derived support landmark. [Report BRP session](../internal/measurements/idmatch.go)

**Fore-aft saddle moves hold BRP height constant.** Holding the BB-to-SitBones distance instead changes height by about 0.09 mm per mm of fore-aft, under 1 mm across a typical 14–18 mm range, so BRP stands in. Computed with the real code on 2026-12-05.

## Owner-Reported Riding History and Observations

- Matt rode across Washington with the saddle farther forward than its later Drop Best position.
- He installed the Drop Best in the rearward-offset orientation and lowered the saddle to preserve his intended BB-to-sit-bone distance. The exact before/after coordinates have not been supplied.
- Moving the saddle back made him feel **more solidly supported in the saddle, rather than falling forward**.
- That support made reaching farther forward feel more comfortable, prompting a stem change from **80 mm to 110 mm**. The longer-stem setup felt better again.
- **Matt has changed his fit himself since the idmatch session** (confirmed 2026-11-28). The Fenrir's current saddle and hand positions aren't expected to match the report, so comparing them with it is a curiosity, not a correctness check.
- The idmatch session subsequently assessed the copied position described above. Matt has limited ride time on the final setup and wants more scrutiny before basing a roughly $5,500 custom frame on it.
- Matt explicitly considers it possible that a smaller rearward saddle movement would also have worked. His preferred `BRP.x` range remains untested because his current hardware can't reach the positions in question (below).
- **Setback estimate (2026-12-03):** Matt estimates the saddle would feel right about 10 mm behind the rearmost rail position on the ShockStop PRO without the Drop Best. This is an estimate, not a ridden position: neither the post alone nor the post with the Drop Best lets him place the saddle there.
- **Planned test (2026-12-03), parked with the [purchase work](FRAME_DECISION.md#7-pause-investigation-while-settling-fit):** temporarily clamp the saddle rails about 5 mm beyond the saddle's rail marks on the post alone, to ride an intermediate position. It reaches about half of the estimated 10 mm.
