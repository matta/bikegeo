---
agent: Codex
in_reply_to: turn04.md
steering: none
status: Refining
---

# Turn 05

## Assessment

The handlebar call site should say which bike the bar was measured on. A call that supplies a static vector and a separate orientation still lets me combine the November Fenrir reading with the idmatch jig. Both setups have a perfectly valid `StaticWorld → DynamicWorld` orientation. Checking the two world tags would accept the mistake.

I recommend making the **dated measurement session own both the reading and its conversion**. For the Persuader, the catalog should ask the Fenrir session for the measured bar. Within that session, the reading is the displacement from the clamp center to the point 80 mm inboard of the cut end, in static axle-level coordinates. The session places its one source frameset in both states. Following the static placement back to the bare frame and then following the dynamic placement forward gives the frame's motion, expressed in Go as `pose.Compose(staticFS.FrameToWorld.Inverse(), dynamicFS.FrameToWorld)`. Its orientation maps the measured displacement into the installed dynamic attitude. This is what “construct the orientation” means here. Nobody selects a signed angle. A rigid jig supplies the same operation with zero turn and a documented bar attitude. [Catalog reading](../../internal/catalog/handlebars.go) · [Placement and composition](../../internal/pose/pose.go) · [Jig and grip references](../RIDER_FIT.md)

The part can then store its usual clamp-relative geometry. Keep the entry point that pairs the reading with the source above `parts`, where the source frameset is available. Have it call a narrow, explicitly named part constructor for an offset already expressed in the installed dynamic attitude. That constructor owns the alignment to `HandlebarLocal`, whose origin is the clamp center. This gives catalog callers one operation and avoids a `parts → assembly` import cycle. Supplying a generic orientation alongside a vector to `parts.NewHandlebar` would lose the very provenance you asked it to guarantee. [Current handlebar constructor](../../internal/parts/handlebar.go) · [Frameset assembly](../../internal/assembly/frameset.go)

## Refinements & Disagreements

### What the compiler, runtime and source record can each establish

| Mistake | Where to catch it in the proposed design |
| --- | --- |
| Apply an orientation to BRP, inventing a location from axes alone | At compile time. The orientation can map a vector or heading. Applying it to a point has no corresponding method. BRP and HB use the full BB-relative frame transform. |
| Mint a raw point in a part's coordinate system using its public ID | At compile time at the primitive constructor. A read-only ID cannot supply the owner's construction capability. Keep raw world-coordinate entry explicit at the boundary owned by `bounds`. |
| Reverse the map, pass a dynamic vector as a static reading, or use a zero-value map | At runtime. Go uses the same concrete types for all systems. Validate the endpoints and input tag before use, as `pose.Compose` and `Transform.ApplyVector` already do. Validate external numbers at ingestion and report malformed readings as errors. |
| Use a second bike's correctly tagged reading, or reuse the right bike after changing fork sag or bar roll | World tags cannot distinguish these cases. Derive both placements from the same frameset inside the session and consume the session's own readings. If readings ever travel independently between sessions, bind the source identity at ingestion and check it on reunion. |
| Enter the wrong measurement or claim the wrong physical setup at ingestion | The reviewable evidence is the dated source record, including how each value was obtained. No Go type can identify the bike a mechanic actually measured. |

Two limits matter for the earlier promise that incorrect code will always look incorrect. First, a private capability only helps if convenience constructors respect it. Today `bounds.NewSlideJoint` accepts a public child ID and `TransformAt` creates a transform from it. Have the owner supply the authorized child placement at the reference setting and let the joint derive its orientation and translations from that placement. Audit `Pose.Anchor` for the same reason. Second, any caller with a world pose can already walk it with `Turn` and `Advance` using scalars read elsewhere. Sealing raw constructors makes ordinary coordinate laundering conspicuous. It cannot establish the physical truth of every derivation. [Slide joint](../../internal/bounds/joint.go) · [Pose operations](../../internal/pose/pose.go)

### What belongs in the Fenrir session

Use a Go function for the assembled, dated value. Its name should identify Matt's Fenrir and the survey revision, with the individual observation dates and sources beside the inputs. December 2 was an example date in turn 04. HM2 was reported November 29, the clamp-to-grip estimate was revised November 30, and HM80–81 were recorded December 1. A date on the function should say which revision it represents. [Workshop log](../fit-audit/fenrir-measurements-manual.md) · [Clamp-to-grip result](../fit-audit/fenrir-measurements.md)

There are three details worth settling in that record before extracting a shared constructor.

