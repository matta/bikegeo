# Rigid fork classes and provenance

Source record for the dimensions and classes of the commercial rigid forks in
[forks.go](forks.go). A rigid fork's axle-to-crown length is quoted
"suspension-corrected" when the manufacturer sizes it to replace a suspension
fork of a given travel. The class groups forks of one effective length so a
frame that lists one fork also accepts the others of its class.

## Fork dimensions

For adjustable dropouts, each entry gives the length and offset at one axle position.

- **`sunliner_440`:** 440 mm axle to crown, 55 mm fork offset. The project's Sunliner notes record both values for the steel unicrown fork. The original manufacturer drawing remains unverified. [Legacy frame notes](legacy_frame_notes.md)
- **`surly_ecr_468`:** 468 mm axle to crown, 43 mm fork offset. 29+ ECR. [Surly ECR specifications](https://surlybikes.com/products/ecr)
- **`firestarter_deluxe_483`:** 483 mm axle to crown, 51 mm fork offset. Salsa gives this pair for the Cutthroat Carbon Deluxe on the 2026 Fargo. Its 2024 Fargo sheet lists the Firestarter Deluxe at 480 mm with 51 mm offset. [2026 Fargo](https://www.salsacycles.com/products/2026-fargo-steel-frameset) · [2024 Fargo](https://www.salsacycles.com/products/2024-fargo-steel-frameset)
- **`surly_krampus_483`:** 483 mm axle to crown, 47 mm fork offset. [Surly Krampus geometry chart, fork length and rake](https://surlybikes.com/products/krampus_2016)
- **`sklar_steel_485`:** 485 mm axle to crown, 52 mm fork offset. [Sklar PBJ steel fork specifications](https://sklarbikes.com/products/pbj-fork-steel-suspension-corrected-29er-fork)
- **`enve_mountain_boost`:** 490 mm axle to crown, 44 mm fork offset. [ENVE Mountain Fork specifications, archived May 2022](https://web.archive.org/web/20220526235331/https://www.enve.com/product/mountain-fork/)
- **`enve_mountain_boost`:** 492 mm axle to crown, 52 mm fork offset. Same ENVE specification, second axle position.
- **`lithic_carbon_mountain`:** 495 mm axle to crown, 44 mm fork offset. [Lithic Mountain Fork dimension drawing](https://cdn.shopify.com/s/files/1/1225/6884/files/Lithic-MTN-FORK_Dimensions_08b7b414-b334-4ef3-9e7d-e76e2634810e.jpg?v=1738005543)
- **`lithic_carbon_mountain`:** 498 mm axle to crown, 51.5 mm fork offset. Same Lithic drawing, second axle position.

## Classes and stand-ins

A listed rigid fork unlocks only its own class. A listed suspension fork
unlocks its own travel and the rigid classes that stand in for it; the
stand-in is one way. A frame may also declare a class in `RigidClasses`. Every
variant must then fit the frame's `ForkLimits`.

- **`440`:** `sunliner_440`. Stands in for none.
- **`470`:** `surly_ecr_468`. Stands in for none.
- **`485`:** `firestarter_deluxe_483`, `surly_krampus_483`, `sklar_steel_485`. Stands in for 100 mm.
- **`495`:** `enve_mountain_boost`, `lithic_carbon_mountain`. Stands in for 120 mm.

130 mm suspension forks unlock no rigid class.

## Maker's frames only

Matt's rulings, 2026-12-04: a frame maker's own rigid fork is offered only on that maker's frames, whatever rigid class a frame's listed forks unlock. `Fork.FrameMaker` records the maker and `Frame.CompatibleForks` compares it with `Frame.Manufacturer`. A fork with no frame maker still crosses frames by class.

- **`surly_krampus_483`:** Surly frames only. Matt's reason beyond the maker's-frames rule is not recorded.
- **`sklar_steel_485`:** Sklar frames only. Matt's reason beyond the maker's-frames rule is not recorded.
- **`firestarter_deluxe_483`:** Salsa frames only (the Cutthroat and the Fargo). Matt's reason: he would never buy one that didn't come with a frame. The ENVE Mountain Boost covers other frames.

Not ruled on: the Sunliner and ECR forks. Their classes are unlocked by no other frame, so they already reach only their own frames.

## Forks

- **`sunliner_440`:** class `440`, straight steerer. Not suspension-corrected.
- **`surly_ecr_468`:** class `470`, straight, EC34 steerer. 80 mm-corrected.
- **`firestarter_deluxe_483`:** class `485`, tapered steerer. 100 mm-corrected.
- **`surly_krampus_483`:** class `485`, straight steerer. 100 mm class, on a frame that accepts up to 120 mm and 550 mm.
- **`sklar_steel_485`:** class `485`, straight steerer. 100 mm-corrected, on a frame tested to 120 mm.
- **`enve_mountain_boost`:** class `495`, tapered steerer. 120 mm-corrected.
- **`lithic_carbon_mountain`:** class `495`, tapered steerer. 100 mm and 120 mm-corrected; Q135 maps it to the 120 mm stand-in.

## Frames that list a rigid fork

`tumbleweed-sunliner`, `surly-ecr`, `salsa-cutthroat`, `salsa-fargo`,
`surly-krampus`, `sklar-pbj`, `otso-fenrir-stainless`, `seven-custom-rev2`,
`seven-expedition-926d`, `seven-expedition-926f`, and `esker-hayduke`.

## Removed placeholders (Q137)

`rigid_483`, `rigid_485`, `rigid_490`, `rigid_500`, and `rigid_510` were
illustrative forks with no manufacturer. They are gone from the fork catalog
and from the fork lists of `binary-havok`, `binary-kinetik`, `revel-el-jefe`,
`ritchey-ultra`, and `sour-pasta-party`. Each frame's `BasisFork` is unchanged.
