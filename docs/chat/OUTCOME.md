# Fork scenarios on /compare

Keep the full catalog comparison as the default. Give it a visible scope selector so a rider shopping for a complete bike can switch to the forks sold with each frame, while a rider moving a fork between bikes can select that exact fork across all compatible frames. Both operations choose the forks *before* ranking. The score still answers the same fit question in each scenario.

## What each scope tries

| Fork scope | Forks evaluated for each frame |
| --- | --- |
| All compatible (default) | Today's compatible fork options, including rigid equivalents and the measured SID wherever its class fits. Include newly documented options as the catalog is filled in. |
| Sold with frame | Each concrete fork configuration offered with the cataloged frame as a complete bike or a frame-and-fork bundle. For a frame sold bare, use the representative fork selected at ingestion and label it as a fallback. |
| Same class as sold | Start with the sold or fallback configurations. For each suspension fork, try catalog forks of the same travel. For each rigid fork, try catalog forks in the same rigid length class. A frame sold both ways gets both classes. |
| Manufacturer-supported | Include the sold configurations and catalog options within the manufacturer's documented suspension or rigid specifications. Honor bounds such as maximum axle-to-crown length when the source gives them. Eligibility here needs evidence independent of the catalog's general rigid-equivalence rule. |

All scopes use the frame's steerer and lower-cup compatibility checks. A rigid equivalent that independently satisfies the frame maker's rigid specification belongs in the supported scope too. Choosing **Manufacturer-supported** opts out of substitutions justified solely by the catalog. Choosing **Suspension only** filters out every rigid fork, including a factory rigid fork. Today's equivalence is directional: 100 mm suspension admits the 485 mm rigid class, and 110 or 120 mm admits the 495 mm class. Listing a rigid fork alone never establishes a supported suspension travel. [Fork classes](../../internal/catalog/forks.go) · [Frame resolver](../../internal/catalog/frame.go)

## Catalog work

1. Audit each cataloged frame against its source record for the relevant model year and build offerings. Record every sold fork, including the supplied variant where specified, and the manufacturer's supported classes or dimensional limits. Distinguish adjustable settings available on the supplied fork from separate forks a rider could buy. Keep legacy compatibility entries traceable in the broad scope. Record gaps where a known sold fork or travel still needs adding. Turner's source, for example, lists a 140 mm Pike build and a 130 mm chart basis. The sold scenario needs the 140 mm fork's sourced dimensions. [Turner source record](../../internal/catalog/frame_turner_venn_ti.md)
2. For a frame sold bare, select a real, compatible catalog fork during ingestion. Prefer the manufacturer's recommended setup, using the published chart dimensions to guide the choice. Record the exact option, the reason for selecting it, and any dimensional difference. Show its fallback status in narrow-scope results. Backfill existing frames and update the frame-ingestion instructions and catalog checks in the same work. A missing catalog entry for a known factory fork is a data gap to fill.
3. Use the Binary Havok to verify the distinctions. Binary gives a 485 mm rigid design length, a chart offset of 45 mm, and support for a 100 mm 29er suspension fork. Select a concrete rigid fallback near 485/45 if the sales audit confirms a bare frame. Same-class then tries rigid alternatives. Supported also tries 100 mm suspension. The current broad list additionally admits 110 and 120 mm. The source record's inventory of catalog forks already lags the Go declaration, so check both during the audit. [Havok source record](../../internal/catalog/frame_binary_havok.md) · [Havok catalog entry](../../internal/catalog/frame_binary_havok.go)
4. Keep the published and measured SID entries eligible under the ordinary scenario rules. The existing names explain the difference a buyer needs to know. The same commercial 110 mm SID D1 has a published 521 mm axle-to-crown length and a 514.5 mm static measurement on Matt's bike. The latter lets a rider compare moving that fork between frames. A result obtained with it depends on that resting length. [SID source record](../../internal/catalog/fork_rockshox_sid.md)

## Query and results

Use two GET controls shared by the web and CLI. Proposed query values for the scopes above are `fork_scope=all|stock|stock_class|supported`. Independently, `fork` accepts all forks (default), rigid, suspension, a cataloged suspension travel in millimeters, a model ID, or a concrete variant ID. A model ID selects every eligible variant of that model. A variant ID selects just that configuration. Always intersect with the chosen scope. For example, `fork_scope=stock&fork=100` asks which frames come with 100 mm suspension, including any labeled fallback that meets the filter. Bare `fork=100` asks which frames the catalog will try with 100 mm suspension.

Show the selected scope and filter, how many catalog frames matched before ranking limits, and which rows used a fallback in both HTML and CLI output. A valid combination with zero matches gives an empty result. An unknown scope, travel or fork ID gives a field error. Keep each row's inspect link tied to its exact fork variant and fitted settings. [Shared query and row resolution](../../internal/query/compare.go) · [Original use cases](../compare-fork-options.md)

## Delivery and verification

First establish the catalog evidence, fallback choices, scope resolution and ingestion checks. Then connect the resolver to the shared compare query, CLI help and JSON, and the two server-rendered controls. Check a frame with multiple sold forks, a bare frame with a fallback, a supported suspension upgrade to a rigid build, a rigid equivalent admitted only by the broad scope, and both SID entries on a compatible frame. Verify model-versus-variant filtering, valid empty results, and that an unrestricted query still admits the existing compatible options in their existing order. New catalog options can legitimately change rankings.

At adoption, move these two items out of the provisional fork document into separate entries under [Deferred Follow-Ups](../DESIGN.md#deferred-follow-ups). Each can ship independently of fork scenarios.

- **Compare one frame.** Rank its sizes and eligible forks together and link to that comparison from the single-bike inspector.
- **Show score distance from the leader.** Display the point difference from the best result so a reader can distinguish a small score gap from a large rank gap.

## Open issues

- `T01-1` (proposed-resolved) — Which fork scope should bare /compare use? Keep today's full search as its own default scope and verify that the narrower scopes are easy to select. [Turn 02](turn02.md)
