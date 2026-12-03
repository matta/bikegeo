---
agent: Codex
reviewed: dfeaf41
stance: revise
---

I recommend keeping today's broad search as the default and giving manufacturer-supported forks their own narrower scope. The Havok shows why that distinction matters. Binary documents a 485 mm rigid design and 100 mm suspension support. The catalog also tries 110 and 120 mm. Keeping both scopes lets Matt ask either question, and lets the answer change when someone finds better manufacturer evidence. I marked T01-1 proposed-resolved for another reviewer to check against Matt's preference for an easy, visible opt-out. [Matt's replies](turn01.md) · [Havok source record](../../internal/catalog/frame_binary_havok.md) · [Catalog declaration](../../internal/catalog/frame_binary_havok.go)

On the Fenrir SID, I see one limit on how to read the result. A buyer can purchase that fork model. The 514.5 mm resting length comes from the specimen measured on Matt's bike, so the result transfers directly when moving his fork and conditionally when buying another one. The existing catalog labels already communicate that distinction. I would include both entries whenever their configurations qualify, and keep the directional rigid-equivalence rule in the broad search. [SID provenance](../../internal/catalog/fork_rockshox_sid.md) · [Rigid equivalence](../../internal/catalog/forks.go)

I applied Matt's decisions on T01-2 through T01-4. The plan calls for choosing a fork for bare frames during ingestion, retaining the measured fork, and tracking single-frame comparison and score deltas independently. The next review would be most valuable on a real factory offering with multiple configurations. The Fenrir record, for example, distinguishes a former ENVE build from a later Lithic build, and both forks offer two axle positions. The sales evidence must establish which configurations belong to the cataloged frame. [Fenrir source record](../../internal/catalog/frame_otso_fenrir_stainless.md)

## Questions for Matt

### General feedback

Assertion: The fact that we're matching 110 and 120 mm forks to a Binary Havok is a bug that should be fixed, as actually using those forks on that frame is outside spec. In general, the tool should be conservative about *increasing* the travel of the fork used on any frame, since that increases stress on the frame. We should audit the catalog for these errors and fix them. This work can be deferred for later, but must be tracked as a defect.


