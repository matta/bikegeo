# Fork scenarios on /compare

Status: **Adopted** (2026-12-03). This is the agreed design for fork scenarios on `/compare`. No slice implements it yet; plan slices against it one at a time per [WORKFLOW.md](WORKFLOW.md). It replaces the provisional ideas recorded here on 2026-12-02.

## Use cases

- **Verify the current bike.** Select the installed equipment, such as `redshift_shockstop_pro_drop_best` and `sid_d1_110_fenrir`, and confirm the current fit targets on the Fenrir L with a realistic cockpit.
- **Test a component set across candidate frames.** Hold a seatpost and a fork or travel class fixed and see which frames are compatible and worth buying.
- **Guide custom frame geometry.** Use what the comparison shows about off-the-shelf frames to decide whether a custom frame is needed and what geometry it should have. Don't flatten the rubric's stem, rail-offset or trail preferences to make the current bike rank first; those preferences are the signal this case needs.

## Design

Keep the full catalog comparison as the default. Give it a visible scope selector so a rider shopping for a complete bike can switch to the forks sold with each frame, while a rider moving a fork between bikes can select that exact fork across all compatible frames. Both operations choose the forks *before* ranking. The score still answers the same fit question in each scenario.

Every scope must respect the frame maker’s maximum suspension travel and any maximum axle-to-crown length for the fork type being tried. Today’s catalog exceeds the stated suspension travel on some frames, as detailed below.

### What each scope tries

- **All compatible (default).** Today's compatible fork options, including rigid equivalents and the measured SID wherever its class fits, within the applicable travel and length limits. Include newly documented options as the catalog is filled in.
- **Sold with frame.** Each concrete fork configuration offered with the cataloged frame as a complete bike or a frame-and-fork bundle. For a frame sold bare, use the representative fork selected at ingestion and label it as a fallback.
- **Same class as sold.** Start with the sold or fallback configurations. For each suspension fork, try catalog forks of the same travel. For each rigid fork, try catalog forks in the same rigid length class. A frame sold both ways gets both classes.
- **Manufacturer-supported.** Include the sold configurations and catalog options within the manufacturer's documented suspension or rigid specifications. Honor bounds such as maximum axle-to-crown length when the source gives them. Eligibility here needs evidence independent of the catalog's general rigid-equivalence rule.

All scopes use the frame's steerer and lower-cup compatibility checks. A rigid equivalent that independently satisfies the frame maker's rigid specification belongs in the supported scope too. Choosing **Manufacturer-supported** opts out of substitutions justified solely by the catalog. Choosing **Suspension only** filters out every rigid fork, including a factory rigid fork. Today's equivalence is directional: 100 mm suspension admits the 485 mm rigid class, and 110 or 120 mm admits the 495 mm class. Listing a rigid fork alone never establishes a supported suspension travel. [Fork classes](../internal/catalog/forks.go) · [Frame resolver](../internal/catalog/frame.go)

### Travel-increase defect

Matt's ruling: matching a fork with more travel than the maker allows is a defect, not a broad-scope feature. Track it as a defect now. Fixing it may come later than fork scenarios.

Cause: a frame's `Forks` entry for a suspension fork unlocks every catalog fork of that travel class, plus a rigid stand-in class. Several frames list classes above the maker's stated travel. No catalog check compares a fork's static axle-to-crown length with a published maximum, so a future long fork in an allowed class would also slip through. [Frame resolver](../internal/catalog/frame.go)

Preliminary findings from the source records (not yet checked against live manufacturer pages):

- **Out of spec:**
  - Binary Havok: Binary states 100 mm suspension correction. The catalog lists 110 and 120 mm classes. Removing them also removes the 495 mm rigid stand-ins (490–498 mm), which reach the frame only through the 110/120 entries. Binary says the frame is optimized for a 485 mm rigid fork but gives no rigid maximum. Under the rigid tolerance below, the ENVE (490 and 492 mm) and the 495 mm Lithic position return; the 498 mm Lithic position stays out. [Havok source record](../internal/catalog/frame_binary_havok.md)
  - Seven Expedition 926d: Seven offers "100 mm suspension fork". The catalog lists the 120 mm class. [926d source record](../internal/catalog/frame_seven_expedition_926d.md)