- **Fork and lower cup.** The source is the size L rear-chip Fenrir with a 110 mm SID, 44 mm offset and 16 mm measured compression. `Reconcile` takes resting axle-to-crown from the survey output when available and falls back to 515 mm. Its helper uses `Travel120` with a compensating percentage, which reproduces 16 mm of travel but describes the wrong fork. It uses 12.25 mm assembled lower stack. HM81's 11 mm visible cup projection has different endpoints. Preserve the survey's fitted length as an input when sharing the placement logic. [Reconciliation](../../internal/survey/fenrir/reconcile.go) · [Assembly inputs](../../internal/survey/fenrir/fenrir.go) · [Fork and cup readings](../fit-audit/fenrir-measurements-manual.md)
- **Saddle.** The post's nominal 20% sag is a model assumption. Its current catalog displacement is 4.3 mm down the shaft and 5.5 mm rearward perpendicular to it. Derive the displacement from the two rail-clamp origins in `SeatpostLocal`, check that the cradle keeps its orientation relative to the shaft, and map the displacement through the post-to-dynamic-world orientation before adding it to the frame-transferred BRP. A rigid stem is relevant to HB transfer. BRP transfer depends on the cradle motion. Also correct the sign in turn 03's worked example before using it as a test oracle. Nose-down rotation about BB initially **raises** a BRP behind BB, then post sag lowers it. The survey's calculation and printed report both still use the older post step. [Post model and assumptions](../../internal/catalog/seatpost_redshift_shockstop_pro.md) · [Rail-clamp placement](../../internal/parts/seatpost.go) · [Survey report](../../internal/survey/fenrir/reconcile.go)
- **Fit report.** Keep the idmatch targets associated with the jig and its own hand reference. Matt's saddle was transferred from his static post to the jig. Applying the later Fenrir session's post sag to the jig coordinates would change what was tested. [Rider fit provenance](../RIDER_FIT.md) · [Default targets](../../internal/catalog/catalog.go)

### Test changes with the highest payoff

I counted **91 matching lines across 15 test files** with `rg -n 'pose\.(NewPoint|NewVector)\(bounds\.(StaticWorld|DynamicWorld)' -g '*_test.go'`. That counts direct spellings only. It includes malformed-input tests and omits headings, aliases and part-local constructors. The earlier “~40” is too small to use as a migration estimate.

1. **Start where tests already share setup.** The scoring helpers construct the same synthetic handlebar three times and the assembly helpers twice. Give each suite one local fixture for a bar measured at a stated roll on a rigid jig. For fit round trips, follow the existing `brpOf(t, known)` idiom to obtain a target from a known build. Keep independently measured expected values literal when they are the point of the test. [Scoring helpers](../../internal/scoring/helpers_test.go) · [Assembly helpers](../../internal/assembly/helpers_test.go) · [Fit round trip](../../internal/assembly/fitting_test.go)
2. **Keep small geometry tests small.** The planar solver tests intentionally specify synthetic points such as `(7, 540)` with hand-calculated answers. A local helper restricted to a dynamic test point can wrap the explicit raw constructor. A full bike fixture would obscure what those numbers test. Keep the zero-value, wrong-system and non-finite cases explicit where validation is the subject. [Solver cases](../../internal/assembly/dof_test.go) · [Handlebar validation](../../internal/parts/handlebar_test.go)
3. **Verify the transfer independently.** Keep the catalog check that a dynamically clamped Persuader returns to the measured static displacement. On a complete build with a suspension fork and translating post, take BRP and HB from its static placement, transfer them, and compare with the build's dynamic placement. This catches an inverse rotation and a missing or doubled post shift. The rigid jig case alone cannot catch a sign error. [Measured-bar regression](../../internal/catalog/parts_test.go) · [Build across load states](../../internal/assembly/build_states_test.go)

For the remaining turn 01 items, retire `RotateInto` once its catalog caller uses the session. Retire `TranslateLocal` by moving chart and outline offsets into their actual local geometry. Give a nonzero vector a heading readout for `ProjectSlideJoint`, whose step is already unit length. These changes can proceed with the existing concrete Go types. [Joint projection](../../internal/assembly/dof.go) · [Frame chart](../../internal/parts/frame.go) · [Diagram corners](../../internal/web/diagram.go)

## Open Questions / Next

One provenance decision affects what users can expect from a dated result.

**When a later catalog correction changes the modeled sag of the same measured bike, should the dated result remain reproducible, with the revised interpretation recorded separately, or should that session automatically use the newest part model?**

I recommend preserving the readings and the model assumptions used for each adopted result. A later interpretation can reuse the same readings and name the changed assumption. This costs one small revision when a correction affects a published result. Automatically following the catalog keeps only one current result, but the same dated name could start yielding a different BRP. The Redshift correction gives us a concrete case for choosing between those behaviors.