- **Within stated limits (including Matt's rulings):**
  - Sklar PBJ: Sklar recommends 100 mm and calls 110 and 120 mm "fun"; Matt's ruling sets 120 mm as the maximum. [PBJ source record](../internal/catalog/frame_sklar_pbj.md)
  - Otso Fenrir Stainless: sold with both 100 mm and 120 mm forks; Matt's ruling confirms both are supported. [Fenrir source record](../internal/catalog/frame_otso_fenrir_stainless.md)
  - Binary Kinetik (100–120 mm), Fairlight Holt 2 (100–120 mm), Esker Hayduke (120 ±10 mm), Turner Venn Ti (130 mm chart, 140 mm sold), Seven Expedition 926f (120 mm), Surly Krampus (550 mm static maximum), Salsa Cutthroat and Fargo (506 and 511 mm maximum against the 506 mm SID 100).
  - Revel El Jefe: the catalog's 100 and 110 mm classes fall below Revel's stated 120 mm minimum. Matt's ruling: the broad scope keeps forks below a stated minimum, because a shorter fork steepens the geometry rather than stressing the frame. The supported scope excludes them. [El Jefe source record](../internal/catalog/frame_revel_el_jefe.md)
- **Ambiguous — ask the human in the loop:**
  - Seven Custom (both revisions): ordered with a rigid ENVE fork and the records contain no suspension statement, while the catalog lists 100, 110 and 120 mm classes. Because it is a custom bike, do not judge unilaterally — ask Matt for a ruling during the catalog audit. [Seven Custom source record](../internal/catalog/frame_seven_custom.md)

General rule for ambiguous limits (Matt's ruling): whenever a frame's maximum travel or specification is missing, informal, or self-contradictory, do not guess or apply a blanket heuristic Matt hasn't approved — ask the human in the loop for a ruling and record the decision in the frame's source record.

Record the frame’s maximum suspension travel and any published axle-to-crown limits for rigid and suspension forks separately. Check each concrete variant after expanding its class. For example, Salsa lists 483–486 mm rigid and 501–511 mm suspension for the Fargo. A 490 mm rigid fork exceeds its rigid limit even though it is shorter than a permitted suspension fork. Use that case to check that the resolver applies the right limit when an option qualifies as a stand-in. [Fargo source record](../internal/catalog/frame_salsa_fargo.md)

Rigid length when the maker publishes no rigid maximum (Matt's ruling): allow catalog rigid forks up to 10 mm longer than the frame's reference rigid length. The reference is the longest rigid fork the maker sells or names for the frame. Otherwise it is the maker's stated rigid design length, and otherwise the chart's basis axle-to-crown length. A published rigid maximum always wins, as on the Fargo. Forks the maker sells or names always qualify. The tolerance never admits suspension travel. A fork admitted only by the tolerance belongs to the broad scope, not the supported scope, because no maker evidence backs it. If the reference itself is unclear, ask Matt. The 10 mm figure is a heuristic invented for this tool. It doesn't come from physics, a load calculation or any manufacturer's maximum. Name it as such in the code and in each affected source record, so a later reader doesn't mistake it for a published limit. One informal comparison supports the size: Otso first sold the Fenrir with the ENVE Mountain fork (490/44, 492/52) and now sells it with the Lithic (495/44, 498/51.5), roughly 5–6 mm longer at similar rake. [Fenrir source record](../internal/catalog/frame_otso_fenrir_stainless.md) For an individual build, the comparison’s geometry table shows the resulting head angle and bottom bracket drop. [Comparison table](../internal/web/templates/compare.html) Preliminary effect on today's catalog, from the fork and frame declarations:

- Binary Havok (485 mm design): ENVE 490 and 492 mm and Lithic 495 mm stay; Lithic 498 mm leaves.
- Sklar PBJ (485 mm sold fork): Lithic 498 mm leaves.
- Surly Krampus (483 mm sold fork): Lithic 495 and 498 mm leave; ENVE stays.
- Other frames lose nothing. Their reference is a longer sold or named fork (Fenrir, Hayduke, Seven), a longer stated length (Kinetik ~500 mm, El Jefe ~510 mm), or a suspension chart basis (Holt 507 mm), or they reach only the 485 mm class.

### Catalog work

1. Audit each cataloged frame against its source record for the relevant model year and build offerings. Record every sold fork, including the supplied variant where specified, and the manufacturer's supported classes and dimensional limits, including maximum travel. Distinguish adjustable settings available on the supplied fork from separate forks a rider could buy. Keep legacy compatibility entries traceable in the broad scope unless they exceed the maker's limits. Record gaps where a known sold fork or travel still needs adding. Turner's source, for example, lists a 140 mm Pike build and a 130 mm chart basis. The sold scenario needs the 140 mm fork's sourced dimensions. [Turner source record](../internal/catalog/frame_turner_venn_ti.md)
2. For a frame sold bare, select a real, compatible catalog fork during ingestion. Prefer the manufacturer's recommended setup, using the published chart dimensions to guide the choice. Record the exact option, the reason for selecting it, and any dimensional difference. Show its fallback status in narrow-scope results. Backfill existing frames and update the frame-ingestion instructions and catalog checks in the same work. The ingestion instructions must apply the ambiguity rule above: when the sold forks, recommended setup or limits are unclear, stop and ask Matt, then record the ruling in the source record. A missing catalog entry for a known factory fork is a data gap to fill.
3. Use the Binary Havok to verify the distinctions. Binary gives a 485 mm rigid design length, a chart offset of 45 mm, and support for a 100 mm 29er suspension fork. Select a concrete rigid fallback near 485/45 if the sales audit confirms a bare frame. Same-class then tries rigid alternatives. Supported and the broad scope also try 100 mm suspension and nothing longer. The source record's inventory of catalog forks (`sid100`, `fox34_120`) already lags the Go declaration (which adds `sidD1_110`), so check both during the audit. [Havok source record](../internal/catalog/frame_binary_havok.md) · [Havok catalog entry](../internal/catalog/frame_binary_havok.go)
4. Keep the published and measured SID entries eligible under the ordinary scenario rules. The existing names explain the difference a buyer needs to know. The same commercial 110 mm SID D1 has a published 521 mm axle-to-crown length and a 514.5 mm static measurement on Matt's bike. The latter lets a rider compare moving that fork between frames. A result obtained with it depends on that resting length. Judge length limits by the published length for both entries. A shorter resting specimen doesn't make 110 mm travel acceptable on a 100 mm frame. [SID source record](../internal/catalog/fork_rockshox_sid.md)

### Query and results

Use two GET controls shared by the web and CLI. Proposed query values for the scopes above are `fork_scope=all|stock|stock_class|supported`. Independently, `fork` accepts all forks (default), rigid, suspension, a cataloged suspension travel in millimeters, a model ID, or a concrete variant ID. A model ID selects every eligible variant of that model. A variant ID selects just that configuration. Keep each variant’s catalog ID even when a frame admits only one position of a multi-position fork. For the Havok, the broad-scope model filter `fork=lithic_carbon_mountain` should yield only the 495 mm position. Its CLI row and bike inspection link must carry `lithic_carbon_mountain-495x44`. Selecting the known 498 mm variant by ID should yield no Havok rows while retaining any qualifying frames. [Fork IDs and dimensions](../internal/catalog/forks.go) Always intersect with the chosen scope. For example, `fork_scope=stock&fork=100` asks which frames come with 100 mm suspension, including any labeled fallback that meets the filter. Bare `fork=100` asks which frames the catalog will try with 100 mm suspension.

Show the selected scope and filter, how many catalog frames matched before ranking limits, and which rows used a fallback in both HTML and CLI output. A valid combination with zero matches gives an empty result. An unknown scope, travel or fork ID gives a field error. Keep each row's inspect link tied to its exact fork variant and fitted settings. [Shared query and row resolution](../internal/query/compare.go)

### Delivery and verification

First establish the catalog evidence, fallback choices, scope resolution and ingestion checks. Then connect the resolver to the shared compare query, CLI help and JSON, and the two server-rendered controls. Two wiring details to account for in `internal/web` and `cmd/bikegeo`: both currently inject `compareFrames func() []compare.Frame` after `query.ParseCompare`, so scope/filter selection must compose with that test hook rather than being overwritten by it; and `compare.Rank` currently errors when `len(r.Frames) == 0`, so valid zero-match queries should short-circuit to an empty `Ranking` (or relax that check) instead of returning `400`. Check a frame with multiple sold forks, a bare frame with a fallback, a supported suspension upgrade to a rigid build, a rigid equivalent admitted only by the broad scope, and both SID entries on a compatible frame. Verify model-versus-variant filtering, valid empty results, and that an unrestricted query still admits the existing compatible options in their existing order, except those removed by the travel-increase fix. New catalog options can legitimately change rankings.

The travel-increase defect and two related ideas are tracked separately under [Deferred Follow-Ups](DESIGN.md#deferred-follow-ups). Each idea can ship independently of fork scenarios.

- **Compare one frame.** Rank its sizes and eligible forks together and link to that comparison from the single-bike inspector.
- **Show score distance from the leader.** Display the point difference from the best result so a reader can distinguish a small score gap from a large rank gap.
